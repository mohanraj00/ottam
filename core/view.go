package core

import "slices"

// The link between the facts and the UI (SPEC.md, section 22).

// view is a view of the declaration (J-1).
type view struct {
	id       string
	bindings []binding // In the order of the declaration (J-4).
	hasLists bool
	lists    []viewList // In the order of the declaration (J-10).
}

type binding struct {
	field string // For a field of a list, the field name.
	edit  bool
}

// viewList is a list of a view (J-9).
type viewList struct {
	typ    string
	edit   bool
	fields []binding
}

// viewShape is the part of check 5 of C-2 for a view (J-1, J-9).
func viewShape(v value) bool {
	members := []string{"id", "bindings"}
	_, lists := v.get("lists")
	if lists {
		members = append(members, "lists")
		if !isArray(v, "lists") || len(v.list("lists")) == 0 {
			return false
		}
	}
	return isObject(v, members...) && isString(v, "id") && isArray(v, "bindings") && (lists || len(v.list("bindings")) > 0) &&
		bindingsShape(v.list("bindings")) && !slices.ContainsFunc(v.list("lists"), func(l value) bool { return !viewListShape(l) })
}

func viewListShape(l value) bool {
	return isObject(l, "type", "edit", "fields") && isString(l, "type") && isEdit(l) && isArray(l, "fields") && len(l.list("fields")) > 0 &&
		bindingsShape(l.list("fields"))
}

func bindingsShape(l []value) bool {
	return !slices.ContainsFunc(l, func(b value) bool { return !isObject(b, "field", "edit") || !isString(b, "field") || !isEdit(b) })
}

func isEdit(v value) bool {
	return isString(v, "edit") && (v.text("edit") == "yes" || v.text("edit") == "no")
}

// viewIDs is the part of check 6 of C-2 for a view.
func viewIDs(v value) bool {
	return isID(v.text("id")) && !slices.ContainsFunc(v.list("bindings"), func(b value) bool { return !isFieldPath(b.text("field")) }) &&
		!slices.ContainsFunc(v.list("lists"), func(l value) bool {
			return !isID(l.text("type")) || slices.ContainsFunc(l.list("fields"), func(b value) bool { return !isFieldName(b.text("field")) })
		})
}

func readBindings(l []value) []binding {
	var out []binding
	for _, b := range l {
		out = append(out, binding{field: b.text("field"), edit: b.text("edit") == "yes"})
	}
	return out
}

func readView(v value) view {
	out := view{id: v.text("id"), bindings: readBindings(v.list("bindings"))}
	_, out.hasLists = v.get("lists")
	for _, l := range v.list("lists") {
		out.lists = append(out.lists, viewList{typ: l.text("type"), edit: l.text("edit") == "yes", fields: readBindings(l.list("fields"))})
	}
	return out
}

// list gives the list of a type, or nil.
func (v *view) list(typ string) *viewList {
	at := slices.IndexFunc(v.lists, func(l viewList) bool { return l.typ == typ })
	if at < 0 {
		return nil
	}
	return &v.lists[at]
}

// binding gives the binding for a path of N-3 or of A-27, or nil.
func (v *view) binding(path string) *binding {
	in := v.bindings
	if isItemPath(path) {
		address, l := scope(path), v.list(scope(scope(path)))
		if l == nil {
			return nil
		}
		in, path = l.fields, path[len(address)+1:]
	}
	at := slices.IndexFunc(in, func(b binding) bool { return b.field == path })
	if at < 0 {
		return nil
	}
	return &in[at]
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
	bindings := s.shown("", shown.bindings)
	out := obj("status", "ok", "view", shown.id, "sequence", countText(s.sequence), "bindings", bindings)
	if shown.hasLists {
		lists := arr()
		for _, l := range shown.lists {
			items := arr()
			for _, address := range s.itemsOf(l.typ) {
				items.items = append(items.items, obj("item", address, "bindings", s.shown(address+".", l.fields)))
			}
			lists.items = append(lists.items, obj("type", l.typ, "edit", yesNo(l.edit), "complete", yesNo(s.complete(l.typ)), "items", items))
		}
		out = out.with("lists", lists)
	}
	return Result{Status: "ok", json: out}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// shown gives the objects of J-4 for some bindings. before is the part of each path before the field of the binding.
func (s *state) shown(before string, of []binding) value {
	bindings := arr()
	for _, b := range of {
		path := before + b.field
		item := obj("field", path, "edit", yesNo(b.edit))
		if at := slices.IndexFunc(s.facts, func(f fact) bool { return f.field == path }); at >= 0 {
			item = item.with("value", str(s.facts[at].value)).with("source", str(s.facts[at].source))
		}
		if s.unknownAt(path) >= 0 {
			item = item.with("answer", str("unknown"))
		}
		open := arr()
		for _, p := range s.proposals {
			if p.field == path {
				open.items = append(open.items, obj("event", p.event, "proposal", p.id, "value", p.value))
			}
		}
		bindings.items = append(bindings.items, item.with("revision", str(countText(s.revision(path)))).with("proposals", open))
	}
	return bindings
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
	var unknown, readOnly, unknownList, readOnlyList smallest
	for _, c := range v.list("checks") {
		if shown.binding(c.text("field")) == nil {
			unknown.add(c.text("field"))
		}
	}
	for _, c := range v.list("changes") {
		if path, has := c.get("field"); has {
			if b := shown.binding(path.str); b == nil {
				unknown.add(path.str)
			} else if !b.edit {
				readOnly.add(path.str)
			}
			continue
		}
		typ := c.text("list")
		if address, has := c.get("item"); has {
			typ = scope(address.str)
		}
		if l := shown.list(typ); l == nil {
			unknownList.add(typ)
		} else if !l.edit {
			readOnlyList.add(typ)
		}
	}
	for _, f := range []struct {
		code, kind string
		id         smallest
	}{{"unknown-binding", "field", unknown}, {"unknown-binding", "fact-type", unknownList},
		{"binding-read-only", "field", readOnly}, {"binding-read-only", "fact-type", readOnlyList}} {
		if f.id.found {
			return refuseSubject(f.code, in, f.kind, f.id.id).result()
		}
	}
	data := groupOf(v)
	return Result{Status: "ok", Data: data.json(), json: obj("status", "ok", "view", shown.id, "data", data)}
}
