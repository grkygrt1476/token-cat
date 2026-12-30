//go:build windows

package main

import (
	"errors"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
)

var (
	knownMu sync.Mutex
	known   = map[string]*syscall.LazyProc{}
	words   = map[string]*uint16{}
)

// call runs a Windows function; one that this Windows does not have answers 0 instead of stopping the program.
//
//go:uintptrescapes
func call(d *syscall.LazyDLL, name string, a ...uintptr) uintptr {
	knownMu.Lock()
	p := known[name]
	if p == nil {
		p = d.NewProc(name)
		known[name] = p
	}
	knownMu.Unlock()
	if p.Find() != nil {
		return 0
	}
	r, _, _ := p.Call(a...)
	return r
}

//go:uintptrescapes
func u(name string, a ...uintptr) uintptr { return call(user32, name, a...) }

//go:uintptrescapes
func g(name string, a ...uintptr) uintptr { return call(gdi32, name, a...) }

// wide gives Windows a text; the text is kept, so it is still there when Windows reads it.
func wide(s string) uintptr {
	knownMu.Lock()
	defer knownMu.Unlock()
	p := words[s]
	if p == nil {
		p, _ = syscall.UTF16PtrFromString(s)
		words[s] = p
	}
	return uintptr(unsafe.Pointer(p))
}

func b2u(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

type size struct{ W, H int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	_       uint32
}
type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         uintptr
	IconSm                             uintptr
}
type bitmapInfo struct {
	Size                   uint32
	W, H                   int32
	Planes, Bits           uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	Used, Important        uint32
	_                      [4]uint32
}
type notifyIcon struct {
	Size            uint32
	Hwnd            uintptr
	ID, Flags, Call uint32
	Icon            uintptr
	Tip             [128]uint16
	State, Mask     uint32
	Info            [256]uint16
	Version         uint32
	Title           [64]uint16
	InfoFlags       uint32
	GUID            [16]byte
	Balloon         uintptr
}

func windowRect(h uintptr) (r rect) { u("GetWindowRect", h, uintptr(unsafe.Pointer(&r))); return }

func className(h uintptr) string {
	var b [80]uint16
	n := u("GetClassNameW", h, uintptr(unsafe.Pointer(&b[0])), 80)
	return syscall.UTF16ToString(b[:n])
}

// taskbars lists every taskbar, the main one first. Other monitors have one only when Windows is set to show it there.
func taskbars() (list []uintptr) {
	if h := u("FindWindowW", wide("Shell_TrayWnd"), 0); h != 0 {
		list = append(list, h)
	}
	for h := uintptr(0); len(list) < 12; {
		if h = u("FindWindowExW", 0, h, wide("Shell_SecondaryTrayWnd"), 0); h == 0 {
			break
		}
		list = append(list, h)
	}
	return
}

type monitorInfo struct {
	Size      uint32
	All, Work rect
	Flags     uint32
	Device    [32]uint16
}

func monitorOf(h uintptr) (m monitorInfo) {
	m.Size = uint32(unsafe.Sizeof(m))
	u("GetMonitorInfoW", u("MonitorFromWindow", h, 2), uintptr(unsafe.Pointer(&m)))
	if m.Work.w() <= 0 {
		m.Work = rect{0, 0, int32(u("GetSystemMetrics", 0)), int32(u("GetSystemMetrics", 1))}
		m.All = m.Work
	}
	return
}

func workArea(h uintptr) rect { return monitorOf(h).Work }

func dpiOf(h uintptr) float64 {
	if d := u("GetDpiForWindow", h); d >= 48 {
		return float64(d) / 96
	}
	return 1
}

/* ---------- words, drawn by Windows with its own fonts ---------- */

type gdiText struct {
	dc, bmp uintptr
	bits    unsafe.Pointer
	w, h    int
	fonts   map[[2]int]uintptr
}

func dib(dc uintptr, w, h int) (bmp uintptr, bits unsafe.Pointer) {
	bi := bitmapInfo{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Bits: 32}
	bmp = g("CreateDIBSection", dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	return
}

func newText() *gdiText {
	t := &gdiText{dc: g("CreateCompatibleDC", 0), fonts: map[[2]int]uintptr{}}
	g("SetBkMode", t.dc, 1)
	g("SetTextColor", t.dc, 0xFFFFFF)
	return t
}

func (t *gdiText) font(px float64, bold bool) {
	k := [2]int{int(px*4 + .5), int(b2u(bold))}
	f := t.fonts[k]
	if f == 0 {
		weight := uintptr(400)
		if bold {
			weight = 700
		}
		f = g("CreateFontW", uintptr(-int(px+.5)), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 4, 0, wide("Malgun Gothic"))
		t.fonts[k] = f
	}
	g("SelectObject", t.dc, f)
}

func (t *gdiText) extent(s string) (int, int) {
	w, _ := syscall.UTF16FromString(s)
	var z size
	g("GetTextExtentPoint32W", t.dc, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)-1), uintptr(unsafe.Pointer(&z)))
	return int(z.W), int(z.H)
}

func (t *gdiText) Width(s string, px float64, bold bool) float64 {
	if s == "" {
		return 0
	}
	t.font(px, bold)
	w, _ := t.extent(s)
	return float64(w)
}

func (t *gdiText) Draw(c *Canvas, s string, x, y, px float64, bold bool, col rgb, a float64) {
	if s == "" {
		return
	}
	t.font(px, bold)
	w, h := t.extent(s)
	w += 4
	if w > t.w || h > t.h || t.bmp == 0 {
		nw, nh := max(w, t.w, 256), max(h, t.h, 64)
		bmp, bits := dib(t.dc, nw, nh)
		if bmp == 0 {
			return
		}
		g("SelectObject", t.dc, bmp)
		if t.bmp != 0 {
			g("DeleteObject", t.bmp)
		}
		t.bmp, t.bits, t.w, t.h = bmp, bits, nw, nh
	}
	pix := unsafe.Slice((*uint8)(t.bits), t.w*t.h*4)
	for i := range pix {
		pix[i] = 0
	}
	str, _ := syscall.UTF16FromString(s)
	g("TextOutW", t.dc, 2, 0, uintptr(unsafe.Pointer(&str[0])), uintptr(len(str)-1))
	g("GdiFlush")
	x0, y0 := int(x+.5)-2, int(y-float64(h)/2-px*.05+.5) // capitals and digits sit a little low in this font's line
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			q := pix[(py*t.w+px)*4:]
			if v := max(q[0], q[1], q[2]); v > 0 {
				c.blend(x0+px, y0+py, col, a*float64(v)/255)
			}
		}
	}
}

// show puts a picture into a see-through window, at a place.
func show(h uintptr, c *Canvas, x, y int, alpha uint8) {
	screen := u("GetDC", 0)
	dc := g("CreateCompatibleDC", screen)
	bmp, bits := dib(dc, c.W, c.H)
	if bmp != 0 {
		copy(unsafe.Slice((*uint8)(bits), len(c.Pix)), c.Pix)
		old := g("SelectObject", dc, bmp)
		at, sz, from := point{int32(x), int32(y)}, size{int32(c.W), int32(c.H)}, point{}
		mix := [4]uint8{0, 0, alpha, 1}
		u("UpdateLayeredWindow", h, screen, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&sz)), dc, uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&mix)), 2)
		g("SelectObject", dc, old)
		g("DeleteObject", bmp)
	}
	g("DeleteDC", dc)
	u("ReleaseDC", 0, screen)
}

type shellRun struct {
	Size, Mask                    uint32
	Hwnd, Verb, File, Params, Dir uintptr
	Show                          int32
	Inst, IDList, Class, KeyClass uintptr
	HotKey                        uint32
	Icon, Process                 uintptr
}

// runVisible starts a program the way a double click does, with a console of its own, and waits for its end.
func runVisible(file, params, dir string) error {
	r := shellRun{Mask: 0x40 | 0x100, Verb: wide("open"), File: wide(file), Params: wide(params), Dir: wide(dir), Show: 1}
	r.Size = uint32(unsafe.Sizeof(r))
	if call(shell32, "ShellExecuteExW", uintptr(unsafe.Pointer(&r))) == 0 || r.Process == 0 {
		return errors.New("창을 열 수 없습니다")
	}
	call(kernel32, "WaitForSingleObject", r.Process, 0xFFFFFFFF)
	call(kernel32, "CloseHandle", r.Process)
	return nil
}

/* ---------- the registry: only this program's own "start with Windows" line ---------- */

const runKey, runName = `Software\Microsoft\Windows\CurrentVersion\Run`, "TokenCat"

func startsWithWindows() string { return startLine(runName) }

func startLine(name string) string {
	var b [600]uint16
	n := uint32(len(b) * 2)
	if call(advapi32, "RegGetValueW", 0x80000001, wide(runKey), wide(name), 2, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))) != 0 {
		return ""
	}
	return syscall.UTF16ToString(b[:])
}

func setStart(line string) bool {
	if line == "" {
		return call(advapi32, "RegDeleteKeyValueW", 0x80000001, wide(runKey), wide(runName)) == 0
	}
	w, _ := syscall.UTF16FromString(line)
	return call(advapi32, "RegSetKeyValueW", 0x80000001, wide(runKey), wide(runName), 1, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)*2)) == 0
}

func lightTaskbar() bool {
	var v, n uint32 = 0, 4
	r := call(advapi32, "RegGetValueW", 0x80000001, wide(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`), wide("SystemUsesLightTheme"), 0x10, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&n)))
	return r == 0 && v == 1
}

// workAreaAt is the usable part of the monitor at a point; Windows takes the point as one 64-bit value.
func workAreaAt(p point) rect {
	m := monitorInfo{}
	m.Size = uint32(unsafe.Sizeof(m))
	at := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
	u("GetMonitorInfoW", u("MonitorFromPoint", at, 2), uintptr(unsafe.Pointer(&m)))
	if m.Work.w() <= 0 {
		return rect{0, 0, int32(u("GetSystemMetrics", 0)), int32(u("GetSystemMetrics", 1))}
	}
	return m.Work
}

/* ---------- what every system gives under the same names ---------- */

func cursor() (p point) { u("GetCursorPos", uintptr(unsafe.Pointer(&p))); return }
func hide(h uintptr)    { u("ShowWindow", h, 0) }

// reveal shows a window without giving it the keyboard.
func reveal(h uintptr) {
	if u("IsWindowVisible", h) == 0 {
		u("ShowWindow", h, 8)
	}
}
func screenOf(h uintptr) rect { return monitorOf(h).All }
func screens() int            { return int(u("GetSystemMetrics", 80)) }
func systemKorean() bool      { return call(kernel32, "GetUserDefaultUILanguage")&0x3FF == 0x12 }

func topmost(h uintptr) bool { return u("GetWindowLongW", h, ^uintptr(19))&8 != 0 }

// layer puts a window above all others (-1) or in front of the ordinary ones (-2), where it is and without giving it the keyboard.
func layer(h, where uintptr) { u("SetWindowPos", h, where, 0, 0, 0, 0, 0x13) }

func front(h uintptr) {
	layer(h, ^uintptr(0))
	u("ShowWindow", h, 5)
	u("SetForegroundWindow", h)
}

func moveTo(h uintptr, x, y int) { u("SetWindowPos", h, 0, uintptr(x), uintptr(y), 0, 0, 0x15) }

// carry moves what is being dragged, above everything.
func carry(h uintptr, x, y int) {
	u("SetWindowPos", h, ^uintptr(0), uintptr(x), uintptr(y), 0, 0, 0x11)
}

func letGo() { u("ReleaseCapture") }

func newMenu() uintptr { return u("CreatePopupMenu") }

func addItem(m uintptr, id int, text string, on bool) {
	u("AppendMenuW", m, b2u(on)*8, uintptr(id), wide(text))
}

func addLine(m uintptr) { u("AppendMenuW", m, 0x800, 0, 0) }

func addUnder(m uintptr, text string) uintptr {
	n := newMenu()
	u("AppendMenuW", m, 0x10, n, wide(text))
	return n
}

func openFolder(dir string) { call(shell32, "ShellExecuteW", 0, wide("open"), wide(dir), 0, 0, 1) }
func openText(file string)  { exec.Command("notepad.exe", file).Start() }

func (a *app) wake(m uint32, what int) { u("PostMessageW", a.main, uintptr(m), uintptr(what), 0) }
func (a *app) quit()                   { u("DestroyWindow", a.main) }

// clock has tick called with this number every so many thousandths of a second; 0 stops it.
func (a *app) clock(id, ms int) {
	if u("KillTimer", a.main, uintptr(id)); ms > 0 {
		u("SetTimer", a.main, uintptr(id), uintptr(ms), 0)
	}
}

func startsItself() bool { return startsWithWindows() != "" }

func (a *app) openWindow(bool) {} // the Mac only
