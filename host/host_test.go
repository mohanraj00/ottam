package host

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/core"
)

// activation gives the activation record of a declaration (H-1).
func activation(version string, declaration []byte) []byte {
	return fmt.Appendf(nil, `{"ottam": "activation/1", "version": "%s", "declaration": "sha256:%x"}`, version, sha256.Sum256(declaration))
}

func fixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../conformance/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// ctx is a context with no end. The tests of P-19 are in context_test.go.
var ctx = context.Background()

const (
	form   = `{"id": "form-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"}, {"id": "p2", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}}`
	action = `{"id": "act-1", "source": "desk-app", "type": "desk-action", "data": {"step": "renew-loan", "actor": "m1", "tenant": "desk-1"}}`
	active = `{"status": "active", "timers": [], "cancel": [], "notifications": []}`
)

// desk gives the configuration of the library desk: the fixtures of the conformance vectors, an
// application that admits each value and allows each actor, and a clock that the test sets.
func desk(t *testing.T, store Store, now *time.Time) Config {
	t.Helper()
	script := func([]byte) []byte { return []byte(active) }
	return Config{
		Activation: fixture(t, "desk.activation.json"), Declaration: fixture(t, "desk.declaration.json"),
		Graph: fixture(t, "desk.graph.json"), Table: fixture(t, "desk.table.json"),
		Decide:    func([]byte) []byte { return []byte(`{"decision": "admit"}`) },
		Authorize: func([]byte) []byte { return []byte(`{"decision": "allow"}`) },
		Scripts:   map[string]Call{"renew": script, "reserve": script, "collect": script},
		Store:     store,
		Clock:     func() time.Time { return *now },
	}
}

func start(t *testing.T, c Config) *Host {
	t.Helper()
	h, err := Start(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func submit(t *testing.T, h *Host, event, want string) {
	t.Helper()
	if status, err := h.Submit(ctx, []byte(event)); err != nil || status.Status != want {
		t.Fatalf("the status of the event is %q, %v, want %q", status.Status, err, want)
	}
}

func step(t *testing.T, h *Host) {
	t.Helper()
	if ok, err := h.Step(ctx); err != nil || !ok {
		t.Fatalf("the step gave %v, %v", ok, err)
	}
}

// read gives one member of a JSON object as a Go value.
func read(t *testing.T, object []byte, path ...string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(object, &v); err != nil {
		t.Fatal(err)
	}
	for _, name := range path {
		v = v.(map[string]any)[name]
	}
	return v
}

func storeState(t *testing.T, store *Memory) []byte {
	t.Helper()
	if progress, _, err := store.Read(ctx); err != nil || progress.Passes == 0 {
		return nil
	}
	state, err := (&Host{c: Config{Store: store}}).state(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

// The neutral example of the issue: one submission and one action of the library desk. After each
// pass, the store has the fact, the receipt, the pass record and the effect records.
func TestSubmissionAndAction(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	step(t, h)
	state := storeState(t, store)
	facts := read(t, state, "facts").([]any)
	if len(facts) != 2 || facts[0].(map[string]any)["field"] != "member.branch" || facts[0].(map[string]any)["value"] != "North" {
		t.Fatalf("the store does not have the two facts: %s", state)
	}
	passes, _ := store.Passes()
	if len(passes) != 1 || read(t, passes[0].Event, "time") != "2026-12-11T09:00:00Z" || read(t, passes[0].Event, "sequence") != "1" {
		t.Fatalf("the store does not have the event with its envelope: %v", passes)
	}
	// The record of a submission is its receipt (A-14).
	receipt := read(t, passes[0].Record, "admission").([]any)
	if len(receipt) != 2 || receipt[0].(map[string]any)["result"] != "admitted" {
		t.Fatalf("the receipt is %v", receipt)
	}
	made := store.Effects()
	if len(made) != 1 || read(t, made[0], "id") != "e1-1" || read(t, made[0], "kind") != "rank" || read(t, made[0], "state") != "pending" {
		t.Fatalf("the effect records are %s", made)
	}
	// The host wrote sent, called vazhi and put the result in the queue (F-4 to F-6).
	if got := read(t, state, "effects").([]any)[0].(map[string]any)["state"]; got != "sent" {
		t.Fatalf("the state of e1-1 is %v", got)
	}
	step(t, h)
	state = storeState(t, store)
	if read(t, state, "router", "effect") != "e1-1" || read(t, state, "effects").([]any)[0].(map[string]any)["state"] != "done" {
		t.Fatalf("the pass of the rank result did not write the member router: %s", state)
	}
	list := read(t, state, "router", "list").([]any)
	if len(list) != 2 || list[0].(map[string]any)["step"] != "renew-loan" || list[0].(map[string]any)["score"] != "1.100000" {
		t.Fatalf("the list after the list limit is %v", list)
	}
	now = now.Add(time.Minute)
	submit(t, h, action, "queued")
	step(t, h)
	passes, _ = store.Passes()
	record := passes[2].Record
	if read(t, record, "action", "result") != "accepted" || read(t, record, "action", "instance") != "t3-1" ||
		read(t, passes[2].Event, "time") != "2026-12-11T09:01:00Z" {
		t.Fatalf("the record of the action is %s", record)
	}
	if tasks := read(t, storeState(t, store), "tasks").([]any); len(tasks) != 1 || tasks[0].(map[string]any)["status"] != "active" {
		t.Fatalf("the task instances are %v", tasks)
	}
	if ok, err := h.Step(ctx); ok || err != nil {
		t.Fatalf("a step with an empty queue gave %v, %v", ok, err)
	}
	replay, err := h.Replay(ctx)
	want := `{"status":"ok","after":"0","sourced":"0","passes":[{"sequence":"1","result":"equal"},{"sequence":"2","result":"equal"},{"sequence":"3","result":"equal"}]}`
	if err != nil || string(replay.JSON()) != want {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// P-9: a failed commit changes nothing in the store, and the host does the pass again from the same state.
func TestFailedCommit(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	fault := errors.New("the transaction failed")
	var lost Transition
	store.CommitFault = func(tr Transition) error {
		lost = tr
		return fault
	}
	if ok, err := h.Step(ctx); ok || !errors.Is(err, fault) {
		t.Fatalf("the step gave %v, %v", ok, err)
	}
	if lost.Sequence != 1 || lost.Effects != 1 || len(lost.part(KindEffect)) == 0 || len(lost.part(KindPass)) == 0 {
		t.Fatalf("the transition of the failed commit is %+v", lost)
	}
	passes, _ := store.Passes()
	if state := storeState(t, store); state != nil || len(passes) != 0 || len(store.Effects()) != 0 || len(store.Deliveries()) != 0 {
		t.Fatalf("the failed commit changed the store: %s, %v", state, passes)
	}
	if event, ok, _ := store.Queued(2); ok {
		t.Fatalf("the failed commit put an event in the queue: %s", event)
	}
	store.CommitFault = nil
	step(t, h)
	passes, _ = store.Passes()
	// Each attempt has its own key (P-13), so only the tag of the event can be different.
	again, first := read(t, passes[0].Record).(map[string]any), read(t, lost.part(KindPass)).(map[string]any)
	delete(again, "event_tag")
	delete(first, "event_tag")
	if len(passes) != 1 || !reflect.DeepEqual(again, first) {
		t.Fatal("the second pass did not give the record of the first pass")
	}
	keys := store.Keys()
	if len(keys) != 1 || len(keys[0]) != 32 || bytes.Equal(keys[0], lost.part(KindKey)) {
		t.Fatalf("the store has %d keys, want one new key", len(keys))
	}
}

// editable is a store whose records a test can change, for the replay of a changed store.
type editable struct {
	*Memory
	change func([]Record) []Record
}

func (e *editable) Read(ctx context.Context, kinds ...Kind) (Progress, []Record, error) {
	progress, records, err := e.Memory.Read(ctx, kinds...)
	if e.change != nil && slices.Contains(kinds, KindPass) {
		records = e.change(records)
	}
	return progress, records, err
}

// lost gives a store that lost the keys of these passes.
func lost(passes ...int) func([]Record) []Record {
	return func(records []Record) []Record {
		return slices.DeleteFunc(records, func(r Record) bool { return r.Kind == KindKey && slices.Contains(passes, r.Sequence) })
	}
}

// The host gives each pass its own key, and the replay finds a changed model proposal (Y-12). A store with
// a lost key gives a refusal, and the loop continues (P-13).
func TestReplayWithKeys(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &editable{Memory: &Memory{}}
	h := start(t, desk(t, store, &now))
	const chat = `{"id": "chat-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "South", "source": "model"}], "confirms": []}}`
	submit(t, h, chat, "queued")
	submit(t, h, form, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	replay := func(name, want string) {
		t.Helper()
		if r, err := h.Replay(ctx); err != nil || string(r.JSON()) != want {
			t.Errorf("%s: the replay gave %s, %v, want %s", name, r.JSON(), err, want)
		}
	}
	const equal = `{"status":"ok","after":"0","sourced":"0","passes":[{"sequence":"1","result":"equal"},{"sequence":"2","result":"equal"},{"sequence":"3","result":"equal"}]}`
	replay("the original store", equal)
	store.change = func(records []Record) []Record {
		records[0].Bytes = bytes.Replace(records[0].Bytes, []byte("South"), []byte("West"), 1)
		return records
	}
	replay("a changed proposal", `{"status":"ok","after":"0","sourced":"0","passes":[{"sequence":"1","result":"different","part":"event"},{"sequence":"2","result":"inputs-unavailable"},{"sequence":"3","result":"inputs-unavailable"}]}`)
	// V-10: the records give the range, so a lost key never gives a smaller range.
	for name, passes := range map[string][]int{"a lost first key": {1}, "a lost middle key": {2}, "a lost last key": {3}, "no key": {1, 2, 3}} {
		store.change = lost(passes...)
		replay(name, `{"status":"refused","reason":"invalid-replay-input","input":"keys"}`)
	}
	submit(t, h, action, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatalf("the loop stopped after a lost key: %v", err)
	}
	store.change = nil
	replay("the store after the last pass", strings.Replace(equal, `]}`, `,{"sequence":"4","result":"equal"}]}`, 1))
	// The state, the events and the records have no key.
	passes, _ := store.Passes()
	for _, key := range store.Keys() {
		for _, data := range append([][]byte{storeState(t, store.Memory)}, passes[0].Event, passes[0].Record, passes[1].Record) {
			if bytes.Contains(data, key) || bytes.Contains(data, []byte(hex.EncodeToString(key))) {
				t.Fatal("a record of the store has the key of a pass")
			}
		}
	}
}

// earlierPass puts the first event into the queue and does its pass as an earlier release: v0.2.0 if second is true, and
// v0.1.0 if not.
func earlierPass(t *testing.T, h *Host, c Config, event string, second bool) {
	t.Helper()
	submit(t, h, event, "queued")
	queued, _, _ := c.Store.(*Memory).Queued(1)
	key := make([]byte, 32)
	r := core.Pass(c.Declaration, c.Graph, c.Table, []byte(firstState), queued, application{&c})
	if second {
		r = core.Pass2(c.Declaration, c.Graph, c.Table, []byte(firstState), queued, application{&c}, key)
	}
	writer, err := c.Store.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first := transition(1, r, key)
	first.Put = slices.DeleteFunc(first.Put, func(r Record) bool { return r.Kind == KindKey && !second })
	if err := errors.Join(writer.Commit(ctx, first), writer.Release(ctx)); err != nil {
		t.Fatal(err)
	}
}

// A store of an earlier release has records of the operation pass and no key, or records of pass-2. The host continues
// it with pass-3, and the replay checks each pass (P-13, Y-11, V-4, V-10).
func TestEarlierStore(t *testing.T) {
	for name, earlier := range map[string]struct {
		second        bool
		before, after string
	}{
		"v0.1.0": {false, `{"status":"ok","passes":[{"sequence":"1","result":"equal"}]}`, `{"status":"ok","after":"1","sourced":"1",`},
		"v0.2.0": {true, `{"status":"ok","after":"0","passes":[{"sequence":"1","result":"equal"}]}`, `{"status":"ok","after":"0","sourced":"1",`},
	} {
		now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
		store := &Memory{}
		c := desk(t, store, &now)
		h := start(t, c)
		earlierPass(t, h, c, form, earlier.second)
		if replay, err := h.Replay(ctx); err != nil || string(replay.JSON()) != earlier.before {
			t.Fatalf("%s: the replay of the earlier store gave %s, %v", name, replay.JSON(), err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		want := earlier.after + `"passes":[{"sequence":"1","result":"equal"},{"sequence":"2","result":"equal"}]}`
		if replay, err := h.Replay(ctx); err != nil || string(replay.JSON()) != want {
			t.Fatalf("%s: the replay after the first new pass gave %s, %v", name, replay.JSON(), err)
		}
		if state := storeState(t, store); !bytes.Contains(state, []byte(`"facts":["all","all"]`)) {
			t.Errorf("%s: the state of the earlier release has sources: %s", name, state)
		}
	}
}

func TestStartRefused(t *testing.T) {
	now := time.Now()
	for name, change := range map[string]func(*Config){
		"activation-missing": func(c *Config) { c.Activation = nil },
		"script-missing":     func(c *Config) { c.Scripts["collect"] = nil },
		"declaration-mismatch": func(c *Config) {
			c.Declaration = append(c.Declaration, ' ')
		},
	} {
		c := desk(t, &Memory{}, &now)
		change(&c)
		var refusal *Refusal
		if _, err := Start(ctx, c); !errors.As(err, &refusal) || refusal.Operation != "start" || refusal.Result.Reason != name {
			t.Errorf("%s: the start gave %v", name, err)
		}
	}
	c := desk(t, &Memory{}, &now)
	c.Clock = nil
	if _, err := Start(ctx, c); err == nil {
		t.Error("the host started with no clock")
	}
}

// E-4 and E-5: a refused event and a second event with one ID do not go into the queue.
// A change of a buffer or of the scripts of the caller after the start does not change the host (H-2).
func TestStartCopiesTheConfiguration(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	c := desk(t, &Memory{}, &now)
	h := start(t, c)
	for _, buffer := range [][]byte{c.Activation, c.Declaration, c.Graph, c.Table} {
		clear(buffer)
	}
	clear(c.Scripts)
	submit(t, h, form, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	submit(t, h, action, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	state, err := h.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(state), `"task":"renew","status":"active"`) {
		t.Fatalf("the action did not start the task: %s", state)
	}
	replay, err := h.Replay(ctx)
	if err != nil || replay.Status != "ok" {
		t.Fatalf("the replay has the status %q, %v", replay.Status, err)
	}
}

// faulty is a store whose writer refuses one time an event with the ID in fault.
type faulty struct {
	*Memory
	fault string
}

type faultyWriter struct {
	Writer
	f *faulty
}

func (f *faulty) Acquire(ctx context.Context) (Writer, error) {
	writer, err := f.Memory.Acquire(ctx)
	return faultyWriter{writer, f}, err
}

func (w faultyWriter) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	if id == w.f.fault {
		w.f.fault = ""
		return false, errors.New("the store did not take the event")
	}
	return w.Writer.Enqueue(ctx, id, make)
}

// If the store does not take a result event, the host keeps the result. The next Step puts it in the
// queue, and its pass applies it (F-6).
func TestResultAfterFailedEnqueue(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &faulty{Memory: &Memory{}, fault: "result-e1-1"}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	// The store has the pass of the submission, so the step gives true with the error of the effect.
	if done, err := h.Step(ctx); !done || err == nil {
		t.Fatalf("the step with the failed enqueue gave %v, %v", done, err)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	passes, err := store.Passes()
	if err != nil || len(passes) != 2 {
		t.Fatalf("the store has %d passes, %v, want 2", len(passes), err)
	}
	if record := string(passes[1].Record); !strings.Contains(record, `"result":"e1-1"`) || !strings.Contains(record, `"ranked"`) {
		t.Fatalf("the second pass did not apply the rank result: %s", record)
	}
	state, err := h.State(ctx)
	if err != nil || strings.Contains(string(state), `"state":"sent"`) {
		t.Fatalf("the state has an effect with no result: %s, %v", state, err)
	}
}

// ordered is a store that adds the name of each write to a list. WriteSent fails while fault is not nil.
type ordered struct {
	*Memory
	calls *[]string
	fault error
}

func (o *ordered) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	*o.calls = append(*o.calls, "enqueue "+id)
	return o.Memory.Enqueue(ctx, id, make)
}

func (o *ordered) Acquire(ctx context.Context) (Writer, error) {
	*o.calls = append(*o.calls, "acquire")
	writer, err := o.Memory.Acquire(ctx)
	return orderedWriter{writer, o}, err
}

type orderedWriter struct {
	Writer
	o *ordered
}

func (w orderedWriter) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	*w.o.calls = append(*w.o.calls, "enqueue "+id)
	return w.Writer.Enqueue(ctx, id, make)
}

func (w orderedWriter) Commit(ctx context.Context, t Transition) error {
	*w.o.calls = append(*w.o.calls, "commit")
	return w.Writer.Commit(ctx, t)
}

func (w orderedWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	*w.o.calls = append(*w.o.calls, "sent")
	if w.o.fault != nil {
		return w.o.fault
	}
	return w.Writer.WriteSent(ctx, sequence, number, delivery)
}

// F-4: the host writes sent before it starts the rank call. If the write fails, no call occurs, and the
// next Step writes sent again and then does the call one time.
func TestSentBeforeRank(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	var calls []string
	store := &ordered{Memory: &Memory{}, calls: &calls, fault: errors.New("the store did not write sent")}
	h := start(t, desk(t, store, &now))
	h.rank = func(graph, table, request []byte) []byte {
		calls = append(calls, "rank")
		return localRank(graph, table, request)
	}
	submit(t, h, form, "queued")
	if done, err := h.Step(ctx); !done || !errors.Is(err, store.fault) {
		t.Fatalf("the step gave %v, %v", done, err)
	}
	if got, want := strings.Join(calls, ", "), "enqueue form-1, acquire, commit, sent"; got != want {
		t.Fatalf("with a failed write of sent, the calls are %q, want %q", got, want)
	}
	calls, store.fault = nil, nil
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(calls, ", "), "sent, rank, enqueue result-e1-1, commit"; got != want {
		t.Fatalf("the calls are %q, want %q", got, want)
	}
}

func TestSubmitStatus(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, store, &now))
	status, err := h.Submit(ctx, []byte(strings.Replace(form, "member-form", "fine-paid", 1)))
	if err != nil || status.Status != "refused" || status.Refusal.Reason != "unknown-event-type" {
		t.Fatalf("the status is %+v, %v", status, err)
	}
	submit(t, h, form, "queued")
	submit(t, h, form, "duplicate")
	if _, ok, _ := store.Queued(2); ok {
		t.Error("a refused event or a duplicate went into the queue")
	}
}

// T-3 to T-7: a script sets a timer. When the timer is due, the host queues its event. The script
// then asks for a notification, and the host records the delivery request and queues the result.
func TestTimerAndDelivery(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	c := desk(t, store, &now)
	c.Scripts["renew"] = func(input []byte) []byte {
		var call struct{ Event struct{ Type string } }
		if err := json.Unmarshal(input, &call); err != nil {
			return nil
		}
		switch call.Event.Type {
		case "desk-action":
			return []byte(`{"status": "active", "timers": [{"id": "r1", "type": "return-reminder", "due": "2026-12-14T09:00:00Z"}], "cancel": [], "notifications": []}`)
		case "return-reminder":
			return []byte(`{"status": "active", "timers": [], "cancel": [], "notifications": [{"id": "n1", "body": {"text": "Your loan ends in 3 days."}}]}`)
		}
		return []byte(`{"status": "completed", "timers": [], "cancel": [], "notifications": []}`)
	}
	h := start(t, c)
	// The action has the sequence 2, and the result of the rank effect e1-1 has the sequence 3.
	submit(t, h, form, "queued")
	submit(t, h, action, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if timers := read(t, storeState(t, store), "timers").([]any); len(timers) != 1 || timers[0].(map[string]any)["set"] != "2" {
		t.Fatalf("the timers are %v", timers)
	}
	if due, err := h.Tick(ctx); due != 0 || err != nil {
		t.Fatalf("a timer was due before its time: %d, %v", due, err)
	}
	now = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	passes, _ := store.Passes()
	if len(passes) != 5 || read(t, passes[3].Event, "id") != "timer-r1-2" || read(t, passes[4].Event, "id") != "result-e4-1" {
		t.Fatalf("the store has %d passes", len(passes))
	}
	deliveries := store.Deliveries()
	if len(deliveries) != 1 || read(t, deliveries[0], "notification") != "n1" || read(t, deliveries[0], "body", "text") != "Your loan ends in 3 days." {
		t.Fatalf("the delivery requests are %s", deliveries)
	}
	state := storeState(t, store)
	if len(read(t, state, "timers").([]any)) != 0 || len(read(t, state, "notifications").([]any)) != 0 ||
		read(t, state, "tasks").([]any)[0].(map[string]any)["status"] != "completed" {
		t.Fatalf("the state after the delivery is %s", state)
	}
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 5 {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// broken is a store that gives a state with no shape of P-6.
type broken struct{ *Memory }

func (broken) Read(context.Context, ...Kind) (Progress, []Record, error) {
	return Progress{}, []Record{{Ref{KindState, 0, 1}, []byte(`{"ottam":"state/1","sequence":"0","timers":[],"notifications":[],"effects":[],"facts":[],"proposals":[]}`)}}, nil
}

// P-5: a refusal of pass stops the loop of the user, and the host reports it.
func TestPassRefusalStopsTheLoop(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, broken{store}, &now))
	submit(t, h, form, "queued")
	var refusal *Refusal
	if ok, err := h.Step(ctx); ok || !errors.As(err, &refusal) || refusal.Operation != "pass" || refusal.Result.Reason != "invalid-state" {
		t.Fatalf("the step gave %v, %v", ok, err)
	}
	if refusal.Error() != "ottam: pass refused: invalid-state (input state)" {
		t.Errorf("the error text is %q", refusal.Error())
	}
	if _, err := h.Step(ctx); !errors.As(err, &refusal) {
		t.Errorf("the second step gave %v", err)
	}
	if _, err := h.Submit(ctx, []byte(action)); !errors.As(err, &refusal) {
		t.Errorf("the host took an event after the stop: %v", err)
	}
	if passes, _ := store.Passes(); len(passes) != 0 {
		t.Error("the host committed a transition for the refused pass")
	}
}
