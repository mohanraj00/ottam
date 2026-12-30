package storetest

import (
	"testing"

	"github.com/mohanraj00/ottam/host"
)

// copyFault is the store in memory with one planted fault.
type copyFault struct {
	*host.Memory
	fault string
}

func (c *copyFault) Records() (host.Records, error) {
	r, err := c.Memory.Records()
	switch c.fault {
	case "loses the effects":
		r.Effects = nil
	case "one version":
		r.Version = "1"
	}
	return r, err
}

func (c *copyFault) IfVersion(version string, do func() error) (bool, error) {
	if c.fault == "one version" {
		return true, do()
	}
	return c.Memory.IfVersion(version, do)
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
		"CopyRecords":   "loses the effects",
		"CopyNotEmpty":  "takes a full store",
		"CopyMark":      "reads the state during a copy",
		"CopyVersion":   "one version",
		"CopyContinues": "loses the IDs",
		"CopyReopen":    "loses the mark at a stop",
	}
	if len(faults) != len(copyChecks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(copyChecks))
	}
	for _, c := range copyChecks {
		run := check{name: c.name, run: func(t testing.TB, _ Options) { c.run(t, copyOptions(faults[c.name])) }}
		if faults[c.name] == "" || !fails(t, run, Options{}) {
			t.Errorf("%s: the store with the fault %q passes the test", c.name, faults[c.name])
		}
	}
}
