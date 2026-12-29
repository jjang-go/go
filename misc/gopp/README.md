# Go++ performance review

Git Flow: master tracks releases, develop integrates reviewed features.
Branch feature/* from develop and target develop in a PR. Cut release/*
from develop. Branch hotfix/* from master. Merge releases and fixes into
master and back into develop. This is a review convention, not branch protection.

## Linux amd64 byte sum

Use two Go toolchains built from the same upstream revision, differing only
by the candidate patch. Record CPU, kernel, revision and flags. Use an idle,
dedicated host with a stable power policy for release decisions. CPU affinity
does not reserve the core. Do not compare across different runners.

From this directory, set STOCK_GO and PLUS_GO to absolute Go executable paths
and CPU to an allowed logical CPU. Use a fresh cache for each build.
For the original prototype verify main.sum calls runtime.goPPByteSum only
in the candidate using go tool objdump before timing.

    unset GOROOT GOFLAGS GOEXPERIMENT
    export GOAMD64=v1 GOTOOLCHAIN=local
    work=$(mktemp -d)
    GOCACHE="$work/a" "$STOCK_GO" build -o "$work/stock" bench.go
    GOCACHE="$work/b" "$PLUS_GO" build -o "$work/plus" bench.go
    python3 gate.py "$work/stock" "$work/plus" "$CPU" > "$work/run.json"

Compare candidate / stock elapsed times on repeated reads of the same
buffer, floor(256 MiB / size) iterations. Check correctness, warm up once
per executable and size, then measure 20 pairs (10 AB, 10 BA in shuffled
order). Keep every sample. Record the JSON as a review artifact. The interval
uses order statistics 6 and 15 per size; coverage assumes independent pairs
and is not a simultaneous guarantee across sizes.

Provisional budget per size: upper endpoint <= 1.05 passes, lower endpoint
> 1.05 fails. Overlap means review on an isolated host. Any error or nonzero
exit blocks approval under this policy. Do not rerun until green. Report all
runs and investigate environmental noise or implementation regressions.
The budget limits regressions. Separately require evidence of improvement
for the target sizes. Rust comparisons are a separate goal.
This is a manual check for one kernel, not CI enforcement or a release suite.
