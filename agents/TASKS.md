# TASKS.md — LA-DOC-LATTICE-USER-MANUAL-1A-R2 (`la-doc-lattice-user-manual-1a-r2`)

Source plan: `agents/PLAN.md`. Docs campaign retry (JD t75u): draft remaining
user-manual parts (**Routing envelope**; **Streaming**) from snapshotted
`user-guide-part-a2.md` (guide lines 61–139). Report-only; do not rewrite the
live guide unless João gates a fold.

**Kind:** docs draft + plan (no Go/code/deploy).
**Scope fence:** `docs/research/la-doc-lattice-user-manual-1a-r2/DRAFT.md`,
`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md`,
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
| T1 | owner:cursor | DONE | Materialize `user-guide-part-a2.md` (reconstructed from `docs/guide/user-guide.md:61-139` because job workdir was missing) | `test -f docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md` |
| T2 | owner:cursor | DONE | Write DRAFT.md: Key points (Routing envelope; Streaming), Decisions, Open questions, Source files; path:line cites; <500 words | `grep -E '^### (Routing envelope|Streaming)$' docs/research/la-doc-lattice-user-manual-1a-r2/DRAFT.md` |
| T3 | owner:cursor | DONE | Update `agents/PLAN.md` and this task view; every row has owner + verify | `git diff --name-only origin/main...HEAD` |
| T4 | owner:cursor | DONE | Run `make check` on the PR head; paste command + output in the PR body | `make check` exits 0 |
| T5 | owner:dsh | DONE | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror command + output in the PR body / RUN.md (uncommitted) | §6 exits 0; `la-doc-1a-r2-exact-ok` (DSH 2026-12-15 on `ad941b4`) |
| T6 | owner:cursor | READY | Review the exact head if a separate review pass runs: sections, cites, word budget, scope fence, no forbidden state files | Review reports `BLOCKING: 0` |
| T7 | gate:jd | GATE-JD | **Q-la-doc-1a-r2-merge** — merge after DSH verify | João/CoS merges; no agent merge |
| T8 | gate:jd | GATE-JD | **Q-la-doc-1a-r2-fold** — fold draft into live `docs/guide/user-guide.md` or keep research-only | João ruling; no agent fold without gate |
| T9 | gate:jd | GATE-JD | **Q-la-doc-1a-r2-snapshot** — confirm reconstructed snapshot matches JD t75u job-workdir input | João ruling recorded by João/CoS |
| T10 | gate:hardware | gate:hardware | **Q-la-doc-1a-r2-live** — optional post-fold client smoke: `stream:true` SSE + `LOCAL_ONLY` never silent-cloud | on host only; not part of `make check` |

## Portable check (copy/paste)

```bash
make check
# then the exact check in agents/PLAN.md §6
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, draft sections +
cites + word budget green, diff limited to the fenced paths. The
`gate:hardware` smoke lives in `agents/PLAN.md` §6 and is not run here.
