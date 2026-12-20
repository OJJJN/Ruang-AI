package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

func random() string { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

// Stable across restarts so merged VS Code / gateway configs keep working.
var key = persistedGatewayKey()
var vslock sync.Mutex

// gateway serves the local Anthropic Messages and OpenAI-compatible
// endpoints that coding-tool integrations point at. Every request is
// served by the Qwen 3.5 4B starter model through Ollama, whatever
// model name the client asked for, and requires the gateway token.
func gateway(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" || (r.Header.Get("Authorization") != "Bearer "+key && r.Header.Get("x-api-key") != key) {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if r.URL.Path == "/v1/models" {
		if r.Method != "GET" {
			http.Error(w, "Method", 405)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []map[string]any{
			{"id": tags[0], "object": "model", "owned_by": "ruang-ai"},
		}})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method", 405)
		return
	}
	fail := func(code int, msg string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{"type": "api_error", "message": msg}})
	}
	var data map[string]any
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4000000)).Decode(&data) != nil || data == nil {
		fail(400, "Invalid request")
		return
	}
	if strings.HasSuffix(r.URL.Path, "count_tokens") {
		b, _ := json.Marshal(data)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"input_tokens":%d}`, len(b)/3+1)
		return
	}
	gen.Lock()
	defer gen.Unlock()
	if r.Context().Err() != nil {
		return
	}
	a := snapshot()
	if !a.Ready[0] {
		fail(503, "Set up Qwen 4B first")
		return
	}
	if a.Loaded != 0 {
		if e := unload(); e != nil {
			fail(503, e.Error())
			return
		}
	}
	mu.Lock()
	s.Busy = true
	s.Loaded = 0
	mu.Unlock()
	defer func() { mu.Lock(); s.Busy = false; mu.Unlock() }()
	data["model"] = tags[0]
	// Fields Ollama's compatibility endpoints reject or ignore; the
	// Responses API here is stateless, so clients must resend history
	// (Codex and VS Code do when previous_response_id is absent).
	for _, field := range []string{"thinking", "output_config", "context_management",
		"previous_response_id", "conversation", "store", "truncation"} {
		delete(data, field)
	}
	b, _ := json.Marshal(data)
	req, _ := http.NewRequestWithContext(r.Context(), "POST", api+r.URL.Path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("x-api-key", "ollama")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		fail(502, e.Error())
		return
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.WriteHeader(res.StatusCode)
	buf := make([]byte, 16384)
	for {
		n, e := res.Body.Read(buf)
		if n > 0 {
			if _, err := w.Write(buf[:n]); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
		if e != nil {
			return
		}
	}
}
