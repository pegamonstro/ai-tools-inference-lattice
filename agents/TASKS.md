# TASKS.md — cos-review-lattice-11-1 (PR #11 fresh Cursor review)

Source plan: `agents/PLAN.md`. JD t2098s10467 asked for a fresh Cursor review
of open PR #11 because the prior `CURSOR_REVIEW: APPROVE` was bound only to
`9947344e`, not the current head.

**Verdict:** **APPROVE** — **BLOCKING: 0** on head
`3b48af6b54121c1fce6080765b7e7f0c28468b43` (head did not move).
**Kind:** review-only receipt (plan/tasks + head-bound review on #11).
**Scope fence:** `agents/PLAN.md`, `agents/TASKS.md` (this PR); review comment
on existing #11 (not a new implementation PR).
**Do not touch:** #11 opencode/apply paths in this receipt; AFM paths from
open #22.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for this review receipt.**
**Delivery:** exactly one PR from `cursor/**`; DSH runs §6 verify; João merges
#11 (**Q-lacfg1-merge**) and this receipt separately.

Status legend: `DONE` | `READY` | `GATE-JD` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Step 0: open PRs #11 + #22; head still `3b48af6b`; prior APPROVE only on `9947344e`; 4-file +705/−0 fence | `gh pr view 11 --json headRefOid,files` |
| T1 | owner:cursor | DONE | Review head: fixtures 25/0, `make check` green, template/allowlist/PATH contracts | fixtures OK; `make check` exit 0 on detached `3b48af6` |
| T2 | owner:cursor | DONE | Post head-bound `CURSOR_REVIEW: APPROVE` + full sha + `BLOCKING: 0` on PR #11 | `gh api .../pulls/11/reviews` shows `commit_id=3b48af6b…` |
| T3 | owner:cursor | DONE | Rewrite this plan/task pair as the review receipt; no #11/#22 implementation edits | `git diff --name-only origin/main...HEAD` ⊆ `agents/PLAN.md` `agents/TASKS.md` |
| T4 | owner:cursor | DONE | Run `make check` on the receipt PR head; paste command + output in the PR body | `make check` exits 0 |
| T5 | owner:dsh | READY | Run the exact check in `agents/PLAN.md` §7 on the receipt PR head; mirror output in PR body / RUN.md (uncommitted) | §7 exits 0; `cos-review-lattice-11-1-ok` |
| T6 | gate:jd | GATE-JD | **Q-lacfg1-merge** — merge PR #11 after head-bound APPROVE + DSH verify | João/CoS merges; no agent merge |
| T7 | gate:jd | GATE-JD | **Q-cos-review-lattice-11-1-receipt-merge** — merge this receipt after DSH §7 | João/CoS merges; no agent merge |
| T8 | gate:jd | GATE-JD | **Q-lacfg1-real-ip** / **Q-lacfg1-m1-apply** / **Q-lacfg1-path** / **Q-lacfg1-guard-source** / **Q-lacfg1-cloud-removal** — tracked on #11; not this receipt | João ruling; hardware gated |

## Portable check (copy/paste)

```bash
make check
# then the exact check in agents/PLAN.md §7
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, diff limited to
`agents/PLAN.md` + `agents/TASKS.md`, PR #11 head still `3b48af6b…` with a
head-bound `CURSOR_REVIEW: APPROVE` / `BLOCKING: 0`, fixtures still 25/0 on
that tarball.

## Single next action

T4 `make check` is **DONE**. Next: **T5 DSH** runs `agents/PLAN.md` §7
(`cos-review-lattice-11-1-ok`). After that, João/CoS may merge PR #11
(**Q-lacfg1-merge**). Do **not** push to the duo branch, open a second #11
implementation PR, merge, deploy, or touch M1/rpi4/LAN from an agent.
