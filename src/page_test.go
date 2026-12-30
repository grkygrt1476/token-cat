package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func say(ms []Meter) (s string) {
	for _, m := range ms {
		r := "-"
		if !m.Reset.IsZero() {
			r = m.Reset.Local().Format("01-02 15:04")
		}
		s += fmt.Sprintf("[%s %.0f %gh %s]", m.Label, m.Used, m.Hours, r)
	}
	return
}

func TestPages(t *testing.T) {
	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.Local) // a Wednesday
	for _, x := range []struct {
		name, text string
		usual      float64
		want       string
	}{
		{"cursor", "Overview\nSettings\nPlan & Usage\nPro\n$20/mo.\nIncluded in Pro\nResets Jan 12, 2027\nAuto + Composer\n61% used\nAPI\n34% used\nOn-Demand Usage\n$0 of $5\nEdit Limit", 730, "[Auto + Composer 월간 61 730h 01-12 00:00][API 월간 34 730h 01-12 00:00]"},
		{"cursor, one line", "Total 12% used\nResets in 9 days", 730, "[월간 12 730h 01-08 14:00]"},
		{"perplexity, counts", "Account\nUsage\nPro searches\n150 of 200 remaining\nResets in 3 days\nDeep Research\n5 / 20 used\nResets January 1", 168, "[Pro searches 주간 25 168h 01-02 14:00][Deep Research 주간 25 168h 01-01 00:00]"},
		{"perplexity, meter", "Usage and credits\nIncluded in Pro\nWeekly usage\n42% used\nResets Monday at 9:00 AM\nCredits\n0", 168, "[주간 42 168h 01-04 09:00]"},
		{"korean", "사용량\n주간 한도\n37% 사용함\n3일 후 재설정\n월간 심층 리서치\n남은 횟수 80% 남음\n1월 5일 오후 3시 초기화", 168, "[주간 37 168h 01-02 14:00][심층 리서치 월간 20 730h 01-05 15:00]"},
		{"agy text", "Gemini models   Five-hour limit   82% left   resets in 2h 14m\nGemini models   Weekly limit      40% left   resets in 3d 4h\nClaude and GPT models   Weekly limit   100% left", 168, "[5시간 18 5h 12-30 16:14][주간 60 168h 01-02 18:00][Claude and GPT 주간 0 168h 12-30 16:14]"},
		{"an advert is not a limit", "Save 20% off yearly\nGet 50% more usage\nHello", 168, ""},
		{"nothing", "안녕", 168, ""},
	} {
		if got := say(pageMeters(x.text, x.usual, now)); got != x.want {
			t.Errorf("%s:\n got %s\nwant %s", x.name, got, x.want)
		}
	}
	for _, x := range []struct{ name, text, want string }{
		{"groups", `{"groups":[{"displayName":"Gemini models","limits":[{"window":"FIVE_HOUR","remainingPercent":82,"resetTime":"2026-12-30T17:00:00Z"},{"window":"WEEKLY","remainingPercent":40.5,"resetTime":"2027-01-03T08:00:00Z"}]},{"displayName":"Claude and GPT models","limits":[{"window":"WEEKLY","remainingPercent":100,"resetTime":"2027-01-03T08:00:00Z"}]}]}`,
			"[5시간 18 5h 12-30 17:00][주간 60 168h 01-03 08:00][Claude and GPT 주간 0 168h 01-03 08:00]"},
		{"fractions", `{"quota":{"weekly":{"remainingFraction":0.25,"resetTime":"2027-01-03T08:00:00Z"}}}`, "[주간 75 168h 01-03 08:00]"},
		{"counts", `[{"name":"Gemini Pro","period":"daily","used":30,"limit":120}]`, "[Gemini Pro 하루 25 24h -]"},
		{"words inside", `{"response":"Gemini models\tWeekly limit\t82% left\tresets in 3d 4h\nmore","stats":{}}`, "[주간 18 168h 01-02 18:00]"},
		{"plain", "Gemini models  Weekly limit  82% remaining  Resets: 3d 4h", "[주간 18 168h 01-02 18:00]"},
	} {
		if got := say(looseMeters(x.text, 168, now)); got != x.want {
			t.Errorf("%s:\n got %s\nwant %s", x.name, got, x.want)
		}
	}
	var r map[string]any
	json.Unmarshal([]byte(`{"quotaSnapshots":{"chat":{"isUnlimitedEntitlement":true,"entitlementRequests":-1,"remainingPercentage":100},"completions":{"entitlementRequests":2000,"usedRequests":500,"remainingPercentage":75},"premium_interactions":{"entitlementRequests":300,"usedRequests":42,"remainingPercentage":86.0,"resetDate":"2027-01-01T00:00:00Z"}}}`), &r)
	if got := say(copilotMeters(r, now)); got != "[월간 14 730h 01-01 00:00][자동완성 월간 25 730h 01-01 00:00]" {
		t.Error("copilot", got)
	}
	if copilotMeters(map[string]any{}, now) != nil {
		t.Error("an empty answer")
	}
}

// What is copied from Claude's and Codex's own pages.
func TestCopied(t *testing.T) {
	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.Local) // a Wednesday
	for _, x := range []struct{ name, key, text, want string }{
		{"claude, korean", "claude", "설정\n사용량\n플랜 사용 한도\n현재 세션\n4시간 46분 후 재설정\n4% 사용됨\n주간 한도\n사용 한도에 대해 자세히 알아보기\n모든 모델\n월요일 오후 8:00에 재설정\n40% 사용됨\nClaude Design\n월요일 오후 8:00에 재설정\n7% 사용됨\n마지막 업데이트: 방금\n추가 사용량\nUS$16.91 사용, US$20 월간 지출 한도\n85% 사용됨",
			"[5시간 4 5h 12-30 18:46][주간 40 168h 01-04 20:00][Claude Design 주간 7 168h 01-04 20:00]"},
		{"claude, english", "claude", "Plan usage limits\nCurrent session\nResets in 3 hr 12 min\n8% used\nWeekly limits\nLearn more about usage limits\nAll models\nResets Thu 8:00 PM\n21% used\nSonnet only\nYou haven't used Sonnet yet\n0% used\nExtra usage\n$5.00 spent\n50% used",
			"[5시간 8 5h 12-30 17:12][주간 21 168h 12-31 20:00][Sonnet 주간 0 168h -]"},
		{"claude, session not started", "claude", "현재 세션\n메시지를 보내면 시작됩니다\n0% 사용됨\n주간 한도\n모든 모델\n(목) 오후 8:00에 재설정\n21% 사용됨", "[5시간 0 5h -][주간 21 168h 12-31 20:00]"},
		{"claude, reset below", "claude", "Current session\n8% used\nResets in 3 hr 12 min\nAll models\n21% used\nResets Thu 8:00 PM", "[5시간 8 5h 12-30 17:12][주간 21 168h 12-31 20:00]"},
		{"codex", "codex", "Usage\n5 hour usage limit\n72%\nremaining\nResets 3:15 PM\nWeekly usage limit\n41% remaining\nResets Jan 3, 2027 9:00 AM\nCredits remaining\n0", "[5시간 28 5h 12-30 15:15][주간 59 168h 01-03 09:00]"},
		{"codex, korean", "codex", "5시간 사용 한도\n72%\n남음\n오후 3:15에 재설정\n주간 사용 한도\n41%\n남음\n2027. 1. 3. 오전 9:00에 재설정", "[5시간 28 5h 12-30 15:15][주간 59 168h 01-03 09:00]"},
		{"another page", "claude", "안녕하세요\n무엇을 도와드릴까요?", ""},
	} {
		if got := say(copiedMeters(x.key, x.text, now)); got != x.want {
			t.Errorf("%s:\n got %s\nwant %s", x.name, got, x.want)
		}
	}
	// a session that is over is not followed by one that nobody started
	k := &Kept{Hand: true, Meters: []Meter{{"5시간", 5, 80, now.Add(-time.Hour)}, {"주간", 168, 30, now.Add(-time.Hour)}}}
	if !k.roll(now) || k.Meters[0].Used != 0 || !k.Meters[0].Reset.IsZero() || !k.Meters[1].Reset.Equal(now.Add(167*time.Hour)) {
		t.Errorf("%+v", k.Meters)
	}
}

// The program inside a desktop app: the newest, whether or not its version has one more folder.
func TestInApp(t *testing.T) {
	d := t.TempDir()
	if inApp(d, "claude.exe") != "" {
		t.Error("found in an empty folder")
	}
	for i, p := range []string{filepath.Join(d, "2.1.284", "claude.exe"), filepath.Join(d, "2.1.286", "635c1867224a", "claude.exe")} {
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, nil, 0o700)
		os.Chtimes(p, time.Time{}, time.Now().Add(time.Duration(i-5)*time.Hour))
		if got := inApp(d, "claude.exe"); got != p {
			t.Errorf("%s, not %s", got, p)
		}
	}
}

// Claude without its program: chosen, kept through a restart, and given back.
func TestNoInstall(t *testing.T) {
	for _, v := range []string{"APPDATA", "HOME", "XDG_CONFIG_HOME"} { // each system's own: never the settings of whoever runs this
		t.Setenv(v, t.TempDir())
	}
	was := a
	defer func() { a = was }()
	start := func() {
		a = &app{busy: map[string]bool{}, asked: map[string]time.Time{}, hist: map[string][]Point{}, svc: newServices()}
		a.set, _ = loadSettings()
		a.wear()
	}
	start()
	s := a.find("claude")
	if s.Hand {
		t.Fatal("automatic to begin with")
	}
	keep := func(change func(*Kept)) { // as the app does, but there is no window here to draw anew
		k := a.set.Kept["claude"]
		if k == nil {
			k = &Kept{}
			a.set.Kept["claude"] = k
		}
		change(k)
		a.wear()
		a.save()
	}
	keep(func(k *Kept) { k.Hand = true })
	if !s.Hand || s.State != "hand" || a.find("codex").Hand {
		t.Errorf("%+v", s)
	}
	keep(func(k *Kept) {
		k.blank("claude")
		k.Meters[1].Used, k.At = 40, time.Now()
	})
	a.refresh("claude")
	if a.busy["claude"] || s.State != "ok" || len(s.Meters) != 2 || s.Meters[1].Used != 40 {
		t.Errorf("%+v", s)
	}
	start()
	if s = a.find("claude"); !s.Hand || len(s.Meters) != 2 || s.Meters[1].Used != 40 {
		t.Errorf("after a restart %+v", s)
	}
	a.automatic("claude")
	start()
	if s = a.find("claude"); s.Hand || s.State != "" || len(s.Meters) != 0 {
		t.Errorf("given back %+v", s)
	}
}

func TestKept(t *testing.T) {
	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.Local)
	k := &Kept{Meters: []Meter{{"월간", 730, 80, now.AddDate(0, 0, -1)}, {"주간", 168, 30, now.Add(-20 * 24 * time.Hour)}, {"x", 5, 9, time.Time{}}, {"y", 168, 7, now.Add(time.Hour)}}}
	if !k.roll(now) || k.Meters[0].Used != 0 || !k.Meters[0].Reset.Equal(now.AddDate(0, 0, -1).AddDate(0, 1, 0)) || !k.Meters[1].Reset.After(now) || k.Meters[1].Reset.After(now.Add(169*time.Hour)) || k.Meters[2].Used != 9 || k.Meters[3].Used != 7 {
		t.Errorf("%+v", k.Meters)
	}
	if k.roll(now) {
		t.Error("twice")
	}
	s := newServices()
	keys := map[string]bool{}
	for _, x := range s {
		if keys[x.Key] || x.Name == "" || len([]rune(x.Name)) > 7 || !x.Hand && (x.Tool == "" || x.Site == "") {
			t.Errorf("%+v", x)
		}
		keys[x.Key] = true
	}
	for _, h := range startsHidden {
		if !keys[h] {
			t.Error(h)
		}
	}
	if len(s)-len(startsHidden) != 2 {
		t.Error("GPT and Claude to begin with")
	}
	own := s[len(s)-1]
	(&Kept{Name: "미드저니 구독"}).wear(own)
	if own.Name != "미드저니 구독" || own.State != "hand" {
		t.Errorf("%+v", own)
	}
}
