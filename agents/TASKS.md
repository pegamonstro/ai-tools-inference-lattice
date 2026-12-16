# TASKS.md — LAT-LOCAL-CODER-ALIAS-1 (`lat-local-coder-alias-1`)

Source plan: `agents/PLAN.md`. JD t2059s10213 wants capability aliases that
resolve only to installed local models and never fall back to cloud.

**Verdict:** **NO-OP.** Equivalent fix already merged as **PR #18** onto
`origin/main` @ `9025a6534b56e30c73b80bc731e1f55b39ba2ee5` (merge commit of
#18: `ade1ba630dda54c25af8a2108f4553c391d6247e`).
**Kind:** duplicate-check receipt (plan/tasks only; no Go/code/deploy).
**Scope fence:** `agents/PLAN.md`, `agents/TASKS.md`.
**Do not touch:** open #11 paths; AFM paths from open #22 / closed #16;
`cmd/lattice-control/**` and `docs/local-only-aliases.md` (already correct on
main).
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.**
**Delivery:** exactly one PR from `cursor/**`; DSH runs §6 verify; João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Step 0 duplicate check: open PRs #11 + #22; merged #18 is equivalent LAT-LOCAL-CODER-ALIAS-1; no STATE.json; record `origin/main` sha | `gh pr view 18 --json state,mergeCommit`; `git merge-base --is-ancestor ade1ba6 origin/main` |
| T1 | owner:cursor | DONE | Spot-check main: `local-coder`→`qwen2.5-coder:7b`, `LATTICE_LOCAL_ONLY_ALIASES`, `alias_test.go`, `docs/local-only-aliases.md`; no `qwen3-coder:30b` hard-code | `rg` / `test -f` on HEAD |
| T2 | owner:cursor | DONE | Rewrite this plan/task pair as the NO-OP receipt; no control or docs implementation files | `git diff --name-only origin/main...HEAD` ⊆ `agents/PLAN.md` `agents/TASKS.md` |
| T3 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in the PR body | `make check` exits 0 |
| T4 | owner:dsh | DONE | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror command + output in the PR body / RUN.md (uncommitted) | §6 exits 0; `lat-local-coder-alias-1-noop-ok` |
| T5 | owner:cursor | READY | Review the exact head: NO-OP fence, #11/#22 paths untouched, #18 on main | Review reports `BLOCKING: 0` |
| T6 | gate:jd | GATE-JD | **Q-lat-local-coder-alias-1-noop-merge** — merge NO-OP receipt after DSH verify | João/CoS merges; no agent merge |
| T7 | gate:jd | GATE-JD | **Q-lat-local-coder-alias-1-qwen3** — later: promote `local-coder` to `qwen3-coder:30b` after tool-call benchmark | João ruling; separate task |
| T8 | gate:jd | GATE-JD | **Q-lat-local-coder-alias-1-main-test-fixture** — leave or clean `main_test.go` test-local `3b` fixture | João ruling |

## Portable check (copy/paste)

```bash
make check
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, diff limited to
`agents/PLAN.md` + `agents/TASKS.md`, PR #18 still ancestor of `origin/main`,
control alias tests green with no code change in this PR.

## Single next action

T4 DSH §6 verify is **DONE** (`lat-local-coder-alias-1-noop-ok`). Next: Cursor
review (T5) then João/CoS merge (**Q-lat-local-coder-alias-1-noop-merge**).
Do **not** re-implement the alias fix, deploy, restart services, or touch
M6/M1 Ollama.
