package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	URL, Token, Name, Voice, Text, Code, Verifier, ID, Secret string
	Args                                                      map[string]any
}

var external = &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func request(ctx context.Context, u string, body any, headers map[string]string) (*http.Response, error) {
	var in io.Reader
	method := "GET"
	kind := "application/json"
	if body != nil {
		method = "POST"
		if v, ok := body.(url.Values); ok {
			kind = "application/x-www-form-urlencoded"
			in = strings.NewReader(v.Encode())
		} else {
			b, _ := json.Marshal(body)
			in = strings.NewReader(string(b))
		}
	}
	r, e := http.NewRequestWithContext(ctx, method, u, in)
	if e != nil {
		return nil, e
	}
	r.Header.Set("Content-Type", kind)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	res, e := external.Do(r)
	if e != nil {
		return nil, errors.New("Could not connect. Check your network and the service address.")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		res.Body.Close()
		return nil, fmt.Errorf("Service returned HTTP %d. Check access, permissions or quota.", res.StatusCode)
	}
	return res, nil
}
func fetch(ctx context.Context, u string, b any, h map[string]string, v any) error {
	res, e := request(ctx, u, b, h)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	return json.NewDecoder(io.LimitReader(res.Body, 4000000)).Decode(v)
}
func mcp(ctx context.Context, c Config) (any, error) {
	u, e := url.Parse(c.URL)
	if e != nil || u.User != nil || u.Hostname() == "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
		return nil, errors.New("Use HTTPS or a localhost HTTP URL.")
	}
	h := map[string]string{"Accept": "application/json, text/event-stream"}
	if c.Token != "" {
		h["Authorization"] = "Bearer " + c.Token
	}
	rpc := func(id int, method string, params any) (map[string]any, error) {
		payload := map[string]any{"jsonrpc": "2.0", "method": method}
		if id > 0 {
			payload["id"] = id
		}
		if params != nil {
			payload["params"] = params
		}
		res, e := request(ctx, c.URL, payload, h)
		if e != nil {
			return nil, e
		}
		defer res.Body.Close()
		if z := res.Header.Get("Mcp-Session-Id"); z != "" {
			h["Mcp-Session-Id"] = z
		}
		if id == 0 {
			return nil, nil
		}
		var v struct {
			ID     int
			Result map[string]any
			Error  *struct{ Message string }
		}
		body := io.LimitReader(res.Body, 4000000)
		if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
			scan := bufio.NewScanner(body)
			scan.Buffer(make([]byte, 8192), 4000000)
			for scan.Scan() {
				if strings.HasPrefix(scan.Text(), "data:") && json.Unmarshal([]byte(scan.Text()[5:]), &v) == nil && v.ID == id {
					break
				}
			}
		} else if e = json.NewDecoder(body).Decode(&v); e != nil {
			return nil, e
		}
		if v.Error != nil {
			return nil, errors.New(v.Error.Message)
		}
		if v.ID != id || v.Result == nil {
			return nil, errors.New("Invalid MCP response.")
		}
		return v.Result, nil
	}
	init, e := rpc(1, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "RuangAI", "version": "0.1"}})
	if e != nil {
		return nil, e
	}
	h["MCP-Protocol-Version"], _ = init["protocolVersion"].(string)
	if _, e = rpc(0, "notifications/initialized", nil); e != nil {
		return nil, e
	}
	if c.Name == "" {
		return rpc(2, "tools/list", map[string]any{})
	}
	return rpc(2, "tools/call", map[string]any{"name": c.Name, "arguments": c.Args})
}
func plugin(w http.ResponseWriter, r *http.Request) {
	var c Config
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000)).Decode(&c) != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	ctx := r.Context()
	var result any
	var e error
	switch r.URL.Path {
	case "/plugin/registry":
		result, e = registry(ctx, c.Text)
	case "/plugin/papers":
		result, e = papers(ctx, c.Text)
	case "/plugin/mcp":
		result, e = mcp(ctx, c)
	case "/plugin/voices":
		e = fetch(ctx, "https://api.elevenlabs.io/v2/voices?page_size=50", nil, map[string]string{"xi-api-key": c.Token}, &result)
	case "/plugin/speak":
		if !regexp.MustCompile("^[A-Za-z0-9_-]{1,90}$").MatchString(c.Voice) || c.Text == "" {
			http.Error(w, "Choose a voice and enter text.", 400)
			return
		}
		var res *http.Response
		res, e = request(ctx, "https://api.elevenlabs.io/v1/text-to-speech/"+c.Voice, map[string]string{"text": c.Text, "model_id": "eleven_multilingual_v2"}, map[string]string{"xi-api-key": c.Token})
		if e == nil {
			defer res.Body.Close()
			w.Header().Set("Content-Type", "audio/mpeg")
			io.Copy(w, io.LimitReader(res.Body, 32000000))
			return
		}
	case "/plugin/google":
		state := random()
		v := random()
		digest := sha256.Sum256([]byte(v))
		challenge := base64.RawURLEncoding.EncodeToString(digest[:])
		link := "https://accounts.google.com/o/oauth2/v2/auth?" + url.Values{"client_id": {c.ID}, "redirect_uri": {"http://" + addr + "/oauth"}, "scope": {"https://www.googleapis.com/auth/gmail.readonly"}, "response_type": {"code"}, "state": {state}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}}.Encode()
		result = map[string]string{"link": link, "state": state, "verifier": v}
	case "/plugin/token":
		var a struct {
			Access string `json:"access_token"`
		}
		e = fetch(ctx, "https://oauth2.googleapis.com/token", url.Values{"client_id": {c.ID}, "client_secret": {c.Secret}, "code": {c.Code}, "code_verifier": {c.Verifier}, "redirect_uri": {"http://" + addr + "/oauth"}, "grant_type": {"authorization_code"}}, nil, &a)
		result = map[string]string{"token": a.Access}
	case "/plugin/mail":
		const base = "https://gmail.googleapis.com/gmail/v1/users/me/messages"
		h := map[string]string{"Authorization": "Bearer " + c.Token}
		var list struct{ Messages []struct{ ID string } }
		e = fetch(ctx, base+"?maxResults=5&q="+url.QueryEscape("in:inbox "+c.Text), nil, h, &list)
		var lines []string
		if e == nil {
			for _, item := range list.Messages {
				var m struct {
					Snippet string
					Payload struct {
						Headers []struct{ Name, Value string }
					}
				}
				e = fetch(ctx, base+"/"+url.PathEscape(item.ID)+"?format=metadata&metadataHeaders=Subject&metadataHeaders=From", nil, h, &m)
				if e != nil {
					break
				}
				var t string
				for _, p := range m.Payload.Headers {
					t += p.Name + ": " + p.Value + "\n"
				}
				lines = append(lines, t+cleanText(m.Snippet))
			}
		}
		result = map[string]string{"text": strings.Join(lines, "\n\n")}
	default:
		http.NotFound(w, r)
		return
	}
	if e != nil {
		http.Error(w, e.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func registry(ctx context.Context, q string) (any, error) {
	var data struct {
		Servers []struct {
			Server struct {
				Name, Description string
				Remotes           []struct{ Type, URL string }
			}
		}
	}
	u := "https://registry.modelcontextprotocol.io/v0.1/servers?limit=100&version=latest"
	if q != "" {
		u += "&search=" + url.QueryEscape(q)
	}
	if e := fetch(ctx, u, nil, nil, &data); e != nil {
		return nil, e
	}
	out := []Source{}
	seen := map[string]bool{}
	for _, x := range data.Servers {
		for _, r := range x.Server.Remotes {
			if r.Type == "streamable-http" && strings.HasPrefix(r.URL, "https://") && !strings.Contains(r.URL, "{") && !seen[r.URL] {
				out = append(out, Source{x.Server.Name, r.URL, x.Server.Description})
				seen[r.URL] = true
			}
		}
	}
	return out, nil
}
func papers(ctx context.Context, q string) (any, error) {
	var data struct {
		Message struct {
			Items []struct {
				Title                    []string
				DOI, Abstract, Publisher string
				Published                struct {
					Dates [][]int `json:"date-parts"`
				}
			}
		}
	}
	if e := fetch(ctx, "https://api.crossref.org/works?rows=5&query.bibliographic="+url.QueryEscape(q), nil, map[string]string{"User-Agent": "RuangAI/0.1 (desktop bibliographic search)"}, &data); e != nil {
		return nil, e
	}
	var out []string
	for _, x := range data.Message.Items {
		year := ""
		if len(x.Published.Dates) > 0 && len(x.Published.Dates[0]) > 0 {
			year = strconv.Itoa(x.Published.Dates[0][0])
		}
		out = append(out, strings.Join(x.Title, " ")+" ("+year+") — "+x.Publisher+"\nhttps://doi.org/"+x.DOI+"\n"+cleanText(x.Abstract))
	}
	return map[string]string{"text": strings.Join(out, "\n\n")}, nil
}
