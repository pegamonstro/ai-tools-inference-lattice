# TASKS.md — LATTICE-RELAND-1 (`lattice-reland-1`)

Source plan: `agents/PLAN.md`. RE-LAND cancelled stuck work; this job replaces
JD t1166u/t1167u/t2098s10467. **Step 0** kept only **LAT-AFM-1** (KEEP revive
from tag `archive-wip/lat-afm-1`; PR #16 closed unmerged). Spec LAT-AFM-0
already on main via #9. Provider code default OFF; mocked-helper tests;
benchmark dry-run only — never live AFM / helper / config flip.

**Kind:** KEEP revive (code + tests + docs); not a from-scratch rewrite.
**Scope fence:** `cmd/lattice-gateway/providers.go`,
`cmd/lattice-gateway/providers_test.go`, `docs/specs/lattice-afm-provider.md`,
`scripts/afm_bench.py`, `README.md` (Providers table only; keep readiness),
`agents/PLAN.md`, `agents/TASKS.md`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.** No `gate:hardware`.
**Delivery:** exactly one PR from `cursor/**`; DSH runs §6 verify; merge only
after `CURSOR_REVIEW: APPROVE` + runner safe-merge (João/CoS).

Status legend: `DONE` | `READY` | `GATE-JD` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Step 0: scan `origin/main`, merged/open PRs; evidence that LAT-AFM-1 code is unlanded (#16 closed, no `case "afm"` on main); no other rows in brief | `gh pr view 16 --json state,mergedAt`; `git grep -n 'case "afm"' origin/main -- cmd/lattice-gateway/providers.go` exits 1 |
| T1 | owner:cursor | DONE | Revive KEEP files from `archive-wip/lat-afm-1` @ `6bccc53` onto `origin/main`; re-apply Providers README section without dropping readiness prose | `test -f scripts/afm_bench.py`; `rg -n 'case "afm":' cmd/lattice-gateway/providers.go` |
| T2 | owner:cursor | DONE | Update `agents/PLAN.md` + this task view; every row has owner + verify | `rg -n 'lattice-reland-1' agents/PLAN.md agents/TASKS.md` |
| T3 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in the PR body | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| T4 | owner:cursor | DONE | Re-run archived AFM unit tests (mocked helper / unix socket); never `--live` bench | `go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'` |
| T5 | owner:dsh | DONE | Run the exact check in `agents/PLAN.md` §6 on the PR head (after rebase onto `origin/main` @ `f0d19d5`); mirror output in PR body / uncommitted RUN.md | §6 exits 0; `lattice-reland-1-exact-ok` |
| T6 | owner:cursor | DONE | Review exact head `4a7a54e` (post-rebase + DSH §6): default OFF, no deploy JSON flip, no live AFM, scope fence, `CURSOR_REVIEW: APPROVE` | Review reports `BLOCKING: 0` |
| T7 | gate:jd | GATE-JD | **Q-lattice-reland-1-merge** — runner safe-merge after DSH verify + approve | João/CoS / runner only; no agent merge |
| T8 | gate:jd | GATE-JD | **Q-lattice-reland-1-enable** — live AFM / helper / §7 / kill-switch (JD hold) | Out of scope for this PR |
| T9 | gate:jd | GATE-JD | **Q-lattice-reland-1-ci-go** — whether to add `go test` to CI later | João ruling |

## Portable check (copy/paste)

```bash
make check
go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, AFM unit tests
green, deploy JSON still has no `kind: "afm"`, diff limited to the fenced paths.
