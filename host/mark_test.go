package host

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/mohanraj00/ottam/core"
)

const storeOld = "check-seal store-old content"

// hookedMark is a place with a test function before each Keep and each Mark.
type hookedMark struct {
	MemoryMark
	keep func(core.Mark) error
	read func() error
}

func (h *hookedMark) Keep(ctx context.Context, mark core.Mark) error {
	if h.keep != nil {
		if err := h.keep(mark); err != nil {
			return err
		}
	}
	return h.MemoryMark.Keep(ctx, mark)
}

func (h *hookedMark) Mark(ctx context.Context) (core.Mark, bool, error) {
	if h.read != nil {
		if err := h.read(); err != nil {
			return core.Mark{}, false, err
		}
	}
	return h.MemoryMark.Mark(ctx)
}

// markIs checks the mark of a place.
func markIs(t *testing.T, what string, place MarkPlace, want core.Mark) {
	t.Helper()
	if got, found, err := place.Mark(ctx); !found || err != nil || got != want {
		t.Errorf("%s: the place has the mark %v, %v, %v, want %v", what, got, found, err, want)
	}
}

// putBack changes the content of a store in memory to an earlier content. The role stays.
func putBack(t *testing.T, m *Memory, c Contents) {
	t.Helper()
	old := again(t, c)
	m.ids, m.known, m.records, m.progress, m.tags = old.ids, old.known, old.records, old.progress, old.tags
}

// run sends the events of a life of one user and does their passes. An event that the store has is a duplicate.
func run(h *Host) error {
	for _, one := range []func() error{
		func() error { _, err := h.Submit(ctx, []byte(form)); return err },
		func() error { _, err := h.Submit(ctx, []byte(action)); return err },
		func() error { _, err := h.Submit(ctx, []byte(book("form-2", "Maps", "4"))); return err },
		func() error { _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "reservation.title"}); return err },
		func() error { _, err := h.Submit(ctx, []byte(action2)); return err },
	} {
		if err := one(); err != nil {
			return err
		}
		if err := h.Run(ctx); err != nil {
			return err
		}
	}
	return h.Release(ctx)
}

// copies does the life of one user and gives the content of the store at each mark, in the order of the writes.
func copies(t *testing.T) (*Memory, Config, *hookedMark, []Contents) {
	t.Helper()
	store, c, _ := sealedDesk(t)
	store, c.Seal = &Memory{}, nil
	c = withSeal(c, store)
	place, all := &hookedMark{}, []Contents{}
	c.Seal.Mark = place
	place.keep = func(mark core.Mark) error {
		now := contents(t, store)
		if p := now.Progress; mark.Queue != p.Queue || mark.Passes != p.Passes || mark.Sent != p.Sent {
			t.Errorf("the place gets the mark %+v, and the store has %+v", mark, p)
		}
		all = append(all, now)
		return nil
	}
	if err := run(start(t, c)); err != nil {
		t.Fatal(err)
	}
	place.keep = nil
	return store, c, place, all
}

// SL-11: the place has the mark of each write of the store. Each earlier copy of the complete store gives store-old before a pass,
// a call and a write.
func TestOldCopy(t *testing.T) {
	store, c, place, all := copies(t)
	last := contents(t, store)
	markIs(t, "after the last pass", place, markOf(last.Progress))
	// The first mark is the mark of a store with no content. Then each write gives one.
	if all[0].Tags != nil || all[0].Progress != (Progress{}) || len(all) != store.version+1 {
		t.Fatalf("%d marks for %d writes, and the first one is for %+v", len(all), store.version, all[0].Progress)
	}
	calls := 0
	decide := c.Decide
	c.Decide = func(input []byte) []byte { calls++; return decide(input) }
	for i, old := range all[:len(all)-1] {
		name := fmt.Sprintf("the copy %d with %+v", i, old.Progress)
		m := &Memory{}
		if old.Tags != nil { // A content with no record is a new store.
			m = again(t, old)
		}
		before := contents(t, m)
		if _, err := Start(ctx, withSeal(c, m)); code(err) != storeOld {
			t.Errorf("%s: the start gave %s", name, code(err))
		}
		for what, do := range map[string]func(h *Host) error{
			"a step":           func(h *Host) error { _, err := h.Step(ctx); return err },
			"a tick":           func(h *Host) error { _, err := h.Tick(ctx); return err },
			"a new event":      func(h *Host) error { _, err := h.Submit(ctx, []byte(book("form-8", "Maps", "4"))); return err },
			"the first event":  func(h *Host) error { _, err := h.Submit(ctx, []byte(form)); return err },
			"the state":        func(h *Host) error { _, err := h.State(ctx); return err },
			"an event":         func(h *Host) error { _, _, err := h.c.Store.Get(ctx, Ref{KindEvent, 1, 1}); return err },
			"an absent record": func(h *Host) error { _, _, err := h.c.Store.Get(ctx, Ref{KindPass, 900, 1}); return err },
			"a replay":         func(h *Host) error { _, err := h.Replay(ctx); return err },
		} {
			m := again(t, last)
			h := start(t, withSeal(c, m))
			if i%2 == 0 { // With the role and with no role.
				if err := h.take(ctx); err != nil {
					t.Fatal(err)
				}
			}
			putBack(t, m, before)
			if err := do(h); code(err) != storeOld {
				t.Errorf("%s: %s gave %s", name, what, code(err))
			}
			if _, err := h.State(ctx); code(err) != storeOld {
				t.Errorf("%s: a read after %s gave %s", name, what, code(err))
			}
			if now := contents(t, m); !reflect.DeepEqual(now.Records, before.Records) || now.Progress != before.Progress {
				t.Errorf("%s: %s changed the store", name, what)
			}
			if err := h.Release(ctx); err != nil || m.writer != nil {
				t.Errorf("%s: the return of the role gave %v", name, err)
			}
		}
	}
	if calls != 0 {
		t.Errorf("the host called the application %d times", calls)
	}
	// The copy from immediately before each write is also old, for example before a write of sent.
	sent := 0
	for i, next := range all[1:] {
		p := next.Progress
		one, m := withSeal(c, &Memory{}), all[i]
		one.Seal.Mark = &MemoryMark{mark: &core.Mark{Queue: p.Queue, Passes: p.Passes, Sent: p.Sent}}
		if m.Tags != nil {
			one.Store = again(t, m)
		}
		if p.Passes == m.Progress.Passes && p.Sent > m.Progress.Sent {
			sent++
		}
		if _, err := Start(ctx, one); code(err) != storeOld {
			t.Errorf("the copy from before %+v gave %s", p, code(err))
		}
	}
	if sent == 0 {
		t.Error("no write of sent")
	}
	markIs(t, "after the old copies", place, markOf(last.Progress))
	step(t, func() *Host {
		h := start(t, withSeal(c, again(t, last)))
		submit(t, h, book("form-3", "Atlas", "5"), "queued")
		return h
	}())
}

// SL-11: the host stops at each point between the store and the place. The store stays usable, the next host keeps the mark, and the
// result is the same. No call starts before the place has the mark of its sent.
func TestStopBeforeTheMark(t *testing.T) {
	store, c, _, all := copies(t)
	want := contents(t, store)
	fault := errors.New("a fault of the place")
	for n := range all {
		m, place, count := &Memory{}, &hookedMark{}, 0
		one := withSeal(c, m)
		one.Seal.Mark = place
		place.keep = func(core.Mark) error {
			count++
			if count == n+1 {
				return fault
			}
			return nil
		}
		h, err := Start(ctx, one)
		if err == nil {
			rank := h.rank
			h.rank = func(graph, table, request []byte) []byte {
				markIs(t, fmt.Sprintf("the call after the fault %d", n), &place.MemoryMark, markOf(m.progress))
				return rank(graph, table, request)
			}
			err = run(h)
		}
		if !errors.Is(err, fault) {
			t.Fatalf("the fault %d gave %v", n, err)
		}
		m.Revoke()
		if err := run(start(t, one)); err != nil {
			t.Fatalf("after the fault %d, the next host gave %v", n, err)
		}
		got := contents(t, m)
		markIs(t, fmt.Sprintf("after the fault %d", n), place, markOf(got.Progress))
		if !reflect.DeepEqual(got.IDs, want.IDs) || got.Progress != want.Progress {
			t.Errorf("after the fault %d, the store has %v, %+v, want %v, %+v", n, got.IDs, got.Progress, want.IDs, want.Progress)
		}
		// The mark of each write is there, so the store from before the fault is an old copy now.
		if n > 1 {
			if _, err := Start(ctx, withSeal(one, again(t, all[n-1]))); code(err) != storeOld {
				t.Errorf("after the fault %d, the earlier copy gave %s", n, code(err))
			}
		}
	}
}

// SL-11: an event that the store has already also gives its mark to the place.
func TestDuplicateKeepsTheMark(t *testing.T) {
	store, c, _ := sealedDesk(t)
	c.Seal = nil
	*store = Memory{}
	c = withSeal(c, store)
	place := &hookedMark{}
	c.Seal.Mark = place
	h := start(t, c)
	fault := errors.New("a fault of the place")
	place.keep = func(core.Mark) error { return fault }
	if _, err := h.Submit(ctx, []byte(form)); !errors.Is(err, fault) {
		t.Fatalf("the event gave %v", err)
	}
	markIs(t, "after the fault", place, core.Mark{})
	if _, err := h.Submit(ctx, []byte(form)); !errors.Is(err, fault) {
		t.Errorf("the second event gave %v", err)
	}
	place.keep = nil
	submit(t, h, form, "duplicate")
	markIs(t, "after the duplicate", place, core.Mark{Queue: 1})
}

// SL-11: after an error of the store, the result of the write is not known. The place keeps no mark that the store possibly does not
// have, so the store stays usable.
func TestFailedWriteKeepsNoMark(t *testing.T) {
	store, c, _ := sealedDesk(t)
	h := start(t, c)
	before := markOf(contents(t, store).Progress)
	fault := errors.New("a fault of the store")
	store.CommitFault = func(Transition) error { return fault }
	if _, err := h.Step(ctx); !errors.Is(err, fault) {
		t.Fatalf("the step gave %v", err)
	}
	markIs(t, "after the failed commit", c.Seal.Mark, before)
	store.CommitFault = nil
	step(t, h)
	if err := h.Release(ctx); err != nil {
		t.Fatal(err)
	}
	// The same with a fault after the store got the new tag.
	before = markOf(contents(t, store).Progress)
	late := &lateFault{Memory: store, fault: fault}
	h = start(t, withSeal(c, late))
	if _, err := h.Submit(ctx, []byte(book("form-8", "Maps", "4"))); !errors.Is(err, fault) {
		t.Fatalf("the event gave %v", err)
	}
	markIs(t, "after the failed event", c.Seal.Mark, before)
	late.fault = nil
	submit(t, h, book("form-8", "Maps", "4"), "queued")
}

// lateFault is a store whose write fails after the host gave the new tag of the progress.
type lateFault struct {
	*Memory
	fault error
}

type lateTagger struct {
	Tagger
	s *lateFault
}

func (l *lateFault) Seal(tagger Tagger) Store { return l.Memory.Seal(lateTagger{tagger, l}) }

func (l lateTagger) Progress(tag string, before, after Counts) (string, error) {
	made, err := l.Tagger.Progress(tag, before, after)
	return made, errors.Join(err, l.s.fault)
}

// SL-11: the host refuses a store with content and no mark, a mark with a wrong form and a place that gives an error.
func TestNoMark(t *testing.T) {
	store, c, _ := sealedDesk(t)
	good := contents(t, store)
	place := &hookedMark{}
	c.Seal.Mark = place
	if _, err := Start(ctx, c); !errors.Is(err, ErrNoMark) {
		t.Errorf("a store with no mark gave %v", err)
	}
	// A new store has the mark 0 before its first write.
	empty := withSeal(c, &Memory{})
	start(t, empty)
	markIs(t, "after the start with a new store", place, core.Mark{})
	fault := errors.New("a fault of the place")
	place.read = func() error { return fault }
	if _, err := Start(ctx, c); !errors.Is(err, fault) {
		t.Errorf("a place with a fault gave %v", err)
	}
	place.read = nil
	h := start(t, c)
	place.read = func() error { return fault }
	if _, err := h.Submit(ctx, []byte(book("form-8", "Maps", "4"))); !errors.Is(err, fault) {
		t.Errorf("an event with a fault of the place gave %v", err)
	}
	if _, err := h.Step(ctx); !errors.Is(err, fault) {
		t.Errorf("a step with a fault of the place gave %v", err)
	}
	if !reflect.DeepEqual(contents(t, store), good) {
		t.Error("the host changed the store")
	}
	place.read = nil
	step(t, h)
	for _, wrong := range []core.Mark{{Queue: -1}, {Queue: 1, Passes: 2}, {Queue: 1000000000}, {Sent: -1}} {
		c.Seal.Mark = &MemoryMark{mark: &wrong}
		if _, err := Start(ctx, c); code(err) != "check-seal invalid-seal-input mark" {
			t.Errorf("the mark %v gave %s", wrong, code(err))
		}
	}
	// The first host of a store and a second host start at the same time: the first write comes between the two reads of the second.
	shared := &Memory{}
	c = withSeal(c, shared)
	c.Seal.Mark = place
	place.mark = nil
	first := true
	place.read = func() error {
		if first {
			first = false
			return nil
		}
		place.read = nil
		place.mark = &core.Mark{}
		return nil
	}
	shared.records, shared.ids, shared.known, shared.progress, shared.tags = store.records, store.ids, store.known, store.progress, store.tags
	start(t, c)
	markIs(t, "after the start of the second host", place, markOf(store.progress))
}

// SL-11: two hosts write at the same time, and no host finds an old copy.
func TestMarkOfTwoHosts(t *testing.T) {
	_, c, _ := sealedDesk(t)
	c.Seal = nil
	store := &Memory{}
	c = withSeal(c, store)
	writer, other := start(t, c), start(t, c)
	var group sync.WaitGroup
	group.Add(1)
	go func() {
		defer group.Done()
		for i := range 60 {
			if _, err := other.Submit(ctx, []byte(book(fmt.Sprintf("form-%d", i+1), "Maps", "4"))); err != nil {
				t.Errorf("the event %d gave %v", i, err)
			}
			if _, err := other.State(ctx); err != nil {
				t.Errorf("the read %d gave %v", i, err)
			}
		}
	}()
	for range 20 {
		if err := writer.Run(ctx); err != nil {
			t.Error(err)
		}
	}
	group.Wait()
	if err := writer.Run(ctx); err != nil {
		t.Error(err)
	}
	markIs(t, "after the two hosts", c.Seal.Mark, markOf(store.progress))
}
