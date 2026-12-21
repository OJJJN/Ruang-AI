package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"ruang/compatibility"
	"time"
)

func command(c context.Context, p string, args ...string) *exec.Cmd {
	return exec.CommandContext(c, p, args...)
}
func readStats() Metrics    { return Metrics{8192, 7010, 7, 52, 45, 18} }
func engineMissing() bool   { return true }
func engineVersion() string { return "" }
func enginePath(bool, func(time.Duration)) (string, error) {
	return "", errors.New("Windows only")
}
func listIntegrations() []integrationTarget {
	home, _ := os.UserHomeDir()
	return integrationTargets(integrationPaths{
		ClaudeSettings: filepath.Join(home, ".claude", "settings.json"),
		CodexConfig:    filepath.Join(home, ".codex", "config.toml"),
		ExtensionsDir:  filepath.Join(home, ".vscode", "extensions"),
	})
}
func integrate(target string, install bool, model string) (string, error) {
	return "Demo only: on Windows this merges the Ruang AI model into your existing " + target +
		" configuration (with a backup, without changing your default model) or shows manual steps for tools whose settings cannot be written safely.", nil
}

func openUI() {
	if os.Getenv("RUANG_SIM") != "yes" {
		quit()
		return
	}
	mu.Lock()
	s.Ready[1] = true
	mu.Unlock()
	ln := api[7:]
	go http.ListenAndServe(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			a := snapshot()
			var m []modelFile
			for i, t := range tags {
				if a.Ready[i] {
					entry, _ := compatibility.Lookup(t)
					m = append(m, modelFile{Name: t, Size: entry.Bytes})
				}
			}
			json.NewEncoder(w).Encode(map[string]any{"models": m})
		case "/api/pull":
			time.Sleep(150 * time.Millisecond)
			fmt.Fprintln(w, `{"status":"success"}`)
		case "/api/chat":
			var req struct {
				Format string
				Think  bool
			}
			json.NewDecoder(r.Body).Decode(&req)
			if req.Think {
				fmt.Fprintln(w, `{"message":{"thinking":"Simulator test event."}}`)
				w.(http.Flusher).Flush()
				time.Sleep(200 * time.Millisecond)
			}
			if req.Format == "json" {
				fmt.Fprintln(w, `{"message":{"content":"{\"name\":\"echo\",\"args\":{}}"}}`)
				return
			}
			fmt.Fprintln(w, `{"message":{"content":"Sample reply from the local simulator."},"done":true,"eval_count":10,"eval_duration":200000000}`)
		case "/api/ps":
			fmt.Fprint(w, `{"models":[{"name":"test"}]}`)
		case "/api/generate":
			fmt.Fprint(w, "{}")
		case "/mcp":
			var p map[string]any
			json.NewDecoder(r.Body).Decode(&p)
			json.NewEncoder(w).Encode(map[string]any{"id": p["id"], "jsonrpc": "2.0", "result": map[string]any{"protocolVersion": "2025-06-18", "tools": []any{map[string]any{"name": "echo", "inputSchema": map[string]string{"type": "object"}}}, "content": []any{map[string]string{"text": "test-ok"}}}})
		}
	}))
	fmt.Println(api)
}
func freeRAM() int        { return 12000 }
func diskAt(string) int64 { return storageFree() }
func storageFree() int64  { return 70 << 30 }
func systemInfo() deviceInfo {
	return deviceInfo{CPU: "Simulated CPU", GPU: "Simulated GPU", DiskFree: storageFree(), TotalMiB: 16384, AvailableMiB: freeRAM()}
}

func launchInstaller(path string) error {
	return errors.New("In-app update installs on Windows only.")
}
