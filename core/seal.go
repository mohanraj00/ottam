package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// SealedRecord is one record of a store with its tag (SL-1, SL-2).
type SealedRecord struct {
	Kind             string
	Sequence, Number int
	Bytes            []byte
	Tag              string
}

// SealedID is the ID of an event with its tag. The position in the list gives its sequence.
type SealedID struct{ ID, Tag string }

// Content is the content of a store: the progress with its tag, the ID of each event and each record (SL-1).
type Content struct {
	Queue, Passes, Effects, Sent, Count int // Count is the number of the records.
	Tag                                 string
	IDs                                 []SealedID
	Records                             []SealedRecord
}

// Mark has the numbers that the application keeps outside the store (SL-1).
type Mark struct{ Queue, Passes, Sent int }

// Before tells if the mark is older than other (SL-4, check 7).
func (m Mark) Before(other Mark) bool {
	return m.Queue < other.Queue || m.Passes < other.Passes || (m.Passes == other.Passes && m.Sent < other.Sent)
}

// correct tells if the mark has its form (SL-4, check 3).
func (m Mark) correct() bool {
	return isCount(m.Queue) && isCount(m.Passes) && isCount(m.Sent) && m.Passes <= m.Queue
}

// The kinds of a record (P-17).
var recordKinds = []string{"event", "pass", "key", "state", "effect", "delivery", "start"}

// isCount tells if a number has the range of a count (N-5).
func isCount(n int) bool { return n >= 0 && n <= 999999999 }

// sealTag gives the tag of a message (SL-2). Each line ends with a line feed, and last has no end.
func sealTag(key []byte, lines []string, last []byte) string {
	mac := hmac.New(sha256.New, key)
	for _, line := range lines {
		mac.Write([]byte(line + "\n"))
	}
	mac.Write(last)
	return tagPrefix + hex.EncodeToString(mac.Sum(nil))
}

// ProgressTag gives the tag of the progress of a store (SL-2).
func ProgressTag(store string, key []byte, c Content) string {
	return sealTag(key, []string{"ottam-progress/1", store, countText(c.Queue), countText(c.Passes), countText(c.Effects), countText(c.Sent)}, []byte(countText(c.Count)))
}

// IDTag gives the tag of the ID of the event with this sequence (SL-2).
func IDTag(store string, key []byte, sequence int, id string) string {
	return sealTag(key, []string{"ottam-id/1", store, countText(sequence)}, []byte(id))
}

// RecordTag gives the tag of a record (SL-2). It does not read Tag.
func RecordTag(store string, key []byte, r SealedRecord) string {
	return sealTag(key, []string{"ottam-record/1", store, r.Kind, countText(r.Sequence), countText(r.Number)}, r.Bytes)
}

// sealInput does the checks 1 and 2 of SL-3 and of SL-4.
func sealInput(store string, key []byte) *refusal {
	if !isID(store) {
		return refuse("invalid-seal-input", "store")
	}
	if len(key) != keyBytes {
		return refuse("invalid-key", "key")
	}
	return nil
}

// countsAndKinds tells if each number is a count and each kind is a kind of P-17.
func (c Content) countsAndKinds() bool {
	return !slices.ContainsFunc([]int{c.Queue, c.Passes, c.Effects, c.Sent, c.Count}, func(n int) bool { return !isCount(n) }) &&
		!slices.ContainsFunc(c.Records, func(r SealedRecord) bool {
			return !isCount(r.Sequence) || !isCount(r.Number) || !slices.Contains(recordKinds, r.Kind)
		})
}

// Seal gives the tags of a content (SL-3). It does not check that the content is complete.
func Seal(store string, key []byte, c Content) Result {
	if fault := sealInput(store, key); fault != nil {
		return fault.result()
	}
	if !c.countsAndKinds() {
		return refuse("invalid-seal-input", "content").result()
	}
	ids, records := arr(), arr()
	for i, one := range c.IDs {
		ids.items = append(ids.items, str(IDTag(store, key, i+1, one.ID)))
	}
	for _, r := range c.Records {
		records.items = append(records.items, str(RecordTag(store, key, r)))
	}
	return Result{Status: "ok", json: obj("status", "ok", "progress", ProgressTag(store, key, c), "ids", ids, "records", records)}
}

// EqualTags compares two tags in a time that does not depend on the position of the first different byte (SL-4).
func EqualTags(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }

// StoreChanged gives the refusal of a store that someone changed (SL-4). The host uses it for a check of one part (SL-9).
func StoreChanged() Result { return refuse("store-changed", "content").result() }

// CheckSeal tells if a content agrees with its tags, is complete and is not older than the mark (SL-4).
func CheckSeal(store string, key []byte, mark Mark, c Content) Result {
	if fault := sealInput(store, key); fault != nil {
		return fault.result()
	}
	if !mark.correct() {
		return CheckMark(mark, Mark{})
	}
	if !c.countsAndKinds() || !c.tagged(store, key) || !c.complete() {
		return StoreChanged()
	}
	return CheckMark(mark, Mark{c.Queue, c.Passes, c.Sent})
}

// CheckMark does only the checks 3 and 7 of SL-4, for the progress of a store whose tag is correct. The host uses it for a check
// of one part and for a write (SL-11).
func CheckMark(mark, progress Mark) Result {
	if !mark.correct() {
		return refuse("invalid-seal-input", "mark").result()
	}
	if progress.Before(mark) {
		return refuse("store-old", "content").result()
	}
	return Result{Status: "ok", json: obj("status", "ok", "queue", countText(progress.Queue), "passes", countText(progress.Passes), "sent", countText(progress.Sent))}
}

// tagged tells if each tag of a content is correct (SL-4, check 5).
func (c Content) tagged(store string, key []byte) bool {
	if !EqualTags(ProgressTag(store, key, c), c.Tag) {
		return false
	}
	for i, one := range c.IDs {
		if !EqualTags(IDTag(store, key, i+1, one.ID), one.Tag) {
			return false
		}
	}
	return !slices.ContainsFunc(c.Records, func(r SealedRecord) bool { return !EqualTags(RecordTag(store, key, r), r.Tag) })
}

// complete tells if a content has each part that a store must have (SL-5). When passes is more than queue, the state of the last
// commit has a sequence after the queue, so the check of the sequences finds it.
func (c Content) complete() bool {
	if c.Sent > c.Effects || c.Count != len(c.Records) || c.Queue != len(c.IDs) {
		return false
	}
	type ref struct {
		kind             string
		sequence, number int
	}
	has := map[ref]bool{}
	used := map[int]bool{} // The sequences that have a record.
	states, effects, last := 0, 0, startRecord{}
	for _, r := range c.Records {
		at := ref{r.Kind, r.Sequence, r.Number}
		if has[at] || r.Number < 1 || (r.Number != 1 && r.Kind != "effect" && r.Kind != "delivery") || r.Sequence < 1 || r.Sequence > c.Queue {
			return false
		}
		if r.Sequence > c.Passes && r.Kind != "event" {
			return false
		}
		has[at], used[r.Sequence] = true, true
		switch r.Kind {
		case "state":
			states++
		case "effect":
			if r.Sequence == c.Passes {
				effects++
				if r.Number > c.Effects {
					return false
				}
			}
		case "start":
			v, err := readJSON(r.Bytes)
			start, ok := readStart(v)
			if err != nil || !ok || start.sequence != r.Sequence {
				return false
			}
			if start.sequence > last.sequence {
				last = start
			}
		}
	}
	if c.Passes > 0 && (states != 1 || !has[ref{"state", c.Passes, 1}] || effects != c.Effects) {
		return false
	}
	for sequence := 1; sequence <= c.Queue; sequence++ {
		event, pass := has[ref{"event", sequence, 1}], has[ref{"pass", sequence, 1}]
		key, start := has[ref{"key", sequence, 1}], has[ref{"start", sequence, 1}]
		switch {
		case sequence > c.Passes:
			if !event {
				return false
			}
		case last.has(sequence):
			if used[sequence] {
				return false
			}
		case !key || start == event || start == pass:
			return false
		}
	}
	return !slices.ContainsFunc(c.Records, func(r SealedRecord) bool {
		return r.Kind == "delivery" && !has[ref{"effect", r.Sequence, r.Number}]
	})
}
