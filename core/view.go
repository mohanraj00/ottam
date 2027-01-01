package core

import "slices"

// The link between the facts and the UI (SPEC.md, section 22).

// view is a view of the declaration (J-1).
type view struct {
	id       string
	bindings []binding // In the order of the declaration (J-4).
}

type binding struct {
	field string
	edit  bool
}

// viewShape is the part of check 5 of C-2 for a view (J-1).
func viewShape(v value) bool {
	if !isObject(v, "id", "bindings") || !isString(v, "id") || !isArray(v, "bindings") || len(v.list("bindings")) == 0 {
		return false
	}
	for _, b := range v.list("bindings") {
		if !isObject(b, "field", "edit") || !isString(b, "field") || !isString(b, "edit") || (b.text("edit") != "yes" && b.text("edit") != "no") {
			return false
		}
	}
	return true
}

func readView(v value) view {
	out := view{id: v.text("id")}
	for _, b := range v.list("bindings") {
		out.bindings = append(out.bindings, binding{field: b.text("field"), edit: b.text("edit") == "yes"})
	}
	return out
}

// view gives the view with an ID, or nil.
func (d *declaration) view(id string) *view {
	at := slices.IndexFunc(d.views, func(v view) bool { return v.id == id })
	if at < 0 {
		return nil
	}
	return &d.views[at]
}

// View does the operation view (J-3): the values that a view shows, with the revision and the open proposals of each field.
// name is the ID of the view.
func View(declaration, graph, table, state []byte, name string) Result {
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	s, ok := readState(state, form{second: true, third: true})
	if !ok {
		return refuse("invalid-state", "state").result()
	}
	shown := d.view(name)
	if shown == nil {
		return refuse("unknown-view", "view").result()
	}
	bindings := arr()
	for _, b := range shown.bindings {
		edit := "no"
		if b.edit {
			edit = "yes"
		}
		item := obj("field", b.field, "edit", edit)
		if at := slices.IndexFunc(s.facts, func(f fact) bool { return f.field == b.field }); at >= 0 {
			item = item.with("value", str(s.facts[at].value)).with("source", str(s.facts[at].source))
		}
		if s.unknownAt(b.field) >= 0 {
			item = item.with("answer", str("unknown"))
		}
		open := arr()
		for _, p := range s.proposals {
			if p.field == b.field {
				open.items = append(open.items, obj("event", p.event, "proposal", p.id, "value", p.value))
			}
		}
		bindings.items = append(bindings.items, item.with("revision", str(countText(s.revision(b.field)))).with("proposals", open))
	}
	return Result{Status: "ok", json: obj("status", "ok", "view", shown.id, "sequence", countText(s.sequence), "bindings", bindings)}
}

// editShape tells if v is an edit (J-5).
func editShape(v value) bool {
	if !isObject(v, "view", "changes", "checks") || !isIDMember(v, "view") || !isArray(v, "changes") || !isArray(v, "checks") {
		return false
	}
	// groupOf adds the ID and the source. An entry that has one of them gets it two times, and groupShape refuses it.
	return groupShape(groupOf(v))
}

// groupOf gives the group of an edit (J-7).
func groupOf(edit value) value {
	group := arr()
	for i, c := range edit.list("changes") {
		change := obj("id", "p"+countText(i+1), "source", "user")
		change.members = append(change.members, c.members...)
		group.items = append(group.items, change)
	}
	checks, _ := edit.get("checks")
	return obj("group", group, "checks", checks)
}

// Edit does the operation edit (J-6): it changes an edit of a view into the data of a submission. It admits nothing.
func Edit(declaration, graph, table, edit []byte) Result {
	const in = "edit"
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	if len(edit) > maxBytes {
		return refuse("file-too-large", in).result()
	}
	v, err := readJSON(edit)
	if err != nil || !editShape(v) {
		return refuse("invalid-edit", in).result()
	}
	shown := d.view(v.text("view"))
	if shown == nil {
		return refuse("unknown-view", in).result()
	}
	editable := map[string]bool{}
	for _, b := range shown.bindings {
		editable[b.field] = b.edit
	}
	var unknown, readOnly smallest
	for _, c := range slices.Concat(v.list("changes"), v.list("checks")) {
		if _, has := editable[c.text("field")]; !has {
			unknown.add(c.text("field"))
		}
	}
	for _, c := range v.list("changes") {
		if !editable[c.text("field")] {
			readOnly.add(c.text("field"))
		}
	}
	if unknown.found {
		return refuseSubject("unknown-binding", in, "field", unknown.id).result()
	}
	if readOnly.found {
		return refuseSubject("binding-read-only", in, "field", readOnly.id).result()
	}
	data := groupOf(v)
	return Result{Status: "ok", Data: data.json(), json: obj("status", "ok", "view", shown.id, "data", data)}
}
