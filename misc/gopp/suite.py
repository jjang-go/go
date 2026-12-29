"""Run standard 3-language benchmarks (Go++ vs Rust vs C++ + Stock Go)."""
import json
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys

BENCHMARKS = [
    ("nbody", "500000"),
    ("binarytrees", "14"),
    ("spectralnorm", "500"),
    ("fannkuch", "9"),
    ("jsonparse", "5000"),
]
LABELS = ["go", "gopp", "rust", "cpp"]
LIMIT = 1.05
SAMPLES = 12


def classify(values):
    if len(values) != SAMPLES:
        raise ValueError(f"expected {SAMPLES} matched samples")
    ordered = sorted(values)
    lo, hi = ordered[2], ordered[9]
    return {
        "median": median(values),
        "interval": [lo, hi],
        "status": "FAIL" if lo > LIMIT else "PASS" if hi <= LIMIT else "REVIEW",
    }


def evaluate(samples):
    ratios = {}
    for i in (0, 2, 3):
        ratios[LABELS[i]] = classify([row[1] / row[i] for row in samples])
    return ratios


def measure(binary, arg):
    out = subprocess.check_output([binary, arg], text=True, timeout=60).strip()
    parts = out.split()
    if len(parts) != 2:
        raise ValueError(f"{binary} unexpected output: {out!r}")
    elapsed = int(parts[0])
    if elapsed <= 0:
        raise ValueError(f"{binary} non-positive elapsed time: {elapsed}")
    return elapsed, parts[1]


def main():
    bin_dir = Path(sys.argv[1])
    cpu = int(sys.argv[2])
    os.sched_setaffinity(0, {cpu})
    os.environ["GOMAXPROCS"] = "1"

    rng = random.Random(29)
    report = {
        "cpu": cpu,
        "labels": LABELS,
        "samples": SAMPLES,
        "limit": LIMIT,
        "revisions": {k: os.getenv(k) for k in ("STOCK", "CANDIDATE")},
        "benchmarks": {},
    }
    go_statuses = set()
    md_lines = [
        "### Go++ Standard Benchmark Scoreboard (Go++ vs Rust vs C++ + Stock Go)",
        "",
        "| Benchmark | Stock Go (ms) | **Go++ (ms)** | Rust (ms) | C++ (ms) | Go++/Go | Go++/Rust | Go++/C++ |",
        "|---|---:|---:|---:|---:|---:|---:|---:|",
    ]

    for name, arg in BENCHMARKS:
        binaries = [str(bin_dir / f"{name}-{label}") for label in LABELS]
        expected = None
        for b in binaries:
            _, checksum = measure(b, arg)
            if expected is None:
                expected = checksum
            elif checksum != expected:
                raise ValueError(
                    f"{name}: checksum mismatch for {b}: got {checksum!r}, want {expected!r}"
                )

        # Balanced Williams design: 4x3 = 12 blocks.
        orders = [[(j + k) % 4 for j in (0, 1, 3, 2)] for k in range(4)] * 3
        rng.shuffle(orders)
        samples = []
        for order in orders:
            row = [0] * 4
            for i in order:
                elapsed, checksum = measure(binaries[i], arg)
                if checksum != expected:
                    raise ValueError(f"{name}: unstable checksum {checksum!r} != {expected!r}")
                row[i] = elapsed
            samples.append(row)

        ratios = evaluate(samples)
        medians_ms = [median(col) / 1e6 for col in zip(*samples)]
        report["benchmarks"][name] = {
            "arg": arg,
            "checksum": expected,
            "median_ms": medians_ms,
            "ratios": ratios,
            "orders": orders,
            "samples_ns": samples,
        }
        go_statuses.add(ratios["go"]["status"])
        print(
            f"{name:12s} "
            f"go={medians_ms[0]:7.2f}ms gopp={medians_ms[1]:7.2f}ms "
            f"rust={medians_ms[2]:7.2f}ms cpp={medians_ms[3]:7.2f}ms | "
            f"vs_go={ratios['go']['median']:.3f}/{ratios['go']['status']} "
            f"vs_rust={ratios['rust']['median']:.3f} "
            f"vs_cpp={ratios['cpp']['median']:.3f}",
            file=sys.stderr,
            flush=True,
        )
        md_lines.append(
            f"| `{name}` | {medians_ms[0]:.2f} | **{medians_ms[1]:.2f}** | "
            f"{medians_ms[2]:.2f} | {medians_ms[3]:.2f} | "
            f"{ratios['go']['median']:.3f} ({ratios['go']['status']}) | "
            f"{ratios['rust']['median']:.3f}x | {ratios['cpp']['median']:.3f}x |"
        )

    summary_path = os.getenv("GITHUB_STEP_SUMMARY")
    if summary_path:
        with open(summary_path, "a", encoding="utf-8") as f:
            f.write("\n".join(md_lines) + "\n")

    print(json.dumps(report))
    return 1 if "FAIL" in go_statuses else 2 if "REVIEW" in go_statuses else 0


if __name__ == "__main__":
    sys.exit(main())
