package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
)

func hangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

// Every Korean text of the program has its English, but for the diary, labels that limitName turns, and forms made only for Korean.
func TestEveryWord(t *testing.T) {
	fine := map[string]bool{"오전": true, "오후": true, "%s %d시": true, "%d시": true, "%s %d:%02d": true, "%d월 %d일": true, "%d년 %d월 %d일": true,
		"주간": true, "월간": true, " 주간": true, "%d시간": true, "%d일": true, "5시간": true, "모델": true}
	list, _ := os.ReadDir(".")
	used := map[string]bool{}
	for _, f := range list {
		n := f.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == "words.go" || n == "page.go" || strings.HasPrefix(n, "tryout") { // page.go reads Korean, it does not say it
			continue
		}
		fs := token.NewFileSet()
		tree, err := parser.ParseFile(fs, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "logLine" {
					return false
				}
			}
			if l, ok := x.(*ast.BasicLit); ok && l.Kind == token.STRING {
				s, _ := strconv.Unquote(l.Value)
				used[s] = true
				if hangul(s) && english[s] == "" && !fine[s] && !strings.HasPrefix(s, "· ") {
					t.Errorf("%v has no English: %q", fs.Position(l.Pos()), s)
				}
			}
			return true
		})
	}
	verb := regexp.MustCompile(`%[.\d]*[a-z%]`)
	for ko, en := range english {
		if a, b := fmt.Sprint(verb.FindAllString(ko, -1)), fmt.Sprint(verb.FindAllString(en, -1)); a != b {
			t.Errorf("%q %s, %q %s", ko, a, en, b)
		}
		if !used[ko] && ko != "토큰캣" {
			t.Errorf("no longer said: %q", ko)
		}
	}
}

// Nothing Korean is left on the English screen, and nothing runs out of its place.
func TestEnglish(t *testing.T) {
	inEnglish.Store(true)
	defer inEnglish.Store(false)
	now := time.Date(2026, 12, 30, 20, 40, 0, 0, time.Local)
	for in, want := range map[string]string{"5시간": "5-hour", "주간": "Weekly", "Sonnet 주간": "Sonnet weekly", "채팅 월간": "Chat monthly", "3일": "3-day", "Pro searches 주간": "Pro searches weekly", "하루": "Daily", "x": "x"} {
		if got := limitName(in); got != want {
			t.Errorf("%s: %s, not %s", in, got, want)
		}
	}
	l := sample(now)
	l.Pet, _ = readPet(catText)
	l.New = "1.7"
	l.Services = pick("codex", "claude", "gemini", "perplexity", "cursor", "own", "actions")
	l.Services[6].State, l.Services[6].At, l.Services[6].Plan, l.Services[6].Meters = "ok", now, "Free", []Meter{{"월간", 730, 38, now.Add(35 * time.Hour)}}
	l.Services[0].State, l.Services[0].At, l.Services[0].Meters = "ok", now, []Meter{{"주간", 168, 68, now.Add(63 * time.Hour)}}
	l.Services[1].State, l.Services[1].At, l.Services[1].Plan, l.Services[1].Meters = "ok", now.Add(-7*time.Minute), "Max", []Meter{{"5시간", 5, 58, now.Add(140 * time.Minute)}, {"주간", 168, 96, now.Add(20 * time.Hour)}}
	l.Services[2].State, l.Services[2].Why = "error", "Antigravity CLI 업데이트 필요"
	l.Services[3].State, l.Services[5].State = "hand", "hand"
	l.Services[4].State, l.Services[4].At, l.Services[4].Meters = "ok", now.Add(-50*time.Hour), []Meter{{"API 월간", 730, 34, time.Time{}}}
	alerts := alertsOf(l.Services, nil, now)
	l.News = newsOf(l, alerts)
	see := func(name string, f *fakeText, c *Canvas) {
		for _, s := range f.said {
			if hangul(s) {
				t.Errorf("%s says %q", name, s)
			}
		}
		if len(f.said) < 2 {
			t.Error(name, "says nothing")
		}
		save(t, name, c, f, rgb{28, 33, 39})
	}
	f := &fakeText{}
	c, _, _ := drawCard(l, f, 1.75, .97, true, 0)
	see("e_card", f, c)
	if b := balloons(l, f, 1.75); b[0].W != b[1].W || b[0].H < 20 {
		t.Error("balloons")
	}
	two := l
	two.Services = l.Services[:2]
	f = &fakeText{}
	c, _, box := drawCard(two, f, 1.75, .97, true, 0)
	l.Pet.draw(c, box, 30)
	see("e_card2", f, c)
	for _, only := range []string{"", "claude", "perplexity", "cursor", "own", "gemini", "actions", "pc"} {
		f = &fakeText{}
		c, _ = drawPanel(l, f, 1.75, only == "", only)
		see("e_panel_"+only, f, c)
	}
	f = &fakeText{}
	c, _ = drawVersions(l, f, 1.75, []Edition{{Num: "1.7", URL: "x", Date: now.AddDate(0, 0, 4), Notes: "· 하나\nEnglish\n· Resets are read more exactly"}, {Num: "1.6", Date: now}}, "1.6", "1.7", checkedAt(now), 0, false)
	see("e_ver", f, c)
	f = &fakeText{}
	see("e_bubble", f, drawBubble(l, f, 1.75, alerts))
	if ownNotes("· 하나\nEnglish\n· one") != "· one" || ownNotes("only") != "only" {
		t.Error("notes")
	}
	inEnglish.Store(false)
	if ownNotes("· 하나\nEnglish\n· one") != "· 하나" || limitName("주간") != "주간" {
		t.Error("Korean")
	}
}
