package core

import (
	"crypto/hmac"
	"slices"
)

// The withdrawal of a value (SPEC.md, section 19).

const (
	withdrawPrefix = "withdraw-"
	withdrawType   = "withdrawal"
	noEffect       = "e0-1" // The ID of no effect, for an event that replaces a result or a timer event (G-6).
)

// withdrawalEvent reads a withdrawal event (G-2). It gives the field, and accepts tells if the event has unknown_sources.
func withdrawalEvent(v value) (field string, accepts, ok bool) {
	data, _ := v.get("data")
	accepts = isObject(data, "field", "unknown_sources") && data.text("unknown_sources") == "erase"
	ok = envelope(v) && hasPrefix(v.text("id"), withdrawPrefix) && v.text("source") == "host" && v.text("type") == withdrawType &&
		(accepts || isObject(data, "field")) && isString(data, "field") && isPath(data.text("field"))
	return data.text("field"), accepts, ok
}

// unknownSources tells if the withdrawal of the field erases a value of a different field only because its set is all
// (G-4, check 8).
func (s *state) unknownSources(field string) bool {
	return slices.ContainsFunc(s.facts, func(f fact) bool { return f.from.all && f.field != field }) ||
		slices.ContainsFunc(s.proposals, func(o proposal) bool { return o.from.all && o.field != field }) ||
		slices.ContainsFunc(s.unknown, func(u unknownAnswer) bool { return u.from.all && u.field != field })
}

// CheckWithdrawal does the checks 2 and 8 of G-4 with a withdrawal event. The host does it before it puts the event in the
// queue (G-2). The status is ok or refused.
func CheckWithdrawal(state, event []byte) Result {
	s, ok := readState(state, form{second: true, third: true})
	if !ok {
		return refuse("invalid-state", "state").result()
	}
	v, err := readJSON(event)
	field, accepts, ok := withdrawalEvent(v)
	if err != nil || !ok {
		return refuse("invalid-event", "event").result()
	}
	if !accepts && s.unknownSources(field) {
		return refuse("sources-unknown", "event").result()
	}
	return Result{Status: "ok", json: obj("status", "ok")}
}

// IsWithdrawal tells if an event of the queue is a withdrawal event (G-2). The host does Withdraw for it in place of a
// pass (G-3).
func IsWithdrawal(event []byte) bool {
	v, err := readJSON(event)
	if err != nil {
		return false
	}
	_, _, ok := withdrawalEvent(v)
	return ok
}

// startRecord is a start record of a withdrawal (G-7) or of a restore (SL-13).
type startRecord struct {
	full     value
	sequence int
	erased   [][2]int
	state    *state
}

// readStart reads a start record and checks its form (G-7, SL-13). It does not check the tag.
func readStart(v value) (startRecord, bool) {
	named, _ := v.get("event")
	parts, _ := v.get("erased")
	held, _ := v.get("state")
	restored := v.text("ottam") == restoreMarker
	if restored {
		if !isObject(v, "ottam", "cause", "time", "before", "sequence", "erased", "state", "tag") || !isCause(v.text("cause")) || !isTime(v.text("time")) {
			return startRecord{}, false
		}
	} else if !isObject(v, "ottam", "event", "erased", "state", "tag") || v.text("ottam") != "start/1" || !eventMember(named) ||
		!hasPrefix(named.text("id"), withdrawPrefix) || named.text("type") != withdrawType {
		return startRecord{}, false
	}
	if parts.kind != kindArray || !isTag(v.text("tag")) {
		return startRecord{}, false
	}
	r := startRecord{full: v}
	if restored {
		named = v
	}
	r.sequence, _ = count(named.text("sequence"))
	end := -1 // The last sequence of the part before. A gap of one sequence or more follows it.
	for _, part := range parts.items {
		first, okFirst := count(part.text("first"))
		last, okLast := count(part.text("last"))
		if !isObject(part, "first", "last") || !okFirst || !okLast || first <= end+1 || first < 1 || last < first || last >= r.sequence {
			return startRecord{}, false
		}
		r.erased, end = append(r.erased, [2]int{first, last}), last
	}
	s, ok := readState(held.json(), form{second: true, third: true})
	if !ok || held.text("ottam") != "state/2" || s.sequence != r.sequence {
		return startRecord{}, false
	}
	r.state, s.sourced = s, true
	if restored {
		return r, r.restored()
	}
	s.each(func(from *set) { ok = ok && !from.all })
	return r, ok
}

// has tells if the start record says that a sequence is erased.
func (r startRecord) has(sequence int) bool {
	// The parts are in order, so the first part that does not end before the sequence is the one part that can have it.
	at, _ := slices.BinarySearchFunc(r.erased, sequence, func(part [2]int, sequence int) int { return part[1] - sequence })
	return at < len(r.erased) && r.erased[at][0] <= sequence
}

// covered tells if each sequence from 1 to last occurs one time: in present, or in erased of the last start record.
func covered(present []int, starts []startRecord, last int) bool {
	seen := map[int]bool{}
	for _, sequence := range present {
		if sequence < 1 || sequence > last || seen[sequence] {
			return false
		}
		seen[sequence] = true
	}
	erased := startRecord{}
	if len(starts) > 0 {
		erased = starts[len(starts)-1]
	}
	for sequence := 1; sequence <= last; sequence++ {
		if seen[sequence] == erased.has(sequence) {
			return false
		}
	}
	return true
}

// canonical gives the canonical text of a value (G-7).
func canonical(v value) []byte { return ordered(v).json() }

// ordered puts the members of each object in the byte order of their names.
func ordered(v value) value {
	out := v
	out.items, out.members = nil, nil
	for _, item := range v.items {
		out.items = append(out.items, ordered(item))
	}
	for _, m := range v.members {
		m.value = ordered(m.value)
		out.members = append(out.members, m)
	}
	slices.SortFunc(out.members, func(a, b member) int { return compare(a.name, b.name) })
	return out
}

// startTag gives the tag of a start record with no member tag (G-7).
func startTag(key []byte, v value) string { return eventTag(key, canonical(v)) }

// tagged tells if the tag of the start record is correct.
func (r startRecord) tagged(key []byte) bool {
	bare := r.full
	bare.members = slices.DeleteFunc(slices.Clone(bare.members), func(m member) bool { return m.name == "tag" })
	return hmac.Equal([]byte(startTag(key, bare)), []byte(r.full.text("tag")))
}

// Withdraw does the operation withdraw (G-4 to G-8). records has each pass record and each start record of the store, and
// queued has each event of the queue after the withdrawal event, each in the order of the sequences.
func Withdraw(declaration, graph, table, held, queuedEvent []byte, records, queued [][]byte, key []byte) Result {
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	s, ok := readState(held, form{second: true, third: true})
	if !ok {
		return refuse("invalid-state", "state").result()
	}
	named, err := readJSON(queuedEvent)
	field, accepts, ok := withdrawalEvent(named)
	if err != nil || !ok {
		return refuse("invalid-event", "event").result()
	}
	sequence, _ := count(named.text("sequence"))
	if sequence != s.sequence+1 {
		return refuse("out-of-order", "event").result()
	}
	erase, erased, ok := erasedBy(records, s.sequence, func(from value) bool {
		return from.str == "all" || slices.Contains(texts(from), field)
	}, func(start startRecord) bool {
		all := false // Only the state of a restore can have the set all (SL-13).
		start.state.each(func(from *set) { all = all || from.all })
		_, named := start.state.names.at[field]
		return all || named
	})
	if !ok {
		return refuse("invalid-withdrawal-input", "records").result()
	}
	p := &pass{d: d, graph: graph, table: table, s: s, e: &event{id: named.text("id"), sequence: sequence}}
	replaced, ok := p.replaced(field, queued, named.text("time"))
	if !ok {
		return refuse("invalid-withdrawal-input", "queued").result()
	}
	if len(key) != keyBytes {
		return refuse("invalid-key", "key").result()
	}
	if !accepts && s.unknownSources(field) {
		return refuse("sources-unknown", "event").result()
	}
	p.withdraw(field)
	r := Result{Status: "ok", Effects: [][]byte{}, Erase: append(erase, sequence)}
	effects, erases, events := arr(), arr(), arr()
	state := s.json()
	start := obj("ottam", "start/1", "event", obj("id", p.e.id, "type", withdrawType, "sequence", countText(sequence)), "erased", erasedParts(erased), "state", state)
	start = start.with("tag", str(startTag(key, start)))
	r.State, r.Start = state.json(), start.json()
	for _, e := range p.made {
		effects.items, r.Effects = append(effects.items, e.json()), append(r.Effects, e.json().json())
	}
	for _, one := range r.Erase {
		erases.items = append(erases.items, str(countText(one)))
	}
	for _, v := range replaced {
		events.items, r.Queued = append(events.items, v), append(r.Queued, v.json())
	}
	r.json = obj("status", "ok", "effects", effects, "start", start, "erase", erases, "queued", events)
	return r
}

// erasedParts gives the member erased of a start record (G-7).
func erasedParts(erased [][2]int) value {
	parts := arr()
	for _, part := range erased {
		parts.items = append(parts.items, obj("first", countText(part[0]), "last", countText(part[1])))
	}
	return parts
}

// erasedBy checks the records (G-4, check 5). It gives the sequences of the affected records (G-6) and the parts of
// erased of the new start record (G-7). pass tells if a record/3 with this from is affected, and start tells it for a start
// record.
func erasedBy(records [][]byte, last int, pass func(from value) bool, start func(startRecord) bool) (erase []int, erased [][2]int, ok bool) {
	var present []int
	var starts []startRecord
	stays := map[int]bool{}
	for _, data := range records {
		v, err := readJSON(data)
		named, _ := v.get("event")
		if v.text("ottam") == restoreMarker {
			named = v
		} else if err != nil || v.kind != kindObject || !isString(v, "ottam") || !eventMember(named) {
			return nil, nil, false
		}
		sequence, _ := count(named.text("sequence"))
		affected := true
		switch v.text("ottam") {
		case "record/1", "record/2":
		case "record/3":
			from, has := v.get("from")
			if !has || !fromShape(from) {
				return nil, nil, false
			}
			affected = pass(from)
		case "start/1", restoreMarker:
			read, ok := readStart(v)
			if !ok {
				return nil, nil, false
			}
			affected = start(read)
			starts = append(starts, read)
		default:
			return nil, nil, false
		}
		if len(present) > 0 && sequence <= present[len(present)-1] {
			return nil, nil, false
		}
		present, stays[sequence] = append(present, sequence), !affected
		if affected {
			erase = append(erase, sequence)
		}
	}
	if !covered(present, starts, last) {
		return nil, nil, false
	}
	for sequence := 1; sequence <= last; sequence++ {
		switch n := len(erased); {
		case stays[sequence]:
		case n > 0 && erased[n-1][1] == sequence-1:
			erased[n-1][1] = sequence
		default:
			erased = append(erased, [2]int{sequence, sequence})
		}
	}
	return erase, erased, true
}

// replaced gives the event for each affected event of the queue (G-6). It does not change the state.
func (p *pass) replaced(field string, queued [][]byte, time string) ([]value, bool) {
	var out []value
	for i, data := range queued {
		v, err := readJSON(data)
		if sequence, _ := count(v.text("sequence")); err != nil || !envelope(v) || sequence != p.e.sequence+i+1 {
			return nil, false
		}
		e := &event{full: v}
		e.data, _ = v.get("data")
		if plans(e.data) {
			out = append(out, noPlan(v)) // The application made the plan from a state before the withdrawal.
			continue
		}
		for _, kind := range []string{"suggestion", "period", "timer", "result"} {
			if dataShape(kind, e.data) {
				e.kind = kind
			}
		}
		if e.kind == "" {
			continue
		}
		from := (&pass{s: p.s, e: e}).eventSources()
		if !p.s.affected(from, field) {
			continue
		}
		if e.kind == "suggestion" {
			out = append(out, noStep(v))
			continue
		}
		if e.kind == "period" {
			out = append(out, v.with("data", e.data.with("proof", str(noEffect))))
			continue
		}
		out = append(out, obj("id", v.text("id"), "source", "host", "type", "effect-result", "time", time, "sequence", v.text("sequence"),
			"data", obj("effect", noEffect, "result", obj("call", "none"))))
	}
	return out, true
}

// noStep gives a suggestion with no step (G-6).
func noStep(v value) value {
	data, _ := v.get("data")
	return v.with("data", data.with("suggested", arr()))
}

// plans tells if data is the data of a reply, of a display or of a disclosure. Each one can have a plan (G-6).
func plans(data value) bool {
	return dataShape("reply", data) || dataShape("display", data) || dataShape("disclosure", data)
}

// noPlan gives an event with no plan: each array of its data is empty, apart from the chat of a disclosure (G-6).
func noPlan(v value) value {
	data, _ := v.get("data")
	names := []string{"parts", "card"}
	if dataShape("display", data) {
		names = append(names, "function", "output", "chat", "message")
	} else if dataShape("disclosure", data) {
		names = append(names, "message")
	}
	for _, name := range names {
		data = data.with(name, arr())
	}
	return v.with("data", data)
}

// LateSuggestion gives the event that the host uses in place of a suggestion for a rank effect that the state does not
// have, and in place of a reply, a display or a disclosure whose plan is stale (G-8). The second result is false for each other event.
func LateSuggestion(state, event []byte) ([]byte, bool) {
	v, err := readJSON(event)
	data, _ := v.get("data")
	if err == nil && envelope(v) && plans(data) {
		s, ok := readState(state, form{second: true, third: true})
		if after, _ := count(data.text("after")); !ok || after == s.sequence || len(data.list("parts"))+len(data.list("card"))+len(data.list("output"))+len(data.list("message")) == 0 {
			return nil, false
		}
		return noPlan(v).json(), true
	}
	if err != nil || !envelope(v) || !dataShape("suggestion", data) || len(data.list("suggested")) == 0 {
		return nil, false
	}
	s, ok := readState(state, form{second: true, third: true})
	if !ok {
		return nil, false
	}
	rank := data.text("rank")
	if (s.router != nil && s.router.effect == rank) || slices.ContainsFunc(s.effects, func(e effect) bool { return e.id == rank }) {
		return nil, false
	}
	return noStep(v).json(), true
}

// affected tells if a set has the field or is all (G-5).
func (s *state) affected(from set, field string) bool {
	at, ok := s.names.at[field]
	return from.all || (ok && from.has(at))
}

// withdraw makes the new state (G-5).
func (p *pass) withdraw(field string) {
	s := p.s
	s.sourced = true
	gone := func(from set) bool { return s.affected(from, field) }
	for i, r := range s.removed {
		if gone(r.from) || r.field == field {
			s.removed[i] = input{field: r.field, revision: r.revision + 1}
		}
	}
	for _, f := range s.facts {
		if gone(f.from) {
			s.removed = append(s.removed, input{field: f.field, revision: f.revision + 1})
		}
	}
	for _, u := range s.unknown {
		if gone(u.from) {
			s.removed = append(s.removed, input{field: u.field, revision: u.revision + 1})
		}
	}
	slices.SortFunc(s.removed, func(a, b input) int { return compare(a.field, b.field) })
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return gone(f.from) })
	s.unknown = slices.DeleteFunc(s.unknown, func(u unknownAnswer) bool { return gone(u.from) })
	s.proposals = slices.DeleteFunc(s.proposals, func(o proposal) bool { return gone(o.from) })
	s.tasks = slices.DeleteFunc(s.tasks, func(t instance) bool { return gone(t.from) })
	s.timers = slices.DeleteFunc(s.timers, func(t timer) bool { return gone(t.from) })
	s.notifications = slices.DeleteFunc(s.notifications, func(n notification) bool { return gone(n.from) })
	s.effects = slices.DeleteFunc(s.effects, func(e effect) bool { return gone(e.from) })
	s.proofs = slices.DeleteFunc(s.proofs, func(e proof) bool { return gone(e.from) })
	s.turns = nil // HT-7: each turn has the set all.
	if s.router != nil && gone(s.router.from) {
		s.router = nil
	}
	for i := range s.calcs {
		c := &s.calcs[i]
		c.marks = slices.DeleteFunc(c.marks, func(m mark) bool { return gone(m.from) })
		if gone(c.from) {
			// An entry with no declaration is an entry with no result, so calculate replaces it (M-4).
			*c = calcState{id: c.id, marks: c.marks}
		}
	}
	p.rank(set{})
	s.sequence = p.e.sequence
	p.calculate()
	s.removeCompleted()
	s.endTasks()
	s.sort()
}

// Replay4 does the operation replay-4 (G-9, G-10) for a store with a start record. last is the sequence of the last
// commit, as text. It calls no model, no function, no server and no application.
func Replay4(files [][]byte, last []byte, events, records, keys, starts, startKeys [][]byte) Result {
	invalid := func(input string) Result { return refuse("invalid-replay-input", input).result() }
	end, ok := count(string(last))
	if !ok || end == 0 {
		return invalid("last")
	}
	var queued []value
	var present []int
	for _, data := range events {
		v, err := readJSON(data)
		sequence, _ := count(v.text("sequence"))
		if err != nil || !envelope(v) || (len(present) > 0 && sequence <= present[len(present)-1]) {
			return invalid("events")
		}
		queued, present = append(queued, v), append(present, sequence)
	}
	bySequence, ok := matched(records, queued, func(int) form { return form{second: true, third: true} })
	if !ok {
		return invalid("records")
	}
	short := func(key []byte) bool { return len(key) != keyBytes }
	if len(keys) != len(events) || slices.ContainsFunc(keys, short) {
		return invalid("keys")
	}
	var read []startRecord
	for _, data := range starts {
		v, err := readJSON(data)
		r, ok := readStart(v)
		if err != nil || !ok || (len(read) > 0 && r.sequence <= read[len(read)-1].sequence) {
			return invalid("starts")
		}
		read = append(read, r)
	}
	if len(read) == 0 {
		return invalid("starts")
	}
	if len(startKeys) != len(starts) || slices.ContainsFunc(startKeys, short) {
		return invalid("start_keys")
	}
	final, startAt := read[len(read)-1], map[int]startRecord{}
	for i, r := range read {
		if !r.tagged(startKeys[i]) {
			return invalid("starts")
		}
		for _, part := range r.erased {
			for sequence := part[0]; sequence <= part[1]; sequence++ {
				if !final.has(sequence) {
					return invalid("starts")
				}
			}
		}
		startAt[r.sequence], present = r, append(present, r.sequence)
	}
	if !covered(present, read, end) {
		return invalid("starts")
	}
	byDigest := filesByDigest(files)
	held, erased, at := &state{names: &names{}}, false, 0 // With no state, erased says that a withdrawal is the one cause.
	passes := arr()
	for sequence := 1; sequence <= end; sequence++ {
		result, more := "", []any(nil)
		start, isStart := startAt[sequence]
		switch {
		case isStart:
			result, held = "start", start.state
			held.markSent()
		case final.has(sequence):
			result, erased, held = "erased", held != nil || erased, nil
		default:
			i, record := at, bySequence[countText(sequence)]
			at++
			switch {
			case !sameTag(keys[i], events[i], record):
				result, more, held, erased = "different", []any{"part", "event"}, nil, false
			case held == nil && erased:
				result = "state-erased"
			case held == nil:
				result = "inputs-unavailable"
			default:
				held, result, more = replayPass(byDigest, held, events[i], queued[i], record, form{second: true, third: true, key: keys[i]})
				erased = false
			}
		}
		passes.items = append(passes.items, obj(append([]any{"sequence", countText(sequence), "result", result}, more...)...))
	}
	return Result{Status: "ok", json: obj("status", "ok", "passes", passes)}
}
