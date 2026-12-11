package run

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/battlecode/galaxy/saturn/pkg/saturn"
)

// Abbreviated output of `wasm-tools component wit` for a Rust bot.
const rustBotWit = `package root:component;

world root {
  import wasi:cli/environment@0.2.6;
  import wasi:io/streams@0.2.6;
  import battlecode:bot-controller/types@2026.1.0;
  import battlecode:bot-controller/controller@2026.1.0;

  export init: func();
  export play-turn: func();
}
package battlecode:bot-controller@2026.1.0 {
  interface controller {
    get-id: func() -> s32;
  }
}
package wasi:cli@0.2.6 {
  world imports {
    import environment;
    export evil: func();
  }
}
`

func TestCheckComponentWit(t *testing.T) {
	cases := []struct {
		name    string
		wit     string
		wantErr bool
	}{
		{"valid bot", rustBotWit, false},
		{"no world", "package foo:bar;\n", true},
		{"missing play-turn", `world root {
  export init: func();
}`, true},
		{"export only nested in package", `world root {
  export init: func();
}
package x:y {
  world w {
    export play-turn: func();
  }
}`, true},
		{"forbidden import", `world root {
  import evil:net/sockets@1.0.0;
  export init: func();
  export play-turn: func();
}`, true},
		{"inline interface import", `world root {
  import host: interface {
    f: func();
  }
  export init: func();
  export play-turn: func();
}`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkComponentWit(c.wit)
			if (err != nil) != c.wantErr {
				t.Fatalf("checkComponentWit() error = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

// testdata/component-*.wit are `wasm-tools component wit` outputs for the
// example bots in development/test-data/wasm, built by wasm/build-bot.sh.
func TestCheckComponentWitBuiltBots(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "component-*.wit"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no testdata: %v", err)
	}
	for _, f := range files {
		wit, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkComponentWit(string(wit)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestEngineLanguage(t *testing.T) {
	cases := map[saturn.Language]string{
		saturn.Java21:  "java",
		saturn.Java8:   "java",
		saturn.Python3: "python",
		saturn.Rust:    "rust",
		saturn.Cpp:     "cpp",
	}
	for lang, want := range cases {
		got, err := engineLanguage(lang)
		if err != nil || got != want {
			t.Errorf("engineLanguage(%q) = %q, %v; want %q", lang, got, err, want)
		}
	}
	if _, err := engineLanguage("cobol"); err == nil {
		t.Errorf("engineLanguage(cobol) should fail")
	}
}

func TestSubmissionLanguageDefaultsToEpisode(t *testing.T) {
	if got := submissionLanguage(Submission{}, saturn.Java21); got != saturn.Java21 {
		t.Errorf("got %q, want java21", got)
	}
	if got := submissionLanguage(Submission{Language: saturn.Rust}, saturn.Java21); got != saturn.Rust {
		t.Errorf("got %q, want rust", got)
	}
}

func TestPackageNameRegex(t *testing.T) {
	for _, ok := range []string{"examplefuncsplayer", "my_bot", "bot-2"} {
		if !packageNameRegex.MatchString(ok) {
			t.Errorf("%q should be accepted", ok)
		}
	}
	for _, bad := range []string{"", "../x", "a/b", ".hidden", "1bot", "a b"} {
		if packageNameRegex.MatchString(bad) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
