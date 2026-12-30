package host

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

var errStop = errors.New("the process stopped")

// disk is a store that keeps its data after a stop of the process. The process stops at the write with the
// number stop, before that write or after it. Then each call gives an error, until boot starts a new process.
type disk struct {
	*Memory
	writes int
	stop   int // 0 is no stop.
	after  bool
	dead   bool
}

// boot starts a new process. The role of the earlier process ends with that process.
func (d *disk) boot(stop int, after bool) {
	d.Memory.Revoke()
	d.arm(stop, after)
}

// arm sets the next stop of the same process.
func (d *disk) arm(stop int, after bool) { d.writes, d.stop, d.after, d.dead = 0, stop, after, false }

func (d *disk) write(do func() error) error {
	if d.dead {
		return errStop
	}
	d.writes++
	if d.writes != d.stop {
		return do()
	}
	d.dead = true
	if d.after {
		if err := do(); err != nil {
			return err
		}
	}
	return errStop
}

func (d *disk) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (queued bool, err error) {
	err = d.write(func() (e error) {
		queued, e = d.Memory.Enqueue(ctx, id, make)
		return e
	})
	return queued, err
}
func (d *disk) Acquire(ctx context.Context) (writer Writer, err error) {
	err = d.write(func() (e error) {
		writer, e = d.Memory.Acquire(ctx)
		return e
	})
	if err != nil {
		return nil, err
	}
	return &diskWriter{writer, d}, nil
}

type diskWriter struct {
	Writer
	d *disk
}

func (w *diskWriter) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (queued bool, err error) {
	err = w.d.write(func() (e error) {
		queued, e = w.Writer.Enqueue(ctx, id, make)
		return e
	})
	return queued, err
}
func (w *diskWriter) Commit(ctx context.Context, t Transition) error {
	return w.d.write(func() error { return w.Writer.Commit(ctx, t) })
}
func (w *diskWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	return w.d.write(func() error { return w.Writer.WriteSent(ctx, sequence, number, delivery) })
}
func (w *diskWriter) Release(ctx context.Context) error {
	return w.d.write(func() error { return w.Writer.Release(ctx) })
}

// reminder is the library desk with a script that asks for one notification and ends with its result. told
// gets the result that the script read. The host can repeat a pass, so the test reads only the last value.
func reminder(t *testing.T, store Store, now *time.Time, told *string) Config {
	c := desk(t, store, now)
	c.Scripts["renew"] = func(input []byte) []byte {
		var call struct {
			Event struct {
				Type string
				Data struct{ Result struct{ Delivery string } }
			}
		}
		if json.Unmarshal(input, &call) != nil {
			return nil
		}
		if call.Event.Type == "desk-action" {
			return []byte(`{"status": "active", "timers": [], "cancel": [], "notifications": [{"id": "n1", "body": {"text": "Your loan ends in 3 days."}}]}`)
		}
		*told = call.Event.Data.Result.Delivery
		return []byte(`{"status": "completed", "timers": [], "cancel": [], "notifications": []}`)
	}
	return c
}

// life is one process: it starts, sends the two events of the application again and runs to the end or to its
// stop.
func life(t *testing.T, c Config) error {
	h := start(t, c)
	for _, event := range []string{form, action} {
		if _, err := h.Submit(ctx, []byte(event)); err != nil {
			return err
		}
	}
	if err := h.Run(ctx); err != nil {
		return err
	}
	return h.Release(ctx)
}

// F-9: the process stops at each write, before the write and after it, and stops again at each write of the
// second process. After the last start, each effect has one result, no delivery occurs two times, the script
// has the result, and the replay of each pass gives equal with no effect.
func TestStopAtEachWrite(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	seen := map[string]int{}
	const writes = 16 // More than the writes of one complete run. A stop that does not occur changes nothing.
	for first := range writes * 2 {
		for second := range writes*2 + 1 {
			store, told := &disk{Memory: &Memory{}}, ""
			c := reminder(t, store, &now, &told)
			name := fmt.Sprintf("stops %d and %d", first, second)
			store.boot(first/2+1, first%2 == 1)
			if err := life(t, c); err != nil && !errors.Is(err, errStop) {
				t.Fatalf("%s: the first process gave %v", name, err)
			}
			if second > 0 {
				store.boot((second+1)/2, second%2 == 0)
				if err := life(t, c); err != nil && !errors.Is(err, errStop) {
					t.Fatalf("%s: the second process gave %v", name, err)
				}
			}
			store.boot(0, false)
			if err := life(t, c); err != nil {
				t.Fatalf("%s: the last process gave %v", name, err)
			}
			state := storeState(t, store.Memory)
			effects := read(t, state, "effects").([]any)
			if len(effects) != 1 || effects[0].(map[string]any)["kind"] != "rank" || effects[0].(map[string]any)["state"] != "done" ||
				len(read(t, state, "notifications").([]any)) != 0 || read(t, state, "router", "effect") != "e1-1" ||
				read(t, state, "tasks").([]any)[0].(map[string]any)["status"] != "completed" {
				t.Fatalf("%s: the state is %s", name, state)
			}
			deliveries := len(store.Deliveries())
			if deliveries != 1 || (told != "delivered" && told != "unknown") {
				t.Fatalf("%s: the store has %d delivery requests, and the script got %q", name, deliveries, told)
			}
			seen[told]++
			passes, _ := store.Passes()
			if len(passes) != 4 {
				t.Fatalf("%s: the store has %d passes, want 4", name, len(passes))
			}
			writesBefore := store.writes
			replay, err := start(t, c).Replay(ctx)
			if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 4 || store.writes != writesBefore {
				t.Fatalf("%s: the replay gave %s, %v", name, replay.JSON(), err)
			}
		}
	}
	if seen["delivered"] == 0 || seen["unknown"] == 0 {
		t.Errorf("the results are %v, want each of the two results", seen)
	}
}

// A write of sent that gives an error can be in the store. The same process then does the search of F-9.
func TestWriteSentErrorAfterTheWrite(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	store, told := &disk{Memory: &Memory{}}, ""
	h := start(t, reminder(t, store, &now, &told))
	submit(t, h, form, "queued")
	submit(t, h, action, "queued")
	step(t, h)
	store.arm(2, true) // The commit of the action, then the write of sent for its delivery.
	if done, err := h.Step(ctx); !done || !errors.Is(err, errStop) {
		t.Fatalf("the step gave %v, %v", done, err)
	}
	store.arm(0, false)
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if told != "unknown" || len(store.Deliveries()) != 1 {
		t.Fatalf("the script got %q, and the store has %d delivery requests", told, len(store.Deliveries()))
	}
}

// F-10: after a change of the declaration, the host does no call for an earlier effect. The pass discards the
// result, and no notification stays in the state (T-9).
func TestRecoveryAfterChangedDeclaration(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	for name, stop := range map[string]struct {
		write      int
		after      bool
		deliveries int
	}{"pending": {1, true, 0}, "sent": {2, true, 1}} {
		store, told := &disk{Memory: &Memory{}}, ""
		c := reminder(t, store, &now, &told)
		h := start(t, c)
		submit(t, h, form, "queued")
		submit(t, h, action, "queued")
		step(t, h)
		store.arm(stop.write, stop.after)
		if _, err := h.Step(ctx); !errors.Is(err, errStop) {
			t.Fatalf("%s: the step gave %v", name, err)
		}
		c.Declaration = fixture(t, "desk-limit-1.declaration.json")
		c.Activation = activation("1", c.Declaration)
		store.boot(0, false)
		h = start(t, c)
		h.rank = func(_, _, _ []byte) []byte {
			t.Errorf("%s: the host did a rank call for an effect of a different declaration", name)
			return nil
		}
		if err := h.Run(ctx); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		state := storeState(t, store.Memory)
		passes, _ := store.Passes()
		last := passes[len(passes)-1].Record
		if codes := fmt.Sprint(read(t, last, "codes")); codes != "[declaration-changed]" || told != "" ||
			len(store.Deliveries()) != stop.deliveries || len(read(t, state, "notifications").([]any)) != 0 {
			t.Errorf("%s: the codes are %s, the script got %q, the store has %d delivery requests, and the state is %s",
				name, codes, told, len(store.Deliveries()), state)
		}
	}
}

// F-11: a process with a different declaration puts the result of each effect in the queue and stops before
// its first commit. Then the first declaration is active again. The ranked list is not lost, and the script
// gets the result of the delivery.
func TestReturnToEarlierDeclaration(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	store, told := &disk{Memory: &Memory{}}, ""
	first := reminder(t, store, &now, &told)
	second := first
	second.Declaration = fixture(t, "desk-limit-1.declaration.json")
	second.Activation = activation("1", second.Declaration)
	// between runs the first declaration for one event. That process stops after the commit. Then it runs the
	// second declaration, which stops at its commit: the writes before it are the role, sent and the result event.
	between := func(event string) {
		h := start(t, first)
		submit(t, h, event, "queued")
		store.boot(2, true)
		if _, err := h.Step(ctx); !errors.Is(err, errStop) {
			t.Fatalf("the first declaration gave %v", err)
		}
		store.boot(4, false)
		if _, err := start(t, second).Step(ctx); !errors.Is(err, errStop) {
			t.Fatalf("the second declaration gave %v", err)
		}
		store.boot(0, false)
		if err := start(t, first).Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	between(form)
	state := storeState(t, store.Memory)
	if effect := read(t, state, "router", "effect"); effect != "e2-1" {
		t.Fatalf("the ranked list comes from %v, and the state is %s", effect, state)
	}
	between(action)
	if told != "unknown" || len(store.Deliveries()) != 0 {
		t.Errorf("the script got %q, and the store has %d delivery requests", told, len(store.Deliveries()))
	}
	replay, err := start(t, first).Replay(ctx)
	if passes, _ := store.Passes(); err != nil || len(passes) != 5 || strings.Count(string(replay.JSON()), `"result":"equal"`) != 5 {
		t.Errorf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// F-9: a call that stops with a panic leaves an effect that is sent. If the caller continues, the same host
// gives the effect a result.
func TestPanicInCall(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	good := h.rank
	h.rank = func(_, _, _ []byte) []byte { panic("a synthetic fault") }
	func() {
		defer func() { _ = recover() }()
		_, _ = h.Step(ctx)
	}()
	h.rank = good
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if effect := read(t, storeState(t, store), "router", "effect"); effect != "e1-1" {
		t.Errorf("the ranked list comes from %v", effect)
	}
}

// F-9: the order of the effects is the order of the numbers, not the byte order of the IDs.
func TestEffectOrder(t *testing.T) {
	_, _, records, err := effectRecords([]byte(`{"effects":[{"id":"e10-1","kind":"rank","state":"sent","declaration":"d"},{"id":"e9-10","kind":"rank","state":"sent","declaration":"d"},{"id":"e9-2","kind":"rank","state":"sent","declaration":"d"}]}`))
	ids := []string{}
	for _, r := range records {
		ids = append(ids, r.id)
	}
	if err != nil || !slices.Equal(ids, []string{"e9-2", "e9-10", "e10-1"}) {
		t.Fatalf("the order is %v, %v", ids, err)
	}
}

// F-8: the size of the state does not grow with the revisions of one fact.
func TestStateSize(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	h := start(t, desk(t, store, &now))
	sizes := map[int]int{}
	for n := 1; n <= 400; n++ {
		value := []string{"North", "South"}[n%2]
		submit(t, h, fmt.Sprintf(`{"id": "form-%d", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "%s", "source": "user"}], "confirms": []}}`, n, value), "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		sizes[n] = len(storeState(t, store))
	}
	// Only the counts and the IDs with more digits make the state longer.
	if sizes[400]-sizes[2] > 20 || strings.Count(string(storeState(t, store)), `"kind"`) != 1 {
		t.Errorf("the state has %d bytes after 2 revisions and %d bytes after 400", sizes[2], sizes[400])
	}
	if replay, err := h.Replay(ctx); err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 800 {
		t.Errorf("the replay does not give equal for each pass: %v", err)
	}
}
