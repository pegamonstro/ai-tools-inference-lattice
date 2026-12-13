# Lattice User Guide

How to send work to Lattice and get inference back. This guide is written for
someone with a client — a script, an editor plugin, a chat UI — who wants to use
the lattice without caring where the work actually runs.

If you are installing or operating Lattice rather than using it, read the
[Operations Manual](../manual/operations-manual.md) instead.

---

## 1. The one thing to know

Lattice speaks the **OpenAI Chat Completions API**. You point an ordinary
OpenAI-compatible client at the frontend and it works — no SDK fork, no custom
transport.

```
base URL   http://<frontend-host>:8080/v1
path       /v1/chat/completions
API key    anything (ignored)
model      a capability alias — or any literal model name, passed through
```

There is **one** entry point (the frontend). You never talk to the control
plane or the gateway directly in normal use.

You can check what is available before you call: `GET /v1/models` lists the
aliases, the literal model ids actually served, the image models, and the
context ceiling, and `GET /health` reports liveness.

---

## 2. Model names: alias or literal

There are two ways to fill the `model` field.

**A capability alias.** Lattice routes on *intent*, not on a model name. The
alias is resolved by the control plane to a real model per target:

| alias | local model | cloud model |
|---|---|---|
| `local-brain` | `gemma4:12b` | `gemma4:31b-cloud` |
| `local-coder` | `qwen2.5-coder:7b` | `deepseek-v4-pro:cloud` |

Ask for `local-brain` and you get the small general model on the Mac;
`local-coder` gets the 7B dense coder. Capability aliases are local-only by
default, so naming one never sends the request to its cloud model — not even
when the local gateway is unavailable, which fails with `503` instead. An
operator can restore latency-based alias routing with
`LATTICE_LOCAL_ONLY_ALIASES=false`; `LOCAL_ONLY` is always honoured. See
[local-only-aliases.md](../local-only-aliases.md).

**A literal model name.** Any string that is not one of the aliases above is
passed through **verbatim** as the model to run. `model: "qwen2.5-coder:7b"` runs
that exact model on the local gateway. Use this when your client is configured
with a real Ollama model id rather than a Lattice alias.

> **A literal name is never silently dropped.** If you name a model, that name
> reaches the target: an unknown one fails with the target's own error, never an
> empty model field. The name you sent is the name telemetry shows — so the
> failure is never anonymous.

To see the aliases, every literal id the local gateways serve (chat, speech,
embedding), the image models, and the context ceiling, call `GET /v1/models`.

---

## 3. Routing: the `routing` envelope

The `routing` object is optional. It is the only extension beyond OpenAI, and
it is how you express *where* the work is allowed to go.

```json
{
  "model": "local-coder",
  "messages": [{ "role": "user", "content": "Reverse a string in Python." }],
  "routing": {
    "privacy": "LOCAL_ONLY",
    "latency_class": "batch",
    "parallelism": 1,
    "request_id": "my-run-001",
    "provider_params": {
      "reasoning_effort": "medium",
      "max_budget": 4096
    }
  }
}
```

| field | values | meaning |
|---|---|---|
| `privacy` | `LOCAL_ONLY` \| `LOCAL_PREFERRED` \| `CLOUD_ALLOWED` | `LOCAL_ONLY` is a hard gate: if no local gateway is available the request **fails with 503**. It will never silently reach the cloud. `LOCAL_PREFERRED` was documented as "prefer Mac, fall back to cloud", but the control plane does **not** route by it — a request carrying it is routed by its latency class, like any non-`LOCAL_ONLY` level. |
| `latency_class` | `interactive` \| `batch` | `interactive` prefers the cloud (fast, budgeted); `batch` prefers the local gateway (free, slow). |
| `parallelism` | int | advisory concurrency hint. |
| `request_id` | string | your correlation id. It is echoed through all three telemetry streams — use it to trace a request. |
| `provider_params.reasoning_effort` | `low` \| `medium` \| `high` | raises the output ceiling and the context window for reasoning models. |
| `provider_params.max_budget` | int | caps output tokens (default 4096). |

**Omit `routing` entirely** and you get the safe default: the local path. The one
thing that overrides it is the model's own name — a cloud-tagged model cannot be
served by the Mac, so it goes to the cloud regardless.

### Decision table

Read top to bottom: the first row that matches is the decision.

| model | privacy | latency_class | target |
|---|---|---|---|
| cloud-tagged | `LOCAL_ONLY` | any | **409** — refused. Not promoted to cloud (privacy), not sent to a Mac that does not have it (an anonymous failure) |
| cloud-tagged | anything else | any | cloud |
| capability alias | `LOCAL_ONLY` | any | local gateway, or **503** — never its cloud id |
| capability alias | anything else | any | local gateway, or **503** — aliases are local-only by default |
| any literal | `LOCAL_ONLY` | any | local gateway, or **503** if unhealthy — never cloud |
| any literal | anything else | `interactive` | cloud |
| any literal | anything else | `batch` or absent | local gateway |

**How a model is known to be cloud-hosted:** Ollama marks it in the tag — the
part after the last `:` is `cloud`, or `<size>-cloud` (e.g. `minimax-m3:cloud`,
`nemotron-3-nano:30b-cloud`). That marker is the only locality signal available,
so use the exact tag Ollama publishes: a name with no tag is treated as local,
and a cloud model named without its tag will fail at the Mac with a `404` rather
than being routed to the cloud.

---

## 4. Streaming

Streaming is supported and works the way you expect:

```
POST /v1/chat/completions   { ..., "stream": true }
→ Content-Type: text/event-stream
  data: {"object":"chat.completion.chunk","choices":[{"delta":{"content":"..."},...}]}
  ...
  data: {"choices":[{"delta":{},"finish_reason":"stop",...}]}
  data: [DONE]
```

Any OpenAI-compatible streaming client works unmodified. Non-streaming requests
return a single `application/json` completion.

---

## 5. Examples

### curl

```bash
curl -X POST http://<frontend-host>:8080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "local-brain",
    "messages": [{"role": "user", "content": "In one sentence, what is an inference lattice?"}]
  }'
```

### Python — official OpenAI SDK

```python
from openai import OpenAI

client = OpenAI(base_url="http://<frontend-host>:8080/v1", api_key="unused")

# Plain call. The model field selects a capability.
r = client.chat.completions.create(
    model="local-brain",
    messages=[{"role": "user", "content": "Name three colours."}],
)
print(r.choices[0].message.content, r.usage)

# Streamed call.
for chunk in client.chat.completions.create(
    model="local-brain",
    messages=[{"role": "user", "content": "Count to five."}],
    stream=True,
):
    print(chunk.choices[0].delta.content or "", end="")
```

**Passing the routing envelope from a stock SDK.** The SDK forwards unknown
top-level fields verbatim via `extra_body`, so you can apply routing policy
without modifying the request schema:

```python
r = client.chat.completions.create(
    model="local-coder",
    messages=[{"role": "user", "content": "Write a parser."}],
    extra_body={"routing": {
        "request_id": "run-42",
        "privacy": "LOCAL_ONLY",
        "latency_class": "batch",
    }},
)
```

### `lattice-cli`

The bundled CLI is a thin wrapper for quick local checks:

```
$ lattice-cli "Summarise the last paragraph."
```

### Embeddings

`POST /v1/embeddings` is supported. The body is forwarded as you send it — `model`
is rewritten to the resolved name, and nothing else is rewritten (a `routing`
envelope is dropped, not forwarded) — which is why `input`, `encoding_format`,
and any field Lattice does not know about survive.

```bash
curl -s http://<frontend-host>:8080/v1/embeddings \
  -H 'Content-Type: application/json' \
  -d '{"model":"embeddinggemma:latest","input":"the routing rule"}'
```

Four limits are worth knowing, because they are Ollama's and Lattice relays them
rather than smoothing them over:

- **Embeddings are local-only.** Ollama refuses them on its cloud passthrough, and
  no `-cloud` embedding tag exists. The embedding model runs on the Mac.
- **`input` as a token array returns `400`.** Send text; Ollama diverges from
  OpenAI here.
- **An empty `encoding_format` (`""`) is rejected.** Omit the key rather than
  sending an empty one — the body is forwarded, not sanitised.
- **base64 embeddings are raw float32, little-endian**, standard encoding.

An embedding shares the gateway's single inference slot with chat, so an embed
issued during a long turn waits for it. That is deliberate: with one model
resident, a concurrent embed would evict the chat model.

---

## 6. What to expect from each path

| | local (Mac gateway) | cloud |
|---|---|---|
| cost | free | burns subscription budget |
| speed | ~10 tok/s warm; slower cold or with long context | fast |
| concurrency | serialised locally (1 at a time) | up to 3 in parallel |
| privacy | never leaves the network | leaves the network |

The local path is deliberately serialised so the Mac never thrashes its SSD.
Do not expect parallel throughput from it; do expect it to always work when the
gateway is healthy.

---

## 7. Errors

| status | body | meaning |
|---|---|---|
| `409` | `Control plane: LOCAL_ONLY cannot be served by the cloud-only model "…"` | The request asked for `LOCAL_ONLY` *and* named a cloud-hosted model. Refused, because neither target can satisfy both: the cloud violates the privacy level, and the Mac does not have the model. Drop `LOCAL_ONLY`, or name a model the Mac actually has. |
| `503` | `Control plane: no adequate gateway for capability "local" model "…"` | A `LOCAL_ONLY` (or default) request had no adequate local gateway — none healthy, none hosting the model, or the single slot busy. **This is the sovereignty guarantee working** — it did not fall back to cloud. Retry when the gateway recovers. |
| `503` | `Control plane unavailable or timed out` | The frontend could not reach the control plane. |
| `429` | `Local memory pressure: available RAM below safety margin` | The gateway refused the request to avoid forcing the Mac into swap. Retry later. |
| `500` | `ollama returned status N` | The local provider failed (e.g. model not found, provider down). |
| `400` | unmarshal error | Malformed JSON body. |

**Every failure reaches the operations display.** Each layer writes a telemetry
line on every exit path — success and refusal alike — and carries the reason in
an `error` field beside the model name. A failed request is therefore visible
rather than disappearing.

- **A refusal is recorded by the layer that refused it**, naming the model, so a
  `409` appears once from the control plane and once from the frontend, and is
  rendered as an error rather than as a route.
- **A request you cancelled still leaves a frontend line.** The write is
  deferred, so a client that disconnects mid-response no longer takes the
  frontend's line with it. That line shows the elapsed time and *no* error: the
  client going away is not a failure of the request.
- **A layer that never ran has no line.** A fail-closed `503` is written by the
  control plane alone, and a target's own failure by that target alone.

---

## 8. Tracing a request

Every `/v1/chat/completions` or `/v1/embeddings` response the frontend proxies to
a target carries an **`X-Request-Id`** header, including a failure response from
that target. (The discovery endpoints `GET /v1/models` and `GET /health` do not
set it, and neither does an error returned before the request is proxied — a
malformed body, or a control-plane failure.) If you set `routing.request_id`,
that id is echoed back; if you send none, Lattice generates one and returns it
there, so an id is always available for a proxied request even when your client
has never heard of the `routing` envelope. An embeddings request is forwarded
without the `routing` envelope, but if you set `routing.request_id` it is still
echoed back — the id is taken from your body before the envelope is stripped.
Read the header if you did not supply an id and want to find the request in the
logs.

That id is attached to the control-plane decision, the frontend completion, and
the gateway execution, so you can follow one request across all three planes in
the telemetry logs. See
[Observability](../handbook/architecture-handbook.md#telemetry-pipeline) in the
handbook.

> **Tool calls are unary-only.** Tool calling works on the unary path; a streamed
> request is not translated to `tool_calls`. If your client uses tools, send
> `stream: false`.

---

Authored by [pegamonstro](https://github.com/pegamonstro) — The Bikini Club.
Licensed under the [Apache License 2.0](../../LICENSE).
