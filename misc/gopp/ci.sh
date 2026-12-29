#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
unset GOROOT GOFLAGS GOEXPERIMENT
export GOTOOLCHAIN=local GOAMD64=v1 GOENV=off GOWORK=off
test "$(uname -sm)" = "Linux x86_64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
archive="$work/go.tar.gz"
if [[ -n ${GO_ARCHIVE:-} ]]; then
  cp "$GO_ARCHIVE" "$archive"
else
  curl -fsSL --retry 3 https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$archive"
fi
echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  $archive" | sha256sum -c -
tar xzf "$archive" -C "$work"
cp -a "$work/go" "$work/plus"
patch --batch --fuzz=0 -d "$work/plus" -p1 < gopp.patch
export GOCACHE="$work/stock-cache"
"$work/go/bin/go" version
"$work/go/bin/go" build -o "$work/stock" bench.go
export GOCACHE="$work/compiler-cache"
"$work/plus/bin/go" build -o "$work/plus/pkg/tool/linux_amd64/compile" cmd/compile
export GOCACHE="$work/plus-cache"
"$work/plus/bin/go" build -o "$work/candidate" bench.go
for binary in stock candidate; do
  "$work/go/bin/go" tool objdump -s '^main.sum$' "$work/$binary" > "$work/$binary.asm"
  test -s "$work/$binary.asm"
done
grep -F 'CALL runtime.goPPByteSum' "$work/candidate.asm"
if grep -F 'goPPByteSum' "$work/stock.asm"; then exit 1; fi
rustc --version
rustc -O bench.rs -o "$work/rust"
cpu=$(python3 -c 'import os; print(min(os.sched_getaffinity(0)))')
python3 gate.py "$work/stock" "$work/candidate" "$cpu" "$work/rust" > run.json
