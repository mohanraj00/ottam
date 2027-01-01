package host

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Section 28 from end to end: a first message and its reply, a second message, a changed fact and a withdrawal. Each expected
// context is written by hand from CX-7 and HT-6.
func TestChat(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-chat.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	sequence := func() string {
		t.Helper()
		state, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var s string
		if err := member(state, "sequence", &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	send := func(event string) {
		t.Helper()
		submit(t, h, event, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// ask sends the plan for a message, and it compares the part history of the context.
	ask := func(id, message, turns string) {
		t.Helper()
		send(fmt.Sprintf(replyEvent, id, sequence(), `"hours"`, ""))
		r, err := h.Context(ctx, []byte(`{"function": "hours-chat", "message": ["`+message+`"], "chat": "chat-1"}`), []byte(`[{"id": "desk-hours", "text": "North closes at 18:00."}]`))
		if want := `"history":[[` + turns + `],["` + message + `"]]}`; err != nil || !strings.HasSuffix(string(r.Data), want) {
			t.Fatalf("the context is %s, and its end is not %s: %v", r.JSON(), want, err)
		}
	}
	answer := func(id, message string) {
		t.Helper()
		send(`{"id": "` + id + `", "source": "desk-app", "type": "desk-display", "data": {"after": "` + sequence() + `", "parts": ["hours"], "card": [], "function": ["hours-chat"],
			"output": [{"parts": [{"id": "hours", "text": "We close at 18:00.", "cites": ["p1"]}]}], "chat": ["chat-1"], "message": ["` + message + `"]}}`)
		if _, ok, err := h.Display(ctx); !ok || err != nil {
			t.Fatalf("ottam did not release the reply: %v", err)
		}
	}
	const first, second = "Planted one. My branch is South.", "Planted two."
	send(form)
	ask("reply-1", first, "")
	answer("display-1", first)
	// HT-8: the message does not change the fact.
	if state, err := h.State(ctx); err != nil || !bytes.Contains(state, []byte(`"field":"member.branch","value":"North"`)) {
		t.Fatalf("the state is %s, %v", state, err)
	}
	ask("reply-2", second, `["`+first+`",["We close at 18:00."]]`)
	answer("display-2", second)
	// A new branch: the two turns used the earlier revision.
	send(strings.NewReplacer("form-1", "form-2", "North", "South").Replace(form))
	ask("reply-3", "And now?", "")
	if replay, err := h.Replay(ctx); err != nil || replay.Status != "ok" || strings.Contains(string(replay.JSON()), "different") {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
	// Two messages are in the store now. A withdrawal of a field that no turn names erases each one (HT-7).
	planted := func() (count int) {
		for _, r := range contents(t, store).Records {
			if bytes.Contains(r.Bytes, []byte("Planted")) {
				count++
			}
		}
		return count
	}
	if planted() == 0 {
		t.Fatal("the store has no message before the withdrawal")
	}
	withdraw(t, h, "w1", "reservation.title", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if n := planted(); n != 0 {
		t.Errorf("%d records have a message after the withdrawal", n)
	}
	ask("reply-4", "Hello?", "")
}
