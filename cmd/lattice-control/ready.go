package main

// Model-scoped readiness at the control plane.
//
// Control owns the capability aliases, so it resolves an alias to the concrete
// local model first, then asks the healthy local gateway(s) that announce that
// model for their live readiness. The gateway is the authority on slots, queue,
// and Ollama residency; Control adds alias resolution and the multi-gateway
// fan-out. Readiness never feeds gatewayHealthy: /health keeps its 10 s
// liveness poll and a busy gateway is still healthy.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const readyReasonProviderUnreachable = "provider_unreachable"

// readinessHTTPClient bounds a readiness fan-out so a stuck gateway cannot hang
// the caller's probe. Overridden in tests.
var readinessHTTPClient = &http.Client{Timeout: 2 * time.Second}

type readyScope struct {
	Capability string `json:"capability,omitempty"`
	Model      string `json:"model,omitempty"`
}

type readySlots struct {
	Limit int `json:"limit"`
	Used  int `json:"used"`
	Free  int `json:"free"`
}

type readyQueue struct {
	Depth       int     `json:"depth"`
	OldestWaitS float64 `json:"oldest_wait_s"`
}

type readyResidency struct {
	Source string  `json:"source"`
	AgeS   float64 `json:"age_s"`
	Stale  bool    `json:"stale"`
}

type readiness struct {
	Status    string         `json:"status"`
	CheckedAt string         `json:"checked_at"`
	Scope     readyScope     `json:"scope"`
	Served    bool           `json:"served"`
	Resident  bool           `json:"resident"`
	Ready     bool           `json:"ready"`
	Reason    string         `json:"reason,omitempty"`
	Reasons   []string       `json:"reasons,omitempty"`
	Slots     readySlots     `json:"slots"`
	Queue     readyQueue     `json:"queue"`
	Residency readyResidency `json:"residency"`
	Warm      bool           `json:"warm"`
	Gateway   string         `json:"gateway,omitempty"`
}

func writeReady(w http.ResponseWriter, r readiness) {
	w.Header().Set("Content-Type", "application/json")
	if !r.Ready {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(r)
}

// queryGatewayReady asks one gateway for its model-scoped readiness. A gateway
// that cannot answer is skipped by the caller, which keeps a single unreachable
// gateway from masking a healthy sibling.
func queryGatewayReady(endpoint, model string) (*readiness, error) {
	u := strings.TrimRight(endpoint, "/") + "/ready?model=" + url.QueryEscape(model)
	resp, err := readinessHTTPClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		return nil, fmt.Errorf("gateway /ready returned %d", resp.StatusCode)
	}
	var out readiness
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	out.Scope.Model = model
	return &out, nil
}

// handleReady serves GET /ready?model=<alias-or-model> (or ?capability=<alias>)
// for the local lattice. It returns 200 only when a gateway reports the model
// served and admission ready; otherwise 503 with one machine-readable reason:
// model_not_hosted, no_free_slot, queue_full, or provider_unreachable.
func handleReady(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	capability := strings.TrimSpace(q.Get("capability"))
	modelParam := strings.TrimSpace(q.Get("model"))

	var concrete, capabilityScope string
	switch {
	case capability != "":
		c, ok := capabilities[capability]
		if !ok {
			http.Error(w, fmt.Sprintf("unknown capability %q", capability), http.StatusBadRequest)
			return
		}
		capabilityScope = capability
		concrete = c.local
	case modelParam != "":
		if isCloudModel(modelParam) {
			http.Error(w, fmt.Sprintf("readiness is local-only; %q is a cloud model", modelParam), http.StatusBadRequest)
			return
		}
		concrete = resolveModel(modelParam, "local")
		if _, ok := capabilities[modelParam]; ok {
			capabilityScope = modelParam
		}
	default:
		http.Error(w, "missing model or capability", http.StatusBadRequest)
		return
	}

	if concrete == "" || isCloudModel(concrete) {
		http.Error(w, "readiness is local-only", http.StatusBadRequest)
		return
	}

	healthMutex.RLock()
	healthy := make(map[string]bool, len(gatewayHealthy))
	for id, ok := range gatewayHealthy {
		healthy[id] = ok
	}
	candidates := make([]Gateway, 0)
	for _, gw := range gateways {
		if !hasCapability(gw.Capabilities, "local") && !hasCapability(gw.Capabilities, "tiny") {
			continue
		}
		if !healthy[gw.ID] || !hostsModel(gw.Models, concrete) {
			continue
		}
		candidates = append(candidates, gw)
	}
	healthMutex.RUnlock()

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority < candidates[j].Priority
		}
		return candidates[i].ID < candidates[j].ID
	})

	now := time.Now().UTC().Format(time.RFC3339)
	scope := readyScope{Capability: capabilityScope, Model: concrete}

	if len(candidates) == 0 {
		writeReady(w, readiness{
			Status:    "not_ready",
			CheckedAt: now,
			Scope:     scope,
			Served:    false,
			Resident:  false,
			Ready:     false,
			Reason:    "model_not_hosted",
			Reasons:   []string{"no healthy gateway announces " + concrete},
			Residency: readyResidency{Source: "control registry", Stale: true},
		})
		return
	}

	var firstNotReady *readiness
	for _, gw := range candidates {
		got, err := queryGatewayReady(gw.Endpoint, concrete)
		if err != nil {
			continue
		}
		got.Scope = scope
		got.Gateway = gw.ID
		got.Status = "ready"
		if !got.Ready {
			got.Status = "not_ready"
		}
		if got.CheckedAt == "" {
			got.CheckedAt = now
		}
		if got.Ready {
			writeReady(w, *got)
			return
		}
		if firstNotReady == nil {
			firstNotReady = got
		}
	}

	if firstNotReady != nil {
		writeReady(w, *firstNotReady)
		return
	}

	// Every candidate was unreachable: the model may still be announced, but no
	// live readiness answer exists, so it is not ready.
	writeReady(w, readiness{
		Status:    "not_ready",
		CheckedAt: now,
		Scope:     scope,
		Served:    true,
		Resident:  false,
		Ready:     false,
		Reason:    readyReasonProviderUnreachable,
		Reasons:   []string{"no healthy gateway answered /ready for " + concrete},
		Residency: readyResidency{Source: "control registry", Stale: true},
	})
}
