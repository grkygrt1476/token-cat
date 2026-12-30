//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	readEvery  = 10 * time.Minute
	msgRead    = 0x8001 // a service has been read
	msgTray    = 0x8002
	msgScan    = 0x8003 // the taskbar has been looked over
	msgOpen    = 0x8004 // the program was started a second time
	msgSwap    = 0x8005 // a version is here to change to
	msgSwapped = 0x8006 // it runs, or it does not
)

// strip is one monitor's strip: in its taskbar, or taken off it.
type strip struct {
	key, name   string
	primary     bool
	win, barWin uintptr
	bar         rect
	set         *BarSet
	present     bool // its monitor and taskbar are there now
	gaps        []Gap
	gapsFor     rect

	plan           stripPlan
	at             rect
	scale          float64
	spots          []Spot
	hover, dirty   bool
	onPet          bool // the pointer is on the animal
	shown          bool
	tucked         bool       // put away until the tray icon is pressed
	cw, ch         int        // the small window's size when it was last drawn
	pic            *Canvas    // as it was last drawn, without the animal
	box            Box        // the animal's place in it
	words          [2]*Canvas // what it says beside itself in the small window, when there is something
	down, dragging bool
	sizing         int // pulled wider: 1 at its right edge, -1 at its left
	tip            string
	from           point
	origin         rect
}

type app struct {
	mu                  sync.Mutex // services, readings, strips and their settings: other threads look at them too
	svc                 []*Service
	busy                map[string]bool
	gpu                 Gauge
	gpuAt               time.Time
	strips              []*strip
	main, panel, bubble uintptr
	inst                uintptr
	text                *gdiText
	set                 Settings
	first               bool

	panelSpots []Spot
	panelOn    bool
	only       string
	anchor     *strip
	closedAt   time.Time
	closedOnly string
	closedBy   *strip
	bubbleTill time.Time
	bubbleOn   bool

	hist  map[string][]Point // weekly limits over the last days, for the hours of today
	step6 int                // which news is on: one more every six seconds

	tip       string    // what the pointer is on in the open card
	word      string    // said in the small window's bar for a moment
	wordTill  time.Time // and the see-through ground shows till then, even with the pointer on it
	pet       *Pet
	petList   []string
	beat      int
	sheet     []uint8
	form      *form
	talker    *strip // whose animal speaks now, and the way its balloon points
	tail      int
	talkW     int
	talkH     int
	talkNext  time.Time
	lastLine  string
	resetAt   time.Time // when a long limit was last seen to start anew
	vers      versions
	lock      uintptr
	leaving   bool
	aliveName string
	try       string

	cpu, ram Gauge
	times    [3]uint64
	light    bool
	taskMsg  uint32
	lastRead time.Time
}

// version can be set when building: -ldflags "-X main.version=1.6"
var version = "1.8"

var a = &app{busy: map[string]bool{}, hist: map[string][]Point{}}

/* ---------- files ---------- */

// speak chooses the language: the person's own choice, or else the one Windows shows itself in.
func (a *app) speak() {
	en := a.set.Lang == "en"
	if a.set.Lang == "" {
		en = call(kernel32, "GetUserDefaultUILanguage")&0x3FF != 0x12
	}
	inEnglish.Store(en)
}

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

func dataDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	d = filepath.Join(d, "TokenCat")
	os.MkdirAll(d, 0o700)
	return d
}

func loadSettings() (Settings, bool) {
	p := filepath.Join(dataDir(), "settings.json")
	now, err := os.ReadFile(p)
	before, err2 := os.ReadFile(p + ".bak")
	b := soundOf(now, before)
	if err == nil && soundOf(now) == nil {
		logLine(fmt.Sprintf("설정 파일이 깨져 있음, 이전 것 사용=%v", b != nil))
		if b != nil { // and it is whole again from here on
			writeWhole(p, b)
		}
	}
	return readSettings(b), err != nil && err2 != nil
}

// writeWhole puts a file in place in one step, so that it is never half written, and keeps the one before.
func writeWhole(path string, b []byte) error {
	f, err := os.Create(path + ".tmp")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	f.Close()
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil && soundOf(old) != nil {
		os.Rename(path, path+".bak")
	}
	return os.Rename(path+".tmp", path)
}

func (a *app) save() {
	b, _ := json.MarshalIndent(a.set, "", " ")
	if err := writeWhole(filepath.Join(dataDir(), "settings.json"), b); err != nil {
		logLine("설정 저장: " + err.Error())
	}
}

func histPath() string { return filepath.Join(dataDir(), "history.json") }

func pushHist(h []float64, v float64) []float64 {
	if h = append(h, v); len(h) > 60 {
		h = append([]float64(nil), h[len(h)-60:]...)
	}
	return h
}

var (
	logMu   sync.Mutex
	reMail  = regexp.MustCompile(`[\w.+-]+@[\w.-]+`)
	reUsers = regexp.MustCompile(`(?i)([\\/]Users[\\/]+)[^\\/\s"']+`)
)

// logLine keeps a short diary for finding faults, without names or addresses.
func logLine(s string) {
	logMu.Lock()
	defer logMu.Unlock()
	p := filepath.Join(dataDir(), "log.txt")
	if st, err := os.Stat(p); err == nil && st.Size() > 64<<10 {
		os.Remove(p)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	s = reUsers.ReplaceAllString(reMail.ReplaceAllString(s, "…@…"), "${1}…")
	fmt.Fprintf(f, "%s %s\r\n", time.Now().Format("01-02 15:04:05"), s)
}

/* ---------- reading ---------- */

func (a *app) find(key string) *Service {
	for _, s := range a.svc {
		if s.Key == key {
			return s
		}
	}
	return nil
}

// wanted says whether any strip shows it; call it with the lock held.
func (a *app) wanted(key string) bool {
	some := false
	for _, s := range a.strips {
		if s.set.Off {
			continue
		}
		if some = true; !s.set.Hidden[key] {
			return true
		}
	}
	return !some
}

// refresh reads the given services, or all of them, each on a thread of its own.
func (a *app) refresh(keys ...string) {
	auto := len(keys) == 1 && keys[0] == "auto"
	if len(keys) == 0 || auto {
		keys = nil
		for _, s := range a.svc {
			keys = append(keys, s.Key)
		}
		a.lastRead = time.Now()
	}
	readers := map[string]func() ([]Meter, string, error){"claude": readClaude, "codex": readCodex, "grok": readGrok, "gemini": readGemini, "copilot": readCopilot}
	for _, key := range keys {
		a.mu.Lock()
		s := a.find(key)
		if s == nil || readers[key] == nil || a.busy[key] || !a.wanted(key) || auto && s.State == "login" && (key == "gemini" || key == "copilot") { // these two might open a sign-in page each time
			a.mu.Unlock()
			continue
		}
		a.busy[key] = true
		if s.State != "ok" {
			s.State = "reading"
		}
		a.mu.Unlock()
		go func(key string, s *Service) {
			m, plan, err := func() (m []Meter, plan string, err error) {
				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf(tr("불러오기 오류: %v"), r)
					}
				}()
				return readers[key]()
			}()
			a.mu.Lock()
			switch {
			case err == nil:
				if s.State == "ok" && wasReset(s.Meters, m) {
					a.resetAt, a.talkNext = time.Now(), time.Time{}
				}
				s.State, s.Why, s.Meters, s.Plan, s.At = "ok", "", m, plan, time.Now()
				a.hist[key] = addPoint(a.hist[key], weekly(m), s.At)
				b, _ := json.Marshal(a.hist)
				os.WriteFile(histPath(), b, 0o600)
			case errors.Is(err, errMissing):
				s.State, s.Meters = "missing", nil
			case errors.Is(err, errLogin):
				s.State, s.Meters = "login", nil
			case len(s.Meters) > 0 && time.Since(s.At) < 6*time.Hour:
				s.State, s.Why = "ok", err.Error() // keep the last numbers; their age is shown
			default:
				s.State, s.Why = "error", err.Error()
			}
			a.busy[key] = false
			line := key + ": " + s.State + " " + s.Why
			for _, x := range s.Meters {
				line += fmt.Sprintf(" [%s %.0f%%]", x.Label, x.Used)
			}
			a.mu.Unlock()
			logLine(line)
			u("PostMessageW", a.main, msgRead, 0, 0)
		}(key, s)
	}
}

func (a *app) connect(key string) {
	a.mu.Lock()
	s := a.find(key)
	state, name, tool, site, hand := s.State, s.title(), s.Tool, s.Site, s.Hand
	busy := a.busy[key]
	if !a.wanted(key) { // asked for, so shown
		for _, x := range a.strips {
			x.set.Hidden[key] = false
		}
	}
	a.mu.Unlock()
	if hand { // nothing to sign in to: its card says how the numbers get there
		a.save()
		a.redraw()
		a.openPanel(a.here(), key)
		return
	}
	if busy {
		return
	}
	if state == "error" {
		a.refresh(key)
		a.redraw()
		return
	}
	install := program(key) == ""
	if install {
		if ask(fmt.Sprintf(tr("%s 연결"), name), fmt.Sprintf(tr("%s 한도를 불러오려면 공식 프로그램(%s)이 필요합니다.\n\n%s에서 다운로드해 설치한 뒤 브라우저에서 로그인합니다. 계속하시겠습니까?"), name, tool, site), 0x24) != 6 {
			return
		}
	}
	a.mu.Lock()
	a.busy[key] = true
	s.State = "connecting"
	a.mu.Unlock()
	a.redraw()
	go func() {
		err := runConnect(key, install)
		logLine(fmt.Sprintf("%s 연결 창 닫힘 %v", key, err))
		a.mu.Lock()
		a.busy[key] = false
		s.State = "reading"
		a.mu.Unlock()
		a.refresh(key)
		u("PostMessageW", a.main, msgRead, 0, 0)
	}()
}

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

// watchGPU listens to NVIDIA's own tool where there is one; without it the GPU is left out.
func (a *app) watchGPU() {
	p := firstFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe"), onPath("nvidia-smi"))
	if p == "" {
		return
	}
	for try := 0; try < 5; try++ {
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

type runningList struct {
	mu sync.Mutex
	l  []*exec.Cmd
}

func (r *runningList) add(c *exec.Cmd) { r.mu.Lock(); r.l = append(r.l, c); r.mu.Unlock() }
func (r *runningList) stop() {
	r.mu.Lock()
	for _, c := range r.l {
		if c.Process != nil {
			c.Process.Kill()
		}
	}
	r.mu.Unlock()
}

var helpers runningList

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

// look gathers what a strip shows; without a strip, everything there is.
func (a *app) look(s *strip) Look {
	l := Look{Now: time.Now(), Light: a.light, Turn: a.step6, Marks: map[string]int{}, Hours: map[string]map[int]float64{}, Pet: a.pet, Float: s != nil && s.set.Float}
	if l.Now.Before(a.wordTill) {
		l.Say = a.word
	}
	if s == nil || s.set.Float { // off the taskbar the person's own choice of light or dark counts
		if a.set.Theme != "" {
			l.Light = a.set.Theme == "light"
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	l.New = freshest(a.vers.list, version)
	skip := func(key string) bool {
		if s != nil {
			return s.set.Hidden[key]
		}
		return !a.wanted(key)
	}
	for _, b := range a.busy {
		l.Busy = l.Busy || b
	}
	for _, v := range a.svc {
		if skip(v.Key) {
			continue
		}
		c := *v
		c.Meters = append([]Meter(nil), v.Meters...)
		l.Services = append(l.Services, &c)
		l.Hours[v.Key] = hoursOf(a.hist[v.Key], l.Now)
	}
	alerts := alertsOf(l.Services, nil, l.Now)
	for _, x := range alerts {
		if a.set.Seen[x.ID] == 0 {
			n := 1
			if x.Bad {
				n = 2
			}
			l.Marks[x.Key] = max(l.Marks[x.Key], n)
		}
	}
	l.News = newsOf(l, alerts)
	if s == nil || !skip("pc") || len(l.Services) == 0 {
		l.Gauges = append(l.Gauges, a.cpu)
		if time.Since(a.gpuAt) < 15*time.Second {
			l.Gauges = append(l.Gauges, a.gpu)
		}
		l.Gauges = append(l.Gauges, a.ram)
	}
	return l
}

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

func (a *app) stripOf(h uintptr) *strip {
	for _, s := range a.strips {
		if s.win == h {
			return s
		}
	}
	return nil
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
	c := className(f)
	for _, s := range []string{"Progman", "WorkerW", "Windows.UI", "Xaml", "Shell_", "TopLevelWindowForOverflow", "ForegroundStaging"} {
		if strings.HasPrefix(c, s) {
			return false
		}
	}
	return true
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

func (a *app) placeAll() {
	a.meet()
	for _, s := range a.strips {
		a.place(s)
	}
}

// seat is how solid a free strip's ground is now: solid under the pointer, to be read and pressed with ease.
func (a *app) seat(s *strip) float64 {
	if s.hover && time.Now().After(a.wordTill) {
		return seats[0]
	}
	return seats[clampInt(a.set.Fade, 0, len(seats)-1)]
}

// paint puts a strip on the screen as it was drawn last, with the animal as it stands now.
func (a *app) paint(s *strip) {
	c := s.pic
	if c == nil {
		return
	}
	if s.box.W > 0 && a.pet != nil {
		a.sheet = append(a.sheet[:0], c.Pix...)
		c = &Canvas{c.W, c.H, a.sheet}
		a.pet.draw(c, s.box, a.beat)
		if s.words[0] != nil {
			a.pet.says(c, s.box, a.beat, s.words)
		}
	}
	show(s.win, c, int(s.at.L), int(s.at.T), 255)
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
		near := s.barWin
		if s.set.Placed && s.at.w() > 0 {
			near = s.win
		}
		if near == 0 {
			near = a.main
		}
		s.scale = dpiOf(near)
		k := s.scale * s.set.Zoom
		s.plan = planStrip(!s.set.Vertical, k, 52*k, 0, len(l.Services), len(l.Gauges), 0, ex)
		if !s.set.Placed {
			w := workArea(near)
			s.set.X, s.set.Y, s.set.Placed = int(w.R)-int(440*s.scale), int(w.T)+int(60*s.scale), true
		}
		x, y = s.set.X, s.set.Y
	}
	w, h := int(math.Ceil(s.plan.thick)), int(math.Ceil(s.plan.long))
	if s.plan.flat {
		w, h = h, w
	}
	var c *Canvas
	var spots []Spot
	var box Box
	if card := !dock && !s.set.Strip; card {
		if s.dirty || s.cw == 0 {
			c, spots, box = drawCard(l, a.text, s.scale*s.set.Zoom, a.seat(s), s.barWin != 0, s.set.Wide)
			s.cw, s.ch = c.W, c.H
		}
		w, h = s.cw, s.ch
		if s.sizing < 0 { // its right edge stays where it is
			x = int(s.origin.R) - w
			s.set.X = x
		}
	}
	if !dock { // never out of reach
		p := point{int32(x + w/2), int32(y + h/2)}
		m := workAreaAt(p)
		x, y = clampInt(x, int(m.L), max(int(m.L), int(m.R)-w)), clampInt(y, int(m.T), max(int(m.T), int(m.B)-h))
	}
	now := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	if s.dirty || now != s.at {
		if now != s.at {
			logLine(fmt.Sprintf("%s 자리 %v 붙음=%v 크기 %.2f", s.name, now, dock, s.plan.k))
		}
		s.at, s.dirty = now, false
		if c == nil && (dock || s.set.Strip) {
			c, spots, box = drawStrip(l, s.plan, a.text, !dock, s.hover, a.seat(s))
		} else if c == nil {
			c, spots, box = drawCard(l, a.text, s.scale*s.set.Zoom, a.seat(s), s.barWin != 0, s.set.Wide)
		}
		s.spots, s.pic, s.box, s.words = spots, c, box, [2]*Canvas{}
		if !dock && !s.set.Strip && l.Pet != nil && l.New != "" {
			s.words = balloons(l, a.text, s.scale*s.set.Zoom)
		}
		a.paint(s)
		if u("IsWindowVisible", s.win) == 0 {
			u("ShowWindow", s.win, 8)
		}
	}
	if dock && under(s.win, s.barWin) {
		u("SetWindowPos", s.win, ^uintptr(0), 0, 0, 0, 0, 0x13)
	}
}

// here is the strip to speak from: the one on the monitor with the pointer, or else the first that shows.
func (a *app) here() *strip {
	var p point
	u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	m := workAreaAt(p)
	var first *strip
	for _, s := range a.strips {
		if !s.shown {
			continue
		}
		if workArea(s.win) == m {
			return s
		}
		if first == nil {
			first = s
		}
	}
	return first
}

// beside finds the place next to a strip for a card of this size: left of it when there is room.
func (a *app) beside(s *strip, w, h int) (int, int) {
	if s == nil || !s.shown { // every strip is off: the corner by the clock
		m := workArea(a.main)
		return int(m.R) - w - 12, int(m.B) - h - 12
	}
	m, r, gap := workArea(s.win), s.at, int(8*s.scale)
	var x, y int
	if s.plan.flat {
		x, y = int(r.L), int(r.T)-h-gap
		if y < int(m.T) {
			y = int(r.B) + gap
		}
	} else {
		x, y = int(r.L)-w-gap, int(r.T)
		if x < int(m.L) {
			x = int(r.R) + gap
		}
	}
	return clampInt(x, int(m.L)+4, max(int(m.L)+4, int(m.R)-w-4)), clampInt(y, int(m.T)+4, max(int(m.T)+4, int(m.B)-h-4))
}

func (a *app) redraw() {
	for _, s := range a.strips {
		s.dirty = true
	}
	a.placeAll()
	if a.panelOn {
		a.drawPanel()
	}
}

func (a *app) scaleFor(s *strip) float64 {
	if s != nil && s.shown {
		return s.scale
	}
	return dpiOf(a.main)
}

func (a *app) drawPanel() {
	l := a.look(nil)
	l.Tip, l.Float = a.tip, a.anchor == nil || a.anchor.set.Float
	var c *Canvas
	var spots []Spot
	if a.only == "ver" {
		a.mu.Lock()
		v := a.vers
		a.mu.Unlock()
		c, spots = drawVersions(l, a.text, a.scaleFor(a.anchor), v.list, version, v.open, v.say, v.from, v.busy)
	} else {
		c, spots = drawPanel(l, a.text, a.scaleFor(a.anchor), a.first, a.only)
	}
	a.panelSpots = spots
	x, y := a.beside(a.anchor, c.W, c.H)
	show(a.panel, c, x, y, 255)
}

func (a *app) openPanel(s *strip, only string) {
	a.hideBubble()
	a.anchor, a.only, a.panelOn, a.tip = s, only, true, ""
	a.drawPanel()
	u("ShowWindow", a.panel, 5)
	u("SetForegroundWindow", a.panel)
}

func (a *app) closePanel() {
	if a.panelOn {
		a.panelOn, a.closedAt, a.closedOnly, a.closedBy = false, time.Now(), a.only, a.anchor
		u("ShowWindow", a.panel, 0)
		a.first = false
	}
}

func (a *app) togglePanel(s *strip, only string) {
	was := a.panelOn && a.only == only && a.anchor == s ||
		!a.panelOn && time.Since(a.closedAt) < 250*time.Millisecond && a.closedOnly == only && a.closedBy == s
	a.closePanel()
	if !was {
		a.openPanel(s, only)
	}
}

/* ---------- warnings ---------- */

func (a *app) warn() {
	if a.panelOn || a.bubbleOn {
		return
	}
	s := a.here()
	if s == nil {
		return
	}
	a.mu.Lock()
	skip := map[string]bool{}
	for _, v := range a.svc {
		skip[v.Key] = !a.wanted(v.Key)
	}
	all := alertsOf(a.svc, skip, time.Now())
	a.mu.Unlock()
	var fresh []Alert
	for _, x := range all {
		if a.set.Shown[x.ID] == 0 {
			fresh = append(fresh, x)
		}
	}
	if len(fresh) == 0 {
		return
	}
	if len(fresh) > 3 {
		fresh = fresh[:3]
	}
	for _, x := range fresh {
		a.set.Shown[x.ID] = time.Now().Unix()
	}
	for id, t := range a.set.Shown {
		if time.Since(time.Unix(t, 0)) > 45*24*time.Hour {
			delete(a.set.Shown, id)
		}
	}
	a.save()
	a.anchor = s
	c := drawBubble(a.look(nil), a.text, s.scale, fresh)
	x, y := a.beside(s, c.W, c.H)
	show(a.bubble, c, x, y, 255)
	u("ShowWindow", a.bubble, 8)
	a.bubbleOn, a.bubbleTill = true, time.Now().Add(6500*time.Millisecond)
}

func (a *app) hideBubble() {
	if a.bubbleOn {
		a.bubbleOn, a.talker = false, nil
		u("ShowWindow", a.bubble, 0)
	}
}

/* ---------- mouse and menu ---------- */

func (a *app) press(s *strip, do string) {
	switch {
	case do == "takeoff" && s == nil:
	case do == "ver":
		a.closePanel()
		a.openVersions(s)
	case do == "check":
		a.lookForNew()
		a.redraw()
	case do == "page-" || do == "page+":
		a.mu.Lock()
		if a.vers.from += 5; do == "page-" {
			a.vers.from = max(0, a.vers.from-10)
		}
		a.mu.Unlock()
		a.redraw()
	case strings.HasPrefix(do, "open:"):
		a.mu.Lock()
		if a.vers.open == do[5:] {
			a.vers.open = ""
		} else {
			a.vers.open = do[5:]
		}
		a.mu.Unlock()
		a.redraw()
	case strings.HasPrefix(do, "use:"):
		a.use(do[4:])
	case do == "pet":
		m := u("CreatePopupMenu")
		a.petMenu(m)
		a.petChoice(a.pick(m))
	case strings.HasPrefix(do, "page:"):
		a.mu.Lock()
		page := a.find(do[5:]).Page
		a.mu.Unlock()
		openPage(page)
	case strings.HasPrefix(do, "paste:"):
		a.pasteUsage(do[6:])
	case strings.HasPrefix(do, "name:"):
		a.nameOwn(nil)
	case strings.HasPrefix(do, "set:"):
		f := strings.Split(do, ":")
		if len(f) == 4 {
			i, _ := strconv.Atoi(f[2])
			v, _ := strconv.Atoi(f[3])
			a.keep(f[1], func(k *Kept) {
				k.blank(f[1])
				if i < len(k.Meters) {
					k.Meters[i].Used, k.At = float64(v), time.Now()
				}
			})
		}
	case strings.HasPrefix(do, "when:"):
		f := strings.Split(do, ":")
		i, _ := strconv.Atoi(f[2])
		only := a.only
		a.askReset(f[1], i)
		a.openPanel(s, only) // the menu took its place for a moment
	case do == "takeoff":
		a.closePanel()
		if s.set.Float {
			a.dock(s)
		} else {
			a.float(s, s.set.Vertical)
		}
	case do == "refresh":
		logLine("새로고침")
		a.refresh()
		a.redraw()
	case do == "hide" && s != nil:
		a.closePanel()
		s.tucked = true
		a.redraw()
		a.say("트레이로 최소화했습니다", "트레이 아이콘을 클릭하면 다시 표시됩니다")
	case (do == "pc?" || do == "pc-") && s != nil:
		if a.only == "pc" {
			a.closePanel()
		}
		a.flip(s, "pc")
		if s.set.Hidden["pc"] && (!s.set.Float || s.set.Strip) { // here nothing is left that says how to get it back
			a.say("CPU·RAM을 숨겼습니다", "+ 버튼을 눌러 다시 표시할 수 있습니다")
		}
	case do == "add":
		if s = a.orHere(s); s == nil {
			return
		}
		was, only := a.panelOn, a.only
		m := u("CreatePopupMenu")
		keys := a.shownMenu(m, s)
		if id := a.pick(m); id >= 230 && id < 230+len(keys) && a.choose(s, keys[id-230]) {
			return
		}
		if was { // the menu took its place for a moment
			a.openPanel(s, only)
		}
	case do == "theme":
		dark := a.set.Theme == "dark" || a.set.Theme == "" && !a.light
		a.set.Theme = "dark"
		if dark {
			a.set.Theme = "light"
		}
		a.save()
		a.redraw()
	case do == "fade":
		a.set.Fade = (a.set.Fade + 1) % len(seats)
		a.word, a.wordTill = fmt.Sprintf(tr("투명도 %d%%"), a.set.Fade*20), time.Now().Add(3*time.Second)
		a.save()
		a.redraw()
		if s != nil && s.set.Strip { // no bar to say it in
			a.say(a.word, "마우스를 올리면 불투명하게 표시됩니다")
		}
	case do == "menu":
		a.menu(s)
	case strings.HasPrefix(do, "s:"):
		a.look1(do[2:])
		a.togglePanel(s, do[2:])
	case do == "pc":
		a.togglePanel(s, "pc")
	case strings.HasPrefix(do, "connect:"):
		a.connect(do[8:])
	}
}

// orHere is the strip, or when there is none the one to speak from, or else the main monitor's.
func (a *app) orHere(s *strip) *strip {
	if s == nil {
		if s = a.here(); s == nil {
			for _, x := range a.strips {
				if s == nil || x.primary {
					s = x
				}
			}
		}
	}
	return s
}

// shownMenu fills a menu with everything a strip can show, a mark on what it shows now. It gives the keys; their numbers start at 230.
func (a *app) shownMenu(m uintptr, s *strip) []string {
	a.mu.Lock()
	var keys, names []string
	for _, v := range a.svc {
		name := v.title()
		if v.Key == "own" && s.set.Hidden["own"] && a.unnamed() {
			name = tr("직접 추가…")
		}
		keys, names = append(keys, v.Key), append(names, name)
	}
	a.mu.Unlock()
	keys, names = append(keys, "pc"), append(names, "CPU · GPU · RAM")
	for i, k := range keys {
		flags := uintptr(0)
		if !s.set.Hidden[k] {
			flags = 8
		}
		if k == "pc" {
			u("AppendMenuW", m, 0x800, 0, 0)
		}
		u("AppendMenuW", m, flags, uintptr(230+i), wide(names[i]))
	}
	return keys
}

// unnamed says that the person's own entry has not been set up yet; call it with the lock held.
func (a *app) unnamed() bool {
	k := a.set.Kept["own"]
	return k == nil || k.Name == "" && len(k.Meters) == 0
}

// flip shows on a strip what is hidden there, or hides it.
func (a *app) flip(s *strip, key string) {
	a.mu.Lock()
	s.set.Hidden[key] = !s.set.Hidden[key]
	a.mu.Unlock()
	a.save()
	a.redraw()
}

// choose is a press on one line of that menu. What is new opens its card, where it can be connected; then it says true.
func (a *app) choose(s *strip, key string) bool {
	a.mu.Lock()
	fresh := s.set.Hidden[key] && key != "pc"
	bare := fresh && key == "own" && a.unnamed()
	a.mu.Unlock()
	if bare {
		a.nameOwn(s)
		return true
	}
	a.flip(s, key)
	if !fresh {
		return false
	}
	a.refresh(key)
	a.mu.Lock()
	ready := a.find(key).State == "ok"
	a.mu.Unlock()
	if ready || s.set.Off {
		return false
	}
	a.redraw()
	a.openPanel(s, key)
	return true
}

// nameOwn asks what the person's own entry is called and where its usage is shown. With a strip it is shown there from then on.
func (a *app) nameOwn(on *strip) {
	a.closePanel()
	a.mu.Lock()
	k := Kept{}
	if p := a.set.Kept["own"]; p != nil {
		k = *p
	}
	a.mu.Unlock()
	a.askWords("직접 추가", "저장", []string{"이름 (최대 7자 표시)", "사용량 페이지 URL (선택)"}, []string{k.Name, k.Page}, func(v []string) {
		page := v[1]
		if page != "" && !strings.HasPrefix(page, "https://") {
			page = "https://" + strings.TrimPrefix(page, "http://")
		}
		if on != nil {
			a.mu.Lock()
			on.set.Hidden["own"] = false
			a.mu.Unlock()
		}
		a.keep("own", func(k *Kept) { k.Name, k.Page = v[0], page })
		a.openPanel(a.here(), "own")
	})
}

// look1 takes the warning mark off a subscription: the person is looking at it.
func (a *app) look1(key string) {
	a.mu.Lock()
	for _, x := range alertsOf(a.svc, nil, time.Now()) {
		if x.Key == key || key == "" {
			a.set.Seen[x.ID] = time.Now().Unix()
		}
	}
	for id, t := range a.set.Seen {
		if time.Since(time.Unix(t, 0)) > 45*24*time.Hour {
			delete(a.set.Seen, id)
		}
	}
	a.mu.Unlock()
	a.save()
	for _, s := range a.strips {
		s.dirty = true
	}
}

// say shows a few words of the program's own for a moment.
func (a *app) say(who, text string) {
	s := a.here()
	c := drawBubble(a.look(nil), a.text, a.scaleFor(s), []Alert{{Who: tr(who), Text: tr(text)}})
	x, y := a.beside(s, c.W, c.H)
	show(a.bubble, c, x, y, 255)
	u("ShowWindow", a.bubble, 8)
	a.bubbleOn, a.talker, a.bubbleTill = true, nil, time.Now().Add(5*time.Second)
}

func (a *app) float(s *strip, vertical bool) {
	if !s.set.Float { // beside the place it leaves
		m := workArea(s.win)
		w, h := int(440*s.scale), int(240*s.scale)
		if s.set.Strip {
			w, h = int(72*s.scale), int(80*s.scale)
		}
		if s.plan.flat {
			s.set.X, s.set.Y = int(s.at.L), int(m.B)-h
			if int(s.at.T) < int(m.T) {
				s.set.Y = int(m.T) + int(12*s.scale)
			}
		} else {
			s.set.X, s.set.Y = int(m.R)-w, int(s.at.T)
			if int(s.at.L) < int(m.L) {
				s.set.X = int(m.L) + int(12*s.scale)
			}
		}
		s.set.Placed = true
	}
	s.set.Float, s.set.Vertical = true, vertical
	a.save()
	a.redraw()
}

func (a *app) dock(s *strip) {
	s.set.Float = false
	a.save()
	a.redraw()
}

func (a *app) turn(s *strip, off bool) {
	a.mu.Lock()
	s.set.Off = off
	left := 0
	for _, x := range a.strips {
		if x.present && !x.set.Off {
			left++
		}
	}
	a.mu.Unlock()
	s.tucked = false
	a.save()
	a.redraw()
	if !off {
		a.refresh()
	} else if left == 0 {
		ask(appName(), "모든 모니터에서 위젯을 숨겼습니다.\n트레이 아이콘을 우클릭해 다시 표시할 수 있습니다.", 0x40)
	}
}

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

func (a *app) menu(s *strip) {
	a.closePanel()
	s = a.orHere(s)
	m := u("CreatePopupMenu")
	add := func(menu uintptr, id int, text string, on bool) {
		flags := uintptr(0)
		if on {
			flags = 8
		}
		u("AppendMenuW", menu, flags, uintptr(id), wide(tr(text)))
	}
	line := func(menu uintptr) { u("AppendMenuW", menu, 0x800, 0, 0) }
	under := func(menu uintptr, text string) uintptr {
		n := u("CreatePopupMenu")
		u("AppendMenuW", menu, 0x10, n, wide(tr(text)))
		return n
	}
	here := s != nil && !s.set.Off
	list := []*strip{}
	for _, x := range a.strips {
		if x.present {
			list = append(list, x)
		}
	}
	which := func(text string) string { // with more than one monitor, which one is meant
		if text = tr(text); len(list) > 1 {
			text += " (" + s.name + ")"
		}
		return text
	}
	a.mu.Lock()
	var all []Service
	for _, v := range a.svc {
		all = append(all, *v)
	}
	late := freshest(a.vers.list, version)
	a.mu.Unlock()

	if late != "" {
		add(m, 3, fmt.Sprintf(tr("업데이트 가능 (%s)"), late), false)
		line(m)
	}
	add(m, 1, "대시보드 열기", false)
	add(m, 2, "새로고침", false)
	line(m)
	var keys []string
	if here {
		keys = a.shownMenu(under(m, which("표시 항목")), s)
		add(m, 48, "CPU·RAM 표시", !s.set.Hidden["pc"])
	}
	link := under(m, "계정 연결")
	for i, v := range all {
		text := "%s 연결하기"
		if v.Hand {
			text = "%s 사용량 입력"
		} else if v.State == "ok" {
			text = "%s · 연결됨 (계정 변경)"
		} else if v.State == "login" {
			text = "%s 로그인"
		}
		add(link, 200+i, fmt.Sprintf(tr(text), v.title()), false)
	}
	line(m)
	if here {
		pos := under(m, which("레이아웃"))
		add(pos, 30, "작업 표시줄에 고정", !s.set.Float)
		add(pos, 36, "창 모드", s.set.Float && !s.set.Strip)
		add(pos, 31, "플로팅 바 (세로)", s.set.Float && s.set.Strip && s.set.Vertical)
		add(pos, 32, "플로팅 바 (가로)", s.set.Float && s.set.Strip && !s.set.Vertical)
		line(pos)
		if !s.set.Float {
			up, down := "위로 이동", "아래로 이동"
			if s.plan.flat {
				up, down = "왼쪽으로 이동", "오른쪽으로 이동"
			}
			add(pos, 38, "자동 배치", !s.set.Free)
			add(pos, 37, "현재 위치에 고정", s.set.Free)
			add(pos, 33, up, false)
			add(pos, 34, down, false)
			form := under(m, "보기 방식")
			for i, w := range []string{"자동", "링 + CPU·GPU·RAM", "링", "목록", "숫자"} {
				if i == 4 && s.plan.flat {
					continue
				}
				add(form, 70+i, w, s.set.Look == i)
			}
		} else {
			size := under(pos, "크기")
			for i, z := range []float64{1, 1.25, 1.5} {
				add(size, 40+i, fmt.Sprintf("%.0f%%", z*100), s.set.Zoom == z)
			}
			clear := under(pos, "투명도")
			for i := range seats {
				add(clear, 80+i, fmt.Sprintf("%d%%", i*20), a.set.Fade == i)
			}
			add(pos, 45, "라이트/다크 모드 전환", false)
			if s.set.Wide > 0 && !s.set.Strip {
				add(pos, 47, "너비 초기화", false)
			}
		}
	}
	a.petMenu(under(m, "캐릭터"))
	bars := under(m, "모니터별 표시")
	for i, x := range list {
		add(bars, 100+i, x.name, !x.set.Off)
	}
	if int(u("GetSystemMetrics", 80)) > len(list) {
		line(bars)
		add(bars, 52, "모든 모니터에 작업 표시줄 표시 (Windows 설정)", false)
	}
	if here {
		add(m, 35, which("위젯 숨기기"), false)
	}
	line(m)
	tongue := under(m, "언어 · Language")
	add(tongue, 5, "시스템 기본값", a.set.Lang == "")
	add(tongue, 6, "한국어", a.set.Lang == "ko")
	add(tongue, 7, "English", a.set.Lang == "en")
	on := startsWithWindows() != ""
	add(m, 50, "Windows 시작 시 자동 실행", on)
	vers := under(m, fmt.Sprintf(tr("버전 %s"), version))
	add(vers, 3, "버전 기록", false)
	add(vers, 4, "업데이트 알림", !a.set.Quiet)
	add(vers, 51, "로그 폴더 열기", false)
	line(m)
	add(m, 60, "종료", false)
	id := a.pick(m)
	switch {
	case id >= 290 && id < 300+len(a.petList):
		a.petChoice(id)
	case id == 3:
		a.openVersions(s)
	case id >= 5 && id <= 7:
		a.set.Lang = []string{"", "ko", "en"}[id-5]
		a.save()
		a.speak()
		a.tray(1)
		a.redraw()
	case id == 4:
		a.set.Quiet = !a.set.Quiet
		a.save()
		if !a.set.Quiet {
			a.lookForNew()
		}
	case id == 1:
		a.openPanel(s, "")
	case id == 2:
		a.refresh()
		a.redraw()
	case id >= 200 && id < 200+len(all):
		a.connect(all[id-200].Key)
	case id >= 230 && id < 230+len(keys) && here:
		a.choose(s, keys[id-230])
	case id == 48 && here:
		a.flip(s, "pc")
	case id == 30 && here:
		a.dock(s)
	case (id == 31 || id == 32) && here:
		s.set.Strip = true
		a.float(s, id == 31)
	case id == 36 && here:
		s.set.Strip = false
		a.float(s, s.set.Vertical)
	case (id == 37 || id == 38) && here:
		if s.set.Free = id == 37; s.set.Free {
			at := float64(s.at.T - s.bar.T)
			if s.plan.flat {
				at = float64(s.at.L - s.bar.L)
			}
			s.set.At = at / s.scale
		}
		a.save()
		a.redraw()
	case id >= 70 && id <= 74 && here:
		s.set.Look = id - 70
		a.save()
		a.redraw()
	case id == 47 && here:
		s.set.Wide = 0
		a.save()
		a.redraw()
	case id == 45:
		a.press(s, "theme")
	case id >= 80 && id < 80+len(seats):
		a.set.Fade = id - 81
		a.press(s, "fade")
	case (id == 33 || id == 34) && here:
		a.step(s, id*2-67)
	case id == 35 && here:
		a.turn(s, true)
	case id >= 40 && id <= 42 && here:
		s.set.Zoom = []float64{1, 1.25, 1.5}[id-40]
		a.save()
		a.redraw()
	case id == 50:
		a.startup(!on)
	case id == 51:
		exec.Command("explorer.exe", dataDir()).Start()
	case id == 52:
		openSettings("taskbar")
	case id == 60:
		u("DestroyWindow", a.main)
	case id >= 100 && id < min(200, 100+len(list)):
		x := list[id-100]
		a.turn(x, !x.set.Off)
	}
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
			s.down, s.dragging = true, false
			s.sizing = a.edge(s, lx)
			u("GetCursorPos", uintptr(unsafe.Pointer(&s.from)))
			s.origin = windowRect(h)
			u("SetCapture", h)
		}
		return 0
	case 0x200:
		if h == a.panel {
			if do := hit(a.panelSpots, lx, ly); do != a.tip {
				if a.tip == "" {
					watchLeave(h)
				}
				a.tip = do
				a.drawPanel()
			}
		}
		if s == nil {
			return 0
		}
		if s.down {
			var p point
			u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
			dx, dy := p.X-s.from.X, p.Y-s.from.Y
			if s.sizing != 0 {
				s.set.Wide = clamp((float64(s.origin.w())+float64(int(dx)*s.sizing))/(s.scale*s.set.Zoom), 1, cardMost)
				s.dirty = true
				a.place(s)
				return 0
			}
			if !s.dragging && math.Hypot(float64(dx), float64(dy)) > 6*s.scale {
				s.dragging = true
				a.closePanel()
				a.hideBubble()
			}
			if s.dragging {
				u("SetWindowPos", h, ^uintptr(0), uintptr(s.origin.L+dx), uintptr(s.origin.T+dy), 0, 0, 0x11)
			}
		} else if !s.hover {
			s.hover = true
			watchLeave(h)
			s.dirty = true
			a.place(s)
			if time.Since(a.lastRead) > 5*time.Minute {
				a.refresh("auto")
			}
		}
		if on := !s.down && hit(s.spots, lx, ly) == "pet"; on != s.onPet {
			if s.onPet = on; on {
				a.talk(s)
			}
		}
		if !s.down && s.set.Float && !s.set.Strip { // the name of the button under the pointer
			do := ""
			if at := hit(s.spots, lx, ly); at == "add" || strings.HasPrefix(at, "h:") || ly < cardBar*s.scale*s.set.Zoom {
				do = at
			}
			if do != s.tip {
				s.tip, s.dirty = do, true
				a.place(s)
			}
		}
		return 0
	case 0x2A3:
		if h == a.panel && a.tip != "" {
			a.tip = ""
			if a.panelOn {
				a.drawPanel()
			}
		}
		if s != nil {
			s.hover, s.dirty, s.tip, s.onPet = false, true, "", false
			a.place(s)
		}
		return 0
	case 0x215: // the mouse was taken away in the middle of a drag
		if s != nil && s.down && l != h {
			was := s.dragging
			a.sized(s)
			s.down, s.dragging = false, false
			if was {
				a.drop(s)
			}
		}
		return 0
	case 0x202:
		switch {
		case s != nil:
			was, drag := s.down, s.dragging
			pulled := a.sized(s)
			s.down, s.dragging = false, false
			u("ReleaseCapture")
			if pulled {
				return 0
			}
			if drag {
				a.drop(s)
			} else if was {
				a.press(s, hit(s.spots, lx, ly))
			}
		case h == a.panel:
			do := hit(a.panelSpots, lx, ly)
			if strings.HasPrefix(do, "set:") { // a bar: as far as it was pressed
				do = fmt.Sprintf("%s:%d", do, int(clamp((lx/a.scaleFor(a.anchor)-30)/(panelWide-46), 0, 1)*100+.5))
			}
			a.press(a.anchor, do)
		case h == a.bubble:
			a.hideBubble()
		}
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

// edge says whether a place in the small window is at its right (1) or left (-1) edge, where it can be pulled wider.
func (a *app) edge(s *strip, x float64) int {
	if !s.set.Float || s.set.Strip || s.cw == 0 {
		return 0
	}
	switch near := 6 * s.scale; {
	case x < near:
		return -1
	case x >= float64(s.cw)-near:
		return 1
	}
	return 0
}

// sized ends the pulling and keeps the width; one narrower than what the window holds means: as it comes.
func (a *app) sized(s *strip) bool {
	if s.sizing == 0 {
		return false
	}
	if s.set.Wide*s.scale*s.set.Zoom < float64(s.cw)-2 {
		s.set.Wide = 0
	}
	s.sizing, s.dirty = 0, true
	a.save()
	a.place(s)
	return true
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
		a.openPanel(a.here(), "")
		return 0
	case msgTray:
		switch l & 0xFFFF {
		case 0x202:
			back := false
			for _, s := range a.strips {
				back = back || s.tucked
				s.tucked = false
			}
			if back {
				a.redraw()
			} else {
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

func (a *app) tick(id uintptr) {
	switch id {
	case 1:
		a.placeAll()
		if a.bubbleOn && time.Now().After(a.bubbleTill) {
			var p point
			u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
			if r := windowRect(a.bubble); p.X < r.L || p.X >= r.R || p.Y < r.T || p.Y >= r.B {
				a.hideBubble()
			}
		}
	case 5:
		a.beat++
		for _, s := range a.strips {
			if s.shown && !s.dragging && s.box.W > 0 {
				a.paint(s)
			}
		}
		if s := a.talker; s != nil && a.bubbleOn { // the balloon goes along
			if !s.shown || s.box.W == 0 || s.dragging || a.pet == nil {
				a.hideBubble()
				return
			}
			x, y := a.mouth()
			u("SetWindowPos", a.bubble, 0, uintptr(x), uintptr(y), 0, 0, 0x15)
		}
	case 2:
		a.alive()
		if try := a.try; try != "" && time.Since(a.lastRead) > 6*time.Second {
			a.try = ""
			kept := keptEditions()
			a.mu.Lock()
			a.vers.list = joinEditions(kept, nil)
			a.mu.Unlock()
			a.use(try)
		}
		a.readComputer()
		for _, s := range a.strips {
			s.dirty = true
		}
		if a.panelOn {
			a.drawPanel()
		}
	case 4:
		a.step6++
	case 3:
		if time.Since(a.lastRead) > readEvery {
			a.refresh("auto")
		}
		a.mu.Lock()
		rolled := false
		for _, k := range a.set.Kept {
			rolled = k.roll(time.Now()) || rolled
		}
		if rolled {
			a.wear()
		}
		again := !a.set.Quiet && time.Since(a.vers.asked) > 6*time.Hour
		a.mu.Unlock()
		if rolled {
			a.save()
			a.redraw()
		}
		if again {
			a.lookForNew()
		}
		a.warn()
		a.mu.Lock()
		due := time.Now().After(a.talkNext)
		a.mu.Unlock()
		if due {
			a.talk(a.here())
		}
	}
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
