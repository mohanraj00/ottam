package core

// The fields that select one item (SPEC.md, A-32).

// typeItem is the type of a field whose value is the address of an item (D-4).
const typeItem = "item"

// selectsItems tells if a field of the fact type t can have the type item (D-4).
func selectsItems(top, t value) bool {
	_, repeats := t.get("max_items")
	return top.text("ottam") == thirdForm && !repeats
}

// selects tells if a field with this value selects an item. The present declaration gives the type of the field.
func (d *declaration) selects(path, value string) bool {
	f := d.fields[path]
	return f != nil && f.kind == typeItem && scope(value) == f.selects
}

// selecting gives the facts that select the item.
func (d *declaration) selecting(s *state, address string) []fact {
	var out []fact
	for _, f := range s.facts {
		if f.value == address && d.selects(f.field, address) {
			out = append(out, f)
		}
	}
	return out
}
