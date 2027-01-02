package core

import "slices"

// The local calculations (SPEC.md, section 15).

// mark is a refused value that the user offered for an input (M-7). In the work of a pass, an empty code is
// an admitted value.
type mark struct {
	field, event, code string
	from               set
}

// input is a fact that a calculation read, by its field and its revision (M-3). An input of a calculation has no set,
// because the entry has it. Only an entry of removed has one (V-2).
type input struct {
	field    string
	revision int
	from     set
}

// calcState is the state of one calculation (M-3).
type calcState struct {
	id, declaration, status string
	inputs                  []input
	lists                   []calcItems // Only for a calculation with lists (M-12).
	marks                   []mark
	effect                  string // Only with the status waiting or current.
	value                   string // Only with the status current.
	code                    string // Only with the status failed.
	field                   string // Only with the code calculation-input-missing.
	list                    string // Only with the code calculation-list-not-complete.
	from                    set    // The sources of the result. Each mark has its own set (V-2).
}

// fail gives the entry the status failed (M-6).
func (c *calcState) fail(code string) { c.status, c.code, c.effect, c.value = "failed", code, "", "" }

// waiting gives the entry that waits for the effect with this ID, or nil.
func (p *pass) waiting(effect string) *calcState {
	at := slices.IndexFunc(p.s.calcs, func(c calcState) bool { return c.status == "waiting" && c.effect == effect })
	if at < 0 {
		return nil
	}
	return &p.s.calcs[at]
}

// selects tells if M-4 selects the calculation: its inputs or its declaration changed, or its call did not occur.
func (p *pass) selects(c calculation) bool {
	held := p.s.calcOf(c.id)
	inputs, _, _, _ := p.inputs(c.reads)
	return held == nil || held.declaration != p.d.digest || !slices.Equal(held.inputs, inputs) || !sameItems(held.lists, p.s.itemsRead(c.reads)) || (held.status == "waiting" && held.effect == "")
}

// calculate starts each calculation that M-4 selects, and applies the marks of the pass
// (M-4, M-7). With a declaration of the first form, the state has no calculation.
func (p *pass) calculate() {
	p.s.hasCalcs = p.d.second
	var calcs []calcState
	for _, c := range p.d.calcs {
		var held calcState
		if e := p.s.calcOf(c.id); e != nil {
			held = *e
		}
		if p.selects(c) {
			inputs, values, from, missing := p.inputs(c.reads)
			held = calcState{id: c.id, declaration: p.d.digest, inputs: inputs, lists: p.s.itemsRead(c.reads), marks: held.marks}
			if missing != "" {
				held.fail("calculation-input-missing")
				held.field = missing
				p.codes = append(p.codes, held.code)
			} else if held.list = p.s.notConfirmed(c.reads); held.list != "" {
				held.fail("calculation-list-not-complete")
				p.codes = append(p.codes, held.code)
			} else {
				p.effect(effect{kind: "calculate", request: calculationRequest(c.id, c.digest, values, held.lists), from: from})
				held.status, held.effect, held.from = "waiting", p.made[len(p.made)-1].id, from
			}
		}
		held.marks = marksAfter(p.s.readPaths(c.reads), held.marks, p.offers)
		calcs = append(calcs, held)
	}
	p.s.calcs = calcs
}

// CalculationInput is one input of a calculation: a field, the revision of its fact and the value (M-4).
type CalculationInput struct{ Field, Revision, Value string }

// CalculationList is a list that a calculation reads: the type, yes or no for a complete list, and the addresses of
// the items in byte order (M-12).
type CalculationList struct {
	Type, Complete string
	Items          []string
}

// CalculationRequest gives the bytes of the request of a calculate effect (M-4). The inputs have the byte
// order of their fields, and the lists have the byte order of their types. A check of a current result needs the same bytes as the first call (M-9).
func CalculationRequest(id, digest string, inputs []CalculationInput, lists ...CalculationList) []byte {
	values := arr()
	for _, in := range inputs {
		values.items = append(values.items, obj("field", in.Field, "revision", in.Revision, "value", in.Value))
	}
	var read []calcItems
	for _, l := range lists {
		read = append(read, calcItems{typ: l.Type, complete: l.Complete == "yes", items: l.Items})
	}
	return calculationRequest(id, digest, values, read).json()
}

func calculationRequest(id, digest string, inputs value, lists []calcItems) value {
	request := obj("calculation", id, "digest", digest, "inputs", inputs)
	if len(lists) > 0 {
		request = request.with("lists", itemsValue(lists))
	}
	return request
}

// inputs gives the facts that a calculation or a service reads, their values for the request, the union of their sets, and
// the first field with no fact.
func (p *pass) inputs(c reads) (inputs []input, values value, from set, missing string) {
	var sets []set
	values = arr()
	for _, path := range p.s.readPaths(c) {
		at := slices.IndexFunc(p.s.facts, func(f fact) bool { return f.field == path })
		if at < 0 {
			if missing == "" {
				missing = path
			}
			continue
		}
		f := p.s.facts[at]
		inputs, sets = append(inputs, input{field: path, revision: f.revision}), append(sets, f.from)
		values.items = append(values.items, obj("field", path, "revision", countText(f.revision), "value", f.value))
	}
	return inputs, values, union(sets...), missing
}

// marksAfter gives the marks of a calculation after the offers of a pass, in the byte order of the paths that the
// calculation reads.
func marksAfter(paths []string, marks, offers []mark) []mark {
	last := map[string]mark{}
	for _, m := range slices.Concat(marks, offers) {
		last[m.field] = m
	}
	var out []mark
	for _, path := range paths {
		if m := last[path]; m.code != "" {
			out = append(out, m)
		}
	}
	return out
}

// calcList gives the member calculations of a state, or of a record without the values (M-3, M-8).
func calcList(calcs []calcState, values bool) value {
	out := arr()
	for _, c := range calcs {
		inputs, marks := arr(), arr()
		for _, in := range c.inputs {
			inputs.items = append(inputs.items, obj("field", in.field, "revision", countText(in.revision)))
		}
		for _, m := range c.marks {
			marks.items = append(marks.items, obj("field", m.field, "event", m.event, "code", m.code))
		}
		v := obj("id", c.id, "declaration", c.declaration, "status", c.status, "inputs", inputs, "marks", marks)
		if c.status != "failed" {
			v = v.with("effect", str(c.effect))
		}
		if c.status == "current" && values {
			v = v.with("value", str(c.value))
		}
		if c.status == "failed" {
			v = v.with("code", str(c.code))
		}
		if c.field != "" {
			v = v.with("field", str(c.field))
		}
		if len(c.lists) > 0 {
			v = v.with("lists", itemsValue(c.lists))
		}
		if c.list != "" {
			v = v.with("list", str(c.list))
		}
		out.items = append(out.items, v)
	}
	return out
}

// calcMembers gives the members of an entry of M-3 for its status and its code. ok is false when the status
// or the code is not one of M-3.
func calcMembers(v value, values bool) (names []string, ok bool) {
	names = []string{"id", "declaration", "status", "inputs", "marks"}
	switch v.text("status") {
	case "waiting":
		return append(names, "effect"), true
	case "current":
		if values {
			names = append(names, "value")
		}
		return append(names, "effect"), true
	case "failed":
		switch v.text("code") {
		case "calculation-input-missing":
			return append(names, "code", "field"), true
		case "calculation-list-not-complete":
			return append(names, "code", "lists", "list"), true
		case "calculation-failed", "invalid-result":
			return append(names, "code"), true
		}
	}
	return nil, false
}

// calcShape tells if v is an entry of M-3, or of M-8 when values is false. Only an entry of pass-3 can have lists (M-12).
func calcShape(v value, values, third bool) bool {
	names, ok := calcMembers(v, values)
	lists, valid := readCalcItems(v)
	if len(lists) > 0 && !slices.Contains(names, "lists") {
		names = append(names, "lists")
	}
	if !valid || (len(lists) > 0 && !third) {
		return false
	}
	if !ok || !isObject(v, names...) || !isIDMember(v, "id") || !isString(v, "declaration") || !isDigest(v.text("declaration")) ||
		!revisionList(v, "inputs") || !eachObject(v, "marks", "field", "event", "code") {
		return false
	}
	for _, name := range names {
		if name != "inputs" && name != "marks" && name != "lists" && !isString(v, name) {
			return false
		}
	}
	if v.text("status") != "failed" {
		if _, valid := numbered(v.text("effect"), 'e'); !valid || !isID(v.text("effect")) {
			return false
		}
	}
	if _, has := v.get("field"); has && !readable(v.text("field"), lists) {
		return false
	}
	if _, has := v.get("list"); has && !slices.ContainsFunc(lists, func(l calcItems) bool { return l.typ == v.text("list") && !l.complete }) {
		return false
	}
	var fields, marked []string
	for _, in := range v.list("inputs") {
		if in.text("revision") == "0" || !readable(in.text("field"), lists) {
			return false
		}
		fields = append(fields, in.text("field"))
	}
	for _, m := range v.list("marks") {
		if !readable(m.text("field"), lists) || !isID(m.text("event")) || !isID(m.text("code")) {
			return false
		}
		marked = append(marked, m.text("field"))
	}
	return inOrder(fields) && inOrder(marked)
}

// calcListShape tells if v is an array of these entries in the byte order of their IDs.
func calcListShape(v value, values, third bool) bool {
	if v.kind != kindArray {
		return false
	}
	var ids []string
	for _, item := range v.items {
		if !calcShape(item, values, third) {
			return false
		}
		ids = append(ids, item.text("id"))
	}
	return inOrder(ids)
}

// readCalcs reads the member calculations of a state (P-6, M-3).
func (s *state) readCalcs(v value, third bool) bool {
	if !calcListShape(v, true, third) {
		return false
	}
	for _, item := range v.items {
		c := calcState{id: item.text("id"), declaration: item.text("declaration"), status: item.text("status"), effect: item.text("effect"),
			value: item.text("value"), code: item.text("code"), field: item.text("field"), list: item.text("list")}
		c.lists, _ = readCalcItems(item)
		for _, in := range item.list("inputs") {
			revision, _ := count(in.text("revision"))
			c.inputs = append(c.inputs, input{field: in.text("field"), revision: revision})
		}
		for _, m := range item.list("marks") {
			c.marks = append(c.marks, mark{field: m.text("field"), event: m.text("event"), code: m.text("code")})
		}
		s.calcs = append(s.calcs, c)
	}
	return true
}
