# TASKS.md — LA-DOC-LATTICE-USER-MANUAL-1B1 (`la-doc-lattice-user-manual-1b1`)

Source plan: `agents/PLAN.md`. Docs campaign (JD t75u, 8 Dec 2026), user
manual part b1: draft Examples (**curl**; **Python SDK**; **lattice-cli**) from
snapshotted `user-guide-part-b1.md` (guide lines 140–199). Report-only; do not
rewrite the live guide unless João gates a fold.

**Kind:** docs draft + plan (no Go/code/deploy).
**Scope fence:** `docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md`,
`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md`,
`agents/PLAN.md`, `agents/TASKS.md`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.** Optional post-fold smoke is
`gate:hardware`; DSH stops at the gate.
**Delivery:** exactly one PR from `cursor/**`; DSH runs §6 verify; João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | DONE | Orient: open PRs/issues; note absent duo state files; search job-workdir input | `gh pr list --state open`; `test ! -f agents/STATE.json` |
| T1 | owner:cursor | DONE | Materialize `user-guide-part-b1.md` (reconstructed from `docs/guide/user-guide.md:140-199` because job workdir was missing) | `test -f docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md` |
| T2 | owner:cursor | DONE | Write DRAFT.md: Key points (curl; Python SDK; lattice-cli), Decisions, Open questions, Source files; path:line cites; <500 words | `grep -E '^### (curl|Python SDK|lattice-cli)$' docs/research/la-doc-lattice-user-manual-1b1/DRAFT.md` |
| T3 | owner:cursor | DONE | Update `agents/PLAN.md` and this task view; every row has owner + verify | `git diff --name-only origin/main...HEAD` |
| T4 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in the PR body | `make check` exits 0 |
| T5 | owner:dsh | READY | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror command + output in the PR body / RUN.md (uncommitted) | §6 exits 0; `la-doc-1b1-exact-ok` |
| T6 | owner:cursor | READY | Review the exact head if a separate review pass runs: sections, cites, word budget, scope fence, no forbidden state files | Review reports `BLOCKING: 0` |
| T7 | gate:jd | GATE-JD | **Q-la-doc-1b1-merge** — merge after DSH verify | João/CoS merges; no agent merge |
| T8 | gate:jd | GATE-JD | **Q-la-doc-1b1-fold** — fold draft into live `docs/guide/user-guide.md` §5 or keep research-only | João ruling; no agent fold without gate |
| T9 | gate:jd | GATE-JD | **Q-la-doc-1b1-snapshot** — confirm reconstructed snapshot matches JD t75u job-workdir input | João ruling recorded by João/CoS |
| T10 | gate:jd | GATE-JD | **Q-la-doc-1b1-cli-cut** — confirm intended `lattice-cli` invocation past the line-199 cut | João ruling; agents must not invent |
| T11 | gate:hardware | gate:hardware | **Q-la-doc-1b1-live** — optional post-fold client smoke: curl + SDK plain/stream (+ CLI if gated) | on host only; not part of `make check` |

## Portable check (copy/paste)

```bash
make check
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, draft sections +
cites + word budget green, diff limited to the fenced paths. The
`gate:hardware` smoke lives in `agents/PLAN.md` §6 and is not run here.
