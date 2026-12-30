package storetest

import (
	"errors"
	"fmt"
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
	{"CopyRecords", false, copyRecords},
	{"CopyNotEmpty", false, copyNotEmpty},
	{"CopyMark", false, copyMark},
	{"CopyVersion", false, copyVersion},
	{"CopyExclusive", false, copyExclusive},
	{"CopyConsistent", false, copyConsistent},
	{"CopyContinues", false, copyContinues},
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

// full writes 3 events, 2 passes, 4 effect records and 1 delivery request.
func full(t testing.TB, s host.Store) {
	t.Helper()
	for sequence := 1; sequence <= 3; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	commit(t, s, transition("a", 1))
	commit(t, s, transition("a", 2))
	if err := s.WriteSent(stateBytes("a", 2, "sent"), deliveryBytes("a", "n1")); err != nil {
		t.Fatalf("WriteSent gave %v", err)
	}
}

// wantRecords gives the records of full.
func wantRecords() host.Records {
	r := host.Records{State: stateBytes("a", 2, "sent"), Deliveries: [][]byte{deliveryBytes("a", "n1")}}
	for sequence := 1; sequence <= 3; sequence++ {
		r.Events = append(r.Events, host.Event{ID: fmt.Sprintf("a-%d", sequence), Bytes: eventBytes("a", sequence)})
	}
	for sequence := 1; sequence <= 2; sequence++ {
		tr := transition("a", sequence)
		r.Passes = append(r.Passes, tr.Record)
		r.Effects = append(r.Effects, tr.Effects...)
		r.Keys = append(r.Keys, host.PassKey{Sequence: sequence, Key: tr.Key})
	}
	return r
}

func readRecords(t testing.TB, s host.CopyStore) host.Records {
	t.Helper()
	r, err := s.Records()
	if err != nil {
		t.Fatalf("Records gave %v", err)
	}
	return r
}

// sameContent compares the records, but not the version.
func sameContent(t testing.TB, what string, got, want host.Records) {
	t.Helper()
	text := func(r host.Records) string {
		keys := ""
		for _, k := range r.Keys {
			keys += fmt.Sprintf("%d:%x ", k.Sequence, k.Key)
		}
		return fmt.Sprintf("events %q, passes %q, effects %q, deliveries %q, state %q (%v), keys %s", r.Events, r.Passes, r.Effects, r.Deliveries, r.State, r.State != nil, keys)
	}
	if text(got) != text(want) {
		t.Fatalf("%s: the records are %s, want %s", what, text(got), text(want))
	}
}

func begin(t testing.TB, s host.CopyStore, r host.Records) {
	t.Helper()
	if empty, err := s.BeginCopy(r); !empty || err != nil {
		t.Fatalf("BeginCopy of an empty store gave %v, %v", empty, err)
	}
}

// B-2: Records gives the exact bytes of each record, before and after a copy. It keeps no buffer of the caller.
func copyRecords(t testing.TB, o CopyOptions) {
	source, target := o.New(t), o.New(t)
	sameContent(t, "an empty store", readRecords(t, source), host.Records{})
	full(t, source)
	r := readRecords(t, source)
	sameContent(t, "the source", r, wantRecords())
	begin(t, target, r)
	for _, b := range [][]byte{r.Events[0].Bytes, r.Passes[0], r.Effects[0], r.Deliveries[0], r.State, r.Keys[0].Key} {
		clear(b)
	}
	sameContent(t, "the source after a change of the result", readRecords(t, source), wantRecords())
	sameContent(t, "the target", readRecords(t, target), wantRecords())
	empty := o.New(t)
	begin(t, empty, host.Records{})
	sameContent(t, "the copy of an empty store", readRecords(t, empty), host.Records{})
}

// B-4: BeginCopy changes nothing in a store that has a record of one kind or more.
func copyNotEmpty(t testing.TB, o CopyOptions) {
	event := o.New(t)
	enqueue(t, event, "b", 1)
	all := o.New(t)
	full(t, all)
	for name, s := range map[string]host.CopyStore{"one event": event, "each kind": all} {
		before := readRecords(t, s)
		if empty, err := s.BeginCopy(wantRecords()); empty || err != nil {
			t.Fatalf("%s: BeginCopy gave %v, %v, want false and no error", name, empty, err)
		}
		if copying, err := s.Copying(); copying || err != nil {
			t.Fatalf("%s: Copying gave %v, %v", name, copying, err)
		}
		sameContent(t, name, readRecords(t, s), before)
	}
}

// refusesAll tells the methods of Store that work with the mark of B-4.
func refusesAll(t testing.TB, s host.CopyStore) {
	t.Helper()
	if copying, err := s.Copying(); !copying || err != nil {
		t.Fatalf("Copying gave %v, %v during a copy", copying, err)
	}
	_, enqueued := s.Enqueue("new", func(int) ([]byte, error) { return []byte("{}"), nil })
	_, state := s.State()
	_, _, queued := s.Queued(1)
	_, passes := s.Passes()
	_, keys := s.Keys()
	for name, err := range map[string]error{"Enqueue": enqueued, "State": state, "Queued": queued, "Passes": passes, "Keys": keys,
		"Commit": s.Commit(transition("a", 3)), "WriteSent": s.WriteSent(stateBytes("a", 2, "again"), nil)} {
		if err == nil {
			t.Fatalf("%s gave no error during a copy", name)
		}
	}
	if empty, err := s.BeginCopy(wantRecords()); empty || err != nil {
		t.Fatalf("a second BeginCopy gave %v, %v, want false and no error", empty, err)
	}
	sameContent(t, "the store during a copy", readRecords(t, s), wantRecords())
}

// B-4: before EndCopy, each method of Store gives an error and changes nothing. After it, each one works.
func copyMark(t testing.TB, o CopyOptions) {
	s := o.New(t)
	begin(t, s, wantRecords())
	refusesAll(t, s)
	if err := s.EndCopy(); err != nil {
		t.Fatalf("EndCopy gave %v", err)
	}
	if copying, err := s.Copying(); copying || err != nil {
		t.Fatalf("Copying gave %v, %v after EndCopy", copying, err)
	}
	want{user: "a", state: stateBytes("a", 2, "sent"), events: 3, passes: 2}.check(t, s)
	sameContent(t, "the store after EndCopy", readRecords(t, s), wantRecords())
}

// B-3: each change gives a new version, also a write of the same state. IfVersion calls do only for the
// present version, and it gives the error of do.
func copyVersion(t testing.TB, o CopyOptions) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	version := readRecords(t, s).Version
	changes := map[string]func(){
		"Enqueue": func() { enqueue(t, s, "a", 2) },
		"Commit":  func() { commit(t, s, transition("a", 1)) },
		"WriteSent": func() {
			if err := s.WriteSent(stateBytes("a", 1, "committed"), nil); err != nil {
				t.Fatalf("WriteSent gave %v", err)
			}
		},
	}
	seen := map[string]bool{version: true}
	for _, name := range []string{"Enqueue", "Commit", "WriteSent"} {
		calls, fault := 0, errors.New("a fault of do")
		if same, err := s.IfVersion(version, func() error { calls++; return fault }); !same || !errors.Is(err, fault) || calls != 1 {
			t.Fatalf("IfVersion with the present version gave %v, %v and %d calls", same, err, calls)
		}
		changes[name]()
		if same, err := s.IfVersion(version, func() error { calls++; return nil }); same || err != nil || calls != 1 {
			t.Fatalf("after %s, IfVersion with the earlier version gave %v, %v and %d calls", name, same, err, calls)
		}
		if version = readRecords(t, s).Version; seen[version] {
			t.Fatalf("after %s, the store has an earlier version again", name)
		}
		seen[version] = true
	}
}

// After a complete copy, the target knows the IDs of the events, and the next sequence is correct.
func copyContinues(t testing.TB, o CopyOptions) {
	s := o.New(t)
	begin(t, s, wantRecords())
	if err := s.EndCopy(); err != nil {
		t.Fatalf("EndCopy gave %v", err)
	}
	if queued, err := s.Enqueue("a-3", func(int) ([]byte, error) { return []byte("{}"), nil }); queued || err != nil {
		t.Fatalf("Enqueue of an ID of the copy gave %v, %v, want false and no error", queued, err)
	}
	enqueue(t, s, "a", 4)
	commit(t, s, transition("a", 3))
	want{user: "a", state: stateBytes("a", 3, "committed"), events: 4, passes: 3}.check(t, s)
}

// B-4: the mark and the records are there after a stop of the process.
func copyReopen(t testing.TB, o CopyOptions) {
	s := o.New(t)
	begin(t, s, wantRecords())
	s = o.Reopen(t, s)
	refusesAll(t, s)
	if err := s.EndCopy(); err != nil {
		t.Fatalf("EndCopy gave %v", err)
	}
	s = o.Reopen(t, s)
	if copying, err := s.Copying(); copying || err != nil {
		t.Fatalf("Copying gave %v, %v after EndCopy and a stop", copying, err)
	}
	sameContent(t, "the store after EndCopy and a stop", readRecords(t, s), wantRecords())
}

// B-3: the version is a part of the data. A counter of the open store starts again after a stop, and then
// two different contents have one version.
func copyVersionReopen(t testing.TB, o CopyOptions) {
	s, seen := o.New(t), map[string]bool{}
	for sequence := 1; sequence <= 3; sequence++ {
		enqueue(t, s, "a", sequence)
		version := readRecords(t, s).Version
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
	same, err := s.IfVersion(readRecords(t, s).Version, func() error {
		go func() {
			queued, err := s.Enqueue("a-2", func(int) ([]byte, error) { return eventBytes("a", 2), nil })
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

// B-3: Records is one consistent read while a different goroutine commits passes.
func copyConsistent(t testing.TB, o CopyOptions) {
	const passes = 40
	s := o.New(t)
	for sequence := 1; sequence <= passes; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	commit(t, s, transition("a", 1))
	done := make(chan error, 1)
	go func() {
		for sequence := 2; sequence <= passes; sequence++ {
			if err := s.Commit(transition("a", sequence)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for last := 0; last < passes; {
		r := readRecords(t, s)
		last = len(r.Passes)
		if string(r.State) != string(stateBytes("a", last, "committed")) || len(r.Effects) != 2*last || len(r.Keys) != last {
			t.Fatalf("Records gave %d passes, %d effects, %d keys and the state %s", last, len(r.Effects), len(r.Keys), r.State)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Commit gave %v", err)
			}
			done <- nil
		default:
		}
	}
}
