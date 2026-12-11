package main

import (
	"bytes"
	"strings"
	"testing"
)

const fixtures = "../../../conformance/fixtures/"

func TestRun(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"ok", []string{fixtures + "desk.declaration.json", fixtures + "desk.graph.json", fixtures + "desk.table.json"}, 0,
			`{"status":"ok","version":"1","digest":"sha256:04d4b5fa09dbeaaa0eec24dbacea95cfae86c746c5e9d86be085360e2408d927","list_limit":"2","warnings":[]}`},
		{"refused", []string{fixtures + "desk.declaration.json", fixtures + "desk.table.json", fixtures + "desk.table.json"}, 1,
			`{"status":"refused","reason":"graph-mismatch","input":"graph"}`},
		{"two files", []string{fixtures + "desk.declaration.json", fixtures + "desk.graph.json"}, 2, ""},
		{"no such file", []string{fixtures + "no-such-file.json", fixtures + "desk.graph.json", fixtures + "desk.table.json"}, 2, ""},
	} {
		var out, problems bytes.Buffer
		if code := run(c.args, &out, &problems); code != c.code || strings.TrimSpace(out.String()) != c.want {
			t.Errorf("%s: the exit code is %d and the output is %q", c.name, code, out.String())
		}
		if (problems.Len() > 0) != (c.code == 2) {
			t.Errorf("%s: the message is %q", c.name, problems.String())
		}
	}
}
