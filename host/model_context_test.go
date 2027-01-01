package host

import (
	"strings"
	"testing"
)

// Section 25 from end to end: the context of an accepted plan, the same bytes again, a later event and a withdrawal. The expected
// context is written by hand from CX-7.
func TestModelContext(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-functions.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	const call = `{"function": "hours", "message": ["When do you close?"]}`
	const sources = `[{"id": "desk-hours", "text": "North closes at 18:00."}]`
	want := func(reason, data string) {
		t.Helper()
		before, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		r, err := h.Context(ctx, []byte(call), []byte(sources))
		if err != nil || r.Reason != reason || string(r.Data) != data {
			t.Fatalf("got %s, error %v", r.JSON(), err)
		}
		if after, err := h.State(ctx); err != nil || string(after) != string(before) {
			t.Fatalf("the operation changed the state (CX-9): %v", err)
		}
	}
	send := func(event string) {
		t.Helper()
		if s, err := h.Submit(ctx, []byte(event)); err != nil || s.Status != "queued" {
			t.Fatalf("got %v, error %v", s, err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	branch := func(id, value string) {
		t.Helper()
		send(`{"id": "` + id + `", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "` + value + `", "source": "user"}], "confirms": []}}`)
	}
	plan := func(id string) {
		t.Helper()
		state, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var after string
		if err := member(state, "sequence", &after); err != nil {
			t.Fatal(err)
		}
		send(`{"id": "` + id + `", "source": "desk-app", "type": "desk-reply", "data": {"after": "` + after + `", "parts": ["hours"], "card": []}}`)
	}
	const context = `{"instructions":"Use slots.","declaration":["hours"],"fields":[["member.branch","admitted","North"]],"route":["plan","answer",[["answer","[hours]","p1"]]],"passages":[["p1","desk-hours","v1","0","22","North closes at 18:00."]],"history":[[],["When do you close?"]]}`
	want("invalid-event", "")
	branch("form-1", "North")
	want("no-reply", "")
	plan("reply-1")
	want("", context)
	want("", context)
	branch("form-2", "West")
	want("no-reply", "")
	plan("reply-2")
	want("", strings.Replace(context, "North", "West", 1))
}
