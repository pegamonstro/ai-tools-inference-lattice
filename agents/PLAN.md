# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file. Changes arrive by PR.
> This file was absent from this clone when LAT-9-CI started; this PR creates it
> for the task only, scoped to LAT-9-CI. Last updated: 2026-11-30.

**Task id:** `ai-tools-inferen-chief-of-staff-0a42ff`
**Goal:** LAT-9-CI — give `ai-tools-inference-lattice` a minimal GitHub CI
check (`make check` / docs lint) so the docs-only PR #9 (LAT-AFM-0 spec, gate
`G-2026-11-21-05` approved) stops returning `gh-ci-missing`.
**Base:** `origin/main` @ `a14062c`; `main` is not moved by this task.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-0a42ff`
(DSH plan fallback: Cursor is over its monthly pace and remains the reviewer;
this branch must never be `cursor/**`).

## 1. Objective

Add the repository's first CI check to `main`: a single GitHub Actions workflow
that runs the project's portable check on every pull request and every push to
`main`. The portable check is `make check`, which is offline and covers docs
hygiene (UTF-8, LF-only, balanced code fences, no merge-conflict markers) plus a
secret-shaped-string scan. No deploy, no hardware, no LAN, no repository write
permission.

Done means the workflow is live on `main`, this PR shows a green `make check`,
and PR #9 can show the same green check without pushing to its `cursor/**`
branch.

## 2. Scope

- **In:** `Makefile` (`check`, `docs-lint`, `secret-scan`, `test` targets),
  `scripts/docs_lint.py`, `scripts/secret_scan.py`,
  `.github/workflows/ci.yml`, two `.gitignore` un-ignore lines for the helper
  scripts, and this `agents/PLAN.md` + `agents/TASKS.md` pair.
- **Out (non-goals):** no Go source, deploy, spec, or existing docs edit; no Go
  build/test job in CI yet (follow-up T7); no strict docs rules yet (open
  question Q-lat9-strict-docs); no link-resolution lint; no repo settings,
  branch protection, labels, or `projects.yaml` change from this PR.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | CI workflow lands on `main` | `.github/workflows/ci.yml` exists and `make check` exits 0 on the merged head | dsh | ready |
| M2 | This PR is green | `gh pr checks` for this PR shows `make check` success on the PR head | dsh | ready |
| M3 | PR #9 is green | `gh pr checks 9` shows `make check` success after the workflow is on `main` and a `pull_request` run is triggered for #9 | dsh | gate |

## 4. Task breakdown

Each row carries one owner (`owner:cursor`, `owner:dsh`, or a João-only gate)
and the command that verifies it. GitHub issues are canonical; this table and
`agents/TASKS.md` are the task view for LAT-9-CI.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read PR #9 and open issues; record that `agents/` and `.cursor/rules/duo.mdc` are absent | cursor | — | `gh pr view 9 --json number,state,files`; `gh issue list --state open`; `test ! -e agents/STATE.json` |
| — | Add `make check` (docs lint + secret scan), the two helper scripts, and `.gitignore` un-ignore lines | dsh | above | `make check` |
| — | Add `.github/workflows/ci.yml` (pull_request, push main, workflow_dispatch; `permissions: contents: read`; ubuntu-latest; `make check`) | dsh | above | `gh pr checks <this-pr>` shows `make check` success; `grep -n 'make check' .github/workflows/ci.yml` |
| — | Run the exact check in §6 on the PR head and paste the output in the PR body | dsh | above | §6 exits 0 |
| — | Cursor review of the exact head (scope fence, no forbidden state files, workflow safe) | cursor | above | review reports `BLOCKING: 0` |
| — | Merge this PR (**Q-lat9-merge**) | gate:jd | review | João/CoS only; no agent merge |
| — | Make PR #9 show the new check (**Q-lat9-ci-rerun**) | dsh | merge | `gh pr checks 9` shows `make check` success |
| — | Follow-up: wire Go build/tests into CI (`make test` job) | dsh | merge | `make test` green locally, then the new CI job green |
| — | Follow-up: stricter docs rules (tabs, trailing whitespace, final newline, relative links) after debt cleanup | dsh | Q-lat9-strict-docs | tightened `make docs-lint` still green |

## 5. Interfaces and constraints

- **Build/test (portable, no hardware):** `make check` = `make docs-lint` +
  `make secret-scan`. `make test` = `go build ./...` + `go test ./...`; it is
  green locally but **not** wired into CI in this PR (T7).
- **Hardware/LAN:** none. CI runs on `ubuntu-latest` (GitHub-hosted), not the
  Mac M1, not rpi4, not M6. `gate:hardware` is **not required** and no
  hardware step is run or cleared.
- **Irreversible steps:** none. This PR only adds files; merge belongs to João.
- **Secrets:** the scan prints `path:line: rule` only, never the matched value;
  a line can opt out with `secret-scan:allow` plus a reason.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, `main` push, merge, deploy, flash.

## 6. Exact check DSH must run

Portable, offline, no hardware (run from the task branch):

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be duo/**"; exit 1 ;;
esac

echo "--- diff fences ---"
git fetch origin main
git diff --name-only origin/main...HEAD | sort | tee /tmp/lat9-files.txt
git diff --name-only origin/main...HEAD | grep -Ev '^(\.github/workflows/ci\.yml|\.gitignore|Makefile|scripts/(docs_lint|secret_scan)\.py|agents/(PLAN|TASKS)\.md)$' \
  && { echo "FAIL: path outside the LAT-9-CI fence"; exit 1; } || echo "fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lat9-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check
make docs-lint
make secret-scan

echo "--- layout assertions ---"
test -x .github/workflows/ci.yml || test -f .github/workflows/ci.yml
grep -q 'make check' .github/workflows/ci.yml
grep -q 'ubuntu-latest' .github/workflows/ci.yml
grep -q 'permissions:' .github/workflows/ci.yml
echo "workflow-layout-ok"

echo "lat9-ci-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `fence-ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, `workflow-layout-ok`, `lat9-ci-exact-ok`.

**Post-merge only (does not run before João merges):**

```bash
gh pr checks 9
# If #9 still shows no run, trigger the workflow that is now on main against
# the PR #9 head (no push to cursor/**, no merge):
gh workflow run ci.yml --ref cursor/apple-foundation-models-spec-bb00
sleep 20 && gh pr checks 9
```

## 7. Open questions for João

- [ ] **Q-lat9-merge** — merge this PR after DSH §6 is green and Cursor reports
      `BLOCKING: 0`. Agents never merge.
- [ ] **Q-lat9-ci-rerun** — after merge, how should #9 get its first run? Options
      seen: a `workflow_dispatch` against the #9 head, a close/reopen of #9, or
      the next push to that branch. This PR does not push to `cursor/**`.
- [ ] **Q-lat9-strict-docs** — the repo has pre-existing docs debt (1124 lines
      with trailing whitespace, 6 tab-indented Markdown code blocks, 4 files
      without a final newline, 7 broken relative links). This PR deliberately
      lints only UTF-8/LF/fences/conflict markers so the first run is green.
      Do we clean the debt and then tighten the lint, or leave it?
- [ ] **Q-lat9-go-ci** — should CI also run `make test` (Go build + tests) in a
      follow-up PR, or is docs-only CI enough for now? Local `make test` is
      green (all packages, 24 `_test.go` files).
- [ ] **Q-lat9-projects-yaml** — `~/work/duo/projects.yaml` still records
      `portable_check: test -f README.md` and `onboarded: false` for this repo.
      Only João/CoS can change it, after merge, to `make check` /
      `onboarded: true`.
