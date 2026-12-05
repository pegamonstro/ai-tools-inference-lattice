# TASKS.md — LAT-READY-1 (`lat-ready-1`)

Source plan: `agents/PLAN.md`. Implement the merged LAT-READINESS-1 contract:
model-scoped readiness — **served / resident / ready** — on the gateway and the
control plane, keeping `/health` liveness-only.

**Kind:** code + tests + docs, offline (Go tests use `httptest` gateways only).
**Scope fence:** gateway `ready.go`/`ready_test.go`, residency names in
`wired.go`, semaphore accessors and the `/ready` route in `main.go`; control
`ready.go`/`ready_test.go` and its `/ready` route; the two specs, the research
header, `README.md`, `agents/PLAN.md`, `agents/TASKS.md`.
**Absent (do not create/edit):** `.cursor/rules/duo.mdc`, `agents/STATE.json`,
`agents/DIGEST.md`, `agents/DECISIONS.md`; never commit `RUN.md`.
**Hardware/LAN:** **not needed for acceptance.** The only hardware row is the
optional post-deploy smoke (`gate:hardware`); DSH stops at the gate.
**Delivery:** exactly one PR from `duo/lat-ready-1` (never `cursor/**`); Cursor
reviews, João merges.

Status legend: `DONE` | `READY` | `GATE-JD` | `gate:hardware` | `SKIPPED`.

| ID | Owner | Status | Task | Verify |
|---|---|---|---|---|
| T0 | owner:cursor | READY | Orient/dedupe: read open issues/PRs, LAT-READINESS-1 §5, `/health` liveness policy, and `selectGateway` | `gh pr list --state open`; `gh issue list --state open`; `test -f docs/research/lat-readiness-1.md` |
| T1 | owner:dsh | DONE | Gateway `GET /ready?model=…`: served/resident/ready, JSON 503 with `model_not_hosted`/`no_free_slot`/`queue_full`, no slot acquisition | `go test ./cmd/lattice-gateway/ -run 'Ready' -v` |
| T2 | owner:dsh | DONE | Retain `/api/ps` names and add semaphore `used`/`limit`/`waiting`/`max_queue`/`oldest_wait` read-only accessors | `go test ./cmd/lattice-gateway/ -run 'OllamaPS|PrioritySemaphore|Ready'` |
| T3 | owner:dsh | DONE | Control `GET /ready?model=…` and `?capability=…`: alias resolution, priority-ordered fan-out, unreachable fallback | `go test ./cmd/lattice-control/ -run 'Ready' -v` |
| T4 | owner:dsh | DONE | Register `/ready` in both routers | `go test ./cmd/lattice-gateway/ ./cmd/lattice-control/ -run 'RouterServes|Ready'` |
| T5 | owner:dsh | DONE | Mocked-gateway tests cover all three 503 reasons plus the ready path | `go test ./cmd/lattice-control/ -run 'TestHandleReadyCoversThreeReasonsAndReadyPath' -v` |
| T6 | owner:dsh | DONE | Gateway tests: ready, cold-but-served, no-free-slot, queue-full, side-effect-free | `go test ./cmd/lattice-gateway/ -run 'Ready' -v` |
| T7 | owner:dsh | DONE | Update gateway/control specs, research header, and README readiness note | `grep -n 'ready' docs/specs/lattice-gateway.md docs/specs/lattice-control.md README.md` |
| T8 | owner:dsh | DONE | Update `agents/PLAN.md` and this task view; every row has an owner and verify command | `git diff --name-only origin/main...HEAD` lists only fenced paths |
| T9 | owner:dsh | READY | Run the exact check in `agents/PLAN.md` §6 on the PR head; mirror command + output in the PR body | §6 exits 0; `lat-ready-exact-ok` |
| T10 | owner:cursor | READY | Review the exact head: contract parity, three reasons, `resident` not a gate, scope fence, no forbidden state files | Review reports `BLOCKING: 0` |
| T11 | gate:jd | GATE-JD | **Q-lat-ready-merge** — merge after Cursor review | João/CoS merges; no agent merge |
| T12 | gate:jd | GATE-JD | **Q-lat-ready-thresholds** — rule the interactive/batch readiness threshold and warm gating | João ruling recorded by João/CoS; no agent edit |
| T13 | gate:jd | GATE-JD | **Q-lat-ready-routing** — decide whether routing/queueing may consume readiness | João ruling recorded by João/CoS; no agent edit |
| T14 | gate:jd | GATE-JD | **Q-lat-ready-local-coder** — serve `qwen2.5-coder:3b` or hide the alias from discovery | João ruling recorded by João/CoS; no agent edit |
| T15 | gate:hardware | gate:hardware | **Q-lat-ready-live** — optional post-deploy smoke: `/health` stays 200 while `/ready` explains a refusal | on host: `/health` = 200; `/ready?capability=local-coder` = 503 with a reason |
| T16 | owner:dsh | READY | Follow-up after merge: confirm `main` is green and this PR is `MERGED` | `make check` exits 0; `gh pr view --json state` = `MERGED` |

## Portable check (copy/paste)

```bash
make check
export GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}"
go vet ./...
go test ./...
go test ./cmd/lattice-gateway/ -run 'Ready' -v
go test ./cmd/lattice-control/ -run 'TestHandleReadyCoversThreeReasonsAndReadyPath' -v
git diff --name-only origin/main...HEAD
```

Expected: `docs-lint: OK`, `secret-scan: OK (0 findings)`, all Go packages
green, the gateway readiness tests passing, the Control table passing
`ready`/`model_not_hosted`/`no_free_slot`/`queue_full`, and a diff limited to
the fenced paths. The `gate:hardware` smoke lives in `agents/PLAN.md` §6 and is
not run here.
