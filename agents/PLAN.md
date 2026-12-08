# PLAN.md — ai-tools-inference-lattice

> **Owner: Cursor cloud agent.** DSH never edits this file on `main`; changes
> arrive by PR. This revision is the **DSH plan fallback** (Cursor is over its
> monthly pace and remains the reviewer), so DSH authors the plan text and
> Cursor reviews it through the task PR. Last updated: 2026-12-05.

**Task id:** `lat-ready-1`
**Goal:** `feat(gateway,control): model-scoped readiness: served / resident / ready`
**Base:** `origin/main` @ `19f780f` (PR #15 / LAT-READINESS-1 merged).
**Delivery:** exactly one PR from `duo/lat-ready-1` (never `cursor/**`).
Cursor reviews; João/CoS merges.

## 1. Objective

Implement the readiness contract designed by LAT-READINESS-1
(`docs/research/lat-readiness-1.md` §5.1, merged in PR #15) without weakening
liveness:

- **Gateway** gains `GET /ready?model=<concrete>`: `200` only when the model is
  **served and ready**; `503` with JSON `reason` otherwise. `resident`/`warm` and
  live slot/queue state are reported as hints. `/health` stays liveness-only.
- **Control** gains `GET /ready?model=<alias-or-model>` and
  `GET /ready?capability=<alias>`: it resolves the alias to the concrete local
  model, fans out to the healthy gateways that announce it, and returns `200`
  when one is ready or `503` with the first gateway refusal.
- The **three model-scoped 503 reasons** are `model_not_hosted`, `no_free_slot`,
  and `queue_full`; `provider_unreachable` is the fan-out fallback. `resident`
  is never a gate, so a cold-but-served model is ready.
- **Unit tests with mocked gateways** cover each of the three reasons and the
  ready path at Control, plus the gateway endpoint and its
  `resident`-is-not-a-gate rule.
- `docs/specs/lattice-gateway.md`, `docs/specs/lattice-control.md`, the
  research note header, `README.md`, `agents/PLAN.md`, and `agents/TASKS.md`
  are updated to match.

Done means: `make check` and `go test ./...` are green on the PR head; the
readiness tests pass; the diff stays inside the scope fence; and the PR records
the thresholds/routing questions as João's gates rather than deciding them.

## 2. Scope

- **In:** `cmd/lattice-gateway/ready.go`,
  `cmd/lattice-gateway/ready_test.go`, the residency-name capture in
  `cmd/lattice-gateway/wired.go`, the two semaphore accessors and the `/ready`
  route in `cmd/lattice-gateway/main.go`,
  `cmd/lattice-control/ready.go`, `cmd/lattice-control/ready_test.go`, the
  `/ready` route in `cmd/lattice-control/main.go`, the two specs, the research
  header, `README.md`, and this `agents/PLAN.md` + `agents/TASKS.md` pair.
- **Out (non-goals):** no change to `/health`, `gatewayHealthy`,
  `selectGateway`, `handleRoute`, admission thresholds, frontend code, deploy
  files, plists, env defaults, or the capability map; no merge, deploy, flash,
  service restart, or hardware/LAN action; no `main` push.
- **Preserved record:** `/health` stays liveness-only
  (`TestHandleHealthIsLivenessOnly`), the 32768 live-context cap from
  `docs/measurements.md` is unchanged, and readiness never feeds the 10 s health
  poll.

## 3. Milestones

| # | Milestone | Exit criteria | Owner | State |
|---|---|---|---|---|
| M1 | Gateway contract | `handleReady` serves `/ready?model=…`; 200 ready, 503 JSON with `model_not_hosted` / `no_free_slot` / `queue_full`; probe acquires no slot | dsh | ready |
| M2 | Residency hint | `/api/ps` poll retains model names; `resident`/`warm` reported per model; stale age reported; cold model still ready | dsh | ready |
| M3 | Control contract | `/ready?model=…` and `?capability=…` resolve aliases, fan out to healthy hosting gateways by priority, and return the gateway's state | dsh | ready |
| M4 | Mocked-gateway tests | Gateway and Control tests cover the three 503 reasons plus the ready path, with `httptest` only | dsh | ready |
| M5 | Docs | Gateway §3.6 and Control §3.4; research header; README note | dsh | ready |
| M6 | Plan/task view | This file and `agents/TASKS.md` list every task with an owner and verify command | dsh | ready |
| M7 | Portable check | `make check` exits 0 (`docs-lint: OK`, `secret-scan: OK (0 findings)`) | dsh | ready |
| M8 | Go check | `go vet ./...` and `go test ./...` exit 0 on the PR head | dsh | ready |
| M9 | Review | Cursor reviews the exact head and reports `BLOCKING: 0` | cursor | ready |
| M10 | Merge | João/CoS merges after M9; no agent merge | gate:jd | gate |

## 4. Task breakdown

Each row carries one owner (`owner:cursor`, `owner:dsh`, or a João-only gate)
and the command that verifies it. GitHub issues/PRs are canonical; this table
and `agents/TASKS.md` are the task view for `lat-ready-1`.

| Issue | Task | Owner | Depends on | Verify with |
|---|---|---|---|---|
| — | Orient: read open PRs/issues, the merged readiness research, the gateway `/health` policy, and the Control routing rule | cursor | — | `gh pr list --state open`; `gh issue list --state open`; `test -f docs/research/lat-readiness-1.md` |
| — | Add the gateway `/ready` handler: model-scoped `served`/`resident`/`ready`, JSON `503` reasons, no admission side effects | dsh | orient | `go test ./cmd/lattice-gateway/ -run 'Ready' -v` |
| — | Retain `/api/ps` model names and expose the semaphore's used/limit/waiting/oldest-wait without acquiring a slot | dsh | above | `go test ./cmd/lattice-gateway/ -run 'Ready|PrioritySemaphore|OllamaPS'` |
| — | Add the Control `/ready` handler: alias resolution, priority-ordered fan-out, `model_not_hosted`/`provider_unreachable` fallbacks | dsh | gateway handler | `go test ./cmd/lattice-control/ -run 'Ready' -v` |
| — | Register `/ready` on both routers so an unregistered route cannot 404 | dsh | handlers | `go test ./cmd/lattice-gateway/ ./cmd/lattice-control/ -run 'RouterServes|Ready'` |
| — | Add mocked-gateway tests covering `model_not_hosted`, `no_free_slot`, `queue_full`, and the ready path | dsh | handlers | `go test ./cmd/lattice-control/ -run 'TestHandleReadyCoversThreeReasonsAndReadyPath' -v` |
| — | Add gateway tests for ready, cold-but-served, no-free-slot, queue-full, side-effect-free, and route registration | dsh | handler | `go test ./cmd/lattice-gateway/ -run 'Ready' -v` |
| — | Update gateway and control specs, the research header, and the README readiness note | dsh | contract | `grep -n 'ready' docs/specs/lattice-gateway.md docs/specs/lattice-control.md README.md` |
| — | Update `agents/PLAN.md` and `agents/TASKS.md` for this goal (owner + verify on every row) | dsh | contract | `git diff --name-only origin/main...HEAD` lists only the fenced paths |
| — | Run the exact check in §6 on the task-PR head and paste command + output in the PR body | dsh | above | §6 exits 0; `lat-ready-exact-ok` |
| — | Cursor review of the exact head: contract parity, three reasons, `resident` not a gate, scope fence, no forbidden state files | cursor | above | review reports `BLOCKING: 0` |
| — | Merge this PR after Cursor review (**Q-lat-ready-merge**) | gate:jd | review | João/CoS only; no agent merge |
| — | Rule the readiness thresholds and whether readiness may influence routing/queueing (**Q-lat-ready-thresholds**, **Q-lat-ready-routing**) | gate:jd | — | João ruling recorded by João/CoS; no agent edit |
| — | Decide whether `local-coder` is served (pull/pin `qwen2.5-coder:3b`) or hidden from discovery (**Q-lat-ready-local-coder**) | gate:jd | — | João ruling recorded by João/CoS; no agent edit |
| — | Optional live smoke after deploy: verify `/health` stays 200 while `/ready` explains a refusal (**Q-lat-ready-live**, `gate:hardware`) | gate:hardware | merge + deploy | on the host: `curl -s -o /dev/null -w '%{http_code}' :8081/health` = 200 and `curl -s :8082/ready?capability=local-coder` names a reason |

## 5. Interfaces and constraints

- **Gateway response:** always JSON; `200` iff `served && ready`; `503` carries
  `reason` from `{model_not_hosted, no_free_slot, queue_full}` and the fields in
  `docs/specs/lattice-gateway.md` §3.6. `?capability=` is Control's; the gateway
  answers for a concrete model.
- **Control response:** the gateway payload plus `scope.capability`,
  `scope.model`, and `gateway`; reasons add `provider_unreachable`. A cloud-tagged
  model is refused with `400` because readiness is local-only.
- **No gate coupling:** `/health`, `gatewayHealthy`, and `selectGateway` are
  untouched. Readiness reports current state; it does not reroute.
- **Thresholds:** `ready = served && free_slots > 0 && queue_depth < max_queue`
  is a conservative implementation default pending João's ruling
  (`Q-lat-ready-thresholds`). `warm=false` is not a refusal.
- **Build/test (portable, no hardware):** `make check` = docs lint + secret scan.
  Go tests are separate (`make test` remains unwired in CI; see the existing
  LAT-AFM-1 open question).
- **Forbidden in this PR:** `RUN.md`, `agents/STATE.json`, `agents/DIGEST.md`,
  `agents/DECISIONS.md`, `STATE.json`, a `cursor/**` branch, a `main` push, a
  merge, a deploy, a flash, or any hardware/LAN action.

## 6. Exact check DSH must run

Portable and hardware-free; run from the task branch.

```bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

echo "head=$(git rev-parse --short HEAD) branch=$(git rev-parse --abbrev-ref HEAD)"
case "$(git rev-parse --abbrev-ref HEAD)" in
  duo/*) echo "branch-prefix-ok" ;;
  *) echo "FAIL: branch must be duo/**"; exit 1 ;;
esac

echo "--- task-PR diff fence ---"
git diff --name-only origin/main...HEAD | sort | tee /tmp/lat-ready-files.txt
! grep -Eq '^(RUN\.md|STATE\.json|agents/(STATE\.json|DIGEST\.md|DECISIONS\.md))$' /tmp/lat-ready-files.txt \
  && echo "forbidden-state-absent-ok"
git diff --check && echo "diff-check-ok"

echo "--- portable check ---"
make check

echo "--- Go checks ---"
export GOCACHE="${GOCACHE:-/tmp/lattice-go-cache}"
go vet ./...
go test ./...

echo "--- focused readiness checks ---"
go test ./cmd/lattice-gateway/ -run 'Ready' -v
go test ./cmd/lattice-control/ -run 'TestHandleReadyCoversThreeReasonsAndReadyPath' -v
echo "lat-ready-exact-ok"
```

**Expected:** exit 0 with `branch-prefix-ok`, `forbidden-state-absent-ok`,
`diff-check-ok`, `docs-lint: OK`, `secret-scan: OK (0 findings)`, all Go
packages `ok`/`[no test files]`, the gateway `Ready` tests passing, the Control
table showing `ready`, `model_not_hosted`, `no_free_slot`, `queue_full` as
subtests, and `lat-ready-exact-ok`.

**Hardware step — `gate:hardware`, NOT run by this PR.** No hardware is needed
to satisfy the acceptance criteria; this smoke is only for a post-deploy
operator check and is not part of `make check`:

```bash
# On a deployed host only, after João's gate:
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8081/health   # expect 200
curl -s http://127.0.0.1:8082/ready?capability=local-brain              # served/resident/ready
curl -s http://127.0.0.1:8082/ready?capability=local-coder              # 503 with a reason
```

## 7. Open questions for João

- [ ] **Q-lat-ready-merge** — merge this PR after Cursor review. Agents never
      merge.
- [ ] **Q-lat-ready-thresholds** — what makes `ready=false` for an interactive
      caller vs a batch caller: `free_slots == 0`, a queue-depth cap, an
      oldest-wait cap, or a comparison against the caller's own budget? This PR
      implements a conservative default (`free > 0` and `queue < max_queue`) and
      does not claim it is João's operating point.
- [ ] **Q-lat-ready-routing** — should Control's routing or the frontend consume
      `/ready` (fail fast, or prefer a ready gateway), or stay report-only? This
      PR leaves `selectGateway` and `handleRoute` unchanged.
- [ ] **Q-lat-ready-warm-gate** — confirm `warm=false` must never be a refusal
      (a cold model is servable). The implementation treats residency as a hint.
- [ ] **Q-lat-ready-local-coder** — serve `local-coder` (pull/pin
      `qwen2.5-coder:3b`) or hide the alias from discovery until it is served?
      `/ready` now names `model_not_hosted`; it does not change the alias map.
- [ ] **Q-lat-ready-discovery** — should `/v1/models` mark unserved aliases with
      `served`/`ready`, or keep the static policy listing? Unchanged here.
- [ ] **Q-lat-ready-metrics** — add per-model residency and `oldest_wait_s` to
      `/metrics` as well as `/ready`? Unchanged here.
- [ ] **Q-lat-ready-live** — optional post-deploy live smoke (`gate:hardware`);
      not required for this PR and not run by DSH.
