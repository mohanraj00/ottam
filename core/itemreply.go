package core

import "slices"

// The items of a fact type in a reply text (SPEC.md, Z-10).

// itemSlot is a slot with items or with count.
type itemSlot struct {
	typ           string
	field         string // Empty for a slot with count.
	complete      bool   // The slot needs a complete list.
	between, last string
}

// name gives the name of the slot in a text of a model (MT-4).
func (l itemSlot) name() string {
	if l.field == "" {
		return "#" + l.typ
	}
	return l.typ + "." + l.field
}

// itemSlotShape is the part of check 5 of C-2 for an entry with items or with count.
func itemSlotShape(e value) bool {
	if isObject(e, "count") {
		c, _ := e.get("count")
		return isObject(c, "type", "complete") && isString(c, "type") && isYesNo(c, "complete")
	}
	l, _ := e.get("items")
	return isObject(e, "items") && isObject(l, "type", "field", "complete", "between", "last") && isString(l, "type") && isString(l, "field") &&
		isYesNo(l, "complete") && isString(l, "between") && l.text("between") != "" && isString(l, "last") && l.text("last") != ""
}

// itemSlotIDs is the part of check 6 of C-2 for an entry of a reply text.
func itemSlotIDs(e value) bool {
	if c, has := e.get("count"); has {
		return isID(c.text("type"))
	}
	l, has := e.get("items")
	return !has || (isID(l.text("type")) && isFieldName(l.text("field")))
}

// readItemSlot reads an entry with items or with count. Each other entry gives nil.
func readItemSlot(e value) *itemSlot {
	l, has := e.get("items")
	if !has {
		if l, has = e.get("count"); !has {
			return nil
		}
	}
	return &itemSlot{typ: l.text("type"), field: l.text("field"), complete: l.text("complete") == "yes", between: l.text("between"), last: l.text("last")}
}

// twiceInSlots is the part of check 11 of C-2 for the slots of a reply text.
func twiceInSlots(t value, types, fields *smallest) {
	var counted, shown []string
	for _, e := range t.list("text") {
		if l := readItemSlot(e); l == nil {
			continue
		} else if l.field == "" {
			counted = append(counted, l.typ)
		} else {
			shown = append(shown, l.name())
		}
	}
	twice(counted, types)
	twice(shown, fields)
}

// itemSlots gives the slots with items and with count.
func (r replyText) itemSlots() (out []itemSlot) {
	for _, e := range r.entries {
		if e.list != nil {
			out = append(out, *e.list)
		}
	}
	return out
}

// named tells if the lists of a text of a function have the list of the slot (CX-2).
func (l itemSlot) named(lists []neededList) bool {
	return slices.ContainsFunc(lists, func(n neededList) bool {
		return n.typ == l.typ && (l.field == "" || slices.Contains(n.fields, l.field))
	})
}

// slotsUnfilled does the checks 4, 5 and 6 of Z-4. It gives the code of the first check that fails.
func (s *state) slotsUnfilled(plan []replyText) string {
	empty, open := false, false
	for _, r := range plan {
		for _, e := range r.entries {
			if e.list == nil {
				if _, has := s.valueOf(e.field); e.field != "" && !has {
					return "missing-reply-value"
				}
				continue
			}
			items := s.itemsOf(e.list.typ)
			for _, address := range items {
				if _, has := s.valueOf(address + "." + e.list.field); e.list.field != "" && !has {
					return "missing-reply-value"
				}
			}
			empty = empty || (e.list.field != "" && len(items) == 0)
			open = open || (e.list.complete && !s.complete(e.list.typ))
		}
	}
	switch {
	case empty:
		return "reply-list-empty"
	case open:
		return "reply-list-not-complete"
	}
	return ""
}

// pieces gives the words or the value of an entry, in pieces that it does not join.
func (s *state) pieces(e entry) []string {
	if e.list == nil {
		if e.field == "" {
			return []string{e.words}
		}
		v, _ := s.valueOf(e.field)
		return []string{v}
	}
	items := s.itemsOf(e.list.typ)
	if e.list.field == "" {
		return []string{countText(len(items))}
	}
	var out []string
	for i, address := range items {
		switch {
		case i > 0 && i == len(items)-1:
			out = append(out, e.list.last)
		case i > 0:
			out = append(out, e.list.between)
		}
		v, _ := s.valueOf(address + "." + e.list.field)
		out = append(out, v)
	}
	return out
}

// valueOf gives the value of a field. The facts of a state have the byte order of their paths (P-6).
func (s *state) valueOf(path string) (string, bool) {
	at, has := slices.BinarySearchFunc(s.facts, path, func(f fact, path string) int { return compare(f.field, path) })
	if !has {
		return "", false
	}
	return s.facts[at].value, true
}
