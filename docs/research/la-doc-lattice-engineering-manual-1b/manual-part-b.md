```bash
# RPi4 (Debian 13, arm64)
GOOS=linux GOARCH=arm64 go build -o bin/lattice-control  ./cmd/lattice-control
GOOS=linux GOARCH=arm64 go build -o bin/lattice-frontend ./cmd/lattice-frontend
GOOS=linux GOARCH=arm64 go build -o bin/lattice-cli      ./cmd/lattice-cli
```

`bin/` is gitignored. Components:

| binary | purpose |
|---|---|
| `lattice-control` | routing brain: holds capability map, health state, decides target |
| `lattice-frontend` | the single OpenAI-compatible entry point; proxies to the decision |
| `lattice-gateway` | runs on the Mac; translates OpenAI → Ollama, enforces memory limits |
| `lattice-cli` | thin prompt wrapper for manual checks |
| `lattice-stats`, `ref-client`, `ref-server` | helpers / reference implementations |

---

## 3. Environment variables

Every address and tunable is environment-driven so no hostname appears in the
source. Defaults are shown; override in each process's environment (see §5).

### Control plane (RPi4)

| variable | default | meaning |
|---|---|---|
| `LATTICE_CONTROL_ADDR` | `:8082` | listen address for `/route` and `/status` |
| `LATTICE_LOCAL_GATEWAYS` | `mac-gateway=http://localhost:8081` | the local gateways to poll, as `id=endpoint` comma pairs (one per Mac that computes local inference) |
| `LATTICE_GATEWAY_URL` | `http://localhost:8081` | single-gateway fallback when `LATTICE_LOCAL_GATEWAYS` is unset |
| `LATTICE_OLLAMA_URL` | `http://localhost:11434` | the cloud Ollama endpoint on this host |
| `LATTICE_GATEWAY_TELEMETRY_LOCAL` | `/var/log/lattice/telemetry-gateway.jsonl` | relay file for gateway telemetry pulled over HTTP |
| `LATTICE_CONTROL_TELEMETRY` | `/var/log/lattice/telemetry-control.jsonl` | control plane telemetry sink |

### Frontend (RPi4)

| variable | default | meaning |
|---|---|---|
| `LATTICE_FRONTEND_ADDR` | `:8080` | the public entry point |
| `LATTICE_CONTROL_URL` | `http://127.0.0.1:8082/route` | control plane decision endpoint |
| `LATTICE_CONTROL_CAPABILITIES_URL` | `http://127.0.0.1:8082/capabilities` | control plane capabilities endpoint, read to answer `GET /v1/models` |
| `LATTICE_FRONTEND_TELEMETRY` | `/var/log/lattice/telemetry-frontend.jsonl` | frontend telemetry sink |

