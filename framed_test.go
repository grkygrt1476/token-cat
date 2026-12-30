package main

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestFramed(t *testing.T) {
	for _, way := range []string{"new", "old", "signed out", "gone"} {
		ar, aw := io.Pipe() // to the program
		br, bw := io.Pipe() // from it
		var out chan map[string]any
		send := func(m map[string]any) { out <- m }
		out = make(chan map[string]any, 16) // real pipes hold some bytes; these do not
		done := make(chan bool)
		defer close(done)
		go func() {
			for {
				select {
				case m := <-out:
					if m == nil {
						bw.Close()
						return
					}
					sendFramed(bw, m)
				case <-done:
					return
				}
			}
		}()
		go func() {
			r := bufio.NewReader(ar)
			for {
				b, err := readFramed(r)
				if err != nil {
					return
				}
				var m map[string]any
				json.Unmarshal(b, &m)
				switch m["method"] {
				case "connect":
					send(map[string]any{"jsonrpc": "2.0", "method": "log", "params": map[string]any{"x": 1}})
					if way == "old" {
						send(map[string]any{"jsonrpc": "2.0", "id": 1, "error": map[string]any{"code": -32601, "message": "Method not found"}})
					} else {
						send(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"ok": true}})
					}
					send(map[string]any{"jsonrpc": "2.0", "id": 77, "method": "token.get"})
				case "account.getQuota":
					if way == "gone" {
						out <- nil
						continue
					}
					if way == "signed out" {
						send(map[string]any{"jsonrpc": "2.0", "id": 2, "error": map[string]any{"code": -1, "message": "Not authenticated"}})
						continue
					}
					send(map[string]any{"jsonrpc": "2.0", "id": 2, "result": map[string]any{"quotaSnapshots": map[string]any{}, "한글": "길이는 바이트로"}})
				}
			}
		}()
		r, err := askFramed(aw, br, "x", "1", "account.getQuota")
		ok := err == nil && r["한글"] != nil
		if want := way == "new" || way == "old"; ok != want {
			t.Error(way, r, err)
		}
		if way == "signed out" && !strings.Contains(err.Error(), "Not authenticated") {
			t.Error(err)
		}
		ar.Close()
		aw.Close()
	}
}
