package core

import "slices"

// resultType is the one event type that a declaration does not name (E-2).
const resultType = "effect-result"

// event is an event with its full envelope (E-1).
type event struct {
	full     value
	id       string
	kind     string
	typ      string
	sequence int
	data     value
}

// dataShape tells if data has exactly the members of its kind, with their values (E-6).
func dataShape(kind string, data value) bool {
	if !onlyText(data) {
		return false
	}
	switch kind {
	case "submission":
		if isGroup(data) {
			return groupShape(data)
		}
		if !isObject(data, "proposals", "confirms") || !isArray(data, "proposals") || !isArray(data, "confirms") {
			return false
		}
		for _, p := range data.list("proposals") {
			if !isObject(p, "id", "field", "value", "source") || !isString(p, "value") || !isString(p, "source") ||
				!isString(p, "id") || !isID(p.text("id")) || !isString(p, "field") || !isPath(p.text("field")) {
				return false
			}
		}
		for _, c := range data.list("confirms") {
			if !isObject(c, "event", "proposal") || !isIDMember(c, "event") || !isIDMember(c, "proposal") {
				return false
			}
		}
		return true
	case "action":
		return isObject(data, "step", "actor", "tenant") && isIDMember(data, "step") && isIDMember(data, "actor") && isIDMember(data, "tenant")
	case "suggestion":
		suggested, _ := data.get("suggested")
		if !isObject(data, "rank", "suggested") || !isIDMember(data, "rank") || !allStrings(suggested) || len(suggested.items) > 1 {
			return false
		}
		return len(suggested.items) == 0 || isID(suggested.items[0].str)
	case "reply":
		return planShape(data)
	case "display":
		return displayShape(data)
	case "period":
		return isObject(data, "outcome", "proof") && isIDMember(data, "outcome") && isIDMember(data, "proof")
	case "agreement":
		return agreementEventShape(data)
	case "disclosure":
		return disclosureShape(data)
	case "timer":
		_, ok := count(data.text("set"))
		return isObject(data, "timer", "set") && isIDMember(data, "timer") && isString(data, "set") && ok
	case "result":
		result, _ := data.get("result")
		return isObject(data, "effect", "result") && isIDMember(data, "effect") && result.kind == kindObject
	}
	return false
}

// isIDMember tells if the member with this name is a string that is an ID (N-2).
func isIDMember(v value, name string) bool { return isString(v, name) && isID(v.text(name)) }

// maxGroup is the maximum number of changes in a group, and of its checks (E-7).
const maxGroup = 1024

// isGroup tells if the data of a submission has the group form (E-7).
func isGroup(data value) bool {
	_, group := data.get("group")
	return group
}

// groupShape tells if data has the members of the group form and follows its rules (E-7).
func groupShape(data value) bool {
	if !isObject(data, "group", "checks") || !isArray(data, "group") || !isArray(data, "checks") ||
		len(data.list("group")) == 0 || len(data.list("group")) > maxGroup || len(data.list("checks")) > maxGroup {
		return false
	}
	known := func(v value) bool {
		_, ok := count(v.text("expected_revision"))
		return isString(v, "expected_revision") && ok && isString(v, "field") && isPath(v.text("field"))
	}
	var ids, fields, items, gone, lists []string
	for _, c := range data.list("group") {
		if _, change := c.get("list"); change {
			if !listChange(c) {
				return false
			}
			ids, lists = append(ids, c.text("id")), append(lists, c.text("list"))
			continue
		}
		if _, change := c.get("item"); change {
			add := isObject(c, "id", "item", "source", "add") && isString(c, "add") && c.text("add") == "yes"
			remove := isObject(c, "id", "item", "source", "remove") && isString(c, "remove") && c.text("remove") == "yes"
			if !(add || remove) || !isIDMember(c, "id") || !isString(c, "item") || !isItemAddress(c.text("item")) || !isString(c, "source") || c.text("source") != "user" {
				return false
			}
			ids, items = append(ids, c.text("id")), append(items, c.text("item"))
			if remove {
				gone = append(gone, c.text("item"))
			}
			continue
		}
		value := isObject(c, "id", "field", "source", "expected_revision", "value") && isString(c, "value")
		remove := isObject(c, "id", "field", "source", "expected_revision", "remove") && isString(c, "remove") && c.text("remove") == "yes"
		unknown := isObject(c, "id", "field", "source", "expected_revision", "unknown") && isString(c, "unknown") && c.text("unknown") == "yes"
		if !(value || remove || unknown) || !isIDMember(c, "id") || !known(c) || !isString(c, "source") || c.text("source") != "user" {
			return false
		}
		ids, fields = append(ids, c.text("id")), append(fields, c.text("field"))
	}
	// A group that removes an item changes no field of it. It can name such a field in checks.
	if slices.ContainsFunc(fields, func(path string) bool { return isItemPath(path) && slices.Contains(gone, scope(path)) }) {
		return false
	}
	for _, c := range data.list("checks") {
		if !isObject(c, "field", "expected_revision") || !known(c) {
			return false
		}
		fields = append(fields, c.text("field"))
	}
	return !hasTwice(ids) && !hasTwice(fields) && !hasTwice(items) && !hasTwice(lists)
}

// namesItem tells if a submission has an item, a list or a path of an item (A-28, A-31).
func namesItem(data value) bool {
	return slices.ContainsFunc(slices.Concat(data.list("proposals"), data.list("group"), data.list("checks")), func(v value) bool {
		_, change := v.get("item")
		_, list := v.get("list")
		return change || list || isItemPath(v.text("field"))
	})
}

// submissionRules tells if a submission follows the rules of A-3: no two proposals with one id or one
// field, and no two equal confirmations.
func submissionRules(data value) bool {
	var ids, fields, confirms []string
	for _, p := range data.list("proposals") {
		ids = append(ids, p.text("id"))
		fields = append(fields, p.text("field"))
	}
	for _, c := range data.list("confirms") {
		// An ID has no space, so the pair has one form.
		confirms = append(confirms, c.text("event")+" "+c.text("proposal"))
	}
	return !hasTwice(ids) && !hasTwice(fields) && !hasTwice(confirms)
}

// envelope tells if v has the envelope of E-1, with each member in its form.
func envelope(v value) bool {
	_, ok := count(v.text("sequence"))
	data, _ := v.get("data")
	return isObject(v, "id", "source", "type", "time", "sequence", "data") && isIDMember(v, "id") && isIDMember(v, "source") &&
		isIDMember(v, "type") && isString(v, "time") && isTime(v.text("time")) && isString(v, "sequence") && ok && data.kind == kindObject
}

// kindOf gives the kind of an event type (E-2). The second result is false for a type that the
// declaration does not name.
func (d *declaration) kindOf(typ string) (string, bool) {
	if typ == resultType {
		return "result", true
	}
	t, ok := d.events[typ]
	return t.kind, ok
}

// readEvent reads an event of the queue: the envelope of E-1 and the shape of its kind (E-6). f is the
// operation: pass has no group form (E-7), and only pass-3 has items (A-28).
func readEvent(d *declaration, data []byte, f form) (*event, bool) {
	v, err := readJSON(data)
	if err != nil || !envelope(v) {
		return nil, false
	}
	e := &event{full: v, id: v.text("id"), typ: v.text("type")}
	e.sequence, _ = count(v.text("sequence"))
	e.data, _ = v.get("data")
	kind, ok := d.kindOf(e.typ)
	// A submission that does not follow A-3 is not a valid event. With one proposal two times, the pass
	// can give a state that P-6 does not permit, so the pass refuses that event.
	if !ok || !dataShape(kind, e.data) || (kind == "submission" && !submissionRules(e.data)) {
		return nil, false
	}
	if kind == "submission" && (isGroup(e.data) && !f.second || namesItem(e.data) && !f.third) {
		return nil, false
	}
	e.kind = kind
	return e, true
}

// Intake does the operation intake (E-3) on an event from the application, with no time and no sequence.
func Intake(declaration, graph, table, event []byte) Result {
	const in = "event"
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	if len(event) > maxBytes {
		return refuse("file-too-large", in).result()
	}
	v, err := readJSON(event)
	if err != nil {
		return refuse("invalid-json", in).result()
	}
	data, _ := v.get("data")
	if !isObject(v, "id", "source", "type", "data") || !isString(v, "id") || !isString(v, "source") || !isString(v, "type") || data.kind != kindObject {
		return refuse("invalid-event", in).result()
	}
	id, typ := v.text("id"), v.text("type")
	if !isID(id) || !isID(v.text("source")) || !isID(typ) {
		return refuse("invalid-id", in).result()
	}
	// E-5: only the host makes an event ID with these prefixes.
	if hasPrefix(id, "timer-") || hasPrefix(id, "result-") || hasPrefix(id, withdrawPrefix) {
		return refuse("reserved-event-id", in).result()
	}
	declared, ok := d.events[typ]
	if !ok {
		return refuse("unknown-event-type", in).result()
	}
	if declared.kind == "timer" {
		return refuse("host-event-type", in).result()
	}
	if !dataShape(declared.kind, data) || (declared.kind == "submission" && !submissionRules(data)) {
		return refuse("invalid-event", in).result()
	}
	return Result{Status: "ok", Kind: declared.kind, json: obj("status", "ok", "kind", declared.kind)}
}

func hasPrefix(s, prefix string) bool { return len(s) >= len(prefix) && s[:len(prefix)] == prefix }
