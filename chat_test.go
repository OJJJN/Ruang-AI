package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestModelIdentity(t *testing.T) {
	qwen := modelIdentity(3, tags[3])
	for _, want := range []string{"Ruang AI", "Qwen 3.5 9B", "running locally", "Never claim to be Gemini"} {
		if !strings.Contains(qwen, want) {
			t.Fatalf("Qwen identity missing %q: %s", want, qwen)
		}
	}
	gemma := modelIdentity(4, tags[4])
	if !strings.Contains(gemma, "Gemma 4 E2B") || !strings.Contains(gemma, "Google (Gemma family)") {
		t.Fatal(gemma)
	}
	custom := modelIdentity(5, "llama3.2:3b")
	if !strings.Contains(custom, "llama3.2:3b") || !strings.Contains(custom, "Ruang AI") {
		t.Fatal(custom)
	}
}

func TestStreamChatEmptyAndText(t *testing.T) {
	orig := api
	defer func() { api = orig }()
	replies := []string{
		`{"message":{"role":"assistant","content":""},"done":true,"eval_count":1,"eval_duration":1000000000}` + "\n",
		`{"message":{"role":"assistant","content":"Hello **there**"},"done":false}` + "\n" +
			`{"message":{"role":"assistant","content":""},"done":true,"eval_count":10,"eval_duration":1000000000}` + "\n",
	}
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, replies[i])
		i++
	}))
	defer srv.Close()
	api = srv.URL
	var got []string
	send := func(v any) {
		if m, ok := v.(map[string]string); ok {
			got = append(got, m["text"])
		}
	}
	sent, _, _, err := streamChat(context.Background(), map[string]any{}, send)
	if err != nil || sent {
		t.Fatalf("empty stream: sent=%v err=%v", sent, err)
	}
	sent, speed, _, err := streamChat(context.Background(), map[string]any{}, send)
	if err != nil || !sent || speed != 10 || strings.Join(got, "") != "Hello **there**" {
		t.Fatalf("text stream: sent=%v speed=%v got=%q err=%v", sent, speed, got, err)
	}
}

func TestValidImages(t *testing.T) {
	png := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8Xw8AAwMCAO+ip1sAAAAASUVORK5CYII="
	if validImages([]string{png}) != nil {
		t.Fatal("png rejected")
	}
	if validImages([]string{"aGVsbG8gd29ybGQ="}) == nil {
		t.Fatal("non-image accepted")
	}
	if validImages([]string{png, png, png, png, png}) == nil {
		t.Fatal("too many accepted")
	}
}
