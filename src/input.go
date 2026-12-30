//go:build windows

package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

// wear puts the kept numbers on the subscriptions; call it with the lock held.
func (a *app) wear() {
	for _, s := range a.svc {
		if !s.Hand {
			continue
		}
		k := a.set.Kept[s.Key]
		if k == nil {
			k = &Kept{}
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
	ms := pageMeters(a.copied(), (&Kept{}).usual(key), time.Now())
	if len(ms) == 0 {
		ask(appName(), "클립보드에서 사용량을 찾을 수 없습니다.\n\n사용량 페이지에서 전체 복사(Ctrl+A, Ctrl+C) 후 다시 시도해 주세요.\n막대를 클릭해 직접 설정할 수도 있습니다.", 0x40)
		return
	}
	a.keep(key, func(k *Kept) { k.Meters, k.At = ms, time.Now() })
}

// blank is the limit that is set by hand before anything was pasted.
func (k *Kept) blank(key string) {
	if len(k.Meters) == 0 {
		h := k.usual(key)
		k.Meters = []Meter{{Label: hoursLabel(h), Hours: h}}
	}
}

func (a *app) askReset(key string, i int) {
	m := u("CreatePopupMenu")
	week, month := u("CreatePopupMenu"), u("CreatePopupMenu")
	for d, n := range weekdays {
		u("AppendMenuW", week, 0, uintptr(1+d), wide(tr(n)))
	}
	for d := 1; d <= 28; d++ {
		flags := uintptr(0)
		if d%7 == 1 && d > 1 {
			flags = 0x20
		}
		u("AppendMenuW", month, flags, uintptr(100+d), wide(fmt.Sprintf(tr("매월 %d일"), d)))
	}
	u("AppendMenuW", m, 0x10, week, wide(tr("매주")))
	u("AppendMenuW", m, 0x10, month, wide(tr("매월")))
	u("AppendMenuW", m, 0, 200, wide(tr("5시간마다 (지금부터)")))
	u("AppendMenuW", m, 0, 201, wide(tr("설정 안 함")))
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
	u("KillTimer", a.main, 5)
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
		u("SetTimer", a.main, 5, uintptr(1000/a.pet.FPS), 0)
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
	add := func(id int, text string, on bool) {
		flags := uintptr(0)
		if on {
			flags = 8
		}
		u("AppendMenuW", m, flags, uintptr(id), wide(tr(text)))
	}
	a.petList = petFiles()
	add(290, "고양이", a.set.Pet == "")
	for i, n := range a.petList {
		add(300+i, n, a.set.Pet == n)
	}
	add(291, "숨기기", a.set.Pet == "off")
	u("AppendMenuW", m, 0x800, 0, 0)
	add(295, "말풍선 표시", !a.set.Mute)
	add(296, "대사 추가", false)
	u("AppendMenuW", m, 0x800, 0, 0)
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
		call(shell32, "ShellExecuteW", 0, wide("open"), wide(petDir()), 0, 0, 1)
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
		exec.Command("notepad.exe", p).Start()
	case id >= 300 && id-300 < len(a.petList):
		a.setPet(a.petList[id-300])
	}
}

// talk has the animal on a strip say something, unless a message shows already or it is busy telling of a new version.
func (a *app) talk(s *strip) {
	if s == nil || !s.shown || s.box.W == 0 || a.pet == nil || a.set.Mute || a.bubbleOn || a.panelOn || s.dragging || a.leaving {
		return
	}
	l := a.look(s)
	if l.New != "" {
		return
	}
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
	line := chooseLine(books, moods(l.Services, l.Now, reset), a.lastLine, rand.Intn)
	if line == "" {
		return
	}
	a.lastLine = line
	a.talker, a.tail = s, 0
	if m := workArea(s.win); !s.set.Float && !s.plan.flat || s.set.Float && s.set.Strip && !s.plan.flat { // tall: beside it
		if a.tail = 1; s.at.L-m.L < 200 {
			a.tail = -1
		}
	} else if s.at.T-m.T < 60 && !s.set.Float || s.set.Float && !s.set.Strip && float64(m.B-s.at.B) > 80*s.scale {
		a.tail = 2 // under the small window it covers none of the readings
	}
	c := drawTalk(l, a.text, s.scale, line, a.tail)
	a.talkW, a.talkH = c.W, c.H
	x, y := a.mouth()
	show(a.bubble, c, x, y, 255)
	u("ShowWindow", a.bubble, 8)
	a.bubbleOn, a.bubbleTill = true, time.Now().Add(5*time.Second)
	a.talkNext = time.Now().Add(time.Duration(12+rand.Intn(9)) * time.Minute)
}

// mouth is where the balloon stands now, for the animal walks.
func (a *app) mouth() (x, y int) {
	s, gap := a.talker, int(3*a.talker.scale)
	left, right, top := a.pet.stands(s.box, a.beat)
	left, right, top = left+int(s.at.L), right+int(s.at.L), top+int(s.at.T)
	middle, foot := (left+right)/2, int(s.at.T)+s.box.Y+s.box.H
	switch a.tail {
	case 1:
		x, y = int(s.at.L)-a.talkW-gap, (top+foot-a.talkH)/2
	case -1:
		x, y = int(s.at.R)+gap, (top+foot-a.talkH)/2
	case 2:
		x, y = middle-a.talkW/2, int(s.at.B)+gap
	default:
		if x, y = middle-a.talkW/2, top-a.talkH-gap; !s.set.Float { // clear of the taskbar
			y = int(s.at.T) - a.talkH - gap
		}
	}
	m := monitorOf(s.win).All
	return clampInt(x, int(m.L), max(int(m.L), int(m.R)-a.talkW)), clampInt(y, int(m.T), max(int(m.T), int(m.B)-a.talkH))
}
