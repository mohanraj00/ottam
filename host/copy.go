package host

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/mohanraj00/ottam/core"
)

// The copy of a user (SPEC.md, section 16).

// Event is one event of the queue with its ID.
type Event struct {
	ID    string
	Bytes []byte
}

// Records has each record of one user (B-2). A store must not put a key in a log.
type Records struct {
	Events     []Event   // In the order of the sequence, from 1.
	Passes     [][]byte  // The pass records, in the order of the sequence, from 1.
	Effects    [][]byte  // The effect records as their passes wrote them.
	Deliveries [][]byte  // The delivery requests, in the order of the writes.
	State      []byte    // nil for a store with no committed pass.
	Keys       []PassKey // In the order of the sequence.

	// Version names the content of the store at the read. The store selects its form and keeps it with the
	// records, not in the open store. Each change of a record must give a new version, also after a stop
	// and also for a WriteSent with the same bytes. Two stores can have different
	// versions for the same records, and the copy does not compare them.
	Version string
}

// CopyStore is a store that can be the source or the target of a copy. It is optional: a store with only the
// methods of Store is complete for the loop of a user.
type CopyStore interface {
	Store
	// Records gives each record in one consistent read, for example in one transaction (B-3). A different
	// goroutine or process can write at the same time. Records also reads a store with the mark of B-4.
	Records() (Records, error)
	// IfVersion calls do only if the store has this version, and it gives false if not. No record changes
	// from the check until do returns (B-3): a write of a different goroutine or process waits, or it gives
	// an error and changes nothing. do does not call this store.
	IfVersion(version string, do func() error) (bool, error)
	// BeginCopy writes the mark of B-4 and then each record. If the store has a record or the mark, it
	// changes nothing and gives false. The check and the write of the mark are one transaction. The store
	// can write the records in later transactions. After an error, the mark can be in the store.
	BeginCopy(r Records) (bool, error)
	// EndCopy removes the mark. Before it, each method of Store gives an error.
	EndCopy() error
	// Copying tells if the store has the mark of B-4.
	Copying() (bool, error)
}

// Copied is the result of a complete copy (B-6): the number of the records of each kind, and the digest of
// the state, or no text if the source has no state. The numbers can go to a log.
type Copied struct {
	Events, Passes, Effects, Deliveries, Keys int
	StateDigest                               string
}

// Copy copies each record of one user from source to the empty store target. It compares the records and
// replays each pass from the target (B-1 to B-6). files has the declaration, the graph and the table of each
// declaration of the store, in each order. If a check of B-5 fails, the error is a *CopyRefusal with the reason
// code. The target is complete only when the error is nil. If not, use a new empty store for the next copy.
func Copy(source, target CopyStore, files [][]byte) (Copied, error) {
	for i, store := range []CopyStore{source, target} {
		if copying, err := store.Copying(); err != nil {
			return Copied{}, err
		} else if copying {
			return Copied{}, copyRefusal("copy-incomplete", []string{"source", "target"}[i])
		}
	}
	from, err := source.Records()
	if err != nil {
		return Copied{}, err
	}
	if len(from.Events)+len(from.Passes)+len(from.Effects)+len(from.Deliveries)+len(from.Keys) == 0 && from.State == nil {
		return Copied{}, copyRefusal("source-empty", "source")
	}
	if !agrees(from) {
		return Copied{}, copyRefusal("source-invalid", "source")
	}
	if empty, err := target.BeginCopy(from); err != nil {
		return Copied{}, err
	} else if !empty {
		return Copied{}, copyRefusal("target-not-empty", "target")
	}
	to, err := target.Records()
	if err != nil {
		return Copied{}, err
	}
	if !sameRecords(from, to) {
		return Copied{}, copyRefusal("copy-different", "target")
	}
	passes := make([]Pass, 0, len(to.Passes))
	for i, record := range to.Passes {
		passes = append(passes, Pass{Event: to.Events[i].Bytes, Record: record})
	}
	replayed := replay(files, passes, to.Keys)
	if replayed.Status != "ok" {
		return Copied{}, copyRefusal("replay-refused", "source")
	}
	var results struct{ Passes []struct{ Result string } }
	if err := json.Unmarshal(replayed.JSON(), &results); err != nil {
		return Copied{}, errors.New("ottam: the result of the replay is not correct")
	}
	equal := 0
	for _, pass := range results.Passes {
		if pass.Result == "equal" {
			equal++
		}
	}
	if equal != len(passes) {
		return Copied{}, copyRefusal("replay-not-equal", "source")
	}
	if unchanged, err := source.IfVersion(from.Version, target.EndCopy); err != nil {
		return Copied{}, err
	} else if !unchanged {
		return Copied{}, copyRefusal("source-changed", "source")
	}
	out := Copied{Events: len(from.Events), Passes: len(from.Passes), Effects: len(from.Effects), Deliveries: len(from.Deliveries), Keys: len(from.Keys)}
	if from.State != nil {
		out.StateDigest = fmt.Sprintf("sha256:%x", sha256.Sum256(from.State))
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

// agrees tells if the number of the events, of the pass records and of the state agree (B-5, step 3). The
// replay does not compare the state of the store, so it does not find this fault.
func agrees(r Records) bool {
	if len(r.Passes) > len(r.Events) {
		return false
	}
	if r.State == nil {
		return len(r.Passes) == 0
	}
	var last string
	err := member(r.State, "sequence", &last)
	return err == nil && last == strconv.Itoa(len(r.Passes)) && len(r.Passes) > 0
}

// sameRecords tells if the two stores have the same records in the same places (B-5, step 5).
func sameRecords(a, b Records) bool {
	return slices.EqualFunc(a.Events, b.Events, func(x, y Event) bool { return x.ID == y.ID && bytes.Equal(x.Bytes, y.Bytes) }) &&
		slices.EqualFunc(a.Passes, b.Passes, bytes.Equal) &&
		slices.EqualFunc(a.Effects, b.Effects, bytes.Equal) &&
		slices.EqualFunc(a.Deliveries, b.Deliveries, bytes.Equal) &&
		(a.State == nil) == (b.State == nil) && bytes.Equal(a.State, b.State) &&
		slices.EqualFunc(a.Keys, b.Keys, func(x, y PassKey) bool { return x.Sequence == y.Sequence && bytes.Equal(x.Key, y.Key) })
}

// replay does replay-2 for the passes with a key and the rules of replay for the earlier passes (Y-11). With
// no key, it does the operation replay (Y-2).
func replay(files [][]byte, passes []Pass, kept []PassKey) core.Result {
	events, records := make([][]byte, 0, len(passes)), make([][]byte, 0, len(passes))
	for _, pass := range passes {
		events, records = append(events, pass.Event), append(records, pass.Record)
	}
	if len(kept) == 0 {
		return core.Replay(files, events, records)
	}
	// A lost key gives a refusal: the number of the keys or the form of an earlier record is not correct.
	keys := make([][]byte, 0, len(kept))
	for _, k := range kept {
		keys = append(keys, k.Key)
	}
	return core.Replay2(files, events, records, []byte(strconv.Itoa(kept[0].Sequence-1)), keys)
}
