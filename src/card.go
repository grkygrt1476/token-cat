package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// The small window, drawn to the measures of the widget it is a sister of: a bar with buttons, a ring for each subscription,
// one line of news, the hours of today, and the computer's own graphs on the right.

const (
	cardBar  = 30.0
	cardPC   = 172.0
	cardMost = 900.0 // as wide as it can be pulled
	ringCell = 98.0
)

var hairDark, hairLight = rgb{0x2C, 0x35, 0x41}, rgb{0xDD, 0xE2, 0xEA}

func (l Look) hair() rgb {
	if l.Light {
		return hairLight
	}
	return hairDark
}

// mix gives a colour part of the way from one to another.
func mix(from, to rgb, part float64) rgb {
	var c rgb
	for i := range c {
		c[i] = uint8(float64(from[i])*(1-part) + float64(to[i])*part + .5)
	}
	return c
}

// arcs is the outline of part of a circle, from one angle to another, clockwise from the top.
func (p pen) curve(cx, cy, r, from, to, t float64, col rgb, a float64) {
	n := int(math.Ceil((to-from)*r*p.k/2)) + 2
	px, py := 0.0, 0.0
	// one mask for the whole stroke, so that the pieces do not show where they meet
	m := &Canvas{p.c.W, p.c.H, nil}
	x0, y0, x1, y1 := int((cx-r-t)*p.k)-2, int((cy-r-t)*p.k)-2, int((cx+r+t)*p.k)+2, int((cy+r+t)*p.k)+2
	w := x1 - x0 + 1
	best := make([]float64, w*(y1-y0+1))
	for i := 0; i <= n; i++ {
		g := from + (to-from)*float64(i)/float64(n)
		x, y := (cx+r*math.Sin(g))*p.k, (cy-r*math.Cos(g))*p.k
		if i > 0 {
			strokeMask(best, w, x0, y0, y1, px, py, x, y, t*p.k)
		}
		px, py = x, y
	}
	for i, v := range best {
		if v > 0 {
			p.c.blend(x0+i%w, y0+i/w, col, a*v)
		}
	}
	_ = m
}

func strokeMask(best []float64, w, x0, y0, y1 int, ax, ay, bx, by, t float64) {
	dx, dy := bx-ax, by-ay
	n := math.Max(dx*dx+dy*dy, 1e-9)
	for py := max(y0, int(math.Min(ay, by)-t)-1); py <= min(y1, int(math.Max(ay, by)+t)+1); py++ {
		for px := max(x0, int(math.Min(ax, bx)-t)-1); px <= min(x0+w-1, int(math.Max(ax, bx)+t)+1); px++ {
			x, y := float64(px)+.5, float64(py)+.5
			k := clamp(((x-ax)*dx+(y-ay)*dy)/n, 0, 1)
			v := clamp(.5+t/2-math.Hypot(x-ax-k*dx, y-ay-k*dy), 0, 1)
			if i := (py-y0)*w + px - x0; v > best[i] {
				best[i] = v
			}
		}
	}
}

// path draws joined strokes through points given in units, as one shape.
func (p pen) path(t float64, col rgb, a float64, pts ...[2]float64) {
	lx, ly, hx, hy := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, q := range pts {
		lx, ly, hx, hy = math.Min(lx, q[0]), math.Min(ly, q[1]), math.Max(hx, q[0]), math.Max(hy, q[1])
	}
	x0, y0, x1, y1 := int((lx-t)*p.k)-2, int((ly-t)*p.k)-2, int((hx+t)*p.k)+2, int((hy+t)*p.k)+2
	w := x1 - x0 + 1
	best := make([]float64, w*(y1-y0+1))
	for i := 1; i < len(pts); i++ {
		strokeMask(best, w, x0, y0, y1, pts[i-1][0]*p.k, pts[i-1][1]*p.k, pts[i][0]*p.k, pts[i][1]*p.k, t*p.k)
	}
	for i, v := range best {
		if v > 0 {
			p.c.blend(x0+i%w, y0+i/w, col, a*v)
		}
	}
}

// icon draws one of the bar's signs, 14 units large, around a middle point.
func (p pen) icon(name string, x, y float64, col rgb, a float64) {
	const t = 1.35
	at := func(q ...float64) (out [][2]float64) {
		for i := 0; i+1 < len(q); i += 2 {
			out = append(out, [2]float64{x + (q[i]-8)*.875, y + (q[i+1]-8)*.875})
		}
		return
	}
	switch name {
	case "hide":
		p.path(t, col, a, at(3.5, 8, 12.5, 8)...)
	case "pin": // a drawing pin
		p.path(t, col, a, at(5.4, 2.6, 10.6, 2.6)...)
		p.path(t, col, a, at(6.3, 2.8, 6.3, 6.8, 4, 9.6, 12, 9.6, 9.7, 6.8, 9.7, 2.8)...)
		p.path(t, col, a, at(8, 9.8, 8, 13.8)...)
	case "dock":
		p.path(t, col, a, at(10.5, 2.5, 13.5, 2.5, 13.5, 13.5, 10.5, 13.5, 10.5, 2.5)...)
		p.path(t, col, a, at(2, 8, 7.5, 8)...)
		p.path(t, col, a, at(5.2, 5.6, 7.6, 8, 5.2, 10.4)...)
	case "all":
		p.path(t, col, a, at(9.5, 3, 13, 3, 13, 6.5)...)
		p.path(t, col, a, at(13, 3, 9.2, 6.8)...)
		p.path(t, col, a, at(6.5, 13, 3, 13, 3, 9.5)...)
		p.path(t, col, a, at(3, 13, 6.8, 9.2)...)
	case "pc": // a screen on its foot
		p.path(t, col, a, at(2.6, 3.4, 13.4, 3.4, 13.4, 10.8, 2.6, 10.8, 2.6, 3.4)...)
		p.path(t, col, a, at(8, 10.8, 8, 13.2)...)
		p.path(t, col, a, at(5.4, 13.4, 10.6, 13.4)...)
	case "theme":
		p.curve(x, y, 4.8, 0, 2*math.Pi, t, col, a)
		for i := 0.0; i < 4.6; i += .5 { // the filled half
			h := math.Sqrt(4.8*4.8 - i*i)
			p.path(.9, col, a*.55, [2]float64{x + i, y - h}, [2]float64{x + i, y + h})
		}
	case "fade":
		p.curve(x, y+1.6, 3.7, math.Pi/2-.35, 3*math.Pi/2+.35, t, col, a)
		p.path(t, col, a, at(12, 8.6, 8, 2.4, 4, 8.6)...)
	case "float":
		p.path(t, col, a, at(9, 3, 13, 3, 13, 7)...)
		p.path(t, col, a, at(13, 3, 7.6, 8.4)...)
		p.path(t, col, a, at(6.2, 4.6, 3, 4.6, 3, 13, 11.4, 13, 11.4, 9.8)...)
	case "page": // a globe
		p.curve(x, y, 5, 0, 2*math.Pi, t, col, a)
		p.path(t*.9, col, a, at(2.4, 8, 13.6, 8)...)
		p.path(t*.9, col, a, at(8, 2.4, 6, 5, 5.5, 8, 6, 11, 8, 13.6)...)
		p.path(t*.9, col, a, at(8, 2.4, 10, 5, 10.5, 8, 10, 11, 8, 13.6)...)
	case "paste": // a clipboard with an arrow into it
		p.path(t, col, a, at(5.6, 3.6, 3.4, 3.6, 3.4, 13.8, 12.6, 13.8, 12.6, 3.6, 10.4, 3.6)...)
		p.path(t*1.5, col, a, at(6.2, 3.2, 9.8, 3.2)...)
		p.path(t, col, a, at(8, 6, 8, 11)...)
		p.path(t, col, a, at(6, 9.2, 8, 11.2, 10, 9.2)...)
	case "name": // a pencil
		p.path(t, col, a, at(3, 13, 3.8, 9.8, 10.8, 2.8, 13.2, 5.2, 6.2, 12.2, 3, 13)...)
	case "add":
		p.path(t, col, a, at(8, 3.2, 8, 12.8)...)
		p.path(t, col, a, at(3.2, 8, 12.8, 8)...)
	case "menu":
		p.curve(x, y, 3.3, 0, 2*math.Pi, t, col, a)
		p.curve(x, y, 1.1, 0, 2*math.Pi, 1.1, col, a)
		for i := 0; i < 8; i++ {
			g := float64(i) * math.Pi / 4
			p.path(1.7, col, a, [2]float64{x + 4.3*math.Sin(g), y - 4.3*math.Cos(g)}, [2]float64{x + 5.3*math.Sin(g), y - 5.3*math.Cos(g)})
		}
	}
}

// roundArrow is the sign that checks everything anew; turn is how far round it has gone while it does.
func roundArrow(p pen, x, y float64, col rgb, a, turn float64) {
	const t = 1.35
	p.curve(x, y, 4.3, 1.5+turn, 7+turn, t, col, a)
	var tip [][2]float64
	for _, q := range [][2]float64{{4.4, -4.7}, {4.4, -2.1}, {1.8, -2.1}} {
		tip = append(tip, [2]float64{x + q[0]*math.Cos(turn) - q[1]*math.Sin(turn), y + q[0]*math.Sin(turn) + q[1]*math.Cos(turn)})
	}
	p.path(t, col, a, tip...)
}

// lamp is the round mark of a warning.
func (p pen) lamp(x, y, d float64, col rgb, sign string) {
	p.c.box((x-d/2)*p.k, (y-d/2)*p.k, d*p.k, d*p.k, d*p.k/2, col, 1)
	white := rgb{255, 255, 255}
	if sign == "!" {
		p.path(1.5, white, 1, [2]float64{x, y - d*.24}, [2]float64{x, y + d*.04})
		p.path(1.6, white, 1, [2]float64{x, y + d*.24}, [2]float64{x, y + d*.245})
		return
	}
	p.path(1.4, white, 1, [2]float64{x - d*.2, y + d*.01}, [2]float64{x - d*.04, y + d*.17}, [2]float64{x + d*.22, y - d*.16})
}

// bigRing is a subscription's gauge: the longest limit outside, the shortest inside, up to three.
func bigRing(p pen, l Look, s *Service, cx, cy float64) {
	const f = 54.0 / 60
	set := append([]Meter(nil), s.Meters...)
	sort.SliceStable(set, func(i, j int) bool { return set[i].Hours > set[j].Hours })
	if len(set) > 3 {
		set = set[:3]
	}
	radii, w := []float64{25, 17}, 5.5
	if len(set) > 2 {
		radii, w = []float64{25.5, 19, 12.5}, 4.6
	}
	lead := s.lead(l.Now)
	for i := range radii {
		if i > 0 && i >= len(set) {
			break
		}
		dim := 1.0
		if lead != nil && len(set) > 1 && set[i].Label != lead.Label {
			dim = .42
		}
		p.c.arc(cx*p.k, cy*p.k, radii[i]*f*p.k, w*f*p.k, 1, s.Color, .27*dim)
		if i < len(set) && set[i].running(l.Now) && s.State != "missing" {
			p.c.arc(cx*p.k, cy*p.k, radii[i]*f*p.k, w*f*p.k, clamp(set[i].Used/100, 0, 1), s.Color, dim)
		}
	}
	word, size := "–", 14.0
	if lead != nil {
		word = fmt.Sprintf("%.0f", lead.Used)
	} else if s.State == "" || s.State == "reading" {
		word = "…"
	}
	if len(set) > 2 {
		size = 10.5
	} else if len(word) > 2 && lead != nil {
		size = 12
	}
	p.text(word, cx*p.k, cy*p.k, size*p.k, true, l.ink(), 1, 1)
}

func ringNote(s *Service, now time.Time) string {
	switch s.State {
	case "missing":
		return "연결 필요"
	case "login":
		return "로그인 필요"
	case "connecting":
		return "로그인 중"
	case "error":
		return "불러오기 실패"
	case "hand":
		return "입력 필요"
	}
	if m := s.lead(now); m != nil && !m.Reset.IsZero() {
		return fmt.Sprintf(tr("%s 리셋"), until(m.Reset, now))
	}
	if s.Hand {
		return "직접 입력"
	}
	if s.State == "ok" {
		return "새로고침 중"
	}
	return "불러오는 중"
}

// News is one line under the rings.
type News struct {
	Who, Text, Key string
	Kind           int // 0 calm, 1 warning, 2 bad
}

// newsOf lists the warnings, worst first, or, when there are none, the reset that comes next.
func newsOf(l Look, alerts []Alert) []News {
	var out []News
	for _, bad := range []bool{true, false} {
		for _, a := range alerts {
			if a.Bad == bad {
				k := 1
				if bad {
					k = 2
				}
				out = append(out, News{a.Who, a.Short, a.Key, k})
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	var best *Meter
	var of *Service
	for _, s := range l.Services {
		for i := range s.Meters {
			if m := &s.Meters[i]; m.Reset.After(l.Now) && (best == nil || m.Reset.Before(best.Reset)) {
				best, of = m, s
			}
		}
	}
	if best == nil {
		return []News{{Who: tr("표시할 데이터가 없습니다")}}
	}
	return []News{{whose(of, best.Label), fmt.Sprintf(tr("%s 리셋 · %s"), until(best.Reset, l.Now), clock(best.Reset)), of.Key, 0}}
}

// cardGrid says how many rings stand side by side, and how wide their part is.
func cardGrid(services int) (cols int, wide float64) {
	if cols = services; cols > 4 {
		cols = (cols + 1) / 2
	}
	if cols > 3 {
		return cols, 312 + plusW
	}
	least := 240.0
	if inEnglish.Load() { // its words are longer
		least = 272
	}
	return cols, clamp(float64(cols)*74+92, least, 278) + plusW
}

const (
	plusW   = 16.0 // the add button's own place, right of the rings
	cardPet = 38.0 // how high the animal can be in the small window
)

// account is the line under a ring: the plan and the name before the @, together and apart.
func account(s *Service) (one, plan, name string) {
	if s.State != "ok" {
		return
	}
	plan = s.Plan
	name, _, _ = strings.Cut(s.Account, "@")
	switch {
	case plan == "":
		one = name
	case name == "":
		one = plan
	default:
		one = plan + " · " + name
	}
	return
}

// drawCard draws the small window. seat is how solid its ground is, from 0 to 1.
// want is the width the person has pulled it to, in units; it is never narrower than what it holds.
func drawCard(l Look, t Texter, u, seat float64, docks bool, want float64) (*Canvas, []Spot, Box) {
	n := len(l.Services)
	cols, left := cardGrid(n)
	if n == 0 {
		left = 0
	}
	right := 0.0
	if len(l.Gauges) > 0 {
		right = cardPC
	}
	least := 266.0 // the bar's buttons stand side by side
	if docks {
		least += 23 // the pin
	}
	fresh := l.New != "" && l.Pet == nil // otherwise the pet says it
	if fresh {
		least += 34
	}
	if more := math.Max(least, math.Min(want, cardMost)) - left - right; more > 0 {
		switch {
		case left > 0 && right > 0:
			left, right = left+more*.6, right+more*.4
		case left > 0:
			left += more
		default:
			right += more
		}
	}
	if n > 4 && int((left-22-plusW)/66) >= n { // room for all in one row
		cols = n
	}
	var timed []*Service // those whose hours are known
	for _, s := range l.Services {
		if !s.Hand {
			timed = append(timed, s)
		}
	}
	rows := (n + cols - 1) / max(1, cols)
	cellW, ringH, who := 0.0, ringCell, 0 // who: how many lines the accounts take
	if n > 0 {
		cellW = (left - 22 - plusW) / float64(cols)
		for _, s := range l.Services {
			if one, plan, name := account(s); one != "" {
				who = max(who, 1)
				if !l.NoWho && plan != "" && name != "" && t.Width(one, 10*u, false) > (cellW-3)*u {
					who = 2
				}
			}
		}
		ringH += float64(who) * 14
	}
	bodyH := 8 + ringH*float64(rows) + 8 + 22 + 8
	if len(timed) > 0 {
		bodyH += 8 + float64(len(timed))*9 + 14 + 6
	}
	var pet Box
	if l.Pet != nil && right == 0 { // without the readings it lives under the rings
		bodyH += 42
	}
	pcH, each, hill := 0.0, 57.0, 26.0
	if len(l.Gauges) > 0 {
		if l.Pet != nil && len(l.Gauges) > 2 { // as high as the left side leaves room for
			each = clamp((bodyH-11-40)/float64(len(l.Gauges)), 48, 57)
			hill = math.Min(26, each-30)
		}
		if pcH = 10 + float64(len(l.Gauges))*each - 9 + 10; l.Pet != nil {
			pcH += 40
		}
	}
	wide, high := left+right, cardBar+math.Max(bodyH, pcH)
	if n == 0 {
		high = cardBar + pcH
	}
	c := newCanvas(int(math.Ceil(wide*u)), int(math.Ceil(high*u)))
	p := pen{c, t, u}
	W, H := float64(c.W), float64(c.H)
	ink, soft := l.ink(), mix(l.ink(), l.card(), .36)
	put := func(s string, x, y, size float64, bold bool, col rgb, a float64, align int) {
		p.text(s, x*u, y*u, size*u, bold, col, a, align)
	}
	var spots []Spot
	spot := func(x, y, w, h float64, do string) { spots = append(spots, Spot{x * u, y * u, w * u, h * u, do}) }

	hair, hairA := l.hair(), 1.0
	ground := c
	if seat < .9 { // what is drawn goes on a sheet of its own, and is laid on the see-through ground at the end
		ground.box(0, 0, W, H, 12*u, l.card(), math.Max(.02, seat))
		ground.edge(0, 0, W, H, 12*u, math.Max(1, u), ink, .05+.1*seat)
		c = newCanvas(ground.W, ground.H)
		words := newCanvas(ground.W, ground.H)
		t = twice{t, words}
		p.c, p.t, soft = c, t, mix(ink, l.card(), .16)
		hair, hairA = ink, .05+.1*seat
		defer func() { glass(ground, c, words, l.card(), seat, u) }()
	} else {
		c.box(0, 0, W, H, 12*u, l.card(), seat)
	}
	// the bar: its own tint, square at the foot
	bar := newCanvas(c.W, int(cardBar*u)+int(14*u))
	bar.box(0, 0, W, float64(bar.H), 12*u, ink, .06*clamp(seat*2, .15, 1))
	for i := 0; i < int(cardBar*u)*c.W; i++ {
		if a := bar.Pix[i*4+3]; a > 0 {
			c.blend(i%c.W, i/c.W, ink, float64(a)/255)
		}
	}
	if seat >= .9 {
		c.edge(0, 0, W, H, 12*u, math.Max(1, u), ink, .13)
	}
	c.box(u, cardBar*u, W-2*u, math.Max(1, u), 0, hair, hairA)
	for i := 0; i < 6; i++ { // the grip
		c.box((13+float64(i%3)*4.6)*u, (12+float64(i/3)*4.6)*u, 2*u, 2*u, u, soft, .8)
	}
	x := wide - 16
	for _, name := range []string{"menu", "", "fade", "theme", "pc", "", "all", "dock", "pin", "hide"} {
		if name == "" {
			c.box((x+5)*u, 9*u, math.Max(1, u), 13*u, 0, hair, hairA)
			x -= 7
			continue
		}
		if (name == "dock" || name == "pin") && !docks {
			continue
		}
		a := .82
		if name == "pc" && len(l.Gauges) == 0 {
			a = .4
		}
		do := map[string]string{"dock": "takeoff", "all": "s:", "pc": "pc?"}[name]
		if do == "" {
			do = name
		}
		if name == "pin" && l.Loose {
			a = .4
		} else if name == "pin" { // held: it looks pressed
			c.box((x-11)*u, 4*u, 22*u, 22*u, 6*u, ink, .12)
		}
		if l.Tip == do {
			c.box((x-11)*u, 4*u, 22*u, 22*u, 6*u, ink, .12)
			a = 1
		}
		p.sign(func(p pen) { p.icon(name, x, 15.5, mix(ink, l.card(), .2), a) })
		spot(x-12, 2, 24, 27, do)
		x -= 23
	}
	if left > 0 || n == 0 {
		var last time.Time
		for _, s := range l.Services {
			if s.At.After(last) {
				last = s.At
			}
		}
		at := 32.0
		if n == 0 {
			at = 56 // the add button stands first
		}
		if fresh {
			newSign(p, at*u, 9*u, 28*u, 13*u)
			spot(at-4, 2, 36, 27, "ver")
			at += 34
		}
		// when it was checked, and beside it the arrow that checks again; it keeps its place while other words show
		room := x + 8 - at - 22
		word := ""
		if n > 0 {
			word = fitting(t, checked(last, l.Now, false, l.Busy), 10*u, room*u)
		}
		slot := t.Width(word, 10*u, false) / u
		if tip := tipOf(l, l.Tip); tip != "" && l.Tip != "refresh" {
			word = tr(tip)
		}
		if l.Say != "" {
			word = l.Say
		}
		if n > 0 {
			ax, a := at+slot+11, .82
			if slot == 0 {
				ax = at + 6
			}
			if l.Tip == "refresh" {
				c.box((ax-10)*u, 5.5*u, 20*u, 20*u, 6*u, ink, .12)
				a = 1
			}
			p.sign(func(p pen) { roundArrow(p, ax, 15.5, mix(ink, l.card(), .2), a, l.Spin) })
			if spot(ax-11, 2, 22, 27, "refresh"); t.Width(word, 10*u, false)/u > slot { // longer than the time: after the arrow
				at = ax + 14
			}
		}
		if at+t.Width(word, 10*u, false)/u < x+8 {
			put(word, at, 15.5, 10, false, soft, 1, 0)
		}
	}
	y := cardBar + 8
	petDo := "pet"
	if l.New != "" {
		petDo = "ver"
	}
	add := func(x, y float64) {
		a := .07
		if l.Tip == "add" {
			a = .2
		}
		c.box((x-8.5)*u, (y-8.5)*u, 17*u, 17*u, 8.5*u, ink, a)
		p.sign(func(p pen) { p.icon("add", x, y, mix(ink, l.card(), .2), .9) })
		spot(x-9, y-14, 22, 28, "add")
	}
	if n == 0 {
		add(40, 15.5)
	} else {
		add(left-18, y+32)
		cell := cellW
		for i, s := range l.Services {
			if i > 0 && i%cols == 0 {
				y += ringH
			}
			cx := 11 + cell*(float64(i%cols)+.5)
			if last := n - n%cols; i >= last { // a last row that is not full stands in the middle
				cx += cell * float64(cols-n%cols) / 2
			}
			bigRing(p, l, s, cx, y+32)
			put(fitText(t, s.full(), 11.5*u, (cell-2)*u), cx, y+69, 11.5, true, ink, 1, 1)
			put(fitText(t, tr(ringNote(s, l.Now)), 10.5*u, (cell-2)*u), cx, y+86, 10.5, false, soft, 1, 1)
			if k := l.Marks[s.Key]; k > 0 {
				p.lamp(cx+23, y+9, 14, []rgb{green, amber, red}[k], "!")
			}
			spot(cx-cell/2, y, cell, ringCell, "s:"+s.Key)
			if one, plan, name := account(s); one != "" && l.NoWho {
				a := .16
				if l.Tip == "who" {
					a = .3
				}
				w := math.Min(cell-16, 54)
				c.box((cx-w/2)*u, (y+ringCell+1.5)*u, w*u, 5*u, 2.5*u, ink, a)
				spot(cx-cell/2, y+ringCell, cell, 14, "who")
			} else if one != "" {
				if who == 1 {
					put(one, cx, y+ringCell+3, 10, false, soft, .95, 1)
				} else {
					if plan == "" {
						plan, name = name, ""
					}
					put(plan, cx, y+ringCell+3, 10, false, soft, .95, 1)
					put(fitText(t, name, 10*u, (cell-3)*u), cx, y+ringCell+17, 10, false, soft, .95, 1)
				}
			}
		}
		if who > 0 && !l.NoWho {
			top := y - ringH*float64(rows-1) + ringCell + 3 + 7*float64(who-1)
			coverSign(p, l, left-18, top, l.Tip == "who")
			spot(left-27, top-9, 22, 18, "who")
		}
		y += ringH + 8
		if len(l.News) > 0 {
			nw := l.News[l.Turn%len(l.News)]
			c.box(11*u, y*u, (left-22)*u, 22*u, 7*u, ink, .065)
			p.lamp(25, y+11, 13, []rgb{green, amber, red}[nw.Kind], []string{"ok", "!", "!"}[nw.Kind])
			end := left - 17
			if len(l.News) > 1 {
				put(fmt.Sprintf("%d/%d", l.Turn%len(l.News)+1, len(l.News)), end, y+11, 9.5, false, soft, 1, 2)
				end -= 24
			}
			w := t.Width(nw.Who, 11.5*u, true) / u
			put(nw.Who, 37, y+11, 11.5, true, ink, 1, 0)
			put(fitText(t, nw.Text, 11.5*u, (end-37-w-5)*u), 37+w+5, y+11, 11.5, false, ink, .92, 0)
			if nw.Key != "" {
				spot(11, y, left-22, 22, "s:"+nw.Key)
			}
		}
		y += 22 + 8
		if len(timed) > 0 {
			c.box(11*u, y*u, (left-22)*u, math.Max(1, u), 0, hair, hairA)
		}
		y += 8
		step := (left - 22) / 24
		read, readX, readY := "", 0.0, 0.0 // the hour under the pointer, in words
		hour := l.Now.Local().Hour()
		for _, s := range timed {
			use := l.Hours[s.Key]
			for h := 0; h < 24; h++ {
				col, a := ink, .09
				v, ok := use[h]
				switch {
				case h > hour || !ok:
					a = .04
				case v >= 1.5:
					col, a = s.Color, 1
				case v >= .8:
					col, a = s.Color, .8
				case v >= .4:
					col, a = s.Color, .62
				case v >= .05:
					col, a = s.Color, .45
				}
				x := 11 + step*float64(h)
				c.box(x*u, y*u, (step-1.8)*u, 7*u, 2*u, col, a)
				if h <= hour {
					spot(x-.9, y-1, step, 9, fmt.Sprintf("h:%s:%d", s.Key, h))
				}
				if do := fmt.Sprintf("h:%s:%d", s.Key, h); l.Tip == do {
					c.edge((x-1)*u, (y-1)*u, (step+.2)*u, 9*u, 3*u, math.Max(1, 1.2*u), ink, .9)
					read, readX, readY = hourLine(s, h, use), x+(step-1.8)/2, y
				}
			}
			y += 9
		}
		if l.Pet != nil && right == 0 {
			floor := high - 8
			pet = Box{int(14 * u), int((floor - cardPet) * u), int((wide - 28) * u), int(cardPet * u)}
			spot(0, floor-cardPet-2, wide, cardPet+10, petDo)
		}
		for _, h := range []int{6, 12, 18, 24} {
			if len(timed) == 0 {
				break
			}
			align := 1
			if h == 24 { // it ends with the row
				align = 2
			}
			put(fmt.Sprintf("%02d", h), 11+step*float64(h)-.9, y+7, 9, false, soft, 1, align)
		}
		if read != "" {
			w := t.Width(read, 10.5*u, true)/u + 16
			x := clamp(readX-w/2, 6, math.Max(6, left-w-6))
			c.box(x*u, (readY-24)*u, w*u, 20*u, 6*u, ink, 1)
			put(read, x+8, readY-14, 10.5, true, l.card(), 1, 0)
		}
	}
	if len(l.Gauges) > 0 {
		if left > 0 {
			c.box(left*u, cardBar*u, math.Max(1, u), H-cardBar*u-u, 0, hair, hairA)
		}
		y := cardBar + 10
		for _, g := range l.Gauges {
			graph(p, l, g, left+12, y, wide-left-24, hill, soft)
			y += each
		}
		spot(left, cardBar, wide-left, y-cardBar-8, "pc")
		if l.Pet != nil {
			y = math.Min(high-8, y+cardPet)
			pet = Box{int((left + 12) * u), int((y - cardPet) * u), int((wide - left - 24) * u), int(cardPet * u)}
			spot(left, y-cardPet-2, wide-left, cardPet+10, petDo)
		}
	}
	return ground, spots, pet
}

// graph is one of the computer's readings: name, note, number, and the last minutes as a line.
func graph(p pen, l Look, g Gauge, x, y, w, high float64, soft rgb) {
	u := p.k
	ink, col := l.ink(), rgb{0x7C, 0xA6, 0xFF}
	if l.Light {
		col = rgb{0x3B, 0x6F, 0xE0}
	}
	word := "–"
	if g.Val >= 0 {
		word = fmt.Sprintf("%.0f%%", g.Val)
		if g.Val >= 90 {
			col = red
		}
	}
	p.text(g.Name, x*u, (y+8)*u, 12*u, true, ink, 1, 0)
	nx := x + p.t.Width(g.Name, 12*u, true)/u + 6
	ww := p.t.Width(word, 13*u, true) / u
	if g.Note != "" && g.Name != "CPU" {
		p.text(fitText(p.t, g.Note, 10.5*u, (x+w-ww-6-nx)*u), nx*u, (y+8.5)*u, 10.5*u, false, soft, 1, 0)
	}
	p.text(word, (x+w)*u, (y+8)*u, 13*u, true, ink, 1, 2)
	top := y + 18
	p.c.box(x*u, top*u, w*u, high*u, 4*u, ink, .07)
	if len(g.Hist) < 2 {
		return
	}
	const many = 60
	h := g.Hist
	if len(h) > many {
		h = h[len(h)-many:]
	}
	step := w / float64(many-1)
	pts := make([][2]float64, len(h))
	for i, v := range h {
		pts[i] = [2]float64{x + w - step*float64(len(h)-1-i), top + high - 2 - clamp(v, 0, 100)/100*(high-4)}
	}
	// the ground under the line, cut to the box's own corners
	m := newCanvas(int((w+2)*u), int((high+2)*u))
	m.box(0, 0, w*u, high*u, 4*u, col, 1)
	for px := 0; px < m.W; px++ {
		fx := x + (float64(px)+.5)/u
		i := sort.Search(len(pts), func(i int) bool { return pts[i][0] >= fx })
		if i == 0 || i >= len(pts) {
			continue
		}
		a, b := pts[i-1], pts[i]
		ly := a[1] + (b[1]-a[1])*(fx-a[0])/math.Max(b[0]-a[0], 1e-6)
		for py := max(0, int((ly-top)*u)); py < m.H; py++ {
			if q := m.Pix[(py*m.W+px)*4+3]; q > 0 {
				p.c.blend(int(x*u)+px, int(top*u)+py, col, .27*float64(q)/255)
			}
		}
	}
	p.path(1.5, col, 1, pts...)
}

// fitText shortens words that would run over.
func fitText(t Texter, s string, px, room float64) string {
	if t.Width(s, px, false) <= room {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if q := string(r) + "…"; t.Width(q, px, false) <= room {
			return q
		}
	}
	return ""
}

/* ---------- the hours of today ---------- */

// hourLine says what one square of the hours stands for.
func hourLine(s *Service, h int, use map[int]float64) string {
	what := "데이터 없음"
	if v, ok := use[h]; ok {
		if what = "사용 없음"; v >= .05 {
			what = fmt.Sprintf(tr("주간 한도 %.1f%%"), v)
		}
	}
	return fmt.Sprintf("%s %02d:00–%02d:00 · %s", s.full(), h, h+1, tr(what))
}

// Point is one reading of a subscription's weekly limit, kept to learn what was used when.
type Point struct {
	T     int64   `json:"t"`
	Used  float64 `json:"u"`
	Reset int64   `json:"r"`
}

func weekly(ms []Meter) *Meter {
	for i := range ms {
		if h := ms[i].Hours; h >= 144 && h <= 192 {
			return &ms[i]
		}
	}
	return nil
}

// addPoint keeps a reading, and forgets what is older than three days.
func addPoint(list []Point, m *Meter, now time.Time) []Point {
	if m == nil || m.Reset.IsZero() {
		return list
	}
	list = append(list, Point{now.Unix(), m.Used, m.Reset.Round(30 * time.Minute).Unix()})
	for len(list) > 0 && now.Unix()-list[0].T > 3*86400 {
		list = list[1:]
	}
	return list
}

// hoursOf spreads each rise of the weekly limit over the hours it happened in, for today.
func hoursOf(list []Point, now time.Time) map[int]float64 {
	out := map[int]float64{}
	n := now.Local()
	day := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.Local).Unix()
	for i := 1; i < len(list); i++ {
		a, b := list[i-1], list[i]
		gap := b.T - a.T
		if gap <= 0 || gap > 36*3600 {
			continue
		}
		rise := -1.0
		if b.Reset == a.Reset && b.Used >= a.Used {
			rise = b.Used - a.Used
		} else if b.Reset > a.Reset && a.Reset <= b.T {
			rise = b.Used
		}
		if rise < 0 {
			continue
		}
		hours := clampInt(int(math.Ceil(float64(gap)/3600)), 1, 24)
		for k := 0; k < hours; k++ {
			if t := b.T - int64(k)*3600; t >= day {
				out[int((t-day)/3600)] += rise / float64(hours)
			}
		}
	}
	return out
}
