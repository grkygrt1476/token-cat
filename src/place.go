package main

// Gap is a free stretch of the taskbar, in pixels from its start.
type Gap struct{ From, To int }

// freeGaps finds the free stretches between the things on the taskbar. busy holds start and end pairs.
func freeGaps(busy [][2]int, length, thick int) []Gap {
	kept := make([][2]int, 0, len(busy))
	for _, b := range busy {
		if n := b[1] - b[0]; n*5 < thick || n*10 > thick*32 || b[0] < -2 || b[1] > length+2 {
			continue // slivers, whole groups, and things parked off the screen
		}
		kept = append(kept, b)
	}
	if len(kept) < 3 {
		return nil
	}
	for i := 1; i < len(kept); i++ {
		for j := i; j > 0 && kept[j][0] < kept[j-1][0]; j-- {
			kept[j], kept[j-1] = kept[j-1], kept[j]
		}
	}
	var out []Gap
	end := 0
	for _, b := range kept {
		if (b[0]-end)*25 > thick*9 {
			out = append(out, Gap{end, b[0]})
		}
		if b[1] > end {
			end = b[1]
		}
	}
	if (length-end)*25 > thick*9 {
		out = append(out, Gap{end, length})
	}
	return out
}

// pickGap chooses the gap nearest to where the person wants the strip, however small, so that it does not jump about as programs open
// and close; a gap shorter than least only when nothing else is there.
func pickGap(gaps []Gap, want, least, pad int) (Gap, bool) {
	best, cost, ok := Gap{}, int(1<<60), false
	for _, g := range gaps {
		d := pad
		if g.To-g.From < pad*20 {
			d = pad / 3 // every bit counts in a short one
		}
		a, b := g.From+d, g.To-d
		c := 0
		switch {
		case b-a < least:
			c = 1<<40 - (b - a)
		case want < a:
			c = a - want
		case want > b-least:
			c = want - (b - least)
		}
		if c < cost {
			best, cost, ok = Gap{a, b}, c, true
		}
	}
	return best, ok
}

// nextSpot is the next place up or down the taskbar: the start or the end of a free stretch.
func nextSpot(gaps []Gap, now, size, least, pad, dir int) (int, bool) {
	best, ok := 0, false
	try := func(at int) {
		if (at-now)*dir <= pad*3 {
			return
		}
		if !ok || (at-best)*dir < 0 {
			best, ok = at, true
		}
	}
	for _, g := range gaps {
		a, b := g.From+pad, g.To-pad
		if b-a < least {
			continue
		}
		try(a)
		if b-a-size > pad*6 {
			try(b - size)
		}
	}
	return best, ok
}

func clampInt(v, lo, hi int) int {
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}
