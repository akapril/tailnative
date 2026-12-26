#!/usr/bin/env python3
"""Reproducible macOS benchmark for TailNative vs WKWebView baseline.

Sums BOTH metrics across the host process AND any WebKit XPC helper processes
belonging to the host's launchd domain (WebContent, GPU, Networking):
  - phys_footprint (matches macOS Activity Monitor "Memory")
  - ps RSS (includes read-only shared system framework pages)
"""
import json
import math
import os
import re
import subprocess
import sys
import time


def launch_and_time(bin_path, args):
    t0 = time.perf_counter()
    p = subprocess.Popen(
        [bin_path, "--bench", *args],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    line = p.stdout.readline().strip()
    dt_ms = (time.perf_counter() - t0) * 1000.0
    if not line.startswith("READY"):
        err = p.stderr.read()
        p.kill()
        raise RuntimeError(f"{bin_path} failed: {line!r} stderr={err!r}")
    return p, dt_ms


def close_proc(p):
    try:
        p.stdin.write("quit\n")
        p.stdin.flush()
    except Exception:
        pass
    try:
        p.wait(timeout=3)
    except subprocess.TimeoutExpired:
        p.kill()
        p.wait()


def helper_pids(pid):
    """Find WebKit XPC services owned by pid/<pid> via launchctl print."""
    r = subprocess.run(
        ["launchctl", "print", f"pid/{pid}"],
        capture_output=True,
        text=True,
    )
    if r.returncode != 0:
        return []
    found = []
    for line in r.stdout.splitlines():
        if "com.apple.WebKit." in line:
            m = re.search(r"^\s*(\d+)\s+", line)
            if m:
                hp = int(m.group(1))
                if hp != pid:
                    found.append(hp)
    return sorted(set(found))


def rss_mib(pid):
    r = subprocess.run(["ps", "-o", "rss=", "-p", str(pid)], capture_output=True, text=True)
    s = r.stdout.strip()
    return int(s) / 1024.0 if s.isdigit() else 0.0


def footprint_mib(pid):
    r = subprocess.run(["footprint", "-p", str(pid)], capture_output=True, text=True)
    m = re.search(r"phys_footprint:\s+([\d.]+)\s+([KMG]?B)", r.stdout + r.stderr)
    if not m:
        return 0.0
    val, unit = float(m.group(1)), m.group(2)
    mult = {"B": 1 / (1024 * 1024), "KB": 1 / 1024, "MB": 1.0, "GB": 1024.0}[unit]
    return val * mult


def pct(vals, p):
    s = sorted(vals)
    return s[max(0, math.ceil(len(s) * p) - 1)]


def bench_one(bin_path, runs=20, samples=8, extra=()):
    size_bytes = os.path.getsize(bin_path)
    p0, first_ms = launch_and_time(bin_path, extra)
    close_proc(p0)

    warms = []
    for _ in range(runs):
        p, ms = launch_and_time(bin_path, extra)
        warms.append(ms)
        close_proc(p)

    p_idle, _ = launch_and_time(bin_path, extra)
    time.sleep(3.0)
    helpers = helper_pids(p_idle.pid)
    all_pids = [p_idle.pid] + helpers

    rss_tot, fp_tot, fp_host = [], [], []
    for _ in range(samples):
        rss_tot.append(sum(rss_mib(x) for x in all_pids))
        fh = footprint_mib(p_idle.pid)
        fp_host.append(fh)
        fp_tot.append(fh + sum(footprint_mib(x) for x in helpers))
        time.sleep(0.8)
    close_proc(p_idle)

    return {
        "binary": os.path.basename(bin_path),
        "binary_bytes": size_bytes,
        "binary_mb": round(size_bytes / 1_000_000, 2),
        "first_launch_ms": round(first_ms, 2),
        "warm_p50_ms": round(pct(warms, 0.50), 2),
        "warm_p95_ms": round(pct(warms, 0.95), 2),
        "host_footprint_mib": round(sum(fp_host) / len(fp_host), 2),
        "total_footprint_mib": round(sum(fp_tot) / len(fp_tot), 2),
        "total_rss_mib": round(sum(rss_tot) / len(rss_tot), 2),
        "webkit_helper_procs": len(helpers),
    }


def main():
    targets = sys.argv[1:]
    if not targets:
        print("usage: compare.py <bin1> [bin2 ...]", file=sys.stderr)
        sys.exit(2)
    results = [bench_one(t) for t in targets]
    print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()
