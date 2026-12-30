package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBar(t *testing.T) {
	now := time.Date(2026, 12, 30, 20, 40, 0, 0, time.Local)
	l := sample(now)
	l.Services = l.Services[:2]
	l.Pet, _ = readPet(catText)
	l.Marks = map[string]int{"codex": 1}
	show := func(name string, l Look, bare bool) ([]Spot, string) {
		f := &fakeText{}
		c, spots, box := drawBar(l, f, 2, 22, bare)
		if c.H != 44 || (l.Pet != nil) != (box.W > 0) || box.X+box.W > c.W || box.Y+box.H > c.H {
			t.Error(name, c.W, c.H, box)
		}
		if l.Pet != nil {
			l.Pet.draw(c, box, 5)
		}
		for i, s := range spots {
			if s.X < 0 || s.X+s.W > float64(c.W)+1 || i > 0 && s.X < spots[i-1].X+spots[i-1].W-1 {
				t.Error(name, spots)
			}
		}
		bg := rgb{40, 44, 52}
		if l.Light {
			bg = rgb{226, 230, 236}
		}
		save(t, "bar_"+name, c, f, bg)
		return spots, strings.Join(f.said, "|")
	}
	spots, said := show("full", l, false)
	if fmt.Sprint(len(spots)) != "4" || spots[1].Do != "s:codex" || spots[3].Do != "pc" || said != "68|58|CPU|63|RAM|93" {
		t.Error(spots, said)
	}
	l.New = "1.9"
	if spots, said = show("new", l, false); spots[1].Do != "ver" || !strings.HasPrefix(said, whatToSay) {
		t.Error(spots, said)
	}
	show("bare_new", l, true)
	l.New, l.Light = "", true
	show("light", l, false)
	if spots, _ = show("bare", l, true); len(spots) != 1 || spots[0].Do != "s:" {
		t.Error(spots)
	}
	l.Pet, l.Gauges = nil, nil
	show("none", l, true)
	show("nopet", l, false)
}
