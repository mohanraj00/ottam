package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// paused is the store of a host that stops at one point: before or after one operation of its writer, or
// before or after one rank call. The host continues when the test closes resume.
type paused struct {
	*Memory
	at, count       int
	after           bool
	reached, resume chan struct{}
}

func (p *paused) point(do func()) {
	p.count++
	stop := p.count == p.at
	if stop && !p.after {
		close(p.reached)
		<-p.resume
	}
	do()
	if stop && p.after {
		close(p.reached)
		<-p.resume
	}
}

func (p *paused) Acquire(ctx context.Context) (writer Writer, err error) {
	p.point(func() { writer, err = p.Memory.Acquire(ctx) })
	if err != nil {
		return nil, err
	}
	return &pausedWriter{writer, p}, nil
}

type pausedWriter struct {
	Writer
	p *paused
}

func (w *pausedWriter) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (queued bool, err error) {
	w.p.point(func() { queued, err = w.Writer.Enqueue(ctx, id, make) })
	return queued, err
}

func (w *pausedWriter) Commit(ctx context.Context, t Transition) (err error) {
	w.p.point(func() { err = w.Writer.Commit(ctx, t) })
	return err
}

func (w *pausedWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) (err error) {
	w.p.point(func() { err = w.Writer.WriteSent(ctx, sequence, number, delivery) })
	return err
}

// W-1 to W-5: a second host takes the role at each point of the first host, and it does all work. After that,
// the first host changes nothing and stops its loop, and it still takes an event of the application.
func TestTwoHosts(t *testing.T) {
	now, lost, results := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), 0, map[string]int{}
	for at := 0; ; at++ {
		if at == 100 {
			t.Fatal("the first host does not come to its end")
		}
		name := fmt.Sprintf("point %d", at)
		store, told, newTold := &Memory{}, "", ""
		stop := &paused{Memory: store, at: at/2 + 1, after: at%2 == 1, reached: make(chan struct{}), resume: make(chan struct{})}
		first, second := start(t, reminder(t, stop, &now, &told)), start(t, reminder(t, store, &now, &newTold))
		first.rank = func(graph, table, request []byte) (result []byte) {
			stop.point(func() { result = localRank(graph, table, request) })
			return result
		}
		submit(t, first, form, "queued")
		submit(t, first, action, "queued")
		done := make(chan error, 1)
		go func() { done <- first.Run(ctx) }()
		select {
		case err := <-done:
			// The first host has fewer points than at, so the test has each one.
			if err != nil || lost < 10 {
				t.Fatalf("%s: the first host gave %v, and it lost the role %d times", name, err, lost)
			}
			// W-6: the script gets unknown when the first host wrote sent for the delivery.
			if results["unknown"] == 0 || results["delivered"] == 0 {
				t.Fatalf("the results of the delivery are %v, want each of the two results", results)
			}
			return
		case <-stop.reached:
		}
		store.Revoke()
		if err := second.Run(ctx); err != nil {
			t.Fatalf("%s: the second host gave %v", name, err)
		}
		before := contents(t, store)
		close(stop.resume)
		err := <-done
		if err != nil && !errors.Is(err, ErrWriterLost) && !errors.Is(err, ErrWriterBusy) {
			t.Fatalf("%s: the first host gave %v", name, err)
		}
		if !reflect.DeepEqual(before, contents(t, store)) {
			t.Fatalf("%s: the first host changed the store after it lost the role", name)
		}
		submit(t, first, strings.Replace(form, "form-1", "form-2", 1), "queued")
		if _, again := first.Step(ctx); again == nil || err != nil && !errors.Is(again, err) {
			t.Fatalf("%s: a later step of the first host gave %v", name, again)
		}
		if errors.Is(err, ErrWriterLost) {
			lost++
			// The role is free, but the host does not take it again (W-4).
			if err := second.Release(ctx); err != nil {
				t.Fatalf("%s: the return of the role gave %v", name, err)
			}
			if _, err := first.Step(ctx); !errors.Is(err, ErrWriterLost) {
				t.Fatalf("%s: with a free role, the first host gave %v", name, err)
			}
		}
		if err := second.Run(ctx); err != nil {
			t.Fatalf("%s: the second host gave %v", name, err)
		}
		results[newTold]++
		state, passes := storeState(t, store), contents(t, store).Progress.Passes
		replay, err := second.Replay(ctx)
		if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != passes || passes != 5 {
			t.Fatalf("%s: the replay of %d passes gave %s, %v", name, passes, replay.JSON(), err)
		}
		if len(store.Deliveries()) != 1 || len(read(t, state, "notifications").([]any)) != 0 || strings.Contains(string(state), `"state":"sent"`) {
			t.Fatalf("%s: the store has %d delivery requests, and the state is %s", name, len(store.Deliveries()), state)
		}
	}
}

// W-2: a host can return the role, and it takes the role again at its next step.
func TestRelease(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	store := &Memory{}
	first, second := start(t, desk(t, store, &now)), start(t, desk(t, store, &now))
	if err := first.Release(ctx); err != nil {
		t.Fatalf("a release with no role gave %v", err)
	}
	submit(t, first, form, "queued")
	step(t, first)
	if _, err := second.Step(ctx); !errors.Is(err, ErrWriterBusy) {
		t.Fatalf("the second host gave %v", err)
	}
	if _, err := second.Tick(ctx); !errors.Is(err, ErrWriterBusy) {
		t.Fatalf("the second host gave %v", err)
	}
	if err := first.Release(ctx); err != nil {
		t.Fatal(err)
	}
	step(t, second)
	if err := second.Release(ctx); err != nil {
		t.Fatal(err)
	}
	submit(t, second, action, "queued")
	step(t, first)
}

// calls keeps each transition and the number of each write of sent.
type calls struct {
	*Memory
	commits []Transition
	sent    map[int][]int // The numbers of the writes of sent for each sequence, in their order.
	state   []byte        // The state record after the last write of sent of the first pass.
	ran     *int          // The number of the calculations that ended.
	before  []int         // This number at each write of sent of the first pass.
}

type callsWriter struct {
	Writer
	c *calls
}

func (c *calls) Acquire(ctx context.Context) (Writer, error) {
	writer, err := c.Memory.Acquire(ctx)
	return callsWriter{writer, c}, err
}

func (w callsWriter) Commit(ctx context.Context, t Transition) error {
	w.c.commits = append(w.c.commits, t)
	return w.Writer.Commit(ctx, t)
}

func (w callsWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	w.c.sent[sequence] = append(w.c.sent[sequence], number)
	if sequence == 1 {
		w.c.before = append(w.c.before, *w.c.ran)
	}
	err := w.Writer.WriteSent(ctx, sequence, number, delivery)
	if sequence == 1 {
		w.c.state, _, _ = w.c.Get(ctx, Ref{KindState, 1, 1})
	}
	return err
}

// F-12, F-14 and P-15: a pass with 64 calculations writes its state one time. The writes of sent have the order
// of the numbers, not of the IDs. Each call ends before the next write, and no write changes the state record.
func TestManyEffects(t *testing.T) {
	const many = 64
	ran := 0
	store := &calls{Memory: &Memory{}, sent: map[int][]int{}, ran: &ran}
	c := shop(t, store, &ran)
	var parts struct{ Calculations []map[string]any }
	if err := json.Unmarshal(c.Declaration, &parts); err != nil {
		t.Fatal(err)
	}
	entries, calculation := []string{}, c.Calculations["delivery-price"]
	c.Calculations = map[string]Calculation{}
	for i := range many {
		id := fmt.Sprintf("price-%02d", i)
		parts.Calculations[0]["id"] = id
		entry, err := json.Marshal(parts.Calculations[0])
		if err != nil {
			t.Fatal(err)
		}
		entries, c.Calculations[id] = append(entries, string(entry)), calculation
	}
	head, _, _ := bytes.Cut(c.Declaration, []byte(`"calculations": [`))
	c.Declaration = fmt.Appendf(nil, `%s"calculations": [%s]}`, head, strings.Join(entries, ", "))
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	submit(t, h, order("form-1", "weight", "2", "zone", "4"), "queued")
	step(t, h)
	made := store.commits[0].Effects
	if made < many || len(store.sent[1]) != made || ran != many {
		t.Fatalf("the pass made %d effects, the host wrote sent for %d, and it did %d calculations", made, len(store.sent[1]), ran)
	}
	ended := 0
	for i, number := range store.sent[1] {
		if number != i+1 {
			t.Fatalf("the numbers of the writes of sent are %v", store.sent[1])
		}
		if store.before[i] != ended {
			t.Fatalf("at the write of sent for the effect %d, %d calculations ended, want %d", number, store.before[i], ended)
		}
		record, _, err := store.Get(ctx, Ref{KindEffect, 1, number})
		if err != nil {
			t.Fatal(err)
		}
		if read(t, record, "kind") == "calculate" {
			ended++
		}
	}
	for _, r := range store.commits[0].Put {
		if id := fmt.Sprintf("e%d-%d", r.Sequence, r.Number); r.Kind == KindEffect && read(t, r.Bytes, "id") != id {
			t.Fatalf("the record of the effect %s has the ID %v", id, read(t, r.Bytes, "id"))
		}
	}
	if !bytes.Equal(store.state, store.commits[0].part(KindState)) {
		t.Fatal("a write of sent changed the state record")
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	state := storeState(t, store.Memory)
	if got := strings.Count(string(state), `"status":"current"`); got != many {
		t.Fatalf("the state has %d current results", got)
	}
	if replay, err := h.Replay(ctx); err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(store.commits) {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// F-13: if the numbers and the state record of a store do not agree, the host does no pass and no call.
func TestStoreWithWrongState(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	last := Ref{KindState, 2, 1}
	for name, change := range map[string]func(*Memory){
		"too many effects that are sent": func(m *Memory) { m.progress.Sent, m.progress.Effects = 1, 1 },
		"a lost state":                   func(m *Memory) { delete(m.records[KindState], last) },
		"a state of a different commit": func(m *Memory) {
			m.write(Record{Ref{KindState, 1, 1}, m.records[KindState][last]})
			delete(m.records[KindState], last)
		},
	} {
		store := &Memory{}
		h := start(t, desk(t, store, &now))
		submit(t, h, form, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		change(store)
		submit(t, h, action, "queued")
		h.rank = func(_, _, _ []byte) []byte {
			t.Errorf("%s: the host did a rank call", name)
			return nil
		}
		if state, err := h.State(ctx); err == nil {
			t.Errorf("%s: the host gave the state %s", name, state)
		}
		before := contents(t, store)
		if done, err := h.Step(ctx); done || err == nil {
			t.Errorf("%s: the step gave %v, %v", name, done, err)
		}
		if !reflect.DeepEqual(before, contents(t, store)) {
			t.Errorf("%s: the host changed the store", name)
		}
	}
}
