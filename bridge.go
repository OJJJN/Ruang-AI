package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type obj = map[string]any

func installed(t string, a State) bool {
	for i, v := range tags {
		if t == v && a.Ready[i] {
			return true
		}
	}
	for _, v := range a.Local {
		if t == v.Name && validLocal(v) {
			return true
		}
	}
	return false
}
func alias(t string) string {
	if t == tags[0] {
		return t
	}
	return "ruang-local-" + base64.RawURLEncoding.EncodeToString([]byte(t))
}
func unalias(t string) string {
	if !strings.HasPrefix(t, "ruang-local-") {
		return tags[0]
	}
	v, _ := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(t, "ruang-local-"))
	return string(v)
}
func labelFor(model string) string {
	if unalias(model) == tags[0] {
		return ruangModelName
	}
	return "Ruang AI · " + unalias(model) + " (local)"
}
func codexPath() string {
	dir := os.Getenv("CODEX_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".codex")
	}
	return filepath.Join(dir, "config.toml")
}
func block(exe string) string {
	b, _ := json.Marshal(exe)
	return "\n# Ruang AI MCP\n[mcp_servers.ruang_ai]\ncommand = " + string(b) + "\nargs = [\"--mcp\"]\ntool_timeout_sec = 105\n"
}
func register(path, exe string, remove bool) error {
	if !vslock.TryLock() {
		return errors.New("Configuration busy")
	}
	defer vslock.Unlock()
	data, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	s := string(data)
	entry := block(exe)
	if strings.Contains(s, entry) {
		if !remove {
			return nil
		}
		s = strings.Replace(s, entry, "", 1)
	} else if remove {
		return errors.New("No matching entry")
	} else if strings.Contains(s, "ruang_ai") {
		return errors.New("Existing custom entry left untouched")
	} else {
		s += entry
	}
	if e == nil {
		if _, err := backupFile(path); err != nil {
			return err
		}
	}
	return writeFileAtomic(path, []byte(s))
}

type ticket struct {
	ID, Name string
	Args     obj
	claimed  bool
	reply    chan obj
}

var bridge struct {
	sync.Mutex
	pending *ticket
	seen    bool
}

func relayHTTP(w http.ResponseWriter, r *http.Request) {
	if key == "" || r.Method != "POST" || r.Header.Get("Origin") != "" || r.Header.Get("Authorization") != "Bearer "+key {
		http.Error(w, "Unauthorized", 401)
		return
	}
	var t ticket
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64000)).Decode(&t) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	bridge.Lock()
	if t.Name == "ruang_status" {
		bridge.seen = true
		bridge.Unlock()
		json.NewEncoder(w).Encode(content("Ruang AI desktop connected", false))
		return
	}
	if bridge.pending != nil {
		bridge.Unlock()
		http.Error(w, "Busy", 409)
		return
	}
	t.ID = random()
	t.reply = make(chan obj, 1)
	bridge.pending = &t
	bridge.Unlock()
	defer func() { bridge.Lock(); bridge.pending = nil; bridge.Unlock() }()
	select {
	case result := <-t.reply:
		json.NewEncoder(w).Encode(result)
	case <-r.Context().Done():
	case <-time.After(90 * time.Second):
		http.Error(w, "Timeout", 408)
	}
}
func content(s string, b bool) obj {
	return obj{"content": []obj{{"type": "text", "text": s}}, "isError": b}
}

var specs = map[string][]string{
	"ruang_status":     {"Check desktop connection"},
	"ruang_search":     {"Research a web query", "query"},
	"ruang_papers":     {"Find academic papers", "query"},
	"figma_get_design": {"Read Figma frame by link with node-id", "url"},
	"ruang_tools":      {"List tools of the selected desktop plugin"},
	"ruang_call":       {"Invoke selected plugin with approval", "name", "arguments"}}

func relayCall(name string, args obj) obj {
	if specs[name] == nil {
		return content("Unknown tool", true)
	}
	b, _ := json.Marshal(ticket{Name: name, Args: args})
	ctx, c := context.WithTimeout(context.Background(), 95*time.Second)
	defer c()
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://"+addr+"/bridge", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+key)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return content("Open Ruang AI first", true)
	}
	defer res.Body.Close()
	var out obj
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&out) != nil {
		return content("Desktop unavailable, busy or timed out", true)
	}
	return out
}
func serveMCP(in io.Reader, out io.Writer) {
	scan := bufio.NewScanner(in)
	scan.Buffer(nil, 1<<20)
	for scan.Scan() {
		var req struct {
			ID     any
			Method string
			Params struct {
				Name, ProtocolVersion string
				Arguments             obj
			}
		}
		if json.Unmarshal(scan.Bytes(), &req) != nil || req.ID == nil {
			continue
		}
		reply := obj{"jsonrpc": "2.0", "id": req.ID}
		switch req.Method {
		case "initialize":
			v := req.Params.ProtocolVersion
			switch v {
			case "2024-11-05", "2025-03-26", "2025-11-25":
			default:
				v = "2025-06-18"
			}
			reply["result"] = obj{"protocolVersion": v, "capabilities": obj{"tools": obj{}}, "serverInfo": obj{"name": "ruang-ai", "version": "0.4.0-beta.1"}}
		case "ping":
			reply["result"] = obj{}
		case "tools/list":
			var list []obj
			for name, s := range specs {
				p := obj{}
				for _, k := range s[1:] {
					kind := "string"
					if k == "arguments" {
						kind = "object"
					}
					p[k] = obj{"type": kind}
				}
				list = append(list, obj{"name": name, "description": s[0], "inputSchema": obj{"type": "object", "properties": p, "required": s[1:]}})
			}
			reply["result"] = obj{"tools": list}
		case "tools/call":
			reply["result"] = relayCall(req.Params.Name, req.Params.Arguments)
		default:
			reply["error"] = obj{"code": -32601, "message": "Unknown method"}
		}
		json.NewEncoder(out).Encode(reply)
	}
}
func installedNames(a State) []string {
	names := []string{}
	seen := map[string]bool{}
	for i, t := range tags {
		if a.Ready[i] {
			names = append(names, t)
			seen[t] = true
		}
	}
	for _, t := range a.Local {
		if !seen[t.Name] && validLocal(t) {
			names = append(names, t.Name)
		}
	}
	return names
}
