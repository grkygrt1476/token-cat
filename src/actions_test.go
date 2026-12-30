package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const usageAnswer = `{"usageItems":[
{"date":"2026-12-01","product":"Actions","sku":"Actions Linux","quantity":500,"unitType":"Minutes","pricePerUnit":0.006,"grossAmount":3,"discountAmount":3,"netAmount":0,"repositoryName":"me/secret"},
{"date":"2026-12-02","product":"actions","sku":"actions_windows","quantity":150,"unitType":"minutes","pricePerUnit":0.01,"grossAmount":1.5,"discountAmount":1.5,"netAmount":0,"repositoryName":"other"},
{"date":"2026-12-02","product":"Actions","sku":"Actions Linux","quantity":9000,"unitType":"Minutes","pricePerUnit":0.006,"grossAmount":54,"discountAmount":54,"netAmount":0,"repositoryName":"me/Open"},
{"date":"2026-12-02","product":"Actions","sku":"Actions storage","quantity":9,"unitType":"GigabyteHours","grossAmount":7,"repositoryName":"me/secret"},
{"date":"2026-12-02","product":"Copilot","sku":"x","quantity":9,"unitType":"Minutes","grossAmount":7,"repositoryName":""}]}`

func TestActionsSpent(t *testing.T) {
	if got, err := actionsSpent([]byte(usageAnswer), []string{"me/open"}); err != nil || got != 4.5 {
		t.Error(got, err)
	}
	if got, err := actionsSpent([]byte(`{"usageItems":[]}`), nil); err != nil || got != 0 {
		t.Error("nothing used yet", got, err)
	}
	if _, err := actionsSpent([]byte(`{"message":"x"}`), nil); err == nil {
		t.Error("another answer passes for no usage")
	}
}

// A stand-in for gh answers the way GitHub documents it.
func TestActionsFrom(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in is a shell script")
	}
	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC)
	gh := func(user string) string {
		p := filepath.Join(t.TempDir(), "gh")
		os.WriteFile(p, []byte("#!/bin/sh\n[ -z \"$GH_TOKEN\" ] || exit 9\ncase \"$4\" in\nuser) "+user+" ;;\n'users/me/settings/billing/usage?year=2026&month=12') cat <<'X'\n"+usageAnswer+"\nX\n;;\nusers/me/repos*) echo me/Open ;;\n*) exit 8 ;;\nesac\n"), 0o755)
		return p
	}
	t.Setenv("GH_TOKEN", "for something else")
	m, plan, err := actionsFrom(gh(`echo '{"login":"me","plan":{"name":"pro"}}'`), now)
	if err != nil || plan != "Pro" || len(m) != 1 || m[0].Used != 25 || !m[0].Reset.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error(m, plan, err)
	}
	for name, x := range map[string]struct {
		user string
		want error
	}{
		"signed out":       {"echo 'To get started with GitHub CLI, please run:  gh auth login' >&2; exit 4", errLogin},
		"without the plan": {`echo '{"login":"me"}'`, errLogin},
	} {
		if _, _, err := actionsFrom(gh(x.user), now); !errors.Is(err, x.want) {
			t.Error(name, err)
		}
	}
	if _, _, err := actionsFrom(gh("echo 'error connecting to api.github.com' >&2; exit 1"), now); err == nil || errors.Is(err, errLogin) {
		t.Error("offline is not signed out", err)
	}
	if _, _, err := actionsFrom("", now); !errors.Is(err, errMissing) {
		t.Error("no program", err)
	}
	if errors.Is(ghWhy("gh: API rate limit exceeded (HTTP 403)"), errLogin) {
		t.Error("a rate limit is not a missing sign-in")
	}
}

func TestActionsStartHidden(t *testing.T) {
	s := readSettings([]byte(`{"ver":5,"bars":{"x":{"hidden":{"grok":false}}}}`))
	if !s.Bars["x"].Hidden["actions"] || s.Bars["x"].Hidden["grok"] {
		t.Error(s.Bars["x"].Hidden)
	}
	if again := readSettings([]byte(`{"ver":6,"bars":{"x":{"hidden":{"actions":false}}}}`)); again.Bars["x"].Hidden["actions"] {
		t.Error("turned on, it stays on")
	}
}
