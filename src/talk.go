package main

import (
	_ "embed"
	"math"
	"strings"
	"time"
)

// What the little animal says now and then. The lines are plain text, in pets/lines.txt; a person adds their own in a file beside the
// settings.

//go:embed pets/lines.txt
var linesText string

//go:embed pets/lines.en.txt
var linesTextEnglish string

// readLines takes the lines by when they are said. Lines before the first [ ] are for any time.
func readLines(text string) map[string][]string {
	book, when := map[string][]string{}, "any"
	for _, l := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		if l[0] == '[' && strings.HasSuffix(l, "]") {
			when = strings.ToLower(strings.TrimSpace(l[1 : len(l)-1]))
			continue
		}
		if r := []rune(l); len(r) > 80 {
			l = string(r[:80]) + "…"
		}
		book[when] = append(book[when], l)
	}
	return book
}

// moods tells which lines fit now, besides those for any time.
func moods(list []*Service, now, reset time.Time) (out []string) {
	most := 0.0
	for _, s := range list {
		if m := s.lead(now); m != nil && s.State == "ok" {
			most = math.Max(most, m.Used)
		}
	}
	if !reset.IsZero() && now.Sub(reset) < 3*time.Hour {
		out = append(out, "reset")
	}
	if most >= 100 {
		out = append(out, "out")
	} else if most >= 80 {
		out = append(out, "low")
	}
	if now.Local().Hour() < 5 {
		out = append(out, "night")
	}
	return
}

// chooseLine takes a line that fits: every other time one for the moment, where there is a moment. Not the same twice in a row.
// roll gives a number below n.
func chooseLine(books []map[string][]string, moods []string, last string, roll func(n int) int) string {
	var any, now []string
	for _, b := range books {
		any = append(any, b["any"]...)
		for _, m := range moods {
			now = append(now, b[m]...)
		}
	}
	list := any
	if len(now) > 0 && (len(any) == 0 || roll(2) == 0) {
		list = now
	}
	if len(list) == 0 {
		return ""
	}
	i := roll(len(list))
	if list[i] == last {
		i = (i + 1) % len(list)
	}
	return list[i]
}

// wasReset says that a limit of a day or longer started anew between two readings, on time or as a gift.
func wasReset(before, after []Meter) bool {
	for _, a := range before {
		for _, b := range after {
			if a.Label == b.Label && a.Hours >= 24 && a.Used-b.Used >= 15 {
				return true
			}
		}
	}
	return false
}
