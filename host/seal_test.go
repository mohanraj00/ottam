package host

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// sealKey is a synthetic key of these tests.
var sealKey = []byte("0123456789abcdefghijklmnopqrstuv")

// withSeal gives the configuration with the seal of these tests. It keeps the place of the mark of an earlier seal.
func withSeal(c Config, store Store) Config {
	var place MarkPlace = &MemoryMark{}
	if c.Seal != nil {
		place = c.Seal.Mark
	}
	c.Store, c.Seal = store, &Seal{Store: "desk-member-1", Key: bytes.Clone(sealKey), Mark: place}
	return c
}

// code gives the operation and the reason of a refusal.
func code(err error) string {
	var refusal *Refusal
	if errors.As(err, &refusal) {
		return refusal.Operation + " " + refusal.Result.Reason + " " + refusal.Result.Input
	}
	if err == nil {
		return "no error"
	}
	return err.Error()
}

const storeChanged = "check-seal store-changed content"

// sealedDesk gives a store with a seal: a delivery, a withdrawal, a pass after it and an event that waits. told counts the
// calls of the application.
func sealedDesk(t *testing.T) (*Memory, Config, *int) {
	t.Helper()
	now, told, calls, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), "", 0, &Memory{}
	c := withSeal(reminder(t, store, &now, &told), store)
	decide := c.Decide
	c.Decide = func(input []byte) []byte { calls++; return decide(input) }
	h := start(t, c)
	run := func() {
		t.Helper()
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	submit(t, h, form, "queued")
	run()
	submit(t, h, action, "queued")
	run()
	submit(t, h, book("form-2", "Maps", "4"), "queued")
	run()
	withdraw(t, h, "w1", "reservation.title", "queued")
	run()
	submit(t, h, action2, "queued")
	run()
	if err := h.Release(ctx); err != nil {
		t.Fatal(err)
	}
	submit(t, h, book("form-3", "Atlas", "5"), "queued")
	calls = 0
	return store, c, &calls
}

var action2 = strings.Replace(action, "act-1", "act-2", 1)

// again gives a second store with the same content.
func again(t *testing.T, c Contents) *Memory {
	t.Helper()
	s := &Memory{}
	if ok, err := s.BeginCopy(ctx, c); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := s.EndCopy(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

// SL-7 to SL-9: the loop with a seal does each kind of write, the replay and the copy. Each tag is correct after it, and no part
// of the store has the key.
func TestSealedLoop(t *testing.T) {
	store, c, _ := sealedDesk(t)
	before := contents(t, store)
	for _, kind := range []Kind{KindEvent, KindPass, KindKey, KindState, KindEffect, KindDelivery, KindStart} {
		if len(kindsOf(before.Records, kind)) == 0 {
			t.Errorf("the store has no record of the kind %s", kind)
		}
	}
	h := start(t, c)
	step(t, h)
	if r, err := h.Replay(ctx); err != nil || r.Status != "ok" || bytes.Contains(r.JSON(), []byte("different")) {
		t.Errorf("the replay gave %s, %v", r.JSON(), err)
	}
	if _, err := h.State(ctx); err != nil {
		t.Error(err)
	}
	// The event of a withdrawal is not in the store after its pass, and this is not a change.
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	withdraw(t, h, "w2", "loan.fine", "queued")
	step(t, h)
	if _, found, err := h.c.Store.Get(ctx, Ref{KindEvent, contents(t, store).Progress.Passes, 1}); found || err != nil {
		t.Errorf("the read of the event of a withdrawal gave %v, %v", found, err)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.Release(ctx); err != nil {
		t.Fatal(err)
	}
	c2 := contents(t, store)
	all := [][]byte{[]byte(c2.Tags.Progress)}
	for _, r := range c2.Records {
		all = append(all, r.Bytes)
	}
	for _, text := range []string{string(sealKey), hex.EncodeToString(sealKey), base64.StdEncoding.EncodeToString(sealKey)} {
		if bytes.Contains(bytes.Join(all, nil), []byte(text)) {
			t.Error("the store has the seal key")
		}
	}
	// SL-10: a copy keeps the tags, and a host with the same seal continues with it.
	target := &Memory{}
	if _, err := Copy(ctx, store, target, files(c)); err != nil {
		t.Fatal(err)
	}
	h = start(t, withSeal(c, target))
	submit(t, h, book("form-9", "Maps", "4"), "queued")
	step(t, h)
}

// SL-9, SL-10: for each kind of record, someone changes, removes, adds or moves a part. The next host finds it before a pass and
// before a call. The store does not change, the role is free, and the host gives the same refusal again.
func TestChangedStore(t *testing.T) {
	store, c, calls := sealedDesk(t)
	good := contents(t, store)
	type change struct {
		name string
		do   func(c *Contents)
	}
	changes := []change{}
	add := func(name string, do func(c *Contents)) { changes = append(changes, change{name, do}) }
	first := func(c *Contents, kind Kind) int {
		return slices.IndexFunc(c.Records, func(r Record) bool { return r.Kind == kind })
	}
	for _, kind := range []Kind{KindEvent, KindPass, KindKey, KindState, KindEffect, KindDelivery, KindStart} {
		add("changed "+string(kind), func(c *Contents) { c.Records[first(c, kind)].Bytes[3] ^= 1 })
		add("removed "+string(kind), func(c *Contents) {
			i := first(c, kind)
			delete(c.Tags.Records, c.Records[i].Ref)
			c.Records = slices.Delete(c.Records, i, i+1)
		})
		add("removed and counted "+string(kind), func(c *Contents) {
			i := first(c, kind)
			delete(c.Tags.Records, c.Records[i].Ref)
			c.Records, c.Tags.Count = slices.Delete(c.Records, i, i+1), c.Tags.Count-1
		})
		add("added "+string(kind), func(c *Contents) {
			r := c.Records[first(c, kind)]
			tag := c.Tags.Records[r.Ref]
			r.Number = 7
			c.Records, c.Tags.Records[r.Ref] = append(c.Records, r), tag
		})
		add("no tag of "+string(kind), func(c *Contents) { delete(c.Tags.Records, c.Records[first(c, kind)].Ref) })
	}
	add("exchanged events", func(c *Contents) {
		at := []int{}
		for i, r := range c.Records {
			if r.Kind == KindEvent {
				at = append(at, i)
			}
		}
		a, b := &c.Records[at[0]], &c.Records[at[1]]
		a.Bytes, b.Bytes = b.Bytes, a.Bytes
		c.Tags.Records[a.Ref], c.Tags.Records[b.Ref] = c.Tags.Records[b.Ref], c.Tags.Records[a.Ref]
	})
	add("unknown kind", func(c *Contents) { c.Records = append(c.Records, Record{Ref{"note", 1, 1}, []byte("note")}) })
	add("changed ID", func(c *Contents) { c.IDs[0] = "form-7" })
	add("removed tag of an ID", func(c *Contents) { c.Tags.IDs = c.Tags.IDs[1:] })
	add("queue", func(c *Contents) { c.Progress.Queue-- })
	add("effects", func(c *Contents) { c.Progress.Effects++ })
	add("sent", func(c *Contents) { c.Progress.Sent++ })
	add("no tags", func(c *Contents) { c.Tags = nil })
	for _, one := range changes {
		bad := contents(t, again(t, good))
		one.do(&bad)
		changed := again(t, bad)
		before, n := contents(t, changed), *calls
		h, err := Start(ctx, withSeal(c, changed))
		if err == nil {
			_, err = h.Step(ctx)
			if _, later := h.Submit(ctx, []byte(book("form-8", "Maps", "4"))); code(later) != storeChanged {
				t.Errorf("%s: a later event gave %s", one.name, code(later))
			}
			if _, later := h.State(ctx); code(later) != storeChanged {
				t.Errorf("%s: a later read gave %s", one.name, code(later))
			}
			if later := h.Run(ctx); code(later) != storeChanged {
				t.Errorf("%s: a later run gave %s", one.name, code(later))
			}
		}
		if code(err) != storeChanged {
			t.Errorf("%s: the host gave %s, want %s", one.name, code(err), storeChanged)
		}
		if *calls != n {
			t.Errorf("%s: the host called the application", one.name)
		}
		if !reflect.DeepEqual(contents(t, changed), before) {
			t.Errorf("%s: the host changed the store", one.name)
		}
		if changed.writer != nil {
			t.Errorf("%s: the role is not free", one.name)
		}
	}
	h := start(t, withSeal(c, again(t, good)))
	step(t, h)
}

// SL-9: a host with the role checks each part again when it reads it, before the next pass and before the next write.
func TestChangeWhileTheHostHasTheRole(t *testing.T) {
	store, c, calls := sealedDesk(t)
	good := contents(t, store)
	at := good.Progress
	for name, one := range map[string]struct {
		change func(m *Memory)
		do     func(h *Host) error
	}{
		"the state": {func(m *Memory) { m.records[KindState][Ref{KindState, at.Passes, 1}][5] ^= 1 }, nil},
		"no state":  {func(m *Memory) { delete(m.records[KindState], Ref{KindState, at.Passes, 1}) }, nil},
		"two states": {func(m *Memory) {
			m.write(Record{Ref{KindState, 1, 1}, []byte("{}")})
		}, nil},
		"the state of an earlier commit with its correct tag": {func(m *Memory) {
			delete(m.records[KindState], Ref{KindState, at.Passes, 1})
			m.put(tagger{*c.Seal}, Record{Ref{KindState, at.Passes - 1, 1}, []byte("{}")})
		}, nil},
		"an event after the loss of each tag": {func(m *Memory) { m.tags = nil }, func(h *Host) error {
			_, err := h.Submit(ctx, []byte(book("form-8", "Maps", "4")))
			return err
		}},
		"the event":    {func(m *Memory) { m.records[KindEvent][Ref{KindEvent, at.Queue, 1}][5] ^= 1 }, nil},
		"no event":     {func(m *Memory) { delete(m.records[KindEvent], Ref{KindEvent, at.Queue, 1}) }, nil},
		"the progress": {func(m *Memory) { m.progress.Sent-- }, nil},
		"an event after a change of the progress": {func(m *Memory) { m.progress.Queue++ }, func(h *Host) error {
			_, err := h.Submit(ctx, []byte(book("form-8", "Maps", "4")))
			return err
		}},
		"the event of the last pass": {func(m *Memory) { delete(m.records[KindEvent], Ref{KindEvent, at.Passes, 1}) }, func(h *Host) error {
			_, _, err := h.Reply(ctx)
			return err
		}},
		"an earlier pass before a replay": {func(m *Memory) { m.records[KindPass][Ref{KindPass, at.Passes, 1}][5] ^= 1 }, func(h *Host) error {
			_, err := h.Replay(ctx)
			return err
		}},
	} {
		m := again(t, good)
		h := start(t, withSeal(c, m))
		if err := h.take(ctx); err != nil {
			t.Fatal(err)
		}
		one.change(m)
		before, n := contents(t, m), *calls
		do := one.do
		if do == nil {
			do = func(h *Host) error { _, err := h.Step(ctx); return err }
		}
		if err := do(h); code(err) != storeChanged {
			t.Errorf("%s: the host gave %s", name, code(err))
		}
		if _, err := h.Step(ctx); code(err) != storeChanged {
			t.Errorf("%s: a later step gave %s", name, code(err))
		}
		if *calls != n || !reflect.DeepEqual(contents(t, m), before) {
			t.Errorf("%s: the host called the application or changed the store", name)
		}
		if err := h.Release(ctx); err != nil || m.writer != nil {
			t.Errorf("%s: the return of the role gave %v", name, err)
		}
	}
}

// storeOnly is a store that cannot keep tags.
type storeOnly struct{ Store }

// noTagRead is a store with an error in the read of the tags. Its other reads operate.
type noTagRead struct{ *Memory }

var errTagRead = errors.New("a fault of the read of the tags")

func (noTagRead) Sealed(context.Context, ...Kind) (Contents, error) { return Contents{}, errTagRead }

// SL-7: the start refuses a seal that is not correct, a store that cannot keep it, and a store whose tags do not agree with it.
func TestStartWithSeal(t *testing.T) {
	store, c, _ := sealedDesk(t)
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	plain := &Memory{}
	h := start(t, desk(t, plain, &now))
	submit(t, h, form, "queued")
	for name, one := range map[string]struct {
		change func(c *Config)
		want   string
	}{
		"a name that is not an ID":        {func(c *Config) { c.Seal.Store = "Desk 1" }, "seal invalid-seal-input store"},
		"a short key":                     {func(c *Config) { c.Seal.Key = c.Seal.Key[:31] }, "seal invalid-key key"},
		"a different key":                 {func(c *Config) { c.Seal.Key[0] ^= 1 }, storeChanged},
		"the store of a second person":    {func(c *Config) { c.Seal.Store = "desk-member-2" }, storeChanged},
		"a store from before the seal":    {func(c *Config) { c.Store = plain }, storeChanged},
		"no seal":                         {func(c *Config) { c.Seal = nil }, ErrSealed.Error()},
		"no seal and no read of the tags": {func(c *Config) { c.Store, c.Seal = noTagRead{store}, nil }, errTagRead.Error()},
		"a seal and no read of the tags":  {func(c *Config) { c.Store = noTagRead{store} }, errTagRead.Error()},
		"a store with no tags":            {func(c *Config) { c.Store = storeOnly{&Memory{}} }, "ottam: the store cannot keep the tags of a seal"},
		"the correct seal":                {func(*Config) {}, "no error"},
		"a new store":                     {func(c *Config) { c.Store, c.Seal.Mark = &Memory{}, &MemoryMark{} }, "no error"},
		"no place for the mark":           {func(c *Config) { c.Seal.Mark = nil }, "ottam: a seal needs a place for the mark"},
		"no seal and no tags":             {func(c *Config) { c.Store, c.Seal = storeOnly{&Memory{}}, nil }, "no error"},
	} {
		in := withSeal(c, store)
		one.change(&in)
		if _, err := Start(ctx, in); code(err) != one.want {
			t.Errorf("%s: the start gave %s, want %s", name, code(err), one.want)
		}
	}
	// The host keeps its own copy of the key.
	in := withSeal(c, store)
	h = start(t, in)
	clear(in.Seal.Key)
	step(t, h)
	if err := h.Release(ctx); err != nil {
		t.Fatal(err)
	}
	// A host that started with no seal on a new store cannot write after the first event with a seal.
	shared := &Memory{}
	open := start(t, desk(t, shared, &now))
	c.Seal = nil
	submit(t, start(t, withSeal(c, shared)), form, "queued")
	if _, err := open.Submit(ctx, []byte(book("form-8", "Maps", "4"))); !errors.Is(err, ErrSealed) {
		t.Errorf("a write with no seal gave %v", err)
	}
}

// loses is a target of a copy that changes the tags.
type loses struct {
	*Memory
	change func(c *Contents)
}

func (l loses) BeginCopy(ctx context.Context, c Contents) (bool, error) {
	c.Tags = c.Tags.clone()
	l.change(&c)
	return l.Memory.BeginCopy(ctx, c)
}

// SL-10: a target that does not keep the tags does not become complete.
func TestCopyLosesTheTags(t *testing.T) {
	store, c, _ := sealedDesk(t)
	for name, change := range map[string]func(c *Contents){
		"each tag":                  func(c *Contents) { c.Tags = nil },
		"the tag of a record":       func(c *Contents) { delete(c.Tags.Records, c.Records[0].Ref) },
		"the tag of an ID":          func(c *Contents) { c.Tags.IDs[0] = "" },
		"the tag of the progress":   func(c *Contents) { c.Tags.Progress = "" },
		"the number of the records": func(c *Contents) { c.Tags.Count++ },
	} {
		if _, err := Copy(ctx, store, loses{&Memory{}, change}, files(c)); reason(err) != "copy-different" {
			t.Errorf("%s: the copy gave %v, want copy-different", name, err)
		}
	}
}
