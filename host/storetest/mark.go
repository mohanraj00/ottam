package storetest

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/mohanraj00/ottam/core"
	"github.com/mohanraj00/ottam/host"
)

// MarkOptions gives a place for the mark of a store (host.MarkPlace) to the tests.
type MarkOptions struct {
	// New gives a new place with no mark, for one store.
	New func(t testing.TB) host.MarkPlace

	// Reopen closes the place and opens the same data again. If it is nil, RunMark skips the test that needs it.
	Reopen func(t testing.TB, p host.MarkPlace) host.MarkPlace
}

type markCheck struct {
	name string
	run  func(t testing.TB, o MarkOptions)
}

var markChecks = []markCheck{
	{"MarkAbsent", markAbsent},
	{"MarkKeep", markKeep},
	{"MarkOlder", markOlder},
	{"MarkTogether", markTogether},
	{"MarkEndedContext", markEndedContext},
	{"MarkReopen", markReopen},
}

// RunMark runs each contract test of a MarkPlace as a subtest with its own name (SL-11).
func RunMark(t *testing.T, o MarkOptions) {
	t.Helper()
	if o.New == nil {
		t.Fatal("storetest: MarkOptions.New is nil")
	}
	for _, c := range markChecks {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "MarkReopen" && o.Reopen == nil {
				t.Skip("skipped: MarkOptions.Reopen is nil, so the place does not show this rule")
			}
			c.run(t, o)
		})
	}
}

func keepMark(t testing.TB, p host.MarkPlace, mark core.Mark) {
	t.Helper()
	if err := p.Keep(ctx, mark); err != nil {
		t.Fatalf("Keep of %+v gave %v", mark, err)
	}
}

func hasMark(t testing.TB, p host.MarkPlace, want core.Mark) {
	t.Helper()
	if got, found, err := p.Mark(ctx); err != nil || !found || got != want {
		t.Fatalf("Mark gave %+v, %v, %v, want %+v", got, found, err, want)
	}
}

// SL-11: a new place tells that it has no mark. The mark 0 is a mark.
func markAbsent(t testing.TB, o MarkOptions) {
	p := o.New(t)
	if got, found, err := p.Mark(ctx); err != nil || found {
		t.Fatalf("Mark of a new place gave %+v, %v, %v, want no mark", got, found, err)
	}
	keepMark(t, p, core.Mark{})
	hasMark(t, p, core.Mark{})
}

// SL-11: the place keeps each number. After a new commit, sent can be smaller.
func markKeep(t testing.TB, o MarkOptions) {
	p := o.New(t)
	for _, mark := range []core.Mark{{Queue: 1}, {Queue: 2, Passes: 1}, {Queue: 2, Passes: 1, Sent: 3}, {Queue: 2, Passes: 2}, {Queue: 999999999, Passes: 999999998, Sent: 999999997}} {
		keepMark(t, p, mark)
		hasMark(t, p, mark)
		keepMark(t, p, mark)
		hasMark(t, p, mark)
	}
}

// SL-11: a mark that is older than the mark of the place changes nothing and gives no error.
func markOlder(t testing.TB, o MarkOptions) {
	p, last := o.New(t), core.Mark{Queue: 5, Passes: 4, Sent: 2}
	keepMark(t, p, last)
	for _, old := range []core.Mark{{}, {Queue: 4, Passes: 4, Sent: 2}, {Queue: 5, Passes: 3, Sent: 7}, {Queue: 5, Passes: 4, Sent: 1}} {
		keepMark(t, p, old)
		hasMark(t, p, last)
	}
}

// SL-11: hosts keep their marks at the same time. After each round, the place has the newest mark.
func markTogether(t testing.TB, o MarkOptions) {
	p := o.New(t)
	const hosts, rounds = 4, 25
	for round := range rounds {
		var group sync.WaitGroup
		faults := make([]error, hosts)
		for i := range hosts {
			group.Add(1)
			go func() {
				defer group.Done()
				faults[i] = p.Keep(ctx, core.Mark{Queue: round*hosts + i + 1})
			}()
		}
		group.Wait()
		if err := errors.Join(faults...); err != nil {
			t.Fatalf("Keep of two hosts at the same time gave %v", err)
		}
		hasMark(t, p, core.Mark{Queue: (round + 1) * hosts})
	}
}

// With a context that ended before the call, the two methods give the error of that context, and the mark stays.
func markEndedContext(t testing.TB, o MarkOptions) {
	p := o.New(t)
	keepMark(t, p, core.Mark{Queue: 1})
	ended, cancel := context.WithCancel(ctx)
	cancel()
	if err := p.Keep(ended, core.Mark{Queue: 2}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Keep with a context that ended gave %v, want context.Canceled", err)
	}
	if _, _, err := p.Mark(ended); !errors.Is(err, context.Canceled) {
		t.Fatalf("Mark with a context that ended gave %v, want context.Canceled", err)
	}
	hasMark(t, p, core.Mark{Queue: 1})
}

// SL-11: after Keep, the mark is there also after a stop.
func markReopen(t testing.TB, o MarkOptions) {
	p := o.New(t)
	keepMark(t, p, core.Mark{Queue: 3, Passes: 2, Sent: 1})
	p = o.Reopen(t, p)
	hasMark(t, p, core.Mark{Queue: 3, Passes: 2, Sent: 1})
	keepMark(t, p, core.Mark{Queue: 2, Passes: 2, Sent: 1})
	hasMark(t, p, core.Mark{Queue: 3, Passes: 2, Sent: 1})
}
