package core

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// contextVector gives the inputs of a vector of the operation context, in the order of Context.
func contextVector(t *testing.T, id string) [7][]byte {
	t.Helper()
	data, err := os.ReadFile("../conformance/vectors/24-context/" + id + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		t.Fatal(err)
	}
	var out [7][]byte
	for i, name := range []string{"declaration", "graph", "table", "state", "event", "call", "sources"} {
		var item struct {
			File string
			JSON json.RawMessage
		}
		if err := json.Unmarshal(members[name], &item); err != nil {
			t.Fatal(err)
		}
		if out[i] = item.JSON; item.File != "" {
			if out[i], err = os.ReadFile("../conformance/" + item.File); err != nil {
				t.Fatal(err)
			}
		}
	}
	return out
}

func contextOf(in [7][]byte) Result {
	return Context(in[0], in[1], in[2], in[3], in[4], in[5], in[6])
}

// CX-6 and CX-9: a value that no selected field has does not change a byte of the context, and the inputs do not change.
func TestContextOnlySelectedValues(t *testing.T) {
	for _, id := range []string{"context-ok", "context-answer-and-request", "context-select"} {
		in := contextVector(t, id)
		copied := in
		for i := range in {
			copied[i] = slices.Clone(in[i])
		}
		first := contextOf(in)
		if first.Status != "ok" {
			t.Fatalf("%s: got %s", id, first.JSON())
		}
		for i := range in {
			if !bytes.Equal(in[i], copied[i]) {
				t.Fatalf("%s: the operation changed the input %d", id, i)
			}
		}
		if !strings.Contains(string(in[3]), "LIB0042") {
			t.Fatalf("%s: the state has no card number", id)
		}
		in[3] = bytes.ReplaceAll(in[3], []byte("LIB0042"), []byte("LIB0099"))
		if second := contextOf(in); !bytes.Equal(first.JSON(), second.JSON()) {
			t.Fatalf("%s: the card number changed the context:\n%s\n%s", id, first.Data, second.Data)
		}
		in[3] = bytes.ReplaceAll(in[3], []byte(`"North"`), []byte(`"West"`))
		if third := contextOf(in); bytes.Equal(first.Data, third.Data) {
			t.Fatalf("%s: the branch did not change the context", id)
		}
	}
}

// CX-8: a refusal has no part of the context, and each size is the size of its part.
func TestContextSizes(t *testing.T) {
	in := contextVector(t, "context-answer-and-request")
	r := contextOf(in)
	var out struct {
		Context, Size string
		Sizes         map[string]string
	}
	if err := json.Unmarshal(r.JSON(), &out); err != nil {
		t.Fatal(err)
	}
	var parts map[string]json.RawMessage
	if err := json.Unmarshal(r.Data, &parts); err != nil || out.Context != string(r.Data) || out.Size != countText(len(r.Data)) || len(parts) != 6 {
		t.Fatalf("got %s, error %v", r.JSON(), err)
	}
	for name, part := range parts {
		if out.Sizes[name] != countText(len(part)) {
			t.Fatalf("%s: the size is %s, and the part has %d bytes", name, out.Sizes[name], len(part))
		}
	}
	in[5] = []byte(`{"function": "desk-writer", "message": ["` + strings.Repeat("secret ", 600) + `"]}`)
	if r := contextOf(in); string(r.JSON()) != `{"status":"refused","reason":"context-part-too-large","input":"call","part":"history"}` || r.Part != "history" || r.Data != nil {
		t.Fatalf("got %s", r.JSON())
	}
}
