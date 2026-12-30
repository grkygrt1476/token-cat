//go:build windows

package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

/* ---------- the clipboard: read only when the person presses "put in what I copied" ---------- */

func (a *app) copied() string {
	for i := 0; u("OpenClipboard", a.main) == 0; i++ {
		if i > 10 {
			return ""
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer u("CloseClipboard")
	h := u("GetClipboardData", 13)
	if h == 0 {
		return ""
	}
	n := call(kernel32, "GlobalSize", h) / 2
	p := call(kernel32, "GlobalLock", h)
	if p == 0 || n == 0 {
		return ""
	}
	defer call(kernel32, "GlobalUnlock", h)
	if n > 1<<19 {
		n = 1 << 19
	}
	b := make([]uint16, n)
	call(kernel32, "RtlMoveMemory", uintptr(unsafe.Pointer(&b[0])), p, n*2)
	return syscall.UTF16ToString(b)
}

func (a *app) copyOut(s string) bool {
	w, err := syscall.UTF16FromString(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
	if err != nil || u("OpenClipboard", a.main) == 0 {
		return false
	}
	defer u("CloseClipboard")
	h := call(kernel32, "GlobalAlloc", 2, uintptr(len(w)*2))
	p := call(kernel32, "GlobalLock", h)
	if p == 0 {
		return false
	}
	call(kernel32, "RtlMoveMemory", p, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)*2))
	call(kernel32, "GlobalUnlock", h)
	u("EmptyClipboard")
	return u("SetClipboardData", 13, h) != 0
}

func openPage(url string) {
	if strings.HasPrefix(url, "https://") {
		call(shell32, "ShellExecuteW", 0, wide("open"), wide(url), 0, 0, 1)
	}
}

/* ---------- a small window with lines to write in ---------- */

type form struct {
	win   uintptr
	edits []uintptr
	font  uintptr
	done  func([]string)
}

func (a *app) askWords(title, button string, labels, start []string, done func([]string)) {
	a.closeForm()
	k := a.scaleFor(a.here())
	px := func(v float64) uintptr { return uintptr(int(v*k + .5)) }
	high := 92 + 52*float64(len(labels))
	var p point
	u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	m := workAreaAt(p)
	w, h := int(px(340)), int(px(high))
	x, y := clampInt(int(p.X)-w/2, int(m.L)+8, max(int(m.L)+8, int(m.R)-w-8)), clampInt(int(p.Y)-h/2, int(m.T)+8, max(int(m.T)+8, int(m.B)-h-8))
	f := &form{done: done}
	f.win = u("CreateWindowExW", 0x8|0x10000, wide("TokenCatForm"), wide(tr(title)), 0x80000000|0x00C00000|0x00080000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, a.inst, 0)
	if f.win == 0 {
		return
	}
	a.form = f
	f.font = g("CreateFontW", uintptr(-int(13*k+.5)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, wide("Malgun Gothic"))
	child := func(class, text string, style, x, y, w, h, id uintptr) uintptr {
		c := u("CreateWindowExW", 0, wide(class), wide(text), 0x50000000|style, x, y, w, h, f.win, id, a.inst, 0)
		u("SendMessageW", c, 0x30, f.font, 1)
		return c
	}
	for i, l := range labels {
		t := 10 + 52*float64(i)
		child("STATIC", tr(l), 0, px(14), px(t), px(300), px(18), 0)
		e := child("EDIT", start[i], 0x00800000|0x10000|0x80, px(14), px(t+20), px(300), px(23), uintptr(100+i))
		u("SendMessageW", e, 0xC5, 120, 0)
		f.edits = append(f.edits, e)
	}
	child("BUTTON", tr(button), 1|0x10000, px(234), px(high-78), px(80), px(26), 1)
	u("ShowWindow", f.win, 5)
	u("SetForegroundWindow", f.win)
	u("SetFocus", f.edits[0])
	u("SendMessageW", f.edits[0], 0xB1, 0, ^uintptr(0))
}

func (a *app) closeForm() {
	if f := a.form; f != nil {
		a.form = nil
		u("DestroyWindow", f.win)
		g("DeleteObject", f.font)
	}
}

func (a *app) formProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x111:
		switch w & 0xFFFF {
		case 1:
			f := a.form
			var out []string
			for _, e := range f.edits {
				var b [200]uint16
				u("GetWindowTextW", e, uintptr(unsafe.Pointer(&b[0])), 200)
				out = append(out, strings.TrimSpace(syscall.UTF16ToString(b[:])))
			}
			a.closeForm()
			f.done(out)
		case 2:
			a.closeForm()
		}
		return 0
	case 0x10:
		a.closeForm()
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), w, l)
}

/* ---------- numbers put in by hand ---------- */

// pick shows a menu at the pointer and gives what was chosen, or 0.
func (a *app) pick(m uintptr) int {
	var p point
	u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	u("SetForegroundWindow", a.main)
	id := int(u("TrackPopupMenu", m, 0x180, uintptr(p.X), uintptr(p.Y), 0, a.main, 0))
	u("DestroyMenu", m)
	return id
}

/* ---------- the little animal ---------- */
