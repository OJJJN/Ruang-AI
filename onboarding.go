package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"ruang/compatibility"
	"runtime"
	"strings"
)

type deviceInfo struct {
	CPU, GPU, OS, Arch                              string
	Threads, TotalMiB, AvailableMiB, VRAM, FreeVRAM int
	DiskFree                                        int64
	Ollama                                          bool
	OllamaInstalled, OllamaRunning                  bool
	OllamaVersion                                   string
	Options                                         []starter
}
type starter struct {
	Tag       string
	Size      int64
	Installed bool
	Fit       compatibility.Fit
}

func inspectPC(a State) deviceInfo {
	d := systemInfo()
	d.OllamaInstalled = !engineMissing()
	d.OllamaRunning = a.Engine
	d.OllamaVersion = a.OllamaVersion
	if d.OllamaVersion == "" && d.OllamaInstalled {
		d.OllamaVersion = engineVersion()
	}
	d.Ollama = d.OllamaInstalled || d.OllamaRunning
	d.Threads = runtime.NumCPU()
	d.OS = runtime.GOOS
	d.Arch = runtime.GOARCH
	d.VRAM = a.Total
	d.FreeVRAM = a.Free
	d.Options = starterOptions(d, a)
	return d
}
func starterOptions(d deviceInfo, a State) []starter {
	hw := compatibility.Device{RAMFree: d.AvailableMiB, VRAMFree: d.FreeVRAM, CPU: a.CPU, GPU: a.GPU, Backend: "cpu"}
	if d.VRAM > 0 {
		hw.Backend = "dedicated"
	}
	for i, tag := range tags {
		m, _ := compatibility.Lookup(tag)
		d.Options = append(d.Options, starter{tag, m.Bytes, a.Ready[i], compatibility.Estimate(m, hw, 4096, "balanced")})
	}
	return d.Options
}

type selection struct {
	Tags                   []string
	Confirm, InstallOllama bool
}

func selectedModels(p selection, a State) ([]string, int64, error) {
	var out []string
	var total int64
	if !p.Confirm || len(p.Tags) == 0 || len(p.Tags) > len(tags) {
		return nil, 0, errors.New("Select at least one model and confirm the download.")
	}
	seen := map[string]bool{}
	for _, tag := range p.Tags {
		found := false
		for i, t := range tags {
			if tag != t {
				continue
			}
			found = true
			if seen[tag] || a.Ready[i] {
				break
			}
			seen[tag] = true
			out = append(out, t)
			m, _ := compatibility.Lookup(t)
			total += m.Bytes
			break
		}
		if !found {
			return nil, 0, errors.New("Unknown starter model. Refresh the list and try again.")
		}
	}
	return out, total, nil
}

const diskReserve int64 = 2 << 30

func setupAPI(w http.ResponseWriter, r *http.Request) {
	var p selection
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&p) != nil {
		http.Error(w, "Review your model selection first.", 400)
		return
	}
	_, size, e := selectedModels(p, snapshot())
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	if err := checkSpace(storageFree(), size+diskReserve); err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	// Pass the full selection so already-installed models are
	// reported as skipped instead of silently disappearing.
	if e := setup(p.Tags, p.InstallOllama); e != nil {
		http.Error(w, e.Error(), 409)
	}
}
func readyModel(a State, t string) bool {
	for _, m := range a.Local {
		if strings.EqualFold(t, m.Name) {
			return true
		}
	}
	for i, k := range tags {
		if k == t {
			return a.Ready[i]
		}
	}
	return false
}

func checkSpace(free, need int64) error {
	if free < 0 {
		return errors.New("Could not check available storage. Check the drive and retry.")
	}
	if free < need {
		return fmt.Errorf("Free at least %d more MiB and try again.", (need-free+(1<<20)-1)>>20)
	}
	return nil
}
