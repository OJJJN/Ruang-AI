package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFirstSearch(t *testing.T) {
	query := make(chan string, 2)
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query <- r.URL.Query().Get("q")
		w.Write([]byte(`{"results":[{"title":"Python","url":"https://python.org/","content":"Python docs"}]}`))
	}))
	defer local.Close()
	call := func(confirm bool) *httptest.ResponseRecorder {
		payload, _ := json.Marshal(obj{"Confirm": confirm, "URL": local.URL, "Query": "Python", "Profile": "eco"})
		rec := httptest.NewRecorder()
		toolsAPI(rec, httptest.NewRequest("POST", "/tools/search", strings.NewReader(string(payload))))
		return rec
	}
	if call(false).Code != 400 || len(query) != 0 {
		t.Fatal("No permission")
	}
	w := call(true)
	var result webResult
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Provider != "SearXNG" || len(result.Sources) != 1 || len(query) != 1 || <-query != "Python" {
		t.Fatal(w.Body.String())
	}
	if got := firstSearch(context.Background(), "Python", "en", "", "http://invalid.invalid", "balanced"); got.Provider != "SearXNG" || len(got.Sources) > 0 {
		t.Fatal("Custom queries must stay private")
	}
}
