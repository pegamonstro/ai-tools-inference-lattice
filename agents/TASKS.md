# TASKS.md — generated mirror

> **Do not hand-edit in normal operation.** The runner regenerates this from GitHub
> issues each tick:
> `gh issue list --label state:ready,state:in-progress,state:review,state:blocked`.
> The rows below were added by the plan PR for
> `ai-tools-inferen-chief-of-staff-a4f0cc` (**CLOG-LAT-9-10**) until the runner next
> regenerates. They mirror the breakdown in `agents/PLAN.md` §0.4. Every row carries
> an owner and a verify command; gates marked `gate:*` belong to João/the runner, not
> to an agent.

| ID | Task | Owner | Depends on | Kind / gate | Verify | Updated |
|---|---|---|---|---|---|---|
| a4f0cc-plan | `agents/PLAN.md` §0 + these `a4f0cc-*` rows, on the one docs-only PR from `duo/ai-tools-inferen-chief-of-staff-a4f0cc` (no twin PR; #9/#10 untouched) | owner:dsh | `origin/main@53c69b2` | kind:task | `make check` → docs-lint `OK` + secret-scan `OK (0 findings)`; `git diff --name-only origin/main...HEAD` = `agents/PLAN.md`, `agents/TASKS.md`; `gh pr list --head duo/ai-tools-inferen-chief-of-staff-a4f0cc --state all` → exactly 1 | 2026-12-01 |
| a4f0cc-verify-10 | confirm #10 is merged on `main` and `main` CI is green (prerequisite; no action) | owner:dsh | — | kind:task | `gh pr view 10 --json state,mergedAt` → `MERGED`; `git merge-base --is-ancestor 53c69b2 origin/main` rc 0; `gh run list --branch main --limit 1` → `ci` success; `gh pr checks 10` green at head `52061e9` | 2026-12-01 |
| a4f0cc-forward-merge-9 | runner forward-merges `origin/main` **into** #9's branch `cursor/apple-foundation-models-spec-bb00` with a real merge commit (sanctioned `duo_automerge_main`: non-force, no rebase, abort on foreign conflict); DSH only verifies | owner:dsh | a4f0cc-verify-10 | kind:task, gate:merge | `gh pr view 9 --json headRefOid` → new head ≠ `7a5040f`; `git merge-base --is-ancestor origin/main <new head>` rc 0; `git log --merges -1 --format=%P` names the merge; no force-push | 2026-12-01 |
| a4f0cc-ci-9 | green `make check` on #9's new head | owner:dsh | a4f0cc-forward-merge-9 | kind:task | `gh pr checks 9` → `make check` pass; `gh run list --branch cursor/apple-foundation-models-spec-bb00 --limit 1` → `ci` success; run log shows `docs-lint: OK` + `secret-scan: OK (0 findings)` | 2026-12-01 |
| a4f0cc-rebind-9 | sanctioned rebind of `G-2026-11-21-05` to #9's new head (head-bound; a push re-opens it). **João approves; agents never edit `GATES/`** | owner:cursor | a4f0cc-ci-9 | kind:task, gate:merge | gate record names the exact new head with `status: approved` + `approved_by: pegamonstro` (or a fresh `/gate approve` recorded the same way); `approved_gate_head_honour` returns `pegamonstro` on that head | 2026-12-01 |
| a4f0cc-review-9 | current-head Cursor review approval on #9's new head (criterion 1) | owner:cursor | a4f0cc-forward-merge-9 | kind:task | `gh api repos/pegamonstro/ai-tools-inference-lattice/pulls/9/reviews` (or comments) contains `CURSOR_REVIEW: APPROVE` with `commit: <new head>`; no agent approves its own PR | 2026-12-01 |
| a4f0cc-merge-9 | runner safe-merges #9 under the rebound gate (merge only; no deploy/flash/hardware/LAN) | owner:cursor | a4f0cc-ci-9, a4f0cc-rebind-9, a4f0cc-review-9 | kind:task, gate:merge | `gh pr view 9 --json state,mergedAt` → `MERGED`; `git merge-base --is-ancestor 7a5040f origin/main` rc 0; `gh pr checks 9` green on the merged head | 2026-12-01 |
| a4f0cc-receipt | receipt + `INDEX` line for the #10→#9 landing in the control plane | owner:cursor | a4f0cc-merge-9 | kind:task, gate:merge | new `DECISIONS/CoS-<ts>-…-lat-9-10.md` names #10's `53c69b2` and #9's merge commit; `DECISIONS/INDEX.md` has the matching line; no agent edit of repo `STATE`/`DECISIONS` | 2026-12-01 |
