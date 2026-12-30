package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Spot is a place in the panel that can be pressed.
type Spot struct {
	X, Y, W, H float64
	Do         string
}

func hit(spots []Spot, x, y float64) string {
	for _, s := range spots {
		if x >= s.X && y >= s.Y && x < s.X+s.W && y < s.Y+s.H {
			return s.Do
		}
	}
	return ""
}

func stateLine(s *Service) (string, string) {
	switch s.State {
	case "missing":
		return "연결되지 않음", "연결"
	case "login":
		return "로그인이 필요합니다", "로그인"
	case "connecting":
		return "브라우저에서 로그인을 완료해 주세요", ""
	case "error":
		if s.Why == noPlan {
			return s.Why, "계정 변경"
		}
		return s.Why, "다시 시도"
	}
	return "불러오는 중…", ""
}

// checked says when the numbers were read and how long that is ago, or when they were put in by hand: the whole of it first, then
// shorter ways for narrow places.
func checked(t, now time.Time, hand, busy bool) []string {
	switch {
	case t.IsZero() && busy:
		return []string{tr("확인 중…")}
	case t.IsZero():
		return []string{tr("확인 전")}
	}
	day, short, hour := t.Local().Format("2006-01-02 15:04"), t.Local().Format("01-02 15:04"), t.Local().Format("15:04")
	if hand {
		return []string{fmt.Sprintf(tr("%s 입력"), day), fmt.Sprintf(tr("%s 입력"), short), hour}
	}
	since := tr("오래전")
	if d := now.Sub(t); d < time.Minute {
		since = tr("방금")
	} else if d <= 30*time.Minute {
		since = fmt.Sprintf(tr("%d분 전"), int(d.Minutes()))
	}
	since = " (" + since + ")"
	return []string{fmt.Sprintf(tr("%s 확인"), day) + since, fmt.Sprintf(tr("%s 확인"), short) + since, hour + since, hour}
}

// checkedAt is the time alone, for what is not written anew every moment.
func checkedAt(t time.Time) string {
	return fmt.Sprintf(tr("%s 확인"), t.Local().Format("2006-01-02 15:04"))
}

// fitting is the first of some words that has room.
func fitting(t Texter, words []string, px, room float64) string {
	for _, w := range words {
		if t.Width(w, px, false) <= room {
			return w
		}
	}
	return ""
}

// tipOf is a sign's name, shown while the pointer is on it.
func tipOf(l Look, do string) string {
	if do == "s:" {
		return "대시보드 열기"
	}
	do, _, _ = strings.Cut(do, ":")
	switch do {
	case "hide":
		return either("트레이로 최소화", "창 닫기")
	case "theme":
		return "라이트/다크 모드 전환"
	case "fade":
		return "투명도"
	case "pin":
		if l.Loose {
			return "맨 앞에 고정"
		}
		return "맨 앞 고정 해제"
	case "menu":
		return "설정"
	case "pc?":
		if len(l.Gauges) > 0 {
			return "CPU·RAM 숨기기"
		}
		return "CPU·RAM 표시"
	case "refresh":
		return "새로고침"
	case "add":
		return "항목 추가"
	case "who":
		if l.NoWho {
			return "계정 정보 표시"
		}
		return "계정 정보 숨기기"
	case "takeoff":
		if l.Float {
			return either("작업 표시줄에 고정", "메뉴 막대에 고정")
		}
		return "창으로 분리"
	case "page":
		return "사용량 페이지 열기"
	case "paste":
		return "붙여넣기"
	case "name":
		return "이름 바꾸기"
	case "ver":
		return fmt.Sprintf(tr("새 버전 %s"), l.New)
	case "set":
		return "사용량 설정"
	case "when":
		return "리셋 날짜 설정"
	}
	return ""
}

const panelWide = 306.0

// sheet is a card being laid out: once without a picture, to learn how tall it is, and once for real.
type sheet struct {
	pen
	l     Look
	draw  bool
	title float64 // where the title before the signs ends
	spots []Spot
}

func (s *sheet) put(w string, x, y, size float64, bold bool, a float64, align int) {
	if s.draw {
		s.text(tr(w), x*s.k, y*s.k, size*s.k, bold, s.l.ink(), a, align)
	}
}
func (s *sheet) fill(x, y, w, h, r float64, col rgb, a float64) {
	if s.draw {
		s.c.box(x*s.k, y*s.k, w*s.k, h*s.k, r*s.k, col, a)
	}
}
func (s *sheet) spot(x, y, w, h float64, do string) {
	if s.draw {
		s.spots = append(s.spots, Spot{x * s.k, y * s.k, w * s.k, h * s.k, do})
	}
}
func (s *sheet) wide(w string, size float64, bold bool) float64 {
	return s.t.Width(tr(w), size*s.k, bold) / s.k
}

// signs draws small buttons from the right end leftwards, and the words left of them: the pointed-at sign's name, or else the given ones.
func (s *sheet) signs(y float64, words []string, list ...string) {
	x := panelWide - 21
	for _, do := range list {
		name, _, _ := strings.Cut(do, ":")
		a := .8
		if s.l.Tip == do {
			s.fill(x-11, y-11, 22, 22, 6, s.l.ink(), .13)
			a = 1
		}
		if name == "takeoff" && !s.l.Float {
			name = "float"
		}
		name = strings.TrimSuffix(name, "?")
		if s.draw && (name == "refresh" || name == "check") {
			roundArrow(s.pen, x, y, s.l.ink(), a, s.l.Spin)
		} else if s.draw {
			s.icon(name, x, y, s.l.ink(), a)
		}
		s.spot(x-12, y-13, 24, 26, do)
		x -= 24
	}
	if s.l.New != "" {
		w := 30.0
		s.fill(x+12-w, y-7.5, w, 15, 5, green, 1)
		if s.draw {
			s.text("NEW", (x+12-w/2)*s.k, y*s.k, 9*s.k, true, rgb{255, 255, 255}, 1, 1)
		}
		s.spot(x+10-w, y-13, w+4, 26, "ver")
		x -= w + 2
	}
	if tip := tipOf(s.l, s.l.Tip); tip != "" && s.l.Tip != "who" {
		words = []string{tr(tip)}
	}
	s.put(fitting(s.t, words, 11*s.k, (x-s.title)*s.k), x+8, y, 11, false, .66, 2)
}

// button is a wide one with a word in it.
func (s *sheet) button(x, y, w, h float64, word, do string, col rgb, solid bool) {
	a, ink := .1, s.l.ink()
	if solid {
		a, ink = .95, rgb{255, 255, 255}
	} else {
		col = s.l.ink()
	}
	if s.l.Tip == do {
		a = math.Min(1, a+.08)
	}
	s.fill(x, y, w, h, 7, col, a)
	if s.draw {
		s.text(tr(word), (x+w/2)*s.k, (y+h/2)*s.k, 12*s.k, true, ink, 1, 1)
	}
	s.spot(x, y, w, h, do)
}

// layOut runs a layout twice and gives the picture. lay returns the height.
func layOut(l Look, t Texter, u float64, lay func(s *sheet) float64) (*Canvas, []Spot) {
	c := newCanvas(1, 1)
	y := lay(&sheet{pen: pen{c, t, u}, l: l})
	c = newCanvas(int(panelWide*u), int(y*u))
	c.box(0, 0, float64(c.W), float64(c.H), 12*u, l.card(), .985)
	c.edge(0, 0, float64(c.W), float64(c.H), 12*u, math.Max(1, u), l.ink(), .17)
	s := &sheet{pen: pen{c, t, u}, l: l, draw: true}
	lay(s)
	return c, s.spots
}

// drawPanel is the card that opens beside the strip: limits, resets and connect buttons, of everything or of one thing only.
func drawPanel(l Look, t Texter, u float64, first bool, only string) (*Canvas, []Spot) {
	list, gauges := l.Services, l.Gauges
	if only != "" {
		list = nil
		for _, s := range l.Services {
			if s.Key == only {
				list = append(list, s)
			}
		}
		if only != "pc" {
			gauges = nil
		}
	}
	return layOut(l, t, u, func(s *sheet) float64 {
		const wide = panelWide
		var last time.Time
		for _, v := range list {
			if v.At.After(last) {
				last = v.At
			}
		}
		y := 13.0
		switch only {
		case "":
			s.put("토큰캣", 16, y+9, 14, true, 1, 0)
			s.title = 16 + s.wide("토큰캣", 14, true)
			s.signs(y+9, checked(last, l.Now, false, l.Busy), "takeoff", "add", "refresh")
			y += 27
		case "pc":
			s.put("시스템", 16, y+9, 14, true, 1, 0)
			keep := s.l.New
			s.l.New = ""
			s.title = 90
			s.signs(y+9, nil, "pc?")
			s.l.New = keep
			y += 18
		}
		if first {
			s.put("사용 중인 서비스를 연결해 주세요.", 16, y+5, 11.5, false, .8, 0)
			y += 20
		}
		for _, v := range list {
			y = s.service(v, y, only != "")
		}
		if len(gauges) > 0 {
			if only == "" {
				s.fill(16, y, wide-32, 1, 0, l.ink(), .14)
			}
			y += 9
			w := (wide - 32 - float64(len(gauges)-1)*8) / float64(len(gauges))
			for i, g := range gauges {
				x := 16 + float64(i)*(w+8)
				if s.draw {
					gauge(s.pen, l, g, x*u, y*u, w*u, 19*u)
				}
				s.put(g.Note, x+2, y+28, 10, false, .6, 0)
			}
			y += 41
		} else {
			y += 5
		}
		return y
	})
}

// service lays out one subscription: its name, then each limit.
func (s *sheet) service(v *Service, y float64, alone bool) float64 {
	const wide = panelWide
	if keep := s.l.New; !alone { // it is said once, at the top
		s.l.New = ""
		defer func() { s.l.New = keep }()
	}
	s.fill(16, y+5, 8, 8, 4, v.Color, 1)
	s.put(v.title(), 30, y+9, 13, true, 1, 0)
	s.title = 30 + s.wide(v.title(), 13, true)
	if v.Plan != "" && v.State == "ok" && !(alone && v.Account != "") {
		s.put(v.Plan, s.title+7, y+9.5, 11, false, .6, 0)
		s.title += 7 + s.wide(v.Plan, 11, false)
	}
	hint := func() {
		if v.Hint != "" && alone {
			s.put(fitText(s.t, tr(v.Hint), 10.5*s.k, (wide-46)*s.k), 30, y+4, 10.5, false, .62, 0)
			y += 17
		}
	}
	if v.State != "ok" && !v.Hand {
		line, act := stateLine(v)
		room := wide - 120.0
		if v.State == "missing" && byHand(v.Key) {
			room -= 104
			s.button(wide-182, y+5, 98, 26, "설치 없이 사용", "hand:"+v.Key, v.Color, false)
		}
		s.put(fitText(s.t, tr(line), 11.5*s.k, room*s.k), 30, y+26, 11.5, false, .72, 0)
		if act != "" {
			s.button(wide-78, y+5, 62, 26, act, "connect:"+v.Key, v.Color, true)
		}
		y += 41
		hint()
		return y
	}
	if v.Hand {
		list := []string{"paste:" + v.Key, "page:" + v.Key}
		if v.Key == "own" {
			list = append(list, "name:"+v.Key)
			if v.Page == "" {
				list = []string{"paste:own", "name:own"}
			}
		}
		words := []string{tr("직접 입력")}
		if v.State == "ok" {
			words = checked(v.At, s.l.Now, true, false)
		}
		if alone {
			list = append([]string{"takeoff"}, list...)
		}
		s.signs(y+9, words, list...)
	} else if alone {
		s.signs(y+9, checked(v.At, s.l.Now, false, s.l.Busy), "takeoff", "add", "refresh")
	}
	y += 23
	if alone && v.State == "ok" && v.Account != "" {
		s.account(v, y+4)
		y += 18
	}
	if alone {
		hint()
	}
	meters := v.Meters
	if v.Hand && len(meters) == 0 {
		meters = noMeters(v.Key)
		for i := range meters {
			meters[i].Used = -1
		}
	}
	for i, m := range meters {
		used, word := m.Used, s.l.ink()
		if !m.running(s.l.Now) {
			used = 0
		}
		if used >= 95 {
			word = red
		}
		s.put(limitName(m.Label), 30, y+6, 11.5, false, .85, 0)
		pct := "–"
		if used >= 0 {
			pct = fmt.Sprintf("%.0f%%", used)
		}
		if s.draw {
			s.text(pct, (wide-16)*s.k, (y+6)*s.k, 12.5*s.k, true, word, 1, 2)
		}
		s.fill(30, y+16, wide-46, 5, 2.5, s.l.ink(), .13)
		if used > 0 {
			s.fill(30, y+16, math.Max(5/s.k, (wide-46)*clamp(used/100, 0, 1)), 5, 2.5, v.Color, 1)
		}
		line := m.resetLine(s.l.Now)
		if at, ok := m.runsOut(s.l.Now); ok {
			line = fmt.Sprintf(tr("%s 리셋 · %s"), until(m.Reset, s.l.Now), shortDay(m.Reset, s.l.Now)) + "  ·  " + fmt.Sprintf(tr("%s 소진 예상"), shortDay(at, s.l.Now))
		}
		if v.Hand {
			if m.Reset.IsZero() {
				line = "클릭하여 리셋 날짜 설정"
			}
			s.spot(24, y+10, wide-34, 15, fmt.Sprintf("set:%s:%d", v.Key, i))
			s.spot(24, y+25, wide-34, 15, fmt.Sprintf("when:%s:%d", v.Key, i))
		}
		s.put(fitText(s.t, tr(line), 10.5*s.k, (wide-42)*s.k), 30, y+31, 10.5, false, .62, 0)
		y += 43
	}
	if v.Hand && v.State != "ok" && alone {
		how := []string{"자동 조회를 지원하지 않는 서비스입니다.", "사용량 페이지에서 전체 복사(Ctrl+A, Ctrl+C) 후", "붙여넣기 버튼을 누르거나 막대를 클릭해 설정하세요."}
		if v.Key == "own" && v.Page == "" {
			how[1] = "이름을 설정하고 사용량 텍스트를 복사한 후"
		}
		if byHand(v.Key) {
			how[0] = "설치 없이 사용량을 직접 입력합니다."
		}
		for _, line := range how {
			s.put(line, 30, y+6, 11, false, .72, 0)
			y += 16
		}
		y += 4
	}
	if v.Hand && byHand(v.Key) && alone {
		s.button(30, y+2, 110, 24, "자동 연결로 전환", "auto:"+v.Key, v.Color, false)
		y += 32
	}
	return y + 3
}

// account is whose subscription it is, with a button that covers it; covered it is a bar, and a press on that shows it again.
func (s *sheet) account(v *Service, y float64) {
	if s.l.NoWho {
		a := .16
		if s.l.Tip == "who" {
			a = .3
		}
		s.fill(30, y-2.5, 120, 5, 2.5, s.l.ink(), a)
		s.spot(26, y-9, 128, 18, "who")
		return
	}
	words := v.Account
	if v.Plan != "" {
		words = v.Plan + " · " + words
	}
	words = fitText(s.t, words, 11*s.k, (panelWide-70)*s.k)
	s.put(words, 30, y, 11, false, .72, 0)
	if x := 30 + s.wide(words, 11, false) + 13; s.draw {
		coverSign(s.pen, s.l, x, y, s.l.Tip == "who")
		s.spot(x-9, y-9, 18, 18, "who")
	}
}

// coverSign is the small x beside an account.
func coverSign(p pen, l Look, x, y float64, on bool) {
	a := .1
	if on {
		a = .25
	}
	p.c.box((x-6.5)*p.k, (y-6.5)*p.k, 13*p.k, 13*p.k, 6.5*p.k, l.ink(), a)
	p.sign(func(p pen) {
		p.path(1.2, l.ink(), .8, [2]float64{x - 2.3, y - 2.3}, [2]float64{x + 2.3, y + 2.3})
		p.path(1.2, l.ink(), .8, [2]float64{x - 2.3, y + 2.3}, [2]float64{x + 2.3, y - 2.3})
	})
}

// drawVersions is the history of this program: which version runs, which can be had, and the way there and back.
func drawVersions(l Look, t Texter, u float64, list []Edition, now, open, say string, from int, busy bool) (*Canvas, []Spot) {
	const many = 7
	return layOut(l, t, u, func(s *sheet) float64 {
		const wide = panelWide
		y := 13.0
		s.put("버전 기록", 16, y+9, 14, true, 1, 0)
		keep := l.New
		s.l.New = "" // the list says it better
		s.title = 16 + s.wide("버전 기록", 14, true)
		if !busy {
			s.l.Spin = 0
		}
		s.signs(y+9, []string{tr(say)}, "check")
		s.l.New = keep
		y += 30
		from = clampInt(from, 0, max(0, len(list)-many))
		for i := from; i < len(list) && i < from+many; i++ {
			e := list[i]
			on := e.Num == open
			top, run := y, e.Num == now
			var notes []string
			if on {
				notes = wrap(t, ownNotes(e.Notes), 11*u, (wide-64)*u, 8)
				if len(notes) == 0 {
					notes = []string{tr("변경 사항 없음")}
				}
			}
			high := 32.0
			if on {
				high += float64(len(notes))*16 + 6
				if !run {
					high += 34
				}
				s.fill(10, top, wide-20, high-3, 8, l.ink(), .07)
			} else if s.l.Tip == "open:"+e.Num {
				s.fill(10, top, wide-20, high-3, 8, l.ink(), .05)
			}
			// a line down the left with a dot for each version, as a history has it
			if i > from {
				s.fill(23.5, top, 1, 8, 0, l.ink(), .25)
			}
			if i < len(list)-1 && i < from+many-1 {
				s.fill(23.5, top+20, 1, high-20, 0, l.ink(), .25)
			}
			if run {
				s.fill(19.5, top+9.5, 9, 9, 4.5, green, 1)
			} else {
				s.fill(20.5, top+10.5, 7, 7, 3.5, l.ink(), .45)
			}
			s.put(e.Num, 38, top+14, 13, true, 1, 0)
			x := 38 + s.wide(e.Num, 13, true) + 8
			switch {
			case run:
				s.put("현재 버전", x, top+14.5, 11, false, .75, 0)
			case newer(e.Num, now):
				s.fill(x, top+7, 30, 14, 5, green, 1)
				if s.draw {
					s.text("NEW", (x+15)*u, (top+14)*u, 8.5*u, true, rgb{255, 255, 255}, 1, 1)
				}
			}
			if !e.Date.IsZero() {
				s.put(dayOf(e.Date, l.Now), wide-20, top+14.5, 11, false, .6, 2)
			}
			s.spot(10, top, wide-20, 28, "open:"+e.Num)
			if on {
				yy := top + 34
				for _, n := range notes {
					s.put(n, 38, yy+3, 11, false, .8, 0)
					yy += 16
				}
				if !run {
					word := "이 버전으로 복원"
					if newer(e.Num, now) {
						word = "업데이트"
					}
					if busy {
						word = "적용 중…"
					}
					s.button(38, yy+2, wide-62, 26, word, "use:"+e.Num, blue, true)
				}
			}
			y += high
		}
		if len(list) > many {
			if from > 0 {
				s.button(16, y+2, 60, 24, "이전", "page-", blue, false)
			}
			if from+many < len(list) {
				s.button(wide-76, y+2, 60, 24, "다음", "page+", blue, false)
			}
			y += 32
		}
		return y + 8
	})
}

func dayOf(t, now time.Time) string {
	t, now = t.Local(), now.Local()
	if inEnglish.Load() {
		if t.Year() == now.Year() {
			return t.Format("Jan 2")
		}
		return t.Format("Jan 2, 2006")
	}
	if t.Year() == now.Year() {
		return fmt.Sprintf("%d월 %d일", t.Month(), t.Day())
	}
	return fmt.Sprintf("%d년 %d월 %d일", t.Year(), t.Month(), t.Day())
}

// drawBubble is the warning that shows for a moment.
func drawBubble(l Look, t Texter, u float64, list []Alert) *Canvas {
	wide := 150.0
	for _, a := range list {
		wide = math.Max(wide, math.Max(t.Width(a.Who, 13*u, true), t.Width(a.Text, 12*u, false))/u+40)
	}
	wide = math.Min(wide, 360)
	c := newCanvas(int(wide*u), int((14+38*float64(len(list)))*u))
	p := pen{c, t, u}
	c.box(0, 0, float64(c.W), float64(c.H), 10*u, l.card(), .985)
	c.edge(0, 0, float64(c.W), float64(c.H), 10*u, math.Max(1, u), l.ink(), .17)
	y := 9.0
	for _, a := range list {
		col := amber
		if a.Bad {
			col = red
		}
		if a.Key == "" {
			col = green
		}
		c.box(13*u, (y+5)*u, 8*u, 8*u, 4*u, col, 1)
		p.text(a.Who, 28*u, (y+9)*u, 13*u, true, l.ink(), 1, 0)
		p.text(fitText(t, a.Text, 12*u, (wide-36)*u), 28*u, (y+26)*u, 12*u, false, l.ink(), .75, 0)
		y += 38
	}
	return c
}
