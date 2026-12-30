"""4-language vector benchmark: Go++ vs Rust vs C++ vs Python(NumPy) + Stock Go."""
import json
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys

CASES = [
    ("vadd", 64),
    ("vadd", 1024),
    ("vadd", 16384),
    ("vadd", 262144),
    ("vmul", 64),
    ("vmul", 1024),
    ("vmul", 16384),
    ("vmul", 262144),
    ("sumi64", 64),
    ("sumi64", 1024),
    ("sumi64", 16384),
    ("sumi64", 262144),
]
LABELS = ["go", "gopp", "rust", "cpp", "numpy"]
LIMIT = 1.05
SAMPLES = 10


def measure(cmd):
    env = os.environ.copy()
    env["GOMAXPROCS"] = "1"
    env["OMP_NUM_THREADS"] = "1"
    env["OPENBLAS_NUM_THREADS"] = "1"
    env["MKL_NUM_THREADS"] = "1"
    out = subprocess.check_output(cmd, text=True, timeout=60, env=env).strip()
    parts = out.split()
    if len(parts) != 2:
        raise ValueError(f"{cmd} unexpected output: {out!r}")
    elapsed = int(parts[0])
    if elapsed <= 0:
        raise ValueError(f"{cmd} non-positive elapsed time: {elapsed}")
    return elapsed, parts[1]


def main():
    bin_dir = Path(sys.argv[1])
    py_script = sys.argv[2]
    cpu = int(sys.argv[3])
    if hasattr(os, "sched_setaffinity"):
        os.sched_setaffinity(0, {cpu})
    os.environ["GOMAXPROCS"] = "1"

    rng = random.Random(31)
    report = {"cpu": cpu, "labels": LABELS, "samples": SAMPLES, "cases": {}}
    failed = False

    md_lines = [
        "### Go++ Vector SIMD Scoreboard (Go++ vs Rust vs C++ vs Python/NumPy + Stock Go)",
        "",
        "| Kernel | Size | Stock Go (ms) | **Go++ (ms)** | Rust (ms) | C++ (ms) | Python/NumPy (ms) | Go++/Go | Go++/Rust | Go++/C++ | Go++/NumPy |",
        "|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|",
    ]

    for op, n in CASES:
        cmds = [
            [str(bin_dir / "vec-go"), op, str(n)],
            [str(bin_dir / "vec-gopp"), op, str(n)],
            [str(bin_dir / "vec-rust"), op, str(n)],
            [str(bin_dir / "vec-cpp"), op, str(n)],
            [sys.executable, py_script, op, str(n)],
        ]
        # Warmup + exact checksum verification across all 5 implementations
        expected = None
        for cmd in cmds:
            _, checksum = measure(cmd)
            if expected is None:
                expected = checksum
            elif checksum != expected:
                raise ValueError(f"{op}/{n}: checksum mismatch for {cmd}: {checksum!r} != {expected!r}")

        # Balanced cyclic orderings (5 forward + 5 reverse = 10 matched blocks)
        orders = (
            [[(j + k) % 5 for j in range(5)] for k in range(5)] +
            [[(4 - j + k) % 5 for j in range(5)] for k in range(5)]
        )
        rng.shuffle(orders)
        samples = []
        for order in orders:
            row = [0] * 5
            for i in order:
                elapsed, checksum = measure(cmds[i])
                if checksum != expected:
                    raise ValueError(f"{op}/{n}: unstable checksum")
                row[i] = elapsed
            samples.append(row)

        med_ms = [median(col) / 1e6 for col in zip(*samples)]
        ratios = {
            "go": median([row[1] / row[0] for row in samples]),
            "rust": median([row[1] / row[2] for row in samples]),
            "cpp": median([row[1] / row[3] for row in samples]),
            "numpy": median([row[1] / row[4] for row in samples]),
        }
        status = "PASS" if ratios["go"] <= LIMIT else "FAIL"
        if status == "FAIL":
            failed = True

        key = f"{op}_{n}"
        report["cases"][key] = {
            "op": op, "size": n, "checksum": expected,
            "median_ms": med_ms, "ratios": ratios, "status": status,
        }
        print(
            f"{op:6s} n={n:6d} | "
            f"go={med_ms[0]:6.2f}ms gopp={med_ms[1]:6.2f}ms rust={med_ms[2]:6.2f}ms "
            f"cpp={med_ms[3]:6.2f}ms numpy={med_ms[4]:6.2f}ms | "
            f"vs_go={ratios['go']:.3f}/{status} vs_rust={ratios['rust']:.3f} "
            f"vs_cpp={ratios['cpp']:.3f} vs_numpy={ratios['numpy']:.3f}",
            file=sys.stderr, flush=True,
        )
        md_lines.append(
            f"| `{op}` | {n} | {med_ms[0]:.2f} | **{med_ms[1]:.2f}** | "
            f"{med_ms[2]:.2f} | {med_ms[3]:.2f} | {med_ms[4]:.2f} | "
            f"{ratios['go']:.3f}x ({status}) | {ratios['rust']:.3f}x | "
            f"{ratios['cpp']:.3f}x | {ratios['numpy']:.3f}x |"
        )

    summary_path = os.getenv("GITHUB_STEP_SUMMARY")
    if summary_path:
        with open(summary_path, "a", encoding="utf-8") as f:
            f.write("\n".join(md_lines) + "\n")

    print(json.dumps(report))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
