package host

import (
	"fmt"
	"strings"
	"testing"
)

// A-32 and V-5: the host keeps the selection of an item when a removal is refused, and the withdrawal of the selection
// also erases the record whose code tells the selected item.
func TestSelectedItem(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-item-selection.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h := start(t, c)
	change := func(id, changes string) {
		t.Helper()
		send(t, h, fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "member-form", "data": {"group": [%s], "checks": []}}`, id, changes))
	}
	stored := func(part string) int {
		t.Helper()
		_, records, err := store.Read(ctx, KindPass)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, r := range records {
			if strings.Contains(string(r.Bytes), part) {
				found++
			}
		}
		return found
	}
	change("group-1", `{"id": "p1", "item": "borrower.b1", "source": "user", "add": "yes"}, {"id": "p2", "item": "borrower.b2", "source": "user", "add": "yes"}`)
	change("group-2", `{"id": "p1", "field": "reservation.collector", "source": "user", "expected_revision": "0", "value": "borrower.b2"}`)
	change("group-3", `{"id": "p1", "item": "borrower.b2", "source": "user", "remove": "yes"}`)
	if n := stored(`"item-selected"`); n != 1 {
		t.Fatalf("%d records have the code item-selected, and not 1", n)
	}
	replayEqual(t, h, store, &counter{})
	withdraw(t, h, "w1", "reservation.collector", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := stored(`"item-selected"`); n != 0 {
		t.Fatalf("after the withdrawal, %d records have the code item-selected", n)
	}
	change("group-4", `{"id": "p1", "item": "borrower.b2", "source": "user", "remove": "yes"}`)
	held, err := h.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(held), `"removed_items":["borrower.b2"]`) {
		t.Fatalf("the borrower is not removed: %s", held)
	}
}
