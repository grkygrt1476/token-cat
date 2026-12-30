//go:build windows

package main

import (
	"fmt"
	"os"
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
		ask(appName(), "복사한 글에서 사용량을 찾지 못했습니다.\n\n사용량 페이지에서 Ctrl+A, Ctrl+C로 전체를 복사한 다음 다시 눌러 주세요.\n그래도 안 되면 막대를 눌러 직접 맞출 수 있습니다.", 0x40)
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
		u("AppendMenuW", month, flags, uintptr(100+d), wide(fmt.Sprintf(tr("매달 %d일"), d)))
	}
	u("AppendMenuW", m, 0x10, week, wide(tr("매주")))
	u("AppendMenuW", m, 0x10, month, wide(tr("매달")))
	u("AppendMenuW", m, 0, 200, wide(tr("5시간마다 (지금부터)")))
	u("AppendMenuW", m, 0, 201, wide(tr("정하지 않음")))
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
		if ask("그림 넣기", err.Error()+"\n\n"+tr("GPT나 Claude에게 고쳐 달라고 할 말을 복사할까요?"), 0x24) == 6 {
			a.copyOut(fmt.Sprintf(tr("네가 만든 도트 그림에 문제가 있어. %s\n같은 형식으로 고쳐서, PET 1부터 끝까지 코드 블록 하나로 다시 보내 줘."), err.Error()))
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
		name = tr("내 그림")
	}
	if os.WriteFile(filepath.Join(petDir(), name+".txt"), []byte(text), 0o600) != nil {
		ask("그림 넣기", "파일을 저장하지 못했습니다.", 0x30)
		return
	}
	a.setPet(name)
	a.say(fmt.Sprintf(tr("‘%s’ 넣었습니다"), p.Name), "그림을 누르면 바꾸거나 끌 수 있습니다")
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
	add(291, "끄기", a.set.Pet == "off")
	u("AppendMenuW", m, 0x800, 0, 0)
	add(292, "① GPT·Claude에게 줄 지시문 복사", false)
	add(293, "② 받은 그림 넣기 (복사한 다음 누르기)", false)
	add(294, "그림 폴더 열기", false)
}

func (a *app) petChoice(id int) {
	switch {
	case id == 290:
		a.setPet("")
	case id == 291:
		a.setPet("off")
	case id == 292:
		if a.copyOut(promptNow()) {
			a.say("지시문을 복사했습니다", "GPT나 Claude에 붙여넣고 원하는 그림을 적으세요")
		}
	case id == 293:
		a.pastePet()
	case id == 294:
		call(shell32, "ShellExecuteW", 0, wide("open"), wide(petDir()), 0, 0, 1)
	case id >= 300 && id-300 < len(a.petList):
		a.setPet(a.petList[id-300])
	}
}
