package core

import "slices"

// The sources of a value (SPEC.md, section 18).

// set is the sources of an item: a set of field paths, or all (V-3). bits has one bit for each position in
// the names of the state, with the largest bit of the first byte for the position 8*skip. Thus the set of one field
// has one byte, also when an event names thousands of fields. A pass does not change a set. The zero value is the
// empty set.
type set struct {
	all  bool
	skip int
	bits string
}

// names gives each field path its position in the sets of one pass, in the order of the first use.
type names struct {
	paths []string
	at    map[string]int
}

// field gives the set of one field path.
func (n *names) field(path string) set {
	at, ok := n.at[path]
	if !ok {
		if n.at == nil {
			n.at = map[string]int{}
		}
		at = len(n.paths)
		n.at[path], n.paths = at, append(n.paths, path)
	}
	return set{skip: at / 8, bits: string([]byte{128 >> (at % 8)})}
}

// union gives the union of the sets.
func union(sets ...set) set {
	size := 0
	for _, s := range sets {
		if s.all {
			return s
		}
		size = max(size, s.skip+len(s.bits))
	}
	bits := make([]byte, size)
	for _, s := range sets {
		for i := range len(s.bits) {
			bits[s.skip+i] |= s.bits[i]
		}
	}
	return set{bits: string(bits)}
}

func (s set) has(at int) bool {
	i := at/8 - s.skip
	return i >= 0 && i < len(s.bits) && s.bits[i]&(128>>(at%8)) != 0
}

// of gives the field paths of a set in byte order. A set all has no path here.
func (n *names) of(s set) []string {
	out := []string{}
	for at, path := range n.paths {
		if s.has(at) {
			out = append(out, path)
		}
	}
	slices.Sort(out)
	return out
}

// places gives each set of the state with the member of sources that has it (V-2), in one fixed order. The
// members calculations and router have a different form in sources.
func (s *state) places() (lists map[string][]*set, results []*set, marks [][]*set, held *set) {
	lists = map[string][]*set{}
	for i := range s.facts {
		lists["facts"] = append(lists["facts"], &s.facts[i].from)
	}
	for i := range s.proposals {
		lists["proposals"] = append(lists["proposals"], &s.proposals[i].from)
	}
	for i := range s.tasks {
		lists["tasks"] = append(lists["tasks"], &s.tasks[i].from)
	}
	for i := range s.timers {
		lists["timers"] = append(lists["timers"], &s.timers[i].from)
	}
	for i := range s.notifications {
		lists["notifications"] = append(lists["notifications"], &s.notifications[i].from)
	}
	for i := range s.effects {
		lists["effects"] = append(lists["effects"], &s.effects[i].from)
	}
	for i := range s.removed {
		lists["removed"] = append(lists["removed"], &s.removed[i].from)
	}
	for i := range s.unknown {
		lists["unknown_answers"] = append(lists["unknown_answers"], &s.unknown[i].from)
	}
	for i := range s.proofs {
		lists["proofs"] = append(lists["proofs"], &s.proofs[i].from)
	}
	for i := range s.calcs {
		c, of := &s.calcs[i], []*set{}
		for j := range c.marks {
			of = append(of, &c.marks[j].from)
		}
		results, marks = append(results, &c.from), append(marks, of)
	}
	if s.router != nil {
		held = &s.router.from
	}
	return lists, results, marks, held
}

// each does one function for each set of the state.
func (s *state) each(do func(*set)) {
	lists, results, marks, held := s.places()
	for _, list := range lists {
		for _, one := range list {
			do(one)
		}
	}
	for i, one := range results {
		do(one)
		for _, mark := range marks[i] {
			do(mark)
		}
	}
	if held != nil {
		do(held)
	}
}

// sourceLists are the members of sources that each state has, apart from the table (V-2).
var sourceLists = []string{"facts", "proposals", "tasks", "timers", "notifications", "effects"}

// sources gives the member sources (V-2). It makes the table again from the bitmaps of the state (V-8).
func (s *state) sources() value {
	var used []set
	s.each(func(one *set) {
		if !one.all {
			used = append(used, *one)
		}
	})
	table := s.names.of(union(used...))
	place := make([]int, len(table))
	for i, path := range table {
		place[i] = s.names.at[path]
	}
	text := func(one *set) value {
		if one.all {
			return str("all")
		}
		digits := make([]byte, (len(table)+3)/4)
		for i, at := range place {
			if one.has(at) {
				digits[i/4] |= 8 >> (i % 4)
			}
		}
		for i, d := range digits {
			digits[i] = "0123456789abcdef"[d]
		}
		return str(string(digits))
	}
	list := func(sets []*set) value {
		out := arr()
		for _, one := range sets {
			out.items = append(out.items, text(one))
		}
		return out
	}
	lists, results, marks, held := s.places()
	v := obj("fields", strs(table))
	for _, name := range sourceLists {
		v = v.with(name, list(lists[name]))
	}
	if len(s.removed) > 0 {
		v = v.with("removed", list(lists["removed"]))
	}
	if len(s.unknown) > 0 {
		v = v.with("unknown_answers", list(lists["unknown_answers"]))
	}
	if len(s.proofs) > 0 {
		v = v.with("proofs", list(lists["proofs"]))
	}
	if s.hasCalcs {
		out := arr()
		for i, one := range results {
			out.items = append(out.items, obj("result", text(one), "marks", list(marks[i])))
		}
		v = v.with("calculations", out)
	}
	if held != nil {
		v = v.with("router", text(held))
	}
	return v
}

// readSources reads the member sources of a state/2 and checks V-2, V-3 and V-8 (V-4).
func (s *state) readSources(v value) bool {
	lists, results, marks, held := s.places()
	members := append([]string{"fields"}, sourceLists...)
	if len(s.removed) > 0 {
		members = append(members, "removed")
	}
	if len(s.unknown) > 0 {
		members = append(members, "unknown_answers")
	}
	if len(s.proofs) > 0 {
		members = append(members, "proofs")
	}
	if s.hasCalcs {
		members = append(members, "calculations")
	}
	if held != nil {
		members = append(members, "router")
	}
	fields, _ := v.get("fields")
	if !isObject(v, members...) || !allStrings(fields) {
		return false
	}
	table := texts(fields)
	if !inOrder(table) || slices.ContainsFunc(table, func(path string) bool { return !isPath(path) }) {
		return false
	}
	for _, path := range table {
		s.names.field(path)
	}
	read := func(text value, to *set) bool {
		if text.kind != kindString {
			return false
		}
		if text.str == "all" {
			*to = set{all: true}
			return true
		}
		if len(text.str) != (len(table)+3)/4 {
			return false
		}
		// The position of a path in names is its position in the table, because the names of a new state are empty.
		bits := make([]byte, (len(text.str)+1)/2)
		for i := range len(text.str) {
			c, digit := text.str[i], byte(0)
			switch {
			case c >= '0' && c <= '9':
				digit = c - '0'
			case c >= 'a' && c <= 'f':
				digit = c - 'a' + 10
			default:
				return false
			}
			bits[i/2] |= digit << (4 * (1 - i%2))
		}
		*to = set{bits: string(bits)}
		for at := len(table); at < 8*len(bits); at++ {
			if to.has(at) {
				return false
			}
		}
		return true
	}
	readList := func(list value, to []*set) bool {
		if list.kind != kindArray || len(list.items) != len(to) {
			return false
		}
		for i, text := range list.items {
			if !read(text, to[i]) {
				return false
			}
		}
		return true
	}
	for _, name := range members[1:] {
		list, _ := v.get(name)
		switch name {
		case "router":
			if !read(list, held) {
				return false
			}
		case "calculations":
			if list.kind != kindArray || len(list.items) != len(results) {
				return false
			}
			for i, item := range list.items {
				result, _ := item.get("result")
				of, _ := item.get("marks")
				if !isObject(item, "result", "marks") || !read(result, results[i]) || !readList(of, marks[i]) {
					return false
				}
			}
		default:
			if !readList(list, lists[name]) {
				return false
			}
		}
	}
	// V-4: a fact, an open proposal and an unknown answer have their own field as a source.
	own := func(from set, field string) bool {
		at, ok := s.names.at[field]
		return from.all || (ok && from.has(at))
	}
	for _, f := range s.facts {
		if !own(f.from, f.field) {
			return false
		}
	}
	for _, o := range s.proposals {
		if !own(o.from, o.field) {
			return false
		}
	}
	for _, u := range s.unknown {
		if !own(u.from, u.field) {
			return false
		}
	}
	// V-8: each path of the table is in one bitmap or more.
	var used []set
	s.each(func(one *set) {
		if !one.all {
			used = append(used, *one)
		}
	})
	return len(s.names.of(union(used...))) == len(table)
}

// eventSources gives the set of the event from the state before the pass (V-5).
func (p *pass) eventSources() set {
	unknown := set{all: true}
	effect := func(id string) (set, bool) {
		at := slices.IndexFunc(p.s.effects, func(e effect) bool { return e.id == id })
		if at < 0 {
			return unknown, false
		}
		return p.s.effects[at].from, true
	}
	var from set
	switch p.e.kind {
	case "submission":
		// One union at the end: the number of the fields in a submission has no limit apart from its bytes.
		var sets []set
		for _, name := range []string{"proposals", "group"} {
			for _, item := range p.e.data.list(name) {
				if path, has := item.get("field"); has { // A change that adds or removes an item has no field (A-28).
					sets = append(sets, p.s.names.field(path.str))
				}
				if _, remove := item.get("remove"); remove { // The code item-selected tells the value of the fact (A-32).
					for _, f := range p.d.selecting(p.s, item.text("item")) {
						sets = append(sets, f.from)
					}
				}
			}
		}
		open := map[[2]string]set{}
		for _, o := range p.open {
			open[[2]string{o.event, o.id}] = o.from
		}
		for _, item := range p.e.data.list("confirms") {
			sets = append(sets, open[[2]string{item.text("event"), item.text("proposal")}])
		}
		from = union(sets...)
	case "reply", "display":
		if len(p.e.data.list("output"))+len(p.e.data.list("message")) > 0 {
			return unknown // The words of a person and of a model can tell each field (DS-8).
		}
		return p.planSources()
	case "disclosure":
		if len(p.e.data.list("message")) > 0 {
			return unknown // The words of the person can tell each field (V-5).
		}
		if len(p.e.data.list("parts"))+len(p.e.data.list("card")) > 0 {
			return p.planSources()
		}
		if f, code := p.remoteFunction(); code == "" && f.use == useSelect {
			return p.requestSources(f)
		}
	case "period":
		at := slices.IndexFunc(p.s.proofs, func(e proof) bool { return e.outcome == p.e.data.text("outcome") && e.key == p.e.data.text("proof") })
		if at < 0 {
			return unknown
		}
		return p.s.proofs[at].from
	case "suggestion":
		if held := p.s.router; held != nil && held.effect == p.e.data.text("rank") {
			return held.from
		}
		from, _ = effect(p.e.data.text("rank"))
	case "timer":
		number, _ := count(p.e.data.text("set"))
		at := slices.IndexFunc(p.s.timers, func(t timer) bool { return t.id == p.e.data.text("timer") && t.set == number })
		if at < 0 {
			return unknown
		}
		return p.s.timers[at].from
	case "result":
		from, _ = effect(p.e.data.text("effect"))
	}
	return from
}

// planSources gives the set of a plan: the application can read the full state before it makes the plan (V-5).
func (p *pass) planSources() set {
	if len(p.s.turns) > 0 {
		return set{all: true} // The words of a turn can tell each field (HT-7).
	}
	return p.stateSources()
}

// stateSources gives the union of each set in sources of the state.
func (p *pass) stateSources() set {
	var sets []set
	p.s.each(func(one *set) { sets = append(sets, *one) })
	return union(sets...)
}

// factSources gives the union of the sets of the facts of a fact type or of an item, or of all facts with an empty text.
func (s *state) factSources(of string) set {
	var sets []set
	for _, f := range s.facts {
		if of == "" || scope(f.field) == of {
			sets = append(sets, f.from)
		}
	}
	return union(sets...)
}

// metSources gives the union of the sets of the outcomes that are met (V-7).
func (p *pass) metSources() set {
	of := map[string]set{}
	for _, f := range p.s.facts {
		of[f.field] = f.from
	}
	met, sets := p.met(), []set{}
	for _, rule := range p.d.needs {
		if c := p.s.calcOf(rule.calculation); rule.calculation != "" && c != nil {
			sets = append(sets, c.from) // Q-16: also when the outcome is not met.
			continue
		}
		if !slices.Contains(met, rule.outcome) {
			continue
		}
		if e := p.s.proofOf(rule.outcome, rule.service); e != nil {
			sets = append(sets, e.from) // Q-12
		} else {
			for _, path := range rule.fields {
				sets = append(sets, of[path])
			}
			for _, t := range rule.tests {
				for _, address := range p.s.itemsOf(t.typ) {
					for _, name := range t.fields {
						sets = append(sets, of[address+"."+name]) // The empty set for a field with no fact.
					}
				}
			}
		}
	}
	return union(sets...)
}

// recordSources gives the member from of a record (V-9). p.from has the event and the calls.
func (p *pass) recordSources() value {
	sets := []set{p.from, p.metSources()}
	for _, t := range p.s.tasks {
		sets = append(sets, t.from)
	}
	for _, c := range p.s.calcs {
		sets = append(sets, c.from)
		for _, m := range c.marks {
			sets = append(sets, m.from)
		}
	}
	for _, rule := range p.d.needs {
		if e := p.s.proofOf(rule.outcome, rule.service); e != nil {
			sets = append(sets, e.from)
		}
	}
	from := union(sets...)
	if from.all {
		return str("all")
	}
	return strs(p.s.names.of(from))
}

// fromShape tells if v has the form of the member from (V-9).
func fromShape(v value) bool {
	if v.kind == kindString {
		return v.str == "all"
	}
	return allStrings(v) && inOrder(texts(v)) && !slices.ContainsFunc(texts(v), func(path string) bool { return !isPath(path) })
}
