package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Claude Code 2.1.358, signed out: no error, a cost of $0 and no limits.
func TestClaudeWithoutLimits(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // the log
	out := `{"is_error":false,"subtype":"success","result":"Estimated cost:        $0.0000\nUsage:                 0 input, 0 output","type":"result"}`
	if m := claudeMeters(out, time.Now()); len(m) != 0 {
		t.Error(m)
	}
	if w := claudeWords(out); !strings.HasPrefix(w, "Estimated cost") {
		t.Error(w)
	}
	for status, login := range map[string]bool{
		`{"loggedIn":false,"authMethod":"none"}`:                              true,
		`{"loggedIn":true,"authMethod":"api_key"}`:                            true,
		`{"loggedIn":true,"authMethod":"claude.ai","subscriptionType":null}`:  false,
		`{"loggedIn":true,"authMethod":"claude.ai","subscriptionType":"max"}`: false,
		`error: unknown command`:                                              false,
		``:                                                                    false,
	} {
		err := claudeWhy([]byte(status))
		if err == nil || errors.Is(err, errLogin) != login {
			t.Error(status, err)
		}
	}
	if a, b := claudeWhy([]byte(`{"loggedIn":true,"authMethod":"claude.ai"}`)), claudeWhy([]byte(`{"loggedIn":true,"authMethod":"claude.ai","subscriptionType":"pro"}`)); a.Error() == b.Error() {
		t.Error("a subscriber is told there is no subscription:", b)
	}
	if e := subscriptionEnv([]string{"PATH=/bin", "ANTHROPIC_API_KEY=x", "Claude_Code_OAuth_Token=y", "HOME=/h=1"}); strings.Join(e, " ") != "PATH=/bin HOME=/h=1" {
		t.Error(e)
	}
}
