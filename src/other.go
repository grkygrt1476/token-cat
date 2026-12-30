//go:build !windows && !darwin

package main

import (
	"context"
	"errors"
	"io"
	"os/exec"
)

// On other systems there is no window yet: this only lets the tests of everything else run there.

const programFile = "TokenCat"

func main() { println("TokenCat runs on Windows and on the Mac") }

func cursor() point                          { return point{} }
func hide(uintptr)                           {}
func reveal(uintptr)                         {}
func front(uintptr)                          {}
func letGo()                                 {}
func watchLeave(uintptr)                     {}
func moveTo(uintptr, int, int)               {}
func carry(uintptr, int, int)                {}
func show(uintptr, *Canvas, int, int, uint8) {}
func windowRect(uintptr) rect                { return rect{} }
func workArea(uintptr) rect                  { return rect{0, 0, 1920, 1080} }
func workAreaAt(point) rect                  { return rect{0, 0, 1920, 1080} }
func screenOf(uintptr) rect                  { return rect{0, 0, 1920, 1080} }
func screens() int                           { return 1 }
func dpiOf(uintptr) float64                  { return 1 }
func systemKorean() bool                     { return true }
func newMenu() uintptr                       { return 0 }
func addItem(uintptr, int, string, bool)     {}
func addLine(uintptr)                        {}
func addUnder(uintptr, string) uintptr       { return 0 }
func openPage(string)                        {}
func openFolder(string)                      {}
func openText(string)                        {}
func openSettings(string)                    {}
func ask(string, string, uintptr) uintptr    { return 0 }
func startsItself() bool                     { return false }
func fromStore() bool                        { return false }
func keptEditions() []Edition                { return nil }
func bring(Edition) error                    { return errors.New("") }
func fetch(string, int64, io.Writer) error   { return errNone }
func program(string) string                  { return "" }
func runConnect(string, bool) error          { return nil }
func quiet(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

type form struct{}

func (a *app) askWords(string, string, []string, []string, func([]string)) {}
func (a *app) copied() string                                              { return "" }
func (a *app) copyOut(string) bool                                         { return false }
func (a *app) pick(uintptr) int                                            { return 0 }
func (a *app) wake(uint32, int)                                            {}
func (a *app) quit()                                                       {}
func (a *app) clock(int, int)                                              {}
func (a *app) tray(uintptr)                                                {}
func (a *app) pulse()                                                      {}
func (a *app) readComputer()                                               {}
func (a *app) place(*strip)                                                {}
func (a *app) placeAll()                                                   {}
func (a *app) drop(*strip)                                                 {}
func (a *app) step(*strip, int)                                            {}
func (a *app) startup(bool)                                                {}
func (a *app) openWindow(bool)                                             {}
