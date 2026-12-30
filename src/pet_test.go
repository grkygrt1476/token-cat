package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPet(t *testing.T) {
	cat, err := readPet(catText)
	if err != nil || len(cat.Frames) != 4 || len(cat.Rest) != 2 || !cat.Walk {
		t.Fatal(cat, err)
	}
	// every pose, in a row, for the eye
	c := newCanvas(18*6*4, 12*6*2+20)
	for i, f := range append(append([][]string{}, cat.Frames...), cat.Rest...) {
		one := &Pet{W: cat.W, H: cat.H, FPS: 6, Colors: cat.Colors, Frames: [][]string{f}}
		one.draw(c, Box{i % 4 * 108, i / 4 * 82, 108, 72}, 0)
	}
	save(t, "cat", c, &fakeText{}, rgb{28, 33, 39})
	// it walks to the end, rests, turns and never leaves its ground
	seen := map[string]bool{}
	for beat := 0; beat < 400; beat++ {
		pic, x, back := cat.pose(beat, 40)
		if x < 0 || x > 40-cat.W || pic == nil {
			t.Fatal(beat, x)
		}
		seen[fmt.Sprint(x, back)] = true
	}
	if !seen["0 false"] || !seen["22 false"] || !seen["22 true"] || !seen["0 true"] {
		t.Error("the walk", seen)
	}
	// its words stay in its place, beside it and never on it
	words := [2]*Canvas{newCanvas(80, 24), newCanvas(80, 24)}
	for _, w := range words {
		w.box(0, 0, 80, 24, 0, rgb{255, 255, 255}, 1)
	}
	for beat := 0; beat < 400; beat++ {
		b, c := Box{20, 5, 259, 52}, newCanvas(300, 60)
		cat.says(c, b, beat, words)
		from, to, n := 300, -1, 0
		for i := 0; i < len(c.Pix); i += 4 {
			if c.Pix[i+3] > 0 {
				from, to, n = min(from, i/4%300), max(to, i/4%300), n+1
			}
		}
		if l, r, _ := cat.stands(b, beat); n != 80*24 || from < b.X || to >= b.X+b.W || from < r && to >= l {
			t.Fatal("words", beat, from, to, l, r, n)
		}
	}
	if _, x, _ := cat.pose(7, 18); x != 0 {
		t.Error("no room to walk", x)
	}

	// what assistants really send
	good := "좋아요! 여기 있어요:\n```text\nPET 1\nname: 토끼\nsize: 5x4\nfps: 99\nmove: stay\n. = none\nW = #fff\ncolor K = #112233\n\nframe 1:\n.W.W.\n.WWW\n.WKW.\n.W.W.\n\nFrame 2\n.....\n.W.W.\n.WWW.\n.WKW..\n```\n재미있게 쓰세요!"
	p, err := readPet(good)
	if err != nil || p.Name != "토끼" || len(p.Frames) != 2 || p.Frames[0][1] != ".WWW." || p.Frames[1][3] != ".WKW." || p.FPS != 15 || p.Colors['W'] != (rgb{255, 255, 255}) {
		t.Fatalf("%+v %v", p, err)
	}
	for _, x := range [][2]string{
		{"안녕하세요", "캐릭터 데이터를 찾을 수 없습니다"},
		{strings.Replace(good, ".W.W.\n.WWW\n", ".WWW\n", 1), "3줄"},
		{strings.Replace(good, ".WKW.\n", ".WXW.\n", 1), "정의되지 않은 색상"},
		{strings.Replace(good, "\n.WWW\n", "\n.W\n", 1), "2칸"},
		{strings.Replace(good, "5x4", "500x400", 1), "크기"},
		{strings.Replace(good, "#fff", "white", 1), "색상 값이 올바르지"},
	} {
		if _, err := readPet(x[0]); err == nil || !strings.Contains(err.Error(), x[1]) {
			t.Errorf("%s: %v", x[1], err)
		}
	}
	for _, w := range []string{"PET 1", "size:", "frame", "rest", "코드 블록"} {
		if !strings.Contains(petPrompt, w) {
			t.Error("the prompt does not say", w)
		}
	}
	(&Pet{W: 5, H: 4, FPS: 1, Colors: p.Colors, Frames: p.Frames}).draw(newCanvas(3, 3), Box{0, 0, 3, 3}, 5) // too small a place: no crash
}
