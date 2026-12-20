package main

import (
	"bufio"
	"fmt"
	"os"
	"ruang/compatibility"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		tag := scanner.Text()
		m, _ := compatibility.Lookup(tag)
		for _, d := range []struct {
			name                string
			ram, free, cpu, gpu int
			backend             string
		}{
			{"cpu_8g_office", 4200, 0, 35, 0, "cpu"}, {"cpu_16g_office", 9300, 0, 35, 0, "cpu"}, {"shared_16g", 8800, 0, 30, 15, "shared"}, {"shared_32g", 20100, 0, 25, 10, "shared"},
			{"4g_office", 8400, 3150, 36, 20, "dedicated"}, {"6g_office", 8700, 5100, 33, 14, "dedicated"}, {"8g_idle", 12300, 7500, 8, 7, "dedicated"}, {"8g_office", 9200, 6200, 32, 20, "dedicated"}, {"8g_editing", 5800, 3200, 71, 73, "dedicated"}, {"8g_game", 4400, 1450, 60, 95, "dedicated"}, {"12g_office", 16400, 9900, 40, 21, "dedicated"}, {"16g_office", 21300, 14400, 32, 18, "dedicated"}, {"24g_office", 32400, 22100, 25, 16, "dedicated"}, {"32g_office", 42000, 29400, 28, 17, "dedicated"}, {"48g_idle", 53100, 46000, 13, 7, "dedicated"}, {"80g_idle", 86200, 79500, 12, 2, "dedicated"}} {
			for _, profile := range []string{"eco", "balanced", "performance"} {
				for _, c := range []int{4096, 8192} {
					a := compatibility.Estimate(m, compatibility.Device{RAMFree: d.ram, VRAMFree: d.free, CPU: d.cpu, GPU: d.gpu, Backend: d.backend}, c, profile)
					fmt.Printf("%s|%d|%d|%d|%d|%s|%s|%s|%d|%s|%s|%d|%s|%t\n", d.name, d.ram, d.free, d.cpu, d.gpu, d.backend, tag, profile, c, a.Status, a.Path, a.NeedMiB, a.Reason, a.Manual)
				}
			}
		}
	}
}
