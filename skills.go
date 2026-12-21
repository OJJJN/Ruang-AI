package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed runtime/export.py
var exportScript string
var audit = func() map[string][3]string {
	b, _ := assets.ReadFile("assets/audit.mjs")
	a := map[string][3]string{}
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("window.SkillAudit=")), &a) != nil || len(a) != 185 {
		panic("skill audit mismatch")
	}
	return a
}()

type wheel struct{ Package, Hash string }

var wheels = map[string]wheel{
	"txt":  {"pyfiglet==1.0.4", "65b57b7a8e1dff8a67dc8e940a117238661d5e14c3e49121032bd404d9b2b39f"},
	"docx": {"python-docx==1.2.0", "3fd478f3250fbbbfd3b94fe1e985955737c145627498896a8a6bf81f4baf66c7"},
	"pdf":  {"reportlab==4.4.9", "68e2d103ae8041a37714e8896ec9b79a1c1e911d68c3bd2ea17546568cf17bfd"},
}

func packBase() string {
	d, _ := os.UserCacheDir()
	return filepath.Join(d, "RuangAI", "skill-packs", "py314")
}
func packPath(f string) string {
	if w, ok := wheels[f]; ok {
		return filepath.Join(packBase(), w.Package+"-"+w.Hash[:10])
	}
	return ""
}
func packReady(f string) bool {
	p := packPath(f)
	return p == "" || fileExists(filepath.Join(p, ".verified"))
}
func skillState() obj {
	state := obj{}
	for n, a := range audit {
		if a[1] != "" {
			state[n] = obj{"ready": packReady(a[1]), "package": wheels[a[1]].Package}
		}
	}
	return state
}
func renderFile(ctx context.Context, f, dir, text string) ([]byte, error) {
	if bundleDir() == "" {
		return nil, errors.New("Install the full Windows package for file creation")
	}
	cmd := command(ctx, python(), "-I", "-B", "-c", pyStart("helpers")+exportScript, f, dir)
	cmd.Stdin = strings.NewReader(text)
	b, e := cmd.Output()
	if e != nil || len(b) == 0 {
		return nil, fmt.Errorf("Could not render %s. Check the answer format or repair the package.", f)
	}
	return b, nil
}
func skillAction(ctx context.Context, op, name, text string) (any, error) {
	a, ok := audit[name]
	f := a[1]
	if !ok || f == "" {
		return nil, errors.New("No file adapter for this skill")
	}
	if !installing.TryLock() {
		return nil, errors.New("Another skill setup is running")
	}
	defer installing.Unlock()
	p := packPath(f)
	if op == "remove" {
		if p == "" {
			return nil, errors.New("This library is bundled")
		}
		return obj{}, os.RemoveAll(p)
	}
	if !gen.TryLock() {
		return nil, errors.New("Wait for the active model request to finish")
	}
	defer gen.Unlock()
	if op == "export" {
		if !packReady(f) {
			return nil, errors.New("Prepare the skill first")
		}
		if len(text) > 240000 || strings.TrimSpace(text) == "" {
			return nil, errors.New("Empty or oversized answer")
		}
		return renderFile(ctx, f, p, text)
	}
	if op != "prepare" {
		return nil, errors.New("Unknown action")
	}
	if packReady(f) {
		return obj{"ready": true}, nil
	}
	if bundleDir() == "" {
		return nil, errors.New("Use the full installer")
	}
	base := packBase()
	if e := checkSpace(diskAt(base), diskReserve+(256<<20)); e != nil {
		return nil, e
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		s := snapshot()
		if s.Installing || s.Downloading != "" {
			return nil, errors.New("Finish model downloads before installing a skill")
		}
		if s.CPU < 85 && s.RAM < 88 && freeRAM() >= 1024 {
			break
		}
		if time.Now().After(deadline) {
			return nil, errors.New("PC busy. Free memory or close other work and retry")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	if e := os.MkdirAll(base, 0700); e != nil {
		return nil, e
	}
	tmp, e := os.MkdirTemp(base, "install-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(tmp)
	w := wheels[f]
	target := filepath.Join(tmp, "lib")
	cmd := command(ctx, binary("uv"), "--no-config", "--no-cache", "pip", "install", "--python", python(), "--target", target, "--no-deps", "--only-binary", ":all:", "--require-hashes", "--index-url", "https://pypi.org/simple", "-r", "-")
	cmd.Stdin = strings.NewReader(w.Package + " --hash=sha256:" + w.Hash + "\n")
	cmd.Env = append(os.Environ(), "UV_CONCURRENT_DOWNLOADS=1", "UV_CONCURRENT_INSTALLS=1", "TEMP="+tmp, "TMP="+tmp, "TMPDIR="+tmp)
	if e = cmd.Run(); e != nil {
		return nil, errors.New("Download or verification failed. Check PyPI access and retry")
	}
	if _, e = renderFile(ctx, f, target, "Ruang AI"); e != nil {
		return nil, e
	}
	if e = os.WriteFile(filepath.Join(target, ".verified"), []byte(w.Hash), 0600); e != nil {
		return nil, e
	}
	if e = os.Rename(target, p); e != nil {
		return nil, e
	}
	return obj{"ready": true}, nil
}
