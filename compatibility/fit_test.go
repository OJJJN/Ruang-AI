package compatibility

import "testing"

func TestProfiles(t *testing.T) {
	m, ok := Lookup("qwen3.5:4b-q4_K_M")
	if !ok || m.Bytes != 3324173757 {
		t.Fatal(m)
	}
	d := Device{8192, 6800, 25, 20, "dedicated"}
	a := Estimate(m, d, 4096, "balanced")
	if a.Manual || a.Status != "estimated" {
		t.Fatal(a)
	}
	if Estimate(m, d, 8192, "balanced").NeedMiB <= a.NeedMiB {
		t.Fatal("context")
	}
	d.VRAMFree = 5500
	if Estimate(m, d, 4096, "eco").Status == "estimated" || Estimate(m, d, 4096, "balanced").Status != "estimated" {
		t.Fatal("reserve")
	}
	d.GPU = 86
	if Estimate(m, d, 4096, "balanced").Status != "wait" {
		t.Fatal("pressure")
	}
	d.GPU = 0
	d.Backend = "shared"
	d.RAMFree = 6000
	d.VRAMFree = 6000
	if Estimate(m, d, 4096, "balanced").Status != "avoid" {
		t.Fatal("shared RAM counted twice")
	}
	d.Backend = "cpu"
	d.RAMFree = 16384
	for _, tag := range []string{"hf.co/darrellbest/Qwen3.5-4B-Heretic-GGUF:Q4_K_M", "dolphin-mistral:7b", "nomic-embed-text:latest"} {
		v, ok := Lookup(tag)
		if !ok || !Estimate(v, d, 4096, "balanced").Manual {
			t.Fatal(tag)
		}
	}
	for _, v := range entries() {
		if (v.Kind != "local_candidate" || v.Policy != "standard") && !Estimate(v, d, 4096, "balanced").Manual {
			t.Fatal(v)
		}
	}
}
