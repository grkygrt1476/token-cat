package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// repo is where new versions come from: the public releases of this GitHub repository. GitHub's own build puts the name of the
// repository it runs in here, so a fork follows itself. The program only asks for the list and for files; it tells GitHub nothing.
var repo = "grkygrt1476/token-cat"

// notes is what this version brought, for the history.
const notes = "· 창을 맨 앞에 고정하는 버튼\n· 창이 다른 창 뒤로 밀려나면 자동으로 다시 앞으로\n· GitHub Actions 사용량 표시 (비공개 레포)\n· 한도·요금제 소식을 고양이가 말풍선으로 알림\n· 받은 파일을 더블클릭하면 바로 설치\n· 처음 설치하면 Windows 시작 시 자동 실행\n· 트레이 아이콘을 클릭하면 숨긴 위젯 다시 표시\n· 계정 연결에 실패하면 이유와 다음 할 일 안내" +
	"\nEnglish\n· A button that keeps the window always on top\n· The window comes back when it falls behind others\n· GitHub Actions usage for private repositories\n· The cat tells you news about limits and plans\n· Double-click the downloaded file to install\n· Launches at Windows startup once installed\n· Click the tray icon to bring back a hidden widget\n· Says what went wrong when connecting fails"

var errNone = errors.New("404")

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
		say := checkedAt(time.Now())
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
		a.wake(msgScan, 0)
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
		good := 0
		if err == nil {
			good = 1
		}
		a.wake(msgSwap, good)
	}()
}
