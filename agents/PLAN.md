# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file on `main`; changes
> arrive by PR. This revision is the **DSH plan fallback** (Cursor is over its
> monthly pace and remains the reviewer), so DSH authors the plan text and
> Cursor reviews it through the task PR. Last updated: 2026-12-01.

**Task id:** `ai-tools-inferen-chief-of-staff-862f0b`
**Goal:** CLOG-LAT-11-MERGE-MAIN — forward-merge `main` into the Lattice PR
**#11** branch (`LA-CFG-1`) so the PR stops reporting `CONFLICTING`, without a
rebase or force-push. The local agent is João's top priority (t1899u/t1904u);
the partner reviewed #11 and reported no objection on 1 Dec 13:05.
**Base:** `origin/main` @ `5987cb1` (PR #13 / LA-DOC-1 merged).
**Delivery:** exactly one PR from `duo/ai-tools-inferen-chief-of-staff-862f0b`
(never `cursor/**`). Cursor reviews; João/CoS merges.

## 1. Objective

PR #11 adds six paths from base `a14062c`; `main` has since moved to `5987cb1`
because PR #13 (`LA-DOC-1`) added `agents/PLAN.md` and `agents/TASKS.md` plus the
**32768 live context cap** record. Both PRs *add* the same two `agents/` paths,
so #11 is now `CONFLICTING`. This task makes the real two-parent merge commit
that `main` → `#11` needs, resolves the two add/add conflicts by **keeping
#13's 32k-cap docs**, and leaves #11's own patch (the OpenCode config, installer,
fixtures, and PATH note) byte-for-byte unchanged.

Done means: #11 has a merge commit whose second parent is current `main`; the
conflicts in `agents/PLAN.md` and `agents/TASKS.md` are resolved in favour of
`main`'s #13 versions; the four LA-CFG-1 code/config paths are unchanged;
`make check` is green on the merged tree; and GitHub reports PR #11
`mergeable: MERGEABLE`, `mergeStateStatus: CLEAN`.

## 2. Scope

- **In:** the forward-merge commit on PR #11's branch
  `duo/ai-tools-inferen-chief-of-staff-1313ed`, and this `agents/PLAN.md` +
  `agents/TASKS.md` pair on the task branch.
- **Out (non-goals):** no rebase, no force-push, no history rewrite, no push to
  `main`; no change to #11's code/config/fixture/PATH-note content; no Go,
  gateway, deploy-service, plist, env, workflow, or spec edit; no merge by an
  agent; no hardware, LAN, rpi4, M1, or M6 action.

## 3. Preserved record (from #13 / LA-DOC-1 — must not regress)

`docs/measurements.md` and the merged `main` copy of `agents/PLAN.md` record
that **32768 is the live context cap** for the local agent and the Lattice
guard, and that any **`*-64k` model name is unverified** until a clean
(no-swap) 64k hardware run passes. The #11 conflict resolution keeps `main`'s
version of `agents/PLAN.md` and `agents/TASKS.md` verbatim, so this record is
not dropped by the forward-merge. This task does not edit `docs/measurements.md`.

## 4. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Branch state captured | #11 head `9947344`, `main` `5987cb1` recorded; remote head unchanged before push | dsh | ready |
| M2 | Forward-merge committed | merge commit `3b48af6` has parents `9947344` and `5987cb1` | dsh | ready |
| M3 | Conflicts resolved | `agents/PLAN.md` and `agents/TASKS.md` equal `main`'s #13 versions; 32768 record present | dsh | ready |
| M4 | #11 patch unchanged | `git diff 9947344 -- deploy/opencode scripts/` is empty | dsh | ready |
| M5 | Portable check | `make check` exits 0 on the merged tree (docs lint + secret scan) | dsh | ready |
| M6 | Non-force push | `9947344..3b48af6` fast-forward push to the #11 branch; no force | dsh | ready |
| M7 | #11 mergeable | GitHub reports PR #11 `mergeable: MERGEABLE`, `mergeStateStatus: CLEAN` | dsh | ready |
| M8 | Task PR green | this PR's `make check` is green; command + output pasted in the PR body | dsh | ready |
| M9 | Review | Cursor reviews the exact head and reports `BLOCKING: 0` | cursor | ready |
| M10 | Merge | João/CoS merges #11 and this task PR after M9; no agent merge | gate:jd | gate |

## 5. Task breakdown

Each row carries one owner (`owner:cursor`, `owner:dsh`, or a João-only gate)
and the command that verifies it. GitHub issues/PRs are canonical; this table
and `agents/TASKS.md` are the task view for CLOG-LAT-11-MERGE-MAIN.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read open PRs/issues; confirm #13 is merged, #11 is the only conflicting open PR, and `agents/` now exists on `main` | cursor | — | `gh pr list --state open`; `gh pr view 11 --json mergeable,mergeStateStatus`; `test -e agents/PLAN.md` |
| — | Capture the exact heads before touching #11 (`9947344`) and current `main` (`5987cb1`) | dsh | above | `git ls-remote origin refs/heads/duo/ai-tools-inferen-chief-of-staff-1313ed refs/heads/main`; `git rev-parse --short origin/main` |
| — | Create a real two-parent merge of `main` into #11's branch (no rebase, no force) in a writable clone | dsh | above | `git log -1 --pretty='%h %p'` shows two parents: `9947344 5987cb1` |
| — | Resolve the add/add conflicts in `agents/PLAN.md` and `agents/TASKS.md` by keeping #13's 32k-cap docs | dsh | above | `git diff --quiet origin/main -- agents/PLAN.md agents/TASKS.md`; `grep -c '32768' agents/PLAN.md docs/measurements.md` |
| — | Prove #11's own patch is unchanged: config, installer, fixtures, PATH note | dsh | above | `git diff 9947344 -- deploy/opencode scripts/apply-opencode-config.sh scripts/tests/test_apply_opencode_config.sh` is empty |
| — | Run the project portable check on the merged tree | dsh | above | `make check` exits 0; `docs-lint: OK`; `secret-scan: OK (0 findings)` |
| — | Push the merge commit to #11's branch as a fast-forward (never `--force`) | dsh | above | `git ls-remote origin refs/heads/duo/ai-tools-inferen-chief-of-staff-1313ed` = `3b48af6`; push reports `9947344..3b48af6` |
| — | Confirm GitHub reports #11 mergeable clean | dsh | push | `gh pr view 11 --json mergeable,mergeStateStatus` → `MERGEABLE` / `CLEAN` |
| — | Update this `agents/PLAN.md` and `agents/TASKS.md` for the goal and open the task PR | dsh | above | `git diff --name-only origin/main...HEAD` lists only `agents/PLAN.md`, `agents/TASKS.md` |
| — | Run §7 exact check on the task PR head and paste command + output in the PR body | dsh | above | §7 exits 0; `lat11-exact-ok` |
| — | Cursor review of the exact head (scope fence, #11 patch unchanged, 32k docs kept, no forbidden state files) | cursor | above | review reports `BLOCKING: 0` |
| — | Merge PR #11, then this task PR (**Q-lat11-merge**) | gate:jd | review | João/CoS only; no agent merge |
| — | Re-confirm the real-IP ruling for #11's `100.80.26.89` (**Q-lat11-real-ip**, carried from **Q-lacfg1-real-ip**) | gate:jd | — | João ruling recorded by João/CoS; no agent edit |
| — | Apply #11's OpenCode config + `PATH` on M1 (**Q-lat11-m1-apply**, carried from Q-lacfg1-m1-apply) | gate:hardware | merge + Q-lacfg1-path | on M1: `command -v opencode` = `$HOME/.opencode/bin/opencode`; `opencode --version` ≠ `1.15.10` |

## 6. Interfaces and constraints

- **Build/test (portable, no hardware):** `make check` = `make docs-lint` +
  `make secret-scan`. Offline, needs only git + python3; it is the CI check
  (`.github/workflows/ci.yml`). `make test` (Go) is out of scope for this
  docs-only task PR.
- **Merge mechanics:** forward-merge only. The push to the #11 branch must be a
  non-force fast-forward (`9947344..3b48af6`). Never rebase, never rewrite #11's
  history, never push to `main`.
- **Conflict policy:** for `agents/PLAN.md` and `agents/TASKS.md`, `main`'s
  #13-completed body wins so the 32768 live-cap record is preserved. #11's four
  code/config paths are not edited.
- **Hardware/LAN:** none for the merge. The only hardware step is #11's
  pre-existing M1 apply gate; DSH stops at `gate:hardware` and does not touch
  M1, M6, rpi4, or the LAN.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `cursor/**` branch, a `main` push, a
  merge, a deploy, a flash, or any code/config edit.

## 7. Exact check DSH must run

Portable, hardware-free; run from the task branch. Replace `<merge-commit>` with
the pushed #11 merge commit (`3b48af6`) when re-verifying.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be duo/**"; exit 1 ;;
esac

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/lat11-files.txt
git diff --name-only origin/main...HEAD \
  | grep -Ev '^agents/(PLAN|TASKS)\.md$' \
  && { echo "FAIL: path outside the CLOG-LAT-11 fence"; exit 1; } || echo "fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lat11-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "--- preserved 32k record ---"
grep -n '32768' docs/measurements.md
grep -niE 'unverified|\*-64k' docs/measurements.md

echo "--- #11 forward-merge assertions (network) ---"
merge_sha=$(git ls-remote origin refs/heads/duo/ai-tools-inferen-chief-of-staff-1313ed | cut -f1)
echo "pr11-head=$merge_sha"
test "$merge_sha" = "3b48af6b54121c1fce6080765b7e7f0c28468b43" && echo "pr11-head-ok"
gh pr view 11 --json mergeable,mergeStateStatus --jq '"pr11=\(.mergeable)/\(.mergeStateStatus)"'
echo "lat11-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `fence-ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, the 32k record lines, `pr11-head-ok`,
`pr11=MERGEABLE/CLEAN`, and `lat11-exact-ok`.

**Hardware step — `gate:hardware`, NOT run by this PR.** There is no hardware
step for the merge itself. It is listed only because #11 already carries the M1
apply gate (`Q-lat11-m1-apply`), inherited from LA-CFG-1; it is performed by a
human on M1 after merge, never by DSH from this task:

```bash
# On M1 only, after João's gate:
scripts/apply-opencode-config.sh --help          # dry-run is the default
scripts/apply-opencode-config.sh --apply
command -v opencode                              # expect $HOME/.opencode/bin/opencode
opencode --version                               # expect != 1.15.10 (Homebrew shadowed)
```

## 8. Open questions for João

- [ ] **Q-lat11-merge** — merge PR #11 first (now forward-merged and clean), then
      this task PR. Agents never merge.
- [ ] **Q-lat11-real-ip** — #11 carries the literal tailnet URL
      `http://100.80.26.89:8080/v1`; `docs/README.md` prefers placeholders.
      Confirm the exception for `deploy/opencode/` or require env substitution.
      (Carried from **Q-lacfg1-real-ip**; not decided by an agent.)
- [ ] **Q-lat11-agents-docs** — this resolution keeps `main`'s #13
      `agents/PLAN.md`/`agents/TASKS.md` and drops #11's older per-task copies.
      Confirm that is the desired single-source-of-truth outcome; otherwise a
      follow-up docs PR can merge both task views.
- [ ] **Q-lat11-m1-apply** — apply #11's config on M1 and fix shell `PATH`
      (`gate:hardware`). Only after merge; DSH stops at the gate.
- [ ] **Q-lat11-make-check** — `~/work/duo/projects.yaml` still records
      `portable_check: test -f README.md` and `onboarded: false`; only João/CoS
      can point it at `make check` / `onboarded: true`.
