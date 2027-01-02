//go:build tryout

package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

// For the checks on GitHub only: goes through the program the way a person would, and takes a picture of the screen at each step.

func init() {
	readyToo = func() {
		dir := os.Getenv("TOKENCAT_PICTURES")
		on := func(f func()) { // on the first thread, where windows live
			done := make(chan struct{})
			tryNext <- func() { f(); close(done) }
			a.wake(msgScan, 0)
			<-done
		}
		picture := func(name string) {
			time.Sleep(900 * time.Millisecond)
			if out, err := exec.Command("/usr/sbin/screencapture", "-x", dir+"/"+name+".png").CombinedOutput(); err != nil {
				fmt.Println("no picture:", err, string(out))
			}
		}
		fail := func(ok bool, what string) {
			if !ok {
				fmt.Println("BAD:", what)
			}
		}
		go func() {
			time.Sleep(4 * time.Second)
			on(func() {
				a.closePanel()
				now := time.Now()
				a.mu.Lock()
				for i, used := range []float64{41, 62} {
					s := a.svc[i]
					s.Account, s.Plan = "cat@example.com", []string{"Plus", "Max"}[i]
					s.State, s.At, s.Meters = "ok", now, []Meter{{"5시간", 5, used, now.Add(2 * time.Hour)}, {"주간", 168, used / 2, now.Add(70 * time.Hour)}}
				}
				a.mu.Unlock()
				a.redraw()
				r := windowRect(barItem)
				fmt.Println("bar", r, "screen", screenOf(barItem), "work", workArea(barItem), "gpu", graphics(), "ram", a.ram.Val, "cpu", a.cpu.Val)
				fail(r.w() > 60 && r.h() == 44, fmt.Sprint("the item in the menu bar: ", r))
				fail(a.ram.Val > 1 && a.ram.Val < 100, "the memory")
			})
			picture("m1-bar")
			on(func() { a.barPressed(false, 5) })
			picture("m2-dashboard")
			on(func() {
				fail(a.panelOn, "a press on the bar does not open the dashboard")
				a.closePanel()
				a.talk(a.strips[0])
			})
			picture("m3-talk")
			on(func() {
				fail(len(a.notes) > 0, "nothing about the limits")
				a.hideBubble()
				a.tell(a.strips[0], []Note{{Text: "이 추세라면 Claude 5시간 한도가 간당간당해.. 오후 10시쯤 바닥나", Key: "claude", Color: a.svc[1].Color}, {Text: "Codex 주간 한도 82% 썼어. 아껴 쓰자", Key: "codex", Color: a.svc[0].Color}, {Text: "산타도 1년에 한 번 오는데.. 리셋은 매일 오네"}})
			})
			picture("m3b-stack")
			on(func() { a.mouse(a.bubble, 2, 60, 30); fail(a.spread, "the stack does not open") })
			picture("m3c-open")
			on(func() {
				a.hideBubble()
				a.mu.Lock()
				a.vers.list = nil
				a.news.list = []NewsItem{{ID: "try", Service: "claude", Kind: "confirmed", Ko: "Claude 유료 요금제는 사용량이 절반만 차감돼. 1월 4일 오전 9시까지", En: "Paid Claude plans: usage counts half until Jan 3, 4 PM PT", Source: "Anthropic", URL: "https://support.claude.com/", Date: time.Now().Add(-time.Hour)}}
				a.mu.Unlock()
				a.sayNews(a.strips[0])
				fail(a.talker != nil && len(a.notes) == 1 && a.notes[0].Link != "", "the cat does not tell the news")
			})
			picture("m3d-news")
			on(func() {
				fail(a.talker != nil, "the pet says nothing")
				a.hideBubble()
				a.strips[1].set.Off = false // without a new reading, which would find no account here
				a.redraw()
			})
			picture("m4-window")
			w := a.strips[1]
			on(func() {
				fail(w.shown && w.at.w() > 400, "the window did not open")
				for _, s := range w.spots { // a real way for the pointer: move, press, let go
					if s.Do == "pc?" {
						a.mouse(w.win, 1, s.X+5, s.Y+5)
						a.mouse(w.win, 0, s.X+5, s.Y+5)
						a.mouse(w.win, 2, s.X+5, s.Y+5)
						break
					}
				}
				fail(w.set.Hidden["pc"], "the button in the window does not hide the readings")
			})
			picture("m5-nopc")
			on(func() {
				a.choose(w, "pc")
				a.choose(w, "grok")
				fail(!w.set.Hidden["grok"] && a.panelOn, "Grok was not added")
			})
			picture("m6-added")
			closed := make(chan struct{})
			tryNext <- func() { a.closePanel(); a.menu(a.strips[0]); close(closed) }
			a.wake(msgScan, 0)
			picture("m7-menu")
			// not from here: the menu was opened on the first thread's own queue, so nothing else on it runs until it is closed
			exec.Command("/usr/bin/osascript", "-e", `tell application "System Events" to key code 53`).Run()
			<-closed
			on(func() {
				a.mu.Lock()
				a.vers.list = []Edition{{Num: "99.0", Date: time.Now(), Notes: "· x"}, {Num: version, Notes: notes}}
				a.mu.Unlock()
				a.redraw()
				a.press(a.strips[0], "ver")
			})
			picture("m8-version")
			on(func() { a.closePanel(); a.press(w, "hide"); fail(!w.shown, "the window did not close") })
			picture("m9-closed")
			fmt.Println("tried out")
			on(func() { a.quit() })
		}()
	}
}
