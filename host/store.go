// Package host is the host of ottam for one process (SPEC.md, sections 6 to 10). The host starts
// first, takes the events of one user, calls the core, commits each transition and does each effect.
package host

import (
	"errors"
	"strconv"
	"sync"
)

// Transition is the transition of one pass (P-7), for one transaction of the store (P-9).
type Transition struct {
	Sequence int      // The sequence of the event of the pass.
	State    []byte   // The state of the user after the pass. It has the effect records (P-6).
	Effects  [][]byte // The effect records that the pass made, in their order.
	Record   []byte   // The pass record.
	Key      []byte   // The key of the pass (P-13). A store must not put it in a log.
}

// Pass is one event of the store that has a committed pass, with its pass record.
type Pass struct {
	Event  []byte
	Record []byte
}

// PassKey is the key of one committed pass, with the sequence of the pass (P-13).
type PassKey struct {
	Sequence int
	Key      []byte
}

// Store is the store contract for one user. Each method is one transaction: after an error, the
// store has no part of the change.
//
// A store keeps the exact bytes of each event, state, record, effect record and delivery request. It gives
// the same bytes back, because the digests and the replay read them. It keeps its own copy: a later change
// of a buffer by the caller does not change the store, and a change of a result does not change it.
//
// The package storetest has the contract tests. Run them for each new store.
type Store interface {
	// Enqueue puts an event at the end of the queue (P-1, P-2). The store gives the sequence of the
	// event to make, and make gives the bytes of the event. If the store has an event with this ID,
	// the store changes nothing and gives false (E-5). If make gives an error, the store changes nothing
	// and gives that error. Then the ID and the sequence stay free.
	Enqueue(id string, make func(sequence int) ([]byte, error)) (bool, error)
	// State gives the state of the user after the last committed pass. A store with no committed
	// pass gives nil.
	State() ([]byte, error)
	// Queued gives the event with this sequence. The second result is false when the queue does not
	// have it.
	Queued(sequence int) ([]byte, bool, error)
	// Commit writes one transition: the new state with its effect records, the pass record and the key of
	// the pass (P-9, P-13).
	// The sequence of the transition must be the sequence of the last committed pass plus 1, and the queue
	// must have its event. If not, Commit gives an error and changes nothing.
	Commit(t Transition) error
	// WriteSent writes the state in which the host wrote sent for an effect (F-4). With a delivery
	// request that is not nil, the store also records that request (T-7).
	WriteSent(state []byte, delivery []byte) error
	// Passes gives each event that has a committed pass, in the order of the sequence, with its record.
	Passes() ([]Pass, error)
	// Keys gives the key of each committed pass that has one, in the order of the sequence (P-13). A pass
	// of the release v0.1.0 has no key, and Keys does not name it. No other method gives a key.
	Keys() ([]PassKey, error)
}

// Memory is a store that keeps the records of one user in memory. The zero value is an empty store.
type Memory struct {
	// CommitFault is for a test of a failed transaction. If it is not nil, Commit calls it before the
	// write. If it gives an error, the commit fails with that error.
	CommitFault func(Transition) error

	mu         sync.Mutex
	ids        map[string]bool
	names      []string // The ID of each event.
	events     [][]byte
	state      []byte
	records    [][]byte
	keys       []PassKey
	effects    [][]byte
	deliveries [][]byte
	version    int  // The number of the changes (B-3).
	copying    bool // The mark of an incomplete copy (B-4).
}

var errCopying = errors.New("the store has an incomplete copy")

var errSequence = errors.New("the sequence of the transition is not the sequence of the last committed pass plus 1")

func (m *Memory) Enqueue(id string, make func(sequence int) ([]byte, error)) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return false, errCopying
	}
	if m.ids[id] {
		return false, nil
	}
	event, err := make(len(m.events) + 1)
	if err != nil {
		return false, err
	}
	if m.ids == nil {
		m.ids = map[string]bool{}
	}
	m.ids[id] = true
	m.names = append(m.names, id)
	m.version++
	m.events = append(m.events, copyOf(event))
	return true, nil
}

func (m *Memory) State() ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return nil, errCopying
	}
	return copyOf(m.state), nil
}

func (m *Memory) Queued(sequence int) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return nil, false, errCopying
	}
	if sequence < 1 || sequence > len(m.events) {
		return nil, false, nil
	}
	return copyOf(m.events[sequence-1]), true, nil
}

func (m *Memory) Commit(t Transition) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return errCopying
	}
	if t.Sequence != len(m.records)+1 || t.Sequence > len(m.events) {
		return errSequence
	}
	if m.CommitFault != nil {
		if err := m.CommitFault(t); err != nil {
			return err
		}
	}
	// Each copy is ready before the first write, so the writes cannot stop in the middle.
	state, record, key := copyOf(t.State), copyOf(t.Record), copyOf(t.Key)
	effects := make([][]byte, 0, len(t.Effects))
	for _, e := range t.Effects {
		effects = append(effects, copyOf(e))
	}
	m.version++
	m.state = state
	m.records = append(m.records, record)
	m.effects = append(m.effects, effects...)
	if key != nil {
		m.keys = append(m.keys, PassKey{Sequence: t.Sequence, Key: key})
	}
	return nil
}

func (m *Memory) WriteSent(state []byte, delivery []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return errCopying
	}
	m.version++
	m.state = copyOf(state)
	if delivery != nil {
		m.deliveries = append(m.deliveries, copyOf(delivery))
	}
	return nil
}

func (m *Memory) Passes() ([]Pass, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return nil, errCopying
	}
	out := make([]Pass, 0, len(m.records))
	for i, record := range m.records {
		out = append(out, Pass{Event: copyOf(m.events[i]), Record: copyOf(record)})
	}
	return out, nil
}

func (m *Memory) Keys() ([]PassKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying {
		return nil, errCopying
	}
	return copyKeys(m.keys), nil
}

// Records gives each record in one consistent read (B-3).
func (m *Memory) Records() (Records, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := Records{Passes: copyAll(m.records), Effects: copyAll(m.effects), Deliveries: copyAll(m.deliveries),
		State: copyOf(m.state), Keys: copyKeys(m.keys), Version: strconv.Itoa(m.version)}
	for i, event := range m.events {
		r.Events = append(r.Events, Event{ID: m.names[i], Bytes: copyOf(event)})
	}
	return r, nil
}

// IfVersion calls do only if no record changed after the version (B-3).
func (m *Memory) IfVersion(version string, do func() error) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if version != strconv.Itoa(m.version) {
		return false, nil
	}
	return true, do()
}

// BeginCopy writes the mark and each record into an empty store (B-4).
func (m *Memory) BeginCopy(r Records) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.copying || m.state != nil || len(m.events)+len(m.records)+len(m.effects)+len(m.deliveries)+len(m.keys) > 0 {
		return false, nil
	}
	m.copying, m.version, m.ids = true, m.version+1, map[string]bool{}
	for _, event := range r.Events {
		m.ids[event.ID] = true
		m.names, m.events = append(m.names, event.ID), append(m.events, copyOf(event.Bytes))
	}
	m.records, m.effects, m.deliveries = copyAll(r.Passes), copyAll(r.Effects), copyAll(r.Deliveries)
	m.state, m.keys = copyOf(r.State), copyKeys(r.Keys)
	return true, nil
}

// EndCopy removes the mark (B-4).
func (m *Memory) EndCopy() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.copying = false
	return nil
}

// Copying tells if the store has the mark of an incomplete copy (B-4).
func (m *Memory) Copying() (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.copying, nil
}

// Effects gives each effect record that a pass made, in the order of the commits, as the pass wrote
// it. The state has the current form of each effect record.
func (m *Memory) Effects() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return copyAll(m.effects)
}

// Deliveries gives each delivery request that the host recorded (T-7), in their order.
func (m *Memory) Deliveries() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return copyAll(m.deliveries)
}

func copyOf(data []byte) []byte {
	if data == nil {
		return nil
	}
	return append([]byte{}, data...)
}

func copyKeys(keys []PassKey) []PassKey {
	out := make([]PassKey, 0, len(keys))
	for _, k := range keys {
		out = append(out, PassKey{Sequence: k.Sequence, Key: copyOf(k.Key)})
	}
	return out
}

func copyAll(items [][]byte) [][]byte {
	out := make([][]byte, 0, len(items))
	for _, item := range items {
		out = append(out, copyOf(item))
	}
	return out
}
