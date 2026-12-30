#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
unset GOROOT GOFLAGS GOEXPERIMENT
export GOTOOLCHAIN=local GOAMD64=v1 GOENV=off GOWORK=off
test "$(uname -sm)" = "Linux x86_64"

export STOCK=d8a24c1c9c551029d7e96bede05c9824b3d5a9aa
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

build_toolchain() {
  local name=$1 rev=$2 root="$work/root-$1"
  echo "Building toolchain $name from $rev"
  cp -a "$work/base" "$root"
  git ls-tree -rz --name-only "$STOCK" -- src | (cd "$root" && xargs -0 rm -f --)
  git archive "$rev" src | tar -x -C "$root"
  "$root/bin/go" build -o "$root/pkg/tool/linux_amd64/compile" cmd/compile
}

build_toolchain go "$STOCK"
build_toolchain gopp "$CANDIDATE"

mkdir -p "$work/bins"
GOCACHE="$work/cache-go" "$work/root-go/bin/go" build -o "$work/bins/vec-go" misc/gopp/vec/bench.go
GOCACHE="$work/cache-gopp" "$work/root-gopp/bin/go" build -o "$work/bins/vec-gopp" misc/gopp/vec/bench.go

# Verify generated code actually lowers all three vector patterns in Go++
"$work/base/bin/go" tool objdump -s '^main\.vec(Add|Mul|SumI64)$' "$work/bins/vec-gopp" > "$work/vec.asm"
grep -F 'CALL runtime.goPPVecAddF64' "$work/vec.asm"
grep -F 'CALL runtime.goPPVecMulF64' "$work/vec.asm"
grep -F 'CALL runtime.goPPVecSumI64' "$work/vec.asm"

rustc --version
rustc -O misc/gopp/vec/bench.rs -o "$work/bins/vec-rust"
g++ --version | head -n 1
g++ -O3 -std=c++20 misc/gopp/vec/bench.cpp -o "$work/bins/vec-cpp"
python3 -c "import numpy; print('numpy', numpy.__version__)"

cpu=$(python3 -c 'import os; print(min(os.sched_getaffinity(0)))')
python3 misc/gopp/vec_gate.py "$work/bins" misc/gopp/vec/bench.py "$cpu" > misc/gopp/vec.json
