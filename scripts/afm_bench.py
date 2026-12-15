#!/usr/bin/env python3
"""Tiny short-structured AFM benchmark — DRY RUN BY DEFAULT.

This is a probe harness for the Mac-local Apple Foundation Models helper, not
part of `make check`, and it is never run live by CI or by an agent. Without
`--live` (and `AFM_BENCH_LIVE=1`) it prints the plan and exits 0.

When `--live` is given it calls the signed helper directly on loopback
(`127.0.0.1`, `[::1]`, or `localhost`); a routable endpoint is refused. It never
calls `fm serve`, never binds a network port, never uses the lattice VPN URL,
writes nothing, and keeps no output. Every result is a PROPOSED short structured
record, per the AFM legal fences; nothing here trains or distils a model.

The probe is deliberately small: 20 short schema-shaped calls, matching the
`p50 0.61 s / 100% schema-valid` shape already recorded in LAT-AFM-0 research.
It reports latency percentiles and schema validity only — no accuracy claims.
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

DEFAULT_ENDPOINT = "http://127.0.0.1:11435"
DEFAULT_CALLS = 20
LOOPBACK_HOSTS = {"127.0.0.1", "::1", "localhost"}

# Short structured jobs: one small JSON object out, with the expected value
# types and (where the prompt fixes them) the allowed enum values.
PROBES = [
    {
        "name": "classify",
        "schema": {"label": str, "confidence": float},
        "enum": {"label": {"positive", "negative", "neutral"}},
        "prompt": 'Return ONLY JSON: {"label":"positive|negative|neutral","confidence":0-1}. Text: "the build passed".',
    },
    {
        "name": "extract",
        "schema": {"tool": str, "version": str},
        "prompt": 'Return ONLY JSON: {"tool":string,"version":string}. Text: "go test ran with go1.27.4".',
    },
    {
        "name": "route",
        "schema": {"lane": str, "reason": str},
        "enum": {"lane": {"local", "cloud"}},
        "prompt": 'Return ONLY JSON: {"lane":"local|cloud","reason":string}. Task: "summarise a 200-token note".',
    },
    {
        "name": "label",
        "schema": {"severity": str},
        "enum": {"severity": {"low", "medium", "high"}},
        "prompt": 'Return ONLY JSON: {"severity":"low|medium|high"}. Log: "disk usage 91%".',
    },
]


def loopback(endpoint: str) -> bool:
    """True when the endpoint resolves to a local-only helper address."""
    parsed = urllib.parse.urlparse(endpoint)
    return parsed.scheme in {"http", "https"} and parsed.hostname in LOOPBACK_HOSTS


def percentile(values: list[float], pct: float) -> float:
    """Nearest-rank percentile; values are already sorted."""
    if not values:
        return 0.0
    rank = max(1, min(len(values), int(round((pct / 100.0) * len(values)))))
    return values[rank - 1]


def schema_valid(parsed: object, probe: dict) -> bool:
    """Check the reply's keys, value types, and any prompt-fixed enum values."""
    if not isinstance(parsed, dict):
        return False
    for key, want in probe["schema"].items():
        if key not in parsed:
            return False
        value = parsed[key]
        if want is float:
            # bool is an int subclass; a JSON true/false is not a confidence.
            if isinstance(value, bool) or not isinstance(value, (int, float)):
                return False
        elif want is int:
            if isinstance(value, bool) or not isinstance(value, int):
                return False
        elif not isinstance(value, want):
            return False
    return all(parsed.get(key) in allowed for key, allowed in probe.get("enum", {}).items())


def one_call(endpoint: str, probe: dict, timeout: float) -> tuple[bool, float]:
    """POST one probe; return (schema_valid, elapsed_seconds)."""
    body = json.dumps(
        {
            "model": "afm",
            "messages": [{"role": "user", "content": probe["prompt"]}],
            "stream": False,
            "max_tokens": 128,
        }
    ).encode("utf-8")
    req = urllib.request.Request(
        endpoint.rstrip("/") + "/v1/chat/completions",
        data=body,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    started = time.perf_counter()
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            payload = json.loads(resp.read().decode("utf-8"))
    except (urllib.error.URLError, TimeoutError, json.JSONDecodeError):
        return False, time.perf_counter() - started
    elapsed = time.perf_counter() - started

    try:
        content = payload["choices"][0]["message"]["content"]
        parsed = json.loads(content)
    except (KeyError, IndexError, TypeError, json.JSONDecodeError):
        return False, elapsed
    return schema_valid(parsed, probe), elapsed


def main() -> int:
    parser = argparse.ArgumentParser(description="Tiny short-structured AFM probe (dry run by default).")
    parser.add_argument("--endpoint", default=DEFAULT_ENDPOINT, help="signed helper loopback URL")
    parser.add_argument("--calls", type=int, default=DEFAULT_CALLS, help="total probe calls")
    parser.add_argument("--timeout", type=float, default=30.0, help="per-call timeout in seconds")
    parser.add_argument("--live", action="store_true", help="actually call the helper (also needs AFM_BENCH_LIVE=1)")
    args = parser.parse_args()

    if not loopback(args.endpoint):
        print(f"afm-bench: refused non-loopback endpoint {args.endpoint!r}", file=sys.stderr)
        return 2

    plan = [
        {"index": i, "probe": PROBES[i % len(PROBES)]["name"]}
        for i in range(max(1, args.calls))
    ]
    print(f"afm-bench: endpoint={args.endpoint} calls={len(plan)} timeout={args.timeout}s")
    print("afm-bench: probes=" + ", ".join(sorted({p['probe'] for p in plan})))

    if not args.live or os.environ.get("AFM_BENCH_LIVE") != "1":
        print("afm-bench: DRY RUN — not calling the helper.")
        print("afm-bench: set AFM_BENCH_LIVE=1 and pass --live to probe a local signed helper.")
        return 0

    latencies: list[float] = []
    valid = 0
    for index, probe in enumerate(plan):
        probe_spec = PROBES[index % len(PROBES)]
        ok, elapsed = one_call(args.endpoint, probe_spec, args.timeout)
        valid += 1 if ok else 0
        latencies.append(elapsed)
        print(f"afm-bench: {index + 1:02d}/{len(plan)} probe={probe['probe']} schema_valid={ok} ms={elapsed * 1000:.0f}")

    latencies.sort()
    print("afm-bench: summary")
    print(f"  calls={len(plan)} schema_valid={valid}/{len(plan)}")
    print(f"  p50_ms={percentile(latencies, 50) * 1000:.0f}")
    print(f"  p95_ms={percentile(latencies, 95) * 1000:.0f}")
    print(f"  max_ms={latencies[-1] * 1000:.0f}")
    return 0 if valid == len(plan) else 1


if __name__ == "__main__":
    raise SystemExit(main())
