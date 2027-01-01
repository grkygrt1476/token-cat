package main

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

// News about the subscriptions: limits that were reset or changed, offers that end. It is one plain file in this program's repository,
// docs/news.json, the same for everyone; the program fetches it and tells nobody anything. Each item names its source and says whether
// that is the company itself or only talk.

const (
	newsEvery = time.Hour
	newsLasts = 7 * 24 * time.Hour // an item without an end of its own
	newsLong  = 48                 // letters in a line, so that a balloon holds it with its source
)

// NewsItem is one piece of news as it stands in the file.
type NewsItem struct {
	ID      string    `json:"id"`
	Service string    `json:"service"` // as in model.go; "" is for everyone
	Kind    string    `json:"kind"`    // "confirmed": the company says so; "rumor": anything else
	Ko      string    `json:"ko"`
	En      string    `json:"en"`
	Source  string    `json:"source"` // who says it, for the eye
	URL     string    `json:"url"`
	Date    time.Time `json:"date"`
	Until   time.Time `json:"until"` // when it is over; may be left out
}

type newsState struct {
	list  []NewsItem
	asked time.Time
	busy  bool
}

// fault says what is wrong with an item, or nothing.
func (n NewsItem) fault() string {
	switch {
	case n.ID == "" || len(n.ID) > 60:
		return "id"
	case n.Kind != "confirmed" && n.Kind != "rumor":
		return "kind"
	case !strings.HasPrefix(n.URL, "https://") || strings.ContainsAny(n.URL, " \"\r\n\t"):
		return "url"
	case n.Source == "" || len([]rune(n.Source)) > 20:
		return "source"
	case n.Date.IsZero() || !n.Until.IsZero() && !n.Until.After(n.Date):
		return "date"
	}
	for _, s := range []string{n.Ko, n.En} {
		if s == "" || len([]rune(s)) > newsLong*2 || strings.ContainsAny(s, "\r\n\t") {
			return "text"
		}
	}
	return ""
}

// fresh says that an item still holds.
func (n NewsItem) fresh(now time.Time) bool {
	end := n.Until
	if end.IsZero() {
		end = n.Date.Add(newsLasts)
	}
	return !now.Before(n.Date) && now.Before(end)
}

// says is the item in the language of the screen, with its source; a rumor is called one.
func (n NewsItem) says() string {
	text, kind := n.Ko, "소식"
	if inEnglish.Load() {
		text = n.En
	}
	if n.Kind == "rumor" {
		kind = "소문"
	}
	return tr(kind) + " · " + text + " (" + n.Source + ")"
}

// readNews takes the file. An item with a fault is left out, so that it does not take the others with it.
func readNews(b []byte) ([]NewsItem, error) {
	var raw struct {
		Items []json.RawMessage `json:"items"`
	}
	if json.Unmarshal(b, &raw) != nil {
		return nil, errors.New("news.json")
	}
	var out []NewsItem
	for _, r := range raw.Items {
		var n NewsItem
		if json.Unmarshal(r, &n) == nil && n.fault() == "" {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out, nil
}

// newsFor is what matters now to someone who sees these services, the latest first.
func newsFor(list []NewsItem, services []*Service, now time.Time) (out []Note) {
	for _, n := range list {
		if !n.fresh(now) || len(out) == 5 {
			continue
		}
		note := Note{ID: "news:" + n.ID, Text: n.says(), Link: n.URL}
		for _, s := range services {
			if s.Key == n.Service {
				note.Key, note.Color = s.Key, s.Color
			}
		}
		if n.Service == "" || note.Key != "" {
			out = append(out, note)
		}
	}
	return
}

// newsNow is that for what is shown on this computer.
func (a *app) newsNow() []Note {
	l := a.look(nil)
	a.mu.Lock()
	defer a.mu.Unlock()
	return newsFor(a.news.list, l.Services, l.Now)
}

// lookForNews fetches the file, unless that was done a short while ago or is turned off.
func (a *app) lookForNews() {
	a.mu.Lock()
	if a.news.busy || a.set.NoNews || repo == "" || time.Since(a.news.asked) < newsEvery {
		a.mu.Unlock()
		return
	}
	a.news.busy, a.news.asked = true, time.Now()
	a.mu.Unlock()
	go func() {
		var b strings.Builder
		var got []NewsItem
		err := fetch("https://raw.githubusercontent.com/"+repo+"/main/docs/news.json", 256<<10, &b)
		if err == nil {
			got, err = readNews([]byte(b.String()))
		}
		if err != nil {
			logLine("소식 확인: " + err.Error())
		}
		a.mu.Lock()
		if a.news.busy = false; err == nil {
			a.news.list = got
		}
		a.mu.Unlock()
	}()
}

// sayNews has the animal tell what it has not told yet, each item once. Without an animal, or with its balloons off, the menu has them.
func (a *app) sayNews(s *strip) {
	if a.set.NoNews || !a.canTalk(s) || a.look(s).New != "" {
		return
	}
	var fresh []Note
	for _, n := range a.newsNow() {
		if a.set.Shown[n.ID] == 0 && len(fresh) < 3 {
			fresh = append(fresh, n)
		}
	}
	if len(fresh) == 0 {
		return
	}
	for _, n := range fresh {
		a.set.Shown[n.ID] = time.Now().Unix()
	}
	a.save()
	a.tell(s, fresh)
	a.bubbleTill = time.Now().Add(15 * time.Second) // longer than its small talk: this is to be read
}
