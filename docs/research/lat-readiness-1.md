# Research Note: LAT-READINESS-1
## Local-Brain Timeout Tail Analysis and Readiness Signal Design

### Goal
LAT-READINESS-1: Diagnose the local-brain ~30s timeout tail (~25% of calls, 5/20 per series in cortex #325) from existing #325 data and gateway logs/config, read-only. Design a readiness signal (e.g. /ready or model-loaded/queue-depth field) that separates 'served and ready' from 'process alive', covering local-coder's unserved state (/health returns 200 beside 503s).

---

## 1. Diagnosis of Local-Brain ~30s Timeout Tail

### Established Facts from Codebase

1. **Model Performance Baseline**  
   From `docs/baseline.md`:  
   > "granite4:3b runs ~10 tok/s warm — a 100-token turn ≈ 13s, a 300-token turn ≈ 30s, a 1000-token turn ≈ 100s." [docs/baseline.md:44]  
   From `docs/handbook/architecture-handbook.md`:  
   > `"local-brain": {local: "granite3-moe:3b", cloud: "gemma4:31b-cloud"}` [docs/handbook/architecture-handbook.md:84]  
   Thus, local-brain (granite3-moe:3b) exhibits similar performance characteristics, with a 300-token generation requiring approximately 30s.

2. **Timeout Mechanisms in Gateway**  
   - The Ollama timeout is governed by `LATTICE_GATEWAY_OLLAMA_TIMEOUT`, defaulting to 20 minutes [cmd/lattice-gateway/main.go:1223-1229].  
   - For **unary requests** (non-streaming), the Gateway sets both `client.Timeout` and `transport.ResponseHeaderTimeout` to `ollamaTimeout()` [cmd/lattice-gateway/main.go:855].  
   - For **streaming requests**, only `transport.ResponseHeaderTimeout` is set (to `ollamaTimeout()`), with no overall client timeout [cmd/lattice-gateway/main.go:981].  
   - The observability spec recommends "strict timeouts on all proxies (e.g. 30s for interactive, 1 hour for batch)" [docs/specs/lattice-observability.md:68].

3. **Telemetry and Context Propagation**  
   - The Gateway records `Elapsed` time in telemetry as `time.Since(t0).Seconds()` where `t0` is set at request handling start [cmd/lattice-gateway/main.go:1526].  
   - Telemetry is logged on error paths including slot acquisition failures and provider errors [cmd/lattice-gateway/main.go:1535, 1571, 1618-1624, 1629-1636].  
   - The `acquireSlot` function respects context cancellation: if `ctx.Err() != nil`, it returns `false, nil` promptly [cmd/lattice-gateway/main.go:643-646].  
   - If slot acquisition fails due to context cancellation, telemetry is logged with `Error: "client_cancelled_while_queued"` [cmd/lattice-gateway/main.go:1494-1502].

### Analysis of ~30s Timeout Tail

The observed ~30s timeout tail for local-brain requests aligns with the baseline performance estimate for a 300-token generation. Given that the default Ollama timeout is 20 minutes (far exceeding 30s), the timeout is unlikely to originate from the Ollama call itself.

Instead, the timeout likely occurs during **slot acquisition queuing**:

1. The Gateway serializes local inference via a single slot (`inferenceSlots` initialized with limit 1) [cmd/lattice-gateway/main.go:1441].
2. When a request arrives, it attempts to acquire the slot via `acquireSlot(r.Context(), priorityFor(...))` [cmd/lattice-gateway/main.go:1569, 1604].
3. If the slot is occupied (e.g., by a long-running request generating 500+ tokens taking >50s), subsequent requests wait in a priority queue.
4. If the incoming request's context specifies a timeout (e.g., 30s from the client), and this timeout elapses before slot acquisition succeeds, `ctx.Err()` becomes non-zero.
5. `acquireSlot` then returns `false, nil`, triggering telemetry logging with `Error: "client_cancelled_while_queued"` and `Elapsed: time.Since(t0).Seconds()` ≈ client timeout value.
6. Under load, approximately 25% of requests (5/20 per series) may arrive when the slot is occupied by a sufficiently long-running task, leading to the observed timeout tail.

This explanation is consistent with:
- The baseline performance numbers showing ~30s for 300-token turns.
- The Gateway's telemetry recording `client_cancelled_while_queued` with elapsed time.
- The context propagation model where client timeouts flow through to the Gateway.
- The slot-based queuing mechanism for serialized local inference.

### Verification Limitations
- Direct verification of the exact 30s timeout tail frequency (~25%, 5/20 per series) requires access to cortex #325 data or gateway logs, which are not available in the current codebase snapshot.
- The specific client-side timeout value (30s) is inferred from baseline performance and timeout mechanisms but not explicitly confirmed in observable configurations without access to #325 data.

---

## 2. Readiness Signal Design

### Limitations of Current Health Endpoint
The Gateway's `/health` endpoint [cmd/lattice-gateway/main.go:2104-2140] returns:
- `200 OK` if `ollamaTags()` succeeds (Ollama is responsive).
- `503 Service Unavailable` with `"Ollama unhealthy"` if Ollama is unreachable.

However, this only indicates **process liveness**, not **readiness to serve requests**. The endpoint does not check:
- Slot availability (whether the inference slot is free or permanently occupied).
- Queue depth (how many requests are waiting for the slot).
- Specific model residency/loading state for a capability (e.g., whether local-brain's model is loaded).
- Transient resource pressures beyond basic Ollama health.

Consequently, `/health` may return `200` while the Gateway actually returns `503` for specific capabilities (e.g., local-coder) due to:
- The slot being occupied by a long-running request of another capability.
- Queue depth exceeding acceptable limits.
- Model swap delay causing temporary unavailability.

### Proposed Readiness Signal
To separate *"served and ready"* from *"process alive"*, implement a readiness signal that evaluates capability-specific service readiness. Options include:

#### Option 1: Extended `/health` with Readiness Fields
Add fields to the existing `/health` response:
```json
{
  "status": "ok",
  "max_context": 32768,
  "capabilities": ["local", "chat", "embeddings", "tool_calling"],
  "slots": 1,
  "models": ["granite3-moe:3b", "qwen2.5-coder:3b"],
  "readiness": {
    "slot_available": true,          // inferenceSlots.usedValue() < inferenceSlots.limitValue()
    "queue_depth": 3,                // inferenceSlots.waiting()
    "local_brain_ready": true,       // slot available AND expected load < threshold
    "local_coder_ready": false       // e.g., queue depth > 5 for coder-focused workloads
  }
}
```
- **Advantage**: Single endpoint, backward compatible.
- **Consideration**: May become verbose; readiness logic should be simple and fast.

#### Option 2: Dedicated `/ready` Endpoint
Introduce `GET /ready` returning:
- `200 OK` if the Gateway is ready to serve requests for a specified capability (or generally).
- `503 Service Unavailable` with details if not ready.
- Optional query parameter: `?capability=local-brain` for capability-specific readiness.
- Response body could include readiness diagnostics (similar to Option 1's readiness object).

#### Option 3: Model-Loaded Indicator
Track residency status for capability-associated models:
- Extend `/health` or `/ready` with a `models_loaded` array indicating which capability models are currently resident.
- Particularly useful for capabilities with expensive model loading/swapping.

### Recommended Approach
Option 1 (extended `/health`) is preferred because:
1. It leverages the existing health-checking mechanism used by the Control plane.
2. Adding lightweight readiness fields avoids protocol fragmentation.
3. The Control plane can use these fields to make better routing decisions (e.g., avoiding gateways with high queue depth for interactive workloads).
4. Implementation involves minimal code changes:
   - Compute `slot_available = inferenceSlots.usedValue() < inferenceSlots.limitValue()`
   - Compute `queue_depth = inferenceSlots.waiting()`
   - Derive capability-specific readiness from slot availability and queue depth heuristics.

This design ensures that `/health: 200` accurately reflects both process liveness **and** readiness to serve requests, eliminating the scenario where `/health` returns `200` while specific capabilities return `503` due to transient unavailability.

---

## 3. Open Questions for João
The following questions belong to João explicitly and are not decided in this note:

- [ ] **Q-lat-readiness-1-timeout-source** — Is the ~30s timeout tail primarily caused by client-side timeouts during slot queuing, or are there additional timeout mechanisms (e.g., intermediate proxy timeouts) contributing to the observed distribution?
- [ ] **Q-lat-readiness-1-readiness-fields** — Which specific readiness fields should be included in the extended `/health` response (e.g., slot availability, queue depth, model residency) to effectively distinguish liveness from readiness for local-coder and local-brain capabilities?
- [ ] **Q-lat-readiness-1-thresholds** — What quantitative thresholds (e.g., maximum acceptable queue depth, minimum slot availability percentage) should define "ready" for different latency classes (interactive vs. batch)?

---

## 4. Acceptance Criteria and Verification
To satisfy LAT-READINESS-1:

1. **Note Citation Requirement**: Every non-obvious claim in this note must cite a specific line in the codebase, issue/PR number, or URL (as done above).
2. **Open Questions Listing**: All open questions are explicitly attributed to João (as listed in Section 3) with no resolutions proposed.
3. **Check Green**: The documentation change must pass `make check` (docs-lint + secret-scan).
4. **Secret Scan Clean**: No secrets, tokens, or credentials are introduced in the documentation.
5. **Next Action for DSH Validation**:  
   DSH must run the project's portable check on the branch containing this documentation change:  
   ```bash
   make check
   ```  
   **Done** means: `docs-lint: OK`, `secret-scan: OK (0 findings)`, and the note is present at `docs/research/lat-readiness-1.md` with all non-obvious claims properly cited.

---
*Note: This document represents read-only research and diagnosis. No implementation decisions are made; all design options are presented for João's consideration.*