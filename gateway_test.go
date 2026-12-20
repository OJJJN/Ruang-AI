package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With a switch active, Anthropic requests for the local model tag
// are served locally and every other model is forwarded to the
// user's gateway with their original token, unchanged.
func TestGatewayForwardsNonLocalModelsUpstream(t *testing.T) {
	var upstreamModel, upstreamAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var data map[string]any
		json.Unmarshal(body, &data)
		upstreamModel, _ = data["model"].(string)
		upstreamAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_up","type":"message","model":"`+upstreamModel+`"}`)
	}))
	defer upstream.Close()

	// Local model is served by the (mock) Ollama endpoint.
	origAPI, origKey, origSnap := api, key, upstreamSnapshotPath
	defer func() { api, key, upstreamSnapshotPath = origAPI, origKey, origSnap }()
	key = "ruang-test-key"
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), tags[0]) {
			t.Errorf("local request should carry %s: %s", tags[0], body)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_local","type":"message","model":"`+tags[0]+`"}`)
	}))
	defer ollama.Close()
	api = ollama.URL
	// Mark the local model ready and loaded.
	mu.Lock()
	oldState := s
	s.Ready[0] = true
	s.Loaded = 0
	mu.Unlock()
	defer func() { mu.Lock(); s = oldState; mu.Unlock() }()

	dir := t.TempDir()
	upstreamSnapshotPath = filepath.Join(dir, "ruang-ai-switch-backup.json")
	snap, _ := json.Marshal(switchSnapshot{
		Files:    map[string]map[string]*string{},
		Upstream: &upstreamGateway{BaseURL: upstream.URL, Token: "garuda-token"},
	})
	if err := os.WriteFile(upstreamSnapshotPath, snap, 0600); err != nil {
		t.Fatal(err)
	}
	// httptest upstream is http on loopback: allowed.
	post := func(model string) string {
		req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(
			`{"model":"`+model+`","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		gateway(rec, req)
		if rec.Code != 200 {
			t.Fatalf("model %s: status %d body %s", model, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	if body := post("Garuda-Smart"); !strings.Contains(body, "msg_up") {
		t.Fatalf("Garuda model should be forwarded upstream: %s", body)
	}
	if upstreamModel != "Garuda-Smart" || upstreamAuth != "Bearer garuda-token" {
		t.Fatalf("upstream saw model=%q auth=%q", upstreamModel, upstreamAuth)
	}
	if body := post(tags[0]); !strings.Contains(body, "msg_local") {
		t.Fatalf("local model %s should be served locally: %s", tags[0], body)
	}
	// Without the Ruang AI token nothing is forwarded.
	req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"Garuda-Smart","messages":[]}`))
	rec := httptest.NewRecorder()
	gateway(rec, req)
	if rec.Code != 401 {
		t.Fatalf("unauthenticated request: status %d", rec.Code)
	}
}
