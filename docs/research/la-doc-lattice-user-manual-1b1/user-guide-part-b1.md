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
