package core

import "slices"

// The disclosure gate (SPEC.md, section 30). It decides if a request to a remote model is permitted. It sends nothing.

// remoteShape tells if the members of DG-1 of a remote function have their shape.
func remoteShape(f value) bool {
	agreements, _ := f.get("agreements")
	derived, _ := f.get("derived")
	return isString(f, "destination") && allStrings(agreements) && len(agreements.items) > 0 && allStrings(derived)
}

// turnsShape tells if the member derived_turns of a function has its shape (DG-1).
func turnsShape(f value) bool {
	return isString(f, "derived_turns") && f.text("derived_turns") == "yes" && f.text("route") == routeRemote && f.text("use") == useReply
}

// remoteIDs is the part of check 6 of C-2 for the members of DG-1.
func remoteIDs(f value) bool {
	return f.text("route") != routeRemote || isID(f.text("destination")) &&
		!slices.ContainsFunc(f.list("agreements"), func(id value) bool { return !isID(id.str) }) &&
		!slices.ContainsFunc(f.list("derived"), func(path value) bool { return !isFieldPath(path.str) })
}

// remoteFaults are the checks 35 and 36 of C-2, and the part of check 17 for the fields of derived.
func (d *declaration) remoteFaults() (field, agreement, function smallest) {
	for _, f := range d.functions {
		if f.route != routeRemote {
			continue
		}
		for _, path := range f.derived {
			if typ := d.items[scope(path)]; d.fields[path] == nil && (typ == nil || typ.fields[path[len(scope(path))+1:]] == nil) {
				field.add(path)
			}
		}
		named := false
		for _, id := range f.agreements {
			a, has := d.agreements[id]
			if !has {
				agreement.add(id)
			}
			named = named || slices.Contains(a.destinations, f.destination)
		}
		if !named {
			function.add(f.id)
		}
	}
	return field, agreement, function
}

// messageShape tells if the member message has one message maximum. A message needs a chat (E-6).
func messageShape(data value) bool {
	message, _ := data.get("message")
	return allStrings(message) && len(message.items) <= len(data.list("chat")) &&
		!slices.ContainsFunc(message.items, func(m value) bool { return !messageFits(m.str) })
}

// disclosureShape tells if data is the data of a disclosure (E-6).
func disclosureShape(data value) bool {
	after, _ := data.get("after")
	parts, _ := data.get("parts")
	card, _ := data.get("card")
	return isObject(data, "after", "function", "parts", "card", "chat", "message") && isIDMember(data, "function") && chatShape(data) && messageShape(data) &&
		planShape(obj("after", after, "parts", parts, "card", card))
}

// remoteFunction gives the function of the event. The code is not empty when the declaration does not have it as a remote function.
func (p *pass) remoteFunction() (f function, code string) {
	at := slices.IndexFunc(p.d.functions, func(f function) bool { return f.id == p.e.data.text("function") })
	if at < 0 {
		return function{}, "unknown-function"
	}
	if p.d.functions[at].route != routeRemote {
		return function{}, "function-not-remote"
	}
	return p.d.functions[at], ""
}

// agreedFor gives the valid entry of an agreement for the chat of the event (DG-3, check 5), or nil.
func (p *pass) agreedFor(id string) *agreed {
	declared := p.d.agreements[id]
	var chat []string
	if declared.span == spanChat {
		chat = texts(value{items: p.e.data.list("chat")})
	}
	for i := range p.s.agreements {
		if a := &p.s.agreements[i]; a.key() == agreedKey(id, chat) {
			if a.text != declared.text || !slices.Equal(a.destinations, p.d.terms(declared)) {
				return nil
			}
			return a
		}
	}
	return nil
}

// request is the selection of an accepted request, or the code and the subject of a refusal.
type request struct {
	function function
	chosen   selection
	derived  []string
	events   []value // One object for each agreement of the function.
	code     string
	subject  *value
}

// request does the checks of DG-3 after the comparison of after.
func (p *pass) request() request {
	refused := func(code string) request { return request{code: code} }
	f, code := p.remoteFunction()
	if code != "" {
		return refused(code)
	}
	needsChat := slices.ContainsFunc(f.agreements, func(id string) bool { return p.d.agreements[id].span == spanChat })
	if needsChat != (len(p.e.data.list("chat")) == 1) {
		return refused("agreement-chat")
	}
	out := request{function: f}
	for _, id := range f.agreements {
		a := p.agreedFor(id)
		if a == nil {
			subject := obj("kind", "agreement", "id", id)
			return request{code: "agreement-missing", subject: &subject}
		}
		out.events = append(out.events, obj("agreement", id, "event", a.event))
	}
	if code = p.messageCode(); code != "" {
		return refused(code)
	}
	if out.chosen, code = p.requested(f); code != "" {
		return refused(code)
	}
	if f.use == useReply && len(p.s.turns) > 0 && !f.derivedTurns {
		return refused("turns-undeclared")
	}
	from := p.requestSources(f)
	if from.all {
		return refused("disclosure-undeclared")
	}
	var undeclared smallest
	sent := out.chosen.paths()
	for _, path := range p.s.names.of(from) {
		path = declaredPath(path)
		if !f.declares(path) {
			undeclared.add(path)
		}
		if !slices.Contains(sent, path) && !slices.Contains(out.derived, path) {
			out.derived = append(out.derived, path)
		}
	}
	if undeclared.found {
		subject := obj("kind", "field", "id", undeclared.id)
		return request{code: "disclosure-undeclared", subject: &subject}
	}
	slices.SortFunc(out.derived, compare)
	return out
}

// messageCode does the checks 6 to 8 of DG-3. The gate never changes a message: each finding refuses the request (DG-9).
func (p *pass) messageCode() string {
	for _, message := range p.e.data.list("message") {
		if p.d.screen == nil {
			return "screen-missing"
		}
		normal := normalText(message.str)
		if found, _ := p.d.screen.find(normal); len(found) > 0 {
			return firstCode(found)
		}
		if string(normal) != message.str {
			return "message-not-normal"
		}
	}
	return ""
}

// requested does the checks 9 to 13 of DG-3 and gives the selection of CX-6.
func (p *pass) requested(f function) (selection, string) {
	if f.use == useSelect {
		if len(p.e.data.list("parts"))+len(p.e.data.list("card")) > 0 {
			return selection{}, "invalid-reply-plan"
		}
		chosen, fault := p.d.choose(f, p.s, p.e)
		if fault != nil {
			return selection{}, fault.reason
		}
		return chosen, ""
	}
	if _, _, code := p.plan(); code != "" {
		return selection{}, code
	}
	var plan []replyText
	for _, id := range p.e.data.list("parts") {
		plan = append(plan, p.d.replies[id.str])
	}
	if len(plan) == 0 {
		return selection{}, "context-stopped"
	}
	chosen, undeclared := f.selectReply(plan, p.d.passages)
	if undeclared != "" {
		return selection{}, "context-undeclared"
	}
	return chosen, ""
}

// declaredPath gives the path of a field with no item, for example borrower.name for borrower.b1.name.
func declaredPath(path string) string {
	address := scope(path)
	if !isItemAddress(address) {
		return path
	}
	return scope(address) + path[len(address):]
}

// paths gives each selected field, with no item.
func (s selection) paths() []string {
	out := slices.Clone(s.fields)
	for _, l := range s.lists {
		out = append(out, l.paths()...)
	}
	return out
}

// declares tells if a path is declared for the requests of the function (DG-4).
func (f function) declares(path string) bool {
	has := func(fields []string, lists []neededList) bool {
		return slices.Contains(selection{fields: fields, lists: lists}.paths(), path)
	}
	return slices.Contains(f.derived, path) || has(f.fields, f.lists) || slices.ContainsFunc(f.texts, func(t functionText) bool { return has(t.fields, t.lists) })
}

// requestSources gives the set of a request (DG-4).
func (p *pass) requestSources(f function) set {
	if f.use == useReply {
		return p.stateSources()
	}
	var sets []set
	if p.s.router != nil {
		sets = append(sets, p.s.router.from)
	}
	selected := selection{fields: f.fields, lists: f.lists}.paths()
	add := func(path string, from set) {
		if slices.Contains(selected, declaredPath(path)) {
			sets = append(sets, from)
		}
	}
	for _, one := range p.s.facts {
		add(one.field, one.from)
	}
	for _, one := range p.s.proposals {
		add(one.field, one.from)
	}
	for _, one := range p.s.unknown {
		add(one.field, one.from)
	}
	for _, one := range p.s.removed {
		add(one.field, one.from)
	}
	return union(sets...)
}

// disclose is the pass of a disclosure (DG-3 to DG-6). It tells if the request is accepted.
func (p *pass) disclose() bool {
	r := request{code: "stale-disclosure"}
	if after, _ := count(p.e.data.text("after")); after == p.s.sequence {
		r = p.request()
	}
	var result value
	result.kind = kindObject
	for _, name := range []string{"function", "parts", "card", "chat"} {
		member, _ := p.e.data.get(name)
		result = result.with(name, member)
	}
	if r.code != "" {
		result = result.with("result", str("refused")).with("code", str(r.code))
		if r.subject != nil {
			result = result.with("subject", *r.subject)
		}
	} else {
		result = p.d.selected(result.with("destination", str(r.function.destination)), r.chosen).with("derived", strs(r.derived))
		if r.function.use == useReply && len(p.s.turns) > 0 {
			turns := arr()
			for _, t := range p.s.turns {
				turns.items = append(turns.items, str(countText(t.sequence)))
			}
			result = result.with("turns", turns)
		}
		if len(p.e.data.list("message")) > 0 {
			result = result.with("message", str("screened"))
		}
		result = result.with("agreements", arr(r.events...)).with("result", str("accepted"))
	}
	p.disclosed = &result
	return r.code == ""
}

// receiptShape tells if the member disclosure of a record has the form of DG-6 for its result.
func receiptShape(v value) bool {
	words := func(name string, ok func(string) bool) bool {
		return isArray(v, name) && !slices.ContainsFunc(v.list(name), func(one value) bool { return one.kind != kindString || !ok(one.str) })
	}
	if !isIDMember(v, "function") || !words("parts", isID) || !words("card", isID) || !words("chat", isID) {
		return false
	}
	members := []string{"function", "parts", "card", "chat", "result"}
	if v.text("result") == "refused" {
		members = append(members, "code")
		if subject, has := v.get("subject"); has {
			members = append(members, "subject")
			if !isObject(subject, "kind", "id") || !isString(subject, "kind") || !isString(subject, "id") {
				return false
			}
		}
		return isObject(v, members...) && isIDMember(v, "code")
	}
	members = append(members, "destination", "fields", "passages", "derived", "agreements")
	if lists, has := v.get("lists"); has {
		members = append(members, "lists")
		if !isArray(v, "lists") || len(lists.items) == 0 || slices.ContainsFunc(lists.items, func(l value) bool {
			return !isObject(l, "type", "fields") || !isString(l, "type") || !isArray(l, "fields") ||
				slices.ContainsFunc(l.list("fields"), func(f value) bool { return f.kind != kindString })
		}) {
			return false
		}
	}
	if _, has := v.get("turns"); has {
		members = append(members, "turns")
		if !words("turns", func(s string) bool { _, ok := count(s); return ok }) || len(v.list("turns")) == 0 {
			return false
		}
	}
	if _, has := v.get("message"); has {
		members = append(members, "message")
		if v.text("message") != "screened" {
			return false
		}
	}
	return isObject(v, members...) && v.text("result") == "accepted" && isIDMember(v, "destination") && words("fields", isPath) &&
		words("passages", isID) && words("derived", isPath) && eachObject(v, "agreements", "agreement", "event")
}

// Release tells if the decision of a disclosure is still current (DG-10). state is the state after the last pass, and event, record
// and key are the event, the record and the key of that pass. It sends nothing, and the result has no bytes of a request.
func Release(declaration, graph, table, state, event, record, key []byte) Result {
	d, _, e, fault := lastPass(declaration, graph, table, state, event)
	if fault != nil {
		return fault.result()
	}
	if e.kind != "disclosure" {
		return refuse("no-disclosure", "event").result()
	}
	v, err := readJSON(record)
	if err != nil || !recordShape(v, form{second: true, third: true}) {
		return refuse("invalid-release-record", "record").result()
	}
	receipt, has := v.get("disclosure")
	if has && !receiptShape(receipt) {
		return refuse("invalid-release-record", "record").result()
	}
	if len(key) != keyBytes {
		return refuse("invalid-key", "key").result()
	}
	named, _ := v.get("event")
	if named.text("id") != e.id || named.text("type") != e.typ || named.text("sequence") != countText(e.sequence) || !sameTag(key, event, v) ||
		slices.ContainsFunc([]string{"function", "parts", "card", "chat"}, func(name string) bool { return !sameMember(e.data, receipt, name) }) {
		return refuse("record-mismatch", "record").result()
	}
	if pinned, _ := v.get("declaration"); pinned.text("version") != d.version || pinned.text("digest") != d.digest {
		return refuse("declaration-mismatch", "record").result()
	}
	if receipt.text("result") != "accepted" {
		return refuse("disclosure-refused", "record").result()
	}
	at := slices.IndexFunc(d.functions, func(f function) bool { return f.id == e.data.text("function") })
	_, screened := receipt.get("message")
	if at < 0 || d.functions[at].destination != receipt.text("destination") || screened != (len(e.data.list("message")) > 0) {
		return refuse("record-mismatch", "record").result()
	}
	return Result{Status: "ok", json: obj("status", "ok", "disclosure", e.id, "sequence", countText(e.sequence),
		"function", receipt.text("function"), "destination", receipt.text("destination"))}
}
