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
const notes = "· Mac 버전 (베타)\n· + 버튼으로 서비스 추가, CPU·RAM 숨기기\n· Claude·ChatGPT 데스크톱 앱이 있으면 CLI 설치 불필요\n· 설치 없이 Claude·Codex 사용량 붙여넣기\n· 링 아래에 계정과 요금제 표시 (숨기기 가능)\n· 캐릭터가 말풍선으로 한도 추세와 업데이트를 알림\n· 시간대별 사용량을 칸에서 바로 확인\n· Claude 로그인이 필요할 때 로그인 버튼 표시\n· 메뉴 구성과 문구 개선" +
	"\nEnglish\n· Mac version (beta)\n· Add services with +, hide CPU·RAM in one click\n· No CLI needed with the Claude or ChatGPT desktop app\n· Paste Claude and Codex usage, nothing to install\n· Account and plan under each ring, or hidden\n· Your character tells how your limits are going\n· Hover over an hour to read its usage\n· Offers to sign in when Claude needs it\n· Clearer menus and wording"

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
