package main

import (
	"encoding/json"
	"os"
	"ruang/compatibility"
	"testing"
)

func TestSelection(t *testing.T) {
	for _, p := range []selection{{}, {Tags: tags}, {Confirm: true, Tags: []string{"unknown"}}} {
		if _, _, e := selectedModels(p, State{}); e == nil {
			t.Fatal(p)
		}
	}
	a := State{}
	a.Ready[1] = true
	x, size, e := selectedModels(selection{Tags: []string{tags[0], tags[0], tags[1]}, Confirm: true}, a)
	m, _ := compatibility.Lookup(tags[0])
	if e != nil || len(x) != 1 || size != m.Bytes || size == 0 {
		t.Fatal(x, size, e)
	}
}
func TestProfiles(t *testing.T) {
	var profiles []deviceInfo
	for i, d := range []deviceInfo{
		{CPU: "AMD Ryzen 5 7600", GPU: "NVIDIA GeForce RTX 4060", TotalMiB: 32768, AvailableMiB: 21200, VRAM: 8192, FreeVRAM: 6920, DiskFree: 250e9},
		{CPU: "Intel Core i5-1235U", GPU: "Intel Iris Xe", TotalMiB: 8192, AvailableMiB: 5100, DiskFree: 45e9},
		{CPU: "AMD Ryzen 5 7600", GPU: "NVIDIA GeForce RTX 4060", TotalMiB: 32768, AvailableMiB: 5200, VRAM: 8192, FreeVRAM: 1250, DiskFree: 250e9, Ollama: true},
		{CPU: "AMD Ryzen 9 7950X", GPU: "NVIDIA GeForce RTX 4090", TotalMiB: 65536, AvailableMiB: 44000, VRAM: 24576, FreeVRAM: 21000, DiskFree: 865e9, Ollama: true}} {
		a := State{}
		a.Total = d.VRAM
		a.Free = d.FreeVRAM
		a.CPU = 22
		a.GPU = 15
		if i == 2 {
			a.GPU = 93
		}
		d.Options = starterOptions(d, a)
		if len(d.Options) != 5 || i == 2 && d.Options[0].Fit.Status != "wait" {
			t.Fatal(d)
		}
		profiles = append(profiles, d)
	}
	if path := os.Getenv("RUANG_DEMO_FIXTURE"); path != "" {
		b, _ := json.Marshal(profiles)
		if e := os.WriteFile(path, b, 0644); e != nil {
			t.Fatal(e)
		}
	}
}
