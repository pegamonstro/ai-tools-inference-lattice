# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file on `main`; changes
> arrive by PR. This revision is the **DSH plan fallback** (Cursor is over its
> monthly pace and remains the reviewer), so DSH authors the plan text and
> Cursor reviews it through the task PR. Last updated: 2026-12-05.

**Task id:** `lat-afm-1`
**Goal:** LAT-AFM-1 — implement the merged LAT-AFM-0 spec (lattice PR #9) as a
Gateway provider `kind: "afm"`, **default OFF behind config**, reachable only
through the code-signed `127.0.0.1`/Unix-socket helper; add unit tests against a
mocked helper, a tiny short-structured benchmark script that is **not run
live**, and update the README provider table.
**Base:** `origin/main` @ `70627e7` (PR #14 / CLOG-LAT-11-MERGE-MAIN merged).
**Delivery:** exactly one PR from `duo/lat-afm-1` (never `cursor/**`). Cursor
reviews; João/CoS merges. No deploy, restart, flash, or hardware/LAN action.

## 1. Objective

`loadProviders` already switches on a JSON `kind`, but no `"afm"` case exists
(`cmd/lattice-gateway/providers.go`). LAT-AFM-0 records the contract: a
Mac-local, code-signed helper bound only to `127.0.0.1` or a `0600` Unix socket,
concurrency 1, chat-shaped, never Apple's `fm serve` on a network port. This task
turns that contract into code:

- `AFMProvider` (chat-only, unary + SSE streaming) and `case "afm":` in
  `loadProviders`, with **startup validation** that the endpoint is loopback or
  an absolute `unix://` path and a load error for anything routable.
- A provider-level **concurrency-1** gate so the licence rule holds even if
  `LATTICE_GATEWAY_MAX_SLOTS` is raised.
- **Default OFF:** unset `LATTICE_GATEWAY_PROVIDERS` stays Ollama-only; a
  providers file without a `kind: "afm"` entry registers no AFM provider and
  enables no AFM model route.
- Unit tests with an `httptest` mocked helper: success, error envelope,
  streaming, endpoint rejection, default-OFF, and a double-flight probe proving
  one in-flight completion.
- `scripts/afm_bench.py`: a tiny short-structured probe (20 calls, JSON schema
  check, p50/p95) that is a **dry run by default** and is not invoked by
  `make check`.
- README provider table gains an `afm` row and states default OFF.

Done means: `make check` exits 0, `go test ./...` is green, the provider is
absent unless configured, no live AFM call is made, and the diff stays inside
the fence in §7.

## 2. Scope

- **In:** `cmd/lattice-gateway/providers.go`,
  `cmd/lattice-gateway/providers_test.go`, `scripts/afm_bench.py`,
  `README.md`, `docs/specs/lattice-afm-provider.md` (status + decision log),
  and this `agents/PLAN.md` + `agents/TASKS.md` pair.
- **Out (non-goals):** no helper binary, LaunchAgent/plist, socket file, or
  signing step; no deploy, gateway restart, rpi4/M6/M1 action, or LAN/VPN call;
  no live AFM/Lattice request; no change to `LATTICE_GATEWAY_PROVIDERS` on a
  host; no S.E.E.D. repo change; no enablement of L1/L2/L3; no Go refactor
  outside the AFM provider; no edit to `.github/workflows/`, the `Makefile`,
  `agents/STATE.json`, `agents/DIGEST.md`, or `agents/DECISIONS.md`; never
  commit `RUN.md`, `agents/STATE.json`, or `STATE.json`.

## 3. Spec anchors (LAT-AFM-0, `docs/specs/lattice-afm-provider.md`)

- Licence conditions are normative and verbatim: personal non-commercial use;
  local-only listener (`0600` Unix socket or `127.0.0.1`), never networked
  `fm serve`/helper; **concurrency 1**; no train/fine-tune/distil/embed; no
  portal/X-Wars; human review before CANONICAL; provenance tag; S.E.E.D. only
  via the supported Lattice URL.
- Three-layer kill switch (§4) is **default OFF**; §7 acceptance-before-enable
  is not satisfied by this PR and no agent may flip L1/L2/L3.
- Fail-loudly posture: an AFM-mapped model with the helper down is an error, not
  a silent re-home to cloud or another local provider.
- The helper's exact implementation/signing and the provenance tag remain João
  decisions (§8 below); this PR implements the Gateway half only.

## 4. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Orient | Read PLAN/TASKS, PR #9 (merged spec), open PRs (#11, #15); record `.cursor/rules/duo.mdc`, `agents/STATE.json`, `agents/DECISIONS.md` absent in this clone | cursor | ready |
| M2 | Provider implemented | `AFMProvider` + `case "afm"`; loopback/Unix endpoint validation fails loudly at load; chat-only capabilities | dsh | ready |
| M3 | Default OFF proven | `loadProviders("")` and a providers file without `afm` register no AFM provider; no tracked deploy config enables it | dsh | ready |
| M4 | Concurrency 1 | Provider single-flight gate; double-flight unit test observes max 1 in-flight helper call | dsh | ready |
| M5 | Tests | Mocked-helper unary, error, streaming, endpoint-rejection, default-OFF tests pass | dsh | ready |
| M6 | Benchmark script | `scripts/afm_bench.py` dry-runs by default; refuses non-loopback; not wired into `make check` | dsh | ready |
| M7 | README provider table | `afm` row present with **default off** and the local-only helper rule | dsh | ready |
| M8 | Portable check | `make check` exits 0 (`docs-lint: OK`, `secret-scan: OK (0 findings)`) | dsh | ready |
| M9 | Go tests | `go test ./...` exits 0 | dsh | ready |
| M10 | Review | Cursor reviews the exact head: spec parity, default OFF, no live call, scope fence | cursor | ready |
| M11 | Merge | João/CoS merges after M10; no agent merge | gate:jd | gate |
| M12 | Enablement (later) | Helper deploy + §7 checklist + L1/L2/L3 flip on the live hosts | gate:hardware | gate |

## 5. Task breakdown

GitHub issues/PRs are canonical; this table and `agents/TASKS.md` are the task
view for LAT-AFM-1.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read merged #9 spec and the current provider registry; confirm no open PR already implements `afm` | owner:cursor | — | `gh pr list --state open`; `grep -n 'case "afm"' cmd/lattice-gateway/providers.go` (must be empty before M2) |
| — | Add `AFMProvider` (unary + SSE, chat-only) to `cmd/lattice-gateway/providers.go` | owner:dsh | above | `go build ./...`; `grep -n 'type AFMProvider struct' cmd/lattice-gateway/providers.go` |
| — | Add `parseAFMEndpoint`: accept loopback/`unix://` only, reject `0.0.0.0`/LAN/tailnet at load | owner:dsh | above | `go test ./cmd/lattice-gateway/ -run 'TestParseAFMEndpoint|TestLoadProvidersRejectsNetworkAFM'` |
| — | Add `case "afm":` to `loadProviders`; keep unset config Ollama-only | owner:dsh | above | `go test ./cmd/lattice-gateway/ -run 'TestAFMProviderDisabledByDefault|TestAFMProviderAbsentWhenConfigOmitsIt'` |
| — | Enforce concurrency 1 in the provider and prove it with a double-flight mocked helper | owner:dsh | above | `go test ./cmd/lattice-gateway/ -run TestAFMProviderSerialisesCompletions -v` |
| — | Mocked-helper unit tests: success, `{"error":…}` envelope, SSE stream, `/health` chat-only announcement | owner:dsh | above | `go test ./cmd/lattice-gateway/ -run 'TestAFMProvider|TestLoadProvidersRegistersLoopbackAFM' -v` |
| — | Add `scripts/afm_bench.py` (20 short structured calls, schema validity + p50/p95, dry-run by default, loopback-only) | owner:dsh | above | `python3 scripts/afm_bench.py` prints `DRY RUN`; `python3 scripts/afm_bench.py --live` without `AFM_BENCH_LIVE=1` still does not call |
| — | Update README provider table with the `afm` row and default-OFF statement | owner:dsh | above | `grep -n 'afm' README.md`; row says **off** |
| — | Update the AFM spec status/decision log for the implemented-behind-config stage | owner:dsh | above | `grep -n 'LAT-AFM-1' docs/specs/lattice-afm-provider.md` |
| — | Update `agents/PLAN.md` and `agents/TASKS.md` for this goal and open the task PR | owner:dsh | above | `git diff --name-only origin/main...HEAD` lists only the §7 fence |
| — | Run the §7 exact check on the PR head; paste command + output in the PR body | owner:dsh | above | §7 exits 0 with `lat-afm-1-exact-ok` |
| — | Cursor review of the exact head: spec parity, default OFF, scope fence, no live call, no forbidden state files | owner:cursor | above | review reports `BLOCKING: 0` |
| — | **Q-lat-afm-merge** — merge this PR after review | gate:jd | review | João/CoS only; no agent merge |
| — | **Q-lat-afm-helper / provenance / alias / Part C** — answer the LAT-AFM-0 §Open questions before any enablement | gate:jd | — | João ruling recorded by João/CoS; no agent edit |
| — | Enablement on the live hosts: helper deploy, §7 checklist, L1/L2/L3 flip | gate:hardware | merge + Q-lat-afm-helper | on M6, not run by this PR; `scripts/afm_bench.py --live` with `AFM_BENCH_LIVE=1` |

## 6. Interfaces and constraints

- **Provider contract.** `Provider.Execute` + optional `StreamingProvider`;
  `AFMProvider` implements both so streaming clients get SSE, not a surprise
  JSON body. It reuses the existing `Response`/`Usage`/`finishReasonFromUpstream`
  shapes — no new wire types.
- **Local-only endpoint.** `parseAFMEndpoint` accepts `http(s)` with host
  `127.0.0.1`, `[::1]`, or `localhost`, or `unix:///absolute/path`; everything
  else is a `loadProviders` error. This is the code-level enforcement of the
  licence condition that the helper is never networked.
- **Default OFF.** The only switch is an operator adding a `kind: "afm"` entry
  to the live `LATTICE_GATEWAY_PROVIDERS` file. No environment variable, no
  compiled-in default route, no tracked deploy config change in this PR.
- **Concurrency 1.** A `chan struct{}` of capacity 1 in the provider; a second
  call waits for the first or for its own context cancellation.
- **Fail loudly.** A non-200 helper response returns `afm helper: <error>`; a
  helper-down request returns the transport error. Nothing is re-homed.
- **Checks.** `make check` is docs lint + secret scan only and does **not** run
  Go tests; the exact check in §7 therefore runs both `make check` and
  `go test ./...`. Whether to wire `make test` into CI is a repo-wide decision
  for João/CoS (**Q-lat-afm-ci**), not a choice made here.
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `cursor/**` branch, a `main` push, a
  merge, a deploy, a flash, a restart, or any hardware/LAN/VPN action.

## 7. Exact check DSH must run

Portable, hardware-free, offline; run from the task branch. The diff fence is
the task's own file set; adjust only if Cursor asks for a scope change.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be duo/**"; exit 1 ;;
esac

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/lat-afm-1-files.txt
git diff --name-only origin/main...HEAD \
  | grep -Ev '^(README\.md|agents/(PLAN|TASKS)\.md|cmd/lattice-gateway/providers(_test)?\.go|docs/specs/lattice-afm-provider\.md|scripts/afm_bench\.py)$' \
  && { echo "FAIL: path outside the LAT-AFM-1 fence"; exit 1; } || echo "fence-ok"
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lat-afm-1-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check (acceptance) ---"
make check

echo "--- Go unit tests (mocked helper; no hardware) ---"
go test ./...

echo "--- provider default OFF / local-only assertions ---"
grep -q 'case "afm":' cmd/lattice-gateway/providers.go && echo 'afm-case-ok'
grep -q 'TestAFMProviderDisabledByDefault' cmd/lattice-gateway/providers_test.go && echo 'default-off-test-ok'
grep -q 'TestParseAFMEndpointRejectsEverythingRoutable' cmd/lattice-gateway/providers_test.go && echo 'loopback-test-ok'
! grep -Rqs '"kind": *"afm"' deploy/ && echo 'no-tracked-afm-enable-ok'
python3 scripts/afm_bench.py | grep -q 'DRY RUN' && echo 'bench-dry-run-ok'

echo "--- benchmark script is not wired into make check ---"
! grep -q 'afm_bench' Makefile && echo 'bench-not-in-make-check-ok'

echo "lat-afm-1-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `fence-ok`,
`forbidden-state-absent-ok`, `diff-check-ok`, `docs-lint: OK`,
`secret-scan: OK (0 findings)`, `ok …/cmd/lattice-gateway`, `afm-case-ok`,
`default-off-test-ok`, `loopback-test-ok`, `no-tracked-afm-enable-ok`,
`bench-dry-run-ok`, `bench-not-in-make-check-ok`, and `lat-afm-1-exact-ok`.

### 7.1 Fix round — 2026-12-05 (QUOTA-RETRY, same PR #16 / branch `duo/lat-afm-1`)

The Flash-high review of head `7049e64` reported **BLOCKING: 1**:
`TestAFMProviderDialsUnixSocket` built its socket path under `t.TempDir()`,
which on a default macOS host resolves under `/var/folders/…/T/` — the full
path (~109 bytes) exceeds the 104-byte `sun_path` cap, so `net.Listen("unix",
…)` failed with `bind: invalid argument` and this exact check exited 1.

Fix (test-only, no production change): `shortUnixSocketDir` picks the first temp
root whose full socket path stays under 104 bytes (preferring `/tmp`) and
`t.Skip`s only when no candidate is short enough, so a host-layout quirk cannot
red the suite. The review's four MINORs stay recorded, not silently dropped, and
are deferred to a follow-up task rather than widened into this fix round:
dial-time `IsLoopback` for a literal `localhost` name, helper non-200 mapped to
`503` per spec (PR returns `500`), the `T10` "DONE while §7 exits 1" wording, and
the bench's key-presence-only schema check. None of them is a João decision.

Focused verification for this fix (default macOS `TMPDIR`, no `GOTMPDIR`
override):

```bash
go test ./cmd/lattice-gateway/ -run TestAFMProviderDialsUnixSocket -v   # PASS
go test ./...                                                          # exit 0
```

**Hardware step — `gate:hardware`, NOT run by this PR.** Only after João signs
the §7 acceptance list and a human has installed and signed the helper on M6.
It is listed so the later stage has a command, never as something DSH runs:

```bash
# On M6 only, after João's gate and the helper is running on loopback:
lsof -nP -iTCP@127.0.0.1:<helper-port> -sTCP:LISTEN   # local-only listener evidence
ss -xl | grep lattice-afm                             # or the 0600 Unix socket
AFM_BENCH_LIVE=1 python3 scripts/afm_bench.py --live  # 20 short structured calls
# Expect: schema_valid=20/20; record only counts/latency, no output retained,
# no training/distilling, outputs tagged PROPOSED.
```

## 8. Open questions for João

- [ ] **Q-lat-afm-helper** — confirm the helper implementation and signing path
      (custom Swift helper vs another local wrapper) provided it is code-signed
      and never networked `fm serve` (LAT-AFM-0 Open Question 1).
- [ ] **Q-lat-afm-down** — on an AFM-mapped model with the helper down: keep
      fail-loudly (the MLX posture this PR implements) or allow Control to
      re-resolve the *same request* to another **local** provider? No silent
      re-home is implemented; this is a proposal, not a João decision.
- [ ] **Q-lat-afm-provenance** — provenance tag string / telemetry field for
      AFM completions (LAT-AFM-0 Open Question 3). Not implemented in this PR.
- [ ] **Q-lat-afm-alias** — capability alias name(s) for AFM, if any, vs
      literal model ids only (LAT-AFM-0 Open Question 4).
- [ ] **Q-lat-afm-partc** — confirm the L1/L2/L3 kill-switch names match Part C
      of `AFM-LEGAL-AND-LATTICE.md` (LAT-AFM-0 Open Question 5).
- [ ] **Q-lat-afm-merge** — merge this PR after Cursor review. Agents never
      merge.
- [ ] **Q-lat-afm-ci** — `make check` does not run Go tests; only João/CoS can
      decide whether to wire `make test` into CI. This PR leaves the Makefile
      and workflow unchanged.
- [ ] **Q-lat-afm-enable** — enabling AFM (helper deploy, providers file,
      L1/L2/L3) is an operator action on the live hosts, gated by the §7
      checklist; no agent may do it.

## 9. Context read in this clone

| path | result |
|---|---|
| `.cursor/rules/duo.mdc` | **missing** in this clone (same as the LAT-AFM-0 scoping record) |
| `agents/STATE.json` | **missing**; must never be edited or committed |
| `agents/DECISIONS.md` | **missing**; must never be edited or committed |
| `agents/PLAN.md`, `agents/TASKS.md` | present on `main`; this PR rewrites them for LAT-AFM-1 |
| open PRs | #11 (`LA-CFG-1`, open) and #15 (`lat-readiness-1`, docs); neither implements `afm` |
| merged spec | PR #9 / LAT-AFM-0, `docs/specs/lattice-afm-provider.md` |
