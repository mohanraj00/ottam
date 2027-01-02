package host

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/mohanraj00/ottam/core"
)

// The seal of a store (SPEC.md, section 31).

// Seal has the three values that seal a store (SL-1). Keep each of them outside the store, and do not write the key to a log.
type Seal struct {
	Store string    // The name of the store. It has no data of the user.
	Key   []byte    // 32 random bytes.
	Mark  MarkPlace // The place for the mark. With it, the host finds an old copy of the complete store (SL-11).
}

// ErrNoMark is the error of a host with a seal when the store has content and the place for the mark has no mark (SL-11). The
// host cannot tell then if the store is an old copy.
var ErrNoMark = errors.New("ottam: the store has content, and the place for the mark has no mark")

// ErrSealed is the error of a write with no seal to a store with a seal, and of the start of a host with no seal on that store
// (SL-7, SL-8).
var ErrSealed = errors.New("ottam: the store has a seal, and the host has no seal key")

// Counts has the numbers that the tag of the progress covers (SL-1).
type Counts struct {
	Progress
	Records int // The number of the records in the store.
}

// Tags has the tags of a store with a seal, or of a part of it (SL-2). A store keeps them and does not check them.
type Tags struct {
	Progress string
	Count    int            // The number of the records as the store keeps it. It is not a new count of the records.
	IDs      []string       // The tag of each ID, in the order of Contents.IDs.
	Records  map[Ref]string // The tag of each record.
}

func (t *Tags) clone() *Tags {
	if t == nil {
		return nil
	}
	return &Tags{t.Progress, t.Count, slices.Clone(t.IDs), maps.Clone(t.Records)}
}

func (t *Tags) same(other *Tags) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.Progress == other.Progress && t.Count == other.Count && slices.Equal(t.IDs, other.IDs) && maps.Equal(t.Records, other.Records)
}

// Tagger makes the tags for the writes of a store. The host gives it, and it has the key. Its methods do not call the store.
type Tagger interface {
	// ID gives the tag of the ID of a new event.
	ID(sequence int, id string) string
	// Record gives the tag of a record.
	Record(r Record) string
	// Progress checks the tag of the progress before a change, and it gives the tag for the progress after the change. tag is an
	// empty string in a store with no tags. If Progress gives an error, the store changes nothing and gives that error.
	Progress(tag string, before, after Counts) (string, error)
}

// SealStore is a store that can keep the tags of a seal (SL-8). It is optional: a store with only the methods of Store is
// complete for the loop of a user with no seal. The package storetest has its contract tests.
type SealStore interface {
	Store
	// Seal gives the same store for writes with a seal: the same records, the same queue and the same role. In the
	// transaction of each Enqueue, Commit and WriteSent of the result and of its Writer, the store calls Progress with the
	// numbers that it has in that transaction. If Progress gives no error, the store writes the new tag and the new number of the
	// records, a tag for each record that it writes, and a tag for the ID of a new event. An erase of a record also erases its tag.
	//
	// A write that does not use the result of Seal gives ErrSealed and changes nothing when the store has tags.
	Seal(tagger Tagger) Store
	// Sealed gives the progress, the records of these kinds and their tags, in one consistent read. With no kind, it gives the
	// complete content with each ID and each tag, also the records of a kind that the host does not know. Tags is nil when the
	// store has no tags. Version can be empty.
	Sealed(ctx context.Context, kinds ...Kind) (Contents, error)
	// SealedRecord gives the progress, this record and their tags, in one consistent read. Records is empty when the store does
	// not have the record.
	SealedRecord(ctx context.Context, ref Ref) (Contents, error)
}

// openSeal puts the checks of the seal between the host and its store (SL-7).
func openSeal(ctx context.Context, c Config) (Config, error) {
	store, can := c.Store.(SealStore)
	if c.Seal == nil {
		if !can {
			return c, nil
		}
		// After an error, the host does not know if the store has tags, so it does not start.
		content, err := store.Sealed(ctx, KindState)
		switch {
		case errors.Is(err, ErrCopyIncomplete):
			return c, copyRefusal("copy-incomplete", "store") // B-4
		case err != nil:
			return c, err
		case content.Tags != nil:
			return c, ErrSealed
		}
		return c, nil
	}
	if !can {
		return c, errors.New("ottam: the store cannot keep the tags of a seal")
	}
	if c.Seal.Mark == nil {
		return c, errors.New("ottam: a seal needs a place for the mark")
	}
	seal := Seal{c.Seal.Store, slices.Clone(c.Seal.Key), c.Seal.Mark}
	if r := core.Seal(seal.Store, seal.Key, core.Content{}); r.Status != "ok" {
		return c, &Refusal{Operation: "seal", Result: r}
	}
	c.Seal = &seal
	s := &sealedStore{store: store, seal: seal}
	s.writes = store.Seal(guard{tagger{seal}, s})
	c.Store = s
	return c, nil
}

// tagger makes the tags of a seal with the core.
type tagger struct{ seal Seal }

func (t tagger) ID(sequence int, id string) string {
	return core.IDTag(t.seal.Store, t.seal.Key, sequence, id)
}

func (t tagger) Record(r Record) string {
	return core.RecordTag(t.seal.Store, t.seal.Key, core.SealedRecord{Kind: string(r.Kind), Sequence: r.Sequence, Number: r.Number, Bytes: r.Bytes})
}

func (t tagger) progress(c Counts) string {
	return core.ProgressTag(t.seal.Store, t.seal.Key, core.Content{Queue: c.Queue, Passes: c.Passes, Effects: c.Effects, Sent: c.Sent, Count: c.Records})
}

func (t tagger) Progress(tag string, before, after Counts) (string, error) {
	// A new store has no tag. Each other store must have a correct one, or the new tag hides a change (SL-8).
	if !(tag == "" && before == Counts{}) && !core.EqualTags(t.progress(before), tag) {
		return "", changed()
	}
	return t.progress(after), nil
}

func changed() error { return &Refusal{Operation: "check-seal", Result: core.StoreChanged()} }

// guard is the tagger of the host. It also refuses a write to an old copy, and it keeps the numbers of the write for the mark.
type guard struct {
	tagger
	s *sealedStore
}

func (g guard) Progress(tag string, before, after Counts) (string, error) {
	made, err := g.tagger.Progress(tag, before, after)
	if err != nil {
		return "", err
	}
	if r := core.CheckMark(g.s.mark, markOf(before.Progress)); r.Status != "ok" {
		return "", &Refusal{Operation: "check-seal", Result: r}
	}
	next := markOf(after.Progress)
	g.s.next = &next
	return made, nil
}

func markOf(p Progress) core.Mark { return core.Mark{Queue: p.Queue, Passes: p.Passes, Sent: p.Sent} }

// sealedStore is the store that the host uses with a seal. It checks each part that the host reads (SL-9). After a refusal of a
// check, each method except Release gives that refusal, so the host does no pass and no call (SL-10). The lock of the host
// protects it.
type sealedStore struct {
	store  SealStore
	writes Store // The result of Seal.
	seal   Seal
	fault  error
	mark   core.Mark  // The mark from the place, from immediately before the present operation.
	next   *core.Mark // The numbers of the present write.
}

// ready starts an operation. It reads the mark before the store: a different host writes the store first and then the mark, so a
// store that is not an old copy is never older than this mark (SL-11).
func (s *sealedStore) ready(ctx context.Context) error {
	if s.fault != nil {
		return s.fault
	}
	mark, found, err := s.seal.Mark.Mark(ctx)
	if err != nil {
		return err
	}
	if !found {
		c, err := s.store.Sealed(ctx, KindState)
		if err != nil {
			return err
		}
		if !s.tagged(c) {
			return s.keep(changed())
		}
		if fresh(c) {
			// The place has a mark before the first write, so a store with content and no mark is not a stop of the host.
			if err := s.seal.Mark.Keep(ctx, core.Mark{}); err != nil {
				return err
			}
		} else if mark, found, err = s.seal.Mark.Mark(ctx); err != nil {
			return err
		} else if !found { // A different host did not do the first write between the two reads.
			return ErrNoMark
		}
	}
	s.mark = mark
	return nil
}

// seen compares the progress of a checked part with the mark. If the store is newer, the place gets the new mark.
func (s *sealedStore) seen(ctx context.Context, p Progress) error {
	now := markOf(p)
	if r := core.CheckMark(s.mark, now); r.Status != "ok" {
		return s.keep(&Refusal{Operation: "check-seal", Result: r})
	}
	if now == s.mark {
		return nil
	}
	return s.seal.Mark.Keep(ctx, now)
}

// write does one write of the store and then keeps its mark (SL-11). After an error of the store, the result of the write is not
// known, so the mark stays. The next read then keeps the correct one.
func (s *sealedStore) write(ctx context.Context, do func() error) error {
	if err := s.ready(ctx); err != nil {
		return err
	}
	s.next = nil
	if err := do(); err != nil {
		return s.keep(err)
	}
	if s.next == nil {
		// The store had the event before. Possibly the host stopped then before it kept the mark.
		_, err := s.state(ctx)
		return err
	}
	return s.seal.Mark.Keep(ctx, *s.next)
}

// keep keeps the refusal of a check.
func (s *sealedStore) keep(err error) error {
	var refusal *Refusal
	if errors.As(err, &refusal) {
		s.fault = refusal
		return refusal
	}
	return err
}

// Acquire gives the role after a check of the complete content.
func (s *sealedStore) Acquire(ctx context.Context) (Writer, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	w, err := s.writes.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.all(ctx); err != nil {
		// The role goes back also when ctx ended.
		back, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseWait)
		defer cancel()
		return nil, errors.Join(err, w.Release(back))
	}
	return &sealedWriter{w, s}, nil
}

func (s *sealedStore) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	return s.enqueue(ctx, s.writes, id, make)
}

func (s *sealedStore) enqueue(ctx context.Context, to queue, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	queued := false
	err := s.write(ctx, func() (err error) {
		queued, err = to.Enqueue(ctx, id, make)
		return err
	})
	return queued, err
}

// Read checks the progress and the state. For a different kind, it checks the complete content, because only that check finds a
// record that is not there.
func (s *sealedStore) Read(ctx context.Context, kinds ...Kind) (Progress, []Record, error) {
	if err := s.ready(ctx); err != nil {
		return Progress{}, nil, err
	}
	if slices.ContainsFunc(kinds, func(k Kind) bool { return k != KindState }) {
		c, err := s.all(ctx)
		if err != nil {
			return Progress{}, nil, err
		}
		return c.Progress, kindsOf(c.Records, kinds...), nil
	}
	c, err := s.state(ctx)
	if err != nil {
		return Progress{}, nil, err
	}
	return c.Progress, kindsOf(c.Records, kinds...), nil
}

// state reads the state and checks it with the progress.
func (s *sealedStore) state(ctx context.Context) (Contents, error) {
	c, err := s.store.Sealed(ctx, KindState)
	if err != nil {
		return Contents{}, err
	}
	states := min(c.Progress.Passes, 1)
	if !s.tagged(c) || len(c.Records) != states || (states == 1 && c.Records[0].Ref != Ref{KindState, c.Progress.Passes, 1}) {
		return Contents{}, s.keep(changed())
	}
	return c, s.seen(ctx, c.Progress)
}

// Get gives one record after a check of its tag. An event that must be there and is not there is a change of the store.
func (s *sealedStore) Get(ctx context.Context, ref Ref) ([]byte, bool, error) {
	if err := s.ready(ctx); err != nil {
		return nil, false, err
	}
	c, found, err := s.one(ctx, ref)
	if err != nil {
		return nil, false, err
	}
	if found {
		return c.Records[0].Bytes, true, nil
	}
	p := c.Progress
	if ref.Kind != KindEvent || ref.Sequence < 1 || ref.Sequence > p.Queue || ref.Sequence < p.Passes {
		// A withdrawal of a different host can erase the event of an earlier pass.
		return nil, false, nil
	}
	if ref.Sequence == p.Passes {
		// The event of a withdrawal is erased, and its start record is there (G-8).
		_, start, err := s.one(ctx, Ref{KindStart, ref.Sequence, 1})
		if err != nil || start {
			return nil, false, err
		}
	}
	return nil, false, s.keep(changed())
}

// one reads one record and checks it with the progress.
func (s *sealedStore) one(ctx context.Context, ref Ref) (Contents, bool, error) {
	c, err := s.store.SealedRecord(ctx, ref)
	if err != nil {
		return Contents{}, false, err
	}
	if !s.tagged(c) || len(c.Records) > 1 || (len(c.Records) == 1 && c.Records[0].Ref != ref) {
		return Contents{}, false, s.keep(changed())
	}
	return c, len(c.Records) == 1, s.seen(ctx, c.Progress)
}

// fresh tells if the content is of a new store. It has no tag.
func fresh(c Contents) bool {
	return c.Tags == nil && c.Progress == Progress{} && len(c.IDs) == 0 && len(c.Records) == 0
}

// tagged tells if the tag of the progress and the tag of each record of a part are correct.
func (s *sealedStore) tagged(c Contents) bool {
	if c.Tags == nil {
		return fresh(c)
	}
	t := tagger{s.seal}
	return core.EqualTags(t.progress(Counts{c.Progress, c.Tags.Count}), c.Tags.Progress) &&
		!slices.ContainsFunc(c.Records, func(r Record) bool { return !core.EqualTags(t.Record(r), c.Tags.Records[r.Ref]) })
}

// all gives the complete content after the operation check-seal.
func (s *sealedStore) all(ctx context.Context) (Contents, error) {
	c, err := s.store.Sealed(ctx)
	if err != nil {
		return c, err
	}
	if fresh(c) {
		return c, s.seen(ctx, c.Progress)
	}
	if c.Tags == nil || len(c.Tags.IDs) != len(c.IDs) {
		return Contents{}, s.keep(changed())
	}
	in := core.Content{Queue: c.Progress.Queue, Passes: c.Progress.Passes, Effects: c.Progress.Effects, Sent: c.Progress.Sent, Count: c.Tags.Count, Tag: c.Tags.Progress}
	for i, id := range c.IDs {
		in.IDs = append(in.IDs, core.SealedID{ID: id, Tag: c.Tags.IDs[i]})
	}
	for _, r := range c.Records {
		in.Records = append(in.Records, core.SealedRecord{Kind: string(r.Kind), Sequence: r.Sequence, Number: r.Number, Bytes: r.Bytes, Tag: c.Tags.Records[r.Ref]})
	}
	if r := core.CheckSeal(s.seal.Store, s.seal.Key, s.mark, in); r.Status != "ok" {
		return Contents{}, s.keep(&Refusal{Operation: "check-seal", Result: r})
	}
	return c, s.seen(ctx, c.Progress)
}

// sealedWriter is the role of the writer of a store with a seal.
type sealedWriter struct {
	w Writer
	s *sealedStore
}

func (w *sealedWriter) Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error) {
	return w.s.enqueue(ctx, w.w, id, make)
}

func (w *sealedWriter) Commit(ctx context.Context, t Transition) error {
	return w.s.write(ctx, func() error { return w.w.Commit(ctx, t) })
}

func (w *sealedWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	return w.s.write(ctx, func() error { return w.w.WriteSent(ctx, sequence, number, delivery) })
}

// Release works also after a refusal, so a different host can get the role.
func (w *sealedWriter) Release(ctx context.Context) error { return w.w.Release(ctx) }
