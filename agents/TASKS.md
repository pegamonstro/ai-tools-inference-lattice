# TASKS.md — LA-CFG-1 (`ai-tools-inferen-chief-of-staff-1313ed`)

Source plan: `agents/PLAN.md`. Commits the M1 OpenCode config (frontend-only
base URL, four-model guard allowlist, `gemma4:26b` default, no cloud model) with
a dry-run-by-default installer, timestamped backup/rollback, temp-`HOME`
fixtures, and a PATH-precedence note for the stale Homebrew OpenCode.

**Kind:** config/tooling, offline. **Scope fence:**
`deploy/opencode/opencode.json.template`, `deploy/opencode/README.md`,
`scripts/apply-opencode-config.sh`,
`scripts/tests/test_apply_opencode_config.sh`, `agents/PLAN.md`,
`agents/TASKS.md`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not used by this PR.** Applying on M1 and editing `~/.zshrc`
are `gate:hardware` host actions; DSH stops at the gate.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-1313ed`
(never `cursor/**`); Cursor reviews, João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Orient/dedupe: no open issues; open PRs are #9 (docs) and #10 (LAT-9-CI, `make check`); `agents/` and `.cursor/rules/duo.mdc` are absent in this clone; base `origin/main` `a14062c` | `gh pr list --state open`; `gh issue list --state open`; `test ! -e agents/STATE.json` |
| T1 | owner:dsh | READY | Commit `deploy/opencode/opencode.json.template`: only `http://100.80.26.89:8080/v1`, models `gemma4:12b`/`gemma4:26b`/`gemma4:31b`/`qwen3.8:27b`, default `lattice/gemma4:26b`, no `:cloud` model | `python3 -m json.tool deploy/opencode/opencode.json.template`; `! grep -q ':cloud' deploy/opencode/opencode.json.template` |
| T2 | owner:dsh | READY | Commit `scripts/apply-opencode-config.sh`: dry-run default, `--apply`, timestamped `opencode.json.bak.<UTC>` backup, `--rollback [FILE]`, rejects a non-frontend URL or an allowlist/cloud drift before writing | `scripts/apply-opencode-config.sh --help`; fixture test T3 |
| T3 | owner:dsh | READY | Commit `scripts/tests/test_apply_opencode_config.sh`: throwaway `HOME`s cover dry-run no-write, apply, second-apply no-op, backup, rollback, rollback-without-backup failure, rejected direct URL, rejected cloud model, PATH note | `scripts/tests/test_apply_opencode_config.sh` → `fixtures: 25 passed, 0 failed` |
| T4 | owner:dsh | READY | Commit the PATH-precedence note in `deploy/opencode/README.md`: managed `~/.opencode/bin` first, Homebrew `/opt/homebrew/bin` 1.15.10 shadowed, **do not uninstall** | `grep -n 'opencode/bin\|/opt/homebrew/bin\|1.15.10\|uninstall' deploy/opencode/README.md` |
| T5 | owner:dsh | READY | Run **Exact check §6** from `agents/PLAN.md` on the PR head; paste command + output in the PR body | §6 exits 0; `lacfg1-exact-ok` |
| T6 | owner:cursor | READY | Cursor review of the exact head: scope fence, no forbidden state files, no host action, installer safety | Review reports `BLOCKING: 0` |
| T7 | gate:jd | GATE-JD | **Q-lacfg1-merge** — merge only after DSH §6 is green and Cursor reports `BLOCKING: 0` | João/CoS merges; no agent merge |
| T8 | gate:hardware | gate:hardware | **Q-lacfg1-m1-apply** — on M1: dry-run, `--apply`, prepend `$HOME/.opencode/bin` to `PATH`, verify | `command -v opencode` = `$HOME/.opencode/bin/opencode`; `opencode --version` ≠ `1.15.10` |
| T9 | gate:jd | GATE-JD | **Q-lacfg1-real-ip** — repo convention forbids real IPs; acceptance mandates one. João rules whether `deploy/opencode/` may carry `100.80.26.89` or must use a placeholder/env | João ruling recorded by João/CoS; no agent edit |
| T10 | owner:cursor | READY | **Q-lacfg1-path** — confirm the canonical managed directory and startup file; ensure no later `PATH` line re-prepends Homebrew | note matches the chosen startup file; `command -v` check on M1 |
| T11 | owner:cursor | READY | **Q-lacfg1-guard-source** — confirm whether `deploy/gateway-providers.json` is the authoritative guard allowlist; re-sync template/installer/fixture together if it changes | template model set == guard list; fixture green |
| T12 | owner:dsh | READY | Follow-up (after **Q-lacfg1-merge** and PR #10): run `make check` on `main` | `make check` exits 0 |
| T13 | gate:hardware | gate:hardware | **Q-lacfg1-cloud-removal** — after apply on M1, confirm the live file has no cloud-tagged model | `grep -c ':cloud' ~/.config/opencode/opencode.json` = 0 |

## Portable check (copy/paste)

```bash
test -f README.md && echo portable-check-ok
scripts/tests/test_apply_opencode_config.sh
python3 -m json.tool deploy/opencode/opencode.json.template > /dev/null
! grep -q ':cloud' deploy/opencode/opencode.json.template
```

`make check` is not on `main` yet (PR #10 / LAT-9-CI). Once it lands:

```bash
make check
```
