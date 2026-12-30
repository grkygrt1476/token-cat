package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The numbers come from each service's own official program, asked the way its own window asks.
// Nothing here opens, copies or sends a password, a cookie or a sign-in token.

var errMissing, errLogin = errors.New("missing"), errors.New("login")

// noPlan is said of an account that is signed in and has no subscription: another account may have one.
const noPlan = "구독 한도 정보가 없는 계정입니다"

func home(parts ...string) string {
	h, _ := os.UserHomeDir()
	return filepath.Join(append([]string{h}, parts...)...)
}

func isFile(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

func firstFile(list ...string) string {
	for _, p := range list {
		if p != "" && isFile(p) {
			return p
		}
	}
	return ""
}

func onPath(name string) string { p, err := exec.LookPath(name); _ = err; return p }

func newest(patterns ...string) string {
	var l []string
	for _, p := range patterns {
		m, _ := filepath.Glob(p)
		l = append(l, m...)
	}
	sort.Slice(l, func(i, j int) bool {
		a, _ := os.Stat(l[i])
		b, _ := os.Stat(l[j])
		return a != nil && b != nil && a.ModTime().After(b.ModTime())
	})
	if len(l) > 0 {
		return l[0]
	}
	return ""
}

// inApp finds the program that a company's desktop app keeps for itself, for those who have the app and installed nothing else.
// The app puts each version in a folder of its own, and newer apps one more folder below that.
func inApp(folder string, file ...string) string {
	end := filepath.Join(file...)
	return newest(filepath.Join(folder, "*", end), filepath.Join(folder, "*", "*", end))
}

func signedOut(s string) bool {
	s = strings.ToLower(s)
	for _, w := range []string{"not logged in", "/login", "please log in", "sign in", "logged out", "authentication required", "unauthorized", "unauthenticated", "not authenticated", "401"} {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func short(s string) string { return shortTo(s, 80) }

func shortTo(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		s = string(r[:n])
	}
	return s
}

func readClaude() ([]Meter, string, error) {
	p := program("claude")
	if p == "" {
		return nil, "", errMissing
	}
	ctx, stop := context.WithTimeout(context.Background(), 60*time.Second)
	defer stop()
	args := []string{"-p", "/usage", "--output-format", "json", "--strict-mcp-config", "--no-session-persistence"}
	if onMac || strings.HasSuffix(strings.ToLower(p), ".exe") {
		args = append(args, "--settings", `{"disableAllHooks":true}`)
	}
	var errText strings.Builder
	c := quiet(ctx, p, args...)
	c.Env, c.Stderr = subscriptionEnv(os.Environ()), &errText
	out, err := c.Output()
	if m := claudeMeters(string(out), time.Now()); len(m) > 0 {
		return m, "", nil
	}
	all := string(out) + " " + errText.String()
	logLine("claude: " + short(claudeWords(string(out))+" "+errText.String()))
	if signedOut(all) {
		return nil, "", errLogin
	}
	if err != nil {
		return nil, "", errors.New("Claude Code 응답 없음")
	}
	return nil, "", claudeWhy(claudeStatus(p))
}

// subscriptionEnv leaves out what makes Claude Code use an API key, a fixed token or a cloud provider in place of the subscription
// it is signed in to: with any of them set, it answers without limits.
func subscriptionEnv(env []string) (list []string) {
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(k) {
		case "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY":
			continue
		}
		list = append(list, kv)
	}
	return
}

// claudeStatus asks Claude Code how it is signed in.
func claudeStatus(p string) []byte {
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	c := quiet(ctx, p, "auth", "status", "--json")
	c.Env = subscriptionEnv(os.Environ())
	out, _ := c.Output() // signed out, it still answers, with exit code 1
	return out
}

// claudeWhy says why there were no limits. Signed out or on an API key, Claude Code answers /usage with a cost of $0 and no error,
// so only its sign-in tells that apart from an account without a subscription.
func claudeWhy(status []byte) error {
	var r struct {
		In   *bool  `json:"loggedIn"`
		Way  string `json:"authMethod"`
		Kind string `json:"subscriptionType"`
	}
	if json.Unmarshal(status, &r) != nil || r.In == nil {
		return errors.New("Claude 한도를 불러오지 못했습니다")
	}
	logLine("claude: signed in " + strconv.FormatBool(*r.In) + ", " + short(r.Way+" "+r.Kind))
	switch {
	case !*r.In, r.Way != "" && r.Way != "claude.ai":
		return errLogin
	case r.Kind == "":
		return errors.New(noPlan)
	}
	return errors.New("Claude 한도를 불러오지 못했습니다")
}

// talk says hello to a program that speaks one JSON message a line, asks one question and hangs up.
func talk(p string, args []string, hello, between, ask map[string]any) (map[string]any, error) {
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	c := quiet(ctx, p, args...)
	in, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	c.Stderr = io.Discard
	if err := c.Start(); err != nil {
		return nil, err
	}
	defer func() { in.Close(); c.Process.Kill(); c.Wait() }()
	send := func(m map[string]any) { b, _ := json.Marshal(m); in.Write(append(b, '\n')) }
	send(hello)
	r := bufio.NewReaderSize(out, 1<<16)
	for {
		line, err := r.ReadBytes('\n')
		var m struct {
			ID     any             `json:"id"`
			Result map[string]any  `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(line, &m) == nil {
			id, _ := m.ID.(float64)
			if (id == 1 || id == 2) && len(m.Error) > 0 && string(m.Error) != "null" {
				return nil, errors.New(string(m.Error))
			}
			if id == 1 {
				if between != nil {
					send(between)
				}
				send(ask)
			}
			if id == 2 {
				return m.Result, nil
			}
		}
		if err != nil {
			return nil, errors.New("응답 없음")
		}
	}
}

func readCodex() ([]Meter, string, error) {
	p := program("codex")
	if p == "" {
		return nil, "", errMissing
	}
	info := map[string]any{"name": "token_cat", "title": "TokenCat", "version": version}
	r, err := talk(p, []string{"app-server"},
		map[string]any{"id": 1, "method": "initialize", "params": map[string]any{"clientInfo": info}},
		map[string]any{"method": "initialized"},
		map[string]any{"id": 2, "method": "account/rateLimits/read"})
	if err != nil {
		logLine("codex: " + short(err.Error()))
		if signedOut(err.Error()) {
			return nil, "", errLogin
		}
		return nil, "", errors.New("Codex 응답 없음")
	}
	m, plan := codexMeters(r, time.Now())
	if len(m) == 0 {
		return nil, "", errors.New("Codex 한도 정보 없음")
	}
	if plan != "" {
		plan = strings.ToUpper(plan[:1]) + plan[1:]
	}
	return m, plan, nil
}

// readGemini asks Google's Antigravity CLI, which has a command for this since 1.5.22.
func readGemini() ([]Meter, string, error) {
	p := program("gemini")
	if p == "" {
		return nil, "", errMissing
	}
	ctx, stop := context.WithTimeout(context.Background(), 60*time.Second)
	defer stop()
	var errText strings.Builder
	c := quiet(ctx, p, "usage", "--json")
	c.Stderr = &errText
	out, err := c.Output()
	if m := looseMeters(string(out), 168, time.Now()); len(m) > 0 {
		return m, "", nil
	}
	all := string(out) + " " + errText.String()
	logLine("gemini: " + shortTo(all, 400))
	low := strings.ToLower(all)
	switch {
	case signedOut(all):
		return nil, "", errLogin
	case strings.Contains(low, "unknown command"), strings.Contains(low, "unknown flag"), strings.Contains(low, "unrecognized"):
		return nil, "", errors.New("Antigravity CLI 업데이트 필요")
	case err != nil:
		return nil, "", errors.New("Antigravity CLI 응답 없음")
	}
	return nil, "", errors.New("Gemini 한도 정보 없음")
}

// readCopilot asks GitHub's Copilot CLI the way GitHub's own SDK does: messages with a length in front, over the program's input and output.
func readCopilot() ([]Meter, string, error) {
	p := program("copilot")
	if p == "" {
		return nil, "", errMissing
	}
	ctx, stop := context.WithTimeout(context.Background(), 45*time.Second)
	defer stop()
	c := quiet(ctx, p, "--headless", "--no-auto-update", "--stdio")
	in, err := c.StdinPipe()
	if err != nil {
		return nil, "", err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	c.Stderr = io.Discard
	if c.Start() != nil {
		return nil, "", errors.New("Copilot CLI 실행 실패")
	}
	defer func() { in.Close(); time.Sleep(300 * time.Millisecond); c.Process.Kill(); c.Wait() }()
	r, err := askFramed(in, out, "token-cat", version, "account.getQuota")
	if err != nil {
		logLine("copilot: " + shortTo(err.Error(), 300))
		if signedOut(err.Error()) {
			return nil, "", errLogin
		}
		return nil, "", errors.New("Copilot CLI 응답 없음")
	}
	m := copilotMeters(r, time.Now())
	if len(m) == 0 {
		return nil, "", errors.New("한도가 없는 계정입니다")
	}
	return m, "", nil
}

func titled(s string) string {
	if s = strings.TrimSpace(s); s == "" || strings.EqualFold(s, "unknown") {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// whoIs asks the official program whose account it is signed in to, and on what plan. What it answers is shown and kept nowhere.
func whoIs(key string) (account, plan string) {
	p := program(key)
	if p == "" {
		return
	}
	switch key {
	case "claude":
		return claudeAccount(claudeStatus(p))
	case "codex":
		info := map[string]any{"name": "token_cat", "title": "TokenCat", "version": version}
		r, err := talk(p, []string{"app-server"},
			map[string]any{"id": 1, "method": "initialize", "params": map[string]any{"clientInfo": info}},
			map[string]any{"method": "initialized"},
			map[string]any{"id": 2, "method": "account/read", "params": map[string]any{"refreshToken": false}})
		if err != nil {
			return
		}
		who := anyMap(r["account"])
		account, _ = who["email"].(string)
		plan, _ = who["planType"].(string)
		return account, titled(plan)
	case "actions":
		if b, err := askGitHub(p, "user"); err == nil {
			account, plan = ghAccount(b)
		}
		return account, titled(plan)
	case "copilot":
		ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		c := quiet(ctx, p, "--headless", "--no-auto-update", "--stdio")
		in, err1 := c.StdinPipe()
		out, err2 := c.StdoutPipe()
		if err1 != nil || err2 != nil || c.Start() != nil {
			return
		}
		defer func() { in.Close(); time.Sleep(300 * time.Millisecond); c.Process.Kill(); c.Wait() }()
		if r, err := askFramed(in, out, "token-cat", version, "auth.getStatus"); err == nil {
			account, _ = r["login"].(string)
		}
	}
	return
}

// claudeAccount reads what "claude auth status" prints.
func claudeAccount(b []byte) (account, plan string) {
	var r struct {
		In    bool   `json:"loggedIn"`
		Email string `json:"email"`
		Kind  string `json:"subscriptionType"`
	}
	if json.Unmarshal(b, &r) != nil || !r.In {
		return
	}
	if r.Kind != "" {
		plan = strings.ToUpper(r.Kind[:1]) + r.Kind[1:]
	}
	return r.Email, plan
}

func readGrok() ([]Meter, string, error) {
	p := program("grok")
	if p == "" {
		return nil, "", errMissing
	}
	var last error
	stdio := []string{"agent", "stdio"}
again:
	// newer builds take the protocol's version as a number, older ones as text; some want empty params
	for _, way := range []struct {
		v      any
		params bool
	}{{1, true}, {1, false}, {"1", false}, {"1", true}} {
		ask := map[string]any{"jsonrpc": "2.0", "id": 2, "method": "_x.ai/billing"}
		if way.params {
			ask["params"] = map[string]any{}
		}
		r, err := talk(p, stdio, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{
			"protocolVersion":    way.v,
			"clientCapabilities": map[string]any{"fs": map[string]any{"readTextFile": false, "writeTextFile": false}, "terminal": false},
			"clientInfo":         map[string]any{"name": "token-cat", "title": "TokenCat", "version": version},
		}}, nil, ask)
		if err == nil {
			if m, plan := grokMeters(r); len(m) > 0 {
				return m, plan, nil
			}
			return nil, "", errors.New("Grok 한도 정보 없음")
		}
		last = err
		low := strings.ToLower(err.Error())
		if !strings.Contains(low, "param") && !strings.Contains(low, "version") && !strings.Contains(low, "invalid") && !strings.Contains(low, "expected") {
			break
		}
	}
	logLine("grok: " + strings.Join(stdio, " ") + ": " + short(last.Error()))
	if signedOut(last.Error()) {
		return nil, "", errLogin
	}
	if len(stdio) == 2 { // since 2.0, which took over Cursor's engine, the same door has another name too
		stdio = []string{"acp"}
		goto again
	}
	return nil, "", errors.New("Grok 응답 없음")
}
