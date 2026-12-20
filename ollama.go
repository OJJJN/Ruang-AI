package main

// Ollama engine lifecycle and model downloads.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func call(ctx context.Context, path string, data any) (*http.Response, error) {
	var b io.Reader
	method := "GET"
	if data != nil {
		j, _ := json.Marshal(data)
		b = bytes.NewReader(j)
		method = "POST"
	}
	req, e := http.NewRequestWithContext(ctx, method, api+"/api/"+path, b)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := http.DefaultClient.Do(req)
	if e == nil && res.StatusCode >= 400 {
		defer res.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 700))
		return nil, fmt.Errorf("%s %s", res.Status, msg)
	}
	return res, e
}
func refresh() bool {
	ctx, c := context.WithTimeout(root, 3*time.Second)
	defer c()
	res, e := call(ctx, "tags", nil)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	var v struct{ Models []modelFile }
	if json.NewDecoder(res.Body).Decode(&v) != nil {
		return false
	}
	mu.Lock()
	defer mu.Unlock()
	s.Engine = true
	s.Local = nil
	for _, m := range v.Models {
		if validLocal(m) {
			s.Local = append(s.Local, m)
		}
	}
	for i, t := range tags {
		s.Ready[i] = false
		for _, m := range v.Models {
			if strings.EqualFold(t, m.Name) {
				s.Ready[i] = true
				s.Errors[i] = ""
			}
		}
	}
	return true
}
func boot(allowInstall bool) error {
	if refresh() {
		return nil
	}
	if allowInstall && engineMissing() {
		stage("Installing Ollama with WinGet…")
	}
	bin, e := enginePath(allowInstall)
	if e != nil {
		return e
	}
	stage("Starting local engine…")
	child = command(root, bin, "serve")
	child.Env = append(os.Environ(), "OLLAMA_HOST="+strings.TrimPrefix(api, "http://"), "OLLAMA_MAX_LOADED_MODELS=1", "OLLAMA_NUM_PARALLEL=1", "OLLAMA_NO_CLOUD=1", "OLLAMA_KEEP_ALIVE=90s", "OLLAMA_CONTEXT_LENGTH=32768", "OLLAMA_FLASH_ATTENTION=1", "OLLAMA_KV_CACHE_TYPE=q8_0")
	if e = child.Start(); e != nil {
		return e
	}
	go child.Wait()
	for i := 0; i < 90; i++ {
		time.Sleep(500 * time.Millisecond)
		if refresh() {
			return nil
		}
	}
	return errors.New("Could not start Ollama. Update Ollama and retry.")
}
func pullName(tag string) error {
	ctx, c := context.WithTimeout(root, 12*time.Hour)
	defer c()
	res, e := call(ctx, "pull", map[string]any{"model": tag, "stream": true})
	if e != nil {
		return e
	}
	defer res.Body.Close()
	d := json.NewDecoder(res.Body)
	for {
		var p struct {
			Status, Error    string
			Total, Completed int64
		}
		if e = d.Decode(&p); e != nil {
			return e
		}
		if p.Error != "" {
			return errors.New(p.Error)
		}
		if p.Status == "success" {
			return nil
		}
		mu.Lock()
		s.Stage = p.Status
		if p.Total > 0 {
			s.Percent = int(p.Completed * 100 / p.Total)
		}
		mu.Unlock()
	}
}
func setup(chosen []string, allowInstall bool) error {
	mu.Lock()
	if s.Installing || s.Busy {
		mu.Unlock()
		return errors.New("Wait for the current task to finish.")
	}
	if !s.Engine && !allowInstall && engineMissing() {
		mu.Unlock()
		return errors.New("Ollama not found. Check your PC and review setup again.")
	}
	s.Installing = true
	s.Stage = "Checking Ollama…"
	s.Percent = 0
	mu.Unlock()
	go func() {
		defer func() { mu.Lock(); s.Installing = false; s.Downloading = ""; s.Current = -1; mu.Unlock() }()
		if err := boot(allowInstall); err != nil {
			stage(err.Error())
			return
		}
		failed := ""
		for _, t := range chosen {
			if readyModel(snapshot(), t) {
				continue
			}
			i := -1
			for j, k := range tags {
				if k == t {
					i = j
					break
				}
			}
			mu.Lock()
			s.Current = i
			s.Downloading = t
			s.Percent = 0
			s.Stage = "Connecting…"
			if i >= 0 {
				s.Errors[i] = ""
			}
			mu.Unlock()
			err := pullName(t)
			mu.Lock()
			if err != nil {
				failed = "Download failed for " + t + ". " + err.Error()
				if i >= 0 {
					s.Errors[i] = err.Error()
				}
			} else if i >= 0 {
				s.Ready[i] = true
			}
			mu.Unlock()
			refresh()
		}
		if failed != "" {
			stage(failed)
		} else {
			stage("Ollama ready")
		}
	}()
	return nil
}
func monitor() {
	for root.Err() == nil {
		m := readStats()
		mu.Lock()
		s.Metrics = m
		mu.Unlock()
		if snapshot().Engine && gen.TryLock() {
			ctx, c := context.WithTimeout(root, 2*time.Second)
			res, e := call(ctx, "ps", nil)
			if e == nil {
				var v struct{ Models []modelFile }
				if json.NewDecoder(res.Body).Decode(&v) == nil && len(v.Models) == 0 {
					mu.Lock()
					s.Loaded = -1
					mu.Unlock()
				}
				res.Body.Close()
			}
			c()
			gen.Unlock()
		}
		time.Sleep(3 * time.Second)
	}
}
func unload() error {
	a := snapshot()
	if a.Loaded < 0 {
		return nil
	}
	ctx, c := context.WithTimeout(root, 12*time.Second)
	defer c()
	res, e := call(ctx, "generate", map[string]any{"model": activeTag(a), "keep_alive": 0, "stream": false})
	if e != nil {
		return e
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	mu.Lock()
	s.Loaded = -1
	mu.Unlock()
	return nil
}
