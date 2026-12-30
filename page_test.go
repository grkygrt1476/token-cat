package main

import (
	"encoding/json"
	"fmt"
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
