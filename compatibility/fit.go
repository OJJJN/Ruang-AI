// Package compatibility estimates headroom for one text request at a time.
package compatibility

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"sync"
)

//go:embed tags.json.gz
var compressed []byte

type Entry struct {
	Bytes              int64
	Context            int
	Kind, Role, Policy string
	Manifest           bool
}

var entries = sync.OnceValue(func() map[string]Entry {
	r, e := gzip.NewReader(bytes.NewReader(compressed))
	if e != nil {
		panic(e)
	}
	defer r.Close()
	var m map[string]Entry
	if e = json.NewDecoder(r).Decode(&m); e != nil {
		panic(e)
	}
	return m
})

func Lookup(tag string) (Entry, bool) { m, ok := entries()[strings.ToLower(tag)]; return m, ok }

type Device struct {
	// MiB available before loading. Shared memory is counted only as RAM.
	RAMFree, VRAMFree int
	CPU, GPU          int
	Backend           string
}
type Fit struct {
	Status  string
	NeedMiB int
	Path    string
	Manual  bool
	Reason  string
}

func Estimate(m Entry, d Device, ctx int, profile string) Fit {
	f := Fit{Status: "unknown", Manual: true, Reason: "metadata"}
	if m.Kind != "local_candidate" || m.Bytes <= 0 || ctx <= 0 || ctx > 32768 {
		return f
	}
	if m.Context > 0 && ctx > m.Context {
		f.Status = "avoid"
		f.Reason = "context"
		return f
	}
	ram, gpu, busy := 3072, 1024, 80
	switch profile {
	case "eco":
		ram, gpu, busy = 4096, 1536, 70
	case "performance":
		ram, gpu, busy = 1536, 512, 90
	case "balanced":
	default:
		return f
	}
	// Model bytes proxy weights. Additional buffer covers graph and KV uncertainty.
	size := float64(m.Bytes) / 1048576
	f.NeedMiB = int(math.Ceil(size*1.08 + 384 + math.Max(256, size*0.08)*float64(ctx)/4096))
	if d.RAMFree <= 0 || d.CPU < 0 || d.CPU > 100 || d.GPU < 0 || d.GPU > 100 {
		f.Reason = "telemetry"
		return f
	}
	if d.CPU >= busy || d.GPU >= busy || d.RAMFree < ram {
		f.Status = "wait"
		f.Reason = "pressure"
		return f
	}
	switch d.Backend {
	case "dedicated":
		if d.VRAMFree < 0 {
			return f
		}
		f.Path = "gpu"
		if d.VRAMFree-gpu < f.NeedMiB {
			if d.RAMFree-ram >= f.NeedMiB {
				f.Status = "review"
				f.Path = "cpu"
				f.Reason = "offload"
				return f
			}
			f.Status = "avoid"
			f.Reason = "headroom"
			return f
		}
	case "cpu", "shared":
		f.Path = d.Backend
		if d.RAMFree-ram < f.NeedMiB {
			f.Status = "avoid"
			f.Reason = "headroom"
			return f
		}
	default:
		f.Reason = "backend"
		return f
	}
	f.Status = "estimated"
	f.Reason = "headroom"
	f.Manual = m.Policy != "standard" || !m.Manifest || m.Context == 0 || (m.Role != "code" && m.Role != "reasoning" && m.Role != "general_candidate")
	return f
}
