# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file. Changes arrive by PR.
> This clone had no `agents/` directory when LA-DOC-1 started (main is
> `53c69b2`); this PR creates `PLAN.md` and `TASKS.md` for this task only.
> Last updated: 2026-12-01.

**Task id:** `ai-tools-inferen-chief-of-staff-ad4f66`
**Goal:** LA-DOC-1 — docs-only record that **32768 is the live context cap**
for the local agent and the Lattice guard, and that any **`*-64k` model name is
unverified** until a real 64k test passes.
**Base:** `origin/main` @ `53c69b2`; `main` is not moved by this task.
**Delivery:** exactly one docs-only PR from
`duo/ai-tools-inferen-chief-of-staff-ad4f66` (DSH plan fallback: Cursor is over
its monthly pace and remains the reviewer; this branch must never be
`cursor/**`).

## 1. Objective

Stop the repo and the local agent from treating a 64k-sounding model name as a
measured 64k capability. Record, in one place, that:

- the live cap enforced by the gateway and declared by the local agent / guard
  allowlist is **32768**;
- larger per-model values in `deploy/gateway-providers.json` are M6 *permissions*
  backed by M6 measurements, not a raise of the 16 GB local-agent/guard cap;
- a `*-64k` name is a **label**, and stays unverified until the gated hardware
  test in §6 records a clean (no-swap) 64k run.

Done means the record exists in a project doc, `agents/PLAN.md` and
`agents/TASKS.md` describe the work with owners and verify commands, and this PR
is green on `make check` (docs lint + secret scan).

## 2. Scope

- **In:** `docs/measurements.md` (the record), and this `agents/PLAN.md` +
  `agents/TASKS.md` pair.
- **Out (non-goals):** no Go source, config, deploy file, plist, env, workflow,
  spec, or existing benchmark edit; no change to `deploy/gateway-providers.json`
  or the gateway's `maxContext`; no model rename, no allowlist edit; no
  hardware, LAN, rpi4, M1, or M6 action; no merge.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Record committed | `docs/measurements.md` states the 32768 live cap and that `*-64k` is unverified | dsh | ready |
| M2 | Plan + tasks committed | `agents/PLAN.md` and `agents/TASKS.md` carry owners and verify commands | dsh | ready |
| M3 | This PR green | exact check in §6 exits 0; command + output pasted in the PR body | dsh | ready |
| M4 | Review | Cursor reviews the exact head; reports `BLOCKING: 0` | cursor | ready |
| M5 | Merge | João/CoS merges after M3 and M4; no agent merge | gate:jd | gate |
| M6 | Real 64k test (only if a 64k label is wanted) | a clean no-swap 64k run is recorded on the serving host, then the label may be promoted | gate:hardware | gate |

## 4. Task breakdown

Each row carries one owner (`owner:cursor`, `owner:dsh`, or a João-only gate)
and the command that verifies it. GitHub issues are canonical; this table and
`agents/TASKS.md` are the task view for LA-DOC-1.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read open PRs/issues; record that `agents/` and `.cursor/rules/duo.mdc` are absent from this clone and main is `53c69b2` | cursor | — | `gh pr list --state open`; `gh issue list --state open`; `test ! -e agents/STATE.json` |
| — | Record in `docs/measurements.md` that 32768 is the live cap for the local agent and the guard, and that `*-64k` names are unverified | dsh | above | `grep -n 'LA-DOC-1' docs/measurements.md`; `grep -niE '\*-64k|unverified' docs/measurements.md` |
| — | Keep the record docs-only: no config/code path in the diff | dsh | above | `git diff --name-only origin/main...HEAD` lists only `docs/measurements.md`, `agents/PLAN.md`, `agents/TASKS.md` |
| — | Run exact check §6 on the PR head; paste command + output in the PR body | dsh | above | §6 exits 0; `ladoc1-exact-ok` |
| — | Cursor review of the exact head (scope fence, no forbidden state files, record matches measured evidence) | cursor | above | review reports `BLOCKING: 0` |
| — | Merge this PR (**Q-ladoc1-merge**) | gate:jd | review | João/CoS only; no agent merge |
| — | Resolve the `agents/` collision with PR #11 (**Q-ladoc1-agents-collision**) | gate:jd | merge order | João/CoS decides merge order or asks for a forward-merge; no rebase, no history rewrite |
| — | Confirm the authoritative guard allowlist source (**Q-ladoc1-guard-source**) | cursor | — | record's model set matches the guard list; no config edit |
| — | Real 64k test, only if a 64k label is wanted (**Q-ladoc1-64k-test**) | gate:hardware | M5 + Q-ladoc1-guard-source | §6 hardware block records a no-swap 65536 run; otherwise the label stays unverified |

## 5. Interfaces and constraints

- **Build/test (portable, no hardware):** `make check` = `make docs-lint` +
  `make secret-scan`. It is offline, needs only git + python3, and is the only
  check this PR runs. `make test` (Go) is not needed for a docs-only diff.
- **Hardware/LAN:** none in this PR. The real 64k test is `gate:hardware`;
  DSH stops at the gate and never touches M1, M6, or the LAN.
- **Source of truth:** `docs/measurements.md` "Context ceiling decision" (32768
  measured, 65536 rejected: 13 GB resident, ~2.2 GB swap on the 16 GB host),
  `cmd/lattice-gateway/main.go` (`maxContext` default 32768), and the per-model
  `context` permissions in `deploy/gateway-providers.json` (M6 ceilings).
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `cursor/**` branch, a `main` push, a
  merge, a deploy, a flash, or any config/code edit.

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

echo "--- diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/ladoc1-files.txt
git diff --name-only origin/main...HEAD \
  | grep -Ev '^(agents/(PLAN|TASKS)\.md|docs/measurements\.md)$' \
  && { echo "FAIL: path outside the LA-DOC-1 fence"; exit 1; } || echo "fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/ladoc1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "--- record assertions ---"
grep -n 'LA-DOC-1' docs/measurements.md
grep -n '32768' docs/measurements.md
grep -niE 'unverified|\*-64k' docs/measurements.md
grep -n 'owner:cursor' agents/TASKS.md
grep -n 'owner:dsh' agents/TASKS.md
grep -n 'gate:hardware' agents/TASKS.md
grep -n 'make check' agents/PLAN.md agents/TASKS.md
echo "ladoc1-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `fence-ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, the record assertion lines, and
`ladoc1-exact-ok`.

**Hardware step — `gate:hardware`, NOT run by this PR.** Only needed if a 64k
label is wanted, and only after M5. One heavy job at a time; never stack heavy
models. On the host that would serve the 64k window (M6, 32 GB):

```bash
# 1. baseline
sysctl vm.swapusage
# 2. load the exact model at 64k through the gateway, 1-token reply
curl -sS -X POST 'http://<m6-gateway>:8081/v1/chat/completions' \
  -H 'content-type: application/json' \
  -d '{"model":"<model>","messages":[{"role":"user","content":"hi"}],"max_tokens":1,"options":{"num_ctx":65536}}'
# 3. read the resident process, not `ollama serve`
ps -o rss= -p "$(pgrep -f 'llama-server.*<model>')"
# 4. second reading
sysctl vm.swapusage
```

**PASS** only if the swap delta is ~0 and RSS stays inside the host's measured
headroom. Otherwise the 64k label stays **unverified** and the 32768 cap stands.
Do not run this in this PR; do not promote a `*-64k` name on the strength of the
name.

## 7. Open questions for João

- [ ] **Q-ladoc1-merge** — merge after DSH §6 is green and Cursor reports
      `BLOCKING: 0`. Agents never merge.
- [ ] **Q-ladoc1-agents-collision** — PR #11 (`LA-CFG-1`) also creates
      `agents/PLAN.md` and `agents/TASKS.md` from base `a14062c`, while `main`
      (`53c69b2`) has neither. Both PRs add the same paths, so whichever merges
      second conflicts. Choose merge order or ask for a forward-merge; no rebase
      and no history rewrite by an agent.
- [ ] **Q-ladoc1-guard-source** — is `deploy/gateway-providers.json` (or the
      OpenCode allowlist) the authoritative guard list, or does it live outside
      this repo? This record names the live cap only; it does not add or rename
      models.
- [ ] **Q-ladoc1-64k-test** — do we actually want a 64k variant? If yes, it needs
      the `gate:hardware` run above and a follow-up docs/config PR; if no, keep
      32768 and treat every `*-64k` name as unverified indefinitely.
- [ ] **Q-ladoc1-make-check** — `~/work/duo/projects.yaml` still records
      `portable_check: test -f README.md` and `onboarded: false` for this repo.
      Only João/CoS can change it, after merge, to `make check` /
      `onboarded: true`.
