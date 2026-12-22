package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type serviceRequest struct {
	URL     string
	Body    any
	Headers map[string]string
}

func providerRequest(name, q, token, model string) (serviceRequest, error) {
	q = strings.TrimSpace(q)
	r := serviceRequest{Headers: map[string]string{"Accept": "application/json"}}
	fail := func(msg string) (serviceRequest, error) { return serviceRequest{}, errors.New(msg) }
	if len(q) == 0 || len(q) > 8000 || len(token) > 8192 || strings.ContainsAny(token, "\r\n") {
		return fail("Invalid request")
	}
	esc := url.QueryEscape(q)
	bearer := func() {
		if token != "" {
			r.Headers["Authorization"] = "Bearer " + token
		}
	}
	switch name {
	case "comfyui":
		r.URL = "http://127.0.0.1:8188/prompt"
	case "github":
		repo := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSuffix(q, "/"), "https://github.com/"), ".git")
		if !regexp.MustCompile(`^[a-zA-Z0-9_-]+/[a-zA-Z0-9_.-]+$`).MatchString(repo) || strings.Contains(repo, "/..") || strings.HasSuffix(repo, "/.") {
			return fail("Enter owner/repository")
		}
		r.URL = "https://api.github.com/repos/" + repo
		bearer()
	case "maps":
		r.URL = "https://geocoding-api.open-meteo.com/v1/search?count=5&name=" + esc
	case "hyperliquid":
		r.URL = "https://api.hyperliquid.xyz/info"
		r.Body = obj{"type": "allMids"}
	case "polymarket":
		r.URL = "https://gamma-api.polymarket.com/public-search?limit_per_type=5&q=" + esc
	case "solana":
		if !regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`).MatchString(q) {
			return fail("Enter a public Solana address")
		}
		r.URL = "https://api.mainnet-beta.solana.com"
		r.Body = obj{"jsonrpc": "2.0", "id": 1, "method": "getBalance", "params": []string{q}}
	case "evm":
		if !regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`).MatchString(q) {
			return fail("Enter a public Ethereum address")
		}
		r.URL = "https://ethereum-rpc.publicnode.com"
		r.Body = obj{"jsonrpc": "2.0", "id": 1, "method": "eth_getBalance", "params": []string{q, "latest"}}
	case "fitness-nutrition":
		if token == "" {
			token = "DEMO_KEY"
		}
		r.URL = "https://api.nal.usda.gov/fdc/v1/foods/search?pageSize=5&query=" + esc
		r.Headers["X-Api-Key"] = token
	case "reddit-reading":
		if !regexp.MustCompile(`^[a-zA-Z0-9_]{2,32}$`).MatchString(q) {
			return fail("Enter a subreddit name without r/")
		}
		r.URL = "https://www.reddit.com/r/" + q + "/hot.json?limit=5&raw_json=1"
		r.Headers["User-Agent"] = "windows:RuangAI:" + appVersion + ""
	default:
		if token == "" {
			return fail("Enter the service API key in Plugins")
		}
		switch name {
		case "gif-search":
			r.URL = "https://api.giphy.com/v1/gifs/search?limit=5&rating=g&api_key=" + url.QueryEscape(token) + "&q=" + esc
		case "siyuan":
			r.URL = "http://127.0.0.1:6806/api/search/fullTextSearchBlock"
			r.Headers["Authorization"] = "Token " + token
			r.Body = obj{"query": q}
		case "telephony":
			if !regexp.MustCompile(`^AC[0-9a-fA-F]{32}$`).MatchString(model) {
				return fail("Enter the Twilio Account SID")
			}
			r.URL = "https://api.twilio.com/2010-04-01/Accounts/" + model + "/IncomingPhoneNumbers.json?PageSize=10"
			r.Headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(model+":"+token))
		case "shop":
			if !regexp.MustCompile(`^[a-z0-9-]+\.myshopify\.com$`).MatchString(model) {
				return fail("Enter the store.myshopify.com hostname")
			}
			r.URL = "https://" + model + "/admin/api/2026-07/graphql.json"
			r.Headers["X-Shopify-Access-Token"] = token
			r.Body = obj{"query": `query Products($query:String!){ products(first:10,query:$query){nodes{title handle status}} }`, "variables": obj{"query": q}}
		case "teams-meeting-pipeline":
			now := time.Now().UTC()
			r.URL = "https://graph.microsoft.com/v1.0/me/calendarView?" + url.Values{"startDateTime": {now.Format(time.RFC3339)}, "endDateTime": {now.AddDate(0, 0, 7).Format(time.RFC3339)}, "$select": {"subject,start,end,isOnlineMeeting,onlineMeetingProvider"}, "$top": {"50"}}.Encode()
			bearer()
		case "box":
			if !regexp.MustCompile(`^[0-9]{1,24}$`).MatchString(q) {
				return fail("Enter a folder ID or 0 for the root folder")
			}
			r.URL = "https://api.box.com/2.0/folders/" + q + "/items?limit=30"
			bearer()
		case "agentmail":
			r.URL = "https://api.agentmail.to/v0/inboxes?limit=20"
			bearer()
		case "youtube-content":
			r.URL = "https://www.googleapis.com/youtube/v3/search?part=snippet&type=video&maxResults=5&q=" + esc
			r.Headers["X-Goog-Api-Key"] = token
		case "stocks":
			r.URL = "https://www.alphavantage.co/query?function=GLOBAL_QUOTE&symbol=" + esc + "&apikey=" + url.QueryEscape(token)
		case "parallel-cli":
			r.URL = "https://api.parallel.ai/v1/search"
			r.Headers["x-api-key"] = token
			r.Body = obj{"search_queries": []string{q}, "advanced_settings": obj{"max_results": 5}}
		case "canvas":
			if !regexp.MustCompile(`^[a-z0-9-]+\.instructure\.com$`).MatchString(model) {
				return fail("Enter the school hostname, for example school.instructure.com")
			}
			r.URL = "https://" + model + "/api/v1/courses?enrollment_state=active&per_page=20"
			bearer()
		case "codex", "claude-code", "grok", "opencode":
			if !regexp.MustCompile(`^[a-zA-Z0-9._:/-]{1,128}$`).MatchString(model) {
				return fail("Enter the model ID from your account")
			}
			r.URL = map[string]string{"codex": "https://api.openai.com/v1/responses", "claude-code": "https://api.anthropic.com/v1/messages", "grok": "https://api.x.ai/v1/responses", "opencode": "https://openrouter.ai/api/v1/chat/completions"}[name]
			r.Body = obj{"model": model, "input": q, "max_output_tokens": 1500, "store": false}
			if name == "claude-code" || name == "opencode" {
				r.Body = obj{"model": model, "messages": []obj{{"role": "user", "content": q}}, "max_tokens": 1500}
			}
			if name == "claude-code" {
				r.Headers["x-api-key"] = token
				r.Headers["anthropic-version"] = "2023-06-01"
			} else {
				bearer()
			}
		case "image":
			if !regexp.MustCompile(`^gpt-image-[a-z0-9.\-]{1,64}$`).MatchString(model) {
				return fail("Enter your image model ID")
			}
			r.URL = "https://api.openai.com/v1/images/generations"
			bearer()
			r.Body = obj{"prompt": q, "model": model, "n": 1, "size": "1024x1024"}
		default:
			return fail("Unsupported service")
		}
	}
	return r, nil
}
func runProvider(ctx context.Context, name, q, token, model string) (any, error) {
	if name == "docker" || name == "modal" {
		if !serviceSlot.TryLock() {
			return nil, errors.New("Another tool is busy")
		}
		defer serviceSlot.Unlock()
		path := binary(name)
		if path == "" {
			return nil, errors.New("Install and sign in to " + name + " first")
		}
		args := []string{"app", "list", "--json"}
		if name == "docker" {
			args = []string{"ps", "--format", "{{.Names}} {{.Image}} {{.Status}}"}
		}
		child, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		b, err := command(child, path, args...).Output()
		if err != nil {
			return nil, errors.New("Check local service and login")
		}
		return obj{"text": clipAgent(string(b), 5000)}, nil
	}
	r, e := providerRequest(name, q, token, model)
	if e != nil {
		return nil, e
	}
	if !serviceSlot.TryLock() {
		return nil, errors.New("Another service request is running")
	}
	defer serviceSlot.Unlock()
	if name == "image" {
		if freeRAM() < 1024 {
			return nil, errors.New("Free at least 1 GiB of memory before creating images")
		}
		ctx2, c := context.WithTimeout(ctx, 110*time.Second)
		defer c()
		ctx = ctx2
	}
	res, e := request(ctx, r.URL, r.Body, r.Headers)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if name == "image" {
		var image struct {
			Data []struct {
				Value string `json:"b64_json"`
			}
		}
		if json.NewDecoder(io.LimitReader(res.Body, 20<<20)).Decode(&image) != nil || len(image.Data) == 0 {
			return nil, errors.New("No image returned")
		}
		b, e := base64.StdEncoding.DecodeString(image.Data[0].Value)
		if e != nil || !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
			return nil, errors.New("Invalid PNG response")
		}
		return obj{"png": image.Data[0].Value}, nil
	}
	var data any
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&data) != nil {
		return nil, errors.New("Invalid or oversized service response")
	}
	m, _ := data.(map[string]any)
	for _, k := range []string{"errors", "error", "Error Message", "Note", "Information"} {
		if m[k] != nil {
			return nil, errors.New("Service declined the request. Check input, account access and quota.")
		}
	}
	switch name {
	case "hyperliquid":
		symbol := strings.ToUpper(strings.TrimSpace(q))
		if m[symbol] == nil {
			return nil, errors.New("Unknown market symbol")
		}
		data = obj{symbol: m[symbol], "source": "Hyperliquid mid price"}
	case "github":
		summary := obj{}
		for _, k := range strings.Fields("full_name description html_url default_branch language pushed_at stargazers_count forks_count open_issues_count archived license topics") {
			summary[k] = m[k]
		}
		data = summary
	case "stocks":
		if v, ok := m["Global Quote"].(map[string]any); !ok || len(v) == 0 {
			return nil, errors.New("No quote available")
		}
	case "siyuan":
		if m["code"] != float64(0) {
			return nil, errors.New("SiYuan refused the query")
		}
	case "gif-search", "telephony", "teams-meeting-pipeline":
		key := "data"
		if name == "telephony" {
			key = "incoming_phone_numbers"
		} else if name == "teams-meeting-pipeline" {
			key = "value"
		}
		items, _ := m[key].([]any)
		out := []obj{}
		for _, v := range items {
			x, _ := v.(map[string]any)
			switch name {
			case "gif-search":
				out = append(out, obj{"title": x["title"], "url": x["url"]})
			case "telephony":
				out = append(out, obj{"label": x["friendly_name"], "number": x["phone_number"]})
			default:
				if x["onlineMeetingProvider"] == "teamsForBusiness" {
					out = append(out, x)
				}
			}
		}
		data = out
	case "reddit-reading":
		d, _ := m["data"].(map[string]any)
		items, _ := d["children"].([]any)
		posts := []obj{}
		for _, x := range items {
			a, _ := x.(map[string]any)
			p, _ := a["data"].(map[string]any)
			posts = append(posts, obj{"title": p["title"], "url": p["url"], "score": p["score"]})
		}
		data = posts
	}
	b, _ := json.Marshal(data)
	s := string(b)
	if token != "" {
		s = strings.ReplaceAll(s, token, "[redacted]")
		s = strings.ReplaceAll(s, url.QueryEscape(token), "[redacted]")
	}
	if s == "null" || s == "{}" || s == "[]" {
		return nil, fmt.Errorf("No results for %s", name)
	}
	return obj{"text": clipAgent(s, 7500)}, nil
}

var serviceSlot sync.Mutex
