#!/bin/sh
# Builds a bot submission into a WebAssembly component that targets the
# battlecode bot-controller WIT world.
#
# Usage: build-bot.sh <language> <package-dir> <wit-dir> <work-dir> <out.wasm>
#
#   language     one of: rust, cpp, py3
#   package-dir  the submitted package (the directory named after the package)
#   wit-dir      the WIT package shipped with the scaffold (matches the engine)
#   work-dir     a scratch directory on an exec-able filesystem
#   out.wasm     where to write the component
#
# The toolchains are installed in the execution image by saturn/Dockerfile.
# This script runs as the unprivileged battlecode user inside the isolated
# execution container, so it never sees the network-facing Saturn process.
set -eu

if [ "$#" -ne 5 ]; then
  echo "usage: $0 <language> <package-dir> <wit-dir> <work-dir> <out.wasm>" >&2
  exit 2
fi

LANGUAGE=$1
PKG_DIR=$2
WIT_DIR=$3
WORK_DIR=$4
OUT=$5

WORLD=${BATTLECODE_WIT_WORLD:-bot-controller}
WASM_HOME=${WASM_HOME:-/opt/wasm}

if [ ! -d "$PKG_DIR" ]; then
  echo "Package directory not found: $PKG_DIR" >&2
  echo "The submission must contain a top-level directory named after the package." >&2
  exit 1
fi
if [ ! -d "$WIT_DIR" ]; then
  echo "WIT directory not found: $WIT_DIR (the scaffold is missing its WIT files)" >&2
  exit 3
fi

rm -rf "$WORK_DIR"
mkdir -p "$WORK_DIR/src" "$(dirname "$OUT")"

# Build from a private copy: the extracted submission is owned by Saturn and
# read-only to us, and the build must not leave artifacts next to it.
PKG_NAME=$(basename "$PKG_DIR")
cp -R "$PKG_DIR" "$WORK_DIR/src/$PKG_NAME"
PKG_DIR="$WORK_DIR/src/$PKG_NAME"

build_rust() {
  # The submission is a cargo crate with crate-type = ["cdylib"] that calls
  # wit_bindgen::generate!(...) on the "wit" directory next to Cargo.toml.
  # We overwrite that directory with the scaffold's WIT so bots always build
  # against the engine's interface. Crates come only from the vendored set
  # baked into the image; the build runs offline.
  if [ ! -f "$PKG_DIR/Cargo.toml" ]; then
    echo "Rust submissions must contain Cargo.toml in the package directory." >&2
    exit 1
  fi
  rm -rf "$PKG_DIR/wit" "$PKG_DIR/.cargo"
  cp -R "$WIT_DIR" "$PKG_DIR/wit"

  export CARGO_HOME="$WORK_DIR/cargo-home"
  export CARGO_TARGET_DIR="$WORK_DIR/target"
  mkdir -p "$CARGO_HOME"

  cargo build \
    --release \
    --offline \
    --target wasm32-wasip2 \
    --manifest-path "$PKG_DIR/Cargo.toml" \
    --config 'source.crates-io.replace-with="vendored-sources"' \
    --config "source.vendored-sources.directory=\"$WASM_HOME/rust/vendor\"" \
    --config 'profile.release.debug=false'

  # Exactly one cdylib artifact is expected.
  set -- "$CARGO_TARGET_DIR"/wasm32-wasip2/release/*.wasm
  if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then
    echo "Expected exactly one .wasm artifact (is crate-type = [\"cdylib\"] set?), found: $*" >&2
    exit 1
  fi
  cp "$1" "$OUT"
}

build_cpp() {
  # C/C++ sources anywhere under the package directory are compiled against
  # C bindings generated from the scaffold's WIT (include "bot_controller.h").
  SDK="$WASM_HOME/wasi-sdk"
  GEN="$WORK_DIR/gen"
  OBJ="$WORK_DIR/obj"
  mkdir -p "$GEN" "$OBJ"

  wit-bindgen c "$WIT_DIR" --world "$WORLD" --out-dir "$GEN"

  CFLAGS="--target=wasm32-wasip2 -O2 -I$GEN -I$PKG_DIR"
  CXXFLAGS="$CFLAGS -std=c++20 -fno-exceptions"

  i=0
  for f in "$GEN"/*.c; do
    i=$((i + 1))
    "$SDK/bin/clang" $CFLAGS -c "$f" -o "$OBJ/gen_$i.o"
  done

  n=0
  # Paths may contain spaces; read them one per line.
  find "$PKG_DIR" -type f \( -name '*.c' -o -name '*.cc' -o -name '*.cpp' -o -name '*.cxx' \) > "$WORK_DIR/sources"
  while IFS= read -r f; do
    n=$((n + 1))
    case "$f" in
      *.c) "$SDK/bin/clang" $CFLAGS -c "$f" -o "$OBJ/src_$n.o" ;;
      *) "$SDK/bin/clang++" $CXXFLAGS -c "$f" -o "$OBJ/src_$n.o" ;;
    esac
  done < "$WORK_DIR/sources"
  if [ "$n" -eq 0 ]; then
    echo "No C/C++ source files found in the package directory." >&2
    exit 1
  fi

  # A reactor has no main(); the component exports init and play-turn.
  "$SDK/bin/clang++" --target=wasm32-wasip2 -mexec-model=reactor -O2 \
    -o "$OUT" "$OBJ"/*.o "$GEN"/*_component_type.o
}

build_py3() {
  # The package must contain bot.py defining the WitWorld class that
  # componentize-py expects (see the scaffold's example bot).
  if [ ! -f "$PKG_DIR/bot.py" ]; then
    echo "Python submissions must contain bot.py in the package directory." >&2
    exit 1
  fi
  export HOME="$WORK_DIR/home"
  mkdir -p "$HOME"
  componentize-py \
    -d "$WIT_DIR" \
    -w "$WORLD" \
    componentize \
    -p "$(dirname "$PKG_DIR")" \
    -o "$OUT" \
    "$PKG_NAME.bot"
}

case "$LANGUAGE" in
  rust) build_rust ;;
  cpp) build_cpp ;;
  py3) build_py3 ;;
  *)
    echo "Unsupported WASM language: $LANGUAGE" >&2
    exit 2
    ;;
esac

wasm-tools validate "$OUT"
echo "Built $OUT ($(wc -c < "$OUT") bytes)"
