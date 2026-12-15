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

