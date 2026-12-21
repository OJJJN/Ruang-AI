package main

// Local HTTP server and request routing.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; media-src blob:; script-src 'self' 'unsafe-inline'; worker-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != addr {
		http.Error(w, "Host", 403)
		return
	}
	if r.URL.Path == "/v1/messages" || r.URL.Path == "/v1/messages/count_tokens" || r.URL.Path == "/v1/chat/completions" || r.URL.Path == "/v1/responses" || r.URL.Path == "/v1/models" {
		gateway(w, r)
		return
	}
	if r.URL.Path == "/favicon.ico" || r.URL.Path == "/assets/ruang.ico" {
		b, _ := assets.ReadFile("assets/ruang.ico")
		w.Header().Set("Content-Type", "image/x-icon")
		w.Write(b)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		b, e := assets.ReadFile(strings.TrimPrefix(r.URL.Path, "/"))
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(b)
		return
	}
	if r.URL.Path == "/oauth" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		fmt.Fprint(w, `<script>if(window.opener){window.opener.postMessage(location.search,location.origin);window.close()}</script>Return to Ruang AI. If this window stays open, paste the full URL in the Gmail confirmation field.`)
		return
	}
	if r.URL.Path == "/version" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"version": appVersion})
		return
	}
	if r.URL.Path == "/bridge" {
		relayHTTP(w, r)
		return
	}
	if r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-Ruang") != "1" || r.Header.Get("Origin") != "http://"+addr {
		http.Error(w, "Origin", 403)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/tools/") {
		toolsAPI(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/plugin/") {
		plugin(w, r)
		return
	}
	switch r.URL.Path {
	case "/update/check", "/update/install":
		updateAPIHandler(w, r)
	case "/compatibility":
		checkFit(w, r)
	case "/integrations":
		json.NewEncoder(w).Encode(listIntegrations())
	case "/vs", "/integrate":

		var req struct {
			Model   string
			Target  string
			Install bool
		}
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req)
		if req.Target == "" {
			req.Target = "claude"
		}
		if !vslock.TryLock() {
			http.Error(w, "Preparing integration.", 409)
			return
		}
		defer vslock.Unlock()
		model := tags[0]
		if req.Model != "" {
			model = req.Model
		}
		if req.Target != "claude-restore" && !installed(model, snapshot()) {
			http.Error(w, "Choose an installed model first.", 409)
			return
		}
		summary, e := integrate(req.Target, req.Install, alias(model))
		if e != nil {
			http.Error(w, strings.TrimSpace(summary+" "+e.Error()), 500)
			return
		}
		fmt.Fprint(w, summary)
	case "/catalog", "/local", "/download":
		modelsAPI(w, r)
	case "/office":
		extractOffice(w, r)
	case "/plan":
		plan(w, r)
	case "/state":
		json.NewEncoder(w).Encode(snapshot())
	case "/setup":
		setupAPI(w, r)
	case "/device":
		json.NewEncoder(w).Encode(inspectPC(snapshot()))
	case "/chat":
		chat(w, r)
	case "/release", "/exit":
		if !gen.TryLock() {
			http.Error(w, "Stop the current response first.", 409)
			return
		}
		defer gen.Unlock()
		if e := unload(); e != nil {
			http.Error(w, e.Error(), 500)
		}
		if r.URL.Path == "/exit" {
			time.AfterFunc(300*time.Millisecond, quit)
		}
	default:
		http.NotFound(w, r)
	}
}
