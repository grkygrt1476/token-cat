package main

import (
	"os/exec"
	"strings"
	"testing"
)

// PowerShell reads each script without running it.
func TestConnectScripts(t *testing.T) {
	for _, key := range []string{"claude", "codex", "grok", "gemini", "copilot", "actions"} {
		for _, install := range []bool{true, false} {
			s := connectScript(key, install)
			if strings.Contains(s, `"`) {
				t.Error(key, "would end the command line early", s)
			}
			c := exec.Command("powershell", "-NoProfile", "-Command", "$e=$null; [void][System.Management.Automation.Language.Parser]::ParseInput([Console]::In.ReadToEnd(),[ref]$null,[ref]$e); $e | ForEach-Object { $_.Message }")
			c.Stdin = strings.NewReader(s)
			if out, err := c.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "" {
				t.Errorf("%s: %v %s\n%s", key, err, out, s)
			}
		}
	}
}
