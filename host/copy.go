package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/mohanraj00/ottam/core"
)

// The copy of a user (SPEC.md, section 16).

// Contents is the complete content of a store of one user (B-2). A store must not put a part of it in a log.
type Contents struct {
	IDs      []string // The ID of each event, in the order of the sequence, from 1. An erase removes no ID.
	Progress Progress
	Records  []Record // Each record, also of a kind that the host does not know, in each order.

	// Version names the content of the store at the read. The store selects its form and keeps it with the
	// records, not in the open store. Each Enqueue, Commit and WriteSent must give a new version, also after a stop.
	// Two stores can have different versions for the same content, and the copy does not compare them.
	Version string

	// Tags has the tags of a store with a seal (SL-8). It is nil for a store with no seal. A copy keeps each tag.
	Tags *Tags
}

// CopyStore is a store that can be the source or the target of a copy. It is optional: a store with only the
// methods of Store is complete for the loop of a user.
type CopyStore interface {
	Store
	// Contents gives the content in one consistent read, for example in one transaction (B-3). A different
	// goroutine or process can write at the same time. Contents also reads a store with the mark of B-4.
	Contents(ctx context.Context) (Contents, error)
	// IfVersion calls do only if the store has this version, and it gives false if not. No record changes
	// from the check until do returns (B-3): a write of a different goroutine or process waits, or it gives
	// an error and changes nothing. do does not call this store.
	IfVersion(ctx context.Context, version string, do func() error) (bool, error)
	// BeginCopy writes the mark of B-4 and then the content. If the store has the mark or had an event, it
	// changes nothing and gives false. The check and the write of the mark are one transaction. The store
	// can write the records in later transactions. After an error, the mark can be in the store.
	BeginCopy(ctx context.Context, c Contents) (bool, error)
	// EndCopy removes the mark. Before it, each method of Store and of Writer gives ErrCopyIncomplete, with
	// one exception: Release returns the role.
	EndCopy(ctx context.Context) error
}

// releaseWait is the time limit for the return of the role after a copy.
const releaseWait = 10 * time.Second

// Copied is the result of a complete copy: the number of the records of each kind (B-6). It can go to a log.
type Copied map[Kind]int

// Copy copies each record of one user from source to the empty store target. It compares the records and
// replays each pass from the target (B-1 to B-6). files has the declaration, the graph and the table of each
// declaration of the store, in each order. If a check of B-5 fails, the error is a *CopyRefusal with the reason
// code. The target is complete only when the error is nil. If not, use a new empty store for the next copy.
//
// Copy takes the role of the writer of the two stores and returns it at the end (W-1). Thus no host does a pass
// during the copy.
func Copy(ctx context.Context, source, target CopyStore, files [][]byte) (out Copied, err error) {
	for _, store := range []struct {
		name string
		CopyStore
	}{{"source", source}, {"target", target}} {
		writer, taken := store.Acquire(ctx)
		switch {
		case errors.Is(taken, ErrCopyIncomplete):
			return nil, copyRefusal("copy-incomplete", store.name)
		case errors.Is(taken, ErrWriterBusy):
			return nil, copyRefusal("store-busy", store.name)
		case taken != nil:
			return nil, taken
		}
		// If the role ended during the copy, a different host possibly wrote to the store.
		defer func() {
			// The role goes back also when ctx ended.
			back, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseWait)
			defer cancel()
			if released := writer.Release(back); released != nil && err == nil {
				out, err = nil, released
			}
		}()
	}
	return copyRecords(ctx, source, target, files)
}

// copyRecords does the steps 2 to 8 of B-5. The caller has the role of the writer of the two stores.
func copyRecords(ctx context.Context, source, target CopyStore, files [][]byte) (Copied, error) {
	from, err := source.Contents(ctx)
	if err != nil {
		return nil, err
	}
	if from.Progress.Queue == 0 {
		return nil, copyRefusal("source-empty", "source")
	}
	if !agrees(from) {
		return nil, copyRefusal("source-invalid", "source")
	}
	if empty, err := target.BeginCopy(ctx, from); err != nil {
		return nil, err
	} else if !empty {
		return nil, copyRefusal("target-not-empty", "target")
	}
	to, err := target.Contents(ctx)
	if err != nil {
		return nil, err
	}
	if !same(from, to) {
		return nil, copyRefusal("copy-different", "target")
	}
	replayed, err := replay(files, kindsOf(to.Records, KindEvent, KindPass, KindKey, KindStart), to.Progress.Passes)
	if err != nil {
		return nil, err
	}
	if replayed.Status != "ok" {
		return nil, copyRefusal("replay-refused", "source")
	}
	var results struct{ Passes []struct{ Result string } }
	if err := json.Unmarshal(replayed.JSON(), &results); err != nil {
		return nil, errors.New("ottam: the result of the replay is not correct")
	}
	// G-11: after a withdrawal, a pass can be erased, or it can have no state before it.
	good := 0
	for _, pass := range results.Passes {
		if slices.Contains([]string{"equal", "erased", "state-erased", "start"}, pass.Result) {
			good++
		}
	}
	if good != len(results.Passes) || good != to.Progress.Passes {
		return nil, copyRefusal("replay-not-equal", "source")
	}
	if unchanged, err := source.IfVersion(ctx, from.Version, func() error { return target.EndCopy(ctx) }); err != nil {
		return nil, err
	} else if !unchanged {
		return nil, copyRefusal("source-changed", "source")
	}
	out := Copied{}
	for _, r := range from.Records {
		out[r.Kind]++
	}
	return out, nil
}

// CopyRefusal is a refusal of the copy of a user (B-5), or of a start with a store that has the mark of an
// incomplete copy (B-4).
type CopyRefusal struct {
	Reason string // A reason code of B-5.
	Input  string // "source", "target", or "store" for a start.
}

// Error names the reason code and the store. It has no data of a user.
func (r *CopyRefusal) Error() string {
	return "ottam: copy refused: " + r.Reason + " (input " + r.Input + ")"
}

func copyRefusal(reason, input string) error { return &CopyRefusal{Reason: reason, Input: input} }

// agrees tells if the parts of the content agree (B-5, step 3). The replay does not read the state of the
// store and the numbers, so it does not find these faults.
func agrees(c Contents) bool {
	p := c.Progress
	if len(c.IDs) != p.Queue || p.Passes > p.Queue || p.Sent < 0 || p.Sent > p.Effects {
		return false
	}
	withdrawn, ok := withdrawnSequences(kindsOf(c.Records, KindStart))
	if !ok {
		return false
	}
	for kind, last := range map[Kind]int{KindEvent: p.Queue, KindPass: p.Passes} {
		records := kindsOf(c.Records, kind)
		if len(records)+len(withdrawn) != last {
			return false
		}
		next := 1
		for _, r := range records {
			for withdrawn[next] {
				next++
			}
			if r.Sequence != next || r.Number != 1 {
				return false
			}
			next++
		}
	}
	states := kindsOf(c.Records, KindState)
	if p.Passes == 0 {
		return len(states) == 0
	}
	if len(states) != 1 || states[0].Sequence != p.Passes {
		return false
	}
	var last string
	err := member(states[0].Bytes, "sequence", &last)
	return err == nil && last == strconv.Itoa(p.Passes)
}

// withdrawnSequences gives the sequences that have no event and no pass record (G-11): the sequence of each start record,
// and each sequence in erased of the last one.
func withdrawnSequences(starts []Record) (map[int]bool, bool) {
	out := map[int]bool{}
	for i, r := range starts {
		out[r.Sequence] = true
		if i < len(starts)-1 {
			continue
		}
		var last struct {
			Erased []struct{ First, Last string }
		}
		if json.Unmarshal(r.Bytes, &last) != nil {
			return nil, false
		}
		for _, part := range last.Erased {
			from, errFirst := strconv.Atoi(part.First)
			to, errLast := strconv.Atoi(part.Last)
			if errFirst != nil || errLast != nil || from < 1 || to >= r.Sequence {
				return nil, false
			}
			for sequence := from; sequence <= to; sequence++ {
				out[sequence] = true
			}
		}
	}
	return out, true
}

// kindsOf gives the records of these kinds in the order of Store.Read.
func kindsOf(records []Record, kinds ...Kind) []Record {
	out := []Record{}
	for _, kind := range kinds {
		start := len(out)
		for _, r := range records {
			if r.Kind == kind {
				out = append(out, r)
			}
		}
		slices.SortFunc(out[start:], func(a, b Record) int { return a.compare(b.Ref) })
	}
	return out
}

// same tells if the two stores have the same content (B-5, step 5). The version is not a part of it.
func same(a, b Contents) bool {
	if a.Progress != b.Progress || !slices.Equal(a.IDs, b.IDs) || len(a.Records) != len(b.Records) || !a.Tags.same(b.Tags) {
		return false
	}
	records := map[Ref][]byte{}
	for _, r := range a.Records {
		records[r.Ref] = r.Bytes
	}
	for _, r := range b.Records {
		data, ok := records[r.Ref]
		if !ok || !bytes.Equal(data, r.Bytes) {
			return false
		}
		delete(records, r.Ref) // The target can have a record two times.
	}
	return true
}

// replay does the operation that the records need: replay-4 for a store with a start record (G-9), replay-3 for a store
// with a record/3 (V-10), replay-2 for a store with a key (Y-11), and replay in each other case (Y-2). records has the
// kinds event, pass, key and start in the order of Read. last is the sequence of the last commit.
func replay(files [][]byte, records []Record, last int) (core.Result, error) {
	joined, err := passes(records)
	if err != nil {
		return core.Result{}, err
	}
	events, made := make([][]byte, 0, len(joined)), make([][]byte, 0, len(joined))
	sourced := len(joined) // The sequence of the last pass before the first record/3.
	for i, pass := range joined {
		events, made = append(events, pass.Event), append(made, pass.Record)
		var record struct{ Ottam string }
		if err := json.Unmarshal(pass.Record, &record); err != nil {
			return core.Result{}, err
		}
		if record.Ottam == "record/3" {
			sourced = min(sourced, i)
		}
	}
	if starts := kindsOf(records, KindStart); len(starts) > 0 {
		keys, startKeys := [][]byte{}, [][]byte{}
		for _, r := range kindsOf(records, KindKey) {
			if slices.ContainsFunc(starts, func(start Record) bool { return start.Sequence == r.Sequence }) {
				startKeys = append(startKeys, r.Bytes)
			} else {
				keys = append(keys, r.Bytes)
			}
		}
		return core.Replay4(files, []byte(strconv.Itoa(last)), events, made, keys, bytesOf(starts), startKeys), nil
	}
	first, keys := 0, [][]byte{}
	for _, r := range records {
		if r.Kind == KindKey {
			if first == 0 {
				first = r.Sequence
			}
			keys = append(keys, r.Bytes)
		}
	}
	if len(keys) == 0 {
		first = len(joined) + 1
	}
	if sourced < len(joined) {
		// The record gives the range and not the key. Thus a lost key of a pass of pass-3 gives a refusal.
		return core.Replay3(files, events, made, []byte(strconv.Itoa(min(first-1, sourced))), []byte(strconv.Itoa(sourced)), keys), nil
	}
	if len(keys) == 0 {
		return core.Replay(files, events, made), nil
	}
	// A lost key gives a refusal: the number of the keys or the form of an earlier record is not correct.
	return core.Replay2(files, events, made, []byte(strconv.Itoa(first-1)), keys), nil
}
