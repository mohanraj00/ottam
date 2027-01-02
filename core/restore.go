package core

import "slices"

// The restore of a store and its first seal (SPEC.md, SL-12 and SL-13).

const restoreMarker = "start/2"

// isCause tells if a text is a cause of a start record of the form start/2 (SL-13).
func isCause(cause string) bool { return cause == "restore" || cause == "first-seal" }

// Restore does the operation restore (SL-12, SL-13). It makes the start record from which a user continues after a restore of an
// old copy, or after the first seal of a store. cause is restore or first-seal, held is the state of the store, and records has
// each pass record and each start record of the store in the order of the sequences. last is the largest sequence that the user
// ever had, as text, and time is the time of the restore.
func Restore(cause string, held []byte, records [][]byte, last, time string, key []byte) Result {
	invalid := func(input string) Result { return refuse("invalid-restore-input", input).result() }
	if !isCause(cause) {
		return invalid("cause")
	}
	s, ok := readState(held, form{second: true, third: true})
	if !ok {
		return refuse("invalid-state", "state").result()
	}
	before := s.sequence
	erase, erased, ok := erasedBy(records, before, func(value) bool { return false }, func(startRecord) bool { return false })
	if !ok {
		return invalid("records")
	}
	end, ok := count(last)
	if !ok || end < before || !isCount(end+1) {
		return invalid("last")
	}
	if !isTime(time) {
		return invalid("time")
	}
	if len(key) != keyBytes {
		return refuse("invalid-key", "key").result()
	}
	if end > before {
		if n := len(erased); n > 0 && erased[n-1][1] == before {
			erased[n-1][1] = end
		} else {
			erased = append(erased, [2]int{before + 1, end})
		}
	}
	s.sourced, s.agreements, s.sequence = true, nil, end+1
	s.markSent()
	state := s.json()
	start := obj("ottam", restoreMarker, "cause", cause, "time", time, "before", countText(before), "sequence", countText(s.sequence), "erased", erasedParts(erased), "state", state)
	start = start.with("tag", str(startTag(key, start)))
	return Result{Status: "ok", State: state.json(), Start: start.json(), Erase: erase, json: obj("status", "ok", "start", start)}
}

// restored checks the members that only a start record of the form start/2 has (SL-13).
func (r startRecord) restored() bool {
	before, ok := count(r.full.text("before"))
	if !ok || before >= r.sequence || len(r.state.agreements) > 0 {
		return false
	}
	for sequence := before + 1; sequence < r.sequence; sequence++ {
		if !r.has(sequence) {
			return false
		}
	}
	return !slices.ContainsFunc(r.state.effects, func(e effect) bool { return e.state == "pending" })
}
