# DRAFT — la-doc-lattice-user-manual-1a-r2

Retry slice after 1a (sections 1–2 only; input cut at guide line 60). Manual text for a client developer. Cites are to the snapshotted input file line numbers.

## Key points

### Routing envelope

Optional `routing` is the only non-OpenAI extension; use it to say where work may run (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:11-12`).

Fields a client can send (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:18-26`, `docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:33-38`):

- `privacy`: `LOCAL_ONLY` | `LOCAL_PREFERRED` | `CLOUD_ALLOWED`. `LOCAL_ONLY` hard-fails with 503 if no local gateway — never silent cloud. `LOCAL_PREFERRED` does not steer Control; latency class does (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:33`).
- `latency_class`: `interactive` prefers cloud; `batch` prefers local (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:34`).
- `parallelism`: advisory concurrency hint (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:35`).
- `request_id`: correlation id echoed on all three telemetry streams (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:36`).
- `provider_params.reasoning_effort`: `low` | `medium` | `high` (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:37`).
- `provider_params.max_budget`: output-token cap, default 4096 (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:38`).

Omit `routing` → local path, unless the model name is cloud-tagged (then cloud) (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:40-42`).

Decision order (first match wins) (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:46-56`): cloud-tagged + `LOCAL_ONLY` → 409; other cloud-tagged → cloud; capability alias → local or 503 (never its cloud id); literal + `LOCAL_ONLY` → local or 503; literal + `interactive` → cloud; literal + `batch`/absent → local.

Cloud locality signal: tag after last `:` is `cloud` or `<size>-cloud`; untagged names are treated local and a mistagged cloud id fails at the Mac with 404 (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:58-63`).

### Streaming

Enable with `"stream": true` on `POST /v1/chat/completions` (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:71-72`). Response is `text/event-stream` with `data:` chunks (`object` `chat.completion.chunk`, `delta.content`), a final chunk with `finish_reason`, then `data: [DONE]` (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:73-77`).

## Decisions

- Draft only Routing envelope + Streaming (remainder after 1a's line-60 cut); does not rewrite sections 1–2 or fold into `docs/guide/user-guide.md` in this PR.
- Keeps the live guide's `LOCAL_PREFERRED` caveat and alias-local-only decision rows as-is (`docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:33`, `docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md:52-53`).
- Omits hosts/ports/commands not present in the input.

## Open questions

- MISSING: runner job-workdir copy of `user-guide-part-a2.md` (not mounted). Excerpt reconstructed from `docs/guide/user-guide.md:61-139` at this HEAD — UNVERIFIED vs JD t75u Dec-8 snapshot.
- Snapshot ends mid-§4 before the “OpenAI-compatible client / non-streaming JSON” sentences in the live guide — UNVERIFIED whether those belong in this slice.
- `LOCAL_PREFERRED` “does not route” claim — UNVERIFIED against current Control code beyond this input.
- Whether João folds this draft into `docs/guide/user-guide.md` or keeps it research-only — gate:jd.

## Source files

- `docs/research/la-doc-lattice-user-manual-1a-r2/user-guide-part-a2.md` (reconstructed from `docs/guide/user-guide.md` lines 61–139)
