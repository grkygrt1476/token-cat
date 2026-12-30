//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

/* ---------- files ---------- */

// closeRunning asks a running copy to quit, and waits until it has.
func closeRunning(name string) {
	h := u("FindWindowW", wide(name+"Main"), 0)
	if h == 0 {
		return
	}
	u("PostMessageW", h, 0x10, 0, 0)
	for i := 0; i < 40 && u("FindWindowW", wide(name+"Main"), 0) != 0; i++ {
		time.Sleep(150 * time.Millisecond)
	}
}

// moveIn takes over from this program's first name, up to version 1.5: closes it if it runs, and brings its settings, drawings and its
// place among the programs that start with Windows. What it leaves behind stays as it is.
func moveIn() {
	const first = "AILimitLight"
	closeRunning(first)
	from, to := filepath.Join(filepath.Dir(dataDir()), first), dataDir()
	if !isFile(filepath.Join(to, "settings.json")) && isFile(filepath.Join(from, "settings.json")) {
		copyFile(filepath.Join(from, "settings.json"), filepath.Join(to, "settings.json"))
		copyFile(filepath.Join(from, "history.json"), filepath.Join(to, "history.json"))
		if l, _ := filepath.Glob(filepath.Join(from, "pets", "*.txt")); len(l) > 0 {
			for _, p := range l {
				copyFile(p, filepath.Join(petDir(), filepath.Base(p)))
			}
		}
		logLine("이전 이름의 설정을 가져옴")
	}
	if self, err := os.Executable(); err == nil && startLine(first) != "" && !inPassing(self) {
		if startLine(runName) != "" || setStart(`"`+self+`"`) {
			call(advapi32, "RegDeleteKeyValueW", 0x80000001, wide(runKey), wide(first))
		}
	}
}

// inPassing says that a file lies where Windows may clear it away.
func inPassing(path string) bool {
	t := strings.ToLower(path)
	return strings.Contains(t, `\temp\`) || strings.Contains(t, `\appdata\local\packages\`)
}

/* ---------- reading ---------- */

func ask(title, text string, kind uintptr) uintptr {
	return u("MessageBoxW", 0, wide(tr(text)), wide(tr(title)), kind|0x40000)
}

/* ---------- this computer ---------- */

func (a *app) readComputer() {
	var idle, kernel, user uint64
	if call(kernel32, "GetSystemTimes", uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))) != 0 {
		all := float64(kernel-a.times[1]) + float64(user-a.times[2])
		if a.times[1] != 0 && all > 0 {
			a.cpu.Val = clamp(100*(1-float64(idle-a.times[0])/all), 0, 100)
			a.cpu.Hist = pushHist(a.cpu.Hist, a.cpu.Val)
		}
		a.times = [3]uint64{idle, kernel, user}
	}
	var m struct {
		Len, Load                     uint32
		Total, Avail, P, PA, V, VA, X uint64
	}
	m.Len = 64
	if call(kernel32, "GlobalMemoryStatusEx", uintptr(unsafe.Pointer(&m))) != 0 && m.Total > 0 {
		used := float64(m.Total - m.Avail)
		a.ram.Val = used / float64(m.Total) * 100
		a.ram.Hist = pushHist(a.ram.Hist, a.ram.Val)
		a.ram.Note = fmt.Sprintf("%.1f/%.0fGB", used/(1<<30), float64(m.Total)/(1<<30))
	}
}

// watchGPU listens to NVIDIA's own tool where there is one, which knows the heat and the memory too; otherwise to Windows' own counters.
func (a *app) watchGPU() {
	a.watchNvidia()
	a.watchCounters()
}

func (a *app) watchNvidia() {
	p := firstFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe"), onPath("nvidia-smi"))
	if p == "" {
		return
	}
	for try := 0; try < 3; try++ {
		c := quiet(context.Background(), p, "--query-gpu=utilization.gpu,temperature.gpu,memory.used,memory.total", "--format=csv,noheader,nounits", "-lms", "2000")
		out, err := c.StdoutPipe()
		if err != nil || c.Start() != nil {
			return
		}
		helpers.add(c)
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			f := strings.Split(sc.Text(), ",")
			if len(f) < 4 {
				continue
			}
			var v [4]float64
			ok := true
			for i := range v {
				n, err := strconv.ParseFloat(strings.TrimSpace(f[i]), 64)
				v[i], ok = n, ok && (err == nil || i > 0)
			}
			if ok {
				a.mu.Lock()
				a.gpu = Gauge{"GPU", v[0], fmt.Sprintf("%.0f° · %.1f/%.0fGB", v[1], v[2]/1024, v[3]/1024), pushHist(a.gpu.Hist, v[0])}
				a.gpuAt = time.Now()
				a.mu.Unlock()
			}
		}
		c.Wait()
		time.Sleep(20 * time.Second)
	}
}

func (a *app) watchTaskbar() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	for try := 0; try < 4; try++ {
		c := quiet(context.Background(), self, "--scan")
		out, err := c.StdoutPipe()
		if err != nil || c.Start() != nil {
			return
		}
		helpers.add(c)
		sc := bufio.NewScanner(out)
		sc.Buffer(nil, 1<<20)
		last := map[int]string{}
		for sc.Scan() {
			var n []int
			for _, f := range strings.Fields(sc.Text()) {
				v, _ := strconv.Atoi(f)
				n = append(n, v)
			}
			if len(n) < 5 || last[n[0]] == sc.Text() {
				continue
			}
			last[n[0]] = sc.Text()
			bar := rect{int32(n[1]), int32(n[2]), int32(n[3]), int32(n[4])}
			var pairs [][2]int
			for i := 5; i+1 < len(n); i += 2 {
				pairs = append(pairs, [2]int{n[i], n[i+1]})
			}
			gaps := freeGaps(pairs, max(bar.w(), bar.h()), min(bar.w(), bar.h()))
			a.mu.Lock()
			found, same := false, false
			for _, s := range a.strips {
				if s.barWin == uintptr(n[0]) {
					found, same = true, sameGaps(s.gaps, gaps) && s.gapsFor == bar
					s.gaps, s.gapsFor = gaps, bar
				}
			}
			a.mu.Unlock()
			if !found {
				delete(last, n[0]) // its strip is not made yet: take the next look
			} else if !same {
				logLine(fmt.Sprintf("표시줄 %v 빈칸 %v", bar, gaps))
				u("PostMessageW", a.main, msgScan, 0, 0)
			}
		}
		logLine(fmt.Sprintf("표시줄 살피기 끝남 %v", c.Wait()))
		time.Sleep(10 * time.Second)
	}
}

/* ---------- the strips, one for each taskbar ---------- */

func under(w, bar uintptr) bool {
	h := u("GetWindow", w, 3)
	for n := 0; h != 0 && n < 400; n++ {
		if h == bar {
			return true
		}
		h = u("GetWindow", h, 3)
	}
	return false
}

// somebody's film or game fills the screen: stay out of it
func (a *app) fullScreen(over rect) bool {
	f := u("GetForegroundWindow")
	if f == 0 || f == a.main || f == a.panel || f == a.bubble || a.stripOf(f) != nil {
		return false
	}
	r := windowRect(f)
	if r.L > over.L || r.T > over.T || r.R < over.R || r.B < over.B {
		return false
	}
	return !ofWindows(f)
}

// ofWindows says that a window is a part of Windows itself: the desktop, the taskbar, the start menu.
func ofWindows(h uintptr) bool {
	c := className(h)
	for _, s := range []string{"Progman", "WorkerW", "Windows.UI", "Xaml", "Shell_", "TopLevelWindowForOverflow", "ForegroundStaging"} {
		if strings.HasPrefix(c, s) {
			return true
		}
	}
	return false
}

// behind says that a window meant to be above all others is not: it lost that place, or an ordinary window lies over it all the same.
func behind(w uintptr) bool {
	if !topmost(w) {
		return true
	}
	r := windowRect(w)
	h := u("GetWindow", w, 3)
	for n := 0; h != 0 && n < 400; n++ {
		if !topmost(h) && u("IsWindowVisible", h) != 0 && !ofWindows(h) {
			if o := windowRect(h); o.L < r.R && o.R > r.L && o.T < r.B && o.B > r.T {
				return true
			}
		}
		h = u("GetWindow", h, 3)
	}
	return false
}

// hold keeps what stands off the taskbar in front of the other windows, or lets them cover it, as the person chose.
func (a *app) hold(s *strip) {
	switch {
	case s.set.Loose:
		if topmost(s.win) { // to the front of the ordinary ones
			layer(s.win, ^uintptr(1))
		}
	case time.Since(s.raisedAt) > time.Second && behind(s.win):
		if time.Since(s.raisedAt) > time.Minute {
			logLine(s.name + " 뒤로 밀려나 맨 앞으로 올림")
		}
		s.raisedAt = time.Now()
		layer(s.win, ^uintptr(0))
	}
}

// raise brings everything off the taskbar to the front once.
func (a *app) raise() {
	for _, s := range a.strips {
		if s.shown && s.set.Float {
			layer(s.win, ^uintptr(0)) // hold lets go again where it is not to stay there
		}
	}
}

// see-through, above everything, not in the taskbar's own list; only the card may take the keyboard
func (a *app) window(class string, style uintptr) uintptr {
	return u("CreateWindowExW", 0x80088|style, wide(class), wide(appName()), 0x80000000, 0, 0, 10, 10, 0, 0, a.inst, 0)
}

// meet matches the strips with the taskbars that are there now: a new monitor gets one, a missing monitor's is put away.
func (a *app) meet() {
	type seen struct {
		win     uintptr
		mon     monitorInfo
		key     string
		primary bool
	}
	var now []seen
	for i, h := range taskbars() {
		m := monitorOf(h)
		now = append(now, seen{h, m, syscall.UTF16ToString(m.Device[:]), i == 0 && className(h) == "Shell_TrayWnd"})
	}
	if len(now) == 0 { // no taskbar at all: one strip that floats
		m := monitorOf(a.main)
		now = append(now, seen{0, m, syscall.UTF16ToString(m.Device[:]), true})
	}
	areas, primary := make([]area, len(now)), 0
	for i, n := range now {
		areas[i] = area(n.mon.All)
		if n.primary {
			primary = i
		}
	}
	names := monitorNames(areas, primary)
	a.mu.Lock()
	for _, s := range a.strips {
		s.present = false
	}
	var fresh []*strip
	for i, n := range now {
		var s *strip
		for _, x := range a.strips {
			if x.key == n.key {
				s = x
			}
		}
		if s == nil {
			s = &strip{key: n.key, set: a.set.of(n.key, n.primary), scale: 1, dirty: true}
			a.strips = append(a.strips, s)
			fresh = append(fresh, s)
		}
		if s.barWin != n.win {
			s.gaps = nil
		}
		s.barWin, s.name, s.primary, s.present = n.win, names[i], n.primary, true
	}
	a.mu.Unlock()
	for _, s := range fresh {
		s.win = a.window("TokenCatStrip", 0x08000000)
		logLine(fmt.Sprintf("%s 표시줄 %v 켜짐=%v", s.name, windowRect(s.barWin), !s.set.Off))
	}
}

// pulse comes every other second: the version before this one hears that all is well, and the checks on GitHub go on to theirs.
func (a *app) pulse() {
	a.alive()
	if try := a.try; try != "" && time.Since(a.lastRead) > 6*time.Second {
		a.try = ""
		kept := keptEditions()
		a.mu.Lock()
		a.vers.list = joinEditions(kept, nil)
		a.mu.Unlock()
		a.use(try)
	}
}

func (a *app) placeAll() {
	a.meet()
	for _, s := range a.strips {
		a.place(s)
	}
}

func (a *app) place(s *strip) {
	if s.dragging || s.win == 0 || a.leaving {
		return
	}
	bar := rect{}
	if s.barWin != 0 {
		bar = windowRect(s.barWin)
	}
	dock := !s.set.Float && bar.w() > 0 && bar.h() > 0
	if on := s.present && !s.set.Off && !s.tucked && !(dock && a.fullScreen(bar)); on != s.shown {
		s.shown, s.dirty = on, true
		if !on {
			u("ShowWindow", s.win, 0)
			if a.anchor == s {
				a.closePanel()
				a.hideBubble()
			}
		}
	}
	if !s.shown {
		return
	}
	l := a.look(s)
	l.Tip = s.tip
	ex := extra{l.New != "", l.Pet != nil}
	var x, y int
	if dock {
		s.scale, s.bar = dpiOf(s.barWin), bar
		flat := bar.w() > bar.h()
		length, thick := bar.h(), bar.w()
		if flat {
			length, thick = bar.w(), bar.h()
		}
		a.mu.Lock()
		gaps := s.gaps
		if s.gapsFor.w() != bar.w() || s.gapsFor.h() != bar.h() {
			gaps = nil
		}
		a.mu.Unlock()
		want := s.set.At
		if want < 0 {
			want = 50
			if flat {
				want = 170
			}
		}
		at := int(want * s.scale)
		least := int(15 * s.scale)
		if flat {
			least = int(64 * s.scale)
		}
		gap, ok := pickGap(gaps, at, least, int(3*s.scale))
		if s.set.Free { // let go here by hand: here it stays, at its full size
			ok = false
		}
		room := 0.0
		if ok {
			room = float64(gap.To - gap.From)
		} else if !flat && !s.set.Free {
			room = 190 * s.scale
		}
		s.plan = planStrip(flat, s.scale, float64(thick), room, len(l.Services), len(l.Gauges), s.set.Look, ex)
		long := int(math.Ceil(s.plan.long))
		if ok {
			at = clampInt(at, gap.From, max(gap.From, gap.To-long))
		}
		at = clampInt(at, 0, max(0, length-long))
		x, y = int(bar.L), int(bar.T)
		if flat {
			x += at
		} else {
			y += at
		}
	} else {
		x, y = a.floatAt(s, l, ex)
	}
	a.lay(s, l, x, y, dock)
	if dock && under(s.win, s.barWin) {
		layer(s.win, ^uintptr(0))
	} else if !dock {
		a.hold(s)
	}
}

/* ---------- warnings ---------- */

/* ---------- mouse and menu ---------- */

func (a *app) step(s *strip, dir int) {
	a.mu.Lock()
	gaps := s.gaps
	a.mu.Unlock()
	now, least := int(s.at.T-s.bar.T), int(15*s.scale)
	if s.plan.flat {
		now, least = int(s.at.L-s.bar.L), int(64*s.scale)
	}
	at, ok := nextSpot(gaps, now, int(s.plan.long), least, int(3*s.scale), dir)
	if !ok {
		ask(appName(), "이동할 빈 공간이 없습니다.", 0x40)
		return
	}
	s.set.At, s.set.Picked, s.set.Free = float64(at)/s.scale, true, false
	a.save()
	a.redraw()
}

// drop is the end of a drag: into its own taskbar, into another monitor's, or anywhere else, where it floats.
func (a *app) drop(s *strip) {
	r := windowRect(s.win)
	var p point
	u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	near := int32(12 * s.scale)
	var over *strip
	for _, x := range a.strips {
		if !x.present || x.barWin == 0 {
			continue
		}
		if b := windowRect(x.barWin); b.w() > 0 && p.X >= b.L-near && p.X < b.R+near && p.Y >= b.T-near && p.Y < b.B+near {
			over = x
		}
	}
	switch {
	case over == nil:
		s.set.Float, s.set.X, s.set.Y, s.set.Placed = true, int(r.L), int(r.T), true
	case over == s || over.set.Off:
		b := windowRect(over.barWin)
		at := float64(r.T - b.T)
		if b.w() > b.h() {
			at = float64(r.L - b.L)
		}
		if s.set.Float && !s.set.Strip { // the small window is larger than the strip it turns into: go by the pointer
			at = float64(p.Y-b.T) - 30*s.scale
			if b.w() > b.h() {
				at = float64(p.X-b.L) - 30*s.scale
			}
		}
		a.mu.Lock()
		over.set.Float, over.set.At, over.set.Picked, over.set.Free = false, math.Max(0, at/dpiOf(over.barWin)), true, true
		if over != s { // carried to a taskbar whose own strip was off: it lives there now
			over.set.Off, s.set.Off, s.set.Float = false, true, false
		}
		a.mu.Unlock()
	default: // that taskbar has a strip already: this one goes home
		s.set.Float = false
	}
	a.save()
	s.at = rect{}
	a.redraw()
}

func (a *app) startup(on bool) {
	if fromStore() { // for a program from the Store Windows keeps that switch itself
		openSettings("startupapps")
		return
	}
	if !on {
		setStart("")
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	if inPassing(self) {
		ask(appName(), "임시 폴더에서는 자동 실행을 설정할 수 없습니다.\n파일을 다른 폴더로 옮긴 뒤 다시 실행해 주세요.", 0x30)
		return
	}
	if !setStart(`"` + self + `"`) {
		ask(appName(), "자동 실행을 설정할 수 없습니다. 회사 PC는 관리자 정책으로 제한될 수 있습니다.", 0x30)
	}
}

func openSettings(page string) { exec.Command("explorer.exe", "ms-settings:"+page).Start() }

func (a *app) tray(what uintptr) {
	n := notifyIcon{Hwnd: a.main, ID: 1, Flags: 7, Call: msgTray}
	n.Size = uint32(unsafe.Sizeof(n))
	n.Icon = u("LoadIconW", a.inst, 1)
	tip, _ := syscall.UTF16FromString(appName())
	copy(n.Tip[:], tip)
	call(shell32, "Shell_NotifyIconW", what, uintptr(unsafe.Pointer(&n)))
}

func (a *app) proc(h uintptr, m uint32, w, l uintptr) uintptr {
	if h == a.main && h != 0 {
		return a.mainProc(h, m, w, l)
	}
	if a.form != nil && h == a.form.win {
		return a.formProc(h, m, w, l)
	}
	lx, ly := float64(int16(l&0xFFFF)), float64(int16(l>>16&0xFFFF))
	s := a.stripOf(h)
	switch m {
	case 0x21: // a press does not take the keyboard away from what the person is doing
		if h != a.panel {
			return 3
		}
	case 0x20: // the pointer's shape: two arrows where the small window can be pulled wider
		if s != nil {
			var p point
			u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
			if s.sizing != 0 || a.edge(s, float64(p.X-s.at.L)) != 0 {
				u("SetCursor", u("LoadCursorW", 0, 32644))
				return 1
			}
		}
	case 0x201:
		if s != nil {
			if s.set.Float && s.set.Loose { // a press brings it up, as it does any window
				front(h)
			}
			a.mouseDown(s, lx)
			u("SetCapture", h)
		}
		return 0
	case 0x200:
		a.mouseMove(h, s, lx, ly)
		return 0
	case 0x2A3:
		a.mouseLeave(h, s)
		return 0
	case 0x215: // the mouse was taken away in the middle of a drag
		if s != nil && s.down && l != h {
			a.mouseLost(s)
		}
		return 0
	case 0x202:
		a.mouseUp(h, s, lx, ly)
		return 0
	case 0x205:
		if s != nil {
			a.menu(s)
		} else if h == a.panel {
			a.menu(a.anchor)
		}
		return 0
	case 6:
		if h == a.panel && w&0xFFFF == 0 {
			a.closePanel()
			return 0
		}
	case 0x100:
		if h == a.panel && w == 27 {
			a.closePanel()
		}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), w, l)
}

// watchLeave has Windows say when the pointer goes out of a window.
func watchLeave(h uintptr) {
	t := struct {
		Size, Flags uint32
		Hwnd        uintptr
		Time        uint32
	}{24, 2, h, 0}
	u("TrackMouseEvent", uintptr(unsafe.Pointer(&t)))
}

// mainProc serves the window nobody sees: clocks, the tray icon and news from the other threads.
func (a *app) mainProc(h uintptr, m uint32, w, l uintptr) uintptr {
	if m == a.taskMsg && m != 0 { // Explorer has started again
		a.tray(0)
		return 0
	}
	switch m {
	case 0x113:
		a.tick(w)
		return 0
	case msgRead:
		a.redraw()
		a.warn()
		return 0
	case msgScan:
		a.redraw()
		return 0
	case msgSwap:
		if w == 1 {
			a.swap()
		} else {
			a.redraw()
		}
		return 0
	case msgSwapped:
		a.swapped(w == 1)
		return 0
	case msgOpen:
		a.bringBack()
		a.raise()
		a.openPanel(a.here(), "")
		return 0
	case msgTray:
		switch l & 0xFFFF {
		case 0x202:
			back := a.bringBack()
			a.raise()
			if !back {
				a.togglePanel(a.here(), "")
			}
		case 0x205:
			a.menu(nil)
		}
		return 0
	case 0x7E, 0x1A, 0x2E0: // screens, theme or scale changed
		a.light = lightTaskbar()
		for _, s := range a.strips {
			s.dirty = true
		}
	case 2:
		if !a.leaving {
			a.tray(2)
		}
		helpers.stop()
		u("PostQuitMessage", 0)
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), w, l)
}

func main() {
	call(user32, "SetProcessDpiAwarenessContext", ^uintptr(3)) // each screen at its own scale
	if len(os.Args) > 1 && os.Args[1] == "--scan" {
		scanLoop()
		return
	}
	if len(os.Args) > 1 {
		job := map[string]func() error{"--install": install, "--uninstall": uninstall, "--quit": func() error { closeRunning("TokenCat"); return nil }}[os.Args[1]]
		if job != nil {
			if err := job(); err != nil {
				logLine(os.Args[1] + ": " + err.Error())
				os.Exit(1)
			}
			return
		}
	}
	if len(os.Args) == 1 && settle() {
		return
	}
	runtime.LockOSThread()
	for i, w := range os.Args[1:] {
		if next := i + 2; next < len(os.Args) {
			switch w {
			case "--alive": // the version before this one waits for this bell
				a.aliveName = os.Args[next]
			case "--try": // go on to this version, once running: for the checks on GitHub
				a.try = os.Args[next]
			}
		}
	}
	moveIn()
	if a.aliveName == "" { // an older copy that runs makes way for a newer one; otherwise the one that runs is shown
		if h := u("FindWindowW", wide("TokenCatMain"), 0); h != 0 {
			var b [80]uint16
			u("GetWindowTextW", h, uintptr(unsafe.Pointer(&b[0])), 80)
			if newer(version, strings.TrimPrefix(syscall.UTF16ToString(b[:]), "TokenCat ")) {
				logLine("이전 버전을 끄고 이어받음")
				closeRunning("TokenCat")
			}
		}
	}
	lock, _, e := kernel32.NewProc("CreateMutexW").Call(0, 0, wide("TokenCat.single"))
	a.lock = lock
	if e == syscall.Errno(183) { // it is running already: ask that one to show itself
		if h := u("FindWindowW", wide("TokenCatMain"), 0); h != 0 {
			u("PostMessageW", h, msgOpen, 0, 0)
		}
		return
	}
	defer func() {
		if r := recover(); r != nil {
			logLine(fmt.Sprintf("멈춤: %v", r))
			ask(appName(), fmt.Sprintf(tr("오류가 발생해 종료되었습니다.\n%v"), r), 0x10)
		}
	}()
	logLine("시작 " + version)
	a.svc = newServices()
	a.set, a.first = loadSettings()
	a.speak()
	a.wear()
	a.cpu, a.ram, a.gpu = Gauge{Name: "CPU", Val: -1, Note: "전체"}, Gauge{Name: "RAM", Val: -1}, Gauge{Name: "GPU", Val: -1}
	if b, err := os.ReadFile(histPath()); err == nil {
		json.Unmarshal(b, &a.hist)
		if a.hist == nil {
			a.hist = map[string][]Point{}
		}
	}
	a.light = lightTaskbar()
	a.text = newText()
	a.inst = call(kernel32, "GetModuleHandleW", 0)
	c := wndClass{Proc: syscall.NewCallback(func(h, m, w, l uintptr) uintptr { return a.proc(h, uint32(m), w, l) }), Instance: a.inst,
		Icon: u("LoadIconW", a.inst, 1), Cursor: u("LoadCursorW", 0, 32512)}
	c.Size = uint32(unsafe.Sizeof(c))
	for _, n := range []string{"TokenCatMain", "TokenCatStrip", "TokenCatCard"} {
		c.Name = wide(n)
		u("RegisterClassExW", uintptr(unsafe.Pointer(&c)))
	}
	c.Name, c.Background = wide("TokenCatForm"), 16
	u("RegisterClassExW", uintptr(unsafe.Pointer(&c)))
	a.main, a.panel, a.bubble = a.window("TokenCatMain", 0), a.window("TokenCatCard", 0), a.window("TokenCatCard", 0x08000000)
	if a.main == 0 || a.panel == 0 {
		ask(appName(), "창을 만들 수 없습니다.", 0x10)
		return
	}
	u("SetWindowTextW", a.main, wide("TokenCat "+version)) // nobody sees it but another copy, which reads the version here
	a.taskMsg = uint32(u("RegisterWindowMessageW", wide("TaskbarCreated")))
	a.adopt()
	a.readComputer()
	a.placeAll()
	a.refresh()
	go keepSelf()
	go a.watchTaskbar()
	go a.watchGPU()
	a.tray(0)
	a.talkNext = time.Now().Add(3 * time.Minute)
	u("SetTimer", a.main, 1, 250, 0)
	u("SetTimer", a.main, 2, 2000, 0)
	u("SetTimer", a.main, 3, 30000, 0)
	u("SetTimer", a.main, 4, 6000, 0)
	if a.first {
		a.save()
		a.openPanel(a.here(), "")
	} else if a.allOff() {
		a.say("위젯이 숨겨져 있습니다", "트레이 아이콘을 클릭하면 다시 표시됩니다")
	}
	m := new(msg)
	for int32(u("GetMessageW", uintptr(unsafe.Pointer(m)), 0, 0, 0)) > 0 {
		if a.form != nil && u("IsDialogMessageW", a.form.win, uintptr(unsafe.Pointer(m))) != 0 {
			continue
		}
		u("TranslateMessage", uintptr(unsafe.Pointer(m)))
		u("DispatchMessageW", uintptr(unsafe.Pointer(m)))
	}
	logLine("끝")
}
