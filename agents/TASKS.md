# TASKS.md — LA-DOC-LATTICE-ENGINEERING-MANUAL-1B (`la-doc-lattice-engineering-manual-1b`)

Source plan: `agents/PLAN.md`. Docs campaign JD t75u part **b/12**: draft
operations-manual Build remnant + Environment variables (**RPi4 (Debian 13,
arm64)**; **Environment variables**; **Control plane (RPi4)**; **Frontend
(RPi4)**) from snapshotted `manual-part-b.md` (ops lines 42–84). Report-only;
do not rewrite the live manual unless João gates a fold.

**Kind:** doc_summary (research notes; no Go/code/deploy).
**Scope fence:** `docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md`,
`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md`,
`agents/PLAN.md`, `agents/TASKS.md`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.**
**Delivery:** exactly one PR from `cursor/**`; DSH runs §6 verify; João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Orient: open PRs/issues; note absent duo state files; search job-workdir input | `gh pr list --state open`; `test ! -f agents/STATE.json` |
| T1 | owner:cursor | DONE | Materialize `manual-part-b.md` (reconstructed from `docs/manual/operations-manual.md:42-84` because job workdir was missing; 43 lines / 2198 bytes) | `test -f docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md` |
| T2 | owner:cursor | DONE | Write DRAFT.md: Key points (4 labelled parts), Decisions, Open questions, Source files; path:line cites; <400 words | `grep -E '^### (RPi4|Environment variables|Control plane|Frontend)' docs/research/la-doc-lattice-engineering-manual-1b/DRAFT.md` |
| T3 | owner:cursor | DONE | Update `agents/PLAN.md` and this task view; every row has owner + verify | `git diff --name-only origin/main...HEAD` |
| T4 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in the PR body | `make check` exits 0 |
| T5 | owner:dsh | READY | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror command + output in the PR body / RUN.md (uncommitted) | §6 exits 0; `la-doc-eng-1b-exact-ok` |
| T6 | owner:cursor | READY | Review the exact head if a separate review pass runs: sections, cites, word budget, scope fence, no forbidden state files | Review reports `BLOCKING: 0` |
| T7 | gate:jd | GATE-JD | **Q-la-doc-eng-1b-merge** — merge after DSH verify | João/CoS merges; no agent merge |
| T8 | gate:jd | GATE-JD | **Q-la-doc-eng-1b-fold** — fold draft into live `docs/manual/operations-manual.md` or keep research-only | João ruling; no agent fold without gate |
| T9 | gate:jd | GATE-JD | **Q-la-doc-eng-1b-snapshot** — confirm reconstructed snapshot matches JD t75u job-workdir input | João ruling recorded by João/CoS |
| T10 | gate:jd | GATE-JD | **Q-la-doc-eng-1b-cut** — confirm cut before Gateway (Mac) env vars is intentional for b/12 | João ruling |

## Portable check (copy/paste)

```bash
make check
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, draft sections +
cites + word budget green, diff limited to the fenced paths.
