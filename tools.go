package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func guide(ctx context.Context, name string) (any, error) {
	b, _ := assets.ReadFile("assets/hermes.mjs")
	var rows [][]string
	if json.Unmarshal([]byte(strings.TrimPrefix(string(b), "window.HermesIndex=")), &rows) != nil {
		return nil, errors.New("Invalid index")
	}
	for _, row := range rows {
		if len(row) != 4 || row[0] != name {
			continue
		}
		path := strings.SplitN(row[2], "/blob/v1.0.8/", 2)[1]
		data, e := os.ReadFile(filepath.Join(envDir(), "hermes-agent-1.0.8", path))
		if e != nil {
			res, e := request(ctx, "https://raw.githubusercontent.com/NousResearch/hermes-agent/v1.0.8/"+path, nil, nil)
			if e != nil {
				return nil, e
			}
			defer res.Body.Close()
			data, e = io.ReadAll(io.LimitReader(res.Body, 300000))
			if e != nil {
				return nil, e
			}
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != row[3] {
			return nil, errors.New("Guide checksum mismatch")
		}
		return string(data), nil
	}
	return nil, errors.New("Unknown skill")
}

var frame = regexp.MustCompile(`^/(?:file|design|proto)/([a-zA-Z0-9]+)(?:/|$)`)
var nodeID = regexp.MustCompile(`^[0-9]+[:-][0-9]+$`)

func figma(ctx context.Context, link, token string) (any, error) {
	u, e := url.Parse(link)
	if e != nil || u.Scheme != "https" || (u.Host != "www.figma.com" && u.Host != "figma.com") || token == "" {
		return nil, errors.New("Enter a Figma token and frame link")
	}
	m := frame.FindStringSubmatch(u.Path)
	id := u.Query().Get("node-id")
	if len(m) < 2 || !nodeID.MatchString(id) {
		return nil, errors.New("Copy a link to a Figma frame with node-id")
	}
	id = strings.ReplaceAll(id, "-", ":")
	var data struct {
		Nodes map[string]struct{ Document obj }
	}
	if err := fetch(ctx, "https://api.figma.com/v1/files/"+m[1]+"/nodes?depth=4&ids="+url.QueryEscape(id), nil, map[string]string{"X-Figma-Token": token}, &data); err != nil {
		return nil, err
	}
	doc := data.Nodes[id].Document
	if doc == nil {
		return nil, errors.New("Frame unavailable")
	}
	var layers []obj
	var walk func(obj, int)
	walk = func(n obj, depth int) {
		if len(layers) >= 120 {
			return
		}
		out := obj{"depth": depth}
		for _, k := range strings.Fields("type name characters layoutMode absoluteBoundingBox style fills cornerRadius itemSpacing paddingLeft paddingTop paddingBottom paddingRight") {
			if v, ok := n[k]; ok {
				out[k] = v
			}
		}
		layers = append(layers, out)
		children, _ := n["children"].([]any)
		for _, c := range children {
			if child, ok := c.(obj); ok {
				walk(child, depth+1)
			}
		}
	}
	walk(doc, 0)
	return layers, nil
}
func searx(ctx context.Context, base, q string) ([]Source, error) {
	u, e := url.Parse(base)
	if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
		return nil, errors.New("Use HTTPS or a local SearXNG address")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/search"
	r := []rune(q)
	u.RawQuery = url.Values{"q": {string(r[:min(len(r), 200)])}, "format": {"json"}}.Encode()
	var v struct {
		Results []struct{ Title, URL, Content string }
	}
	if e = fetch(ctx, u.String(), nil, nil, &v); e != nil {
		return nil, e
	}
	var rows []Source
	for _, x := range v.Results {
		if strings.HasPrefix(x.URL, "https://") || strings.HasPrefix(x.URL, "http://") {
			rows = append(rows, Source{cleanText(x.Title), x.URL, cleanText(x.Content)})
		}
		if len(rows) == 8 {
			break
		}
	}
	return rows, nil
}
func toolsAPI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID, Name, Service, Dir, URL, Token, Query, Locale, Profile string
		Args, Result                                               obj
		Confirm                                                    bool
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&req) != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	ctx, c := context.WithTimeout(r.Context(), 120*time.Second)
	defer c()
	var result any = obj{}
	var e error
	exe, _ := os.Executable()
	switch r.URL.Path {
	case "/tools/search":
		if !req.Confirm {
			http.Error(w, "Search permission required", 400)
			return
		}
		result = firstSearch(ctx, req.Query, req.Locale, req.Name, req.URL, req.Profile)
	case "/tools/skills":
		result = skillState()
	case "/tools/prepare", "/tools/export", "/tools/remove":
		if !req.Confirm {
			http.Error(w, "Confirm first", 400)
			return
		}
		result, e = skillAction(ctx, strings.TrimPrefix(r.URL.Path, "/tools/"), req.Name, req.Query)
		if e == nil && r.URL.Path == "/tools/export" {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(result.([]byte))
			return
		}
	case "/tools/status":
		data, _ := os.ReadFile(codexPath())
		bridge.Lock()
		seen := bridge.seen
		bridge.Unlock()
		result = obj{"bundled": bundleDir() != "", "models": installedNames(snapshot()), "exe": exe, "config": codexPath(), "block": block(exe), "codex": fileExists(codexPath()) || binary("codex") != "" || binary("codex.cmd") != "", "configured": strings.Contains(string(data), block(exe)), "verified": seen, "uv": binary("uv") != "", "node": binary("node") != "", "helpers": fileExists(filepath.Join(homeTools(), "node", "node_modules", "@playwright", "mcp", "cli.js")), "hermes": fileExists(python()) && fileExists(filepath.Join(envDir(), "verified"))}
	case "/tools/pending", "/tools/claim", "/tools/reply":
		bridge.Lock()
		if t := bridge.pending; t != nil {
			switch r.URL.Path {
			case "/tools/pending":
				if !t.claimed {
					result = obj{"ID": t.ID, "Name": t.Name, "Args": t.Args}
				}
			case "/tools/claim":
				if !t.claimed && req.ID == t.ID {
					t.claimed = true
					result = obj{"ok": true}
				}
			case "/tools/reply":
				if t.claimed && req.ID == t.ID {
					select {
					case t.reply <- req.Result:
					default:
					}
				}
			}
		}
		bridge.Unlock()
	case "/tools/guide":
		result, e = guide(ctx, req.Name)
	case "/tools/disconnect":
		disconnect()
	default:
		if !req.Confirm {
			http.Error(w, "Confirm first", 400)
			return
		}
		switch r.URL.Path {
		case "/tools/provider":
			result, e = runProvider(ctx, req.Name, req.Query, req.Token, req.Service)
		case "/tools/codex":
			e = register(codexPath(), exe, req.Name == "remove")
		case "/tools/install":
			long, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
			defer cancel()
			e = setupTool(long, req.Name)
		case "/tools/managed":
			result, e = managedCall(ctx, req.Service, req.Dir, req.Name, req.Args)
		case "/tools/local":
			switch req.Name {
			case "figma_get_design":
				result, e = figma(ctx, req.Query, req.Token)
			case "ruang_search":
				if req.URL != "" {
					result, e = searx(ctx, req.URL, req.Query)
				} else {
					result = research(ctx, req.Query, "en", "")
				}
			case "ruang_papers":
				result = paperSources(ctx, req.Query)
			default:
				e = errors.New("Unknown tool")
			}
		default:
			http.NotFound(w, r)
			return
		}
	}
	if e != nil {
		http.Error(w, e.Error(), 409)
		return
	}
	json.NewEncoder(w).Encode(result)
}
