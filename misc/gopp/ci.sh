#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
unset GOROOT GOFLAGS GOEXPERIMENT
export GOTOOLCHAIN=local GOAMD64=v1 GOENV=off GOWORK=off
test "$(uname -sm)" = "Linux x86_64"
python3 misc/gopp/test_gate.py
export STOCK=d8a24c1c9c551029d7e96bede05c9824b3d5a9aa
export PREVIOUS=967fc7b391729fcc39c224f726095e12f9d390ae
CANDIDATE=$(git rev-parse HEAD)
export CANDIDATE
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fsSL --retry 3 https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$work/boot.tgz"
echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  $work/boot.tgz" | sha256sum -c -
tar xzf "$work/boot.tgz" -C "$work"
export GOROOT_BOOTSTRAP="$work/go"
mkdir "$work/base"
git archive "$STOCK" | tar -x -C "$work/base"
echo 'devel go1.28-d8a24c1c9c55' > "$work/base/VERSION"
export GOCACHE="$work/compiler-cache"
(cd "$work/base/src" && bash make.bash)
# Use the same bootstrap tools and generated files for all three builds.
# Replace all tracked src files, including deletions, with the exact tree.
build() {
  local name=$1 rev=$2 root="$work/root-$1"
  echo "Building $name from $rev"
  cp -a "$work/base" "$root"
  git ls-tree -rz --name-only "$STOCK" -- src | (cd "$root" && xargs -0 rm -f --)
  git archive "$rev" src | tar -x -C "$root"
  "$root/bin/go" build -o "$root/pkg/tool/linux_amd64/compile" cmd/compile
  GOCACHE="$work/cache-$name" "$root/bin/go" build -o "$work/$name" misc/gopp/bench.go
  "$work/base/bin/go" tool objdump -s '^main.sum$' "$work/$name" > "$work/$name.asm"
  test -s "$work/$name.asm"
}
build stock "$STOCK"
build previous "$PREVIOUS"
build candidate "$CANDIDATE"
if grep -F 'goPPByteSum' "$work/stock.asm"; then exit 1; fi
grep -F 'CALL runtime.goPPByteSum' "$work/previous.asm"
grep -F 'JMP runtime.goPPByteSum' "$work/candidate.asm"
rustc --version
rustc -O misc/gopp/bench.rs -o "$work/rust"
g++ --version | head -n 1
g++ -O3 -std=c++20 misc/gopp/bench.cpp -o "$work/cpp"
cpu=$(python3 -c 'import os; print(min(os.sched_getaffinity(0)))')
python3 misc/gopp/gate.py "$work/stock" "$work/previous" "$work/candidate" "$work/rust" "$work/cpp" "$cpu" > misc/gopp/run.json
