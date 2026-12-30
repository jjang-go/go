#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
unset GOROOT GOFLAGS GOEXPERIMENT
export GOTOOLCHAIN=local GOAMD64=v1 GOENV=off GOWORK=off
test "$(uname -sm)" = "Linux x86_64"
python3 misc/gopp/test_quality_gate.py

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

# 1. Memory safety & correctness tests with Candidate Go++
echo "=== Guard-page OOB safety tests ==="
GOCACHE="$work/cache-test" "$work/root-gopp/bin/go" test -v misc/gopp/guardpage_test.go
GOCACHE="$work/cache-test" "$work/root-gopp/bin/go" test -race misc/gopp/guardpage_test.go

echo "=== Compiler & stdlib test suite with Go++ ==="
(cd "$work/root-gopp/src" && GOCACHE="$work/cache-test" "$work/root-gopp/bin/go" test -short \
  cmd/compile/internal/walk cmd/compile/internal/ssacompile \
  encoding/json crypto/sha256 crypto/aes math sort slices strings bytes \
  compress/gzip sync/atomic reflect strconv regexp)

# 2. Build binaries for RSS, heap alloc, and HTTP P99 gates
mkdir -p "$work/bins"
g++ -O2 -std=c++20 misc/gopp/rusage_exec.cpp -o "$work/bins/rusage_exec"
GOCACHE="$work/cache-go" "$work/root-go/bin/go" build -o "$work/bins/alloc-go" misc/gopp/alloc_check.go
GOCACHE="$work/cache-gopp" "$work/root-gopp/bin/go" build -o "$work/bins/alloc-gopp" misc/gopp/alloc_check.go

for name in binarytrees jsonparse; do
  GOCACHE="$work/cache-go" "$work/root-go/bin/go" build -o "$work/bins/$name-go" "misc/gopp/suite/$name.go"
  GOCACHE="$work/cache-gopp" "$work/root-gopp/bin/go" build -o "$work/bins/$name-gopp" "misc/gopp/suite/$name.go"
  rustc -O "misc/gopp/suite/$name.rs" -o "$work/bins/$name-rust"
  g++ -O3 -std=c++20 "misc/gopp/suite/$name.cpp" -o "$work/bins/$name-cpp"
done

GOCACHE="$work/cache-go" "$work/root-go/bin/go" build -o "$work/bins/server-go" misc/gopp/p99/server.go
GOCACHE="$work/cache-gopp" "$work/root-gopp/bin/go" build -o "$work/bins/server-gopp" misc/gopp/p99/server.go
rustc -O misc/gopp/p99/server.rs -o "$work/bins/server-rust"
g++ -O3 -std=c++20 misc/gopp/p99/server.cpp -o "$work/bins/server-cpp"

cpu=$(python3 -c 'import os; print(min(os.sched_getaffinity(0)))')
python3 misc/gopp/quality_gate.py "$work/bins" "$work/root-go/bin/go" "$work/root-gopp/bin/go" "$cpu" > misc/gopp/quality.json
