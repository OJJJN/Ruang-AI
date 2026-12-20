package main

import (
	"encoding/json"
	"net/http"
	"ruang/compatibility"
)

func checkFit(w http.ResponseWriter, r *http.Request) {
	var p struct {
		Tags    []string
		Profile string
		Context int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64000)).Decode(&p) != nil || len(p.Tags) > 500 {
		http.Error(w, "Invalid selection", 400)
		return
	}
	a := snapshot()
	d := compatibility.Device{RAMFree: freeRAM(), VRAMFree: a.Free, CPU: a.CPU, GPU: a.GPU, Backend: "cpu"}
	if a.Total > 0 {
		d.Backend = "dedicated"
	}
	out := map[string]compatibility.Fit{}
	for _, tag := range p.Tags {
		m, _ := compatibility.Lookup(tag)
		for _, local := range a.Local {
			if local.Name == tag && local.Size > 0 {
				m.Bytes = local.Size
			}
		}
		out[tag] = compatibility.Estimate(m, d, p.Context, p.Profile)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"device": d, "fits": out})
}
