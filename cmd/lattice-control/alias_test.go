package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// installedLocalModels stands in for the concrete models a local host actually
// advertises on GET /v1/models. The alias map must only name models in this
// fixture; a capability alias that points at a model nobody installed is how
// local-coder became an anonymous 503.
var installedLocalModels = []string{
	"gemma4:12b",
	"qwen2.5-coder:7b",
}

// aliasTargetFixture is the alias contract as clients see it: one local id and
// one cloud id per capability alias.
var aliasTargetFixture = []struct {
	alias string
	local string
	cloud string
}{
	{"local-brain", "gemma4:12b", "gemma4:31b-cloud"},
	{"local-coder", "qwen2.5-coder:7b", "deepseek-v4-pro:cloud"},
}

func containsModel(models []string, want string) bool {
	for _, m := range models {
		if m == want {
			return true
		}
	}
	return false
}

// Every alias resolves per target: the local id on the gateway, its cloud id on
// the cloud, and always the local id in local-only mode.
func TestAliasResolvesPerTarget(t *testing.T) {
	for _, a := range aliasTargetFixture {
		for _, tc := range []struct {
			target string
			want   string
		}{
			{"local", a.local},
			{"cloud", a.cloud},
			{"local-only", a.local},
		} {
			t.Run(a.alias+"/"+tc.target, func(t *testing.T) {
				if got := resolveModel(a.alias, tc.target); got != tc.want {
					t.Errorf("resolveModel(%q, %q) = %q, want %q", a.alias, tc.target, got, tc.want)
				}
			})
		}
	}
}

// The guarantee at the resolution boundary: local-only mode never yields a
// cloud-tagged id, and every local id is one the host actually advertises.
func TestLocalOnlyAliasNeverYieldsCloudAndIsInstalled(t *testing.T) {
	for _, a := range aliasTargetFixture {
		t.Run(a.alias, func(t *testing.T) {
			got := resolveModel(a.alias, "local-only")
			if isCloudModel(got) {
				t.Fatalf("local-only alias %q resolved to cloud id %q", a.alias, got)
			}
			if got != a.local {
				t.Errorf("local-only alias %q resolved to %q, want local id %q", a.alias, got, a.local)
			}
			if !containsModel(installedLocalModels, got) {
				t.Errorf("local id %q for alias %q is not in the installed-models fixture %v", got, a.alias, installedLocalModels)
			}
		})
	}
}

// A literal model is the client's choice and must pass through unchanged, in
// every mode — this is the behaviour that keeps a failure from being anonymous.
func TestLiteralModelPassesThroughUnchangedInEveryMode(t *testing.T) {
	for _, model := range []string{"hermes3:8b", "deepseek-v4.1-flash:cloud", "some-model:latest"} {
		for _, target := range []string{"local", "cloud", "local-only"} {
			t.Run(model+"/"+target, func(t *testing.T) {
				if got := resolveModel(model, target); got != model {
					t.Errorf("resolveModel(%q, %q) = %q, want passthrough", model, target, got)
				}
			})
		}
	}
}

// routeCapability is what handleRoute actually calls. Aliases are local-only by
// default, whatever the latency class says; LOCAL_ONLY remains a hard gate even
// if the operator disabled the alias default; a literal model keeps the old
// privacy/latency behaviour.
func TestRouteCapabilityKeepsAliasesLocalOnly(t *testing.T) {
	old := localOnlyAliases
	t.Cleanup(func() { localOnlyAliases = old })

	localOnlyAliases = true
	for _, a := range aliasTargetFixture {
		for _, tc := range []struct {
			name    string
			privacy string
			latency string
		}{
			{"no envelope", "", ""},
			{"interactive", "", "interactive"},
			{"LOCAL_ONLY", "LOCAL_ONLY", "interactive"},
			{"CLOUD_ALLOWED", "CLOUD_ALLOWED", "interactive"},
		} {
			t.Run(a.alias+"/"+tc.name, func(t *testing.T) {
				got, err := routeCapability(tc.privacy, tc.latency, a.alias)
				if err != nil {
					t.Fatalf("routeCapability(%q, %q, %q): %v", tc.privacy, tc.latency, a.alias, err)
				}
				if got != "local" {
					t.Errorf("alias %q routed to %q, want local", a.alias, got)
				}
			})
		}
	}

	// Explicit opt-out restores latency-based alias routing...
	localOnlyAliases = false
	if got, _ := routeCapability("", "interactive", "local-coder"); got != "cloud" {
		t.Errorf("with LATTICE_LOCAL_ONLY_ALIASES=false interactive alias routed to %q, want cloud", got)
	}
	// ...but LOCAL_ONLY still wins.
	if got, _ := routeCapability("LOCAL_ONLY", "interactive", "local-coder"); got != "local" {
		t.Errorf("LOCAL_ONLY alias routed to %q, want local", got)
	}
	// Literals were never subject to the alias default.
	if got, _ := routeCapability("", "interactive", "hermes3:8b"); got != "cloud" {
		t.Errorf("literal interactive model routed to %q, want cloud", got)
	}
}

// The end-to-end guarantee. The local gateway is present but cannot serve the
// request (down, no slot, or not hosting the model), the cheaper cloud target is
// available, and the request still must not reach the cloud queue. It returns
// 503 and records a telemetry line naming the alias and the refused cloud id.
func TestLocalOnlyAliasFailsLoudlyInsteadOfFallingBackToCloud(t *testing.T) {
	oldFlags := localOnlyAliases
	localOnlyAliases = true
	t.Cleanup(func() { localOnlyAliases = oldFlags })

	oldTelemetry := telemetryPath
	t.Cleanup(func() { telemetryPath = oldTelemetry })

	oldGateways := gateways
	oldHealthy := gatewayHealthy
	t.Cleanup(func() {
		healthMutex.Lock()
		gateways = oldGateways
		gatewayHealthy = oldHealthy
		healthMutex.Unlock()
	})

	cases := []struct {
		name   string
		local  Gateway
		health bool
	}{
		{
			name:   "gateway not ready",
			local:  Gateway{ID: "m6-gateway", Capabilities: []string{"local", "chat"}, Models: []string{"qwen2.5-coder:7b"}, Slots: 1},
			health: false,
		},
		{
			name:   "no free slot",
			local:  Gateway{ID: "m6-gateway", Capabilities: []string{"local", "chat"}, Models: []string{"qwen2.5-coder:7b"}, Slots: 0},
			health: true,
		},
		{
			name:   "model not hosted",
			local:  Gateway{ID: "m6-gateway", Capabilities: []string{"local", "chat"}, Models: []string{"gemma4:12b"}, Slots: 1},
			health: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			telemetryPath = t.TempDir() + "/telemetry-control.jsonl"
			healthMutex.Lock()
			gateways = map[string]Gateway{
				tc.local.ID: tc.local,
				"ollama-cloud-secondary": {
					ID:           "ollama-cloud-secondary",
					Endpoint:     "http://cloud.invalid",
					Capabilities: []string{"cloud"},
					CostPerToken: 0.000005,
				},
			}
			gatewayHealthy = map[string]bool{tc.local.ID: tc.health}
			healthMutex.Unlock()

			body := `{"model":"local-coder","messages":[],"routing":{"latency_class":"interactive","request_id":"req-alias-refused"}}`
			rec := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				handleRoute(rec, httptest.NewRequest("POST", "/route", strings.NewReader(body)))
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("alias request blocked in the cloud queue — it fell back to cloud")
			}

			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
			}
			msg := rec.Body.String()
			for _, want := range []string{"local-only alias", "local-coder", "qwen2.5-coder:7b", "deepseek-v4-pro:cloud"} {
				if !strings.Contains(msg, want) {
					t.Errorf("refusal %q does not name %q", msg, want)
				}
			}

			logged, err := os.ReadFile(telemetryPath)
			if err != nil {
				t.Fatalf("a local-only alias refusal wrote no telemetry: %v", err)
			}
			var got Telemetry
			if err := json.Unmarshal(bytes.TrimSpace(logged), &got); err != nil {
				t.Fatalf("telemetry is not one JSON line: %v (%s)", err, logged)
			}
			if got.Error == "" {
				t.Fatal("telemetry recorded no error")
			}
			for _, want := range []string{"local-coder", "deepseek-v4-pro:cloud"} {
				if !strings.Contains(got.Error, want) {
					t.Errorf("telemetry error %q does not name %q", got.Error, want)
				}
			}
			if got.Target != "" {
				t.Errorf("target = %q, want empty — no cloud target was chosen", got.Target)
			}
			if got.Locality != "unknown" {
				t.Errorf("locality = %q, want unknown — the refusal chose no target", got.Locality)
			}
			if got.RequiredCap != "local" {
				t.Errorf("required_cap = %q, want local", got.RequiredCap)
			}
		})
	}
}

// The happy path for the changed constant: local-coder resolves to the model
// M6 actually advertises, and the request never touches the cloud entry.
func TestLocalCoderAliasRoutesToInstalledLocalModel(t *testing.T) {
	oldFlags := localOnlyAliases
	localOnlyAliases = true
	t.Cleanup(func() { localOnlyAliases = oldFlags })

	oldTelemetry := telemetryPath
	telemetryPath = t.TempDir() + "/telemetry-control.jsonl"
	t.Cleanup(func() { telemetryPath = oldTelemetry })

	oldGateways := gateways
	oldHealthy := gatewayHealthy
	t.Cleanup(func() {
		healthMutex.Lock()
		gateways = oldGateways
		gatewayHealthy = oldHealthy
		healthMutex.Unlock()
	})

	healthMutex.Lock()
	gateways = map[string]Gateway{
		"m6-gateway": {
			ID:           "m6-gateway",
			Endpoint:     "http://192.168.0.22:8081",
			Capabilities: []string{"local", "chat"},
			Models:       []string{"qwen2.5-coder:7b"},
			Slots:        1,
		},
		"ollama-cloud-secondary": {
			ID:           "ollama-cloud-secondary",
			Endpoint:     "http://cloud.invalid",
			Capabilities: []string{"cloud"},
			CostPerToken: 0.000005,
		},
	}
	gatewayHealthy = map[string]bool{"m6-gateway": true}
	healthMutex.Unlock()

	body := `{"model":"local-coder","messages":[],"routing":{"latency_class":"interactive","request_id":"req-alias-local"}}`
	rec := httptest.NewRecorder()
	handleRoute(rec, httptest.NewRequest("POST", "/route", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var d Decision
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("response is not a decision: %v (%s)", err, rec.Body.String())
	}
	if d.ModelName != "qwen2.5-coder:7b" {
		t.Errorf("model_name = %q, want the installed local id", d.ModelName)
	}
	if d.Target != "m6-gateway" || d.Locality != "local" {
		t.Errorf("decision = %+v, want the local gateway", d)
	}
	if isCloudModel(d.ModelName) {
		t.Errorf("model_name %q is a cloud id", d.ModelName)
	}
}

func TestEnvBoolKeepsDefaultOnUnknownValues(t *testing.T) {
	if envBool("LATTICE_TEST_FLAG_UNSET", true) != true {
		t.Error("unset flag did not keep the default")
	}
	t.Setenv("LATTICE_TEST_FLAG_SET", "false")
	if envBool("LATTICE_TEST_FLAG_SET", true) != false {
		t.Error("false did not disable the flag")
	}
	t.Setenv("LATTICE_TEST_FLAG_SET", "garbage")
	if envBool("LATTICE_TEST_FLAG_SET", true) != true {
		t.Error("an unknown value should keep the default, not guess")
	}
}
