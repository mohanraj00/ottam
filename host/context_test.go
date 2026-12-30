package host

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"time"
)

// The points at which the context of a caller ends in one call of the store (P-19).
const (
	endsBefore = iota // Before the call.
	endsDuring        // During the call. The store wrote the change, and the caller gets an error.
	endsAfter         // After the call. The caller gets the result.
	points
)

// waits is a store that ends the context of the caller at one call.
type waits struct {
	*Memory
	calls, at, point int // calls counts the calls. at is the number of the call that ends the context, from 1.
	cancel           context.CancelFunc
}

// call does one call of the store. lost ends what the store gave to a caller that did not get it.
func (w *waits) call(ctx context.Context, do func(context.Context) error, lost func()) error {
	w.calls++
	if w.calls != w.at {
		return do(ctx)
	}
	if w.point == endsBefore {
		w.cancel()
	}
	err := do(ctx)
	w.cancel()
	if err == nil && w.point == endsDuring {
		lost()
		return fmt.Errorf("the store has no answer: %w", context.Canceled)
	}
	return err
}

func none() {}

func (w *waits) Acquire(ctx context.Context) (writer Writer, err error) {
	// The store ends a role that the caller did not get.
	err = w.call(ctx, func(c context.Context) (e error) { writer, e = w.Memory.Acquire(c); return e }, w.Memory.Revoke)
	return waitsWriter{writer, w}, err
}

func (w *waits) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (queued bool, err error) {
	err = w.call(ctx, func(c context.Context) (e error) { queued, e = w.Memory.Enqueue(c, id, make); return e }, none)
	return queued, err
}

func (w *waits) Read(ctx context.Context, kinds ...Kind) (p Progress, records []Record, err error) {
	err = w.call(ctx, func(c context.Context) (e error) { p, records, e = w.Memory.Read(c, kinds...); return e }, none)
	return p, records, err
}

func (w *waits) Get(ctx context.Context, ref Ref) (data []byte, ok bool, err error) {
	err = w.call(ctx, func(c context.Context) (e error) { data, ok, e = w.Memory.Get(c, ref); return e }, none)
	return data, ok, err
}

type waitsWriter struct {
	Writer
	w *waits
}

func (r waitsWriter) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (queued bool, err error) {
	err = r.w.call(ctx, func(c context.Context) (e error) { queued, e = r.Writer.Enqueue(c, id, make); return e }, none)
	return queued, err
}

func (r waitsWriter) Commit(ctx context.Context, t Transition) error {
	return r.w.call(ctx, func(c context.Context) error { return r.Writer.Commit(c, t) }, none)
}

func (r waitsWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	return r.w.call(ctx, func(c context.Context) error { return r.Writer.WriteSent(c, sequence, number, delivery) }, none)
}

func (r waitsWriter) Release(ctx context.Context) error {
	return r.w.call(ctx, r.Writer.Release, none)
}

// P-19: the context ends before, during and after the return of the role. After a second return, the role is free, and a
// new host continues.
func TestContextEndsAtRelease(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	for point, want := range []error{endsBefore: nil, endsDuring: ErrWriterLost, endsAfter: nil} {
		one, cancel := context.WithCancel(ctx)
		store := &waits{Memory: &Memory{}, cancel: cancel, point: point}
		h := start(t, desk(t, store, &now))
		submit(t, h, form, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		store.at = store.calls + 1
		if err := h.Release(one); (err == nil) != (point == endsAfter) || errors.Is(err, ErrWriterLost) {
			t.Fatalf("point %d: the return of the role gave %v", point, err)
		}
		if err := h.Release(ctx); !errors.Is(err, want) {
			t.Fatalf("point %d: the second return gave %v, want %v", point, err, want)
		}
		submit(t, h, action, "queued")
		if second := start(t, desk(t, store, &now)); second.Run(ctx) != nil || contents(t, store.Memory).Progress.Passes < 3 {
			t.Fatalf("point %d: the new host did not continue", point)
		}
		cancel()
	}
}

// P-19: the context ends before, during and after each call of the store: each event, each pass, each write of sent and
// the withdrawal. The same host continues with a new context. Each event has one pass, each effect has one result, and
// the withdrawn title is in no record.
func TestContextEndsAtEachCall(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	good := regexp.MustCompile(`^\{"status":"ok","passes":\[(\{"sequence":"\d+","result":"(equal|erased|state-erased|start)"\},?)+\]\}$`)
	ends := 0
	for at := 1; ; at++ {
		if at == 200 {
			t.Fatal("the history does not come to its end")
		}
		complete := false
		for point := range points {
			name, told := fmt.Sprintf("call %d, point %d", at, point), ""
			one, cancel := context.WithCancel(ctx)
			store := &waits{Memory: &Memory{}, cancel: cancel}
			h := start(t, reminder(t, store, &now, &told))
			store.calls, store.at, store.point = 0, at, point
			history := func(c context.Context) error {
				for _, event := range []string{form, book("form-2", "Zanzibar", "4"), action} {
					if _, err := h.Submit(c, []byte(event)); err != nil {
						return err
					}
				}
				if err := h.Run(c); err != nil {
					return err
				}
				if _, err := h.Withdraw(c, Withdrawal{ID: "w1", Field: "reservation.title"}); err != nil {
					return err
				}
				return h.Run(c)
			}
			err := history(one)
			switch {
			case store.calls < at:
				complete = true
				if err != nil {
					t.Fatalf("%s: a history with no end of the context gave %v", name, err)
				}
			case err == nil && point != endsAfter:
				t.Fatalf("%s: the end of the context gave no error", name)
			case err != nil && (!errors.Is(err, context.Canceled) || errors.Is(err, ErrWriterLost)):
				t.Fatalf("%s: the end of the context gave %v", name, err)
			default:
				ends++
			}
			cancel()
			store.at = 0 // The second history has no end of a context.
			if err := history(ctx); err != nil {
				t.Fatalf("%s: the same host with a new context gave %v", name, err)
			}
			content, state := contents(t, store.Memory), storeState(t, store.Memory)
			if p := content.Progress; p.Queue != p.Passes || p.Sent != p.Effects || len(kindsOf(content.Records, KindStart)) != 1 {
				t.Fatalf("%s: the progress is %+v, with %d start records", name, p, len(kindsOf(content.Records, KindStart)))
			}
			for _, r := range content.Records {
				if bytes.Contains(r.Bytes, []byte("Zanzibar")) {
					t.Fatalf("%s: the record %v has the withdrawn title", name, r.Ref)
				}
			}
			if bytes.Contains(state, []byte(`"state":"sent"`)) || bytes.Contains(state, []byte(`"state":"pending"`)) || !bytes.Contains(state, []byte(`"field":"loan.fine","value":"4","revision":"1"`)) {
				t.Fatalf("%s: the state is %s", name, state)
			}
			if replay, err := h.Replay(ctx); err != nil || !good.Match(replay.JSON()) {
				t.Fatalf("%s: the replay gave %s, %v", name, replay.JSON(), err)
			}
			if err := h.Release(ctx); err != nil {
				t.Fatalf("%s: the return of the role gave %v", name, err)
			}
		}
		if complete {
			break
		}
	}
	if ends < 60 {
		t.Errorf("the context ended %d times", ends)
	}
}

// P-19: a call of the host waits for a call of the application in a different goroutine, but not after the end of its
// context. The end of the context of Step does not stop a call that started, and the host keeps its result.
func TestContextDuringCall(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	h := start(t, desk(t, store, &now))
	started, resume, rank := make(chan struct{}), make(chan struct{}), h.rank
	h.rank = func(graph, table, request []byte) []byte {
		close(started)
		<-resume
		h.rank = rank
		return rank(graph, table, request)
	}
	submit(t, h, form, "queued")
	one, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- h.Run(one) }()
	<-started
	short, stop := context.WithTimeout(ctx, time.Millisecond)
	defer stop()
	if _, err := h.Submit(short, []byte(action)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("an event with a time limit gave %v", err)
	}
	cancel()
	close(resume)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run gave %v after the end of its context", err)
	}
	if len(h.results) != 1 {
		t.Fatalf("the host keeps %d results", len(h.results))
	}
	if err := h.Release(one); !errors.Is(err, context.Canceled) {
		t.Fatalf("Release with a context that ended gave %v", err)
	}
	h.rank = func(_, _, _ []byte) []byte { t.Error("the host did the call again"); return nil }
	if err := errors.Join(h.Run(ctx), h.Release(ctx)); err != nil {
		t.Fatal(err)
	}
	if state := storeState(t, store); !bytes.Contains(state, []byte(`"router"`)) {
		t.Errorf("the state is %s", state)
	}
}

// P-19: while a different call has the store in memory, each method returns when its context ends.
func TestMemoryWaitEnds(t *testing.T) {
	store := &Memory{}
	writer, err := store.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	event := func(int) ([]byte, error) { return []byte("{}"), nil }
	methods := map[string]func(context.Context) error{
		"Acquire":   func(c context.Context) error { _, err := store.Acquire(c); return err },
		"Enqueue":   func(c context.Context) error { _, err := store.Enqueue(c, "a", event); return err },
		"Read":      func(c context.Context) error { _, _, err := store.Read(c); return err },
		"Get":       func(c context.Context) error { _, _, err := store.Get(c, Ref{KindEvent, 1, 1}); return err },
		"Contents":  func(c context.Context) error { _, err := store.Contents(c); return err },
		"BeginCopy": func(c context.Context) error { _, err := store.BeginCopy(c, Contents{}); return err },
		"EndCopy":   store.EndCopy,
		"IfVersion": func(c context.Context) error {
			_, err := store.IfVersion(c, "0", func() error { return nil })
			return err
		},
		"Enqueue of the writer": func(c context.Context) error { _, err := writer.Enqueue(c, "a", event); return err },
		"Commit":                func(c context.Context) error { return writer.Commit(c, Transition{}) },
		"WriteSent":             func(c context.Context) error { return writer.WriteSent(c, 1, 1, nil) },
		"Release":               writer.Release,
	}
	if same, err := store.IfVersion(ctx, "0", func() error {
		for name, method := range methods {
			short, cancel := context.WithTimeout(ctx, time.Millisecond)
			done := make(chan error, 1)
			go func() { done <- method(short) }()
			select {
			case err := <-done:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("%s gave %v", name, err)
				}
			case <-time.After(5 * time.Second):
				t.Errorf("%s waits after the end of its context", name)
			}
			cancel()
		}
		return nil
	}); !same || err != nil {
		t.Fatalf("IfVersion gave %v, %v", same, err)
	}
}

// moved is a store that calls make two times for each event, as after a different event took the first sequence.
type moved struct{ *Memory }

func (m moved) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (bool, error) {
	return m.Memory.Enqueue(ctx, id, func(sequence int) ([]byte, error) {
		if _, err := make(sequence + 7); err != nil {
			return nil, err
		}
		return make(sequence)
	})
}

// P-2: the host gives the sequence and the bytes of the last call of make.
func TestEventMadeAgain(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	h := start(t, desk(t, moved{store}, &now))
	if status, err := h.Submit(ctx, []byte(form)); err != nil || status.Status != "queued" || status.Sequence != 1 {
		t.Fatalf("the event gave %+v, %v", status, err)
	}
	if event, _, _ := store.Queued(1); !bytes.Contains(event, []byte(`"sequence":"1"`)) {
		t.Fatalf("the event is %s", event)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
}

// ending is a store that ends a context when a copy starts.
type ending struct {
	*Memory
	cancel context.CancelFunc
}

func (e ending) BeginCopy(ctx context.Context, c Contents) (bool, error) {
	e.cancel()
	return e.Memory.BeginCopy(ctx, c)
}

// P-19, B-1: the end of the context stops a copy. The source does not change, and the two roles are free.
func TestContextEndsDuringCopy(t *testing.T) {
	source, c, _ := memberStore(t)
	one, cancel := context.WithCancel(ctx)
	before, target := contents(t, source), ending{&Memory{}, cancel}
	if out, err := Copy(one, source, target, files(c)); !errors.Is(err, context.Canceled) || out != nil {
		t.Fatalf("the copy gave %v, %v", out, err)
	}
	if !reflect.DeepEqual(before, contents(t, source)) {
		t.Error("the copy changed the source")
	}
	for _, store := range []Store{source, target} {
		if writer, err := store.Acquire(ctx); err != nil {
			t.Errorf("the role is not free: %v", err)
		} else if err := writer.Release(ctx); err != nil {
			t.Error(err)
		}
	}
	if _, err := Copy(ctx, source, &Memory{}, files(c)); err != nil {
		t.Errorf("a second copy gave %v", err)
	}
}
