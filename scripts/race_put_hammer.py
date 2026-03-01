#!/usr/bin/env python3
"""Hammer mini-lsm's /put endpoint to surface race conditions.

Run your server separately (ideally with Go's race detector enabled):
  go run -race .

Then run:
  python3 race_put_hammer.py --duration 15 --concurrency 128 --keys 8 --value-size 64
"""

from __future__ import annotations

import argparse
import http.client
import random
import socket
import string
import threading
import time
import urllib.parse


def _percentile(sorted_vals: list[float], p: float) -> float:
    if not sorted_vals:
        return 0.0
    if p <= 0:
        return sorted_vals[0]
    if p >= 100:
        return sorted_vals[-1]
    k = (len(sorted_vals) - 1) * (p / 100.0)
    f = int(k)
    c = min(f + 1, len(sorted_vals) - 1)
    if c == f:
        return sorted_vals[f]
    d0 = sorted_vals[f] * (c - k)
    d1 = sorted_vals[c] * (k - f)
    return d0 + d1


def _make_value(prefix: str, size: int, rng: random.Random) -> str:
    # Keep value ASCII and URL-safe-ish (will still be urlencoded).
    # Prefix is included to make lost updates / corruption easier to spot.
    if size <= len(prefix):
        return prefix[:size]
    pad_len = size - len(prefix)
    # Mix deterministic pad with some randomness so repeated values are unlikely.
    alphabet = string.ascii_letters + string.digits
    pad = "".join(rng.choice(alphabet) for _ in range(pad_len))
    return prefix + pad


def _mk_connection(scheme: str, host: str, port: int, timeout_s: float):
    if scheme == "https":
        return http.client.HTTPSConnection(host, port, timeout=timeout_s)
    return http.client.HTTPConnection(host, port, timeout=timeout_s)


def main() -> int:
    ap = argparse.ArgumentParser(description="Hammer mini-lsm /put endpoint")
    ap.add_argument("--base-url", default="http://127.0.0.1:8080", help="e.g. http://127.0.0.1:8080")
    ap.add_argument("--put-path", default="/put", help="PUT path (default: /put)")
    ap.add_argument("--get-path", default="/get", help="GET path (default: /get)")
    ap.add_argument("--duration", type=float, default=10.0, help="seconds to run (default: 10)")
    ap.add_argument("--concurrency", type=int, default=64, help="number of worker threads")
    ap.add_argument("--keys", type=int, default=16, help="number of distinct keys")
    ap.add_argument("--hot-key", action="store_true", help="hammer a single key (max contention)")
    ap.add_argument("--value-size", type=int, default=64, help="value size in bytes/chars")
    ap.add_argument("--timeout", type=float, default=2.0, help="request timeout seconds")
    ap.add_argument("--verify", action="store_true", help="GET all keys after the run and print results")
    ap.add_argument("--cooldown", type=float, default=0.2, help="seconds to wait before verify")
    ap.add_argument("--seed", type=int, default=0, help="rng seed (0 = time-based)")
    args = ap.parse_args()

    u = urllib.parse.urlsplit(args.base_url)
    if u.scheme not in ("http", "https"):
        raise SystemExit(f"unsupported scheme: {u.scheme!r}")
    host = u.hostname or "127.0.0.1"
    port = u.port or (443 if u.scheme == "https" else 80)

    # Pre-generate keys.
    if args.keys <= 0:
        raise SystemExit("--keys must be > 0")
    if args.concurrency <= 0:
        raise SystemExit("--concurrency must be > 0")
    keys = [f"k{idx:04d}" for idx in range(args.keys)]
    hot_key = keys[0]

    stop_at = time.monotonic() + max(0.001, args.duration)
    stop_evt = threading.Event()

    # Shared stats.
    mu = threading.Lock()
    total = 0
    ok = 0
    non_200 = 0
    exceptions = 0
    timeouts = 0
    conn_errors = 0
    lat_ms: list[float] = []
    last_ok_value: dict[str, str] = {}

    def worker(tid: int):
        nonlocal total, ok, non_200, exceptions, timeouts, conn_errors

        seed = args.seed
        if seed == 0:
            seed = int(time.time() * 1_000_000) ^ (tid * 0x9E3779B1)
        rng = random.Random(seed)

        conn = None
        seq = 0
        while not stop_evt.is_set():
            now = time.monotonic()
            if now >= stop_at:
                break

            if conn is None:
                try:
                    conn = _mk_connection(u.scheme, host, port, args.timeout)
                except Exception:
                    with mu:
                        conn_errors += 1
                    time.sleep(0.01)
                    continue

            key = hot_key if args.hot_key else keys[rng.randrange(len(keys))]
            prefix = f"t{tid}-s{seq}-"  # helps identify ordering issues
            value = _make_value(prefix, args.value_size, rng)
            seq += 1

            query = urllib.parse.urlencode({"key": key, "value": value})
            path = f"{args.put_path}?{query}"

            start = time.monotonic()
            try:
                conn.request("GET", path)
                resp = conn.getresponse()
                _ = resp.read()  # drain
                elapsed_ms = (time.monotonic() - start) * 1000.0

                with mu:
                    total += 1
                    lat_ms.append(elapsed_ms)
                    if resp.status == 200:
                        ok += 1
                        last_ok_value[key] = value
                    else:
                        non_200 += 1

            except socket.timeout:
                with mu:
                    total += 1
                    timeouts += 1
                try:
                    conn.close()
                except Exception:
                    pass
                conn = None
            except (ConnectionError, OSError, http.client.HTTPException):
                with mu:
                    total += 1
                    conn_errors += 1
                try:
                    conn.close()
                except Exception:
                    pass
                conn = None
            except Exception:
                with mu:
                    total += 1
                    exceptions += 1
                try:
                    conn.close()
                except Exception:
                    pass
                conn = None

        if conn is not None:
            try:
                conn.close()
            except Exception:
                pass

    threads = [threading.Thread(target=worker, args=(i,), daemon=True) for i in range(args.concurrency)]
    for t in threads:
        t.start()

    for t in threads:
        t.join()
    stop_evt.set()

    elapsed_s = max(0.0001, args.duration)
    with mu:
        lat_sorted = sorted(lat_ms)
        p50 = _percentile(lat_sorted, 50)
        p95 = _percentile(lat_sorted, 95)
        p99 = _percentile(lat_sorted, 99)
        rps = total / elapsed_s

    print(
        " ".join(
            [
                f"ran={args.duration:.3f}s",
                f"workers={args.concurrency}",
                f"keys={1 if args.hot_key else args.keys}",
                f"value={args.value_size}B",
                f"total={total}",
                f"ok={ok}",
                f"non200={non_200}",
                f"timeouts={timeouts}",
                f"conn_err={conn_errors}",
                f"exc={exceptions}",
                f"rps={rps:.1f}",
                f"p50={p50:.1f}ms",
                f"p95={p95:.1f}ms",
                f"p99={p99:.1f}ms",
            ]
        )
    )

    if not args.verify:
        return 0

    time.sleep(max(0.0, args.cooldown))
    conn = _mk_connection(u.scheme, host, port, args.timeout)

    missing = 0
    mismatch = 0
    checked = 0
    for key in keys if not args.hot_key else [hot_key]:
        expected = last_ok_value.get(key)
        query = urllib.parse.urlencode({"key": key})
        path = f"{args.get_path}?{query}"
        try:
            conn.request("GET", path)
            resp = conn.getresponse()
            body = resp.read().decode("utf-8", errors="replace")
            checked += 1
            if resp.status == 404:
                missing += 1
            elif resp.status != 200:
                mismatch += 1
            elif expected is not None and body != expected:
                mismatch += 1
        except Exception:
            mismatch += 1
            try:
                conn.close()
            except Exception:
                pass
            conn = _mk_connection(u.scheme, host, port, args.timeout)

    try:
        conn.close()
    except Exception:
        pass

    print(f"verify checked={checked} missing={missing} mismatch={mismatch}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
