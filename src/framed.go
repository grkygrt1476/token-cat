package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func sendFramed(w io.Writer, m map[string]any) error {
	b, _ := json.Marshal(m)
	_, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return err
}

func readFramed(r *bufio.Reader) ([]byte, error) {
	long := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if line = strings.TrimSpace(line); line == "" {
			if long >= 0 {
				break
			}
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
			long, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if long > 8<<20 {
		return nil, errors.New("답이 너무 깁니다")
	}
	b := make([]byte, long)
	_, err := io.ReadFull(r, b)
	return b, err
}

// askFramed shakes hands with a program that puts a length before each message, asks one question and gives the answer.
func askFramed(w io.Writer, from io.Reader, name, version, method string) (map[string]any, error) {
	r := bufio.NewReaderSize(from, 1<<16)
	hello := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "connect", "params": map[string]any{"clientInfo": map[string]any{"name": name, "version": version}}}
	if err := sendFramed(w, hello); err != nil {
		return nil, err
	}
	for n := 0; n < 400; n++ {
		b, err := readFramed(r)
		if err != nil {
			return nil, errors.New("답이 없습니다")
		}
		var m struct {
			ID     any             `json:"id"`
			Method string          `json:"method"`
			Result map[string]any  `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(b, &m) != nil {
			continue
		}
		id, _ := m.ID.(float64)
		bad := len(m.Error) > 0 && string(m.Error) != "null"
		switch {
		case m.Method != "" && m.ID != nil: // it asks something of us: nothing to offer
			sendFramed(w, map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32601, "message": "not offered"}})
		case m.Method != "":
		case id == 1: // older ones do not know the greeting, and answer the question all the same
			if err := sendFramed(w, map[string]any{"jsonrpc": "2.0", "id": 2, "method": method, "params": map[string]any{}}); err != nil {
				return nil, err
			}
		case id == 2 && bad:
			return nil, errors.New(string(m.Error))
		case id == 2:
			return m.Result, nil
		}
	}
	return nil, errors.New("답이 없습니다")
}
