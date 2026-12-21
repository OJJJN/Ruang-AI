package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestAuditCoverage(t *testing.T) {
	b, _ := assets.ReadFile("assets/hermes.mjs")
	var rows [][]string
	if json.Unmarshal([]byte(strings.TrimPrefix(string(b), "window.HermesIndex=")), &rows) != nil || len(rows) != 185 {
		t.Fatal("index")
	}
	for _, row := range rows {
		a, exists := audit[row[0]]
		if !exists || a[0] == "" || a[2] == "" || (a[0] == "Export") != (a[1] != "") {
			t.Error(row[0])
		}
	}
	if len(skillState()) != 13 {
		t.Fatal("missing export")
	}
}
func TestRejectUnknownPack(t *testing.T) {
	for _, name := range []string{"../../fake", "my-custom-skill", "apple-notes", "github", "pyfiglet"} {
		if _, e := skillAction(context.Background(), "prepare", name, ""); e == nil {
			t.Fatal(name)
		}
	}
}
func TestSkillBusy(t *testing.T) {
	gen.Lock()
	defer gen.Unlock()
	if _, e := skillAction(context.Background(), "prepare", "pdf", ""); e == nil {
		t.Fatal("installation during generation")
	}
}
