//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The search for free places runs as a second, silent copy of this program (--scan): it asks Windows' accessibility service where
// the taskbar's buttons are. Should that ever go wrong on some Windows, only the copy ends and the strip still shows.

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var (
	clsidUIA = guid{0xff48dba4, 0x60ef, 0x4201, [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iidUIA   = guid{0x30cbe57d, 0xd9d0, 0x452a, [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
)

type com struct{ table *[64]uintptr }

//go:uintptrescapes
func (o *com) call(n int, a ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, a...)...)
	return r
}

func (o *com) free() {
	if o != nil {
		o.call(2)
	}
}

func taskbarThings(ui, all *com, bar uintptr) (list []rect) {
	var root, found *com
	if ui.call(6, bar, uintptr(unsafe.Pointer(&root))) != 0 || root == nil { // ElementFromHandle
		return nil
	}
	defer root.free()
	if root.call(6, 4, uintptr(unsafe.Pointer(all)), uintptr(unsafe.Pointer(&found))) != 0 || found == nil { // FindAll, everything below
		return nil
	}
	defer found.free()
	var n int32
	found.call(3, uintptr(unsafe.Pointer(&n)))
	for i := int32(0); i < n && i < 600; i++ {
		var e *com
		if found.call(4, uintptr(i), uintptr(unsafe.Pointer(&e))) != 0 || e == nil {
			continue
		}
		var r rect
		if e.call(43, uintptr(unsafe.Pointer(&r))) == 0 && r.w() > 0 && r.h() > 0 { // CurrentBoundingRectangle
			list = append(list, r)
		}
		e.free()
	}
	return list
}

func scanLoop() {
	runtime.LockOSThread()
	call(ole32, "CoInitializeEx", 0, 0)
	var ui, all *com
	if call(ole32, "CoCreateInstance", uintptr(unsafe.Pointer(&clsidUIA)), 0, 1, uintptr(unsafe.Pointer(&iidUIA)), uintptr(unsafe.Pointer(&ui))) != 0 || ui == nil {
		return
	}
	if ui.call(21, uintptr(unsafe.Pointer(&all))) != 0 || all == nil { // CreateTrueCondition
		return
	}
	for {
		for _, h := range taskbars() {
			bar := windowRect(h)
			var b strings.Builder
			fmt.Fprintf(&b, "%d %d %d %d %d", h, bar.L, bar.T, bar.R, bar.B)
			for _, r := range taskbarThings(ui, all, h) {
				if bar.w() > bar.h() {
					fmt.Fprintf(&b, " %d %d", r.L-bar.L, r.R-bar.L)
				} else {
					fmt.Fprintf(&b, " %d %d", r.T-bar.T, r.B-bar.T)
				}
			}
			if _, err := fmt.Println(b.String()); err != nil {
				os.Exit(0) // the program itself has gone
			}
		}
		time.Sleep(3 * time.Second)
	}
}
