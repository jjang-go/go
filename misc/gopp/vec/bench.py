import sys
import time
import numpy as np

op = sys.argv[1]
n = int(sys.argv[2])
iters = max(10, 4194304 // n)

if op in ("vadd", "vmul"):
    idx = np.arange(n, dtype=np.int64)
    a = ((idx * 17 + 3) % 1024).astype(np.float64) * 0.25
    b = ((idx * 31 + 7) % 1024).astype(np.float64) * 0.125
    c = np.zeros(n, dtype=np.float64)
    fn = np.add if op == "vadd" else np.multiply
    t0 = time.perf_counter_ns()
    sink = 0.0
    for it in range(iters):
        fn(a, b, out=c)
        sink += float(c[it % n])
    elapsed = time.perf_counter_ns() - t0
    print(f"{elapsed} {sink:.6f}")
elif op == "sumi64":
    idx = np.arange(n, dtype=np.int64)
    a = ((idx * 37 + 11) % 10000) - 5000
    t0 = time.perf_counter_ns()
    sink = 0
    for _ in range(iters):
        sink += int(np.sum(a))
    elapsed = time.perf_counter_ns() - t0
    print(f"{elapsed} {sink}")
else:
    sys.exit(1)
