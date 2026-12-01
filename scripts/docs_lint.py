#!/usr/bin/env python3
"""Portable docs lint for ai-tools-inference-lattice.

Checks every git-tracked Markdown file for hygiene rules that are already
true on main, so the first CI run is green and docs-only PRs cannot regress:

  * decodes as UTF-8
  * uses LF only (no CR / CRLF)
  * has balanced ``` code fences, including indented ones (list items)
  * has no merge-conflict markers

Deliberately NOT enforced yet, because pre-existing debt would make the first
run red (kept as follow-up work): tabs or trailing whitespace (the imported
book and plans contain many), broken relative links (7 today), exactly one H1,
and a final newline.

No network, no writes. Exit 0 when clean, 1 otherwise.
"""

from __future__ import annotations

import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent

FENCE_RE = re.compile(r"^[ \t]*```")
CONFLICT_RE = re.compile(r"^[ \t]*(?:<<<<<<< |>>>>>>> )")


def tracked_markdown() -> list[str]:
    """Return repo-relative Markdown paths, preferring git's tracked set."""
    try:
        raw = subprocess.check_output(
            ["git", "-C", str(REPO), "ls-files", "-z", "*.md"]
        )
        files = [p for p in raw.decode("utf-8", "replace").split("\0") if p]
        if files:
            return files
    except (OSError, subprocess.CalledProcessError):
        pass

    return sorted(
        str(path.relative_to(REPO))
        for path in REPO.rglob("*.md")
        if ".git" not in path.parts and ".tmp" not in path.parts
    )


def check_file(rel: str) -> list[str]:
    issues: list[str] = []
    path = REPO / rel

    try:
        data = path.read_bytes()
    except OSError as exc:  # pragma: no cover - filesystem error
        return [f"{rel}: unreadable: {exc}"]

    # NUL bytes are a strong binary signal; Markdown should be text.
    if b"\0" in data:
        return [f"{rel}: binary content (NUL byte) in a Markdown file"]

    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        return [f"{rel}: not valid UTF-8: {exc}"]

    if "\r" in text:
        for lineno, line in enumerate(text.split("\n"), 1):
            if line.endswith("\r"):
                issues.append(f"{rel}:{lineno}: carriage return (use LF only)")

    fence_count = 0
    for lineno, line in enumerate(text.splitlines(), 1):
        if FENCE_RE.match(line):
            fence_count += 1
        if CONFLICT_RE.match(line):
            issues.append(f"{rel}:{lineno}: merge-conflict marker")

    if fence_count % 2:
        issues.append(f"{rel}: unbalanced ``` code fences ({fence_count} markers)")

    return issues


def main() -> int:
    files = tracked_markdown()
    if not files:
        print("docs-lint: no Markdown files found", file=sys.stderr)
        return 1

    issues: list[str] = []
    for rel in files:
        issues.extend(check_file(rel))

    print(f"docs-lint: {len(files)} Markdown files checked")
    for issue in issues:
        print(f"FAIL {issue}")
    if issues:
        print(f"docs-lint: FAIL ({len(issues)} issue(s))")
        return 1

    print("docs-lint: OK")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
