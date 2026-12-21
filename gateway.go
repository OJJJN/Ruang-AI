package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

func random() string { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

// Stable across restarts so merged VS Code / gateway configs keep working.
var key = persistedGatewayKey()
var vslock sync.Mutex

// gateway serves the local Anthropic Messages and OpenAI-compatible
// endpoints that coding-tool integrations point at, and requires the
// gateway token. Requests for the local model are served by the
// Qwen 3.5 4B starter model through Ollama. When Claude Code was
// switched from the user's own gateway, Anthropic requests for any
// other model are forwarded to that gateway unchanged (see
// upstream.go), so their existing models keep answering exactly as
// before while the Ruang AI row runs locally.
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
		models := []obj{}
		for _, name := range installedNames(snapshot()) {
			models = append(models, obj{"id": alias(name), "object": "model", "owned_by": "ruang-ai"})
		}
		json.NewEncoder(w).Encode(obj{"object": "list", "data": models})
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
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32000000))
	if err != nil {
		fail(400, "Invalid request")
		return
	}
	var data map[string]any
	if json.Unmarshal(raw, &data) != nil || data == nil {
		fail(400, "Invalid request")
		return
	}
	// Anthropic requests for a model that is not the local one go to
	// the user's own gateway, byte for byte, when a switch is active.
	if strings.HasPrefix(r.URL.Path, "/v1/messages") {
		if model, _ := data["model"].(string); model != tags[0] && !strings.HasPrefix(model, "ruang-local-") {
			if up := loadUpstreamGateway(); up != nil {
				forwardUpstream(w, r, raw, up)
				return
			}
		}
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
	model, _ := data["model"].(string)
	selected := unalias(model)
	if !installed(selected, a) {
		fail(503, "Install the selected local model first")
		return
	}
	if activeTag(a) != selected {
		if e := unload(); e != nil {
			fail(503, e.Error())
			return
		}
	}
	mu.Lock()
	s.Busy = true
	s.Loaded = len(tags)
	for i, t := range tags {
		if t == selected {
			s.Loaded = i
		}
	}
	s.Extra = selected
	mu.Unlock()
	defer func() { mu.Lock(); s.Busy = false; mu.Unlock() }()
	data["model"] = selected
	// Fields Ollama's compatibility endpoints reject or ignore; the
	// Responses API here is stateless, so clients must resend history
	// (Codex and VS Code do when previous_response_id is absent).
	for _, field := range []string{"thinking", "output_config", "context_management",
		"previous_response_id", "conversation", "store", "truncation"} {
		delete(data, field)
	}
	// Apply the budget only to local Anthropic requests.
	if r.URL.Path == "/v1/messages" {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		meta, err := call(ctx, "show", map[string]any{"model": selected})
		if err != nil {
			cancel()
			fail(503, "Unable to determine local model context: "+err.Error())
			return
		}
		var info struct {
			ModelInfo map[string]any `json:"model_info"`
			Parameters string `json:"parameters"`
		}
		err = json.NewDecoder(meta.Body).Decode(&info)
		meta.Body.Close()
		cancel()
		if err != nil {
			fail(502, "Invalid local model metadata")
			return
		}
		// The managed engine defaults to 32K. A model's explicit num_ctx
		// may override it; the architecture limit is always an upper bound.
		window := 32768
		for _, line := range strings.Split(info.Parameters, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[0] == "num_ctx" {
				if n, e := strconv.Atoi(fields[1]); e == nil && n > 0 && n < window {
					window = n
				}
			}
		}
		for name, value := range info.ModelInfo {
			if strings.HasSuffix(name, ".context_length") {
				if n, ok := value.(float64); ok && n > 0 && n < float64(window) {
					window = int(n)
				}
			}
		}
		input, _ := json.Marshal(data)
		// Conservative estimate, not a tokenizer. Reserve room for templates.
		budget := window - (len(input)/2 + 512)
		if budget <= 0 {
			fail(400, "Local model context is full; shorten the conversation or select a larger context")
			return
		}
		if n, ok := data["max_tokens"].(float64); !ok || n > float64(budget) {
			data["max_tokens"] = budget
		}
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

// forwardUpstream proxies one Anthropic request to the user's own
// gateway with their original token, streaming the response back.
func forwardUpstream(w http.ResponseWriter, r *http.Request, raw []byte, up *upstreamGateway) {
	req, err := http.NewRequestWithContext(r.Context(), "POST", up.BaseURL+r.URL.Path, bytes.NewReader(raw))
	if err != nil {
		http.Error(w, "Bad upstream gateway", 502)
		return
	}
	for _, name := range []string{"Content-Type", "anthropic-version", "anthropic-beta", "User-Agent", "x-app"} {
		if value := r.Header.Get(name); value != "" {
			req.Header.Set(name, value)
		}
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if up.Token != "" {
		req.Header.Set("Authorization", "Bearer "+up.Token)
		req.Header.Set("x-api-key", up.Token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(502)
		json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{
			"type":    "api_error",
			"message": "Ruang AI could not reach your gateway at " + up.BaseURL + ": " + err.Error(),
		}})
		return
	}
	defer res.Body.Close()
	for name, values := range res.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(res.StatusCode)
	buf := make([]byte, 16384)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}
		if err != nil {
			return
		}
	}
}
