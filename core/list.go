package core

import "slices"

// The confirmation of a list (SPEC.md, A-31) and the tests of a need on items (S-4).

// The kinds of a test (S-4).
const (
	testCount    = "count"
	testAll      = "all"
	testAny      = "any"
	testComplete = "list-complete"
)

// The limits of C-4 and of A-31.
const maxItemTests = 16

// itemTest is a test of a need on the items of a type (S-4).
type itemTest struct {
	typ, kind string
	min, max  int      // Only for count.
	fields    []string // Only for all and any: the field names.
}

// completeList is an entry of complete_lists (A-31).
type completeList struct{ typ, event string }

// testShape is the part of check 5 of C-2 for one test.
func testShape(t value) bool {
	if !isString(t, "type") || !isString(t, "kind") {
		return false
	}
	switch t.text("kind") {
	case testCount:
		return isObject(t, "type", "kind", "min", "max") && isString(t, "min") && isString(t, "max")
	case testAll, testAny:
		fields, _ := t.get("fields")
		return isObject(t, "type", "kind", "fields") && allStrings(fields) && len(fields.items) > 0
	case testComplete:
		return isObject(t, "type", "kind")
	}
	return true // Check 7 gives the code of an unknown kind.
}

// testsShape is the part of check 5 of C-2 for the member items of a need rule.
func testsShape(rule value) bool {
	tests, has := rule.get("items")
	return !has || (tests.kind == kindArray && len(tests.items) > 0 && !slices.ContainsFunc(tests.items, func(t value) bool { return !testShape(t) }))
}

func testIDs(t value) bool {
	return isID(t.text("type")) && !slices.ContainsFunc(t.list("fields"), func(name value) bool { return !isFieldName(name.str) })
}

func testKnown(t value) bool {
	return slices.Contains([]string{testCount, testAll, testAny, testComplete}, t.text("kind"))
}

// testPaths gives the path of each field of a test, for a subject of C-2.
func testPaths(t value) []string {
	var out []string
	for _, name := range t.list("fields") {
		out = append(out, t.text("type")+"."+name.str)
	}
	return out
}

// readTest reads a test after check 7. The second result is false when a count is not a full match (check 8).
func readTest(t value) (itemTest, bool) {
	out := itemTest{typ: t.text("type"), kind: t.text("kind"), fields: texts(value{items: t.list("fields")})}
	if out.kind != testCount {
		return out, true
	}
	var ok1, ok2 bool
	out.min, ok1 = count(t.text("min"))
	out.max, ok2 = count(t.text("max"))
	return out, ok1 && ok2
}

// limitsAgree is the part of check 10 of C-2 for a test.
func (d *declaration) limitsAgree(t itemTest) bool {
	typ := d.items[t.typ]
	return t.min <= t.max && (typ == nil || t.max <= typ.max)
}

func (s *state) complete(typ string) bool {
	return slices.ContainsFunc(s.lists, func(l completeList) bool { return l.typ == typ })
}

// itemsOf gives the address of each item of a type, in byte order.
func (s *state) itemsOf(typ string) []string {
	var out []string
	for _, i := range s.items {
		if scope(i.address) == typ {
			out = append(out, i.address)
		}
	}
	return out
}

// passes tells if a test is true (S-4). have has the path of each fact.
func (s *state) passes(t itemTest, have map[string]bool) bool {
	items := s.itemsOf(t.typ)
	lacks := func(address string) bool {
		return slices.ContainsFunc(t.fields, func(name string) bool { return !have[address+"."+name] })
	}
	switch t.kind {
	case testCount:
		return len(items) >= t.min && len(items) <= t.max
	case testAll:
		return !slices.ContainsFunc(items, lacks) && (len(items) > 0 || s.complete(t.typ))
	case testAny:
		return slices.ContainsFunc(items, func(address string) bool { return !lacks(address) })
	}
	return s.complete(t.typ)
}

// stated tells if the state has a fact for each field of a rule and each test of the rule is true (S-1).
func (s *state) stated(rule needRule, have map[string]bool) bool {
	return !slices.ContainsFunc(rule.fields, func(path string) bool { return !have[path] }) &&
		!slices.ContainsFunc(rule.tests, func(t itemTest) bool { return !s.passes(t, have) })
}

// paths gives the path of each fact.
func (s *state) paths() map[string]bool {
	have := map[string]bool{}
	for _, f := range s.facts {
		have[f.field] = true
	}
	return have
}

// listChange tells if a change of a group has the shape of A-31.
func listChange(c value) bool {
	if !isIDMember(c, "id") || !isIDMember(c, "list") || !isString(c, "source") || c.text("source") != "user" {
		return false
	}
	if isObject(c, "id", "list", "source", "remove") {
		return isString(c, "remove") && c.text("remove") == "yes"
	}
	items, _ := c.get("items")
	return isObject(c, "id", "list", "source", "complete", "items") && isString(c, "complete") && c.text("complete") == "yes" &&
		allStrings(items) && len(items.items) <= maxItems && !hasTwice(texts(items)) &&
		!slices.ContainsFunc(texts(items), func(a string) bool { return !isItemAddress(a) || scope(a) != c.text("list") })
}

// listStale is check 2 of A-17 for a change of a list. next is the state after the group.
func listStale(c value, next *state) bool {
	items, confirms := c.get("items")
	seen := slices.Clone(texts(items))
	slices.Sort(seen)
	return confirms && !slices.Equal(seen, next.itemsOf(c.text("list")))
}

// changeLists does the changes of the lists of a group, after the changes of the items (A-31).
func (s *state) changeLists(group []value, event string) {
	for _, c := range group {
		typ := c.text("list")
		at, held := slices.BinarySearchFunc(s.lists, typ, func(l completeList, typ string) int { return compare(l.typ, typ) })
		if _, confirms := c.get("complete"); confirms && !held {
			s.lists = slices.Insert(s.lists, at, completeList{typ: typ, event: event})
		} else if !confirms && held {
			s.lists = slices.Delete(s.lists, at, at+1)
		}
	}
}

// listsValue gives the member complete_lists (A-31).
func (s *state) listsValue() value {
	out := arr()
	for _, l := range s.lists {
		out.items = append(out.items, obj("type", l.typ, "event", l.event))
	}
	return out
}

// readLists reads the member complete_lists (A-31).
func (s *state) readLists(v value) bool {
	var types []string
	for _, l := range v.items {
		if !isObject(l, "type", "event") || !isIDMember(l, "type") || !isIDMember(l, "event") {
			return false
		}
		s.lists = append(s.lists, completeList{typ: l.text("type"), event: l.text("event")})
		types = append(types, l.text("type"))
	}
	return v.kind == kindArray && len(types) > 0 && inOrder(types)
}
