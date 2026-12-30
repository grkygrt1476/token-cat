package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var pdh = syscall.NewLazyDLL("pdh.dll")

// counters asks Windows' performance counters for the present values of one kind, by name.
func counters(counter uintptr) map[string]float64 {
	type item struct {
		Name   *uint16
		Status uint32
		_      uint32
		Value  float64
	}
	var size, n uint32
	call(pdh, "PdhGetFormattedCounterArrayW", counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&n)), 0)
	if size == 0 || size > 16<<20 {
		return nil
	}
	b := make([]uint64, size/8+1)
	if call(pdh, "PdhGetFormattedCounterArrayW", counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&b[0]))) != 0 {
		return nil
	}
	out := map[string]float64{}
	for _, x := range unsafe.Slice((*item)(unsafe.Pointer(&b[0])), n) {
		if x.Name != nil && x.Status <= 1 {
			out[syscall.UTF16ToString(unsafe.Slice(x.Name, lengthOf(x.Name)))] = x.Value
		}
	}
	return out
}

func lengthOf(p *uint16) int {
	n := 0
	for ; n < 400 && *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0; n++ {
	}
	return n
}

// watchCounters reads the graphics of any maker, where NVIDIA's own tool is not there.
func (a *app) watchCounters() {
	var query uintptr
	if call(pdh, "PdhOpenQueryW", 0, 0, uintptr(unsafe.Pointer(&query))) != 0 || query == 0 {
		logLine("GPU: PDH 없음")
		return
	}
	defer call(pdh, "PdhCloseQuery", query)
	var c [3]uintptr
	for i, path := range []string{`\GPU Engine(*)\Utilization Percentage`, `\GPU Adapter Memory(*)\Dedicated Usage`, `\GPU Adapter Memory(*)\Shared Usage`} {
		if r := call(pdh, "PdhAddEnglishCounterW", query, wide(path), 0, uintptr(unsafe.Pointer(&c[i]))); r != 0 && i == 0 {
			logLine(fmt.Sprintf("GPU: 카운터 없음 %x", r))
			return
		}
	}
	call(pdh, "PdhCollectQueryData", query)
	seen := false
	for {
		time.Sleep(2500 * time.Millisecond)
		if call(pdh, "PdhCollectQueryData", query) != 0 {
			continue
		}
		use := counters(c[0])
		if len(use) == 0 {
			continue
		}
		v, note := gpuUse(use), ""
		if c[1] != 0 && c[2] != 0 {
			note = gpuMemory(counters(c[1]), counters(c[2]))
		}
		if !seen {
			seen = true
			logLine(fmt.Sprintf("GPU: 윈도우 카운터 %d개, %.0f%% %s", len(use), v, note))
		}
		a.mu.Lock()
		a.gpu = Gauge{"GPU", v, note, pushHist(a.gpu.Hist, v)}
		a.gpuAt = time.Now()
		a.mu.Unlock()
	}
}
