# DRAFT — la-doc-lattice-user-manual-1b1

Examples slice (user-manual part b1). Manual text for a client developer. Cites are to the snapshotted input file line numbers.

## Key points

### curl

POST a chat completion to `http://<frontend-host>:8080/v1/chat/completions` with `Content-Type: application/json` (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:11-12`). Body uses `model` and `messages` — example model `local-brain` (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:13-16`):

```bash
curl -X POST http://<frontend-host>:8080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "local-brain",
    "messages": [{"role": "user", "content": "In one sentence, what is an inference lattice?"}]
  }'
```

(`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:10-17`)

### Python SDK

Use the official OpenAI SDK pointed at the frontend (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:19`, `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:22-24`):

```python
from openai import OpenAI

client = OpenAI(base_url="http://<frontend-host>:8080/v1", api_key="unused")
```

Plain call: `model` selects a capability; print `message.content` and `usage` (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:26-31`):

```python
r = client.chat.completions.create(
    model="local-brain",
    messages=[{"role": "user", "content": "Name three colours."}],
)
print(r.choices[0].message.content, r.usage)
```

Streamed call: pass `stream=True` and print each `delta.content` (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:33-39`):

```python
for chunk in client.chat.completions.create(
    model="local-brain",
    messages=[{"role": "user", "content": "Count to five."}],
    stream=True,
):
    print(chunk.choices[0].delta.content or "", end="")
```

Routing from a stock SDK: unknown top-level fields go through `extra_body` unchanged, so you can send `routing` without changing the request schema (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:42-44`):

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

(`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:46-55`)

### lattice-cli

Bundled CLI; thin wrapper for quick local checks (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:58-60`).

## Decisions

- Draft only Examples (curl; Python SDK; lattice-cli); does not fold into `docs/guide/user-guide.md` in this PR.
- Keeps placeholder host `http://<frontend-host>:8080` and sample prompts/models exactly as in the input (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:11`, `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:24`, `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:28`, `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:48`).
- Omits Embeddings and any CLI invocation not present in the snapshot cut.

## Open questions

- MISSING: runner job-workdir copy of `user-guide-part-b1.md` (not mounted). Excerpt reconstructed from `docs/guide/user-guide.md:140-199` at this HEAD — UNVERIFIED vs JD t75u Dec-8 snapshot.
- Snapshot opens with trailing Streaming sentences before `## 5. Examples` (`docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md:1-2`) — UNVERIFIED whether those belong in this slice.
- Snapshot ends mid-`lattice-cli` before any invocation example — UNVERIFIED what command text JD intended; not invented here.
- Whether João folds this draft into `docs/guide/user-guide.md` §5 or keeps it research-only — gate:jd.

## Source files

- `docs/research/la-doc-lattice-user-manual-1b1/user-guide-part-b1.md` (reconstructed from `docs/guide/user-guide.md` lines 140–199)
