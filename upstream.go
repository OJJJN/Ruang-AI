package main

// When Claude Code already routes through the user's own gateway
// (for example Garuda / 9Router), adding a Ruang AI picker row is not
// enough: Claude Code sends every model to that one gateway, which
// does not know the local model tag and answers "model may not
// exist". So Ruang AI sits in front of that gateway as a local
// proxy: ANTHROPIC_BASE_URL points at Ruang AI, requests for the
// local model are served by Ollama, and every other model is
// forwarded to the user's gateway with their original token,
// unchanged. The snapshot taken before switching doubles as the
// upstream record and as the exact restore source.

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type upstreamGateway struct {
	BaseURL string
	Token   string
}

// switchSnapshot is the on-disk record of a Claude Code switch:
// the exact env values of both settings files before switching,
// plus the gateway requests for non-local models forward to.
type switchSnapshot struct {
	Files    map[string]map[string]*string `json:"files"`
	Upstream *upstreamGateway              `json:"upstream,omitempty"`
}

// upstreamSnapshotPath is where the switch snapshot lives; tests
// point it at a fixture.
var upstreamSnapshotPath = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "ruang-ai-switch-backup.json")
}()

func loadSwitchSnapshot(path string) (*switchSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var snap switchSnapshot
	if json.Unmarshal(data, &snap) == nil && snap.Files != nil {
		return &snap, nil
	}
	// Legacy snapshot (beta 5/6): a flat env map for the Claude
	// settings file only.
	var legacy map[string]*string
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, err
	}
	snap = switchSnapshot{Files: map[string]map[string]*string{}}
	if home, err := os.UserHomeDir(); err == nil {
		snap.Files[filepath.Join(home, ".claude", "settings.json")] = legacy
	}
	if base := legacy["ANTHROPIC_BASE_URL"]; base != nil && *base != "" {
		up := &upstreamGateway{BaseURL: *base}
		if token := legacy["ANTHROPIC_AUTH_TOKEN"]; token != nil {
			up.Token = *token
		}
		snap.Upstream = up
	}
	return &snap, nil
}

// loadUpstreamGateway returns the gateway non-local Claude Code
// models forward to, or nil when no switch is active. Only https
// gateways (and http on loopback, like a local 9Router) are ever
// forwarded to, and never back to Ruang AI itself.
func loadUpstreamGateway() *upstreamGateway {
	if upstreamSnapshotPath == "" {
		return nil
	}
	snap, err := loadSwitchSnapshot(upstreamSnapshotPath)
	if err != nil || snap.Upstream == nil {
		return nil
	}
	up := snap.Upstream
	parsed, err := url.Parse(strings.TrimSuffix(up.BaseURL, "/"))
	if err != nil || parsed.Host == "" || parsed.Host == addr {
		return nil
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLoopbackHost(parsed.Hostname())) {
		return nil
	}
	up.BaseURL = strings.TrimSuffix(up.BaseURL, "/")
	return up
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
