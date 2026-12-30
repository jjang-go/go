"""Compare each candidate to stock Go, previous Go++, Rust, and C++."""
import hashlib
import json
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys

SIZES = [*range(1, 33), 63, 64, 65, 4096, 1048576]
LIMIT = 1.05
LABELS = ["go", "previous", "candidate", "rust", "cpp"]
GATED = ("go", "previous", "rust", "cpp")


def classify(values):
    if len(values) != 20:
        raise ValueError("expected 20 matched samples")
    ordered = sorted(values)
    lo, hi = ordered[5], ordered[14]
    return {"median": median(values), "interval": [lo, hi],
            "status": "FAIL" if lo > LIMIT else "PASS" if hi <= LIMIT else "REVIEW"}


def measure(binary, size, expected):
    result = subprocess.check_output([binary, str(size)], text=True, timeout=30)
    elapsed, checksum = map(int, result.split())
    if elapsed <= 0 or checksum != expected:
        raise ValueError(f"{binary} incorrect result at {size} bytes")
    return elapsed


def evaluate(samples):
    ratios = {}
    for i in (0, 1, 3, 4):
        ratios[LABELS[i]] = classify([row[2] / row[i] for row in samples])
    return ratios


def main():
    stock, previous, candidate, rust, cpp, cpu = sys.argv[1:]
    os.sched_setaffinity(0, {int(cpu)})
    os.environ["GOMAXPROCS"] = "1"
    binaries = [stock, previous, candidate, rust, cpp]
    hashes = [hashlib.sha256(Path(p).read_bytes()).hexdigest() for p in binaries]
    if len(set(hashes)) != 5:
        raise ValueError("identical executables")
    for binary in binaries[:3]:
        if subprocess.check_output([binary], timeout=120).strip() != b"PASS":
            raise ValueError("correctness check failed")
    report = dict(cpu=int(cpu), labels=LABELS, gated=list(GATED), sha256=hashes,
                  limit=LIMIT, sizes={},
                  revisions={k: os.getenv(k) for k in ("STOCK", "PREVIOUS", "CANDIDATE")})
    rng = random.Random(17)
    statuses = set()
    for size in SIZES:
        iters = min(2000000, 67108864 // size)
        expected = sum((i * 37 + 11) % 256 for i in range(size)) * iters
        for binary in binaries:
            measure(binary, size, expected)
        # Balanced order design: forward and reverse cyclic shifts of 5 binaries
        # repeated twice (20 blocks), so each binary appears equally often in
        # every position and precedes/follows every other binary symmetrically.
        base_orders = (
            [[(j + k) % 5 for j in range(5)] for k in range(5)] +
            [[(4 - j + k) % 5 for j in range(5)] for k in range(5)]
        )
        orders = base_orders * 2
        rng.shuffle(orders)
        samples = []
        for order in orders:
            row = [0] * 5
            for i in order:
                row[i] = measure(binaries[i], size, expected)
            samples.append(row)
        ratios = evaluate(samples)
        times = [median(x) / iters for x in zip(*samples)]
        report["sizes"][size] = dict(iterations=iters, median_ns_per_call=times,
                                     ratios=ratios, orders=orders, samples_ns=samples)
        statuses.update(ratios[key]["status"] for key in GATED)
        print(size, [round(t, 3) for t in times],
              *(f"{k}={v['median']:.3f}/{v['status']}" for k, v in ratios.items()),
              file=sys.stderr, flush=True)
    print(json.dumps(report))
    return 1 if "FAIL" in statuses else 2 if "REVIEW" in statuses else 0


if __name__ == "__main__":
    sys.exit(main())
