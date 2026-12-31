# Scoping record: LAT-AFM-1 retry — task `ai-tools-inferen-claude-assistant-76e512`

**Kind:** scoping/spec record (docs only)
**Project:** `ai-tools-inference-lattice` (`pegamonstro/ai-tools-inference-lattice`)
**Task branch:** `duo/ai-tools-inferen-claude-assistant-76e512`
**Recorded against:** `origin/main` @ `c39fd9cb3372dcbe651577c1ddbe763b727ef218`
**Verdict:** **SUPERSEDED / NO-OP** — LAT-AFM-1 is already merged on `main` via
**PR #22** (merged 2026-12-16), and **PR #16** is **CLOSED unmerged**
(2026-12-14), so the brief's instruction to “continue EXISTING PR #16 on its
branch” cannot be carried out literally. This PR adds this record and
refreshes the architect-owned `agents/PLAN.md` + `agents/TASKS.md`; it touches
no source code, tests, scripts, config, or README.

This file is the task-scoping document, matching the precedent
[`docs/specs/ai-tools-inferen-chief-of-staff-c832ae.md`](ai-tools-inferen-chief-of-staff-c832ae.md)
(`7a5040f docs(spec): duo scoping record for LAT-AFM-0 (c832ae)`). It is not a
new product spec: the normative AFM spec is
[`docs/specs/lattice-afm-provider.md`](lattice-afm-provider.md).

---

## 1. Brief vs repository reality

The brief asks to “build the kind=afm provider exactly per merged LAT-AFM-0 spec
(lattice #9), default OFF, AFM via 127.0.0.1 signed helper, unit tests with
mocked helper, README provider table update. Continue EXISTING PR #16 on its
branch.”

| Brief element | Repository state at head `c39fd9c` | Evidence |
|---|---|---|
| LAT-AFM-0 spec is merged (lattice #9) | **true** — PR #9 merged 2026-12-01, merge commit `3b6cd237bd2850c0a45939d902c667e5f38f8f1c`; spec on `main` | <https://github.com/pegamonstro/ai-tools-inference-lattice/pull/9>; `docs/specs/lattice-afm-provider.md:1-6` |
| “Continue EXISTING PR #16 on its branch” | **not possible** — PR #16 is **CLOSED**, `mergedAt: null`, `closedAt 2026-12-14T01:58:54Z`, head branch `duo/lat-afm-1` | <https://github.com/pegamonstro/ai-tools-inference-lattice/pull/16> |
| LAT-AFM-1 implementation is still outstanding | **false** — PR #22 “feat(gateway): revive kind=afm provider behind config (lattice-reland-1 / LAT-AFM-1)” is **MERGED** 2026-12-16T17:42:03Z, merge commit `ed80a6838e0e66f0eb1056914b694e5f59d742b5`; `main` is at `c39fd9c` whose parent is `ed80a68` | <https://github.com/pegamonstro/ai-tools-inference-lattice/pull/22>; `git show --stat ed80a68` |

Consequence: implementing LAT-AFM-1 again would duplicate merged code and
produce a second task PR. The correct scoping outcome is a **NO-OP receipt**
(this document); no build stage is needed for this task id.

---

## 2. Acceptance-criteria trace (all already satisfied on `main`)

The task brief lists no additional acceptance criteria; the five items in the
goal are traced below.

| Goal item | Where it is satisfied on `main` | Status |
|---|---|---|
| `kind=afm` provider exactly per merged LAT-AFM-0 spec | `loadProviders` selects `newAFMProvider` for `case "afm":` — `cmd/lattice-gateway/providers.go:114-120`; `AFMProvider` + loopback/Unix endpoint parser + unary/SSE chat client — `cmd/lattice-gateway/providers.go:470-790`; spec status → implemented behind config — `docs/specs/lattice-afm-provider.md:3`, table `:87-99`, decision log `:189-194` | **done** |
| default **OFF** | Empty `LATTICE_GATEWAY_PROVIDERS` yields the legacy Ollama-only provider — `cmd/lattice-gateway/providers.go:80-83`; tracked deploy config has **no** `"kind": "afm"` entry — `deploy/gateway-providers.json:3-10`; README states “AFM is default OFF” — `README.md:31-33,41`; tests `TestAFMProviderDisabledByDefault` / `TestAFMProviderAbsentWhenConfigOmitsIt` — `cmd/lattice-gateway/providers_test.go:487-512` | **done** |
| AFM only via loopback / `unix://` signed helper | `parseAFMEndpoint` rejects non-loopback URLs and relative sockets — `cmd/lattice-gateway/providers.go:482-538`, including a dial-time loopback re-check at `:523-537`; naming/model docs — `README.md:43-50`; licence conditions and helper binding contract — `docs/specs/lattice-afm-provider.md:23-30,50-62` | **done** (Gateway side; helper binary itself is deliberately not in the repo — spec `:62`, `:97-99`) |
| Unit tests with mocked helper | `cmd/lattice-gateway/providers_test.go:487-760` — 11 AFM tests (`TestAFMProviderDisabledByDefault`, `TestAFMProviderAbsentWhenConfigOmitsIt`, `TestLoadProvidersRegistersLoopbackAFM`, `TestLoadProvidersRejectsNetworkAFMEndpoint`, `TestParseAFMEndpointAcceptsLocalOnlyShapes`, `TestParseAFMEndpointRejectsEverythingRoutable`, `TestAFMProviderExecuteAgainstMockHelper`, `TestAFMProviderExecuteFailsLoudOnHelperError`, `TestAFMProviderExecuteStream`, `TestAFMProviderSerialisesCompletions`, `TestAFMProviderDialsUnixSocket`) | **done** |
| README provider table update | `README.md:29-50`; `afm` row with default **off** at `README.md:41` | **done** |

Concurrency-1 licence rule is enforced inside the provider (`acquire` —
`cmd/lattice-gateway/providers.go:585-598`) and proven by
`TestAFMProviderSerialisesCompletions` (`cmd/lattice-gateway/providers_test.go:669-733`).
AFM is announced as chat-only (no embeddings / tool calling) —
`cmd/lattice-gateway/providers.go:195-199`, tested at
`cmd/lattice-gateway/providers_test.go:514-540`.

### Verification run for this record (offline, no hardware/LAN)

At head `c39fd9c` on the task branch: `make check` →
`docs-lint: OK`, `secret-scan: OK (0 findings)`; `go test ./cmd/lattice-gateway/
-count=1 -run 'AFM'` → all 11 tests PASS. No helper was started, no live AFM
call was made, and `scripts/afm_bench.py` was not run.

---

## 3. Drift / follow-ups found (recorded; item 1 refreshed by this PR)

These are facts observed while scoping. Item 1 is refreshed by this PR; items
2–5 are recorded only, not fixed here.

1. **`agents/PLAN.md` and `agents/TASKS.md` were stale about LAT-AFM-1 —
   refreshed by this PR.** At head `c39fd9c`, `agents/PLAN.md:22` said
   “Provider **code** not on `origin/main` … no `case "afm"` in `providers.go`”
   and “**DELIVER** (revive)”; `agents/TASKS.md:24` said the same. That was
   true at the previous plan base `f0d19d5` (`agents/PLAN.md:12`), which
   predates the PR #22 merge (`ed80a68`, 2026-12-16). This PR rewrites both
   files as the NO-OP receipt for task `ai-tools-inferen-claude-assistant-76e512`.
2. **Spec §6 follow-up docs were not updated by LAT-AFM-1.** The spec's docs list
   (`docs/specs/lattice-afm-provider.md:153-167`) expects updates to the
   operations manual, architecture handbook, `lattice-mlx-provider.md` kinds
   table, and user guide when `"afm"` lands. At head `c39fd9c` those files contain
   no `afm` reference (verified by `grep -i afm` over `docs/manual/`,
   `docs/handbook/`, `docs/guide/`, `docs/specs/lattice-mlx-provider.md`).
3. **`docs/README.md` specifications table does not list the AFM spec.** Rows at
   `docs/README.md:59-69` have no `lattice-afm-provider.md` entry; the spec itself
   calls that indexing row optional (`docs/specs/lattice-afm-provider.md:165`).
4. **MINORs deferred in the PR #16 review** (recorded in the PR #16 body):
   helper non-200 collapsed to `500` where the spec text says `503`; the benchmark
   schema check is key-presence only; Go tests are not wired into CI
   (`agents/PLAN.md` §7). The DNS-rebinding hardening MINOR appears already
   addressed on `main` by the dial-time loopback check
   (`cmd/lattice-gateway/providers.go:523-537`) — DSH should re-verify rather than
   take this record's word for it.
5. **Benchmark stays dry by default.** `scripts/afm_bench.py:2-15,148-151` prints
   the plan and exits 0 without `--live` + `AFM_BENCH_LIVE=1`; it is not part of
   `make check` (`Makefile:14-20`; `.github/workflows/ci.yml:1-4`).

---

## 4. Open questions for João (explicitly not decided here)

- [ ] **Q-76e512-superseded** — accept this task as **NO-OP / superseded by
      merged PR #22** (close it without further implementation), or authorise a
      specific follow-up task instead?
- [ ] **Q-76e512-followups** — should any of §3's remaining follow-ups get a
      task: update the spec §6 docs (operations manual, handbook, MLX spec, user
      guide); add the `docs/README.md` spec index row; fix the helper non-200
      `500` vs `503` mapping; tighten `scripts/afm_bench.py` schema validation;
      wire `go test ./...` into CI?
- [ ] **Q-76e512-merge** — merge this docs-only PR via runner safe-merge after
      DSH verify and cross-model review approve on the current head. Agents never
      merge.
- [ ] **Q-76e512-live** — any live AFM enable (helper install/sign on the Mac,
      providers JSON `kind: "afm"`, L1/L2/L3 kill-switch flip, §7 acceptance,
      `scripts/afm_bench.py --live`) remains a separate operator gate, still
      **OFF**; not authorised by this PR (`docs/specs/lattice-afm-provider.md:125-137,171-183`;
      `agents/PLAN.md` §7).
- [ ] The five LAT-AFM-0 spec open questions remain open and unchanged — helper
      implementation/signing, mapped-but-down fail-loud vs local re-resolve,
      provenance tag/telemetry field, capability alias vs literal model ids, and
      Part C L1/L2/L3 naming parity (`docs/specs/lattice-afm-provider.md:198-204`).

---

## 5. Exact check DSH must run

Portable, offline except the read-only `gh` PR-state assertions; **never** start
the helper, flip providers config, or run `scripts/afm_bench.py --live`. Run from
the PR head after `git fetch origin main` (read-only; no push, no merge).

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
git fetch origin main >/dev/null 2>&1 || true

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*|cursor/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: PR branch must be duo/** (DSH fallback) or cursor/**"; exit 1 ;;
esac

DOC=docs/specs/ai-tools-inferen-claude-assistant-76e512.md
test -f "$DOC" && echo "doc-present-ok"

echo "--- diff fence (docs-only: record + plan/tasks refresh) ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/76e512-files.txt
while IFS= read -r f; do
  case "$f" in
    "$DOC"|agents/PLAN.md|agents/TASKS.md) ;;
    *) echo "FAIL: unexpected path $f"; exit 1 ;;
  esac
done < /tmp/76e512-files.txt
test -s /tmp/76e512-files.txt && echo "diff-fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/76e512-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- merged evidence on origin/main (offline) ---"
git merge-base --is-ancestor 045cd2dbf000be98c0da1ae39dd1b2c9a1f8a7da origin/main \
  && echo "afm-commit-ancestor-ok"
git merge-base --is-ancestor ed80a6838e0e66f0eb1056914b694e5f59d742b5 origin/main \
  && echo "pr22-merge-ancestor-ok"
grep -n 'case "afm":' cmd/lattice-gateway/providers.go
grep -n -E '^func (TestAFM|TestLoadProvidersRegistersLoopbackAFM|TestLoadProvidersRejectsNetworkAFMEndpoint|TestParseAFMEndpoint)' \
  cmd/lattice-gateway/providers_test.go
! grep -n '"kind"[[:space:]]*:[[:space:]]*"afm"' deploy/gateway-providers.json \
  && echo "deploy-default-off-ok"
grep -n '| `afm` |.*\*\*off\*\*' README.md && echo "readme-afm-off-ok"
grep -n 'Implemented behind config (LAT-AFM-1)' docs/specs/lattice-afm-provider.md

echo "--- PR state evidence (read-only GitHub) ---"
gh pr view 16 --json number,state,mergedAt,headRefName \
  --jq '"#16 \(.state) mergedAt=\(.mergedAt) head=\(.headRefName)"'
gh pr view 22 --json number,state,mergedAt,mergeCommit,headRefName \
  --jq '"#22 \(.state) mergedAt=\(.mergedAt) merge=\(.mergeCommit.oid) head=\(.headRefName)"'
gh pr view 9 --json number,state,mergedAt --jq '"#9 \(.state) mergedAt=\(.mergedAt)"'

echo "--- portable check ---"
make check

echo "--- mocked-helper AFM unit suite (no live helper) ---"
GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}" \
  go test ./cmd/lattice-gateway/ -count=1 -run 'AFM'

echo "ai-tools-inferen-claude-assistant-76e512-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `doc-present-ok`,
`diff-fence-ok`, `forbidden-state-absent-ok`, `diff-check-ok`,
`afm-commit-ancestor-ok`, `pr22-merge-ancestor-ok`, `deploy-default-off-ok`,
`readme-afm-off-ok`, `docs-lint: OK`, `secret-scan: OK (0 findings)`, the AFM Go
suite passing, and `ai-tools-inferen-claude-assistant-76e512-exact-ok`. PR-state
lines must read `#16 CLOSED mergedAt=null`, `#22 MERGED` with merge commit
`ed80a6838e0e66f0eb1056914b694e5f59d742b5`, and `#9 MERGED`.

**Hardware:** not needed. No `gate:hardware` step: no LAN, no Mac helper, no
live AFM, no benchmark run.

---

## 6. What “done” means for the next plan/build stage

- **For this task:** this docs-only PR (record + PLAN/TASKS refresh) is the full
  deliverable; “done” means the §5 check exits 0 on the PR head and the
  cross-model reviewer approves it. Then **João / runner** decides
  **Q-76e512-superseded** and **Q-76e512-merge**.
- **For the LAT-AFM-1 goal itself:** **already done** — Gateway `kind: "afm"` is
  merged on `main` via PR #22 (`ed80a68`) with default OFF, loopback/Unix-only
  helper endpoint validation, concurrency-1 gate, mocked-helper unit tests, and
  the README provider table row. There is no remaining build work for this task
  id unless João opens a follow-up from §4.
- **Still gated (unchanged):** L1 helper / L2 gateway registry / L3 control route
  stay **OFF**; enabling AFM requires the spec §7 acceptance list and a João
  operator decision (`docs/specs/lattice-afm-provider.md:125-137,171-183`).
