package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type researchFixture struct{}

func (researchFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	var s string
	switch r.URL.Hostname() {
	case "html.duckduckgo.com":
		s = `<a href="https://sample.test/main" class="result__a">Local GPU</a><a class="result__snippet">Local GPU details</a>`
	case "fr.wikipedia.org":
		s = `{"query":{"search":[{"title":"GPU","pageid":42,"snippet":"GPU"}]}}`
	case "export.arxiv.org":
		s = `<feed><entry><id>http://arxiv.org/abs/1706.03762v1</id><title>Attention</title><summary>Transformer</summary></entry></feed>`
	case "api.crossref.org":
		s = `{"message":{"items":[{"title":["GPU scheduling"],"DOI":"10.1234/gpu","abstract":"Test","published":{"date-parts":[[2025]]}}]}}`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(s)), Header: http.Header{}}, nil
}
func TestResearch(t *testing.T) {
	orig := http.DefaultTransport
	http.DefaultTransport = researchFixture{}
	defer func() { http.DefaultTransport = orig }()
	if language("en-US") != "en" || language("fr-FR") != "fr" || language("bad.example") != "en" {
		t.Fatal("locale")
	}
	if pre := research(context.Background(), "Attention", "en", "arxiv"); len(pre) != 1 || pre[0].Link != "https://arxiv.org/abs/1706.03762v1" {
		t.Fatal(pre)
	}
	a := research(context.Background(), "GPU", "fr-FR", "grounded-citations")
	if len(a) != 2 {
		t.Fatal(a)
	}
	b := research(context.Background(), "GPU", "fr", "papers")
	if len(b) != 1 || b[0].Link != "https://doi.org/10.1234/gpu" {
		t.Fatal(b)
	}
	r := rankSources("database", []Source{{"a", "https://one.test/x?utm_source=ad", ""}, {"a", "https://one.test/x", ""}, {"database", "https://two.test/", ""}, {"x", "javascript:bad", ""}, {"b", "https://one.test/y", ""}, {"c", "https://one.test/z", ""}})
	if len(r) != 1 || r[0].Title != "database" {
		t.Fatal(r)
	}
}
func TestCompatibilityAPI(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "http://"+addr+"/compatibility", strings.NewReader(`{"Tags":["qwen3.5:4b-q4_K_M","missing"],"Profile":"eco","Context":4096}`))
	r.Header.Set("Origin", "http://"+addr)
	r.Header.Set("X-Ruang", "1")
	handler(w, r)
	var d struct {
		Fits map[string]struct {
			NeedMiB int
			Status  string
		}
	}
	if json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Fits["missing"].Status != "unknown" || d.Fits["qwen3.5:4b-q4_K_M"].NeedMiB < 3400 {
		t.Fatal(w.Body)
	}
}

func TestCanonicalPaper(t *testing.T) {
	a := rankSources("attention", []Source{{"Attention", "https://arxiv.org/pdf/1706.03762.pdf", ""}, {"Attention", "https://arxiv.org/abs/1706.03762", ""}})
	if len(a) != 1 {
		t.Fatal(a)
	}
}

func TestPersonSearchRelevance(t *testing.T) {
	rows := []Source{
		{"Budaya keselamatan pasien di Klinik Pratama", "https://one.test/a", "Pratama clinic safety"},
		{"Yusuf, Sir Mohamad", "https://en.wikipedia.org/wiki/Yusuf", "Indian landowner"},
		{"Indonesia at the Asian Games", "https://two.test/b", "Muhamad Asrul Alam and Khaerulloh Akmal Ahdan"},
		{"Mohamad Fauzan Akmal Pratama", "https://github.com/OJJJN", "Mohamad Fauzan Akmal Pratama builds Ruang AI"},
	}
	got := rankSources("who is mohamad fauzan akmal pratama", rows)
	if len(got) != 1 || got[0].Link != "https://github.com/OJJJN" {
		t.Fatal(got)
	}
	if v := queryVariants("who is mohamad fauzan akmal pratama"); len(v) < 2 || v[0] != "\"mohamad fauzan akmal pratama\"" {
		t.Fatal(v)
	}
	if academicIntent("who is mohamad fauzan akmal pratama") || !academicIntent("papers about GPU scheduling") {
		t.Fatal("academic gate")
	}
}
