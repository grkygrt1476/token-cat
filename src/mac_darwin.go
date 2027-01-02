package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The Mac's part. There are two places to show things: the menu bar, always there, and a window that can be opened besides. Each has its
// own choice of what it shows, as each monitor has on Windows. A place on the screen counts in half points, so the scale is always 2.

const (
	barItem   = uintptr(1) // the item in the menu bar, among the windows
	macScale  = 2.0
	barHigh   = 22.0
	agentName = "io.github.grkygrt1476.tokencat"
)

func init() {
	runtime.LockOSThread() // the Mac draws and listens on the first thread only
	assetEnd = "-mac.zip"
}

func dpiOf(uintptr) float64     { return macScale }
func workArea(h uintptr) rect   { _, w := screenAt(h, false, point{}); return w }
func screenOf(h uintptr) rect   { all, _ := screenAt(h, false, point{}); return all }
func workAreaAt(p point) rect   { _, w := screenAt(0, true, p); return w }
func screens() int              { return 1 }
func letGo()                    {}
func watchLeave(uintptr)        {}
func carry(h uintptr, x, y int) { moveTo(h, x, y) }
func openSettings(string)       {}
func openFolder(dir string)     { open(dir, false) }
func openText(file string)      { open(file, true) }
func fromStore() bool           { return false }
func (a *app) tray(uintptr)     {}
func (a *app) pulse()           {}
func (a *app) step(*strip, int) {}
func (a *app) clock(id, ms int) { timer(id, ms) }

func openPage(url string) {
	if strings.HasPrefix(url, "https://") {
		open(url, false)
	}
}

func systemKorean() bool {
	out, _ := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	first, _, _ := strings.Cut(strings.Trim(string(out), "( \n"), ",")
	return strings.Contains(first, "ko")
}

/* ---------- from start to end ---------- */

func main() {
	defer func() {
		if r := recover(); r != nil {
			logLine(fmt.Sprintf("멈춤: %v", r))
			panic(r)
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
	a.text = macText{}
	run()
	logLine("끝")
}

// for the checks on GitHub: what they start, and what they want done on the first thread
var (
	readyToo func()
	tryNext  = make(chan func(), 8)
)

// ready is called once the Mac has the program running.
func (a *app) ready() {
	a.panel, a.bubble = newWindow(1), newWindow(0)
	bar := &strip{key: "menubar", primary: true, win: barItem, barWin: barItem, present: true, shown: true, scale: macScale, dirty: true, plan: stripPlan{flat: true}}
	win := &strip{key: "window", win: newWindow(2), barWin: barItem, present: true, scale: macScale, dirty: true}
	bar.set = a.set.of(bar.key, true)
	bar.set.Off, bar.set.Float = false, false
	seen := a.set.Bars[win.key] != nil
	if win.set = a.set.of(win.key, false); !seen {
		win.set.Off = true
	}
	win.set.Float = true
	a.strips = []*strip{bar, win}
	a.light = !dark(false)
	a.adopt()
	a.readComputer()
	a.placeAll()
	a.talkNext = time.Now().Add(3 * time.Minute)
	timer(1, 250)
	timer(2, 2000)
	timer(3, 30000)
	timer(4, 6000)
	go tidyVersions()
	go func() { // programs that npm or Homebrew put in place are found by the path the person's own shell has
		if p := shellPath(); p != "" {
			os.Setenv("PATH", p)
		}
		a.wake(msgScan, 1)
	}()
	if a.first {
		a.save()
		time.AfterFunc(700*time.Millisecond, func() { a.wake(msgOpen, 0) }) // the item has its place by then
	}
	if readyToo != nil {
		readyToo()
	}
}

func shellPath() string {
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/zsh"
	}
	ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
	defer stop()
	out, _ := exec.CommandContext(ctx, sh, "-ilc", `echo; echo "TOKENCAT_PATH=$PATH"`).Output()
	for _, l := range strings.Split(string(out), "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(l), "TOKENCAT_PATH="); ok && strings.Contains(p, "/") {
			return p
		}
	}
	return ""
}

func (a *app) woken(m uint32, what int) {
	select {
	case f := <-tryNext:
		f()
		return
	default:
	}
	switch m {
	case 0, msgOpen:
		a.closePanel()
		a.openPanel(a.strips[0], "")
	case msgRead:
		a.redraw()
		a.warn()
	case msgScan:
		if what == 1 {
			a.refresh()
		}
		a.redraw()
	case msgSwap:
		if what == 1 {
			a.swap()
		} else {
			a.redraw()
		}
	}
}

/* ---------- the menu bar and the window ---------- */

func (a *app) placeAll() {
	names := []string{tr("메뉴 막대"), tr("창")}
	if light := !dark(false); light != a.light {
		a.light = light
		a.strips[0].dirty, a.strips[1].dirty = true, true
	}
	for i, s := range a.strips {
		s.name = names[i]
		a.place(s)
	}
}

func (a *app) place(s *strip) {
	if s.dragging || a.leaving {
		return
	}
	if s.win == barItem {
		if light := !dark(true); s.dirty || light != a.barLight {
			a.barLight, s.dirty = light, false
			l := a.look(s)
			l.Light = light
			s.pic, s.spots, s.box = drawBar(l, a.text, macScale, barHigh, false)
			a.paint(s)
		}
		s.at = windowRect(barItem)
		return
	}
	if on := !s.set.Off; on != s.shown {
		if s.shown, s.dirty = on, true; !on {
			hide(s.win)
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
	x, y := a.floatAt(s, l, extra{l.New != "", l.Pet != nil})
	a.lay(s, l, x, y, false)
}

func show(h uintptr, c *Canvas, x, y int, _ uint8) {
	if h == barItem {
		showBar(c, appName())
		return
	}
	showWindow(h, c, x, y)
}

// openWindow shows the window besides the menu bar, or closes it.
func (a *app) openWindow(on bool) {
	w := a.strips[1]
	w.set.Off = !on
	a.save()
	if on {
		a.refresh()
	}
	a.redraw()
}

func (a *app) drop(s *strip) {
	r := windowRect(s.win)
	s.set.X, s.set.Y, s.set.Placed = int(r.L), int(r.T), true
	a.save()
	s.at = rect{}
	a.redraw()
}

func (a *app) barPressed(right bool, x float64) {
	s := a.strips[0]
	a.hideBubble()
	if right {
		a.menu(s)
		return
	}
	do := hit(s.spots, x, 10)
	if do == "" {
		do = "s:"
	}
	a.press(s, do)
}

func (a *app) mouse(h uintptr, what int, x, y float64) {
	s := a.stripOf(h)
	switch what {
	case 0:
		if s != nil {
			a.mouseDown(s, x)
		}
	case 1:
		if s != nil {
			on := s.sizing != 0 || a.edge(s, x) != 0
			if on || a.sizer {
				sizeCursor(on)
			}
			a.sizer = on
		}
		a.mouseMove(h, s, x, y)
	case 2:
		a.mouseUp(h, s, x, y)
	case 3:
		if s != nil {
			a.menu(s)
		} else if h == a.panel {
			a.menu(a.anchor)
		}
	case 4:
		a.mouseLeave(h, s)
	case 5, 6: // Escape, or something else was pressed
		if h == a.panel {
			a.closePanel()
		}
	}
}

/* ---------- this computer ---------- */

func (a *app) readComputer() {
	idle, all := processor()
	if d := all - a.times[1]; a.times[1] != 0 && all > a.times[1] {
		a.cpu.Val = clamp(100*(1-float64(idle-a.times[0])/float64(d)), 0, 100)
		a.cpu.Hist = pushHist(a.cpu.Hist, a.cpu.Val)
	}
	a.times[0], a.times[1] = idle, all
	if used, most := memory(); most > 0 {
		a.ram.Val = clamp(float64(used)/float64(most)*100, 0, 100)
		a.ram.Hist = pushHist(a.ram.Hist, a.ram.Val)
		a.ram.Note = fmt.Sprintf("%.1f/%.0fGB", float64(used)/(1<<30), float64(most)/(1<<30))
	}
	if v := graphics(); v >= 0 {
		a.mu.Lock()
		a.gpu = Gauge{"GPU", clamp(v, 0, 100), "", pushHist(a.gpu.Hist, clamp(v, 0, 100))}
		a.gpuAt = time.Now()
		a.mu.Unlock()
	}
}

func agentFile() string  { return home("Library", "LaunchAgents", agentName+".plist") }
func startsItself() bool { return isFile(agentFile()) }

func (a *app) startup(on bool) {
	if !on {
		os.Remove(agentFile())
		return
	}
	b := bundle()
	if b == "" || strings.Contains(b, "/AppTranslocation/") || strings.HasPrefix(b, "/Volumes/") {
		ask(appName(), "앱을 응용 프로그램 폴더로 옮긴 뒤 다시 시도해 주세요.", 0x30)
		return
	}
	os.MkdirAll(filepath.Dir(agentFile()), 0o755)
	path := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(b)
	if os.WriteFile(agentFile(), []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>`+agentName+`</string>
<key>ProgramArguments</key><array><string>/usr/bin/open</string><string>-g</string><string>`+path+`</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`), 0o644) != nil {
		ask(appName(), "자동 실행을 설정할 수 없습니다. 회사 PC는 관리자 정책으로 제한될 수 있습니다.", 0x30)
	}
}

/* ---------- the services' own programs ---------- */

func program(key string) string {
	name := map[string]string{"gemini": "agy", "actions": "gh"}[key]
	if name == "" {
		name = key
	}
	switch key {
	case "claude", "codex", "grok", "gemini", "copilot", "actions":
	default:
		return ""
	}
	list := []string{home(".local", "bin", name), home("."+key, "bin", name)}
	if key == "codex" {
		list = append(list, newest(home(".codex", "packages", "standalone", "releases", "*", "bin", "codex")), newest(home(".codex", "packages", "standalone", "releases", "*", "codex")))
	}
	p := onPath(name)
	if low := strings.ToLower(p); strings.Contains(low, "copilotcli") || strings.Contains(low, "copilot-chat") {
		p = "" // VS Code's stand-in, which only offers to install the real one
	}
	list = append(list, "/opt/homebrew/bin/"+name, "/usr/local/bin/"+name, p)
	if key == "codex" {
		list = append(list, "/Applications/Codex.app/Contents/Resources/codex", "/Applications/ChatGPT.app/Contents/Resources/codex", "/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex")
	}
	if key == "claude" {
		list = append(list, inApp(home("Library", "Application Support", "Claude", "claude-code"), "claude.app", "Contents", "MacOS", "claude"))
	}
	return firstFile(list...)
}

func quiet(ctx context.Context, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...)
	c.Dir = home()
	return c
}

// connectScript is what the Terminal runs: the service's own installer when its program is missing, then its own sign-in, which opens the
// browser. When it ends, however it ends, it leaves a note.
func connectScript(key string, install bool, note string) string {
	type way struct{ name, get, find, login string }
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	w := map[string]way{
		"claude":  {"Claude", "curl -fsSL https://claude.ai/install.sh | bash", home(".local", "bin", "claude"), "auth login"},
		"codex":   {"Codex", "curl -fsSL https://chatgpt.com/codex/install.sh | CODEX_NON_INTERACTIVE=1 sh", home(".local", "bin", "codex"), "login"},
		"grok":    {"Grok", "curl -fsSL https://x.ai/cli/install.sh | bash", home(".grok", "bin", "grok"), "login"},
		"gemini":  {"Gemini", "curl -fsSL https://antigravity.google/cli/install.sh | bash", home(".local", "bin", "agy"), ""},
		"copilot": {"GitHub Copilot", "curl -fsSL https://gh.io/copilot-install | bash", home(".local", "bin", "copilot"), "login"},
		"actions": {"GitHub", `b=$(command -v brew || ls /opt/homebrew/bin/brew /usr/local/bin/brew 2>/dev/null | head -1)
if [ -n "$b" ]; then "$b" install gh; else open https://cli.github.com; echo ` + quote(tr("열린 페이지에서 GitHub CLI를 설치한 뒤 다시 연결해 주세요.")) + `; exit; fi`, "/opt/homebrew/bin/gh", "auth refresh -h github.com -s user"},
	}[key]
	s := []string{"#!/bin/bash", "note=" + quote(note), `trap 'touch "$note"' EXIT`, "export PATH=" + quote(os.Getenv("PATH")) + `:"$HOME/.local/bin"`, "clear", "echo " + quote(fmt.Sprintf(tr("%s 연결"), w.name))}
	p := program(key)
	if install {
		s = append(s, "echo "+quote(tr("공식 프로그램을 설치하는 중입니다. 1~2분 정도 걸릴 수 있습니다.")), w.get)
		p = w.find
	}
	tell := "브라우저에서 로그인을 완료해 주세요."
	if key == "gemini" { // it has no sign-in command of its own: it asks when it is opened
		tell = "Antigravity가 열리면 Google 계정으로 로그인해 주세요. 로그인 후 입력창이 나타나면 이 창을 닫아 주세요."
	}
	login := `"$p" ` + w.login
	if key == "actions" { // tokens meant for other programs would stand in the way; without a sign-in there is nothing to widen
		tell = "이 창에 표시된 코드를 브라우저에 입력하고 승인해 주세요."
		s = append(s, "unset GH_TOKEN GITHUB_TOKEN", `export PATH="$PATH:/usr/local/bin"`)
		login += ` || "$p" auth login -h github.com -p https -w -s user`
	}
	failed := ""
	if key != "gemini" { // closing it is how that one ends
		failed = " || { echo; echo " + quote(tr("로그인이 완료되지 않았습니다. 토큰캣에서 다시 시도해 주세요.")) + "; exit 1; }"
	}
	s = append(s, "p="+quote(p), `[ -x "$p" ] || p=$(command -v `+filepath.Base(w.find)+")",
		`[ -n "$p" ] || { echo; echo `+quote(tr("설치하지 못했습니다. 인터넷 연결을 확인한 뒤 토큰캣에서 '연결'을 다시 눌러 주세요."))+"; exit 1; }",
		"echo "+quote(tr(tell)), login+failed, "echo", "echo "+quote(tr("완료되었습니다. 이 창을 닫아도 됩니다.")))
	return strings.Join(s, "\n") + "\n"
}

// runConnect opens the Terminal with the script, so everything that happens can be seen, and waits until it is through.
func runConnect(key string, install bool) error {
	file, note := filepath.Join(dataDir(), "connect.command"), filepath.Join(dataDir(), "connect.done")
	os.Remove(note)
	os.Remove(file)
	if err := os.WriteFile(file, []byte(connectScript(key, install, note)), 0o700); err != nil {
		return err
	}
	if exec.Command("/usr/bin/open", "-a", "Terminal", file).Run() != nil {
		return errors.New("창을 열 수 없습니다")
	}
	for i := 0; i < 900 && !isFile(note); i++ {
		time.Sleep(time.Second)
	}
	os.Remove(note)
	os.Remove(file)
	return nil
}

/* ---------- versions ---------- */

const programFile = "TokenCat-mac.zip"

// bundle is the TokenCat.app this program runs from.
func bundle() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	if b := filepath.Dir(filepath.Dir(filepath.Dir(self))); strings.HasSuffix(b, ".app") {
		return b
	}
	return ""
}

func fetch(url string, most int64, to io.Writer) error {
	rest, ok := strings.CutPrefix(url, "https://")
	host, _, _ := strings.Cut(rest, "/")
	if !ok || host != "api.github.com" && host != "github.com" && host != "raw.githubusercontent.com" {
		return errors.New("GitHub 주소가 아닙니다")
	}
	r, _ := http.NewRequest("GET", url, nil)
	r.Header.Set("User-Agent", "TokenCat/"+version)
	if host == "api.github.com" {
		r.Header.Set("Accept", "application/vnd.github+json")
	}
	got, err := (&http.Client{Timeout: 3 * time.Minute}).Do(r)
	if err != nil {
		return errors.New("GitHub에 연결할 수 없습니다")
	}
	defer got.Body.Close()
	switch {
	case got.StatusCode == 404:
		return errNone
	case got.StatusCode == 403 || got.StatusCode == 429:
		return errors.New("요청 한도 초과 · 잠시 후 다시 시도")
	case got.StatusCode != 200:
		return fmt.Errorf(tr("GitHub 오류 (%d)"), got.StatusCode)
	}
	n, err := io.Copy(to, io.LimitReader(got.Body, most+1))
	if err != nil {
		return errors.New("다운로드가 중단되었습니다")
	}
	if n > most {
		return errors.New("파일 크기 초과")
	}
	return nil
}

// keptEditions are this version and those that were brought here before.
func keptEditions() []Edition {
	list := []Edition{{Num: version, Notes: notes}}
	dirs, _ := os.ReadDir(filepath.Join(dataDir(), "versions"))
	for _, d := range dirs {
		if d.Name() == version || !reNum.MatchString(d.Name()) || !isFile(filepath.Join(editionDir(d.Name()), programFile)) {
			continue
		}
		var e Edition
		b, _ := os.ReadFile(filepath.Join(editionDir(d.Name()), "info.json"))
		json.Unmarshal(b, &e)
		e.Num = d.Name()
		list = append(list, e)
	}
	return list
}

func bring(e Edition) error {
	os.MkdirAll(editionDir(e.Num), 0o700)
	to := filepath.Join(editionDir(e.Num), programFile)
	f, err := os.Create(to + ".part")
	if err != nil {
		return errors.New("파일을 만들 수 없습니다")
	}
	sum := sha256.New()
	err = fetch(e.URL, 80<<20, io.MultiWriter(f, sum))
	f.Close()
	if err == nil && hex.EncodeToString(sum.Sum(nil)) != e.Digest {
		err = errors.New("파일 검증에 실패했습니다")
	}
	if err != nil {
		os.Remove(to + ".part")
		return err
	}
	if os.Rename(to+".part", to) != nil {
		return errors.New("파일을 저장할 수 없습니다")
	}
	noteEdition(e)
	return nil
}

// swap puts the wanted version in this one's place and opens it.
func (a *app) swap() {
	a.mu.Lock()
	num := a.vers.want
	a.vers.want = ""
	a.mu.Unlock()
	if num == "" || a.leaving {
		return
	}
	err := change(bundle(), filepath.Join(editionDir(num), programFile))
	if err == nil {
		logLine("버전 " + version + " → " + num)
		a.leaving = true
		a.quit()
		return
	}
	logLine("바꾸기: " + err.Error())
	a.mu.Lock()
	a.vers.say = err.Error()
	a.mu.Unlock()
	a.redraw()
}

func change(here, zip string) error {
	if here == "" || strings.Contains(here, "/AppTranslocation/") {
		return errors.New("폴더 쓰기 권한이 없습니다")
	}
	side := filepath.Join(filepath.Dir(here), ".TokenCat.new")
	old := filepath.Join(filepath.Dir(here), ".TokenCat.old")
	os.RemoveAll(side)
	os.RemoveAll(old)
	defer os.RemoveAll(side)
	if exec.Command("/usr/bin/ditto", "-x", "-k", zip, side).Run() != nil || !isFile(filepath.Join(side, "TokenCat.app", "Contents", "MacOS", "TokenCat")) {
		return errors.New("폴더 쓰기 권한이 없습니다")
	}
	if os.Rename(here, old) != nil {
		return errors.New("폴더 쓰기 권한이 없습니다")
	}
	if os.Rename(filepath.Join(side, "TokenCat.app"), here) != nil || exec.Command("/usr/bin/open", "-n", here).Run() != nil {
		os.RemoveAll(here)
		os.Rename(old, here)
		return errors.New("새 버전을 적용할 수 없습니다")
	}
	return nil
}

// tidyVersions clears away what a change of versions left, once this one runs well.
func tidyVersions() {
	time.Sleep(15 * time.Second)
	if b := bundle(); b != "" {
		os.RemoveAll(filepath.Join(filepath.Dir(b), ".TokenCat.old"))
	}
}
