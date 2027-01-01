package host

import (
	"strings"
	"testing"
)

// Section 26 from end to end. The second plan has the same part as the first one, and the output is for the first one. The
// expected results are written by hand from MT-3 and MT-7.
func TestModelOutput(t *testing.T) {
	c := replyDesk(t, &Memory{})
	c.Declaration = fixture(t, "desk-3-functions.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	send := func(event string) {
		t.Helper()
		if s, err := h.Submit(ctx, []byte(event)); err != nil || s.Status != "queued" {
			t.Fatalf("got %v, error %v", s, err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	sequence := func() (s string) {
		t.Helper()
		state, err := h.State(ctx)
		if err == nil {
			err = member(state, "sequence", &s)
		}
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	branch := func(id, value string) {
		t.Helper()
		send(`{"id": "` + id + `", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "` + value + `", "source": "user"}], "confirms": []}}`)
	}
	plan := func(id string) string {
		t.Helper()
		send(`{"id": "` + id + `", "source": "desk-app", "type": "desk-reply", "data": {"after": "` + sequence() + `", "parts": ["branch-changed"], "card": []}}`)
		return sequence()
	}
	want := func(at, result string) {
		t.Helper()
		before, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		r, err := h.ModelOutput(ctx, []byte(`{"function": "desk-writer", "sequence": "`+at+`"}`),
			[]byte(`{"parts": [{"id": "branch-changed", "text": "It is [member.branch] now.", "cites": []}]}`))
		if err != nil || string(r.JSON()) != result {
			t.Fatalf("got %s, error %v", r.JSON(), err)
		}
		if after, err := h.State(ctx); err != nil || string(after) != string(before) {
			t.Fatalf("the operation changed the state (MT-8): %v", err)
		}
	}
	text := func(id, at, value string) string {
		return strings.NewReplacer("ID", id, "AT", at, "VALUE", value).Replace(`{"status":"ok","function":"desk-writer","event":"ID","sequence":"AT","parts":[{"id":"branch-changed","kind":"correction","text":"It is VALUE now.","cites":[]}]}`)
	}
	const stale = `{"status":"refused","reason":"output-stale","input":"call"}`
	want("0", `{"status":"refused","reason":"invalid-event","input":"event"}`)
	branch("form-1", "North")
	first := plan("reply-1")
	want(first, text("reply-1", first, "North"))
	want(first, text("reply-1", first, "North"))
	branch("form-2", "West")
	want(first, stale)
	second := plan("reply-2")
	want(first, stale)
	want(second, text("reply-2", second, "West"))
	replay, err := h.Replay(ctx)
	if err != nil || strings.Contains(string(replay.JSON()), "It is") {
		t.Fatalf("got %s, error %v", replay.JSON(), err)
	}
}
