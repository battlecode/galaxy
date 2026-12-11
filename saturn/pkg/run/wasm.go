package run

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/battlecode/galaxy/saturn/pkg/saturn"
	"github.com/rs/zerolog/log"
)

// Bots in these languages are compiled into WebAssembly components on Saturn
// and run by the Java engine through the scaffold's WIT interface. Java bots
// keep running natively in the JVM sandbox.
//
// The value is the name passed to the scaffold as -PlanguageA/-PlanguageB,
// which the engine reads as bc.game.team-{a,b}.language.
var wasmEngineLanguages = map[saturn.Language]string{
	saturn.Python3: "python",
	saturn.Rust:    "rust",
	saturn.Cpp:     "cpp",
}

const (
	// Location of the WIT package inside the scaffold repository. It ships with
	// the scaffold so that bots are always built against the engine's interface.
	wasmWitDir = "wit"
	// Build script installed in the execution image (see saturn/wasm).
	wasmBuildScript = "/opt/wasm/bin/build-bot.sh"
	// File name of the component inside a WASM submission's binary archive.
	wasmBinaryName = "bot.wasm"

	// An exec-able tmpfs mounted into the execution container. /tmp is noexec,
	// but the WASM runtime extracts a native library into java.io.tmpdir, and
	// cargo runs build scripts and proc macros from its target directory.
	containerWorkspace = "/workspace"
	containerExecTmp   = containerWorkspace + "/.exec"

	// Exports every bot component must provide (the WIT world's exports).
	wasmExportInit     = "init"
	wasmExportPlayTurn = "play-turn"
)

// Imports a component may declare, by WIT package namespace. Battlecode's own
// interfaces plus WASI, which the engine links; anything else cannot be
// satisfied at instantiation time, so reject it at compile time.
var wasmAllowedImportNamespaces = []string{"battlecode:", "wasi:"}

var packageNameRegex = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_\-]*$`)

// submissionLanguage returns the language a submission was written in,
// defaulting to the episode's language for payloads that predate the field.
func submissionLanguage(sub Submission, episode saturn.Language) saturn.Language {
	if sub.Language == "" {
		return episode
	}
	return sub.Language
}

func isWasmLanguage(l saturn.Language) bool {
	_, ok := wasmEngineLanguages[l]
	return ok
}

// engineLanguage returns the language name the engine expects for a team.
func engineLanguage(l saturn.Language) (string, error) {
	switch l {
	case saturn.Java8, saturn.Java21:
		return "java", nil
	}
	if name, ok := wasmEngineLanguages[l]; ok {
		return name, nil
	}
	return "", fmt.Errorf("unsupported submission language: %q", l)
}

// wasmPaths are the scaffold-relative locations used by one WASM compile.
type wasmPaths struct {
	sourceRoot string // where the submission archive is extracted
	outDir     string // where the built component is written, then uploaded
}

func newWasmPaths() wasmPaths {
	return wasmPaths{
		sourceRoot: filepath.Join("data", "wasm-source"),
		outDir:     filepath.Join("data", "wasm-out"),
	}
}

// prepareWasmOutDir creates the output directory on the host so that the
// unprivileged user in the execution container can write the component.
func (s *Scaffold) prepareWasmOutDir(p wasmPaths) error {
	dir := filepath.Join(s.root, p.outDir)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("os.RemoveAll: %v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("os.MkdirAll: %v", err)
	}
	// Chmod explicitly: MkdirAll is subject to the umask.
	if err := os.Chmod(dir, 0o777); err != nil {
		return fmt.Errorf("os.Chmod: %v", err)
	}
	return nil
}

// buildWasmComponent compiles a submission into a component in the isolated
// container and checks that it implements the bot world. It returns the build
// log and whether the submission was accepted. An error means the build could
// not be attempted (a problem with Saturn or the scaffold, not the bot).
func (s *Scaffold) buildWasmComponent(
	ctx context.Context,
	lang saturn.Language,
	pkg string,
	p wasmPaths,
) (string, bool, error) {
	if _, err := os.Stat(filepath.Join(s.root, wasmWitDir)); err != nil {
		return "", false, fmt.Errorf("scaffold has no WIT directory %q: %v", wasmWitDir, err)
	}

	containerPath := func(rel string) string {
		return filepath.ToSlash(filepath.Join(containerWorkspace, rel))
	}
	outFile := containerPath(filepath.Join(p.outDir, wasmBinaryName))

	out, err := s.RunIsolatedCommand(
		ctx,
		[]string{},
		wasmBuildScript,
		string(lang),
		containerPath(filepath.Join(p.sourceRoot, pkg)),
		containerPath(wasmWitDir),
		containerExecTmp+"/wasm-build",
		outFile,
	)
	if err != nil {
		log.Ctx(ctx).Debug().Err(err).Msg("WASM build failed.")
		return out, false, nil
	}

	wit, err := s.RunIsolatedCommand(ctx, []string{}, "wasm-tools", "component", "wit", outFile)
	if err != nil {
		return out + wit, false, nil
	}
	if err := checkComponentWit(wit); err != nil {
		return out + fmt.Sprintf("Component does not implement the bot interface: %v\n", err), false, nil
	}
	return out, true, nil
}

// checkComponentWit checks the world printed by `wasm-tools component wit`
// for a built component: it must export the bot entry points and import
// nothing the engine cannot provide.
func checkComponentWit(wit string) error {
	var (
		inWorld  bool
		depth    int
		exports  = map[string]bool{}
		imports  []string
		hasWorld bool
	)
	for _, raw := range strings.Split(wit, "\n") {
		line := strings.TrimSpace(raw)
		if !inWorld {
			if strings.HasPrefix(line, "world ") && strings.HasSuffix(line, "{") {
				inWorld, hasWorld, depth = true, true, 1
			}
			continue
		}
		// Only look at items directly inside the world block.
		if depth == 1 {
			switch {
			case strings.HasPrefix(line, "export "):
				exports[witItemName(strings.TrimPrefix(line, "export "))] = true
			case strings.HasPrefix(line, "import "):
				imports = append(imports, witItemName(strings.TrimPrefix(line, "import ")))
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			break
		}
	}
	if !hasWorld {
		return fmt.Errorf("no world found in component")
	}
	for _, name := range []string{wasmExportInit, wasmExportPlayTurn} {
		if !exports[name] {
			return fmt.Errorf("missing export %q", name)
		}
	}
	for _, name := range imports {
		if !isAllowedWasmImport(name) {
			return fmt.Errorf("import %q is not provided by the engine", name)
		}
	}
	return nil
}

// witItemName extracts the name from a world item such as
// "init: func();" or "wasi:cli/environment@0.2.0;".
func witItemName(item string) string {
	item = strings.TrimSuffix(strings.TrimSpace(item), ";")
	// Interface references contain ':' in the package name, but are never
	// followed by ": "; inline items always are.
	if i := strings.Index(item, ": "); i >= 0 {
		item = item[:i]
	}
	return strings.TrimSpace(item)
}

func isAllowedWasmImport(name string) bool {
	for _, ns := range wasmAllowedImportNamespaces {
		if strings.HasPrefix(name, ns) {
			return true
		}
	}
	return false
}
