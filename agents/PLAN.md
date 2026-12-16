# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-16.

**Task id:** `lat-local-coder-alias-1`
**Goal:** LAT-LOCAL-CODER-ALIAS-1 — make the `local-coder` capability alias
resolve to an installed local model and never fall back to a cloud model
(JD t2059s10213, 12 Dec 2026 22:14 Lisbon).
**Verdict:** **NO-OP.** Equivalent work already merged as PR #18 onto
`origin/main`. This PR is the Step 0 duplicate-check receipt only — no control
code, no alias retarget, no new tests.
**Base:** `origin/main` @ `9025a6534b56e30c73b80bc731e1f55b39ba2ee5`
(merge of #21; ancestor of #18 merge `ade1ba630dda54c25af8a2108f4553c391d6247e`).
**Delivery:** exactly one PR from `cursor/**` (this plan). DSH verifies the
NO-OP receipt; João/CoS merges. Never merge/deploy/flash/LAN/`main` push by an
agent.

## 1. Objective

Record that LAT-LOCAL-CODER-ALIAS-1 is already satisfied on `main` by merged
PR #18 (`fix(control): keep local-coder alias local-only`), so this task must
**not** re-implement the alias map, `LATTICE_LOCAL_ONLY_ALIASES`,
`docs/local-only-aliases.md`, or `alias_test.go`.

Done means: Step 0 evidence in this plan + `agents/TASKS.md`; `make check`
green on the receipt PR; DSH §6 exact check exits 0; no edit to
`cmd/lattice-control/**` or `docs/local-only-aliases.md` in this PR.

## 2. Scope

- **In:** `agents/PLAN.md`, `agents/TASKS.md` (NO-OP receipt + DSH verify
  script).
- **Out:** no Go/code change; no edit to `docs/local-only-aliases.md` (already
  on main); no touch of open PR #11 paths (`deploy/opencode/**`,
  `scripts/apply-opencode-config.sh`, `scripts/tests/test_apply_opencode_config.sh`);
  no touch of open PR #22 / closed #16 AFM paths (`README.md`,
  `cmd/lattice-gateway/providers.go`, `providers_test.go`,
  `docs/specs/lattice-afm-provider.md`, `scripts/afm_bench.py`) beyond this
  architect-owned plan/task pair (PLAN/TASKS are intentionally rewritten per
  duo ownership); no merge, deploy, flash, hardware/LAN, or `main` push; do not
  create/edit `agents/STATE.json`, `agents/DIGEST.md`, `agents/DECISIONS.md`,
  `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Step 0 — duplicate check (recorded)

| Source | Finding |
|---|---|
| Open PRs | **#11** LA-CFG-1 opencode (deploy/scripts only) — do not touch. **#22** lattice-reland-1 / LAT-AFM-1 (AFM provider; successor of closed **#16**) — do not touch AFM files. No open PR re-implements LAT-LOCAL-CODER-ALIAS-1. |
| Merged PRs | **#18** `duo/lat-local-coder-alias-2` — **equivalent**. Title names LAT-LOCAL-CODER-ALIAS-1. Merged 2026-12-13; merge commit `ade1ba6` is an ancestor of current `origin/main`. |
| Adjacent merged | #15 LAT-READINESS-1 (docs), #17 LAT-READY-1 (readiness) — not alias retarget / local-only guarantee. |
| Issues | none matching local-coder / local-brain / capability alias. |
| STATE tasks | no `agents/STATE.json` on checkout; nothing to list. |
| `origin/main` sha | `9025a6534b56e30c73b80bc731e1f55b39ba2ee5` |

**Acceptance already on main (spot-check against #18 / HEAD):**

| Criterion | On `main`? |
|---|---|
| `local-coder` local id = `qwen2.5-coder:7b` | yes (`cmd/lattice-control/main.go`) |
| Not hard-coded to `qwen3-coder:30b` | yes (docs follow-up only) |
| `LATTICE_LOCAL_ONLY_ALIASES` default on; alias never falls to `:cloud`/`-cloud`; loud 5xx with alias + refused cloud in body/telemetry | yes |
| Table-driven `alias_test.go` (not `main_test.go`) | yes |
| `docs/local-only-aliases.md` | yes |
| #11 / #16 files untouched by #18 | yes |

Result: **stop. NO-OP receipt.** Do not open a second implementation PR.

## 4. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Step 0 duplicate check | Open/merged PRs + STATE absence recorded; `origin/main` sha recorded; equivalent = #18 | cursor | done |
| M2 | Spot-check main | Alias constant, local-only flag, docs, tests present on HEAD | cursor | done |
| M3 | Plan/task view | This file + `agents/TASKS.md` list every row with owner + verify | cursor | done |
| M4 | Portable check | `make check` exits 0 on the receipt PR | cursor | ready |
| M5 | DSH verify | Exact check in §6 exits 0 (`lat-local-coder-alias-1-noop-ok`) | dsh | ready |
| M6 | Review | Cursor review of exact head reports `BLOCKING: 0` | cursor | ready |
| M7 | Merge | João/CoS merges the NO-OP receipt (**Q-lat-local-coder-alias-1-noop-merge**) | gate:jd | gate |

## 5. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Step 0: list open/merged PRs; note absent STATE; record `origin/main` sha; identify #18 as equivalent | cursor | — | §3 table; `git merge-base --is-ancestor ade1ba6 origin/main` |
| — | Spot-check: `local-coder` → `qwen2.5-coder:7b`; `docs/local-only-aliases.md` exists; `alias_test.go` exists | cursor | Step 0 | `rg` / `test -f` on main HEAD |
| — | Rewrite `agents/PLAN.md` + `agents/TASKS.md` as NO-OP receipt | cursor | above | `git diff --name-only origin/main...HEAD` ⊆ plan/tasks |
| — | Run `make check`; paste command + output in PR body | cursor | above | `make check` → docs-lint OK, secret-scan OK |
| — | Run the exact check in §6 on the task-PR head | dsh | above | §6 exits 0; `lat-local-coder-alias-1-noop-ok` |
| — | Merge this NO-OP receipt (**Q-lat-local-coder-alias-1-noop-merge**) | gate:jd | DSH verify | João/CoS only; no agent merge |

**No DSH implementation / hardware step.** There is no `gate:hardware` work for this task: the fix is already on `main`, and the original issue forbids deploy/restart/Ollama/host config.

## 6. Exact check DSH must run

Portable and hardware-free; run from the task branch (receipt PR head).

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be cursor/**"; exit 1 ;;
esac

BASE_SHA=9025a6534b56e30c73b80bc731e1f55b39ba2ee5
test "$(git merge-base HEAD origin/main)" = "$(git rev-parse origin/main)" \
  || test "$(git rev-parse origin/main)" = "$BASE_SHA" \
  || echo "note: origin/main moved since plan base $BASE_SHA (ok if still ancestor of HEAD)"

# Equivalent fix is on main
git merge-base --is-ancestor ade1ba630dda54c25af8a2108f4553c391d6247e origin/main
echo "pr18-on-main-ok"

# Spot-check acceptance already landed (no re-implementation in this PR)
rg -q 'local-coder.*qwen2.5-coder:7b' cmd/lattice-control/main.go
rg -q 'LATTICE_LOCAL_ONLY_ALIASES' cmd/lattice-control/main.go
test -f cmd/lattice-control/alias_test.go
test -f docs/local-only-aliases.md
! rg -q 'local-coder.*qwen3-coder:30b' cmd/lattice-control/main.go
echo "acceptance-on-main-ok"

echo "--- task-PR diff fence (receipt only) ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/lat-local-coder-alias-1-files.txt
# Only architect plan/task files may change
while IFS= read -r f; do
  case "$f" in
    agents/PLAN.md|agents/TASKS.md) ;;
    *) echo "FAIL: unexpected path $f"; exit 1 ;;
  esac
done < /tmp/lat-local-coder-alias-1-files.txt
test -s /tmp/lat-local-coder-alias-1-files.txt
echo "diff-fence-ok"

! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lat-local-coder-alias-1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

# Must not touch open #11 / AFM (#22/#16) implementation paths
! grep -Eq '^(README\.md|deploy/opencode/|scripts/apply-opencode-config\.sh|scripts/tests/test_apply_opencode_config\.sh|cmd/lattice-gateway/providers|docs/specs/lattice-afm-provider\.md|scripts/afm_bench\.py)' /tmp/lat-local-coder-alias-1-files.txt \
  && echo "open-pr-paths-untouched-ok"

echo "--- portable check ---"
make check

# Reconfirm control tests still green on the tree (no code change expected)
GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}" go vet ./cmd/lattice-control/...
GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}" go test ./cmd/lattice-control -count=1 \
  -run 'TestAlias|TestLocalOnly|TestRouteCapability|TestLiteral|TestLocalCoder|TestEnvBool|TestResolveModel'

echo "lat-local-coder-alias-1-noop-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `pr18-on-main-ok`,
`acceptance-on-main-ok`, `diff-fence-ok`, `forbidden-state-absent-ok`,
`diff-check-ok`, `open-pr-paths-untouched-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, Go vet/tests green, and
`lat-local-coder-alias-1-noop-ok`.

**Hardware:** not required. No `gate:hardware` step. Do not deploy, restart
control/gateway, touch M6/M1 Ollama, pull models, or change host config.

## 7. Open questions for João

- [ ] **Q-lat-local-coder-alias-1-noop-merge** — merge this NO-OP receipt after
      DSH verify. Agents never merge.
- [ ] **Q-lat-local-coder-alias-1-qwen3** — later task: switch `local-coder`
      local id to `qwen3-coder:30b` only after the tool-call benchmark passes
      (already documented in `docs/local-only-aliases.md`; not this PR).
- [ ] **Q-lat-local-coder-alias-1-main-test-fixture** — `main_test.go` still
      carries a test-local `qwen2.5-coder:3b` fixture (intentionally left alone
      by #18). Leave as-is, or clean up in a follow-up? Agents do not decide.
