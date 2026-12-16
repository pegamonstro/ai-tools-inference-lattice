# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-16.

**Task id:** `lattice-reland-1`
**Goal:** RE-LAND cancelled stuck work for `ai-tools-inference-lattice`
(JD t1166u/t1167u/t2098s10467 cancelled 15 Dec 2026). This ONE job replaces
them. Step 0: drop any row already landed / superseded / covered by an open PR;
of remaining rows take at most 3 highest-value (KEEP rows first); deliver as
ONE combined PR. KEEP rows revive tagged work — do not rewrite from scratch.
**Base:** `origin/main` @ `f0d19d5` (Merge PR #23) when this plan lands.
Rebased past #23 so PLAN/TASKS own `lattice-reland-1` again (architect file).
**Delivery:** exactly one PR from `cursor/**` (this plan). DSH verifies on
vega-2; João/CoS merges via runner safe-merge after `CURSOR_REVIEW: APPROVE`.
Never merge/deploy/flash/LAN/`main` push by an agent.

## 0. Step 0 — duplicate / landed check (evidence)

| Row | Evidence | Verdict |
|---|---|---|
| **LAT-AFM-1** (KEEP; cancelled-candidate `lat-afm-1`, PR #16 CLOSED) | Spec LAT-AFM-0 landed as lattice **#9** (merged). Provider **code** not on `origin/main` (`git grep -i afm origin/main -- '*.go'` → only a comment in `ready.go`; no `case "afm"` in `providers.go`). PR **#16** closed unmerged 2026-12-14 (`mergedAt: null`). Open PR **#11** is LA-CFG-1/opencode only — does not cover AFM. Tag `archive-wip/lat-afm-1` @ `6bccc53` holds the WIP snapshot. | **DELIVER** (revive) |
| Other candidate rows from cancelled JD batch | User brief listed only this KEEP row for this job; no additional row source docs under `docs/status` or `docs/scouts` (those dirs absent). | **N/A — not in this PR** |

**Result:** 1 row remains → deliver LAT-AFM-1 only (under the “at most 3” cap). Not a NO-OP.

## 1. Objective

Revive and land **LAT-AFM-1**: Gateway `kind: "afm"` exactly per merged LAT-AFM-0
spec (`docs/specs/lattice-afm-provider.md` / lattice #9), **default OFF** behind
config, talking to AFM only through the 127.0.0.1 / Unix-socket signed helper;
mocked-helper unit tests; tiny dry-run-default benchmark script. **Never**
enable live AFM, flip config, start the helper, or run the live benchmark.

Done means: provider code + tests + docs on a `cursor/**` PR; `make check`
green; AFM unit tests green; deploy providers JSON still has no `afm` entry;
DSH exact check exits 0; merge only after `CURSOR_REVIEW: APPROVE` + runner
safe-merge (**Q-lattice-reland-1-merge**).

## 2. Scope

- **In (KEEP revive from `archive-wip/lat-afm-1`):**
  `cmd/lattice-gateway/providers.go`,
  `cmd/lattice-gateway/providers_test.go`,
  `docs/specs/lattice-afm-provider.md` (status → implemented, default OFF),
  `scripts/afm_bench.py` (dry-run default; not wired into `make check`),
  `README.md` Providers table (AFM row default **off**); preserve later
  main-only README readiness prose that the archive predated.
  `agents/PLAN.md`, `agents/TASKS.md`.
- **Out:** live AFM enablement; config flip; helper start; live
  `scripts/afm_bench.py --live`; edits to `deploy/gateway-providers.json`;
  runner/caps/budgets/STATE/GATES; merge/deploy/flash/hardware/LAN/`main`
  push; do not create/edit `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M0 | Step 0 | Per-row evidence table above; drop landed/superseded; pick ≤3 | cursor | done |
| M1 | Revive | Checkout tagged KEEP files onto `origin/main`; README merge keeps readiness | cursor | done |
| M2 | Plan/task view | This file + `agents/TASKS.md` with owner + verify each row | cursor | done |
| M3 | Portable check | `make check` exits 0 | cursor | done |
| M4 | Go unit tests | `go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'` exits 0 (mocked helper only) | cursor | done |
| M5 | DSH verify | Exact check in §6 exits 0 on the PR head (`lattice-reland-1-exact-ok`) | dsh | ready |
| M6 | Review | `CURSOR_REVIEW: APPROVE` on current head; `BLOCKING: 0` | cursor | ready |
| M7 | Merge | Runner safe-merge after approve (**Q-lattice-reland-1-merge**) | gate:jd | gate |
| M8 | Live enable | AFM kill-switch / §7 acceptance / helper deploy — **not this PR** | gate:jd | gate |

## 4. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Step 0: main / merged / open PR scan per row; record evidence | cursor | — | §0 table; `gh pr view 16 --json state,mergedAt` |
| — | Revive KEEP files from `archive-wip/lat-afm-1`; fix README drift | cursor | Step 0 | `git diff --name-only origin/main...HEAD` lists KEEP paths |
| — | Update `agents/PLAN.md` + `agents/TASKS.md` (owner + verify) | cursor | revive | files present; task id `lattice-reland-1` |
| — | `make check` on PR head; paste in PR body | cursor | above | `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| — | Re-run archived AFM unit tests (mocked helper); never `--live` bench | cursor | revive | `go test ./cmd/lattice-gateway/ -count=1` |
| — | Run exact check in §6 on task-PR head | dsh | above | §6 exits 0; `lattice-reland-1-exact-ok` |
| — | Cursor review of exact head → `CURSOR_REVIEW: APPROVE` | cursor | DSH verify | `BLOCKING: 0` |
| — | Merge via runner safe-merge (**Q-lattice-reland-1-merge**) | gate:jd | approve | João/CoS / runner only; no agent merge |
| — | Live AFM enable / helper / §7 (**Q-lattice-reland-1-enable**) | gate:jd | merge | Out of scope; JD hold stands |

## 5. Interfaces and constraints

- **Contract:** merged LAT-AFM-0 (`docs/specs/lattice-afm-provider.md` via #9).
- **Default OFF:** empty `LATTICE_GATEWAY_PROVIDERS` → Ollama-only; no `afm`
  route unless an operator adds `kind: "afm"`. `deploy/gateway-providers.json`
  must remain without an `afm` entry in this PR.
- **Local-only helper:** startup rejects any non-loopback / non-`unix://`
  absolute socket endpoint.
- **Concurrency 1:** provider-level gate; covered by unit test.
- **Benchmark:** `scripts/afm_bench.py` dry-run by default; not in `make check`;
  agents must not pass `--live` / `AFM_BENCH_LIVE=1`.
- **Build/test:** `make check` = docs lint + secret scan. Go tests are required
  for this KEEP row but stay off CI until João gates CI expansion.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `main` push, a merge, a deploy, a
  flash, hardware/LAN, live AFM, config flip, helper start.

## 6. Exact check DSH must run

Portable and hardware-free; run from the task branch. **Do not** start the
helper, flip providers config, or run `scripts/afm_bench.py --live`.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be cursor/**"; exit 1 ;;
esac

echo "--- KEEP artifacts present ---"
test -f cmd/lattice-gateway/providers.go
test -f cmd/lattice-gateway/providers_test.go
test -f scripts/afm_bench.py
test -f docs/specs/lattice-afm-provider.md
rg -n 'case "afm":' cmd/lattice-gateway/providers.go
rg -n 'func TestAFMProviderDisabledByDefault' cmd/lattice-gateway/providers_test.go
rg -n 'DRY RUN BY DEFAULT' scripts/afm_bench.py
rg -n 'Implemented behind config \(LAT-AFM-1\)' docs/specs/lattice-afm-provider.md
echo "artifacts-ok"

echo "--- default OFF (deploy + empty config) ---"
! rg -n '"kind"[[:space:]]*:[[:space:]]*"afm"' deploy/gateway-providers.json
go test ./cmd/lattice-gateway/ -count=1 -run 'TestAFMProviderDisabledByDefault|TestAFMProviderAbsentWhenConfigOmitsIt'
echo "default-off-ok"

echo "--- mocked-helper unit suite ---"
go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'
echo "afm-unit-ok"

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/lattice-reland-1-files.txt
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md)|deploy/gateway-providers\.json)$' /tmp/lattice-reland-1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "--- bench stays dry (script only; do not --live) ---"
python3 scripts/afm_bench.py | tee /tmp/afm-bench-dry.txt
grep -qi 'dry' /tmp/afm-bench-dry.txt || grep -qi 'not live\|plan\|dry.run\|DRY' /tmp/afm-bench-dry.txt
echo "bench-dry-ok"

echo "lattice-reland-1-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `artifacts-ok`, `default-off-ok`,
`afm-unit-ok`, `forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, `bench-dry-ok`, and `lattice-reland-1-exact-ok`.

**Hardware:** not required for this PR. No `gate:hardware` step. Live AFM /
helper / Mac M6 enablement is **Q-lattice-reland-1-enable** (out of scope).

## 7. Open questions for João

- [ ] **Q-lattice-reland-1-merge** — merge this PR via runner safe-merge after
      DSH verify + `CURSOR_REVIEW: APPROVE` on the current head. Agents never merge.
- [ ] **Q-lattice-reland-1-enable** — any live AFM enable (providers JSON,
      helper LaunchAgent, kill-switch flip, §7 acceptance, live bench) remains
      blocked by the existing JD hold; not authorised by this PR.
- [ ] **Q-lattice-reland-1-ci-go** — whether to wire `go test ./...` into CI
      `make check` later (today CI stays docs-lint + secret-scan only).
