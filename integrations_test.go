package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixtureTransport struct{}

func (fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	x := ""
	switch r.URL.Hostname() {
	case "ollama.com":
		x = `<a href="/library/test:3b">test 2GB</a><a href="/library/test:cloud">1GB</a>`
	case "id.wikipedia.org":
		x = `{"query":{"search":[{"title":"Test data","pageid":25}]}}`
	case "api.crossref.org":
		x = `{"message":{"items":[{"title":["Artikel"],"DOI":"test"}]}}`
	case "registry.modelcontextprotocol.io":
		x = `{"servers":[{"server":{"name":"sample","remotes":[{"type":"streamable-http","url":"https://example.org"}]}}]}`
	case "oauth2.googleapis.com":
		x = `{"access_token":"sample-token"}`
	case "gmail.googleapis.com":
		if r.Header.Get("Authorization") == "Bearer sample-token" {
			x = `{"messages":[{"id":"123"}]}`
			if strings.HasSuffix(r.URL.Path, "/123") {
				x = `{"snippet":"inbox sample"}`
			}
		}
	case "api.elevenlabs.io":
		if r.Header.Get("xi-api-key") == "sample-token" {
			x = `{"voices":[{"name":"Demo"}]}`
			if strings.Contains(r.URL.Path, "speech") {
				x = "audio sample"
			}
		}
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(x)), Header: make(http.Header)}, nil
}
func TestOfflineConnectors(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = fixtureTransport{}
	defer func() { http.DefaultTransport = orig }()
	for path, want := range map[string]string{"google": "gmail.readonly", "token": "sample-token", "mail": "inbox sample", "voices": "Demo", "speak": "audio sample", "papers": "Artikel", "registry": "example.org"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			plugin(w, httptest.NewRequest("POST", "/plugin/"+path, strings.NewReader(`{"ID":"sample","Text":"test","Token":"sample-token","Voice":"test"}`)))
			if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	ctx := context.Background()
	if a := search(ctx, "test"); len(a) != 1 || a[0].Title != "Test data" {
		t.Fatal(a)
	}
	if a, e := catalogPage(ctx, "test", ""); e != nil || len(a) != 1 || a[0]["name"] != "test:3b" {
		t.Fatal(a, e)
	}
}
