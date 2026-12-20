package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func command(c context.Context, path string, args ...string) *exec.Cmd {
	p := exec.CommandContext(c, path, args...)
	p.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return p
}
func findEngine() string {
	for _, dir := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles")} {
		p := filepath.Join(dir, "Ollama", "ollama.exe")
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	p, _ := exec.LookPath("ollama.exe")
	return p
}
func engineMissing() bool { return findEngine() == "" }
func enginePath() (string, error) {
	if p := findEngine(); p != "" {
		return p, nil
	}
	ctx, c := context.WithTimeout(root, 45*time.Minute)
	defer c()
	command(ctx, "winget.exe", "install", "--id", "Ollama.Ollama", "--exact", "--source", "winget", "--silent", "--disable-interactivity", "--accept-source-agreements", "--accept-package-agreements").Run()
	if p := findEngine(); p != "" {
		return p, nil
	}
	return "", errors.New("WinGet gagal. Pasang Ollama Windows lewat tautan di bawah dan klik Siapkan lagi.")
}
func openUI() {
	u := "http://" + addr + "/"
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		p := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			if exec.Command(p, "--app="+u).Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
}

var k = syscall.NewLazyDLL("kernel32.dll")
var prevIdle, prevTotal uint64

func readStats() Metrics {
	var m Metrics
	var mem struct {
		Length, Load uint32
		Values       [7]uint64
	}
	mem.Length = uint32(unsafe.Sizeof(mem))
	k.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&mem)))
	m.RAM = int(mem.Load)
	var idle, ker, user uint64
	k.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&ker)), uintptr(unsafe.Pointer(&user)))
	if dt := ker + user - prevTotal; dt > 0 {
		m.CPU = 100 - int((idle-prevIdle)*100/dt)
	}
	prevIdle = idle
	prevTotal = ker + user
	ctx, c := context.WithTimeout(root, 2500*time.Millisecond)
	defer c()
	b, _ := command(ctx, "nvidia-smi.exe", "--query-gpu=memory.total,memory.free,utilization.gpu,temperature.gpu", "--format=csv,noheader,nounits", "-i", "0").Output()
	v := strings.Split(string(b), ",")
	if len(v) == 4 {
		for i, p := range []*int{&m.Total, &m.Free, &m.GPU, &m.Temp} {
			*p, _ = strconv.Atoi(strings.TrimSpace(v[i]))
		}
	}
	return m
}
func launchVS() error {
	var code string
	for _, base := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles")} {
		p := filepath.Join(base, "Microsoft VS Code", "Code.exe")
		if _, e := os.Stat(p); e == nil {
			code = p
			break
		}
	}
	if code == "" {
		return errors.New("Pasang VS Code versi Windows standar terlebih dahulu.")
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "RuangAI", "VSCode")
	conf := filepath.Join(dir, "Claude")
	vars := map[string]string{"CLAUDE_CONFIG_DIR": conf, "ANTHROPIC_BASE_URL": "http://" + addr, "ANTHROPIC_AUTH_TOKEN": key, "ANTHROPIC_API_KEY": "", "ANTHROPIC_MODEL": tags[0], "ANTHROPIC_DEFAULT_SONNET_MODEL": tags[0], "ANTHROPIC_DEFAULT_OPUS_MODEL": tags[0], "ANTHROPIC_DEFAULT_HAIKU_MODEL": tags[0], "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1", "CLAUDE_CODE_MAX_OUTPUT_TOKENS": "4096", "MAX_THINKING_TOKENS": "0"}
	var env []string
	var list []map[string]string
	for k, v := range vars {
		env = append(env, k+"="+v)
		list = append(list, map[string]string{"name": k, "value": v})
	}
	save := func(path string, data any) error {
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return e
		}
		b, _ := json.MarshalIndent(data, "", "  ")
		return os.WriteFile(path, b, 0600)
	}
	if e := save(filepath.Join(conf, "settings.json"), map[string]any{"env": vars, "model": tags[0]}); e != nil {
		return e
	}
	if e := save(filepath.Join(dir, "User", "settings.json"), map[string]any{"claudeCode.disableLoginPrompt": true, "claudeCode.environmentVariables": list, "window.title": "Ruang AI Local - ${activeEditorShort}", "telemetry.telemetryLevel": "off"}); e != nil {
		return e
	}
	ext := filepath.Join(dir, "extensions")
	args := []string{"--user-data-dir", dir, "--extensions-dir", ext}
	existing, _ := filepath.Glob(filepath.Join(ext, "anthropic.claude-code-*"))
	if len(existing) == 0 {
		ctx, c := context.WithTimeout(root, 4*time.Minute)
		defer c()
		cli := filepath.Join(filepath.Dir(code), "resources", "app", "out", "cli.js")
		cmd := command(ctx, code, append(append([]string{cli}, args...), "--install-extension", "anthropic.claude-code")...)
		cmd.Env = append(os.Environ(), "ELECTRON_RUN_AS_NODE=1")
		if e := cmd.Run(); e != nil {
			p := exec.Command(code, append(args, "--new-window")...)
			p.Env = append(os.Environ(), env...)
			p.Start()
			return errors.New("Instalasi otomatis ekstensi gagal. Di jendela lokal buka Extensions, pasang Claude Code dari Anthropic, lalu muat ulang.")
		}
	}
	p := exec.Command(code, append(args, "--new-window")...)
	p.Env = append(os.Environ(), env...)
	return p.Start()
}

func freeRAM() int {
	var v struct {
		Length, Load uint32
		Values       [7]uint64
	}
	v.Length = uint32(unsafe.Sizeof(v))
	ok, _, _ := k.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&v)))
	if ok == 0 {
		return 0
	}
	return int(v.Values[1] >> 20)
}
