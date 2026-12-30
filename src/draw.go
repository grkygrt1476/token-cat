package main

import (
	"fmt"
	"math"
	"time"
)

// Canvas is a picture with premultiplied blue, green, red, alpha bytes: what a see-through window takes.
type Canvas struct {
	W, H int
	Pix  []uint8
}

type rgb = [3]uint8

func newCanvas(w, h int) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Canvas{w, h, make([]uint8, w*h*4)}
}

func (c *Canvas) blend(x, y int, col rgb, a float64) {
	if a <= 0 || x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	if a > 1 {
		a = 1
	}
	p := c.Pix[(y*c.W+x)*4:]
	for i, v := range [4]float64{float64(col[2]), float64(col[1]), float64(col[0]), 255} {
		p[i] = uint8(math.Min(255, v*a+float64(p[i])*(1-a)+0.5))
	}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func (c *Canvas) box(x, y, w, h, r float64, col rgb, a float64) {
	r = math.Min(r, math.Min(w, h)/2)
	cx, cy := x+w/2, y+h/2
	for py := int(y) - 1; py <= int(y+h)+1; py++ {
		for px := int(x) - 1; px <= int(x+w)+1; px++ {
			dx, dy := math.Abs(float64(px)+.5-cx)-(w/2-r), math.Abs(float64(py)+.5-cy)-(h/2-r)
			d := math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
			c.blend(px, py, col, a*clamp(.5-d, 0, 1))
		}
	}
}

// edge draws only the outline of a rounded box.
func (c *Canvas) edge(x, y, w, h, r, t float64, col rgb, a float64) {
	cx, cy := x+w/2, y+h/2
	for py := int(y) - 1; py <= int(y+h)+1; py++ {
		for px := int(x) - 1; px <= int(x+w)+1; px++ {
			dx, dy := math.Abs(float64(px)+.5-cx)-(w/2-r), math.Abs(float64(py)+.5-cy)-(h/2-r)
			d := math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
			c.blend(px, py, col, a*clamp(.5-(math.Abs(d+t/2)-t/2), 0, 1))
		}
	}
}

// arc draws a ring from the top, clockwise, as far as part (0 to 1) of the way round, with round ends.
func (c *Canvas) arc(cx, cy, r, t, part float64, col rgb, a float64) {
	if part <= 0 {
		return
	}
	end := part * 2 * math.Pi
	ex, ey := cx+r*math.Sin(end), cy-r*math.Cos(end)
	for py := int(cy-r-t) - 1; py <= int(cy+r+t)+1; py++ {
		for px := int(cx-r-t) - 1; px <= int(cx+r+t)+1; px++ {
			x, y := float64(px)+.5, float64(py)+.5
			d := math.Abs(math.Hypot(x-cx, y-cy)-r) - t/2
			if part < 1 {
				ang := math.Atan2(x-cx, cy-y)
				if ang < 0 {
					ang += 2 * math.Pi
				}
				if ang > end {
					d = math.Min(math.Hypot(x-cx, y-(cy-r)), math.Hypot(x-ex, y-ey)) - t/2
				}
			}
			c.blend(px, py, col, a*clamp(.5-d, 0, 1))
		}
	}
}

// Texter writes words; the Windows part does it with the system's own fonts.
type Texter interface {
	Width(s string, px float64, bold bool) float64
	Draw(c *Canvas, s string, x, y, px float64, bold bool, col rgb, a float64) // y is the middle of the line
}

type pen struct {
	c *Canvas
	t Texter
	k float64 // pixels in one unit
}

func (p pen) text(s string, x, y, size float64, bold bool, col rgb, a float64, align int) {
	w := 0.0
	if align != 0 {
		w = p.t.Width(s, size, bold)
	}
	p.t.Draw(p.c, s, x-w*float64(align)/2, y, size, bold, col, a)
}

var (
	inkDark  = rgb{0xE9, 0xEE, 0xF5} // words on dark
	inkLight = rgb{0x1C, 0x24, 0x30} // words on light
	cardDark = rgb{0x1B, 0x22, 0x2C}
	cardLite = rgb{0xFB, 0xFC, 0xFE}
	red      = rgb{0xF0, 0x60, 0x5F}
	amber    = rgb{0xFB, 0xB3, 0x15}
	green    = rgb{0x2F, 0xBF, 0x4A}
	blue     = rgb{0x5F, 0x8D, 0xF5}
)

// Gauge is one of the computer's own readings.
type Gauge struct {
	Name string
	Val  float64 // below zero: not known
	Note string
	Hist []float64
}

// Look is everything the strip and the panel are drawn from.
type Look struct {
	Services []*Service
	Gauges   []Gauge
	Light    bool                       // the ground is light
	Busy     bool                       // something is being read now
	Marks    map[string]int             // subscriptions with a warning not looked at yet: 1 warning, 2 bad
	Hours    map[string]map[int]float64 // what was used in each hour of today
	News     []News
	Turn     int
	Now      time.Time
	Float    bool   // the strip it belongs to is off the taskbar
	Tip      string // what the pointer is on
	New      string // a later version that can be had
	Say      string // a few words in place of the time of the last reading
	Pet      *Pet
}

func (l Look) ink() rgb {
	if l.Light {
		return inkLight
	}
	return inkDark
}

func (l Look) card() rgb {
	if l.Light {
		return cardLite
	}
	return cardDark
}

func ring(p pen, l Look, s *Service, cx, cy, dia float64) {
	t := dia * .086
	r := dia/2 - t/2
	p.c.arc(cx, cy, r, t, 1, s.Color, .3)
	word, col, a := "–", l.ink(), 1.0
	if m := s.lead(l.Now); m != nil && s.State != "missing" {
		p.c.arc(cx, cy, r, t, clamp(m.Used/100, 0, 1), s.Color, 1)
		word = fmt.Sprintf("%.0f", m.Used)
		if m.Used >= 95 {
			col = red
		}
		if l.Now.Sub(s.At) > 45*time.Minute {
			a = .55
		}
	} else if s.State == "reading" || s.State == "" {
		word = "…"
	}
	size := dia * .40
	if len(word) > 2 {
		size = dia * .33
	}
	p.text(word, cx, cy-dia*.07, size, true, col, a, 1)
	name := tr(s.Name)
	p.text(name, cx, cy+dia*.21, math.Min(dia*.178, dia*1.07/math.Max(4, float64(len(name)))), false, l.ink(), .86, 1)
}

func gauge(p pen, l Look, g Gauge, x, y, w, h float64) {
	col := blue
	if g.Val >= 90 {
		col = red
	}
	gaugeIn(p, l, g, x, y, w, h, col, h)
}

// gaugeIn draws a name and a number in a box filled as far as the number says; the words are as large as a line of height em.
func gaugeIn(p pen, l Look, g Gauge, x, y, w, h float64, col rgb, em float64) {
	p.c.box(x, y, w, h, h*.25, l.ink(), .11)
	word := "–"
	if g.Val >= 0 {
		// the filled part keeps the box's own rounded corners
		n := newCanvas(p.c.W, int(h)+3)
		n.box(x, 1, w, h, h*.25, col, .6)
		edge := int(x + w*clamp(g.Val/100, 0, 1))
		for py := 0; py < n.H; py++ {
			for px := int(x); px < edge && px < n.W; px++ {
				q := n.Pix[(py*n.W+px)*4:]
				if q[3] > 0 {
					p.c.blend(px, int(y)-1+py, col, float64(q[3])/255)
				}
			}
		}
		word = fmt.Sprintf("%.0f", g.Val)
	}
	p.text(g.Name, x+em*.26, y+h/2, math.Min(em*.60, (w-em*(.62+.45*float64(len(word))))/(.58*math.Max(3, float64(len(g.Name))))), false, l.ink(), .86, 0)
	p.text(word, x+w-em*.26, y+h/2, em*.80, true, l.ink(), 1, 2)
}

const headH, sideW = 12.0, 15.0 // the button's own place: above the rings, or left of them

// The strip's looks, from roomy to tight: rings, then a line of words for each, then the numbers alone.
const (
	lookRings = iota
	lookRows
	lookBare // rows without the buttons on top
	lookNums
)

// stripPlan says how large the strip comes out: thick across the taskbar, long along it. All in pixels.
type stripPlan struct {
	flat   bool
	look   int
	k      float64 // size against the usual one
	u      float64 // pixels in a unit (1/96 inch)
	thick  float64
	long   float64
	gauges int
	fresh  bool // has the NEW sign
	pet    bool // has room for the little animal
	tells  bool // the animal says that there is an update, in place of the NEW sign
}

// extra is what a strip may carry besides rings and readings.
type extra struct{ fresh, pet bool }

const newH, newW, petH, petW, tellH = 12.0, 27.0, 21.0, 38.0, 14.0

func planStrip(flat bool, u, thick, room float64, rings, gauges, force int, ex extra) stripPlan {
	n, top := float64(rings), math.Min((thick/u-8)/38, 1.6) // a ring may not be wider than the taskbar
	pl := stripPlan{flat: flat, u: u, thick: thick, gauges: gauges}
	pet := ex.pet
	try := func(look, gauges int, k float64) float64 {
		g, h, sign := float64(gauges), 0.0, 0.0
		if ex.fresh && (look == lookRings || look == lookRows) {
			switch {
			case pet && look == lookRings && flat: // said above the animal, where there is room anyway
			case pet && look == lookRings:
				sign = tellH
			case flat:
				sign = newW
			default:
				sign = newH
			}
		}
		if flat {
			switch look {
			case lookRings:
				if h = 8 + sideW + k*(n*38+(n-1)*5); gauges > 0 {
					h += 70 * k
				}
				if pet {
					h += k * (petW + 5)
				}
			case lookRows:
				h = 8 + sideW + 60
			default:
				h = 64
			}
			return (h + sign) * u
		}
		switch look {
		case lookRings:
			if h = 8 + headH + k*(n*38+(n-1)*2.5); gauges > 0 {
				h += k * (7 + g*14 + (g-1)*2)
			}
			if pet {
				h += k * (petH + 5)
			}
		case lookRows:
			h = 6 + headH + k*(n*14+(n-1)*2)
		default:
			h = 3 + k*(n*14+(n-1)*2)
		}
		return (h + sign) * u
	}
	set := func(look, gauges int, k float64) stripPlan {
		pl.look, pl.gauges, pl.k, pl.long = look, gauges, k, try(look, gauges, k)
		pl.pet = pet && look == lookRings
		pl.tells = pl.pet && ex.fresh
		pl.fresh = !pl.tells && ex.fresh && (look == lookRings || look == lookRows)
		return pl
	}
	switch force { // chosen by the person: that look, at its full size, wherever it stands
	case 1:
		return set(lookRings, gauges, clamp(top, .5, 1.3))
	case 2:
		pet = false
		return set(lookRings, 0, clamp(top, .5, 1.3))
	case 3:
		return set(lookRows, 0, 1)
	case 4:
		if !flat {
			pl.look, pl.gauges, pl.k, pl.long = lookNums, 0, 1, 20*u
			return pl
		}
		return set(lookBare, 0, clamp(top, .5, 1.3))
	}
	if flat {
		k := math.Max(top, .5)
		for i := 0; i < 2; i++ {
			if room <= 0 || try(lookRings, gauges, k) <= room {
				return set(lookRings, gauges, k)
			}
			pet = false // the animal is the first to go
		}
		for _, x := range []int{lookRings, lookRows} {
			if try(x, 0, k) <= room {
				return set(x, 0, k)
			}
		}
		return set(lookBare, 0, k)
	}
	if top = math.Min(top, 1.3); room <= 0 {
		return set(lookRings, gauges, top)
	}
	for _, x := range []struct {
		look, gauges int
		least, most  float64
		pet          bool
	}{{lookRings, gauges, .8, top, true}, {lookRings, gauges, .76, top, false}, {lookRings, 0, .74, top, false}, {lookRows, 0, .85, 1.3, false}, {lookBare, 0, .72, 1.3, false}} {
		if x.pet && !ex.pet {
			continue
		}
		pet = x.pet
		a, b := try(x.look, x.gauges, 1), try(x.look, x.gauges, 2)
		if k := math.Min(x.most, 1+(room-a)/(b-a)); k >= x.least {
			return set(x.look, x.gauges, k)
		}
	}
	pl.look, pl.gauges, pl.k, pl.long = lookNums, 0, 1, clamp(room, 12*u, 20*u)
	return pl
}

// row is a subscription as one line: its name, its number, and the box filled that far.
func row(p pen, l Look, s *Service, x, y, w, h float64) {
	g := Gauge{Name: tr(s.Name), Val: -1}
	if m := s.lead(l.Now); m != nil && s.State != "missing" {
		g.Val = m.Used
	}
	fill := s.Color
	if g.Val >= 95 {
		fill = red
	}
	gaugeIn(p, l, g, x, y, w, h, fill, math.Min(h, 13.5*p.k))
}

// line draws a stroke with round ends.
func (p pen) line(x1, y1, x2, y2, t float64, col rgb, a float64) {
	dx, dy := x2-x1, y2-y1
	n := dx*dx + dy*dy
	t /= 2
	for py := int(math.Min(y1, y2)-t) - 1; py <= int(math.Max(y1, y2)+t)+1; py++ {
		for px := int(math.Min(x1, x2)-t) - 1; px <= int(math.Max(x1, x2)+t)+1; px++ {
			x, y := float64(px)+.5, float64(py)+.5
			k := clamp(((x-x1)*dx+(y-y1)*dy)/n, 0, 1)
			p.c.blend(px, py, col, a*clamp(.5+t-math.Hypot(x-x1-k*dx, y-y1-k*dy), 0, 1))
		}
	}
}

// takeOff draws the small button: an arrow out of a box when the strip can come off, a bar with an arrow when it can go back.
func takeOff(p pen, l Look, cx, cy float64, back bool) {
	u, ink := p.k, l.ink()
	line := func(x1, y1, x2, y2 float64) { p.line(cx+x1*u, cy+y1*u, cx+x2*u, cy+y2*u, 1.5*u, ink, .82) }
	if back {
		line(3.6, -3.6, 3.6, 3.6)
		line(-4, 0, 1, 0)
		line(-1.4, -2.4, 1, 0)
		line(-1.4, 2.4, 1, 0)
		return
	}
	line(.4, -3.8, 4, -3.8)
	line(4, -3.8, 4, -.2)
	line(4, -3.8, -.6, .8)
	line(-1.6, -2.4, -4, -2.4)
	line(-4, -2.4, -4, 4)
	line(-4, 4, 2.4, 4)
	line(2.4, 4, 2.4, 1.6)
}

// again draws the round arrow that reads everything anew.
func again(p pen, l Look, cx, cy float64) {
	u, ink, a := p.k, l.ink(), .82
	if l.Busy {
		a = .35
	}
	r := 3.7 * u
	for py := int(cy-6*u) - 1; py <= int(cy+6*u)+1; py++ {
		for px := int(cx-6*u) - 1; px <= int(cx+6*u)+1; px++ {
			x, y := float64(px)+.5-cx, float64(py)+.5-cy
			if ang := math.Atan2(x, -y); ang > .72 && ang < 1.5 { // the opening, at the upper right
				continue
			}
			p.c.blend(px, py, ink, a*clamp(.5+.75*u-math.Abs(math.Hypot(x, y)-r), 0, 1))
		}
	}
	p.line(cx+3.9*u, cy-4.4*u, cx+3.9*u, cy-1.7*u, 1.5*u, ink, a)
	p.line(cx+3.9*u, cy-1.7*u, cx+1.2*u, cy-1.7*u, 1.5*u, ink, a)
}

// plus draws the sign that adds something to what is shown.
func plus(p pen, l Look, cx, cy float64) {
	u := p.k
	p.line(cx-4*u, cy, cx+4*u, cy, 1.5*u, l.ink(), .82)
	p.line(cx, cy-4*u, cx, cy+4*u, 1.5*u, l.ink(), .82)
}

// stripSigns draws the strip's three small buttons: add, refresh, take off. In a row at the top, or above each other at the left end.
func stripSigns(p pen, l Look, flat, card bool, sign, w, h float64) []Spot {
	u := p.k
	draw := []func(p pen, x, y float64){
		func(p pen, x, y float64) { plus(p, l, x, y) },
		func(p pen, x, y float64) { again(p, l, x, y) },
		func(p pen, x, y float64) { takeOff(p, l, x, y, card) },
	}
	var spots []Spot
	for i, do := range []string{"add", "refresh", "takeoff"} {
		n := float64(i)
		x, y := w/2+(n-1)*math.Min(15*u, w*.31), sign+(4+headH/2-1)*u
		spot := Spot{n * w / 3, sign, w / 3, (headH + 2) * u, do}
		if flat {
			x, y = sign+(4+sideW/2-1)*u, h/2+(n-1)*math.Min(14.5*u, h*.31)
			spot = Spot{sign, n * h / 3, (sideW + 2) * u, h / 3, do}
		}
		p.sign(func(p pen) { draw[i](p, x, y) })
		spots = append(spots, spot)
	}
	return spots
}

// closing is the small round button that puts away what it stands on; it only shows under the pointer.
func closing(p pen, l Look, cx, cy float64) {
	u := p.k
	p.c.box(cx-5.5*u, cy-5.5*u, 11*u, 11*u, 5.5*u, mix(l.ink(), l.card(), .25), 1)
	p.line(cx-2*u, cy-2*u, cx+2*u, cy+2*u, 1.4*u, l.card(), 1)
	p.line(cx-2*u, cy+2*u, cx+2*u, cy-2*u, 1.4*u, l.card(), 1)
}

// newSign is the small mark of a new version.
func newSign(p pen, x, y, w, h float64) {
	p.c.box(x, y, w, h, h*.33, green, 1)
	p.text("NEW", x+w/2, y+h/2, h*.72, true, rgb{255, 255, 255}, 1, 1)
}

// twice writes words on the drawing and once more on a sheet that only holds words and signs: what needs a shade behind it.
type twice struct {
	Texter
	words *Canvas
}

func (t twice) Draw(c *Canvas, s string, x, y, px float64, bold bool, col rgb, a float64) {
	t.Texter.Draw(c, s, x, y, px, bold, col, a)
	t.Texter.Draw(t.words, s, x, y, px, bold, col, 1)
}

// sign draws a small sign, and its shade's shape when there is one.
func (p pen) sign(draw func(pen)) {
	draw(p)
	if t, ok := p.t.(twice); ok {
		p.c = t.words
		draw(p)
	}
}

// glass lays a drawing on a ground that lets the screen through. Around the words and signs a soft shade of the ground stays, so that
// they can be read whatever is behind.
func glass(ground, top, words *Canvas, shade rgb, seat, u float64) {
	w, h := top.W, top.H
	a, b := make([]float64, w*h), make([]float64, w*h)
	for i := range a {
		a[i] = float64(words.Pix[i*4+3]) / 255
	}
	r := max(1, int(1.1*u+.5))
	k := 1 / float64(2*r+1)
	for pass := 0; pass < 2; pass++ {
		for y := 0; y < h; y++ {
			sum := 0.0
			for x := -r; x < w; x++ {
				if x+r < w {
					sum += a[y*w+x+r]
				}
				if x-r-1 >= 0 {
					sum -= a[y*w+x-r-1]
				}
				if x >= 0 {
					b[y*w+x] = sum * k
				}
			}
		}
		for x := 0; x < w; x++ {
			sum := 0.0
			for y := -r; y < h; y++ {
				if y+r < h {
					sum += b[(y+r)*w+x]
				}
				if y-r-1 >= 0 {
					sum -= b[(y-r-1)*w+x]
				}
				if y >= 0 {
					a[y*w+x] = sum * k
				}
			}
		}
	}
	for i := range a {
		if a[i] > .004 {
			ground.blend(i%w, i/w, shade, clamp(a[i]*2.4, 0, 1)*.75*(1-seat*seat))
		}
		q, g := top.Pix[i*4:], ground.Pix[i*4:]
		if n := float64(q[3]); n > 0 {
			for j := 0; j < 4; j++ {
				g[j] = uint8(math.Min(255, float64(q[j])+float64(g[j])*(1-n/255)+.5))
			}
		}
	}
}

// seats are how solid the ground is at each step of see-through.
var seats = []float64{.97, .8, .6, .4, .2}

// drawStrip draws a strip; card says that it stands free, on a ground of its own, as solid as seat says. The box is the animal's place.
func drawStrip(l Look, pl stripPlan, t Texter, card, hover bool, seat float64) (*Canvas, []Spot, Box) {
	var pet Box
	if card && seat < .9 {
		w, h := pl.thick, pl.long
		if pl.flat {
			w, h = h, w
		}
		ground := newCanvas(int(math.Ceil(w)), int(math.Ceil(h)))
		ground.box(0, 0, w, h, 10*pl.u, l.card(), math.Max(.02, seat))
		ground.edge(0, 0, w, h, 10*pl.u, math.Max(1, pl.u), l.ink(), .16*seat)
		words := newCanvas(ground.W, ground.H)
		top, spots, box := stripOn(l, pl, twice{t, words}, card, hover, func(*Canvas) {})
		glass(ground, top, words, l.card(), seat, pl.u)
		return ground, spots, box
	}
	c, spots, pet := stripOn(l, pl, t, card, hover, func(c *Canvas) {
		w, h, u := float64(c.W), float64(c.H), pl.u
		switch {
		case card:
			c.box(0, 0, w, h, 10*u, l.card(), .95)
			c.edge(0, 0, w, h, 10*u, math.Max(1, u), l.ink(), .16)
		case hover:
			c.box(0, 0, w, h, 7*u, l.ink(), .09)
		default:
			c.box(0, 0, w, h, 7*u, l.ink(), .008) // still there for the mouse
		}
	})
	return c, spots, pet
}

func stripOn(l Look, pl stripPlan, t Texter, card, hover bool, ground func(*Canvas)) (*Canvas, []Spot, Box) {
	w, h := pl.thick, pl.long
	if pl.flat {
		w, h = pl.long, pl.thick
	}
	c := newCanvas(int(math.Ceil(w)), int(math.Ceil(h)))
	p := pen{c, t, pl.u}
	var spots []Spot
	var pet Box
	u, k := pl.u, pl.k
	ground(c)
	dia := 38 * k * u
	sign := 0.0 // what the NEW sign takes, before everything else
	if pl.fresh && pl.flat {
		newSign(p, 4*u, h/2-5.5*u, (newW-3)*u, 11*u)
		spots = append(spots, Spot{0, 0, (newW + 2) * u, h, "ver"})
		sign = newW * u
	} else if pl.fresh {
		newSign(p, w/2-13*u, 3*u, 26*u, (newH-1.5)*u)
		spots = append(spots, Spot{0, 0, w, (newH + 2) * u, "ver"})
		sign = newH * u
	}
	if pl.look == lookNums { // every number in its own colour, side by side
		part := (w - 2*u) / float64(max(1, len(l.Services)))
		for i, s := range l.Services {
			word, col := "–", s.Color
			if m := s.lead(l.Now); m != nil && s.State != "missing" {
				word = fmt.Sprintf("%.0f", m.Used)
			}
			for j := range col { // towards the words' own colour, to be read easily
				col[j] = uint8(float64(col[j])*.72 + float64(l.ink()[j])*.28)
			}
			x := u + part*float64(i)
			p.text(word, x+part/2, h/2, math.Min(12*u, part*.74), true, col, 1, 1)
			spots = append(spots, Spot{x, 0, part, h, "s:" + s.Key})
		}
		return c, spots, pet
	}
	if pl.look != lookRings {
		x, y, rw, rh, step := 3*u, 1.5*u, w-6*u, 14*k*u, 16*k*u
		if pl.flat {
			rw, rh = w-6*u, math.Min(13.5*u, (h-6*u)/float64(max(1, len(l.Services)))-1.5*u)
			step = rh + 1.5*u
			y = (h - step*float64(len(l.Services)) + 1.5*u) / 2
		}
		if pl.look == lookRows && pl.flat {
			spots = append(spots, stripSigns(p, l, true, card, sign, w, h)...)
			x, rw = x+sign+(sideW+1)*u, rw-sign-(sideW+1)*u
		} else if pl.look == lookRows {
			spots = append(spots, stripSigns(p, l, false, card, sign-u, w, h)...)
			y = sign + (3.5+headH)*u
		}
		for _, s := range l.Services {
			row(p, l, s, x, y, rw, rh)
			spots = append(spots, Spot{x, y, rw, step, "s:" + s.Key})
			y += step
		}
		return c, spots, pet
	}
	if pl.flat {
		spots = append(spots, stripSigns(p, l, true, card, sign, w, h)...)
		x, end := sign+(4+sideW)*u, w
		if pl.pet { // it lives at the far end
			end = w - (petW+5)*k*u
			high, do := math.Min(petH*k*u, h-6*u), "pet"
			top := h/2 - high/2
			if pl.tells {
				high, do = math.Min(high, h-(tellH+4)*u), "ver"
				top = h - high - 2*u
				tell(p, l, end+2*k*u, top-(tellH-.5)*u, (petW-1)*k*u, 0)
			}
			pet = Box{int(end + 2*k*u), int(top), int((petW - 1) * k * u), int(high)}
			spots = append(spots, Spot{end, 0, w - end, h, do})
		}
		for _, s := range l.Services {
			ring(p, l, s, x+dia/2, h/2, dia)
			if m := l.Marks[s.Key]; m > 0 {
				c.box(x+dia*.76, h/2-dia*.5, dia*.24, dia*.24, dia*.12, []rgb{green, amber, red}[m], 1)
			}
			spots = append(spots, Spot{x, 0, dia, h, "s:" + s.Key})
			x += dia + 5*k*u
		}
		if pl.gauges > 0 {
			x += 1 * k * u
			c.box(x, h*.24, math.Max(1, u), h*.52, 0, l.ink(), .22)
			x += 6 * k * u
			n := float64(pl.gauges)
			gh := math.Min(13*k*u, (h-8*u-(n-1)*1.5*u)/n)
			y := (h - n*gh - (n-1)*1.5*k*u) / 2
			spots = append(spots, Spot{x, 0, end - x, h, "pc"})
			for _, g := range l.Gauges[:pl.gauges] {
				gauge(p, l, g, x, y, end-x-4*u, gh)
				y += gh + 1.5*k*u
			}
			if hover {
				closing(p, l, x-6*k*u, 7*u)
				spots = append([]Spot{{x - 6*k*u - 8*u, 0, 16 * u, 15 * u, "pc-"}}, spots...)
			}
		}
		return c, spots, pet
	}
	spots = append(spots, stripSigns(p, l, false, card, sign, w, h)...)
	y := sign + (4+headH)*u
	for _, s := range l.Services {
		ring(p, l, s, w/2, y+dia/2, dia)
		if m := l.Marks[s.Key]; m > 0 {
			c.box(w/2+dia*.28, y, dia*.24, dia*.24, dia*.12, []rgb{green, amber, red}[m], 1)
		}
		spots = append(spots, Spot{0, y, w, dia, "s:" + s.Key})
		y += dia + 2.5*k*u
	}
	if pl.gauges > 0 {
		y += 1 * k * u
		c.box(w*.26, y, w*.48, math.Max(1, u), 0, l.ink(), .22)
		if hover {
			closing(p, l, w-7*u, y-1.5*u)
			spots = append([]Spot{{w - 16*u, y - 9*u, 16 * u, 15 * u, "pc-"}}, spots...)
		}
		y += 3.5 * k * u
		spots = append(spots, Spot{0, y, w, 16 * k * u * float64(pl.gauges), "pc"})
		for _, g := range l.Gauges[:pl.gauges] {
			gauge(p, l, g, 3*u, y, w-6*u, 14*k*u)
			y += 16 * k * u
		}
	}
	if pl.pet {
		do, top := "pet", y
		if pl.tells {
			do = "ver"
			tell(p, l, 2*u, y+u, w-4*u, 0)
			y += tellH * u
		}
		pet = Box{int(3 * u), int(y + 2*k*u), int(w - 6*u), int(petH * k * u)}
		spots = append(spots, Spot{0, top, w, h - top, do})
	}
	return c, spots, pet
}
