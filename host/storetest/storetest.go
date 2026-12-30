// Package storetest has the contract tests of a store (host.Store). A person who writes a store calls Run
// from a test of that store. Each test has a name, and a store that breaks one rule of the contract fails
// the test of that rule.
package storetest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/mohanraj00/ottam/host"
)

// Options gives the store to the tests. New is necessary. If a different member is nil, Run skips each
// test that needs it, and the output of the test names the skipped test and the member.
type Options struct {
	// New gives a new store with no event and no pass, for one user.
	New func(t testing.TB) host.Store

	// Reopen closes the store and opens the same data again, as after a stop of the process. The role of the
	// earlier writer must be free after it. A store that keeps its data only in memory leaves it nil.
	Reopen func(t testing.TB, s host.Store) host.Store

	// Second opens the data of s one more time, as a second process does while the first one operates. A
	// store that only one process can open leaves it nil.
	Second func(t testing.TB, s host.Store) host.Store

	// Revoke ends the role of the present writer with no Release, as the store does after a stop or a loss of
	// the holder, for example at an end time.
	Revoke func(t testing.TB, s host.Store)

	// NewTwo gives two new stores for two different users in one database. A store for one user leaves it nil.
	NewTwo func(t testing.TB) (host.Store, host.Store)

	// FailAcquire makes the next Acquire of a free role give an error after the store gave the role, as after a lost
	// answer or the end of a context during the call. The Acquire after that one must not fail.
	FailAcquire func(t testing.TB, s host.Store)

	// FailCommit makes the next Commit of the store fail after the start of its writes, as late as the store
	// permits. The Commit after that one must not fail.
	FailCommit func(t testing.TB, s host.Store)

	// FailWriteSent does the same for the next WriteSent.
	FailWriteSent func(t testing.TB, s host.Store)
}

// ctx is the context of each call that has no end.
var ctx = context.Background()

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

var (
	needRevoke = need("Revoke", func(o Options) bool { return o.Revoke != nil })
	needReopen = need("Reopen", func(o Options) bool { return o.Reopen != nil })
)

var checks = []check{
	{"EmptyStore", nothing, emptyStore},
	{"EnqueueSequence", nothing, enqueueSequence},
	{"EnqueueSameID", nothing, enqueueSameID},
	{"EnqueueFailedMake", nothing, enqueueFailedMake},
	{"ExactBytes", nothing, exactBytes},
	{"ReadKinds", nothing, readKinds},
	{"CopyOfInput", nothing, copyOfInput},
	{"CopyOfOutput", nothing, copyOfOutput},
	{"CommitOrder", nothing, commitOrder},
	{"CommitWrongSequence", nothing, commitWrongSequence},
	{"CommitUnsent", nothing, commitUnsent},
	{"CommitReferences", nothing, commitReferences},
	{"CommitFault", need("FailCommit", func(o Options) bool { return o.FailCommit != nil }), commitFault},
	{"Erase", nothing, erase},
	{"EraseNumbers", nothing, eraseNumbers},
	{"EraseReopen", needReopen, eraseReopen},
	{"WriteSent", nothing, writeSent},
	{"WriteSentOrder", nothing, writeSentOrder},
	{"WriteSentFault", need("FailWriteSent", func(o Options) bool { return o.FailWriteSent != nil }), writeSentFault},
	{"OneWriter", nothing, oneWriter},
	{"ReleasedWriter", nothing, releasedWriter},
	{"RevokedWriter", needRevoke, revokedWriter},
	{"EnqueueWithNoRole", nothing, enqueueWithNoRole},
	{"EndedContext", nothing, endedContext},
	{"ContextOfAcquire", nothing, contextOfAcquire},
	{"AcquireFault", need("FailAcquire", func(o Options) bool { return o.FailAcquire != nil }), acquireFault},
	{"Reopen", needReopen, reopen},
	{"ReopenWriter", needReopen, reopenWriter},
	{"TwoProcesses", need("Second", func(o Options) bool { return o.Second != nil }), twoProcesses},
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

func stateBytes(user string, sequence int) []byte {
	return fmt.Appendf(nil, "{\"sequence\": \"%d\",\"ottam\":\"state/1\", \"user\":\"%s \\u0000<&>\u00e9\"}", sequence, user)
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

// kindNote is a kind that ottam does not use. A store keeps it as each other kind (P-17).
const kindNote host.Kind = "note"

// kinds has each kind of these tests. Its order is not the order of the names.
var kinds = []host.Kind{host.KindPass, host.KindEvent, kindNote, host.KindState, host.KindEffect, host.KindDelivery, host.KindKey}

func ref(kind host.Kind, sequence, number int) host.Ref {
	return host.Ref{Kind: kind, Sequence: sequence, Number: number}
}

func noteBytes(user string, sequence, number int) []byte {
	return fmt.Appendf(nil, "%s \x00\xff note %d of %d", user, number, sequence)
}

// effects is the number of the effects of each transition.
const effects = 2

// transition gives a transition with 2 effects, a key that is not text, and two records of an unknown kind.
// The numbers of these two are 10 and 2, so their order as numbers is not their order as text.
func transition(user string, sequence int) host.Transition {
	t := host.Transition{Sequence: sequence, Effects: effects}
	if sequence > 1 {
		t.Erase = []host.Ref{ref(host.KindState, sequence-1, 1)}
	}
	put := func(kind host.Kind, number int, data []byte) {
		t.Put = append(t.Put, host.Record{Ref: ref(kind, sequence, number), Bytes: data})
	}
	put(kindNote, 10, noteBytes(user, sequence, 10))
	put(host.KindState, 1, stateBytes(user, sequence))
	put(host.KindPass, 1, recordBytes(user, sequence))
	put(host.KindKey, 1, keyBytes(user, sequence))
	put(host.KindEffect, 1, effectBytes(user, sequence, 1))
	put(host.KindEffect, 2, effectBytes(user, sequence, 2))
	put(kindNote, 2, noteBytes(user, sequence, 2))
	return t
}

// queue is the part of host.Store and host.Writer that takes an event.
type queue interface {
	Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error)
}

func enqueue(t testing.TB, q queue, user string, sequence int) {
	t.Helper()
	given := 0
	queued, err := q.Enqueue(ctx, fmt.Sprintf("%s-%d", user, sequence), func(next int) ([]byte, error) {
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

// again puts an event with an ID that the store knows.
func again(t testing.TB, q queue, id string) {
	t.Helper()
	queued, err := q.Enqueue(ctx, id, func(int) ([]byte, error) { return []byte("a second event"), nil })
	if queued || err != nil {
		t.Fatalf("Enqueue of a second event with one ID gave %v, %v, want false and no error", queued, err)
	}
}

func acquire(t testing.TB, s host.Store) host.Writer {
	t.Helper()
	w, err := s.Acquire(ctx)
	if err != nil || w == nil {
		t.Fatalf("Acquire of a free role gave %v, %v", w, err)
	}
	return w
}

func release(t testing.TB, w host.Writer) {
	t.Helper()
	if err := w.Release(ctx); err != nil {
		t.Fatalf("Release gave %v", err)
	}
}

func commit(t testing.TB, w host.Writer, tr host.Transition) {
	t.Helper()
	if err := w.Commit(ctx, tr); err != nil {
		t.Fatalf("Commit of the transition %d gave %v", tr.Sequence, err)
	}
}

func sent(t testing.TB, w host.Writer, sequence, number int, delivery []byte) {
	t.Helper()
	if err := w.WriteSent(ctx, sequence, number, delivery); err != nil {
		t.Fatalf("WriteSent of the effect %d of the commit %d gave %v", number, sequence, err)
	}
}

// pass does a commit and writes sent for each of its effects.
func pass(t testing.TB, w host.Writer, user string, sequence int) {
	t.Helper()
	commit(t, w, transition(user, sequence))
	for number := 1; number <= effects; number++ {
		sent(t, w, sequence, number, nil)
	}
}

// want is the complete content of a store: the events of the queue, the passes of transition, the number of
// the effects of the last pass that are sent, and the differences from these.
type want struct {
	user                 string
	events, passes, sent int
	delivered            []host.Record       // Each delivery request, in the order of the references.
	changed              map[host.Ref][]byte // The new bytes of a record, or nil for an erased record.
}

func (w want) progress() host.Progress {
	p := host.Progress{Queue: w.events, Passes: w.passes, Sent: w.sent}
	if w.passes > 0 {
		p.Effects = effects
	}
	return p
}

// records gives the records of one kind in their order.
func (w want) records(kind host.Kind) []host.Record {
	out := []host.Record{}
	add := func(sequence, number int, data []byte) {
		r := host.Record{Ref: ref(kind, sequence, number), Bytes: data}
		if changed, ok := w.changed[r.Ref]; ok {
			r.Bytes = changed
		}
		if r.Bytes != nil {
			out = append(out, r)
		}
	}
	if kind == host.KindEvent {
		for sequence := 1; sequence <= w.events; sequence++ {
			add(sequence, 1, eventBytes(w.user, sequence))
		}
	}
	for sequence := 1; sequence <= w.passes; sequence++ {
		switch kind {
		case host.KindPass:
			add(sequence, 1, recordBytes(w.user, sequence))
		case host.KindKey:
			add(sequence, 1, keyBytes(w.user, sequence))
		case host.KindState:
			if sequence == w.passes {
				add(sequence, 1, stateBytes(w.user, sequence))
			}
		case host.KindEffect:
			add(sequence, 1, effectBytes(w.user, sequence, 1))
			add(sequence, 2, effectBytes(w.user, sequence, 2))
		case kindNote:
			add(sequence, 2, noteBytes(w.user, sequence, 2))
			add(sequence, 10, noteBytes(w.user, sequence, 10))
		}
	}
	if kind == host.KindDelivery {
		out = append(out, w.delivered...)
	}
	return out
}

func (w want) check(t testing.TB, s host.Store) {
	t.Helper()
	all := []host.Record{}
	for _, kind := range kinds {
		records := w.records(kind)
		w.read(t, s, records, kind)
		all = append(all, records...)
	}
	w.read(t, s, all, kinds...)
	w.read(t, s, nil)
	for _, r := range all {
		if data, ok, err := s.Get(ctx, r.Ref); err != nil || !ok || !bytes.Equal(data, r.Bytes) {
			t.Fatalf("Get of %v gave %q, %v, %v, want %q", r.Ref, data, ok, err, r.Bytes)
		}
	}
	absent := []host.Ref{ref(host.KindEvent, 0, 1), ref(host.KindEvent, w.events+1, 1), ref(host.KindEvent, 1, 2),
		ref(host.KindState, w.passes+1, 1), ref("other", 1, 1)}
	if w.passes > 1 {
		absent = append(absent, ref(host.KindState, w.passes-1, 1))
	}
	for r, data := range w.changed {
		if data == nil {
			absent = append(absent, r)
		}
	}
	for _, r := range absent {
		if data, ok, err := s.Get(ctx, r); ok || err != nil || len(data) > 0 {
			t.Fatalf("Get of %v gave %q, %v, %v, want no record and no error", r, data, ok, err)
		}
	}
}

// read compares one call of Read. The text of a fault has only the synthetic data of these tests.
func (w want) read(t testing.TB, s host.Store, want []host.Record, kinds ...host.Kind) {
	t.Helper()
	progress, got, err := s.Read(ctx, kinds...)
	if err != nil || progress != w.progress() {
		t.Fatalf("Read of %v gave the progress %+v, %v, want %+v", kinds, progress, err, w.progress())
	}
	same(t, fmt.Sprintf("the records of %v", kinds), got, want)
}

func same(t testing.TB, what string, got, want []host.Record) {
	t.Helper()
	equal := len(got) == len(want)
	for i := 0; equal && i < len(got); i++ {
		equal = got[i].Ref == want[i].Ref && bytes.Equal(got[i].Bytes, want[i].Bytes)
	}
	if !equal {
		t.Fatalf("%s are %s, want %s", what, text(got), text(want))
	}
}

// text gives the synthetic records of these tests for the message of a fault.
func text(records []host.Record) string {
	out := ""
	for _, r := range records {
		out += fmt.Sprintf("[%s %d %d %q]", r.Kind, r.Sequence, r.Number, r.Bytes)
	}
	return out
}

func emptyStore(t testing.TB, o Options) { want{user: "a"}.check(t, o.New(t)) }

// P-1 and P-2: the sequences start from 1 and have no gap. The order is the order of the numbers.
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
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	again(t, s, "a-1")
	pass(t, w, "a", 1)
	again(t, s, "a-1")
	enqueue(t, s, "a", 2)
	want{user: "a", events: 2, passes: 1, sent: 2}.check(t, s)
}

// If make gives an error, the store has no event, and the ID and the sequence stay free.
func enqueueFailedMake(t testing.TB, o Options) {
	s := o.New(t)
	fault := errors.New("no event")
	if queued, err := s.Enqueue(ctx, "a-1", func(int) ([]byte, error) { return nil, fault }); queued || !errors.Is(err, fault) {
		t.Fatalf("Enqueue with a failed make gave %v, %v, want false and the error of make", queued, err)
	}
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	want{user: "a", events: 1}.check(t, s)
}

// P-14 and P-17: the store changes no byte of a record.
func exactBytes(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	want{user: "a", events: 1}.check(t, s)
	commit(t, acquire(t, s), transition("a", 1))
	want{user: "a", events: 1, passes: 1}.check(t, s)
}

// P-13 and P-17: a read gives only the kinds of the call. Thus a read of the events and of the pass records
// gives no key.
func readKinds(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, acquire(t, s), transition("a", 1))
	for _, call := range [][]host.Kind{{}, {host.KindEvent, host.KindPass}, {host.KindState}, {"other"}} {
		_, records, err := s.Read(ctx, call...)
		if err != nil {
			t.Fatalf("Read of %v gave %v", call, err)
		}
		for _, r := range records {
			if !slices.Contains(call, r.Kind) {
				t.Fatalf("Read of %v gave a record of the kind %s", call, r.Kind)
			}
		}
	}
}

// A change of a buffer by the caller after a write does not change the store.
func copyOfInput(t testing.TB, o Options) {
	s := o.New(t)
	event := eventBytes("a", 1)
	if queued, err := s.Enqueue(ctx, "a-1", func(int) ([]byte, error) { return event, nil }); !queued || err != nil {
		t.Fatalf("Enqueue gave %v, %v", queued, err)
	}
	clear(event)
	w, tr := acquire(t, s), transition("a", 1)
	commit(t, w, tr)
	for _, r := range tr.Put {
		clear(r.Bytes)
	}
	delivery := deliveryBytes("a", "n1")
	sent(t, w, 1, 1, delivery)
	clear(delivery)
	want{user: "a", events: 1, passes: 1, sent: 1, delivered: []host.Record{delivered("a", 1, 1, "n1")}}.check(t, s)
}

// delivered gives the record of a delivery request.
func delivered(user string, sequence, number int, name string) host.Record {
	return host.Record{Ref: ref(host.KindDelivery, sequence, number), Bytes: deliveryBytes(user, name)}
}

// A change of a result by the caller does not change the store.
func copyOfOutput(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, acquire(t, s), transition("a", 1))
	_, records, _ := s.Read(ctx, kinds...)
	for _, r := range records {
		clear(r.Bytes)
	}
	event, _, _ := s.Get(ctx, ref(host.KindEvent, 1, 1))
	clear(event)
	want{user: "a", events: 1, passes: 1}.check(t, s)
}

// The records have the order of the sequence as a number. With 12 passes, the order of a text is different.
func commitOrder(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	for sequence := 1; sequence <= 12; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	for sequence := 1; sequence <= 12; sequence++ {
		pass(t, w, "a", sequence)
		want{user: "a", events: 12, passes: sequence, sent: 2}.check(t, s)
	}
}

// refused does a commit that the store must refuse.
func refused(t testing.TB, w host.Writer, tr host.Transition, reason string) {
	t.Helper()
	if err := w.Commit(ctx, tr); err == nil {
		t.Fatalf("Commit of the sequence %d gave no error: %s", tr.Sequence, reason)
	}
}

// P-16: Commit takes only the sequence of the last commit plus 1, and only with an event. Each other commit
// gives an error and changes nothing.
func commitWrongSequence(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	// at gives a transition with this sequence that erases no state, so only the sequence is not correct.
	at := func(sequence int) host.Transition {
		tr := transition("b", sequence)
		tr.Erase = nil
		return tr
	}
	refused(t, w, at(1), "the queue has no event")
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	enqueue(t, s, "a", 3)
	refused(t, w, at(0), "no event has the sequence 0")
	refused(t, w, at(2), "the event 1 has no pass")
	pass(t, w, "a", 1)
	pass(t, w, "a", 2)
	refused(t, w, at(1), "the sequence is old")
	refused(t, w, at(2), "the pass has a commit")
	want{user: "a", events: 3, passes: 2, sent: 2}.check(t, s)
	pass(t, w, "a", 3)
	refused(t, w, at(4), "the queue has no event 4")
	want{user: "a", events: 3, passes: 3, sent: 2}.check(t, s)
}

// P-16: Commit gives an error while an effect of the last commit is not sent.
func commitUnsent(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, w, transition("a", 1))
	for number := 0; number < effects; number++ {
		refused(t, w, transition("a", 2), "an effect is not sent")
		want{user: "a", events: 2, passes: 1, sent: number}.check(t, s)
		sent(t, w, 1, number+1, nil)
	}
	pass(t, w, "a", 2)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, s)
}

// P-18: a commit writes no reference that the store has, and it erases no reference that the store does not
// have. After such a commit, no part of the transition is in the store.
func commitReferences(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	pass(t, w, "a", 1)
	tr := transition("a", 2)
	tr.Put = append(tr.Put, host.Record{Ref: ref(kindNote, 1, 2), Bytes: []byte("a second note")})
	refused(t, w, tr, "the store has a record with a reference of the transition")
	tr = transition("a", 2)
	tr.Put = append(tr.Put, tr.Put[0])
	refused(t, w, tr, "the transition writes one reference two times")
	tr = transition("a", 2)
	tr.Erase = append(tr.Erase, ref(kindNote, 1, 3))
	refused(t, w, tr, "the store does not have a reference that the transition erases")
	want{user: "a", events: 2, passes: 1, sent: 2}.check(t, s)
	pass(t, w, "a", 2)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, s)
}

// P-9: after a fault during a commit, the store has the complete earlier content, and the host can do the
// commit again.
func commitFault(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	pass(t, w, "a", 1)
	o.FailCommit(t, s)
	tr := transition("a", 2)
	tr.Erase = append(tr.Erase, ref(host.KindEvent, 1, 1))
	refused(t, w, tr, "the test made a fault")
	want{user: "a", events: 2, passes: 1, sent: 2}.check(t, s)
	pass(t, w, "a", 2)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, s)
}

// erased does 3 passes and then a commit that erases records of each kind, also an event that has no pass
// yet. It writes a new record in place of one of them.
func erased(t testing.TB, s host.Store) want {
	t.Helper()
	w := acquire(t, s)
	for sequence := 1; sequence <= 5; sequence++ {
		enqueue(t, s, "a", sequence)
	}
	pass(t, w, "a", 1)
	commit(t, w, transition("a", 2))
	sent(t, w, 2, 1, deliveryBytes("a", "n1"))
	sent(t, w, 2, 2, deliveryBytes("a", "n2"))
	pass(t, w, "a", 3)
	tr, changed := transition("a", 4), map[host.Ref][]byte{}
	for _, r := range []host.Ref{ref(host.KindEvent, 2, 1), ref(host.KindEvent, 5, 1), ref(host.KindPass, 2, 1), ref(host.KindKey, 2, 1),
		ref(host.KindEffect, 2, 1), ref(kindNote, 1, 10)} {
		tr.Erase, changed[r] = append(tr.Erase, r), nil
	}
	tr.Erase = append(tr.Erase, ref(host.KindDelivery, 2, 1))
	mark := []byte("this event is erased")
	tr.Put, changed[ref(host.KindEvent, 2, 1)] = append(tr.Put, host.Record{Ref: ref(host.KindEvent, 2, 1), Bytes: mark}), mark
	commit(t, w, tr)
	sent(t, w, 4, 1, nil)
	sent(t, w, 4, 2, nil)
	release(t, w)
	return want{user: "a", events: 5, passes: 4, sent: 2, delivered: []host.Record{delivered("a", 2, 2, "n2")}, changed: changed}
}

// P-18: no read gives an erased record, and each other record stays.
func erase(t testing.TB, o Options) {
	s := o.New(t)
	erased(t, s).check(t, s)
}

// P-18: an erase changes no number and frees no ID.
func eraseNumbers(t testing.TB, o Options) {
	s := o.New(t)
	w := erased(t, s)
	again(t, s, "a-2")
	again(t, s, "a-5")
	enqueue(t, s, "a", 6)
	pass(t, acquire(t, s), "a", 5) // The event 5 is erased, and its sequence still has a pass.
	w.events, w.passes = 6, 5
	w.check(t, s)
}

// An erased record does not come back after a stop.
func eraseReopen(t testing.TB, o Options) {
	s := o.New(t)
	w := erased(t, s)
	s = o.Reopen(t, s)
	w.check(t, s)
	again(t, s, "a-5")
	enqueue(t, s, "a", 6)
	w.events = 6
	w.check(t, s)
}

// F-12, P-15 and T-7: WriteSent adds 1 to the number and records a delivery request that is not nil. It
// changes no other record, and a commit starts from 0 again.
func writeSent(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, w, transition("a", 1))
	sent(t, w, 1, 1, nil)
	want{user: "a", events: 2, passes: 1, sent: 1}.check(t, s)
	sent(t, w, 1, 2, deliveryBytes("a", "n1"))
	one := []host.Record{delivered("a", 1, 2, "n1")}
	want{user: "a", events: 2, passes: 1, sent: 2, delivered: one}.check(t, s)
	commit(t, w, transition("a", 2))
	want{user: "a", events: 2, passes: 2, delivered: one}.check(t, s)
	sent(t, w, 2, 1, deliveryBytes("a", "n2"))
	want{user: "a", events: 2, passes: 2, sent: 1, delivered: append(one, delivered("a", 2, 1, "n2"))}.check(t, s)
}

// F-12: WriteSent takes only the next effect of the last commit.
func writeSentOrder(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	wrong := func(sequence, number int) {
		t.Helper()
		if err := w.WriteSent(ctx, sequence, number, deliveryBytes("a", "wrong")); err == nil {
			t.Fatalf("WriteSent of the effect %d of the commit %d gave no error", number, sequence)
		}
	}
	wrong(0, 1)
	want{user: "a"}.check(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	pass(t, w, "a", 1)
	commit(t, w, transition("a", 2))
	wrong(2, 0)
	wrong(2, 2)
	wrong(1, 1)
	wrong(3, 1)
	want{user: "a", events: 2, passes: 2}.check(t, s)
	sent(t, w, 2, 1, nil)
	wrong(2, 1)
	sent(t, w, 2, 2, nil)
	wrong(2, 3)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, s)
}

// F-12: WriteSent writes the number and the delivery request in one transaction.
func writeSentFault(t testing.TB, o Options) {
	s := o.New(t)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	commit(t, w, transition("a", 1))
	o.FailWriteSent(t, s)
	if err := w.WriteSent(ctx, 1, 1, deliveryBytes("a", "n1")); err == nil {
		t.Fatal("WriteSent with a fault gave no error")
	}
	want{user: "a", events: 1, passes: 1}.check(t, s)
	sent(t, w, 1, 1, deliveryBytes("a", "n1"))
	want{user: "a", events: 1, passes: 1, sent: 1, delivered: []host.Record{delivered("a", 1, 1, "n1")}}.check(t, s)
}

// busy makes a request for the role while a host has it.
func busy(t testing.TB, s host.Store) {
	t.Helper()
	if _, err := s.Acquire(ctx); !errors.Is(err, host.ErrWriterBusy) {
		t.Fatalf("Acquire gave %v while a host has the role, want ErrWriterBusy", err)
	}
}

// W-1: the store has one writer, and a request for the role does not end the role of the holder.
func oneWriter(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	w := acquire(t, s)
	busy(t, s)
	busy(t, s)
	pass(t, w, "a", 1)
	release(t, w)
	release(t, acquire(t, s))
	want{user: "a", events: 1, passes: 1, sent: 2}.check(t, s)
}

// P-19: with a context that ended before the call, each method gives the error of that context and changes nothing. The
// writer keeps its role, and the same call works with a new context.
func endedContext(t testing.TB, o Options) {
	s := o.New(t)
	ended, cancel := context.WithCancel(ctx)
	cancel()
	refused := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) || errors.Is(err, host.ErrWriterLost) {
			t.Fatalf("%s with a context that ended gave %v, want context.Canceled", name, err)
		}
	}
	event := func(int) ([]byte, error) { return []byte("a late event"), nil }
	_, err := s.Acquire(ended)
	refused("Acquire", err)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, w, "a", 2)
	_, err = s.Enqueue(ended, "a-3", event)
	refused("Enqueue of the store", err)
	_, err = w.Enqueue(ended, "a-3", event)
	refused("Enqueue of the writer", err)
	_, _, err = s.Read(ended, host.KindEvent)
	refused("Read", err)
	_, _, err = s.Get(ended, ref(host.KindEvent, 1, 1))
	refused("Get", err)
	refused("Commit", w.Commit(ended, transition("a", 1)))
	refused("Release", w.Release(ended))
	want{user: "a", events: 2}.check(t, s)
	busy(t, s)
	commit(t, w, transition("a", 1))
	refused("WriteSent", w.WriteSent(ended, 1, 1, deliveryBytes("a", "n1")))
	want{user: "a", events: 2, passes: 1}.check(t, s)
	sent(t, w, 1, 1, nil)
	sent(t, w, 1, 2, nil)
	pass(t, w, "a", 2)
	enqueue(t, s, "a", 3)
	release(t, w)
	want{user: "a", events: 3, passes: 2, sent: 2}.check(t, s)
}

// P-19: the role does not end with the context of the call that gave it.
func contextOfAcquire(t testing.TB, o Options) {
	s := o.New(t)
	one, cancel := context.WithCancel(ctx)
	w, err := s.Acquire(one)
	if err != nil {
		t.Fatalf("Acquire of a free role gave %v", err)
	}
	cancel()
	enqueue(t, s, "a", 1)
	busy(t, s)
	pass(t, w, "a", 1)
	release(t, w)
	want{user: "a", events: 1, passes: 1, sent: 2}.check(t, s)
}

// P-19: an Acquire that gives an error leaves no role. The next request gets it.
func acquireFault(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	o.FailAcquire(t, s)
	if _, err := s.Acquire(ctx); err == nil {
		t.Fatal("Acquire with a fault gave no error")
	}
	w := acquire(t, s)
	pass(t, w, "a", 1)
	release(t, w)
	want{user: "a", events: 1, passes: 1, sent: 2}.check(t, s)
}

// noRole tells that each method of a writer with no role gives ErrWriterLost, also when a different check
// would fail. next is a sequence whose commit the store would take from a writer.
func noRole(t testing.TB, w host.Writer, next int) {
	t.Helper()
	_, enqueued := w.Enqueue(ctx, "late", func(int) ([]byte, error) { return []byte("a late event"), nil })
	_, known := w.Enqueue(ctx, "a-1", func(int) ([]byte, error) { return []byte("a late event"), nil })
	for name, err := range map[string]error{
		"Enqueue": enqueued, "Enqueue of a known ID": known,
		"Commit": w.Commit(ctx, transition("a", next)), "Commit of a wrong sequence": w.Commit(ctx, transition("a", next+7)),
		"WriteSent": w.WriteSent(ctx, next-1, 1, deliveryBytes("a", "late")), "WriteSent of a wrong number": w.WriteSent(ctx, next-1, 9, nil),
		"Release": w.Release(ctx),
	} {
		if !errors.Is(err, host.ErrWriterLost) {
			t.Fatalf("%s with no role gave %v, want ErrWriterLost", name, err)
		}
	}
}

// lateWrites ends the role of a writer at two points: one where a commit is possible, and one where a write
// of sent is possible. At each point, the earlier writer changes nothing, before and after a new grant.
func lateWrites(t testing.TB, o Options, end func(s host.Store, w host.Writer)) {
	for _, ready := range []bool{true, false} {
		s := o.New(t)
		enqueue(t, s, "a", 1)
		enqueue(t, s, "a", 2)
		old := acquire(t, s)
		state := want{user: "a", events: 2, passes: 1}
		commit(t, old, transition("a", 1))
		if ready {
			sent(t, old, 1, 1, nil)
			sent(t, old, 1, 2, nil)
			state.sent = 2
		}
		end(s, old)
		noRole(t, old, 2)
		state.check(t, s)
		present := acquire(t, s)
		noRole(t, old, 2)
		state.check(t, s)
		busy(t, s) // The return of an old role does not end the new role.
		if !ready {
			sent(t, present, 1, 1, nil)
			sent(t, present, 1, 2, nil)
		}
		pass(t, present, "a", 2)
		want{user: "a", events: 2, passes: 2, sent: 2}.check(t, s)
	}
}

// W-3: a writer has no role after Release.
func releasedWriter(t testing.TB, o Options) {
	lateWrites(t, o, func(_ host.Store, w host.Writer) { release(t, w) })
}

// W-3: a writer has no role after the store ended it.
func revokedWriter(t testing.TB, o Options) {
	lateWrites(t, o, func(s host.Store, _ host.Writer) { o.Revoke(t, s) })
}

// W-5: an event of the application needs no role. The two ways of an event have one queue, one sequence and
// one check of the ID.
func enqueueWithNoRole(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	w := acquire(t, s)
	enqueue(t, s, "a", 2)
	enqueue(t, w, "a", 3)
	again(t, w, "a-2")
	again(t, s, "a-3")
	enqueue(t, s, "a", 4)
	release(t, w)
	enqueue(t, s, "a", 5)
	want{user: "a", events: 5}.check(t, s)
}

// A store that keeps its data gives the same content after it opens again, and it continues from there.
func reopen(t testing.TB, o Options) {
	s := o.Reopen(t, o.New(t))
	want{user: "a"}.check(t, s)
	w := acquire(t, s)
	enqueue(t, s, "a", 1)
	enqueue(t, s, "a", 2)
	commit(t, w, transition("a", 1))
	sent(t, w, 1, 1, deliveryBytes("a", "n1"))
	release(t, w)
	s = o.Reopen(t, s)
	one := []host.Record{delivered("a", 1, 1, "n1")}
	want{user: "a", events: 2, passes: 1, sent: 1, delivered: one}.check(t, s)
	again(t, s, "a-1")
	enqueue(t, s, "a", 3)
	w = acquire(t, s)
	sent(t, w, 1, 2, nil)
	pass(t, w, "a", 2)
	want{user: "a", events: 3, passes: 2, sent: 2, delivered: one}.check(t, s)
}

// W-1: the role ends when its holder stops.
func reopenWriter(t testing.TB, o Options) {
	s := o.New(t)
	enqueue(t, s, "a", 1)
	commit(t, acquire(t, s), transition("a", 1))
	s = o.Reopen(t, s)
	w := acquire(t, s)
	sent(t, w, 1, 1, nil)
	want{user: "a", events: 1, passes: 1, sent: 1}.check(t, s)
}

// W-1, W-3 and W-5 for two processes with one store.
func twoProcesses(t testing.TB, o Options) {
	a := o.New(t)
	b := o.Second(t, a)
	old := acquire(t, a)
	busy(t, b)
	enqueue(t, b, "a", 1)
	again(t, a, "a-1")
	enqueue(t, a, "a", 2)
	pass(t, old, "a", 1)
	want{user: "a", events: 2, passes: 1, sent: 2}.check(t, b)
	release(t, old)
	present := acquire(t, b)
	busy(t, a)
	noRole(t, old, 2)
	busy(t, a)
	pass(t, present, "a", 2)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, a)
}

// Two users in one database stay apart: the sequences, the IDs, the records, the numbers and the roles.
func twoUsers(t testing.TB, o Options) {
	a, b := o.NewTwo(t)
	first, second := acquire(t, a), acquire(t, b)
	enqueue(t, a, "a", 1)
	want{user: "b"}.check(t, b)
	// One event ID can occur for each user.
	if queued, err := b.Enqueue(ctx, "a-1", func(next int) ([]byte, error) { return eventBytes("b", next), nil }); !queued || err != nil {
		t.Fatalf("Enqueue for the second user gave %v, %v, want true and no error", queued, err)
	}
	enqueue(t, a, "a", 2)
	enqueue(t, b, "b", 2)
	pass(t, first, "a", 1)
	want{user: "b", events: 2}.check(t, b)
	pass(t, second, "b", 1)
	commit(t, second, transition("b", 2))
	sent(t, second, 2, 1, deliveryBytes("b", "n1"))
	want{user: "a", events: 2, passes: 1, sent: 2}.check(t, a)
	want{user: "b", events: 2, passes: 2, sent: 1, delivered: []host.Record{delivered("b", 2, 1, "n1")}}.check(t, b)
	release(t, second)
	pass(t, first, "a", 2)
	want{user: "a", events: 2, passes: 2, sent: 2}.check(t, a)
}
