# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-15.

**Task id:** `la-doc-lattice-user-manual-1b1`
**Goal:** Docs campaign (JD t75u, 8 Dec 2026), user manual part b1: draft the
Examples part (curl; Python SDK; lattice-cli) from snapshotted
`user-guide-part-b1.md` (guide lines 140–199). Report-only draft — do not
rewrite the live guide in this PR unless João gates it.
**Base:** `origin/main` @ `e49eb56`.
**Delivery:** exactly one PR from `cursor/**` (this plan). DSH verifies on
vega-2; João/CoS merges. Never merge/deploy/flash/LAN/`main` push by an agent.

## 1. Objective

Produce a client-developer draft for the Inference Lattice user manual covering
**only** the Examples slice:

- Labelled parts under `## Key points`: **curl**; **Python SDK**; **lattice-cli**.
- `## Decisions` — deltas vs the current guide.
- `## Open questions` — gaps / likely-stale facts marked UNVERIFIED; `MISSING:`
  if the job-workdir input is absent.
- `## Source files` — the snapshotted input used.
- Every claim carries a `path:line` cite to the snapshotted input.
- Under 500 words; no invented commands, hosts, ports, or fields.

Done means: draft file present with real content (not “no content provided”);
`make check` green; DSH verification script exits 0; João gates any fold into
`docs/guide/user-guide.md`.

## 2. Scope

- **In:** `docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md`,
  `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md`
  (reconstructed snapshot when the runner job workdir is missing),
  `agents/PLAN.md`, `agents/TASKS.md`.
- **Out:** no edit to live `docs/guide/user-guide.md` in this PR; no Go/code/
  deploy/plist/env changes; no merge, deploy, flash, hardware/LAN, or `main`
  push; do not create/edit `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Orient | Read open PRs/issues; note absent duo state files; locate or reconstruct input | cursor | done |
| M2 | Snapshot input | `user-guide-part-b1.md` present (job workdir or reconstructed from guide :140-199) | cursor | done |
| M3 | Draft report | DRAFT.md has Key points (curl; Python SDK; lattice-cli), Decisions, Open questions, Source files; cites; <500 words | cursor | done |
| M4 | Plan/task view | This file + `agents/TASKS.md` list every row with owner + verify | cursor | done |
| M5 | Portable check | `make check` exits 0 | cursor | done |
| M6 | DSH verify | Exact check in §6 exits 0 on the PR head (`la-doc-1b1-exact-ok`) | dsh | ready |
| M7 | Review | Cursor review of exact head reports `BLOCKING: 0` (if a separate review pass runs) | cursor | ready |
| M8 | Merge | João/CoS merges after verify (**Q-la-doc-1b1-merge**) | gate:jd | gate |
| M9 | Fold into guide | Optionally replace/merge §5 Examples of the live guide (**Q-la-doc-1b1-fold**) | gate:jd | gate |

## 4. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: open PRs/issues; absent duo files; find job-workdir input | cursor | — | `gh pr list --state open`; `test ! -f agents/STATE.json` |
| — | Materialize `user-guide-part-b1.md` (job workdir or guide :140-199) | cursor | orient | `test -f docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md` |
| — | Write DRAFT.md with required sections + path:line cites; <500 words | cursor | snapshot | `grep -E '^## (Key points|Decisions|Open questions|Source files)$' …/DRAFT.md`; word count |
| — | Update `agents/PLAN.md` + `agents/TASKS.md` (owner + verify each row) | cursor | draft | `git diff --name-only origin/main...HEAD` |
| — | Run `make check` on the PR head; paste command + output in PR body | cursor | above | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| — | Run the exact check in §6 on the task-PR head | dsh | above | §6 exits 0; `la-doc-1b1-exact-ok` |
| — | Merge this PR (**Q-la-doc-1b1-merge**) | gate:jd | DSH verify | João/CoS only; no agent merge |
| — | Decide whether to fold draft into `docs/guide/user-guide.md` (**Q-la-doc-1b1-fold**) | gate:jd | merge | João ruling; no agent fold without gate |
| — | Optional live client smoke of curl / SDK / CLI examples (**Q-la-doc-1b1-live**, `gate:hardware`) | gate:hardware | fold + deploy | on host only; not part of `make check` |

## 5. Interfaces and constraints

- **Draft shape:** four H2 sections only under the deliverable body; Key points
  must contain labelled **curl**, **Python SDK**, and **lattice-cli** with real
  content drawn solely from the snapshotted input.
- **Cites:** every factual claim →
  `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:<line>`.
- **No invention:** do not add hosts, ports, commands, or fields absent from
  the input (including any `lattice-cli` invocation past the line-199 cut).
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

DRAFT=docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md
INPUT=docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md
test -f "$DRAFT" && test -f "$INPUT" && echo "artifacts-present-ok"

echo "--- required sections ---"
grep -E '^## (Key points|Decisions|Open questions|Source files)$' "$DRAFT" | wc -l | grep -qx 4
grep -E '^### (curl|Python SDK|lattice-cli)$' "$DRAFT" | wc -l | grep -qx 3
! grep -qi 'no content provided' "$DRAFT"
echo "sections-ok"

echo "--- word budget ---"
python3 - <<'PY'
from pathlib import Path
text = Path("docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md").read_text()
body = text[text.index("## Key points"):]
n = len(body.split())
print(f"words_from_key_points={n}")
assert n < 500, n
PY

echo "--- cites resolve into snapshot ---"
python3 - <<'PY'
import re
from pathlib import Path
draft = Path("docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md").read_text()
inp = Path("docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md").read_text().splitlines()
pat = re.compile(r"docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1\.md:(\d+)(?:-(\d+))?")
cites = list(pat.finditer(draft))
assert cites, "no cites"
for m in cites:
    a = int(m.group(1)); b = int(m.group(2) or m.group(1))
    assert 1 <= a <= b <= len(inp), (a, b, len(inp))
print(f"cites_ok count={len(cites)} input_lines={len(inp)}")
PY

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/la-doc-1b1-files.txt
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/la-doc-1b1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "la-doc-1b1-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `artifacts-present-ok`,
`sections-ok`, `words_from_key_points=<500`, `cites_ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, and `la-doc-1b1-exact-ok`.

**Hardware step — `gate:hardware`, NOT run by this PR.** Optional post-fold
client smoke only after João's gate; not part of `make check`:

```bash
# On a deployed frontend host only, after João's gate:
# 1) curl POST /v1/chat/completions with model local-brain (guide example body)
# 2) OpenAI SDK plain + stream=True against http://<frontend-host>:8080/v1
# 3) lattice-cli only if João confirms the cut-off invocation text
# Expect a normal completion / streamed deltas when healthy — not silent failure.
```

## 7. Open questions for João

- [ ] **Q-la-doc-1b1-merge** — merge this PR after DSH verify. Agents never merge.
- [ ] **Q-la-doc-1b1-fold** — fold DRAFT Key points into
      `docs/guide/user-guide.md` §5 Examples, or keep research-only?
- [ ] **Q-la-doc-1b1-snapshot** — confirm the reconstructed
      `user-guide-part-b1.md` matches the JD t75u job-workdir snapshot
      (guide lines 140–199). Marked UNVERIFIED in the draft.
- [ ] **Q-la-doc-1b1-cli-cut** — snapshot ends before any `lattice-cli`
      invocation; confirm intended command text (do not invent in the draft).
- [ ] **Q-la-doc-1b1-live** — optional post-deploy curl/SDK/CLI client smoke
      (`gate:hardware`); not required for this PR.
