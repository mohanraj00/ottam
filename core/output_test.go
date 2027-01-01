package core

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// MT-3: a refusal has no part of the output. Each output has a planted word in one place, and the operation changes no input.
func TestOutputRefusal(t *testing.T) {
	in := contextVector(t, "context-answer-and-request")
	const call = `{"function": "desk-writer", "sequence": "5"}`
	const good = `{"parts": [{"id": "hours", "text": "Open.", "cites": ["p1"]}, {"id": "branch-changed", "text": "[member.branch].", "cites": []}, {"id": "title-request", "text": "Which one?", "cites": ["p2"]}]}`
	of := func(output string) Result {
		data := []byte(output)
		state := slices.Clone(in[3])
		r := ModelOutput(in[0], in[1], in[2], in[3], in[4], []byte(call), data)
		if string(data) != output || !bytes.Equal(state, in[3]) {
			t.Fatal("the operation changed an input")
		}
		return r
	}
	if r := of(good); r.Status != "ok" {
		t.Fatalf("got %s", r.JSON())
	}
	for _, c := range []struct{ old, planted, reason string }{
		{`{"parts"`, `planted {"parts"`, "invalid-output"},
		{`{"parts"`, `{"planted": "planted", "parts"`, "invalid-output"},
		{`"id": "hours"`, `"id": "planted"`, "output-parts"},
		{`[member.branch]`, `[planted]`, "output-slot"},
		{`[member.branch]`, `planted`, "output-slot"},
		{`Open.`, `planted?`, "output-question"},
		{`["p2"]`, `["planted"]`, "output-citation"},
		{`Open.`, strings.Repeat("planted", 3000), "output-too-large"},
	} {
		r := of(strings.Replace(good, c.old, c.planted, 1))
		if r.Reason != c.reason || strings.Contains(string(r.JSON())+string(r.Data)+r.Text, "planted") {
			t.Fatalf("%s: got %s", c.reason, r.JSON())
		}
	}
}

// MT-4: many slots with one long value give a refusal before the core builds the text.
func TestOutputManySlots(t *testing.T) {
	data, err := os.ReadFile("../conformance/vectors/25-model-output/output-slot-two-times.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		State, Event struct{ JSON json.RawMessage }
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	in := contextVector(t, "context-ok")
	output := `{"parts": [{"id": "branch-changed", "text": "` + strings.Repeat("[member.branch]", 60000) + `", "cites": []}]}`
	r := ModelOutput(in[0], in[1], in[2], v.State.JSON, v.Event.JSON, []byte(`{"function": "desk-writer", "sequence": "5"}`), []byte(output))
	if r.Reason != "output-too-large" {
		t.Fatalf("got %.200s", r.JSON())
	}
}
