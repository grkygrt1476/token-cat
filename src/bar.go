package main

import (
	"fmt"
	"math"
)

// drawBar is what stands in the Mac's menu bar: the pet, a small ring with its number for each subscription, and the computer's readings
// in two short lines. With bare only the pet is there, for when the window is off the bar.
func drawBar(l Look, t Texter, u, high float64, bare bool) (*Canvas, []Spot, Box) {
	const pad, dia, text = 3.0, 15.0, 12.0
	type part struct {
		wide float64
		draw func(p pen, x float64)
		do   string
	}
	var parts []part
	petW := 0.0
	if l.Pet != nil {
		dot := math.Max(1, math.Floor((high-4)*u/float64(l.Pet.H)))
		petW = float64(l.Pet.W) * dot / u
		parts = append(parts, part{petW + 5, nil, "s:"})
		if l.New != "" {
			parts = append(parts, part{tellW + 7, func(p pen, x float64) {
				p.c.lay(balloons(l, t, u)[0], int((x-4)*u), int((high-tellH)/2*u))
			}, "ver"})
		}
	} else if l.New != "" || bare {
		parts = append(parts, part{31, func(p pen, x float64) { newSign(p, x*u, (high-13)/2*u, 27*u, 13*u) }, "ver"})
		if l.New == "" {
			parts[0] = part{dia + 5, func(p pen, x float64) { p.curve(x+dia/2, high/2, dia/2-1.5, 0, 2*math.Pi, 2, l.ink(), .9) }, "s:"}
		}
	}
	if !bare {
		for _, s := range l.Services {
			s, word, col := s, "–", l.ink()
			m := s.lead(l.Now)
			if m != nil && s.State != "missing" {
				if word = fmt.Sprintf("%.0f", m.Used); m.Used >= 95 {
					col = red
				}
			} else if s.State == "reading" || s.State == "" {
				word = "…"
			}
			w := t.Width(word, text*u, true) / u
			parts = append(parts, part{dia + 3 + w + 8, func(p pen, x float64) {
				p.c.arc((x+dia/2)*u, high/2*u, (dia/2-1.4)*u, 2.8*u, 1, s.Color, .3)
				if m != nil && s.State != "missing" {
					p.c.arc((x+dia/2)*u, high/2*u, (dia/2-1.4)*u, 2.8*u, clamp(m.Used/100, 0, 1), s.Color, 1)
				}
				if k := l.Marks[s.Key]; k > 0 {
					p.c.box((x+dia-4)*u, (high/2-dia/2-.5)*u, 5*u, 5*u, 2.5*u, []rgb{green, amber, red}[k], 1)
				}
				p.text(word, (x+dia+3)*u, high/2*u, text*u, true, col, 1, 0)
			}, "s:" + s.Key})
		}
		if n := min(2, len(l.Gauges)); n > 0 { // the processor and the memory
			list := []Gauge{l.Gauges[0], l.Gauges[len(l.Gauges)-1]}[:n]
			parts = append(parts, part{41, func(p pen, x float64) {
				for i, g := range list {
					y, word, col := (high/2+(float64(i)-float64(n-1)/2)*9.5)*u, "–", l.ink()
					if g.Val >= 0 {
						if word = fmt.Sprintf("%.0f", g.Val); g.Val >= 90 {
							col = red
						}
					}
					p.text(g.Name, x*u, y, 8.5*u, false, l.ink(), .75, 0)
					p.text(word, (x+37)*u, y, 9*u, true, col, 1, 2)
				}
			}, "pc"})
		}
	}
	wide := 2 * pad
	for _, x := range parts {
		wide += x.wide
	}
	c := newCanvas(int(math.Ceil(wide*u)), int(math.Ceil(high*u)))
	p := pen{c, t, u}
	var spots []Spot
	var pet Box
	x := pad
	for _, q := range parts {
		if q.draw != nil {
			q.draw(p, x)
		} else {
			pet = Box{int(x * u), int(2 * u), int(math.Ceil(petW * u)), int((high - 4) * u)}
		}
		spots = append(spots, Spot{x * u, 0, q.wide * u, high * u, q.do})
		x += q.wide
	}
	return c, spots, pet
}
