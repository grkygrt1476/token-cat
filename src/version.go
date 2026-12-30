package main

import (
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Edition is one version of this program: kept on this computer, offered on GitHub, or both.
type Edition struct {
	Num    string    `json:"num"`
	Date   time.Time `json:"date"`
	Notes  string    `json:"notes"`
	URL    string    `json:"-"` // of the program file, when GitHub has one that can be checked
	Digest string    `json:"-"` // its SHA-256, as GitHub worked it out
	Size   int64     `json:"-"`
	Have   bool      `json:"-"` // a copy is on this computer
}

var reNum = regexp.MustCompile(`^\d+(\.\d+){1,3}$`)

// newer says whether version a comes after version b.
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(x) || i < len(y); i++ {
		m, n := 0, 0
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

// plainNotes makes a release's text readable without its marks.
func plainNotes(s string) string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		l = strings.TrimSpace(strings.NewReplacer("**", "", "`", "").Replace(l))
		if l = strings.TrimSpace(strings.TrimLeft(l, "#")); l == "" || strings.HasPrefix(l, "<!--") || strings.HasPrefix(l, "Full Changelog") {
			continue
		}
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") {
			l = "· " + l[2:]
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// ownNotes is the part of a version's text in the language of the screen: Korean first, then a line that says English, then that.
func ownNotes(s string) string {
	ko, en, both := strings.Cut("\n"+s+"\n", "\nEnglish\n")
	if both && inEnglish.Load() {
		ko = en
	}
	return strings.TrimSpace(ko)
}

// assetEnd is how the name of this system's file ends among a release's files.
var assetEnd = ".exe"

// readReleases takes GitHub's list of a repository's releases. A program file counts only when it lies in that repository's own
// releases and GitHub gives its SHA-256, so that a download can be checked.
func readReleases(b []byte, repo string) ([]Edition, error) {
	var raw []struct {
		Tag    string    `json:"tag_name"`
		Body   string    `json:"body"`
		Draft  bool      `json:"draft"`
		Pre    bool      `json:"prerelease"`
		Date   time.Time `json:"published_at"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
			Size   int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, errors.New("GitHub 응답 오류")
	}
	var out []Edition
	for _, r := range raw {
		e := Edition{Num: strings.TrimPrefix(strings.TrimPrefix(r.Tag, "v"), "V"), Date: r.Date, Notes: plainNotes(r.Body)}
		if r.Draft || r.Pre || !reNum.MatchString(e.Num) {
			continue
		}
		for _, x := range r.Assets {
			d := strings.ToLower(strings.TrimPrefix(x.Digest, "sha256:"))
			if strings.HasSuffix(strings.ToLower(x.Name), assetEnd) && len(d) == 64 && strings.HasPrefix(x.URL, "https://github.com/"+repo+"/releases/download/") {
				e.URL, e.Digest, e.Size = x.URL, d, x.Size
				break
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// joinEditions puts the kept and the offered versions into one list, the latest first.
func joinEditions(kept, offered []Edition) []Edition {
	at, out := map[string]int{}, []Edition{}
	for _, e := range offered {
		if e.URL == "" {
			continue
		}
		at[e.Num] = len(out)
		out = append(out, e)
	}
	for _, e := range kept {
		if i, ok := at[e.Num]; ok {
			out[i].Have = true
			continue
		}
		e.Have = true
		at[e.Num] = len(out)
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return newer(out[i].Num, out[j].Num) })
	return out
}

// freshest is the latest version when it comes after the present one, or nothing.
func freshest(list []Edition, now string) string {
	if len(list) > 0 && newer(list[0].Num, now) {
		return list[0].Num
	}
	return ""
}

// wrap breaks words into lines that fit.
func wrap(t Texter, s string, px, room float64, most int) (out []string) {
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			q := strings.TrimSpace(line + " " + w)
			if t.Width(q, px, false) > room && line != "" {
				out = append(out, line)
				q = w
			}
			line = q
		}
		if line != "" {
			out = append(out, line)
		}
	}
	for i := range out {
		out[i] = fitText(t, out[i], px, room)
	}
	if len(out) > most {
		out = append(out[:most-1], "…")
	}
	return
}
