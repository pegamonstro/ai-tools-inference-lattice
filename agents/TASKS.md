# TASKS.md — LA-DOC-1 (`ai-tools-inferen-chief-of-staff-ad4f66`)

Source plan: `agents/PLAN.md`. A docs-only record that **32768 is the live
context cap** for the local agent and the Lattice guard, and that any
**`*-64k` model name is unverified** until a real 64k test passes.

**Kind:** docs, offline. **Scope fence:** `docs/measurements.md`,
`agents/PLAN.md`, `agents/TASKS.md` only.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not used by this PR.** The real 64k test is `gate:hardware`;
DSH stops at the gate.
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-ad4f66`
(never `cursor/**`); Cursor reviews, João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Orient/dedupe: no open issues; open PRs are #9 (docs) and #11 (LA-CFG-1); `agents/` and `.cursor/rules/duo.mdc` are absent from this clone; base `origin/main` `53c69b2`; main has no `agents/` after LAT-9-CI dropped them | `gh pr list --state open`; `gh issue list --state open`; `test ! -e agents/STATE.json`; `git rev-parse --short origin/main` |
| T1 | owner:dsh | READY | Add the LA-DOC-1 record to `docs/measurements.md`: 32768 is the live cap for the local agent and the guard; per-model 64k/128k/256k values in `deploy/gateway-providers.json` are M6 permissions, not an M1 raise | `grep -n 'LA-DOC-1' docs/measurements.md`; `grep -n '32768' docs/measurements.md` |
| T2 | owner:dsh | READY | State that a `*-64k` name is a label, unverified until a real 64k test passes, citing the rejected 65536 run (13 GB resident, ~2.2 GB swap) | `grep -niE '\*-64k|unverified' docs/measurements.md` |
| T3 | owner:dsh | READY | Keep the diff docs-only: no config, code, workflow, or spec change | `git diff --name-only origin/main...HEAD` lists only `docs/measurements.md`, `agents/PLAN.md`, `agents/TASKS.md` |
| T4 | owner:dsh | READY | Run **Exact check §6** from `agents/PLAN.md` on the PR head; paste command + output in the PR body | §6 exits 0; `ladoc1-exact-ok` |
| T5 | owner:cursor | READY | Cursor review of the exact head: scope fence, no forbidden state files, record matches the measured evidence and does not edit config | Review reports `BLOCKING: 0` |
| T6 | gate:jd | GATE-JD | **Q-ladoc1-merge** — merge only after DSH §6 is green and Cursor reports `BLOCKING: 0` | João/CoS merges; no agent merge |
| T7 | gate:jd | GATE-JD | **Q-ladoc1-agents-collision** — PR #11 adds the same `agents/PLAN.md` and `agents/TASKS.md` paths from base `a14062c`; `main` has neither. Choose merge order or request a forward-merge (no rebase/history rewrite) | João/CoS ruling recorded; later PR forward-merges cleanly |
| T8 | owner:cursor | READY | **Q-ladoc1-guard-source** — confirm whether `deploy/gateway-providers.json` / the OpenCode allowlist is authoritative or the guard list lives outside this repo | record's model set matches the guard list; no config edit |
| T9 | gate:hardware | gate:hardware | **Q-ladoc1-64k-test** — only if a 64k label is wanted: on the serving host (M6, 32 GB), load the exact model at `num_ctx 65536`, read `llama-server` RSS and `sysctl vm.swapusage` before/after | §6 hardware block records a no-swap 64k run; otherwise the label stays unverified |
| T10 | owner:dsh | READY | Follow-up (after **Q-ladoc1-merge**): run `make check` on `main` | `make check` exits 0 |
| T11 | gate:jd | GATE-JD | **Q-ladoc1-make-check** — `projects.yaml` still records `portable_check: test -f README.md` and `onboarded: false`; only João/CoS can update it after merge | `projects.yaml` row for this repo records `make check` / `onboarded: true` |

## Portable check (copy/paste)

```bash
make check
grep -n 'LA-DOC-1' docs/measurements.md
grep -niE 'unverified|\*-64k' docs/measurements.md
git diff --name-only origin/main...HEAD
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, the record lines, and
exactly the three fenced paths. The hardware `gate:hardware` block lives in
`agents/PLAN.md` §6 and is not run here.
