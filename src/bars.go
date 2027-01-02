package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// BarSet is what the person chose for one monitor's strip.
type BarSet struct {
	Off      bool            `json:"off"`
	Float    bool            `json:"float"` // taken off the taskbar
	At       float64         `json:"at"`    // along the taskbar, in units of 1/96 inch; below zero: not chosen yet
	Picked   bool            `json:"picked"`
	X        int             `json:"x"` // where it floats
	Y        int             `json:"y"`
	Placed   bool            `json:"placed"`
	Vertical bool            `json:"vertical"`
	Zoom     float64         `json:"zoom"`
	Hidden   map[string]bool `json:"hidden"`
	Free     bool            `json:"free"`  // stands exactly where it was let go, free place or not
	Look     int             `json:"look"`  // 0 fits itself; 1 rings and computer, 2 rings, 3 lines, 4 numbers
	Strip    bool            `json:"strip"` // off the taskbar: a strip instead of the small window
	Wide     float64         `json:"wide"`  // how wide the small window was pulled; 0: as it comes
	Loose    bool            `json:"loose"` // off the taskbar: other windows may cover it; otherwise it is held in front
}

// Settings is all that is kept, in one small file on this computer.
type Settings struct {
	Bars   map[string]*BarSet `json:"bars"`         // by the monitor's name in Windows
	Shown  map[string]int64   `json:"shown"`        // warnings that have been shown
	Seen   map[string]int64   `json:"seen"`         // warnings that have been looked at
	Theme  string             `json:"theme"`        // "", as the taskbar is; "dark"; "light"
	Fade   int                `json:"fade"`         // how far a strip or window off the taskbar lets the screen through
	Kept   map[string]*Kept   `json:"kept"`         // the numbers put in by hand
	Pet    string             `json:"pet"`          // "": the cat; "off"; or a drawing of the person's own, by its file's name
	Lang   string             `json:"lang"`         // "", as Windows is; "ko"; "en"
	Quiet  bool               `json:"quiet"`        // does not ask GitHub for new versions
	NoNews bool               `json:"no_news"`      // does not fetch the news
	NoWho  bool               `json:"hide_account"` // the accounts' names and plans are not shown
	Mute   bool               `json:"mute"`         // the animal says nothing but that there is a new version
	Ver    int                `json:"ver"`
	old    *BarSet            // from the first version, which knew one strip only
}

func newBarSet() *BarSet {
	b := &BarSet{At: -1, Vertical: true, Zoom: 1, Hidden: map[string]bool{}}
	for _, k := range startsHidden {
		b.Hidden[k] = true
	}
	return b
}

func (b *BarSet) mend() *BarSet {
	if b.Hidden == nil {
		b.Hidden = map[string]bool{}
	}
	if b.Zoom < .8 || b.Zoom > 2 {
		b.Zoom = 1
	}
	return b
}

// soundOf gives the first of a file and its earlier copy that is whole: a computer can go off in the middle of writing.
func soundOf(list ...[]byte) []byte {
	for _, b := range list {
		if json.Valid(b) && strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
			return b
		}
	}
	return nil
}

func readSettings(b []byte) Settings {
	var s Settings
	json.Unmarshal(b, &s)
	if s.Bars == nil {
		s.Bars = map[string]*BarSet{}
		first := struct {
			Dock *bool `json:"dock"`
			*BarSet
		}{BarSet: newBarSet()}
		if json.Unmarshal(b, &first) == nil && first.Dock != nil {
			first.Float = !*first.Dock
			s.old = first.BarSet.mend()
		}
	}
	for k, v := range s.Bars {
		if v == nil {
			delete(s.Bars, k)
			continue
		}
		v.mend()
	}
	if s.Ver < 4 { // from here on: GPT and Claude, and Grok for those who turn it on
		s.Ver = 4
		for _, v := range s.Bars {
			v.Hidden["grok"] = true
		}
		if s.old != nil {
			s.old.Hidden["grok"] = true
		}
	}
	if s.Ver < 5 { // more to choose from: the new ones wait until they are turned on
		s.Ver = 5
		all := []*BarSet{s.old}
		for _, v := range s.Bars {
			all = append(all, v)
		}
		for _, v := range all {
			for _, k := range startsHidden {
				if v != nil && k != "grok" {
					v.Hidden[k] = true
				}
			}
		}
	}
	if s.Ver < 6 { // GitHub Actions, off until it is turned on
		s.Ver = 6
		if s.old != nil {
			s.old.Hidden["actions"] = true
		}
		for _, v := range s.Bars {
			v.Hidden["actions"] = true
		}
	}
	if s.Ver < 7 { // the news comes from GitHub: who turned off asking it for versions is not asked anew
		s.Ver, s.NoNews = 7, s.Quiet
	}
	if s.Kept == nil {
		s.Kept = map[string]*Kept{}
	}
	for k, v := range s.Kept {
		if v == nil {
			delete(s.Kept, k)
		}
	}
	if s.Seen == nil {
		s.Seen = map[string]int64{}
	}
	if s.Shown == nil {
		s.Shown = map[string]int64{}
	}
	return s
}

// of gives the choices for a monitor; a monitor seen for the first time starts with its strip on.
func (s *Settings) of(key string, primary bool) *BarSet {
	if b := s.Bars[key]; b != nil {
		return b
	}
	b := newBarSet()
	if primary && s.old != nil {
		b, s.old = s.old, nil
	}
	s.Bars[key] = b
	return b
}

// area is a monitor's rectangle.
type area struct{ L, T, R, B int32 }

// monitorNames calls each monitor by where it stands against the main one, the way a person would.
func monitorNames(all []area, primary int) []string {
	out, seen := make([]string, len(all)), map[string]int{}
	for i, m := range all {
		name := "주 모니터"
		if i != primary && primary >= 0 && primary < len(all) {
			p := all[primary]
			dx, dy := (m.L+m.R)/2-(p.L+p.R)/2, (m.T+m.B)/2-(p.T+p.B)/2
			switch {
			case m.R <= p.L || (dx < 0 && m.B > p.T && m.T < p.B):
				name = "왼쪽 모니터"
			case m.L >= p.R || (dx > 0 && m.B > p.T && m.T < p.B):
				name = "오른쪽 모니터"
			case dy < 0:
				name = "위쪽 모니터"
			default:
				name = "아래쪽 모니터"
			}
		}
		name = tr(name)
		if seen[name]++; seen[name] > 1 {
			name = fmt.Sprintf("%s %d", name, seen[name])
		}
		out[i] = name
	}
	return out
}

func sameGaps(a, b []Gap) bool { return strings.EqualFold(fmt.Sprint(a), fmt.Sprint(b)) }
