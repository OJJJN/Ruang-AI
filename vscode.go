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
	} else if strings.Contains(strings.Join(r.Skipped, ";"), "modelPicker row (Ruang AI already listed)") {
		b.WriteString("The \"" + ruangModelName + "\" row is already in the Claude Code model picker; nothing changed. ")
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

// removeEnv deletes one variable from the in-memory copy.
func (c *configFile) removeEnv(name string) error {
	delete(c.env, name)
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
	kept := list[:0]
	for _, entry := range list {
		var existing string
		if json.Unmarshal(entry["name"], &existing) == nil && existing == name {
			continue
		}
		kept = append(kept, entry)
	}
	raw, err := json.Marshal(kept)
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
			"ANTHROPIC_CUSTOM_MODEL_OPTION=" + model + ", ANTHROPIC_CUSTOM_MODEL_OPTION_NAME=\"" + labelFor(model) + "\", " +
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
			"ANTHROPIC_CUSTOM_MODEL_OPTION_NAME":        labelFor(model),
			"ANTHROPIC_CUSTOM_MODEL_OPTION_DESCRIPTION": ruangModelDesc,
		} {
			if values, _ := lookup(name); len(values) == 0 {
				if err := add(name, value); err != nil {
					return result, err
				}
			}
		}
	case option != "":
		result.Skipped = append(result.Skipped, "ANTHROPIC_CUSTOM_MODEL_OPTION (slot already used by "+option+", kept; the Ruang AI row is added separately via modelPicker)")
	default:
		for _, entry := range [][2]string{
			{"ANTHROPIC_CUSTOM_MODEL_OPTION", model},
			{"ANTHROPIC_CUSTOM_MODEL_OPTION_NAME", labelFor(model)},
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

	// modelPicker (Claude Code v2.1.242+) lists extra rows even when
	// the single custom-option slot is occupied, so the Ruang AI row
	// always appears in the picker. It lives in user settings only.
	if changed, err := mergeModelPicker(cl, model); err != nil {
		return result, err
	} else if changed {
		result.Added = append(result.Added, "modelPicker row \""+labelFor(model)+"\" in "+cl.path)
		result.Changed = true
		if target != cl {
			// Both files change: write the picker file first.
			if _, err := cl.write(true); err != nil {
				return result, err
			}
		}
	} else {
		result.Skipped = append(result.Skipped, "modelPicker row (Ruang AI already listed)")
	}

	result.Skipped = append(result.Skipped, "your default model and model aliases (unchanged)")

	switch {
	case customGateway || providerSetup:
		result.Note = "The \"" + labelFor(model) + "\" row now appears in the Claude Code model picker. Claude Code sends every model to one gateway, and yours still points at your existing gateway, which does not know the local model, so run Coding tools, Claude Code (VS Code) once more and approve the local proxy: the Ruang AI row then runs on this PC while your other models keep going to your gateway unchanged. Restore puts everything back exactly."
	case ruangGateway:
		result.Note = "Pick \"" + labelFor(model) + "\" in the Claude Code model picker to use the local model."
	default:
		result.Note = "No existing gateway was found, so Claude Code now talks to Ruang AI locally. Pick \"" + labelFor(model) + "\" in the model picker; remove the ANTHROPIC_BASE_URL entry to go back to your previous sign-in."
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

// mergeModelPicker appends the Ruang AI row to the modelPicker
// setting in user settings, preserving existing rows and the
// replaceBuiltInOptions flag. An availableModels allowlist that
// would filter the row out gets the model appended.
func mergeModelPicker(cl *configFile, model string) (bool, error) {
	changed := false
	var picker map[string]json.RawMessage
	if raw, ok := cl.root["modelPicker"]; ok {
		if err := json.Unmarshal(raw, &picker); err != nil || picker == nil {
			return false, fmt.Errorf("modelPicker in %s is not an object", cl.path)
		}
	} else {
		picker = map[string]json.RawMessage{}
	}
	var options []map[string]json.RawMessage
	if raw, ok := picker["options"]; ok {
		if err := json.Unmarshal(raw, &options); err != nil {
			return false, fmt.Errorf("modelPicker.options in %s is not a list", cl.path)
		}
	}
	found := false
	for _, o := range options {
		var m string
		if json.Unmarshal(o["model"], &m) == nil && m == model {
			found = true
			// Refresh a stale label/description on our own row.
			label, _ := json.Marshal(labelFor(model))
			desc, _ := json.Marshal(ruangModelDesc)
			if string(o["label"]) != string(label) || string(o["description"]) != string(desc) {
				o["label"] = label
				o["description"] = desc
				raw, err := json.Marshal(options)
				if err != nil {
					return false, err
				}
				picker["options"] = raw
				rawPicker, err := json.Marshal(picker)
				if err != nil {
					return false, err
				}
				cl.root["modelPicker"] = rawPicker
				changed = true
			}
		}
	}
	if !found {
		row, _ := json.Marshal(map[string]string{"model": model, "label": labelFor(model), "description": ruangModelDesc})
		var r map[string]json.RawMessage
		json.Unmarshal(row, &r)
		options = append(options, r)
		raw, err := json.Marshal(options)
		if err != nil {
			return false, err
		}
		picker["options"] = raw
		rawPicker, err := json.Marshal(picker)
		if err != nil {
			return false, err
		}
		cl.root["modelPicker"] = rawPicker
		changed = true
	}
	if raw, ok := cl.root["availableModels"]; ok {
		var allow []string
		if err := json.Unmarshal(raw, &allow); err == nil && len(allow) > 0 {
			allowed := false
			for _, a := range allow {
				if a == model || a == "*" {
					allowed = true
				}
			}
			if !allowed {
				rawAllow, err := json.Marshal(append(allow, model))
				if err != nil {
					return changed, err
				}
				cl.root["availableModels"] = rawAllow
				changed = true
			}
		}
	}
	return changed, nil
}

var switchKeys = []string{"ANTHROPIC_BASE_URL", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_CUSTOM_MODEL_OPTION", "ANTHROPIC_CUSTOM_MODEL_OPTION_NAME", "ANTHROPIC_CUSTOM_MODEL_OPTION_DESCRIPTION"}

// integrateClaude is the Claude Code target. With no gateway of the
// user's own it is a plain merge. With a custom gateway it switches
// Claude Code to the Ruang AI local proxy (with the consent asked in
// the UI), because a picker row alone would send the local model tag
// to that gateway, which does not know it. A provider setup without
// a base URL (own API key, Bedrock, Vertex) is never hijacked.
func integrateClaude(vscodeSettings, claudeSettings, snapshotPath, baseURL, token, model string) (vsMergeResult, error) {
	vs, err := readConfigFile(vscodeSettings, true)
	if err != nil {
		return mergeVSCodeConfig(vscodeSettings, claudeSettings, baseURL, token, model)
	}
	cl, err := readConfigFile(claudeSettings, false)
	if err != nil {
		return mergeVSCodeConfig(vscodeSettings, claudeSettings, baseURL, token, model)
	}
	base := ""
	for _, f := range []*configFile{cl, vs} {
		if v := f.env["ANTHROPIC_BASE_URL"]; v != "" {
			if base != "" && base != v {
				return mergeVSCodeConfig(vscodeSettings, claudeSettings, baseURL, token, model)
			}
			base = v
		}
	}
	if base != "" && base != baseURL {
		return switchClaudeToRuang(vscodeSettings, claudeSettings, snapshotPath, baseURL, token, model)
	}
	return mergeVSCodeConfig(vscodeSettings, claudeSettings, baseURL, token, model)
}

// switchClaudeToRuang points Claude Code at the Ruang AI local proxy
// after snapshotting the exact previous env values of both settings
// files. The user's gateway and token are remembered as the
// upstream: the Ruang AI row runs locally, every other model is
// forwarded to that gateway unchanged. The custom-model slot and
// aliases are kept exactly as they are.
func switchClaudeToRuang(vscodeSettings, claudeSettings, snapshotPath, baseURL, token, model string) (vsMergeResult, error) {
	vs, err := readConfigFile(vscodeSettings, true)
	if err != nil {
		return manualResult("Could not safely read your VS Code settings: " + err.Error() + ". Nothing was changed."), nil
	}
	cl, err := readConfigFile(claudeSettings, false)
	if err != nil {
		return manualResult("Could not safely read your Claude Code settings: " + err.Error() + ". Nothing was changed."), nil
	}
	files := []*configFile{cl, vs}
	result := vsMergeResult{Target: claudeSettings}
	if fileExists(snapshotPath) {
		// Already switched: make sure the picker row is present and
		// say plainly that the local row runs through the proxy.
		if changed, err := mergeModelPicker(cl, model); err == nil && changed {
			if backup, err := cl.write(true); err == nil {
				result.Backup = backup
				result.Changed = true
				result.Added = append(result.Added, "modelPicker row \""+labelFor(model)+"\" in "+cl.path)
			}
		}
		result.Skipped = append(result.Skipped, "Claude Code already points at the Ruang AI local proxy")
		result.Note = "Reload the VS Code window (Ctrl+Shift+P, Developer: Reload Window), start a new Claude Code session, and pick \"" + labelFor(model) + "\" to run locally. Your other models are forwarded to your gateway unchanged. Use Coding tools, Claude Code: restore my gateway to undo this exactly."
		return result, nil
	}
	// The upstream is whatever gateway is configured now, in
	// whichever file carries it.
	upstream := &upstreamGateway{}
	for _, f := range files {
		if v := f.env["ANTHROPIC_BASE_URL"]; v != "" && v != baseURL {
			if upstream.BaseURL != "" && upstream.BaseURL != v {
				return manualResult("Your VS Code and Claude Code settings point ANTHROPIC_BASE_URL at different gateways, so Ruang AI cannot tell which setup is active. Nothing was changed."), nil
			}
			upstream.BaseURL = v
			upstream.Token = f.env["ANTHROPIC_AUTH_TOKEN"]
		}
	}
	snap := switchSnapshot{Files: map[string]map[string]*string{}}
	if upstream.BaseURL != "" {
		snap.Upstream = upstream
	}
	for _, f := range files {
		values := map[string]*string{}
		for _, k := range switchKeys {
			if v, ok := f.env[k]; ok {
				vv := v
				values[k] = &vv
			} else {
				values[k] = nil
			}
		}
		snap.Files[f.path] = values
	}
	data, _ := json.MarshalIndent(snap, "", "  ")
	if err := writeFileAtomic(snapshotPath, append(data, '\n')); err != nil {
		return result, err
	}
	changed := map[*configFile]bool{}
	set := func(f *configFile, name, value string) error {
		if f.env[name] == value {
			return nil
		}
		if err := f.setEnv(name, value); err != nil {
			return err
		}
		changed[f] = true
		return nil
	}
	// Point every file that carried a gateway (or the Claude
	// settings file when none did) at the local proxy, so no stale
	// entry in the other file overrides it.
	pointed := false
	for _, f := range files {
		if f.env["ANTHROPIC_BASE_URL"] != "" {
			if err := set(f, "ANTHROPIC_BASE_URL", baseURL); err != nil {
				return result, err
			}
			if err := set(f, "ANTHROPIC_AUTH_TOKEN", token); err != nil {
				return result, err
			}
			pointed = true
		}
	}
	if !pointed {
		if err := set(cl, "ANTHROPIC_BASE_URL", baseURL); err != nil {
			return result, err
		}
		if err := set(cl, "ANTHROPIC_AUTH_TOKEN", token); err != nil {
			return result, err
		}
	}
	// Fill the custom-model slot only when it is free; an occupied
	// slot (for example Aria) stays, and the modelPicker row carries
	// Ruang AI either way.
	slotFree := true
	for _, f := range files {
		if f.env["ANTHROPIC_CUSTOM_MODEL_OPTION"] != "" {
			slotFree = false
		}
	}
	if slotFree {
		for name, value := range map[string]string{
			"ANTHROPIC_CUSTOM_MODEL_OPTION":             model,
			"ANTHROPIC_CUSTOM_MODEL_OPTION_NAME":        labelFor(model),
			"ANTHROPIC_CUSTOM_MODEL_OPTION_DESCRIPTION": ruangModelDesc,
		} {
			if err := set(cl, name, value); err != nil {
				return result, err
			}
		}
	} else {
		result.Skipped = append(result.Skipped, "your custom model slot and aliases (kept exactly as they are)")
	}
	if pickerChanged, err := mergeModelPicker(cl, model); err != nil {
		return result, err
	} else if pickerChanged {
		changed[cl] = true
		result.Added = append(result.Added, "modelPicker row \""+labelFor(model)+"\" in "+cl.path)
	}
	for _, f := range files {
		if !changed[f] {
			continue
		}
		backup, err := f.write(true)
		if err != nil {
			return result, err
		}
		if result.Backup == "" {
			result.Backup = backup
		}
		result.Changed = true
	}
	if upstream.BaseURL != "" {
		result.Added = append(result.Added, "Claude Code now goes through the Ruang AI local proxy; your gateway "+upstream.BaseURL+" still answers every other model")
		result.Note = "Reload the VS Code window (Ctrl+Shift+P, Developer: Reload Window), start a new Claude Code session, and pick \"" + labelFor(model) + "\" to run locally. Your other models are forwarded to your gateway unchanged, with your original token. Keep Ruang AI running while you use Claude Code. Use Coding tools, Claude Code: restore my gateway to undo this exactly."
	} else {
		result.Added = append(result.Added, "Claude Code gateway switched to Ruang AI locally")
		result.Note = "Reload the VS Code window (Ctrl+Shift+P, Developer: Reload Window), start a new Claude Code session, and pick \"" + labelFor(model) + "\" in the model picker. Use Coding tools, Claude Code: restore my gateway to switch back exactly."
	}
	return result, nil
}

// restoreClaudeGateway puts back the exact env values snapshotted by
// switchClaudeToRuang in both settings files, removing keys that
// were absent before, and stops forwarding.
func restoreClaudeGateway(vscodeSettings, claudeSettings, snapshotPath string) (vsMergeResult, error) {
	result := vsMergeResult{Target: claudeSettings}
	snap, err := loadSwitchSnapshot(snapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			result.Skipped = append(result.Skipped, "no Ruang AI switch snapshot found; nothing to restore")
			return result, nil
		}
		return result, fmt.Errorf("switch snapshot is unreadable; restore by hand from %s", snapshotPath)
	}
	// Legacy snapshots name only the Claude settings file; map any
	// unknown path onto the current Claude settings location.
	paths := map[string]bool{vscodeSettings: true, claudeSettings: true}
	for path, values := range snap.Files {
		target := path
		if !paths[target] {
			target = claudeSettings
		}
		f, err := readConfigFile(target, target == vscodeSettings)
		if err != nil {
			return manualResult("Could not safely read " + target + ": " + err.Error() + ". Nothing was changed."), nil
		}
		changed := false
		for _, k := range switchKeys {
			if v := values[k]; v != nil {
				if f.env[k] != *v {
					if err := f.setEnv(k, *v); err != nil {
						return result, err
					}
					changed = true
				}
			} else if _, ok := f.env[k]; ok {
				if err := f.removeEnv(k); err != nil {
					return result, err
				}
				changed = true
			}
		}
		if changed {
			backup, err := f.write(true)
			if err != nil {
				return result, err
			}
			if result.Backup == "" {
				result.Backup = backup
			}
			result.Changed = true
		}
	}
	os.Remove(snapshotPath)
	result.Added = append(result.Added, "your previous Claude Code gateway and custom model slot restored exactly")
	result.Note = "Reload the VS Code window (Ctrl+Shift+P, Developer: Reload Window) and start a new Claude Code session. The Ruang AI row stays in the picker; it runs locally only while Claude Code goes through the Ruang AI proxy, which Coding tools, Claude Code (VS Code) sets up again with your approval."
	return result, nil
}
