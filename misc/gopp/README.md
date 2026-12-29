# Go++ byte sum experiment

Git Flow uses feature/* PRs into develop. Cut release/* from develop and
hotfix/* from master. Merge releases and fixes into master and back into
develop. No branch protection is configured by this experiment.

## Reproduce on Linux amd64

Run `bash misc/gopp/ci.sh` from the checkout with Bash, Python 3, curl,
GNU coreutils, patch, tar, a linker and rustc 1.101.0. Use GO_ARCHIVE to
supply an absolute path to an existing go1.27.5.linux-amd64.tar.gz.
The script checks the SHA256 and uses temporary, isolated toolchains and
build caches. It writes misc/gopp/run.json. CI uploads that file for 14 days.

The candidate is the pinned Go 1.27.5 distribution plus gopp.patch, not
the repository's moving src/ tree. Changes outside this fixture do not
enter the candidate. The compiler matches a narrow loop on a byte slice
with a new range variable and a local uint64 accumulator. Instrumented
builds and -N keep the ordinary loop. The runtime uses SSE2 for chunks
up to 64 KiB. No new Go keywords or flags are required.

The workflow checks pull requests targeting develop, master and release/*
and pushes to develop, master, release/* or hotfix/*. Both regression and
inconclusive results return a nonzero status. Branch protection is a
separate setting. A hosted runner is not an isolated release benchmark.

## Method

Go and Go++ run correctness checks for unaligned inputs, boundaries, nil,
wraparound and reused loop variables. Verify the candidate call site and
checksum every timed run, including Rust (-O). Use one allowed logical CPU
and GOMAXPROCS=1. Repeat reads of the same buffer floor(256 MiB / size)
times per sample. The program times only the loop. Each size gets one
warm-up per binary and 20 pairs with 10 AB and 10 BA in shuffled order.
Rust and any optional historical executables are interleaved outside
each adjacent pair. Input order for standalone runs:

    python3 gate.py ./stock ./candidate CPU ./rust [./historical ...] > run.json

The ratio is candidate elapsed time / stock Go elapsed time for each pair.
Use sorted ratios 6 and 15 (1-based) as the interval for the median.
Coverage is about 95.86% per size for independent continuous observations.
It does not cover all sizes jointly. PASS requires the upper bound <= 1.05.
FAIL means the lower bound exceeds 1.05. REVIEW means the interval overlaps
the limit. Errors also fail the job. Do not discard outliers or rerun until
green. The test measures one byte-sum kernel. It does not guarantee parity
with Rust, preservation of every prior gain or general compiler correctness.
