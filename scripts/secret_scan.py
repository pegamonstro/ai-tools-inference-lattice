#!/usr/bin/env python3
"""Portable secret scan for ai-tools-inference-lattice.

Scans git-tracked text files for secret-shaped strings. It is intentionally
offline (no gitleaks binary, no network) so it runs identically in an agent VM,
on vega-2, and in GitHub Actions.

Findings print path:line and the rule name only -- never the matched value.
A line may opt out with the marker `secret-scan:allow` and a reason.

Files larger than MAX_FILE_BYTES are not scanned; they are reported explicitly
so a silent gap cannot hide a secret-shaped string.

Exit 0 when clean, 1 when at least one finding is present.
"""

from __future__ import annotations

import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent

MAX_FILE_BYTES = 4 * 1024 * 1024
BINARY_SNIFF_BYTES = 8192
ALLOW_MARKER = "secret-scan:allow"

RULES: list[tuple[str, re.Pattern[str]]] = [
    ("private-key-block", re.compile(r"-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----")),
    ("aws-access-key-id", re.compile(r"\b(?:AKIA|ASIA)[0-9A-Z]{16}\b")),
    (
        "github-token",
        re.compile(r"\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{20,})"),
    ),
    ("slack-token", re.compile(r"\bxox[abprs]-[A-Za-z0-9-]{10,}")),
    ("anthropic-key", re.compile(r"\bsk-ant-[A-Za-z0-9_-]{20,}")),
    ("openai-key", re.compile(r"\bsk-[A-Za-z0-9]{32,}")),
    ("google-api-key", re.compile(r"\bAIza[0-9A-Za-z_-]{35}\b")),
    (
        "generic-credential",
        re.compile(
            r"(?i)\b(?:api[_-]?key|secret|password|passwd|token)\b"
            r"\s*[:=]\s*[\"']?[A-Za-z0-9/+_.-]{16,}"
        ),
    ),
]


def tracked_files() -> list[str]:
    """Return repo-relative tracked paths, preferring git's tracked set."""
    try:
        raw = subprocess.check_output(["git", "-C", str(REPO), "ls-files", "-z"])
        files = [p for p in raw.decode("utf-8", "replace").split("\0") if p]
        if files:
            return files
    except (OSError, subprocess.CalledProcessError):
        pass

    return sorted(
        str(path.relative_to(REPO))
        for path in REPO.rglob("*")
        if path.is_file() and ".git" not in path.parts and ".tmp" not in path.parts
    )


def scan_file(rel: str) -> tuple[list[str], int]:
    """Return (findings, skipped_bytes); skipped_bytes > 0 means too large."""
    path = REPO / rel
    try:
        size = path.stat().st_size
        if size > MAX_FILE_BYTES:
            return [], size
        data = path.read_bytes()
    except OSError:
        return [], 0

    if b"\0" in data[:BINARY_SNIFF_BYTES]:
        return [], 0

    text = data.decode("utf-8", "replace")
    findings: list[str] = []
    for lineno, line in enumerate(text.splitlines(), 1):
        if ALLOW_MARKER in line:
            continue
        for name, pattern in RULES:
            if pattern.search(line):
                findings.append(f"{rel}:{lineno}: {name}")
                break
    return findings, 0


def main() -> int:
    files = tracked_files()
    if not files:
        print("secret-scan: no tracked files found", file=sys.stderr)
        return 1

    findings: list[str] = []
    skipped: list[tuple[str, int]] = []
    for rel in files:
        rel_findings, skipped_size = scan_file(rel)
        findings.extend(rel_findings)
        if skipped_size:
            skipped.append((rel, skipped_size))

    print(f"secret-scan: {len(files)} tracked files scanned")
    if skipped:
        limit_mib = MAX_FILE_BYTES // (1024 * 1024)
        print(
            f"secret-scan: WARNING: {len(skipped)} tracked file(s) over "
            f"{limit_mib} MiB were not scanned",
            file=sys.stderr,
        )
        for rel, size in skipped:
            print(f"secret-scan: skipped {rel} ({size} bytes)", file=sys.stderr)
    for finding in findings:
        print(f"FAIL {finding}")
    if findings:
        print(f"secret-scan: FAIL ({len(findings)} finding(s))")
        return 1

    print("secret-scan: OK (0 findings)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
