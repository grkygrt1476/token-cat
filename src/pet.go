package main

import (
	_ "embed"
	"errors"
	"fmt"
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
	p := &Pet{Name: tr("내 그림"), FPS: 6, Colors: map[byte]rgb{}}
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
				return nil, fmt.Errorf(tr("‘%s’의 색을 읽지 못했습니다: %s"), key, val)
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
		return nil, errors.New(tr("그림이 없습니다. PET 1로 시작하는 글 전체를 복사했는지 확인해 주세요."))
	}
	if p.W == 0 || p.H == 0 { // not said: as large as the first picture
		p.H = len(pics[0])
		for _, l := range pics[0] {
			p.W = max(p.W, len(l))
		}
	}
	if p.W < 4 || p.H < 4 || p.W > petMost || p.H > petMost {
		return nil, fmt.Errorf(tr("크기가 %dx%d입니다. 가로와 세로는 4에서 %d 사이여야 합니다."), p.W, p.H, petMost)
	}
	if len(p.Colors) == 0 {
		return nil, errors.New(tr("색이 하나도 없습니다. ‘K = #2A2320’ 같은 줄이 필요합니다."))
	}
	if len(pics) > 40 {
		return nil, fmt.Errorf(tr("그림이 %d개입니다. 40개까지 넣을 수 있습니다."), len(pics))
	}
	for i, pic := range pics {
		if n := len(pic); n > p.H { // a closing remark after the last picture is not part of it
			pic = pic[:p.H]
		} else if n < p.H {
			return nil, fmt.Errorf(tr("%d번째 그림이 %d줄입니다. %d줄이어야 합니다."), i+1, n, p.H)
		}
		for j, l := range pic {
			for k := 0; k < len(l); k++ {
				if _, ok := p.Colors[l[k]]; !ok && l[k] != '.' {
					return nil, fmt.Errorf(tr("%d번째 그림 %d번째 줄에 색을 정하지 않은 글자가 있습니다: %s"), i+1, j+1, l)
				}
			}
			if d := len(l) - p.W; d > 2 || d < -2 {
				return nil, fmt.Errorf(tr("%d번째 그림 %d번째 줄이 %d칸입니다. %d칸이어야 합니다."), i+1, j+1, len(l), p.W)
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

// dot is how many pixels one dot of the pet takes in a box.
func (p *Pet) dot(b Box) int { return max(1, min(b.H/p.H, b.W/p.W)) }

func (p *Pet) draw(c *Canvas, b Box, beat int) {
	d := p.dot(b)
	pic, x, back := p.pose(beat, b.W/d)
	left, top := b.X+(b.W%d)/2+x*d, b.Y+b.H-p.H*d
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
