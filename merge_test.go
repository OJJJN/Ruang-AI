package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testBase  = "http://127.0.0.1:17843"
	testToken = "ruang-test-token"
)

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
func backupCount(path string) int {
	matches, _ := filepath.Glob(path + ".ruang-backup-*")
	return len(matches)
}

// A custom Garuda/9Router gateway with its own aliases must survive
// the merge, gain only the Ruang AI model row, and a second run must
// change nothing.
func TestMergeClaudeKeepsGarudaSetup(t *testing.T) {
	dir := t.TempDir()
	vscode := filepath.Join(dir, "Code", "User", "settings.json")
	claude := filepath.Join(dir, ".claude", "settings.json")
	original := "{\n  \"model\": \"haiku\",\n  \"env\": {\n" +
		"    \"ANTHROPIC_BASE_URL\": \"http://127.0.0.1:20128\",\n" +
		"    \"ANTHROPIC_AUTH_TOKEN\": \"garuda-token\",\n" +
		"    \"ANTHROPIC_DEFAULT_OPUS_MODEL\": \"Garuda-Ultra-Max\",\n" +
		"    \"ANTHROPIC_DEFAULT_OPUS_MODEL_NAME\": \"Garuda Ultra\",\n" +
		"    \"ANTHROPIC_DEFAULT_SONNET_MODEL\": \"Garuda-Smart\",\n" +
		"    \"ANTHROPIC_DEFAULT_HAIKU_MODEL\": \"GLM-5.3-Flash\"\n  },\n" +
		"  \"permissions\": {\"allow\": [\"Bash(git status)\"]}\n}\n"
	writeFixture(t, claude, original)
	result, err := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || result.Backup == "" {
		t.Fatalf("expected change with backup: %+v", result)
	}
	if readFile(t, result.Backup) != original {
		t.Fatal("backup does not match the original file")
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(readFile(t, claude)), &root); err != nil {
		t.Fatal(err)
	}
	env := root["env"].(map[string]any)
	for name, want := range map[string]string{
		"ANTHROPIC_BASE_URL":             "http://127.0.0.1:20128",
		"ANTHROPIC_AUTH_TOKEN":           "garuda-token",
		"ANTHROPIC_DEFAULT_OPUS_MODEL":   "Garuda-Ultra-Max",
		"ANTHROPIC_DEFAULT_SONNET_MODEL": "Garuda-Smart",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL":  "GLM-5.3-Flash",
		"ANTHROPIC_CUSTOM_MODEL_OPTION":  tags[0],
	} {
		if env[name] != want {
			t.Fatalf("%s = %v, want %s", name, env[name], want)
		}
	}
	if root["model"] != "haiku" || root["permissions"] == nil {
		t.Fatal("default model or unrelated settings changed")
	}
	if !strings.Contains(result.summary(), "your existing gateway") {
		t.Fatalf("summary should explain the gateway is kept: %s", result.summary())
	}
	afterFirst := readFile(t, claude)
	second, err := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if second.Changed || second.Backup != "" || readFile(t, claude) != afterFirst || backupCount(claude) != 1 {
		t.Fatalf("second run was not idempotent: %+v", second)
	}
}

// When the single custom-model slot is already used (Aria via
// 9Router, Ethan's setup), the slot and gateway stay untouched but
// the modelPicker row is added so Ruang AI appears in the picker.
func TestMergeClaudeKeepsOccupiedCustomSlot(t *testing.T) {
	dir := t.TempDir()
	claude := filepath.Join(dir, ".claude", "settings.json")
	original := `{"env":{"ANTHROPIC_BASE_URL":"http://127.0.0.1:20128","ANTHROPIC_CUSTOM_MODEL_OPTION":"aria-sonnet","ANTHROPIC_CUSTOM_MODEL_OPTION_NAME":"Sonnet 4.5 Aria via 9Router","ANTHROPIC_DEFAULT_OPUS_MODEL":"Garuda-Ultra","ANTHROPIC_DEFAULT_SONNET_MODEL":"Garuda-Smart","ANTHROPIC_DEFAULT_HAIKU_MODEL":"GLM-Flash"}}`
	writeFixture(t, claude, original)
	result, err := mergeVSCodeConfig(filepath.Join(dir, "settings.json"), claude, testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || result.Backup == "" {
		t.Fatalf("modelPicker row should be added with backup: %+v", result)
	}
	content := readFile(t, claude)
	for _, want := range []string{"aria-sonnet", "Sonnet 4.5 Aria via 9Router", "Garuda-Ultra", "Garuda-Smart", "http://127.0.0.1:20128", `"modelPicker"`, tags[0], ruangModelName} {
		if !strings.Contains(content, want) {
			t.Fatalf("merged settings missing %q: %s", want, content)
		}
	}
	if strings.Contains(content, testToken) {
		t.Fatal("token must not be written while the user's gateway is in charge")
	}
	second, _ := mergeVSCodeConfig(filepath.Join(dir, "settings.json"), claude, testBase, testToken, tags[0])
	if second.Changed {
		t.Fatalf("modelPicker merge not idempotent: %+v", second)
	}
}

// Switch to the Ruang AI local proxy and restore must round-trip
// Ethan's exact gateway and Aria slot. The slot is kept, the base
// URL points at Ruang AI, and the snapshot remembers the upstream
// gateway so other models keep answering through it.
func TestSwitchAndRestoreClaudeGateway(t *testing.T) {
	dir := t.TempDir()
	claude := filepath.Join(dir, ".claude", "settings.json")
	snapshot := filepath.Join(dir, ".claude", "ruang-ai-switch-backup.json")
	writeFixture(t, claude, `{"env":{"ANTHROPIC_BASE_URL":"http://127.0.0.1:20128","ANTHROPIC_AUTH_TOKEN":"garuda-token","ANTHROPIC_CUSTOM_MODEL_OPTION":"aria-sonnet","ANTHROPIC_CUSTOM_MODEL_OPTION_NAME":"Sonnet 4.5 Aria via 9Router"}}`)
	if _, err := switchClaudeToRuang(filepath.Join(dir, "settings.json"), claude, snapshot, testBase, testToken, tags[0]); err != nil {
		t.Fatal(err)
	}
	content := readFile(t, claude)
	for _, want := range []string{testBase, testToken, tags[0], ruangModelName, "aria-sonnet", "Sonnet 4.5 Aria via 9Router"} {
		if !strings.Contains(content, want) {
			t.Fatalf("switched settings missing %q: %s", want, content)
		}
	}
	if strings.Contains(content, "garuda-token") {
		t.Fatal("upstream token must move to the snapshot, not stay in settings")
	}
	snap := readFile(t, snapshot)
	for _, want := range []string{"http://127.0.0.1:20128", "garuda-token"} {
		if !strings.Contains(snap, want) {
			t.Fatalf("snapshot missing upstream %q: %s", want, snap)
		}
	}
	if _, err := restoreClaudeGateway(filepath.Join(dir, "settings.json"), claude, snapshot); err != nil {
		t.Fatal(err)
	}
	content = readFile(t, claude)
	for _, want := range []string{"http://127.0.0.1:20128", "garuda-token", "aria-sonnet", "Sonnet 4.5 Aria via 9Router"} {
		if !strings.Contains(content, want) {
			t.Fatalf("restored settings missing %q: %s", want, content)
		}
	}
	if strings.Contains(content, testToken) {
		t.Fatal("Ruang AI token left behind after restore")
	}
	if fileExists(snapshot) {
		t.Fatal("snapshot should be removed after restore")
	}
}

func TestExtensionAllowlist(t *testing.T) {
	for target, want := range map[string]string{"claude": "anthropic.claude-code", "copilot": "github.copilot", "continue": "Continue.continue", "cline": "saoudrizwan.claude-dev", "codex": "openai.chatgpt"} {
		if id, _ := extensionForTarget(target); id != want {
			t.Fatalf("%s extension = %q, want %q", target, id, want)
		}
	}
	for _, target := range []string{"opencode", "aider", "generic", "claude-restore", "../../evil"} {
		if id, _ := extensionForTarget(target); id != "" {
			t.Fatalf("%s must not be installable, got %q", target, id)
		}
	}
}

func TestMergeClaudeFreshSetup(t *testing.T) {
	dir := t.TempDir()
	vscode := filepath.Join(dir, "settings.json")
	claude := filepath.Join(dir, ".claude", "settings.json")
	result, err := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if err != nil || !result.Changed {
		t.Fatalf("%+v %v", result, err)
	}
	var root map[string]any
	json.Unmarshal([]byte(readFile(t, claude)), &root)
	env := root["env"].(map[string]any)
	if env["ANTHROPIC_BASE_URL"] != testBase || env["ANTHROPIC_AUTH_TOKEN"] != testToken ||
		env["ANTHROPIC_CUSTOM_MODEL_OPTION"] != tags[0] {
		t.Fatalf("fresh merge incomplete: %v", env)
	}
	if _, ok := root["model"]; ok {
		t.Fatal("merge must not set a default model")
	}
	second, _ := mergeVSCodeConfig(vscode, claude, testBase, testToken, tags[0])
	if second.Changed {
		t.Fatalf("fresh merge not idempotent: %+v", second)
	}
}

// VS Code settings with comments are JSONC: never rewrite them.
func TestMergeClaudeRefusesJSONC(t *testing.T) {
	dir := t.TempDir()
	vscode := filepath.Join(dir, "settings.json")
	original := "{\n  // my theme\n  \"workbench.colorTheme\": \"Default Dark Modern\",\n}\n"
	writeFixture(t, vscode, original)
	result, err := mergeVSCodeConfig(vscode, filepath.Join(dir, "claude.json"), testBase, testToken, tags[0])
	if err != nil {
		t.Fatal(err)
	}
	if !result.Manual || readFile(t, vscode) != original {
		t.Fatalf("JSONC must be left alone with manual steps: %+v", result)
	}
}

func TestMergeClaudeVSCodeEnvList(t *testing.T) {
	dir := t.TempDir()
	vscode := filepath.Join(dir, "settings.json")
	writeFixture(t, vscode, `{"editor.fontSize":14,"claudeCode.environmentVariables":[{"name":"ANTHROPIC_BASE_URL","value":"http://127.0.0.1:20128"},{"name":"ANTHROPIC_DEFAULT_SONNET_MODEL","value":"Garuda-Smart"}]}`)
	result, err := mergeVSCodeConfig(vscode, filepath.Join(dir, "claude.json"), testBase, testToken, tags[0])
	if err != nil || !result.Changed || result.Target != vscode {
		t.Fatalf("%+v %v", result, err)
	}
	content := readFile(t, vscode)
	for _, want := range []string{`"editor.fontSize": 14`, "Garuda-Smart", "ANTHROPIC_CUSTOM_MODEL_OPTION", tags[0]} {
		if !strings.Contains(content, want) {
			t.Fatalf("merged VS Code settings missing %q:\n%s", want, content)
		}
	}
	if strings.Contains(content, testToken) {
		t.Fatal("token must not be written while the user's gateway is in charge")
	}
}

func TestMergeCodexKeepsDefault(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, ".codex", "config.toml")
	profile := filepath.Join(dir, ".codex", "ruang-ai.config.toml")
	original := "model = \"gpt-5-codex\"\nmodel_provider = \"garuda\"\n\n[model_providers.garuda]\nname = \"Garuda\"\nbase_url = \"http://127.0.0.1:20128/v1\"\nwire_api = \"responses\"\nenv_key = \"GARUDA_API_KEY\"\n"
	writeFixture(t, config, original)
	result, err := mergeCodexConfig(config, profile, testBase, testToken, tags[0])
	if err != nil || !result.Changed || result.Backup == "" {
		t.Fatalf("%+v %v", result, err)
	}
	content := readFile(t, config)
	if !strings.HasPrefix(content, original) {
		t.Fatal("existing Codex config was modified instead of appended to")
	}
	for _, want := range []string{"[model_providers.ruang-ai]", `base_url = "` + testBase + `/v1"`, `wire_api = "responses"`} {
		if !strings.Contains(content, want) {
			t.Fatalf("Codex config missing %q", want)
		}
	}
	if got := readFile(t, profile); !strings.Contains(got, `model_provider = "ruang-ai"`) || !strings.Contains(got, tags[0]) {
		t.Fatalf("bad profile file: %s", got)
	}
	second, _ := mergeCodexConfig(config, profile, testBase, testToken, tags[0])
	if second.Changed || readFile(t, config) != content || backupCount(config) != 1 {
		t.Fatalf("Codex merge not idempotent: %+v", second)
	}
}

func TestMergeCopilotKeepsGroups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chatLanguageModels.json")
	writeFixture(t, path, `[{"name":"Garuda","vendor":"customendpoint","apiKey":"garuda","models":[{"id":"garuda-smart","name":"Garuda Smart","url":"http://127.0.0.1:20128/v1/chat/completions","toolCalling":true}]}]`)
	result, err := mergeCopilotConfig(path, testBase, testToken, tags[0])
	if err != nil || !result.Changed || result.Backup == "" {
		t.Fatalf("%+v %v", result, err)
	}
	var groups []map[string]any
	json.Unmarshal([]byte(readFile(t, path)), &groups)
	if len(groups) != 2 || groups[0]["name"] != "Garuda" || groups[1]["name"] != "Ruang AI" {
		t.Fatalf("groups not preserved/extended: %v", groups)
	}
	second, _ := mergeCopilotConfig(path, testBase, testToken, tags[0])
	if second.Changed || backupCount(path) != 1 {
		t.Fatalf("Copilot merge not idempotent: %+v", second)
	}
}

func TestMergeOpenCodeKeepsDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "opencode.json")
	writeFixture(t, path, `{"model":"garuda/garuda-smart","provider":{"garuda":{"npm":"@ai-sdk/openai-compatible","options":{"baseURL":"http://127.0.0.1:20128/v1"}}}}`)
	result, err := mergeOpenCodeConfig(path, filepath.Join(dir, "opencode.jsonc"), testBase, testToken, tags[0])
	if err != nil || !result.Changed {
		t.Fatalf("%+v %v", result, err)
	}
	var root map[string]any
	json.Unmarshal([]byte(readFile(t, path)), &root)
	if root["model"] != "garuda/garuda-smart" {
		t.Fatal("OpenCode default model changed")
	}
	providers := root["provider"].(map[string]any)
	if providers["garuda"] == nil || providers["ruang-ai"] == nil {
		t.Fatalf("providers missing: %v", providers)
	}
	second, _ := mergeOpenCodeConfig(path, filepath.Join(dir, "opencode.jsonc"), testBase, testToken, tags[0])
	if second.Changed {
		t.Fatalf("OpenCode merge not idempotent: %+v", second)
	}
	jsonc := filepath.Join(dir, "only.jsonc")
	writeFixture(t, jsonc, "{ // comment\n}")
	manual, _ := mergeOpenCodeConfig(filepath.Join(dir, "missing.json"), jsonc, testBase, testToken, tags[0])
	if !manual.Manual {
		t.Fatalf("jsonc should be manual: %+v", manual)
	}
}

func TestMergeContinue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	original := "name: Local Config\nversion: 1.0.0\nschema: v1\nmodels:\n  - name: Garuda Smart\n    provider: openai\n    model: garuda-smart\n    apiBase: http://127.0.0.1:20128/v1\n    roles:\n      - chat\n"
	writeFixture(t, path, original)
	result, err := mergeContinueConfig(path, testBase, testToken, tags[0])
	if err != nil || !result.Changed || result.Backup == "" {
		t.Fatalf("%+v %v", result, err)
	}
	content := readFile(t, path)
	if !strings.HasPrefix(content, original) || !strings.Contains(content, "apiBase: "+testBase+"/v1") {
		t.Fatalf("Continue config not appended safely:\n%s", content)
	}
	second, _ := mergeContinueConfig(path, testBase, testToken, tags[0])
	if second.Changed || readFile(t, path) != content {
		t.Fatalf("Continue merge not idempotent: %+v", second)
	}
	other := filepath.Join(dir, "other.yaml")
	risky := "name: X\nmodels:\n  - name: A\ncontext:\n  - provider: code\n"
	writeFixture(t, other, risky)
	manual, _ := mergeContinueConfig(other, testBase, testToken, tags[0])
	if !manual.Manual || readFile(t, other) != risky {
		t.Fatalf("risky YAML must be manual: %+v", manual)
	}
}

func TestGatewayKeyStable(t *testing.T) {
	dir := t.TempDir()
	first := loadGatewayKey(dir)
	if len(first) < 32 || loadGatewayKey(dir) != first {
		t.Fatal("gateway key is not stable across loads")
	}
}

// Download progress sums bytes across layers instead of resetting.
func TestPullProgressSumsLayers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"status":"pulling manifest"}`)
		fmt.Fprintln(w, `{"status":"pulling a","digest":"sha256:a","total":100,"completed":100}`)
		fmt.Fprintln(w, `{"status":"pulling b","digest":"sha256:b","total":300,"completed":150}`)
		fmt.Fprintln(w, `{"status":"success"}`)
	}))
	defer srv.Close()
	orig := api
	api = srv.URL
	defer func() { api = orig }()
	var lastCompleted, lastTotal int64
	if err := pullName(tags[0], func(status string, completed, total int64) {
		if status != "success" {
			lastCompleted, lastTotal = completed, total
		}
	}); err != nil {
		t.Fatal(err)
	}
	if lastCompleted != 250 || lastTotal != 400 {
		t.Fatalf("layer bytes not summed: %d/%d", lastCompleted, lastTotal)
	}
}

// OpenAI-compatible endpoints force the local model and drop stateful
// Responses fields Ollama cannot honor.
func TestGatewayOpenAIEndpoints(t *testing.T) {
	var seen []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		json.NewDecoder(r.Body).Decode(&p)
		p["_path"] = r.URL.Path
		seen = append(seen, p)
		fmt.Fprint(w, `{"id":"ok"}`)
	}))
	defer srv.Close()
	orig := api
	api = srv.URL
	defer func() { api = orig }()
	s.Ready[0] = true
	for _, path := range []string{"/v1/chat/completions", "/v1/responses"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://"+addr+path,
			strings.NewReader(`{"model":"gpt-5","previous_response_id":"resp_1","messages":[]}`))
		r.Header.Set("Authorization", "Bearer "+key)
		handler(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	if len(seen) != 2 {
		t.Fatal(seen)
	}
	for _, p := range seen {
		if p["model"] != tags[0] {
			t.Fatalf("model not forced to local: %v", p)
		}
		if _, ok := p["previous_response_id"]; ok {
			t.Fatalf("stateful field not dropped: %v", p)
		}
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://"+addr+"/v1/models", nil)
	r.Header.Set("Authorization", "Bearer "+key)
	handler(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), tags[0]) {
		t.Fatalf("models list: %d %s", w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	handler(w, httptest.NewRequest("GET", "http://"+addr+"/v1/models", nil))
	if w.Code != 401 {
		t.Fatalf("models list must require the token: %d", w.Code)
	}
}
