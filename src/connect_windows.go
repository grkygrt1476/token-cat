//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// The numbers come from each service's own official program, asked the way its own window asks.
// Nothing here opens, copies or sends a password, a cookie or a sign-in token.

func program(key string) string {
	local := os.Getenv("LOCALAPPDATA")
	switch key {
	case "claude":
		return firstFile(home(".local", "bin", "claude.exe"), filepath.Join(local, "Microsoft", "WinGet", "Links", "claude.exe"), onPath("claude"),
			inApp(filepath.Join(os.Getenv("APPDATA"), "Claude", "claude-code"), "claude.exe"),
			inApp(filepath.Join(local, "Packages", "Claude_*", "LocalCache", "Roaming", "Claude", "claude-code"), "claude.exe")) // the app as a package
	case "codex":
		return firstFile(newest(home(".codex", "packages", "standalone", "releases", "*", "bin", "codex.exe")), newest(home(".codex", "packages", "standalone", "releases", "*", "codex.exe")),
			filepath.Join(local, "Programs", "OpenAI", "Codex", "bin", "codex.exe"), onPath("codex"), inApp(filepath.Join(local, "OpenAI", "Codex", "bin"), "codex.exe"),
			inPackage("OpenAI.Codex_", "app", "resources", "codex.exe"))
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
	case "actions":
		return firstFile(filepath.Join(os.Getenv("ProgramFiles"), "GitHub CLI", "gh.exe"), filepath.Join(local, "Programs", "GitHub CLI", "gh.exe"), filepath.Join(local, "Microsoft", "WinGet", "Links", "gh.exe"), onPath("gh"))
	}
	return ""
}

// inPackage finds a file of an app from the Microsoft Store. The folder of all such apps cannot be listed, so Windows is asked where this one is.
func inPackage(name string, file ...string) string {
	const all = `Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages`
	open := func(path string) (k syscall.Handle, ok bool) {
		p, err := syscall.UTF16PtrFromString(path)
		return k, err == nil && syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, p, 0, syscall.KEY_READ, &k) == nil
	}
	list, ok := open(all)
	if !ok {
		return ""
	}
	defer syscall.RegCloseKey(list)
	var found []string
	for i := uint32(0); ; i++ {
		var b [256]uint16
		n := uint32(len(b))
		if syscall.RegEnumKeyEx(list, i, &b[0], &n, nil, nil, nil, nil) != nil {
			break
		}
		id := syscall.UTF16ToString(b[:n])
		if !strings.HasPrefix(id, name) {
			continue
		}
		k, ok := open(all + `\` + id)
		if !ok {
			continue
		}
		var root [1024]uint16
		size, what := uint32(len(root)*2), syscall.StringToUTF16Ptr("PackageRootFolder")
		if syscall.RegQueryValueEx(k, what, nil, nil, (*byte)(unsafe.Pointer(&root[0])), &size) == nil {
			if p := filepath.Join(append([]string{syscall.UTF16ToString(root[:])}, file...)...); isFile(p) {
				found = append(found, p)
			}
		}
		syscall.RegCloseKey(k)
	}
	return newest(found...)
}

func quiet(ctx context.Context, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...)
	c.Dir = home()
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // no console window
	return c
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
		"actions": {"GitHub", "winget install --id GitHub.cli -e --source winget",
			"$p=(($env:ProgramFiles+'\\GitHub CLI\\gh.exe'),($env:LOCALAPPDATA+'\\Programs\\GitHub CLI\\gh.exe'),($env:LOCALAPPDATA+'\\Microsoft\\WinGet\\Links\\gh.exe') | Where-Object { Test-Path $_ } | Select-Object -First 1)", "auth refresh -h github.com -s user"},
	}[key]
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	s := []string{"$Host.UI.RawUI.WindowTitle=" + quote(fmt.Sprintf(tr("%s 연결"), w.name)), "Write-Host " + quote(fmt.Sprintf(tr("%s 연결"), w.name))}
	// what went wrong stays on the screen until it has been read
	stop := func(lines ...string) string {
		out := "Write-Host ''; "
		for _, l := range lines {
			out += "Write-Host -ForegroundColor Yellow " + quote(tr(l)) + "; "
		}
		return "{" + out + "[void](Read-Host " + quote(tr("Enter 키를 누르면 이 창이 닫힙니다")) + "); exit 1}"
	}
	if install {
		// in a PowerShell of its own: the installers end the one they run in when they fail
		get := "& (Get-Process -Id $PID).Path -NoProfile -Command " + quote(w.get)
		s = append(s, "Write-Host "+quote(tr("공식 프로그램을 설치하는 중입니다. 1~2분 정도 걸릴 수 있습니다.")), get, w.find)
	} else {
		s = append(s, "$p="+quote(program(key)))
	}
	tell, bare := "브라우저에서 로그인을 완료해 주세요.", key
	if key == "gemini" { // it has no sign-in command of its own: it asks when it is opened
		tell, bare = "Antigravity가 열리면 Google 계정으로 로그인해 주세요. 로그인 후 입력창이 나타나면 이 창을 닫아 주세요.", "agy"
	}
	again := ""
	if key == "actions" { // tokens meant for other programs would stand in the way; without a sign-in there is nothing to widen
		tell, bare = "이 창에 표시된 코드를 브라우저에 입력하고 승인해 주세요.", "gh"
		s = append(s, "$env:GH_TOKEN=$null", "$env:GITHUB_TOKEN=$null")
		again = "; if($LASTEXITCODE -ne 0){& $p auth login -h github.com -p https -w -s user}"
	}
	failed := ""
	if key != "gemini" { // closing it is how that one ends
		failed = "; if($LASTEXITCODE -ne 0)" + stop("로그인이 완료되지 않았습니다. 토큰캣에서 다시 시도해 주세요.")
	}
	s = append(s,
		"if(-not $p -or -not (Test-Path $p)){$p=(Get-Command "+bare+" -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1).Path}",
		"if(-not $p)"+stop("설치하지 못했습니다. 인터넷 연결을 확인한 뒤 토큰캣에서 '연결'을 다시 눌러 주세요.", "회사 PC나 백신 프로그램이 설치를 막았을 수도 있습니다."),
		"Write-Host "+quote(tr(tell)),
		"& $p "+w.login+again+failed,
		"Write-Host ''", "Write-Host "+quote(tr("완료되었습니다. 이 창을 닫아도 됩니다.")), "Start-Sleep -Seconds 4")
	return strings.Join(s, "; ")
}

// runConnect opens a window of its own for the script, so everything that happens can be seen, and waits until it closes.
func runConnect(key string, install bool) error {
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	return runVisible(shell, `-NoProfile -Command "`+connectScript(key, install)+`"`, home())
}
