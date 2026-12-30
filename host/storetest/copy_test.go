package storetest

import (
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

func (c *copyFault) Contents() (host.Contents, error) {
	r, err := c.Memory.Contents()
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
			later, _ := c.Memory.Contents()
			if later.Progress.Passes != r.Progress.Passes {
				r.Progress = later.Progress
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	return r, err
}

func (c *copyFault) IfVersion(version string, do func() error) (bool, error) {
	if c.fault == "one version" {
		return true, do()
	}
	if c.fault == "no lock while do runs" {
		if same, err := c.Memory.IfVersion(version, func() error { return nil }); !same || err != nil {
			return same, err
		}
		return true, do()
	}
	return c.Memory.IfVersion(version, do)
}

// slowWriter gives each read of the test a commit after it.
type slowWriter struct{ host.Writer }

func (w slowWriter) Commit(t host.Transition) error {
	time.Sleep(time.Millisecond)
	return w.Writer.Commit(t)
}

func (c *copyFault) Acquire() (host.Writer, error) {
	w, err := c.Memory.Acquire()
	if c.fault == "reads in two parts" && err == nil {
		w = slowWriter{w}
	}
	return w, err
}

func (c *copyFault) EndCopy() error {
	c.ended = true
	return c.Memory.EndCopy()
}

func (c *copyFault) BeginCopy(r host.Contents) (bool, error) {
	if c.fault == "takes a full store" {
		if now, _ := c.Memory.Contents(); now.Progress.Queue > 0 {
			c.Memory = &host.Memory{}
		}
	}
	if c.fault == "loses the IDs" {
		r.IDs = make([]string, len(r.IDs))
	}
	return c.Memory.BeginCopy(r)
}

func (c *copyFault) Get(r host.Ref) ([]byte, bool, error) {
	data, ok, err := c.Memory.Get(r)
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
				_ = s.EndCopy()
			}
			if r, _ := s.(*copyFault).Memory.Contents(); fault == "counts the version from the open" {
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
	faults := map[string]string{
		"CopyContents":      "loses an unknown kind",
		"CopyNotEmpty":      "takes a full store",
		"CopyMark":          "reads a record during a copy",
		"CopyVersion":       "one version",
		"CopyExclusive":     "no lock while do runs",
		"CopyConsistent":    "reads in two parts",
		"CopyContinues":     "loses the IDs",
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
	for _, c := range copyChecks {
		run := check{name: c.name, run: func(t testing.TB, _ Options) { c.run(t, copyOptions(faults[c.name])) }}
		if faults[c.name] == "" || !fails(t, run, Options{}) {
			t.Errorf("%s: the store with the fault %q passes the test", c.name, faults[c.name])
		}
	}
}
