package core

import "slices"

// A group of changes: the gate admits all changes or none (SPEC.md, A-17 to A-21).

// revision gives the revision of a field in the state, and 0 for a field that never had a fact (A-17).
func (s *state) revision(field string) int {
	if at := slices.IndexFunc(s.facts, func(f fact) bool { return f.field == field }); at >= 0 {
		return s.facts[at].revision
	}
	if at := slices.IndexFunc(s.removed, func(r input) bool { return r.field == field }); at >= 0 {
		return s.removed[at].revision
	}
	return 0
}

func (s *state) hasFact(field string) bool {
	return slices.ContainsFunc(s.facts, func(f fact) bool { return f.field == field })
}

// remove takes the fact of a field out of the state and keeps its next revision (A-21).
func (s *state) remove(field string, from set) {
	revision := s.revision(field) + 1
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.field == field })
	at, _ := slices.BinarySearchFunc(s.removed, field, func(r input, field string) int { return compare(r.field, field) })
	s.removed = slices.Insert(s.removed, at, input{field: field, revision: revision, from: from})
}

// admitGroup is the admission gate for a group. It tells if the gate admitted the group.
func (p *pass) admitGroup() bool {
	group, checks := p.e.data.list("group"), p.e.data.list("checks")
	codes := make([]string, len(group))
	// The field of each change (V-6).
	fields := make([]set, 0, len(group))
	for _, c := range group {
		fields = append(fields, p.s.names.field(c.text("field")))
	}
	changes := union(fields...)
	// Each check looks at the complete group. The first check that fails refuses it.
	for _, code := range []func(value) string{
		func(c value) string {
			if p.d.fields[c.text("field")] == nil {
				return "unknown-field"
			}
			return ""
		},
		func(c value) string {
			if expected, _ := count(c.text("expected_revision")); expected != p.s.revision(c.text("field")) {
				return "stale-edit"
			}
			return ""
		},
		func(c value) string {
			if offered, change := c.get("value"); change {
				return p.gate(c.text("field"), offered.str, "user")
			}
			if _, remove := c.get("remove"); remove {
				if !slices.Contains(p.d.fields[c.text("field")].sources, "user") {
					return "source-not-permitted"
				}
				if !p.s.hasFact(c.text("field")) {
					return "fact-missing"
				}
			}
			return "" // An entry of checks has no value.
		},
	} {
		failed := false
		for i, c := range group {
			codes[i] = code(c)
			failed = failed || codes[i] != ""
		}
		for _, c := range checks {
			if found := code(c); found != "" {
				p.failures = append(p.failures, obj("field", c.text("field"), "code", found))
				failed = true
			}
		}
		if failed {
			p.refuseGroup(group, codes, nil, changes)
			return false
		}
	}
	next, before := p.changed(group, changes), arr()
	from := union(changes, next.factSources(""))
	for _, f := range p.s.facts {
		if slices.ContainsFunc(group, func(c value) bool { return c.text("field") == f.field }) {
			before.items = append(before.items, f.json())
			from = union(from, f.from)
		}
	}
	offered, _ := p.e.data.get("group")
	input := obj("event", p.e.id, "group", offered, "before", before, "facts", next.factList(""))
	out, ok := p.call(callGroup, callGroup, input, from, groupDecisionShape(group))
	if p.halted {
		return false
	}
	if !ok {
		for i := range codes {
			codes[i] = "invalid-decision-output"
		}
		p.refuseGroup(group, codes, nil, from)
		return false
	}
	if out.text("decision") == "refuse" {
		application := map[string]string{}
		for _, failure := range out.list("failures") {
			application[failure.text("id")] = failure.text("code")
		}
		p.refuseGroup(group, codes, application, from)
		return false
	}
	for _, c := range group {
		field := c.text("field")
		revision := next.revision(field)
		if revision != p.s.revision(field) {
			// V-7: the new revision, or the new entry of removed, has the set of the call.
			p.revised, p.caused = true, from
			next.source(field, from)
		}
		p.offers = append(p.offers, mark{field: field, event: p.e.id})
		p.admission = append(p.admission, p.changeEntry(c).with("result", str("admitted")).with("revision", str(countText(revision))))
	}
	p.s.facts, p.s.removed = next.facts, next.removed
	return true
}

func (p *pass) changeEntry(change value) value {
	return obj("event", p.e.id, "proposal", change.text("id"), "field", change.text("field"))
}

// refuseGroup writes the entries of a refused group (A-19). application has the code of each change that the
// application named. from has the sources of each mark (V-7).
func (p *pass) refuseGroup(group []value, codes []string, application map[string]string, from set) {
	for i, c := range group {
		code, own := codes[i], application[c.text("id")]
		if own != "" {
			code = "refused-by-application"
		} else if code == "" {
			code = "group-refused"
		}
		entry := p.changeEntry(c).with("result", str("refused")).with("code", str(code))
		if own != "" {
			entry = entry.with("application_code", str(own))
		}
		p.admission = append(p.admission, entry)
		p.offers = append(p.offers, mark{field: c.text("field"), event: p.e.id, code: code, from: from})
	}
}

// changed gives a state with the facts after the group, by the rules of A-12 and A-21. It does not change the state of
// the pass. Each new revision has the set changes until the decision (V-6).
func (p *pass) changed(group []value, changes set) *state {
	next := &state{facts: slices.Clone(p.s.facts), removed: slices.Clone(p.s.removed)}
	for _, c := range group {
		if _, remove := c.get("remove"); remove {
			next.remove(c.text("field"), changes)
			continue
		}
		next.set(fact{field: c.text("field"), value: c.text("value"), source: "user", event: p.e.id, from: changes})
	}
	return next
}

// source gives the fact of a field, or its entry of removed, a new set.
func (s *state) source(field string, from set) {
	for i := range s.facts {
		if s.facts[i].field == field {
			s.facts[i].from = from
		}
	}
	for i := range s.removed {
		if s.removed[i].field == field {
			s.removed[i].from = from
		}
	}
}

// groupDecisionShape is the check of the output of decide-group (A-18).
func groupDecisionShape(group []value) func(value) bool {
	return func(v value) bool {
		if !isString(v, "decision") {
			return false
		}
		if isObject(v, "decision") {
			return v.text("decision") == "admit"
		}
		if !isObject(v, "decision", "failures") || v.text("decision") != "refuse" || !eachObject(v, "failures", "id", "code") || len(v.list("failures")) == 0 {
			return false
		}
		var ids []string
		for _, failure := range v.list("failures") {
			id := failure.text("id")
			if !isID(failure.text("code")) || !slices.ContainsFunc(group, func(c value) bool { return c.text("id") == id }) {
				return false
			}
			ids = append(ids, id)
		}
		return !hasTwice(ids)
	}
}
