package core

import (
	"slices"
	"unicode/utf8"
)

// The context of a model call (SPEC.md, section 25).

// The ceilings of CX-4 in bytes, and the numbers of fields and passages.
const (
	maxFixedPart       = 2048 // The part instructions, and the part declaration.
	maxFieldsPart      = 2048
	maxRoutePart       = 1024
	maxPassagesPart    = 6144
	maxPassageEntry    = 2048
	maxHistoryPart     = 4096
	maxContext         = 16384
	maxContextFields   = 16
	maxContextPassages = 3
)

// The limits of C-4.
const (
	maxFunctions      = 64
	maxFunctionTexts  = 256
	maxPassages       = 1024
	maxPassageSources = 256
)

const (
	useReply    = "reply"
	useSelect   = "select"
	routeDevice = "device"
	routeRemote = "remote"
)

// ceilings gives the largest value of each limit of a function (CX-4).
var ceilings = map[string]int{"fields": maxFieldsPart, "route": maxRoutePart, "passages": maxPassagesPart, "history": maxHistoryPart, "context": maxContext}

// function is a function of the declaration (CX-2).
type function struct {
	id, use, route, instructions string
	texts                        []functionText // Only for the use reply.
	fields                       []string       // Only for the use select.
	lists                        []neededList   // Only for the use select.
	limits                       map[string]int
	destination                  string // Only for the route remote (DG-1), as the next two.
	agreements, derived          []string
	derivedTurns                 bool // A request can tell words of the earlier turns (DG-1).
	turns                        int  // The largest number of earlier turns (HT-1). 0 for a function with no such member.
}

// functionText is a reply text that a function can use, with the fields and the passages that the model needs for it.
type functionText struct {
	id               string
	fields, passages []string
	lists            []neededList
}

// passage is a range of bytes of a source (CX-3).
type passage struct {
	id, source string
	start, end int
}

type passageSource struct{ version, digest string }

func listOfObjects(v value, shape func(value) bool) bool {
	return v.kind == kindArray && !slices.ContainsFunc(v.items, func(item value) bool { return !shape(item) })
}

// functionsShape is the part of check 5 of C-2 for the functions, the passages and the sources (CX-1 to CX-3).
func functionsShape(top value) bool {
	for name, shape := range map[string]func(value) bool{"functions": functionShape, "passages": passageShape, "passage_sources": sourceShape} {
		if v, has := top.get(name); has && !listOfObjects(v, shape) {
			return false
		}
	}
	return true
}

func functionShape(f value) bool {
	needs := "fields"
	if f.text("use") == useReply {
		needs = "texts"
	}
	members := []string{"id", "use", "route", "instructions", "limits", needs}
	if turns, has := f.get("turns"); has {
		if turns.kind != kindString || !slices.Contains([]string{"1", "2", "3", "4"}, turns.str) || f.text("route") == routeRemote {
			return false
		}
		members = append(members, "turns")
	}
	if f.text("route") == routeRemote {
		members = append(members, "destination", "agreements", "derived")
	}
	if _, has := f.get("derived_turns"); has {
		if !turnsShape(f) {
			return false
		}
		members = append(members, "derived_turns")
	}
	if _, has := f.get("lists"); has && needs == "fields" {
		members = append(members, "lists")
	}
	if !isObject(f, members...) || !isString(f, "id") || !isString(f, "use") || !isString(f, "route") ||
		!isString(f, "instructions") || f.text("instructions") == "" {
		return false
	}
	if (f.text("use") != useReply && f.text("use") != useSelect) || (f.text("route") != routeDevice && f.text("route") != routeRemote) {
		return false
	}
	if f.text("route") == routeRemote && !remoteShape(f) {
		return false
	}
	limits, _ := f.get("limits")
	if limits.kind != kindObject {
		return false
	}
	for _, m := range limits.members {
		if ceilings[m.name] == 0 || m.value.kind != kindString {
			return false
		}
	}
	if needs == "fields" {
		fields, _ := f.get("fields")
		return allStrings(fields) && neededShape(f)
	}
	texts, _ := f.get("texts")
	return len(texts.items) > 0 && listOfObjects(texts, func(t value) bool {
		fields, _ := t.get("fields")
		passages, _ := t.get("passages")
		members := []string{"id", "fields", "passages"}
		if _, has := t.get("lists"); has {
			members = append(members, "lists")
		}
		return isObject(t, members...) && isString(t, "id") && allStrings(fields) && allStrings(passages) && neededShape(t)
	})
}

func passageShape(v value) bool {
	return isObject(v, "id", "source", "start", "end") && isString(v, "id") && isString(v, "source") && isString(v, "start") && isString(v, "end")
}

func sourceShape(v value) bool {
	return isObject(v, "id", "version", "digest") && isString(v, "id") && isString(v, "version") && isString(v, "digest") && isDigest(v.text("digest"))
}

// functionsIDs is the part of check 6 of C-2 for the functions, the passages and the sources.
func functionsIDs(top value) bool {
	badPath := func(path value) bool { return !isFieldPath(path.str) }
	badID := func(id value) bool { return !isID(id.str) }
	for _, f := range top.list("functions") {
		if !isID(f.text("id")) || slices.ContainsFunc(f.list("fields"), badPath) || !neededIDs(f) || !remoteIDs(f) {
			return false
		}
		for _, t := range f.list("texts") {
			if !isID(t.text("id")) || slices.ContainsFunc(t.list("fields"), badPath) || slices.ContainsFunc(t.list("passages"), badID) || !neededIDs(t) {
				return false
			}
		}
	}
	return !slices.ContainsFunc(top.list("passages"), func(v value) bool { return !isID(v.text("id")) || !isID(v.text("source")) }) &&
		!slices.ContainsFunc(top.list("passage_sources"), func(v value) bool { return !isID(v.text("id")) || !isID(v.text("version")) })
}

// readFunctions reads the functions, the passages and the sources. The result is false when a count is not a full match of its
// grammar (check 8 of C-2).
func (d *declaration) readFunctions(top value) bool {
	numbers := true
	number := func(s string) int {
		n, ok := count(s)
		numbers = numbers && ok
		return n
	}
	for _, item := range top.list("functions") {
		f := function{id: item.text("id"), use: item.text("use"), route: item.text("route"), instructions: item.text("instructions"),
			fields: texts(value{items: item.list("fields")}), lists: neededLists(item), limits: map[string]int{},
			destination: item.text("destination"), agreements: texts(value{items: item.list("agreements")}), derived: texts(value{items: item.list("derived")}), derivedTurns: item.text("derived_turns") == "yes"}
		for _, t := range item.list("texts") {
			f.texts = append(f.texts, functionText{t.text("id"), texts(value{items: t.list("fields")}), texts(value{items: t.list("passages")}), neededLists(t)})
		}
		for name, ceiling := range ceilings {
			f.limits[name] = ceiling
		}
		if _, has := item.get("turns"); has {
			f.turns = number(item.text("turns"))
		}
		limits, _ := item.get("limits")
		for _, m := range limits.members {
			f.limits[m.name] = number(m.value.str)
		}
		d.functions = append(d.functions, f)
	}
	for _, v := range top.list("passages") {
		d.passages = append(d.passages, passage{v.text("id"), v.text("source"), number(v.text("start")), number(v.text("end"))})
	}
	d.passageSources = map[string]passageSource{}
	for _, v := range top.list("passage_sources") {
		d.passageSources[v.text("id")] = passageSource{v.text("version"), v.text("digest")} // Check 11 refuses a second source with this ID.
	}
	return numbers
}

// twiceInFunctions is the part of check 11 of C-2 for the functions, the passages and the sources.
func twiceInFunctions(top value, types, fields, replies, functions, passages, sources, agreements *smallest) {
	ids := func(items []value) (out []string) {
		for _, v := range items {
			out = append(out, v.text("id"))
		}
		return out
	}
	twice(ids(top.list("functions")), functions)
	twice(ids(top.list("passages")), passages)
	twice(ids(top.list("passage_sources")), sources)
	for _, f := range top.list("functions") {
		twice(texts(value{items: f.list("fields")}), fields)
		twiceInLists(f, types, fields)
		twice(texts(value{items: f.list("derived")}), fields)
		twice(texts(value{items: f.list("agreements")}), agreements)
		twice(ids(f.list("texts")), replies)
		for _, t := range f.list("texts") {
			twice(texts(value{items: t.list("fields")}), fields)
			twiceInLists(t, types, fields)
			twice(texts(value{items: t.list("passages")}), passages)
		}
	}
}

// functionsInLimits is the part of check 12 of C-2 for the functions, the passages and the sources (C-4, CX-4).
func (d *declaration) functionsInLimits(top value) bool {
	if len(d.functions) > maxFunctions || len(d.passages) > maxPassages || len(top.list("passage_sources")) > maxPassageSources {
		return false
	}
	for _, f := range d.functions {
		if len(f.fields)+weight(f.lists) > maxContextFields || len(f.texts) > maxFunctionTexts ||
			len(str(f.instructions).json()) > maxFixedPart || len(f.declared().json()) > maxFixedPart {
			return false
		}
		for name, ceiling := range ceilings {
			if f.limits[name] > ceiling {
				return false
			}
		}
		if slices.ContainsFunc(f.texts, func(t functionText) bool {
			return len(t.fields)+weight(t.lists) > maxContextFields || len(t.passages) > maxContextPassages
		}) {
			return false
		}
	}
	return true
}

// functionFaults are the checks 27 to 31 of C-2, and the part of check 17 for the functions.
type functionFaults struct{ field, itemType, text, source, passage, slot, slotType, identifier smallest }

func (d *declaration) functionFaults(identifier map[string]bool) (out functionFaults) {
	known := map[string]bool{}
	for _, p := range d.passages {
		known[p.id] = true
		if _, has := d.passageSources[p.source]; !has {
			out.source.add(p.source)
		}
	}
	for _, f := range d.functions {
		fields, lists := slices.Clone(f.fields), slices.Clone(f.lists)
		for _, t := range f.texts {
			fields, lists = append(fields, t.fields...), append(lists, t.lists...)
			r, has := d.replies[t.id]
			if !has {
				out.text.add(t.id)
			}
			for _, path := range r.fields() {
				if !slices.Contains(t.fields, path) {
					out.slot.add(path)
				}
			}
			for _, l := range r.itemSlots() {
				switch {
				case l.named(t.lists):
				case l.field == "":
					out.slotType.add(l.typ)
				default:
					out.slot.add(l.name())
				}
			}
			for _, id := range t.passages {
				if !known[id] {
					out.passage.add(id)
				}
			}
		}
		for _, path := range fields {
			if d.fields[path] == nil {
				out.field.add(path)
			}
			if f.route == routeRemote && identifier[path] {
				out.identifier.add(path)
			}
		}
		for _, l := range lists {
			typ := d.items[l.typ]
			if typ == nil {
				out.itemType.add(l.typ)
			}
			for i, path := range l.paths() {
				if typ == nil || typ.fields[l.fields[i]] == nil {
					out.field.add(path)
				}
				if f.route == routeRemote && identifier[path] {
					out.identifier.add(path)
				}
			}
		}
	}
	return out
}

// declared gives the part declaration (CX-7): the IDs of the texts that the function can use.
func (f function) declared() value {
	ids := arr()
	for _, t := range f.texts {
		ids.items = append(ids.items, str(t.id))
	}
	return ids
}

// selection is what the plan or the list needs from the state and from the sources (CX-6).
type selection struct {
	fields, passages []string
	lists            []neededList
	route            value
}

// selectReply selects for a function with the use reply. texts has the texts of an accepted plan with one part or more, in the
// order of the plan. The result is the smallest ID of a text that the function does not declare, or an empty string.
func (f function) selectReply(plan []replyText, order []passage) (selection, string) {
	var s selection
	var undeclared smallest
	kind := "answer"
	switch plan[len(plan)-1].kind {
	case textClarification:
		kind = "clarify"
	case textRequest:
		kind = "request"
		if len(plan) > 1 {
			kind = "answer-and-request"
		}
	}
	parts, step := arr(), ""
	for _, r := range plan {
		at := slices.IndexFunc(f.texts, func(t functionText) bool { return t.id == r.id })
		if at < 0 {
			undeclared.add(r.id)
			continue
		}
		t := f.texts[at]
		s.fields = append(s.fields, t.fields...)
		s.lists = append(s.lists, t.lists...)
		s.passages = append(s.passages, t.passages...)
		part := []string{r.kind, "[" + r.id + "]"}
		for _, path := range slices.Concat(r.slotNames(), r.ask) { // The slots, and then the field of ask.
			if !slices.Contains(part, path) {
				part = append(part, path)
			}
		}
		for _, p := range order {
			if slices.Contains(t.passages, p.id) {
				part = append(part, p.id)
			}
		}
		parts.items = append(parts.items, strs(part))
		if r.kind == textRequest {
			step = r.step
		}
	}
	s.route = arr(str("plan"), str(kind), parts)
	if step != "" {
		s.route.items = append(s.route.items, str(step))
	}
	return s, undeclared.id
}

// callShape tells if v is the input call of context (CX-5).
func callShape(v value) bool {
	message, _ := v.get("message")
	members := []string{"function", "message"}
	if _, has := v.get("chat"); has {
		if !isIDMember(v, "chat") {
			return false
		}
		members = append(members, "chat")
	}
	return isObject(v, members...) && isIDMember(v, "function") && allStrings(message) && len(message.items) <= 1 &&
		!slices.ContainsFunc(message.items, func(m value) bool { return m.str == "" })
}

// readSources reads the input sources of context (CX-5): the text of each source.
func readSources(data []byte) (map[string]string, bool) {
	v, err := readJSON(data)
	if err != nil || !listOfObjects(v, func(s value) bool { return isObject(s, "id", "text") && isIDMember(s, "id") && isString(s, "text") }) {
		return nil, false
	}
	out := map[string]string{}
	for _, s := range v.items {
		if _, has := out[s.text("id")]; has {
			return nil, false
		}
		out[s.text("id")] = s.text("text")
	}
	return out, true
}

// read gives the text of the passage. The second result is false when the range is not in the text, or when an end of the range
// is in a character.
func (p passage) read(text string) (string, bool) {
	boundary := func(at int) bool { return at == len(text) || (at < len(text) && utf8.RuneStart(text[at])) }
	if !boundary(p.start) || !boundary(p.end) {
		return "", false
	}
	return text[p.start:p.end], true
}

// Context does the operation context (CX-5): the exact bytes of one model call. event is the event of the last pass of state, call
// names the function and has the current message, and sources has the text of each source that the call needs. Data of the result
// has the context. The operation calls no model.
func Context(declaration, graph, table, state, event, call, sources []byte) Result {
	d, s, e, fault := lastPass(declaration, graph, table, state, event)
	if fault != nil {
		return fault.result()
	}
	if len(call) > maxBytes {
		return refuse("file-too-large", "call").result()
	}
	if len(sources) > maxBytes {
		return refuse("file-too-large", "sources").result()
	}
	c, err := readJSON(call)
	if err != nil || !callShape(c) {
		return refuse("invalid-context-call", "call").result()
	}
	held, ok := readSources(sources)
	if !ok {
		return refuse("invalid-context-sources", "sources").result()
	}
	f, fault := d.deviceFunction(c.text("function"))
	if fault != nil {
		return fault.result()
	}
	if _, has := c.get("chat"); has != (f.turns > 0) {
		return refuse("invalid-context-call", "call").result()
	}
	chosen, fault := d.choose(f, s, e)
	if fault != nil {
		return fault.result()
	}
	passages, fault := d.passagesPart(chosen.passages, held)
	if fault != nil {
		return fault.result()
	}
	return f.encode(d, s, e, chosen, passages, c)
}

// deviceFunction gives the function of a call (CX-5, checks 8 and 9).
func (d *declaration) deviceFunction(id string) (function, *refusal) {
	at := slices.IndexFunc(d.functions, func(f function) bool { return f.id == id })
	if at < 0 {
		return function{}, refuse("unknown-function", "call")
	}
	if d.functions[at].route != routeDevice {
		return function{}, refuse("context-disclosure", "call")
	}
	return d.functions[at], nil
}

// choose does the checks of CX-5 on the plan or on the list, and it gives the selection of CX-6.
func (d *declaration) choose(f function, s *state, e *event) (selection, *refusal) {
	if f.use == useReply {
		if _, _, ok := currentPlan(d, s, e); !ok {
			return selection{}, refuse("no-reply", "event")
		}
		var plan []replyText
		for _, id := range e.data.list("parts") {
			plan = append(plan, d.replies[id.str])
		}
		if len(plan) == 0 {
			return selection{}, refuse("context-stopped", "event")
		}
		chosen, undeclared := f.selectReply(plan, d.passages)
		if undeclared != "" {
			return selection{}, refuseSubject("context-undeclared", "event", "text", undeclared)
		}
		return chosen, nil
	}
	ranked, list := 0, []value(nil)
	if s.router != nil {
		ranked, _ = numbered(s.router.effect, 'e')
		list = s.router.list.items
	}
	if (&pass{d: d, s: s, e: e}).newerRank(ranked) {
		return selection{}, refuse("context-stale", "state")
	}
	steps := arr()
	for _, item := range list {
		if isString(item, "step") {
			steps.items = append(steps.items, str(item.text("step")))
		}
	}
	if len(steps.items) == 0 {
		return selection{}, refuse("context-step", "state")
	}
	return selection{fields: f.fields, lists: f.lists, route: arr(str("list"), steps)}, nil
}

// passagesPart gives the part passages (CX-7). held has the text of each source of the input.
func (d *declaration) passagesPart(wanted []string, held map[string]string) (value, *refusal) {
	var chosen []passage
	needed := map[string]bool{}
	for _, p := range d.passages {
		if slices.Contains(wanted, p.id) {
			chosen = append(chosen, p)
			needed[p.source] = true
		}
	}
	for id := range needed {
		if text, has := held[id]; !has || digest([]byte(text)) != d.passageSources[id].digest {
			return value{}, refuse("context-passage", "sources")
		}
	}
	if len(held) != len(needed) {
		return value{}, refuse("context-passage", "sources")
	}
	part := arr()
	for _, p := range chosen {
		text, ok := p.read(held[p.source])
		if !ok {
			return value{}, refuse("context-passage", "declaration")
		}
		part.items = append(part.items, strs([]string{p.id, p.source, d.passageSources[p.source].version, countText(p.start), countText(p.end), text}))
	}
	return part, nil
}

// fieldsPart gives the part fields (CX-7), in the order of the declaration, with the state of each field (CX-11).
func (d *declaration) fieldsPart(wanted []string, s *state) value {
	part := arr()
	for _, path := range d.order {
		if !slices.Contains(wanted, path) {
			continue
		}
		standing := s.standing(path)
		if d.fields[path].kind == typeItem {
			standing = standing[:1] // A-32: the context has no ID of an item.
		}
		part.items = append(part.items, strs(append([]string{path}, standing...)))
	}
	return part
}

// standing gives the state of a field in a context, and its value only when it is a fact (CX-11).
func (s *state) standing(path string) []string {
	if at := slices.IndexFunc(s.facts, func(f fact) bool { return f.field == path }); at >= 0 {
		return []string{"admitted", s.facts[at].value}
	}
	if slices.ContainsFunc(s.proposals, func(o proposal) bool { return o.field == path }) {
		return []string{"awaiting-decision"}
	}
	if s.unknownAt(path) >= 0 {
		return []string{"does-not-know"}
	}
	return []string{"not-answered"}
}

// encode checks the limits of CX-4 and gives the result of CX-8.
func (f function) encode(d *declaration, s *state, e *event, chosen selection, passages, call value) Result {
	message, _ := call.get("message")
	turns := arr()
	for _, t := range s.turnsFor(f, call.text("chat")) {
		turns.items = append(turns.items, arr(str(t.message), strs(t.reply)))
	}
	history := arr(turns, message)
	fields, lists := d.fieldsPart(chosen.fields, s), d.mergeLists(chosen.lists)
	counted := len(fields.items) + weight(lists)
	for _, l := range lists {
		fields.items = append(fields.items, s.listEntry(l))
	}
	out, sizes := obj(), obj()
	for _, part := range []struct {
		name  string
		value value
		fits  bool
	}{
		{"instructions", str(f.instructions), true}, // Check 12 of C-2 has the limits of the first two parts.
		{"declaration", f.declared(), true},
		{"fields", fields, counted <= maxContextFields},
		{"route", chosen.route, true},
		{"passages", passages, len(passages.items) <= maxContextPassages &&
			!slices.ContainsFunc(passages.items, func(p value) bool { return len(p.json()) > maxPassageEntry })},
		{"history", history, true},
	} {
		size := len(part.value.json())
		if limit, has := f.limits[part.name]; !part.fits || (has && size > limit) {
			r := refuse("context-part-too-large", "call").result()
			r.Part = part.name
			r.json = r.json.with("part", str(part.name))
			return r
		}
		out = out.with(part.name, part.value)
		sizes = sizes.with(part.name, str(countText(size)))
	}
	data := out.json()
	if len(data) > f.limits["context"] {
		return refuse("context-too-large", "call").result()
	}
	return Result{Status: "ok", Data: data, json: obj("status", "ok", "function", f.id, "event", e.id, "sequence", countText(s.sequence),
		"context", string(data), "sizes", sizes, "size", countText(len(data)))}
}
