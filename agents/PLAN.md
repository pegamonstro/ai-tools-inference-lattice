# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-16.

**Task id:** `cos-review-lattice-11-1`
**Goal:** REVIEW ONLY of open PR #11 (LA-CFG-1 opencode M1 config + apply
script + PATH note). Earlier `CURSOR_REVIEW: APPROVE` was bound to old head
`9947344e`; JD (t2098s10467, cards answered 15 Dec 2026) asked for a fresh
Cursor review of the **current** head.
**Verdict:** **APPROVE** on head
`3b48af6b54121c1fce6080765b7e7f0c28468b43` — **BLOCKING: 0**. Head did not
move past the requested sha. Review posted on PR #11 (COMMENT event; actor is
PR author so GitHub rejects `event=APPROVE`; marker is still
`CURSOR_REVIEW: APPROVE` + full sha).
**Base:** `origin/main` @ `f0d19d588a3ceae4ade95ce2184b2851c89a6a3f`
**Delivery:** exactly one PR from `cursor/**` (this plan/receipt). No commits
on the duo branch; no new implementation PR; no merge. DSH verifies the
head-bound review + portable checks; João/CoS merges #11.

## 1. Objective

Re-review PR #11 at its current head only, post one head-bound
`CURSOR_REVIEW: APPROVE` or `CURSOR_REVIEW: REQUEST_CHANGES` (with BLOCKING
count) naming the full head sha, and record the outcome in this plan/task pair.

Done means: review visible on PR #11 bound to the reviewed sha; this receipt PR
limited to `agents/PLAN.md` + `agents/TASKS.md`; `make check` green; DSH §6
exact check exits 0; no edit to `deploy/opencode/**` or apply-script paths in
this receipt.

## 2. Scope

- **In:** `agents/PLAN.md`, `agents/TASKS.md` (review receipt + DSH verify);
  head-bound review comment on existing PR #11 (not a new PR).
- **Out:** no code change on #11; no push to the duo branch; no second
  implementation PR; no touch of open PR #22 AFM paths; no merge, deploy,
  flash, hardware/LAN, or `main` push; do not create/edit
  `agents/STATE.json`, `agents/DIGEST.md`, `agents/DECISIONS.md`,
  `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Step 0 — open/merged landscape (recorded)

| Source | Finding |
|---|---|
| Open PRs | **#11** LA-CFG-1 opencode — **this review target**. **#22** lattice-reland-1 / LAT-AFM-1 — do not touch. |
| Target head | `3b48af6b54121c1fce6080765b7e7f0c28468b43` (unchanged vs task card). |
| Prior review | `CURSOR_REVIEW: APPROVE` on `9947344e` only — **invalid for current head**. |
| Diff vs `main` | Exactly 4 files, +705/−0: `deploy/opencode/README.md`, `deploy/opencode/opencode.json.template`, `scripts/apply-opencode-config.sh`, `scripts/tests/test_apply_opencode_config.sh`. |
| Merge commit | `3b48af6` forward-merged `main`; LA-CFG-1 blobs byte-identical to `9947344e`. PLAN/TASKS conflicts kept main's LA-DOC-1 content (no longer in #11 patch). |
| Issues | none opened for this review task; driven by CoS/JD card. |
| STATE tasks | no `agents/STATE.json` on checkout. |
| `origin/main` sha | `f0d19d588a3ceae4ade95ce2184b2851c89a6a3f` |

## 4. Review findings (head `3b48af6b`)

| Check | Result |
|---|---|
| Head moved since requested sha? | **No** — still `3b48af6b54121c1fce6080765b7e7f0c28468b43` |
| Scope fence (4 files only) | pass |
| Forbidden state files in PR | pass (absent) |
| Template: frontend URL only, allowlist, default `gemma4:26b`, no `:cloud` | pass |
| Apply script: dry-run default, bak/rollback, validate-before-write | pass |
| PATH note: `~/.opencode/bin`, Homebrew, `1.15.10`, do-not-uninstall | pass |
| Fixtures (temp HOME) | `25 passed, 0 failed` |
| `make check` on detached `3b48af6` | docs-lint OK, secret-scan OK, exit 0 |
| CI `make check` on head | SUCCESS |
| BLOCKING | **0** |

**Non-blocking (João):** Q-lacfg1-real-ip, Q-lacfg1-m1-apply, Q-lacfg1-path,
Q-lacfg1-guard-source, Q-lacfg1-cloud-removal, Q-lacfg1-merge — recorded on the
PR review; agents do not decide.

## 5. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Step 0 landscape | Open PRs + head sha + prior review invalidity recorded | cursor | done |
| M2 | Review head `3b48af6b` | Fixtures + make check + scope; BLOCKING count | cursor | done |
| M3 | Post head-bound review | `CURSOR_REVIEW: APPROVE` + full sha on PR #11 | cursor | done |
| M4 | Plan/task receipt | This file + `agents/TASKS.md` with owner + verify per row | cursor | done |
| M5 | Portable check | `make check` exits 0 on the receipt PR | cursor | done |
| M6 | DSH verify | Exact check in §7 exits 0 (`cos-review-lattice-11-1-ok`) | dsh | ready |
| M7 | Merge #11 | João/CoS merges PR #11 (**Q-lacfg1-merge**) | gate:jd | gate |

## 6. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Confirm PR #11 head sha; note if moved past `3b48af6b` | cursor | — | `gh pr view 11 --json headRefOid` |
| — | Review 4-file patch + run fixtures + `make check` on head | cursor | above | fixtures OK; `make check` exit 0 |
| — | Post head-bound `CURSOR_REVIEW: APPROVE` / `REQUEST_CHANGES` | cursor | above | review `commit_id` = reviewed sha |
| — | Rewrite `agents/PLAN.md` + `agents/TASKS.md` as review receipt | cursor | above | diff ⊆ plan/tasks |
| — | Run `make check` on receipt PR; paste in PR body | cursor | above | `make check` → docs-lint OK, secret-scan OK |
| — | Run the exact check in §7 on the receipt-PR head | dsh | above | §7 exits 0; `cos-review-lattice-11-1-ok` |
| — | Merge PR #11 (**Q-lacfg1-merge**) | gate:jd | DSH verify + APPROVE | João/CoS only; no agent merge |

**No DSH implementation / hardware step for this review task.** Host apply +
PATH edit remain `gate:hardware` on #11 (Q-lacfg1-m1-apply), not part of this
receipt.

## 7. Exact check DSH must run

Portable and hardware-free; run from the **receipt** task branch (`cursor/**`),
and also confirm the review on PR #11.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be cursor/**"; exit 1 ;;
esac

EXPECTED_PR11_HEAD=3b48af6b54121c1fce6080765b7e7f0c28468b43
CURRENT=$(gh pr view 11 --repo pegamonstro/ai-tools-inference-lattice --json headRefOid -q .headRefOid)
echo "pr11-head=$CURRENT"
if [ "$CURRENT" != "$EXPECTED_PR11_HEAD" ]; then
  echo "FAIL: PR #11 head moved; re-review required (expected $EXPECTED_PR11_HEAD)"
  exit 1
fi
echo "pr11-head-stable-ok"

# Head-bound Cursor review must name this sha and APPROVE with BLOCKING: 0
# (gh --jq does not accept jq --arg; embed the sha in the filter string.)
REVIEW_HITS=$(gh api repos/pegamonstro/ai-tools-inference-lattice/pulls/11/reviews --paginate \
  --jq "[.[] | select(.commit_id == \"$EXPECTED_PR11_HEAD\") | select(.body | test(\"CURSOR_REVIEW: APPROVE\")) | select(.body | test(\"BLOCKING: 0\"))] | length")
if [ "${REVIEW_HITS:-0}" -lt 1 ]; then
  echo "FAIL: no head-bound CURSOR_REVIEW APPROVE on $EXPECTED_PR11_HEAD"
  exit 1
fi
echo "head-bound-approve-ok"

echo "--- receipt PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/cos-review-lattice-11-1-files.txt
while IFS= read -r f; do
  case "$f" in
    agents/PLAN.md|agents/TASKS.md) ;;
    *) echo "FAIL: unexpected path $f"; exit 1 ;;
  esac
done < /tmp/cos-review-lattice-11-1-files.txt
test -s /tmp/cos-review-lattice-11-1-files.txt
echo "diff-fence-ok"

! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/cos-review-lattice-11-1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

# Must not touch #11 implementation or #22 AFM paths in this receipt
! grep -Eq '^(deploy/opencode/|scripts/apply-opencode-config\.sh|scripts/tests/test_apply_opencode_config\.sh|cmd/lattice-gateway/providers|docs/specs/lattice-afm-provider\.md|scripts/afm_bench\.py|README\.md)' /tmp/cos-review-lattice-11-1-files.txt \
  && echo "open-pr-paths-untouched-ok"

echo "--- portable check ---"
make check

# Reconfirm #11 fixtures still green at the reviewed head (read-only)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
gh api "repos/pegamonstro/ai-tools-inference-lattice/tarball/$EXPECTED_PR11_HEAD" \
  | tar -xz -C "$TMP" --strip-components=1
bash "$TMP/scripts/tests/test_apply_opencode_config.sh" | tee /tmp/cos-review-lattice-11-1-fixtures.txt
grep -q 'fixtures: 25 passed, 0 failed' /tmp/cos-review-lattice-11-1-fixtures.txt
grep -q 'test_apply_opencode_config: OK' /tmp/cos-review-lattice-11-1-fixtures.txt
echo "pr11-fixtures-ok"

echo "cos-review-lattice-11-1-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `pr11-head-stable-ok`,
`head-bound-approve-ok`, `diff-fence-ok`, `forbidden-state-absent-ok`,
`diff-check-ok`, `open-pr-paths-untouched-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, `pr11-fixtures-ok`, and
`cos-review-lattice-11-1-ok`.

**Hardware:** not required for this review receipt. No `gate:hardware` step
here. Do not apply OpenCode config on M1, edit PATH, or touch rpi4/LAN.

## 8. Open questions for João

- [ ] **Q-lacfg1-merge** — merge PR #11 after this head-bound APPROVE + DSH
      verify. Agents never merge.
- [ ] **Q-lacfg1-real-ip** — allow the literal `100.80.26.89` in
      `deploy/opencode/`, or switch to placeholder/env substitution.
- [ ] **Q-lacfg1-m1-apply** — host apply + PATH edit behind `gate:hardware`
      (separate from this review).
- [ ] **Q-lacfg1-path** — confirm canonical managed directory / startup file.
- [ ] **Q-lacfg1-guard-source** — confirm authoritative guard allowlist source.
- [ ] **Q-lacfg1-cloud-removal** — confirm live M1 file has no cloud-tagged
      model after apply.
- [ ] **Q-cos-review-lattice-11-1-receipt-merge** — merge this review-receipt
      PR after DSH §6. Agents never merge.
