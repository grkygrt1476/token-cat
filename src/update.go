//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// repo is where new versions come from: the public releases of this GitHub repository. GitHub's own build puts the name of the
// repository it runs in here, so a fork follows itself. The program only asks for the list and for files; it tells GitHub nothing.
var repo = "grkygrt1476/token-cat"

// notes is what this version brought, for the history.
const notes = "· + 버튼으로 서비스 추가·제거\n· CPU·RAM 바로 숨기기\n· 업데이트가 있으면 캐릭터가 말풍선으로 알림\n· 캐릭터가 말풍선으로 한마디 (직접 추가 가능)\n· 시간대별 사용량을 칸에서 바로 확인\n· 메뉴 구성과 문구 개선" +
	"\nEnglish\n· Add or remove services with the + button\n· Hide CPU·RAM in one click\n· Your character announces updates\n· Your character has things to say, and you can add lines\n· Hover over an hour to read its usage\n· Clearer menus and wording"

const programFile = "TokenCat.exe"

/* ---------- asking GitHub, with Windows' own web service: its proxy settings and certificates count ---------- */

var winhttp = syscall.NewLazyDLL("winhttp.dll")

//go:uintptrescapes
func web(name string, a ...uintptr) uintptr { return call(winhttp, name, a...) }

var errNone = errors.New("404")

// fetch gets one address over HTTPS and hands on what comes, up to a limit.
func fetch(url string, most int64, to io.Writer) error {
	rest, ok := strings.CutPrefix(url, "https://")
	host, path, _ := strings.Cut(rest, "/")
	if !ok || host != "api.github.com" && host != "github.com" {
		return errors.New("GitHub 주소가 아닙니다")
	}
	down := errors.New("GitHub에 연결할 수 없습니다")
	s := web("WinHttpOpen", wide("TokenCat/"+version), 4, 0, 0, 0)
	if s == 0 {
		return down
	}
	defer web("WinHttpCloseHandle", s)
	web("WinHttpSetTimeouts", s, 10000, 10000, 15000, 30000)
	c := web("WinHttpConnect", s, wide(host), 443, 0)
	if c == 0 {
		return down
	}
	defer web("WinHttpCloseHandle", c)
	r := web("WinHttpOpenRequest", c, wide("GET"), wide("/"+path), 0, 0, 0, 0x00800000)
	if r == 0 {
		return down
	}
	defer web("WinHttpCloseHandle", r)
	if host == "api.github.com" {
		web("WinHttpAddRequestHeaders", r, wide("Accept: application/vnd.github+json\r\nX-GitHub-Api-Version: 2022-11-28"), 0xFFFFFFFF, 0x20000000)
	}
	if web("WinHttpSendRequest", r, 0, 0, 0, 0, 0, 0) == 0 || web("WinHttpReceiveResponse", r, 0) == 0 {
		return down
	}
	var code, size uint32 = 0, 4
	web("WinHttpQueryHeaders", r, 19|0x20000000, 0, uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&size)), 0)
	switch {
	case code == 404:
		return errNone
	case code == 403 || code == 429:
		return errors.New("요청 한도 초과 · 잠시 후 다시 시도")
	case code != 200:
		return fmt.Errorf(tr("GitHub 오류 (%d)"), code)
	}
	buf := make([]byte, 64<<10)
	for got := int64(0); ; {
		var n uint32
		if web("WinHttpReadData", r, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n))) == 0 {
			return errors.New("다운로드가 중단되었습니다")
		}
		if n == 0 {
			return nil
		}
		if got += int64(n); got > most {
			return errors.New("파일 크기 초과")
		}
		if _, err := to.Write(buf[:n]); err != nil {
			return err
		}
	}
}

/* ---------- the versions kept on this computer ---------- */

func editionDir(num string) string { return filepath.Join(dataDir(), "versions", num) }

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err == nil {
		err = out.Close()
	} else {
		out.Close()
	}
	return err
}

func noteEdition(e Edition) {
	b, _ := json.Marshal(e)
	os.WriteFile(filepath.Join(editionDir(e.Num), "info.json"), b, 0o600)
}

// keepSelf puts a copy of this version aside, so that it can be gone back to, and clears away what is too old.
func keepSelf() {
	noteInstalled()
	self, err := os.Executable()
	if err != nil {
		return
	}
	dir := editionDir(version)
	to := filepath.Join(dir, programFile)
	mine, _ := os.Stat(self)
	b, _ := os.Stat(to)
	if mine != nil && (b == nil || mine.Size() != b.Size() || mine.ModTime().After(b.ModTime())) {
		os.MkdirAll(dir, 0o700)
		if copyFile(self, to+".part") == nil {
			os.Remove(to)
			os.Rename(to+".part", to)
			if b == nil {
				noteEdition(Edition{Num: version, Date: time.Now(), Notes: notes})
			}
		}
	}
	list := keptEditions()
	sort.SliceStable(list, func(i, j int) bool { return newer(list[i].Num, list[j].Num) })
	for i, e := range list {
		if i >= 6 && e.Num != version {
			os.RemoveAll(editionDir(e.Num))
		}
	}
	time.Sleep(15 * time.Second) // by now the version before this one has closed
	old, _ := filepath.Glob(strings.NewReplacer("[", "[[]").Replace(self) + "*.old")
	for _, p := range old {
		os.Remove(p)
	}
	half, _ := filepath.Glob(filepath.Join(dataDir(), "versions", "*", "*.part")) // downloads that were cut off
	a.mu.Lock()
	busy := a.vers.busy
	a.mu.Unlock()
	for _, p := range half {
		if !busy {
			os.Remove(p)
		}
	}
}

func keptEditions() (list []Edition) {
	dirs, _ := os.ReadDir(filepath.Join(dataDir(), "versions"))
	for _, d := range dirs {
		if !reNum.MatchString(d.Name()) || !isFile(filepath.Join(editionDir(d.Name()), programFile)) {
			continue
		}
		var e Edition
		b, _ := os.ReadFile(filepath.Join(editionDir(d.Name()), "info.json"))
		json.Unmarshal(b, &e)
		e.Num = d.Name()
		list = append(list, e)
	}
	return
}

/* ---------- the history window and the way from one version to another ---------- */

type versions struct {
	offered []Edition
	list    []Edition
	open    string
	say     string
	from    int
	busy    bool
	asked   time.Time
	want    string // to be changed to, once it is here
}

func fromStore() bool {
	var n uint32
	return call(kernel32, "GetCurrentPackageFullName", uintptr(unsafe.Pointer(&n)), 0) == 122
}

// ask GitHub what there is. Quietly: a new version only shows as a small sign.
func (a *app) lookForNew() {
	a.mu.Lock()
	if a.vers.busy || repo == "" || fromStore() {
		a.mu.Unlock()
		return
	}
	a.vers.busy, a.vers.say, a.vers.asked = true, "확인 중…", time.Now()
	a.mu.Unlock()
	go func() {
		var b strings.Builder
		say := "방금 확인함"
		err := fetch("https://api.github.com/repos/"+repo+"/releases?per_page=30", 4<<20, &b)
		var got []Edition
		if err == nil {
			got, err = readReleases([]byte(b.String()), repo)
		}
		if errors.Is(err, errNone) {
			say = "배포된 버전 없음"
		} else if err != nil {
			say = err.Error()
			logLine("버전 확인: " + say)
		}
		kept := keptEditions()
		a.mu.Lock()
		if err == nil {
			a.vers.offered = got
		}
		a.vers.list = joinEditions(kept, a.vers.offered)
		a.vers.busy, a.vers.say = false, say
		a.mu.Unlock()
		u("PostMessageW", a.main, msgScan, 0, 0)
	}()
}

func (a *app) openVersions(s *strip) {
	kept := keptEditions()
	a.mu.Lock()
	a.vers.list = joinEditions(kept, a.vers.offered)
	a.vers.open, a.vers.from = freshest(a.vers.list, version), 0
	stale := time.Since(a.vers.asked) > 2*time.Minute
	if fromStore() {
		a.vers.say = "Microsoft Store에서 업데이트"
	}
	a.mu.Unlock()
	if stale && !a.set.Quiet {
		a.lookForNew()
	}
	a.openPanel(s, "ver")
}

// use brings a version here if need be, checks it, and has the main thread change over.
func (a *app) use(num string) {
	if fromStore() {
		return
	}
	a.mu.Lock()
	var e *Edition
	for i := range a.vers.list {
		if a.vers.list[i].Num == num {
			c := a.vers.list[i]
			e = &c
		}
	}
	if e == nil || a.vers.busy || num == version {
		a.mu.Unlock()
		return
	}
	a.vers.busy, a.vers.say = true, "다운로드 중…"
	if e.Have {
		a.vers.say = "적용 중…"
	}
	a.mu.Unlock()
	a.redraw()
	go func() {
		err := error(nil)
		if !e.Have {
			err = bring(*e)
		}
		a.mu.Lock()
		a.vers.busy = false
		if err != nil {
			a.vers.say = err.Error()
			logLine("버전 받기 " + num + ": " + err.Error())
		} else {
			a.vers.want = num
		}
		a.mu.Unlock()
		u("PostMessageW", a.main, msgSwap, b2u(err == nil), 0)
	}()
}

func bring(e Edition) error {
	dir := editionDir(e.Num)
	os.MkdirAll(dir, 0o700)
	to := filepath.Join(dir, programFile)
	sum := sha256.New()
	var err error
	for try := 0; try < 3; try++ { // a line that breaks off gets another chance
		var f *os.File
		if f, err = os.Create(to + ".part"); err != nil {
			return errors.New("파일을 만들 수 없습니다")
		}
		sum.Reset()
		err = fetch(e.URL, 60<<20, io.MultiWriter(f, sum))
		if err == nil {
			err = f.Sync()
		}
		f.Close()
		if err == nil || errors.Is(err, errNone) {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err == nil && hex.EncodeToString(sum.Sum(nil)) != e.Digest {
		err = errors.New("파일 검증에 실패했습니다")
	}
	if err != nil {
		os.Remove(to + ".part")
		return err
	}
	os.Remove(to)
	if os.Rename(to+".part", to) != nil {
		return errors.New("파일을 저장할 수 없습니다")
	}
	noteEdition(e)
	return nil
}

// swap puts the wanted version in this program's place and starts it. This one stays in the background until the new one says it is
// well; if it does not, everything goes back to how it was.
func (a *app) swap() {
	a.mu.Lock()
	num := a.vers.want
	a.vers.want = ""
	a.mu.Unlock()
	self, err := os.Executable()
	if err != nil || num == "" || a.leaving {
		return
	}
	src, old := filepath.Join(editionDir(num), programFile), self+".old"
	if os.Remove(old); isFile(old) {
		old = fmt.Sprintf("%s.%d.old", self, time.Now().Unix())
	}
	fail := func(why string) {
		a.mu.Lock()
		a.vers.say = why
		a.mu.Unlock()
		a.redraw()
	}
	done, free := setupLock(3 * time.Second)
	if !free {
		fail("설치 진행 중 · 잠시 후 다시 시도")
		return
	}
	defer done()
	if err := os.Rename(self, old); err != nil {
		logLine("바꾸기: " + err.Error())
		fail("폴더 쓰기 권한이 없습니다")
		return
	}
	if err := copyFile(src, self); err != nil {
		logLine("바꾸기: " + err.Error())
		os.Remove(self)
		os.Rename(old, self)
		fail("새 버전을 적용할 수 없습니다")
		return
	}
	logLine("버전 " + version + " → " + num)
	name := fmt.Sprintf("TokenCat.alive.%d", os.Getpid())
	bell := call(kernel32, "CreateEventW", 0, 1, 0, wide(name))
	a.leaving = true
	a.closePanel()
	a.hideBubble()
	for _, s := range a.strips {
		u("ShowWindow", s.win, 0)
		s.shown = false
	}
	a.tray(2)
	call(kernel32, "CloseHandle", a.lock)
	c := exec.Command(self, "--alive", name)
	c.Dir = filepath.Dir(self)
	err = c.Start()
	go func() {
		ok := false
		if err == nil {
			gone := make(chan struct{})
			go func() { c.Wait(); close(gone) }()
			for i := 0; i < 120 && !ok; i++ {
				ok = call(kernel32, "WaitForSingleObject", bell, 250) == 0
				select {
				case <-gone:
					i = 1000
				default:
				}
			}
			if !ok {
				c.Process.Kill()
				<-gone
			}
		}
		if !ok {
			for i := 0; i < 20; i++ { // a virus scanner may hold the file for a moment
				if os.Remove(self); !isFile(self) {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			if err := os.Rename(old, self); err != nil {
				logLine("되돌리기: " + err.Error())
			}
		}
		call(kernel32, "CloseHandle", bell)
		logLine(fmt.Sprintf("버전 %s 켜짐=%v", num, ok))
		u("PostMessageW", a.main, msgSwapped, b2u(ok), 0)
	}()
}

// swapped is the end of a change: this version leaves, or takes its place again.
func (a *app) swapped(ok bool) {
	if ok {
		u("DestroyWindow", a.main)
		return
	}
	a.lock = call(kernel32, "CreateMutexW", 0, 0, wide("TokenCat.single"))
	a.leaving = false
	a.tray(0)
	a.mu.Lock()
	a.vers.say = "실행 실패 · 이전 버전으로 복원됨"
	a.mu.Unlock()
	a.redraw()
	a.say("이전 버전으로 복원되었습니다", "선택한 버전을 실행할 수 없습니다")
}

// alive tells the version before this one that all is well.
func (a *app) alive() {
	if a.aliveName == "" {
		return
	}
	if h := call(kernel32, "OpenEventW", 2, 0, wide(a.aliveName)); h != 0 {
		call(kernel32, "SetEvent", h)
		call(kernel32, "CloseHandle", h)
	}
	a.aliveName = ""
	a.say(appName()+" "+version, "버전 변경이 완료되었습니다")
}
