package storetest

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/host"
)

// copyFault is the store in memory with one planted fault.
type copyFault struct {
	*host.Memory
	fault string
	base  int  // The version at the last open.
	ended bool // EndCopy occurred.
}

// context gives a context with no end for the fault of one method.
func (c *copyFault) context(ctx context.Context, method string) context.Context {
	if c.fault == "no check of the context in "+method {
		return context.WithoutCancel(ctx)
	}
	return ctx
}

func (c *copyFault) Contents(ctx context.Context) (host.Contents, error) {
	ctx = c.context(ctx, "Contents")
	r, err := c.Memory.Contents(ctx)
	// lose removes the records of one kind from the result.
	lose := func(kind host.Kind) {
		r.Records = slices.DeleteFunc(r.Records, func(x host.Record) bool { return x.Kind == kind })
	}
	switch c.fault {
	case "loses an unknown kind":
		lose(kindNote)
	case "one version":
		r.Version = "1"
	case "counts the version from the open":
		n, _ := strconv.Atoi(r.Version)
		r.Version = strconv.Itoa(n - c.base)
	case "loses the effects at the end":
		if c.ended {
			lose(host.KindEffect)
		}
	case "reads in two parts":
		// The progress comes from a second read, after a commit between the two reads.
		for range 50 {
			later, _ := c.Memory.Contents(ctx)
			if later.Progress.Passes != r.Progress.Passes {
				r.Progress = later.Progress
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	return r, err
}

func (c *copyFault) IfVersion(ctx context.Context, version string, do func() error) (bool, error) {
	ctx = c.context(ctx, "IfVersion")
	if c.fault == "one version" {
		return true, do()
	}
	if c.fault == "no lock while do runs" {
		if same, err := c.Memory.IfVersion(ctx, version, func() error { return nil }); !same || err != nil {
			return same, err
		}
		return true, do()
	}
	return c.Memory.IfVersion(ctx, version, do)
}

// slowWriter gives each read of the test a commit after it.
type slowWriter struct{ host.Writer }

func (w slowWriter) Commit(ctx context.Context, t host.Transition) error {
	time.Sleep(time.Millisecond)
	return w.Writer.Commit(ctx, t)
}

func (c *copyFault) Acquire(ctx context.Context) (host.Writer, error) {
	w, err := c.Memory.Acquire(ctx)
	if c.fault == "reads in two parts" && err == nil {
		w = slowWriter{w}
	}
	return w, err
}

func (c *copyFault) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (bool, error) {
	if c.fault == "waits after the end of the context" {
		ctx = context.WithoutCancel(ctx)
	}
	return c.Memory.Enqueue(ctx, id, make)
}

func (c *copyFault) EndCopy(ctx context.Context) error {
	ctx = c.context(ctx, "EndCopy")
	c.ended = true
	return c.Memory.EndCopy(ctx)
}

func (c *copyFault) BeginCopy(ctx context.Context, r host.Contents) (bool, error) {
	ctx = c.context(ctx, "BeginCopy")
	if c.fault == "takes a full store" {
		if now, _ := c.Memory.Contents(ctx); now.Progress.Queue > 0 {
			c.Memory = &host.Memory{}
		}
	}
	if c.fault == "loses the IDs" {
		r.IDs = make([]string, len(r.IDs))
	}
	return c.Memory.BeginCopy(ctx, r)
}

func (c *copyFault) Get(ctx context.Context, r host.Ref) ([]byte, bool, error) {
	data, ok, err := c.Memory.Get(ctx, r)
	if errors.Is(err, host.ErrCopyIncomplete) && c.fault == "reads a record during a copy" {
		return nil, false, nil
	}
	return data, ok, err
}

func copyOptions(fault string) CopyOptions {
	return CopyOptions{
		New: func(testing.TB) host.CopyStore { return &copyFault{Memory: &host.Memory{}, fault: fault} },
		Reopen: func(t testing.TB, s host.CopyStore) host.CopyStore {
			if fault == "loses the mark at a stop" {
				_ = s.EndCopy(ctx)
			}
			if r, _ := s.(*copyFault).Memory.Contents(ctx); fault == "counts the version from the open" {
				s.(*copyFault).base, _ = strconv.Atoi(r.Version)
			}
			s.(*copyFault).Revoke()
			return s
		},
	}
}

func TestMemoryCopy(t *testing.T) {
	RunCopy(t, CopyOptions{New: func(testing.TB) host.CopyStore { return &host.Memory{} }})
}

// A store with no fault passes each test. For each test, a store with one planted fault fails that test.
func TestPlantedCopyFaults(t *testing.T) {
	RunCopy(t, copyOptions(""))
	defer func(limit time.Duration) { waitLimit = limit }(waitLimit)
	waitLimit = 200 * time.Millisecond // For the fault of CopyWaitEnds.
	faults := map[string]string{
		"CopyContents":      "loses an unknown kind",
		"CopyNotEmpty":      "takes a full store",
		"CopyMark":          "reads a record during a copy",
		"CopyVersion":       "one version",
		"CopyExclusive":     "no lock while do runs",
		"CopyConsistent":    "reads in two parts",
		"CopyContinues":     "loses the IDs",
		"CopyEndedContext":  "no check of the context in Contents",
		"CopyWaitEnds":      "waits after the end of the context",
		"CopyReopen":        "loses the mark at a stop",
		"CopyVersionReopen": "counts the version from the open",
	}
	if len(faults) != len(copyChecks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(copyChecks))
	}
	lost := check{name: "CopyMark", run: func(t testing.TB, _ Options) { copyMark(t, copyOptions("loses the effects at the end")) }}
	if !fails(t, lost, Options{}) {
		t.Error("CopyMark: a store that loses records in EndCopy passes the test")
	}
	for _, method := range []string{"BeginCopy", "EndCopy", "IfVersion"} {
		run := check{name: "CopyEndedContext", run: func(t testing.TB, _ Options) {
			copyEndedContext(t, copyOptions("no check of the context in "+method))
		}}
		if !fails(t, run, Options{}) {
			t.Errorf("CopyEndedContext: a store with no check of the context in %s passes the test", method)
		}
	}
	for _, c := range copyChecks {
		run := check{name: c.name, run: func(t testing.TB, _ Options) { c.run(t, copyOptions(faults[c.name])) }}
		if faults[c.name] == "" || !fails(t, run, Options{}) {
			t.Errorf("%s: the store with the fault %q passes the test", c.name, faults[c.name])
		}
	}
}
