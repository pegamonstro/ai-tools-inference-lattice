# TASKS.md — CLOG-LAT-11-MERGE-MAIN (`ai-tools-inferen-chief-of-staff-862f0b`)

Source plan: `agents/PLAN.md`. Forward-merge `main` into PR **#11**
(`LA-CFG-1`, branch `duo/ai-tools-inferen-chief-of-staff-1313ed`) with a real
two-parent merge commit — no rebase, no force-push — resolving the
`agents/PLAN.md` / `agents/TASKS.md` add/add conflict by keeping #13's
**32768 live-context-cap** docs, and leaving #11's own patch unchanged.

**Kind:** merge/docs, offline (the only network use is `git`/`gh` to the repo).
**Scope fence:** the #11 branch's merge commit, plus `agents/PLAN.md` and
`agents/TASKS.md` in this task PR.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not used by this task.** The only hardware step is #11's
pre-existing M1 apply gate (`gate:hardware`); DSH stops at the gate.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-862f0b`
(never `cursor/**`); Cursor reviews, João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | READY | Orient/dedupe: #13 is merged; #11 is the only open conflicting PR; `agents/` now exists on `main`; record #11 head `9947344` and `main` `5987cb1` | `gh pr list --state open`; `gh pr view 11 --json mergeable,mergeStateStatus`; `test -e agents/PLAN.md`; `git rev-parse --short origin/main` |
| T1 | owner:dsh | DONE | Capture the exact heads before touching #11; confirm the remote #11 head is `9947344` and `main` is `5987cb1` | `git ls-remote origin refs/heads/duo/ai-tools-inferen-chief-of-staff-1313ed refs/heads/main` |
| T2 | owner:dsh | DONE | Create a two-parent merge of `main` into #11's branch in a writable clone (no rebase, no force) | `git log -1 --pretty='%h %p %s'` on the merge commit shows parents `9947344 5987cb1` |
| T3 | owner:dsh | DONE | Resolve the add/add conflicts in `agents/PLAN.md` and `agents/TASKS.md` by keeping #13's 32k-cap docs verbatim | `git diff --quiet origin/main -- agents/PLAN.md agents/TASKS.md`; `grep -c '32768' agents/PLAN.md docs/measurements.md` |
| T4 | owner:dsh | DONE | Prove #11's own patch is unchanged: `opencode.json.template`, `deploy/opencode/README.md`, installer, fixtures | `git diff 9947344 -- deploy/opencode scripts/apply-opencode-config.sh scripts/tests/test_apply_opencode_config.sh` is empty; `scripts/tests/test_apply_opencode_config.sh` |
| T5 | owner:dsh | DONE | Run the project portable check on the merged tree | `make check` exits 0; `docs-lint: OK`; `secret-scan: OK (0 findings)` |
| T6 | owner:dsh | DONE | Push the merge commit to #11's branch as a fast-forward; never `--force` | push reports `9947344..3b48af6`; `git ls-remote origin refs/heads/duo/ai-tools-inferen-chief-of-staff-1313ed` = `3b48af6` |
| T7 | owner:dsh | READY | Confirm GitHub now reports PR #11 mergeable clean | `gh pr view 11 --json mergeable,mergeStateStatus` → `MERGEABLE` / `CLEAN` |
| T8 | owner:dsh | DONE | Update `agents/PLAN.md` and `agents/TASKS.md` for this goal and open the task PR | `git diff --name-only origin/main...HEAD` lists only `agents/PLAN.md`, `agents/TASKS.md` |
| T9 | owner:dsh | READY | Run **Exact check §7** from `agents/PLAN.md` on the task PR head; mirror command + output in the PR body | §7 exits 0; `lat11-exact-ok` |
| T10 | owner:cursor | READY | Review the exact task-PR head and the #11 merge commit: scope fence, #11 patch unchanged, 32k docs kept, no forbidden state files | Review reports `BLOCKING: 0` |
| T11 | gate:jd | GATE-JD | **Q-lat11-merge** — merge PR #11 first, then this task PR, after T10 | João/CoS merges; no agent merge |
| T12 | gate:jd | GATE-JD | **Q-lat11-real-ip** — confirm #11 may carry the literal `100.80.26.89` frontend URL or must use a placeholder/env | João ruling recorded by João/CoS; no agent edit |
| T13 | gate:jd | GATE-JD | **Q-lat11-agents-docs** — confirm dropping #11's older `agents/` copies in favour of #13's single source of truth is intended | João ruling recorded by João/CoS; no agent edit |
| T14 | gate:hardware | gate:hardware | **Q-lat11-m1-apply** — on M1 only, after merge: dry-run, `--apply`, prepend `$HOME/.opencode/bin` to `PATH`, verify | on M1: `command -v opencode` = `$HOME/.opencode/bin/opencode`; `opencode --version` ≠ `1.15.10` |
| T15 | owner:dsh | READY | Follow-up after merge: run `make check` on `main` and confirm #11 is `MERGED` | `make check` exits 0; `gh pr view 11 --json state` = `MERGED` |
| T16 | gate:jd | GATE-JD | **Q-lat11-make-check** — `projects.yaml` still records `portable_check: test -f README.md` / `onboarded: false`; only João/CoS can update it | `projects.yaml` row for this repo records `make check` / `onboarded: true` |

## Portable check (copy/paste)

```bash
make check
grep -n '32768' docs/measurements.md
grep -niE 'unverified|\*-64k' docs/measurements.md
git diff --name-only origin/main...HEAD
gh pr view 11 --json mergeable,mergeStateStatus
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, the 32k record
lines, exactly `agents/PLAN.md` and `agents/TASKS.md` in this task PR's diff,
and PR #11 `MERGEABLE` / `CLEAN`. The `gate:hardware` M1 apply block lives in
`agents/PLAN.md` §7 and is not run here.
