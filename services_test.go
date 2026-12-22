package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type adapterMock struct{ t *testing.T }

func (m adapterMock) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "127.0.0.1:6806" && r.URL.Host != "127.0.0.1:8188" && r.URL.Scheme != "https" {
		m.t.Fatal(r.URL)
	}
	data := `{"test":"example","token":"secret-test","code":0,"result":1}`
	switch r.URL.Host {
	case "api.hyperliquid.xyz":
		data = `{"BTC":"1234"}`
	case "api.github.com":
		data = `{"full_name":"test/repository","ignored":"secret-test"}`
	case "www.reddit.com":
		data = `{"data":{"children":[{"data":{"title":"Example"}}]}}`
	case "api.giphy.com":
		data = `{"data":[{"title":"Example","url":"https://example.org"}]}`
	case "api.twilio.com":
		data = `{"incoming_phone_numbers":[{"phone_number":"test"}]}`
	case "graph.microsoft.com":
		data = `{"value":[{"subject":"Test","onlineMeetingProvider":"teamsForBusiness"}]}`
	case "www.alphavantage.co":
		data = `{"Global Quote":{"price":"12"}}`
	case "api.openai.com":
		if r.URL.Path == "/v1/images/generations" {
			data = `{"data":[{"b64_json":"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aG9sAAAAASUVORK5CYII="}]}`
		}
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
}
func TestExternalRoutes(t *testing.T) {
	b, _ := assets.ReadFile("assets/routes.mjs")
	routes := map[string][4]string{}
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("window.SkillRoutes=")), &routes) != nil || len(routes) != 112 {
		t.Fatal("Expected 112 routes")
	}
	old := external
	external = &http.Client{Transport: adapterMock{t}}
	defer func() { external = old }()
	for name, row := range routes {
		if audit[name][0] != row[0] || row[2] == "" {
			t.Fatal(name)
		}
		switch row[1] {
		case "lookup", "consult", "image", "comfy":
			key := row[3]
			if key == "" {
				key = name
			}
			q := "example"
			model := "example"
			switch key {
			case "github":
				q = "OJJJN/Ruang-AI"
			case "evm":
				q = "0x" + strings.Repeat("0", 40)
			case "solana":
				q = strings.Repeat("1", 32)
			case "box":
				q = "0"
			case "hyperliquid":
				q = "BTC"
			case "image":
				model = "gpt-image-1"
			case "canvas":
				model = "school.instructure.com"
			case "shop":
				model = "test.myshopify.com"
			case "telephony":
				model = "AC" + strings.Repeat("0", 32)
			}
			result, e := runProvider(context.Background(), key, q, "secret-test", model)
			if e != nil {
				t.Fatal(name, e)
			}
			v, _ := json.Marshal(result)
			if bytes.Contains(v, []byte("secret-test")) {
				t.Fatal("Secret in response", name)
			}
		case "code", "imports", "html", "markdown", "javascript", "drawing", "agent", "hermes", "web", "mail", "manual", "har", "extract", "feed", "frames", "markup", "eml", "mcp", "modal", "docker":
		default:
			t.Fatal("Missing route", name)
		}
	}
}
func TestRejectUnexpectedProvider(t *testing.T) {
	for _, name := range []string{"canvas", "shop", "untrusted", "github", "telephony", "image"} {
		if _, e := providerRequest(name, "../invalid", "secret", "example.com"); e == nil {
			t.Fatal(name)
		}
	}
	if _, e := providerRequest("box", "0", "", ""); e == nil {
		t.Fatal("expected login")
	}
}
func TestPublicLookup(t *testing.T) {
	if os.Getenv("CHECK_PUBLIC") != "yes" {
		t.Skip()
	}
	for n, q := range map[string]string{"maps": "Jakarta", "github": "OJJJN/Ruang-AI", "fitness-nutrition": "apple", "polymarket": "weather", "reddit-reading": "golang", "hyperliquid": "BTC", "evm": "0x0000000000000000000000000000000000000000", "solana": "11111111111111111111111111111111"} {
		ctx, c := context.WithTimeout(context.Background(), 15*time.Second)
		v, e := runProvider(ctx, n, q, "", "")
		c()
		if e != nil {
			t.Error(n, e)
			continue
		}
		t.Log(n, clipAgent(v.(obj)["text"].(string), 100))
	}
}
