//go:build windows

package main

import "unsafe"

// The compiler refuses these when a structure is not as large as Windows expects.
var (
	_ [80 - unsafe.Sizeof(wndClass{})]byte
	_ [unsafe.Sizeof(wndClass{}) - 80]byte
	_ [976 - unsafe.Sizeof(notifyIcon{})]byte
	_ [unsafe.Sizeof(notifyIcon{}) - 976]byte
	_ [112 - unsafe.Sizeof(shellRun{})]byte
	_ [unsafe.Sizeof(shellRun{}) - 112]byte
	_ [48 - unsafe.Sizeof(msg{})]byte
	_ [unsafe.Sizeof(msg{}) - 48]byte
	_ [56 - unsafe.Sizeof(bitmapInfo{})]byte
	_ [unsafe.Sizeof(bitmapInfo{}) - 56]byte
	_ [104 - unsafe.Sizeof(monitorInfo{})]byte
	_ [unsafe.Sizeof(monitorInfo{}) - 104]byte
	_ [16 - unsafe.Sizeof(guid{})]byte
	_ [unsafe.Sizeof(guid{}) - 16]byte
)
