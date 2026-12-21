package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuideSet(t *testing.T) {
	if os.Getenv("CHECK_GUIDES") != "yes" {
		t.Skip()
	}
	b, _ := assets.ReadFile("assets/hermes.mjs")
	var rows [][]string
	json.Unmarshal([]byte(strings.TrimPrefix(string(b), "window.HermesIndex=")), &rows)
	if len(rows) != 185 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		x, e := guide(context.Background(), row[0])
		if e != nil || len(x.(string)) > 80000 {
			t.Fatal(row[0], e)
		}
	}
}
func TestBridge(t *testing.T) {
	var out bytes.Buffer
	serveMCP(strings.NewReader(`{"id":1,"method":"tools/list"}`), &out)
	if !strings.Contains(out.String(), "figma_get_design") {
		t.Fatal(out.String())
	}
	p := filepath.Join(t.TempDir(), "config.toml")
	orig := "model = \"existing\"\n"
	os.WriteFile(p, []byte(orig), 0600)
	for _, remove := range []bool{false, false, true} {
		if e := register(p, "app.exe", remove); e != nil {
			t.Fatal(e)
		}
	}
	b, _ := os.ReadFile(p)
	if string(b) != orig {
		t.Fatal(string(b))
	}
}
func TestLateSource(t *testing.T) {
	if !strings.Contains(excerpt(strings.Repeat("好", 1130)+"matching text", []string{"matching"}), "matching") {
		t.Fatal()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "sample" {
			t.Error("wrong query")
		}
		w.Write([]byte(`{"results":[{"title":"test","url":"https://example.org","content":"sample"}]}`))
	}))
	defer srv.Close()
	rows, e := searx(context.Background(), srv.URL, "sample")
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
}
func TestCodingAlias(t *testing.T) {
	for _, s := range append([]string{"local/test:v1"}, tags...) {
		if unalias(alias(s)) != s {
			t.Fatal(s)
		}
	}
}
func TestOptional(t *testing.T) {
	if os.Getenv("CHECK_OPTIONAL") != "yes" {
		t.Skip()
	}
	ctx := context.Background()
	for _, n := range []string{"helpers", "hermes"} {
		if e := setupTool(ctx, n); e != nil {
			t.Fatal(e)
		}
	}
	defer disconnect()
	for _, service := range []string{"Browser", "MarkItDown", "Serena"} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "sample.py"), []byte("print(42)"), 0600)
		v, e := managedCall(ctx, service, dir, "", obj{})
		if e != nil {
			t.Error(service, e)
			continue
		}
		t.Log(service, len(v["tools"].([]any)))
		if service == "MarkItDown" {
			path := filepath.Join(dir, "source.txt")
			if err := os.WriteFile(path, []byte("sample text conversion"), 0600); err != nil {
				t.Fatal(err)
			}
			uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
			result, e := managedCall(ctx, service, dir, "convert_to_markdown", obj{"uri": uri})
			b, _ := json.Marshal(result)
			if e != nil || !bytes.Contains(b, []byte("sample text conversion")) {
				t.Error("Conversion failed", e, string(b))
			}
		}
	}
}

type frameHTTP struct{ t *testing.T }

func (f frameHTTP) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "api.figma.com" || r.URL.Query().Get("ids") != "4:7" || r.Header.Get("X-Figma-Token") != "fixture" {
		f.t.Fatal(r.URL)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"nodes":{"4:7":{"document":{"name":"Hero","children":[{"type":"TEXT","characters":"Title"}]}}}}`))}, nil
}
func TestFigmaRead(t *testing.T) {
	old := external
	external = &http.Client{Transport: frameHTTP{t}}
	defer func() { external = old }()
	v, e := figma(context.Background(), "https://www.figma.com/design/abc/title?node-id=4-7", "fixture")
	if e != nil || v.([]obj)[1]["characters"] != "Title" {
		t.Fatal(v, e)
	}
	if _, e = figma(context.Background(), "https://example.org/design/abc/title?node-id=4-7", "fixture"); e == nil {
		t.Fatal()
	}
}
func TestThinkingOptIn(t *testing.T) {
	old := api
	defer func() { api = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"message":{"thinking":"test event","content":"answer"},"done":true}`)
	}))
	defer srv.Close()
	api = srv.URL
	for _, on := range []bool{true, false} {
		var thought, answer string
		_, _, _, e := streamChat(context.Background(), obj{"think": on}, func(v any) { x := v.(map[string]string); thought += x["thinking"]; answer += x["text"] })
		if e != nil || (thought != "") != on || answer != "answer" {
			t.Fatal(on, thought, answer, e)
		}
	}
}
