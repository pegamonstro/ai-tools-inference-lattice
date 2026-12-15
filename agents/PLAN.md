# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-15.

**Task id:** `la-doc-lattice-engineering-manual-1b`
**Goal:** Docs campaign (JD t75u, 8 Dec 2026), engineering-manual part b/12.
Draft Build remnant + Environment variables (Control plane / Frontend) from
snapshotted `manual-part-b.md` (ops manual lines 42–84). Report-only — do not
rewrite the live operations manual in this PR unless João gates it.
**Base:** `origin/main` @ current HEAD when this plan lands.
**Delivery:** exactly one PR from `cursor/**` (this plan). DSH verifies on
vega-2; João/CoS merges. Never merge/deploy/flash/LAN/`main` push by an agent.

## 1. Objective

Produce an operator-facing draft for the Inference Lattice operations
(engineering) manual covering **only** the part-b slice:

- Labelled parts under `## Key points`: **RPi4 (Debian 13, arm64)**;
  **Environment variables**; **Control plane (RPi4)**; **Frontend (RPi4)**.
- `## Decisions` — deltas vs the current manual (or `none`).
- `## Open questions` — gaps / likely-stale facts marked UNVERIFIED; `MISSING:`
  if the job-workdir input is absent.
- `## Source files` — the snapshotted input used.
- Every claim carries a `path:line` cite to the snapshotted input.
- Under 400 words; no invented hosts, ports, commands, paths, or statuses.

Done means: draft file present with real content (not “no content provided”);
`make check` green; DSH verification script exits 0; João gates any fold into
`docs/manual/operations-manual.md`.

## 2. Scope

- **In:** `docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md`,
  `docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md`
  (reconstructed snapshot when the runner job workdir is missing),
  `agents/PLAN.md`, `agents/TASKS.md`.
- **Out:** no edit to live `docs/manual/operations-manual.md` in this PR; no
  Go/code/deploy/plist/env changes; no merge, deploy, flash, hardware/LAN, or
  `main` push; do not create/edit `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Orient | Read open PRs/issues; note absent duo state files; locate or reconstruct input | cursor | done |
| M2 | Snapshot input | `manual-part-b.md` present (job workdir or reconstructed from ops :42-84) | cursor | done |
| M3 | Draft report | DRAFT.md has Key points (4 labelled parts), Decisions, Open questions, Source files; cites; <400 words | cursor | done |
| M4 | Plan/task view | This file + `agents/TASKS.md` list every row with owner + verify | cursor | done |
| M5 | Portable check | `make check` exits 0 | cursor | done |
| M6 | DSH verify | Exact check in §6 exits 0 on the PR head (`la-doc-eng-1b-exact-ok`) | dsh | ready |
| M7 | Review | Cursor review of exact head reports `BLOCKING: 0` (if a separate review pass runs) | cursor | ready |
| M8 | Merge | João/CoS merges after verify (**Q-la-doc-eng-1b-merge**) | gate:jd | gate |
| M9 | Fold into manual | Optionally fold Key points into live ops manual (**Q-la-doc-eng-1b-fold**) | gate:jd | gate |

## 4. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: open PRs/issues; absent duo files; find job-workdir input | cursor | — | `gh pr list --state open`; `test ! -f agents/STATE.json` |
| — | Materialize `manual-part-b.md` (job workdir or ops :42-84) | cursor | orient | `test -f docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md` |
| — | Write DRAFT.md with required sections + path:line cites; <400 words | cursor | snapshot | `grep -E '^## (Key points|Decisions|Open questions|Source files)$' …/DRAFT.md`; word count |
| — | Update `agents/PLAN.md` + `agents/TASKS.md` (owner + verify each row) | cursor | draft | `git diff --name-only origin/main...HEAD` |
| — | Run `make check` on the PR head; paste command + output in PR body | cursor | above | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| — | Run the exact check in §6 on the task-PR head | dsh | above | §6 exits 0; `la-doc-eng-1b-exact-ok` |
| — | Merge this PR (**Q-la-doc-eng-1b-merge**) | gate:jd | DSH verify | João/CoS only; no agent merge |
| — | Decide whether to fold draft into `docs/manual/operations-manual.md` (**Q-la-doc-eng-1b-fold**) | gate:jd | merge | João ruling; no agent fold without gate |

## 5. Interfaces and constraints

- **Draft shape:** four H2 sections only under the deliverable body; Key points
  must contain labelled **RPi4 (Debian 13, arm64)**, **Environment variables**,
  **Control plane (RPi4)**, and **Frontend (RPi4)** with real content drawn
  solely from the snapshotted input.
- **Cites:** every factual claim →
  `docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:<line>`.
- **No invention:** do not add hosts, ports, commands, paths, or statuses
  absent from the input.
- **Build/test (portable):** `make check` = docs lint + secret scan. No Go
  change expected; no hardware required for acceptance.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `main` push, a merge, a deploy, a
  flash, or any hardware/LAN action.

## 6. Exact check DSH must run

Portable and hardware-free; run from the task branch.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be cursor/**"; exit 1 ;;
esac

DRAFT=docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md
INPUT=docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md
test -f "$DRAFT" && test -f "$INPUT" && echo "artifacts-present-ok"

# JD body is 43 lines / 2198 bytes; file may prepend ```bash for docs-lint balance
python3 - <<'PY'
from pathlib import Path
p = Path("docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md")
lines = p.read_text().splitlines(True)
assert lines, "empty"
body_lines = lines[1:] if lines[0].rstrip("\n") == "```bash" else lines
body = "".join(body_lines).encode()
assert len(body_lines) == 43, len(body_lines)
assert len(body) == 2198, len(body)
live = Path("docs/manual/operations-manual.md").read_text().splitlines(True)[41:84]
assert body == "".join(live).encode(), "body != ops manual :42-84"
print("snapshot-shape-ok lines=43 bytes=2198 matches-ops-42-84")
PY

echo "--- required sections ---"
grep -E '^## (Key points|Decisions|Open questions|Source files)$' "$DRAFT" | wc -l | grep -qx 4
grep -E '^### (RPi4 \(Debian 13, arm64\)|Environment variables|Control plane \(RPi4\)|Frontend \(RPi4\))$' "$DRAFT" | wc -l | grep -qx 4
! grep -qi 'no content provided' "$DRAFT"
echo "sections-ok"

echo "--- word budget ---"
python3 - <<'PY'
from pathlib import Path
text = Path("docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md").read_text()
body = text[text.index("## Key points"):]
n = len(body.split())
print(f"words_from_key_points={n}")
assert n < 400, n
PY

echo "--- cites resolve into snapshot ---"
python3 - <<'PY'
import re
from pathlib import Path
draft = Path("docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md").read_text()
inp = Path("docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md").read_text().splitlines()
pat = re.compile(r"docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b\.md:(\d+)(?:-(\d+))?")
cites = list(pat.finditer(draft))
assert cites, "no cites"
for m in cites:
    a = int(m.group(1)); b = int(m.group(2) or m.group(1))
    assert 1 <= a <= b <= len(inp), (a, b, len(inp))
print(f"cites_ok count={len(cites)} input_lines={len(inp)}")
PY

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/la-doc-eng-1b-files.txt
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/la-doc-eng-1b-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "la-doc-eng-1b-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `artifacts-present-ok`,
`snapshot-shape-ok`, `sections-ok`, `words_from_key_points=<400`, `cites_ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, and `la-doc-eng-1b-exact-ok`.

**Hardware:** not required for this PR. No `gate:hardware` step.

## 7. Open questions for João

- [ ] **Q-la-doc-eng-1b-merge** — merge this PR after DSH verify. Agents never merge.
- [ ] **Q-la-doc-eng-1b-fold** — fold DRAFT Key points into
      `docs/manual/operations-manual.md` §§2–3 (this slice), or keep research-only?
- [ ] **Q-la-doc-eng-1b-snapshot** — confirm the reconstructed
      `manual-part-b.md` matches the JD t75u job-workdir snapshot
      (ops lines 42–84, 43 lines / 2198 bytes). Marked UNVERIFIED in the draft.
- [ ] **Q-la-doc-eng-1b-cut** — confirm the part-b cut ending before Gateway
      (Mac) env vars is intentional for b/12.
