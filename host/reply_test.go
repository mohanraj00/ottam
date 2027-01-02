package host

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// replyDesk is the library desk with the reply texts.
func replyDesk(t *testing.T, store Store) Config {
	now := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	c := desk(t, store, &now)
	c.Declaration = fixture(t, "desk-3-replies.declaration.json")
	c.Activation = activation("1", c.Declaration)
	none := func([]byte) (Answer, error) { return Answer{Status: "unknown"}, nil }
	c.Services = map[string]Service{"renewals": none, "collections": none}
	return c
}

// shownReply gives the text of the current reply, or "none".
func shownReply(t *testing.T, h *Host) string {
	t.Helper()
	r, ok, err := h.Reply(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return "none"
	}
	var reply struct {
		Parts []struct{ Text string }
		Card  *struct {
			Step string
			Ask  []string
		}
	}
	if err := json.Unmarshal(r.JSON(), &reply); err != nil {
		t.Fatal(err)
	}
	out := ""
	for _, p := range reply.Parts {
		out += p.Text + " "
	}
	if reply.Card != nil {
		out += "[" + reply.Card.Step + " " + strings.Join(reply.Card.Ask, " ") + "]"
	}
	return strings.TrimSpace(out)
}

const replyEvent = `{"id": %q, "source": "desk-app", "type": "desk-reply", "data": {"after": %q, "parts": [%s], "card": [%s]}}`

// Section 23 from end to end: a reply with a card, a new fact before the display, a stale plan and a withdrawal. Each expected
// text comes from the declaration and the facts.
func TestReply(t *testing.T) {
	store := &Memory{}
	h := start(t, replyDesk(t, store))
	send := func(event, want string) {
		t.Helper()
		submit(t, h, event, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		if got := shownReply(t, h); got != want {
			t.Fatalf("the reply is %q, and not %q", got, want)
		}
	}
	if got := shownReply(t, h); got != "none" {
		t.Fatalf("the reply before the first pass is %q", got)
	}
	send(form, "none")
	const parts, card = `"north-hours", "branch-changed"`, `"title-reason"`
	const text = "North closes at 18:00. I changed the branch to North. [reserve-book reservation.title]"
	send(fmt.Sprintf(replyEvent, "reply-3", "2", parts, card), text)
	// A new fact before the display ends the reply of the event 3, and a plan from the state 3 is stale.
	send(strings.NewReplacer("form-1", "form-4", "North", "South").Replace(form), "none")
	send(fmt.Sprintf(replyEvent, "reply-6", "3", parts, card), "none")
	send(fmt.Sprintf(replyEvent, "reply-7", "6", `"branch-changed"`, ""), "I changed the branch to South.")
	// The store keeps no plan of the stale reply (G-8).
	if event, _, _ := store.Queued(6); bytes.Contains(event, []byte("north-hours")) {
		t.Errorf("the store has the plan of a stale reply: %s", event)
	}
	// One reply is in the queue at the withdrawal, and one comes after it with a plan from before it.
	withdraw(t, h, "w1", "member.branch", "queued")
	submit(t, h, fmt.Sprintf(replyEvent, "reply-9", "7", parts, card), "queued")
	if _, err := h.Step(ctx); err != nil {
		t.Fatal(err)
	}
	if got := shownReply(t, h); got != "none" {
		t.Errorf("the reply after the withdrawal is %q", got)
	}
	submit(t, h, fmt.Sprintf(replyEvent, "reply-10", "7", parts, card), "queued")
	if event, _, _ := store.Queued(9); bytes.Contains(event, []byte("north-hours")) {
		t.Errorf("the withdrawal did not change the event %s", event)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	for _, r := range contents(t, store).Records {
		if (r.Kind == KindEvent || r.Kind == KindPass) && (bytes.Contains(r.Bytes, []byte("north-hours")) || bytes.Contains(r.Bytes, []byte("branch-changed"))) {
			t.Errorf("the record %v has the plan of an erased value: %s", r.Ref, r.Bytes)
		}
	}
	if replay, err := h.Replay(ctx); err != nil || strings.Contains(string(replay.JSON()), "different") || replay.Status != "ok" {
		t.Errorf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// Z-10 from end to end: the number and the names of the borrowers in a fixed text, before and after the confirmation of the list and
// after a withdrawal of one name. Each expected text comes from the declaration and the changes of the person.
func TestReplyWithItems(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-item-replies.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h := start(t, c)
	plans := 0
	// reply sends a plan for the newest state and compares the text.
	reply := func(text, want string) {
		t.Helper()
		plans++
		send(t, h, fmt.Sprintf(replyEvent, fmt.Sprintf("plan-%d", plans), sequenceOf(t, h), `"`+text+`"`, ""))
		if got := shownReply(t, h); got != want {
			t.Fatalf("the reply is %q, and not %q", got, want)
		}
	}
	change := func(id, changes string) {
		t.Helper()
		send(t, h, fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "member-form", "data": {"group": [%s], "checks": []}}`, id, changes))
	}
	const add = `{"id": "p%[1]s", "item": "borrower.b%[1]s", "source": "user", "add": "yes"}, {"id": "q%[1]s", "field": "borrower.b%[1]s.name", "source": "user", "expected_revision": "0", "value": %[2]q}`
	reply("borrowers-number", "Number of borrowers: 0.")
	reply("borrowers-question", "none")
	change("group-1", fmt.Sprintf(add, "1", "Ada")+", "+fmt.Sprintf(add, "2", "Ben")+", "+fmt.Sprintf(add, "3", "Cy"))
	reply("borrowers-question", "So far I have Ada, Ben and Cy. Is the list complete?")
	reply("borrowers-saved", "none")
	change("group-2", `{"id": "p1", "list": "borrower", "source": "user", "complete": "yes", "items": ["borrower.b1", "borrower.b2", "borrower.b3"]}`)
	reply("borrowers-saved", "Your card has 3 borrowers: Ada, Ben and Cy.")
	replayEqual(t, h, store, &counter{})
	withdraw(t, h, "w1", "borrower.b2.name", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	reply("borrowers-saved", "none")
	reply("borrowers-number", "Number of borrowers: 3.")
}

// sequenceOf gives the sequence of the state.
func sequenceOf(t *testing.T, h *Host) string {
	t.Helper()
	held, err := h.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var state struct{ Sequence string }
	if err := json.Unmarshal(held, &state); err != nil {
		t.Fatal(err)
	}
	return state.Sequence
}
