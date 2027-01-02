package core

import (
	"encoding/base64"
	"slices"
)

// Application is the application of P-8. The core calls it only through these three calls. Each input
// is one JSON object, and each result is the output bytes. Each call must be a pure function of its
// input: it reads no clock, no random source, no file and no network, and it changes nothing.
type Application interface {
	// Decide is the decision on the admission of one value (A-8).
	Decide(input []byte) []byte
	// Authorize is the decision on the actor and the tenant of an action (U-3).
	Authorize(input []byte) []byte
	// Script is the script call of the task with this ID (T-6, K-4).
	Script(task string, input []byte) []byte
}

// GroupDecider is an Application that also decides on a group of changes (A-18). The core refuses each
// group for an application that does not have it.
type GroupDecider interface {
	DecideGroup(input []byte) []byte
}

// The kinds of a call. The record names a call of the kind script by the ID of its task (L-1).
const (
	callDecide    = "decide"
	callGroup     = "decide-group"
	callAuthorize = "authorize"
	callScript    = "script"
)

// output is the output of one call: the bytes, or a JSON value from the JSON form of pass (P-8).
type output struct {
	parsed bool
	value  value
	bytes  []byte
}

// caller gives the output of each call. position counts the calls of the pass from 1. name is the name
// of the call in the record. The second result is false when the caller has no output for this call.
type caller interface {
	next(position int, kind, name string, input value) (output, bool)
}

type applicationCaller struct{ application Application }

func (c applicationCaller) next(_ int, kind, name string, input value) (output, bool) {
	switch {
	case c.application == nil:
		// With no application, each call has an empty output, and the core refuses that output.
		return output{}, true
	case kind == callDecide:
		return output{bytes: c.application.Decide(input.json())}, true
	case kind == callGroup:
		if a, ok := c.application.(GroupDecider); ok {
			return output{bytes: a.DecideGroup(input.json())}, true
		}
		return output{}, true
	case kind == callAuthorize:
		return output{bytes: c.application.Authorize(input.json())}, true
	}
	return output{bytes: c.application.Script(name, input.json())}, true
}

// listCaller uses entry n of the input calls for call n (P-8). In a replay, the entries are the
// member calls of the stored record, and each entry also has the name and the input of its call (Y-3).
type listCaller struct {
	entries []value
	replay  bool
}

func (c listCaller) next(position int, _, name string, input value) (output, bool) {
	if position > len(c.entries) {
		return output{}, false
	}
	entry := c.entries[position-1]
	if recorded, _ := entry.get("input"); c.replay && (entry.text("call") != name || !same(recorded, input)) {
		return output{}, false
	}
	if v, ok := entry.get("output"); ok {
		return output{parsed: true, value: v}, true
	}
	data, _ := decodeBase64(entry.text("output_bytes"))
	return output{bytes: data}, true
}

// decodeBase64 reads base64 with padding (RFC 4648, section 4). It permits no other byte.
func decodeBase64(s string) ([]byte, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' || s[i] == '\n' {
			return nil, false
		}
	}
	data, err := base64.StdEncoding.Strict().DecodeString(s)
	return data, err == nil
}

// callsShape reads the input calls and checks the shape of P-8 (P-5, check 5).
func callsShape(data []byte) ([]value, bool) {
	v, err := readJSON(data)
	if err != nil || v.kind != kindArray {
		return nil, false
	}
	for _, entry := range v.items {
		if isObject(entry, "output") {
			continue
		}
		_, ok := decodeBase64(entry.text("output_bytes"))
		if !isObject(entry, "output_bytes") || !isString(entry, "output_bytes") || !ok {
			return nil, false
		}
	}
	return v.items, true
}

// form is the operation of a pass: pass with the zero value, or pass-2 with its key (P-12). third is for pass-3,
// which also has second, because it has the rules of pass-2 (V-1).
type form struct {
	second, third bool
	key           []byte
}

// keyBytes is the length of the key of a pass (P-12).
const keyBytes = 32

// pass is the work of one pass. Each change goes to its own copy of the state.
type pass struct {
	d      *declaration
	graph  []byte
	table  []byte
	s      *state
	e      *event
	source caller
	replay bool
	form   form
	queued []byte // The exact bytes of the event (P-14).

	calls   []value // The entries of the member calls of the record (L-1).
	halted  bool    // A fault of the calls ended the pass (P-8, Y-3).
	stopped int     // In a replay: the position of the call that stopped the pass.

	event  set // The sources of the event (V-5).
	from   set // The union of the sets of the event and of the calls (V-9).
	caused set // The union of the sets of the new revisions of the pass (V-7).

	open        []proposal // The open proposals of the state before the pass (A-9).
	made        []effect
	started     int
	revised     bool
	proved      bool   // The pass changed an entry of proofs (Q-10).
	period      *value // The member period of the record (Q-18).
	agreed      *value // The member agreement of the record (AG-6).
	disclosed   *value // The member disclosure of the record (DG-6).
	settled     bool   // A decision calculation got a value or failed (Q-15).
	codes       []string
	admission   []value
	failures    []value // The entries of checks that failed (L-6).
	offers      []mark  // The results of the admission that change a mark (M-7).
	action      *value
	suggestion  *value
	planned     *value // The member reply of the record (Z-5).
	displayed   *value // The member display of the record (DS-5).
	ranked      *value
	vazhiReason string
}

// call makes one call of the application (P-8). accept tells if the core accepts the output. The
// second result is false when the core refused the output, or when the pass halted. from is the set of the call (V-6).
func (p *pass) call(kind, name string, input value, from set, accept func(value) bool) (value, bool) {
	p.from = union(p.from, from)
	position := len(p.calls) + 1
	out, ok := p.source.next(position, kind, name, input)
	if !ok {
		p.halted = true
		if p.replay {
			p.stopped = position
		}
		return value{}, false
	}
	if out.parsed {
		// A JSON value has no exact bytes for the record, so a refused value is a fault of the input.
		if !accept(out.value) {
			p.halted = true
			return value{}, false
		}
		p.calls = append(p.calls, obj("call", name, "input", input, "output", out.value))
		return out.value, true
	}
	v, err := readJSON(out.bytes)
	if err != nil || !accept(v) {
		p.calls = append(p.calls, obj("call", name, "input", input, "output_bytes", base64.StdEncoding.EncodeToString(out.bytes)))
		return value{}, false
	}
	p.calls = append(p.calls, obj("call", name, "input", input, "output", v))
	return v, true
}

// decisionShape gives the check of the output of decide (A-8) or of authorize (U-3).
func decisionShape(yes, no string) func(value) bool {
	return func(v value) bool {
		if !isString(v, "decision") {
			return false
		}
		if isObject(v, "decision") {
			return v.text("decision") == yes
		}
		return isObject(v, "decision", "code") && v.text("decision") == no && isIDMember(v, "code")
	}
}

// gate does the checks 1 to 4 of A-5. It gives the code of the first check that fails. s has the items: the state of the
// pass, or the state after the group of the value.
func (p *pass) gate(path, offered, source string, s *state) string {
	f := p.d.field(path)
	if f == nil {
		return "unknown-field"
	}
	if code := s.pathCode(path, nil); code != "" {
		return code
	}
	if code := f.check(offered); code != "" {
		return code
	}
	if f.kind == typeItem {
		if code := s.addressCode(offered, nil); code != "" {
			return code
		}
	}
	if !slices.Contains(f.sources, source) {
		return "source-not-permitted"
	}
	return ""
}

// check does the checks 2 and 3 of A-5: the form of the type, the number of decimals (A-26) and the range (A-6).
func (f *field) check(offered string) string {
	switch f.kind {
	case "decimal":
		n, ok := decimal(offered)
		if !ok {
			return "wrong-type"
		}
		if f.scale != "" && countText(decimals(offered)) != f.scale {
			return "wrong-scale"
		}
		if n < f.min || n > f.max {
			return "out-of-range"
		}
	case "text":
		if len(offered) < f.minLength || len(offered) > f.maxLength {
			return "out-of-range"
		}
	case "choice":
		if !slices.Contains(f.values, offered) {
			return "out-of-range"
		}
	case typeItem:
		if !isItemAddress(offered) {
			return "wrong-type"
		}
		if scope(offered) != f.selects {
			return "out-of-range"
		}
	}
	return ""
}

// decide makes the call decide (A-8). It gives the code of a refusal, the code of the application and the set of the
// call (V-6). offer is the set of the offer.
func (p *pass) decide(path, offered, source string, offer set) (string, string, set) {
	of := scope(path) // The fact type, or the item (A-8).
	from := union(offer, p.s.factSources(of))
	input := obj("field", path, "value", offered, "source", source, "event", p.e.id, "facts", p.s.factList(of))
	out, ok := p.call(callDecide, callDecide, input, from, decisionShape("admit", "refuse"))
	switch {
	case !ok:
		return "invalid-decision-output", "", from
	case out.text("decision") == "refuse":
		return "refused-by-application", out.text("code"), from
	}
	return "", "", from
}

// settle writes the result of one proposal or one confirmation to its entry (A-10, A-12, A-14). The set of admitted is
// the set of its decide call, or of its field when the gate made no call (V-7).
func (p *pass) settle(entry value, code, applicationCode string, admitted fact) {
	// M-7: a refused proposal of the user gives a mark, and each admitted value removes it.
	if code == "" || admitted.source == "user" {
		p.offers = append(p.offers, mark{field: admitted.field, event: p.e.id, code: code, from: admitted.from})
	}
	if code != "" {
		entry = entry.with("result", str("refused")).with("code", str(code))
		if code == "refused-by-application" {
			entry = entry.with("application_code", str(applicationCode))
		}
		p.admission = append(p.admission, entry)
		return
	}
	revision, changed := p.s.set(admitted)
	if changed {
		p.revised, p.caused = true, union(p.caused, admitted.from)
	}
	p.admission = append(p.admission, entry.with("result", str("admitted")).with("revision", str(countText(revision))))
}

// admit is the admission gate for a submission (A-4): each proposal, then each confirmation.
func (p *pass) admit() {
	p.admission = []value{}
	for _, item := range p.e.data.list("proposals") {
		id, path, offered, source := item.text("id"), item.text("field"), item.text("value"), item.text("source")
		entry := obj("event", p.e.id, "proposal", id, "field", path)
		code, applicationCode, from := p.gate(path, offered, source, p.s), "", p.s.names.field(path)
		if code == "" && source == "model" {
			// A-7: the proposal of a model stays open until the user confirms it.
			p.s.proposals = append(p.s.proposals, proposal{event: p.e.id, id: id, field: path, value: offered, source: source, from: from})
			p.admission = append(p.admission, entry.with("result", str("proposed")))
			continue
		}
		if code == "" {
			if code, applicationCode, from = p.decide(path, offered, source, from); p.halted {
				return
			}
		}
		p.settle(entry, code, applicationCode, fact{field: path, value: offered, source: source, event: p.e.id, from: from})
	}
	for _, item := range p.e.data.list("confirms") {
		named := func(o proposal) bool { return o.event == item.text("event") && o.id == item.text("proposal") }
		at := slices.IndexFunc(p.open, named)
		entry := obj("event", item.text("event"), "proposal", item.text("proposal"))
		if at < 0 {
			p.admission = append(p.admission, entry.with("result", str("refused")).with("code", str("unknown-proposal")))
			continue
		}
		// A-9: the proposal closes when check 1 passes, also when a later check fails.
		p.s.proposals = slices.DeleteFunc(p.s.proposals, named)
		o := p.open[at]
		code, applicationCode, from := p.gate(o.field, o.value, o.source, p.s), "", union(p.s.names.field(o.field), o.from)
		if code == "" {
			if code, applicationCode, from = p.decide(o.field, o.value, "model", from); p.halted {
				return
			}
		}
		p.settle(entry.with("field", str(o.field)), code, applicationCode,
			fact{field: o.field, value: o.value, source: "model", event: o.event, confirmed: p.e.id, from: from})
	}
	if p.form.third {
		p.s.endProposals(p.e.id)
	}
}

// met gives the outcomes of the needs with the status met, in byte order (S-1, S-2, Q-4).
func (p *pass) met() []string {
	have := p.s.paths()
	out := []string{}
	for _, rule := range p.d.needs {
		if rule.calculation != "" {
			if p.decided(rule) {
				out = append(out, rule.outcome)
			}
			continue
		}
		if rule.service != "" {
			if status, _ := p.proofStatus(rule); status == "proved" {
				out = append(out, rule.outcome)
			}
			continue
		}
		if p.s.stated(rule, have) {
			out = append(out, rule.outcome)
		}
	}
	slices.Sort(out)
	return out
}

// vazhiState gives the vazhi state of S-3.
func (p *pass) vazhiState() value { return obj("met", strs(p.met()), "ruled_out", arr()) }

// nextEffect gives the ID of the next effect of the pass (F-3).
func (p *pass) nextEffect() string {
	return "e" + countText(p.e.sequence) + "-" + countText(len(p.made)+1)
}

// effect writes one effect record with the state pending (F-2, F-3, F-4).
func (p *pass) effect(e effect) {
	e.id = p.nextEffect()
	e.declaration, e.state, e.event, e.sequence = p.d.digest, "pending", p.e.id, p.e.sequence
	p.made = append(p.made, e)
	p.s.effects = append(p.s.effects, e)
}

// start starts an instance of a task (K-2, K-3). It gives the position of the instance.
func (p *pass) start(task string) int {
	p.started++
	id := "t" + countText(p.e.sequence) + "-" + countText(p.started)
	p.s.tasks = append(p.s.tasks, instance{id: id, task: task, status: "active", event: p.e.id})
	return len(p.s.tasks) - 1
}

func (p *pass) active(task string) int {
	return slices.IndexFunc(p.s.tasks, func(t instance) bool { return t.task == task && t.status == "active" })
}

// listen gives the event to each listener of its type, in the order of the declaration (P-10, K-5).
// The event of a refused action or of a refused suggestion gets no call of listen (U-2, U-6).
func (p *pass) listen(except string) {
	for _, task := range p.d.events[p.e.typ].listeners {
		if task == except {
			continue
		}
		at := p.active(task)
		if at < 0 {
			at = p.start(task)
		}
		if p.script(at); p.halted {
			return
		}
	}
}

// scriptShape is the check of the output of a script call (T-6).
func (p *pass) scriptShape(v value) bool {
	if !isObject(v, "status", "timers", "cancel", "notifications") || !isString(v, "status") || !taskStates[v.text("status")] ||
		!isArray(v, "timers") || !isArray(v, "cancel") || !isArray(v, "notifications") {
		return false
	}
	var timers, notifications []string
	for _, t := range v.list("timers") {
		if !isObject(t, "id", "type", "due") || !isIDMember(t, "id") || len(t.text("id")) > maxTimerID || !isString(t, "type") ||
			p.d.events[t.text("type")].kind != "timer" || !isString(t, "due") || !isTime(t.text("due")) {
			return false
		}
		timers = append(timers, t.text("id"))
	}
	cancel, _ := v.get("cancel")
	if !allStrings(cancel) || slices.ContainsFunc(texts(cancel), func(id string) bool { return !isID(id) || slices.Contains(timers, id) }) {
		return false
	}
	for _, n := range v.list("notifications") {
		body, _ := n.get("body")
		if !isObject(n, "id", "body") || !isIDMember(n, "id") || !bodyShape(body) ||
			slices.ContainsFunc(p.s.notifications, func(held notification) bool { return held.id == n.text("id") }) {
			return false
		}
		notifications = append(notifications, n.text("id"))
	}
	return !hasTwice(timers) && !hasTwice(texts(cancel)) && !hasTwice(notifications)
}

// script makes the script call of a task instance and applies its output (T-6, K-4).
func (p *pass) script(at int) {
	t := p.s.tasks[at]
	input := obj("task", t.task, "instance", t.json(), "facts", p.s.factList(""), "event", p.e.full)
	from := union(p.event, t.from, p.s.factSources(""))
	if len(p.s.unknown) > 0 {
		input = input.with("unknown_answers", p.s.unknownList())
		for _, u := range p.s.unknown {
			from = union(from, u.from)
		}
	}
	if len(p.s.items) > 0 {
		input = input.with("items", p.s.itemList())
	}
	if len(p.s.lists) > 0 {
		input = input.with("complete_lists", p.s.listsValue())
	}
	out, ok := p.call(callScript, t.task, input, from, p.scriptShape)
	if p.halted {
		return
	}
	p.s.tasks[at].from = from // Also after a refused output (V-7).
	if !ok {
		// The output has no effect, and the status of the instance does not change (K-4).
		p.codes = append(p.codes, "invalid-script-output")
		return
	}
	p.s.tasks[at].status = out.text("status")
	gone := texts(value{items: out.list("cancel")})
	for _, item := range out.list("timers") {
		gone = append(gone, item.text("id"))
	}
	// T-2: a timer with the ID of a timer that is set replaces it.
	p.s.timers = slices.DeleteFunc(p.s.timers, func(held timer) bool { return slices.Contains(gone, held.id) })
	for _, item := range out.list("timers") {
		p.s.timers = append(p.s.timers, timer{id: item.text("id"), typ: item.text("type"), due: item.text("due"), set: p.e.sequence, from: from})
	}
	for _, item := range out.list("notifications") {
		body, _ := item.get("body")
		p.s.notifications = append(p.s.notifications, notification{id: item.text("id"), task: t.id, body: body, from: from})
		p.effect(effect{kind: "deliver", request: obj("notification", item.text("id"), "body", body), task: t.id, from: from})
	}
}

// act is the action check (U-2). It gives the task that has the event already.
func (p *pass) act() (string, bool) {
	step := p.e.data.text("step")
	refused := func(code string) value { return obj("step", step, "result", "refused", "code", code) }
	input := obj("event", p.e.id, "step", step, "actor", p.e.data.text("actor"), "tenant", p.e.data.text("tenant"))
	out, ok := p.call(callAuthorize, callAuthorize, input, p.event, decisionShape("allow", "deny"))
	if p.halted {
		return "", false
	}
	var result value
	task := ""
	switch {
	case !ok:
		result = refused("invalid-authorize-output")
	case out.text("decision") == "deny":
		result = refused("actor-refused").with("application_code", str(out.text("code")))
	default:
		rule, confirmed := p.stepRule(step)
		if routed := routerAct(p.graph, p.table, obj("state", p.vazhiState(), "step", step)); !routed.ok {
			result = refused("vazhi-refused").with("vazhi", routed.full)
		} else if code := p.serviceCheck(rule, confirmed); code != "" {
			result = refused(code)
		} else if task = p.d.stepTask[step]; p.active(task) >= 0 {
			result, task = refused("task-active"), ""
		} else {
			at := p.start(task)
			result = obj("step", step, "result", "accepted", "instance", p.s.tasks[at].id)
			p.action = &result
			if confirmed {
				p.serve(rule, p.s.tasks[at].id)
			}
			p.script(at)
			return task, true
		}
	}
	p.action = &result
	return "", false
}

// newerRank tells if an effect of the kind rank has a larger sequence of its event (R-5).
func (p *pass) newerRank(sequence int) bool {
	return slices.ContainsFunc(p.s.effects, func(e effect) bool { return e.kind == "rank" && e.sequence > sequence })
}

// suggest is the check of a suggested step (U-6). It tells if the suggestion is accepted.
func (p *pass) suggest() bool {
	suggested, _ := p.e.data.get("suggested")
	result, accepted := obj("suggested", suggested, "result", "refused"), false
	held := p.s.router
	stale := held == nil || held.effect != p.e.data.text("rank")
	if !stale {
		sequence, _ := numbered(held.effect, 'e')
		stale = p.newerRank(sequence)
	}
	inList := func(entry value) bool { return isString(entry, "step") && entry.text("step") == suggested.items[0].str }
	switch {
	case stale:
		result = result.with("code", str("stale-suggestion"))
	case len(suggested.items) == 1 && !slices.ContainsFunc(held.list.items, inList):
		result = result.with("code", str("not-in-list"))
	default:
		routed := routerSuggest(p.graph, p.table, obj("receipt", held.receipt, "suggested", suggested))
		if !routed.ok {
			result = result.with("code", str("vazhi-refused")).with("vazhi", routed.full)
			break
		}
		// The receipt of router becomes the completed receipt of the vazhi result.
		held.receipt, _ = routed.full.get("receipt")
		result, accepted = obj("suggested", suggested, "result", "accepted"), true
	}
	p.suggestion = &result
	return accepted
}

// timer is the pass of a timer event (T-3). It tells if the state has the timer.
func (p *pass) timer() bool {
	set, _ := count(p.e.data.text("set"))
	at := slices.IndexFunc(p.s.timers, func(t timer) bool { return t.id == p.e.data.text("timer") && t.set == set })
	if at < 0 {
		p.codes = append(p.codes, "unknown-timer")
		return false
	}
	p.s.timers = slices.Delete(p.s.timers, at, at+1)
	return true
}

// noCall tells if the host did no call for an effect, because a different declaration was active (F-10).
func noCall(result value) bool { return isObject(result, "call") && result.text("call") == "none" }

// resultShape is check 4 of F-7: the shape of the result of an effect of this kind (T-5, T-8, R-4, R-9, F-11, M-6).
func (p *pass) resultShape(e *effect, result value) bool {
	kind, second := e.kind, p.form.second
	if kind == "service" {
		return serviceResult(result)
	}
	if second && kind != "deliver" && noCall(result) {
		return true
	}
	if kind == "calculate" {
		if isObject(result, "error") {
			return isString(result, "error") && result.text("error") == "calculation-failed"
		}
		// Check 3 of F-7 passed, so the declaration of the effect has the calculation.
		at := slices.IndexFunc(p.d.calcs, func(c calculation) bool { return c.id == e.request.text("calculation") })
		return at >= 0 && isObject(result, "value") && isString(result, "value") && p.d.calcs[at].result.check(result.text("value")) == ""
	}
	if kind == "deliver" {
		return isObject(result, "delivery") && isString(result, "delivery") &&
			(result.text("delivery") == "delivered" || result.text("delivery") == "failed" || (second && result.text("delivery") == "unknown"))
	}
	list, _ := result.get("list")
	receipt, _ := result.get("receipt")
	switch {
	case !isString(result, "status"):
		return false
	case result.text("status") == "ok":
		return list.kind == kindArray && receipt.kind == kindObject
	case result.text("status") == "refused":
		return isString(result, "reason")
	}
	return false
}

func (p *pass) removeNotification(id string) {
	p.s.notifications = slices.DeleteFunc(p.s.notifications, func(n notification) bool { return n.id == id })
}

// receiptAgrees is the check of R-9: the receipt of a rank result with the status ok is pending, and it
// agrees with the request of the effect and with the list of the result. For the third form, unavailable also agrees (Q-10).
func receiptAgrees(request, result value, third bool) bool {
	if result.text("status") != "ok" {
		return true
	}
	receipt, _ := result.get("receipt")
	if _, complete := receipt.get("suggested"); complete {
		return false
	}
	inner, _ := request.get("request")
	if third {
		want, has := inner.get("unavailable")
		if !has {
			want = arr()
		}
		if got, _ := receipt.get("unavailable"); !same(got, want) {
			return false
		}
	}
	return sameMember(receipt, request, "graph") && sameMember(receipt, request, "table") &&
		sameMember(receipt, inner, "state") && sameMember(receipt, inner, "policy") && sameMember(receipt, result, "list")
}

// result is the pass of a result event (F-7, F-11, R-9, R-5, R-6, T-4, T-8, T-9, K-6).
func (p *pass) result() {
	result, _ := p.e.data.get("result")
	at := slices.IndexFunc(p.s.effects, func(e effect) bool { return e.id == p.e.data.text("effect") })
	if at < 0 {
		p.codes = append(p.codes, "unknown-effect")
		return
	}
	e := &p.s.effects[at]
	if e.state != "sent" {
		p.codes = append(p.codes, "effect-not-sent")
		return
	}
	code := ""
	switch {
	case e.declaration != p.d.digest:
		code = "declaration-changed"
	case !p.resultShape(e, result), e.kind == "rank" && !receiptAgrees(e.request, result, p.d.third):
		code = "invalid-result"
	case e.kind == "rank" && p.newerRank(e.sequence):
		code = "superseded"
	case e.kind == "calculate" && p.waiting(e.id) == nil:
		code = "superseded"
	}
	if e.kind == "service" {
		p.served(at, result, code)
		return
	}
	if code != "" {
		e.state, e.reason = "failed", code
		p.codes = append(p.codes, code)
		if p.form.second && e.kind == "deliver" {
			p.removeNotification(e.request.text("notification")) // T-9
		}
		if c := p.waiting(e.id); c != nil && code == "invalid-result" {
			c.fail(code) // M-6
			p.settled = p.d.isDecision(c.id)
		}
		return
	}
	if noCall(result) {
		// F-11: the declaration of the effect is active again, so the pass makes the call again.
		e.state, e.reason = "failed", "no-call"
		p.codes = append(p.codes, e.reason)
		if e.kind == "rank" {
			p.rank(e.from)
		} else {
			p.waiting(e.id).effect = "" // M-4 selects the calculation at the end of the pass.
		}
		return
	}
	e.state = "done"
	if e.kind == "calculate" {
		c := p.waiting(e.id)
		p.settled = p.d.isDecision(c.id)
		if code := result.text("error"); code != "" {
			e.state, e.reason = "failed", code
			p.codes = append(p.codes, code)
			c.fail(code)
			return
		}
		c.status, c.value = "current", result.text("value")
		return
	}
	if e.kind == "rank" {
		if result.text("status") != "ok" {
			// R-6: the pass does not change the member router.
			p.vazhiReason = result.text("reason")
			return
		}
		list, _ := result.get("list")
		limited := arr(list.items[:min(len(list.items), p.d.listLimit)]...)
		request, _ := e.request.get("request")
		held := &router{effect: e.id, list: limited, from: e.from}
		held.state, _ = request.get("state")
		held.receipt, _ = result.get("receipt")
		p.s.router = held
		ranked := obj("list", list, "limited", limited)
		p.ranked = &ranked
		return
	}
	if result.text("delivery") == "unknown" {
		e.state, e.reason = "failed", "delivery-unknown"
		p.codes = append(p.codes, e.reason)
	}
	p.removeNotification(e.request.text("notification"))
	p.answer(e.task)
}

// instance gives the position of the active instance with this ID, or -1.
func (p *pass) instance(id string) int {
	return slices.IndexFunc(p.s.tasks, func(t instance) bool { return t.id == id && t.status == "active" })
}

// answer gives a result event to the instance that asked for the effect (K-6).
func (p *pass) answer(id string) {
	to := p.instance(id)
	if to < 0 {
		p.codes = append(p.codes, "task-not-active")
		return
	}
	p.script(to)
}

// rank makes the effect of the kind rank from the facts of the state (R-2, R-3). cause has the sources of what caused
// it: the new revisions of the pass, or the effect that it replaces (V-7).
func (p *pass) rank(cause set) {
	policy := "listed"
	if p.d.listLimit == 1 {
		policy = "best"
	}
	request := obj("state", p.vazhiState(), "policy", policy)
	steps, from := p.waitingSteps()
	if len(steps) > 0 {
		request = request.with("unavailable", strs(steps))
	}
	p.effect(effect{kind: "rank", request: obj("graph", p.d.graph, "table", p.d.table, "request", request),
		from: union(cause, p.metSources(), from)})
}

// run does the pass of the event by its kind.
func (p *pass) run() {
	switch p.e.kind {
	case "submission":
		// A-15: the admission comes first. U-7: the rank effect comes before the effects of the scripts.
		admitted := true
		if isGroup(p.e.data) {
			admitted = p.admitGroup()
		} else {
			p.admit()
		}
		if p.halted || !admitted {
			return
		}
		if p.revised {
			p.rank(p.caused)
		}
		p.listen("")
	case "action":
		if task, accepted := p.act(); accepted && !p.halted {
			p.listen(task)
		}
	case "suggestion":
		if p.suggest() {
			p.listen("")
		}
	case "reply":
		if p.reply() {
			p.listen("")
		}
	case "display":
		if p.display() {
			p.listen("")
		}
	case "period":
		if p.newPeriod() {
			p.listen("")
		}
	case "agreement":
		if p.agree() {
			p.listen("")
		}
	case "disclosure":
		if p.disclose() {
			p.listen("")
		}
	case "timer":
		if p.timer() {
			p.listen("")
		}
	case "result":
		p.result()
	}
	if p.proved && !p.halted {
		p.rank(p.event) // Q-10: after the effects of the script calls.
	}
}

// record gives the pass record (L-1).
func (p *pass) record(reads value, routerBefore string) value {
	effects, tasks := arr(), arr()
	for _, e := range p.made {
		effects.items = append(effects.items, obj("id", e.id, "kind", e.kind))
	}
	for _, t := range p.s.tasks {
		tasks.items = append(tasks.items, obj("id", t.id, "task", t.task, "status", t.status))
	}
	r := obj("ottam", "record/1", "event", obj("id", p.e.id, "type", p.e.typ, "sequence", countText(p.e.sequence)))
	if p.form.second {
		r = r.with("ottam", str("record/2")).with("event_tag", str(eventTag(p.form.key, p.queued)))
	}
	if p.form.third {
		r = r.with("ottam", str("record/3"))
	}
	r = r.with("declaration", obj("version", p.d.version, "digest", p.d.digest)).with("reads", reads)
	if routerBefore != "" {
		r = r.with("router", str(routerBefore))
	}
	r = r.with("calls", arr(p.calls...))
	if p.admission != nil {
		r = r.with("admission", arr(p.admission...))
	}
	if p.action != nil {
		r = r.with("action", *p.action)
	}
	if p.suggestion != nil {
		r = r.with("suggestion", *p.suggestion)
	}
	if p.e.kind == "result" {
		r = r.with("result", str(p.e.data.text("effect")))
	}
	if p.ranked != nil {
		r = r.with("ranked", *p.ranked)
	}
	if p.vazhiReason != "" {
		r = r.with("vazhi_reason", str(p.vazhiReason))
	}
	r = r.with("effects", effects).with("tasks", tasks)
	if p.s.router != nil {
		r = r.with("router_after", str(p.s.router.effect))
	}
	r = r.with("facts", p.s.revisions()).with("needs", strs(p.met())).with("codes", strs(p.codes))
	if p.d.second {
		r = r.with("calculations", calcList(p.s.calcs, false))
	}
	if p.d.third {
		r = r.with("proofs", p.recordProofs())
	}
	if p.period != nil {
		r = r.with("period", *p.period)
	}
	if p.planned != nil {
		r = r.with("reply", *p.planned)
	}
	if p.displayed != nil {
		r = r.with("display", *p.displayed)
	}
	if p.agreed != nil {
		r = r.with("agreement", *p.agreed)
	}
	if p.disclosed != nil {
		r = r.with("disclosure", *p.disclosed)
	}
	if p.failures != nil {
		r = r.with("check_failures", arr(p.failures...))
	}
	if p.form.third {
		r = r.with("from", p.recordSources())
	}
	return r
}

// transition is the result of a pass that did not refuse (P-7).
type transition struct {
	state   *state
	effects []value
	record  value
	stopped int // In a replay: the position of the call that stopped the pass (Y-3). 0 in each other case.
}

// runPass does the checks of P-5 and then the pass. open gives the caller after check 4. In the JSON
// form of pass, it does check 5. f selects pass, pass-2 or pass-3.
func runPass(declaration, graph, table, held, queued []byte, open func() (caller, int, bool), replay bool, f form) (*transition, *refusal) {
	d, fault := checkForm(declaration, graph, table, f)
	if fault != nil {
		return nil, fault
	}
	s, ok := readState(held, f)
	if !ok {
		return nil, refuse("invalid-state", "state")
	}
	e, ok := readEvent(d, queued, f)
	if !ok {
		return nil, refuse("invalid-event", "event")
	}
	if e.sequence != s.sequence+1 {
		return nil, refuse("out-of-order", "event")
	}
	source, entries, ok := open()
	if !ok {
		return nil, refuse("invalid-calls", "calls")
	}
	if f.second && len(f.key) != keyBytes {
		return nil, refuse("invalid-key", "key")
	}
	p := &pass{d: d, graph: graph, table: table, s: s, e: e, source: source, replay: replay, form: f, queued: queued,
		open: slices.Clone(s.proposals)}
	if f.second {
		s.removeLostNotifications()
	}
	s.sourced = f.third
	p.event = p.eventSources()
	p.from = p.event
	reads, routerBefore := s.revisions(), ""
	if s.router != nil {
		routerBefore = s.router.effect
	}
	p.run()
	if p.stopped > 0 {
		return &transition{stopped: p.stopped}, nil
	}
	// P-8: a call with no entry, a refused value as output and an entry with no call are faults of the input.
	if p.halted || (entries >= 0 && !replay && entries != len(p.calls)) {
		return nil, refuse("invalid-calls", "calls")
	}
	s.sequence = e.sequence
	if f.second {
		p.rankDecisions()
		p.calculate()
		s.removeCompleted()
	}
	s.sort()
	t := &transition{state: s, record: p.record(reads, routerBefore)}
	if f.third {
		s.endTasks() // After the record, which names each instance (K-7).
	}
	for _, made := range p.made {
		t.effects = append(t.effects, made.json())
	}
	return t, nil
}

func passResult(t *transition, fault *refusal) Result {
	if fault != nil {
		return fault.result()
	}
	next := t.state.json()
	r := Result{Status: "ok", State: next.json(), Record: t.record.json(), Effects: [][]byte{}}
	for _, e := range t.effects {
		r.Effects = append(r.Effects, e.json())
	}
	r.json = obj("status", "ok", "state", next, "effects", arr(t.effects...), "record", t.record)
	return r
}

// Pass does the operation pass (P-4 to P-8) with the application for the calls. The inputs are the
// bytes of the activated declaration, of its graph file and of its table file, the state of the user
// before the pass and the event with its full envelope.
func Pass(declaration, graph, table, state, event []byte, application Application) Result {
	open := func() (caller, int, bool) { return applicationCaller{application}, -1, true }
	return passResult(runPass(declaration, graph, table, state, event, open, false, form{}))
}

// Pass2 does the operation pass-2 (P-12). It is Pass with the key of the pass, 32 bytes, and it gives a
// record with the tag of the event (L-4, L-5).
func Pass2(declaration, graph, table, state, event []byte, application Application, key []byte) Result {
	open := func() (caller, int, bool) { return applicationCaller{application}, -1, true }
	return passResult(runPass(declaration, graph, table, state, event, open, false, form{second: true, key: key}))
}

// Pass3 does the operation pass-3 (V-1). It is Pass2 with the sources of each item: it gives a state/2, and a record/3
// with the member from. It also takes the state/1 of an earlier Pass or Pass2 (V-4).
func Pass3(declaration, graph, table, state, event []byte, application Application, key []byte) Result {
	open := func() (caller, int, bool) { return applicationCaller{application}, -1, true }
	return passResult(runPass(declaration, graph, table, state, event, open, false, form{second: true, third: true, key: key}))
}

// PassJSON does the operation pass in its JSON form: the input calls gives the output of each call (P-8).
func PassJSON(declaration, graph, table, state, event, calls []byte) Result {
	return passJSON(declaration, graph, table, state, event, calls, form{})
}

// Pass2JSON does the operation pass-2 in its JSON form (P-8, P-12).
func Pass2JSON(declaration, graph, table, state, event, calls, key []byte) Result {
	return passJSON(declaration, graph, table, state, event, calls, form{second: true, key: key})
}

// Pass3JSON does the operation pass-3 in its JSON form (P-8, V-1).
func Pass3JSON(declaration, graph, table, state, event, calls, key []byte) Result {
	return passJSON(declaration, graph, table, state, event, calls, form{second: true, third: true, key: key})
}

func passJSON(declaration, graph, table, state, event, calls []byte, f form) Result {
	open := func() (caller, int, bool) {
		entries, ok := callsShape(calls)
		return listCaller{entries: entries}, len(entries), ok
	}
	return passResult(runPass(declaration, graph, table, state, event, open, false, f))
}
