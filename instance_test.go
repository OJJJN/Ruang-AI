package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// A running older version (beta 5 banner bug: the new binary opened
// the old server's UI) must be asked to exit so the new version
// takes over the port. The same version and foreign servers are
// left alone.
func TestTakeOverOldInstance(t *testing.T) {
	var exits atomic.Int32
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"version":"0.3.0-beta.5"}`)
		case "/exit":
			exits.Add(1)
			w.WriteHeader(http.StatusOK)
		default:
			fmt.Fprint(w, "Ruang AI")
		}
	}))
	defer old.Close()
	if !takeOverOldInstance(old.URL) || exits.Load() != 1 {
		t.Fatalf("old version not asked to exit: exits=%d", exits.Load())
	}

	// Pre-/version server (beta 3/4): recognised by its UI, still
	// asked to exit through /exit.
	exits.Store(0)
	ancient := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/exit" {
			exits.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		fmt.Fprint(w, "<title>Ruang AI</title>")
	}))
	defer ancient.Close()
	if !takeOverOldInstance(ancient.URL) || exits.Load() != 1 {
		t.Fatalf("pre-version server not asked to exit: exits=%d", exits.Load())
	}

	// Same version: just open the UI, never restart it.
	exits.Store(0)
	same := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/exit" {
			exits.Add(1)
		}
		fmt.Fprintf(w, `{"version":%q}`, appVersion)
	}))
	defer same.Close()
	if takeOverOldInstance(same.URL) || exits.Load() != 0 {
		t.Fatal("same version must be left running")
	}

	// Foreign program on the port: never touched.
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/exit" {
			exits.Add(1)
		}
		fmt.Fprint(w, "some other app")
	}))
	defer foreign.Close()
	if takeOverOldInstance(foreign.URL) || exits.Load() != 0 {
		t.Fatal("foreign server must be left alone")
	}
}

// Ethan's exact split setup: gateway and Aria slot live in the
// VS Code settings env list, Claude settings carry the aliases.
// First run adds the modelPicker row; second run must say the row
// is already listed (not the old pre-beta-5 banner) and keep the
// gateway and slot untouched.
func TestMergeClaudeEthanSplitConfig(t *testing.T) {
	dir := t.TempDir()
	vscode := filepath.Join(dir, "Code", "User", "settings.json")
	claude := filepath.Join(dir, ".claude", "settings.json")
	writeFixture(t, vscode, `{"claudeCode.environmentVariables":[`+
		`{"name":"ANTHROPIC_BASE_URL","value":"https://router.mfauzanap.my.id/v1"},`+
		`{"name":"ANTHROPIC_AUTH_TOKEN","value":"garuda-token"},`+
		`{"name":"ANTHROPIC_CUSTOM_MODEL_OPTION","value":"aria/deepseek-v4.1-flash:fast"}]}`)
	writeFixture(t, claude, `{"env":{"ANTHROPIC_DEFAULT_OPUS_MODEL":"Garuda-Ultra","ANTHROPIC_DEFAULT_SONNET_MODEL":"Garuda-Smart","ANTHROPIC_DEFAULT_HAIKU_MODEL":"GLM-5.3-Flash"}}`)

	result, err := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed {
		t.Fatalf("modelPicker row should be added: %+v", result)
	}
	claudeContent := readFile(t, claude)
	for _, want := range []string{`"modelPicker"`, tags[0], ruangModelName, "Garuda-Ultra", "Garuda-Smart"} {
		if !strings.Contains(claudeContent, want) {
			t.Fatalf("claude settings missing %q: %s", want, claudeContent)
		}
	}
	vscodeContent := readFile(t, vscode)
	for _, want := range []string{"https://router.mfauzanap.my.id/v1", "aria/deepseek-v4.1-flash:fast"} {
		if !strings.Contains(vscodeContent, want) {
			t.Fatalf("vscode settings lost %q: %s", want, vscodeContent)
		}
	}
	if strings.Contains(claudeContent+vscodeContent, testToken) {
		t.Fatal("token must not be written while Ethan's gateway is in charge")
	}

	second, err := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if second.Changed {
		t.Fatalf("second run not idempotent: %+v", second)
	}
	summary := second.summary()
	for _, want := range []string{"already in the Claude Code model picker", "modelPicker", "approve the local proxy"} {
		if !strings.Contains(summary, want) {
			t.Fatalf("second-run banner missing %q: %s", want, summary)
		}
	}
	for _, stale := range []string{"replace it by hand", "Your existing setup was kept"} {
		if strings.Contains(summary, stale) {
			t.Fatalf("stale pre-beta-5 banner text %q still shown: %s", stale, summary)
		}
	}
}
