package core

import "slices"

// The items of a fact type in a local calculation (SPEC.md, M-11 and M-12).

// calcNeed is a list of a calculation. complete tells that the calculation needs a complete list.
type calcNeed struct {
	neededList
	complete bool
}

// calcItems is a list that a calculation read: the items of a type, and if the person confirmed the list.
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

// calcShapeDeclared is check 5 of C-2 for one calculation. Only the third form has the member lists.
func calcShapeDeclared(c value, third bool) bool {
	members := []string{"id", "digest", "fields", "result"}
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
	result, _ := c.get("result")
	return isObject(c, members...) && isString(c, "id") && isString(c, "digest") && isDigest(c.text("digest")) &&
		allStrings(fields) && (has || len(fields.items) > 0) && isObject(result, "type", "range") && typeShape(result)
}

func isYesNo(v value, name string) bool {
	return isString(v, name) && (v.text(name) == "yes" || v.text(name) == "no")
}

// calcNeeds reads the member lists of a calculation, in the byte order of the types.
func calcNeeds(c value) []calcNeed {
	var out []calcNeed
	needed := neededLists(c)
	for i, l := range c.list("lists") {
		out = append(out, calcNeed{neededList: needed[i], complete: l.text("complete") == "yes"})
	}
	slices.SortStableFunc(out, func(a, b calcNeed) int { return compare(a.typ, b.typ) })
	return out
}

// listText gives the length of the text that the lists of a calculation can read (C-4).
func (d *declaration) listText(c calculation) int {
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

// itemsRead gives the lists that the calculation reads from the state.
func (s *state) itemsRead(c calculation) []calcItems {
	var out []calcItems
	for _, l := range c.lists {
		out = append(out, calcItems{typ: l.typ, complete: s.complete(l.typ), items: s.itemsOf(l.typ)})
	}
	return out
}

// readPaths gives each path that the calculation reads from the state, in byte order.
func (s *state) readPaths(c calculation) []string {
	out := slices.Clone(c.fields)
	for _, l := range c.lists {
		out = append(out, s.itemPaths([]neededList{l.neededList})...)
	}
	slices.Sort(out)
	return out
}

// notConfirmed gives the first list that the calculation needs as a complete list and that has no confirmation.
func (s *state) notConfirmed(c calculation) string {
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
