package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

//go:embed runtime/lookup.py
var lookupScript string

type webResult struct {
	Sources  []Source
	Provider string
}

var searchSlot sync.Mutex

// The Go supervisor owns the wall-clock deadline for the single Python worker.
func ddgs(ctx context.Context, q string, limit int) []Source {
	if !fileExists(python()) || !fileExists(envDir()+"/verified") {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := command(ctx, python(), "-I", "-B", "-c", pyStart("core")+lookupScript)
	b, _ := json.Marshal(obj{"query": q, "limit": limit})
	cmd.Stdin = strings.NewReader(string(b))
	out, e := cmd.Output()
	if e != nil || len(out) > 1<<20 {
		return nil
	}
	var hits []struct{ Title, URL, Description string }
	if json.Unmarshal(out, &hits) != nil {
		return nil
	}
	var rows []Source
	for _, h := range hits {
		rows = append(rows, Source{cleanText(h.Title), h.URL, cleanText(h.Description)})
	}
	return rows
}

func firstSearch(ctx context.Context, q, locale, mode, base, profile string) webResult {
	if !searchSlot.TryLock() {
		return webResult{Provider: "Search busy"}
	}
	defer searchSlot.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	rs := []rune(strings.TrimSpace(q))
	if len(rs) == 0 {
		return webResult{}
	}
	q = string(rs[:min(200, len(rs))])
	limit := 5
	switch profile {
	case "eco":
		limit = 3
	case "performance":
		limit = 8
	}
	var rows []Source
	provider := "Hermes · DDGS"
	switch {
	case mode == "papers" || mode == "arxiv":
		provider = map[string]string{"papers": "Crossref", "arxiv": "arXiv"}[mode]
		rows = research(ctx, q, locale, mode)
	case base != "":
		// Never forward a custom provider's query to a public fallback.
		provider = "SearXNG"
		rows, _ = searx(ctx, base, q)
		rows = rankSources(q, rows)
	default:
		rows = rankSources(q, ddgs(ctx, q, limit))
		if len(rows) == 0 && ctx.Err() == nil {
			provider = "Built-in fallback"
			rows = research(ctx, q, locale, mode)
		} else if profile != "eco" && len(rows) > 0 {
			rows = enrichSources(ctx, q, rows)
		}
	}
	return webResult{rows[:min(limit, len(rows))], provider}
}
