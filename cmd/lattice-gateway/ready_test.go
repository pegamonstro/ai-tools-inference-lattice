package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// readyTestServer stands in for Ollama: /api/tags is the served inventory and
// /api/ps is the residency poll. No real Ollama is involved.
func readyTestServer(t *testing.T, tags, ps string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			w.Write([]byte(tags))
		case "/api/ps":
			w.Write([]byte(ps))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// readyTestSetup swaps the globals /ready reads and restores them afterwards.
func readyTestSetup(t *testing.T, tags, ps string, limit, maxQueue int) {
	t.Helper()
	srv := readyTestServer(t, tags, ps)

	oldOllama, oldRegistry, oldSlots := ollamaURL, registry, inferenceSlots
	t.Cleanup(func() {
		ollamaURL, registry, inferenceSlots = oldOllama, oldRegistry, oldSlots
		psCacheMu.Lock()
		psCache = psSnapshot{}
		psPollHealthy = false
		psCacheMu.Unlock()
		tagCacheMu.Lock()
		tagCache, tagCacheAt, tagCacheErr = nil, time.Time{}, nil
		tagCacheMu.Unlock()
	})

	ollamaURL = srv.URL
	registry = &providerRegistry{
		defaultProvider: "ollama",
		modelProviders:  map[string]string{},
		served:          map[string][]string{"ollama": nil},
		providerKinds:   map[string]string{"ollama": "ollama"},
	}
	inferenceSlots = newPrioritySemaphore(limit, 0)
	if maxQueue > 0 {
		inferenceSlots.setMaxQueue(maxQueue)
	}

	psCacheMu.Lock()
	psCache = psSnapshot{}
	psPollHealthy = false
	psCacheMu.Unlock()
	tagCacheMu.Lock()
	tagCache, tagCacheAt, tagCacheErr = nil, time.Time{}, nil
	tagCacheMu.Unlock()
	pollOllamaTags()
	pollOllamaPS()
}

func callReady(t *testing.T, target string) (*httptest.ResponseRecorder, readiness) {
	t.Helper()
	rec := httptest.NewRecorder()
	handleReady(rec, httptest.NewRequest("GET", target, nil))
	var got readiness
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("readiness response is not JSON: %v (%s)", err, rec.Body.String())
	}
	return rec, got
}

func TestHandleReadyReadyPath(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[{"name":"gemma4:12b","size_vram":8000000000}]}`,
		2, 100)

	rec, got := callReady(t, "/ready?model=gemma4:12b")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if !got.Served || !got.Resident || !got.Ready {
		t.Errorf("served/resident/ready = %v/%v/%v, want true/true/true", got.Served, got.Resident, got.Ready)
	}
	if got.Warm != got.Resident {
		t.Errorf("warm = %v, want the same as resident %v", got.Warm, got.Resident)
	}
	if got.Reason != "" {
		t.Errorf("reason = %q, want empty on the ready path", got.Reason)
	}
	if got.Slots.Limit != 2 || got.Slots.Used != 0 || got.Slots.Free != 2 {
		t.Errorf("slots = %+v, want limit=2 used=0 free=2", got.Slots)
	}
	if got.Queue.Depth != 0 {
		t.Errorf("queue depth = %d, want 0", got.Queue.Depth)
	}
}

// A cold model is servable: residency is a latency hint, never a gate. Gating on
// warm would flap readiness on every keep-alive expiry.
func TestHandleReadyColdModelIsStillReady(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[]}`,
		1, 100)

	rec, got := callReady(t, "/ready?model=gemma4:12b")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 — a cold model is served and ready (%s)", rec.Code, rec.Body.String())
	}
	if got.Resident || got.Warm {
		t.Errorf("resident/warm = %v/%v, want false/false for a cold model", got.Resident, got.Warm)
	}
	if !got.Served || !got.Ready {
		t.Errorf("served/ready = %v/%v, want true/true", got.Served, got.Ready)
	}
	if got.Residency.Stale {
		t.Error("residency marked stale, but the /api/ps poll just succeeded")
	}
}

func TestHandleReadyModelNotHosted(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[{"name":"gemma4:12b","size_vram":8000000000}]}`,
		1, 100)

	rec, got := callReady(t, "/ready?model=qwen2.5-coder:3b")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (%s)", rec.Code, rec.Body.String())
	}
	if got.Ready || got.Served {
		t.Errorf("ready/served = %v/%v, want false/false", got.Ready, got.Served)
	}
	if got.Reason != readyReasonModelNotHosted {
		t.Errorf("reason = %q, want %q", got.Reason, readyReasonModelNotHosted)
	}
}

func TestHandleReadyNoFreeSlot(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[{"name":"gemma4:12b","size_vram":8000000000}]}`,
		1, 100)

	if granted, err := inferenceSlots.acquire(context.Background(), 1); !granted || err != nil {
		t.Fatalf("precondition: acquire failed: granted=%v err=%v", granted, err)
	}
	defer inferenceSlots.release()

	rec, got := callReady(t, "/ready?model=gemma4:12b")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (%s)", rec.Code, rec.Body.String())
	}
	if got.Ready {
		t.Error("ready = true, want false while the only slot is held")
	}
	if got.Reason != readyReasonNoFreeSlot {
		t.Errorf("reason = %q, want %q", got.Reason, readyReasonNoFreeSlot)
	}
	if got.Slots.Free != 0 || got.Slots.Used != 1 || got.Slots.Limit != 1 {
		t.Errorf("slots = %+v, want limit=1 used=1 free=0", got.Slots)
	}
	if !got.Served || !got.Resident {
		t.Errorf("served/resident = %v/%v, want true/true — only admission is blocked", got.Served, got.Resident)
	}
}

func TestHandleReadyQueueFull(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[{"name":"gemma4:12b","size_vram":8000000000}]}`,
		1, 1)

	if granted, err := inferenceSlots.acquire(context.Background(), 1); !granted || err != nil {
		t.Fatalf("precondition: acquire failed: granted=%v err=%v", granted, err)
	}
	defer inferenceSlots.release()
	inferenceSlots.mu.Lock()
	inferenceSlots.waiters = append(inferenceSlots.waiters, waiter{priority: 1, enqueued: time.Now().Add(-2 * time.Second)})
	inferenceSlots.mu.Unlock()

	rec, got := callReady(t, "/ready?model=gemma4:12b")

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (%s)", rec.Code, rec.Body.String())
	}
	if got.Ready {
		t.Error("ready = true, want false while the queue is at capacity")
	}
	if got.Reason != readyReasonQueueFull {
		t.Errorf("reason = %q, want %q", got.Reason, readyReasonQueueFull)
	}
	if got.Queue.Depth != 1 {
		t.Errorf("queue depth = %d, want 1", got.Queue.Depth)
	}
	if got.Queue.OldestWaitS < 1 {
		t.Errorf("oldest_wait_s = %f, want >= 1", got.Queue.OldestWaitS)
	}
}

// The probe must not be a load generator: it reads the semaphore counters and
// leaves them untouched.
func TestHandleReadyDoesNotTouchAdmission(t *testing.T) {
	readyTestSetup(t,
		`{"models":[{"name":"gemma4:12b","size":8000000000}]}`,
		`{"models":[{"name":"gemma4:12b","size_vram":8000000000}]}`,
		2, 100)

	beforeUsed, beforeWaiting := inferenceSlots.usedValue(), inferenceSlots.waiting()
	callReady(t, "/ready?model=gemma4:12b")
	afterUsed, afterWaiting := inferenceSlots.usedValue(), inferenceSlots.waiting()

	if beforeUsed != afterUsed || beforeWaiting != afterWaiting {
		t.Errorf("probe changed admission state: used %d->%d waiting %d->%d",
			beforeUsed, afterUsed, beforeWaiting, afterWaiting)
	}
}

func TestRouterServesTheReadyRoute(t *testing.T) {
	mux := newRouter()
	if _, pattern := mux.Handler(httptest.NewRequest("GET", "/ready", nil)); pattern != "/ready" {
		t.Errorf("/ready is served as %q — an unregistered route is a 404 to Control", pattern)
	}
}
