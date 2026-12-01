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
| T0 | owner:cursor | DONE | Orient/dedupe: no open issues; PR #9 (LAT-AFM-0) is merged; open PRs are #11 (LA-CFG-1) and this one; `agents/` is absent from `main` after LAT-9-CI dropped it; `origin/main` is `3b6cd23` and this branch forward-merged it (merge-base `53c69b2`) | `gh pr list --state open`; `gh issue list --state open`; `test ! -e agents/STATE.json`; `git rev-parse --short origin/main`; `git merge-base --short HEAD origin/main` |
| T1 | owner:dsh | DONE | Add the LA-DOC-1 record to `docs/measurements.md`: 32768 is the window the local agent declares and the guard announces; serving is per-model via `modelContextCeiling`, and the committed (M1) registry's 64k+ overrides are M6-measured permissions, not an M1 measurement | `grep -n 'LA-DOC-1' docs/measurements.md`; `grep -n '32768' docs/measurements.md` |
| T2 | owner:dsh | DONE | State that a `*-64k` name is a label, unverified until a real 64k test passes, citing the rejected 65536 run (13 GB resident, ~2.2 GB swap) | `grep -niE '\*-64k|unverified' docs/measurements.md` |
| T3 | owner:dsh | DONE | Keep the diff docs-only: no config, code, workflow, or spec change | `git diff --name-only origin/main...HEAD` lists only `docs/measurements.md`, `agents/PLAN.md`, `agents/TASKS.md` |
| T4 | owner:dsh | DONE | Run **Exact check §6** from `agents/PLAN.md` on the PR head; mirror the command + output in the PR body (RUN.md content) | §6 exits 0; `ladoc1-exact-ok` |
| T5 | owner:cursor | READY | Review of the exact head: scope fence, no forbidden state files, record matches the measured evidence and does not edit config. Round 1 at `4eb3a11` returned 1 blocking (the record claimed both layers *enforce* 32768, but `modelContextCeiling()` lets per-model overrides serve above it); this round rewrites the record to separate the declared/announced 32768 from per-model serving | Re-review reports `BLOCKING: 0` |
| T6 | gate:jd | GATE-JD | **Q-ladoc1-merge** — merge only after DSH §6 is green and Cursor reports `BLOCKING: 0` | João/CoS merges; no agent merge |
| T7 | gate:jd | GATE-JD | **Q-ladoc1-agents-collision** — PR #11 adds the same `agents/PLAN.md` and `agents/TASKS.md` paths from base `a14062c`; `main` has neither. Choose merge order or request a forward-merge (no rebase/history rewrite). Note: the pre-existing `Makefile` comment `see agents/PLAN.md T7` now resolves to this collision row, not the `make test` task; that stale cross-reference is tracked in T12, and this docs PR does not edit `Makefile` | João/CoS ruling recorded; later PR forward-merges cleanly |
| T8 | owner:cursor | READY | **Q-ladoc1-guard-source** — confirm whether `deploy/gateway-providers.json` / the OpenCode allowlist is authoritative or the guard list lives outside this repo | record's model set matches the guard list; no config edit |
| T9 | gate:hardware | gate:hardware | **Q-ladoc1-64k-test** — only if a 64k label is wanted: on the serving host (M6, 32 GB), load the exact model at `num_ctx 65536`, read `llama-server` RSS and `sysctl vm.swapusage` before/after | §6 hardware block records a no-swap 64k run; otherwise the label stays unverified |
| T10 | owner:dsh | READY | Follow-up (after **Q-ladoc1-merge**): run `make check` on `main` | `make check` exits 0 |
| T11 | gate:jd | GATE-JD | **Q-ladoc1-make-check** — `projects.yaml` still records `portable_check: test -f README.md` and `onboarded: false`; only João/CoS can update it after merge | `projects.yaml` row for this repo records `make check` / `onboarded: true` |
| T12 | owner:dsh | READY | Follow-up (out of scope here — acceptance forbids config/code changes): wire `make test` into CI and re-point the pre-existing `Makefile` comment that says `see agents/PLAN.md T7` (in this plan T7 is the `agents/` collision, not the make-test task) | A later PR adds a `make test` CI job and the comment points at that task; this docs PR does not edit `Makefile` |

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
