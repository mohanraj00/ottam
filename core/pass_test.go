package core_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/mohanraj00/ottam/core"
	vazhi "github.com/mohanraj00/vazhi/core"
)

const firstState = `{"ottam":"state/1","sequence":"0","timers":[],"notifications":[],"effects":[],"facts":[],"proposals":[],"tasks":[]}`

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../conformance/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// desk is the application of the library desk. It admits each value, allows each actor and keeps each
// task active. It keeps the name of each call.
type desk struct {
	calls  []string
	decide string // The output of decide, if it is not empty.
}

func (d *desk) Decide([]byte) []byte {
	d.calls = append(d.calls, "decide")
	if d.decide != "" {
		return []byte(d.decide)
	}
	return []byte(`{"decision": "admit"}`)
}

func (d *desk) Authorize([]byte) []byte {
	d.calls = append(d.calls, "authorize")
	return []byte(`{"decision": "allow"}`)
}

func (d *desk) Script(task string, _ []byte) []byte {
	d.calls = append(d.calls, "script "+task)
	return []byte(`{"status": "active", "timers": [], "cancel": [], "notifications": []}`)
}

func member(t *testing.T, data []byte, path ...string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	for _, name := range path {
		v = v.(map[string]any)[name]
	}
	return v
}

// The four passes of the example of section 14, with the application as Go code. The replay of each
// pass gives equal (Y-6), and a second run of each pass gives the same bytes (P-4).
func TestPassAndReplay(t *testing.T) {
	declaration, graph, table := fixture(t, "desk.declaration.json"), fixture(t, "desk.graph.json"), fixture(t, "desk.table.json")
	state := []byte(firstState)
	app := &desk{}
	var events, records [][]byte
	pass := func(event string) core.Result {
		t.Helper()
		r := core.Pass(declaration, graph, table, state, []byte(event), app)
		if r.Status != "ok" {
			t.Fatalf("the pass refused: %s", r.JSON())
		}
		if again := core.Pass(declaration, graph, table, state, []byte(event), &desk{}); !bytes.Equal(again.JSON(), r.JSON()) {
			t.Fatal("a second run of the pass gave different bytes")
		}
		events, records = append(events, []byte(event)), append(records, r.Record)
		// The host writes sent for each pending effect before the next pass (F-5).
		state = bytes.ReplaceAll(r.State, []byte(`"state":"pending"`), []byte(`"state":"sent"`))
		return r
	}
	first := pass(`{"id": "form-1", "source": "desk-app", "type": "member-form", "time": "2026-12-11T09:00:00Z", "sequence": "1",
		"data": {"proposals": [{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"},
		{"id": "p2", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}}`)
	if len(first.Effects) != 1 || member(t, first.Effects[0], "id") != "e1-1" || member(t, first.Effects[0], "kind") != "rank" {
		t.Fatalf("the first pass did not make the rank effect e1-1: %s", first.JSON())
	}
	request, err := json.Marshal(member(t, first.Effects[0], "request", "request"))
	if err != nil {
		t.Fatal(err)
	}
	ranked := vazhi.Rank(graph, table, request)
	second := pass(`{"id": "result-e1-1", "source": "host", "type": "effect-result", "time": "2026-12-11T09:00:01Z", "sequence": "2",
		"data": {"effect": "e1-1", "result": ` + string(ranked.JSON()) + `}}`)
	if member(t, second.State, "router", "effect") != "e1-1" {
		t.Fatalf("the second pass did not write the member router: %s", second.State)
	}
	third := pass(`{"id": "act-3", "source": "desk-app", "type": "desk-action", "time": "2026-12-11T09:01:00Z", "sequence": "3",
		"data": {"step": "renew-loan", "actor": "m1", "tenant": "desk-1"}}`)
	if member(t, third.Record, "action", "instance") != "t3-1" {
		t.Fatalf("the third pass did not start t3-1: %s", third.Record)
	}
	fourth := pass(`{"id": "act-4", "source": "desk-app", "type": "desk-action", "time": "2026-12-11T09:02:00Z", "sequence": "4",
		"data": {"step": "collect-book", "actor": "m1", "tenant": "desk-1"}}`)
	if member(t, fourth.Record, "action", "code") != "vazhi-refused" || len(member(t, fourth.State, "tasks").([]any)) != 1 {
		t.Fatalf("the fourth pass did not refuse the action: %s", fourth.Record)
	}
	if got := strings.Join(app.calls, " "); got != "decide decide authorize script renew authorize" {
		t.Errorf("the calls are %q", got)
	}
	replay := core.Replay([][]byte{declaration, graph, table}, events, records)
	want := `{"status":"ok","passes":[{"sequence":"1","result":"equal"},{"sequence":"2","result":"equal"},` +
		`{"sequence":"3","result":"equal"},{"sequence":"4","result":"equal"}]}`
	if string(replay.JSON()) != want {
		t.Errorf("the replay gave %s", replay.JSON())
	}
}

// P-8: the record of a refused output has the exact output bytes in base64, and an accepted output is
// a JSON value.
func TestRefusedOutputBytes(t *testing.T) {
	declaration, graph, table := fixture(t, "desk.declaration.json"), fixture(t, "desk.graph.json"), fixture(t, "desk.table.json")
	event := []byte(`{"id": "form-1", "source": "desk-app", "type": "member-form", "time": "2026-12-11T09:00:00Z", "sequence": "1",
		"data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}}`)
	for output, want := range map[string]string{
		`{"decision": "yes"}`: "eyJkZWNpc2lvbiI6ICJ5ZXMifQ==",
		"not JSON \xff":       "bm90IEpTT04g/w==",
	} {
		r := core.Pass(declaration, graph, table, []byte(firstState), event, &desk{decide: output})
		if r.Status != "ok" {
			t.Fatalf("the pass refused: %s", r.JSON())
		}
		entry := member(t, r.Record, "calls").([]any)[0].(map[string]any)
		if _, has := entry["output"]; has || entry["output_bytes"] != want {
			t.Errorf("the record of the output %q is %v", output, entry)
		}
		if got := member(t, r.Record, "admission").([]any)[0].(map[string]any)["code"]; got != "invalid-decision-output" {
			t.Errorf("the code of the output %q is %v", output, got)
		}
		if len(r.Effects) != 0 || len(member(t, r.State, "facts").([]any)) != 0 {
			t.Errorf("the refused output %q changed the state", output)
		}
	}
	// A nil application gives no output, and the core refuses that output.
	if r := core.Pass(declaration, graph, table, []byte(firstState), event, nil); r.Status != "ok" ||
		member(t, r.Record, "admission").([]any)[0].(map[string]any)["code"] != "invalid-decision-output" {
		t.Errorf("the pass with no application gave %s", r.JSON())
	}
}

// A submission of the store that does not follow A-3 does not give a transition. If the pass took it,
// the state had one open proposal two times, and P-6 does not permit that state.
func TestPassRefusesSubmissionRules(t *testing.T) {
	declaration, graph, table := fixture(t, "desk.declaration.json"), fixture(t, "desk.graph.json"), fixture(t, "desk.table.json")
	event := []byte(`{"id": "chat-1", "source": "desk-app", "type": "member-form", "time": "2026-12-11T09:00:00Z", "sequence": "1",
		"data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "North", "source": "model"},
		{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"}], "confirms": []}}`)
	r := core.Pass(declaration, graph, table, []byte(firstState), event, &desk{})
	if string(r.JSON()) != `{"status":"refused","reason":"invalid-event","input":"event"}` {
		t.Errorf("the pass gave %s", r.JSON())
	}
}
