package main

import (
	"context"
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
func engineVersion() string {
	bin := findEngine()
	if bin == "" {
		return ""
	}
	ctx, c := context.WithTimeout(root, 5*time.Second)
	defer c()
	b, e := command(ctx, bin, "--version").Output()
	if e != nil {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(string(b)))
	if len(fields) == 0 {
		return ""
	}
	return fields[len(fields)-1]
}
func enginePath(allowInstall bool, onWait func(time.Duration)) (string, error) {
	if p := findEngine(); p != "" {
		return p, nil
	}
	if !allowInstall {
		return "", errors.New("Ollama is missing. Open Models to review setup.")
	}
	ctx, c := context.WithTimeout(root, 45*time.Minute)
	defer c()
	done := make(chan struct{})
	go func() {
		started := time.Now()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if onWait != nil {
					onWait(time.Since(started))
				}
			}
		}
	}()
	command(ctx, "winget.exe", "install", "--id", "Ollama.Ollama", "--exact", "--source", "winget", "--silent", "--disable-interactivity", "--accept-source-agreements", "--accept-package-agreements").Run()
	close(done)
	if p := findEngine(); p != "" {
		return p, nil
	}
	return "", errors.New("WinGet failed. Install Ollama for Windows using the link below and try again.")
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
func windowsIntegrationPaths() integrationPaths {
	home, _ := os.UserHomeDir()
	codexHome := os.Getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}
	configDir, _ := os.UserConfigDir()
	return integrationPaths{
		VSCodeSettings:     filepath.Join(os.Getenv("APPDATA"), "Code", "User", "settings.json"),
		ClaudeSettings:     filepath.Join(home, ".claude", "settings.json"),
		ChatLanguageModels: filepath.Join(os.Getenv("APPDATA"), "Code", "User", "chatLanguageModels.json"),
		CodexConfig:        filepath.Join(codexHome, "config.toml"),
		CodexProfile:       filepath.Join(codexHome, "ruang-ai.config.toml"),
		OpenCodeConfig:     filepath.Join(home, ".config", "opencode", "opencode.json"),
		OpenCodeJSONC:      filepath.Join(home, ".config", "opencode", "opencode.jsonc"),
		ContinueConfig:     filepath.Join(home, ".continue", "config.yaml"),
		GatewayKeyFile:     filepath.Join(configDir, "RuangAI", "gateway.key"),
		ExtensionsDir:      filepath.Join(home, ".vscode", "extensions"),
	}
}

func listIntegrations() []integrationTarget {
	return integrationTargets(windowsIntegrationPaths())
}

func findVSCode() string {
	for _, base := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles")} {
		p := filepath.Join(base, "Microsoft VS Code", "Code.exe")
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	return ""
}

// integrate merges the Ruang AI model into the chosen tool's existing
// configuration (see vscode.go and integrations.go for the safety
// rules) and returns a summary of what was added or left alone.
// Claude Code and Copilot also open the user's own VS Code profile;
// no separate profile is created and nothing needs setting up again.
func integrate(target string, install bool, model string) (string, error) {
	paths := windowsIntegrationPaths()
	base := "http://" + addr
	installedNote := ""
	// Consented extension install: only allowlisted official
	// Marketplace IDs, only when the user explicitly approved it in
	// the UI, via the VS Code CLI (no shell, no silent install).
	if extID, publisher := extensionForTarget(target); extID != "" && !extensionInstalled(paths.ExtensionsDir, strings.ToLower(extID)) {
		if !install {
			return "", errors.New("The " + extID + " extension by " + publisher + " is not installed. Choose the target again and approve installing it from the official VS Code Marketplace; nothing was installed or changed.")
		}
		code := findVSCode()
		if code == "" {
			return "", errors.New("Install the standard Windows edition of VS Code first.")
		}
		ctx, c := context.WithTimeout(root, 4*time.Minute)
		cli := filepath.Join(filepath.Dir(code), "resources", "app", "out", "cli.js")
		cmd := command(ctx, code, cli, "--install-extension", extID)
		cmd.Env = append(os.Environ(), "ELECTRON_RUN_AS_NODE=1")
		out, e := cmd.CombinedOutput()
		c()
		if e != nil || !extensionInstalled(paths.ExtensionsDir, strings.ToLower(extID)) {
			return "", errors.New("Extension install failed (" + extID + "). Install it from the VS Code Extensions view instead. Output: " + strings.TrimSpace(string(out)))
		}
		defer func() {}()
		installedNote = " Extension " + extID + " by " + publisher + " installed from the official VS Code Marketplace with your approval."
	}
	switch target {
	case "claude-switch", "claude-restore":
		snapshot := filepath.Join(filepath.Dir(paths.ClaudeSettings), "ruang-ai-switch-backup.json")
		var merged vsMergeResult
		var err error
		if target == "claude-switch" {
			merged, err = switchClaudeToRuang(paths.VSCodeSettings, paths.ClaudeSettings, snapshot, base, key, model)
		} else {
			merged, err = restoreClaudeGateway(paths.VSCodeSettings, paths.ClaudeSettings, snapshot)
		}
		if code := findVSCode(); code != "" {
			exec.Command(code, "--new-window").Start()
		}
		return merged.summary() + installedNote, err
	case "claude", "copilot":
		code := findVSCode()
		if code == "" {
			return "", errors.New("Install the standard Windows edition of VS Code first.")
		}
		var merged vsMergeResult
		var err error
		if target == "claude" {
			snapshot := filepath.Join(filepath.Dir(paths.ClaudeSettings), "ruang-ai-switch-backup.json")
			merged, err = integrateClaude(paths.VSCodeSettings, paths.ClaudeSettings, snapshot, base, key, model)
		} else {
			merged, err = mergeCopilotConfig(paths.ChatLanguageModels, base, key, model)
		}
		summary := merged.summary()
		if err != nil {
			return summary, err
		}
		summary += " If VS Code was already running, reload the window or start a new chat session so it re-reads the configuration."
		if e := exec.Command(code, "--new-window").Start(); e != nil {
			return summary, e
		}
		return summary + installedNote, nil
	case "codex":
		merged, err := mergeCodexConfig(paths.CodexConfig, paths.CodexProfile, base, key, model)
		return merged.summary() + installedNote, err
	case "opencode":
		merged, err := mergeOpenCodeConfig(paths.OpenCodeConfig, paths.OpenCodeJSONC, base, key, model)
		return merged.summary() + installedNote, err
	case "continue":
		merged, err := mergeContinueConfig(paths.ContinueConfig, base, key, model)
		return merged.summary(), err
	case "cline", "aider", "generic":
		return manualIntegration(target, paths, base, model) + installedNote, nil
	default:
		return "", errors.New("Unknown integration target.")
	}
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

func storageFree() int64 {
	dir := os.Getenv("OLLAMA_MODELS")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return -1
		}
		dir = filepath.Join(home, ".ollama", "models")
	}
	return diskAt(dir)
}
func diskAt(dir string) int64 {
	dir = filepath.Clean(dir)
	for {
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return -1
		}
		dir = parent
	}
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return -1
	}
	var free uint64
	ok, _, _ := k.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	if ok == 0 {
		return -1
	}
	return int64(free)
}
func systemInfo() deviceInfo {
	d := deviceInfo{CPU: os.Getenv("PROCESSOR_IDENTIFIER"), DiskFree: storageFree()}
	var m struct {
		Length, Load uint32
		Values       [7]uint64
	}
	m.Length = uint32(unsafe.Sizeof(m))
	if ok, _, _ := k.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m))); ok != 0 {
		d.TotalMiB = int(m.Values[0] >> 20)
		d.AvailableMiB = int(m.Values[1] >> 20)
	}
	ctx, c := context.WithTimeout(root, 3*time.Second)
	defer c()
	if b, e := command(ctx, "reg.exe", "query", `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "/v", "ProcessorNameString").Output(); e == nil {
		if _, name, ok := strings.Cut(string(b), "REG_SZ"); ok {
			d.CPU = strings.TrimSpace(name)
		}
	}
	if b, e := command(ctx, "nvidia-smi.exe", "--query-gpu=name", "--format=csv,noheader", "-i", "0").Output(); e == nil {
		d.GPU = strings.TrimSpace(string(b))
	}
	if d.GPU == "" {
		b, e := command(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "(Get-CimInstance Win32_VideoController).Name -join ', '").Output()
		if e == nil {
			d.GPU = strings.TrimSpace(string(b))
		}
	}
	return d
}

func launchInstaller(path string) error {
	return exec.Command(path).Start()
}
