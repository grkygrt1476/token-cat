package main

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

type op struct {
	S           string
	X, Y, Px, A float64
	Bold        bool
	Col         rgb
}
type fakeText struct {
	ops  []op
	said []string
}

// mask gives the letters' real shape, drawn beforehand by a helper of the workshop; without it words are only noted down.
var missing = map[string]op{}

func mask(o op) *image.Gray {
	if pictures == "" {
		return nil
	}
	id := fmt.Sprintf("%x", md5.Sum([]byte(fmt.Sprintf("%s|%.1f|%v", o.S, o.Px, o.Bold))))
	if f, err := os.Open(pictures + "/masks/" + id + ".png"); err == nil {
		defer f.Close()
		if im, err := png.Decode(f); err == nil {
			g, _ := im.(*image.Gray)
			return g
		}
	}
	missing[id] = o
	return nil
}

// pictures is a folder for looking at what is drawn: PICTURES=/tmp/light go test .
var pictures = os.Getenv("PICTURES")

func TestMain(m *testing.M) {
	if pictures == "" {
		os.Exit(m.Run())
	}
	os.MkdirAll(pictures, 0o755)
	code := m.Run()
	j, _ := json.Marshal(missing)
	os.WriteFile(pictures+"/missing.json", j, 0o644)
	os.Exit(code)
}

func (f *fakeText) Width(s string, px float64, bold bool) float64 {
	if m := mask(op{S: s, Px: px, Bold: bold}); m != nil {
		return float64(m.Bounds().Dx() - 6)
	}
	w := 0.0
	for _, r := range s {
		switch {
		case r > 0x1100:
			w += .92
		case r == ' ' || r == '.' || r == ':' || r == 'i' || r == 'l':
			w += .28
		default:
			w += .56
		}
	}
	return w * px
}
func (f *fakeText) Draw(c *Canvas, s string, x, y, px float64, bold bool, col rgb, a float64) {
	o := op{s, x, y, px, a, bold, col}
	f.said = append(f.said, s)
	if m := mask(o); m != nil {
		b := m.Bounds()
		for j := 0; j < b.Dy(); j++ {
			for i := 0; i < b.Dx(); i++ {
				if v := m.GrayAt(i, j).Y; v > 0 {
					c.blend(int(x+.5)-2+i, int(y+.5)-b.Dy()/2+j, col, a*float64(v)/255)
				}
			}
		}
		return
	}
	f.ops = append(f.ops, o)
}
func save(t *testing.T, name string, c *Canvas, f *fakeText, bg rgb) {
	if pictures == "" {
		return
	}
	im := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			p := c.Pix[(y*c.W+x)*4:]
			k := 1 - float64(p[3])/255
			im.Set(x, y, color.RGBA{uint8(float64(p[2]) + k*float64(bg[0])), uint8(float64(p[1]) + k*float64(bg[1])), uint8(float64(p[0]) + k*float64(bg[2])), 255})
		}
	}
	raw := image.NewRGBA(im.Bounds())
	for i := 0; i < len(c.Pix); i += 4 {
		raw.Pix[i], raw.Pix[i+1], raw.Pix[i+2], raw.Pix[i+3] = min(c.Pix[i+2], c.Pix[i+3]), min(c.Pix[i+1], c.Pix[i+3]), min(c.Pix[i], c.Pix[i+3]), c.Pix[i+3]
	}
	if r, err := os.Create(pictures + "/" + name + ".raw.png"); err == nil {
		png.Encode(r, raw)
		r.Close()
	}
	w, _ := os.Create(pictures + "/" + name + ".png")
	png.Encode(w, im)
	w.Close()
	j, _ := json.Marshal(f.ops)
	os.WriteFile(pictures+"/"+name+".json", j, 0o644)
}

func pick(keys ...string) (out []*Service) {
	for _, k := range keys {
		for _, s := range newServices() {
			if s.Key == k {
				out = append(out, s)
			}
		}
	}
	return
}

func sample(now time.Time) Look {
	s := pick("codex", "claude", "grok")
	s[0].State, s[0].At, s[0].Plan, s[0].Meters = "ok", now.Add(-2*time.Minute), "Plus", []Meter{{"주간", 168, 68, now.Add(63 * time.Hour)}}
	s[1].State, s[1].At, s[1].Plan, s[1].Meters = "ok", now, "", []Meter{{"5시간", 5, 58, now.Add(140 * time.Minute)}, {"주간", 168, 10, now.Add(150 * time.Hour)}}
	s[2].State = "missing"
	return Look{Services: s, Gauges: []Gauge{{Name: "CPU", Val: 63, Note: "전체", Hist: wave(63, 18)}, {Name: "GPU", Val: 15, Note: "53° · 3.2/16GB", Hist: wave(15, 8)}, {Name: "RAM", Val: 93, Note: "22.6/40GB", Hist: wave(92, 1)}}, Now: now}
}

func TestPictures(t *testing.T) {
	now := time.Date(2026, 12, 29, 20, 40, 0, 0, time.Local)
	l, bar := sample(now), rgb{28, 33, 39}
	u := 1.75
	for _, x := range []struct {
		n    string
		flat bool
		room float64
		card bool
	}{{"tall", false, 172, false}, {"tall_short", false, 114, false}, {"tall_78", false, 78, false}, {"tall_46", false, 46, false}, {"tall_18", false, 18, false}, {"flat_170", true, 170, false}, {"flat_100", true, 100, false}, {"flat_66", true, 66, false}, {"flat", true, 500, false}, {"float_tall", false, 0, true}, {"float_flat", true, 0, true}} {
		f := &fakeText{}
		pl := planStrip(x.flat, u, 48*u, x.room*u, 3, 3, 0, extra{})
		c, hits, _ := drawStrip(l, pl, f, x.card, false, .97)
		if len(hits) < 3 {
			t.Error(x.n, hits)
		}
		if x.room > 0 && pl.long > x.room*u+1 {
			t.Errorf("%s: %.0f is longer than %.0f", x.n, pl.long, x.room*u)
		}
		save(t, x.n, c, f, bar)
	}
	f := &fakeText{}
	c, spots := drawPanel(l, f, u, true, "")
	if len(spots) != 4 { // add, refresh, take off, connect Grok
		t.Error("spots", spots)
	}
	save(t, "panel", c, f, bar)
	f = &fakeText{}
	save(t, "bubble", drawBubble(l, f, u, alertsOf([]*Service{{Key: "codex", Name: "Codex", State: "ok", Meters: []Meter{{"주간", 168, 96, now.Add(20 * time.Hour)}}}, l.Services[1], l.Services[0]}, nil, now)), f, bar)
	l.Light = true
	for _, only := range []string{"claude", "grok", "pc"} {
		l.Light = false
		f = &fakeText{}
		c, _ = drawPanel(l, f, u, false, only)
		save(t, "panel_"+only, c, f, bar)
	}
	l.Light = true
	f = &fakeText{}
	c, _, _ = drawStrip(l, planStrip(false, u, 48*u, 172*u, 3, 3, 0, extra{}), f, false, true, .97)
	save(t, "light", c, f, rgb{232, 235, 240})
}

func TestReading(t *testing.T) {
	now := time.Date(2026, 12, 29, 20, 0, 0, 0, time.Local)
	words := `{"is_error":false,"result":"You are currently using your subscription\n\nCurrent session: 7% used · resets 11:59pm (Asia/Seoul)\nCurrent week (all models): 29% used · resets Jan 5 at 7pm (Asia/Seoul)\nCurrent week (Sonnet only): 3% used · resets Jan 5, 7pm (Asia/Seoul)\n\nWhat's contributing\n 42% of your usage came from subagents"}`
	m := claudeMeters(words, now)
	if len(m) != 3 || m[0].Used != 7 || m[0].Reset.Hour() != 23 || m[1].Used != 29 || m[1].Reset.Year() != 2027 || m[1].Reset.Hour() != 19 || m[2].Label != "Sonnet 주간" {
		t.Errorf("words: %+v", m)
	}
	m = claudeMeters(`{"result":"x","usage_report":{"limits":[{"kind":"session","percent":12,"resets_at":"2026-12-29T15:00:00Z"},{"kind":"weekly_all","percent":44,"resets_at":"2027-01-05T10:00:00Z"},{"kind":"weekly_scoped","percent":9,"resets_at":"2027-01-05T10:00:00Z","scope":{"model":{"id":null,"display_name":"Fable"}}}]}}`, now)
	if len(m) != 3 || m[0].Used != 12 || m[2].Label != "Fable 주간" || m[1].Reset.IsZero() {
		t.Errorf("rows: %+v", m)
	}
	if m = claudeMeters("Not logged in · Please run /login", now); len(m) != 0 {
		t.Errorf("signed out: %+v", m)
	}
	var r map[string]any
	json.Unmarshal([]byte(`{"rateLimits":{"planType":"plus","primary":{"usedPercent":53,"windowDurationMins":10080,"resetsAt":1799105700},"secondary":null}}`), &r)
	if c, plan := codexMeters(r, now); len(c) != 1 || c[0].Label != "주간" || c[0].Used != 53 || plan != "plus" {
		t.Errorf("codex: %+v %s", c, plan)
	}
	r = nil
	json.Unmarshal([]byte(`{"subscription_tier":"SuperGrok","config":{"creditUsagePercent":45.2,"currentPeriod":{"start":"2026-12-24T01:07:00Z","end":"2026-12-31T01:07:00Z"}}}`), &r)
	if g, plan := grokMeters(r); len(g) != 1 || g[0].Label != "주간" || g[0].Used != 45.2 || plan != "SuperGrok" {
		t.Errorf("grok: %+v %s", g, plan)
	}
}

func TestPlaces(t *testing.T) {
	busy := [][2]int{{8, 94}, {406, 462}, {462, 518}, {518, 574}, {574, 1750}, {1920, 2000}, {2000, 2160}, {30, 40}}
	for a := 574; a < 1750; a += 56 {
		busy = append(busy, [2]int{a, a + 56})
	}
	g := freeGaps(busy, 2160, 84)
	if len(g) != 2 || g[0] != (Gap{94, 406}) || g[1] != (Gap{1750, 1920}) {
		t.Fatal("gaps", g)
	}
	if p, ok := pickGap(g, 80, 190, 5); !ok || p.From != 99 {
		t.Error("pick", p)
	}
	if p, _ := pickGap(g, 1800, 100, 5); p.From != 1755 {
		t.Error("pick far", p)
	}
	if at, ok := nextSpot(g, 99, 200, 100, 5, 1); !ok || at != 201 {
		t.Error("down", at, ok)
	}
	if at, ok := nextSpot(g, 201, 200, 100, 5, 1); !ok || at != 1755 {
		t.Error("down 2", at, ok)
	}
	if at, ok := nextSpot(g, 1755, 160, 100, 5, -1); !ok || at != 241 {
		t.Error("up", at, ok)
	}
	if _, ok := nextSpot(g, 99, 200, 100, 5, -1); ok {
		t.Error("nothing above")
	}
}

func TestBars(t *testing.T) {
	n := monitorNames([]area{{0, 0, 3840, 2160}, {-1920, 200, 0, 1280}, {3840, 0, 5760, 1080}, {5760, 0, 7680, 1080}, {900, -1080, 2820, 0}}, 0)
	want := []string{"주 모니터", "왼쪽 모니터", "오른쪽 모니터", "오른쪽 모니터 2", "위쪽 모니터"}
	for i := range want {
		if n[i] != want[i] {
			t.Error(n)
			break
		}
	}
	// the first version's file, with one strip, becomes the main monitor's
	s := readSettings([]byte(`{"dock":false,"at":57,"X":100,"Y":200,"placed":true,"vertical":false,"zoom":1.25,"hidden":{"grok":true},"shown":{"a":1},"picked":true}`))
	b := s.of(`\\.\DISPLAY1`, true)
	if !b.Float || b.At != 57 || b.X != 100 || b.Y != 200 || b.Vertical || b.Zoom != 1.25 || !b.Hidden["grok"] || s.Shown["a"] != 1 {
		t.Errorf("old: %+v", b)
	}
	c := s.of(`\\.\DISPLAY2`, false)
	if c.Off || c.Float || c.At != -1 || !c.Vertical || !c.Hidden["grok"] || c.Hidden["codex"] || c.Strip {
		t.Errorf("new monitor: %+v", c)
	}
	c.Off = true
	j, _ := json.Marshal(s)
	r := readSettings(j)
	if !r.of(`\\.\DISPLAY2`, false).Off || r.of(`\\.\DISPLAY1`, true).Off || !r.of(`\\.\DISPLAY1`, true).Float {
		t.Errorf("kept: %s", j)
	}
	good, half := []byte(`{"fade":3}`), []byte(`{"fade":3,"ba`)
	if string(soundOf(half, good)) != string(good) || soundOf(half, nil) != nil || soundOf([]byte("null"), []byte("\x00\x00")) != nil || readSettings(soundOf(nil, good)).Fade != 3 {
		t.Error("a broken file")
	}
	if r = readSettings(nil); r.Bars == nil || r.Shown == nil || r.of("x", true).At != -1 {
		t.Error("empty")
	}
}

// The free places seen on a real taskbar while programs were opened and closed: the strip must stay at the top.
func TestStays(t *testing.T) {
	const s = 1.75
	px := func(v float64) int { return int(v * s) }
	for _, x := range []struct {
		gaps [][2]float64
		top  bool
		look int
	}{
		{[][2]float64{{54, 232}, {1001, 1062}}, true, lookRings}, {[][2]float64{{54, 170}, {1004, 1062}}, true, lookRings},
		{[][2]float64{{54, 138}, {1004, 1062}}, true, lookRows}, {[][2]float64{{54, 106}, {1004, 1062}}, true, lookBare},
		{[][2]float64{{54, 74}, {1004, 1062}}, true, lookNums}, {[][2]float64{{1002, 1062}}, false, lookBare},
	} {
		var g []Gap
		for _, v := range x.gaps {
			g = append(g, Gap{px(v[0]), px(v[1])})
		}
		p, ok := pickGap(g, px(50), px(15), px(3))
		pl := planStrip(false, s, 48*s, float64(p.To-p.From), 3, 3, 0, extra{pet: true})
		if !ok || (p.From < px(500)) != x.top || pl.look != x.look || pl.long > float64(p.To-p.From)+1 {
			t.Errorf("%v: %v look %d k %.2f long %.0f", x.gaps, p, pl.look, pl.k, pl.long)
		}
	}
	// icons right up to each other leave no false gaps, a short one is found
	busy := [][2]int{{8, 94}, {130, 186}, {186, 242}, {242, 298}, {300, 356}}
	if g := freeGaps(busy, 400, 84); len(g) != 2 || g[0] != (Gap{94, 130}) || g[1] != (Gap{356, 400}) {
		t.Error("short gaps", g)
	}
}

func wave(mid, by float64) (h []float64) {
	for i := 0; i < 60; i++ {
		h = append(h, clamp(mid+by*math.Sin(float64(i)/3)*math.Cos(float64(i)/7.7), 0, 100))
	}
	return
}

func TestCard(t *testing.T) {
	now := time.Date(2026, 12, 29, 20, 40, 0, 0, time.Local)
	l := sample(now)
	l.Services = l.Services[:2]
	l.Hours = map[string]map[int]float64{"codex": {0: .5, 19: 1.6, 20: .2}, "claude": {}}
	for h := 1; h < 21; h++ {
		l.Hours["claude"][h] = .1 * float64(h)
	}
	l.Marks = map[string]int{"codex": 1}
	l.News = newsOf(l, alertsOf(l.Services, nil, now))
	for n, x := range map[string]struct {
		light bool
		seat  float64
	}{"card": {false, .97}, "card_light": {true, .97}, "card_glass": {false, .35}} {
		l.Light = x.light
		f := &fakeText{}
		c, hits, _ := drawCard(l, f, 1.75, x.seat, true, 0)
		got := map[string]bool{}
		for _, s := range hits {
			got[s.Do] = true
		}
		for _, w := range []string{"menu", "fade", "theme", "pc?", "s:", "takeoff", "refresh", "hide", "add", "s:codex", "s:claude", "pc"} {
			if !got[w] {
				t.Error(n, "has no", w)
			}
		}
		save(t, n, c, f, rgb{60, 90, 120})
	}
	// a square of the hours can be read under the pointer; what is still to come has none
	l.Light = false
	for tip, want := range map[string]string{"h:claude:13": "Claude 13:00–14:00 · 주간 한도 1.3%", "h:codex:0": "Codex 00:00–01:00 · 주간 한도 0.5%", "h:codex:7": "Codex 07:00–08:00 · 데이터 없음", "h:claude:20": "Claude 20:00–21:00 · 주간 한도 2.0%"} {
		l.Tip = tip
		f := &fakeText{}
		c, hits, _ := drawCard(l, f, 1.75, .97, true, 0)
		got, said := map[string]bool{}, strings.Join(f.said, "|")
		for _, s := range hits {
			got[s.Do] = true
		}
		if !got[tip] || got["h:claude:21"] || !strings.Contains(said, want) || !strings.Contains(said, "06|12|18|24") {
			t.Error(tip, said)
		}
		save(t, "card_"+strings.ReplaceAll(tip, ":", "_"), c, f, rgb{60, 90, 120})
	}
	l.Tip = ""
	l.Gauges = nil
	f := &fakeText{}
	c, _, _ := drawCard(l, f, 1.75, .97, true, 0)
	save(t, "card_ai", c, f, rgb{11, 16, 32})
}

func TestHours(t *testing.T) {
	now := time.Date(2026, 12, 29, 20, 30, 0, 0, time.Local)
	r := now.Add(100 * time.Hour)
	var l []Point
	for _, x := range []struct {
		ago  float64
		used float64
	}{{90, 1}, {5, 10}, {4.9, 12}, {0.5, 12}, {0.1, 13}} {
		l = addPoint(l, &Meter{Hours: 168, Used: x.used, Reset: r}, now.Add(-time.Duration(x.ago*float64(time.Hour))))
	}
	if len(l) != 4 {
		t.Error("old points stay", len(l))
	}
	h := hoursOf(l, now)
	if h[15] != 2 || h[20] != 1 || h[18] != 0 {
		t.Error(h)
	}
	if _, seen := h[17]; !seen {
		t.Error("an hour without use is known too", h)
	}
	if weekly([]Meter{{Hours: 5}}) != nil || weekly([]Meter{{Hours: 5}, {Hours: 168}}) == nil {
		t.Error("weekly")
	}
}

// The new parts together: many services, the animal, the NEW sign, see-through grounds, the versions.
func TestNew(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 40, 0, 0, time.Local)
	cat, _ := readPet(catText)
	const u = 1.75
	l := sample(now)
	l.Services = l.Services[:2]
	l.Pet = cat
	l.Hours = map[string]map[int]float64{"codex": {0: .5, 19: 1.6, 20: .2}, "claude": {3: .5, 9: 1, 10: 2}}
	l.News = newsOf(l, alertsOf(l.Services, nil, now))
	strip := func(name string, l Look, flat, card bool, room, seat float64, ex extra, beat int) (stripPlan, []Spot) {
		pl := planStrip(flat, u, 48*u, room*u, len(l.Services), len(l.Gauges), 0, ex)
		f := &fakeText{}
		c, spots, box := drawStrip(l, pl, f, card, false, seat)
		if pl.pet != (box.W > 0) {
			t.Error(name, "the animal's place", pl.pet, box)
		}
		if pl.pet {
			if box.X < 0 || box.Y < 0 || box.X+box.W > c.W || box.Y+box.H > c.H {
				t.Error(name, "outside", box, c.W, c.H)
			}
			cat.draw(c, box, beat)
		}
		for _, s := range spots {
			if s.X < -1 || s.Y < -1 || s.X+s.W > float64(c.W)+3 || s.Y+s.H > float64(c.H)+3 {
				t.Error(name, "a place outside", s, c.W, c.H)
			}
		}
		save(t, name, c, f, rgb{28, 33, 39})
		return pl, spots
	}
	if pl, sp := strip("n_tall", l, false, false, 215, .97, extra{true, true}, 5); !pl.pet || !pl.tells || pl.fresh || hit(sp, 40, pl.long-30) != "ver" || hit(sp, 40, pl.long-70) != "ver" || hit(sp, 10, 10) != "add" {
		t.Error("tall", pl, sp)
	}
	if pl, sp := strip("n_tall_new", l, false, false, 130, .97, extra{true, true}, 5); pl.pet || pl.tells || !pl.fresh || hit(sp, 40, 5) != "ver" {
		t.Error("without the animal the sign says it", pl, sp)
	}
	strip("n_tall_plain", l, false, false, 190, .97, extra{false, true}, 40)
	if pl, _ := strip("n_tall_tight", l, false, false, 130, .97, extra{false, true}, 0); pl.pet || pl.gauges != 3 {
		t.Error("the animal goes before the readings", pl)
	}
	if pl, sp := strip("n_flat", l, true, false, 500, .97, extra{true, true}, 9); !pl.tells || hit(sp, pl.long-20, 10) != "ver" || hit(sp, 10, 5) != "add" || hit(sp, 10, 42) != "refresh" || hit(sp, 10, 80) != "takeoff" {
		t.Error("flat", pl, sp)
	}
	// under the pointer the computer's readings have a button that puts them away
	for _, flat := range []bool{false, true} {
		pl := planStrip(flat, u, 48*u, 0, 2, 3, 0, extra{false, true})
		f := &fakeText{}
		c, calm, _ := drawStrip(l, pl, f, false, false, .97)
		_, spots, _ := drawStrip(l, pl, f, false, true, .97)
		if len(spots) != len(calm)+1 || spots[0].Do != "pc-" {
			t.Error("hover", flat, spots)
		}
		c, _, box := drawStrip(l, pl, f, false, true, .97)
		cat.draw(c, box, 5)
		save(t, fmt.Sprintf("n_hover_%v", flat), c, f, rgb{28, 33, 39})
	}
	for i, s := range seats {
		strip(fmt.Sprintf("n_glass%d", i), l, false, true, 0, s, extra{false, true}, 5)
	}
	want := 0.0
	card := func(name string, l Look, seat float64, beat int) {
		f := &fakeText{}
		c, spots, box := drawCard(l, f, u, seat, true, want)
		if (l.Pet != nil) != (box.W > 0) || box.Y+box.H > c.H {
			t.Error(name, box)
		} else if box.W > 0 {
			cat.draw(c, box, beat)
			if l.New != "" {
				cat.says(c, box, beat, balloons(l, f, u))
			}
		}
		for i, a := range spots {
			for _, b := range spots[:i] {
				if a.Do != b.Do && a.X+4 < b.X+b.W && b.X+4 < a.X+a.W && a.Y+10 < b.Y+b.H && b.Y+10 < a.Y+a.H {
					t.Error(name, "on top of each other", a, b)
				}
			}
		}
		save(t, name, c, f, rgb{60, 90, 120})
	}
	l.New = "1.6"
	card("n_card", l, .97, 30)
	card("n_card_far", l, .97, 100)
	l.New = ""
	for i, s := range seats {
		l.Say = fmt.Sprintf("투명도 %d%%", i*20)
		card(fmt.Sprintf("n_card%d", i), l, s, 30)
	}
	l.Say, l.Light = "", true
	card("n_card_light", l, .25, 100)
	l.Light = false
	all := l
	all.Services = newServices()
	for i, s := range all.Services {
		s.State, s.At, s.Meters = "ok", now, []Meter{{"주간", 168, float64(i*13 + 5), now.Add(60 * time.Hour)}}
	}
	all.Services[4].State, all.Services[4].Meters = "hand", nil
	card("n_all", all, .97, 0)
	three := all
	three.Services = all.Services[:5]
	card("n_five", three, .97, 0)
	strip("n_all_strip", all, false, false, 0, .97, extra{false, true}, 0)

	// without the computer's readings the cat stays, and pulled wider everything keeps its place
	bare := l
	bare.Gauges = nil
	card("n_nopc", bare, .97, 20)
	bare.New = "1.8"
	card("n_nopc_new", bare, .97, 60)
	want = 640
	card("n_wide", l, .97, 30)
	card("n_wide_five", three, .97, 30)
	card("n_wide_nopc", bare, .97, 90)
	if c, _, _ := drawCard(l, &fakeText{}, u, .97, true, 640); c.W != 1120 {
		t.Error("pulled to 640", c.W)
	}
	a, _, _ := drawCard(l, &fakeText{}, u, .97, true, 0)
	if c, _, _ := drawCard(l, &fakeText{}, u, .97, true, 50); c.W != a.W {
		t.Error("not narrower than it can be", c.W, a.W)
	}
	want = 0

	panel := func(name string, l Look, only string) []Spot {
		f := &fakeText{}
		c, sp := drawPanel(l, f, u, false, only)
		save(t, name, c, f, rgb{28, 33, 39})
		return sp
	}
	l.Tip = "takeoff"
	for _, s := range panel("n_one", l, "claude") {
		if s.Do != "takeoff" && s.Do != "refresh" && s.Do != "add" {
			t.Error(s)
		}
	}
	l.Tip, l.New = "", "1.6"
	l.Services = pick("codex", "claude", "perplexity", "cursor", "grok")
	l.Services[0].State, l.Services[0].At, l.Services[0].Meters = "ok", now, []Meter{{"주간", 168, 68, now.Add(63 * time.Hour)}}
	l.Services[1].State = "login"
	l.Services[2].State = "hand"
	l.Services[3].State, l.Services[3].At, l.Services[3].Meters = "ok", now.Add(-50*time.Hour), []Meter{{"Auto 월간", 730, 61, now.Add(300 * time.Hour)}, {"API 월간", 730, 34, time.Time{}}}
	l.Services[4].State = "missing"
	panel("n_everything", l, "")
	got := map[string]bool{}
	for _, s := range panel("n_hand", l, "perplexity") {
		got[s.Do] = true
	}
	for _, w := range []string{"paste:perplexity", "page:perplexity", "takeoff", "set:perplexity:0", "when:perplexity:0", "ver"} {
		if !got[w] {
			t.Error("the hand panel has no", w)
		}
	}
	l.New = ""
	panel("n_cursor", l, "cursor")
	l.Services = pick("claude", "codex")
	l.Services[0].State, l.Services[1].State = "missing", "missing"
	l.Services[1].Hand, l.Services[1].State = true, "hand"
	for only, want := range map[string]string{"claude": "hand:claude", "codex": "auto:codex", "": "hand:claude"} {
		found := false
		for _, s := range panel("n_noinstall_"+only, l, only) {
			found = found || s.Do == want
		}
		if !found {
			t.Error("no", want, "in", only)
		}
	}
	l.Services = pick("codex", "claude", "perplexity", "cursor", "grok")
	l.Services[4].State = "missing"
	panel("n_grok", l, "grok")
	panel("n_pc", l, "pc")

	list := joinEditions([]Edition{{Num: "1.6", Date: now, Notes: "도트 고양이\n버전 관리"}, {Num: "1.5", Date: now.AddDate(0, 0, -1)}}, []Edition{{Num: "1.7", Date: now.AddDate(0, 0, 3), URL: "x", Notes: "· 새 그림을 폴더에서 바로 고를 수 있습니다\n· 작업 표시줄이 두 줄일 때도 자리를 알아서 잡고, 링 크기를 직접 고를 수 있습니다"}, {Num: "1.6", URL: "y", Notes: "n"}})
	if len(list) != 3 || list[0].Num != "1.7" || list[0].Have || !list[1].Have || freshest(list, "1.6") != "1.7" || freshest(list, "1.7") != "" {
		t.Errorf("%+v", list)
	}
	for _, x := range [][2]string{{"n_ver", "1.7"}, {"n_ver_back", "1.5"}} {
		f := &fakeText{}
		c, sp := drawVersions(l, f, u, list, "1.6", x[1], checkedAt(now), 0, false)
		use := false
		for _, s := range sp {
			use = use || s.Do == "use:"+x[1]
		}
		if !use {
			t.Error(x, sp)
		}
		save(t, x[0], c, f, rgb{28, 33, 39})
	}
}

func TestReleases(t *testing.T) {
	defer func(s string) { assetEnd = s }(assetEnd)
	assetEnd = "-mac.zip" // each system takes its own file
	two := `[{"tag_name":"v2.0","assets":[{"name":"TokenCat.exe","browser_download_url":"https://github.com/me/x/releases/download/v2.0/TokenCat.exe","digest":"sha256:` + strings.Repeat("cd", 32) + `"},{"name":"TokenCat-mac.zip","browser_download_url":"https://github.com/me/x/releases/download/v2.0/TokenCat-mac.zip","digest":"sha256:` + strings.Repeat("ab", 32) + `"}]}]`
	if l, err := readReleases([]byte(two), "me/x"); err != nil || len(l) != 1 || !strings.HasSuffix(l[0].URL, "TokenCat-mac.zip") || l[0].Digest != strings.Repeat("ab", 32) {
		t.Error("the Mac's file", l, err)
	}
	assetEnd = ".exe"
	d := strings.Repeat("ab", 32)
	in := `[{"tag_name":"v1.10","body":"## 바뀐 것\r\n- **하나**\n* 둘\n\nFull Changelog: x","published_at":"2027-01-02T03:04:05Z","assets":[{"name":"notes.txt","browser_download_url":"https://github.com/me/x/releases/download/v1.10/notes.txt"},{"name":"TokenCat.exe","browser_download_url":"https://github.com/me/x/releases/download/v1.10/TokenCat.exe","digest":"sha256:` + d + `","size":7}]},
	{"tag_name":"v1.9","assets":[{"name":"TokenCat.exe","browser_download_url":"https://github.com/me/x/releases/download/v1.9/TokenCat.exe","digest":null}]},
	{"tag_name":"v1.8","assets":[{"name":"TokenCat.exe","browser_download_url":"https://evil.example/TokenCat.exe","digest":"sha256:` + d + `"}]},
	{"tag_name":"v2.0","draft":true},{"tag_name":"v2.1","prerelease":true},{"tag_name":"nightly"}]`
	l, err := readReleases([]byte(in), "me/x")
	if err != nil || len(l) != 3 || l[0].Num != "1.10" || l[0].Digest != d || l[0].Notes != "바뀐 것\n· 하나\n· 둘" || l[1].URL != "" || l[2].URL != "" {
		t.Errorf("%+v %v", l, err)
	}
	if j := joinEditions(nil, l); len(j) != 1 {
		t.Error("only what can be checked is offered", j)
	}
	if _, err := readReleases([]byte(`{"message":"Not Found"}`), "me/x"); err == nil {
		t.Error("not a list")
	}
	if !newer("1.10", "1.9") || newer("1.5", "1.5") || !newer("1.5.1", "1.5") || newer("1.4", "1.5") {
		t.Error("order")
	}
}
