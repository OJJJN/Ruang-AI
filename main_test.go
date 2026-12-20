package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoute(t *testing.T) {
	a := State{Metrics: Metrics{8192, 6800, 3, 45, 32, 10}, Loaded: -1}
	for i := range a.Ready {
		a.Ready[i] = true
	}
	for _, v := range []struct {
		mode, q string
		want    int
	}{{"auto", "hai", 0}, {"auto", "review code", 3}, {"eco", "debug", 0}, {"2", "hai", 2}, {"code", "abc", 1}, {"4", "abc", 4}} {
		n, _ := route(v.mode, v.q, a)
		if n != v.want {
			t.Fatal(v)
		}
	}
	a.Free = 900
	if n, _ := route("auto", "debug", a); n != 0 {
		t.Fatal(n)
	}
}
func TestProxy(t *testing.T) {
	orig := api
	defer func() { api = orig }()
	s.Ready[0] = true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		json.NewDecoder(r.Body).Decode(&p)
		if p["model"] != tags[0] || r.Header.Get("Authorization") != "" || r.URL.Path != "/v1/messages" {
			t.Error("bad forward")
		}
		fmt.Fprint(w, "data: ok")
	}))
	defer srv.Close()
	api = srv.URL
	for _, auth := range []bool{false, true} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://"+addr+"/v1/messages", strings.NewReader(`{"model":"claude","messages":[]}`))
		if auth {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		handler(w, r)
		if auth && w.Body.String() != "data: ok" || !auth && w.Code != 401 {
			t.Fatal(w.Code, w.Body)
		}
	}
}
func TestOrigin(t *testing.T) {
	r := httptest.NewRequest("POST", "http://"+addr+"/setup", nil)
	r.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	handler(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestLevels(t *testing.T) {
	a := State{Metrics: Metrics{Total: 8192, Free: 6800, RAM: 40}, Loaded: -1, Local: []modelFile{{Name: "custom:3b", Size: 2300000000}, {Name: "tool:7b", Size: 4300000000}}}
	a.Ready[0] = true
	a.Ready[3] = true
	in := Input{Mode: "auto", Mapping: [3]string{"custom:3b", "tool:7b", tags[3]}}
	for q, want := range map[string]string{"halo": "custom:3b", "Tulis kode SQL": "tool:7b", "debug fungsi": tags[3]} {
		_, got, _ := choose(in, q, a)
		if got != want {
			t.Fatal(q, got, want)
		}
	}
	a.RAM = 92
	_, m, _ := choose(in, "halo", a)
	if m != tags[0] {
		t.Fatal(m)
	}
	in.Model = "bad:cloud"
	in.Mode = "fast"
	if n, _, _ := choose(in, "halo", a); n != -1 {
		t.Fatal("Nonlocal model allowed")
	}
}
