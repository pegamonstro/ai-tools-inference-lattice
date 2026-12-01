# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file. Changes arrive by PR.
> This clone had no `agents/` directory when LA-CFG-1 started; this PR creates
> `PLAN.md` and `TASKS.md` for this task only. Last updated: 2026-12-01.

**Task id:** `ai-tools-inferen-chief-of-staff-1313ed`
**Goal:** LA-CFG-1 — commit the OpenCode config used on the Mac M1 so it points
only at the Lattice frontend (`http://100.80.26.89:8080/v1`), offers only the
lattice guard allowlist (`gemma4:12b`, `gemma4:26b`, `gemma4:31b`,
`qwen3.8:27b`), defaults to `gemma4:26b`, and carries no cloud-tagged model
(the stale `glm-4.7:cloud` is gone). Ship it with a dry-run-by-default apply
script that backs up and can roll back, fixtures that exercise the script on a
temp `HOME`, and a PATH-precedence note so the stale Homebrew OpenCode
`1.15.10` is shadowed without uninstalling it.
**Base:** `origin/main` @ `a14062c`; `main` is not moved by this task.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-1313ed`
(DSH plan fallback: Cursor is over its monthly pace and remains the reviewer;
this branch must never be `cursor/**`).

## 1. Objective

Make the M1 OpenCode configuration a reviewed repository artifact instead of a
hand-edited host file. One template, one installer, one test, one note. Nothing
is applied to a host by this PR: applying on M1 and changing the shell `PATH`
are host actions behind a human gate.

Done means: the template parses, exposes exactly the four allowlisted models,
defaults to `gemma4:26b`, has the frontend as its only non-schema URL, contains
no `:cloud` model; the installer is dry-run by default, makes a timestamped
`opencode.json.bak.<UTC>` before writing, and `--rollback` restores; fixtures
pass against throwaway `HOME`s; the PATH note names the managed directory, the
Homebrew directory, and the stale version; and this PR is green on the project's
portable check.

## 2. Scope

- **In:** `deploy/opencode/opencode.json.template`,
  `deploy/opencode/README.md`, `scripts/apply-opencode-config.sh`,
  `scripts/tests/test_apply_opencode_config.sh`, and this `agents/PLAN.md` +
  `agents/TASKS.md` pair.
- **Out (non-goals):** no Go source, spec, deploy service, plist, env, or
  existing doc edit; no change to `deploy/gateway-providers.json`; no new CI
  file (PR #10 / LAT-9-CI owns `make check`); no OpenCode install or uninstall;
  no shell-startup edit committed; no host, LAN, rpi4, M1, or M6 action.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Template + allowlist committed | `deploy/opencode/opencode.json.template` parses and matches the four-model allowlist | dsh | ready |
| M2 | Installer + fixtures committed | dry-run default, timestamped backup, `--rollback`, temp-`HOME` fixtures green | dsh | ready |
| M3 | PATH note committed | `deploy/opencode/README.md` names `~/.opencode/bin`, `/opt/homebrew/bin`, `1.15.10`, and "do not uninstall" | dsh | ready |
| M4 | This PR green | exact check in §6 exits 0 and the output is pasted in the PR body | dsh | ready |
| M5 | Apply on M1 (host) | config installed on M1, shell `PATH` fixed, `command -v opencode` verified | gate:hardware | gate |

## 4. Task breakdown

Each row carries one owner (`owner:cursor`, `owner:dsh`, or a João-only gate)
and the command that verifies it. GitHub issues are canonical; this table and
`agents/TASKS.md` are the task view for LA-CFG-1.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read the open PRs/issues; record that `agents/` and `.cursor/rules/duo.mdc` are absent in this clone and PR #10 (LAT-9-CI) is still open | cursor | — | `gh pr list --state open`; `gh issue list --state open`; `test ! -e agents/STATE.json` |
| — | Commit `opencode.json.template` with the frontend URL, four-model allowlist, `gemma4:26b` default, no `:cloud` model | dsh | above | `python3 -m json.tool deploy/opencode/opencode.json.template`; `! grep -q ':cloud' deploy/opencode/opencode.json.template` |
| — | Commit `apply-opencode-config.sh` (dry-run default, timestamped backup, `--apply`, `--rollback`, template validation) | dsh | above | `scripts/apply-opencode-config.sh --help`; fixture test below |
| — | Commit temp-`HOME` fixtures covering dry-run, apply, backup, rollback, rejected URL, rejected cloud model, PATH note | dsh | above | `scripts/tests/test_apply_opencode_config.sh` |
| — | Commit the PATH-precedence note (managed `~/.opencode/bin` first; Homebrew 1.15.10 stays installed) | dsh | above | `grep -n 'opencode/bin\|/opt/homebrew/bin\|1.15.10\|uninstall' deploy/opencode/README.md` |
| — | Run the exact check in §6 on the PR head and paste the output in the PR body | dsh | above | §6 exits 0 |
| — | Cursor review of the exact head (scope fence, no forbidden state files, no host action) | cursor | above | review reports `BLOCKING: 0` |
| — | Merge this PR (**Q-lacfg1-merge**) | gate:jd | review | João/CoS only; no agent merge |
| — | Apply the config on M1 and fix `PATH` in the shell startup file, then verify (**Q-lacfg1-m1-apply**) | gate:hardware | merge + Q-lacfg1-path | on M1: `command -v opencode` = `$HOME/.opencode/bin/opencode`; `opencode --version` ≠ `1.15.10` |
| — | Follow-up: run `make check` once PR #10 (LAT-9-CI) is on `main` (**Q-lacfg1-make-check**) | dsh | merge of #10 | `make check` exits 0 on `main` |
| — | Follow-up: re-check the authoritative guard allowlist source and re-sync the template if it changes (**Q-lacfg1-guard-source**) | cursor | Q-lacfg1-guard-source | template model set == guard list; fixture green |
| — | Follow-up: resolve the real-IP convention collision (**Q-lacfg1-real-ip**) | gate:jd | — | João ruling recorded in `agents/DECISIONS.md` by João/CoS |

## 5. Interfaces and constraints

- **Build/test (portable, no hardware):** the project's declared portable check
  is `test -f README.md`. `make check` is **not on `main` yet**; PR #10
  (LAT-9-CI) adds it. This task does not add a competing `Makefile`.
- **Hardware/LAN:** **none in this PR.** Applying the config on M1 and editing
  `~/.zshrc` are `gate:hardware` (host) actions; DSH does not run them.
- **Irreversible steps:** none. The installer is dry-run by default, backs up
  before writing, and has `--rollback`. Uninstalling the Homebrew copy is
  explicitly out of scope.
- **One entry point:** the only non-schema URL in the template must be
  `http://100.80.26.89:8080/v1`. The installer refuses anything else, including
  a direct gateway/Ollama port.
- **Secrets:** the config uses the existing non-secret local key placeholder
  (`lattice-local-noauth`); no token, key, or private value is committed.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, `main` push, merge, deploy, flash,
  uninstall, host or LAN action.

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

git fetch origin main
git diff --name-only origin/main...HEAD | sort | tee /tmp/lacfg1-files.txt
git diff --name-only origin/main...HEAD | grep -Ev \
  '^(deploy/opencode/(opencode\.json\.template|README\.md)|scripts/apply-opencode-config\.sh|scripts/tests/test_apply_opencode_config\.sh|agents/(PLAN|TASKS)\.md)$' \
  && { echo "FAIL: path outside the LA-CFG-1 fence"; exit 1; } || echo "fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lacfg1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- project portable check ---"
test -f README.md && echo "portable-check-ok"

echo "--- fixtures (temp HOME) ---"
scripts/tests/test_apply_opencode_config.sh

echo "--- config assertions ---"
python3 -m json.tool deploy/opencode/opencode.json.template > /dev/null
grep -q '"baseURL": "http://100.80.26.89:8080/v1"' deploy/opencode/opencode.json.template
grep -q '"model": "lattice/gemma4:26b"' deploy/opencode/opencode.json.template
! grep -q ':cloud' deploy/opencode/opencode.json.template
echo "config-assertions-ok"

echo "--- secret scan of the added files ---"
if git diff --name-only origin/main...HEAD | xargs grep -nE \
  '(ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----|xox[baprs]-[A-Za-z0-9-]{10,})'; then
  echo "FAIL: secret-shaped string"; exit 1
else
  echo "secret-scan: OK (0 findings)"
fi

echo "--- make check when it exists (PR #10) ---"
if [ -f Makefile ] && grep -q '^check:' Makefile; then
  make check
else
  echo "make check: not on main yet (PR #10 / LAT-9-CI); portable check used"
fi

echo "lacfg1-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `fence-ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `portable-check-ok`,
`fixtures: 25 passed, 0 failed`, `config-assertions-ok`,
`secret-scan: OK (0 findings)`, and `lacfg1-exact-ok`. If PR #10 has landed,
`make check` runs too and must be green.

**Host step (gated, not run by DSH):**

```bash
# On the Mac M1, after merge and with gate:hardware cleared:
scripts/apply-opencode-config.sh            # dry-run: inspect the diff
scripts/apply-opencode-config.sh --apply    # writes + timestamped backup
export PATH="$HOME/.opencode/bin:$PATH"     # in ~/.zshrc, above Homebrew's dir
hash -r
command -v opencode                         # $HOME/.opencode/bin/opencode
opencode --version                          # not 1.15.10
```

## 7. Open questions for João

- [ ] **Q-lacfg1-merge** — merge this PR after DSH §6 is green and Cursor
      reports `BLOCKING: 0`. Agents never merge.
- [ ] **Q-lacfg1-real-ip** — `docs/README.md` says no real IP addresses appear
      in tracked files, but the acceptance criteria mandate the literal
      `http://100.80.26.89:8080/v1`. This PR follows the acceptance criteria
      (the URL is the single documented tailnet entry point). Confirm that this
      one address is allowed in `deploy/opencode/`, or choose the alternative
      (placeholder/env substitution in the template plus a required variable at
      apply time). This is João's ruling, not DSH's or Cursor's.
- [ ] **Q-lacfg1-m1-apply** — who applies this on M1 and edits the shell
      startup file? This is host work behind `gate:hardware`; DSH must not run
      it. Requires merge plus a cleared gate.
- [ ] **Q-lacfg1-path** — which startup file and which managed directory is
      canonical (`~/.opencode/bin/opencode` as in the existing M1 engine, vs a
      versioned install)? The note assumes `~/.opencode/bin`; confirm no later
      `PATH` line re-prepends Homebrew.
- [ ] **Q-lacfg1-guard-source** — is `deploy/gateway-providers.json` the
      authoritative guard allowlist, or does the guard publish its own list?
      The template is pinned to the four names in the task; if the guard list
      changes, the template, the installer's expected list, and the fixture
      must change together.
- [ ] **Q-lacfg1-make-check** — `make check` does not exist on `main` yet
      (PR #10 / LAT-9-CI is open). This PR uses the project's portable check
      and does not add a competing `Makefile`. After #10 merges, re-run
      `make check` on `main`.
- [ ] **Q-lacfg1-cloud-removal** — confirm the live M1 file no longer carries
      the removed cloud model after the apply. That is host-side verification
      behind the same `gate:hardware`.

## 8. Files

| file | responsibility |
|---|---|
| `deploy/opencode/opencode.json.template` | committed config: one frontend URL, four-model allowlist, `gemma4:26b` default, no cloud model |
| `deploy/opencode/README.md` | usage, allowlist, backup/rollback, PATH-precedence note |
| `scripts/apply-opencode-config.sh` | validate + dry-run/apply/rollback installer |
| `scripts/tests/test_apply_opencode_config.sh` | fixtures on throwaway `HOME`s |
| `agents/PLAN.md`, `agents/TASKS.md` | this plan and its task view |
