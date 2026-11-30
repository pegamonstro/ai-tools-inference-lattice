# TASKS.md — LAT-9-CI (`ai-tools-inferen-chief-of-staff-0a42ff`)

Source plan: `agents/PLAN.md`. Adds the repository's first CI check — one
GitHub Actions workflow calling `make check` (docs lint + secret scan) — so
docs-only PR #9 stops returning `gh-ci-missing`.

**Kind:** CI/tooling, offline. **Scope fence:** `.github/workflows/ci.yml`,
`.gitignore`, `Makefile`, `scripts/docs_lint.py`, `scripts/secret_scan.py`,
`agents/PLAN.md`, `agents/TASKS.md` only.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not used** — CI runs on `ubuntu-latest`; no `gate:hardware`.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-0a42ff`
(never `cursor/**`); Cursor reviews, João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Orient/dedupe: open PRs are only #9 (`cursor/apple-foundation-models-spec-bb00`, docs-only), no open issues; `agents/` and `.cursor/rules/duo.mdc` are absent from this clone; base `origin/main` `a14062c` | `gh pr view 9 --json number,state,headRefName,files`; `gh issue list --state open`; `test ! -e agents/STATE.json` |
| T1 | owner:dsh | DONE | Add `make check` = `docs-lint` + `secret-scan`, helper scripts, and `.gitignore` un-ignore lines for `scripts/*.py` | `make check` → `docs-lint: OK`, `secret-scan: OK (0 findings)` |
| T2 | owner:dsh | DONE | Add `.github/workflows/ci.yml`: `pull_request`, `push: [main]`, `workflow_dispatch`; `permissions: contents: read`; `ubuntu-latest`; one step `make check` | `grep -n 'make check' .github/workflows/ci.yml`; `gh pr checks <this-pr>` shows `make check` success |
| T3 | owner:dsh | READY | Run **Exact check §6** from `agents/PLAN.md` on the PR head; paste command + output in the PR body | §6 exits 0; `lat9-ci-exact-ok` |
| T4 | owner:cursor | READY | Cursor review of the exact head: scope fence, no state/RUN files, workflow is read-only and hardware-free | Review reports `BLOCKING: 0` |
| T5 | gate:jd | GATE-JD | **Q-lat9-merge** — merge only after DSH §6 green and Cursor `BLOCKING: 0` | João/CoS merges; no agent merge (`! gh pr merge`) |
| T6 | owner:dsh | GATE-JD | **Q-lat9-ci-rerun** — after merge, make PR #9 show the check without pushing to `cursor/**` (dispatch or close/reopen) | `gh pr checks 9` shows `make check` success |
| T7 | owner:dsh | READY | Follow-up (separate PR): wire `make test` (Go build + tests) into CI as a second job; keep docs job fast | `make test` green locally, then new CI job green on a PR |
| T8 | owner:dsh | READY | Follow-up (separate PR, only after **Q-lat9-strict-docs**): tighten docs lint (tabs/trailing whitespace/final newline/relative links) once debt is cleaned | tightened `make docs-lint` green on `main` |
| T9 | gate:hardware | gate:hardware | **Not used.** No hardware/LAN step: CI is GitHub-hosted `ubuntu-latest`; nothing touches rpi4, M6, the Mac gateway, or the LAN | `grep -n 'runs-on' .github/workflows/ci.yml` = `ubuntu-latest`; no hardware command in the PR |
| T10 | gate:jd | GATE-JD | **Q-lat9-projects-yaml** — after merge, João/CoS may set `portable_check: make check` and `onboarded: true` in `~/work/duo/projects.yaml` | João/CoS only; outside this repo/PR |

## Portable check (copy/paste)

```bash
make check
# docs-lint:   python3 scripts/docs_lint.py
# secret-scan: python3 scripts/secret_scan.py
```

## Post-merge check (owner:dsh, after T5)

```bash
gh pr checks 9
# If #9 has no run yet, trigger the workflow now on main against the #9 head:
gh workflow run ci.yml --ref cursor/apple-foundation-models-spec-bb00
```
