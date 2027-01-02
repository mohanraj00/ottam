package core

import "slices"

// The items of a fact type in a local calculation and in a service (SPEC.md, M-11, M-12, Q-19 and Q-20).

// calcNeed is a list of a calculation or of a service. complete tells that it needs a complete list.
type calcNeed struct {
	neededList
	complete bool
}

// reads is what a calculation or a service reads from the state.
type reads struct {
	fields []string // In byte order.
	lists  []calcNeed
}

// readsOf reads the members fields and lists of a calculation or of a service.
func readsOf(c value) reads {
	r := reads{fields: texts(value{items: c.list("fields")}), lists: calcNeeds(c)}
	slices.Sort(r.fields)
	return r
}

// calcItems is a list that a calculation or a service read: the items of a type, and if the person confirmed the list.
type calcItems struct {
	typ      string
	complete bool
	items    []string // The addresses, in byte order.
}

func sameItems(a, b []calcItems) bool {
	return slices.EqualFunc(a, b, func(a, b calcItems) bool {
		return a.typ == b.typ && a.complete == b.complete && slices.Equal(a.items, b.items)
	})
}

// readsShape is the part of check 5 of C-2 that a calculation and a service share: exactly the members, with lists in the third
// form only, and the form of id, fields and lists (M-1, M-11, Q-3, Q-19).
func readsShape(c value, third bool, members ...string) bool {
	lists, has := c.get("lists")
	if has = has && third; has {
		members = append(members, "lists")
		if len(lists.items) == 0 || !listOfObjects(lists, func(l value) bool {
			fields, _ := l.get("fields")
			return isObject(l, "type", "fields", "complete") && isString(l, "type") && allStrings(fields) && isYesNo(l, "complete")
		}) {
			return false
		}
	}
	fields, _ := c.get("fields")
	return isObject(c, members...) && isString(c, "id") && allStrings(fields) && (has || len(fields.items) > 0)
}

// calcShapeDeclared is check 5 of C-2 for one calculation.
func calcShapeDeclared(c value, third bool) bool {
	result, _ := c.get("result")
	return readsShape(c, third, "id", "digest", "fields", "result") && isString(c, "digest") && isDigest(c.text("digest")) &&
		isObject(result, "type", "range") && typeShape(result, false)
}

func isYesNo(v value, name string) bool {
	return isString(v, name) && (v.text(name) == "yes" || v.text(name) == "no")
}

// calcNeeds reads the member lists of a calculation or of a service, in the byte order of the types.
func calcNeeds(c value) []calcNeed {
	var out []calcNeed
	needed := neededLists(c)
	for i, l := range c.list("lists") {
		out = append(out, calcNeed{neededList: needed[i], complete: l.text("complete") == "yes"})
	}
	slices.SortStableFunc(out, func(a, b calcNeed) int { return compare(a.typ, b.typ) })
	return out
}

// listText gives the length of the text that the lists can read (C-4).
func (d *declaration) listText(c reads) int {
	total := 0
	for _, l := range c.lists {
		if typ := d.items[l.typ]; typ != nil {
			for _, name := range l.fields {
				if f := typ.fields[name]; f != nil {
					total += typ.max * f.maxLength
				}
			}
		}
	}
	return total
}

// itemsRead gives the lists that a calculation or a service reads from the state.
func (s *state) itemsRead(c reads) []calcItems {
	var out []calcItems
	for _, l := range c.lists {
		out = append(out, calcItems{typ: l.typ, complete: s.complete(l.typ), items: s.itemsOf(l.typ)})
	}
	return out
}

// readPaths gives each path that a calculation or a service reads from the state, in byte order.
func (s *state) readPaths(c reads) []string {
	out := slices.Clone(c.fields)
	for _, l := range c.lists {
		out = append(out, s.itemPaths([]neededList{l.neededList})...)
	}
	slices.Sort(out)
	return out
}

// notConfirmed gives the first list that must be complete and that has no confirmation.
func (s *state) notConfirmed(c reads) string {
	for _, l := range c.lists {
		if l.complete && !s.complete(l.typ) {
			return l.typ
		}
	}
	return ""
}

// itemsValue gives the member lists of an entry or of a request.
func itemsValue(lists []calcItems) value {
	out := arr()
	for _, l := range lists {
		complete := "no"
		if l.complete {
			complete = "yes"
		}
		out.items = append(out.items, obj("type", l.typ, "complete", complete, "items", strs(l.items)))
	}
	return out
}

// readCalcItems reads the member lists of an entry or of a request. ok is false when its form is not the form of M-12. An
// empty array gives no list, and the caller then refuses the member.
func readCalcItems(v value) (out []calcItems, ok bool) {
	lists, has := v.get("lists")
	if !has {
		return nil, true
	}
	if !listOfObjects(lists, func(l value) bool {
		items, _ := l.get("items")
		return isObject(l, "type", "complete", "items") && isIDMember(l, "type") && isYesNo(l, "complete") && allStrings(items) && inOrder(texts(items)) &&
			!slices.ContainsFunc(texts(items), func(a string) bool { return !isItemAddress(a) || scope(a) != l.text("type") })
	}) {
		return nil, false
	}
	var types []string
	for _, l := range lists.items {
		types = append(types, l.text("type"))
		out = append(out, calcItems{typ: l.text("type"), complete: l.text("complete") == "yes", items: texts(value{items: l.list("items")})})
	}
	return out, inOrder(types)
}

// readable tells if the path is a field path of N-3, or the path of a field of an item in these lists.
func readable(path string, lists []calcItems) bool {
	return isFieldPath(path) || (isItemPath(path) && slices.ContainsFunc(lists, func(l calcItems) bool { return slices.Contains(l.items, scope(path)) }))
}
