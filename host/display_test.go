package host

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const displayEvent = `{"id": %q, "source": "desk-app", "type": "desk-display", "data": {"after": %q, "parts": ["branch-changed"], "card": [], "function": ["desk-writer"], "output": [{"parts": [{"id": "branch-changed", "text": "Planted: [member.branch].", "cites": []}]}], "chat": ["chat-1"], "message": ["Typed."]}}`

// Section 27 from end to end: the fixed text, the text of a model, a new fact before the display, and a withdrawal of a field that
// never had a value. The expected texts are written by hand from DS-7.
func TestDisplay(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-display.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	send := func(event, want string) {
		t.Helper()
		submit(t, h, event, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		r, ok, err := h.Display(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got := "none"
		if ok {
			var shown struct {
				By    string
				Parts []struct{ Text string }
			}
			if err := json.Unmarshal(r.JSON(), &shown); err != nil || len(shown.Parts) != 1 {
				t.Fatalf("got %s, error %v", r.JSON(), err)
			}
			got = shown.By + ": " + shown.Parts[0].Text
		}
		if got != want {
			t.Fatalf("the display is %q, and not %q", got, want)
		}
	}
	event := func(sequence int) string {
		t.Helper()
		data, _, err := store.Get(ctx, Ref{KindEvent, sequence, 1})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if _, ok, err := h.Display(ctx); ok || err != nil {
		t.Fatalf("a display before the first pass: %v, %v", ok, err)
	}
	send(form, "none") // The events 1 and 2.
	send(fmt.Sprintf(replyEvent, "reply-3", "2", `"branch-changed"`, ""), "none")
	send(fmt.Sprintf(displayEvent, "display-4", "3"), "model: Planted: North.")
	send(`{"id": "display-5", "source": "desk-app", "type": "desk-display", "data": {"after": "4", "parts": ["branch-changed"], "card": [], "function": [], "output": [], "chat": [], "message": []}}`,
		"fixed: I changed the branch to North.")
	for _, r := range contents(t, store).Records {
		if r.Kind == KindPass && (bytes.Contains(r.Bytes, []byte("Planted")) || bytes.Contains(r.Bytes, []byte("The branch"))) {
			t.Errorf("the record %v has a text: %s", r.Ref, r.Bytes)
		}
	}
	// A display for an earlier state is refused, and the store keeps no text of it (G-8).
	send(fmt.Sprintf(displayEvent, "display-6", "3"), "none")
	if strings.Contains(event(6), "Planted") || !strings.Contains(event(4), "Planted") {
		t.Errorf("the events are %s and %s", event(6), event(4))
	}
	if replay, err := h.Replay(ctx); err != nil || strings.Count(string(replay.JSON()), `"equal"`) != 6 {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
	// The sources of a text of a model are not known, so each withdrawal erases it (V-5). One more display waits in the queue.
	withdraw(t, h, "w1", "reservation.title", "queued")
	submit(t, h, fmt.Sprintf(displayEvent, "display-8", "6"), "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	for _, r := range contents(t, store).Records {
		if bytes.Contains(r.Bytes, []byte("Planted")) {
			t.Errorf("the record %v has the text after the withdrawal: %s", r.Ref, r.Bytes)
		}
	}
	if replay, err := h.Replay(ctx); err != nil || replay.Status != "ok" || strings.Contains(string(replay.JSON()), "different") {
		t.Errorf("the replay gave %s, %v", replay.JSON(), err)
	}
}
