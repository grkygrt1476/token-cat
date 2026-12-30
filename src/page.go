package main

import (
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Limits written in words: what a person copies from a usage page, or what a program prints. No two pages look alike, so this goes by
// what they have in common: a share (12%, 30 of 50), a word that says used or left, a name nearby, and a time it starts again.

var (
	rePct     = regexp.MustCompile(`(\d{1,3}(?:\.\d+)?)\s*%`)
	reOf      = regexp.MustCompile(`(\d[\d,]*(?:\.\d+)?)\s*(?:/|of|out of)\s*(\d[\d,]*(?:\.\d+)?)`)
	reUsed    = regexp.MustCompile(`(?i)\bused\b|\busage\b|\bconsumed\b|\bspent\b|사용|소진|썼`)
	reLeft    = regexp.MustCompile(`(?i)\bleft\b|\bremain\w*|\bavailable\b|남음|남은|남았|잔여`)
	reAgain   = regexp.MustCompile(`(?i)\breset\w*|\brenew\w*|\brefresh\w*|리셋|초기화|재설정|갱신`)
	reNoise   = regexp.MustCompile(`(?i)\boff\b|discount|\bsave\b|할인|cashback|faster|more usage|\$\s*\d`)
	reKoIn    = regexp.MustCompile(`(?:(\d+)\s*주)?\s*(?:(\d+)\s*일)?\s*(?:(\d+)\s*시간)?\s*(?:(\d+)\s*분)?\s*(?:후|뒤|남)`)
	reKoDay   = regexp.MustCompile(`(\d{1,2})\s*월\s*(\d{1,2})\s*일`)
	reKoClock = regexp.MustCompile(`(오전|오후)\s*(\d{1,2})(?::(\d{2})|\s*시(?:\s*(\d{1,2})\s*분)?)`)
	reIso     = regexp.MustCompile(`(\d{4})[-./]\s?(\d{1,2})[-./]\s?(\d{1,2})`)
	reDayMon  = regexp.MustCompile(`\b(\d{1,2})\s+(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`)
	reShortIn = regexp.MustCompile(`(?i)(?:\bin\s+|:\s*|\()?(?:(\d+)\s*d(?:ays?)?)?\s*(?:(\d+)\s*h(?:ours?|rs?)?)?\s*(?:(\d+)\s*m(?:in(?:ute)?s?)?)?\b`)
	reKoWeek  = regexp.MustCompile(`([일월화수목금토])요일|\(([일월화수목금토])\)`)
	reWeekday = regexp.MustCompile(`(?i)\b(sun|mon|tues?|wed(?:nes)?|thur?s?|fri|sat(?:ur)?)(?:day)?\b`)
)

// resetAny reads a time in English or Korean words, with or without a clock.
func resetAny(words string, now time.Time) time.Time {
	num := func(x string) int { n, _ := strconv.Atoi(x); return n }
	l, low := now.Local(), strings.ToLower(words)
	for _, m := range reKoIn.FindAllStringSubmatch(words, -1) {
		if m[1]+m[2]+m[3]+m[4] != "" {
			return now.Add(time.Duration(num(m[1])*7*24*60+num(m[2])*24*60+num(m[3])*60+num(m[4])) * time.Minute)
		}
	}
	hour, minute, clocked, korean := 0, 0, false, false
	if m := reKoClock.FindStringSubmatch(words); m != nil {
		hour, minute, clocked = num(m[2])%12, num(m[3]+m[4]), true
		korean = true
		if m[1] == "오후" {
			hour += 12
		}
	} else if m := reAmPm.FindStringSubmatch(low); m != nil {
		hour, minute, clocked = num(m[1])%12, num(m[2]), true
		if m[3] == "pm" {
			hour += 12
		}
	} else if m := re24.FindStringSubmatch(low); m != nil {
		hour, minute, clocked = num(m[1]), num(m[2]), true
	}
	year, month, day := 0, 0, 0
	if m := reIso.FindStringSubmatch(words); m != nil {
		year, month, day = num(m[1]), num(m[2]), num(m[3])
	} else if m := reKoDay.FindStringSubmatch(words); m != nil {
		month, day = num(m[1]), num(m[2])
	} else if m := reDay.FindStringSubmatch(low); m != nil {
		month, day = strings.Index(months, m[1])/3+1, num(m[2])
	} else if m := reDayMon.FindStringSubmatch(low); m != nil {
		month, day = strings.Index(months, m[2])/3+1, num(m[1])
	}
	if month >= 1 && month <= 12 && day >= 1 && day <= 31 {
		if year == 0 {
			year = l.Year()
			if time.Date(year, time.Month(month), day, 23, 59, 0, 0, time.Local).Before(now.AddDate(0, -6, 0)) {
				year++
			}
		}
		return time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.Local)
	}
	if t := resetFrom(low, now); !t.IsZero() && !clocked {
		return t
	}
	want := -1
	if m := reKoWeek.FindStringSubmatch(words); m != nil {
		want = strings.Index("일월화수목금토", m[1]+m[2]) / len("일")
	} else if m := reWeekday.FindStringSubmatch(low); m != nil {
		want = strings.Index("sunmontuewedthufrisat", m[1][:3]) / 3
	}
	if want >= 0 {
		t := time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, time.Local).AddDate(0, 0, (want-int(l.Weekday())+7)%7)
		if !t.After(now) {
			t = t.AddDate(0, 0, 7)
		}
		return t
	}
	for _, m := range reShortIn.FindAllStringSubmatch(low, -1) {
		if m[1]+m[2]+m[3] != "" {
			return now.Add(time.Duration(num(m[1])*24*60+num(m[2])*60+num(m[3])) * time.Minute)
		}
	}
	if korean {
		t := time.Date(l.Year(), l.Month(), l.Day(), hour, minute, 0, 0, time.Local)
		if strings.Contains(words, "내일") || !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		return t
	}
	if clocked {
		return resetFrom(low, now)
	}
	return time.Time{}
}

// period guesses how long a limit runs from its name; 0 when the name does not say.
func period(label string) float64 {
	s := strings.ToLower(label)
	for _, x := range []struct {
		hours float64
		words []string
	}{
		{5, []string{"5-hour", "5 hour", "five-hour", "five hour", "5h", "5시간", "session"}},
		{168, []string{"week", "주간", "매주", "이번 주", "7-day", "7 day"}},
		{24, []string{"daily", "per day", "/day", "today", "하루", "일일", "오늘"}},
		{730, []string{"month", "월간", "매월", "이번 달", "billing", "cycle", "30-day", "premium interactions", "premium requests"}},
	} {
		for _, w := range x.words {
			if strings.Contains(s, w) {
				return x.hours
			}
		}
	}
	return 0
}

func bare(s string) string {
	s = reAgain.ReplaceAllString(reLeft.ReplaceAllString(reUsed.ReplaceAllString(s, " "), " "), " ")
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "횟수", " ")), " ")
	return strings.TrimFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ')' })
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n]))
	}
	return s
}

// pageMeters finds the limits in copied words. usual is how long this company's limits run when the page does not say.
func pageMeters(text string, usual float64, now time.Time) []Meter {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		if l = strings.Join(strings.Fields(strings.NewReplacer("│", " ", "|", " ", "█", "", "░", "", "▓", "", "\u00a0", " ").Replace(l)), " "); l != "" {
			lines = append(lines, l)
		}
	}
	share := func(l string) (used float64, from, to int, sure, ok bool) {
		if reNoise.MatchString(l) {
			return
		}
		if m := rePct.FindStringSubmatchIndex(l); m != nil {
			v, _ := strconv.ParseFloat(l[m[2]:m[3]], 64)
			if v <= 100 {
				return v, m[0], m[1], false, true
			}
		}
		if m := reOf.FindStringSubmatchIndex(l); m != nil && (reUsed.MatchString(l) || reLeft.MatchString(l)) {
			a, _ := strconv.ParseFloat(strings.ReplaceAll(l[m[2]:m[3]], ",", ""), 64)
			b, _ := strconv.ParseFloat(strings.ReplaceAll(l[m[4]:m[5]], ",", ""), 64)
			if b > 0 && a <= b {
				return a / b * 100, m[0], m[1], true, true
			}
		}
		return
	}
	var list []Meter
	seen := map[string]bool{}
	for i, l := range lines {
		v, from, to, _, ok := share(l)
		if !ok {
			continue
		}
		at := func(k int) string {
			if k >= 0 && k < len(lines) {
				if _, _, _, _, busy := share(lines[k]); !busy || k == i {
					return lines[k]
				}
			}
			return ""
		}
		// used or left: said in the same line, else in the next one, else in the one before
		left := false
		for _, near := range []string{l, at(i + 1), at(i - 1)} {
			u, r := reUsed.MatchString(near), reLeft.MatchString(near)
			if u || r {
				if left = r; u && r { // both in one line: the word nearer after the number counts
					tail := near
					if near == l {
						tail = l[to:]
					}
					left = reLeft.MatchString(tail) && !reUsed.MatchString(tail)
				}
				break
			}
		}
		if left {
			v = 100 - v
		}
		name := bare(l[:from])
		for k := i - 1; name == "" && k >= i-2 && k >= 0; k-- {
			if q := at(k); q != "" && !reAgain.MatchString(q) {
				name = bare(q)
			}
		}
		if name == "" {
			tail := l[to:]
			if r := reAgain.FindStringIndex(tail); r != nil {
				tail = tail[:r[0]]
			}
			name = bare(tail)
		}
		var reset time.Time
		for k := i; k <= i+3 && k < len(lines) && reset.IsZero(); k++ {
			q := lines[k]
			if k > i && at(k) == "" {
				break
			}
			if r := reAgain.FindStringIndex(q); r != nil {
				if reset = resetAny(q[r[1]:], now); reset.IsZero() {
					reset = resetAny(q[:r[0]], now)
				}
				if reset.IsZero() && at(k+1) != "" {
					reset = resetAny(at(k+1), now)
				}
			}
		}
		list = append(list, Meter{Label: name, Used: clamp(v, 0, 100), Reset: reset})
	}
	// a reset said once counts for all that have none
	var once time.Time
	for _, l := range lines {
		if r := reAgain.FindStringIndex(l); r != nil && once.IsZero() {
			if once = resetAny(l[r[1]:], now); once.IsZero() {
				once = resetAny(l[:r[0]], now)
			}
		}
	}
	out := list[:0]
	for _, m := range list {
		if m.Reset.IsZero() {
			m.Reset = once
		}
		if !m.Reset.After(now) {
			m.Reset = time.Time{}
		}
		if m.Hours = period(m.Label); m.Hours == 0 {
			m.Hours = usual
		}
		m.Label = meterName(m.Label, m.Hours)
		if !seen[m.Label] && len(out) < 3 {
			seen[m.Label] = true
			out = append(out, m)
		}
	}
	return out
}

var (
	reSession = regexp.MustCompile(`(?i)current session|현재 세션`)
	reAll     = regexp.MustCompile(`(?i)all models|모든 모델`)
	reHeading = regexp.MustCompile(`(?i)^weekly limits?$|^this week$|learn more|^주간 (사용 )?한도$|^이번 주$|자세히|알아보기`)
	reExtra   = regexp.MustCompile(`(?i)^extra usage|^usage credits|^추가 사용량|^사용 크레딧`)
	reScope   = regexp.MustCompile(`(?i)\s*(?:only|전용|만)$`)
)

// claudePage reads what is copied from Claude's usage page. There the reset stands above the share, where other pages have it below.
func claudePage(text string, now time.Time) (list []Meter) {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	start := -1
	for i, l := range lines {
		if reSession.MatchString(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	lines = lines[start:]
	for i, l := range lines {
		if reExtra.MatchString(l) { // money, not a limit of the plan
			lines = lines[:i]
			break
		}
	}
	share := func(i int) bool { return i >= 0 && i < len(lines) && rePct.MatchString(lines[i]) }
	again := func(i int) bool {
		return i >= 0 && i < len(lines) && !share(i) && reAgain.MatchString(lines[i])
	}
	above, below := 0, 0
	for i := range lines {
		if share(i) && again(i-1) {
			above++
		}
		if share(i) && again(i+1) {
			below++
		}
	}
	when := func(l string) time.Time {
		r := reAgain.FindStringIndex(l)
		if r == nil {
			return time.Time{}
		}
		t := resetAny(l[r[1]:], now)
		if t.IsZero() {
			t = resetAny(l[:r[0]], now)
		}
		if !t.After(now) {
			return time.Time{}
		}
		return t
	}
	from, seen := 0, map[string]bool{}
	for i, l := range lines {
		if !share(i) {
			continue
		}
		at := rePct.FindStringSubmatchIndex(l)
		used, _ := strconv.ParseFloat(l[at[2]:at[3]], 64)
		if reLeft.MatchString(l) && !reUsed.MatchString(l) {
			used = 100 - used
		}
		m, name, session, all := Meter{Label: "주간", Hours: 168, Used: clamp(used, 0, 100), Reset: when(l[at[1]:])}, "", false, false
		for k := from; k <= i; k++ {
			q := lines[k]
			if k == i {
				q = bare(l[:at[0]])
			}
			if again(k) {
				if above >= below && m.Reset.IsZero() {
					m.Reset = when(q)
				}
				continue
			}
			session, all = session || reSession.MatchString(q), all || reAll.MatchString(q)
			if name == "" && !reHeading.MatchString(q) {
				name = bare(reScope.ReplaceAllString(q, ""))
			}
		}
		if below > above && again(i+1) {
			m.Reset = when(lines[i+1])
		}
		from = i + 1
		switch {
		case session:
			m.Label, m.Hours = "5시간", 5
		case !all && name != "":
			m.Label = meterName(name, 168)
		}
		if !seen[m.Label] && len(list) < 4 {
			seen[m.Label] = true
			list = append(list, m)
		}
	}
	return
}

// copiedMeters finds the limits of one service in what was copied.
func copiedMeters(key, text string, now time.Time) []Meter {
	if key == "claude" {
		if l := claudePage(text, now); len(l) > 0 {
			return l
		}
	}
	return pageMeters(text, (&Kept{}).usual(key), now)
}

// meterName is what a limit is called here: its length in Korean, after its own name where that says more.
func meterName(name string, hours float64) string {
	long := hoursLabel(hours)
	if hours == 24 {
		long = "하루"
	}
	low := strings.ToLower(name)
	for _, w := range []string{"weekly", "week", "monthly", "month", "5-hour", "five-hour", "5 hour", "five hour", "5h", "daily", "limits", "limit", "quota", "current", "session", "plan", "models", "model", "included", "total", "5시간", "주간", "월간", "한도", "이번 주", "이번 달"} {
		low = strings.ReplaceAll(low, w, " ")
	}
	if low = strings.Join(strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' }), " "); low == "" || low == "gemini" {
		return long
	}
	// the name as it was written, without the words above
	var keep []string
	for _, w := range strings.Fields(name) {
		k := strings.ToLower(strings.Trim(w, "():,·-"))
		if k != "" && strings.Contains(" "+low+" ", " "+k+" ") {
			keep = append(keep, strings.Trim(w, "():,·"))
		}
	}
	if len(keep) == 0 {
		keep = []string{low}
	}
	return strings.TrimSpace(cut(strings.Join(keep, " "), 16)) + " " + long
}

/* ---------- limits in JSON whose shape is not promised ---------- */

var (
	reKeyLeft = regexp.MustCompile(`(?i)remain|left|available`)
	reKeyUsed = regexp.MustCompile(`(?i)used|consumed|utili[sz]ation`)
	reKeyPart = regexp.MustCompile(`(?i)fraction|ratio`)
	reKeyPct  = regexp.MustCompile(`(?i)percent|pct`)
	reKeyName = regexp.MustCompile(`(?i)^(display_?name|name|label|title|group|model_?group|limit_?(name|type|window)?|window|period|type|kind|interval)$`)
	reKeyAll  = regexp.MustCompile(`(?i)^(limit|total|max|entitlement|allowance|quota)$`)
)

func looseNumber(v any) (n float64, percent, ok bool) {
	switch x := v.(type) {
	case float64:
		return x, false, true
	case string:
		if m := rePct.FindStringSubmatch(x); m != nil {
			n, _ = strconv.ParseFloat(m[1], 64)
			return n, true, true
		}
	}
	return
}

// looseMeters walks through an answer and takes every group of values that holds a share and looks like a limit.
func looseMeters(out string, usual float64, now time.Time) []Meter {
	var doc any
	for _, part := range append([]string{out}, strings.Split(out, "\n")...) {
		if json.Unmarshal([]byte(strings.TrimSpace(part)), &doc) == nil && doc != nil {
			break
		}
	}
	if doc == nil {
		return pageMeters(out, usual, now)
	}
	var list []Meter
	var texts []string
	seen := map[string]bool{}
	var walk func(v any, trail string, depth int)
	walk = func(v any, trail string, depth int) {
		if depth > 9 {
			return
		}
		switch x := v.(type) {
		case string:
			if rePct.MatchString(x) && len(x) > 20 {
				texts = append(texts, x)
			}
		case []any:
			for _, o := range x {
				walk(o, trail, depth+1)
			}
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			name, all := trail, 0.0
			for _, k := range keys {
				if s, ok := x[k].(string); ok && reKeyName.MatchString(k) && !rePct.MatchString(s) && !strings.Contains(name, s) {
					name += " " + s
				}
				if n, _, ok := looseNumber(x[k]); ok && reKeyAll.MatchString(k) {
					all = n
				}
			}
			used, found := 0.0, false
			for _, k := range keys {
				l, u := reKeyLeft.MatchString(k), reKeyUsed.MatchString(k)
				if found || !l && !u {
					continue
				}
				n, pct, ok := looseNumber(x[k])
				if !ok {
					continue
				}
				switch {
				case pct || reKeyPct.MatchString(k):
				case reKeyPart.MatchString(k):
					n *= 100
				case all > 0:
					n = n / all * 100
				default:
					continue
				}
				if used, found = n, true; l && !u {
					used = 100 - n
				}
			}
			if found {
				name = strings.NewReplacer("_", " ").Replace(name)
				m := Meter{Used: clamp(used, 0, 100), Reset: resetIn(x, 0), Hours: period(name)}
				if m.Hours == 0 {
					m.Hours = usual
				}
				if !m.Reset.After(now) {
					m.Reset = time.Time{}
				}
				if m.Label = meterName(name, m.Hours); !seen[m.Label] {
					seen[m.Label] = true
					list = append(list, m)
				}
				return
			}
			for _, k := range keys {
				next := name
				if anyMap(x[k]) != nil {
					next += " " + k
				}
				walk(x[k], next, depth+1)
			}
		}
	}
	walk(doc, "", 0)
	if len(list) == 0 {
		for _, t := range texts {
			if list = pageMeters(t, usual, now); len(list) > 0 {
				break
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Hours < list[j].Hours })
	if len(list) > 4 {
		list = list[:4]
	}
	return list
}

// copilotMeters reads GitHub's own answer about an account: what is unlimited is left out.
func copilotMeters(res map[string]any, now time.Time) (list []Meter) {
	snaps := anyMap(res["quotaSnapshots"])
	keys := make([]string, 0, len(snaps))
	for k := range snaps {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { // the one that runs out first in practice stands first
		a, b := strings.HasPrefix(keys[i], "premium"), strings.HasPrefix(keys[j], "premium")
		return a && !b || a == b && keys[i] < keys[j]
	})
	for _, k := range keys {
		q := anyMap(snaps[k])
		if free, _ := q["isUnlimitedEntitlement"].(bool); free {
			continue
		}
		all, okAll := firstNum(q, "entitlementRequests")
		if okAll && all <= 0 {
			continue
		}
		left, ok := firstNum(q, "remainingPercentage")
		used := 100 - left
		if !ok {
			n, okUsed := firstNum(q, "usedRequests")
			if !okUsed || !okAll {
				continue
			}
			used = n / all * 100
		}
		m := Meter{Label: "월간", Hours: 730, Used: clamp(used, 0, 100), Reset: toTime(q["resetDate"])}
		switch {
		case k == "chat":
			m.Label = "채팅 월간"
		case k == "completions":
			m.Label = "자동완성 월간"
		case !strings.HasPrefix(k, "premium"):
			m.Label = cut(strings.ReplaceAll(k, "_", " "), 16)
		}
		if !m.Reset.After(now) { // Copilot's month starts anew on the first, at midnight UTC
			n := now.UTC()
			m.Reset = time.Date(n.Year(), n.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		}
		list = append(list, m)
	}
	return
}

/* ---------- numbers kept by hand ---------- */

// Kept is a subscription whose numbers the person puts in.
type Kept struct {
	Name   string    `json:"name,omitempty"`
	Page   string    `json:"page,omitempty"`
	Meters []Meter   `json:"meters,omitempty"`
	At     time.Time `json:"at"`
	Hand   bool      `json:"hand,omitempty"` // chosen over the official program, where there is one
}

func (k *Kept) usual(key string) float64 {
	if key == "perplexity" || byHand(key) {
		return 168
	}
	return 730
}

// noMeters are the limits that are shown and can be set before anything was pasted.
func noMeters(key string) (list []Meter) {
	if byHand(key) {
		list = append(list, Meter{Label: "5시간", Hours: 5})
	}
	h := (&Kept{}).usual(key)
	return append(list, Meter{Label: hoursLabel(h), Hours: h})
}

// roll starts a limit's next period when the last one is over: nobody else would set the number back to nothing.
func (k *Kept) roll(now time.Time) (changed bool) {
	for i := range k.Meters {
		m := &k.Meters[i]
		for n := 0; !m.Reset.IsZero() && !m.Reset.After(now) && n < 600; n++ {
			if m.Used, changed = 0, true; k.Hand && m.Hours == 5 { // the next one starts with the next message, whenever that is
				m.Reset = time.Time{}
			} else if m.Hours >= 660 && m.Hours <= 760 {
				m.Reset = m.Reset.AddDate(0, 1, 0)
			} else {
				m.Reset = m.Reset.Add(time.Duration(math.Max(1, m.Hours) * float64(time.Hour)))
			}
		}
	}
	return
}

// wear puts the kept numbers on the subscription as it is shown.
func (k *Kept) wear(s *Service) {
	if s.Key == "own" && k.Name != "" {
		s.Name, s.Full = cut(k.Name, 7), cut(k.Name, 16)
	}
	if k.Page != "" {
		s.Page = k.Page
	}
	if s.Meters, s.At, s.State = append([]Meter(nil), k.Meters...), k.At, "ok"; len(k.Meters) == 0 {
		s.State = "hand"
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
