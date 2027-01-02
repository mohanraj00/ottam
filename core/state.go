package core

import "slices"

// The state of a user (P-6). Each list keeps the order of P-6.

type timer struct {
	id, typ, due string
	set          int
	from         set // The sources of the item (V-2), also in the types below.
}

type notification struct {
	id, task string
	body     value
	from     set
}

type effect struct {
	id, kind    string
	request     value
	declaration string
	state       string
	event       string
	task        string // Only for the kinds deliver and service (F-2).
	reason      string // Only for the state failed (F-2).
	sequence    int    // The sequence of the event of its pass, from the ID (F-3).
	from        set
}

type fact struct {
	field, value string
	revision     int
	source       string
	event        string
	confirmed    string // Only for a fact from a confirmation (A-11).
	from         set
}

type proposal struct {
	event, id, field, value, source string
	from                            set
}

type instance struct {
	id, task, status, event string
	from                    set
}

type router struct {
	effect  string
	state   value
	receipt value
	list    value
	from    set
}

type state struct {
	sequence      int
	timers        []timer
	notifications []notification
	effects       []effect
	facts         []fact
	proposals     []proposal
	tasks         []instance
	calcs         []calcState     // In the byte order of their IDs (M-3).
	proofs        []proof         // In the byte order of the outcomes, then of the services (Q-5).
	turns         []turn          // The last turns of the chats, in the order of their sequences (HT-3).
	agreements    []agreed        // In the byte order of the agreements, then of the chats (AG-5).
	removed       []input         // The next revision of each field whose fact a group removed (A-21).
	unknown       []unknownAnswer // The fields with the answer "I do not know" (A-25).
	items         []item          // The items of the person, in the byte order of the addresses (A-30).
	removedItems  []string        // The addresses of the removed items, in byte order (A-30).
	lists         []completeList  // The lists that the person confirmed, in the byte order of the types (A-31).
	hasCalcs      bool            // The state has the member calculations.
	router        *router         // nil before the first rank result that vazhi accepted (R-8).
	names         *names          // The positions of the paths in the sets of the state.
	sourced       bool            // The state has the marker state/2 and the member sources (V-2).
}

// numbered reads an ID of F-3 or K-2: the letter, the sequence of the event, "-" and a number from 1.
func numbered(id string, letter byte) (int, bool) {
	if len(id) == 0 || id[0] != letter {
		return 0, false
	}
	for i := 1; i < len(id); i++ {
		if id[i] == '-' {
			sequence, ok1 := count(id[1:i])
			number, ok2 := count(id[i+1:])
			return sequence, ok1 && ok2 && number >= 1
		}
	}
	return 0, false
}

// vazhiState tells if v has the form of the vazhi state of S-3: the two arrays of IDs.
func vazhiState(v value) bool {
	met, _ := v.get("met")
	out, _ := v.get("ruled_out")
	if !isObject(v, "met", "ruled_out") || !allStrings(met) || !allStrings(out) {
		return false
	}
	for _, id := range append(texts(met), texts(out)...) {
		if !isID(id) {
			return false
		}
	}
	return true
}

// bodyShape tells if v is an object of strings (T-4).
func bodyShape(v value) bool {
	if v.kind != kindObject {
		return false
	}
	for _, m := range v.members {
		if m.value.kind != kindString {
			return false
		}
	}
	return true
}

// inputsShape tells if v is the array inputs of a request: facts with their revisions and values (M-4, Q-7). Only a request
// with lists can have no input (M-12, Q-20).
func inputsShape(v value, lists []calcItems) bool {
	return v.kind == kindArray && len(v.items)+len(lists) > 0 && !slices.ContainsFunc(v.items, func(v value) bool {
		_, ok := count(v.text("revision"))
		return !isObject(v, "field", "revision", "value") || !isString(v, "field") || !readable(v.text("field"), lists) ||
			!isString(v, "revision") || !ok || !isString(v, "value")
	})
}

// requestShape tells if the request of an effect has the form of its kind (R-2, T-4, M-4, Q-7, Q-10). Only a rank request
// of a state/2 can have the member unavailable.
func requestShape(kind string, request value, sourced bool) bool {
	if kind == "deliver" {
		body, _ := request.get("body")
		return isObject(request, "notification", "body") && isIDMember(request, "notification") && bodyShape(body)
	}
	if kind == "calculate" {
		inputs, _ := request.get("inputs")
		members := []string{"calculation", "digest", "inputs"}
		lists, ok := readCalcItems(request)
		if len(lists) > 0 && sourced {
			members = append(members, "lists")
		}
		return ok && isObject(request, members...) && isIDMember(request, "calculation") && isString(request, "digest") &&
			isDigest(request.text("digest")) && inputsShape(inputs, lists)
	}
	if kind == "service" {
		inputs, _ := request.get("inputs")
		_, key := numbered(request.text("key"), 'e')
		members := []string{"service", "outcome", "period", "key", "inputs"}
		lists, ok := readCalcItems(request)
		if len(lists) > 0 {
			members = append(members, "lists")
		}
		return ok && isObject(request, members...) && isIDMember(request, "service") && isIDMember(request, "outcome") &&
			isString(request, "period") && (request.text("period") == periodOnce || request.text("period") == periodRepeated) && isIDMember(request, "key") && key && inputsShape(inputs, lists)
	}
	inner, _ := request.get("request")
	inState, _ := inner.get("state")
	members := []string{"state", "policy"}
	if steps, has := inner.get("unavailable"); has && sourced {
		if !allStrings(steps) || len(steps.items) == 0 || !inOrder(texts(steps)) || slices.ContainsFunc(texts(steps), func(id string) bool { return !isID(id) }) {
			return false
		}
		members = append(members, "unavailable")
	}
	return isObject(request, "graph", "table", "request") && isString(request, "graph") && isDigest(request.text("graph")) &&
		isString(request, "table") && isDigest(request.text("table")) && isObject(inner, members...) && vazhiState(inState) &&
		isString(inner, "policy") && (inner.text("policy") == "best" || inner.text("policy") == "listed")
}

var effectStates = map[string]bool{"pending": true, "sent": true, "done": true, "failed": true}

var taskStates = map[string]bool{"active": true, "completed": true, "terminated": true}

// inOrder tells if the keys are in byte order with no key two times.
func inOrder(keys []string) bool {
	for i := 1; i < len(keys); i++ {
		if keys[i-1] >= keys[i] {
			return false
		}
	}
	return true
}

// readState reads a state and checks the shape of P-6. Each member has its form, each list has its
// order, and no list has one ID two times. Only a state for pass-2 or pass-3 has a calculation. Only a state for
// pass-3 can be a state/2 (V-4).
func readState(data []byte, f form) (*state, bool) {
	second := f.second
	v, err := readJSON(data)
	if err != nil || v.kind != kindObject || !onlyText(v) || !isString(v, "ottam") || !isString(v, "sequence") {
		return nil, false
	}
	sourced := f.third && v.text("ottam") == "state/2"
	if v.text("ottam") != "state/1" && !sourced {
		return nil, false
	}
	members := []string{"ottam", "sequence", "timers", "notifications", "effects", "facts", "proposals", "tasks"}
	for _, name := range members[2:] {
		if !isArray(v, name) {
			return nil, false
		}
	}
	held, hasRouter := v.get("router")
	if hasRouter {
		members = append(members, "router")
	}
	calcs, hasCalcs := v.get("calculations")
	if hasCalcs && second {
		members = append(members, "calculations")
	}
	removed, hasRemoved := v.get("removed")
	if hasRemoved && second {
		members = append(members, "removed")
	}
	unknown, hasUnknown := v.get("unknown_answers")
	if hasUnknown && sourced {
		members = append(members, "unknown_answers")
	}
	items, hasItems := v.get("items")
	if hasItems && sourced {
		members = append(members, "items")
	}
	removedItems, hasRemovedItems := v.get("removed_items")
	if hasRemovedItems && sourced {
		members = append(members, "removed_items")
	}
	lists, hasLists := v.get("complete_lists")
	if hasLists && sourced {
		members = append(members, "complete_lists")
	}
	proofs, hasProofs := v.get("proofs")
	if hasProofs && sourced {
		members = append(members, "proofs")
	}
	turns, hasTurns := v.get("turns")
	if hasTurns && sourced {
		members = append(members, "turns")
	}
	agreements, hasAgreements := v.get("agreements")
	if hasAgreements && sourced {
		members = append(members, "agreements")
	}
	if sourced {
		members = append(members, "sources")
	}
	if !isObject(v, members...) {
		return nil, false
	}
	s := &state{names: &names{}}
	var ok bool
	if s.sequence, ok = count(v.text("sequence")); !ok {
		return nil, false
	}
	// Before each list with a path, because a path of an item needs its item.
	if !s.readItems(items, removedItems, hasItems, hasRemovedItems) || (hasLists && !s.readLists(lists)) {
		return nil, false
	}
	var keys []string
	for _, t := range v.list("timers") {
		set, valid := count(t.text("set"))
		if !isObject(t, "id", "type", "due", "set") || !isIDMember(t, "id") || len(t.text("id")) > maxTimerID || !isIDMember(t, "type") ||
			!isString(t, "due") || !isTime(t.text("due")) || !isString(t, "set") || !valid {
			return nil, false
		}
		s.timers = append(s.timers, timer{id: t.text("id"), typ: t.text("type"), due: t.text("due"), set: set})
		keys = append(keys, t.text("id"))
	}
	if !inOrder(keys) {
		return nil, false
	}
	keys = nil
	for _, n := range v.list("notifications") {
		body, _ := n.get("body")
		if !isObject(n, "id", "task", "body") || !isIDMember(n, "id") || !isIDMember(n, "task") || !bodyShape(body) {
			return nil, false
		}
		s.notifications = append(s.notifications, notification{id: n.text("id"), task: n.text("task"), body: body})
		keys = append(keys, n.text("id"))
	}
	if !inOrder(keys) {
		return nil, false
	}
	keys = nil
	for _, e := range v.list("effects") {
		item := effect{id: e.text("id"), kind: e.text("kind"), declaration: e.text("declaration"), state: e.text("state"),
			event: e.text("event"), task: e.text("task"), reason: e.text("reason")}
		item.request, _ = e.get("request")
		members := []string{"id", "kind", "request", "declaration", "state", "event"}
		asked := item.kind == "deliver" || item.kind == "service" // F-2: an instance of a task asked for it.
		if asked {
			members = append(members, "task")
		}
		if item.state == "failed" {
			members = append(members, "reason")
		}
		if !isObject(e, members...) {
			return nil, false
		}
		for _, name := range members {
			if name != "request" && !isString(e, name) {
				return nil, false
			}
		}
		var valid bool
		item.sequence, valid = numbered(item.id, 'e')
		if !valid || !isID(item.id) || (item.kind != "rank" && item.kind != "deliver" && !(item.kind == "calculate" && second) && !(item.kind == "service" && sourced)) || !requestShape(item.kind, item.request, sourced) ||
			!isDigest(item.declaration) || !effectStates[item.state] || !isID(item.event) ||
			(asked && !isID(item.task)) || (item.state == "failed" && !isID(item.reason)) {
			return nil, false
		}
		s.effects = append(s.effects, item)
		keys = append(keys, item.id)
	}
	if !inOrder(keys) {
		return nil, false
	}
	keys = nil
	for _, f := range v.list("facts") {
		item := fact{field: f.text("field"), value: f.text("value"), source: f.text("source"), event: f.text("event"), confirmed: f.text("confirmed")}
		members := []string{"field", "value", "revision", "source", "event"}
		if _, confirmed := f.get("confirmed"); confirmed {
			members = append(members, "confirmed")
		}
		if !isObject(f, members...) {
			return nil, false
		}
		for _, name := range members {
			if !isString(f, name) {
				return nil, false
			}
		}
		var valid bool
		item.revision, valid = count(f.text("revision"))
		if !valid || item.revision < 1 || !s.statePath(item.field) || (item.source != "user" && item.source != "model") || !isID(item.event) ||
			(len(members) == 6 && !isID(item.confirmed)) {
			return nil, false
		}
		s.facts = append(s.facts, item)
		keys = append(keys, item.field)
	}
	if !inOrder(keys) {
		return nil, false
	}
	for i, p := range v.list("proposals") {
		if !isObject(p, "event", "id", "field", "value", "source") || !isIDMember(p, "event") || !isIDMember(p, "id") ||
			!isString(p, "field") || !s.statePath(p.text("field")) || !isString(p, "value") || !isString(p, "source") {
			return nil, false
		}
		item := proposal{event: p.text("event"), id: p.text("id"), field: p.text("field"), value: p.text("value"), source: p.text("source")}
		if i > 0 && !proposalBefore(s.proposals[i-1], item) {
			return nil, false
		}
		s.proposals = append(s.proposals, item)
	}
	keys = nil
	for _, t := range v.list("tasks") {
		item := instance{id: t.text("id"), task: t.text("task"), status: t.text("status"), event: t.text("event")}
		_, valid := numbered(item.id, 't')
		if !isObject(t, "id", "task", "status", "event") || !isIDMember(t, "id") || !valid || !isIDMember(t, "task") ||
			!isString(t, "status") || !taskStates[item.status] || !isIDMember(t, "event") {
			return nil, false
		}
		s.tasks = append(s.tasks, item)
		keys = append(keys, item.id)
	}
	if !inOrder(keys) {
		return nil, false
	}
	if hasRemoved {
		if !revisionList(v, "removed") || len(removed.items) == 0 {
			return nil, false
		}
		keys = nil
		for _, item := range removed.items {
			revision, _ := count(item.text("revision"))
			if revision < 2 || s.hasFact(item.text("field")) || !s.statePath(item.text("field")) {
				return nil, false
			}
			s.removed = append(s.removed, input{field: item.text("field"), revision: revision})
			keys = append(keys, item.text("field"))
		}
		if !inOrder(keys) {
			return nil, false
		}
	}
	if hasUnknown && !s.readUnknown(unknown) {
		return nil, false
	}
	if hasCalcs {
		if s.hasCalcs = true; !s.readCalcs(calcs, sourced) {
			return nil, false
		}
	}
	if !s.readProofs(proofs, hasProofs) || (hasTurns && !s.readTurns(turns)) || (hasAgreements && !s.readAgreed(agreements)) {
		return nil, false
	}
	if hasRouter {
		r := &router{effect: held.text("effect")}
		r.state, _ = held.get("state")
		r.receipt, _ = held.get("receipt")
		r.list, _ = held.get("list")
		_, valid := numbered(r.effect, 'e')
		if !isObject(held, "effect", "state", "receipt", "list") || !isIDMember(held, "effect") || !valid || !vazhiState(r.state) ||
			r.receipt.kind != kindObject || r.list.kind != kindArray {
			return nil, false
		}
		s.router = r
	}
	if sourced {
		held, _ := v.get("sources")
		return s, s.readSources(held)
	}
	// V-4: an earlier state has no sources, so the sources of each entry are not known.
	s.each(func(from *set) { *from = set{all: true} })
	return s, true
}

// readUnknown reads the member unknown_answers (A-25), after facts and removed.
func (s *state) readUnknown(v value) bool {
	if v.kind != kindArray || len(v.items) == 0 {
		return false
	}
	var keys []string
	for _, item := range v.items {
		field := item.text("field")
		revision, ok := count(item.text("revision"))
		if !isObject(item, "field", "revision", "event") || !isString(item, "field") || !s.statePath(field) ||
			!isString(item, "revision") || !ok || revision < 1 || !isIDMember(item, "event") || s.revision(field) > 0 {
			return false
		}
		s.unknown = append(s.unknown, unknownAnswer{field: field, revision: revision, event: item.text("event")})
		keys = append(keys, field)
	}
	return inOrder(keys)
}

// unknownList gives the member unknown_answers (A-25).
func (s *state) unknownList() value {
	out := arr()
	for _, u := range s.unknown {
		out.items = append(out.items, obj("field", u.field, "revision", countText(u.revision), "event", u.event))
	}
	return out
}

// maxTimerID is the limit of the ID of a timer (T-1).
const maxTimerID = 32

// proposalBefore gives the order of A-13: the event IDs, then the proposal IDs.
func proposalBefore(a, b proposal) bool {
	return a.event < b.event || (a.event == b.event && a.id < b.id)
}

func (f fact) json() value {
	v := obj("field", f.field, "value", f.value, "revision", countText(f.revision), "source", f.source, "event", f.event)
	if f.confirmed != "" {
		v = v.with("confirmed", str(f.confirmed))
	}
	return v
}

func (e effect) json() value {
	v := obj("id", e.id, "kind", e.kind, "request", e.request, "declaration", e.declaration, "state", e.state, "event", e.event)
	if e.kind == "deliver" || e.kind == "service" {
		v = v.with("task", str(e.task))
	}
	if e.state == "failed" {
		v = v.with("reason", str(e.reason))
	}
	return v
}

func (t instance) json() value {
	return obj("id", t.id, "task", t.task, "status", t.status, "event", t.event)
}

// facts gives the facts as full objects (A-11). With a fact type or the address of an item, it gives only
// the facts of that type or of that item.
func (s *state) factList(of string) value {
	out := arr()
	for _, f := range s.facts {
		if of == "" || scope(f.field) == of {
			out.items = append(out.items, f.json())
		}
	}
	return out
}

// set writes an admitted value to its field (A-12). It gives the revision of the field, and it tells if the
// revision is new. An equal value does not change the fact.
func (s *state) set(f fact) (int, bool) {
	// A-11: the facts stay in the byte order of the paths. A later call of this pass reads them.
	at, held := slices.BinarySearchFunc(s.facts, f.field, func(h fact, field string) int { return compare(h.field, field) })
	switch {
	case !held:
		// A-21, A-25: a field whose fact went out, or that has an unknown answer, has an earlier revision.
		f.revision = s.take(f.field)
		s.facts = slices.Insert(s.facts, at, f)
	case s.facts[at].value == f.value:
		return s.facts[at].revision, false
	default:
		f.revision = s.facts[at].revision + 1
		s.facts[at] = f
	}
	return f.revision, true
}

// revisions gives each fact by its field and its revision (L-3).
func (s *state) revisions() value {
	out := arr()
	for _, f := range s.facts {
		out.items = append(out.items, obj("field", f.field, "revision", countText(f.revision)))
	}
	return out
}

// removeCompleted removes each done and each failed effect, apart from the rank effect with the largest
// sequence of its event (F-8).
func (s *state) removeCompleted() {
	last := 0
	for _, e := range s.effects {
		if e.kind == "rank" {
			last = max(last, e.sequence)
		}
	}
	s.effects = slices.DeleteFunc(s.effects, func(e effect) bool {
		return (e.state == "done" || e.state == "failed") && !(e.kind == "rank" && e.sequence == last)
	})
}

// endTasks removes each instance that is not active (K-7).
func (s *state) endTasks() {
	s.tasks = slices.DeleteFunc(s.tasks, func(t instance) bool { return t.status != "active" })
}

// endProposals removes each open proposal of an earlier event whose field has an open proposal of this event (A-22).
func (s *state) endProposals(event string) {
	offered := map[string]bool{}
	for _, o := range s.proposals {
		if o.event == event {
			offered[o.field] = true
		}
	}
	s.proposals = slices.DeleteFunc(s.proposals, func(o proposal) bool { return o.event != event && offered[o.field] })
}

// removeLostNotifications removes each notification that no effect with an open result names (T-9). An
// earlier pass of the operation pass can leave one.
func (s *state) removeLostNotifications() {
	s.notifications = slices.DeleteFunc(s.notifications, func(n notification) bool {
		return !slices.ContainsFunc(s.effects, func(e effect) bool {
			return e.kind == "deliver" && (e.state == "pending" || e.state == "sent") && e.request.text("notification") == n.id
		})
	})
}

// sort puts each list in the order of P-6.
func (s *state) sort() {
	slices.SortFunc(s.timers, func(a, b timer) int { return compare(a.id, b.id) })
	slices.SortFunc(s.notifications, func(a, b notification) int { return compare(a.id, b.id) })
	slices.SortFunc(s.effects, func(a, b effect) int { return compare(a.id, b.id) })
	slices.SortFunc(s.facts, func(a, b fact) int { return compare(a.field, b.field) })
	slices.SortFunc(s.proposals, func(a, b proposal) int {
		if a.event != b.event {
			return compare(a.event, b.event)
		}
		return compare(a.id, b.id)
	})
	slices.SortFunc(s.tasks, func(a, b instance) int { return compare(a.id, b.id) })
	slices.SortFunc(s.proofs, func(a, b proof) int { return compare(a.pair(), b.pair()) })
}

// compare gives the byte order of two strings (N-2, vazhi N-6).
func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// json gives the state as a JSON value (P-6).
func (s *state) json() value {
	timers, notifications, effects, proposals, tasks := arr(), arr(), arr(), arr(), arr()
	for _, t := range s.timers {
		timers.items = append(timers.items, obj("id", t.id, "type", t.typ, "due", t.due, "set", countText(t.set)))
	}
	for _, n := range s.notifications {
		notifications.items = append(notifications.items, obj("id", n.id, "task", n.task, "body", n.body))
	}
	for _, e := range s.effects {
		effects.items = append(effects.items, e.json())
	}
	for _, p := range s.proposals {
		proposals.items = append(proposals.items, obj("event", p.event, "id", p.id, "field", p.field, "value", p.value, "source", p.source))
	}
	for _, t := range s.tasks {
		tasks.items = append(tasks.items, t.json())
	}
	v := obj("ottam", "state/1", "sequence", countText(s.sequence), "timers", timers, "notifications", notifications,
		"effects", effects, "facts", s.factList(""), "proposals", proposals, "tasks", tasks)
	if s.router != nil {
		v = v.with("router", obj("effect", s.router.effect, "state", s.router.state, "receipt", s.router.receipt, "list", s.router.list))
	}
	if s.hasCalcs {
		v = v.with("calculations", calcList(s.calcs, true))
	}
	if len(s.proofs) > 0 {
		proofs := arr()
		for _, e := range s.proofs {
			proofs.items = append(proofs.items, e.json())
		}
		v = v.with("proofs", proofs)
	}
	if len(s.turns) > 0 {
		turns := arr()
		for _, t := range s.turns {
			turns.items = append(turns.items, t.json())
		}
		v = v.with("turns", turns)
	}
	if len(s.agreements) > 0 {
		v = v.with("agreements", s.agreedList())
	}
	if len(s.removed) > 0 {
		removed := arr()
		for _, r := range s.removed {
			removed.items = append(removed.items, obj("field", r.field, "revision", countText(r.revision)))
		}
		v = v.with("removed", removed)
	}
	if len(s.unknown) > 0 {
		v = v.with("unknown_answers", s.unknownList())
	}
	if len(s.items) > 0 {
		v = v.with("items", s.itemList())
	}
	if len(s.removedItems) > 0 {
		v = v.with("removed_items", strs(s.removedItems))
	}
	if len(s.lists) > 0 {
		v = v.with("complete_lists", s.listsValue())
	}
	if s.sourced {
		v = v.with("ottam", str("state/2")).with("sources", s.sources())
	}
	return v
}
