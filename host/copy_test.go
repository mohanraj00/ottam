package host

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// memberStore gives a store with 4 events, 3 committed passes with keys, 2 effect records and 1 delivery request.
// The process stopped after it wrote sent for the delivery e3-1, so that effect has no result.
func memberStore(t *testing.T) (*Memory, Config, *string) {
	now, told := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), ""
	store := &disk{Memory: &Memory{}}
	c := reminder(t, store, &now, &told)
	h := start(t, c)
	submit(t, h, form, "queued")
	if err := h.Run(); err != nil {
		t.Fatal(err)
	}
	submit(t, h, action, "queued")
	submit(t, h, strings.Replace(form, "form-1", "form-2", 1), "queued")
	store.boot(2, true)
	if _, err := h.Step(); !errors.Is(err, errStop) {
		t.Fatalf("the step gave %v", err)
	}
	return store.Memory, c, &told
}

func files(c Config) [][]byte { return [][]byte{c.Declaration, c.Graph, c.Table} }

func records(t *testing.T, s *Memory) Records {
	t.Helper()
	r, err := s.Records()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func reason(err error) string {
	var refusal *CopyRefusal
	if errors.As(err, &refusal) {
		return refusal.Reason
	}
	return fmt.Sprint(err)
}

// B-1, B-2, B-6: the copy has the same bytes, the copy does no effect, and the target continues.
func TestCopy(t *testing.T) {
	source, c, told := memberStore(t)
	before, target := records(t, source), &Memory{}
	got, err := Copy(source, target, files(c))
	want := Copied{Events: 4, Passes: 3, Effects: 2, Deliveries: 1, Keys: 3, StateDigest: fmt.Sprintf("sha256:%x", sha256.Sum256(before.State))}
	if err != nil || got != want {
		t.Fatalf("the copy gave %+v, %v, want %+v", got, err, want)
	}
	after := records(t, target)
	after.Version = before.Version
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(before, records(t, source)) || *told != "" {
		t.Fatalf("the records of the target or of the source changed, and the script got %q", *told)
	}
	if effects := string(before.State); strings.Count(effects, `"state":"sent"`) != 1 {
		t.Fatalf("the state is %s, want one effect that is sent", effects)
	}
	c.Store = target
	h := start(t, c)
	submit(t, h, action, "duplicate")
	if err := h.Run(); err != nil {
		t.Fatal(err)
	}
	replay, err := h.Replay()
	if passes, _ := target.Passes(); err != nil || *told != "unknown" || len(target.Deliveries()) != 1 ||
		strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || len(passes) != 5 {
		t.Errorf("after the copy, the script got %q, the store has %d deliveries, and the replay gave %s, %v", *told, len(target.Deliveries()), replay.JSON(), err)
	}
}

func TestCopyOfEmptyStore(t *testing.T) {
	target := &Memory{}
	for name, source := range map[string]*Memory{"a different store": {}, "the same store": target} {
		if _, err := Copy(source, target, nil); reason(err) != "source-empty" {
			t.Fatalf("%s: the copy gave %v", name, err)
		}
	}
	if queued, err := target.Enqueue("e", func(int) ([]byte, error) { return []byte("{}"), nil }); !queued || err != nil {
		t.Errorf("the target gave %v, %v", queued, err)
	}
}

// fault is a store with a fault at one point of the copy.
type fault struct {
	*Memory
	begin func()         // After the mark and the records. The process then stops.
	read  func(*Records) // A change of the records that the host reads.
}

func (f *fault) BeginCopy(r Records) (bool, error) {
	empty, err := f.Memory.BeginCopy(r)
	if f.begin != nil {
		return empty, errStop
	}
	return empty, err
}

func (f *fault) Records() (Records, error) {
	r, err := f.Memory.Records()
	if f.read != nil {
		f.read(&r)
	}
	return r, err
}

// B-5: each check gives its reason code, and a target with a refusal of a later step stays incomplete.
func TestCopyRefusals(t *testing.T) {
	one := func(id string) func(int) ([]byte, error) {
		return func(int) ([]byte, error) { return []byte(`{"id":"` + id + `"}`), nil }
	}
	flip := func(b []byte) { b[len(b)/2] ^= 1 }
	for name, item := range map[string]struct {
		want   string
		before func(source, target *Memory, c *Config)
		during func(source *Memory, r *Records)
	}{
		"an event in the target":   {want: "target-not-empty", before: func(_, target *Memory, _ *Config) { _, _ = target.Enqueue("x", one("x")) }},
		"a new event":              {want: "source-changed", during: func(source *Memory, _ *Records) { _, _ = source.Enqueue("x", one("x")) }},
		"a write of sent":          {want: "source-changed", during: func(source *Memory, _ *Records) { _ = source.WriteSent(source.state, nil) }},
		"a byte of an event":       {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Events[1].Bytes) }},
		"a byte of the last event": {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Events[3].Bytes) }},
		"the ID of an event":       {want: "copy-different", during: func(_ *Memory, r *Records) { r.Events[0].ID = "x" }},
		"a byte of a pass record":  {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Passes[2]) }},
		"a byte of an old effect":  {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Effects[0]) }},
		"a byte of a delivery":     {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Deliveries[0]) }},
		"a byte of the state":      {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.State) }},
		"a byte of a key":          {want: "copy-different", during: func(_ *Memory, r *Records) { flip(r.Keys[1].Key) }},
		"the place of a key":       {want: "copy-different", during: func(_ *Memory, r *Records) { r.Keys[1].Sequence++ }},
		"a lost first key":         {want: "replay-refused", before: func(source, _ *Memory, _ *Config) { source.keys = source.keys[1:] }},
		"a lost middle key":        {want: "replay-refused", before: func(source, _ *Memory, _ *Config) { source.keys = append(source.keys[:1], source.keys[2]) }},
		"lost keys":                {want: "replay-refused", before: func(source, _ *Memory, _ *Config) { source.keys = nil }},
		"a lost event":             {want: "source-invalid", before: func(source, _ *Memory, _ *Config) { source.events = source.events[:2] }},
		"a state of an earlier pass": {want: "source-invalid", before: func(source, _ *Memory, _ *Config) {
			source.state = []byte(strings.Replace(string(source.state), `"sequence":"3"`, `"sequence":"2"`, 1))
		}},
		"a lost state": {want: "source-invalid", before: func(source, _ *Memory, _ *Config) { source.state = nil }},
		"a changed event of a pass": {want: "replay-not-equal", before: func(source, _ *Memory, _ *Config) {
			source.events[0] = []byte(strings.Replace(string(source.events[0]), "North", "South", 1))
		}},
		"a lost file": {want: "replay-not-equal", before: func(_, _ *Memory, c *Config) { c.Table = nil }},
	} {
		source, c, _ := memberStore(t)
		target := &Memory{}
		if item.before != nil {
			item.before(source, target, &c)
		}
		to := &fault{Memory: target}
		if item.during != nil {
			to.read = func(r *Records) { item.during(source, r) }
		}
		_, err := Copy(source, to, files(c))
		if reason(err) != item.want {
			t.Errorf("%s: the copy gave %v, want %s", name, err, item.want)
		}
		early := item.want == "target-not-empty" || item.want == "source-invalid"
		if copying, _ := target.Copying(); copying == early {
			t.Errorf("%s: the mark of the target is %v", name, copying)
		}
		if item.want == "target-not-empty" && len(records(t, target).Events) != 1 {
			t.Errorf("%s: the copy changed the target", name)
		}
	}
	source, c, _ := memberStore(t)
	before := records(t, source)
	if _, err := Copy(source, source, files(c)); reason(err) != "target-not-empty" || !reflect.DeepEqual(before, records(t, source)) {
		t.Errorf("the copy to the same store gave %v, or it changed the store", err)
	}
}

// B-4: after a stop during the copy, no host starts with the target, and no method of Store reads it.
func TestStopDuringCopy(t *testing.T) {
	source, c, _ := memberStore(t)
	target := &Memory{}
	if _, err := Copy(source, &fault{Memory: target, begin: func() {}}, files(c)); !errors.Is(err, errStop) {
		t.Fatalf("the copy gave %v", err)
	}
	stopped := c
	stopped.Store = target
	if _, err := Start(stopped); reason(err) != "copy-incomplete" {
		t.Errorf("the start gave %v", err)
	}
	for name, stores := range map[string][2]CopyStore{"target": {source, target}, "source": {target, &Memory{}}} {
		if _, err := Copy(stores[0], stores[1], files(c)); reason(err) != "copy-incomplete" {
			t.Errorf("a copy with the store as the %s gave %v", name, err)
		}
	}
	if _, err := Copy(source, &Memory{}, files(c)); err != nil {
		t.Errorf("a second copy to a new store gave %v", err)
	}
}
