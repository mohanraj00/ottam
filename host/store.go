// Package host is the host of ottam for one process (SPEC.md, sections 6 to 10). The host starts
// first, takes the events of one user, calls the core, commits each transition and does each effect.
package host

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
)

// Kind is the kind of a record (P-17). A store keeps each kind in the same way, also a kind that is not in
// this list. A later release of the host can thus add a kind with no change of a store.
type Kind string

// The kinds of this release (P-17).
const (
	KindEvent    Kind = "event"    // An event of the queue (P-14).
	KindPass     Kind = "pass"     // A pass record (P-11).
	KindKey      Kind = "key"      // The key of a pass (P-13).
	KindState    Kind = "state"    // The state after the last commit (P-6).
	KindEffect   Kind = "effect"   // An effect record as its pass wrote it (F-2).
	KindDelivery Kind = "delivery" // A delivery request (T-7).
	KindStart    Kind = "start"    // The start record of a withdrawal (G-7).
)

// Ref is the reference of one record of a user (P-17). It has no data of the user.
type Ref struct {
	Kind     Kind
	Sequence int // The sequence of the event of the pass that made the record.
	Number   int // The number of the record in that pass, from 1.
}

// compare gives the order of two references of one kind.
func (r Ref) compare(other Ref) int {
	return cmp.Or(cmp.Compare(r.Sequence, other.Sequence), cmp.Compare(r.Number, other.Number))
}

// Record is one record of a user. The store does not read the content of Bytes. No record can go to a log.
type Record struct {
	Ref
	Bytes []byte
}

// Progress has the numbers that a store keeps beside the records (P-15, P-18). An erase changes none of them.
type Progress struct {
	Queue   int // The sequence of the last event of the queue.
	Passes  int // The sequence of the last commit.
	Effects int // The number of the effects of the last commit.
	Sent    int // The number of these effects that are sent, from the effect 1.
}

// Transition is the transition of one pass (P-7) or of one withdrawal (G-8), for one transaction of the store (P-9).
type Transition struct {
	Sequence int      // The sequence of the event of the pass.
	Erase    []Ref    // The records that the store erases, before it writes Put (P-18).
	Put      []Record // The new records.
	Effects  int      // The number of the effects that the pass made (P-16).
}

// ErrWriterBusy is the error of Acquire while a host has the role of the writer (W-1).
var ErrWriterBusy = errors.New("ottam: a different host writes to the store")

// ErrWriterLost is the error of each method of a Writer that does not have the role (W-3).
var ErrWriterLost = errors.New("ottam: the host is not the writer of the store")

// ErrCopyIncomplete is the error of each method of a store with the mark of an incomplete copy (B-4).
var ErrCopyIncomplete = errors.New("ottam: the store has an incomplete copy")

// Store is the store contract for one user. Each method is one transaction: after an error, the
// store has no part of the change. The methods that only the loop of the user can use are in Writer.
//
// A store keeps the exact bytes of each record. It gives the same bytes back, because the digests and the
// replay read them. It keeps its own copy: a later change of a buffer by the caller does not change the
// store, and a change of a result does not change it.
//
// Each method takes a context that can end the wait of the caller (P-19). If the context ended before the call, the method
// gives an error and changes nothing. A method that waits in the store, for example for a lock, returns when the context
// ends. If it ends during the call, the store has the full change or nothing of it, and the
// error does not tell which. For such an error, errors.Is with the error of the context must be true. An ended context is
// not a loss of the role: a method must not give ErrWriterLost for it.
//
// The package storetest has the contract tests. Run them for each new store.
type Store interface {
	// Acquire gives the role of the writer (W-1). While a host has the role, it gives ErrWriterBusy, and that
	// host keeps the role. This also applies to a host in a different process. If the holder stops, the role
	// must end. The host gives no sign of life: a store that uses an end time must extend it while the
	// process of the holder operates, also during a long call.
	//
	// The role does not end with ctx: it continues until Release, or until the store ends it. If Acquire gives an error,
	// the store must end a role that it possibly gave (P-19).
	Acquire(ctx context.Context) (Writer, error)
	// Enqueue puts an event of the application at the end of the queue (P-1, P-2). It needs no role (W-5). The
	// store gives the sequence of the event to make, and make gives the bytes of the event. The store writes
	// them as the record of the kind event with that sequence and the number 1. If the store had an event with
	// this ID, the store changes nothing and gives false (E-5), also after an erase of that event. If make
	// gives an error, the store changes nothing and gives that error. Then the ID and the sequence stay free.
	// The store can call make again, for example when a different event took the sequence. The bytes of the last call count.
	Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error)
	// Read gives the progress and each record of these kinds, in one read. The records are in the order of
	// the kinds of the call, then of the sequences and then of the numbers. It gives no record of a different
	// kind (P-13). With no kind, it gives only the progress.
	Read(ctx context.Context, kinds ...Kind) (Progress, []Record, error)
	// Get gives the bytes of one record. The second result is false when the store does not have it.
	Get(ctx context.Context, ref Ref) ([]byte, bool, error)
}

// Writer is the role of the writer of a store. Each method checks the role in its transaction, before each
// other check. If the role ended, the method gives ErrWriterLost and changes nothing (W-3).
type Writer interface {
	// Enqueue puts an event of the host in the same queue as Store.Enqueue, with the same rules (W-5).
	Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error)
	// Commit writes one transition (P-9). It erases the records of Erase, writes the records of Put, and sets
	// the progress: Passes and Effects from the transition, and Sent to 0. In each case of P-16 and for each
	// reference that P-18 refuses, Commit gives an error and changes nothing.
	Commit(ctx context.Context, t Transition) error
	// WriteSent writes that the effect with this number of the last commit is sent (F-12). sequence is the
	// sequence of the last commit. The numbers come in the order 1, 2, 3. For a different sequence or number,
	// WriteSent gives an error and changes nothing. If delivery is not nil, the store also writes it as the
	// record of the kind delivery with the same sequence and number (T-7). No other record changes.
	WriteSent(ctx context.Context, sequence, number int, delivery []byte) error
	// Release returns the role. Then a different host can get it.
	Release(ctx context.Context) error
}

// turn is a lock whose wait ends with a context (P-19). The zero value is free.
type turn struct {
	once sync.Once
	busy chan struct{} // It has room for one value: the call that has the lock.
}

func (t *turn) lock(ctx context.Context) error {
	t.once.Do(func() { t.busy = make(chan struct{}, 1) })
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case t.busy <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *turn) unlock() { <-t.busy }

// Memory is a store that keeps the records of one user in memory. The zero value is an empty store.
type Memory struct {
	// CommitFault is for a test of a failed transaction. If it is not nil, Commit calls it before the
	// write. If it gives an error, the commit fails with that error.
	CommitFault func(Transition) error

	turn     turn
	ids      []string // The ID of each event, in the order of the sequence.
	known    map[string]bool
	records  map[Kind]map[Ref][]byte
	progress Progress
	version  int  // The number of the changes (B-3).
	copying  bool // The mark of an incomplete copy (B-4).
	writer   *memoryWriter
	tags     *Tags // nil in a store with no seal (SL-7).
}

// memoryWriter is the role of the writer of a Memory. It is valid while the store names it.
type memoryWriter struct {
	m      *Memory
	tagger Tagger // nil with no seal.
}

// sealedMemory is a Memory that writes the tags of a tagger (SL-8).
type sealedMemory struct {
	*Memory
	tagger Tagger
}

var errSequence = errors.New("the sequence of the transition is not the sequence of the last committed pass plus 1")

var errUnsent = errors.New("an effect of the last commit is not sent")

var errNumber = errors.New("the number is not the number of the next effect of the last commit")

var errRef = errors.New("a reference of the transition is not correct, is there already, or is absent")

// Acquire gives the role of the writer (W-1). The role ends at Release or at Revoke.
func (m *Memory) Acquire(ctx context.Context) (Writer, error) { return m.acquire(ctx, nil) }

func (s sealedMemory) Acquire(ctx context.Context) (Writer, error) {
	return s.Memory.acquire(ctx, s.tagger)
}

func (m *Memory) acquire(ctx context.Context, tagger Tagger) (Writer, error) {
	if err := m.turn.lock(ctx); err != nil {
		return nil, err
	}
	defer m.turn.unlock()
	if m.copying {
		return nil, ErrCopyIncomplete
	}
	if m.writer != nil {
		return nil, ErrWriterBusy
	}
	m.writer = &memoryWriter{m, tagger}
	return m.writer, nil
}

// Revoke ends the role of the present writer, as a store does after a stop of the process of the writer. It
// is for a test, and for an application that knows that the host of the role does not operate.
func (m *Memory) Revoke() {
	_ = m.turn.lock(context.Background()) // This context does not end.
	defer m.turn.unlock()
	m.writer = nil
}

// check tells if the writer has the role (W-3). The caller has the lock of the store.
func (w *memoryWriter) check() error {
	if w.m.copying {
		return ErrCopyIncomplete
	}
	if w.m.writer != w {
		return ErrWriterLost
	}
	return nil
}

// Release needs no check of the mark of B-4: the role can end during a copy.
func (w *memoryWriter) Release(ctx context.Context) error {
	if err := w.m.turn.lock(ctx); err != nil {
		return err
	}
	defer w.m.turn.unlock()
	if w.m.writer != w {
		return ErrWriterLost
	}
	w.m.writer = nil
	return nil
}

func (m *Memory) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	return m.enqueueOf(ctx, nil, id, make)
}

func (s sealedMemory) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	return s.Memory.enqueueOf(ctx, s.tagger, id, make)
}

func (m *Memory) enqueueOf(ctx context.Context, tagger Tagger, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	if err := m.turn.lock(ctx); err != nil {
		return false, err
	}
	defer m.turn.unlock()
	if m.copying {
		return false, ErrCopyIncomplete
	}
	return m.enqueue(tagger, id, make)
}

func (w *memoryWriter) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	if err := w.m.turn.lock(ctx); err != nil {
		return false, err
	}
	defer w.m.turn.unlock()
	if err := w.check(); err != nil {
		return false, err
	}
	return w.m.enqueue(w.tagger, id, make)
}

func (m *Memory) enqueue(tagger Tagger, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	if m.known[id] {
		return false, nil
	}
	next := m.progress.Queue + 1
	event, err := make(next)
	if err != nil {
		return false, err
	}
	after := m.progress
	after.Queue = next
	if err := m.seal(tagger, after, 1); err != nil {
		return false, err
	}
	m.name(id)
	if tagger != nil {
		m.tags.IDs = append(m.tags.IDs, tagger.ID(next, id))
	}
	m.put(tagger, Record{Ref{KindEvent, next, 1}, event})
	m.progress = after
	m.version++
	return true, nil
}

// seal checks the tag of the progress and makes the tag for the progress after a change (SL-8). more is the change of the
// number of the records. It is the last step that can fail, so the caller then writes the change.
func (m *Memory) seal(tagger Tagger, after Progress, more int) error {
	if tagger == nil {
		if m.tags != nil {
			return ErrSealed
		}
		return nil
	}
	before, tag := Counts{Progress: m.progress}, ""
	if m.tags != nil {
		before.Records, tag = m.tags.Count, m.tags.Progress
	} else {
		for _, records := range m.records {
			before.Records += len(records)
		}
	}
	next := Counts{after, before.Records + more}
	made, err := tagger.Progress(tag, before, next)
	if err != nil {
		return err
	}
	if m.tags == nil {
		m.tags = &Tags{Records: map[Ref]string{}}
	}
	m.tags.Progress, m.tags.Count = made, next.Records
	return nil
}

func (m *Memory) name(id string) {
	if m.known == nil {
		m.known = map[string]bool{}
	}
	m.known[id] = true
	m.ids = append(m.ids, id)
}

func (m *Memory) write(r Record) {
	if m.records == nil {
		m.records = map[Kind]map[Ref][]byte{}
	}
	if m.records[r.Kind] == nil {
		m.records[r.Kind] = map[Ref][]byte{}
	}
	m.records[r.Kind][r.Ref] = bytes.Clone(r.Bytes)
}

// put writes a record, and its tag if tagger is not nil.
func (m *Memory) put(tagger Tagger, r Record) {
	m.write(r)
	if tagger != nil {
		m.tags.Records[r.Ref] = tagger.Record(r)
	}
}

func (m *Memory) Read(ctx context.Context, kinds ...Kind) (Progress, []Record, error) {
	if err := m.turn.lock(ctx); err != nil {
		return Progress{}, nil, err
	}
	defer m.turn.unlock()
	if m.copying {
		return Progress{}, nil, ErrCopyIncomplete
	}
	return m.progress, m.read(kinds), nil
}

func (m *Memory) read(kinds []Kind) []Record {
	out := []Record{}
	for _, kind := range kinds {
		start := len(out)
		for ref, data := range m.records[kind] {
			out = append(out, Record{ref, bytes.Clone(data)})
		}
		slices.SortFunc(out[start:], func(a, b Record) int { return a.compare(b.Ref) })
	}
	return out
}

func (m *Memory) Get(ctx context.Context, ref Ref) ([]byte, bool, error) {
	if err := m.turn.lock(ctx); err != nil {
		return nil, false, err
	}
	defer m.turn.unlock()
	if m.copying {
		return nil, false, ErrCopyIncomplete
	}
	data, ok := m.records[ref.Kind][ref]
	return bytes.Clone(data), ok, nil
}

func (w *memoryWriter) Commit(ctx context.Context, t Transition) error {
	m := w.m
	if err := m.turn.lock(ctx); err != nil {
		return err
	}
	defer m.turn.unlock()
	if err := w.check(); err != nil {
		return err
	}
	if t.Sequence != m.progress.Passes+1 || t.Sequence > m.progress.Queue {
		return errSequence
	}
	if m.progress.Sent != m.progress.Effects {
		return errUnsent
	}
	// Each check comes before the first write, so the writes cannot stop in the middle. present has each
	// reference of the transition: it tells if the store has the record after the changes before it.
	present := map[Ref]bool{}
	for _, ref := range t.Erase {
		if _, ok := m.records[ref.Kind][ref]; !ok {
			return errRef
		}
		if _, again := present[ref]; again {
			return errRef
		}
		present[ref] = false
	}
	for _, r := range t.Put {
		there, named := present[r.Ref]
		if !named {
			_, there = m.records[r.Kind][r.Ref]
		}
		if there || r.Kind == "" || r.Sequence < 1 || r.Number < 1 {
			return errRef
		}
		present[r.Ref] = true
	}
	if m.CommitFault != nil {
		if err := m.CommitFault(t); err != nil {
			return err
		}
	}
	after := Progress{Queue: m.progress.Queue, Passes: t.Sequence, Effects: t.Effects}
	if err := m.seal(w.tagger, after, len(t.Put)-len(t.Erase)); err != nil {
		return err
	}
	for _, ref := range t.Erase {
		delete(m.records[ref.Kind], ref)
		if m.tags != nil {
			delete(m.tags.Records, ref)
		}
	}
	for _, r := range t.Put {
		m.put(w.tagger, r)
	}
	m.progress = after
	m.version++
	return nil
}

func (w *memoryWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	m := w.m
	if err := m.turn.lock(ctx); err != nil {
		return err
	}
	defer m.turn.unlock()
	if err := w.check(); err != nil {
		return err
	}
	if sequence != m.progress.Passes || number != m.progress.Sent+1 || number > m.progress.Effects {
		return errNumber
	}
	after, more := m.progress, 0
	after.Sent = number
	if delivery != nil {
		more = 1
	}
	if err := m.seal(w.tagger, after, more); err != nil {
		return err
	}
	if delivery != nil {
		m.put(w.tagger, Record{Ref{KindDelivery, sequence, number}, delivery})
	}
	m.progress = after
	m.version++
	return nil
}

// Contents gives the complete content in one consistent read (B-3).
func (m *Memory) Contents(ctx context.Context) (Contents, error) {
	if err := m.turn.lock(ctx); err != nil {
		return Contents{}, err
	}
	defer m.turn.unlock()
	return m.contents(), nil
}

func (m *Memory) contents() Contents {
	kinds := make([]Kind, 0, len(m.records))
	for kind := range m.records {
		kinds = append(kinds, kind)
	}
	slices.Sort(kinds)
	return Contents{IDs: slices.Clone(m.ids), Progress: m.progress, Records: m.read(kinds), Version: strconv.Itoa(m.version), Tags: m.tags.clone()}
}

// Seal gives the same store with the tags of a tagger (SL-8).
func (m *Memory) Seal(tagger Tagger) Store { return sealedMemory{m, tagger} }

// Sealed gives the records of these kinds with their tags, or the complete content with no kind (SL-8).
func (m *Memory) Sealed(ctx context.Context, kinds ...Kind) (Contents, error) {
	if err := m.turn.lock(ctx); err != nil {
		return Contents{}, err
	}
	defer m.turn.unlock()
	if m.copying {
		return Contents{}, ErrCopyIncomplete
	}
	if len(kinds) == 0 {
		return m.contents(), nil
	}
	return m.part(m.read(kinds)), nil
}

// SealedRecord gives one record with its tag (SL-8).
func (m *Memory) SealedRecord(ctx context.Context, ref Ref) (Contents, error) {
	if err := m.turn.lock(ctx); err != nil {
		return Contents{}, err
	}
	defer m.turn.unlock()
	if m.copying {
		return Contents{}, ErrCopyIncomplete
	}
	records := []Record{}
	if data, ok := m.records[ref.Kind][ref]; ok {
		records = append(records, Record{ref, bytes.Clone(data)})
	}
	return m.part(records), nil
}

// part gives the progress and these records, with their tags.
func (m *Memory) part(records []Record) Contents {
	c := Contents{Progress: m.progress, Records: records}
	if m.tags != nil {
		c.Tags = &Tags{Progress: m.tags.Progress, Count: m.tags.Count, Records: map[Ref]string{}}
		for _, r := range records {
			c.Tags.Records[r.Ref] = m.tags.Records[r.Ref]
		}
	}
	return c
}

// IfVersion calls do only if nothing changed after the version (B-3).
func (m *Memory) IfVersion(ctx context.Context, version string, do func() error) (bool, error) {
	if err := m.turn.lock(ctx); err != nil {
		return false, err
	}
	defer m.turn.unlock()
	if version != strconv.Itoa(m.version) {
		return false, nil
	}
	return true, do()
}

// BeginCopy writes the mark and the content into an empty store (B-4).
func (m *Memory) BeginCopy(ctx context.Context, c Contents) (bool, error) {
	if err := m.turn.lock(ctx); err != nil {
		return false, err
	}
	defer m.turn.unlock()
	if m.copying || m.progress != (Progress{}) {
		return false, nil
	}
	m.copying, m.progress, m.tags = true, c.Progress, c.Tags.clone()
	for _, id := range c.IDs {
		m.name(id)
	}
	for _, r := range c.Records {
		m.write(r)
	}
	m.version++
	return true, nil
}

// EndCopy removes the mark (B-4).
func (m *Memory) EndCopy(ctx context.Context) error {
	if err := m.turn.lock(ctx); err != nil {
		return err
	}
	defer m.turn.unlock()
	m.copying = false
	return nil
}

// copyAll gives a copy of each item.
func copyAll(items [][]byte) [][]byte {
	out := make([][]byte, 0, len(items))
	for _, item := range items {
		out = append(out, bytes.Clone(item))
	}
	return out
}
