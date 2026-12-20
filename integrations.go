package main

// Adding the Ruang AI model to other coding tools.
//
// Every target follows the same rules as the Claude Code merge in
// vscode.go: existing entries and the user's default model are never
// overwritten, only missing Ruang AI entries are added (idempotent),
// a timestamped backup is written before a file changes, and a config
// format we cannot parse safely is left alone with manual
// instructions instead.
//
// Targets with a mergeable config file: Claude Code, Codex, GitHub
// Copilot in VS Code (chatLanguageModels.json), OpenCode and
// Continue. Cline keeps its provider settings in VS Code secret
// storage and Aider's config file would change the user's default
// endpoint, so those two (and any other OpenAI-compatible tool) get
// manual instructions with the exact values to enter.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type integrationPaths struct {
	VSCodeSettings     string
	ClaudeSettings     string
	ChatLanguageModels string
	CodexConfig        string
	CodexProfile       string
	OpenCodeConfig     string
	OpenCodeJSONC      string
	ContinueConfig     string
	GatewayKeyFile     string
	ExtensionsDir      string
}

type integrationTarget struct {
	ID          string
	Name        string
	Detail      string
	Detected    bool
	Manual      bool
	ExtensionID string // VS Code Marketplace ID, empty when not an extension
	Publisher   string
	ExtDetected bool
}

// extensionForTarget is the server-side allowlist for consented
// extension installs. Only these official Marketplace IDs can ever
// be installed, via the VS Code CLI, after explicit user consent.
func extensionForTarget(target string) (id, publisher string) {
	switch target {
	case "claude", "claude-switch":
		return "anthropic.claude-code", "Anthropic"
	case "copilot":
		return "github.copilot", "GitHub"
	case "continue":
		return "Continue.continue", "Continue"
	case "cline":
		return "saoudrizwan.claude-dev", "saoudrizwan"
	case "codex":
		return "openai.chatgpt", "OpenAI"
	}
	return "", ""
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func extensionInstalled(dir, prefix string) bool {
	if dir == "" {
		return false
	}
	matches, _ := filepath.Glob(filepath.Join(dir, prefix+"-*"))
	return len(matches) > 0
}

// integrationTargets lists the choices shown in the UI, marking the
// tools that look installed on this PC.
func integrationTargets(p integrationPaths) []integrationTarget {
	targets := []integrationTarget{
		{ID: "claude", Name: "Claude Code (VS Code)", Detail: "Adds the Ruang AI row to the model picker and, with your approval, routes Claude Code through the Ruang AI local proxy: the Ruang AI row runs on this PC, your other models keep going to your gateway unchanged. Restore undoes it exactly.",
			Detected: extensionInstalled(p.ExtensionsDir, "anthropic.claude-code") || fileExists(p.ClaudeSettings)},
		{ID: "codex", Name: "Codex", Detail: "Adds a ruang-ai provider and profile; run codex --profile ruang-ai. Your default model stays.",
			Detected: fileExists(p.CodexConfig)},
		{ID: "copilot", Name: "GitHub Copilot (VS Code chat)", Detail: "Adds Ruang AI as a custom-endpoint model group for VS Code chat (BYOK). Inline suggestions stay on Copilot.",
			Detected: fileExists(p.ChatLanguageModels) || extensionInstalled(p.ExtensionsDir, "github.copilot")},
		{ID: "opencode", Name: "OpenCode", Detail: "Adds a ruang-ai provider to opencode.json; pick it with /models.",
			Detected: fileExists(p.OpenCodeConfig) || fileExists(p.OpenCodeJSONC)},
		{ID: "continue", Name: "Continue", Detail: "Adds a Ruang AI chat/edit/apply model to ~/.continue/config.yaml.",
			Detected: fileExists(p.ContinueConfig) || extensionInstalled(p.ExtensionsDir, "continue.continue")},
		{ID: "cline", Name: "Cline / Roo Code", Detail: "Settings live in VS Code secret storage, so this shows the exact values to paste.",
			Detected: extensionInstalled(p.ExtensionsDir, "saoudrizwan.claude-dev") || extensionInstalled(p.ExtensionsDir, "rooveterinaryinc.roo-cline"), Manual: true},
		{ID: "aider", Name: "Aider", Detail: "Shows a one-off command; your Aider defaults are not changed.", Manual: true},
		{ID: "generic", Name: "Other OpenAI-compatible tool", Detail: "Base URL, key location and model ID for any tool that accepts a custom endpoint.", Manual: true},
		{ID: "claude-switch", Name: "Claude Code: switch to Ruang AI (reversible)", Detail: "Same local-proxy setup as the Claude Code target above: the Ruang AI row runs on this PC, your other models are forwarded to your gateway unchanged, and restore puts everything back exactly."},
		{ID: "claude-restore", Name: "Claude Code: restore my gateway", Detail: "Puts back the exact gateway and custom model slot from before the Ruang AI switch."},
	}
	for i := range targets {
		id, pub := extensionForTarget(targets[i].ID)
		targets[i].ExtensionID, targets[i].Publisher = id, pub
		if id != "" {
			targets[i].ExtDetected = extensionInstalled(p.ExtensionsDir, strings.ToLower(id))
		}
	}
	return targets
}

func backupFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	backup := path + ".ruang-backup-" + time.Now().Format("20060102-150405")
	if err := os.WriteFile(backup, data, 0600); err != nil {
		return "", err
	}
	return backup, nil
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".ruang-tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func manualTargetSummary(name, note string) string {
	return vsMergeResult{Manual: true, Note: note}.summary()
}

// --- Codex ---------------------------------------------------------------

var (
	codexProviderTable   = regexp.MustCompile(`(?m)^\s*\[\s*model_providers\s*\.\s*"?ruang-ai"?\s*\]`)
	codexProviderDotted  = regexp.MustCompile(`(?m)^\s*model_providers\s*\.\s*"?ruang-ai"?\s*\.`)
	codexInlineProviders = regexp.MustCompile(`(?m)^\s*model_providers\s*=`)
)

// mergeCodexConfig appends a [model_providers.ruang-ai] table to
// config.toml and creates a separate ruang-ai profile file, so the
// user's default model/provider in config.toml is untouched. Codex
// speaks the OpenAI Responses API; the Ruang AI gateway proxies it to
// Ollama (stateless), which needs a reasonably recent Ollama.
func mergeCodexConfig(configPath, profilePath, baseURL, token, model string) (vsMergeResult, error) {
	result := vsMergeResult{Target: configPath}
	data, err := os.ReadFile(configPath)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return result, err
	}
	text := string(data)
	providerExists := codexProviderTable.MatchString(text) || codexProviderDotted.MatchString(text)
	if !providerExists && codexInlineProviders.MatchString(text) {
		return manualResult("Your Codex config.toml defines model_providers as an inline table, so Ruang AI will not edit it. " +
			"Add a provider named ruang-ai with base_url \"" + baseURL + "/v1\", wire_api \"responses\" and your Ruang AI token, " +
			"then run: codex --profile ruang-ai (create ~/.codex/ruang-ai.config.toml with model = \"" + model + "\" and model_provider = \"ruang-ai\"). " +
			"Your existing Codex setup was left untouched."), nil
	}
	if providerExists {
		result.Skipped = append(result.Skipped, "[model_providers.ruang-ai] (already in config.toml; check its base_url is "+baseURL+"/v1)")
	} else {
		block := "\n# Added by Ruang AI: local model provider. Your default model/provider above is unchanged.\n" +
			"[model_providers.ruang-ai]\n" +
			"name = \"Ruang AI (local)\"\n" +
			"base_url = \"" + baseURL + "/v1\"\n" +
			"wire_api = \"responses\"\n" +
			"experimental_bearer_token = \"" + token + "\"\n"
		if exists && len(text) > 0 && !strings.HasSuffix(text, "\n") {
			block = "\n" + block
		}
		if exists {
			backup, err := backupFile(configPath)
			if err != nil {
				return result, err
			}
			result.Backup = backup
		}
		if err := writeFileAtomic(configPath, []byte(text+block)); err != nil {
			return result, err
		}
		result.Added = append(result.Added, "[model_providers.ruang-ai] in config.toml")
		result.Changed = true
	}
	// The profile is a separate file in current Codex; only create it
	// when missing so an existing ruang-ai profile is never replaced.
	if fileExists(profilePath) {
		result.Skipped = append(result.Skipped, filepath.Base(profilePath)+" (already exists; it should set model = \""+model+"\" and model_provider = \"ruang-ai\")")
	} else {
		profile := "# Added by Ruang AI. Use with: codex --profile ruang-ai\n" +
			"model = \"" + model + "\"\nmodel_provider = \"ruang-ai\"\n"
		if err := writeFileAtomic(profilePath, []byte(profile)); err != nil {
			return result, err
		}
		result.Added = append(result.Added, filepath.Base(profilePath))
		result.Changed = true
	}
	result.Skipped = append(result.Skipped, "your default Codex model/provider (unchanged)")
	result.Note = "Run codex --profile ruang-ai in your project. The provider token is stored in config.toml; " +
		"Codex needs the Responses API, which the Ruang AI gateway proxies to Ollama, so keep Ollama updated. " +
		"A 4B local model is much weaker at tool use than hosted Codex models."
	return result, nil
}

// --- GitHub Copilot / VS Code chat ---------------------------------------

// mergeCopilotConfig adds a Ruang AI custom-endpoint group to
// chatLanguageModels.json (the file behind Chat: Manage Language
// Models). Existing groups and the selected chat model are untouched;
// BYOK covers chat/agent, not inline suggestions.
func mergeCopilotConfig(path, baseURL, token, model string) (vsMergeResult, error) {
	result := vsMergeResult{Target: path}
	var groups []map[string]json.RawMessage
	exists := fileExists(path)
	if exists {
		data, err := os.ReadFile(path)
		if err != nil {
			return result, err
		}
		if len(strings.TrimSpace(string(data))) > 0 {
			if err := json.Unmarshal(data, &groups); err != nil {
				return manualResult("Your chatLanguageModels.json is not plain JSON, so Ruang AI will not edit it. " +
					"In VS Code run Chat: Manage Language Models, choose Add Models, then Custom Endpoint, API type Messages, " +
					"URL " + baseURL + "/v1/messages, model ID " + model + ", and paste the token from the Ruang AI gateway key file. " +
					"Your existing Copilot models were left untouched."), nil
			}
		}
	}
	modelEntry := map[string]any{
		"id": model, "name": ruangModelName, "url": baseURL + "/v1/messages",
		"toolCalling": true, "vision": false, "maxInputTokens": 28672, "maxOutputTokens": 4096,
	}
	for _, group := range groups {
		var name, vendor string
		json.Unmarshal(group["name"], &name)
		json.Unmarshal(group["vendor"], &vendor)
		var models []map[string]json.RawMessage
		json.Unmarshal(group["models"], &models)
		for _, m := range models {
			var id, url string
			json.Unmarshal(m["id"], &id)
			json.Unmarshal(m["url"], &url)
			if id == model && strings.HasPrefix(url, baseURL) {
				result.Skipped = append(result.Skipped, "Ruang AI model (already in chatLanguageModels.json)")
				result.Note = "Pick \"" + ruangModelName + "\" in the VS Code chat model picker. BYOK covers chat and agent mode, not inline suggestions."
				return result, nil
			}
		}
		if name == "Ruang AI" {
			if vendor != "customendpoint" {
				return manualResult("chatLanguageModels.json already has a group named Ruang AI with vendor \"" + vendor + "\", so Ruang AI will not edit it. " +
					"Add the model by hand via Chat: Manage Language Models (Custom Endpoint, Messages, " + baseURL + "/v1/messages, model " + model + ")."), nil
			}
			raw, _ := json.Marshal(append(models, mustRawMap(modelEntry)))
			group["models"] = raw
			return writeCopilotGroups(path, groups, exists, result, "Ruang AI model in the existing Ruang AI group")
		}
	}
	group := map[string]any{
		"name": "Ruang AI", "vendor": "customendpoint", "apiKey": token, "apiType": "messages",
		"models": []any{modelEntry},
	}
	groups = append(groups, mustRawMap(group))
	return writeCopilotGroups(path, groups, exists, result, "Ruang AI custom-endpoint group in chatLanguageModels.json")
}

func mustRawMap(v map[string]any) map[string]json.RawMessage {
	data, _ := json.Marshal(v)
	var out map[string]json.RawMessage
	json.Unmarshal(data, &out)
	return out
}

func writeCopilotGroups(path string, groups []map[string]json.RawMessage, exists bool, result vsMergeResult, added string) (vsMergeResult, error) {
	if exists {
		backup, err := backupFile(path)
		if err != nil {
			return result, err
		}
		result.Backup = backup
	}
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return result, err
	}
	if err := writeFileAtomic(path, append(data, '\n')); err != nil {
		return result, err
	}
	result.Added = append(result.Added, added)
	result.Changed = true
	result.Skipped = append(result.Skipped, "your existing Copilot model groups and selected model (unchanged)")
	result.Note = "Reload the VS Code window (Ctrl+Shift+P, Developer: Reload Window), open Chat, and pick \"" + ruangModelName + "\" in the chat model picker. " +
		"If it is missing: run Chat: Manage Language Models, make sure the Ruang AI model eye icon is visible, choose the Custom Endpoint provider tab in the picker, trust the workspace, and use Agent or Ask mode (toolCalling is on). The token is stored in chatLanguageModels.json. BYOK covers chat and agent mode, not inline suggestions."
	return result, nil
}

// --- OpenCode ------------------------------------------------------------

// mergeOpenCodeConfig adds a ruang-ai provider to opencode.json in the
// widely supported provider format (current OpenCode also reads it).
// A config that already uses the newer "providers" shape, or a .jsonc
// file, is left alone with manual instructions rather than guessing.
func mergeOpenCodeConfig(path, jsoncPath, baseURL, token, model string) (vsMergeResult, error) {
	result := vsMergeResult{Target: path}
	if !fileExists(path) && fileExists(jsoncPath) {
		return manualResult("You use opencode.jsonc, which may contain comments, so Ruang AI will not edit it. " +
			"Add a provider \"ruang-ai\" with npm \"@ai-sdk/openai-compatible\", options.baseURL \"" + baseURL + "/v1\", " +
			"options.apiKey set to the token from the Ruang AI gateway key file, and a model \"" + model + "\". " +
			"Your existing OpenCode setup was left untouched."), nil
	}
	root := map[string]json.RawMessage{}
	exists := fileExists(path)
	if exists {
		data, err := os.ReadFile(path)
		if err != nil {
			return result, err
		}
		if len(strings.TrimSpace(string(data))) > 0 {
			if err := json.Unmarshal(data, &root); err != nil || root == nil {
				return manualResult("Your opencode.json is not plain JSON, so Ruang AI will not edit it. " +
					"Add a provider \"ruang-ai\" with npm \"@ai-sdk/openai-compatible\", options.baseURL \"" + baseURL + "/v1\" and a model \"" + model + "\" by hand."), nil
			}
		}
	}
	if _, v2 := root["providers"]; v2 {
		if _, v1 := root["provider"]; !v1 {
			return manualResult("Your opencode.json uses the newer \"providers\" format, which Ruang AI does not edit yet. " +
				"Add a provider \"ruang-ai\" for an OpenAI-compatible endpoint at " + baseURL + "/v1 with model \"" + model + "\" " +
				"and the token from the Ruang AI gateway key file. Your existing OpenCode setup was left untouched."), nil
		}
	}
	providers := map[string]json.RawMessage{}
	if raw, ok := root["provider"]; ok {
		if err := json.Unmarshal(raw, &providers); err != nil {
			return manualResult("The \"provider\" value in opencode.json is not an object, so Ruang AI will not edit it. Add the ruang-ai provider by hand (base URL " + baseURL + "/v1, model " + model + ")."), nil
		}
	}
	if _, ok := providers["ruang-ai"]; ok {
		result.Skipped = append(result.Skipped, "provider \"ruang-ai\" (already in opencode.json; check its baseURL is "+baseURL+"/v1)")
		result.Note = "Pick the Ruang AI model with /models in OpenCode. Your default model was not changed."
		return result, nil
	}
	entry, _ := json.Marshal(map[string]any{
		"npm":     "@ai-sdk/openai-compatible",
		"name":    "Ruang AI (local)",
		"options": map[string]any{"baseURL": baseURL + "/v1", "apiKey": token},
		"models":  map[string]any{model: map[string]any{"name": ruangModelName}},
	})
	providers["ruang-ai"] = entry
	raw, _ := json.Marshal(providers)
	root["provider"] = raw
	if exists {
		backup, err := backupFile(path)
		if err != nil {
			return result, err
		}
		result.Backup = backup
	}
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return result, err
	}
	if err := writeFileAtomic(path, append(data, '\n')); err != nil {
		return result, err
	}
	result.Added = append(result.Added, "provider \"ruang-ai\" in opencode.json")
	result.Changed = true
	result.Skipped = append(result.Skipped, "your default OpenCode model (unchanged)")
	result.Note = "Pick the Ruang AI model with /models in OpenCode. The token is stored in opencode.json."
	return result, nil
}

// --- Continue ------------------------------------------------------------

var continueTopKey = regexp.MustCompile(`(?m)^([A-Za-z][\w-]*):`)

// mergeContinueConfig adds one model entry to ~/.continue/config.yaml.
// YAML is only edited when the shape is unambiguous: no file yet, no
// models section yet (append one), or models is the last top-level
// section (append a list item with matching indentation). Anything
// else gets a copy-paste snippet instead of a risky edit.
func mergeContinueConfig(path, baseURL, token, model string) (vsMergeResult, error) {
	result := vsMergeResult{Target: path}
	item := func(indent string) string {
		return indent + "- name: " + ruangModelName + "\n" +
			indent + "  provider: openai\n" +
			indent + "  model: " + model + "\n" +
			indent + "  apiBase: " + baseURL + "/v1\n" +
			indent + "  apiKey: " + token + "\n" +
			indent + "  capabilities:\n" + indent + "    - tool_use\n" +
			indent + "  roles:\n" + indent + "    - chat\n" + indent + "    - edit\n" + indent + "    - apply\n"
	}
	manual := func(reason string) (vsMergeResult, error) {
		return manualResult(reason + " Add this entry under models: in " + path + " yourself:\n" + item("  ") +
			"Your existing Continue setup was left untouched."), nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		content := "name: Local Config\nversion: 1.0.0\nschema: v1\nmodels:\n" + item("  ")
		if err := writeFileAtomic(path, []byte(content)); err != nil {
			return result, err
		}
		result.Added = append(result.Added, "new Continue config.yaml with the Ruang AI model")
		result.Changed = true
		result.Note = "Select \"" + ruangModelName + "\" in Continue. The token is stored in config.yaml."
		return result, nil
	}
	if err != nil {
		return result, err
	}
	text := string(data)
	if strings.Contains(text, "name: "+ruangModelName) && strings.Contains(text, "apiBase: "+baseURL+"/v1") {
		result.Skipped = append(result.Skipped, "Ruang AI model (already in config.yaml)")
		result.Note = "Select \"" + ruangModelName + "\" in Continue."
		return result, nil
	}
	if strings.Contains(text, "\t") {
		return manual("Your Continue config.yaml contains tab indentation, so Ruang AI will not edit it.")
	}
	keys := continueTopKey.FindAllStringSubmatch(text, -1)
	lastKey := ""
	hasModels := false
	for _, k := range keys {
		lastKey = k[1]
		if k[1] == "models" {
			hasModels = true
		}
	}
	var addition string
	switch {
	case !hasModels:
		addition = "models:\n" + item("  ")
	case lastKey == "models":
		indent := "  "
		if m := regexp.MustCompile(`(?m)^(\s*)- `).FindStringSubmatch(text[strings.Index(text, "\nmodels:")+1:]); m != nil {
			indent = m[1]
		}
		addition = item(indent)
	default:
		return manual("The models section in your Continue config.yaml is not the last section, so appending safely is not possible.")
	}
	backup, err := backupFile(path)
	if err != nil {
		return result, err
	}
	result.Backup = backup
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := writeFileAtomic(path, []byte(text+addition)); err != nil {
		return result, err
	}
	result.Added = append(result.Added, "Ruang AI model in config.yaml")
	result.Changed = true
	result.Skipped = append(result.Skipped, "your existing Continue models and selected model (unchanged)")
	result.Note = "Continue reloads its config automatically; select \"" + ruangModelName + "\" in the model picker. The token is stored in config.yaml."
	return result, nil
}

// --- Manual targets ------------------------------------------------------

// manualIntegration returns exact values for tools whose settings we
// must not write (secret storage, or a config that would replace the
// user's default endpoint).
func manualIntegration(target string, p integrationPaths, baseURL, model string) string {
	keyHint := "the token in " + p.GatewayKeyFile
	switch target {
	case "cline":
		return manualTargetSummary("Cline", "Cline/Roo Code keep provider settings in VS Code secret storage, so Ruang AI does not write them. "+
			"In the extension settings choose API Provider: OpenAI Compatible, Base URL: "+baseURL+"/v1, "+
			"API Key: "+keyHint+", Model ID: "+model+". Your current provider profile stays available; "+
			"save this as a separate profile if your version supports profiles.")
	case "aider":
		return manualTargetSummary("Aider", "Your Aider defaults were not changed. For a one-off local session run:\n"+
			"aider --model openai/"+model+" --openai-api-base "+baseURL+"/v1 --openai-api-key <"+keyHint+">")
	default:
		return manualTargetSummary("Other tool", "For any OpenAI-compatible tool use Base URL: "+baseURL+"/v1, "+
			"API Key: "+keyHint+", Model ID: "+model+". For Anthropic Messages clients use "+baseURL+" as the base URL instead. "+
			"Ruang AI must be running and the Qwen 3.5 4B model ready; requests are served locally by that model.")
	}
}
