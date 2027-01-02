package host

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// AG-4 and AG-7: the host keeps an agreement over the withdrawal of a value, until the person withdraws the agreement.
func TestAgreement(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-agreements.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	agree := func(id, answer string) {
		t.Helper()
		send(t, h, fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "desk-agreement", "data": {"agreement": "cloud-chat", "chat": ["chat-1"], %s}}`, id, answer))
	}
	state := func() string {
		t.Helper()
		held, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return string(held)
	}
	text := fmt.Sprintf(`"text": "sha256:%x"`, sha256.Sum256([]byte("A model of a provider reads this chat. The provider keeps it for 30 days.")))
	agree("agree-1", text)
	send(t, h, `{"id": "form-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}}`)
	replayEqual(t, h, store, &counter{})
	withdraw(t, h, "w1", "member.branch", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if held := state(); !strings.Contains(held, `"event":"agree-1"`) || strings.Contains(held, "North") {
		t.Fatalf("after the withdrawal of the branch: %s", held)
	}
	_, records, err := store.Read(ctx, KindEvent)
	if err != nil {
		t.Fatal(err)
	}
	kept := false
	for _, r := range records {
		if strings.Contains(string(r.Bytes), `"member-form"`) {
			t.Fatalf("the store has the form with the branch: %s", r.Bytes)
		}
		kept = kept || strings.Contains(string(r.Bytes), `"id":"agree-1"`)
	}
	if !kept {
		t.Fatal("the store does not have the event of the agreement")
	}
	agree("agree-2", `"withdraw": "yes"`)
	if held := state(); strings.Contains(held, "cloud-chat") {
		t.Fatalf("after the withdrawal of the agreement: %s", held)
	}
}
