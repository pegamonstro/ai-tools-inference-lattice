# Local-only capability aliases

**Status:** Implemented in Control (`cmd/lattice-control/main.go`)
**Scope:** the `model` field, not the `routing.privacy` envelope

A capability alias is a request for policy to choose a concrete model. The
control plane keeps one local and one cloud id per alias:

| alias | local id | cloud id |
|---|---|---|
| `local-brain` | `gemma4:12b` | `gemma4:31b-cloud` |
| `local-coder` | `qwen2.5-coder:7b` | `deepseek-v4-pro:cloud` |

The local id must be a model a local gateway actually advertises on
`GET /v1/models`. `local-coder` points at `qwen2.5-coder:7b` because that is the
coder installed on M6; naming `qwen2.5-coder:3b` produced an anonymous 503
because no gateway hosted it.

## The local-only guarantee

A client that cannot send a routing envelope — an ordinary OpenAI-SDK agent, for
example — must not be sent to the cloud just because it named an alias. Control
therefore treats capability aliases as local-only by default:

- **Aliases route local.** `routeCapability` overrides the latency class for a
  capability alias, so `local-coder` with `latency_class: "interactive"` still
  resolves to `qwen2.5-coder:7b` on a local gateway.
- **Aliases never resolve to a `:cloud` or `-cloud` id.** In local-only mode
  `resolveModel` has no path to the alias's cloud id.
- **`LOCAL_ONLY` remains a hard gate.** A request carrying
  `routing.privacy: "LOCAL_ONLY"` is local-only even if the alias default is
  disabled. A literal cloud-tagged model under `LOCAL_ONLY` is still refused with
  `409 Conflict`.
- **No fallback on failure.** If the local gateway is down, has no free slot, or
  does not announce the resolved model, the request returns `503` and never
  enters the cloud queue. The error and the telemetry line name both the alias
  and the cloud target that was refused:

  ```
  local-only alias "local-coder": no adequate gateway for capability "local"
  model "qwen2.5-coder:7b"; refused cloud target "deepseek-v4-pro:cloud"
  ```

  The telemetry row keeps `model` set to the alias the client sent and reports
  `locality: "unknown"`, because no target was chosen.

The switch is `LATTICE_LOCAL_ONLY_ALIASES`:

| value | behaviour |
|---|---|
| unset / `true` (default) | capability aliases are local-only |
| `false` | aliases route by `privacy` and `latency_class` again; `LOCAL_ONLY` is still honoured |

An unrecognised value keeps the default, so a typo cannot silently turn the
safety rule off.

## Literal models are unchanged

Anything that is not one of the aliases above is a literal model name and passes
through verbatim to the chosen target. `model: "qwen2.5-coder:7b"` runs that
exact model; an unknown literal fails with the name the client sent rather than
being replaced by an empty string.

## Follow-up: `qwen3-coder:30b`

`qwen3-coder:30b` is being pulled, but it is not the alias target yet: the
tool-call benchmark has not passed, so promoting it now would trade one unserved
alias for another. A later task changes the `local-coder` local constant to
`qwen3-coder:30b` only after that benchmark passes. Do not hard-code the 30b
model before then.
