# LAT-READINESS-1 — the local-brain ~30 s tail, and a signal that means "served and ready"

**Kind:** docs/research — read-only diagnosis plus a readiness-signal design. No code change.
**Implementation:** `LAT-READY-1` implements the model-scoped `served`/`resident`/`ready`
signal in `cmd/lattice-gateway/ready.go` and `cmd/lattice-control/ready.go`; see
[`docs/specs/lattice-gateway.md`](../specs/lattice-gateway.md) §3.6 and
[`docs/specs/lattice-control.md`](../specs/lattice-control.md) §3.4. Placement is
fixed by that task (a gateway `/ready` behind a Control `/ready`); thresholds and
whether readiness affects routing remain João's open questions.
**Task:** `LAT-READINESS-1`.
**Branch:** `duo/lat-readiness-1` (never `main`).
**Cortex evidence:** [`pegamonstro/ai-seed-cortex` PR **#325**](https://github.com/pegamonstro/ai-seed-cortex/pull/325)
(merged 2026-12-04), note `docs/research/seed-trigger-lane-measure-1.md` at head
`fe39ec6c2aad97b82db2f3d71aa0eaf73b168259` (line references below are pinned to that head).
**Inspected:** this tree at `origin/main` @ `70627e7`; the #325 note and the cortex source at that head;
the run host's read-only gateway provider config; the only gateway telemetry artifact in the working tree.
**Not touched:** no hardware/LAN, no live `/health`, `/ready`, `/metrics`, Ollama, or production logs.
See §7 for the limits that follow from that.

---

## 0. Verdict

1. **The ~30 s number is the cortex client's own bound, not the gateway's.** Cortex's
   `LatticeConfig.timeout_s` defaults to **30.0 s** (`src/cortex/inference_config.py:213`), the `run` CLI
   constructs the config without overriding it (`src/cortex/seed_trigger.py:812-815`), and `run_cycle`
   clamps it with `min(selected_lattice.timeout_s, budget.wall_clock_s)` (`src/cortex/seed_trigger.py:602`).
   The probe set `CORTEX_SEED_WALL_CLOCK_S=120`, so the effective bound is **30 s**. The gateway's Ollama
   bound is **20 minutes** (`cmd/lattice-gateway/main.go:1223-1229`), so a 30 s gateway timeout is
   excluded by construction.
2. **The observed tail is that client bound truncating a stall inside the lattice.** Of the four
   `local-brain` series in #325 it is **19/80 = 23.75 %** (5/20, 5/20, 5/20, 4/20 — the task's "5/20 per
   series" is exact for three of the four). Every timeout is **≥ 30.076 s**; 14 of the 19 land in
   **30.07–30.79 s**, the signature of a socket timeout firing at its configured value. The cortex
   exception path labels that timeout `model_unavailable`, which is why #325 records the rows as
   `model_down` rather than "client gave up" (`src/cortex/inference_config.py:182-190`).
3. **The underlying stall is shared and time-clustered, so it is not request shape.** 17 of the 19
   timeouts fall inside one contiguous ~22-minute window (10:57:24–11:17:38 UTC) and hit **all four**
   interleaved lanes; two more fall at 10:27–10:30. The probe was strictly sequential, so the probe's own
   calls cannot fill the gateway queue. Smaller output caps (16, 8 tokens) and a shorter prompt (74→59
   chars) did not remove the tail (#325 §4, Finding 2/3).
4. **The leading mechanism is the shared inference semaphore, not a gateway/host timeout.** Chat and
   image renders acquire the **same** global `inferenceSlots` (`cmd/lattice-gateway/main.go:1604` and
   `:1799`, released with `defer` at `:1615`/`:1814`), and a render holds it for the whole cold-Popen
   child. The limit is **dynamic, 1–3** (`:1435-1446`, recomputed by `/health` at `:2128-2129`), not the
   fixed single slot a stale spec claims. A long render (or several) can therefore make chat wait past
   the client's 30 s budget. Residency/eviction and other chat clients are the competing explanations;
   #325 cannot separate them because it has no queue, slot, or residency sample (§2.6).
5. **`local-coder`'s 503 is a different failure: it is unserved, not slow.** The control plane has no
   healthy gateway announcing `qwen2.5-coder:3b`, so `selectGateway` returns
   `no adequate gateway…` (`cmd/lattice-control/main.go:154`) and the frontend propagates a **503**
   (`cmd/lattice-frontend/main.go:362`). `/health` can still be 200 because the sampled `/health` is the
   **frontend's static `OK`** (`cmd/lattice-frontend/main.go:168-170`), and the gateway's own `/health`
   is deliberately liveness-only (`cmd/lattice-gateway/main.go:2104-2110`). `/v1/models` lists
   `local-coder` because the alias list is static policy, not an availability check
   (`cmd/lattice-control/main.go:835-847`; `cmd/lattice-frontend/main.go:104-145`).
6. **The readiness signal must be a second, model-scoped signal.** `/health` must stay liveness-only (a
   test and the control plane's poll semantics depend on it). The design in §5 separates **served**
   (actually resolvable), **resident** (warm, from `/api/ps`), and **ready** (admission would accept now,
   with live slot/queue state), and lets `local-coder` answer `model_not_hosted` while `/health` stays
   200. Placement and thresholds are João's, not this note's (§6).

---

## 1. The data this note uses

### 1.1 Cortex #325

PR #325 is a copy-smoke measurement, not a code change. It ran **20 rounds × 5 lanes** against the pinned
lattice URL (`http://100.80.26.89:8080/v1`) between `2026-12-04T10:09:50Z` and `11:50:58Z`, start-to-start
≥ 60 s, one handler subprocess per cell, `/health` sampled before and after each call. The per-call tables
are #325 `docs/research/seed-trigger-lane-measure-1.md:247-383`; the summary is `:249-255`; the findings are
`:385-473`; the `/health` result is `:435-452`; the "does not establish why" list is `:498-508`.

The relevant rows:

| Series | Lane / shape | n | ok | 30 s client timeouts | HTTP 503 | p50 | p95 | max | > 5 s |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| L0 | `local-brain` / 32 tok / 74 ch | 20 | 14 | **5** | 0 | 3.230 | 30.128 | 34.292 | 6/20 |
| L6a | `local-brain` / 16 tok / 74 ch | 20 | 13 | **5** | 1 | 2.636 | 33.817 | 34.226 | 7/20 |
| L6b | `local-brain` / 8 tok / 74 ch | 20 | 14 | **5** | 0 | 1.059 | 30.218 | 34.150 | 6/20 |
| L6c | `local-brain` / 32 tok / 59 ch | 20 | 15 | **4** | 0 | 3.152 | 30.484 | 30.787 | 5/20 |
| L1 | `local-coder` / 32 tok / 74 ch | 20 | 0 | 0 | **20** | 0.163 | 1.177 | 1.464 | 0/20 |

(`duration_s` is the handler's own `clock() - started`, the AR-2 quantity, written by `append_health`
into the temp root's `health/health.ndjson`; #325 §3.3 and `src/cortex/seed_trigger.py:181-207`.)

### 1.2 Gateway configuration and logs available in this checkout

- **Config (read-only):** the run host's `~/.config/lattice/gateway-providers.json` declares one Ollama
  provider plus `mflux`, `mflux-zimage`, `mflux-qwen`, `sdxl`, and `speech`; it pins `gemma4:12b`
  (context 262144), `gemma4:26b`, `gemma4:31b`, `granite4:3b`, and image/speech models. It does **not**
  pin `qwen2.5-coder:3b`. The repo template is `deploy/com.lattice.gateway.plist.in`.
- **Gateway logs:** the only gateway telemetry file present is the gitignored
  `cmd/lattice-gateway/telemetry-gateway.jsonl` (11 rows, mtime 2026-12-05 04:18). Every row is an image
  model (`flux-dev`, `sdxl-ckpt`); it contains one `provider_queue_full` and one
  `client_cancelled_while_queued`, no chat/`local-brain` rows, and no timestamps. It is **not** the #325
  window and cannot attribute that window. Production telemetry lives at
  `/var/log/lattice/telemetry-gateway.jsonl` (`deploy/lattice-control.env.example:26`); `/var/log/lattice`
  does not exist on this host and pulling it is a hardware/LAN act (§7).

### 1.3 Time clustering (from the #325 per-call tables)

| UTC window | What happened |
|---|---|
| 10:09:50–10:23:57 | rounds 1–3: all `local-brain` calls 0.5–3.9 s; L1 503s |
| 10:24:58–10:35:11 | degraded: L6c 14.877 s (AR-2), L6a 34.226 s (timeout), L0 20.324 s (AR-2), L0 34.292 s (timeout), L6a 12.726 s (AR-2) |
| 10:36:11–10:56:21 | rounds 6–9: all `local-brain` calls 0.5–4.0 s |
| **10:57:24–11:17:38** | **17 of the 19 timeouts**, across L0, L6a, L6b and L6c; a few AR-2 trips; then recovery at 11:18:39 |
| 11:18:39–11:50:54 | rounds 14–20: all 0.5–4.4 s except L6a 6.457 s (a transient server **503**, not a timeout) |

The 22-minute window is the strongest fact in the data: four independently-tagged lanes, interleaved,
suffer the same bound in the same minutes and recover together. That is a shared host/lattice condition,
not a property of 32 vs 16 vs 8 output tokens or of a 74- vs 59-character prompt.

---

## 2. Diagnosis (a): where the ~30 s comes from

### 2.1 The bound is in the cortex client

The chain is:

```text
cortex trigger (Pi)  ->  frontend :8080  ->  control :8082  ->  gateway :8081 (Mac)  ->  Ollama
```

Cortex's lattice client is `OpenAILatticeClient`, built from `LatticeConfig`. In this version:

- `LatticeConfig.timeout_s` defaults to **30.0** (`src/cortex/inference_config.py:213`).
- The CLI builds `LatticeConfig(base_url=..., model_tag=...)` with no timeout argument
  (`src/cortex/seed_trigger.py:812-815`), so the default survives.
- `run_cycle` then builds the effective config with
  `timeout_s=min(selected_lattice.timeout_s, budget.wall_clock_s)` (`src/cortex/seed_trigger.py:602`).
  The probe set `CORTEX_SEED_WALL_CLOCK_S=120`, so `min(30, 120) = 30`.
- The request is `urlopen(request, timeout=self.config.timeout_s)`
  (`src/cortex/inference_config.py:182`); on `HTTPError`, `URLError`, `OSError`, `TimeoutError`, or
  `ValueError` it raises `M6LocalUnavailable` with the message
  `model '<tag>' unavailable at '<url>': <exception>` (`:185-190`). That is the #325
  `stop_reason=model_unavailable:lattice model 'local-brain' unavailable …` string. A timeout is
  therefore recorded as "model down".

This is confirmed numerically. Every one of the 19 timeouts is **≥ 30.076 s**; 14 fall in
**30.07–30.79 s**; the five above that (31.115, 33.817, 34.150, 34.226, 34.292) are the same socket bound
plus connect/read and handler overhead. No call completes between 20.325 s and 30.076 s: the four calls
in the 5–30 s band are late *completions* (5.349, 12.726, 14.877, 20.324 s) and all four trip AR-2; the
rest hit the bound.

### 2.2 The gateway's bound is 20 minutes, so it is not the source

- `ollamaTimeout()` reads `LATTICE_GATEWAY_OLLAMA_TIMEOUT` and defaults to **20 min**
  (`cmd/lattice-gateway/main.go:1223-1229`).
- Unary chat sets both `client.Timeout` and the transport's `ResponseHeaderTimeout` to that bound
  (`:855`, `:770`).
- Streaming sets only the header bound, deliberately, with no total timeout (`:981-984`).
- Admission refuses with **429** `memory_pressure` / `queue_full` (`:1542`, `:1572`, `:1607`), not 503,
  and the frontend's reverse proxy has no total timeout (`cmd/lattice-frontend/main.go:388-407`).
- The frontend's 5 s clients are the control-plane `/route` and `/capabilities` calls (`:105`, `:206`,
  `:337`); the inference proxy has no total timeout, so none of them is the 30 s source. A `/route`
  timeout surfaces as `Control plane unavailable or timed out`, not a 30 s `model_unavailable`.

So a 30 s bound exists on the path, but it belongs to cortex. The gateway would let the same request run
for 20 minutes (unary) or until first byte (streaming), and release the slot on client cancellation
(`:850-855`; `:1494-1502`).

### 2.3 The stall is shared: the semaphore is the leading mechanism

`inferenceSlots` is one global `prioritySemaphore` (`cmd/lattice-gateway/main.go:1441`). Its limit is
**dynamic**: `/health` runs `computeSlots(sizes, budgeter.availableBytes(), maxSlots)` and applies it with
`inferenceSlots.setLimit(slots)` (`:2128-2129`); `maxSlots` defaults to 3 and is overridable
(`:1446`, `:2166`). `computeSlots` is a smallest-first greedy fit, floored at 1
(`:708-735`). The stale spec/comment saying "the single local-inference slot (always 1)"
(`docs/specs/lattice-gateway.md:92-101`, `cmd/lattice-gateway/main.go:1245`) is not the steady state.

The important fact for this diagnosis is that **chat and image renders share that one global semaphore**:

- chat (unary) acquires it at `:1604` and releases at `:1615`;
- chat (stream) acquires at `:1569` and releases at `:1580`;
- image generation acquires it at `:1799` and releases it with `defer` at `:1814` — i.e. the global slot is
  held for the **entire** cold-Popen render, in addition to the per-provider `renderSlots` acquired at
  `:1860`;
- the image path then books unified memory against the wired ledger (`:1864`), whose own comment records
  `OLLAMA_KEEP_ALIVE=1m` and the image-CLI memory pressure (`cmd/lattice-gateway/wired.go:1-8`).

A render that outlives the client's 30 s budget therefore has two ways to produce the #325 tail:

1. **Queueing behind a render.** If a render holds the last available global slot, a chat request waits in
   `acquireSlot`. The cortex client cancels at 30 s; the gateway records
   `client_cancelled_while_queued` (`:1494-1502`), releases nothing to the client, and the probe records
   `model_down` at ~30 s. On a host whose live `computeSlots` is 1, a single render does this to every
   chat request; with 2–3 slots, several renders or a large render can.
2. **Residency/eviction contention.** Even when a slot is free, a 1-minute Ollama keep-alive plus an
   image render pinning unified memory can force an 8 GB `gemma4:12b` reload; a 64-token request is measured at
   **7.05 s** wall / 1.87 s decode (`docs/benchmarks-m6.md:416`), and a reload under memory pressure or a
   cold page cache has no measured bound here and can exceed 30 s. The wired ledger exists because these
   two workloads share one GPU/unified-memory host.

A third possibility is another chat client occupying the slots; the probe was sequential and cannot see
remote clients (#325 §1, "remote clients were not observable"; no queue endpoint existed).

### 2.4 What the #325 evidence rules out

| Candidate | Why it is not the observed 30 s tail |
|---|---|
| Output length | 16-token and 8-token variants still show 5/20 timeouts and p95 ≈ 30–34 s; `gemma4:12b` is measured at **32.8 tok/s** (`docs/benchmarks-m6.md:239`), so 8–32 tokens are ≈0.25–1 s of decode. |
| Prompt length | 74→59 chars (−20.3 %) changed p95 from 30.128 to 30.484 s; within the lane's own spread (#325 Finding 3). |
| Gateway Ollama timeout | default 20 min, not 30 s (`cmd/lattice-gateway/main.go:1223-1229`). |
| Gateway admission | returns 429, not a 30 s client timeout (`:1542`, `:1572`, `:1607`). |
| Frontend/control proxy | the inference reverse proxy has no total timeout; the 5 s clients are the control `/route` and `/capabilities` lookups. |
| `/health` | all 200 samples, including during the 22-minute stall; it is not a readiness probe (§2.5). |
| Model wrong for the alias | the response envelope named `gemma4:12b`, matching `cmd/lattice-control/main.go:248`; the stale `granite3-moe:3b` in older docs (`docs/handbook/architecture-handbook.md:84`) is not what was served. |

### 2.5 `/health` is not one thing, and none of them is readiness

The #325 probe sampled `http://100.80.26.89:8080/health` — that is the **frontend**, whose handler writes
`200 OK` unconditionally (`cmd/lattice-frontend/main.go:168-170`). The 200/200 result therefore says only
that the frontend process answered. The gateway's `/health` (port 8081) is also liveness-only but at least
checks Ollama `/api/tags` and announces `slots`/`models` (`cmd/lattice-gateway/main.go:2104-2141`); the
control plane treats anything other than 200/404 as unhealthy for a whole 10 s poll (`cmd/lattice-control/main.go:279-305`).
That is why `/health` can return 200 while `local-coder` gets a 503 from the **routing** path.

### 2.6 What remains genuinely unknown

The data proves **when** and **how** the tail happens (client bound, shared 22-minute window) and narrows
**where** (slot queue or residency on the shared host), but it cannot choose between the two without
gateway-side samples from that window. The decisive rows would be:

- `client_cancelled_while_queued` vs `context canceled` (queue wait vs in-flight cancellation);
- `inferenceSlots` used/limit and queue depth at those timestamps;
- image-provider in-flight render count;
- Ollama `/api/ps` residency (is `gemma4:12b` loaded during the stall?).

None of those is in #325, and the only local telemetry file is image-only and from a different window
(§1.2). That is exactly the gap the readiness signal in §5 is designed to close.

---

## 3. Diagnosis (b): why `local-coder` is 503 while `/health` is 200

This is a routing/discovery inconsistency, not a liveness bug.

1. A client names `local-coder`. Control resolves the alias to the concrete local model with
   `resolveModel` (`cmd/lattice-control/main.go:740-750`): `local-coder` → `qwen2.5-coder:3b`
   (capability map `:248-249`).
2. `selectGateway` filters local gateways on `healthy`, `hostsModel(gw.Models, model)`, and `gw.Slots != 0`
   (`:118-157`). `gw.Models` is whatever the gateway announced in `/health`; it is
   `announcedModels(tagNames)` = config pins + local Ollama tags, cloud aliases dropped
   (`cmd/lattice-gateway/providers.go:207-228`). If no healthy gateway announces
   `qwen2.5-coder:3b`, no gateway is adequate → `no adequate gateway for capability "local" model
   "qwen2.5-coder:3b"` (`:154`) → **503** (`:963`).
3. The frontend propagates that status and body verbatim, prefixed `Control plane: `
   (`cmd/lattice-frontend/main.go:354-362`) — exactly the #325 error string.
4. `/v1/models` still lists `local-coder` because the frontend builds it from control's
   `/capabilities`, whose `capabilities` array is the **static alias map** (`:835-847`, payload `:893`),
   not the gateway announcement. The alias is policy; the concrete model is availability. The two are
   merged in discovery (`cmd/lattice-frontend/main.go:104-145`).
5. The gateway's `/health` can still be 200: `handleHealth` only fails when `ollamaTags()` fails
   (`cmd/lattice-gateway/main.go:2104-2141`); a host with Ollama up but no `qwen2.5-coder:3b` tag (and no
   pin for it in the live provider config, §1.2) is alive and unserved for that alias.

There is a second, subtler gap: `selectGateway`'s "have a free slot" check is `gw.Slots == 0`, but
`Slots` is the announced **ceiling**, not a free count (`cmd/lattice-control/main.go:135-137`;
`cmd/lattice-gateway/main.go:2128-2129`). `computeSlots` floors at 1, so this filter never rejects a busy
gateway. Control therefore cannot avoid a gateway whose slots are all in use; it routes and the request
queues. That is why a queue-depth/used-slot field is needed, not just a bigger `slots` value.

---

## 4. What "served and ready" has to mean

Three states are currently conflated:

| State | Question | Current evidence | Failure it hides |
|---|---|---|---|
| **alive** | Is the process/upstream answering? | frontend `/health` 200; gateway `/health` 200 iff Ollama `/api/tags` works | local-coder unserved; gateway busy |
| **served** | Is the named model actually resolvable by a gateway? | gateway `models` announcement (config pins + Ollama tags) | a pin/tag that is not pullable; an alias with no host |
| **ready** | Would admission accept *now* with a reasonable wait? | `slots` (ceiling), `queue_depth`, `resident` (not exposed as a per-model field) | a long render holding the slot; a cold reload |

The readiness signal must answer the second and third rows **per model/alias**, without changing the
first.

---

## 5. Readiness-signal design (a proposal for João; not a decision)

The contract below is placement-agnostic: the same fields can live on a new gateway `/ready`, on a new
control `/ready`, or as **non-gating additive fields** on an otherwise unchanged `/health`. João picks the
placement and thresholds (§6).

### 5.1 Contract

```http
GET /ready                       # aggregate: is this gateway serving anything now?
GET /ready?model=local-brain     # concrete model
GET /ready?capability=local-coder  # alias; resolves the concrete model first
```

`200` only when the requested scope is **served and ready**; `503` with a machine-readable `reason` when it
is alive but not ready. The body is always JSON (no empty-body 503), and the probe is side-effect-free:
it must **not** acquire a slot, call Ollama synchronously, or increment admission counters.

```json
{
  "status": "not_ready",
  "checked_at": "2026-12-05T12:00:00Z",
  "scope": {"capability": "local-coder", "model": "qwen2.5-coder:3b"},
  "served": false,
  "resident": false,
  "ready": false,
  "reason": "model_not_hosted",
  "reasons": ["no healthy gateway announces qwen2.5-coder:3b"],
  "slots": {"limit": 3, "used": 1, "free": 2},
  "queue": {"depth": 4, "oldest_wait_s": 41.2},
  "residency": {"source": "ollama /api/ps", "age_s": 1.8, "stale": false},
  "warm": false
}
```

Field semantics:

| Field | Definition |
|---|---|
| `served` | The concrete model is actually resolvable: it is an Ollama `/api/tags` entry, or a non-Ollama provider's live menu lists it. A config pin alone is **not** enough (that is the `local-coder` bug). |
| `resident` / `warm` | The model appears in Ollama `/api/ps`. This is a **latency hint**, not a hard gate: a cold model can still serve. `resident` names state; `warm` is the boolean consumers read. |
| `ready` | `served` **and** admission would accept now: `slots.free > 0` **or** `queue.depth`/`oldest_wait_s` below João's threshold. Thresholds are not fixed here. |
| `slots.limit` | Current dynamic limit (`inferenceSlots.limitValue()`), not a static 1. |
| `slots.used` | Current holders (`usedValue()`); this is the missing complement to the announced ceiling. |
| `queue.depth` | Current waiters (`waiting()`), plus the oldest waiter's age (already recorded per waiter as `enqueued`, `cmd/lattice-gateway/main.go:576-578`). |
| `reason` | One of `ollama_unreachable`, `provider_unreachable`, `model_not_hosted`, `no_free_slot`, `queue_full`, `not_loaded` (only if JD makes warm a gate), `residency_stale`. |
| `checked_at` / `age_s` / `stale` | Readiness must be cheap: reuse the 5 s `/api/ps` poll (`cmd/lattice-gateway/wired.go:60-108,111`) and report its age. Never call Ollama per probe. |

### 5.2 What the signal would have said in #325

| Probe | #325 observation | With the proposed field |
|---|---|---|
| frontend `/health` | 200 on 200/200 samples | unchanged (still alive) |
| gateway `/health` | not sampled by #325 | unchanged (still alive, Ollama reachable) |
| `GET /ready?model=local-brain` | not available | would expose `served=true`, `resident=?`, `slots.used`, `queue.depth`, `oldest_wait_s`; cannot be reconstructed from #325, which is why the cause is still a ranked hypothesis |
| `GET /ready?capability=local-coder` | 503 from `/v1/chat/completions`; `/v1/models` lists the alias | 503 `model_not_hosted`, `served=false`, with no ambiguity about liveness |

The signal does **not** by itself prove which render caused the stall. It makes the next occurrence
attributable, and it lets a caller with a 30 s budget avoid a queue it cannot afford. That is the honest
scope of a readiness signal: it converts "process alive" into "this model can be served now, and here is
the live load".

### 5.3 What already exists, and what is missing

Already exported or computed:

- `lattice_gateway_queue_depth`, `lattice_gateway_slots_limit`, `lattice_gateway_resident_bytes`,
  and per-provider `lattice_gateway_provider_inflight` / `provider_queue_depth`
  (`cmd/lattice-gateway/metrics.go:92-108`);
- `inferenceSlots.usedValue()` / `limitValue()` / `waiting()` (`cmd/lattice-gateway/main.go:599-628`);
- a 5 s `/api/ps` poll (residency bytes; the names are parsed but currently only summed,
  `cmd/lattice-gateway/wired.go:60-108`);
- the control-plane registry already stores `Models`, `Slots`, `MaxContext` from `/health`
  (`cmd/lattice-control/main.go:279-305`).

Missing for readiness:

- per-model `resident`/`warm` (the `/api/ps` names are discarded);
- `slots.used` and `queue.oldest_wait_s` in an announcement (only in `/metrics` today);
- a `served` check that intersects config pins with actual provider state;
- an alias-level `served`/`ready` on control's `/capabilities` (so `/v1/models` stops implying
  `local-coder` is servable);
- a status-code contract (`/ready` 503) distinct from liveness.

### 5.4 Anti-patterns to avoid

- **Do not gate `/health` on readiness.** Control marks a gateway that answers anything other than 200/404 unhealthy for *every*
  capability (`cmd/lattice-control/main.go:279-305`), and `TestHandleHealthIsLivenessOnly` codifies that
  a memory-pressure gateway must still be 200 (`cmd/lattice-gateway/health_test.go:26-62`). A busy
  gateway that 503'd `/health` would be dropped from every capability — creating the very 503s the signal
  is meant to prevent.
- **Do not equate loaded with ready.** A cold model is servable; a "not resident" 503 would flap on every
  keep-alive expiry. `resident` is a hint, and `warm` is only a gate if João says so per latency class.
- **Do not probe by acquiring the slot.** A readiness probe that queues is a load generator; read the
  semaphore counters instead.
- **Do not call Ollama `/api/ps` synchronously per probe.** Reuse the 5 s poll and report its age.
- **Do not treat readiness as a latency guarantee.** It reports current state, not a p95. A caller with a
  30 s budget still owns that budget.

### 5.5 Placement options (João chooses)

| Option | Shape | Trade-off |
|---|---|---|
| A | Add non-gating `ready`/`slots`/`queue`/`resident` fields to gateway `/health` | one endpoint, no new route; but liveness and readiness stay coupled in one payload and clients may read the status as a gate |
| B | New gateway `/ready` with 200/503 and the fields above; `/health` untouched | clean semantics and independent timeouts; one extra endpoint and a second poll/consumer rule |
| C | Control-level `/ready?capability=…`, backed by gateway `/ready` or by the registry + a readiness poll | the useful answer for capability aliases (`local-coder`); adds a control poll and must not feed `gatewayHealthy` |

This note does not choose among A/B/C. It only specifies what the chosen shape must carry.

---

## 6. OPEN QUESTIONS for João (not decided here)

| ID | Status | Question |
|---|---|---|
| `Q-lat-readiness-1-attribution` | **OPEN (gate:jd)** | Seventeen of the #325 timeouts fall in the 22-minute window; the leading hypothesis is a long image render holding the shared `inferenceSlots`. Were image renders (or another chat client) running on the M6 at 10:57–11:17Z on 2026-12-04? This is operator knowledge and decides §2.3. |
| `Q-lat-readiness-1-placement` | **OPEN (gate:jd)** | Should the readiness signal be (A) non-gating fields on `/health`, (B) a separate gateway `/ready`, or (C) a control-level `/ready`? §5.5 has the trade-offs; this note does not choose. |
| `Q-lat-readiness-1-thresholds` | **OPEN (gate:jd)** | What makes `ready=false` for an interactive caller vs a batch caller: `slots.free == 0`, a queue-depth cap, an oldest-wait cap, or a comparison against the caller's own budget? Should `warm=false` be a gate at all? |
| `Q-lat-readiness-1-health-policy` | **OPEN (gate:jd)** | Confirm that `/health` stays liveness-only forever and that control keeps using it for the 10 s health poll; readiness may only influence routing/queueing, never `gatewayHealthy`. |
| `Q-lat-readiness-1-local-coder` | **OPEN (gate:jd)** | Should `local-coder` be served (pull/pin `qwen2.5-coder:3b`) or should the alias be hidden from `/v1/models` until it is? This restates cortex's `Q-measure-l1` and is not a repo decision. |
| `Q-lat-readiness-1-discovery` | **OPEN (gate:jd)** | Should `/v1/models` keep listing capability aliases that no gateway serves, or mark each with `served`/`ready`? The current merge of static aliases and live models is what made #325's `/v1/models` misleading. |
| `Q-lat-readiness-1-client-budget` | **OPEN (gate:jd)** | Cortex's `LatticeConfig.timeout_s = 30.0` is the bound that turns a slow request into `model_down`. Is 30 s the intended operating point, or should cortex pass a larger timeout (and accept longer calls) / fail fast on `/ready` instead? Cortex owns the number; this note does not change it. |
| `Q-lat-readiness-1-metrics` | **OPEN (gate:jd)** | Add per-model residency and `queue.oldest_wait_s` to `/metrics` as well as `/ready` (dashboards), or keep dashboards on `resident_bytes` and reserve the model detail for `/ready`? |

None of these is answered by this note. §5 is a proposal; §2's mechanism is a ranked hypothesis, not a
verdict on João's operational question.

---

## 7. What was deliberately not done

- **No hardware/LAN.** The task carries no cleared `gate:hardware`. I did not call any live `/health`,
  `/ready`, `/metrics`, Ollama `/api/ps`, or `/api/tags`; I did not SSH, ICMP, install, flash, render a
  plist, or touch the rpi4/TFT. The live provider config was read from the local filesystem only, and the
  production telemetry path was not readable on this host.
- **No production logs.** `/var/log/lattice/` is absent here; the only gateway telemetry artifact is the
  image-only file in §1.2, which is not the #325 window. Pulling the real log is a human/hardware step and
  is recorded as an open input, not a blocker for the design.
- **No code, no thresholds, no /health change.** This is a docs-only note. The implementation of
  `/ready`, the threshold values, and the control-plane wiring are explicitly left to João's decision.
- **No lane selection, no deploy, no merge, no push to `main`.**

---

## 8. Evidence index

**Cortex #325** — [`ai-seed-cortex` PR #325](https://github.com/pegamonstro/ai-seed-cortex/pull/325),
`docs/research/seed-trigger-lane-measure-1.md` at `fe39ec6`:
summary `:249-255`, per-call tables `:259-382`, findings `:385-473`, `/health` `:435-452`,
"does not establish why" `:498-508`, L1 pre-run observations `:228-243`.
Cortex source at the same head: `src/cortex/inference_config.py:182-196,213`,
`src/cortex/seed_trigger.py:181-207,593-605,812-815`;
`scripts/ops/seed_trigger_handler.sh:49,276-285` (the `--wall-clock=120` that the 30 s client bound
overrides).

**This tree** at `origin/main` @ `70627e7`:

- `cmd/lattice-gateway/main.go:574,708-735,770,855,981-984,1223-1229,1435-1446,1494-1502,1542,1569-1615,1604,1753-1869,2055-2141`
- `cmd/lattice-gateway/metrics.go:60-108`
- `cmd/lattice-gateway/providers.go:207-228`
- `cmd/lattice-gateway/wired.go:1-8,51-108,111`
- `cmd/lattice-gateway/health_test.go:26-62`
- `cmd/lattice-control/main.go:118-157,248-249,273-305,715-727,835-847,893,963`
- `cmd/lattice-frontend/main.go:104-145,168-170,337,354-362,388-407`
- `docs/benchmarks-m6.md:239,416` (`gemma4:12b` 32.8 tok/s, 7.05 s gateway wall)
- `docs/handbook/architecture-handbook.md:84` (stale `granite3-moe:3b` for `local-brain`; code says
  `gemma4:12b`).
- `docs/specs/lattice-gateway.md:92-101` and `docs/manual/operations-manual.md:482` (stale "single slot" /
  "slot busy ⇒ 503" wording; code is dynamic slots and 429). Cleaning that drift is a separate docs task,
  not this note.
- `cmd/lattice-gateway/telemetry-gateway.jsonl` (gitignored, image-only, 11 rows) and
  `deploy/lattice-control.env.example:26` (production telemetry path).

**Reproduction (read-only):**

```console
$ gh pr view 325 -R pegamonstro/ai-seed-cortex --json number,title,state,url,body
$ gh api -H 'Accept: application/vnd.github.raw' \
    'repos/pegamonstro/ai-seed-cortex/contents/docs/research/seed-trigger-lane-measure-1.md?ref=fe39ec6c2aad97b82db2f3d71aa0eaf73b168259'
$ grep -n "timeout_s: float = 30.0" src/cortex/inference_config.py   # in the cortex checkout
$ grep -n "ollamaTimeout\|computeSlots\|inferenceSlots" cmd/lattice-gateway/main.go
$ test -f README.md && make check
```

---

## 9. What this note does not authorize

- No code, endpoint, threshold, config, plist, or schema change.
- No change to `/health`, `gatewayHealthy`, `selectGateway`, or the capability map.
- No change to cortex's 30 s client timeout, AR-2 numbers, or lane selection.
- No claim that the leading mechanism in §2.3 is proven; it is the hypothesis the available data best
  supports, and §2.6 lists the samples that would settle it.
- No merge, deploy, flash, install, or push to `main`.
