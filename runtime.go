package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

//go:embed runtime/install.py
var installScript string

//go:embed runtime/hermes.py
var runner string

func homeTools() string {
	if d := bundleDir(); d != "" {
		return d
	}
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		d, _ = os.UserCacheDir()
	}
	return filepath.Join(d, "RuangAI", "tools")
}
func envDir() string { return filepath.Join(homeTools(), "hermes-1.0.8") }
func python() string {
	if d := bundleDir(); d != "" {
		return filepath.Join(d, "python", "python.exe")
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(envDir(), "Scripts", "python.exe")
	}
	return filepath.Join(envDir(), "bin", "python")
}
func binary(name string) string {
	if d := bundleDir(); d != "" && (name == "uv" || name == "node") {
		p := filepath.Join(d, name+".exe")
		if fileExists(p) {
			return p
		}
		return ""
	}
	if path, e := exec.LookPath(name); e == nil {
		return path
	}
	for _, dir := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Links"), filepath.Join(os.Getenv("ProgramFiles"), "nodejs")} {
		if p := filepath.Join(dir, name+".exe"); filepath.IsAbs(p) && fileExists(p) {
			return p
		}
	}
	return ""
}

var installing sync.Mutex

func setupTool(ctx context.Context, name string) error {
	if bundleDir() != "" {
		return errors.New("Run the full installer to repair built-in tools")
	}
	if !installing.TryLock() {
		return errors.New("Setup already running")
	}
	defer installing.Unlock()
	if !gen.TryLock() {
		return errors.New("Wait for generation to finish")
	}
	defer gen.Unlock()
	run := func(stage, exe string, args ...string) error {
		if command(ctx, exe, args...).Run() != nil {
			return errors.New(stage + " failed. Check network, disk space and prerequisites.")
		}
		return nil
	}
	switch name {
	case "node", "uv":
		if binary(name) != "" {
			return nil
		}
		id := "astral-sh.uv"
		if name == "node" {
			id = "OpenJS.NodeJS.LTS"
		}
		return run("WinGet", "winget", "install", "--id", id, "--exact", "--source", "winget", "--accept-source-agreements", "--accept-package-agreements")
	case "helpers":
		node := binary("node")
		if node == "" {
			return errors.New("Install Node.js first")
		}
		npm := filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js")
		if runtime.GOOS != "windows" {
			npm = binary("npm")
		}
		return run("Installing browser and OAuth helpers", node, npm, "install", "--prefix", filepath.Join(homeTools(), "node"), "--ignore-scripts", "--no-audit", "--no-fund", "@playwright/mcp@0.0.88", "mcp-remote@0.19.0")
	case "hermes":
		if fileExists(filepath.Join(envDir(), "verified")) && fileExists(python()) {
			return nil
		}
		uv := binary("uv")
		if uv == "" {
			return errors.New("Install uv first")
		}
		if !fileExists(python()) {
			if e := run("Creating Hermes environment", uv, "venv", "--python", "3.14", envDir()); e != nil {
				return e
			}
		}
		if e := run("Downloading and checking Hermes", python(), "-I", "-c", installScript, envDir()); e != nil {
			return e
		}
		if e := run("Installing Hermes dependencies", uv, "pip", "install", "--python", python(), "-e", filepath.Join(envDir(), "hermes-agent-1.0.8")); e != nil {
			return e
		}
		return os.WriteFile(filepath.Join(envDir(), "verified"), []byte("1.0.8"), 0600)
	}
	return errors.New("Unknown tool")
}
func hermesRun(ctx context.Context, in Input, model string, msgs []Msg) (string, error) {
	if !fileExists(filepath.Join(envDir(), "verified")) {
		return "", errors.New("Install Hermes in Plugins first")
	}
	if len(in.Images) > 0 {
		return "", errors.New("Hermes currently accepts text only")
	}
	ctx, c := context.WithTimeout(ctx, 4*time.Minute)
	defer c()
	limit := 4
	if in.Profile == "eco" {
		limit = 2
	} else if in.Profile == "performance" {
		limit = 6
	}
	data, _ := json.Marshal(obj{"model": model, "limit": limit, "url": api + "/v1", "system": msgs[0].Content, "messages": msgs[1:], "web": in.HermesWeb})
	cmd := command(ctx, python(), "-I", "-B", "-c", pyStart("core")+runner)
	cmd.Stdin = bytes.NewReader(data)
	out, e := cmd.Output()
	var v struct{ Text string }
	if e != nil || json.Unmarshal(out, &v) != nil || v.Text == "" {
		return "", errors.New("Hermes could not finish. Check the runtime, model tool support and web provider. Try regular chat.")
	}
	return v.Text, nil
}
