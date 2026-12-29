"""Linux byte-sum regression check. Usage: python3 gate.py STOCK PLUS CPU RUST [OLD ...] > run.json
Use the Go benchmark in this directory, built with isolated caches.
Exit 0: within budget, 1: regression, 2: inconclusive. Errors also block.
"""
import hashlib
import json
import os
import random
import statistics
import subprocess
import sys
from pathlib import Path

SIZES = (32, 63, 64, 65, 4096, 1048576)
LIMIT = 1.05
PAIRS = 20


def classify(ratios):
    # Exact distribution-free interval for the median of 20 independent
    # continuous paired ratios. Coverage 95.86% per size, not family-wise.
    if len(ratios) != PAIRS:
        raise ValueError("need exactly 20 pairs")
    ordered = sorted(ratios)
    lo, hi = ordered[5], ordered[14]
    status = "FAIL" if lo > LIMIT else "PASS" if hi <= LIMIT else "REVIEW"
    return status, [lo, hi]


def sample(binary, size, expected):
    result = subprocess.check_output([binary, str(size)], timeout=30, text=True)
    elapsed, checksum = map(int, result.split())
    if elapsed <= 0 or checksum != expected:
        raise ValueError(f"invalid benchmark result at {size} bytes")
    return elapsed


def main():
    stock, plus, cpu, rust, *others = sys.argv[1:]
    os.sched_setaffinity(0, {int(cpu)})
    os.environ["GOMAXPROCS"] = "1"
    binaries = [stock, plus, rust, *others]
    hashes = [hashlib.sha256(Path(p).read_bytes()).hexdigest() for p in binaries]
    if hashes[0] == hashes[1]:
        raise ValueError("identical binaries: check build caches")
    for binary in binaries[:2] + others:
        if subprocess.check_output([binary], timeout=120).strip() != b"PASS":
            raise ValueError("correctness check failed")
    report = dict(labels=["Go", "Go++", "Rust"] + [Path(p).name for p in others], cpu=int(cpu), sha256=hashes, limit=LIMIT, sizes={})
    rng = random.Random(17)
    statuses = set()
    for size in SIZES:
        expected = sum((i*37+11) % 256 for i in range(size)) * (268435456 // size)
        for binary in binaries:
            sample(binary, size, expected)
        orders = [0, 1] * (PAIRS // 2)
        rng.shuffle(orders)
        pairs = []
        for first in orders:
            times = [0] * len(binaries)
            extra = list(range(2, len(binaries)))
            rng.shuffle(extra)
            where = rng.randrange(len(extra)+1)
            order = extra[:where] + [first, 1-first] + extra[where:]
            for idx in order:
                times[idx] = sample(binaries[idx], size, expected)
            pairs.append(times)
        ratios = [p/s for s, p, *_ in pairs]
        status, interval = classify(ratios)
        statuses.add(status)
        report["sizes"][size] = dict(status=status, median=statistics.median(ratios),
                                     interval=interval, first=orders, ns=pairs,
                                     median_ms=[statistics.median(v)/1e6 for v in zip(*pairs)])
        print(size, report["sizes"][size]["median_ms"], status, round(statistics.median(ratios), 3), interval,
              file=sys.stderr, flush=True)
    print(json.dumps(report, indent=2))
    return 1 if "FAIL" in statuses else 2 if "REVIEW" in statuses else 0


if __name__ == "__main__":
    sys.exit(main())
