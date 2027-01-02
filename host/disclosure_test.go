package host

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// DG-3 to DG-7: the receipt of a request has no value, a replay makes the same decision, and the withdrawal of a field that
// the request can tell erases the receipt.
func TestDisclosure(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-disclosure.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	text := sha256.Sum256([]byte("A model of a provider reads this chat. The provider keeps it for 30 days."))
	send(t, h, `{"id": "form-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "West", "source": "user"}, {"id": "p2", "field": "member.card_number", "value": "LIB0042", "source": "user"}], "confirms": []}}`,
		fmt.Sprintf(`{"id": "agree-1", "source": "desk-app", "type": "desk-agreement", "data": {"agreement": "cloud-chat", "chat": ["chat-1"], "text": "sha256:%x"}}`, text))
	// ask gives the event of a request. after is the sequence of the present state minus late.
	ask := func(id, function, parts, message string, late int) string {
		t.Helper()
		held, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var state struct{ Sequence string }
		if err := json.Unmarshal(held, &state); err != nil {
			t.Fatal(err)
		}
		sequence, err := strconv.Atoi(state.Sequence)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "desk-disclosure", "data": {"after": "%d", "function": %q, "parts": [%s], "card": [], "chat": ["chat-1"], "message": [%s]}}`, id, sequence-late, function, parts, message)
	}
	// receipts gives the pass records with a receipt.
	receipts := func() (out []string) {
		t.Helper()
		_, records, err := store.Read(ctx, KindPass)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range records {
			if strings.Contains(string(r.Bytes), `"disclosure":`) {
				out = append(out, string(r.Bytes))
			}
		}
		return out
	}
	send(t, h, ask("ask-1", "cloud-step", "", "", 0))
	send(t, h, ask("ask-2", "cloud-writer", `"hours"`, `"Is North open in 2027?"`, 0))
	held := receipts()
	if len(held) != 2 {
		t.Fatalf("the store has %d receipts, and not 2", len(held))
	}
	for _, r := range held {
		if !strings.Contains(r, `"derived":["member.card_number"]`) || !strings.Contains(r, `"result":"accepted"`) {
			t.Fatalf("the request is not accepted with its derived field: %s", r)
		}
		for _, value := range []string{"West", "LIB0042", "North"} {
			if strings.Contains(r, value) {
				t.Fatalf("the receipt has %q: %s", value, r)
			}
		}
	}
	// The gate does the screen again, also for an application that forgot it, and the refusal has no part of the message.
	send(t, h, ask("ask-5", "cloud-step", "", `"Call 555 0123 4567"`, 0))
	if last := receipts()[2]; !strings.Contains(last, `"code":"text-has-number"`) || strings.Contains(last, "555 0123") {
		t.Fatalf("the message with a number is not refused, or the record has it: %s", last)
	}
	// The host takes the plan and the message out of a late request, because a withdrawal can come between the plan and the pass.
	send(t, h, ask("ask-3", "cloud-writer", `"hours"`, `"Is North open in 2027?"`, 1))
	if last := receipts()[3]; !strings.Contains(last, `"parts":[]`) || !strings.Contains(last, `"code":"stale-disclosure"`) {
		t.Fatalf("the late request has its plan: %s", last)
	}
	_, events, err := store.Read(ctx, KindEvent)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if strings.Contains(string(e.Bytes), `"ask-3"`) && strings.Contains(string(e.Bytes), "North") {
			t.Fatalf("the late event has its message: %s", e.Bytes)
		}
	}
	replayEqual(t, h, store, &counter{})
	withdraw(t, h, "w1", "member.card_number", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if held := receipts(); len(held) != 0 {
		t.Fatalf("after the withdrawal, the store has a receipt: %s", held)
	}
	send(t, h, ask("ask-4", "cloud-step", "", "", 0))
	if last := receipts()[0]; strings.Contains(last, "card_number") {
		t.Fatalf("the new receipt has the withdrawn field: %s", last)
	}
}
