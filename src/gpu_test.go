package main

import "testing"

func TestGPU(t *testing.T) {
	use := gpuUse(map[string]float64{
		"pid_10_luid_0x0_0xC3F2_phys_0_eng_0_engtype_3D":          21.5,
		"pid_77_luid_0x0_0xC3F2_phys_0_eng_0_engtype_3D":          12.5,
		"pid_77_luid_0x0_0xC3F2_phys_0_eng_5_engtype_VideoDecode": 30,
		"pid_10_luid_0x0_0xAAAA_phys_0_eng_0_engtype_3D":          3,
	})
	if use != 34 || gpuUse(nil) != 0 || gpuUse(map[string]float64{"x": 180}) != 100 {
		t.Error(use)
	}
	if m := gpuMemory(map[string]float64{"a": 1 << 30, "b": 1 << 20}, map[string]float64{"a": 1 << 29}); m != "1.5GB" {
		t.Error(m)
	}
	if gpuMemory(nil, nil) != "" {
		t.Error("nothing known")
	}
}
