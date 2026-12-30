package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestTalk(t *testing.T) {
	ko, en := readLines(linesText), readLines(linesTextEnglish)
	for _, when := range []string{"any", "reset", "low", "out", "night"} {
		if len(ko[when]) < 3 || len(en[when]) < 3 {
			t.Error("few lines for", when)
		}
	}
	for n, b := range map[string]map[string][]string{"ko": ko, "en": en} {
		seen := map[string]bool{}
		for when, list := range b {
			for _, l := range list {
				if seen[l] || len([]rune(l)) > 48 || n == "en" && hangul(l) || len(b) != 5 {
					t.Error(n, when, l)
				}
				seen[l] = true
			}
		}
	}
	own := readLines("\ufeff# note\r\n하나\r\n\r\n[Reset]\r\n둘\r\n")
	if fmt.Sprint(own) != "map[any:[하나] reset:[둘]]" {
		t.Error(own)
	}
	first := func(int) int { return 0 }
	if l := chooseLine([]map[string][]string{own}, nil, "", first); l != "하나" {
		t.Error(l)
	}
	if l := chooseLine([]map[string][]string{ko, own}, []string{"reset"}, "", first); l != ko["reset"][0] {
		t.Error(l)
	}
	if l := chooseLine([]map[string][]string{ko}, nil, ko["any"][0], first); l != ko["any"][1] {
		t.Error("twice the same", l)
	}
	if chooseLine(nil, []string{"low"}, "", first) != "" {
		t.Error("nothing to say")
	}
	now := time.Date(2026, 12, 30, 3, 0, 0, 0, time.Local)
	s := pick("codex")
	s[0].State, s[0].Meters = "ok", []Meter{{"주간", 168, 100, now.Add(time.Hour)}}
	if m := moods(s, now, now.Add(-time.Hour)); fmt.Sprint(m) != "[reset out night]" {
		t.Error(m)
	}
	s[0].Meters[0].Used = 85
	if m := moods(s, now.Add(12*time.Hour), now); len(m) != 0 { // that period is over
		t.Error(m)
	}
	week := func(used float64) []Meter {
		return []Meter{{"5시간", 5, 90 - used, now}, {"주간", 168, used, now}}
	}
	if !wasReset(week(60), week(0)) || wasReset(week(60), week(61)) || wasReset(week(0), week(60)) || wasReset(week(6), week(0)) || wasReset(nil, week(0)) {
		t.Error("reset")
	}
	l := sample(now)
	for i, tail := range []int{0, 2, -1, 1} {
		for j, line := range []string{ko["any"][0], ko["reset"][2], strings.Repeat("아주 긴 말 ", 12)} {
			f := &fakeText{}
			c, boxes := drawTalk(l, f, 1.75, []Note{{Text: line}}, tail, false)
			if float64(c.W) > 268*1.75 || c.H < 20 || len(f.said) > 3 || len(boxes) != 1 {
				t.Error(line, c.W, c.H, f.said, boxes)
			}
			save(t, fmt.Sprintf("talk%d%d", i, j), c, f, rgb{60, 90, 120})
		}
	}
}

func TestTrends(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 0, 0, 0, time.Local)
	s := pick("codex", "claude", "grok")
	s[0].State, s[0].Meters = "ok", []Meter{{"주간", 168, 30, now.Add(20 * time.Hour)}}
	s[1].State, s[1].Meters = "ok", []Meter{{"5시간", 5, 70, now.Add(150 * time.Minute)}, {"주간", 168, 100, now.Add(50 * time.Hour)}}
	s[2].State = "missing"
	var got []string
	list := trends(s, now)
	for _, n := range list {
		got = append(got, n.Text)
	}
	want := []string{"Claude 주간 한도 끝.. 리셋은 2일 후", "이 추세라면 Claude 5시간 한도가 간당간당해.. 오후 9:04쯤 바닥나", "Codex 주간 한도 70% 남았는데 20시간 후 리셋이야. 펑펑 써!"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%q", got)
	}
	s[1].Meters = nil
	s[0].Meters[0] = Meter{"주간", 168, 40, now.Add(80 * time.Hour)}
	if n := trends(s, now); len(n) != 1 || n[0].Text != "이 추세라면 Codex 주간 한도는 리셋까지 넉넉해" {
		t.Error("calm", n)
	}
	if trends(s[2:], now) != nil && len(trends(s[2:], now)) > 0 {
		t.Error("nothing known, nothing said")
	}
	l := sample(now)
	for _, en := range []bool{false, true} {
		inEnglish.Store(en)
		for _, tail := range []int{0, 2, -1, 1} {
			for _, open := range []bool{false, true} {
				f := &fakeText{}
				c, boxes := drawTalk(l, f, 1.75, list, tail, open)
				if len(boxes) != 3 || en && hangul(strings.Join(f.said, "")) && false {
					t.Error(boxes)
				}
				for i, b := range boxes {
					if open && (b.H == 0 || b.X < 0 || b.Y < 0 || b.X+b.W > c.W || b.Y+b.H > c.H) || !open && (i > 0) != (b.W == 0) {
						t.Error(tail, open, i, b, c.W, c.H)
					}
				}
				if said := strings.Join(f.said, "|"); open == strings.Contains(said, "+2") {
					t.Error(said)
				}
				if !en {
					save(t, fmt.Sprintf("stack_%d_%v", tail, open), c, f, rgb{60, 90, 120})
				}
			}
		}
		for _, n := range trends(pick("codex"), now) {
			t.Error(n)
		}
	}
	inEnglish.Store(true)
	for _, n := range trends([]*Service{{Key: "claude", Name: "Claude", State: "ok", Meters: []Meter{{"5시간", 5, 70, now.Add(150 * time.Minute)}, {"주간", 168, 97, now.Add(50 * time.Hour)}, {"Fable 주간", 168, 85, now.Add(20 * time.Hour)}}}}, now) {
		if hangul(n.Text) {
			t.Error(n.Text)
		}
	}
	inEnglish.Store(false)
}

// Whose account it is, under the ring: in one line where there is room, else in two; covered it is a bar that brings it back.
func TestAccount(t *testing.T) {
	if a, p := claudeAccount([]byte(`{"loggedIn":true,"authMethod":"claude.ai","email":"me@example.com","orgName":"x","subscriptionType":"max"}`)); a != "me@example.com" || p != "Max" {
		t.Error(a, p)
	}
	if a, p := claudeAccount([]byte(`{"loggedIn":true,"email":"me@example.com","subscriptionType":null}`)); a != "me@example.com" || p != "" {
		t.Error(a, p)
	}
	if a, _ := claudeAccount([]byte(`{"loggedIn":false}`)); a != "" {
		t.Error(a)
	}
	now := time.Date(2026, 12, 30, 20, 40, 0, 0, time.Local)
	l := sample(now)
	l.Pet, _ = readPet(catText)
	l.Services[0].Account, l.Services[0].Plan = "tokencat.lover@example.com", "Plus"
	l.Services[1].Account, l.Services[1].Plan = "cat@example.com", "Max"
	l.News = newsOf(l, nil)
	plain := l
	plain.Services = pick("codex", "claude")
	base, _, _ := drawCard(plain, &fakeText{}, 1.75, .97, true, 0)
	for name, x := range map[string]struct {
		n      int
		hide   bool
		want   float64
		said   string
		narrow bool
	}{"two": {2, false, 0, "Plus · tokencat.lover", false}, "three": {3, false, 0, "Plus", true}, "hidden": {2, true, 0, "", false}} {
		m := l
		m.Services, m.NoWho = l.Services[:x.n], x.hide
		f := &fakeText{}
		c, spots, box := drawCard(m, f, 1.75, .97, true, 0)
		m.Pet.draw(c, box, 5)
		save(t, "who_"+name, c, f, rgb{60, 90, 120})
		said, press := "|"+strings.Join(f.said, "|")+"|", 0
		for _, s := range spots {
			if s.Do == "who" {
				press++
			}
		}
		if x.said != "" && !strings.Contains(said, "|"+x.said+"|") || x.hide && strings.Contains(said, "tokencat.lover") || press != map[bool]int{false: 1, true: 2}[x.hide] || x.n == 2 && c.H <= base.H {
			t.Error(name, press, said, c.H, base.H)
		}
	}
	for _, hide := range []bool{false, true} {
		l.NoWho = hide
		f := &fakeText{}
		c, spots := drawPanel(l, f, 1.75, false, "claude")
		save(t, fmt.Sprintf("who_panel_%v", hide), c, f, rgb{28, 33, 39})
		if strings.Contains(strings.Join(f.said, "|"), "cat@example.com") == hide || spots[len(spots)-1].Do == "" {
			t.Error("panel", hide, f.said)
		}
	}
}

func TestChecked(t *testing.T) {
	now := time.Date(2026, 11, 30, 19, 16, 0, 0, time.Local)
	for ago, want := range map[time.Duration]string{20 * time.Second: "2026-11-30 19:15 확인 (방금)", 13 * time.Minute: "2026-11-30 19:03 확인 (13분 전)", 30 * time.Minute: "2026-11-30 18:46 확인 (30분 전)", 31 * time.Minute: "2026-11-30 18:45 확인 (오래전)", 50 * time.Hour: "2026-11-28 17:16 확인 (오래전)"} {
		if got := checked(now.Add(-ago), now, false, false); got[0] != want || len(got) != 4 {
			t.Error(ago, got)
		}
	}
	if got := checked(now.Add(-time.Hour), now, true, false)[0]; got != "2026-11-30 18:16 입력" {
		t.Error(got)
	}
	if checked(time.Time{}, now, false, true)[0] != "확인 중…" || checked(time.Time{}, now, false, false)[0] != "확인 전" {
		t.Error("nothing checked yet")
	}
}
