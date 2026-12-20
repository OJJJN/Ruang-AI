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
	if r.URL.Path == "/v1/messages" || r.URL.Path == "/v1/messages/count_tokens" {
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
	if r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-Ruang") != "1" || r.Header.Get("Origin") != "http://"+addr {
		http.Error(w, "Origin", 403)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/plugin/") {
		plugin(w, r)
		return
	}
	switch r.URL.Path {
	case "/compatibility":
		checkFit(w, r)
	case "/vs":
		if !snapshot().Ready[0] {
			http.Error(w, "Set up Qwen 4B first.", 409)
			return
		}
		if !vslock.TryLock() {
			http.Error(w, "Preparing VS Code.", 409)
			return
		}
		defer vslock.Unlock()
		if e := launchVS(); e != nil {
			http.Error(w, e.Error(), 500)
		}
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
