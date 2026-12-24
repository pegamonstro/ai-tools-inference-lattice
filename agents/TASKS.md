# TASKS.md — LAT-AFM-1 retry (`ai-tools-inferen-claude-assistant-76e512`)

Source plan: `agents/PLAN.md`. Brief: build `kind=afm` per merged LAT-AFM-0
spec (lattice #9), default OFF, AFM via 127.0.0.1 signed helper,
mocked-helper unit tests, README provider table update; continue EXISTING
PR #16 on its branch.

**Verdict:** **NO-OP / SUPERSEDED.** Full LAT-AFM-1 already merged on
`origin/main` via **PR #22** (merge commit
`ed80a6838e0e66f0eb1056914b694e5f59d742b5`, 2026-12-16); LAT-AFM-0 spec merged
via **PR #9**; **PR #16 is CLOSED unmerged** (`mergedAt: null`), so it cannot
be continued. Base `origin/main` @
`c39fd9cb3372dcbe651577c1ddbe763b727ef218`.
**Kind:** docs-only scoping receipt (spec record + plan/task refresh); no Go,
test, config, script, or README change.
**Scope fence:** `docs/specs/ai-tools-inferen-claude-assistant-76e512.md`,
`agents/PLAN.md`, `agents/TASKS.md`.
**Do not touch:** `cmd/lattice-gateway/providers.go`,
`cmd/lattice-gateway/providers_test.go`,
`docs/specs/lattice-afm-provider.md`, `scripts/afm_bench.py`, `README.md`,
`deploy/gateway-providers.json` (already correct on main; AFM stays OFF).
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.** No `gate:hardware` step.
**Delivery:** exactly one PR from `duo/**` (DSH plan fallback), branch
`duo/ai-tools-inferen-claude-assistant-76e512`; DSH runs §6 verify; Cursor
reviews; João/CoS merges via runner safe-merge.

Status legend: `DONE` | `READY` | `GATE-JD` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Step 0 duplicate check: #9 spec merged, #22 implementation merged, #16 CLOSED; record `origin/main` sha `c39fd9c` | `gh pr view 16 --json state,mergedAt`; `git merge-base --is-ancestor ed80a68 origin/main` |
| T1 | owner:cursor | DONE | Spot-check main: `case "afm":` + loopback/`unix://` parser + concurrency gate; 11 mocked-helper tests; deploy JSON has no `afm`; README `afm` row **off**; spec status implemented behind config | `grep -n 'case "afm":' cmd/lattice-gateway/providers.go`; `! grep -n '"kind".*"afm"' deploy/gateway-providers.json`; `grep -n '\| `afm` \|.*\*\*off\*\*' README.md` |
| T2 | owner:cursor | DONE | Write scoping record `docs/specs/ai-tools-inferen-claude-assistant-76e512.md` (evidence, acceptance trace, drift/follow-ups, open questions, exact check) | `test -f docs/specs/ai-tools-inferen-claude-assistant-76e512.md` |
| T3 | owner:cursor | DONE | Refresh `agents/PLAN.md` + `agents/TASKS.md` as NO-OP receipt; every row has owner + verify | `git diff --name-only origin/main...HEAD` ⊆ three receipt files |
| T4 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in PR body | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| T5 | owner:cursor | DONE | Re-run archived AFM unit tests (mocked helper only); never `--live` bench | `go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'` |
| T6 | owner:dsh | READY | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror output in PR body (uncommitted RUN.md allowed locally, never committed) | §6 exits 0; `ai-tools-inferen-claude-assistant-76e512-exact-ok` |
| T7 | owner:cursor | READY | Cursor review of exact head: NO-OP fence, forbidden state absent, no AFM/config/README edits, #22 evidence on main → `CURSOR_REVIEW: APPROVE` | Review reports `BLOCKING: 0` |
| T8 | gate:jd | GATE-JD | **Q-76e512-merge** — runner safe-merge of this docs-only receipt after DSH verify + approve | João/CoS / runner only; no agent merge |
| T9 | gate:jd | GATE-JD | **Q-76e512-superseded** — confirm task closure as NO-OP/superseded by #22, or authorise a follow-up task | João ruling |
| T10 | gate:jd | GATE-JD | **Q-76e512-followups** — spec §6 docs, `docs/README.md` index row, helper non-200 500↔503, bench schema check, `go test` in CI | João ruling; separate task(s) |
| T11 | gate:jd | GATE-JD | **Q-76e512-live** — live AFM / helper / L1-L2-L3 kill-switch / §7 acceptance / `--live` bench stays OFF | Out of scope; separate operator gate |

## Portable check (copy/paste)

```bash
make check
go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, AFM unit tests
green with no code change in this PR, deploy JSON still has no
`kind: "afm"`, diff limited to the three receipt files.

## Single next action for DSH

Run `agents/PLAN.md` §6 on this PR head. Do **not** re-implement `kind=afm`,
start the helper, flip providers config, run the `--live` bench, or touch
hardware/LAN; AFM stays **OFF** pending João.
