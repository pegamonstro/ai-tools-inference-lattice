# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent (architect/planner).** DSH never edits this file
> on `main`; changes arrive by PR. Last updated: 2026-12-24.

**Task id:** `ai-tools-inferen-claude-assistant-76e512`
**Goal:** LAT-AFM-1 (retry) — build the `kind=afm` provider exactly per merged
LAT-AFM-0 spec (lattice #9), default OFF, AFM via the 127.0.0.1 signed helper,
mocked-helper unit tests, README provider table update; continue EXISTING
PR #16 on its branch.
**Verdict:** **NO-OP / SUPERSEDED.** Full LAT-AFM-1 is already merged on `main`
via **PR #22** (merged 2026-12-16), and **PR #16 is CLOSED unmerged**
(2026-12-14, `mergedAt: null`), so the brief's "continue EXISTING PR #16 on
its branch" cannot be carried out. This PR is a docs-only scoping receipt:
no source code, tests, config, scripts, or README changes.
**Base:** `origin/main` @ `c39fd9cb3372dcbe651577c1ddbe763b727ef218`.
**Delivery:** exactly one PR from `duo/**` (DSH plan fallback — Cursor over
monthly pace), branch `duo/ai-tools-inferen-claude-assistant-76e512`.
Cursor reviews on the exact head; João/CoS merges via runner safe-merge.
Never merge/deploy/flash/LAN/`main` push by an agent.

## 0. Step 0 — duplicate / landed check (evidence)

| Row | Evidence | Verdict |
|---|---|---|
| **LAT-AFM-0 spec** (lattice #9) | PR **#9** "docs(spec): LAT-AFM-0 Apple Foundation Models provider (kind afm)" — **MERGED** 2026-12-01; merge commit `3b6cd23`; spec on `main` at `docs/specs/lattice-afm-provider.md` | **landed** |
| **LAT-AFM-1 implementation** | PR **#22** "feat(gateway): revive kind=afm provider behind config (lattice-reland-1 / LAT-AFM-1)" — **MERGED** 2026-12-16; merge commit `ed80a68`; `main` head `c39fd9c`; `case "afm":` present in `cmd/lattice-gateway/providers.go:114,195`; AFM provider + mocked-helper tests + README row all on `main` | **already delivered — do not re-implement** |
| **PR #16** (the earlier LAT-AFM-1 attempt) | head branch `duo/lat-afm-1`, state **CLOSED**, `mergedAt: null`, closed 2026-12-14 — cannot be "continued"; its content was superseded by #22 | **not continuable** |
| Other rows in the brief | Brief lists only LAT-AFM-1 retry; no other issue/row named | **N/A — not in this PR** |

**Result:** stop. Deliver a NO-OP receipt only. Do not open a second
implementation PR and do not re-add `kind=afm` code that is already on `main`.

## 1. Objective

Record that **LAT-AFM-1 is already satisfied on `main` by merged PR #22**, and
that the retry brief's instruction to continue PR #16 is impossible because
#16 is closed. Done means: this scoping receipt (spec record + refreshed
plan/task view) on one PR; `make check` green; the AFM mocked-helper unit
suite still green with no code change in this PR; DSH exact check exits 0;
Cursor review reports `BLOCKING: 0`. No live AFM enablement.

## 2. Scope

- **In:** `docs/specs/ai-tools-inferen-claude-assistant-76e512.md` (scoping
  record), `agents/PLAN.md`, `agents/TASKS.md` (this refresh).
- **Out:** no edit to `cmd/lattice-gateway/providers.go`,
  `cmd/lattice-gateway/providers_test.go`,
  `docs/specs/lattice-afm-provider.md`, `scripts/afm_bench.py`, `README.md`,
  or `deploy/gateway-providers.json`; no live AFM / helper start / config flip
  / `--live` benchmark; no merge, deploy, flash, hardware/LAN, or `main` push.
  Do not create/edit `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `.cursor/rules/duo.mdc`, or commit `RUN.md`.
- **Absent on this checkout (do not create):** `.cursor/rules/duo.mdc`,
  `agents/STATE.json`, `agents/DECISIONS.md`, `agents/DIGEST.md`.

## 3. Acceptance trace (all already satisfied on `main`)

The brief lists no additional acceptance criteria; the five goal items are
traced against `main` @ `c39fd9c`:

| Goal item | Where satisfied on `main` | Status |
|---|---|---|
| `kind=afm` provider per merged LAT-AFM-0 (#9) | `loadProviders` `case "afm":` → `newAFMProvider` — `cmd/lattice-gateway/providers.go:114-120`; `AFMProvider` + endpoint parser + unary/SSE client — `:470-790`; spec status — `docs/specs/lattice-afm-provider.md:3` | done |
| default **OFF** | empty `LATTICE_GATEWAY_PROVIDERS` → legacy Ollama-only — `providers.go:80-83`; tracked `deploy/gateway-providers.json:3-10` has no `afm` row; README default **off** — `README.md:41`; tests `TestAFMProviderDisabledByDefault` / `TestAFMProviderAbsentWhenConfigOmitsIt` — `providers_test.go:487-512` | done |
| AFM only via loopback / `unix://` signed helper | `parseAFMEndpoint` rejects non-loopback URLs and relative sockets — `providers.go:482-538`, incl. dial-time loopback re-check `:523-537`; helper binding contract — `lattice-afm-provider.md:23-30,50-62` | done (Gateway side; helper binary deliberately outside repo — spec `:62,97-99`) |
| unit tests with mocked helper | `providers_test.go:487-760`, 11 AFM tests: `TestAFMProviderDisabledByDefault`, `TestAFMProviderAbsentWhenConfigOmitsIt`, `TestLoadProvidersRegistersLoopbackAFM`, `TestLoadProvidersRejectsNetworkAFMEndpoint`, `TestParseAFMEndpointAcceptsLocalOnlyShapes`, `TestParseAFMEndpointRejectsEverythingRoutable`, `TestAFMProviderExecuteAgainstMockHelper`, `TestAFMProviderExecuteFailsLoudOnHelperError`, `TestAFMProviderExecuteStream`, `TestAFMProviderSerialisesCompletions`, `TestAFMProviderDialsUnixSocket` | done |
| README provider table update | `README.md:29-50`, `afm` row default **off** at `:41` | done |

Concurrency-1 licence gate (`acquire` — `providers.go:585-598`) is covered by
`TestAFMProviderSerialisesCompletions` (`providers_test.go:669-733`); AFM is
announced chat-only (`providers.go:195-199`).

## 4. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M0 | Step 0 duplicate check | PR #9/#16/#22 states + merge commits recorded; `origin/main` sha recorded | cursor | done |
| M1 | Spot-check main | `case "afm":`, loopback parser, 11 mocked-helper tests, deploy default-off, README off row all present on `c39fd9c` | cursor | done |
| M2 | Plan/task view | This file + `agents/TASKS.md` list every row with owner + verify | cursor | done |
| M3 | Portable check | `make check` exits 0 on the PR head | cursor | done |
| M4 | AFM unit suite | `go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'` exits 0 (mocked helper only) | cursor | done |
| M5 | DSH verify | Exact check in §6 exits 0 on the PR head (`ai-tools-inferen-claude-assistant-76e512-exact-ok`) | dsh | ready |
| M6 | Review | Cursor review of exact head reports `BLOCKING: 0` | cursor | ready |
| M7 | Merge | Runner safe-merge after review (**Q-76e512-merge**) | gate:jd | gate |
| M8 | Live enable | AFM helper / §7 acceptance / kill-switch — **not this PR** (**Q-76e512-live**) | gate:jd | gate |

## 5. Task breakdown

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Step 0: scan merged/open PRs; confirm #9 spec, #22 implementation, #16 closed; record `origin/main` sha | owner:cursor | — | §0 table; `gh pr view 16 --json state,mergedAt`; `git merge-base --is-ancestor ed80a68 origin/main` |
| — | Spot-check `main`: `case "afm":`, loopback/`unix://` parser, 11 mocked-helper tests, deploy default-off, README off row | owner:cursor | Step 0 | `grep -n 'case "afm":' cmd/lattice-gateway/providers.go`; `! grep -n '"kind".*"afm"' deploy/gateway-providers.json`; `grep -n '| \`afm\` |.*\*\*off\*\*' README.md` |
| — | Write scoping record `docs/specs/ai-tools-inferen-claude-assistant-76e512.md` (evidence, acceptance trace, follow-ups, open questions, exact check) | owner:cursor | Spot-check | `test -f docs/specs/ai-tools-inferen-claude-assistant-76e512.md` |
| — | Refresh `agents/PLAN.md` + `agents/TASKS.md` as the NO-OP receipt (owner + verify each row) | owner:cursor | Spot-check | `git diff --name-only origin/main...HEAD` ⊆ three receipt files |
| — | Run `make check` on the PR head; paste command + output in PR body | owner:cursor | above | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| — | Re-run AFM mocked-helper unit tests (never `--live` bench, never start helper) | owner:cursor | above | `go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'` |
| — | Run the exact check in §6 on the PR head; mirror output in PR body | owner:dsh | above | §6 exits 0; `ai-tools-inferen-claude-assistant-76e512-exact-ok` |
| — | Cursor review of exact head → `CURSOR_REVIEW: APPROVE`, `BLOCKING: 0` | owner:cursor | DSH verify | review reports `BLOCKING: 0` |
| — | Merge via runner safe-merge (**Q-76e512-merge**) | gate:jd | review | João/CoS / runner only; no agent merge |
| — | Live AFM enable / helper / §7 / benchmark (**Q-76e512-live**) | gate:jd | merge | Out of scope; AFM stays OFF |

**No DSH implementation / hardware step.** There is no `gate:hardware` work:
the provider is already on `main`, and enabling AFM remains a separate João
operator gate (spec §4/§7, `docs/specs/lattice-afm-provider.md:125-137,171-183`).

## 6. Exact check DSH must run

Portable and hardware-free; run from the task branch (PR head). **Do not**
start the helper, flip providers config, or run `scripts/afm_bench.py --live`.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*|cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be duo/** (DSH fallback) or cursor/**"; exit 1 ;;
esac

DOC=docs/specs/ai-tools-inferen-claude-assistant-76e512.md
test -f "$DOC" && echo "doc-present-ok"

echo "--- task-PR diff fence (receipt only) ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/76e512-files.txt
while IFS= read -r f; do
  case "$f" in
    "$DOC"|agents/PLAN.md|agents/TASKS.md) ;;
    *) echo "FAIL: unexpected path $f"; exit 1 ;;
  esac
done < /tmp/76e512-files.txt
test -s /tmp/76e512-files.txt
echo "diff-fence-ok"

! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/76e512-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- LAT-AFM-1 already merged on origin/main (offline) ---"
git merge-base --is-ancestor 045cd2dbf000be98c0da1ae39dd1b2c9a1f8a7da origin/main \
  && echo "afm-commit-ancestor-ok"
git merge-base --is-ancestor ed80a6838e0e66f0eb1056914b694e5f59d742b5 origin/main \
  && echo "pr22-merge-ancestor-ok"
grep -n 'case "afm":' cmd/lattice-gateway/providers.go
grep -n -E '^func (TestAFM|TestLoadProvidersRegistersLoopbackAFM|TestLoadProvidersRejectsNetworkAFMEndpoint|TestParseAFMEndpoint)' \
  cmd/lattice-gateway/providers_test.go
! grep -n '"kind"[[:space:]]*:[[:space:]]*"afm"' deploy/gateway-providers.json \
  && echo "deploy-default-off-ok"
grep -n '| `afm` |.*\*\*off\*\*' README.md && echo "readme-afm-off-ok"
grep -n 'Implemented behind config (LAT-AFM-1)' docs/specs/lattice-afm-provider.md \
  && echo "spec-status-ok"

echo "--- PR state evidence (read-only; skipped if gh absent) ---"
if command -v gh >/dev/null 2>&1; then
  gh pr view 16 --json number,state,mergedAt,headRefName \
    --jq '"#16 \(.state) mergedAt=\(.mergedAt) head=\(.headRefName)"'
  gh pr view 22 --json number,state,mergedAt,mergeCommit,headRefName \
    --jq '"#22 \(.state) mergedAt=\(.mergedAt) merge=\(.mergeCommit.oid) head=\(.headRefName)"'
  gh pr view 9 --json number,state,mergedAt --jq '"#9 \(.state) mergedAt=\(.mergedAt)"'
fi

echo "--- portable check ---"
make check

echo "--- mocked-helper AFM unit suite (no live helper) ---"
GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}" \
  go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'

echo "ai-tools-inferen-claude-assistant-76e512-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `doc-present-ok`,
`diff-fence-ok`, `forbidden-state-absent-ok`, `diff-check-ok`,
`afm-commit-ancestor-ok`, `pr22-merge-ancestor-ok`, `deploy-default-off-ok`,
`readme-afm-off-ok`, `spec-status-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, the AFM Go suite passing, and
`ai-tools-inferen-claude-assistant-76e512-exact-ok`. PR-state lines must read
`#16 CLOSED mergedAt=null`, `#22 MERGED` with merge commit
`ed80a6838e0e66f0eb1056914b694e5f59d742b5`, and `#9 MERGED`.

**Hardware:** not required. No `gate:hardware` step: no LAN, no Mac helper, no
live AFM, no benchmark run.

## 7. Open questions for João

- [ ] **Q-76e512-superseded** — accept this task as **NO-OP / superseded by
      merged PR #22** (close without further implementation), or authorise a
      specific follow-up task instead?
- [ ] **Q-76e512-followups** — award follow-up tasks for: spec §6 docs not
      updated by LAT-AFM-1 (operations manual, architecture handbook,
      `lattice-mlx-provider.md` kinds table, user guide); missing
      `docs/README.md` spec index row; deferred PR #16 MINORs (helper non-200
      `500` vs spec `503`, benchmark key-presence-only schema check); wiring
      `go test ./...` into CI (today CI is docs-lint + secret-scan only)?
- [ ] **Q-76e512-merge** — merge this docs-only receipt via runner safe-merge
      after DSH verify and Cursor review on the current head. Agents never merge.
- [ ] **Q-76e512-live** — any live AFM enable (helper install/sign on the Mac,
      providers JSON `kind: "afm"`, L1/L2/L3 kill-switch flip, spec §7
      acceptance, `scripts/afm_bench.py --live`) remains a separate operator
      gate, still **OFF**; not authorised by this PR.
- [ ] The five LAT-AFM-0 spec open questions remain open and unchanged
      (`docs/specs/lattice-afm-provider.md:198-204`): helper
      implementation/signing, mapped-but-down fail-loud vs local re-resolve,
      provenance tag/telemetry field, capability alias vs literal model ids,
      and Part C L1/L2/L3 naming parity.
