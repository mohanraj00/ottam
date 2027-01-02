package storetest

import (
	"context"
	"slices"
	"testing"

	"github.com/mohanraj00/ottam/host"
)

// sealFaulty is the store in memory with one planted fault of its tags.
type sealFaulty struct {
	*host.Memory
	fault string
}

// lying changes the calls of the tagger for a fault.
type lying struct {
	host.Tagger
	fault string
}

func (l lying) Progress(tag string, before, after host.Counts) (string, error) {
	if l.fault == "counts no record" {
		after.Records = 0
	}
	made, err := l.Tagger.Progress(tag, before, after)
	if l.fault == "writes after a fault of the tag" {
		return made, nil
	}
	return made, err
}

func (s *sealFaulty) Seal(tagger host.Tagger) host.Store {
	if s.fault == "a second role" {
		return (&host.Memory{}).Seal(tagger)
	}
	return s.Memory.Seal(lying{tagger, s.fault})
}

func (s *sealFaulty) Sealed(ctx context.Context, kinds ...host.Kind) (host.Contents, error) {
	if s.fault == "no check of the context" {
		ctx = context.WithoutCancel(ctx)
	}
	c, err := s.Memory.Sealed(ctx, kinds...)
	if s.fault == "loses the tag of a delivery" && c.Tags != nil {
		for ref := range c.Tags.Records {
			if ref.Kind == host.KindDelivery {
				delete(c.Tags.Records, ref)
			}
		}
	}
	if s.fault == "gives each tag for a part" && len(kinds) > 0 {
		all, _ := s.Memory.Sealed(ctx)
		c.Tags = all.Tags
	}
	return c, err
}

// Enqueue with no seal makes its own tag for the fault of SealNeeded.
func (s *sealFaulty) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (bool, error) {
	if s.fault == "takes a write with no seal" {
		return s.Memory.Seal(blind{&marker{}}).Enqueue(ctx, id, make)
	}
	return s.Memory.Enqueue(ctx, id, make)
}

type blind struct{ *marker }

func (blind) Progress(_ string, _, after host.Counts) (string, error) { return progressTag(after), nil }

func (s *sealFaulty) BeginCopy(ctx context.Context, c host.Contents) (bool, error) {
	if s.fault == "a copy with no tags" {
		c.Tags = nil
	}
	return s.Memory.BeginCopy(ctx, c)
}

func sealOptions(fault string) SealOptions {
	return SealOptions{
		New: func(testing.TB) host.SealStore { return &sealFaulty{&host.Memory{}, fault} },
		Reopen: func(t testing.TB, s host.SealStore) host.SealStore {
			f := s.(*sealFaulty)
			f.Revoke()
			if fault == "loses the tags at a stop" {
				c, _ := f.Contents(ctx)
				c.Tags, f.Memory = nil, &host.Memory{}
				begin(t, f, c)
				end(t, f)
			}
			return f
		},
	}
}

// The store in memory also passes each test of Run and of RunCopy with a seal.
func TestMemorySeal(t *testing.T) {
	RunSeal(t, sealOptions(""))
	Run(t, Options{New: func(t testing.TB) host.Store { return (&host.Memory{}).Seal(blind{&marker{}}) }})
}

// A store with no fault passes each test. For each test, a store with one planted fault fails that test.
func TestPlantedSealFaults(t *testing.T) {
	faults := map[string]string{
		"SealTags":         "loses the tag of a delivery",
		"SealCounts":       "counts no record",
		"SealParts":        "gives each tag for a part",
		"SealFault":        "writes after a fault of the tag",
		"SealNeeded":       "takes a write with no seal",
		"SealOneStore":     "a second role",
		"SealEndedContext": "no check of the context",
		"SealReopen":       "loses the tags at a stop",
		"SealCopy":         "a copy with no tags",
	}
	if len(faults) != len(sealChecks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(sealChecks))
	}
	for _, c := range sealChecks {
		run := check{name: c.name, run: func(t testing.TB, _ Options) { c.run(t, sealOptions(faults[c.name])) }}
		if faults[c.name] == "" || !fails(t, run, Options{}) {
			t.Errorf("%s: the store with the fault %q passes the test", c.name, faults[c.name])
		}
	}
	// A store that is not a CopyStore and has no Reopen skips two tests.
	skipped := []string{}
	for _, c := range sealChecks {
		if c.needs(SealOptions{}, struct{ host.SealStore }{}) != "" {
			skipped = append(skipped, c.name)
		}
	}
	if !slices.Equal(skipped, []string{"SealReopen", "SealCopy"}) {
		t.Errorf("the skipped tests are %v", skipped)
	}
}
