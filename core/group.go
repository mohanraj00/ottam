package core

import "slices"

// A group of changes: the gate admits all changes or none (SPEC.md, A-17 to A-21), and the answer "I do not know"
// (A-23 to A-25).

// unknownAnswer says that the person does not know the value of a field (A-25).
type unknownAnswer struct {
	field    string
	revision int
	event    string
	from     set
}

// revision gives the revision of a field in the state, and 0 for a field with no fact and no earlier answer (A-17).
func (s *state) revision(field string) int {
	if at := slices.IndexFunc(s.facts, func(f fact) bool { return f.field == field }); at >= 0 {
		return s.facts[at].revision
	}
	if at := slices.IndexFunc(s.removed, func(r input) bool { return r.field == field }); at >= 0 {
		return s.removed[at].revision
	}
	if at := s.unknownAt(field); at >= 0 {
		return s.unknown[at].revision
	}
	return 0
}

// unknownAt gives the position of the unknown answer of a field, or -1.
func (s *state) unknownAt(field string) int {
	return slices.IndexFunc(s.unknown, func(u unknownAnswer) bool { return u.field == field })
}

func (s *state) hasFact(field string) bool {
	return slices.ContainsFunc(s.facts, func(f fact) bool { return f.field == field })
}

// take takes the fact, the entry of removed and the unknown answer of a field out of the state. It gives the next
// revision of the field.
func (s *state) take(field string) int {
	revision := s.revision(field) + 1
	s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return f.field == field })
	s.removed = slices.DeleteFunc(s.removed, func(r input) bool { return r.field == field })
	s.unknown = slices.DeleteFunc(s.unknown, func(u unknownAnswer) bool { return u.field == field })
	return revision
}

// doesNotKnow writes the unknown answer of a field (A-25, step 1).
func (s *state) doesNotKnow(field, event string, from set) {
	if s.unknownAt(field) >= 0 {
		return
	}
	revision := s.take(field)
	at, _ := slices.BinarySearchFunc(s.unknown, field, func(u unknownAnswer, field string) int { return compare(u.field, field) })
	s.unknown = slices.Insert(s.unknown, at, unknownAnswer{field: field, revision: revision, event: event, from: from})
}

// remove takes the fact or the unknown answer of a field out of the state and keeps its next revision (A-21).
func (s *state) remove(field string, from set) {
	revision := s.take(field)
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
		if path, has := c.get("field"); has {
			fields = append(fields, p.s.names.field(path.str))
		}
	}
	changes := union(fields...)
	added, next := addedItems(group), p.changed(group, changes)
	// Each check looks at the complete group. The first check that fails refuses it.
	for _, code := range []func(value) string{
		func(c value) string {
			if _, change := c.get("item"); change {
				return p.itemCode(c, next)
			}
			if _, change := c.get("list"); change {
				if p.d.items[c.text("list")] == nil {
					return "unknown-item-type"
				}
				return ""
			}
			if p.d.field(c.text("field")) == nil {
				return "unknown-field"
			}
			return p.s.pathCode(c.text("field"), added)
		},
		func(c value) string {
			if _, change := c.get("item"); change {
				return "" // An item has no revision.
			}
			if _, change := c.get("list"); change {
				if listStale(c, next) {
					return "stale-edit"
				}
				return ""
			}
			if expected, _ := count(c.text("expected_revision")); expected != p.s.revision(c.text("field")) {
				return "stale-edit"
			}
			return ""
		},
		func(c value) string {
			if offered, change := c.get("value"); change {
				return p.gate(c.text("field"), offered.str, "user", next)
			}
			if address, item := c.get("item"); item {
				if _, remove := c.get("remove"); remove && len(p.d.selecting(next, address.str)) > 0 {
					return "item-selected"
				}
				return ""
			}
			if _, list := c.get("list"); list {
				if _, takes := c.get("remove"); takes && !p.s.complete(c.text("list")) {
					return "list-not-complete"
				}
				return ""
			}
			_, remove := c.get("remove")
			_, unknown := c.get("unknown")
			f := p.d.field(c.text("field"))
			switch {
			case (remove || unknown) && !slices.Contains(f.sources, "user"):
				return "source-not-permitted"
			case remove && !p.s.hasFact(c.text("field")) && p.s.unknownAt(c.text("field")) < 0:
				return "fact-missing"
			case unknown && !f.allowUnknown:
				return "unknown-not-permitted"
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
	before := arr()
	from := union(changes, next.factSources(""))
	for _, f := range p.s.facts {
		if slices.ContainsFunc(group, func(c value) bool { return c.text("field") == f.field || c.text("item") == scope(f.field) }) {
			before.items = append(before.items, f.json())
			from = union(from, f.from)
		}
	}
	offered, _ := p.e.data.get("group")
	input := obj("event", p.e.id, "group", offered, "before", before, "facts", next.factList(""))
	if len(next.items) > 0 {
		input = input.with("items", next.itemList())
	}
	if len(next.lists) > 0 {
		input = input.with("complete_lists", next.listsValue())
	}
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
		_, item := c.get("item")
		if _, list := c.get("list"); item || list {
			// An item and a confirmation have no value, so they have no set (A-30, A-31).
			p.revised = p.revised || item || p.s.complete(c.text("list")) != next.complete(c.text("list"))
			p.admission = append(p.admission, p.changeEntry(c).with("result", str("admitted")))
			continue
		}
		field := c.text("field")
		revision := next.revision(field)
		if revision != p.s.revision(field) {
			// V-7: the new revision, or the new entry of removed or of unknown_answers, has the set of the call.
			p.revised, p.caused = true, from
			next.source(field, from)
		}
		p.offers = append(p.offers, mark{field: field, event: p.e.id})
		entry := p.changeEntry(c).with("result", str("admitted")).with("revision", str(countText(revision)))
		if _, unknown := c.get("unknown"); unknown {
			entry = entry.with("answer", str("unknown"))
			// A-25, step 2: the answer is also the decision on each open proposal of the field.
			p.s.proposals = slices.DeleteFunc(p.s.proposals, func(o proposal) bool { return o.field == field })
		}
		p.admission = append(p.admission, entry)
	}
	p.s.changeItems(group, p.e.id) // Also the lists, and the open proposals of each removed item.
	p.s.proposals = slices.DeleteFunc(p.s.proposals, func(o proposal) bool {
		return p.d.selects(o.field, o.value) && slices.Contains(p.s.removedItems, o.value)
	})
	p.s.facts, p.s.removed, p.s.unknown = next.facts, next.removed, next.unknown
	return true
}

func (p *pass) changeEntry(change value) value {
	for _, name := range []string{"item", "list"} {
		if id, has := change.get(name); has {
			return obj("event", p.e.id, "proposal", change.text("id"), name, id)
		}
	}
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
		if path, has := c.get("field"); has {
			p.offers = append(p.offers, mark{field: path.str, event: p.e.id, code: code, from: from})
		}
	}
}

// changed gives a state with the facts after the group, by the rules of A-12, A-21 and A-25. It does not change the state of
// the pass. Each new revision has the set changes until the decision (V-6).
func (p *pass) changed(group []value, changes set) *state {
	next := &state{facts: slices.Clone(p.s.facts), removed: slices.Clone(p.s.removed), unknown: slices.Clone(p.s.unknown),
		items: slices.Clone(p.s.items), removedItems: slices.Clone(p.s.removedItems), lists: slices.Clone(p.s.lists)}
	next.changeItems(group, p.e.id)
	for _, c := range group {
		if _, change := c.get("field"); !change {
			continue
		}
		if _, remove := c.get("remove"); remove {
			next.remove(c.text("field"), changes)
			continue
		}
		if _, unknown := c.get("unknown"); unknown {
			next.doesNotKnow(c.text("field"), p.e.id, changes)
			continue
		}
		next.set(fact{field: c.text("field"), value: c.text("value"), source: "user", event: p.e.id, from: changes})
	}
	return next
}

// source gives the fact of a field, or its entry of removed or of unknown_answers, a new set.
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
	if at := s.unknownAt(field); at >= 0 {
		s.unknown[at].from = from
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
