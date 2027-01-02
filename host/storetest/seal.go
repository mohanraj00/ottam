package storetest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/mohanraj00/ottam/host"
)

// SealOptions gives a store that can keep the tags of a seal (host.SealStore) to the tests.
type SealOptions struct {
	// New gives a new store with no record, for one user.
	New func(t testing.TB) host.SealStore

	// Reopen closes the store and opens the same data again. If it is nil, RunSeal skips each
	// test that needs it.
	Reopen func(t testing.TB, s host.SealStore) host.SealStore
}

type sealCheck struct {
	name  string
	needs func(o SealOptions, s host.SealStore) string // What the test needs and the store does not have.
	run   func(t testing.TB, o SealOptions)
}

func always(SealOptions, host.SealStore) string { return "" }

var sealChecks = []sealCheck{
	{"SealTags", always, sealTags},
	{"SealCounts", always, sealCounts},
	{"SealParts", always, sealParts},
	{"SealFault", always, sealFault},
	{"SealNeeded", always, sealNeeded},
	{"SealOneStore", always, sealOneStore},
	{"SealEndedContext", always, sealEndedContext},
	{"SealReopen", func(o SealOptions, _ host.SealStore) string {
		if o.Reopen == nil {
			return "SealOptions.Reopen is nil"
		}
		return ""
	}, sealReopen},
	{"SealCopy", func(_ SealOptions, s host.SealStore) string {
		if _, ok := s.(host.CopyStore); !ok {
			return "the store is not a CopyStore"
		}
		return ""
	}, sealCopy},
}

// RunSeal runs each contract test of a SealStore as a subtest with its own name. It does not run the tests of Run and of
// RunCopy. Run them also for the store that Seal gives.
func RunSeal(t *testing.T, o SealOptions) {
	t.Helper()
	if o.New == nil {
		t.Fatal("storetest: SealOptions.New is nil")
	}
	for _, c := range sealChecks {
		t.Run(c.name, func(t *testing.T) {
			if missing := c.needs(o, o.New(t)); missing != "" {
				t.Skip("skipped: " + missing + ", so the store does not show this rule")
			}
			c.run(t, o)
		})
	}
}

// marker is a tagger whose tags tell what they cover. It needs no key. It also checks the numbers that the store gives.
type marker struct {
	t     testing.TB
	last  host.Counts // The numbers of the last tag.
	tag   string      // The last tag.
	calls int
	fault error
}

func (m *marker) ID(sequence int, id string) string { return fmt.Sprintf("id %d %s", sequence, id) }

func (m *marker) Record(r host.Record) string {
	return fmt.Sprintf("record %s %d %d %x", r.Kind, r.Sequence, r.Number, r.Bytes)
}

func progressTag(c host.Counts) string { return fmt.Sprintf("progress %+v", c) }

func (m *marker) Progress(tag string, before, after host.Counts) (string, error) {
	m.t.Helper()
	m.calls++
	if tag != m.tag || before != m.last {
		m.t.Fatalf("Progress got the tag %q and the numbers %+v before the change, want %q and %+v", tag, before, m.tag, m.last)
	}
	if m.fault != nil {
		return "", m.fault
	}
	m.last, m.tag = after, progressTag(after)
	return m.tag, nil
}

// sealed gives a store with the content of full and the tags of a marker.
func sealed(t testing.TB, o SealOptions) (host.SealStore, host.Store, *marker, want) {
	t.Helper()
	s, m := o.New(t), &marker{t: t}
	with := s.Seal(m)
	return s, with, m, full(t, with)
}

func readSealed(t testing.TB, s host.SealStore, kinds ...host.Kind) host.Contents {
	t.Helper()
	c, err := s.Sealed(ctx, kinds...)
	if err != nil {
		t.Fatalf("Sealed of %v gave %v", kinds, err)
	}
	return c
}

// tagsOf checks that the tags of a content are the tags of the marker for it, and that no other tag is there. count is the
// number of the records in the complete store.
func tagsOf(t testing.TB, what string, c host.Contents, count int) {
	t.Helper()
	if c.Tags == nil {
		t.Fatalf("%s has no tags", what)
	}
	m, ids, records := &marker{}, []string{}, map[host.Ref]string{}
	for i, id := range c.IDs {
		ids = append(ids, m.ID(i+1, id))
	}
	for _, r := range c.Records {
		records[r.Ref] = m.Record(r)
	}
	if want := progressTag(host.Counts{Progress: c.Progress, Records: count}); c.Tags.Progress != want || c.Tags.Count != count {
		t.Fatalf("%s has the tag %q and %d records, want %q and %d", what, c.Tags.Progress, c.Tags.Count, want, count)
	}
	if !slices.Equal(c.Tags.IDs, ids) {
		t.Fatalf("%s has the tags of the IDs %q, want %q", what, c.Tags.IDs, ids)
	}
	if !maps.Equal(c.Tags.Records, records) {
		t.Fatalf("%s has the tags of the records %v, want %v", what, c.Tags.Records, records)
	}
}

// SL-8: each write keeps the tag of each part. An erase also erases the tag, and a new record with the same reference gets a new
// tag. The store with a seal has the same records as a store with no seal.
func sealTags(t testing.TB, o SealOptions) {
	s, with, _, w := sealed(t, o)
	w.check(t, with)
	w.check(t, s)
	c := readSealed(t, s)
	sameContents(t, "the store with a seal", c, w.contents())
	tagsOf(t, "the store", c, len(c.Records))
	if c := readSealed(t, o.New(t)); c.Tags != nil || len(c.Records) > 0 || len(c.IDs) > 0 || c.Progress != (host.Progress{}) {
		t.Fatalf("a new store gave %+v, want no content and no tags", c)
	}
}

// SL-8: the store calls Progress one time for each write, with the numbers before and after the change. A second event with one ID
// is not a write.
func sealCounts(t testing.TB, o SealOptions) {
	s, m := o.New(t), &marker{t: t}
	with := s.Seal(m)
	after := func(what string, calls int, want host.Counts) {
		t.Helper()
		if m.calls != calls || m.last != want {
			t.Fatalf("after %s, Progress had %d calls and the numbers %+v, want %d and %+v", what, m.calls, m.last, calls, want)
		}
	}
	w := acquire(t, with)
	enqueue(t, with, "a", 1)
	enqueue(t, w, "a", 2)
	after("2 events", 2, host.Counts{Progress: host.Progress{Queue: 2}, Records: 2})
	again(t, with, "a-1")
	after("a second event with one ID", 2, host.Counts{Progress: host.Progress{Queue: 2}, Records: 2})
	commit(t, w, transition("a", 1))
	after("a commit", 3, host.Counts{Progress: host.Progress{Queue: 2, Passes: 1, Effects: 2}, Records: 9})
	sent(t, w, 1, 1, nil)
	sent(t, w, 1, 2, deliveryBytes("a", "n1"))
	after("a delivery", 5, host.Counts{Progress: host.Progress{Queue: 2, Passes: 1, Effects: 2, Sent: 2}, Records: 10})
	commit(t, w, transition("a", 2))
	after("a commit that erases", 6, host.Counts{Progress: host.Progress{Queue: 2, Passes: 2, Effects: 2}, Records: 16})
	release(t, w)
}

// SL-8: a part has the progress, its records and only their tags.
func sealParts(t testing.TB, o SealOptions) {
	s, _, _, w := sealed(t, o)
	count := len(w.contents().Records)
	for _, kinds := range [][]host.Kind{{host.KindState}, {host.KindEffect, host.KindEvent}, {"other"}} {
		c, records := readSealed(t, s, kinds...), []host.Record{}
		for _, kind := range kinds {
			records = append(records, w.records(kind)...)
		}
		if c.Progress != w.progress() || len(c.IDs) > 0 {
			t.Fatalf("Sealed of %v gave the progress %+v and %d IDs, want %+v and 0", kinds, c.Progress, len(c.IDs), w.progress())
		}
		same(t, fmt.Sprintf("the records of %v", kinds), c.Records, records)
		tagsOf(t, fmt.Sprintf("the part %v", kinds), c, count)
	}
	for _, r := range []host.Record{w.records(host.KindState)[0], {Ref: ref(host.KindEvent, 5, 1)}, {Ref: ref("other", 1, 1)}} {
		c, err := s.SealedRecord(ctx, r.Ref)
		records := []host.Record{r}
		if r.Bytes == nil {
			records = nil
		}
		if err != nil || c.Progress != w.progress() {
			t.Fatalf("SealedRecord of %v gave %+v, %v", r.Ref, c.Progress, err)
		}
		same(t, "the record", c.Records, records)
		tagsOf(t, "the record", c, count)
	}
}

// SL-8: after an error of Progress, the store gives that error and has no part of the change.
func sealFault(t testing.TB, o SealOptions) {
	s, with, m, w := sealed(t, o)
	before, writer := readSealed(t, s), acquire(t, with)
	event := func(int) ([]byte, error) { return []byte("{}"), nil }
	refused := func(name string, do func() error) {
		t.Helper()
		m.fault = errors.New("a fault of the tag")
		if err := do(); !errors.Is(err, m.fault) {
			t.Fatalf("%s gave %v, want the error of Progress", name, err)
		}
		m.fault = nil
		after := readSealed(t, s)
		sameContents(t, "the store after the fault of "+name, after, before)
		tagsOf(t, "the store after the fault of "+name, after, len(after.Records))
	}
	refused("Enqueue", func() error { _, err := with.Enqueue(ctx, "new", event); return err })
	refused("Enqueue of the writer", func() error { _, err := writer.Enqueue(ctx, "new", event); return err })
	refused("WriteSent", func() error { return writer.WriteSent(ctx, 5, 2, deliveryBytes("a", "n9")) })
	enqueue(t, with, "a", 6)
	sent(t, writer, 5, 2, nil)
	w.events, w.sent, before = 6, 2, readSealed(t, s)
	refused("Commit", func() error { return writer.Commit(ctx, transition("a", 6)) })
	commit(t, writer, transition("a", 6))
	release(t, writer)
}

// SL-8: a write with no seal to a store with tags changes nothing. A read is possible.
func sealNeeded(t testing.TB, o SealOptions) {
	s, with, _, w := sealed(t, o)
	event := func(int) ([]byte, error) { return []byte("{}"), nil }
	writer := acquire(t, s)
	_, enqueued := s.Enqueue(ctx, "new", event)
	_, own := writer.Enqueue(ctx, "new", event)
	sentErr := writer.WriteSent(ctx, 5, 2, nil)
	release(t, writer)
	writer = acquire(t, with)
	sent(t, writer, 5, 2, nil)
	enqueue(t, with, "a", 6)
	release(t, writer)
	w.events, w.sent = 6, 2
	writer = acquire(t, s)
	for name, err := range map[string]error{"Enqueue": enqueued, "Enqueue of the writer": own, "WriteSent": sentErr, "Commit": writer.Commit(ctx, transition("a", 6))} {
		if !errors.Is(err, host.ErrSealed) {
			t.Fatalf("%s with no seal gave %v, want ErrSealed", name, err)
		}
	}
	release(t, writer)
	c := readSealed(t, s)
	sameContents(t, "the store", c, w.contents())
	tagsOf(t, "the store", c, len(c.Records))
	w.check(t, s)
}

// SL-8: the result of Seal has the same role and the same queue as the store.
func sealOneStore(t testing.TB, o SealOptions) {
	s := o.New(t)
	with := s.Seal(&marker{t: t})
	w := acquire(t, with)
	busy(t, s)
	release(t, w)
	w = acquire(t, s)
	busy(t, with)
	release(t, w)
	enqueue(t, with, "a", 1)
	again(t, s, "a-1")
}

// P-19: with a context that ended before the call, each read gives the error of that context.
func sealEndedContext(t testing.TB, o SealOptions) {
	s, with, _, _ := sealed(t, o)
	ended, cancel := context.WithCancel(ctx)
	cancel()
	_, all := s.Sealed(ended)
	_, one := s.SealedRecord(ended, ref(host.KindState, 5, 1))
	_, event := with.Enqueue(ended, "new", func(int) ([]byte, error) { return []byte("{}"), nil })
	_, role := with.Acquire(ended)
	for name, err := range map[string]error{"Sealed": all, "SealedRecord": one, "Enqueue": event, "Acquire": role} {
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("%s with a context that ended gave %v, want context.Canceled", name, err)
		}
	}
	c := readSealed(t, s)
	tagsOf(t, "the store", c, len(c.Records))
}

// SL-8: the tags are in the stored data, also after a stop.
func sealReopen(t testing.TB, o SealOptions) {
	s, _, m, w := sealed(t, o)
	s = o.Reopen(t, s)
	c := readSealed(t, s)
	sameContents(t, "the store after a stop", c, w.contents())
	tagsOf(t, "the store after a stop", c, len(c.Records))
	enqueue(t, s.Seal(m), "a", 6)
}

// SL-10: Contents gives the tags, and BeginCopy writes them as they are. A content with no tags gives a store with no tags.
func sealCopy(t testing.TB, o SealOptions) {
	s, _, m, w := sealed(t, o)
	target := o.New(t)
	c := readContents(t, s.(host.CopyStore))
	tagsOf(t, "the source", c, len(c.Records))
	begin(t, target.(host.CopyStore), c)
	if _, err := target.Sealed(ctx); !errors.Is(err, host.ErrCopyIncomplete) {
		t.Fatalf("Sealed during a copy gave %v, want ErrCopyIncomplete", err)
	}
	if _, err := target.SealedRecord(ctx, ref(host.KindState, 5, 1)); !errors.Is(err, host.ErrCopyIncomplete) {
		t.Fatalf("SealedRecord during a copy gave %v, want ErrCopyIncomplete", err)
	}
	end(t, target.(host.CopyStore))
	got := readSealed(t, target)
	sameContents(t, "the target", got, w.contents())
	tagsOf(t, "the target", got, len(got.Records))
	enqueue(t, target.Seal(m), "a", 6)
	plain := o.New(t)
	c.Tags = nil
	begin(t, plain.(host.CopyStore), c)
	end(t, plain.(host.CopyStore))
	if got := readSealed(t, plain); got.Tags != nil {
		t.Fatal("a copy with no tags has tags")
	}
}
