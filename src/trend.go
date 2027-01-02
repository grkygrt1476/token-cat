package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// What the animal has to say about the limits: how they will go at the present pace.

// Note is one thing it says: a card with the subscription's colour, or without one when it is only talk.
type Note struct {
	ID, Text, Key string
	Link          string // a page it leads to, instead of the subscription's card
	Color         rgb
	rank          int
}

// trends looks at every limit and puts the most pressing first. When there is nothing to worry about it says so, about one.
func trends(list []*Service, now time.Time) []Note {
	var out []Note
	var calm *Note
	for _, s := range list {
		if s.State != "ok" {
			continue
		}
		for _, m := range s.Meters {
			if !m.running(now) || m.Reset.IsZero() {
				continue
			}
			who, when := whose(s, m.Label), until(m.Reset, now)
			n := Note{ID: fmt.Sprintf("%s:%s:%d:", s.Key, m.Label, m.Reset.Round(30*time.Minute).Unix()), Key: s.Key, Color: s.Color}
			at, short := m.runsOut(now)
			left := m.Reset.Sub(now).Hours()
			switch {
			case m.Used >= 100:
				n.rank, n.Text = 0, fmt.Sprintf(tr("%s 한도 끝.. 리셋은 %s"), who, when)
			case m.Used >= 95:
				n.rank, n.Text = 1, fmt.Sprintf(tr("%s 한도 거의 다 썼어! 리셋은 %s"), who, when)
			case short:
				n.rank, n.Text = 2, fmt.Sprintf(tr("이 추세라면 %s 한도가 간당간당해.. %s쯤 바닥나"), who, shortDay(at, now))
			case m.Used >= 80:
				n.rank, n.Text = 3, fmt.Sprintf(tr("%s 한도 %.0f%% 썼어. 아껴 쓰자"), who, m.Used)
			case m.Hours >= 144 && m.Used <= 60 && left > 0 && left < m.Hours*.2: // much is left and soon it is gone
				n.rank, n.Text = 4, fmt.Sprintf(tr("%s 한도 %.0f%% 남았는데 %s 리셋이야. 펑펑 써!"), who, 100-m.Used, when)
			default:
				if calm == nil && m.Used > 0 && m.Hours >= 144 {
					n.rank, n.Text = 5, fmt.Sprintf(tr("이 추세라면 %s 한도는 리셋까지 넉넉해"), who)
					calm = &n
				}
				continue
			}
			n.ID += fmt.Sprint(n.rank)
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].rank < out[j].rank })
	if len(out) == 0 && calm != nil {
		out = append(out, *calm)
	}
	return out[:min(len(out), 5)]
}

// drawTalk draws what the animal says as balloons. The first is nearest to it and has the tail, which points down (0), up (2), left (-1)
// or right (1). More than one lie behind it as a stack, only their edges showing; open spreads them out. The boxes are the balloons.
func drawTalk(l Look, t Texter, u float64, notes []Note, tail int, open bool) (*Canvas, []Box) {
	const size, room, step, tip, peek, gap = 12.0, 236.0, 17.0, 6.0, 5.0, 5.0
	type card struct {
		rows []string
		w, h float64
		dot  float64
	}
	var cards []card
	wide := 0.0
	for _, n := range notes {
		c := card{}
		if n.Key != "" {
			c.dot = 14
		}
		c.rows = wrap(t, n.Text, size*u, (room-c.dot)*u, 3)
		for _, r := range c.rows {
			c.w = math.Max(c.w, t.Width(r, size*u, true)/u+22+c.dot)
		}
		c.h = step*float64(len(c.rows)) + 12
		cards = append(cards, c)
		if wide = math.Max(wide, c.w); !open {
			wide = cards[0].w
		}
	}
	more := 0.0 // a stack says how many there are
	if len(cards) > 1 && !open {
		more = 24
		wide += more
	}
	if open {
		for i := range cards {
			cards[i].w = wide
		}
	}
	high := cards[0].h
	behind := min(2, len(cards)-1)
	if open {
		for _, c := range cards[1:] {
			high += gap + c.h
		}
	} else {
		high += peek * float64(behind)
	}
	x, y, W, H := 0.0, 0.0, wide, high
	switch tail {
	case 0, 2:
		H += tip
	case -1:
		W, x = W+tip, tip
	case 1:
		W += tip
	}
	if tail == 2 {
		y = tip
	}
	c := newCanvas(int(math.Ceil(W*u)), int(math.Ceil(H*u)))
	p, ground := pen{c, t, u}, l.ink()
	up := tail == 0 // the others lie above the first
	first := y
	if up {
		first = y + high - cards[0].h
	}
	boxes := make([]Box, len(cards))
	put := func(i int, top float64) {
		k := cards[i]
		if i == 0 && !open {
			k.w = wide
		}
		c.box(x*u, top*u, k.w*u, k.h*u, 10*u, ground, 1)
		if notes[i].Key != "" {
			c.box((x+10)*u, (top+k.h/2-4)*u, 8*u, 8*u, 4*u, notes[i].Color, 1)
		}
		for j, r := range k.rows {
			at := top + 6 + step*(float64(j)+.5)
			if k.dot > 0 {
				p.text(r, (x+11+k.dot)*u, at*u, size*u, true, l.card(), 1, 0)
			} else {
				p.text(r, (x+(k.w-more)/2)*u, at*u, size*u, true, l.card(), 1, 1)
			}
		}
		boxes[i] = Box{int(x * u), int(top * u), int(k.w * u), int(k.h * u)}
	}
	if open {
		put(0, first)
		at := first
		for i := 1; i < len(cards); i++ {
			if up {
				at -= gap + cards[i].h
			} else {
				at += cards[i-1].h + gap
			}
			put(i, at)
		}
	} else {
		for i := behind; i > 0; i-- { // only their edges show, each a little narrower and fainter
			in, off := 9*float64(i), peek*float64(i)
			if up {
				off = -off
			}
			c.box((x+in)*u, (first+off)*u, (wide-2*in)*u, cards[0].h*u, 10*u, mix(ground, l.card(), .28*float64(i)), 1)
		}
		if behind > 0 { // a thin line keeps the first apart from them
			c.box((x-.7)*u, (first-.7)*u, (wide+1.4)*u, (cards[0].h+1.4)*u, 10.7*u, mix(ground, l.card(), .5), 1)
		}
		put(0, first)
		if more > 0 {
			p.text(fmt.Sprintf("+%d", len(cards)-1), (x+wide-11)*u, (first+cards[0].h/2)*u, 10.5*u, true, mix(l.card(), ground, .35), 1, 2)
		}
	}
	h0 := cards[0].h
	for i := 0.0; i < tip*u; i++ {
		half := 5 * u * (1 - i/(tip*u))
		switch tail {
		case 0:
			c.box((x+wide/2)*u-half, math.Floor((first+h0)*u)-1+i, half*2, 1, 0, ground, 1)
		case 2:
			c.box((x+wide/2)*u-half, math.Ceil(first*u)-i, half*2, 1, 0, ground, 1)
		case -1:
			c.box(math.Ceil(x*u)-i, (first+h0/2)*u-half, 1, half*2, 0, ground, 1)
		case 1:
			c.box(math.Floor((x+wide)*u)-1+i, (first+h0/2)*u-half, 1, half*2, 0, ground, 1)
		}
	}
	return c, boxes
}
