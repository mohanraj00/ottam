package storetest

import (
	"bytes"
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
		Deliveries: func(_ testing.TB, s host.Store) [][]byte { return s.(*host.Memory).Deliveries() },
		Effects:    func(_ testing.TB, s host.Store) [][]byte { return s.(*host.Memory).Effects() },
	})
}

// planted is a store with one planted fault. Its data is in data, which a second planted store can open again.
type planted struct {
	d     *data
	user  string
	fault string
	fail  string // The method whose next call fails: "commit" or "sent".
}

// data is the content of a small database for two users or more.
type data struct{ users map[string]*rows }

type rows struct {
	ids                 []string
	events, records     [][]byte
	effects, deliveries [][]byte
	state               []byte
	keys                []host.PassKey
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

func (p *planted) keep(b []byte) []byte {
	switch {
	case b == nil:
		return nil
	case p.fault == "keeps the buffer":
		return b
	case p.fault == "changes the bytes":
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

func (p *planted) Enqueue(id string, make func(int) ([]byte, error)) (bool, error) {
	r := p.rows()
	if slices.Contains(r.ids, id) && p.fault != "takes one ID two times" {
		return false, nil
	}
	next := len(r.events) + 1
	if p.fault == "starts from 0" {
		next--
	}
	if p.fault == "keeps the ID of a failed make" {
		r.ids = append(r.ids, id)
	}
	event, err := make(next)
	if err != nil {
		return false, err
	}
	r.ids = append(r.ids, id)
	r.events = append(r.events, p.keep(event))
	return true, nil
}

func (p *planted) State() ([]byte, error) {
	if p.fault == "no nil state" && p.rows().state == nil {
		return []byte("{}"), nil
	}
	return p.give(p.rows().state), nil
}

func (p *planted) Queued(sequence int) ([]byte, bool, error) {
	r := p.rows()
	if sequence < 1 || sequence > len(r.events) {
		return nil, false, nil
	}
	return p.give(r.events[sequence-1]), true, nil
}

func (p *planted) Commit(t host.Transition) error {
	r := p.rows()
	if p.fault != "takes each sequence" && (t.Sequence != len(r.records)+1 || t.Sequence > len(r.events)) {
		return errors.New("the sequence is not the next one")
	}
	before := *r
	r.state = p.keep(t.State)
	r.records = append(r.records, p.keep(t.Record))
	if t.Key != nil || p.fault == "names a pass with no key" {
		r.keys = append(r.keys, host.PassKey{Sequence: t.Sequence, Key: p.keep(t.Key)})
	}
	if p.fault != "loses the effects" {
		for _, e := range t.Effects {
			if p.fault != "keeps the buffers of the effects" {
				e = p.keep(e)
			}
			r.effects = append(r.effects, e)
		}
	}
	if p.fail == "commit" {
		p.fail = ""
		if p.fault != "no transaction in Commit" {
			kept := r.keys
			*r = before
			if p.fault == "no transaction for the key" {
				r.keys = kept
			}
		}
		return errFault
	}
	return nil
}

func (p *planted) WriteSent(state, delivery []byte) error {
	r := p.rows()
	before := *r
	if p.fault != "does not write the state of sent" {
		r.state = p.keep(state)
	}
	if delivery != nil && p.fault != "loses the delivery" {
		if p.fault != "keeps the buffer of the delivery" {
			delivery = p.keep(delivery)
		}
		r.deliveries = append(r.deliveries, delivery)
	}
	if p.fail == "sent" {
		p.fail = ""
		if p.fault != "no transaction in WriteSent" {
			*r = before
		}
		return errFault
	}
	return nil
}

func (p *planted) Keys() ([]host.PassKey, error) {
	out := []host.PassKey{}
	for _, k := range p.rows().keys {
		out = append(out, host.PassKey{Sequence: k.Sequence, Key: p.give(k.Key)})
	}
	return out, nil
}

func (p *planted) Passes() ([]host.Pass, error) {
	r, out := p.rows(), []host.Pass{}
	for i, record := range r.records {
		if i < len(r.events) {
			out = append(out, host.Pass{Event: p.give(r.events[i]), Record: p.give(record)})
		}
	}
	if p.fault == "orders the passes as text" {
		order := make([]int, len(out))
		for i := range order {
			order[i] = i
		}
		slices.SortFunc(order, func(a, b int) int { return bytes.Compare(fmt.Append(nil, a+1), fmt.Append(nil, b+1)) })
		sorted := []host.Pass{}
		for _, i := range order {
			sorted = append(sorted, out[i])
		}
		return sorted, nil
	}
	return out, nil
}

func options(fault string) Options {
	return Options{
		New: func(testing.TB) host.Store {
			return &planted{d: &data{users: map[string]*rows{}}, user: "a", fault: fault}
		},
		NewTwo: func(testing.TB) (host.Store, host.Store) {
			d := &data{users: map[string]*rows{}}
			return &planted{d: d, user: "a", fault: fault}, &planted{d: d, user: "b", fault: fault}
		},
		Reopen: func(_ testing.TB, s host.Store) host.Store {
			p := s.(*planted)
			if fault == "loses the data at a stop" {
				return &planted{d: &data{users: map[string]*rows{}}, user: p.user, fault: fault}
			}
			return &planted{d: p.d, user: p.user, fault: fault}
		},
		FailCommit:    func(_ testing.TB, s host.Store) { s.(*planted).fail = "commit" },
		FailWriteSent: func(_ testing.TB, s host.Store) { s.(*planted).fail = "sent" },
		Deliveries:    func(_ testing.TB, s host.Store) [][]byte { return s.(*planted).rows().deliveries },
		Effects:       func(_ testing.TB, s host.Store) [][]byte { return s.(*planted).rows().effects },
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
	faults := map[string]string{
		"EmptyStore":          "no nil state",
		"EnqueueSequence":     "starts from 0",
		"EnqueueSameID":       "takes one ID two times",
		"EnqueueFailedMake":   "keeps the ID of a failed make",
		"ExactBytes":          "changes the bytes",
		"CopyOfInput":         "keeps the buffer",
		"CopyOfOutput":        "gives its buffer",
		"CommitOrder":         "orders the passes as text",
		"CommitWrongSequence": "takes each sequence",
		"CommitKeys":          "names a pass with no key",
		"CommitFault":         "no transaction in Commit",
		"CommitEffects":       "loses the effects",
		"WriteSentState":      "does not write the state of sent",
		"WriteSentDelivery":   "loses the delivery",
		"WriteSentFault":      "no transaction in WriteSent",
		"Reopen":              "loses the data at a stop",
		"TwoUsers":            "one user",
	}
	if len(faults) != len(checks) {
		t.Errorf("%d tests have a planted fault, want %d", len(faults), len(checks))
	}
	for _, c := range checks {
		if fault := faults[c.name]; fault == "" || !fails(t, c, options(fault)) {
			t.Errorf("%s: the store with the fault %q passes the test", c.name, fault)
		}
	}
	// A store that loses the key at a fault, or that writes only the key outside the transaction, fails too.
	if c := checks[slices.IndexFunc(checks, func(c check) bool { return c.name == "CommitFault" })]; !fails(t, c, options("no transaction for the key")) {
		t.Error("a store that writes the key outside the transaction passes the test CommitFault")
	}
	// Each of these faults fails exactly one test.
	for _, fault := range []string{"no transaction in Commit", "no transaction in WriteSent", "keeps the buffers of the effects", "keeps the buffer of the delivery"} {
		count := 0
		for _, c := range checks {
			if fails(t, c, options(fault)) {
				count++
			}
		}
		if count != 1 {
			t.Errorf("the fault %q fails %d tests, want 1", fault, count)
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
	want := map[string]string{"CommitFault": "FailCommit", "CommitEffects": "Effects", "WriteSentDelivery": "Deliveries",
		"WriteSentFault": "FailWriteSent", "Reopen": "Reopen", "TwoUsers": "NewTwo"}
	if fmt.Sprint(skipped) != fmt.Sprint(want) {
		t.Errorf("the skipped tests are %v, want %v", skipped, want)
	}
}
