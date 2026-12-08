package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// withReadyGateways replaces Control's registry and health map with exactly the
// gateways a test supplies, so every /ready assertion runs against mocked
// gateways and never a live host.
func withReadyGateways(t *testing.T, gws map[string]Gateway, healthy map[string]bool) {
	t.Helper()
	healthMutex.Lock()
	oldGateways := gateways
	oldHealthy := gatewayHealthy
	gateways = gws
	gatewayHealthy = healthy
	healthMutex.Unlock()
	t.Cleanup(func() {
		healthMutex.Lock()
		gateways = oldGateways
		gatewayHealthy = oldHealthy
		healthMutex.Unlock()
	})
}

func mockReadyGateway(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ready" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func callControlReady(t *testing.T, target string) (*httptest.ResponseRecorder, readiness) {
	t.Helper()
	rec := httptest.NewRecorder()
	handleReady(rec, httptest.NewRequest("GET", target, nil))
	var got readiness
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("control readiness is not JSON: %v (%s)", err, rec.Body.String())
	}
	return rec, got
}

// The acceptance contract: the three model-scoped 503 reasons and the ready
// path, each driven by a mocked gateway response.
func TestHandleReadyCoversThreeReasonsAndReadyPath(t *testing.T) {
	const model = "gemma4:12b"
	cases := []struct {
		name       string
		status     int
		body       string
		wantCode   int
		wantReady  bool
		wantReason string
	}{
		{
			name:      "ready",
			status:    http.StatusOK,
			body:      `{"status":"ready","served":true,"resident":true,"ready":true,"slots":{"limit":2,"used":1,"free":1}}`,
			wantCode:  http.StatusOK,
			wantReady: true,
		},
		{
			name:       "model_not_hosted",
			status:     http.StatusServiceUnavailable,
			body:       `{"status":"not_ready","served":false,"resident":false,"ready":false,"reason":"model_not_hosted"}`,
			wantCode:   http.StatusServiceUnavailable,
			wantReason: "model_not_hosted",
		},
		{
			name:       "no_free_slot",
			status:     http.StatusServiceUnavailable,
			body:       `{"status":"not_ready","served":true,"resident":true,"ready":false,"reason":"no_free_slot","slots":{"limit":1,"used":1,"free":0}}`,
			wantCode:   http.StatusServiceUnavailable,
			wantReason: "no_free_slot",
		},
		{
			name:       "queue_full",
			status:     http.StatusServiceUnavailable,
			body:       `{"status":"not_ready","served":true,"resident":true,"ready":false,"reason":"queue_full","queue":{"depth":4,"oldest_wait_s":41.2}}`,
			wantCode:   http.StatusServiceUnavailable,
			wantReason: "queue_full",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := mockReadyGateway(t, tc.status, tc.body)
			withReadyGateways(t, map[string]Gateway{
				"mac-gateway": {
					ID:           "mac-gateway",
					Endpoint:     srv.URL,
					Capabilities: []string{"local", "chat"},
					Models:       []string{model},
					Slots:        1,
				},
			}, map[string]bool{"mac-gateway": true})

			rec, got := callControlReady(t, "/ready?model="+model)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if got.Ready != tc.wantReady {
				t.Errorf("ready = %v, want %v", got.Ready, tc.wantReady)
			}
			if got.Reason != tc.wantReason {
				t.Errorf("reason = %q, want %q", got.Reason, tc.wantReason)
			}
			if got.Gateway != "mac-gateway" {
				t.Errorf("gateway = %q, want mac-gateway", got.Gateway)
			}
			if got.Scope.Model != model {
				t.Errorf("scope.model = %q, want %q", got.Scope.Model, model)
			}
		})
	}
}

// Control owns the alias map, so ?capability=local-coder must resolve to the
// concrete local model before the gateway is asked.
func TestHandleReadyResolvesCapabilityAlias(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query().Get("model")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ready","served":true,"resident":false,"ready":true}`))
	}))
	defer srv.Close()

	withReadyGateways(t, map[string]Gateway{
		"mac-gateway": {
			ID:           "mac-gateway",
			Endpoint:     srv.URL,
			Capabilities: []string{"local"},
			Models:       []string{"qwen2.5-coder:3b"},
			Slots:        1,
		},
	}, map[string]bool{"mac-gateway": true})

	rec, got := callControlReady(t, "/ready?capability=local-coder")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if asked != "qwen2.5-coder:3b" {
		t.Errorf("gateway was asked for %q, want the resolved concrete model", asked)
	}
	if got.Scope.Capability != "local-coder" || got.Scope.Model != "qwen2.5-coder:3b" {
		t.Errorf("scope = %+v, want capability=local-coder model=qwen2.5-coder:3b", got.Scope)
	}
}

// No gateway hosts the model: Control answers model_not_hosted without calling
// a gateway at all.
func TestHandleReadyModelNotHostedWhenNoGatewayAnnouncesIt(t *testing.T) {
	srv := mockReadyGateway(t, http.StatusOK, `{"status":"ready","served":true,"ready":true}`)
	withReadyGateways(t, map[string]Gateway{
		"mac-gateway": {
			ID:           "mac-gateway",
			Endpoint:     srv.URL,
			Capabilities: []string{"local"},
			Models:       []string{"gemma4:12b"},
			Slots:        1,
		},
	}, map[string]bool{"mac-gateway": true})

	rec, got := callControlReady(t, "/ready?model=qwen2.5-coder:3b")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (%s)", rec.Code, rec.Body.String())
	}
	if got.Ready || got.Served {
		t.Errorf("ready/served = %v/%v, want false/false", got.Ready, got.Served)
	}
	if got.Reason != "model_not_hosted" {
		t.Errorf("reason = %q, want model_not_hosted", got.Reason)
	}
}

// A busy preferred gateway must not mask a ready fallback that hosts the same
// model: readiness is a fan-out across candidates, not a single-target answer.
func TestHandleReadyFallsThroughToAReadyGateway(t *testing.T) {
	const model = "hermes3:8b"
	busy := mockReadyGateway(t, http.StatusServiceUnavailable,
		`{"status":"not_ready","served":true,"ready":false,"reason":"no_free_slot"}`)
	ready := mockReadyGateway(t, http.StatusOK,
		`{"status":"ready","served":true,"resident":true,"ready":true}`)

	withReadyGateways(t, map[string]Gateway{
		"m6-gateway": {
			ID:           "m6-gateway",
			Endpoint:     busy.URL,
			Capabilities: []string{"local"},
			Models:       []string{model},
			Slots:        1,
			Priority:     0,
		},
		"m1-gateway": {
			ID:           "m1-gateway",
			Endpoint:     ready.URL,
			Capabilities: []string{"local"},
			Models:       []string{model},
			Slots:        1,
			Priority:     1,
		},
	}, map[string]bool{"m6-gateway": true, "m1-gateway": true})

	rec, got := callControlReady(t, "/ready?model="+model)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if got.Gateway != "m1-gateway" {
		t.Errorf("gateway = %q, want the ready fallback m1-gateway", got.Gateway)
	}
}
