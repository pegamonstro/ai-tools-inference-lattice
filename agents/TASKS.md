# TASKS.md — LAT-AFM-1 (`lat-afm-1`)

Source plan: `agents/PLAN.md`. Implement the merged LAT-AFM-0 spec (lattice PR
#9) as Gateway provider `kind: "afm"`, **default OFF behind config**, reachable
only through the code-signed `127.0.0.1`/Unix-socket helper; add mocked-helper
unit tests, a dry-run short-structured benchmark script, and the README provider
table row.

**Kind:** code + tests + docs, offline (no AFM/Lattice call, no hardware).
**Scope fence:** `README.md`, `agents/PLAN.md`, `agents/TASKS.md`,
`cmd/lattice-gateway/providers.go`, `cmd/lattice-gateway/providers_test.go`,
`docs/specs/lattice-afm-provider.md`, `scripts/afm_bench.py`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`, `STATE.json`.
**Hardware/LAN:** **not used by this task.** AFM enablement is `gate:hardware`
and `gate:jd`; DSH stops at the gate.
**Delivery:** exactly one PR from `duo/lat-afm-1` (never `cursor/**`); Cursor
reviews, João merges.
**Fix round 2026-12-05 (`lat-afm-1-quota-retry`):** the Flash-high review of
head `7049e64` found **BLOCKING: 1** (macOS `sun_path` length in
`TestAFMProviderDialsUnixSocket`). T19 lands the fix on the **same PR #16 /
same branch `duo/lat-afm-1`** — no twin PR, no rebase, no force-push. The four
MINORs are deferred to a follow-up task (recorded in `agents/PLAN.md` §7.1).

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | READY | Orient: read merged #9 spec, current registry, open PRs (#11, #15); confirm no open PR already implements `afm`; record missing `.cursor/rules/duo.mdc`, `agents/STATE.json`, `agents/DECISIONS.md` | `gh pr list --state open`; `grep -n 'case "afm"' cmd/lattice-gateway/providers.go` (empty before T1); `test ! -e agents/STATE.json` |
| T1 | owner:dsh | DONE | Add `AFMProvider` (unary + SSE, chat-only) to `cmd/lattice-gateway/providers.go` | `go build ./...`; `grep -n 'type AFMProvider struct' cmd/lattice-gateway/providers.go` |
| T2 | owner:dsh | DONE | Add `parseAFMEndpoint`: accept loopback (`127.0.0.1`, `[::1]`, `localhost`) or absolute `unix://` only; reject `0.0.0.0`/LAN/tailnet at load | `go test ./cmd/lattice-gateway/ -run 'TestParseAFMEndpoint|TestLoadProvidersRejectsNetworkAFM'` |
| T3 | owner:dsh | DONE | Add `case "afm":` to `loadProviders`; unset config stays Ollama-only and a providers file without `afm` stays AFM-free | `go test ./cmd/lattice-gateway/ -run 'TestAFMProviderDisabledByDefault|TestAFMProviderAbsentWhenConfigOmitsIt'` |
| T4 | owner:dsh | DONE | Enforce concurrency 1 inside the provider (licence rule), independent of `LATTICE_GATEWAY_MAX_SLOTS` | `go test ./cmd/lattice-gateway/ -run TestAFMProviderSerialisesCompletions -v` |
| T5 | owner:dsh | DONE | Mocked-helper tests: success, `{"error":…}` envelope, SSE stream, chat-only `/health` announcement | `go test ./cmd/lattice-gateway/ -run 'TestAFMProvider|TestLoadProvidersRegistersLoopbackAFM' -v` |
| T6 | owner:dsh | DONE | Add `scripts/afm_bench.py`: 20 short structured calls, JSON-schema validity + p50/p95, **dry run by default**, loopback-only, not wired into `make check` | `python3 scripts/afm_bench.py` prints `DRY RUN`; `python3 scripts/afm_bench.py --live` without `AFM_BENCH_LIVE=1` still does not call; `! grep -q afm_bench Makefile` |
| T7 | owner:dsh | DONE | Update the README provider table with the `afm` row and the **default off** statement | `grep -n 'afm' README.md`; row says **off** |
| T8 | owner:dsh | DONE | Update the AFM spec status/§2 table/decision log for implemented-behind-config (no enablement) | `grep -n 'LAT-AFM-1' docs/specs/lattice-afm-provider.md` |
| T9 | owner:dsh | DONE | Update `agents/PLAN.md` and `agents/TASKS.md` for this goal and open the task PR | `git diff --name-only origin/main...HEAD` lists only the fence paths |
| T10 | owner:dsh | DONE | Run the **Exact check §7** on the task PR head (default macOS `TMPDIR`, no `GOTMPDIR` override) and mirror command + output in the PR body | §7 exits 0; `lat-afm-1-exact-ok` |
| T11 | owner:cursor | READY | Review the exact head: spec parity, default OFF, loopback-only enforcement, concurrency 1, no live AFM call, no forbidden state files | Review reports `BLOCKING: 0` |
| T19 | owner:dsh | DONE | **Fix round (same PR #16):** the review's one BLOCKING item — `TestAFMProviderDialsUnixSocket` bound its socket under `t.TempDir()`, whose default macOS path is ~109 bytes and exceeds the 104-byte `sun_path`, so `bind: invalid argument`. Use `shortUnixSocketDir` (prefers `/tmp`, skips when no path <104 bytes); no production code changed; MINORs deferred to a follow-up | `go test ./cmd/lattice-gateway/ -run TestAFMProviderDialsUnixSocket -v` → PASS with default macOS `TMPDIR`; `go test ./...` → exit 0 |
| T12 | gate:jd | GATE-JD | **Q-lat-afm-merge** — merge this PR after T11 | João/CoS merges; no agent merge |
| T13 | gate:jd | GATE-JD | **Q-lat-afm-helper** — confirm helper implementation/signing (never networked `fm serve`) | João ruling recorded by João/CoS; no agent edit |
| T14 | gate:jd | GATE-JD | **Q-lat-afm-provenance** — provenance tag string / telemetry field | João ruling recorded by João/CoS; no agent edit |
| T15 | gate:jd | GATE-JD | **Q-lat-afm-alias** — capability alias(es) vs literal model ids | João ruling recorded by João/CoS; no agent edit |
| T16 | gate:jd | GATE-JD | **Q-lat-afm-partc** — confirm L1/L2/L3 names match Part C | João ruling recorded by João/CoS; no agent edit |
| T17 | gate:jd | GATE-JD | **Q-lat-afm-ci** — whether to wire `make test` into CI; this PR leaves Makefile/workflow unchanged | João/CoS decision; no agent edit |
| T18 | gate:hardware | gate:hardware | **Q-lat-afm-enable** — after merge + §7 acceptance: install/sign helper on M6, run `AFM_BENCH_LIVE=1 scripts/afm_bench.py --live`, then flip L1/L2/L3 | on M6 only: loopback listener evidence; `schema_valid=20/20`; no agent action |

## Portable check (copy/paste)

```bash
set -euo pipefail
make check
go test ./...
git diff --name-only origin/main...HEAD
python3 scripts/afm_bench.py        # must print DRY RUN
! grep -q afm_bench Makefile
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, `ok
…/cmd/lattice-gateway` from `go test ./...`, exactly the §7 fence paths, and the
benchmark printing `DRY RUN`. The `gate:hardware` M6 block lives in
`agents/PLAN.md` §7 and is not run here. `make check` does **not** run Go tests;
T10 must run both commands.
