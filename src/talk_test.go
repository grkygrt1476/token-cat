package main

import (
	"fmt"
	"math"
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
			c := drawTalk(l, f, 1.75, line, tail)
			if float64(c.W) > 262*1.75 || c.H < 20 || len(f.said) > 3 || math.Abs(float64(len(f.said))-1) > 2 {
				t.Error(line, c.W, c.H, f.said)
			}
			save(t, fmt.Sprintf("talk%d%d", i, j), c, f, rgb{60, 90, 120})
		}
	}
}
