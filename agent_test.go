package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestAgentPlan(t *testing.T) {
	if len(agentLibrary) != 31 {
		t.Fatal(len(agentLibrary))
	}
	if got := validPlan([]string{"shell", "arxiv", "papers", "meeting-action-items", "meeting-action-items", "weekly-review-planning", "draft"}, 2); !reflect.DeepEqual(got, []string{"meeting-action-items", "weekly-review-planning"}) {
		t.Fatal(got)
	}
	if got := validPlan([]string{"unknown"}, 1); got[0] != "draft" {
		t.Fatal(got)
	}
	for _, k := range []string{"weekly-review-planning", "document-to-action-items", "meeting-action-items", "one-three-one-rule", "social-media-content-calendar"} {
		if len(agentLibrary[k].Body) < 500 {
			t.Fatal(k)
		}
	}
}
func TestAgentPressure(t *testing.T) {
	a := State{Loaded: -1, Metrics: Metrics{Total: 8192, Free: 7100, CPU: 25, GPU: 10}}
	if !budget(a, tags[0], "eco", 11000) || budget(a, tags[3], "balanced", 11000) {
		t.Fatal("cold fit")
	}
	a.Loaded = 0
	a.GPU = 76
	if budget(a, tags[0], "eco", 11000) || !budget(a, tags[0], "balanced", 11000) || budget(a, tags[0], "balanced", 1500) {
		t.Fatal("threshold")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(guardAgent(ctx, "eco", tags[0], func(any) {}), context.Canceled) {
		t.Fatal("not cancelled")
	}
}
func TestAgentPasses(t *testing.T) {
	orig, old := api, s
	defer func() { api = orig; s = old }()
	// Use a controlled memory reading so this also runs on busy CI machines.
	oldRAM := agentRAM
	agentRAM = func() int { return 12000 }
	defer func() { agentRAM = oldRAM }()
	s = State{Loaded: 0, Metrics: Metrics{Total: 8192, Free: 3500, CPU: 25, GPU: 10}}
	var calls int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model, Format string
			Messages      []Msg
		}
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil || req.Model != tags[0] || r.URL.Path != "/api/chat" {
			t.Error("unexpected request")
		}
		calls++
		text := ""
		switch calls {
		case 1:
			if req.Format != "json" {
				t.Error("missing plan")
			}
			text = `{"goal":"Plan the follow-up","steps":[{"id":"meeting-action-items","title":"Extract actions","detail":"Owners and deadlines"},{"id":"weekly-review-planning","title":"Plan the week","detail":"Order the work"}]}`
		case 2:
			if !strings.Contains(req.Messages[len(req.Messages)-1].Content, "Separate evidence types") {
				t.Error("missing Hermes instructions")
			}
			text = "Draft step one"
		case 3:
			if !strings.Contains(req.Messages[len(req.Messages)-1].Content, "Draft step one") {
				t.Error("lost draft")
			}
			text = "Draft step two"
		}
		json.NewEncoder(w).Encode(map[string]any{"message": Msg{Role: "assistant", Content: text}})
	}))
	defer ts.Close()
	api = ts.URL
	var events []string
	opts := map[string]any{}
	msgs := []Msg{{Role: "user", Content: "Plan follow up for this meeting"}}
	got, e := agentRun(context.Background(), Input{Profile: "balanced", Messages: msgs}, tags[0], msgs, opts, func(v any) { events = append(events, fmt.Sprint(v)) })
	joined := strings.Join(events, " ")
	if e != nil || !strings.Contains(joined, "Extract actions") || !strings.Contains(joined, "Review & revise") || !strings.Contains(got[len(got)-1].Content, "Draft step two") || opts["num_ctx"] != 8192 {
		t.Fatal(events, e)
	}
	if _, e := agentRun(context.Background(), Input{Steps: []string{"meeting-action-items", "weekly-review-planning"}, Profile: "eco"}, tags[0], msgs, opts, func(any) {}); e == nil {
		t.Fatal("eco step cap")
	}
}
