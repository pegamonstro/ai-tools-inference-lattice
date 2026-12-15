# DRAFT — la-doc-lattice-engineering-manual-1b

Engineering-manual part b/12 (ops manual lines 42–84). Operator-facing draft only. Cites are to the snapshotted input line numbers.

## Key points

### RPi4 (Debian 13, arm64)

Cross-compile for the Pi with `GOOS=linux GOARCH=arm64` into `bin/lattice-control`, `bin/lattice-frontend`, and `bin/lattice-cli` (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:2-5`). `bin/` is gitignored (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:8`). Components: `lattice-control` (routing brain: capability map, health, target); `lattice-frontend` (single OpenAI-compatible entry; proxies to the decision); `lattice-gateway` (Mac; OpenAI → Ollama, memory limits); `lattice-cli` (thin prompt wrapper for manual checks); `lattice-stats`, `ref-client`, `ref-server` (helpers / reference implementations) (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:10-16`).

### Environment variables

Every address and tunable is environment-driven so no hostname appears in the source; defaults shown; override per process (see §5) (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:20-23`).

### Control plane (RPi4)

| variable | default | meaning (from input) |
|---|---|---|
| `LATTICE_CONTROL_ADDR` | `:8082` | `/route` and `/status` listen (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:29`) |
| `LATTICE_LOCAL_GATEWAYS` | `mac-gateway=http://localhost:8081` | local gateways to poll, `id=endpoint` comma pairs (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:30`) |
| `LATTICE_GATEWAY_URL` | `http://localhost:8081` | single-gateway fallback when `LATTICE_LOCAL_GATEWAYS` unset (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:31`) |
| `LATTICE_OLLAMA_URL` | `http://localhost:11434` | cloud Ollama on this host (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:32`) |
| `LATTICE_GATEWAY_TELEMETRY_LOCAL` | `/var/log/lattice/telemetry-gateway.jsonl` | gateway telemetry relay file (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:33`) |
| `LATTICE_CONTROL_TELEMETRY` | `/var/log/lattice/telemetry-control.jsonl` | control telemetry sink (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:34`) |

### Frontend (RPi4)

| variable | default | meaning (from input) |
|---|---|---|
| `LATTICE_FRONTEND_ADDR` | `:8080` | public entry point (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:40`) |
| `LATTICE_CONTROL_URL` | `http://127.0.0.1:8082/route` | control decision endpoint (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:41`) |
| `LATTICE_CONTROL_CAPABILITIES_URL` | `http://127.0.0.1:8082/capabilities` | capabilities for `GET /v1/models` (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:42`) |
| `LATTICE_FRONTEND_TELEMETRY` | `/var/log/lattice/telemetry-frontend.jsonl` | frontend telemetry sink (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:43`) |

## Decisions

- none (faithful report of the snapshotted slice; does not rewrite `docs/manual/operations-manual.md` in this PR).
- Snapshot file prepends one ` ```bash ` line so mid-slice extract passes docs-lint fence balance; JD body after that line is unchanged.

## Open questions

- MISSING: runner job-workdir `manual-part-b.md`. Body reconstructed from `docs/manual/operations-manual.md:42-84` (43 lines / 2198 bytes at this HEAD) — UNVERIFIED vs JD t75u 8 Dec 2026 snapshot.
- Raw JD cut opens mid-Build fence; `# RPi4…` is a bash comment in the live manual — UNVERIFIED whether the campaign treats it as a heading (`docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md:2`).
- Slice ends before `### Gateway (Mac)` env vars in the live manual — UNVERIFIED cut boundary for part b/12.
- Whether João folds this draft into `docs/manual/operations-manual.md` or keeps research-only — gate:jd.

## Source files

- `docs/research/la-doc-lattice-engineering-manual-1b/manual-part-b.md` (reconstructed from `docs/manual/operations-manual.md` lines 42–84; line 1 is a docs-lint fence opener)
