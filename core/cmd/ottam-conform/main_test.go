package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func encoded(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../../conformance/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func text(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestRun(t *testing.T) {
	files := map[string]string{"declaration": encoded(t, "desk.declaration.json"), "graph": encoded(t, "desk.graph.json"), "table": encoded(t, "desk.table.json")}
	with := func(operation string, more map[string]any) string {
		call := map[string]any{"operation": operation}
		for name, value := range files {
			call[name] = value
		}
		for name, value := range more {
			if value == nil {
				delete(call, name)
			} else {
				call[name] = value
			}
		}
		data, err := json.Marshal(call)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	none := map[string]any{"declaration": nil, "graph": nil, "table": nil}
	for _, c := range []struct {
		name, call, want string
	}{
		{"check", with("check", nil), `"status":"ok","version":"1"`},
		{"start with no activation", with("start", map[string]any{"scripts": text(`[]`)}), `"reason":"activation-missing"`},
		{"start", with("start", map[string]any{"scripts": text(`["renew", "reserve", "collect"]`), "activation": encoded(t, "desk.activation.json")}), `"status":"ok"`},
		{"intake", with("intake", map[string]any{"event": text(`{}`)}), `"reason":"invalid-event"`},
		{"pass", with("pass", map[string]any{"state": text(`{}`), "event": text(`{}`), "calls": text(`[]`)}), `"reason":"invalid-state"`},
		{"replay", with("replay", map[string]any{"declaration": nil, "graph": nil, "table": nil, "files": []string{}, "events": []string{}, "records": []string{}}), `{"status":"ok","passes":[]}`},
		{"check with one more input", with("check", map[string]any{"event": text(`{}`)}), ""},
		{"check with no graph", with("check", map[string]any{"graph": nil}), ""},
		{"start with scripts that is no array", with("start", map[string]any{"scripts": text(`{}`), "activation": encoded(t, "desk.activation.json")}), `"reason":"invalid-scripts"`},
		{"start with no scripts", with("start", nil), ""},
		{"replay with no records", with("replay", map[string]any{"declaration": nil, "graph": nil, "table": nil, "files": []string{}, "events": []string{}}), ""},
		{"replay with a file input", with("replay", map[string]any{"files": []string{}, "events": []string{}, "records": []string{}}), ""},
		{"unknown operation", with("rank", none), ""},
		{"unknown member", `{"operation": "check", "other": ""}`, ""},
		{"two values", with("check", nil) + with("check", nil), ""},
		{"not JSON", `check`, ""},
	} {
		var out bytes.Buffer
		err := run(strings.NewReader(c.call), &out)
		if (err == nil) != (c.want != "") || !strings.Contains(out.String(), c.want) {
			t.Errorf("%s: the error is %v and the output is %q", c.name, err, out.String())
		}
	}
}
