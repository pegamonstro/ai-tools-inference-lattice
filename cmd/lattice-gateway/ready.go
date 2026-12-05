package main

// Model-scoped readiness: served / resident / ready.
//
// /health stays liveness-only: the control plane drops a gateway that answers
// anything but 200/404 from every capability for a whole poll. Readiness is a
// second, model-scoped signal that answers the three questions separately:
//
//   served   — is the named model actually resolvable by this gateway?
//   resident — is it warm in Ollama /api/ps right now? (a latency hint, not a gate)
//   ready    — would admission accept now, with live slot/queue state?
//
// Only served and ready can produce a 503; a cold-but-served model is ready.
// The probe is side-effect free: it never acquires a slot, never calls Ollama
// synchronously, and never increments admission counters.

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	readyReasonModelNotHosted = "model_not_hosted"
	readyReasonNoFreeSlot     = "no_free_slot"
	readyReasonQueueFull      = "queue_full"

	// psStaleAfter bounds how old a residency snapshot may be before it is
	// reported stale. The poll runs every 5 s; three missed ticks is stale.
	psStaleAfter = 15 * time.Second
)

type readinessScope struct {
	Capability string `json:"capability,omitempty"`
	Model      string `json:"model,omitempty"`
}

type readinessSlots struct {
	Limit int `json:"limit"`
	Used  int `json:"used"`
	Free  int `json:"free"`
}

type readinessQueue struct {
	Depth       int     `json:"depth"`
	OldestWaitS float64 `json:"oldest_wait_s"`
}

type readinessResidency struct {
	Source string  `json:"source"`
	AgeS   float64 `json:"age_s"`
	Stale  bool    `json:"stale"`
}

type readiness struct {
	Status    string             `json:"status"`
	CheckedAt string             `json:"checked_at"`
	Scope     readinessScope     `json:"scope"`
	Served    bool               `json:"served"`
	Resident  bool               `json:"resident"`
	Ready     bool               `json:"ready"`
	Reason    string             `json:"reason,omitempty"`
	Reasons   []string           `json:"reasons,omitempty"`
	Slots     readinessSlots     `json:"slots"`
	Queue     readinessQueue     `json:"queue"`
	Residency readinessResidency `json:"residency"`
	Warm      bool               `json:"warm"`
}

// servedModel reports whether the named model is actually resolvable, not just
// pinned in config. For the default/Ollama path the model must appear in
// /api/tags — that distinction is the local-coder bug. An explicit non-Ollama
// route (mlx, mflux, sdxl, speech, afm) has no common discovery menu, so the
// operator's config is the menu for those.
func servedModel(model string, tagNames []string) bool {
	if model == "" || isCloudTag(model) {
		return false
	}
	if registry != nil {
		if provider, ok := registry.modelProviders[model]; ok {
			if registry.providerKinds[provider] == "ollama" {
				return containsString(tagNames, model)
			}
			return true
		}
	}
	return containsString(tagNames, model)
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// residentModel matches a model against the names in Ollama /api/ps. Ollama may
// report a name with an explicit ":latest" tag; accept the untagged spelling
// when one side carries only the implicit tag.
func residentModel(names []string, model string) bool {
	if model == "" {
		return false
	}
	for _, n := range names {
		if n == model {
			return true
		}
		if strings.HasPrefix(n, model+":") || strings.HasPrefix(model, n+":") {
			return true
		}
	}
	return false
}

// evaluateReadiness builds the payload from live gateway state. A non-empty
// model scopes served/resident; an empty model asks the aggregate question
// "is this gateway serving anything ready right now?".
func evaluateReadiness(model string, tagNames []string) readiness {
	now := time.Now().UTC()

	limit := inferenceSlots.limitValue()
	used := inferenceSlots.usedValue()
	free := limit - used
	if free < 0 {
		free = 0
	}
	queueDepth := inferenceSlots.waiting()
	maxQueue := inferenceSlots.maxQueueValue()

	names, fetchedAt, psHealthy := ollamaPSState()
	age := 0.0
	stale := true
	if !fetchedAt.IsZero() {
		age = now.Sub(fetchedAt).Seconds()
		stale = !psHealthy || now.Sub(fetchedAt) > psStaleAfter
	}

	r := readiness{
		CheckedAt: now.Format(time.RFC3339),
		Scope:     readinessScope{Model: model},
		Slots:     readinessSlots{Limit: limit, Used: used, Free: free},
		Queue:     readinessQueue{Depth: queueDepth, OldestWaitS: inferenceSlots.oldestWaitSeconds()},
		Residency: readinessResidency{Source: "ollama /api/ps", AgeS: age, Stale: stale},
	}

	if model == "" {
		r.Served = len(announcedModels(tagNames)) > 0
		r.Resident = len(names) > 0
	} else {
		r.Served = servedModel(model, tagNames)
		r.Resident = residentModel(names, model)
	}
	r.Warm = r.Resident

	switch {
	case !r.Served:
		r.Reason = readyReasonModelNotHosted
		if model == "" {
			r.Reasons = []string{"gateway announces no served models"}
		} else {
			r.Reasons = []string{"model " + model + " is not in the gateway's served set"}
		}
	case queueDepth >= maxQueue:
		r.Reason = readyReasonQueueFull
		r.Reasons = []string{"inference queue is at capacity"}
	case free <= 0:
		r.Reason = readyReasonNoFreeSlot
		r.Reasons = []string{"every inference slot is in use"}
	default:
		r.Ready = true
	}

	if r.Ready {
		r.Status = "ready"
	} else {
		r.Status = "not_ready"
	}
	return r
}

// announcedModels reuses the same served set /health and /v1/models publish, so
// readiness cannot drift from discovery.
func announcedModels(tagNames []string) []string {
	if registry != nil {
		return registry.announcedModels(tagNames)
	}
	return tagNames
}

func writeReadiness(w http.ResponseWriter, r readiness) {
	w.Header().Set("Content-Type", "application/json")
	if !r.Ready {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(r)
}

// handleReady serves GET /ready[?model=<concrete-model>]. Alias resolution is
// Control's job (it owns the capability map); the gateway answers for concrete
// model ids only.
func handleReady(w http.ResponseWriter, req *http.Request) {
	model := strings.TrimSpace(req.URL.Query().Get("model"))
	if cap := strings.TrimSpace(req.URL.Query().Get("capability")); cap != "" {
		// Keep the model-scoped contract unambiguous: an alias is policy, and
		// only Control holds the alias map.
		writeReadiness(w, readiness{
			Status:    "not_ready",
			CheckedAt: time.Now().UTC().Format(time.RFC3339),
			Scope:     readinessScope{Capability: cap},
			Reason:    readyReasonModelNotHosted,
			Reasons:   []string{"capability aliases are resolved by Control; ask /ready?model=<concrete>"},
		})
		return
	}

	tagNames, _, tagErr := ollamaTagState()
	if tagErr != nil {
		// Ollama is not answering, so no model is served. This is readiness'
		// failure, not /health's: liveness is a separate endpoint. The inventory
		// is a snapshot from the 5 s poll — a probe never calls Ollama itself.
		writeReadiness(w, readiness{
			Status:    "not_ready",
			CheckedAt: time.Now().UTC().Format(time.RFC3339),
			Scope:     readinessScope{Model: model},
			Reason:    readyReasonModelNotHosted,
			Reasons:   []string{"ollama /api/tags is unreachable"},
			Residency: readinessResidency{Source: "ollama /api/ps", Stale: true},
		})
		return
	}

	writeReadiness(w, evaluateReadiness(model, tagNames))
}
