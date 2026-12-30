package main

import (
	"fmt"
	"strings"
)

// gpuUse works out how busy the graphics are from Windows' own counters, the way the Task Manager does: each program's share of an
// engine is added up, and the busiest engine counts. The names look like pid_1234_luid_0x0_0xC3F2_phys_0_eng_3_engtype_3D.
func gpuUse(shares map[string]float64) float64 {
	engines, most := map[string]float64{}, 0.0
	for name, v := range shares {
		if i := strings.Index(name, "luid_"); i >= 0 {
			name = name[i:]
		}
		engines[name] += v
	}
	for _, v := range engines {
		most = max(most, v)
	}
	return clamp(most, 0, 100)
}

// gpuMemory is what the fullest of the graphics adapters holds, in words.
func gpuMemory(own, shared map[string]float64) string {
	most := 0.0
	for name, v := range own {
		most = max(most, v+shared[name])
	}
	if most < 1<<20 {
		return ""
	}
	return fmt.Sprintf("%.1fGB", most/(1<<30))
}
