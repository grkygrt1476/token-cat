package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What the program does, the same on every system. What differs lies in the files of each system: main.go, input.go, win32.go and their
// neighbours for Windows, mac.go and mac_cocoa.* for the Mac. Each gives the same names: windows (show, hide, reveal, front, moveTo,
// windowRect, workArea, screenOf), menus (newMenu, addItem, addLine, addUnder, pick), the pointer, the clipboard, questions, clocks.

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
	sizing         int       // pulled wider: 1 at its right edge, -1 at its left
	raisedAt       time.Time // when it was last brought back to the front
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
	taskMsg             uint32 // Windows: Explorer has started again
	barLight, sizer     bool   // the Mac: the menu bar is light; the pointer shows two arrows
	main, panel, bubble uintptr
	inst                uintptr
	text                Texter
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
	spin      int
	spinning  bool
	sheet     []uint8
	form      *form
	talker    *strip // whose animal speaks now, and the way its balloon points
	tail      int
	talkW     int
	talkH     int
	talkAt    int    // how far down the first balloon's middle is, for one with its tail at the side
	notes     []Note // what it says now, the first in front
	noteBoxes []Box
	spread    bool                 // the stack is open
	saidTrend bool                 // the last thing said was about the limits
	asked     map[string]time.Time // when each account was last asked for
	talkNext  time.Time
	lastLine  string
	resetAt   time.Time // when a long limit was last seen to start anew
	vers      versions
	news      newsState
	lock      uintptr
	leaving   bool
	aliveName string
	try       string

	cpu, ram Gauge
	times    [3]uint64
	light    bool
	lastRead time.Time
}

// version can be set when building: -ldflags "-X main.version=1.6"
var version = "1.9"

var a = &app{busy: map[string]bool{}, asked: map[string]time.Time{}, hist: map[string][]Point{}}

// speak chooses the language: the person's own choice, or else the one the computer shows itself in.
func (a *app) speak() {
	en := a.set.Lang == "en"
	if a.set.Lang == "" {
		en = !systemKorean()
	}
	inEnglish.Store(en)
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

func (a *app) find(key string) *Service {
	for _, s := range a.svc {
		if s.Key == key {
			return s
		}
	}
	return nil
}

// wanted says whether any strip shows it, or with all of them hidden, whether any would; call it with the lock held.
func (a *app) wanted(key string) bool {
	some, would := false, len(a.strips) == 0
	for _, s := range a.strips {
		if would = would || !s.set.Hidden[key]; s.set.Off {
			continue
		}
		if some = true; !s.set.Hidden[key] {
			return true
		}
	}
	return !some && would
}

// allOff says that the widget is hidden on every monitor there is.
func (a *app) allOff() bool {
	for _, s := range a.strips {
		if s.present && !s.set.Off {
			return false
		}
	}
	return true
}

// bringBack shows what was put away: strips in the tray, and with the widget hidden everywhere, the main monitor's. It says whether
// there was anything.
func (a *app) bringBack() bool {
	back := false
	var home *strip
	for _, s := range a.strips {
		back = back || s.tucked
		s.tucked = false
		if s.present && (home == nil || s.primary) {
			home = s
		}
	}
	if home != nil && a.allOff() {
		a.turn(home, false)
		return true
	}
	if back {
		a.redraw()
	}
	return back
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
	readers := map[string]func() ([]Meter, string, error){"claude": readClaude, "codex": readCodex, "grok": readGrok, "gemini": readGemini, "copilot": readCopilot, "actions": readActions}
	for _, key := range keys {
		a.mu.Lock()
		s := a.find(key)
		if s == nil || s.Hand || readers[key] == nil || a.busy[key] || !a.wanted(key) || auto && s.State == "login" && (key == "gemini" || key == "copilot") { // these two might open a sign-in page each time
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
			if s.Hand { // changed to manual entry meanwhile
				a.busy[key] = false
				a.mu.Unlock()
				a.wake(msgRead, 0)
				return
			}
			switch {
			case err == nil:
				if s.State == "ok" && wasReset(s.Meters, m) {
					a.resetAt, a.talkNext = time.Now(), time.Time{}
				}
				s.State, s.Why, s.Meters, s.At = "ok", "", m, time.Now()
				if plan != "" {
					s.Plan = plan
				}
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
			whom := err == nil && time.Since(a.asked[key]) > 6*time.Hour
			if whom {
				a.asked[key] = time.Now()
			}
			line := key + ": " + s.State + " " + s.Why
			for _, x := range s.Meters {
				line += fmt.Sprintf(" [%s %.0f%%]", x.Label, x.Used)
			}
			a.mu.Unlock()
			logLine(line)
			a.wake(msgRead, 0)
			if whom { // for the eye only: it is kept nowhere
				account, plan := whoIs(key)
				a.mu.Lock()
				if s.Hand {
					account, plan = "", ""
				}
				if s.Account = account; plan != "" {
					s.Plan = plan
				}
				a.mu.Unlock()
				a.wake(msgScan, 0)
			}
		}(key, s)
	}
}

// signsIn tells whether connecting opens the sign-in. The button of a failed reading only tries again; the menu, and an account
// without limits, are about another account.
func signsIn(s *Service, menu bool) bool {
	return menu || s.State != "error" || s.Why == noPlan
}

func (a *app) connect(key string, menu bool) {
	a.mu.Lock()
	s := a.find(key)
	hand := s.Hand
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
	a.link(key, menu)
}

// noInstall uses a service without its official program: its numbers are copied from its page.
func (a *app) noInstall(key string) {
	if !byHand(key) {
		return
	}
	s := a.here()
	if a.panelOn {
		s = a.anchor
	}
	a.closePanel()
	a.keep(key, func(k *Kept) { k.Hand = true })
	a.openPanel(s, key)
}

// automatic goes back from that to the official program.
func (a *app) automatic(key string) {
	a.mu.Lock()
	if k := a.set.Kept[key]; k != nil {
		k.Hand = false
	}
	s := a.find(key)
	s.Hand, s.State, s.Meters, s.At = false, "", nil, time.Time{}
	a.mu.Unlock()
	a.save()
}

// link signs in with the official program, which is installed first when it is missing.
func (a *app) link(key string, menu bool) {
	a.mu.Lock()
	s := a.find(key)
	again, name, tool, site, hand, busy := !signsIn(s, menu), s.title(), s.Tool, s.Site, s.Hand, a.busy[key]
	a.mu.Unlock()
	if busy {
		return
	}
	install := program(key) == ""
	if again || hand && !install {
		if hand {
			a.automatic(key)
		}
		a.refresh(key)
		a.redraw()
		return
	}
	if install {
		without := ""
		if byHand(key) && !hand {
			without = "\n\n" + tr("설치하지 않고 쓰려면 대시보드에서 '설치 없이 사용'을 선택하세요.")
		}
		if ask(fmt.Sprintf(tr("%s 연결"), name), fmt.Sprintf(tr("%s 한도를 불러오려면 공식 프로그램(%s)이 필요합니다.\n\n%s에서 다운로드해 설치한 뒤 브라우저에서 로그인합니다. 계속하시겠습니까?"), name, tool, site)+without, 0x24) != 6 {
			return
		}
	}
	if hand {
		a.automatic(key)
	}
	a.mu.Lock()
	a.busy[key] = true
	s.State, s.Account, s.Plan = "connecting", "", ""
	delete(a.asked, key)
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
		a.wake(msgRead, 0)
	}()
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

// look gathers what a strip shows; without a strip, everything there is.
func (a *app) look(s *strip) Look {
	l := Look{Now: time.Now(), Light: a.light, Turn: a.step6, Marks: map[string]int{}, Hours: map[string]map[int]float64{}, Pet: a.pet, Float: s != nil && s.set.Float, NoWho: a.set.NoWho, Loose: s != nil && s.set.Loose}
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
	if l.Busy = a.checking(); l.Busy {
		l.Spin = float64(a.spin) * math.Pi / 9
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

// checking says that something is being read now; call it with the lock held.
func (a *app) checking() bool {
	for _, b := range a.busy {
		if b {
			return true
		}
	}
	return a.vers.busy
}

func (a *app) stripOf(h uintptr) *strip {
	for _, s := range a.strips {
		if s.win == h {
			return s
		}
	}
	return nil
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

// floatAt is the place of a strip or window that stands free. It works out its scale and plan on the way.
func (a *app) floatAt(s *strip, l Look, ex extra) (x, y int) {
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
	return s.set.X, s.set.Y
}

// lay draws a strip or window when it has changed, and puts it in its place.
func (a *app) lay(s *strip, l Look, x, y int, dock bool) {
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
		reveal(s.win)
	}
}

// here is the strip to speak from: the one on the monitor with the pointer, or else the first that shows.
func (a *app) here() *strip {
	p := cursor()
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
	front(a.panel)
}

func (a *app) closePanel() {
	if a.panelOn {
		a.panelOn, a.closedAt, a.closedOnly, a.closedBy = false, time.Now(), a.only, a.anchor
		hide(a.panel)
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
	if !a.set.Mute && a.pet != nil && s.box.W > 0 && a.look(s).New == "" { // the animal says it
		a.tell(s, trends(a.look(nil).Services, time.Now()))
		return
	}
	a.anchor = s
	c := drawBubble(a.look(nil), a.text, s.scale, fresh)
	x, y := a.beside(s, c.W, c.H)
	show(a.bubble, c, x, y, 255)
	reveal(a.bubble)
	a.bubbleOn, a.bubbleTill = true, time.Now().Add(6500*time.Millisecond)
}

func (a *app) hideBubble() {
	if a.bubbleOn {
		a.bubbleOn, a.talker = false, nil
		hide(a.bubble)
	}
}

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
		m := newMenu()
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
		if s.tucked = !onMac; onMac {
			a.openWindow(false)
		}
		a.redraw()
		a.say(either("트레이로 최소화했습니다", "창을 닫았습니다"), either("트레이 아이콘을 클릭하면 다시 표시됩니다", "대시보드의 분리 버튼으로 다시 열 수 있습니다"))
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
		m := newMenu()
		keys := a.shownMenu(m, s)
		if id := a.pick(m); id >= 230 && id < 230+len(keys) && a.choose(s, keys[id-230]) {
			return
		}
		if was { // the menu took its place for a moment
			a.openPanel(s, only)
		}
	case do == "who":
		a.set.NoWho = !a.set.NoWho
		a.save()
		a.redraw()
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
	case do == "pin" && s != nil:
		if s.set.Loose = !s.set.Loose; s.set.Loose {
			front(s.win) // it is the active window now, so that a press on another one covers it
		}
		a.save()
		a.redraw()
	case do == "menu":
		a.menu(s)
	case strings.HasPrefix(do, "s:"):
		a.look1(do[2:])
		a.togglePanel(s, do[2:])
	case do == "pc":
		a.togglePanel(s, "pc")
	case strings.HasPrefix(do, "connect:"):
		a.connect(do[8:], false)
	case strings.HasPrefix(do, "hand:"):
		a.noInstall(do[5:])
	case strings.HasPrefix(do, "auto:"):
		a.link(do[5:], false)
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
		if k == "pc" {
			addLine(m)
		}
		addItem(m, 230+i, names[i], !s.set.Hidden[k])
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
	reveal(a.bubble)
	a.bubbleOn, a.talker, a.bubbleTill = true, nil, time.Now().Add(5*time.Second)
}

func (a *app) float(s *strip, vertical bool) {
	if onMac { // the menu bar stays as it is, and the window opens besides
		a.strips[1].set.Vertical = vertical
		a.openWindow(true)
		return
	}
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
	if onMac {
		a.openWindow(false)
		return
	}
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
		ask(appName(), "모든 모니터에서 위젯을 숨겼습니다.\n트레이 아이콘을 클릭하면 다시 표시됩니다.", 0x40)
	}
}

func (a *app) menu(s *strip) {
	a.closePanel()
	s = a.orHere(s)
	m := newMenu()
	add := func(menu uintptr, id int, text string, on bool) { addItem(menu, id, tr(text), on) }
	line := addLine
	under := func(menu uintptr, text string) uintptr { return addUnder(menu, tr(text)) }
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
	told := a.newsNow()
	paper := under(m, "소식")
	for i, n := range told {
		addItem(paper, 400+i, n.Text, false)
	}
	if len(told) == 0 {
		add(paper, 0, "새 소식이 없습니다", false)
	}
	line(paper)
	add(paper, 8, "소식 알림", !a.set.NoNews)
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
		if !onMac {
			add(pos, 30, "작업 표시줄에 고정", !s.set.Float)
		}
		f := s // the one these lines are about
		if onMac {
			f = a.strips[1]
		}
		free := f.set.Float && !f.set.Off
		add(pos, 36, "창 모드", free && !f.set.Strip)
		add(pos, 31, "플로팅 바 (세로)", free && f.set.Strip && f.set.Vertical)
		add(pos, 32, "플로팅 바 (가로)", free && f.set.Strip && !f.set.Vertical)
		if onMac && free {
			add(pos, 30, "창 닫기", false)
		}
		if !onMac || s.set.Float {
			line(pos)
		}
		if !s.set.Float && !onMac {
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
		} else if s.set.Float {
			if !onMac { // there it always is
				add(pos, 46, "맨 앞에 고정", !s.set.Loose)
			}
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
	if !onMac { // there the menu bar is on every screen, and the way back is in it
		bars := under(m, "모니터별 표시")
		for i, x := range list {
			add(bars, 100+i, x.name, !x.set.Off)
		}
		if screens() > len(list) {
			line(bars)
			add(bars, 52, "모든 모니터에 작업 표시줄 표시 (Windows 설정)", false)
		}
		if here {
			add(m, 35, which("위젯 숨기기"), false)
		}
	}
	line(m)
	tongue := under(m, "언어 · Language")
	add(tongue, 5, "시스템 기본값", a.set.Lang == "")
	add(tongue, 6, "한국어", a.set.Lang == "ko")
	add(tongue, 7, "English", a.set.Lang == "en")
	on := startsItself()
	add(m, 50, either("Windows 시작 시 자동 실행", "로그인 시 자동 실행"), on)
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
		a.tray(1) // its name may be another now
		a.redraw()
	case id == 4:
		a.set.Quiet = !a.set.Quiet
		a.save()
		if !a.set.Quiet {
			a.lookForNew()
		}
	case id == 8:
		a.mu.Lock()
		a.set.NoNews = !a.set.NoNews
		a.news.list, a.news.asked = nil, time.Time{}
		a.mu.Unlock()
		a.save()
		a.lookForNews()
	case id >= 400 && id < 400+len(told):
		openPage(told[id-400].Link)
	case id == 1:
		a.openPanel(s, "")
	case id == 2:
		a.refresh()
		a.redraw()
	case id >= 200 && id < 200+len(all):
		a.connect(all[id-200].Key, true)
	case id >= 230 && id < 230+len(keys) && here:
		a.choose(s, keys[id-230])
	case id == 48 && here:
		a.flip(s, "pc")
	case id == 30 && here:
		a.dock(s)
	case (id == 31 || id == 32) && here:
		if s.set.Strip = true; onMac {
			s.set.Strip, a.strips[1].set.Strip = s == a.strips[1], true
		}
		a.float(s, id == 31)
	case id == 36 && here:
		if s.set.Strip = false; onMac {
			a.strips[1].set.Strip = false
		}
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
	case id == 46 && here:
		a.press(s, "pin")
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
		openFolder(dataDir())
	case id == 52:
		openSettings("taskbar")
	case id == 60:
		a.quit()
	case id >= 100 && id < min(200, 100+len(list)):
		x := list[id-100]
		a.turn(x, !x.set.Off)
	}
}

/* ---------- the mouse, on a strip, the small window, the open card or a message ---------- */

func (a *app) mouseDown(s *strip, x float64) {
	s.down, s.dragging = true, false
	s.sizing = a.edge(s, x)
	s.from, s.origin = cursor(), windowRect(s.win)
}

func (a *app) mouseMove(h uintptr, s *strip, x, y float64) {
	if h == a.panel {
		if do := hit(a.panelSpots, x, y); do != a.tip {
			if a.tip == "" {
				watchLeave(h)
			}
			a.tip = do
			a.drawPanel()
		}
	}
	if s == nil {
		return
	}
	if s.down {
		p := cursor()
		dx, dy := p.X-s.from.X, p.Y-s.from.Y
		if s.sizing != 0 {
			s.set.Wide = clamp((float64(s.origin.w())+float64(int(dx)*s.sizing))/(s.scale*s.set.Zoom), 1, cardMost)
			s.dirty = true
			a.place(s)
			return
		}
		if !s.dragging && math.Hypot(float64(dx), float64(dy)) > 6*s.scale {
			s.dragging = true
			a.closePanel()
			a.hideBubble()
		}
		if s.dragging {
			carry(h, int(s.origin.L+dx), int(s.origin.T+dy))
		}
		return
	}
	if !s.hover {
		s.hover = true
		watchLeave(h)
		s.dirty = true
		a.place(s)
		if time.Since(a.lastRead) > 5*time.Minute {
			a.refresh("auto")
		}
	}
	at := hit(s.spots, x, y)
	if on := at == "pet"; on != s.onPet {
		if s.onPet = on; on {
			a.talk(s)
		}
	}
	if s.set.Float && !s.set.Strip { // the name of the button under the pointer, or the hour
		if at != "add" && at != "who" && !strings.HasPrefix(at, "h:") && y >= cardBar*s.scale*s.set.Zoom {
			at = ""
		}
		if at != s.tip {
			s.tip, s.dirty = at, true
			a.place(s)
		}
	}
}

func (a *app) mouseLeave(h uintptr, s *strip) {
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
}

// mouseLost is a drag that something else broke off.
func (a *app) mouseLost(s *strip) {
	was := s.dragging
	a.sized(s)
	s.down, s.dragging = false, false
	if was {
		a.drop(s)
	}
}

func (a *app) mouseUp(h uintptr, s *strip, x, y float64) {
	switch {
	case s != nil:
		was, drag := s.down, s.dragging
		pulled := a.sized(s)
		s.down, s.dragging = false, false
		letGo()
		if pulled {
			return
		}
		if drag {
			a.drop(s)
		} else if was {
			a.press(s, hit(s.spots, x, y))
		}
	case h == a.panel:
		do := hit(a.panelSpots, x, y)
		if strings.HasPrefix(do, "set:") { // a bar: as far as it was pressed
			do = fmt.Sprintf("%s:%d", do, int(clamp((x/a.scaleFor(a.anchor)-30)/(panelWide-46), 0, 1)*100+.5))
		}
		a.press(a.anchor, do)
	case h == a.bubble:
		a.bubblePressed(x, y)
	}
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

func (a *app) tick(id uintptr) {
	switch id {
	case 1:
		a.mu.Lock()
		start := !a.spinning && a.checking()
		a.spinning = a.spinning || start
		a.mu.Unlock()
		if start {
			a.clock(6, 90)
		}
		a.placeAll()
		if a.bubbleOn && time.Now().After(a.bubbleTill) {
			p := cursor()
			if r := windowRect(a.bubble); p.X < r.L || p.X >= r.R || p.Y < r.T || p.Y >= r.B {
				a.hideBubble()
			}
		}
	case 6: // the arrow goes round while something is checked
		a.mu.Lock()
		a.spin++
		if a.spinning = a.checking(); !a.spinning {
			a.spin = 0
		}
		a.mu.Unlock()
		if !a.spinning {
			a.clock(6, 0)
		}
		a.redraw()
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
			moveTo(a.bubble, x, y)
		}
	case 2:
		a.pulse()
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
		a.lookForNews()
		a.warn()
		a.sayNews(a.here())
		a.mu.Lock()
		due := time.Now().After(a.talkNext)
		a.mu.Unlock()
		if due {
			a.talk(a.here())
		}
	}
}

// wear puts the kept numbers on the subscriptions; call it with the lock held.
func (a *app) wear() {
	for _, s := range a.svc {
		k := a.set.Kept[s.Key]
		if k == nil {
			k = &Kept{}
		}
		if byHand(s.Key) && k.Hand && !s.Hand {
			s.Hand, s.Account, s.Plan, s.Why = true, "", "", ""
		}
		if !s.Hand {
			continue
		}
		k.wear(s)
	}
}

func (a *app) keep(key string, change func(*Kept)) {
	a.mu.Lock()
	k := a.set.Kept[key]
	if k == nil {
		k = &Kept{}
		a.set.Kept[key] = k
	}
	change(k)
	a.wear()
	a.mu.Unlock()
	a.save()
	a.redraw()
}

func (a *app) pasteUsage(key string) {
	ms := copiedMeters(key, a.copied(), time.Now())
	if len(ms) == 0 {
		ask(appName(), "클립보드에서 사용량을 찾을 수 없습니다.\n\n사용량 페이지에서 전체 복사(Ctrl+A, Ctrl+C) 후 다시 시도해 주세요.\n막대를 클릭해 직접 설정할 수도 있습니다.", 0x40)
		return
	}
	a.keep(key, func(k *Kept) { k.Meters, k.At = ms, time.Now() })
}

// blank is the limit that is set by hand before anything was pasted.
func (k *Kept) blank(key string) {
	if len(k.Meters) == 0 {
		k.Meters = noMeters(key)
	}
}

func (a *app) askReset(key string, i int) {
	m := newMenu()
	week, month := addUnder(m, tr("매주")), addUnder(m, tr("매월"))
	for d, n := range weekdays {
		addItem(week, 1+d, tr(n), false)
	}
	for d := 1; d <= 28; d++ {
		addItem(month, 100+d, fmt.Sprintf(tr("매월 %d일"), d), false)
	}
	addItem(m, 200, tr("5시간마다 (지금부터)"), false)
	addItem(m, 201, tr("설정 안 함"), false)
	id := a.pick(m)
	if id == 0 {
		return
	}
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	var hours float64
	var reset time.Time
	switch {
	case id <= 7:
		hours = 168
		if reset = day.AddDate(0, 0, (id-1-int(now.Weekday())+7)%7); !reset.After(now) {
			reset = reset.AddDate(0, 0, 7)
		}
	case id < 200:
		hours = 730
		if reset = time.Date(now.Year(), now.Month(), id-100, 0, 0, 0, 0, time.Local); !reset.After(now) {
			reset = reset.AddDate(0, 1, 0)
		}
	case id == 200:
		hours, reset = 5, now.Add(5*time.Hour)
	}
	a.keep(key, func(k *Kept) {
		k.blank(key)
		if i >= len(k.Meters) {
			return
		}
		x := &k.Meters[i]
		if hours > 0 {
			if old := meterName(x.Label, x.Hours); old == x.Label || x.Label == hoursLabel(x.Hours) {
				x.Label = strings.TrimSpace(strings.TrimSuffix(x.Label, hoursLabel(x.Hours)) + hoursLabel(hours))
			}
			x.Hours = hours
		}
		if x.Reset = reset; k.At.IsZero() {
			k.At = now
		}
	})
}

func petDir() string {
	d := filepath.Join(dataDir(), "pets")
	os.MkdirAll(d, 0o700)
	return d
}

func petFiles() (list []string) {
	l, _ := filepath.Glob(filepath.Join(petDir(), "*.txt"))
	for _, p := range l {
		list = append(list, strings.TrimSuffix(filepath.Base(p), ".txt"))
	}
	sort.Strings(list)
	if len(list) > 40 {
		list = list[:40]
	}
	return
}

// adopt makes the chosen animal the one that shows, and sets its pace.
func (a *app) adopt() {
	a.pet = nil
	a.clock(5, 0)
	if a.set.Pet == "off" {
		return
	}
	if a.set.Pet != "" {
		b, err := os.ReadFile(filepath.Join(petDir(), a.set.Pet+".txt"))
		if err == nil {
			a.pet, err = readPet(string(b))
		}
		if err != nil {
			logLine("그림: " + err.Error())
		}
	}
	if a.pet == nil {
		a.pet, _ = readPet(catText)
	}
	if a.pet != nil {
		a.clock(5, 1000/a.pet.FPS)
	}
}

func (a *app) setPet(name string) {
	a.set.Pet = name
	a.save()
	a.adopt()
	a.redraw()
}

func (a *app) pastePet() {
	text := a.copied()
	p, err := readPet(text)
	if err != nil {
		if ask("캐릭터 추가", err.Error()+"\n\n"+tr("AI에게 보낼 수정 요청을 복사할까요?"), 0x24) == 6 {
			a.copyOut(fmt.Sprintf(tr("방금 만든 픽셀 아트에 오류가 있어. %s\n같은 형식으로 수정해서 PET 1부터 끝까지 코드 블록 하나로 다시 보내 줘."), err.Error()))
		}
		return
	}
	name := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*.`, r) {
			return -1
		}
		return r
	}, p.Name))
	if name == "" || name == "off" {
		name = tr("내 캐릭터")
	}
	if os.WriteFile(filepath.Join(petDir(), name+".txt"), []byte(text), 0o600) != nil {
		ask("캐릭터 추가", "파일을 저장할 수 없습니다.", 0x30)
		return
	}
	a.setPet(name)
	a.say(fmt.Sprintf(tr("‘%s’ 추가 완료"), p.Name), "캐릭터를 클릭해 변경하거나 숨길 수 있습니다")
}

// petMenu fills a menu with what can be done about the animal; petChoice does it.
func (a *app) petMenu(m uintptr) {
	add := func(id int, text string, on bool) { addItem(m, id, tr(text), on) }
	a.petList = petFiles()
	add(290, "고양이", a.set.Pet == "")
	for i, n := range a.petList {
		add(300+i, n, a.set.Pet == n)
	}
	add(291, "숨기기", a.set.Pet == "off")
	addLine(m)
	add(295, "말풍선 표시", !a.set.Mute)
	add(296, "대사 추가", false)
	addLine(m)
	add(292, "AI 프롬프트 복사", false)
	add(293, "클립보드에서 추가", false)
	add(294, "캐릭터 폴더 열기", false)
}

func (a *app) petChoice(id int) {
	switch {
	case id == 290:
		a.setPet("")
	case id == 291:
		a.setPet("off")
	case id == 292:
		if a.copyOut(promptNow()) {
			a.say("프롬프트를 복사했습니다", "ChatGPT나 Claude에 붙여넣고 원하는 캐릭터를 입력하세요")
		}
	case id == 293:
		a.pastePet()
	case id == 294:
		openFolder(petDir())
	case id == 295:
		a.set.Mute = !a.set.Mute
		a.save()
		if a.set.Mute {
			a.hideBubble()
		} else {
			a.talk(a.here())
		}
	case id == 296:
		p := filepath.Join(dataDir(), "lines.txt")
		if _, err := os.Stat(p); err != nil {
			os.WriteFile(p, []byte(strings.ReplaceAll(tr("# 캐릭터가 할 말을 한 줄에 하나씩 입력하고 저장하세요. 바로 적용됩니다.\n# 상황별 대사: [reset] 리셋 후, [low] 80% 이상, [out] 한도 소진, [night] 새벽\n\n[any]\n"), "\n", "\r\n")), 0o600)
		}
		openText(p)
	case id >= 300 && id-300 < len(a.petList):
		a.setPet(a.petList[id-300])
	}
}

// canTalk says that there is an animal on the strip which may speak, and that nothing else shows.
func (a *app) canTalk(s *strip) bool {
	return s != nil && s.shown && s.box.W > 0 && a.pet != nil && !a.set.Mute && !a.bubbleOn && !a.panelOn && !s.dragging && !a.leaving
}

// talk has the animal on a strip say something, unless a message shows already or it is busy telling of a new version.
func (a *app) talk(s *strip) {
	if !a.canTalk(s) {
		return
	}
	l := a.look(s)
	if l.New != "" {
		return
	}
	if notes := trends(l.Services, l.Now); len(notes) > 0 && !a.saidTrend { // by turns: how the limits go, and what comes to its mind
		a.saidTrend = true
		a.tell(s, notes)
		return
	}
	a.saidTrend = false
	books := []map[string][]string{readLines(linesText)}
	if inEnglish.Load() {
		books[0] = readLines(linesTextEnglish)
	}
	if b, err := os.ReadFile(filepath.Join(dataDir(), "lines.txt")); err == nil && len(b) < 64<<10 {
		books = append(books, readLines(string(b)))
	}
	a.mu.Lock()
	reset := a.resetAt
	a.mu.Unlock()
	if line := chooseLine(books, moods(l.Services, l.Now, reset), a.lastLine, rand.Intn); line != "" {
		a.lastLine = line
		a.tell(s, []Note{{Text: line}})
	}
}

// tell has the animal on a strip say these things, the first in front of the others.
func (a *app) tell(s *strip, notes []Note) {
	if len(notes) == 0 {
		return
	}
	a.talker, a.tail, a.notes, a.spread = s, 0, notes, false
	if m := workArea(s.win); !s.set.Float && !s.plan.flat || s.set.Float && s.set.Strip && !s.plan.flat { // tall: beside it
		if a.tail = 1; s.at.L-m.L < 200 {
			a.tail = -1
		}
	} else if s.at.T-m.T < 60 && !s.set.Float || s.set.Float && !s.set.Strip && float64(m.B-s.at.B) > 80*s.scale {
		a.tail = 2 // under the small window it covers none of the readings
	}
	a.drawTalk()
	reveal(a.bubble)
	a.bubbleOn, a.bubbleTill = true, time.Now().Add(time.Duration(5+min(len(notes)-1, 2))*time.Second)
	a.talkNext = time.Now().Add(time.Duration(12+rand.Intn(9)) * time.Minute)
}

func (a *app) drawTalk() {
	c, boxes := drawTalk(a.look(a.talker), a.text, a.talker.scale, a.notes, a.tail, a.spread)
	a.talkW, a.talkH, a.noteBoxes, a.talkAt = c.W, c.H, boxes, boxes[0].Y+boxes[0].H/2
	x, y := a.mouth()
	show(a.bubble, c, x, y, 255)
}

// bubblePressed spreads a stack out; when it is open, or there is only one, it leads to what the balloon is about.
func (a *app) bubblePressed(x, y float64) {
	s := a.talker
	if s == nil {
		a.hideBubble()
		return
	}
	if len(a.notes) > 1 && !a.spread {
		a.spread, a.bubbleTill = true, time.Now().Add(15*time.Second)
		a.drawTalk()
		return
	}
	for i, b := range a.noteBoxes {
		if key, link := a.notes[i].Key, a.notes[i].Link; (key != "" || link != "") && int(x) >= b.X && int(x) < b.X+b.W && int(y) >= b.Y && int(y) < b.Y+b.H {
			a.hideBubble()
			if link != "" {
				openPage(link)
				return
			}
			a.press(s, "s:"+key)
			return
		}
	}
	a.hideBubble()
}

// mouth is where the balloon stands now, for the animal walks.
func (a *app) mouth() (x, y int) {
	s, gap := a.talker, int(3*a.talker.scale)
	left, right, top := a.pet.stands(s.box, a.beat)
	left, right, top = left+int(s.at.L), right+int(s.at.L), top+int(s.at.T)
	middle, foot := (left+right)/2, int(s.at.T)+s.box.Y+s.box.H
	switch a.tail {
	case 1:
		x, y = int(s.at.L)-a.talkW-gap, (top+foot)/2-a.talkAt
	case -1:
		x, y = int(s.at.R)+gap, (top+foot)/2-a.talkAt
	case 2:
		x, y = middle-a.talkW/2, int(s.at.B)+gap
	default:
		if x, y = middle-a.talkW/2, top-a.talkH-gap; !s.set.Float { // clear of the taskbar
			y = int(s.at.T) - a.talkH - gap
		}
	}
	m := screenOf(s.win)
	return clampInt(x, int(m.L), max(int(m.L), int(m.R)-a.talkW)), clampInt(y, int(m.T), max(int(m.T), int(m.B)-a.talkH))
}

type rect struct{ L, T, R, B int32 }

func (r rect) w() int { return int(r.R - r.L) }

func (r rect) h() int { return int(r.B - r.T) }

type point struct{ X, Y int32 }
