package storetest

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/core"
	"github.com/mohanraj00/ottam/host"
)

// markFaulty is the place in memory with one planted fault.
type markFaulty struct {
	host.MemoryMark
	fault string
	lock  sync.Mutex
	mark  core.Mark
	found bool
}

func (m *markFaulty) Mark(ctx context.Context) (core.Mark, bool, error) {
	switch m.fault {
	case "a new place has the mark 0":
		mark, _, err := m.MemoryMark.Mark(ctx)
		return mark, true, err
	case "no check of the context":
		ctx = context.WithoutCancel(ctx)
	case "keeps an older mark", "compares before the write":
		m.lock.Lock()
		defer m.lock.Unlock()
		return m.mark, m.found, ctx.Err()
	}
	return m.MemoryMark.Mark(ctx)
}

func (m *markFaulty) Keep(ctx context.Context, mark core.Mark) error {
	switch m.fault {
	case "loses sent":
		mark.Sent = 0
	case "no check of the context":
		ctx = context.WithoutCancel(ctx)
	case "keeps an older mark", "compares before the write":
		m.lock.Lock()
		old := m.found && mark.Before(m.mark)
		if m.fault == "compares before the write" {
			m.lock.Unlock()
			if old {
				return nil
			}
			time.Sleep(50 * time.Microsecond)
			m.lock.Lock()
		}
		m.mark, m.found = mark, true
		m.lock.Unlock()
		return nil
	}
	return m.MemoryMark.Keep(ctx, mark)
}

func markOptions(fault string) MarkOptions {
	return MarkOptions{
		New: func(testing.TB) host.MarkPlace { return &markFaulty{fault: fault} },
		Reopen: func(_ testing.TB, p host.MarkPlace) host.MarkPlace {
			if fault == "loses the mark at a stop" {
				return &markFaulty{}
			}
			return p
		},
	}
}

func TestMemoryMark(t *testing.T) {
	RunMark(t, MarkOptions{New: func(testing.TB) host.MarkPlace { return &host.MemoryMark{} }})
	RunMark(t, markOptions(""))
}

// For each test, a place with one planted fault fails that test.
func TestPlantedMarkFaults(t *testing.T) {
	faults := map[string]string{
		"MarkAbsent":       "a new place has the mark 0",
		"MarkKeep":         "loses sent",
		"MarkOlder":        "keeps an older mark",
		"MarkTogether":     "compares before the write",
		"MarkEndedContext": "no check of the context",
		"MarkReopen":       "loses the mark at a stop",
	}
	if len(faults) != len(markChecks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(markChecks))
	}
	for _, c := range markChecks {
		run := check{name: c.name, run: func(t testing.TB, _ Options) { c.run(t, markOptions(faults[c.name])) }}
		if faults[c.name] == "" || !fails(t, run, Options{}) {
			t.Errorf("%s: the place with the fault %q passes the test", c.name, faults[c.name])
		}
	}
}
