package core

import "slices"

// The items of a fact type in the context of a model call (SPEC.md, CX-12).

// neededList is a list of a text of a function or of a function that selects a step.
type neededList struct {
	typ    string
	fields []string // The field names.
}

// neededLists reads the member lists of v.
func neededLists(v value) (out []neededList) {
	for _, l := range v.list("lists") {
		out = append(out, neededList{typ: l.text("type"), fields: texts(value{items: l.list("fields")})})
	}
	return out
}

// neededShape is the part of check 5 of C-2 for the member lists of v.
func neededShape(v value) bool {
	lists, has := v.get("lists")
	return !has || (len(lists.items) > 0 && listOfObjects(lists, func(l value) bool {
		fields, _ := l.get("fields")
		return isObject(l, "type", "fields") && isString(l, "type") && allStrings(fields)
	}))
}

// neededIDs is the part of check 6 of C-2 for the member lists of v.
func neededIDs(v value) bool {
	return !slices.ContainsFunc(neededLists(v), func(l neededList) bool {
		return !isID(l.typ) || slices.ContainsFunc(l.fields, func(name string) bool { return !isFieldName(name) })
	})
}

// twiceInLists is the part of check 11 of C-2 for the member lists of v.
func twiceInLists(v value, types, fields *smallest) {
	var found []string
	for _, l := range neededLists(v) {
		found = append(found, l.typ)
		twice(l.paths(), fields)
	}
	twice(found, types)
}

// paths gives the path of each field as the subject of a check of C-2.
func (l neededList) paths() []string {
	var out []string
	for _, name := range l.fields {
		out = append(out, l.typ+"."+name)
	}
	return out
}

// weight gives the number of fields that some lists count for the limit of CX-4.
func weight(lists []neededList) int {
	n := 0
	for _, l := range lists {
		n += max(1, len(l.fields))
	}
	return n
}

// mergeLists gives one list for each selected type, in the order of the declaration.
func (d *declaration) mergeLists(chosen []neededList) []neededList {
	var out []neededList
	for _, typ := range d.itemTypes {
		if !slices.ContainsFunc(chosen, func(l neededList) bool { return l.typ == typ }) {
			continue
		}
		merged := neededList{typ: typ}
		for _, name := range d.items[typ].order {
			if slices.ContainsFunc(chosen, func(l neededList) bool { return l.typ == typ && slices.Contains(l.fields, name) }) {
				merged.fields = append(merged.fields, name)
			}
		}
		out = append(out, merged)
	}
	return out
}

// listEntry gives the entry of a list in the part fields.
func (s *state) listEntry(l neededList) value {
	status, items := "not-complete", arr()
	if s.complete(l.typ) {
		status = "complete"
	}
	for _, address := range s.itemsOf(l.typ) {
		entries := arr()
		for _, name := range l.fields {
			entries.items = append(entries.items, strs(append([]string{name}, s.standing(address+"."+name)...)))
		}
		items.items = append(items.items, entries)
	}
	return arr(str(l.typ), str(status), items)
}

// itemPaths gives the path of each selected field of each item of some lists.
func (s *state) itemPaths(lists []neededList) []string {
	var out []string
	for _, l := range lists {
		for _, address := range s.itemsOf(l.typ) {
			for _, name := range l.fields {
				out = append(out, address+"."+name)
			}
		}
	}
	return out
}
