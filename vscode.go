package main

// Safe merge of the Ruang AI model into the user's existing VS Code /
// Claude Code configuration.
//
// Rules:
//   - Existing entries are never overwritten. A custom gateway setup
//     (for example Garuda / 9Router in ANTHROPIC_BASE_URL and the
//     ANTHROPIC_DEFAULT_*_MODEL aliases) stays exactly as it is, and
//     the user's default model is never touched.
//   - Only missing Ruang AI entries are added, so running this twice
//     does not duplicate anything (idempotent).
//   - Before a file is changed it is copied to a timestamped backup
//     next to the original, and the new content is written atomically.
//   - If a config file cannot be parsed as plain JSON (VS Code
//     settings often contain comments), or the two config files
//     disagree, nothing is written and manual instructions are
//     returned instead.
//
// Claude Code reads environment variables from the "env" object in
// ~/.claude/settings.json and from "claudeCode.environmentVariables"
// in the VS Code user settings. ANTHROPIC_CUSTOM_MODEL_OPTION adds one
// extra row to the /model picker without replacing the built-in
// aliases. Note there is a single ANTHROPIC_BASE_URL per setup: when
// the user already routes through their own gateway, the Ruang AI row
// is added but requests still go to that gateway, so the summary
// explains that the gateway must route the model tag to Ruang AI.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ruangModelName = "Ruang AI · Qwen 3.5 4B (local)"
	ruangModelDesc = "Local model served by Ruang AI on this PC"
)

type vsMergeResult struct {
	Target  string
	Backup  string
	Added   []string
	Updated []string
	Skipped []string
	Note    string
	Changed bool
	Manual  bool // nothing was written; Note explains what to do by hand
}

func (r vsMergeResult) summary() string {
	var b strings.Builder
	if r.Manual {
		b.WriteString("VS Code configuration was not changed. ")
	} else if r.Changed {
		b.WriteString("VS Code configuration updated (" + r.Target + "). ")
	} else {
		b.WriteString("VS Code configuration already contains the Ruang AI entries; nothing changed. ")
	}
	if len(r.Added) > 0 {
		b.WriteString("Added: " + strings.Join(r.Added, ", ") + ". ")
	}
	if len(r.Updated) > 0 {
		b.WriteString("Updated: " + strings.Join(r.Updated, ", ") + ". ")
	}
	if len(r.Skipped) > 0 {
		b.WriteString("Kept as-is: " + strings.Join(r.Skipped, "; ") + ". ")
	}
	if r.Backup != "" {
		b.WriteString("Backup of the previous file: " + r.Backup + ". ")
	}
	if r.Note != "" {
		b.WriteString(r.Note)
	}
	return strings.TrimSpace(b.String())
}

// configFile is one parsed settings file. Root values are kept raw so
// unknown keys survive the merge byte-for-byte.
type configFile struct {
	path   string
	exists bool
	root   map[string]json.RawMessage
	env    map[string]string // Claude Code environment variables found here
	vscode bool              // true: claudeCode.environmentVariables list; false: env object
}

func readConfigFile(path string, vscode bool) (*configFile, error) {
	c := &configFile{path: path, vscode: vscode, root: map[string]json.RawMessage{}, env: map[string]string{}}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	c.exists = true
	if len(strings.TrimSpace(string(data))) == 0 {
		return c, nil
	}
	if err := json.Unmarshal(data, &c.root); err != nil || c.root == nil {
		return nil, fmt.Errorf("%s is not plain JSON (comments or trailing commas?)", path)
	}
	if vscode {
		raw, ok := c.root["claudeCode.environmentVariables"]
		if !ok {
			return c, nil
		}
		var list []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, fmt.Errorf("claudeCode.environmentVariables in %s is not a list of name/value entries", path)
		}
		for _, entry := range list {
			var name, value string
			if json.Unmarshal(entry["name"], &name) != nil || json.Unmarshal(entry["value"], &value) != nil || name == "" {
				return nil, fmt.Errorf("claudeCode.environmentVariables in %s contains an entry without a string name/value", path)
			}
			if _, dup := c.env[name]; dup {
				return nil, fmt.Errorf("claudeCode.environmentVariables in %s lists %s twice", path, name)
			}
			c.env[name] = value
		}
		return c, nil
	}
	raw, ok := c.root["env"]
	if !ok {
		return c, nil
	}
	if err := json.Unmarshal(raw, &c.env); err != nil {
		return nil, fmt.Errorf("the env object in %s is not a map of strings", path)
	}
	return c, nil
}

// setEnv records one variable in the in-memory copy; the file is only
// written once at the end, after a backup.
func (c *configFile) setEnv(name, value string) error {
	c.env[name] = value
	if !c.vscode {
		raw, err := json.Marshal(c.env)
		if err != nil {
			return err
		}
		c.root["env"] = raw
		return nil
	}
	var list []map[string]json.RawMessage
	if raw, ok := c.root["claudeCode.environmentVariables"]; ok {
		if err := json.Unmarshal(raw, &list); err != nil {
			return err
		}
	}
	nameJSON, _ := json.Marshal(name)
	valueJSON, _ := json.Marshal(value)
	for _, entry := range list {
		var existing string
		if json.Unmarshal(entry["name"], &existing) == nil && existing == name {
			entry["value"] = valueJSON
			raw, err := json.Marshal(list)
			if err != nil {
				return err
			}
			c.root["claudeCode.environmentVariables"] = raw
			return nil
		}
	}
	list = append(list, map[string]json.RawMessage{"name": nameJSON, "value": valueJSON})
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	c.root["claudeCode.environmentVariables"] = raw
	return nil
}

func (c *configFile) write(backup bool) (string, error) {
	if err := os.MkdirAll(filepath.Dir(c.path), 0700); err != nil {
		return "", err
	}
	backupPath := ""
	if backup && c.exists {
		backupPath = c.path + ".ruang-backup-" + time.Now().Format("20060102-150405")
		data, err := os.ReadFile(c.path)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(backupPath, data, 0600); err != nil {
			return "", err
		}
	}
	data, err := json.MarshalIndent(c.root, "", "  ")
	if err != nil {
		return backupPath, err
	}
	data = append(data, '\n')
	tmp := c.path + ".ruang-tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return backupPath, err
	}
	if err := os.Rename(tmp, c.path); err != nil {
		os.Remove(tmp)
		return backupPath, err
	}
	return backupPath, nil
}

func manualResult(note string) vsMergeResult {
	return vsMergeResult{Manual: true, Note: note}
}

// mergeVSCodeConfig adds the Ruang AI model entries to whichever of
// the two existing config files already carries the user's Claude
// Code setup, without overwriting anything that is already there.
func mergeVSCodeConfig(vscodeSettings, claudeSettings, baseURL, token, model string) (vsMergeResult, error) {
	manual := func(reason string) (vsMergeResult, error) {
		return manualResult(reason + " To add Ruang AI by hand, set these environment variables for Claude Code (in ~/.claude/settings.json under \"env\", or in VS Code under claudeCode.environmentVariables): " +
			"ANTHROPIC_CUSTOM_MODEL_OPTION=" + model + ", ANTHROPIC_CUSTOM_MODEL_OPTION_NAME=\"" + ruangModelName + "\", " +
			"and, only if you do not already use your own gateway, ANTHROPIC_BASE_URL=" + baseURL + " with ANTHROPIC_AUTH_TOKEN set to the token in the Ruang AI gateway key file. " +
			"Your existing entries and default model were left untouched."), nil
	}
	vs, err := readConfigFile(vscodeSettings, true)
	if err != nil {
		return manual("Could not safely read your VS Code settings: " + err.Error() + ".")
	}
	cl, err := readConfigFile(claudeSettings, false)
	if err != nil {
		return manual("Could not safely read your Claude Code settings: " + err.Error() + ".")
	}
	files := []*configFile{cl, vs}

	// Collect the values that decide what may be added. If the two
	// files disagree about the gateway or the custom model slot, the
	// effective setup is ambiguous: do not write anything.
	lookup := func(name string) (values []string, owners []*configFile) {
		seen := map[string]bool{}
		for _, f := range files {
			if v, ok := f.env[name]; ok {
				owners = append(owners, f)
				if !seen[v] {
					seen[v] = true
					values = append(values, v)
				}
			}
		}
		return values, owners
	}
	bases, baseOwners := lookup("ANTHROPIC_BASE_URL")
	if len(bases) > 1 {
		return manual("Your VS Code and Claude Code settings point ANTHROPIC_BASE_URL at different gateways, so Ruang AI cannot tell which setup is active.")
	}
	options, optionOwners := lookup("ANTHROPIC_CUSTOM_MODEL_OPTION")
	if len(options) > 1 {
		return manual("Your VS Code and Claude Code settings define different ANTHROPIC_CUSTOM_MODEL_OPTION values, so Ruang AI cannot tell which model row is active.")
	}

	// Write into the file that already carries the setup; fall back to
	// an existing Claude Code settings file, then VS Code settings,
	// and only create ~/.claude/settings.json when neither exists.
	target := cl
	switch {
	case len(baseOwners) > 0:
		target = baseOwners[0]
	case len(optionOwners) > 0:
		target = optionOwners[0]
	case cl.exists:
		target = cl
	case vs.exists:
		target = vs
	}

	result := vsMergeResult{Target: target.path}
	add := func(name, value string) error {
		if err := target.setEnv(name, value); err != nil {
			return err
		}
		result.Added = append(result.Added, name)
		result.Changed = true
		return nil
	}

	base := ""
	if len(bases) == 1 {
		base = bases[0]
	}
	customGateway := base != "" && base != baseURL
	ruangGateway := base == baseURL

	// A provider setup without ANTHROPIC_BASE_URL (own API key, Bedrock,
	// Vertex) is also a custom setup: adding our base URL would hijack
	// it, so only the model row may be added in that case.
	providerSetup := false
	for _, name := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_MODEL", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY"} {
		if values, _ := lookup(name); len(values) > 0 && values[0] != "" {
			providerSetup = true
		}
	}
	// Custom aliases or an occupied custom-model slot mean the user
	// already runs their own routing (possibly with the base URL set
	// outside these files); never hijack that by adding our base URL.
	for _, f := range files {
		for name, value := range f.env {
			if value != "" && (strings.HasPrefix(name, "ANTHROPIC_DEFAULT_") && strings.HasSuffix(name, "_MODEL") ||
				name == "ANTHROPIC_CUSTOM_MODEL_OPTION" && value != model) {
				providerSetup = true
			}
		}
	}

	switch {
	case customGateway:
		result.Skipped = append(result.Skipped, "ANTHROPIC_BASE_URL (your existing gateway "+base+" stays in charge)")
	case providerSetup && !ruangGateway:
		result.Skipped = append(result.Skipped, "ANTHROPIC_BASE_URL (your existing provider/API-key setup stays in charge)")
	case ruangGateway:
		result.Skipped = append(result.Skipped, "ANTHROPIC_BASE_URL (already points at Ruang AI)")
	default:
		if err := add("ANTHROPIC_BASE_URL", baseURL); err != nil {
			return result, err
		}
	}

	// The token is only written when requests actually go to Ruang AI.
	// When the base URL already points here, a stale token is our own
	// entry and is refreshed; any other token is left alone.
	if ruangGateway || (!customGateway && !providerSetup) {
		tokens, _ := lookup("ANTHROPIC_AUTH_TOKEN")
		switch {
		case len(tokens) == 0:
			if err := add("ANTHROPIC_AUTH_TOKEN", token); err != nil {
				return result, err
			}
		case tokens[0] == token:
			result.Skipped = append(result.Skipped, "ANTHROPIC_AUTH_TOKEN (already set for Ruang AI)")
		case ruangGateway:
			if err := target.setEnv("ANTHROPIC_AUTH_TOKEN", token); err != nil {
				return result, err
			}
			result.Updated = append(result.Updated, "ANTHROPIC_AUTH_TOKEN (refreshed for Ruang AI)")
			result.Changed = true
		default:
			result.Skipped = append(result.Skipped, "ANTHROPIC_AUTH_TOKEN (your existing token stays)")
		}
	} else {
		result.Skipped = append(result.Skipped, "ANTHROPIC_AUTH_TOKEN (not needed while your own gateway is in charge)")
	}

	// The model row itself. The custom-option slot holds exactly one
	// model; if another model already occupies it, keep that model.
	option := ""
	if len(options) == 1 {
		option = options[0]
	}
	switch {
	case option == model:
		result.Skipped = append(result.Skipped, "ANTHROPIC_CUSTOM_MODEL_OPTION (Ruang AI model row already present)")
		for name, value := range map[string]string{
			"ANTHROPIC_CUSTOM_MODEL_OPTION_NAME":        ruangModelName,
			"ANTHROPIC_CUSTOM_MODEL_OPTION_DESCRIPTION": ruangModelDesc,
		} {
			if values, _ := lookup(name); len(values) == 0 {
				if err := add(name, value); err != nil {
					return result, err
				}
			}
		}
	case option != "":
		result.Skipped = append(result.Skipped, "ANTHROPIC_CUSTOM_MODEL_OPTION (slot already used by "+option+"; replace it by hand if you want the Ruang AI row instead)")
	default:
		for _, entry := range [][2]string{
			{"ANTHROPIC_CUSTOM_MODEL_OPTION", model},
			{"ANTHROPIC_CUSTOM_MODEL_OPTION_NAME", ruangModelName},
			{"ANTHROPIC_CUSTOM_MODEL_OPTION_DESCRIPTION", ruangModelDesc},
		} {
			if values, _ := lookup(entry[0]); len(values) > 0 {
				result.Skipped = append(result.Skipped, entry[0]+" (your existing value stays)")
				continue
			}
			if err := add(entry[0], entry[1]); err != nil {
				return result, err
			}
		}
	}

	result.Skipped = append(result.Skipped, "your default model and model aliases (unchanged)")

	switch {
	case customGateway || providerSetup:
		result.Note = "Your existing setup was kept. Claude Code sends every model to one gateway, so the Ruang AI row only answers locally if your current gateway/provider routes \"" + model + "\" to " + baseURL + " (add Ruang AI as a provider in your gateway, using the token from the Ruang AI gateway key file); otherwise keep using your current models in this window."
	case ruangGateway:
		result.Note = "Pick \"" + ruangModelName + "\" in the Claude Code model picker to use the local model."
	default:
		result.Note = "No existing gateway was found, so Claude Code now talks to Ruang AI locally. Pick \"" + ruangModelName + "\" in the model picker; remove the ANTHROPIC_BASE_URL entry to go back to your previous sign-in."
	}

	if !result.Changed {
		sort.Strings(result.Skipped)
		return result, nil
	}
	backup, err := target.write(true)
	result.Backup = backup
	if err != nil {
		return result, err
	}
	sort.Strings(result.Added)
	sort.Strings(result.Skipped)
	return result, nil
}

// loadGatewayKey keeps the local gateway token stable across restarts
// so a merged VS Code / gateway configuration keeps working. The key
// file lives in the user's config directory with owner-only access.
func loadGatewayKey(dir string) string {
	path := filepath.Join(dir, "gateway.key")
	if data, err := os.ReadFile(path); err == nil {
		if saved := strings.TrimSpace(string(data)); len(saved) >= 32 {
			return saved
		}
	}
	fresh := random()
	if err := os.MkdirAll(dir, 0700); err == nil {
		_ = os.WriteFile(path, []byte(fresh+"\n"), 0600)
	}
	return fresh
}

func persistedGatewayKey() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return random()
	}
	return loadGatewayKey(filepath.Join(dir, "RuangAI"))
}
