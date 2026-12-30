package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestConnectScripts(t *testing.T) {
	for _, key := range []string{"claude", "codex", "grok", "gemini", "copilot"} {
		for _, install := range []bool{true, false} {
			s := connectScript(key, install, "/tmp/it's a note/done")
			c := exec.Command("/bin/bash", "-n")
			c.Stdin = strings.NewReader(s)
			if out, err := c.CombinedOutput(); err != nil {
				t.Errorf("%s: %v %s\n%s", key, err, out, s)
			}
			if strings.Contains(s, "curl -fsSL") != install {
				t.Error(key, install, s)
			}
		}
	}
	if program("own") != "" || shellPath() == "" {
		t.Error("the path of the person's own shell")
	}
}
