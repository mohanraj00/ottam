package host

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/core"
)

// memberStore gives a store with 4 events, 3 committed passes with keys, 2 effect records and 1 delivery request.
// The process stopped after it wrote sent for the delivery e3-1, so that effect has no result.
func memberStore(t *testing.T) (*Memory, Config, *string) {
	now, told := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), ""
	store := &disk{Memory: &Memory{}}
	c := reminder(t, store, &now, &told)
	h := start(t, c)
	submit(t, h, form, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	submit(t, h, action, "queued")
	submit(t, h, strings.Replace(form, "form-1", "form-2", 1), "queued")
	store.arm(2, true)
	if _, err := h.Step(ctx); !errors.Is(err, errStop) {
		t.Fatalf("the step gave %v", err)
	}
	store.Revoke() // The process stopped, so its role ended.
	return store.Memory, c, &told
}

func files(c Config) [][]byte { return [][]byte{c.Declaration, c.Graph, c.Table} }

func contents(t *testing.T, s *Memory) Contents {
	t.Helper()
	c, err := s.Contents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func reason(err error) string {
	var refusal *CopyRefusal
	if errors.As(err, &refusal) {
		return refusal.Reason
	}
	return fmt.Sprint(err)
}

// B-1, B-2, B-6: the copy has the same bytes, also of a kind that the host does not know. The copy does no effect, and the target continues.
func TestCopy(t *testing.T) {
	source, c, told := memberStore(t)
	source.write(Record{Ref{"note", 2, 1}, []byte("a note")})
	before, target := contents(t, source), &Memory{}
	got, err := Copy(ctx, source, target, files(c))
	want := Copied{KindEvent: 4, KindPass: 3, KindKey: 3, KindState: 1, KindEffect: 2, KindDelivery: 1, "note": 1}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the copy gave %+v, %v, want %+v", got, err, want)
	}
	after := contents(t, target)
	after.Version = before.Version
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(before, contents(t, source)) || *told != "" {
		t.Fatalf("the records of the target or of the source changed, and the script got %q", *told)
	}
	if before.Progress.Sent != 1 {
		t.Fatalf("the store has %d effects that are sent, want 1", before.Progress.Sent)
	}
	c.Store = target
	h := start(t, c)
	submit(t, h, action, "duplicate")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	replay, err := h.Replay(ctx)
	if passes, _ := target.Passes(); err != nil || *told != "unknown" || len(target.Deliveries()) != 1 ||
		strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || len(passes) != 5 {
		t.Errorf("after the copy, the script got %q, the store has %d deliveries, and the replay gave %s, %v", *told, len(target.Deliveries()), replay.JSON(), err)
	}
}

func TestCopyOfEmptyStore(t *testing.T) {
	target := &Memory{}
	if _, err := Copy(ctx, &Memory{}, target, nil); reason(err) != "source-empty" {
		t.Fatalf("the copy gave %v", err)
	}
	if _, err := Copy(ctx, target, target, nil); reason(err) != "store-busy" {
		t.Fatalf("the copy to the same store gave %v", err)
	}
	if queued, err := target.Enqueue(ctx, "e", func(int) ([]byte, error) { return []byte("{}"), nil }); !queued || err != nil {
		t.Errorf("the target gave %v, %v", queued, err)
	}
}

// fault is a store with a fault at one point of the copy.
type fault struct {
	*Memory
	begin func()          // After the mark and the content. The process then stops.
	read  func(*Contents) // A change of the content that the host reads.
}

func (f *fault) BeginCopy(ctx context.Context, c Contents) (bool, error) {
	empty, err := f.Memory.BeginCopy(ctx, c)
	if f.begin != nil {
		return empty, errStop
	}
	return empty, err
}

func (f *fault) Contents(ctx context.Context) (Contents, error) {
	c, err := f.Memory.Contents(ctx)
	if f.read != nil {
		f.read(&c)
	}
	return c, err
}

// nextPass does the pass 4 of memberStore as a new writer does it, after the role of the copy ended.
func nextPass(source *Memory) {
	source.Revoke()
	writer, _ := source.Acquire(ctx)
	_ = writer.Commit(ctx, transition(4, core.Result{State: []byte(`{"sequence":"4"}`), Record: []byte("{}")}, make([]byte, 32)))
}

// If the role of the source ended during the copy, the copy gives an error, also when no record changed.
func TestCopyWithLostRole(t *testing.T) {
	source, c, _ := memberStore(t)
	to := &fault{Memory: &Memory{}, read: func(*Contents) { source.Revoke() }}
	if got, err := Copy(ctx, source, to, files(c)); !errors.Is(err, ErrWriterLost) || got != nil {
		t.Errorf("the copy gave %+v, %v", got, err)
	}
}

// B-5: each check gives its reason code, and a target with a refusal of a later step stays incomplete.
func TestCopyRefusals(t *testing.T) {
	one := func(id string) func(int) ([]byte, error) {
		return func(int) ([]byte, error) { return []byte(`{"id":"` + id + `"}`), nil }
	}
	// change changes one record of the target that the host reads.
	change := func(ref Ref, do func(*Record)) func(*Memory, *Contents) {
		return func(_ *Memory, c *Contents) {
			do(&c.Records[slices.IndexFunc(c.Records, func(r Record) bool { return r.Ref == ref })])
		}
	}
	flip := func(r *Record) { r.Bytes[len(r.Bytes)/2] ^= 1 }
	next := func(r *Record) { r.Sequence += 9 }
	// lose removes records of the source.
	lose := func(kind Kind, sequences ...int) func(source, target *Memory, c *Config) {
		return func(source, _ *Memory, _ *Config) {
			for _, sequence := range sequences {
				delete(source.records[kind], Ref{kind, sequence, 1})
			}
		}
	}
	edit := func(ref Ref, old, new string) func(source, target *Memory, c *Config) {
		return func(source, _ *Memory, _ *Config) {
			data := source.records[ref.Kind][ref]
			source.records[ref.Kind][ref] = bytes.Replace(data, []byte(old), []byte(new), 1)
		}
	}
	for name, item := range map[string]struct {
		want   string
		before func(source, target *Memory, c *Config)
		during func(source *Memory, c *Contents)
	}{
		"an event in the target":         {want: "target-not-empty", before: func(_, target *Memory, _ *Config) { _, _ = target.Enqueue(ctx, "x", one("x")) }},
		"a new event":                    {want: "source-changed", during: func(source *Memory, _ *Contents) { _, _ = source.Enqueue(ctx, "x", one("x")) }},
		"a pass of a new writer":         {want: "source-changed", during: func(source *Memory, _ *Contents) { nextPass(source) }},
		"the number of sent":             {want: "copy-different", during: func(_ *Memory, c *Contents) { c.Progress.Sent-- }},
		"the ID of an event":             {want: "copy-different", during: func(_ *Memory, c *Contents) { c.IDs[0] = "x" }},
		"a record less":                  {want: "copy-different", during: func(_ *Memory, c *Contents) { c.Records = c.Records[1:] }},
		"a record two times":             {want: "copy-different", during: func(_ *Memory, c *Contents) { c.Records[0] = c.Records[1] }},
		"a byte of an event":             {want: "copy-different", during: change(Ref{KindEvent, 2, 1}, flip)},
		"a byte of the last event":       {want: "copy-different", during: change(Ref{KindEvent, 4, 1}, flip)},
		"a byte of a pass record":        {want: "copy-different", during: change(Ref{KindPass, 3, 1}, flip)},
		"a byte of an old effect":        {want: "copy-different", during: change(Ref{KindEffect, 1, 1}, flip)},
		"the pass of an effect":          {want: "copy-different", during: change(Ref{KindEffect, 1, 1}, next)},
		"a byte of a delivery":           {want: "copy-different", during: change(Ref{KindDelivery, 3, 1}, flip)},
		"a byte of the state":            {want: "copy-different", during: change(Ref{KindState, 3, 1}, flip)},
		"a byte of a key":                {want: "copy-different", during: change(Ref{KindKey, 2, 1}, flip)},
		"the place of a key":             {want: "copy-different", during: change(Ref{KindKey, 2, 1}, next)},
		"a lost first key":               {want: "replay-refused", before: lose(KindKey, 1)},
		"a lost middle key":              {want: "replay-refused", before: lose(KindKey, 2)},
		"lost keys":                      {want: "replay-refused", before: lose(KindKey, 1, 2, 3)},
		"a lost event":                   {want: "source-invalid", before: lose(KindEvent, 3)},
		"a lost pass record":             {want: "source-invalid", before: lose(KindPass, 3)},
		"a lost state":                   {want: "source-invalid", before: lose(KindState, 3)},
		"a state of an earlier pass":     {want: "source-invalid", before: edit(Ref{KindState, 3, 1}, `"sequence":"3"`, `"sequence":"2"`)},
		"too many effects that are sent": {want: "source-invalid", before: func(source, _ *Memory, _ *Config) { source.progress.Sent++ }},
		"a source with a writer":         {want: "store-busy", before: func(source, _ *Memory, _ *Config) { _, _ = source.Acquire(ctx) }},
		"a target with a writer":         {want: "store-busy", before: func(_, target *Memory, _ *Config) { _, _ = target.Acquire(ctx) }},
		"a changed event of a pass":      {want: "replay-not-equal", before: edit(Ref{KindEvent, 1, 1}, "North", "South")},
		"a lost file":                    {want: "replay-not-equal", before: func(_, _ *Memory, c *Config) { c.Table = nil }},
	} {
		source, c, _ := memberStore(t)
		target := &Memory{}
		if item.before != nil {
			item.before(source, target, &c)
		}
		to := &fault{Memory: target}
		if item.during != nil {
			to.read = func(c *Contents) { item.during(source, c) }
		}
		_, err := Copy(ctx, source, to, files(c))
		if reason(err) != item.want {
			t.Errorf("%s: the copy gave %v, want %s", name, err, item.want)
		}
		early := item.want == "target-not-empty" || item.want == "source-invalid" || item.want == "store-busy"
		if _, _, err := target.Read(ctx); errors.Is(err, ErrCopyIncomplete) == early {
			t.Errorf("%s: the state of the target gave %v", name, err)
		}
		if item.want == "target-not-empty" && contents(t, target).Progress.Queue != 1 {
			t.Errorf("%s: the copy changed the target", name)
		}
	}
	source, c, _ := memberStore(t)
	before := contents(t, source)
	if _, err := Copy(ctx, source, source, files(c)); reason(err) != "store-busy" || !reflect.DeepEqual(before, contents(t, source)) {
		t.Errorf("the copy to the same store gave %v, or it changed the store", err)
	}
}

// B-4: after a stop during the copy, no host starts with the target, and no method of Store reads it.
func TestStopDuringCopy(t *testing.T) {
	source, c, _ := memberStore(t)
	target := &Memory{}
	if _, err := Copy(ctx, source, &fault{Memory: target, begin: func() {}}, files(c)); !errors.Is(err, errStop) {
		t.Fatalf("the copy gave %v", err)
	}
	stopped := c
	stopped.Store = target
	if _, err := Start(ctx, stopped); reason(err) != "copy-incomplete" {
		t.Errorf("the start gave %v", err)
	}
	for name, stores := range map[string][2]CopyStore{"target": {source, target}, "source": {target, &Memory{}}} {
		if _, err := Copy(ctx, stores[0], stores[1], files(c)); reason(err) != "copy-incomplete" {
			t.Errorf("a copy with the store as the %s gave %v", name, err)
		}
	}
	if _, err := Copy(ctx, source, &Memory{}, files(c)); err != nil {
		t.Errorf("a second copy to a new store gave %v", err)
	}
}
