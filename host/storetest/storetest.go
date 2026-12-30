// Package storetest has the contract tests of a store (host.Store). A person who writes a store calls Run
// from a test of that store. Each test has a name, and a store that breaks one rule of the contract fails
// the test of that rule.
package storetest

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/mohanraj00/ottam/host"
)

// Options gives the store to the tests. New is necessary. If a different member is nil, Run skips each
// test that needs it, and the output of the test names the skipped test and the member.
type Options struct {
	// New gives a new store with no event and no pass, for one user.
	New func(t testing.TB) host.Store

	// Reopen closes the store and opens the same data again, as after a stop of the process. A store that
	// keeps its data only in memory leaves it nil.
	Reopen func(t testing.TB, s host.Store) host.Store

	// NewTwo gives two new stores for two different users in one database. A store for one user leaves it nil.
	NewTwo func(t testing.TB) (host.Store, host.Store)

	// FailCommit makes the next Commit of the store fail after the start of its writes, as late as the store
	// permits. The Commit after that one must not fail.
	FailCommit func(t testing.TB, s host.Store)

	// FailWriteSent does the same for the next WriteSent.
	FailWriteSent func(t testing.TB, s host.Store)

	// Deliveries gives each delivery request that the store has, in the order of the writes.
	Deliveries func(t testing.TB, s host.Store) [][]byte

	// Effects gives each effect record of the committed transitions, in the order of the commits.
	Effects func(t testing.TB, s host.Store) [][]byte
}

// check is one contract test.
type check struct {
	name  string
	needs func(o Options) string // The name of the nil member that the test needs, or "".
	run   func(t testing.TB, o Options)
}

func nothing(Options) string { return "" }

// need gives a function that names the member when it is absent.
func need(name string, present func(o Options) bool) func(Options) string {
	return func(o Options) string {
		if present(o) {
			return ""
		}
		return name
	}
}

var checks = []check{
	{"EmptyStore", nothing, emptyStore},
	{"EnqueueSequence", nothing, enqueueSequence},
	{"EnqueueSameID", nothing, enqueueSameID},
	{"EnqueueFailedMake", nothing, enqueueFailedMake},
	{"ExactBytes", nothing, exactBytes},
	{"CopyOfInput", nothing, copyOfInput},
	{"CopyOfOutput", nothing, copyOfOutput},
	{"CommitOrder", nothing, commitOrder},
	{"CommitWrongSequence", nothing, commitWrongSequence},
	{"CommitKeys", nothing, commitKeys},
	{"CommitFault", need("FailCommit", func(o Options) bool { return o.FailCommit != nil }), commitFault},
	{"CommitEffects", need("Effects", func(o Options) bool { return o.Effects != nil }), commitEffects},
	{"WriteSentState", nothing, writeSentState},
	{"WriteSentDelivery", need("Deliveries", func(o Options) bool { return o.Deliveries != nil }), writeSentDelivery},
	{"WriteSentFault", need("FailWriteSent", func(o Options) bool { return o.FailWriteSent != nil }), writeSentFault},
	{"Reopen", need("Reopen", func(o Options) bool { return o.Reopen != nil }), reopen},
	{"TwoUsers", need("NewTwo", func(o Options) bool { return o.NewTwo != nil }), twoUsers},
}

// Run runs each contract test as a subtest with its own name.
func Run(t *testing.T, o Options) {
	t.Helper()
	if o.New == nil {
		t.Fatal("storetest: Options.New is nil")
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			if member := c.needs(o); member != "" {
				t.Skipf("skipped: Options.%s is nil, so the store does not show this rule", member)
			}
			c.run(t, o)
		})
	}
}

// The values have white space, an order of the members and escapes that a store must not change. The
// digest of a value and the replay of a pass depend on the exact bytes.
func eventBytes(user string, sequence int) []byte {
	return fmt.Appendf(nil, "{ \"sequence\":\"%d\",  \"id\":\"%s-%d\", \"data\":{\"z\":\"\\u0000 <&> \u00e9\\u00e9\", \"a\":\"1.10\"} }\n", sequence, user, sequence)
}

func stateBytes(user string, sequence int, mark string) []byte {
	return fmt.Appendf(nil, "{\"sequence\": \"%d\",\"ottam\":\"state/1\", \"user\":\"%s\", \"mark\":\"%s \\u0000<&>\u00e9\"}", sequence, user, mark)
}

func recordBytes(user string, sequence int) []byte {
	return fmt.Appendf(nil, "{\"record\":\"%d\" , \"by\":\"%s \\u0000<&>\"}", sequence, user)
}

func effectBytes(user string, sequence, number int) []byte {
	return fmt.Appendf(nil, "{\"state\":\"pending\", \"id\":\"e%d-%d\", \"user\":\"%s\"}", sequence, number, user)
}

func deliveryBytes(user, name string) []byte {
	return fmt.Appendf(nil, "{ \"notification\":\"%s\",\"body\":{\"user\":\"%s <&>\"}}", name, user)
}

// keyBytes gives a synthetic key of 32 bytes that is not text: it has the bytes 0 and 255.
func keyBytes(user string, sequence int) []byte {
	key := bytes.Repeat([]byte{0, 255, user[0], byte(sequence)}, 8)
	return key
}

func transition(user string, sequence int) host.Transition {
	return host.Transition{Sequence: sequence, Key: keyBytes(user, sequence), State: stateBytes(user, sequence, "committed"), Record: recordBytes(user, sequence),
		Effects: [][]byte{effectBytes(user, sequence, 1), effectBytes(user, sequence, 2)}}
}

func enqueue(t testing.TB, s host.Store, user string, sequence int) {
	t.Helper()
	given := 0
	queued, err := s.Enqueue(fmt.Sprintf("%s-%d", user, sequence), func(next int) ([]byte, error) {
		given = next
		return eventBytes(user, sequence), nil
	})
	if err != nil || !queued {
		t.Fatalf("Enqueue of a new event gave %v, %v, want true and no error", queued, err)
	}
	if given != sequence {
		t.Fatalf("Enqueue gave the sequence %d to make, want %d", given, sequence)
	}
}

func commit(t testing.TB, s host.Store, tr host.Transition) {
	t.Helper()
	if err := s.Commit(tr); err != nil {
		t.Fatalf("Commit of the transition %d gave %v", tr.Sequence, err)
	}
}

// want compares the complete visible content of a store: the state, the events of the queue, the passes
// and the key of each pass.
type want struct {
	user   string
	state  []byte // nil is a store with no committed pass.
	events int
	passes int
}

func (w want) check(t testing.TB, s host.Store) {
	t.Helper()
	state, err := s.State()
	if err != nil {
		t.Fatalf("State gave %v", err)
	}
	if (state == nil) != (w.state == nil) || !bytes.Equal(state, w.state) {
		t.Fatalf("State gave %q, want %q", state, w.state)
	}
	for sequence := 0; sequence <= w.events+1; sequence++ {
		event, ok, err := s.Queued(sequence)
		inQueue := sequence >= 1 && sequence <= w.events
		if err != nil || ok != inQueue {
			t.Fatalf("Queued(%d) gave %v, %v, want %v and no error", sequence, ok, err, inQueue)
		}
		if inQueue && !bytes.Equal(event, eventBytes(w.user, sequence)) {
			t.Fatalf("Queued(%d) gave %q, want %q", sequence, event, eventBytes(w.user, sequence))
		}
	}
	passes, err := s.Passes()
	if err != nil || len(passes) != w.passes {
		t.Fatalf("Passes gave %d passes, %v, want %d and no error", len(passes), err, w.passes)
	}
	for i, pass := range passes {
		if !bytes.Equal(pass.Event, eventBytes(w.user, i+1)) || !bytes.Equal(pass.Record, recordBytes(w.user, i+1)) {
			t.Fatalf("the pass %d is %q with the record %q", i+1, pass.Event, pass.Record)
		}
	}
	keys := make([]host.PassKey, 0, w.passes)
	for sequence := 1; sequence <= w.passes; sequence++ {
		keys = append(keys, host.PassKey{Sequence: sequence, Key: keyBytes(w.user, sequence)})
	}
	sameKeys(t, s, keys)
}

// sameKeys compares the keys of a store. The text of a fault names the sequences and no byte of a key.
func sameKeys(t testing.TB, s host.Store, want []host.PassKey) {
	t.Helper()
	got, err := s.Keys()
	if err != nil {
		t.Fatalf("Keys gave %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("Keys gave %d keys, want %d", len(got), len(want))
	}
	for i, k := range got {
		if k.Sequence != want[i].Sequence || !bytes.Equal(k.Key, want[i].Key) {
			t.Fatalf("the key %d of the store is not the key of the pass %d", i+1, want[i].Sequence)
		}
	}
}

func emptyStore(t testing.TB, o Options) { want{user: "a"}.check(t, o.New(t)) }

// P-1 and P-2: the sequences start from 1 and have no gap.
func enqueueSequence(t testing.TB, o Options) {
	s := o.New(t)
	for sequence := 1; sequence <= 12; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	want{user: "a", events: 12}.check(t, s)
}

// E-5: a second event with one ID has no effect, before the pass of the first event and after it.
func enqueueSameID(t testing.TB, o Options) {
	s := o.New(t)
	again := func() {
		t.Helper()
		queued, err := s.Enqueue("a-1", func(int) ([]byte, error) { return []byte("a second event"), nil })
		if queued || err != nil {
			t.Fatalf("Enqueue of a second event with one ID gave %v, %v, want false and no error", queued, err)
		}
	}
	enqueue(t, s, "a", 1)
	again()
	commit(t, s, transition("a", 1))
	again()
	enqueue(t, s, "a", 2)
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 2, passes: 1}.check(t, s)
}

// If make gives an error, the store has no event, and the ID and the sequence stay free.
func enqueueFailedMake(t testing.TB, o Options) {
	s := o.New(t)
	fault := errors.New("no event")
	if queued, err := s.Enqueue("a-1", func(int) ([]byte, error) { return nil, fault }); queued || !errors.Is(err, fault) {
		t.Fatalf("Enqueue with a failed make gave %v, %v, want false and the error of make", queued, err)
	}
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	want{user: "a", events: 1}.check(t, s)
}

func exactBytes(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	want{user: "a", events: 1}.check(t, s)
	commit(t, s, transition("a", 1))
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 1, passes: 1}.check(t, s)
}

// A change of a buffer by the caller after a write does not change the store.
func copyOfInput(t testing.TB, o Options) {
	s := o.New(t)
	event := eventBytes("a", 1)
	if queued, err := s.Enqueue("a-1", func(int) ([]byte, error) { return event, nil }); !queued || err != nil {
		t.Fatalf("Enqueue gave %v, %v", queued, err)
	}
	clear(event)
	tr := transition("a", 1)
	commit(t, s, tr)
	clear(tr.State)
	clear(tr.Record)
	clear(tr.Key)
	for _, effect := range tr.Effects {
		clear(effect)
	}
	if o.Effects != nil {
		same(t, "the effect records", o.Effects(t, s), transition("a", 1).Effects)
	}
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 1, passes: 1}.check(t, s)
	sent, delivery := stateBytes("a", 1, "sent"), deliveryBytes("a", "n1")
	if err := s.WriteSent(sent, delivery); err != nil {
		t.Fatalf("WriteSent gave %v", err)
	}
	clear(sent)
	clear(delivery)
	if o.Deliveries != nil {
		same(t, "the delivery requests", o.Deliveries(t, s), [][]byte{deliveryBytes("a", "n1")})
	}
	want{user: "a", state: stateBytes("a", 1, "sent"), events: 1, passes: 1}.check(t, s)
}

// A change of a result by the caller does not change the store.
func copyOfOutput(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, s, transition("a", 1))
	state, _ := s.State()
	clear(state)
	event, _, _ := s.Queued(1)
	clear(event)
	passes, _ := s.Passes()
	for _, pass := range passes {
		clear(pass.Event)
		clear(pass.Record)
	}
	keys, _ := s.Keys()
	for _, k := range keys {
		clear(k.Key)
	}
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 1, passes: 1}.check(t, s)
}

// The passes have the order of the sequence as a number. With 12 passes, the order of a text is different.
func commitOrder(t testing.TB, o Options) {
	s := o.New(t)
	for sequence := 1; sequence <= 12; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	for sequence := 1; sequence <= 12; sequence++ {
		commit(t, s, transition("a", sequence))
		want{user: "a", state: stateBytes("a", sequence, "committed"), events: 12, passes: sequence}.check(t, s)
	}
}

// Commit takes only the sequence of the last committed pass plus 1, and only with an event. Each other
// commit gives an error and changes nothing.
func commitWrongSequence(t testing.TB, o Options) {
	s := o.New(t)
	refused := func(sequence int, reason string) {
		t.Helper()
		tr := transition("b", sequence)
		if err := s.Commit(tr); err == nil {
			t.Fatalf("Commit of the sequence %d gave no error: %s", sequence, reason)
		}
	}
	refused(1, "the queue has no event")
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	enqueue(t, s, "a", 3)
	refused(0, "no event has the sequence 0")
	refused(2, "the event 1 has no pass")
	commit(t, s, transition("a", 1))
	commit(t, s, transition("a", 2))
	refused(1, "the sequence is old")
	refused(2, "the pass has a commit")
	want{user: "a", state: stateBytes("a", 2, "committed"), events: 3, passes: 2}.check(t, s)
	commit(t, s, transition("a", 3))
	refused(4, "the queue has no event 4")
	want{user: "a", state: stateBytes("a", 3, "committed"), events: 3, passes: 3}.check(t, s)
}

// P-13: a pass of the release v0.1.0 has no key, and Keys does not name it. Each later pass has its key.
func commitKeys(t testing.TB, o Options) {
	s := o.New(t)
	for sequence := 1; sequence <= 4; sequence++ {
		enqueue(t, s, "a", sequence)
		tr := transition("a", sequence)
		if sequence <= 2 {
			tr.Key = nil
		}
		commit(t, s, tr)
	}
	sameKeys(t, s, []host.PassKey{{Sequence: 3, Key: keyBytes("a", 3)}, {Sequence: 4, Key: keyBytes("a", 4)}})
}

// P-9: after a fault during a commit, the store has the complete earlier state, and the host can do the
// commit again.
func commitFault(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, s, transition("a", 1))
	o.FailCommit(t, s)
	if err := s.Commit(transition("a", 2)); err == nil {
		t.Fatal("Commit with a fault gave no error")
	}
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 2, passes: 1}.check(t, s)
	if o.Effects != nil {
		same(t, "the effect records after the fault", o.Effects(t, s), transition("a", 1).Effects)
	}
	commit(t, s, transition("a", 2))
	want{user: "a", state: stateBytes("a", 2, "committed"), events: 2, passes: 2}.check(t, s)
}

func same(t testing.TB, what string, got, want [][]byte) {
	t.Helper()
	equal := len(got) == len(want)
	for i := 0; equal && i < len(got); i++ {
		equal = bytes.Equal(got[i], want[i])
	}
	if !equal {
		t.Fatalf("%s are %q, want %q", what, got, want)
	}
}

// A commit keeps each effect record as the pass wrote it, in the order of the pass.
func commitEffects(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	first, second := transition("a", 1), transition("a", 2)
	commit(t, s, first)
	if err := s.WriteSent(stateBytes("a", 1, "sent"), nil); err != nil {
		t.Fatalf("WriteSent gave %v", err)
	}
	commit(t, s, second)
	same(t, "the effect records", o.Effects(t, s), append(transition("a", 1).Effects, transition("a", 2).Effects...))
}

// F-4: WriteSent replaces the state and changes no event and no pass.
func writeSentState(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, s, transition("a", 1))
	for _, delivery := range [][]byte{nil, deliveryBytes("a", "n1")} {
		if err := s.WriteSent(stateBytes("a", 1, "sent"), delivery); err != nil {
			t.Fatalf("WriteSent gave %v", err)
		}
		want{user: "a", state: stateBytes("a", 1, "sent"), events: 2, passes: 1}.check(t, s)
	}
	commit(t, s, transition("a", 2))
	want{user: "a", state: stateBytes("a", 2, "committed"), events: 2, passes: 2}.check(t, s)
}

// T-7: WriteSent records a delivery request that is not nil, with its exact bytes, one time.
func writeSentDelivery(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, s, transition("a", 1))
	same(t, "the delivery requests of a store with no delivery", o.Deliveries(t, s), nil)
	for _, delivery := range [][]byte{deliveryBytes("a", "n1"), nil, deliveryBytes("a", "n2")} {
		if err := s.WriteSent(stateBytes("a", 1, "sent"), delivery); err != nil {
			t.Fatalf("WriteSent gave %v", err)
		}
	}
	same(t, "the delivery requests", o.Deliveries(t, s), [][]byte{deliveryBytes("a", "n1"), deliveryBytes("a", "n2")})
}

// WriteSent writes the state and the delivery request in one transaction.
func writeSentFault(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, s, transition("a", 1))
	o.FailWriteSent(t, s)
	if err := s.WriteSent(stateBytes("a", 1, "sent"), deliveryBytes("a", "n1")); err == nil {
		t.Fatal("WriteSent with a fault gave no error")
	}
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 1, passes: 1}.check(t, s)
	if o.Deliveries != nil {
		same(t, "the delivery requests after the fault", o.Deliveries(t, s), nil)
	}
}

// A store that keeps its data gives the same bytes after it opens again, and it continues from there.
func reopen(t testing.TB, o Options) {
	s := o.Reopen(t, o.New(t))
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, s, transition("a", 1))
	if err := s.WriteSent(stateBytes("a", 1, "sent"), deliveryBytes("a", "n1")); err != nil {
		t.Fatalf("WriteSent gave %v", err)
	}
	s = o.Reopen(t, s)
	want{user: "a", state: stateBytes("a", 1, "sent"), events: 2, passes: 1}.check(t, s)
	if o.Deliveries != nil {
		same(t, "the delivery requests after the second start", o.Deliveries(t, s), [][]byte{deliveryBytes("a", "n1")})
	}
	if o.Effects != nil {
		same(t, "the effect records after the second start", o.Effects(t, s), transition("a", 1).Effects)
	}
	if queued, err := s.Enqueue("a-1", func(int) ([]byte, error) { return eventBytes("a", 1), nil }); queued || err != nil {
		t.Fatalf("Enqueue of an event that the store has gave %v, %v after the second start", queued, err)
	}
	enqueue(t, s, "a", 3)
	commit(t, s, transition("a", 2))
	want{user: "a", state: stateBytes("a", 2, "committed"), events: 3, passes: 2}.check(t, s)
}

// Two users in one database stay apart: the sequences, the IDs, the states, the passes and the deliveries.
func twoUsers(t testing.TB, o Options) {
	a, b := o.NewTwo(t)
	enqueue(t, a, "a", 1)
	want{user: "b"}.check(t, b)
	// One event ID can occur for each user.
	if queued, err := b.Enqueue("a-1", func(next int) ([]byte, error) { return eventBytes("b", next), nil }); !queued || err != nil {
		t.Fatalf("Enqueue for the second user gave %v, %v, want true and no error", queued, err)
	}
	enqueue(t, a, "a", 2)
	enqueue(t, b, "b", 2)
	commit(t, a, transition("a", 1))
	want{user: "b", events: 2}.check(t, b)
	commit(t, b, transition("b", 1))
	commit(t, b, transition("b", 2))
	if err := b.WriteSent(stateBytes("b", 2, "sent"), deliveryBytes("b", "n1")); err != nil {
		t.Fatalf("WriteSent gave %v", err)
	}
	want{user: "a", state: stateBytes("a", 1, "committed"), events: 2, passes: 1}.check(t, a)
	want{user: "b", state: stateBytes("b", 2, "sent"), events: 2, passes: 2}.check(t, b)
	if o.Deliveries != nil {
		same(t, "the delivery requests of the first user", o.Deliveries(t, a), nil)
		same(t, "the delivery requests of the second user", o.Deliveries(t, b), [][]byte{deliveryBytes("b", "n1")})
	}
	if o.Effects != nil {
		same(t, "the effect records of the first user", o.Effects(t, a), transition("a", 1).Effects)
	}
}
