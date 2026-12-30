package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Meter is one limit of one subscription: how much of it is used, and when it starts again.
type Meter struct {
	Label string    `json:"label"`
	Hours float64   `json:"hours"`
	Used  float64   `json:"used"`
	Reset time.Time `json:"reset"`
}

// Service is one subscription as it was last read.
type Service struct {
	Key, Name string
	Color     [3]uint8
	Plan      string
	Account   string // whose it is; only for the eye, never kept
	Meters    []Meter
	At        time.Time
	State     string // "", "reading", "ok", "missing" (no program), "login" (signed out), "error", "hand" (its numbers are put in by hand, none yet)
	Why       string
	Full      string // the whole name, where Name is a short one for the ring
	Hand      bool   // its company gives no way to read the limit: copied from its page, or set by hand
	Page      string // where the company shows the usage
	Tool      string // the official program that is asked
	Site      string // where that program comes from
	Hint      string
}

// newServices lists what can be shown: first the two everybody starts with, then the others, the most used first.
func newServices() []*Service {
	return []*Service{
		{Key: "codex", Name: "Codex", Color: rgb{0x6B, 0x7F, 0xE8}, Page: "https://chatgpt.com/codex/settings/usage", Tool: "Codex", Site: "chatgpt.com"},
		{Key: "claude", Name: "Claude", Color: rgb{0xD9, 0x77, 0x57}, Page: "https://claude.ai/settings/usage", Tool: "Claude Code", Site: "claude.ai"},
		{Key: "gemini", Name: "Gemini", Color: rgb{0x38, 0xB2, 0xE8}, Page: "https://antigravity.google/docs/cli/commands/usage", Tool: "Antigravity CLI", Site: "antigravity.google"},
		{Key: "copilot", Name: "Copilot", Color: rgb{0x5F, 0xBF, 0x6A}, Page: "https://github.com/settings/copilot", Tool: "GitHub Copilot CLI", Site: either("winget (GitHub)", "gh.io (GitHub)")},
		{Key: "perplexity", Name: "Pplx", Full: "Perplexity", Color: rgb{0x1F, 0xB2, 0xA6}, Page: "https://www.perplexity.ai/settings/account", Hand: true},
		{Key: "grok", Name: "Grok", Color: rgb{0xA7, 0x8B, 0xFA}, Page: "https://grok.com/dashboard/usage", Tool: "Grok Build", Site: "x.ai", Hint: "새 Cursor(Grok Build) 요금제와 한도를 공유합니다"},
		{Key: "cursor", Name: "Cursor", Color: rgb{0x8F, 0x9B, 0xAD}, Page: "https://cursor.com/dashboard/spending", Hand: true, Hint: "기존 Cursor 요금제용 · 새 요금제는 Grok 한도 공유"},
		{Key: "actions", Name: "Actions", Full: "GitHub Actions", Color: rgb{0xE3, 0xB3, 0x41}, Page: "https://github.com/settings/billing", Tool: "GitHub CLI", Site: either("winget (GitHub)", "Homebrew"), Hint: "비공개 레포 사용량 기준 · 공개 레포는 무료"},
		{Key: "own", Name: "기타", Full: "직접 추가", Color: rgb{0xEC, 0x6A, 0xA0}, Hand: true},
	}
}

// startsHidden are the ones a person turns on themselves, so that the strip stays tidy.
var startsHidden = []string{"gemini", "copilot", "perplexity", "grok", "cursor", "actions", "own"}

// byHand says that a service that is read automatically can be used without its program too, from its copied page.
func byHand(key string) bool { return key == "claude" || key == "codex" }

func (s *Service) full() string {
	if s.Full != "" {
		return tr(s.Full)
	}
	return tr(s.Name)
}

func hoursLabel(h float64) string {
	switch {
	case h == 168:
		return "주간"
	case h >= 660 && h <= 760:
		return "월간"
	case h < 48:
		return fmt.Sprintf("%d시간", int(math.Round(h)))
	}
	return fmt.Sprintf("%d일", int(math.Round(h/24)))
}

// title is the name with the one people know it by.
func (s *Service) title() string {
	if s.Key == "codex" {
		return "Codex (GPT)"
	}
	return s.full()
}

// running reports whether the limit's present period is still the one that was read.
func (m Meter) running(now time.Time) bool { return m.Reset.IsZero() || m.Reset.After(now) }

// lead is the limit that matters most now: the one furthest used.
func (s *Service) lead(now time.Time) *Meter {
	var best *Meter
	for i := range s.Meters {
		if m := &s.Meters[i]; m.running(now) && (best == nil || m.Used > best.Used) {
			best = m
		}
	}
	return best
}

// runsOut gives the time the limit is used up at the present pace, when that comes before the reset.
func (m Meter) runsOut(now time.Time) (time.Time, bool) {
	if m.Reset.IsZero() || !m.Reset.After(now) || m.Used < 50 || m.Used >= 100 || m.Hours <= 0 {
		return time.Time{}, false
	}
	start := m.Reset.Add(-time.Duration(m.Hours * float64(time.Hour)))
	gone := now.Sub(start)
	if gone < time.Duration(m.Hours*float64(time.Hour)/20) {
		return time.Time{}, false
	}
	out := now.Add(time.Duration(float64(gone) * (100 - m.Used) / m.Used))
	return out, out.Before(m.Reset.Add(-time.Duration(m.Hours * float64(time.Hour) / 20)))
}

var weekdays = []string{"일요일", "월요일", "화요일", "수요일", "목요일", "금요일", "토요일"}

func clock(t time.Time) string {
	t = t.Local()
	if inEnglish.Load() {
		if t.Minute() == 0 {
			return t.Format("3 PM")
		}
		return t.Format("3:04 PM")
	}
	half, h := "오전", t.Hour()
	if h >= 12 {
		half = "오후"
	}
	if h = h % 12; h == 0 {
		h = 12
	}
	if t.Minute() == 0 {
		return fmt.Sprintf("%s %d시", half, h)
	}
	return fmt.Sprintf("%s %d:%02d", half, h, t.Minute())
}

func sameDay(a, b time.Time) bool { return a.YearDay() == b.YearDay() && a.Year() == b.Year() }

func dayClock(t, now time.Time) string {
	if t, now = t.Local(), now.Local(); sameDay(t, now) {
		return clock(t)
	}
	return tr(weekdays[int(t.Weekday())]) + " " + clock(t)
}

func shortDay(t, now time.Time) string {
	if t, now = t.Local(), now.Local(); sameDay(t, now) {
		return clock(t)
	}
	day := tr(weekdays[int(t.Weekday())])
	if !inEnglish.Load() {
		day = string([]rune(day)[:1])
	}
	return day + " " + clock(t)
}

func until(t, now time.Time) string {
	d := t.Sub(now)
	switch {
	case d < time.Minute:
		return tr("곧")
	case d < time.Hour:
		return fmt.Sprintf(tr("%d분 후"), int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf(tr("%d시간 후"), int(d.Hours()))
	}
	return fmt.Sprintf(tr("%d일 후"), int(d.Hours()/24))
}

func (m Meter) resetLine(now time.Time) string {
	if m.Reset.IsZero() {
		return tr("리셋 시간 정보 없음")
	}
	if !m.Reset.After(now) {
		return tr("리셋됨 · 새로고침 중")
	}
	return fmt.Sprintf(tr("%s 리셋 · %s"), until(m.Reset, now), dayClock(m.Reset, now))
}

// Alert is one warning; its ID stays the same for the same limit, period and level, so it is shown once.
type Alert struct {
	ID, Who, Text string
	Short         string // for the one line in the small window
	Key           string
	Bad           bool
}

func alertsOf(list []*Service, hidden map[string]bool, now time.Time) []Alert {
	var out []Alert
	for _, s := range list {
		if hidden[s.Key] || s.State != "ok" {
			continue
		}
		for _, m := range s.Meters {
			if !m.running(now) {
				continue
			}
			base := fmt.Sprintf("%s:%s:%d", s.Key, m.Label, m.Reset.Round(30*time.Minute).Unix())
			who, when := whose(s, m.Label), until(m.Reset, now)
			switch {
			case m.Used >= 100:
				out = append(out, Alert{base + ":out", who, fmt.Sprintf(tr("한도 소진 · %s"), m.resetLine(now)), fmt.Sprintf(tr("소진 · %s 리셋"), when), s.Key, true})
			case m.Used >= 95:
				out = append(out, Alert{base + ":95", who, fmt.Sprintf(tr("%.0f%% 사용 · %s"), m.Used, m.resetLine(now)), fmt.Sprintf(tr("%.0f%% · %s 리셋"), m.Used, when), s.Key, true})
			case m.Used >= 80:
				out = append(out, Alert{base + ":80", who, fmt.Sprintf(tr("%.0f%% 사용 · %s"), m.Used, m.resetLine(now)), fmt.Sprintf(tr("%.0f%% · %s 리셋"), m.Used, when), s.Key, false})
			default:
				if t, ok := m.runsOut(now); ok {
					out = append(out, Alert{base + ":pace", who, fmt.Sprintf(tr("현재 속도면 %s쯤 소진 예상"), dayClock(t, now)), fmt.Sprintf(tr("%s 소진 예상"), shortDay(t.Round(time.Hour), now)), s.Key, false})
				}
			}
		}
	}
	return out
}

/* ---------- reading what the official programs answer ---------- */

func toTime(v any) time.Time {
	switch x := v.(type) {
	case float64:
		if x <= 0 {
			return time.Time{}
		}
		if x < 1e12 {
			return time.Unix(int64(x), 0)
		}
		return time.UnixMilli(int64(x))
	case string:
		for _, f := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05"} {
			if t, err := time.Parse(f, x); err == nil {
				return t
			}
		}
		return resetFrom(x, time.Now())
	}
	return time.Time{}
}

var (
	reSpan  = regexp.MustCompile(`\bin\s+(?:(\d+)\s*d\w*\s*)?(?:(\d+)\s*h\w*\s*)?(?:(\d+)\s*m\w*)?`)
	reAmPm  = regexp.MustCompile(`(\d{1,2})(?::(\d{2}))?\s*(am|pm)`)
	re24    = regexp.MustCompile(`(\d{1,2}):(\d{2})`)
	reDay   = regexp.MustCompile(`\b(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+(\d{1,2})\b`)
	reUsage = regexp.MustCompile(`(?i)Current (session|week)(?: \(([^)]+)\))?\s*:?\s*(\d+(?:\.\d+)?)%\s*used`)
	reReset = regexp.MustCompile(`(?i)resets?\s*:?\s+([^\n(]+)`)
	reOnly  = regexp.MustCompile(`(?i)\s*only$`)
)

const months = "janfebmaraprmayjunjulaugsepoctnovdec"

// resetFrom reads a reset time written in words: "11:59pm", "Dec 29 at 5am", "in 2h 5m".
func resetFrom(words string, now time.Time) time.Time {
	s := strings.ToLower(words)
	num := func(x string) int { n, _ := strconv.Atoi(x); return n }
	if m := reSpan.FindStringSubmatch(s); m != nil && m[1]+m[2]+m[3] != "" {
		return now.Add(time.Duration(num(m[1])*24*60+num(m[2])*60+num(m[3])) * time.Minute)
	}
	var hour, minute int
	if m := reAmPm.FindStringSubmatch(s); m != nil {
		hour, minute = num(m[1])%12, num(m[2])
		if m[3] == "pm" {
			hour += 12
		}
	} else if m := re24.FindStringSubmatch(s); m != nil {
		hour, minute = num(m[1]), num(m[2])
	} else {
		return time.Time{}
	}
	l := now.Local()
	t := time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, time.Local)
	if m := reDay.FindStringSubmatch(s); m != nil {
		t = time.Date(l.Year(), time.Month(strings.Index(months, m[1])/3+1), num(m[2]), hour, minute, 0, 0, time.Local)
		if t.Before(now.AddDate(0, -6, 0)) {
			t = t.AddDate(1, 0, 0)
		}
	} else if strings.Contains(s, "tomorrow") || !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func anyMap(v any) map[string]any { m, _ := v.(map[string]any); return m }

func firstNum(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if n, ok := m[k].(float64); ok {
			return n, true
		}
	}
	return 0, false
}

func resetIn(m map[string]any, depth int) time.Time {
	for k, v := range m {
		if !strings.Contains(strings.ToLower(k), "reset") || v == nil {
			continue
		}
		if o := anyMap(v); o != nil {
			if depth < 3 {
				if t := resetIn(o, depth+1); !t.IsZero() {
					return t
				}
			}
			if t := toTime(o["at"]); !t.IsZero() {
				return t
			}
			continue
		}
		if t := toTime(v); !t.IsZero() {
			return t
		}
	}
	return time.Time{}
}

func scopeName(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case map[string]any:
		for _, k := range []string{"display_name", "name", "label"} {
			if s, ok := x[k].(string); ok && s != "" {
				return s
			}
		}
		for _, o := range x {
			if s := scopeName(o); s != "" {
				return s
			}
		}
	}
	return ""
}

// claudeDoc finds the JSON in what Claude Code printed.
func claudeDoc(out string) (doc any) {
	for _, part := range append([]string{out}, strings.Split(out, "\n")...) {
		if json.Unmarshal([]byte(strings.TrimSpace(part)), &doc) == nil && doc != nil {
			break
		}
	}
	return
}

// claudeWords is the text of the answer, without the JSON around it.
func claudeWords(out string) string {
	doc, words := claudeDoc(out), out
	if m := anyMap(doc); m != nil {
		if s, ok := m["result"].(string); ok {
			words = s
		}
	} else if l, ok := doc.([]any); ok {
		for _, o := range l {
			if s, ok := anyMap(o)["result"].(string); ok && s != "" {
				words = s
			}
		}
	}
	return words
}

// claudeMeters reads the answer of "claude -p /usage --output-format json".
func claudeMeters(out string, now time.Time) []Meter {
	doc := claudeDoc(out)
	found, order := map[string]*Meter{}, []string{}
	put := func(session bool, name string, used float64, reset time.Time) {
		m := Meter{Label: "5시간", Hours: 5, Used: math.Max(0, math.Min(100, used)), Reset: reset}
		if !session {
			m.Label, m.Hours = "주간", 168
			if name != "" {
				m.Label = name + " 주간"
			}
		}
		if had := found[strings.ToLower(m.Label)]; had != nil {
			if had.Reset.IsZero() {
				had.Reset = m.Reset
			}
			return
		}
		found[strings.ToLower(m.Label)] = &m
		order = append(order, strings.ToLower(m.Label))
	}
	var walk func(v any, depth int)
	walk = func(v any, depth int) {
		if depth > 8 {
			return
		}
		switch x := v.(type) {
		case []any:
			for _, o := range x {
				walk(o, depth+1)
			}
		case map[string]any:
			kind, _ := x["kind"].(string)
			if kind == "session" || kind == "weekly_all" || kind == "weekly_scoped" {
				if used, ok := firstNum(x, "percent", "utilization", "used_percentage", "used_percent", "used"); ok {
					name := ""
					if kind == "weekly_scoped" {
						if name = scopeName(x["scope"]); name == "" {
							name = "모델"
						}
					}
					put(kind == "session", name, used, resetIn(x, 0))
				}
			}
			for _, o := range x {
				walk(o, depth+1)
			}
		}
	}
	walk(doc, 0)
	words := claudeWords(out)
	at := reUsage.FindAllStringSubmatchIndex(words, -1)
	for i, m := range reUsage.FindAllStringSubmatch(words, -1) {
		// the reset stands between this limit and the next one
		end := len(words)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		tail := words[at[i][1]:end]
		if len(tail) > 160 {
			tail = tail[:160]
		}
		name := ""
		if m[2] != "" && !strings.Contains(strings.ToLower(m[2]), "all models") {
			name = reOnly.ReplaceAllString(m[2], "")
		}
		used, _ := strconv.ParseFloat(m[3], 64)
		reset := time.Time{}
		if r := reReset.FindStringSubmatch(tail); r != nil {
			reset = resetFrom(r[1], now)
		}
		put(strings.EqualFold(m[1], "session"), name, used, reset)
	}
	list := []Meter{}
	for _, k := range order {
		list = append(list, *found[k])
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Hours < list[j].Hours })
	return list
}

func codexMeters(res map[string]any, now time.Time) (list []Meter, plan string) {
	r := anyMap(res["rateLimits"])
	if r == nil {
		r = anyMap(res["rate_limits"])
	}
	if r == nil {
		return nil, ""
	}
	for _, k := range []string{"primary", "secondary"} {
		w := anyMap(r[k])
		used, ok := firstNum(w, "usedPercent", "used_percent")
		if !ok {
			continue
		}
		mins, ok := firstNum(w, "windowDurationMins", "window_minutes")
		if !ok {
			mins = 300
		}
		reset := toTime(w["resetsAt"])
		if reset.IsZero() {
			reset = toTime(w["resets_at"])
		}
		if sec, ok := firstNum(w, "resetsInSeconds", "resets_in_seconds"); ok && reset.IsZero() {
			reset = now.Add(time.Duration(sec) * time.Second)
		}
		list = append(list, Meter{Label: hoursLabel(mins / 60), Hours: mins / 60, Used: used, Reset: reset})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Hours < list[j].Hours })
	plan, _ = r["planType"].(string)
	return list, plan
}

func grokMeters(res map[string]any) (list []Meter, plan string) {
	c := anyMap(res["config"])
	if c == nil {
		c = res
	}
	used, ok := firstNum(c, "creditUsagePercent")
	if !ok {
		a, okA := firstNum(anyMap(c["onDemandUsed"]), "val")
		b, okB := firstNum(anyMap(c["onDemandCap"]), "val")
		if !okA || !okB || b <= 0 {
			return nil, ""
		}
		used = a / b * 100
	}
	pick := func(k, alt string) time.Time {
		if t := toTime(anyMap(c["currentPeriod"])[k]); !t.IsZero() {
			return t
		}
		return toTime(c[alt])
	}
	from, to := pick("start", "billingPeriodStart"), pick("end", "billingPeriodEnd")
	hours := 168.0
	if !from.IsZero() && to.After(from) {
		if h := to.Sub(from).Hours(); math.Abs(h-168) > 24 {
			hours = h
		}
	}
	plan, _ = res["subscription_tier"].(string)
	return []Meter{{Label: hoursLabel(hours), Hours: hours, Used: used, Reset: to}}, plan
}
