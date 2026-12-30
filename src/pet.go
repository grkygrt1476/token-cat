package main

import (
	_ "embed"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The little animal under the computer's readings. A pet is a plain text: colours, then pictures made of letters, so that a person, or
// an assistant they ask, can write one. pets/prompt.txt is what to hand to the assistant.

//go:embed pets/cat.txt
var catText string

//go:embed pets/prompt.txt
var petPrompt string

//go:embed pets/prompt.en.txt
var petPromptEnglish string

// Pet is a drawing that moves.
type Pet struct {
	Name   string
	W, H   int
	FPS    int
	Walk   bool // goes from side to side; otherwise it stays in the middle
	Colors map[byte]rgb
	Frames [][]string
	Rest   [][]string // shown now and then instead, where there are any
}

const petMost = 48 // dots along a side

func hexColor(s string) (rgb, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return rgb{}, false
	}
	return rgb{uint8(n >> 16), uint8(n >> 8), uint8(n)}, true
}

// readPet reads a pet's text. It forgives what assistants often add or miss (code fences, words around it, a dot too few at a line's
// end), and says in plain words what it cannot make out.
func readPet(text string) (*Pet, error) {
	p := &Pet{Name: tr("내 캐릭터"), FPS: 6, Colors: map[byte]rgb{}}
	var kinds []bool // true: a picture of the rest
	var pics [][]string
	open := false
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r", "\n"), "\ufeff")
	for _, raw := range strings.Split(text, "\n") {
		s := strings.Trim(strings.TrimSpace(raw), "`")
		low := strings.ToLower(strings.TrimRight(s, ": "))
		word := strings.TrimRight(strings.TrimRight(low, "0123456789"), " #")
		if word == "frame" || word == "rest" {
			kinds, pics, open = append(kinds, word == "rest"), append(pics, nil), true
			continue
		}
		if s == "" || low == "text" || strings.HasPrefix(low, "pet ") {
			continue
		}
		if key, val, ok := strings.Cut(s, "="); ok && !open {
			key, val = strings.TrimSpace(key), strings.TrimSpace(val)
			if f := strings.Fields(key); len(f) == 2 && strings.EqualFold(f[0], "color") {
				key = f[1]
			}
			key = strings.Trim(key, `"'`)
			if len(key) != 1 || key == "." {
				continue
			}
			if c, ok := hexColor(strings.Fields(val + " x")[0]); ok {
				p.Colors[key[0]] = c
			} else if !strings.EqualFold(val, "none") {
				return nil, fmt.Errorf(tr("‘%s’의 색상 값이 올바르지 않습니다: %s"), key, val)
			}
			continue
		}
		if key, val, ok := strings.Cut(s, ":"); ok && !open {
			val = strings.TrimSpace(val)
			switch strings.ToLower(strings.TrimSpace(key)) {
			case "name":
				if r := []rune(val); len(r) > 20 {
					val = string(r[:20])
				}
				if val != "" {
					p.Name = val
				}
			case "size":
				fmt.Sscanf(strings.ToLower(strings.ReplaceAll(val, " ", "")), "%dx%d", &p.W, &p.H)
			case "fps":
				fmt.Sscanf(val, "%d", &p.FPS)
			case "move":
				p.Walk = strings.EqualFold(val, "walk")
			}
			continue
		}
		if open {
			pics[len(pics)-1] = append(pics[len(pics)-1], s)
		}
	}
	if len(pics) == 0 {
		return nil, errors.New(tr("캐릭터 데이터를 찾을 수 없습니다. PET 1부터 전체를 복사했는지 확인해 주세요."))
	}
	if p.W == 0 || p.H == 0 { // not said: as large as the first picture
		p.H = len(pics[0])
		for _, l := range pics[0] {
			p.W = max(p.W, len(l))
		}
	}
	if p.W < 4 || p.H < 4 || p.W > petMost || p.H > petMost {
		return nil, fmt.Errorf(tr("지원하지 않는 크기입니다: %dx%d (가로·세로 4~%d)"), p.W, p.H, petMost)
	}
	if len(p.Colors) == 0 {
		return nil, errors.New(tr("색상 정보가 없습니다. 예: K = #2A2320"))
	}
	if len(pics) > 40 {
		return nil, fmt.Errorf(tr("프레임이 %d개입니다. 최대 40개까지 지원합니다."), len(pics))
	}
	for i, pic := range pics {
		if n := len(pic); n > p.H { // a closing remark after the last picture is not part of it
			pic = pic[:p.H]
		} else if n < p.H {
			return nil, fmt.Errorf(tr("프레임 %d: %d줄입니다. %d줄이어야 합니다."), i+1, n, p.H)
		}
		for j, l := range pic {
			for k := 0; k < len(l); k++ {
				if _, ok := p.Colors[l[k]]; !ok && l[k] != '.' {
					return nil, fmt.Errorf(tr("프레임 %d, %d번째 줄: 정의되지 않은 색상 문자가 있습니다: %s"), i+1, j+1, l)
				}
			}
			if d := len(l) - p.W; d > 2 || d < -2 {
				return nil, fmt.Errorf(tr("프레임 %d, %d번째 줄: %d칸입니다. %d칸이어야 합니다."), i+1, j+1, len(l), p.W)
			} else if d > 0 {
				l = l[:p.W]
			}
			pic[j] = l + strings.Repeat(".", p.W-len(l))
		}
		if kinds[i] {
			p.Rest = append(p.Rest, pic)
		} else {
			p.Frames = append(p.Frames, pic)
		}
	}
	if len(p.Frames) == 0 {
		p.Frames, p.Rest = p.Rest, nil
	}
	p.FPS = clampInt(p.FPS, 1, 15)
	return p, nil
}

// pose tells what a pet does at a beat: the picture, how many dots it stands from the left, and whether it faces the other way.
// room is how many dots wide the ground is.
func (p *Pet) pose(beat, room int) (pic []string, x int, back bool) {
	free := max(0, room-p.W)
	if !p.Walk || free < 3 {
		if n := len(p.Rest); n > 0 { // twelve seconds of the one, four of the other
			turn := beat % (p.FPS * 16)
			if turn >= p.FPS*12 {
				return p.Rest[turn*2/p.FPS%n], free / 2, false
			}
		}
		return p.Frames[beat%len(p.Frames)], free / 2, false
	}
	// there, a rest at the end, back, a rest
	rest := 0
	if len(p.Rest) > 0 {
		rest = p.FPS * 5
	}
	leg := free + rest
	at := beat % (2 * leg)
	back = at >= leg
	at %= leg
	if at < free {
		pic, x = p.Frames[beat%len(p.Frames)], at
	} else {
		n := at - free
		pic, x = p.Rest[0], free
		if len(p.Rest) > 1 && n*2/p.FPS%5 == 4 { // still, with a small movement now and then
			pic = p.Rest[1+n*2/p.FPS/5%(len(p.Rest)-1)]
		}
	}
	if back {
		x = free - x
	}
	return
}

// Box is a place in a picture, in whole pixels.
type Box struct{ X, Y, W, H int }

// stands gives the pet's left and right ends and its top, in whole pixels.
func (p *Pet) stands(b Box, beat int) (left, right, top int) {
	d := p.dot(b)
	_, x, _ := p.pose(beat, b.W/d)
	left = b.X + (b.W%d)/2 + x*d
	return left, left + p.W*d, b.Y + b.H - p.H*d
}

// whatToSay is what the pet says when a later version can be had.
const whatToSay = "update!"

const tellW = 41.0

// tell draws the pet's words in a balloon inside a place this wide. Its tail points down (0), left (-1) or right (1).
func tell(p pen, l Look, x, y, wide float64, tail int) {
	u := p.k
	w, h := math.Min(tellW*u, wide), (tellH-3)*u
	x += (wide - w) / 2
	p.c.box(x, y, w, h, h*.42, l.ink(), 1)
	for i := 0.0; i < 3.5*u; i++ { // the tail, line by line
		half := 2.6 * u * (1 - i/(3.5*u))
		switch tail {
		case 0:
			p.c.box(x+w/2-half, math.Floor(y+h)-1+i, half*2, 1, 0, l.ink(), 1)
		case -1:
			p.c.box(math.Ceil(x)+1-i, y+h*.55-half, 1, half*2, 0, l.ink(), 1)
		case 1:
			p.c.box(math.Floor(x+w)-2+i, y+h*.55-half, 1, half*2, 0, l.ink(), 1)
		}
	}
	p.text(whatToSay, x+w/2, y+h/2-.3*u, 8*u, true, l.card(), 1, 1)
}

// balloons are the pet's words for a place where it walks: one to stand right of it, one to stand left of it.
func balloons(l Look, t Texter, u float64) (b [2]*Canvas) {
	for i, tail := range []int{-1, 1} {
		c := newCanvas(int(math.Ceil((tellW+7)*u)), int(math.Ceil(tellH*u)))
		tell(pen{c, t, u}, l, 3.5*u, u, tellW*u, tail)
		b[i] = c
	}
	return
}

// says lays the balloon beside the pet: before its face, or behind it where there is no room.
func (p *Pet) says(c *Canvas, b Box, beat int, words [2]*Canvas) {
	left, right, top := p.stands(b, beat)
	_, _, back := p.pose(beat, b.W/p.dot(b))
	x, w := right, words[0]
	if fits := left-words[1].W >= b.X; fits && (back || x+w.W > b.X+b.W) {
		x, w = left-words[1].W, words[1]
	}
	c.lay(w, min(x, b.X+b.W-w.W), max(b.Y, top)) // a wide pet has it over its end
}

// lay puts a picture on this one.
func (c *Canvas) lay(top *Canvas, x, y int) {
	for j := 0; j < top.H; j++ {
		for i := 0; i < top.W; i++ {
			px, py := x+i, y+j
			if px < 0 || py < 0 || px >= c.W || py >= c.H {
				continue
			}
			q, g := top.Pix[(j*top.W+i)*4:], c.Pix[(py*c.W+px)*4:]
			if a := float64(q[3]); a > 0 {
				for k := 0; k < 4; k++ {
					g[k] = uint8(math.Min(255, float64(q[k])+float64(g[k])*(1-a/255)+.5))
				}
			}
		}
	}
}

// dot is how many pixels one dot of the pet takes in a box.
func (p *Pet) dot(b Box) int { return max(1, min(b.H/p.H, b.W/p.W)) }

func (p *Pet) draw(c *Canvas, b Box, beat int) {
	d := p.dot(b)
	pic, _, back := p.pose(beat, b.W/d)
	left, _, top := p.stands(b, beat)
	for j, l := range pic {
		for i := 0; i < len(l); i++ {
			col, ok := p.Colors[l[i]]
			if !ok {
				continue
			}
			k := i
			if back {
				k = p.W - 1 - i
			}
			for py := 0; py < d; py++ {
				for px := 0; px < d; px++ {
					c.blend(left+k*d+px, top+j*d+py, col, 1)
				}
			}
		}
	}
}
