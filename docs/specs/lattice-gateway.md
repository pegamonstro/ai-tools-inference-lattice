# Spec: Lattice Gateway (Phase 3)

**Status:** Draft
**Host:** Mac (Apple M1 16GB)

The Lattice Gateway is the execution arm for all local inference. It translates `inference.v1` requests into Ollama calls and manages the local hardware resources to protect the system's health.

## 1. Core Responsibilities

1. **Protocol Implementation**: Serve the `inference.v1` API.
2. **Ollama Adaptation**: Translate `inference.v1` requests into Ollama's `/api/chat` or `/v1/chat/completions` calls.
3. **Memory-Aware Concurrency (Swap Avoidance)**: prevent memory over-subscription to protect the Mac's SSD from swap thrashing.
4. **Telemetry**: Track actual local latency, token throughput, and memory pressure.

## 2. Swap Avoidance Strategy

The Mac has 16GB of unified memory. Running multiple LLMs or very large contexts can trigger swap.

**The "No-Swap" Guard**:
- **Resident Model Set**: The Gateway should ideally pin a set of common models (e.g., `granite3-moe:3b` as main) to avoid constant unloading/reloading (the `OLLAMA_MAX_LOADED_MODELS=1` issue).
- **Concurrency Limit**: Maintain a hard limit on concurrent local requests based on the active model's memory footprint.
- **Pressure Signal**: If the system reports high memory pressure (or if the calculated memory usage of active requests exceeds a threshold), the Gateway must:
  - Queue new requests.
  - Or return `429 Too Many Requests` to signal the Control plane to reroute to cloud.

## 3. Implementation Logic

When a request arrives from the Control plane:

1. **Identify Model**: Get the mapped resident model name.
2. **Check Memory Budget**:
   - Calculate: `(Number of active requests * Avg context size) + Model size`
   - If `Estimated Memory > Budget` $\rightarrow$ Queue/Reject.
3. **Execute**: Call Ollama.
4. **Telemetry**: Record wall-clock time, token count, and peak memory usage.
5. **Return**: Standard OpenAI response.

### 3.1 Tool calling

The gateway forwards `tools` and `tool_choice` on both provider paths and
translates Ollama's reply back into OpenAI's shape:

- **Forwarding.** `tools` is passed on the `/api/chat` call; when the client
  sends none the key is omitted entirely (Ollama rejects `tools: null`).
  `tool_choice` is forwarded when the client supplies it.
- **Arguments are re-typed.** Ollama returns
  `tool_calls[].function.arguments` as a **JSON object**; OpenAI defines the same
  field as a **string**. The gateway decodes the arguments as raw JSON and
  re-encodes them as a string, so the client receives the OpenAI shape.
- **Call ids are synthesized.** Ollama issues no call id, and OpenAI clients key
  the tool result they send back on one, so the gateway assigns `call_%d` by
  position.
- **`finish_reason` becomes `tool_calls`.** When the reply carries tool calls,
  the choice's `finish_reason` is `"tool_calls"`; otherwise `"stop"`. An agent's
  loop branches on this — `"stop"` with tool calls present makes it end its turn
  instead of calling the tool.

> **Known limitation — streaming tool calls are unary-only.** A streamed answer
> is **not** translated to `tool_calls`. The SSE path emits content deltas and
> terminates with `finish_reason: "stop"`, carrying no tool calls. Tool calling
> is available on the unary path only, so a tool-calling client must not set
> `stream: true`. This is a deliberate non-goal, not a defect.

### 3.2 Health and the announcement

`GET /health` returns JSON:

```json
{
  "status": "ok",
  "max_context": 32768,
  "capabilities": ["local", "chat", "embeddings", "tool_calling"],
  "slots": 1,
  "models": ["granite3-moe:3b", "qwen2.5-coder:3b"]
}
```

`max_context` is the ceiling the gateway will honour
(`LATTICE_GATEWAY_MAX_CONTEXT`, default `32768`). It is reported rather than
configured twice: the gateway is the only process that knows what a context
window costs in KV cache on this hardware, so it is the authority on the number
and the Control plane relays it — from here into `GET /capabilities`
([`lattice-control.md`](lattice-control.md) §3.3). A prompt that would need more
than this ceiling is sized down to it.

The rest of the payload is the **announcement** the Control plane uses to decide
whether a request can be served locally at all:

- **`capabilities`** — what this gateway can serve. `"local"` and `"chat"` are
  intrinsic to the host; `"embeddings"` and `"tool_calling"` are added when any
  provider is Ollama (MLX is chat-only).
- **`slots`** — the single local-inference slot (always `1`), the concurrency
  ceiling the Control plane's adequacy filter reads.
- **`models`** — the flattened list of local model ids the gateway serves: every
  model explicitly routed in the provider config, plus every local model Ollama
  reports via `/api/tags`, with the `:cloud` / `<size>-cloud` routing aliases
  dropped (those are cloud, not local).

### 3.3 Concurrency, cancellation, and the inference timeout

Local inference is **serialized**: the gateway holds a single slot, so only one
model is resident at a time (step 2's budget check cannot stop two models loading
concurrently; the slot does). A request takes the slot before calling Ollama and
releases it after, on both the unary and streaming paths.

**A caller's context reaches Ollama.** Both paths build their outbound request
with the HTTP request's context, so a client that disconnects stops the inference
rather than leaving it to run for nobody. The context also governs the queue: a
client that goes away while waiting for the slot loses its place instead of
holding it, recorded in telemetry as `client_cancelled_while_queued`.

**The timeout is one knob, read differently per path**
(`LATTICE_GATEWAY_OLLAMA_TIMEOUT`, default `20m`):

| path | what the bound covers |
|---|---|
| unary | prefill **and** the whole decoded reply — Ollama's headers arrive only after generation finishes |
| streaming | **time to first byte** only — headers arrive once prefill finishes and the first token is ready, so a stalled server is caught while a long answer keeps streaming |

The unary bound must therefore be generous by construction, not tight: it covers a
complete answer, and a default request may ask for up to 4096 output tokens. A
bound below the time a normal request needs fails *open into errors* — ordinary
requests die with `500 context deadline exceeded` — rather than failing safe. See
[`operations-manual.md`](../manual/operations-manual.md) §3.1 for the sizing
rationale and how to retune it.

### 3.4 The embeddings route

`POST /v1/embeddings` is a **forwarding** route, not a translation. Ollama
implements `/v1/embeddings` natively, so the body is passed through untouched and
the response relayed with its status and content type, which makes the response
shape, its base64 encoding and its precision Ollama's by construction. The chat
path's context machinery (`num_ctx`, `resolveMaxTokens`, `kv_cache_type`) is
deliberately not applied: an embedding model has a fixed small context and no
output to predict. The request takes the same one inference slot as a chat turn,
and the memory-budgeter check is kept, so a refusal is a visible `429` rather than
an out-of-memory event.

### 3.5 Telemetry locality

Every line carries `locality: "local"`, stamped inside `logTelemetry` rather than
by callers, so no call site can omit it. The gateway has no `target` field and
does not gain one: its provenance is this process, and locality is the one
dimension the three streams share.

### 3.6 Model-scoped readiness (`GET /ready`)

`/health` stays **liveness-only** (§3.2): a busy gateway that 503'd liveness
would be dropped by the Control plane from every capability. Readiness is a
second signal, scoped to one concrete model:

```http
GET /ready?model=gemma4:12b
```

`200` only when the model is **served and ready**; otherwise `503` with a
JSON body (never an empty-body error). The probe is **side-effect-free**: it
reads the semaphore counters and the existing `/api/ps` snapshot, never
acquires a slot, and never calls Ollama synchronously.

```json
{
  "status": "not_ready",
  "checked_at": "2026-12-05T12:00:00Z",
  "scope": {"model": "qwen2.5-coder:3b"},
  "served": false,
  "resident": false,
  "ready": false,
  "reason": "model_not_hosted",
  "reasons": ["model qwen2.5-coder:3b is not in the gateway's served set"],
  "slots": {"limit": 2, "used": 1, "free": 1},
  "queue": {"depth": 0, "oldest_wait_s": 0},
  "residency": {"source": "ollama /api/ps", "age_s": 1.8, "stale": false},
  "warm": false
}
```

- **`served`** — the model is actually resolvable: an Ollama `/api/tags` entry.
  An explicit non-Ollama route (mlx, mflux, sdxl, speech, afm) has no common
  discovery menu, so its operator config is the menu. A config pin on the
  default Ollama path is **not** enough — that is the `local-coder` bug.
- **`resident` / `warm`** — the model appears in the 5 s `/api/ps` snapshot.
  This is a **latency hint**, not a gate: a cold-but-served model is ready.
  `residency.stale` is true when the snapshot is older than three poll ticks or
  the last poll failed; the age is always reported.
- **`ready`** — `served` **and** admission would accept now.
- **`reason`** — exactly one of the three model-scoped refusals:
  - `model_not_hosted` — not served (including Ollama `/api/tags` unreachable);
  - `no_free_slot` — every dynamic inference slot is held;
  - `queue_full` — the admission queue is at its configured capacity.

`?capability=` is **not** a gateway route: aliases are policy and only Control
holds the alias map (see [`lattice-control.md`](lattice-control.md) §3.4).
Whether `ready` should also drive routing/queueing, and what makes
`no_free_slot`/`queue_full` the right interactive threshold, are João's
decisions (`Q-lat-ready-1-routing`, `Q-lat-ready-1-thresholds` in
`agents/PLAN.md`); this endpoint reports state and changes no admission rule.

## 4. Implementation Plan

- **Language**: Go.
- ** API**: HTTP server on `:8081`.
- **Exit Test**:
  - Send a request from the Control plane $\rightarrow$ Gateway executes on Mac $\rightarrow$ return result.
  - Simulate memory pressure $\rightarrow$ Gateway rejects/queues request.
  - Measure and record actual resident latency (warm vs cold).
