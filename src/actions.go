package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

// GitHub Actions on private repositories: a plan includes an amount of it each month. GitHub's own command line program is asked, which
// signs in by itself; its token is never seen here.

// included is what a personal plan holds each month, in dollars: GitHub counts it in money, since each kind of machine has its price.
// https://docs.github.com/en/billing/concepts/product-billing/github-actions
var included = map[string]float64{"free": 12, "pro": 18}

// withoutTokens leaves out tokens set for other programs: gh would use them in place of the account it is signed in to.
func withoutTokens(env []string) (list []string) {
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(k) {
		case "GH_TOKEN", "GITHUB_TOKEN", "GH_HOST":
			continue
		}
		list = append(list, kv)
	}
	return
}

func askGitHub(p string, args ...string) ([]byte, error) {
	ctx, stop := context.WithTimeout(context.Background(), 45*time.Second)
	defer stop()
	var out, errText bytes.Buffer
	c := quiet(ctx, p, append([]string{"api", "--hostname", "github.com"}, args...)...)
	c.Env, c.Stdout, c.Stderr = withoutTokens(os.Environ()), &out, &errText
	if err := c.Run(); err != nil {
		logLine("actions: " + shortTo(errText.String(), 300))
		return nil, ghWhy(errText.String())
	}
	return out.Bytes(), nil
}

// ghWhy tells a missing sign-in, or one that does not cover the usage, from other trouble.
func ghWhy(said string) error {
	low := strings.ToLower(said)
	for _, w := range []string{"gh auth login", "gh auth refresh", "scope", "http 401", "http 403", "http 404"} {
		if strings.Contains(low, w) && !strings.Contains(low, "rate limit") {
			return errLogin
		}
	}
	return errors.New("GitHub CLI 응답 없음")
}

func readActions() ([]Meter, string, error) { return actionsFrom(program("actions"), time.Now()) }

func actionsFrom(p string, now time.Time) ([]Meter, string, error) {
	if p == "" {
		return nil, "", errMissing
	}
	who, err := askGitHub(p, "user")
	if err != nil {
		return nil, "", err
	}
	login, plan := ghAccount(who)
	if login == "" {
		return nil, "", errors.New("GitHub 응답 오류")
	}
	if plan == "" { // GitHub names the plan only to a sign-in that covers it
		return nil, "", errLogin
	}
	all, ok := included[strings.ToLower(plan)]
	if !ok {
		logLine("actions: plan " + short(plan))
		return nil, "", errors.New("한도가 없는 계정입니다")
	}
	month := now.UTC().Format("year=2006&month=1")
	usage, err := askGitHub(p, "users/"+login+"/settings/billing/usage?"+month)
	if err != nil {
		return nil, "", err
	}
	public, err := askGitHub(p, "users/"+login+"/repos?type=owner&per_page=100", "--paginate", "--jq", ".[] | select(.private | not) | .full_name")
	if err != nil {
		return nil, "", err
	}
	spent, err := actionsSpent(usage, strings.Fields(string(public)))
	if err != nil {
		return nil, "", err
	}
	u := now.UTC()
	reset := time.Date(u.Year(), u.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	return []Meter{{Label: "월간", Hours: 730, Used: clamp(spent/all*100, 0, 100), Reset: reset}}, titled(plan), nil
}

func ghAccount(b []byte) (login, plan string) {
	var r struct {
		Login string `json:"login"`
		Plan  struct {
			Name string `json:"name"`
		} `json:"plan"`
	}
	json.Unmarshal(b, &r)
	return r.Login, r.Plan.Name
}

// actionsSpent adds up what the machines cost before the plan paid for it. Public repositories are free and storage has a limit of its
// own, so neither counts.
func actionsSpent(b []byte, public []string) (sum float64, err error) {
	var r struct {
		Items *[]struct {
			Product string  `json:"product"`
			Unit    string  `json:"unitType"`
			Repo    string  `json:"repositoryName"`
			Gross   float64 `json:"grossAmount"`
		} `json:"usageItems"`
	}
	if json.Unmarshal(b, &r) != nil || r.Items == nil {
		return 0, errors.New("GitHub 응답 오류")
	}
	name := func(s string) string { return strings.ToLower(s[strings.LastIndex(s, "/")+1:]) } // with or without its owner
	free := map[string]bool{}
	for _, p := range public {
		free[name(p)] = true
	}
	for _, x := range *r.Items {
		if strings.EqualFold(x.Product, "actions") && strings.EqualFold(x.Unit, "minutes") && !free[name(x.Repo)] {
			sum += x.Gross
		}
	}
	return
}
