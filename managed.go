package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type peer struct {
	name  string
	cmd   *exec.Cmd
	input io.WriteCloser
	scan  *bufio.Scanner
	id    int
	timer *time.Timer
	done  chan struct{}
}

var managed struct {
	sync.Mutex
	active *peer
}

func stopPeer() {
	p := managed.active
	if p == nil {
		return
	}
	managed.active = nil
	if p.timer != nil {
		p.timer.Stop()
	}
	p.input.Close()
	select {
	case <-p.done:
	case <-time.After(2 * time.Second):
		p.cmd.Process.Kill()
	}
}
func disconnect() { managed.Lock(); defer managed.Unlock(); stopPeer() }
func openPeer(name, dir string) (*peer, error) {
	base := filepath.Join(homeTools(), "node", "node_modules")
	var cmd *exec.Cmd
	switch name {
	case "MarkItDown":
		if bundleDir() != "" {
			cmd = command(root, python(), "-I", "-B", "-c", pyStart("helpers")+"from markitdown_mcp.__main__ import main;main()")
		} else {
			cmd = command(root, binary("uv"), "tool", "run", "markitdown-mcp==0.0.1a9")
		}
	case "Serena":
		if !filepath.IsAbs(dir) {
			return nil, errors.New("Enter an absolute project path")
		}
		args := []string{"start-mcp-server", "--project", dir, "--enable-web-dashboard", "false", "--enable-gui-log-window", "false"}
		if bundleDir() != "" {
			cmd = command(root, python(), append([]string{"-I", "-B", "-c", pyStart("helpers") + "from serena.cli import top_level;top_level()"}, args...)...)
		} else {
			cmd = command(root, binary("uv"), append([]string{"tool", "run", "--from", "serena-agent==2.1.0", "serena"}, args...)...)
		}
	case "Browser":
		cmd = command(root, binary("node"), filepath.Join(base, "@playwright", "mcp", "cli.js"), "--headless", "--isolated", "--browser", "msedge")
	case "Notion", "Atlassian":
		endpoint := "https://mcp.notion.com/mcp"
		if name == "Atlassian" {
			endpoint = "https://mcp.atlassian.com/v1/mcp"
		}
		cmd = command(root, binary("node"), filepath.Join(base, "mcp-remote", "dist", "proxy.js"), endpoint)
	default:
		return nil, errors.New("Unknown helper")
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	p := &peer{name: name + "|" + dir, cmd: cmd, input: in, scan: bufio.NewScanner(out), done: make(chan struct{})}
	p.scan.Buffer(nil, 8<<20)
	go func() { cmd.Wait(); close(p.done) }()
	return p, nil
}
func (p *peer) rpc(method string, params obj) (obj, error) {
	p.id++
	v := obj{"jsonrpc": "2.0", "method": method, "params": params}
	if method != "notifications/initialized" {
		v["id"] = p.id
	}
	if err := json.NewEncoder(p.input).Encode(v); err != nil || v["id"] == nil {
		return nil, err
	}
	for p.scan.Scan() {
		var r struct {
			ID     int
			Result obj
			Error  *struct{ Message string }
		}
		if json.Unmarshal(p.scan.Bytes(), &r) != nil || r.ID != p.id {
			continue
		}
		if r.Error != nil {
			return nil, errors.New(r.Error.Message)
		}
		return r.Result, nil
	}
	return nil, errors.New("Helper stopped. Check prerequisites and reconnect.")
}
func managedCall(ctx context.Context, service, dir, name string, args obj) (obj, error) {
	if !managed.TryLock() {
		return nil, errors.New("Another helper is busy")
	}
	defer managed.Unlock()
	p := managed.active
	if p != nil && p.name != service+"|"+dir {
		stopPeer()
		p = nil
	}
	fresh := p == nil
	if fresh {
		var err error
		p, err = openPeer(service, dir)
		if err != nil {
			return nil, err
		}
		managed.active = p
	}
	if p.timer != nil {
		p.timer.Stop()
	}
	type response struct {
		v obj
		e error
	}
	done := make(chan response, 1)
	go func() {
		if fresh {
			_, e := p.rpc("initialize", obj{"protocolVersion": "2025-06-18", "clientInfo": obj{"name": "RuangAI", "version": "0.4.0"}, "capabilities": obj{}})
			if e == nil {
				_, e = p.rpc("notifications/initialized", obj{})
			}
			if e != nil {
				done <- response{nil, e}
				return
			}
		}
		method, params := "tools/list", obj{}
		if name != "" {
			method = "tools/call"
			params = obj{"name": name, "arguments": args}
		}
		v, e := p.rpc(method, params)
		done <- response{v, e}
	}()
	select {
	case <-ctx.Done():
		stopPeer()
		return nil, ctx.Err()
	case r := <-done:
		if r.e != nil {
			stopPeer()
		} else {
			var timer *time.Timer
			timer = time.AfterFunc(4*time.Minute, func() {
				managed.Lock()
				defer managed.Unlock()
				if managed.active == p && p.timer == timer {
					stopPeer()
				}
			})
			p.timer = timer
		}
		return r.v, r.e
	}
}
