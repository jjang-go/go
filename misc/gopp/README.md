# Go++ byte sum (Linux/amd64)

Build the fork normally with src/make.bash. No source patch, new language
keyword or opt-in flag. See src/cmd/compile/internal/walk/range.go and
src/runtime/gopp_amd64.{go,s}. A narrow uint64 reduction on []byte can use
a runtime helper. A whole-function, zero-initialized reduction can tail-call
it. For 0–3 bytes the compiler emits direct returns in eligible functions. -N and instrumented builds retain ordinary range lowering.

Run bash misc/gopp/ci.sh in a full Git checkout of this branch with Rust
1.101.0, g++, Python 3, curl, Bash, GNU utilities and a C linker. The CI script
uses the verified Go 1.27.5 archive only to bootstrap the pinned upstream
Go development revision. It builds three compilers from Git source trees
and checks the stock, CALL and JMP code paths. Candidate is committed HEAD.
Review the two pins in ci.sh when merging a release. Keep the previous
source commit reachable (merge with history; don't squash away the baseline).

- Stock d8a24c1c9c55: upstream revision at the fork base.
- Previous 967fc7b39172: v0.2 port to that same revision, including support
  for compiler-promoted return slots. This is not the old 1.27.5 binary.
- Rust -O and C++ (g++ -O3 -std=c++20) are gated alongside Stock and Previous Go++.

Each size from 1 through 32, plus 63/64/65, 4096 and 1048576 bytes, gets a
warmup and 20 timed blocks on one allowed CPU. Balanced orders alternate
which implementation runs first. Each sample repeats reads of one buffer
min(2 million, floor(64 MiB / size)) times. Validate checksums and save
all times, binary hashes, revisions and orders in run.json. The changed
iteration count means old total milliseconds are not directly comparable.

Compare candidate time to Stock Go, Previous Go++, Rust, and C++ within each
block. Bounds are the 6th and 15th sorted ratios (about 95.86% coverage for an
independent continuous sample, per comparison only). Upper <= 1.05 passes,
lower > 1.05 fails; overlap requires review. FAIL and REVIEW against any of
Go, Previous Go++, Rust, or C++ fail CI. Hosted runners can be noisy.
This is a single-kernel test, not a general language performance guarantee.
The Actions check does not itself configure required branch protection.
