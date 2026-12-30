"""Go++ quality gates: compile time, peak RSS, heap allocations, and HTTP P99."""
import json
import os
from pathlib import Path
import socket
from statistics import median
import subprocess
import sys
import tempfile
import time

COMPILE_LIMIT = 1.10
RSS_LIMIT = 1.05
RSS_FLOOR_KIB = 256
P99_LIMIT = 1.05
EXPECTED_BODY = b'{"status":"ok","service":"gopp","value":42}'


def check_compile_ratio(stock_s, gopp_s):
    ratio = gopp_s / stock_s
    return {"stock_s": stock_s, "gopp_s": gopp_s, "ratio": ratio,
            "status": "PASS" if ratio <= COMPILE_LIMIT else "FAIL"}


def check_rss_ratio(stock_kib, gopp_kib):
    limit_kib = max(stock_kib * RSS_LIMIT, stock_kib + RSS_FLOOR_KIB)
    ratio = gopp_kib / stock_kib if stock_kib > 0 else 1.0
    return {"stock_kib": stock_kib, "gopp_kib": gopp_kib, "ratio": ratio,
            "status": "PASS" if gopp_kib <= limit_kib else "FAIL"}


def check_allocs(stock_map, gopp_map):
    results = {}
    overall = "PASS"
    for name, (sm, sb) in stock_map.items():
        gm, gb = gopp_map[name]
        ok = (gm <= sm) and (gb <= int(sb * 1.01) + 64)
        status = "PASS" if ok else "FAIL"
        if status == "FAIL":
            overall = "FAIL"
        results[name] = {
            "stock_mallocs": sm, "gopp_mallocs": gm,
            "stock_bytes": sb, "gopp_bytes": gb,
            "status": status,
        }
    return results, overall


def check_p99_ratio(stock_us, gopp_us):
    ratio = gopp_us / stock_us
    return {"stock_us": stock_us, "gopp_us": gopp_us, "ratio": ratio,
            "status": "PASS" if ratio <= P99_LIMIT else "FAIL"}


def measure_compile(go_bin, pkgs, pairs=5):
    stock_times = []
    gopp_times = []
    stock_go, gopp_go = go_bin
    for i in range(pairs):
        order = [("stock", stock_go), ("gopp", gopp_go)] if i % 2 == 0 else [("gopp", gopp_go), ("stock", stock_go)]
        for label, binary in order:
            with tempfile.TemporaryDirectory() as cache:
                env = os.environ.copy()
                env["GOCACHE"] = cache
                env["GOMAXPROCS"] = "1"
                t0 = time.perf_counter()
                subprocess.check_call([binary, "build", "-o", os.path.join(cache, "out")] + pkgs,
                                      env=env, stdout=subprocess.DEVNULL)
                dt = time.perf_counter() - t0
            if label == "stock":
                stock_times.append(dt)
            else:
                gopp_times.append(dt)
    res = check_compile_ratio(median(stock_times), median(gopp_times))
    res["stock_samples_s"] = stock_times
    res["gopp_samples_s"] = gopp_times
    return res


def run_peak_rss_kib(cmd, rusage_bin=None):
    if rusage_bin and Path(rusage_bin).exists():
        out = subprocess.check_output([str(rusage_bin)] + cmd, text=True, timeout=60).strip()
        return int(out), ""
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    _, status, rusage = os.wait4(p.pid, 0)
    out = p.stdout.read().decode()
    err = p.stderr.read().decode()
    p.stdout.close()
    p.stderr.close()
    if status != 0:
        raise RuntimeError(f"{cmd} failed ({status}): {err}")
    rss = rusage.ru_maxrss
    # On macOS ru_maxrss is in bytes; on Linux it is in KiB.
    if sys.platform == "darwin":
        rss = rss // 1024
    return rss, out.strip()


def parse_alloc_output(text):
    out = {}
    for line in text.strip().splitlines():
        name, mallocs, total_bytes = line.split()
        out[name] = (int(mallocs), int(total_bytes))
    return out


def bench_http_server(binary, requests=1000, warmup=200):
    env = os.environ.copy()
    env["GOMAXPROCS"] = "1"
    proc = subprocess.Popen([binary], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env)
    try:
        addr_line = proc.stdout.readline().strip()
        host, port_s = addr_line.rsplit(":", 1)
        port = int(port_s)
        sock = socket.create_connection((host, port), timeout=5)
        sock.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        req = b"GET /health HTTP/1.1\r\nHost: localhost\r\nConnection: keep-alive\r\n\r\n"

        def one_req():
            t0 = time.perf_counter_ns()
            sock.sendall(req)
            buf = b""
            while b"\r\n\r\n" not in buf:
                chunk = sock.recv(4096)
                if not chunk:
                    raise RuntimeError(f"{binary} closed connection early")
                buf += chunk
            head, body = buf.split(b"\r\n\r\n", 1)
            while len(body) < len(EXPECTED_BODY):
                chunk = sock.recv(4096)
                if not chunk:
                    raise RuntimeError(f"{binary} truncated body")
                body += chunk
            dt_ns = time.perf_counter_ns() - t0
            if body[:len(EXPECTED_BODY)] != EXPECTED_BODY:
                raise ValueError(f"{binary} bad body: {body!r}")
            return dt_ns

        for _ in range(warmup):
            one_req()
        t_start = time.perf_counter()
        lat_ns = [one_req() for _ in range(requests)]
        total_s = time.perf_counter() - t_start
        sock.close()
        lat_ns.sort()
        p50_us = lat_ns[len(lat_ns) // 2] / 1000.0
        p99_us = lat_ns[int(len(lat_ns) * 0.99)] / 1000.0
        rps = requests / total_s
        return {"p50_us": p50_us, "p99_us": p99_us, "rps": rps}
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=3)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def main():
    work = Path(sys.argv[1])
    stock_go = sys.argv[2]
    gopp_go = sys.argv[3]
    cpu = int(sys.argv[4])
    if hasattr(os, "sched_setaffinity"):
        os.sched_setaffinity(0, {cpu})
    os.environ["GOMAXPROCS"] = "1"

    failures = []
    report = {"cpu": cpu}

    # 1. Compile time gate (same-revision Stock Go vs Go++)
    compile_pkgs = ["misc/gopp/suite/nbody.go"]
    comp = measure_compile((stock_go, gopp_go), compile_pkgs, pairs=5)
    report["compile_time"] = comp
    if comp["status"] != "PASS":
        failures.append("compile_time")
    print(f"compile_time: stock={comp['stock_s']:.3f}s gopp={comp['gopp_s']:.3f}s "
          f"ratio={comp['ratio']:.3f}/{comp['status']}", file=sys.stderr, flush=True)

    # 2. Peak RSS gate (Go, Go++, Rust, C++ on binarytrees & jsonparse)
    rusage_bin = work / "rusage_exec"
    rss_report = {}
    for name, arg in (("binarytrees", "14"), ("jsonparse", "5000")):
        rss_vals = {}
        for label in ("go", "gopp", "rust", "cpp"):
            samples = [run_peak_rss_kib([str(work / f"{name}-{label}"), arg], rusage_bin)[0] for _ in range(3)]
            rss_vals[label] = int(median(samples))
        chk = check_rss_ratio(rss_vals["go"], rss_vals["gopp"])
        chk["rust_kib"] = rss_vals["rust"]
        chk["cpp_kib"] = rss_vals["cpp"]
        rss_report[name] = chk
        if chk["status"] != "PASS":
            failures.append(f"rss:{name}")
        print(f"peak_rss({name}): go={rss_vals['go']}KiB gopp={rss_vals['gopp']}KiB "
              f"rust={rss_vals['rust']}KiB cpp={rss_vals['cpp']}KiB "
              f"ratio={chk['ratio']:.3f}/{chk['status']}", file=sys.stderr, flush=True)
    report["peak_rss"] = rss_report

    # 3. Heap allocation gate (Stock Go vs Go++)
    stock_alloc = parse_alloc_output(subprocess.check_output([str(work / "alloc-go")], text=True))
    gopp_alloc = parse_alloc_output(subprocess.check_output([str(work / "alloc-gopp")], text=True))
    alloc_res, alloc_status = check_allocs(stock_alloc, gopp_alloc)
    report["heap_allocs"] = {"status": alloc_status, "kernels": alloc_res}
    if alloc_status != "PASS":
        failures.append("heap_allocs")
    for k, v in alloc_res.items():
        print(f"heap_alloc({k}): mallocs {v['stock_mallocs']}->{v['gopp_mallocs']} "
              f"bytes {v['stock_bytes']}->{v['gopp_bytes']} {v['status']}", file=sys.stderr, flush=True)

    # 4. HTTP/JSON P99 latency 3-language benchmark (5 matched blocks)
    p99_samples = {label: [] for label in ("go", "gopp", "rust", "cpp")}
    p50_samples = {label: [] for label in ("go", "gopp", "rust", "cpp")}
    rps_samples = {label: [] for label in ("go", "gopp", "rust", "cpp")}
    labels = ["go", "gopp", "rust", "cpp"]
    for block in range(5):
        order = labels[block % 4:] + labels[:block % 4]
        for label in order:
            r = bench_http_server(str(work / f"server-{label}"), requests=1000, warmup=200)
            p50_samples[label].append(r["p50_us"])
            p99_samples[label].append(r["p99_us"])
            rps_samples[label].append(r["rps"])
    p99_med = {l: median(p99_samples[l]) for l in labels}
    p50_med = {l: median(p50_samples[l]) for l in labels}
    rps_med = {l: median(rps_samples[l]) for l in labels}
    p99_chk = check_p99_ratio(p99_med["go"], p99_med["gopp"])
    p99_chk["p50_us"] = p50_med
    p99_chk["p99_us"] = p99_med
    p99_chk["rps"] = rps_med
    report["http_p99"] = p99_chk
    if p99_chk["status"] != "PASS":
        failures.append("http_p99")
    print(f"http_p99: go={p99_med['go']:.1f}us gopp={p99_med['gopp']:.1f}us "
          f"rust={p99_med['rust']:.1f}us cpp={p99_med['cpp']:.1f}us | "
          f"vs_go={p99_chk['ratio']:.3f}/{p99_chk['status']}", file=sys.stderr, flush=True)

    summary_path = os.getenv("GITHUB_STEP_SUMMARY")
    if summary_path:
        lines = [
            "### Go++ Quality & Safety Gates",
            "",
            f"- **Compile Time (<= 1.10x)**: Stock `{comp['stock_s']:.3f}s` vs Go++ `{comp['gopp_s']:.3f}s` (**{comp['ratio']:.3f}x**, `{comp['status']}`)",
            f"- **Heap Allocations (no increase)**: `{alloc_status}`",
            "",
            "| Metric | Stock Go | **Go++** | Rust | C++ | Go++/Go | Status |",
            "|---|---:|---:|---:|---:|---:|---|",
            f"| Peak RSS (`binarytrees`) | {rss_report['binarytrees']['stock_kib']} KiB | **{rss_report['binarytrees']['gopp_kib']} KiB** | {rss_report['binarytrees']['rust_kib']} KiB | {rss_report['binarytrees']['cpp_kib']} KiB | {rss_report['binarytrees']['ratio']:.3f}x | {rss_report['binarytrees']['status']} |",
            f"| Peak RSS (`jsonparse`) | {rss_report['jsonparse']['stock_kib']} KiB | **{rss_report['jsonparse']['gopp_kib']} KiB** | {rss_report['jsonparse']['rust_kib']} KiB | {rss_report['jsonparse']['cpp_kib']} KiB | {rss_report['jsonparse']['ratio']:.3f}x | {rss_report['jsonparse']['status']} |",
            f"| HTTP/JSON P99 Latency | {p99_med['go']:.1f} us | **{p99_med['gopp']:.1f} us** | {p99_med['rust']:.1f} us | {p99_med['cpp']:.1f} us | {p99_chk['ratio']:.3f}x | {p99_chk['status']} |",
            f"| HTTP/JSON P50 Latency | {p50_med['go']:.1f} us | **{p50_med['gopp']:.1f} us** | {p50_med['rust']:.1f} us | {p50_med['cpp']:.1f} us | — | info |",
        ]
        with open(summary_path, "a", encoding="utf-8") as f:
            f.write("\n".join(lines) + "\n")

    print(json.dumps(report))
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
