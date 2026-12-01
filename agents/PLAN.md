# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never merges or pushes `main`; changes arrive by PR.
> Read `agents/STATE.json` and the open PRs/issues before proposing changes.
> Last updated: 2026-12-01 (task `ai-tools-inferen-chief-of-staff-a4f0cc` —
> **CLOG-LAT-9-10**: land #10, forward-merge `main` into #9, then let the runner
> safe-merge #9 under its gate. Docs/CI only.)
>
> This revision was written by the **DSH plan fallback** (Cursor over monthly pace)
> and is delivered as one `duo/**` PR for Cursor to review. GitHub is canonical;
> `agents/TASKS.md` is the generated mirror. Nothing is merged, deployed, flashed
> or touched on hardware/LAN by an agent.

## 0. Current goal — CLOG-LAT-9-10 (2026-12-01)

Unblock PR [#9](https://github.com/pegamonstro/ai-tools-inference-lattice/pull/9)
(LAT-AFM-0 docs spec). Its merge gate `G-2026-11-21-05` is already **approved**, but
the runner's safe-merge refuses it with `gh-ci-missing` because the repository had no
CI. PR [#10](https://github.com/pegamonstro/ai-tools-inference-lattice/pull/10) added
the minimal `make check` CI (docs lint + secret scan); #10 is now merged. The remaining
work is to get CI to run on #9's head and let the runner merge it.

### 0.1 Read-only evidence gathered this round (2026-12-01)

| Fact | How observed (read-only) | Result |
|---|---|---|
| `main` head | `git rev-parse origin/main` | `53c69b240a81b7e47b0ae568db7859d21849b75d` |
| #10 landed | `gh pr view 10 --json state,mergedAt,mergeCommit` | **MERGED** `2026-12-01T02:09:36Z`, merge commit `53c69b2` |
| CI on `main` | `gh run list --branch main --limit 1` | `ci` run `46558930641` **success** on `53c69b2` (push) |
| CI files on `main` | `git ls-tree -r --name-only origin/main` | `.github/workflows/ci.yml`, `Makefile`, `scripts/docs_lint.py`, `scripts/secret_scan.py` |
| #9 state | `gh pr view 9 --json state,headRefName,headRefOid,mergeable,mergeStateStatus` | OPEN, `cursor/apple-foundation-models-spec-bb00`, `7a5040fc90f91bc76d9057983e98118fc9807696`, `MERGEABLE` / `CLEAN` |
| #9 CI | `gh pr checks 9` | `no checks reported on the 'cursor/apple-foundation-models-spec-bb00' branch` (exit 1) |
| #9 distance to `main` | `git rev-list --left-right --count origin/main...7a5040f` | `3 2` (main +3: two #10 commits and its merge; #9 +2) |
| Merge base | `git merge-base origin/main 7a5040f` | `a14062cc39633e1fb30a249db2ee689062cbed89` |
| Changed-path partition | `git diff --name-only a14062c origin/main` vs `… 7a5040f`, `comm -12` | main: 5 CI/build paths; #9: 3 `docs/specs/*` files; **overlap 0** |
| Gate `G-2026-11-21-05` | `GATES/G-2026-11-21-05.md` (control plane, read-only) | `status: approved`, `approved_by: pegamonstro`, `approved_at: 2026-11-29T18:10:45Z`, `pr: 9`, `head: 7a5040fc90f9…` |
| Runner rebind support | `duo_safe_merge.py` (read-only, live) | has `approved_gate_head_honour()` (`require_head=True`), sha256 `a19fdfd1…`, 1461 lines (gate-rebind-336 installed) |
| Portable check | `make check` (this workspace) | `docs-lint: 45 Markdown files checked / OK`; `secret-scan: 130 tracked files scanned / OK (0 findings)`; exit 0 |

### 0.2 Status and the one hard subtlety

1. **#10 is done.** It is merged on `main@53c69b2`, `main` CI is green, and the
   workflow file is present, so a `pull_request` event on #9 can now run `make check`.
   No further #10 work is needed.
2. **#9 has not run CI yet.** GitHub runs a `pull_request` workflow from the PR's
   merge commit, and #9 predates the workflow; a base-branch move alone does not
   re-trigger it. A **new commit on #9's head** (a real forward-merge of `main`) fires
   the `synchronize` event.
3. **The forward-merge is CLEAN.** Partition proof above: `main`'s three commits since
   the merge base touch only CI/build paths; #9 touches only `docs/specs/*`; the
   intersection is empty, so no text conflict can exist. The merge must be kept a real
   merge commit — **no rebase, no force-push, no history rewrite, no twin PR**.
4. **The gate is head-bound, so a rebind is required.** `G-2026-11-21-05` names head
   `7a5040f`. The runner honours an approved gate for criterion 1 only when the gate
   file names the **current** head (`approved_gate_head_honour`, `require_head=True`);
   a push re-opens the question and safe-merge returns `stale-approve` /
   `gate-approve-unbound` otherwise. Criterion 1 additionally needs a **current-head
   review approval** (`CURSOR_REVIEW: APPROVE` with `commit: <new head>`). The rebind
   must use the **sanctioned path only**: a gate record bound to the exact new head
   with `status: approved` and `approved_by: pegamonstro` (or a fresh João
   `/gate approve` on the new head recorded the same way). **Agents never edit
   `GATES/` and never decide a rebind** — it is João's gate.
5. **Who pushes the forward-merge.** #9's head is a `cursor/**` branch; DSH must never
   push to `cursor/**` or `main`. The sanctioned mechanism is the runner's
   `duo_automerge_main.py`: it merges `origin/main` into an open PR branch with a real
   merge commit, aborts on any foreign conflict, pushes **non-force**, and only after
   the portable check is green. DSH's role is to verify, not to push.

### 0.3 Order of operations (exact)

1. **Confirm #10** is merged and `main` CI is green (row `a4f0cc-verify-10`). No action.
2. **Runner forward-merges `origin/main` into #9's branch** via the sanctioned
   `duo_automerge_main` path (row `a4f0cc-forward-merge-9`): real merge commit,
   non-force, no rebase. DSH never pushes `cursor/**`.
3. The new head triggers the `pull_request` workflow; **verify `make check` is green
   on #9** (row `a4f0cc-ci-9`).
4. **Sanctioned gate rebind** of `G-2026-11-21-05` to the new head (row
   `a4f0cc-rebind-9`) **and** a current-head Cursor review approval (row
   `a4f0cc-review-9`). Both are required by safe-merge criterion 1.
5. **Runner safe-merges #9** under the rebound gate (row `a4f0cc-merge-9`). No agent
   merges.
6. **Runner records the receipt + `INDEX` line** in the control plane
   (`DECISIONS/`), outside this repository (row `a4f0cc-receipt`).

### 0.4 Task breakdown

Each row carries an owner (`owner:cursor` or `owner:dsh`), the gate it sits behind (if
any), and the exact verify command. See `agents/TASKS.md` for the mirror.

| ID | Task | Owner | Depends on | Kind / gate | Verify command |
|---|---|---|---|---|---|
| `a4f0cc-plan` | This PLAN §0 + the `a4f0cc-*` rows in `agents/TASKS.md`, on the one docs-only PR from `duo/ai-tools-inferen-chief-of-staff-a4f0cc` (no twin PR; #9/#10 untouched) | owner:dsh | `origin/main@53c69b2` | `kind:task` | `make check` → docs-lint `OK` + secret-scan `OK (0 findings)`; `git diff --name-only origin/main...HEAD` = `agents/PLAN.md`, `agents/TASKS.md`; `gh pr list --head duo/ai-tools-inferen-chief-of-staff-a4f0cc --state all` → exactly 1 |
| `a4f0cc-verify-10` | Confirm #10 is merged on `main` and `main` CI is green (prerequisite; no action) | owner:dsh | — | `kind:task` | `gh pr view 10 --json state,mergedAt` → `MERGED`; `git merge-base --is-ancestor 53c69b2 origin/main` rc 0; `gh run list --branch main --limit 1` → `ci` success; `gh pr checks 10` green at head `52061e9` |
| `a4f0cc-forward-merge-9` | Runner forward-merges `origin/main` **into** #9's branch `cursor/apple-foundation-models-spec-bb00` with a real merge commit (sanctioned `duo_automerge_main`: non-force, no rebase, abort on foreign conflict); DSH only verifies | owner:dsh | `a4f0cc-verify-10` | `kind:task`, `gate:merge` | `gh pr view 9 --json headRefOid` → new head ≠ `7a5040f`; `git merge-base --is-ancestor origin/main <new head>` rc 0; `git log --merges -1 --format=%P` names the merge; no force-push |
| `a4f0cc-ci-9` | Green `make check` on #9's new head | owner:dsh | `a4f0cc-forward-merge-9` | `kind:task` | `gh pr checks 9` → `make check` pass; `gh run list --branch cursor/apple-foundation-models-spec-bb00 --limit 1` → `ci` success; run log shows `docs-lint: OK` + `secret-scan: OK (0 findings)` |
| `a4f0cc-rebind-9` | Sanctioned rebind of `G-2026-11-21-05` to #9's new head (head-bound; a push re-opens it). **João approves; agents never edit `GATES/`** | owner:cursor | `a4f0cc-ci-9` | `kind:task`, `gate:merge` | gate record names the exact new head with `status: approved` + `approved_by: pegamonstro` (or a fresh `/gate approve` recorded the same way); `approved_gate_head_honour` returns `pegamonstro` on that head |
| `a4f0cc-review-9` | Current-head Cursor review approval on #9's new head (criterion 1) | owner:cursor | `a4f0cc-forward-merge-9` | `kind:task` | `gh api repos/pegamonstro/ai-tools-inference-lattice/pulls/9/reviews` (or comments) contains `CURSOR_REVIEW: APPROVE` with `commit: <new head>`; no agent approves its own PR |
| `a4f0cc-merge-9` | Runner safe-merges #9 under the rebound gate (merge only; no deploy/flash/hardware/LAN) | owner:cursor | `a4f0cc-ci-9`, `a4f0cc-rebind-9`, `a4f0cc-review-9` | `kind:task`, `gate:merge` | `gh pr view 9 --json state,mergedAt` → `MERGED`; `git merge-base --is-ancestor 7a5040f origin/main` rc 0; `gh pr checks 9` green on the merged head |
| `a4f0cc-receipt` | Receipt + `INDEX` line for the #10→#9 landing in the control plane | owner:cursor | `a4f0cc-merge-9` | `kind:task`, `gate:merge` | new `DECISIONS/CoS-<ts>-…-lat-9-10.md` names #10's `53c69b2` and #9's merge commit; `DECISIONS/INDEX.md` has the matching line; no agent edit of repo `STATE`/`DECISIONS` |

## 1. Objective

Keep `ai-tools-inference-lattice`'s docs/spec surface mergeable under a minimal,
offline CI. The immediate objective is CLOG-LAT-9-10: #9 (the LAT-AFM-0 provider spec)
lands through the runner's normal review + safe-merge, with #10 (the CI check) already
merged as the unblocker.

## 2. Scope

- In: `agents/PLAN.md`, `agents/TASKS.md` (this plan PR); the runner's forward-merge of
  `main` into #9 and the resulting CI run; the gate rebind and merge, executed by the
  runner/João.
- Out (non-goals): any code, config, deploy, plist/env, `.github` or `scripts/` change;
  editing `agents/STATE.json`, `agents/DIGEST.md`, `agents/DECISIONS.md`; a twin PR; a
  rebase/force-push; pushing `main` or `cursor/**`; enabling AFM.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | #10 merged | `gh pr view 10` → MERGED; main CI green | runner/dsh | done |
| M2 | #9 forward-merged | New head on #9, real merge commit, non-force | runner | pending |
| M3 | #9 CI green | `gh pr checks 9` → `make check` pass | dsh | pending |
| M4 | #9 gate rebound + reviewed | New-head gate approval + `CURSOR_REVIEW: APPROVE` | joão/cursor | pending |
| M5 | #9 merged + receipt | `gh pr view 9` → MERGED; receipt + INDEX line | runner | pending |

## 4. Task breakdown

See §0.4 (`a4f0cc-*` rows) and the mirror in `agents/TASKS.md`. Every row has an owner
and a verify command; GitHub issues are canonical, this file is the plan record.

## 5. Interfaces and constraints

- Build/test: `make check` (`docs-lint` + `secret-scan`), offline, Python 3 only. The
  CI workflow runs the same command on `ubuntu-latest`.
- Hardware/LAN needed: **no**. No `gate:hardware` step is required for this task.
- Irreversible steps: **none**. Merge, deploy, flash, rpi4/LAN and `main` pushes are
  out of scope; merge belongs to the runner/João behind `gate:merge`.
- Forbidden: editing `agents/STATE.json` / `agents/DIGEST.md` / `agents/DECISIONS.md`;
  committing `RUN.md` / `STATE.json`; a `cursor/**` push from DSH; a second PR.

## 6. Open questions for João

- [ ] **Q-lat9-10-rebind** — after the forward-merge, #9's head moves off `7a5040f`, so
  `G-2026-11-21-05` no longer satisfies `approved_gate_head_honour`. Rebind the gate to
  the exact new head via the sanctioned path (approved by `pegamonstro`), or re-approve
  with `/gate approve` on the new head? Agents do not decide this.
- [ ] **Q-lat9-10-fwd-actor** — confirm the runner (`duo_automerge_main`) performs the
  non-force forward-merge into `cursor/apple-foundation-models-spec-bb00`; DSH must not
  push `cursor/**`, and a twin `duo/**` PR is not wanted.
- [ ] **Q-lat9-10-projects-yaml** — `~/work/duo/projects.yaml` still lists the portable
  check as `test -f README.md`. Should João/CoS switch it to `make check` now that CI
  exists?
- [ ] **Q-lat9-10-go-ci** — should a follow-up add `make test` (Go build/tests) to CI?
  It is deliberately out of scope here.
