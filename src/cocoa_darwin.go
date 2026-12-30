package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework Cocoa -framework CoreText -framework IOKit -framework QuartzCore -mmacosx-version-min=13.0
#include <stdlib.h>
#include "cocoa_darwin.h"
*/
import "C"

import (
	"math"
	"strings"
	"unsafe"
)

// The Go side of cocoa_darwin.m: each function here only hands over.

func cs(s string) (*C.char, func()) {
	p := C.CString(s)
	return p, func() { C.free(unsafe.Pointer(p)) }
}

func ci(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

func boxed(b C.tcBox) rect { return rect{int32(b.l), int32(b.t), int32(b.r), int32(b.b)} }

func run()               { C.tcRun() }
func (a *app) quit()     { C.tcQuit() }
func timer(id, ms int)   { C.tcTimer(C.int(id), C.int(ms)) }
func hide(h uintptr)     { C.tcHide(C.uintptr_t(h)) }
func reveal(h uintptr)   { C.tcReveal(C.uintptr_t(h)) }
func front(h uintptr)    { C.tcFront(C.uintptr_t(h)) }
func sizeCursor(on bool) { C.tcSizeCursor(ci(on)) }
func dark(bar bool) bool { return C.tcDark(ci(bar)) != 0 }

func (a *app) wake(m uint32, what int) { C.tcPost(C.int(m), C.int(what)) }

func newWindow(kind int) uintptr { return uintptr(C.tcWindow(C.int(kind))) }

func moveTo(h uintptr, x, y int) { C.tcMove(C.uintptr_t(h), C.int(x), C.int(y)) }

func showWindow(h uintptr, c *Canvas, x, y int) {
	C.tcShow(C.uintptr_t(h), unsafe.Pointer(&c.Pix[0]), C.int(c.W), C.int(c.H), C.int(x), C.int(y))
}

func windowRect(h uintptr) rect { return boxed(C.tcFrame(C.uintptr_t(h))) }

func screenAt(h uintptr, byPoint bool, p point) (all, work rect) {
	var a, w C.tcBox
	C.tcScreenOf(C.uintptr_t(h), ci(byPoint), C.int(p.X), C.int(p.Y), &a, &w)
	return boxed(a), boxed(w)
}

func cursor() point {
	var x, y C.int
	C.tcCursor(&x, &y)
	return point{int32(x), int32(y)}
}

func showBar(c *Canvas, tip string) {
	t, free := cs(tip)
	defer free()
	C.tcStatus(unsafe.Pointer(&c.Pix[0]), C.int(c.W), C.int(c.H), t)
}

func newMenu() uintptr  { return uintptr(C.tcMenu()) }
func addLine(m uintptr) { C.tcMenuLine(C.uintptr_t(m)) }

func addItem(m uintptr, id int, text string, on bool) {
	t, free := cs(text)
	defer free()
	C.tcMenuItem(C.uintptr_t(m), C.int(id), t, ci(on))
}

func addUnder(m uintptr, text string) uintptr {
	t, free := cs(text)
	defer free()
	return uintptr(C.tcMenuUnder(C.uintptr_t(m), t))
}

func endMenu() { C.tcMenuEnd() } // for the checks on GitHub

func (a *app) pick(m uintptr) int { return int(C.tcMenuPick(C.uintptr_t(m))) }

// ask shows a message; with a question in it 6 is yes, as on Windows.
func ask(title, text string, kind uintptr) uintptr {
	t, f1 := cs(tr(title))
	x, f2 := cs(tr(text))
	y, f3 := cs(tr("확인"))
	n, f4 := cs(tr("취소"))
	defer func() { f1(); f2(); f3(); f4() }()
	if kind&0xF != 4 {
		n = nil
	}
	if C.tcAsk(t, x, y, n) != 0 {
		return 6
	}
	return 7
}

type form struct{}

func (a *app) askWords(title, button string, labels, start []string, done func([]string)) {
	var p [7]*C.char
	for i, s := range []string{tr(title), tr(button), tr("취소"), tr(labels[0]), tr(labels[1]), start[0], start[1]} {
		p[i] = C.CString(s)
		defer C.free(unsafe.Pointer(p[i]))
	}
	r := C.tcForm(p[0], p[1], p[2], p[3], p[4], p[5], p[6])
	if r == nil {
		return
	}
	defer C.free(unsafe.Pointer(r))
	one, two, _ := strings.Cut(C.GoString(r), "\n")
	done([]string{strings.TrimSpace(one), strings.TrimSpace(two)})
}

func (a *app) copied() string {
	r := C.tcPaste()
	if r == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(r))
	s := C.GoString(r)
	return s[:min(len(s), 1<<20)]
}

func (a *app) copyOut(s string) bool {
	t, free := cs(s)
	defer free()
	return C.tcCopy(t) != 0
}

func open(what string, text bool) {
	t, free := cs(what)
	defer free()
	C.tcOpen(t, ci(text))
}

type macText struct{}

func (macText) Width(s string, px float64, bold bool) float64 {
	if s == "" {
		return 0
	}
	t, free := cs(s)
	defer free()
	return float64(C.tcTextWidth(t, C.double(px), ci(bold), nil))
}

func (macText) Draw(c *Canvas, s string, x, y, px float64, bold bool, col rgb, a float64) {
	if s == "" {
		return
	}
	t, free := cs(s)
	defer free()
	var high C.double
	w := int(math.Ceil(float64(C.tcTextWidth(t, C.double(px), ci(bold), &high)))) + 5
	h := int(math.Ceil(float64(high))) + 2
	gray := make([]uint8, w*h)
	C.tcTextDraw(t, C.double(px), ci(bold), unsafe.Pointer(&gray[0]), C.int(w), C.int(h))
	x0, y0 := int(x+.5)-2, int(y-float64(h)/2+.5)
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if v := gray[j*w+i]; v > 0 {
				c.blend(x0+i, y0+j, col, a*float64(v)/255)
			}
		}
	}
}

func processor() (idle, all uint64) {
	var i, n C.uint64_t
	C.tcProcessor(&i, &n)
	return uint64(i), uint64(n)
}

func memory() (used, all uint64) {
	var i, n C.uint64_t
	C.tcMemory(&i, &n)
	return uint64(i), uint64(n)
}

func graphics() float64 { return float64(C.tcGraphics()) }

//export goReady
func goReady() { a.ready() }

//export goWake
func goWake(m, what C.int) { a.woken(uint32(m), int(what)) }

//export goTick
func goTick(id C.int) { a.tick(uintptr(id)) }

//export goTray
func goTray(right C.int, x C.double) { a.barPressed(right != 0, float64(x)) }

//export goMouse
func goMouse(h C.uintptr_t, what C.int, x, y C.double) {
	a.mouse(uintptr(h), int(what), float64(x), float64(y))
}
