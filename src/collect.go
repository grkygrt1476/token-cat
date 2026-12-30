//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// The numbers come from each service's own official program, asked the way its own window asks.
// Nothing here opens, copies or sends a password, a cookie or a sign-in token.

var errMissing, errLogin = errors.New("missing"), errors.New("login")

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

func newest(pattern string) string {
	l, _ := filepath.Glob(pattern)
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

func program(key string) string {
	local := os.Getenv("LOCALAPPDATA")
	switch key {
	case "claude":
		return firstFile(home(".local", "bin", "claude.exe"), filepath.Join(local, "Microsoft", "WinGet", "Links", "claude.exe"), onPath("claude"))
	case "codex":
		return firstFile(newest(home(".codex", "packages", "standalone", "releases", "*", "bin", "codex.exe")), newest(home(".codex", "packages", "standalone", "releases", "*", "codex.exe")),
			filepath.Join(local, "Programs", "OpenAI", "Codex", "bin", "codex.exe"), onPath("codex"))
	case "grok":
		return firstFile(home(".grok", "bin", "grok.exe"), onPath("grok"))
	case "gemini":
		return firstFile(filepath.Join(local, "agy", "bin", "agy.exe"), onPath("agy"))
	case "copilot":
		p := onPath("copilot")
		if low := strings.ToLower(p); strings.Contains(low, "copilotcli") || strings.Contains(low, "copilot-chat") {
			p = "" // VS Code's stand-in, which only offers to install the real one
		}
		return firstFile(filepath.Join(local, "Microsoft", "WinGet", "Links", "copilot.exe"), newest(filepath.Join(local, "Microsoft", "WinGet", "Packages", "GitHub.Copilot_*", "copilot.exe")), p)
	}
	return ""
}

func quiet(ctx context.Context, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...)
	c.Dir = home()
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // no console window
	return c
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
	if strings.HasSuffix(strings.ToLower(p), ".exe") {
		args = append(args, "--settings", `{"disableAllHooks":true}`)
	}
	var errText strings.Builder
	c := quiet(ctx, p, args...)
	c.Stderr = &errText
	out, err := c.Output()
	if m := claudeMeters(string(out), time.Now()); len(m) > 0 {
		return m, "", nil
	}
	all := string(out) + " " + errText.String()
	logLine("claude: " + short(all))
	if signedOut(all) {
		return nil, "", errLogin
	}
	if err != nil {
		return nil, "", errors.New("Claude Code가 답하지 않습니다")
	}
	return nil, "", errors.New("구독 한도가 나오지 않는 계정입니다")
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
			return nil, errors.New("답이 없습니다")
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
		return nil, "", errors.New("Codex가 답하지 않습니다")
	}
	m, plan := codexMeters(r, time.Now())
	if len(m) == 0 {
		return nil, "", errors.New("Codex가 한도를 알려주지 않습니다")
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
		return nil, "", errors.New("Antigravity CLI를 새 버전으로 올려 주세요")
	case err != nil:
		return nil, "", errors.New("Antigravity CLI가 답하지 않습니다")
	}
	return nil, "", errors.New("Gemini 한도를 찾지 못했습니다")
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
		return nil, "", errors.New("Copilot CLI가 켜지지 않습니다")
	}
	defer func() { in.Close(); time.Sleep(300 * time.Millisecond); c.Process.Kill(); c.Wait() }()
	r, err := askFramed(in, out, "token-cat", version, "account.getQuota")
	if err != nil {
		logLine("copilot: " + shortTo(err.Error(), 300))
		if signedOut(err.Error()) {
			return nil, "", errLogin
		}
		return nil, "", errors.New("Copilot CLI가 답하지 않습니다")
	}
	m := copilotMeters(r, time.Now())
	if len(m) == 0 {
		return nil, "", errors.New("정해진 한도가 없는 계정입니다")
	}
	return m, "", nil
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
			return nil, "", errors.New("Grok이 한도를 알려주지 않습니다")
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
	return nil, "", errors.New("Grok이 답하지 않습니다")
}

// connectScript is what the visible window runs: the service's own installer when its program is missing, then its own sign-in, which opens the browser.
func connectScript(key string, install bool) string {
	type way struct{ name, get, find, login string }
	w := map[string]way{
		"claude": {"Claude", "irm https://claude.ai/install.ps1 | iex", "$p=$HOME+'\\.local\\bin\\claude.exe'", "auth login"},
		"codex":  {"Codex", "$env:CODEX_NON_INTERACTIVE='1'; irm https://chatgpt.com/codex/install.ps1 | iex", "$p=(Get-ChildItem ($HOME+'\\.codex\\packages\\standalone\\releases\\*\\bin\\codex.exe') -ErrorAction SilentlyContinue | Sort-Object LastWriteTime | Select-Object -Last 1).FullName", "login"},
		"grok":   {"Grok", "irm https://x.ai/cli/install.ps1 | iex", "$p=$HOME+'\\.grok\\bin\\grok.exe'", "login"},
		"gemini": {"Gemini", "irm https://antigravity.google/cli/install.ps1 | iex", "$p=$env:LOCALAPPDATA+'\\agy\\bin\\agy.exe'", ""},
		"copilot": {"GitHub Copilot", "winget install --id GitHub.Copilot -e --source winget",
			"$p=(Get-ChildItem ($env:LOCALAPPDATA+'\\Microsoft\\WinGet\\Links\\copilot.exe'),($env:LOCALAPPDATA+'\\Microsoft\\WinGet\\Packages\\GitHub.Copilot_*\\copilot.exe') -ErrorAction SilentlyContinue | Select-Object -First 1).FullName", "login"},
	}[key]
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	s := []string{"$Host.UI.RawUI.WindowTitle=" + quote(fmt.Sprintf(tr("%s 연결"), w.name)), "Write-Host " + quote(fmt.Sprintf(tr("%s 연결"), w.name))}
	if install {
		s = append(s, "Write-Host "+quote(tr("1. 공식 프로그램을 설치합니다. 1~2분 걸릴 수 있습니다.")), w.get, w.find)
	} else {
		s = append(s, "$p="+quote(program(key)))
	}
	tell, bare := "브라우저에 로그인 창이 열립니다. 로그인을 마치고 돌아오세요.", key
	if key == "gemini" { // it has no sign-in command of its own: it asks when it is opened
		tell, bare = "곧 Antigravity가 열리고 Google 로그인을 묻습니다. 로그인이 끝나 입력칸이 보이면 이 창을 닫으세요.", "agy"
	}
	s = append(s,
		"if(-not $p -or -not (Test-Path $p)){$p="+quote(bare)+"}",
		"Write-Host "+quote(tr(tell)),
		"& $p "+w.login,
		"Write-Host ''", "Write-Host "+quote(tr("끝났습니다. 이 창은 닫아도 됩니다.")), "Start-Sleep -Seconds 4")
	return strings.Join(s, "; ")
}

// runConnect opens a window of its own for the script, so everything that happens can be seen, and waits until it closes.
func runConnect(key string, install bool) error {
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	return runVisible(shell, `-NoProfile -Command "`+connectScript(key, install)+`"`, home())
}
