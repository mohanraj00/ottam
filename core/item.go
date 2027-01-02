package core

import "slices"

// The items of a fact type (SPEC.md, A-27 to A-30). The address of an item is the ID of the fact type, "." and the ID
// of the item.

const (
	maxItems   = 64   // The largest max_items of a fact type (A-27).
	maxItemIDs = 1024 // The item IDs of one type in a state, with the removed ones (A-29).
)

// itemType is a fact type with items (A-27).
type itemType struct {
	max    int
	fields map[string]*field // By the field name.
	order  []string          // The field names, in the order of the declaration.
}

// item is an item that the person added (A-30).
type item struct{ address, event string }

// scope gives the part of a path or of an address before its last ".": the fact type, or the address of the item.
func scope(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[:i]
		}
	}
	return ""
}

// isItemAddress tells if s is the address of an item (A-27).
func isItemAddress(s string) bool {
	typ := scope(s)
	return isID(typ) && isID(s[len(typ)+1:])
}

// isItemPath tells if s is the path of a field of an item (A-27).
func isItemPath(s string) bool {
	address := scope(s)
	return isItemAddress(address) && isFieldName(s[len(address)+1:])
}

// isPath tells if s is a field path of N-3 or of A-27.
func isPath(s string) bool { return isFieldPath(s) || isItemPath(s) }

// field gives the field with this path, or nil. For a field of an item, it does not look for the item.
func (d *declaration) field(path string) *field {
	if !isItemPath(path) {
		return d.fields[path]
	}
	address := scope(path)
	typ := d.items[scope(address)]
	if typ == nil {
		return nil
	}
	return typ.fields[path[len(address)+1:]]
}

func (s *state) itemAt(address string) (int, bool) {
	return slices.BinarySearchFunc(s.items, address, func(i item, address string) int { return compare(i.address, address) })
}

// pathCode is the rows 2 and 4 of A-29 for a path. It gives "" for a path with no item. added has the items that the
// group adds.
func (s *state) pathCode(path string, added []string) string {
	if !isItemPath(path) {
		return ""
	}
	return s.addressCode(scope(path), added)
}

// addressCode is the rows 2 and 4 of A-29 for the address of an item.
func (s *state) addressCode(address string, added []string) string {
	if slices.Contains(s.removedItems, address) {
		return "item-removed"
	}
	if _, has := s.itemAt(address); !has && !slices.Contains(added, address) {
		return "unknown-item"
	}
	return ""
}

// addedItems gives the address of each item that a group adds.
func addedItems(group []value) []string {
	var out []string
	for _, c := range group {
		if _, add := c.get("add"); add {
			out = append(out, c.text("item"))
		}
	}
	return out
}

// itemCode is A-29 for a change with item. next is the state after the group.
func (p *pass) itemCode(c value, next *state) string {
	address := c.text("item")
	typ := scope(address)
	_, held := p.s.itemAt(address)
	_, add := c.get("add")
	switch {
	case p.d.items[typ] == nil:
		return "unknown-item-type"
	case slices.Contains(p.s.removedItems, address):
		return "item-removed"
	case add && held:
		return "item-exists"
	case !add && !held:
		return "unknown-item"
	case !add:
		return ""
	}
	active, all := 0, 0
	for _, i := range next.items {
		if scope(i.address) == typ {
			active, all = active+1, all+1
		}
	}
	for _, address := range next.removedItems {
		if scope(address) == typ {
			all++
		}
	}
	if active > p.d.items[typ].max || all > maxItemIDs {
		return "item-limit"
	}
	return ""
}

// changeItems does the steps of A-30 for a group, and then the changes of the lists (A-31). A change that fails A-29 does not reach the state of the pass.
func (s *state) changeItems(group []value, event string) {
	for _, c := range group {
		address, change := c.get("item")
		if !change {
			continue
		}
		at, held := s.itemAt(address.str)
		if _, add := c.get("add"); add != held {
			// A-30, step 3: the person confirmed a different list.
			s.lists = slices.DeleteFunc(s.lists, func(l completeList) bool { return l.typ == scope(address.str) })
		}
		if _, add := c.get("add"); add {
			if !held {
				s.items = slices.Insert(s.items, at, item{address: address.str, event: event})
			}
			continue
		}
		if !held {
			continue
		}
		s.items = slices.Delete(s.items, at, at+1)
		at, _ = slices.BinarySearch(s.removedItems, address.str)
		s.removedItems = slices.Insert(s.removedItems, at, address.str)
		of := func(path string) bool { return scope(path) == address.str }
		s.facts = slices.DeleteFunc(s.facts, func(f fact) bool { return of(f.field) })
		s.removed = slices.DeleteFunc(s.removed, func(r input) bool { return of(r.field) })
		s.unknown = slices.DeleteFunc(s.unknown, func(u unknownAnswer) bool { return of(u.field) })
		s.proposals = slices.DeleteFunc(s.proposals, func(o proposal) bool { return of(o.field) })
	}
	s.changeLists(group, event)
}

// itemList gives the member items (A-30).
func (s *state) itemList() value {
	out := arr()
	for _, i := range s.items {
		out.items = append(out.items, obj("item", i.address, "event", i.event))
	}
	return out
}

// readItems reads the members items and removed_items (A-30). has tells if the state has the member.
func (s *state) readItems(items, removed value, hasItems, hasRemoved bool) bool {
	var addresses []string
	for _, v := range items.items {
		if !isObject(v, "item", "event") || !isString(v, "item") || !isItemAddress(v.text("item")) || !isIDMember(v, "event") {
			return false
		}
		s.items = append(s.items, item{address: v.text("item"), event: v.text("event")})
		addresses = append(addresses, v.text("item"))
	}
	if hasItems && (items.kind != kindArray || len(items.items) == 0) || !inOrder(addresses) {
		return false
	}
	if !hasRemoved {
		return true
	}
	s.removedItems = texts(removed)
	return allStrings(removed) && len(removed.items) > 0 && inOrder(s.removedItems) &&
		!slices.ContainsFunc(s.removedItems, func(a string) bool { return !isItemAddress(a) || slices.Contains(addresses, a) })
}

// statePath tells if a path can be in the state: a path of an item has its item in items (A-30).
func (s *state) statePath(path string) bool {
	_, has := s.itemAt(scope(path))
	return isFieldPath(path) || (isItemPath(path) && has)
}
