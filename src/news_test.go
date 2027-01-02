package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The file that everyone's cat reads: every item whole, short enough for a balloon, for a service there is, and told once.
func TestNewsFile(t *testing.T) {
	b, err := os.ReadFile("../docs/news.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw struct{ Items []NewsItem }
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	keys, ids := map[string]bool{"": true}, map[string]bool{}
	for _, s := range newServices() {
		keys[s.Key] = true
	}
	for _, n := range raw.Items {
		if f := n.fault(); f != "" || ids[n.ID] || !keys[n.Service] || !hangul(n.Ko) || hangul(n.En) || hangul(n.Source) {
			t.Error(n.ID, "fault:", f)
		}
		ids[n.ID] = true
		for _, en := range []bool{false, true} {
			inEnglish.Store(en)
			f := &fakeText{}
			c, _ := drawTalk(sample(n.Date), f, 1.75, []Note{{Text: n.says(), Key: "claude"}}, 0, false)
			if said := strings.Join(f.said, " "); strings.Contains(said, "…") || !strings.Contains(said, n.Source) {
				t.Error(n.ID, "does not fit:", said)
			}
			save(t, fmt.Sprintf("news_%s_%v", n.ID, en), c, f, rgb{60, 90, 120})
		}
		inEnglish.Store(false)
	}
	if got, err := readNews(b); err != nil || len(got) != len(raw.Items) {
		t.Error(len(got), err)
	}
}

func TestNews(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	item := func(id, service, kind, date, more string) string {
		return fmt.Sprintf(`{"id":%q,"service":%q,"kind":%q,"ko":"리셋","en":"reset","source":"X","url":"https://x.com/a","date":%q%s}`, id, service, kind, date, more)
	}
	list, err := readNews([]byte(`{"items":[` + strings.Join([]string{
		item("old", "claude", "confirmed", "2026-12-20T00:00:00Z", ""),
		item("long", "claude", "confirmed", "2026-12-20T00:00:00Z", `,"until":"2027-01-04T00:00:00Z"`),
		item("over", "claude", "confirmed", "2026-12-31T00:00:00Z", `,"until":"2027-01-01T11:00:00Z"`),
		item("later", "claude", "confirmed", "2027-01-02T00:00:00Z", ""),
		item("all", "", "rumor", "2026-12-31T00:00:00Z", ""),
		item("hidden", "grok", "confirmed", "2026-12-31T00:00:00Z", ""),
		item("kind", "claude", "maybe", "2026-12-31T00:00:00Z", ""),
		item("date", "claude", "rumor", "yesterday", ""),
		strings.Replace(item("link", "claude", "rumor", "2026-12-31T00:00:00Z", ""), "https:", "file:", 1),
	}, ",") + `]}`))
	if err != nil || len(list) != 6 {
		t.Fatal(len(list), err)
	}
	got := newsFor(list, pick("codex", "claude"), now)
	if len(got) != 2 || got[0].Text != "소문 · 리셋 (X)" || got[0].Key != "" || got[1].Text != "소식 · 리셋 (X)" || got[1].Key != "claude" || got[1].Link != "https://x.com/a" {
		t.Errorf("%+v", got)
	}
	if _, err := readNews([]byte("<html>")); err == nil {
		t.Error("not the file")
	}
	for in, want := range map[string]bool{`{"ver":6,"quiet":true}`: true, `{"ver":6}`: false, `{"ver":7,"quiet":true}`: false, ``: false} {
		if s := readSettings([]byte(in)); s.NoNews != want || s.Ver != 7 {
			t.Error(in, s.NoNews, s.Ver)
		}
	}
}

// Said once, and a press on the balloon leads to the source.
func TestSayNews(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if runtime.GOOS != "linux" {
		t.Skip("here the windows are real")
	}
	p, _ := readPet(catText)
	s := &strip{shown: true, scale: 1, box: Box{0, 0, 40, 40}, set: newBarSet()}
	b := &app{svc: newServices(), strips: []*strip{s}, pet: p, text: &fakeText{}, busy: map[string]bool{}, set: readSettings(nil)}
	b.news.list = []NewsItem{{ID: "a", Service: "claude", Kind: "confirmed", Ko: "리셋", En: "reset", Source: "X", URL: "https://x.com/a", Date: time.Now().Add(-time.Hour)}}
	b.set.Mute = true
	if b.sayNews(s); b.bubbleOn || len(b.set.Shown) != 0 {
		t.Error("muted, and yet it speaks")
	}
	b.set.Mute = false
	if b.sayNews(s); !b.bubbleOn || len(b.notes) != 1 || b.set.Shown["news:a"] == 0 {
		t.Error("says nothing", b.notes)
	}
	b.hideBubble()
	if b.sayNews(s); b.bubbleOn {
		t.Error("twice")
	}
}

// The system's own way to fetch reaches the place the file lies in.
func TestNewsReach(t *testing.T) {
	if os.Getenv("CI") == "" || runtime.GOOS == "linux" {
		t.Skip("only on GitHub's computers")
	}
	var b strings.Builder
	if err := fetch("https://raw.githubusercontent.com/grkygrt1476/token-cat/main/README.md", 1<<20, &b); err != nil || !strings.Contains(b.String(), "TokenCat") {
		t.Error(err, b.Len())
	}
}
