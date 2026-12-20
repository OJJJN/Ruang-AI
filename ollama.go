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
	"ruang/compatibility"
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
		mu.Lock()
		s.OllamaRunning = false
		s.OllamaInstalled = !engineMissing()
		mu.Unlock()
		return false
	}
	defer res.Body.Close()
	var v struct{ Models []modelFile }
	if json.NewDecoder(res.Body).Decode(&v) != nil {
		return false
	}
	version := ""
	if vres, ve := call(ctx, "version", nil); ve == nil {
		var vv struct{ Version string }
		if json.NewDecoder(vres.Body).Decode(&vv) == nil {
			version = vv.Version
		}
		vres.Body.Close()
	}
	mu.Lock()
	defer mu.Unlock()
	s.Engine = true
	s.OllamaRunning = true
	s.OllamaInstalled = true
	if version != "" {
		s.OllamaVersion = version
	}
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

func ollamaLabel(a State) string {
	if a.OllamaVersion != "" {
		return "Ollama " + a.OllamaVersion
	}
	return "Ollama"
}

// boot makes sure Ollama is installed (only when allowInstall) and
// responding, reporting each stage as it happens. report receives
// how many boot stages are fully finished; a stage that is still
// running (WinGet gives no percent, engine start is a wait) does not
// count until it completes, so overall progress never invents work.
func boot(allowInstall bool, report func(done float64, step, stage, detail string)) error {
	report(0, "checking-ollama", "Checking Ollama…", "Looking for an existing installation and a running engine")
	if refresh() {
		report(1, "checking-ollama", ollamaLabel(snapshot())+" is already installed and running", "")
		return nil
	}
	installed := !engineMissing()
	done := 1.0 // the check itself is finished
	if !installed && !allowInstall {
		return errors.New("Ollama is not installed. Check your PC and review setup again.")
	}
	if !installed {
		report(done, "installing-ollama", "Ollama is not installed. Installing with WinGet…", "WinGet does not report a percent; this can take a few minutes")
	} else {
		version := engineVersion()
		detail := "Installed but not running"
		if version != "" {
			detail = "Version " + version + " installed but not running"
		}
		report(done, "starting-engine", "Ollama found. Starting the local engine…", detail)
	}
	bin, e := enginePath(allowInstall, func(elapsed time.Duration) {
		report(done, "installing-ollama", "Installing Ollama with WinGet…",
			fmt.Sprintf("%s elapsed · WinGet does not report a percent", elapsed.Round(time.Second)))
	})
	if e != nil {
		return e
	}
	if !installed {
		done++
		report(done, "starting-engine", "Ollama installed. Starting the local engine…", "")
	}
	child = command(root, bin, "serve")
	child.Env = append(os.Environ(), "OLLAMA_HOST="+strings.TrimPrefix(api, "http://"), "OLLAMA_MAX_LOADED_MODELS=1", "OLLAMA_NUM_PARALLEL=1", "OLLAMA_NO_CLOUD=1", "OLLAMA_KEEP_ALIVE=90s", "OLLAMA_CONTEXT_LENGTH=32768", "OLLAMA_FLASH_ATTENTION=1", "OLLAMA_KV_CACHE_TYPE=q8_0")
	if e = child.Start(); e != nil {
		return e
	}
	go child.Wait()
	started := time.Now()
	for i := 0; i < 90; i++ {
		time.Sleep(500 * time.Millisecond)
		if refresh() {
			report(done+1, "starting-engine", ollamaLabel(snapshot())+" is running", "")
			return nil
		}
		if i%4 == 3 {
			report(done, "starting-engine", "Waiting for Ollama to respond…",
				fmt.Sprintf("%s elapsed", time.Since(started).Round(time.Second)))
		}
	}
	return errors.New("Could not start Ollama. Update Ollama and retry.")
}

// pullName downloads one model, reporting real bytes across all
// layers (Ollama streams per-layer totals, so they are summed by
// digest instead of resetting the percent for every layer).
func pullName(tag string, onProgress func(status string, completed, total int64)) error {
	ctx, c := context.WithTimeout(root, 12*time.Hour)
	defer c()
	res, e := call(ctx, "pull", map[string]any{"model": tag, "stream": true})
	if e != nil {
		return e
	}
	defer res.Body.Close()
	d := json.NewDecoder(res.Body)
	layerDone := map[string]int64{}
	layerTotal := map[string]int64{}
	for {
		var p struct {
			Status, Error, Digest string
			Total, Completed      int64
		}
		if e = d.Decode(&p); e != nil {
			return e
		}
		if p.Error != "" {
			return errors.New(p.Error)
		}
		if p.Status == "success" {
			var total int64
			for _, v := range layerTotal {
				total += v
			}
			onProgress("success", total, total)
			return nil
		}
		if p.Digest != "" && p.Total > 0 {
			layerTotal[p.Digest] = p.Total
			if p.Completed > layerDone[p.Digest] {
				layerDone[p.Digest] = p.Completed
			}
		}
		var completed, total int64
		for _, v := range layerDone {
			completed += v
		}
		for _, v := range layerTotal {
			total += v
		}
		onProgress(p.Status, completed, total)
	}
}

func modelSize(tag string) int64 {
	m, _ := compatibility.Lookup(tag)
	return m.Bytes
}

// setup installs/starts Ollama when allowed and downloads the
// requested models one by one. Models that are already installed are
// reported as skipped. Overall progress is finished stages plus
// downloaded bytes over the whole plan.
func setup(requested []string, allowInstall bool) error {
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
	s.Step = "checking-ollama"
	s.Stage = "Checking Ollama…"
	s.Detail = ""
	s.Percent = 0
	s.Overall = 0
	s.ModelIndex, s.ModelTotal = 0, 0
	s.Downloaded, s.TotalDownload = 0, 0
	s.Skipped = nil
	mu.Unlock()

	unique := []string{}
	seen := map[string]bool{}
	for _, t := range requested {
		if !seen[t] {
			seen[t] = true
			unique = append(unique, t)
		}
	}

	go func() {
		defer func() {
			mu.Lock()
			s.Installing = false
			s.Downloading = ""
			s.Current = -1
			mu.Unlock()
		}()
		installed := !engineMissing()
		running := refresh()
		bootSteps := 1.0 // checking
		if !installed && allowInstall {
			bootSteps++
		}
		if !running {
			bootSteps++
		}
		planTotal := bootSteps + float64(len(unique))
		setOverall := func(done float64) int {
			if planTotal <= 0 {
				return 100
			}
			overall := int(done * 100 / planTotal)
			if overall > 99 {
				overall = 99
			}
			return overall
		}
		report := func(done float64, step, stageText, detail string) {
			mu.Lock()
			s.Step, s.Stage, s.Detail = step, stageText, detail
			s.Overall = setOverall(done)
			mu.Unlock()
		}
		if err := boot(allowInstall, report); err != nil {
			mu.Lock()
			s.Step, s.Stage, s.Detail = "failed", err.Error(), ""
			mu.Unlock()
			return
		}
		// Split the request into skipped (already installed) and
		// downloads, then fix the plan size to the real work left.
		var downloads, skipped []string
		for _, t := range unique {
			if readyModel(snapshot(), t) {
				skipped = append(skipped, t)
			} else {
				downloads = append(downloads, t)
			}
		}
		planTotal = bootSteps + float64(len(downloads))
		var totalBytes int64
		for _, t := range downloads {
			totalBytes += modelSize(t)
		}
		mu.Lock()
		s.Skipped = skipped
		s.ModelTotal = len(downloads)
		s.TotalDownload = totalBytes
		s.Overall = setOverall(bootSteps)
		if len(skipped) > 0 {
			s.Detail = "Already installed, skipped: " + strings.Join(skipped, ", ")
		}
		mu.Unlock()

		failed := ""
		var finishedBytes int64
		for idx, t := range downloads {
			i := -1
			for j, k := range tags {
				if k == t {
					i = j
					break
				}
			}
			size := modelSize(t)
			mu.Lock()
			s.Current = i
			s.Downloading = t
			s.ModelIndex = idx + 1
			s.Percent = 0
			s.Step = "downloading"
			s.Stage = fmt.Sprintf("Downloading model %d of %d: %s", idx+1, len(downloads), t)
			s.Detail = "Connecting…"
			if i >= 0 {
				s.Errors[i] = ""
			}
			mu.Unlock()
			err := pullName(t, func(status string, completed, total int64) {
				mu.Lock()
				defer mu.Unlock()
				if total > 0 {
					s.Percent = int(completed * 100 / total)
				}
				s.Detail = status
				if size == 0 && total > 0 {
					// Catalog size unknown (extra model): adopt the
					// real total Ollama reports.
					size = total
					s.TotalDownload += total
				}
				done := completed
				if size > 0 && done > size {
					done = size
				}
				s.Downloaded = finishedBytes + done
				frac := 0.0
				if total > 0 {
					frac = float64(completed) / float64(total)
					if frac > 1 {
						frac = 1
					}
				}
				s.Overall = setOverall(bootSteps + float64(idx) + frac)
			})
			if err != nil {
				failed = "Download failed for " + t + ". " + err.Error()
				mu.Lock()
				if i >= 0 {
					s.Errors[i] = err.Error()
				}
				mu.Unlock()
			} else {
				finishedBytes += size
				mu.Lock()
				s.Downloaded = finishedBytes
				s.Percent = 100
				if i >= 0 {
					s.Ready[i] = true
				}
				mu.Unlock()
			}
			refresh()
		}
		mu.Lock()
		defer mu.Unlock()
		s.ModelIndex = 0
		s.Percent = 0
		if failed != "" {
			s.Step, s.Stage = "failed", failed
			s.Detail = "Models that finished are ready; retry the failed download from Models."
			return
		}
		s.Step = "done"
		s.Overall = 100
		switch {
		case len(downloads) > 0 && len(skipped) > 0:
			s.Stage = fmt.Sprintf("Setup complete: %d downloaded, %d already installed (skipped)", len(downloads), len(skipped))
		case len(downloads) > 0:
			s.Stage = "Setup complete: all selected models are ready"
		case len(skipped) > 0:
			s.Stage = "Nothing to download: selected models are already installed"
		default:
			s.Stage = ollamaLabel(s) + " ready"
		}
		s.Detail = ""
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
