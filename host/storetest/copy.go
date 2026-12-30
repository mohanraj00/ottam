package storetest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/host"
)

// CopyOptions gives a store that can be the source or the target of a copy (host.CopyStore) to the tests.
type CopyOptions struct {
	// New gives a new store with no record, for one user.
	New func(t testing.TB) host.CopyStore

	// Reopen closes the store and opens the same data again. If it is nil, RunCopy skips each
	// test that needs it.
	Reopen func(t testing.TB, s host.CopyStore) host.CopyStore
}

type copyCheck struct {
	name  string
	needs bool // The test needs Reopen.
	run   func(t testing.TB, o CopyOptions)
}

var copyChecks = []copyCheck{
	{"CopyContents", false, copyContents},
	{"CopyNotEmpty", false, copyNotEmpty},
	{"CopyMark", false, copyMark},
	{"CopyVersion", false, copyVersion},
	{"CopyExclusive", false, copyExclusive},
	{"CopyConsistent", false, copyConsistent},
	{"CopyContinues", false, copyContinues},
	{"CopyEndedContext", false, copyEndedContext},
	{"CopyWaitEnds", false, copyWaitEnds},
	{"CopyReopen", true, copyReopen},
	{"CopyVersionReopen", true, copyVersionReopen},
}

// RunCopy runs each contract test of a CopyStore as a subtest with its own name. It does not run the tests of
// Run. A store needs the two.
func RunCopy(t *testing.T, o CopyOptions) {
	t.Helper()
	if o.New == nil {
		t.Fatal("storetest: CopyOptions.New is nil")
	}
	for _, c := range copyChecks {
		t.Run(c.name, func(t *testing.T) {
			if c.needs && o.Reopen == nil {
				t.Skip("skipped: CopyOptions.Reopen is nil, so the store does not show this rule")
			}
			c.run(t, o)
		})
	}
}

// full writes 5 events and 5 passes. One of its commits erased some records, and one effect of the last commit
// is sent.
func full(t testing.TB, s host.Store) want {
	t.Helper()
	w := erased(t, s)
	writer := acquire(t, s)
	commit(t, writer, transition("a", 5))
	sent(t, writer, 5, 1, deliveryBytes("a", "n3"))
	release(t, writer)
	w.passes, w.sent, w.delivered = 5, 1, append(w.delivered, delivered("a", 5, 1, "n3"))
	return w
}

// contents gives the content that BeginCopy gets for the records of w.
func (w want) contents() host.Contents {
	c := host.Contents{Progress: w.progress()}
	for sequence := 1; sequence <= w.events; sequence++ {
		c.IDs = append(c.IDs, fmt.Sprintf("%s-%d", w.user, sequence))
	}
	for _, kind := range kinds {
		c.Records = append(c.Records, w.records(kind)...)
	}
	return c
}

func readContents(t testing.TB, s host.CopyStore) host.Contents {
	t.Helper()
	c, err := s.Contents(ctx)
	if err != nil {
		t.Fatalf("Contents gave %v", err)
	}
	return c
}

// sameContents compares the content, but not the version. The order of the records is free.
func sameContents(t testing.TB, what string, got, want host.Contents) {
	t.Helper()
	if got.Progress != want.Progress || !slices.Equal(got.IDs, want.IDs) {
		t.Fatalf("%s has the progress %+v and the IDs %q, want %+v and %q", what, got.Progress, got.IDs, want.Progress, want.IDs)
	}
	for _, records := range [][]host.Record{got.Records, want.Records} {
		slices.SortFunc(records, func(a, b host.Record) int {
			return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Sequence, b.Sequence), cmp.Compare(a.Number, b.Number))
		})
	}
	same(t, what, got.Records, want.Records)
}

func begin(t testing.TB, s host.CopyStore, c host.Contents) {
	t.Helper()
	if empty, err := s.BeginCopy(ctx, c); !empty || err != nil {
		t.Fatalf("BeginCopy of an empty store gave %v, %v", empty, err)
	}
}

func end(t testing.TB, s host.CopyStore) {
	t.Helper()
	if err := s.EndCopy(ctx); err != nil {
		t.Fatalf("EndCopy gave %v", err)
	}
}

// P-19: with a context that ended before the call, each method of a copy gives the error of that context and changes
// nothing. The same copy then works with a new context.
func copyEndedContext(t testing.TB, o CopyOptions) {
	source, target := o.New(t), o.New(t)
	ended, cancel := context.WithCancel(ctx)
	cancel()
	refused := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("%s with a context that ended gave %v, want context.Canceled", name, err)
		}
	}
	w := full(t, source)
	c := readContents(t, source)
	_, err := source.Contents(ended)
	refused("Contents", err)
	_, err = target.BeginCopy(ended, c)
	refused("BeginCopy", err)
	begin(t, target, c)
	refused("EndCopy", target.EndCopy(ended))
	if _, _, err := target.Read(ctx); !errors.Is(err, host.ErrCopyIncomplete) {
		t.Fatalf("a read after EndCopy with a context that ended gave %v, want ErrCopyIncomplete", err)
	}
	called := false
	_, err = source.IfVersion(ended, c.Version, func() error { called = true; return nil })
	refused("IfVersion", err)
	if called {
		t.Fatal("IfVersion called do with a context that ended")
	}
	end(t, target)
	sameContents(t, "the target", readContents(t, target), w.contents())
}

// waitLimit is the time after which a call that did not return is a fault.
var waitLimit = 5 * time.Second

// P-19, B-3: an event that waits for IfVersion returns when its context ends, before do returns. It changes nothing.
func copyWaitEnds(t testing.TB, o CopyOptions) {
	s := o.New(t)
	w := full(t, s)
	short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	done, waits := make(chan error, 1), false
	same, err := s.IfVersion(ctx, readContents(t, s).Version, func() error {
		go func() {
			_, err := s.Enqueue(short, "a-late", func(int) ([]byte, error) { return []byte("a late event"), nil })
			done <- err
		}()
		select {
		case err := <-done:
			done <- err
		case <-time.After(waitLimit):
			waits = true
		}
		return nil
	})
	if !same || err != nil {
		t.Fatalf("IfVersion of the present version gave %v, %v", same, err)
	}
	late := <-done
	if waits {
		t.Fatal("Enqueue waits after the end of its context")
	}
	if late == nil {
		t.Fatal("Enqueue changed the store while do of IfVersion ran")
	}
	sameContents(t, "the store", readContents(t, s), w.contents())
}

// B-2: Contents gives the exact bytes of each record, before and after a copy. It gives no erased record, but
// the ID of each event. The store keeps no buffer of the caller.
func copyContents(t testing.TB, o CopyOptions) {
	source, target := o.New(t), o.New(t)
	sameContents(t, "an empty store", readContents(t, source), host.Contents{})
	w := full(t, source)
	c := readContents(t, source)
	sameContents(t, "the source", c, w.contents())
	begin(t, target, c)
	for i := range c.Records {
		clear(c.Records[i].Bytes)
	}
	clear(c.IDs)
	sameContents(t, "the source after a change of the result", readContents(t, source), w.contents())
	sameContents(t, "the target", readContents(t, target), w.contents())
}

// B-4: BeginCopy changes nothing in a store that has an event.
func copyNotEmpty(t testing.TB, o CopyOptions) {
	event := o.New(t)
	enqueue(t, event, "a", 1)
	all := o.New(t)
	for _, item := range []struct {
		w want
		s host.CopyStore
	}{{want{user: "a", events: 1}, event}, {full(t, all), all}} {
		if empty, err := item.s.BeginCopy(ctx, want{user: "b", events: 2, passes: 1}.contents()); empty || err != nil {
			t.Fatalf("BeginCopy of a store with %d events gave %v, %v, want false and no error", item.w.events, empty, err)
		}
		item.w.check(t, item.s)
	}
}

// incomplete tells that a store with the mark of B-4 refuses each operation of Store.
func incomplete(t testing.TB, s host.CopyStore, content host.Contents) {
	t.Helper()
	_, acquired := s.Acquire(ctx)
	_, enqueued := s.Enqueue(ctx, "new", func(int) ([]byte, error) { return []byte("{}"), nil })
	_, _, read := s.Read(ctx, host.KindState)
	_, _, progress := s.Read(ctx)
	_, _, get := s.Get(ctx, ref(host.KindEvent, 1, 1))
	refusals(t, map[string]error{"Acquire": acquired, "Enqueue": enqueued, "Read": read, "Read of the progress": progress, "Get": get})
	if empty, err := s.BeginCopy(ctx, content); empty || err != nil {
		t.Fatalf("a second BeginCopy gave %v, %v, want false and no error", empty, err)
	}
	sameContents(t, "the store during a copy", readContents(t, s), content)
}

func refusals(t testing.TB, errs map[string]error) {
	t.Helper()
	for name, err := range errs {
		if !errors.Is(err, host.ErrCopyIncomplete) {
			t.Fatalf("%s gave %v during a copy, want ErrCopyIncomplete", name, err)
		}
	}
}

// B-4: before EndCopy, each method of Store and of Writer refuses and changes nothing. Release works, because
// Copy returns the role also after a refusal. After EndCopy, each method works.
func copyMark(t testing.TB, o CopyOptions) {
	s, w := o.New(t), want{user: "a", events: 3, passes: 2, sent: 1}
	writer := acquire(t, s)
	begin(t, s, w.contents())
	incomplete(t, s, w.contents())
	_, enqueued := writer.Enqueue(ctx, "new", func(int) ([]byte, error) { return []byte("{}"), nil })
	refusals(t, map[string]error{"Enqueue of the writer": enqueued, "Commit": writer.Commit(ctx, transition("a", 3)), "WriteSent": writer.WriteSent(ctx, 2, 2, nil)})
	release(t, writer)
	incomplete(t, s, w.contents())
	end(t, s)
	w.check(t, s)
	sameContents(t, "the store after EndCopy", readContents(t, s), w.contents())
	release(t, acquire(t, s))
}

// B-3: each change gives a new version. IfVersion calls do only for the present version, and it gives the
// error of do.
func copyVersion(t testing.TB, o CopyOptions) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	version := readContents(t, s).Version
	seen := map[string]bool{version: true}
	for _, change := range []struct {
		name string
		do   func()
	}{
		{"Enqueue", func() { enqueue(t, s, "a", 2) }},
		{"Enqueue of the writer", func() { enqueue(t, w, "a", 3) }},
		{"Commit", func() { commit(t, w, transition("a", 1)) }},
		{"WriteSent", func() { sent(t, w, 1, 1, nil) }},
	} {
		calls, fault := 0, errors.New("a fault of do")
		if same, err := s.IfVersion(ctx, version, func() error { calls++; return fault }); !same || !errors.Is(err, fault) || calls != 1 {
			t.Fatalf("IfVersion with the present version gave %v, %v and %d calls", same, err, calls)
		}
		change.do()
		if same, err := s.IfVersion(ctx, version, func() error { calls++; return nil }); same || err != nil || calls != 1 {
			t.Fatalf("after %s, IfVersion with the earlier version gave %v, %v and %d calls", change.name, same, err, calls)
		}
		if version = readContents(t, s).Version; seen[version] {
			t.Fatalf("after %s, the store has an earlier version again", change.name)
		}
		seen[version] = true
	}
}

// After a complete copy, the target knows the ID of each event, also of an erased one, and it continues.
func copyContinues(t testing.TB, o CopyOptions) {
	source, s := o.New(t), o.New(t)
	w := full(t, source)
	begin(t, s, readContents(t, source))
	end(t, s)
	again(t, s, "a-2")
	again(t, s, "a-5")
	enqueue(t, s, "a", 6)
	writer := acquire(t, s)
	sent(t, writer, 5, 2, nil)
	pass(t, writer, "a", 6)
	w.events, w.passes, w.sent = 6, 6, 2
	w.check(t, s)
}

// B-4: the mark and the content are there after a stop of the process.
func copyReopen(t testing.TB, o CopyOptions) {
	s, w := o.New(t), want{user: "a", events: 3, passes: 2, sent: 1}
	begin(t, s, w.contents())
	s = o.Reopen(t, s)
	incomplete(t, s, w.contents())
	end(t, s)
	s = o.Reopen(t, s)
	w.check(t, s)
	sameContents(t, "the store after EndCopy and a stop", readContents(t, s), w.contents())
}

// B-3: the version is a part of the data. A counter of the open store starts again after a stop, and then
// two different contents have one version.
func copyVersionReopen(t testing.TB, o CopyOptions) {
	s, seen := o.New(t), map[string]bool{}
	for sequence := 1; sequence <= 3; sequence++ {
		enqueue(t, s, "a", sequence)
		version := readContents(t, s).Version
		if seen[version] {
			t.Fatal("after a stop and a change, the store has an earlier version again")
		}
		seen[version] = true
		s = o.Reopen(t, s)
	}
}

// B-3: no event goes into the store while do runs. The writer waits, or it gets an error.
func copyExclusive(t testing.TB, o CopyOptions) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	type result struct {
		queued bool
		err    error
	}
	written, during := make(chan result, 1), false
	same, err := s.IfVersion(ctx, readContents(t, s).Version, func() error {
		go func() {
			queued, err := s.Enqueue(ctx, "a-2", func(int) ([]byte, error) { return eventBytes("a", 2), nil })
			written <- result{queued, err}
		}()
		select {
		case r := <-written:
			during = r.queued && r.err == nil
			written <- r
		case <-time.After(100 * time.Millisecond):
		}
		return nil
	})
	if r := <-written; !same || err != nil || during || (!r.queued && r.err == nil) {
		t.Fatalf("IfVersion gave %v, %v, the writer got %v, %v, and its write during do was %v", same, err, r.queued, r.err, during)
	}
}

// B-3: Contents is one consistent read while a different goroutine commits passes.
func copyConsistent(t testing.TB, o CopyOptions) {
	const passes = 40
	s := o.New(t)
	for sequence := 1; sequence <= passes; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	w := acquire(t, s)
	commit(t, w, transition("a", 1))
	done := make(chan error, 1)
	go func() {
		for sequence := 2; sequence <= passes; sequence++ {
			if err := errors.Join(w.WriteSent(ctx, sequence-1, 1, nil), w.WriteSent(ctx, sequence-1, 2, nil), w.Commit(ctx, transition("a", sequence))); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for last := 0; last < passes; {
		c := readContents(t, s)
		last = c.Progress.Passes
		sameContents(t, fmt.Sprintf("the store with %d passes", last), c, want{user: "a", events: passes, passes: last, sent: c.Progress.Sent}.contents())
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("the writer gave %v", err)
			}
			done <- nil
		default:
		}
	}
}
