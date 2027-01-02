package core

import "slices"

// The proof of an outcome (SPEC.md, section 21).

// The kinds and the period of a proof (Q-2).
const (
	proofSaved     = "saved"
	proofConfirmed = "confirmed"
	proofDecided   = "decided"
	periodOnce     = "once"
	periodRepeated = "repeated"
)

// service is a service of the declaration (Q-3).
type service struct {
	id string
	reads
}

// proof is an entry of the member proofs of the state (Q-5).
type proof struct {
	outcome, service string
	status           string // "waiting", "uncertain" or "proved".
	key, effect      string
	declaration      string
	reference        string // Only with the status proved.
	from             set
}

// proofShape is the part of check 5 of C-2 for a need rule of the third form (Q-2).
func proofShape(rule value) bool {
	p, _ := rule.get("proof")
	fields := len(rule.list("fields"))
	_, tests := rule.get("items")
	if !isString(p, "kind") || !isString(p, "period") {
		return false
	}
	switch p.text("kind") {
	case proofSaved:
		return isObject(p, "kind", "period") && (fields > 0 || tests)
	case proofConfirmed:
		return isObject(p, "kind", "period", "service") && isString(p, "service")
	case proofDecided:
		return isObject(p, "kind", "period", "calculation") && isString(p, "calculation") && fields == 0 && !tests
	}
	return true // Check 7 gives the code of an unknown kind.
}

// proofKnown is the part of check 7 of C-2 for a need rule of the third form (Q-2).
func proofKnown(rule value) bool {
	p, _ := rule.get("proof")
	kind := p.text("kind")
	return (kind == proofSaved || kind == proofConfirmed || kind == proofDecided) && p.text("period") == periodOnce ||
		kind == proofConfirmed && p.text("period") == periodRepeated
}

// pair gives the pair of Q-5 in its order: an ID has no byte that is smaller than the separator.
func (e proof) pair() string { return e.outcome + "\x00" + e.service }

// proofOf gives the entry of an outcome and a service, or nil (Q-4).
func (s *state) proofOf(outcome, service string) *proof {
	at := slices.IndexFunc(s.proofs, func(e proof) bool { return e.outcome == outcome && e.service == service })
	if at < 0 {
		return nil
	}
	return &s.proofs[at]
}

// proofStatus gives the status of an outcome with the proof confirmed, and its entry or nil (Q-4).
func (p *pass) proofStatus(rule needRule) (string, *proof) {
	if e := p.s.proofOf(rule.outcome, rule.service); e != nil {
		return e.status, e
	}
	if len(rule.fields)+len(rule.tests) > 0 && p.s.stated(rule, p.s.paths()) {
		return "reported", nil
	}
	return "open", nil
}

// decides tells if the result of a calculation can be the decision of a proof (Q-14).
func (c calculation) decides() bool {
	return c.result.kind == "choice" && len(c.result.values) == 2 && slices.Contains(c.result.values, "met") && slices.Contains(c.result.values, "not-met")
}

// calcOf gives the entry of a calculation, or nil.
func (s *state) calcOf(id string) *calcState {
	at := slices.IndexFunc(s.calcs, func(c calcState) bool { return c.id == id })
	if at < 0 {
		return nil
	}
	return &s.calcs[at]
}

// decided tells if the current facts have the decision met (Q-14).
func (p *pass) decided(rule needRule) bool {
	c := p.s.calcOf(rule.calculation)
	if c == nil || c.status != "current" || c.value != "met" || c.declaration != p.d.digest {
		return false
	}
	at := slices.IndexFunc(p.d.calcs, func(o calculation) bool { return o.id == rule.calculation })
	inputs, _, _, _ := p.inputs(p.d.calcs[at].reads)
	return slices.Equal(c.inputs, inputs) && sameItems(c.lists, p.s.itemsRead(p.d.calcs[at].reads))
}

// isDecision tells if a proof of the kind decided names the calculation (Q-15).
func (d *declaration) isDecision(id string) bool {
	return slices.ContainsFunc(d.needs, func(r needRule) bool { return r.calculation == id })
}

// rankDecisions makes the rank effect of Q-15. Its presence does not depend on a decision.
func (p *pass) rankDecisions() {
	if slices.ContainsFunc(p.made, func(e effect) bool { return e.kind == "rank" }) {
		return
	}
	if p.settled || slices.ContainsFunc(p.d.calcs, func(c calculation) bool { return p.d.isDecision(c.id) && p.selects(c) }) {
		p.rank(p.event)
	}
}

// newPeriod is the pass of an event that starts a new period (Q-18). It tells if the event is accepted.
func (p *pass) newPeriod() bool {
	outcome, key := p.e.data.text("outcome"), p.e.data.text("proof")
	code := "period-not-possible"
	if at := slices.IndexFunc(p.d.needs, func(r needRule) bool { return r.outcome == outcome && r.period == periodRepeated }); at >= 0 {
		code = "period-not-current"
		if e := p.s.proofOf(outcome, p.d.needs[at].service); e != nil && e.status == "proved" && e.key == key {
			gone := e.pair()
			p.s.proofs = slices.DeleteFunc(p.s.proofs, func(o proof) bool { return o.pair() == gone })
			p.proved, code = true, ""
		}
	}
	result := obj("outcome", outcome, "proof", key, "result", "accepted")
	if code != "" {
		result = result.with("result", str("refused")).with("code", str(code))
	}
	p.period = &result
	return code == ""
}

// waitingSteps gives each step that meets an outcome with the status waiting, in byte order, and the union of the sets of
// these entries (Q-10, Q-12).
func (p *pass) waitingSteps() (steps []string, from set) {
	waits := map[string]bool{}
	for _, rule := range p.d.needs {
		if rule.service == "" {
			continue
		}
		if status, e := p.proofStatus(rule); status == "waiting" {
			waits[rule.outcome], from = true, union(from, e.from)
		}
	}
	for step, outcome := range p.d.stepMeets {
		if waits[outcome] {
			steps = append(steps, step)
		}
	}
	slices.Sort(steps)
	return steps, from
}

// stepRule gives the need rule of the outcome that a step meets, if that rule has the proof confirmed (Q-6).
func (p *pass) stepRule(step string) (needRule, bool) {
	at := slices.IndexFunc(p.d.needs, func(r needRule) bool { return r.outcome == p.d.stepMeets[step] })
	if at < 0 || p.d.needs[at].service == "" {
		return needRule{}, false
	}
	return p.d.needs[at], true
}

// serviceCheck does the three checks of Q-6. It gives the code of the first check that fails.
func (p *pass) serviceCheck(rule needRule, confirmed bool) string {
	if !confirmed {
		return ""
	}
	if status, _ := p.proofStatus(rule); status == "waiting" {
		return "proof-pending"
	}
	needs := p.d.services[rule.service].reads
	if slices.ContainsFunc(p.s.readPaths(needs), func(path string) bool { return !p.s.hasFact(path) }) {
		return "service-input-missing"
	}
	if p.s.notConfirmed(needs) != "" {
		return "service-list-not-complete"
	}
	return ""
}

// serve makes the service effect of an accepted action (Q-6, Q-7, Q-20). task is the ID of the instance of the step.
func (p *pass) serve(rule needRule, task string) {
	needs := p.d.services[rule.service].reads
	_, inputs, read, _ := p.inputs(needs) // serviceCheck found each fact.
	sets := []set{read}
	for _, c := range p.s.calcs {
		if p.d.isDecision(c.id) {
			sets = append(sets, c.from) // Q-16
		}
	}
	held := p.s.proofOf(rule.outcome, rule.service)
	key := p.nextEffect()
	if held == nil {
		p.s.proofs = append(p.s.proofs, proof{outcome: rule.outcome, service: rule.service})
		held = &p.s.proofs[len(p.s.proofs)-1]
	} else if held.status == "uncertain" {
		// The service can find that it has the request already.
		key, sets = held.key, append(sets, held.from)
	}
	from := union(sets...)
	request := obj("service", rule.service, "outcome", rule.outcome, "period", rule.period, "key", key, "inputs", inputs)
	if len(needs.lists) > 0 {
		request = request.with("lists", itemsValue(p.s.itemsRead(needs)))
	}
	p.effect(effect{kind: "service", task: task, from: from, request: request})
	*held = proof{outcome: rule.outcome, service: rule.service, status: "waiting", key: key, effect: p.made[len(p.made)-1].id,
		declaration: p.d.digest, from: from}
	p.proved = true
}

// serviceResult tells if v is a result of Q-8.
func serviceResult(v value) bool {
	if !isString(v, "service") {
		return false
	}
	switch v.text("service") {
	case "confirmed":
		return isObject(v, "service", "key", "reference") && isIDMember(v, "key") && isIDMember(v, "reference")
	case "refused":
		return isObject(v, "service", "key", "code") && isIDMember(v, "key") && isIDMember(v, "code")
	case "unknown":
		return isObject(v, "service")
	}
	return false
}

// served applies the result of a service effect (Q-9). code is the code of a check of F-7 that failed, or empty. at is the
// position of the effect, because the script call of the task can add an effect to the state.
func (p *pass) served(at int, result value, code string) {
	e := &p.s.effects[at]
	// readState checked that the entry is there.
	held := p.s.proofOf(e.request.text("outcome"), e.request.text("service"))
	p.proved = true
	toTask := code == ""
	switch answer := result.text("service"); {
	case code != "":
		held.status = "uncertain"
	case answer != "unknown" && result.text("key") != e.request.text("key"):
		code, toTask, held.status = "proof-mismatch", false, "uncertain"
	case answer == "confirmed":
		held.status, held.reference = "proved", result.text("reference")
	case answer == "refused":
		code = "service-refused"
		gone := held.pair()
		p.s.proofs = slices.DeleteFunc(p.s.proofs, func(o proof) bool { return o.pair() == gone })
	default:
		code, held.status = "service-unknown", "uncertain"
	}
	e.state = "done"
	if code != "" {
		e.state, e.reason = "failed", code
		p.codes = append(p.codes, code)
	}
	if toTask {
		p.answer(e.task)
		return
	}
	if to := p.instance(e.task); to >= 0 {
		p.s.tasks[to].status = "terminated" // The person can do the action again.
	}
}

// proofMembers gives the members of an entry for its status.
func proofMembers(status string) []string {
	members := []string{"outcome", "service", "status", "key", "effect", "declaration"}
	if status == "proved" {
		members = append(members, "reference")
	}
	return members
}

// proofEntry tells if v is an entry of Q-5.
func proofEntry(v value) bool {
	status := v.text("status")
	members := proofMembers(status)
	if !isObject(v, members...) || (status != "waiting" && status != "uncertain" && status != "proved") {
		return false
	}
	for _, name := range members {
		if name != "declaration" && !isIDMember(v, name) {
			return false
		}
	}
	_, key := numbered(v.text("key"), 'e')
	_, effect := numbered(v.text("effect"), 'e')
	return key && effect && isString(v, "status") && isString(v, "declaration") && isDigest(v.text("declaration"))
}

// proofListShape tells if v has the form of the member proofs of a record (Q-11).
func proofListShape(v value) bool {
	if v.kind != kindArray {
		return false
	}
	var outcomes []string
	for _, item := range v.items {
		status := item.text("status")
		short := isObject(item, "outcome", "status") && isIDMember(item, "outcome") && isString(item, "status") && (status == "open" || status == "reported")
		decision := isObject(item, "outcome", "calculation", "status") && isIDMember(item, "outcome") && isIDMember(item, "calculation") &&
			isString(item, "status") && (status == "open" || status == "proved")
		if !short && !decision && !proofEntry(item) {
			return false
		}
		outcomes = append(outcomes, item.text("outcome"))
	}
	return inOrder(outcomes)
}

// readProofs reads the member proofs of a state and checks that each entry with the status waiting has its open effect, and
// that each open service effect has its entry (Q-5).
func (s *state) readProofs(v value, has bool) bool {
	if has && (v.kind != kindArray || len(v.items) == 0) {
		return false
	}
	var pairs []string
	for _, item := range v.items {
		if !proofEntry(item) {
			return false
		}
		e := proof{outcome: item.text("outcome"), service: item.text("service"), status: item.text("status"), key: item.text("key"),
			effect: item.text("effect"), declaration: item.text("declaration"), reference: item.text("reference")}
		s.proofs, pairs = append(s.proofs, e), append(pairs, e.pair())
	}
	open := 0
	for _, e := range s.effects {
		if e.kind != "service" || (e.state != "pending" && e.state != "sent") {
			continue
		}
		held := s.proofOf(e.request.text("outcome"), e.request.text("service"))
		if held == nil || held.status != "waiting" || held.effect != e.id || held.key != e.request.text("key") || held.declaration != e.declaration {
			return false
		}
		open++
	}
	for _, e := range s.proofs {
		if e.status == "waiting" {
			open--
		}
	}
	return open == 0 && inOrder(pairs)
}

func (e proof) json() value {
	v := obj("outcome", e.outcome, "service", e.service, "status", e.status, "key", e.key, "effect", e.effect, "declaration", e.declaration)
	if e.status == "proved" {
		v = v.with("reference", str(e.reference))
	}
	return v
}

// recordProofs gives the member proofs of the record (Q-11).
func (p *pass) recordProofs() value {
	var entries []value
	for _, rule := range p.d.needs {
		if rule.calculation != "" {
			status := "open"
			if p.decided(rule) {
				status = "proved"
			}
			entries = append(entries, obj("outcome", rule.outcome, "calculation", rule.calculation, "status", status))
			continue
		}
		if rule.service == "" {
			continue
		}
		status, e := p.proofStatus(rule)
		if e != nil {
			entries = append(entries, e.json())
		} else {
			entries = append(entries, obj("outcome", rule.outcome, "status", status))
		}
	}
	slices.SortFunc(entries, func(a, b value) int { return compare(a.text("outcome"), b.text("outcome")) })
	return arr(entries...)
}

// agrees tells if a request has exactly what the service reads (F-5, Q-20). readState checked the form of the request.
func (r reads) agrees(request value) bool {
	lists, _ := readCalcItems(request)
	paths := slices.Clone(r.fields)
	if !slices.EqualFunc(r.lists, lists, func(need calcNeed, l calcItems) bool {
		for _, address := range l.items {
			for _, name := range need.fields {
				paths = append(paths, address+"."+name)
			}
		}
		return need.typ == l.typ && (l.complete || !need.complete)
	}) {
		return false
	}
	slices.Sort(paths)
	return slices.EqualFunc(paths, request.list("inputs"), func(path string, in value) bool { return path == in.text("field") })
}

// CheckPending does the checks of F-5 for a state that the host read from the store, before the host starts a call. It gives
// ok, or a refusal with the code invalid-state or a code of check.
func CheckPending(declaration, graph, table, state []byte) Result {
	f := form{second: true, third: true}
	d, fault := checkForm(declaration, graph, table, f)
	if fault != nil {
		return fault.result()
	}
	s, ok := readState(state, f)
	if !ok {
		return refuse("invalid-state", "state").result()
	}
	for _, e := range s.effects {
		if e.kind != "service" || e.state != "pending" || e.declaration != d.digest {
			continue // F-10: an effect of a different declaration gets no call.
		}
		name := e.request.text("service")
		agrees := slices.ContainsFunc(d.needs, func(n needRule) bool {
			return n.outcome == e.request.text("outcome") && n.service == name && n.period == e.request.text("period")
		})
		if !agrees || !d.services[name].agrees(e.request) {
			return refuse("invalid-state", "state").result()
		}
	}
	return Result{Status: "ok", json: obj("status", "ok")}
}
