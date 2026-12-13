# Spec: Lattice Control (Phase 2)

**Status:** Draft
**Host:** RPi4

The Lattice Control plane is the intelligence of the system. It does not execute inference; it performs the **routing decision**.

## 1. Core Responsibilities

1. **Routing Decision**: Map an `inference.v1` request to a specific execution target (Mac Gateway or Cloud Provider).
2. **Capability Registry**: Track which models are resident on the Mac and which are available in the cloud.
3. **Concurrency Gating**: *Not implemented* — the 3-parallel cloud cap was
   intended here but is not enforced; see §4.
4. **Health Monitoring**: Detect if the Mac Gateway is down, so a request that
   decided `local` fails closed with `503` rather than reaching the cloud.

## 2. Routing Algorithm

The decision is one function of three inputs — `requiredCapability(privacy,
latency_class, model)` — evaluated in this priority order:

1. **Model locality** (hardest, below only privacy). A model Ollama hosts in the
   cloud cannot be served by the Mac at all, so naming one is a request for the
   cloud even when the client sends no routing fields. See §2.1.
2. **Privacy** (hard):
   - `LOCAL_ONLY` → local.
3. **Latency class** (a preference, and the only input with a default):
   - `interactive` → cloud.
   - anything else, including absent → local.

That yields a required capability — `"local"` or `"cloud"` — which `selectGateway`
resolves to a concrete target against the **unified gateway registry** (§3).
Capability aliases are local-only by default before this step, so an alias never
reaches its cloud id (§3); `LOCAL_ONLY` remains a hard gate either way. The rule
is *filter then score*:

- **Filter on capability.** A gateway must advertise the required capability.
- **Local adequacy** (for `"local"` / `"tiny"`): the gateway must be healthy,
  host the resolved model, and have a free slot — all three, or it is skipped.
- **Score.** Cloud: the cheapest adequate gateway wins (`CostPerToken`), so
  adding a cheaper cloud gateway takes the traffic without a code change. Local:
  the first adequate gateway wins.

The result is a `Decision` — `target`, `endpoint`, `model_name`, `locality` —
which the frontend reads and proxies the actual inference to.

**There is no fallback from local to cloud.** A request that decided `local` and
finds no adequate gateway returns `503 no adequate gateway for capability
"local" model "…"`; it is never quietly re-routed to the cloud. Earlier drafts of
this section described a fallback — that was never implemented, and implementing
it is what `LOCAL_ONLY` exists to prevent.

**Concurrency is not gated.** §4 describes a cap that does not hold; see the note
there.

### 2.1 Locality from the model tag

`isCloudModel(model)` reads the marker Ollama puts in the tag: the substring
after the **last** `:` is either `cloud` or `<size>-cloud`.

| model | cloud? |
|---|---|
| `deepseek-v4.1-flash:cloud` | yes |
| `nemotron-3-nano:30b-cloud` | yes |
| `namespace/gpt-oss:120b-cloud` | yes |
| `granite3-moe:3b`, `qwen2.5-coder:3b` | no |
| `local-brain` (a capability alias) | no |
| `mystery-cloud`, `foo:cloudy` (no tag / wrong tag) | no |

**An untagged name is never cloud**, and that asymmetry is deliberate. The marker
is the only locality signal a client can carry: an OpenAI-SDK agent names a model
and sends no routing envelope. But guessing "this looks cloudish" risks sending a
*local* model to the cloud, which `LOCAL_ONLY` forbids, whereas declining to
guess can only send a cloud model to the Mac, where it fails loudly with its own
name in the error. Failing loudly at the local target is the safe direction.

**The one irreconcilable combination is refused.** `LOCAL_ONLY` naming a
cloud-hosted model cannot be satisfied by either target, so it returns `409
Conflict` naming the model:

```
LOCAL_ONLY cannot be served by the cloud-only model "minimax-m3:cloud"
```

It is never promoted to cloud (the privacy rule), and never re-routed to a Mac
that does not have the model (an anonymous 404).

### 2.2 `locality` on the decision and the telemetry line

This subsection reports the **target's** class, as distinct from §2.1, which
decides the **model's**: a cloud-tagged model sent to the cloud yields a target
whose `locality` is `cloud`, and the same tag never produces a local target.

`locality` — `local` | `cloud` | `unknown` — is derived from the target's
capabilities: a target advertising `cloud` reports `cloud`, everything else
reports `local`. It is reported on both the decision and the telemetry line. It
sits beside `target`, which stays the source of truth. Refusals and fail-closed
decisions name no target and therefore report `unknown`. The values are the same
strings the registry entries already use in `Capabilities`, so there is no
translation table between them. See
[lattice-locality-and-embeddings.md](lattice-locality-and-embeddings.md) §3.

## 3. Capability Registry

A map of model *aliases* (capabilities) to their local and cloud model names:

- `local-brain` $\rightarrow$ `{local: gemma4:12b, cloud: gemma4:31b-cloud}`
- `local-coder` $\rightarrow$ `{local: qwen2.5-coder:7b, cloud: deepseek-v4-pro:cloud}`

The alias selects a capability (brain vs coder); the routing decision then picks
the local or cloud model name for that capability. Capability aliases are
local-only by default (`LATTICE_LOCAL_ONLY_ALIASES`, see
[local-only-aliases.md](../local-only-aliases.md)), so an alias never falls back
to its cloud id; `routing.privacy: "LOCAL_ONLY"` remains a hard gate either way.

### 3.1 Model resolution: alias or literal

`resolveModel(model, target)` maps the client's `model` field to the name sent to
the target, in one of two modes:

| input | mode | behaviour |
|---|---|---|
| a **capability alias** (a key in the map above) | policy chooses | resolved per target — the alias's `local` name for a local target and for the `local-only` target, its `cloud` name when the target is cloud and local-only alias routing is explicitly disabled |
| **anything else** | literal passthrough | returned **verbatim** as `model_name` |

**The guard: `model_name` is never empty.** If the client named something, that
name is what reaches the target, and the target's own error is the report. On the
local path an unknown model produces Ollama's `404`, surfaced as a `500` carrying
the model id, so telemetry shows the name that failed. An earlier version looked
the name up in the capability map and used the zero value on a miss, so a literal
model arrived empty and failed *anonymously*. The bug was never that a bad name
fails — it is that it failed with nothing naming it.

> **Why no name→capability table.** It would have to be maintained, would lose
> the client's exact model identity, and would break the moment either side
> renames a model. Passthrough plus a real error is smaller and truer.

### 3.2 `GET /capabilities`

Control serves the client-facing namespace — the capability aliases, sorted by
id — together with the context ceiling the gateway will honour and the gateway's
own announcement:

```json
{
  "context_length": 32768,
  "capabilities": [
    { "id": "local-brain", "local": "granite3-moe:3b", "cloud": "gemma4:31b-cloud" },
    { "id": "local-coder", "local": "qwen2.5-coder:3b", "cloud": "deepseek-v4-pro:cloud" }
  ],
  "gateway": {
    "capabilities": ["local", "chat", "embeddings", "tool_calling"],
    "slots": 1,
    "models": ["granite3-moe:3b", "qwen2.5-coder:3b"]
  }
}
```

The frontend reads this to build `GET /v1/models`
([`lattice-frontend.md`](lattice-frontend.md) §2.2), so the gateway's real
ceiling and the models it hosts are discoverable rather than invisible. The
`gateway` object is the `mac-gateway` entry's announcement (`capabilities`,
`slots`, `models`), relayed from `/health`.

### 3.3 Gateway context ceiling

Control stores the ceiling on the gateway's registry entry (`MaxContext`). It is
refreshed on each 10-second health poll from the gateway's `/health` payload
(`max_context`), because the gateway — not Control — is the authority on what a
context window costs in KV cache on that hardware
([`lattice-gateway.md`](lattice-gateway.md) §3.2). That ceiling is what
`GET /capabilities` reports as `context_length`.

### 3.4 `GET /ready` — model-scoped readiness

Control owns the capability aliases, so it resolves an alias to the concrete
local model first, then asks the healthy local gateway(s) that announce that
model for their live readiness:

```http
GET /ready?capability=local-coder
GET /ready?model=qwen2.5-coder:3b
```

The response is the gateway's `served`/`resident`/`ready` payload
([`lattice-gateway.md`](lattice-gateway.md) §3.6) with `scope.capability` and
`scope.model` naming what was asked for, plus the chosen `gateway` id. `200`
only when a gateway reports the model served and ready; otherwise `503` with one
machine-readable reason: `model_not_hosted`, `no_free_slot`, `queue_full`, or
`provider_unreachable`.

- An alias (`?capability=`) resolves through the capability map; a literal model
  name passes through unchanged. Cloud-tagged names are refused with `400`
  because readiness is a local-lattice signal.
- Candidates are local gateways that are healthy **and** announce the concrete
  model, ordered by routing priority. Control tries each in turn so a busy
  preferred gateway cannot mask a ready fallback.
- No candidate that announces the model → `503 model_not_hosted`, without
  calling a gateway. A candidate that does not answer → skipped; if none answer,
  `503 provider_unreachable`.

Readiness **never feeds `gatewayHealthy` or `selectGateway`**. `/health` remains
Control's 10 s liveness poll, and routing is unchanged until João rules on
`Q-lat-ready-1-routing` (`agents/PLAN.md`).

## 4. Concurrency Management

**Recorded drift: the 3-parallel cloud cap is not enforced.** The intent was to
gate cloud dispatch at three in flight and spill the fourth to the local
gateway. What the code does is increment `cloudActive`, hand the decision to a
*pre-allocated buffered* response channel, and decrement it again — a send that
never blocks, so `cloudActive` is back to zero before the frontend has started
proxying and a cap of three can never be reached. `GET /status` therefore
reports `"cloud_active": 0` at all times, including while cloud requests are in
flight. The `semaphore` channel in `dispatcher()` has the same shape and is
released for the same reason.

Consequence: cloud concurrency is bounded only by whatever the cloud endpoint
does. The counter is a working gauge of nothing, and the spill-to-local path it
was meant to trigger does not exist. Implementing it needs a design change —
the decision would have to be handed out *after* a slot was secured, which
means the frontend's proxy call has to be inside the gate, not outside it.

## 5. Implementation Plan

- **Language**: Go (Single binary).
- **API**: A simple HTTP server that acts as the "Lattice Frontend".
- **State**: In-memory for concurrency and health; simple JSON file for capability registry.
- **Exit Test**:
  - Send an `interactive` request $\rightarrow$ Route to Cloud.
  - Send a `batch` request $\rightarrow$ Route to Mac.
  - Send 4 concurrent `interactive` requests $\rightarrow$ 3 go to Cloud, 1 is queued/spilled. (**plan-ahead:** the cap is not enforced, so all 4 go to Cloud — §4.)
  - Mock Mac down $\rightarrow$ Route `LOCAL_PREFERRED` to Cloud. (**plan-ahead:**
    `LOCAL_PREFERRED` is not implemented — the policy table routes only
    `LOCAL_ONLY` to the local gateway with no fallback, and everything else by
    latency class — so this test cannot pass today.)
