#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
if [ ! -x "$ROOT/bin/go" ]; then
  echo "Building Go++ toolchain..."
  (cd "$ROOT/src" && bash make.bash)
fi

ln -sf go "$ROOT/bin/gopp"
echo "Created $ROOT/bin/gopp -> go"

if [ "${1:-}" = "--link-local" ]; then
  mkdir -p "$HOME/.local/bin"
  ln -sf "$ROOT/bin/gopp" "$HOME/.local/bin/gopp"
  echo "Linked $HOME/.local/bin/gopp -> $ROOT/bin/gopp"
fi

"$ROOT/bin/gopp" version
