package storetest

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"testing"

	"github.com/mohanraj00/ottam/host"
)

var errFault = errors.New("the transaction failed")

func memory(testing.TB) host.Store { return &host.Memory{} }

// The store in memory passes each contract test. It keeps no data after a stop, and it has one user.
func TestMemory(t *testing.T) {
	Run(t, Options{
		New: memory,
		FailCommit: func(_ testing.TB, s host.Store) {
			m := s.(*host.Memory)
			m.CommitFault = func(host.Transition) error {
				m.CommitFault = nil
				return errFault
			}
		},
		Revoke: func(_ testing.TB, s host.Store) { s.(*host.Memory).Revoke() },
	})
}

// planted is an open store with one planted fault. Its data is in d, which a second planted store can open.
type planted struct {
	d     *data
	user  string
	fault string
	role  *role // Only for the fault that keeps the role in the open store.
}

// data is the content of a small database for two users or more.
type data struct{ users map[string]*rows }

type rows struct {
	ids      []string
	records  []host.Record // In the order of the writes.
	progress host.Progress
	role     *role
	fail     string // The method whose next call fails: "acquire", "commit" or "sent".
}

// role is the role of the writer of a planted store. given is the context of the Acquire that gave it.
type role struct {
	p     *planted
	given context.Context
}

func (p *planted) rows() *rows {
	user := p.user
	if p.fault == "one user" {
		user = "a"
	}
	if p.d.users[user] == nil {
		p.d.users[user] = &rows{}
	}
	return p.d.users[user]
}

// holder gives the place that names the present writer.
func (p *planted) holder() **role {
	if p.fault == "keeps the role in the open store" {
		return &p.role
	}
	return &p.rows().role
}

// ended gives the error of a context that ended (P-19).
func (p *planted) ended(ctx context.Context, method string) error {
	if p.fault == "no check of the context in "+method {
		return nil
	}
	if p.fault == "takes an ended context as a lost role" && ctx.Err() != nil {
		return host.ErrWriterLost
	}
	return ctx.Err()
}

func (p *planted) Acquire(ctx context.Context) (host.Writer, error) {
	if err := p.ended(ctx, "Acquire"); err != nil {
		return nil, err
	}
	if *p.holder() != nil && p.fault != "gives the role two times" {
		return nil, host.ErrWriterBusy
	}
	r := &role{p, ctx}
	*p.holder() = r
	if p.rows().fail == "acquire" {
		p.rows().fail = ""
		if p.fault != "keeps the role of a failed Acquire" {
			*p.holder() = nil
		}
		return nil, errFault
	}
	return r, nil
}

// check does the check of the role in one method.
func (r *role) check(method string) error {
	if r.p.fault == "ends the role with the context of Acquire" && r.given.Err() != nil {
		return host.ErrWriterLost
	}
	if *r.p.holder() != r && r.p.fault != "no check of the role in "+method {
		return host.ErrWriterLost
	}
	return nil
}

func (r *role) Release(ctx context.Context) error {
	if err := r.p.ended(ctx, "Release"); err != nil {
		return err
	}
	if err := r.check("Release"); err != nil {
		return err
	}
	if r.p.fault != "keeps the role after Release" {
		*r.p.holder() = nil
	}
	return nil
}

func (p *planted) keep(b []byte) []byte {
	switch p.fault {
	case "keeps the buffer":
		return b
	case "changes the bytes":
		var v any
		if json.Unmarshal(b, &v) == nil {
			b, _ = json.Marshal(v)
		}
	}
	return bytes.Clone(b)
}

func (p *planted) give(b []byte) []byte {
	if p.fault == "gives its buffer" {
		return b
	}
	return bytes.Clone(b)
}

func (r *role) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (bool, error) {
	if err := r.p.ended(ctx, "Enqueue"); err != nil {
		return false, err
	}
	if err := r.check("Enqueue"); err != nil {
		return false, err
	}
	return r.p.enqueue(id, make)
}

func (p *planted) Enqueue(ctx context.Context, id string, make func(int) ([]byte, error)) (bool, error) {
	if err := p.ended(ctx, "Enqueue"); err != nil {
		return false, err
	}
	if *p.holder() == nil && p.fault == "needs a writer for each event" {
		return false, host.ErrWriterLost
	}
	return p.enqueue(id, make)
}

func (p *planted) enqueue(id string, make func(int) ([]byte, error)) (bool, error) {
	r := p.rows()
	if slices.Contains(r.ids, id) && p.fault != "takes one ID two times" {
		return false, nil
	}
	next := r.progress.Queue + 1
	switch p.fault {
	case "starts from 0":
		next--
	case "counts the events":
		next = len(p.of(host.KindEvent)) + 1
	case "keeps the ID of a failed make":
		r.ids = append(r.ids, id)
	}
	event, err := make(next)
	if err != nil {
		return false, err
	}
	r.ids = append(r.ids, id)
	r.records = append(r.records, host.Record{Ref: ref(host.KindEvent, next, 1), Bytes: p.keep(event)})
	r.progress.Queue = next
	return true, nil
}

// of gives the records of one kind in the order of the numbers.
func (p *planted) of(kind host.Kind) []host.Record {
	out := []host.Record{}
	for _, r := range p.rows().records {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b host.Record) int {
		if p.fault == "orders the numbers as text" {
			text := func(r host.Record) string { return fmt.Sprintf("%d-%d", r.Sequence, r.Number) }
			return cmp.Compare(text(a), text(b))
		}
		return cmp.Or(cmp.Compare(a.Sequence, b.Sequence), cmp.Compare(a.Number, b.Number))
	})
	return out
}

func (p *planted) Read(ctx context.Context, kinds ...host.Kind) (host.Progress, []host.Record, error) {
	if err := p.ended(ctx, "Read"); err != nil {
		return host.Progress{}, nil, err
	}
	out := []host.Record{}
	if p.fault == "gives a key with each pass record" && slices.Contains(kinds, host.KindPass) && !slices.Contains(kinds, host.KindKey) {
		kinds = append(slices.Clone(kinds), host.KindKey)
	}
	for _, kind := range kinds {
		for _, r := range p.of(kind) {
			out = append(out, host.Record{Ref: r.Ref, Bytes: p.give(r.Bytes)})
		}
	}
	if p.fault == "has a state before the first commit" && p.rows().progress.Passes == 0 && slices.Contains(kinds, host.KindState) {
		out = append(out, host.Record{Ref: ref(host.KindState, 0, 1), Bytes: []byte("{}")})
	}
	return p.rows().progress, out, nil
}

func (p *planted) at(ref host.Ref) int {
	return slices.IndexFunc(p.rows().records, func(r host.Record) bool { return r.Ref == ref })
}

func (p *planted) Get(ctx context.Context, ref host.Ref) ([]byte, bool, error) {
	if err := p.ended(ctx, "Get"); err != nil {
		return nil, false, err
	}
	at := p.at(ref)
	if at < 0 {
		return nil, false, nil
	}
	return p.give(p.rows().records[at].Bytes), true, nil
}

func (w *role) Commit(ctx context.Context, t host.Transition) error {
	if err := w.p.ended(ctx, "Commit"); err != nil {
		return err
	}
	if err := w.check("Commit"); err != nil {
		return err
	}
	p, r := w.p, w.p.rows()
	if (t.Sequence != r.progress.Passes+1 || t.Sequence > r.progress.Queue) && p.fault != "takes each sequence" {
		return errors.New("the sequence is not the next one")
	}
	if r.progress.Sent != r.progress.Effects && p.fault != "takes a commit with an unsent effect" {
		return errors.New("an effect is not sent")
	}
	before := *r
	before.records, before.fail = slices.Clone(r.records), ""
	undo := func(err error) error { *r = before; return err }
	for _, ref := range t.Erase {
		at := p.at(ref)
		if at < 0 && p.fault != "takes each reference" {
			return undo(errors.New("a reference is absent"))
		}
		if at >= 0 && (p.fault != "erases only the state" || ref.Kind == host.KindState) {
			r.records = slices.Delete(r.records, at, at+1)
		}
	}
	for _, record := range t.Put {
		if p.at(record.Ref) >= 0 && p.fault != "takes each reference" {
			if p.fault != "erases only the state" {
				return undo(errors.New("a reference is there"))
			}
			continue
		}
		r.records = append(r.records, host.Record{Ref: record.Ref, Bytes: p.keep(record.Bytes)})
	}
	r.progress.Passes, r.progress.Effects, r.progress.Sent = t.Sequence, t.Effects, 0
	if r.fail == "commit" {
		r.fail = ""
		if p.fault != "no transaction in Commit" {
			return undo(errFault)
		}
		return errFault
	}
	return nil
}

func (w *role) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	if err := w.p.ended(ctx, "WriteSent"); err != nil {
		return err
	}
	if err := w.check("WriteSent"); err != nil {
		return err
	}
	p, r := w.p, w.p.rows()
	if (sequence != r.progress.Passes || number != r.progress.Sent+1 || number > r.progress.Effects) && p.fault != "takes each number" {
		return errors.New("the number is not the next one")
	}
	if delivery != nil && p.fault != "loses the delivery" {
		r.records = append(r.records, host.Record{Ref: ref(host.KindDelivery, sequence, number), Bytes: p.keep(delivery)})
	}
	if r.fail == "sent" {
		r.fail = ""
		if delivery != nil && p.fault != "no transaction in WriteSent" {
			r.records = r.records[:len(r.records)-1]
		}
		return errFault
	}
	r.progress.Sent = number
	return nil
}

func options(fault string) Options {
	open := func(d *data, user string) *planted { return &planted{d: d, user: user, fault: fault} }
	empty := func() *data { return &data{users: map[string]*rows{}} }
	return Options{
		New: func(testing.TB) host.Store { return open(empty(), "a") },
		NewTwo: func(testing.TB) (host.Store, host.Store) {
			d := empty()
			return open(d, "a"), open(d, "b")
		},
		Second: func(_ testing.TB, s host.Store) host.Store { return open(s.(*planted).d, s.(*planted).user) },
		Reopen: func(_ testing.TB, s host.Store) host.Store {
			p := s.(*planted)
			switch fault {
			case "loses the data at a stop":
				p.d = empty()
			case "brings an erased record back at a stop":
				if r := p.rows(); p.at(ref(host.KindEvent, 5, 1)) < 0 && r.progress.Queue == 5 {
					r.records = append(r.records, host.Record{Ref: ref(host.KindEvent, 5, 1), Bytes: eventBytes("a", 5)})
				}
			}
			if fault != "keeps the role after a stop" {
				p.rows().role = nil
			}
			return open(p.d, p.user)
		},
		Revoke:        func(_ testing.TB, s host.Store) { *s.(*planted).holder() = nil },
		FailAcquire:   func(_ testing.TB, s host.Store) { s.(*planted).rows().fail = "acquire" },
		FailCommit:    func(_ testing.TB, s host.Store) { s.(*planted).rows().fail = "commit" },
		FailWriteSent: func(_ testing.TB, s host.Store) { s.(*planted).rows().fail = "sent" },
	}
}

// recorder keeps the result of a contract test, so that a failed test does not fail this test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper() {}

func (r *recorder) Fatal(...any) {
	r.failed = true
	runtime.Goexit()
}

func (r *recorder) Fatalf(string, ...any) { r.Fatal() }

// fails tells if the contract test fails for the store.
func fails(t *testing.T, c check, o Options) bool {
	r := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.run(r, o)
	}()
	<-done
	return r.failed
}

// A store with no fault passes each test. For each test, a store with one planted fault fails that test.
func TestPlantedFaults(t *testing.T) {
	Run(t, options(""))
	faults := map[string][]string{
		"EmptyStore":          {"has a state before the first commit"},
		"EnqueueSequence":     {"starts from 0", "orders the numbers as text"},
		"EnqueueSameID":       {"takes one ID two times"},
		"EnqueueFailedMake":   {"keeps the ID of a failed make"},
		"ExactBytes":          {"changes the bytes"},
		"ReadKinds":           {"gives a key with each pass record"},
		"CopyOfInput":         {"keeps the buffer"},
		"CopyOfOutput":        {"gives its buffer"},
		"CommitOrder":         {"orders the numbers as text"},
		"CommitWrongSequence": {"takes each sequence"},
		"CommitUnsent":        {"takes a commit with an unsent effect"},
		"CommitReferences":    {"takes each reference"},
		"AcquireFault":        {"keeps the role of a failed Acquire"},
		"CommitFault":         {"no transaction in Commit"},
		"Erase":               {"erases only the state"},
		"EraseNumbers":        {"counts the events"},
		"EraseReopen":         {"brings an erased record back at a stop"},
		"WriteSent":           {"loses the delivery"},
		"WriteSentOrder":      {"takes each number"},
		"WriteSentFault":      {"no transaction in WriteSent"},
		"EndedContext": {"no check of the context in Acquire", "no check of the context in Enqueue", "no check of the context in Read",
			"no check of the context in Get", "no check of the context in Commit", "no check of the context in WriteSent",
			"no check of the context in Release", "takes an ended context as a lost role"},
		"ContextOfAcquire": {"ends the role with the context of Acquire"},
		"OneWriter":        {"gives the role two times", "keeps the role after Release"},
		"ReleasedWriter": {"no check of the role in Enqueue", "no check of the role in Commit",
			"no check of the role in WriteSent", "no check of the role in Release"},
		"RevokedWriter": {"no check of the role in Enqueue", "no check of the role in Commit",
			"no check of the role in WriteSent", "no check of the role in Release"},
		"EnqueueWithNoRole": {"needs a writer for each event"},
		"Reopen":            {"loses the data at a stop"},
		"ReopenWriter":      {"keeps the role after a stop"},
		"TwoProcesses":      {"keeps the role in the open store"},
		"TwoUsers":          {"one user"},
	}
	if len(faults) != len(checks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(checks))
	}
	for _, c := range checks {
		if len(faults[c.name]) == 0 {
			t.Errorf("%s has no planted fault", c.name)
		}
		for _, fault := range faults[c.name] {
			if !fails(t, c, options(fault)) {
				t.Errorf("%s: the store with the fault %q passes the test", c.name, fault)
			}
		}
	}
}

// With a nil member, Run skips the tests that need it, and it names the member.
func TestSkippedTests(t *testing.T) {
	skipped := map[string]string{}
	for _, c := range checks {
		if member := c.needs(Options{New: memory}); member != "" {
			skipped[c.name] = member
		}
	}
	want := map[string]string{"AcquireFault": "FailAcquire", "CommitFault": "FailCommit", "EraseReopen": "Reopen", "WriteSentFault": "FailWriteSent",
		"RevokedWriter": "Revoke", "Reopen": "Reopen", "ReopenWriter": "Reopen", "TwoProcesses": "Second", "TwoUsers": "NewTwo"}
	if fmt.Sprint(skipped) != fmt.Sprint(want) {
		t.Errorf("the skipped tests are %v, want %v", skipped, want)
	}
}
