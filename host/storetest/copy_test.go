package storetest

import (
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

func (c *copyFault) Records() (host.Records, error) {
	r, err := c.Memory.Records()
	switch c.fault {
	case "loses the effects":
		r.Effects = nil
	case "one version":
		r.Version = "1"
	case "counts the version from the open":
		n, _ := strconv.Atoi(r.Version)
		r.Version = strconv.Itoa(n - c.base)
	case "loses the effects at the end":
		if c.ended {
			r.Effects = nil
		}
	case "reads in two parts":
		// The state comes from a second read, after a commit between the two reads.
		for range 50 {
			later, _ := c.Memory.Records()
			if later.Version != r.Version {
				r.State = later.State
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

func (c *copyFault) Commit(t host.Transition) error {
	if c.fault == "reads in two parts" {
		time.Sleep(time.Millisecond) // Each read of the test then has a commit after it.
	}
	return c.Memory.Commit(t)
}

func (c *copyFault) EndCopy() error {
	c.ended = true
	return c.Memory.EndCopy()
}

func (c *copyFault) BeginCopy(r host.Records) (bool, error) {
	if c.fault == "takes a full store" {
		if now, _ := c.Memory.Records(); len(now.Events) > 0 {
			*c.Memory = host.Memory{}
		}
	}
	if c.fault == "loses the IDs" {
		for i := range r.Events {
			r.Events[i].ID = ""
		}
	}
	return c.Memory.BeginCopy(r)
}

func (c *copyFault) State() ([]byte, error) {
	if copying, _ := c.Memory.Copying(); copying && c.fault == "reads the state during a copy" {
		return nil, nil
	}
	return c.Memory.State()
}

func copyOptions(fault string) CopyOptions {
	return CopyOptions{
		New: func(testing.TB) host.CopyStore { return &copyFault{Memory: &host.Memory{}, fault: fault} },
		Reopen: func(t testing.TB, s host.CopyStore) host.CopyStore {
			if fault == "loses the mark at a stop" {
				_ = s.EndCopy()
			}
			if r, _ := s.(*copyFault).Memory.Records(); fault == "counts the version from the open" {
				s.(*copyFault).base, _ = strconv.Atoi(r.Version)
			}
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
		"CopyRecords":       "loses the effects",
		"CopyNotEmpty":      "takes a full store",
		"CopyMark":          "reads the state during a copy",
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
