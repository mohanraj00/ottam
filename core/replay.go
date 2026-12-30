package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// tagPrefix is the start of the tag of an event (L-5).
const tagPrefix = "hmac-sha256:"

// eventTag gives the tag of the exact bytes of an event with the key of its pass (L-5).
func eventTag(key, event []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(event)
	return tagPrefix + hex.EncodeToString(mac.Sum(nil))
}

// isTag tells if s has the form of a tag: the prefix and 64 lowercase hex digits.
func isTag(s string) bool { return hasPrefix(s, tagPrefix) && isDigest("sha256:"+s[len(tagPrefix):]) }

// The members of a pass record that each record has (L-1), and the members that only some records have.
var (
	recordAlways = []string{"ottam", "event", "declaration", "reads", "calls", "effects", "tasks", "facts", "needs", "codes"}
	recordSome   = []string{"router", "admission", "action", "suggestion", "result", "ranked", "vazhi_reason", "router_after"}
	// The members that the part record of Y-4 compares, in the order of the table of L-1.
	recordOthers = []string{"event", "declaration", "reads", "router", "calls", "admission", "action", "suggestion", "result",
		"vazhi_reason", "effects", "tasks", "router_after", "codes", "calculations", "check_failures", "from"}
)

// eachObject tells if the member is an array of objects with exactly these members, each a string.
func eachObject(v value, name string, members ...string) bool {
	if !isArray(v, name) {
		return false
	}
	for _, item := range v.list(name) {
		if !isObject(item, members...) {
			return false
		}
		for _, m := range members {
			if !isString(item, m) {
				return false
			}
		}
	}
	return true
}

// revisionList tells if the member has the form of reads and of facts (L-1, L-3).
func revisionList(v value, name string) bool {
	if !eachObject(v, name, "field", "revision") {
		return false
	}
	for _, item := range v.list(name) {
		if _, ok := count(item.text("revision")); !ok || !isFieldPath(item.text("field")) {
			return false
		}
	}
	return true
}

// eventMember tells if v has the form of the member event of a pass record (L-1).
func eventMember(v value) bool {
	_, ok := count(v.text("sequence"))
	return isObject(v, "id", "type", "sequence") && isIDMember(v, "id") && isIDMember(v, "type") && isString(v, "sequence") && ok
}

// recordShape tells if v has the shape of a pass record for a replay (Y-2, Y-11): the marker, each member
// that each record has, no member that L-1 and L-4 do not name, and the form of each value. f gives the
// operation of the record.
func recordShape(v value, f form) bool {
	if v.kind != kindObject || !onlyText(v) {
		return false
	}
	always, some, marker := recordAlways, recordSome, "record/1"
	if f.second {
		some = slices.Concat(recordSome, []string{"calculations", "check_failures"})
		if _, has := v.get("check_failures"); has && !eachObject(v, "check_failures", "field", "code") {
			return false
		}
		if list, has := v.get("calculations"); has && !calcListShape(list, false) {
			return false
		}
		always, marker = append(slices.Clone(recordAlways), "event_tag"), "record/2"
		if !isString(v, "event_tag") || !isTag(v.text("event_tag")) {
			return false
		}
	}
	if f.third {
		if from, has := v.get("from"); !has || !fromShape(from) {
			return false
		}
		always, marker = append(always, "from"), "record/3"
	}
	for _, name := range always {
		if _, ok := v.get(name); !ok {
			return false
		}
	}
	for _, m := range v.members {
		known := false
		for _, name := range slices.Concat(always, some) {
			known = known || m.name == name
		}
		if !known {
			return false
		}
	}
	named, _ := v.get("event")
	if !isString(v, "ottam") || v.text("ottam") != marker || !eventMember(named) {
		return false
	}
	pinned, _ := v.get("declaration")
	if !isObject(pinned, "version", "digest") || !isIDMember(pinned, "version") || !isString(pinned, "digest") || !isDigest(pinned.text("digest")) {
		return false
	}
	if !revisionList(v, "reads") || !revisionList(v, "facts") || !eachObject(v, "effects", "id", "kind") ||
		!eachObject(v, "tasks", "id", "task", "status") || !isArray(v, "calls") {
		return false
	}
	for _, entry := range v.list("calls") {
		input, _ := entry.get("input")
		_, decoded := decodeBase64(entry.text("output_bytes"))
		bytes := isObject(entry, "call", "input", "output_bytes") && isString(entry, "output_bytes") && decoded
		if !(bytes || isObject(entry, "call", "input", "output")) || !isString(entry, "call") || input.kind != kindObject {
			return false
		}
	}
	for _, name := range []string{"needs", "codes"} {
		if list, _ := v.get(name); !allStrings(list) {
			return false
		}
	}
	for _, name := range []string{"router", "result", "router_after", "vazhi_reason"} {
		if _, has := v.get(name); has && !isIDMember(v, name) {
			return false
		}
	}
	for _, name := range []string{"action", "suggestion"} {
		if m, has := v.get(name); has && m.kind != kindObject {
			return false
		}
	}
	if list, has := v.get("admission"); has {
		if list.kind != kindArray {
			return false
		}
		for _, entry := range list.items {
			if entry.kind != kindObject {
				return false
			}
		}
	}
	if ranked, has := v.get("ranked"); has && (!isObject(ranked, "list", "limited") || !isArray(ranked, "list") || !isArray(ranked, "limited")) {
		return false
	}
	return true
}

// sameMember tells if a member is equal in the two records, or is not present in each record.
func sameMember(a, b value, name string) bool {
	x, hasX := a.get(name)
	y, hasY := b.get(name)
	return hasX == hasY && (!hasX || same(x, y))
}

// difference compares the new record with the stored record (Y-4, rows 3 to 8). It gives the first
// part that is not equal, as the members of the result of Y-7, or nil.
func difference(fresh, stored, queued value, graph, table []byte) []any {
	if len(fresh.list("calls")) != len(stored.list("calls")) {
		return []any{"part", "call-count"}
	}
	for _, part := range []string{"facts", "needs"} {
		if !sameMember(fresh, stored, part) {
			return []any{"part", part}
		}
	}
	x, hasX := fresh.get("ranked")
	y, hasY := stored.get("ranked")
	if hasX != hasY {
		return []any{"part", "ranked-list"}
	}
	if hasX {
		if !sameMember(x, y, "list") {
			return []any{"part", "ranked-list"}
		}
		// Y-5: the call has the pending receipt of the recorded result. The new record has the member
		// ranked, so the event is a result event with that receipt.
		data, _ := queued.get("data")
		result, _ := data.get("result")
		receipt, _ := result.get("receipt")
		if routed := routerReplay(graph, table, receipt); !routed.ok {
			return []any{"part", "ranked-list", "vazhi_reason", routed.reason}
		}
		if !sameMember(x, y, "limited") {
			return []any{"part", "limited-list"}
		}
	}
	for _, name := range recordOthers {
		if !sameMember(fresh, stored, name) {
			return []any{"part", "record", "member", name}
		}
	}
	return nil
}

// pinnedFiles finds the files of a pass (Y-3): the declaration by its digest, then the graph and the
// table that the declaration names.
func pinnedFiles(files map[string][]byte, stored value) (declaration, graph, table []byte, ok bool) {
	pinned, _ := stored.get("declaration")
	if declaration, ok = files[pinned.text("digest")]; !ok {
		return nil, nil, nil, false
	}
	top, err := readJSON(declaration)
	if err != nil || top.kind != kindObject || !isString(top, "graph") || !isDigest(top.text("graph")) ||
		!isString(top, "table") || !isDigest(top.text("table")) {
		return nil, nil, nil, false
	}
	graph, hasGraph := files[top.text("graph")]
	table, hasTable := files[top.text("table")]
	return declaration, graph, table, hasGraph && hasTable
}

// span is the range of replay-2 (Y-11): the passes after the sequence after, with one key for each pass. For replay-3,
// the passes after the sequence sourced are passes of pass-3 (V-10). operation is the last operation of the history.
type span struct {
	operation      form
	after, sourced int
	keys           [][]byte
}

// form gives the operation of the pass with this sequence, with its key when there is one.
func (r span) form(sequence int) form {
	f := form{second: sequence > r.after, third: sequence > r.sourced}
	if at := sequence - r.after - 1; f.second && at < len(r.keys) {
		f.key = r.keys[at]
	}
	return f
}

// Replay does the operation replay (Y-1 to Y-8). files has the bytes of each declaration, graph and
// table. events has the events of the store in the order of their sequence, and records has the pass
// record of each event. The replay calls no model, no function, no server and no application.
func Replay(files, events, records [][]byte) Result {
	queued, fault := replayEvents(events)
	if fault != nil {
		return fault.result()
	}
	return replay(files, events, records, queued, span{after: len(events), sourced: len(events)})
}

// Replay2 does the operation replay-2 (Y-11 to Y-13). after is the count of the last pass before the
// range, as text, and keys has the key of each pass of the range. Each earlier pass gets the rules of Replay.
func Replay2(files, events, records [][]byte, after []byte, keys [][]byte) Result {
	return replayRange(files, events, records, after, nil, keys, form{second: true})
}

// Replay3 does the operation replay-3 (V-10). It is Replay2 for a history whose last passes are passes of Pass3. sourced
// is the count of the last pass before them, as text.
func Replay3(files, events, records [][]byte, after, sourced []byte, keys [][]byte) Result {
	return replayRange(files, events, records, after, sourced, keys, form{second: true, third: true})
}

func replayRange(files, events, records [][]byte, after, sourced []byte, keys [][]byte, operation form) Result {
	queued, fault := replayEvents(events)
	if fault != nil {
		return fault.result()
	}
	last, ok := count(string(after))
	if !ok || last > len(events) {
		return refuse("invalid-replay-input", "after").result()
	}
	first := len(events)
	if operation.third {
		if first, ok = count(string(sourced)); !ok || first < last || first >= len(events) {
			return refuse("invalid-replay-input", "sourced").result()
		}
	}
	legacy := false
	for _, data := range records {
		v, err := readJSON(data)
		named, _ := v.get("event")
		sequence, _ := count(named.text("sequence"))
		if err != nil || !eventMember(named) {
			return refuse("invalid-replay-input", "records").result()
		}
		legacy = legacy || (sequence > last && v.text("ottam") == "record/1")
	}
	if legacy {
		return refuse("legacy-record", "records").result()
	}
	return replay(files, events, records, queued, span{operation: operation, after: last, sourced: first, keys: keys})
}

// replayEvents reads the events of a replay and checks their envelope and their order (Y-2).
func replayEvents(events [][]byte) ([]value, *refusal) {
	queued := make([]value, 0, len(events))
	for i, data := range events {
		v, err := readJSON(data)
		if sequence, _ := count(v.text("sequence")); err != nil || !envelope(v) || sequence != i+1 {
			return nil, refuse("invalid-replay-input", "events")
		}
		queued = append(queued, v)
	}
	return queued, nil
}

// replay does the checks of the records and of the keys, and then the replay of each pass.
func replay(files, events, records [][]byte, queued []value, r span) Result {
	bySequence := map[string]value{}
	stored := make([]value, 0, len(records))
	for _, data := range records {
		v, err := readJSON(data)
		named, _ := v.get("event")
		sequence, _ := count(named.text("sequence"))
		if err != nil || !recordShape(v, r.form(sequence)) {
			return refuse("invalid-replay-input", "records").result()
		}
		stored = append(stored, v)
	}
	// The events and the records match one to one by id, type and sequence (Y-2).
	for _, v := range stored {
		named, _ := v.get("event")
		bySequence[named.text("sequence")] = v
	}
	if len(stored) != len(queued) || len(bySequence) != len(queued) {
		return refuse("invalid-replay-input", "records").result()
	}
	for _, v := range queued {
		record, ok := bySequence[v.text("sequence")]
		named, _ := record.get("event")
		if !ok || named.text("id") != v.text("id") || named.text("type") != v.text("type") {
			return refuse("invalid-replay-input", "records").result()
		}
	}
	if r.operation.second {
		if len(events) == r.after {
			return refuse("empty-replay", "events").result()
		}
		if len(r.keys) != len(events)-r.after || slices.ContainsFunc(r.keys, func(key []byte) bool { return len(key) != keyBytes }) {
			return refuse("invalid-replay-input", "keys").result()
		}
	}
	byDigest := map[string][]byte{}
	for _, data := range files {
		byDigest[digest(data)] = data
	}
	// Y-3: the replay starts from the state with the sequence 0 and no other entry.
	held := &state{names: &names{}}
	passes := arr()
	for i, v := range queued {
		sequence := v.text("sequence")
		record := bySequence[sequence]
		entry := func(result string, more ...any) {
			passes.items = append(passes.items, obj(append([]any{"sequence", sequence, "result", result}, more...)...))
		}
		// Y-8: with no state before the pass, the replay does not find the files and does not run pass.
		if held == nil {
			entry("inputs-unavailable")
			continue
		}
		declaration, graph, table, ok := pinnedFiles(byDigest, record)
		if !ok {
			held = nil
			entry("inputs-unavailable")
			continue
		}
		open := func() (caller, int, bool) {
			entries := record.list("calls")
			return listCaller{entries: entries, replay: true}, len(entries), true
		}
		f := r.form(i + 1)
		// Y-12: a different tag stops the replay of the pass before the operation of the pass.
		if f.second {
			if !hmac.Equal([]byte(eventTag(f.key, events[i])), []byte(record.text("event_tag"))) {
				held = nil
				entry("different", "part", "event")
				continue
			}
		}
		t, fault := runPass(declaration, graph, table, held.json().json(), events[i], open, true, f)
		switch {
		case fault != nil:
			held = nil
			entry("different", "part", "pass", "code", fault.reason)
			continue
		case t.stopped > 0:
			held = nil
			entry("different", "part", "call-stopped", "position", countText(t.stopped))
			continue
		}
		if different := difference(t.record, record, v, graph, table); different != nil {
			entry("different", different...)
		} else {
			entry("equal")
		}
		// F-5: the host wrote sent for each pending effect before the next pass.
		held = t.state
		for at := range held.effects {
			if held.effects[at].state == "pending" {
				held.effects[at].state = "sent"
			}
		}
	}
	result := obj("status", "ok")
	if r.operation.second {
		result = result.with("after", str(countText(r.after)))
	}
	if r.operation.third {
		result = result.with("sourced", str(countText(r.sourced)))
	}
	return Result{Status: "ok", json: result.with("passes", passes)}
}
