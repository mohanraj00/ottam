package host

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/mohanraj00/ottam/core"
)

// DG-10: the decision of a request is current immediately after its pass. The withdrawal of the agreement ends it. Only this test
// calls the operation: the host has no method that sends a request.
func TestReleaseOfDisclosure(t *testing.T) {
	store := &Memory{}
	c := replyDesk(t, store)
	c.Declaration = fixture(t, "desk-3-disclosure.declaration.json")
	c.Activation = activation("1", c.Declaration)
	h := start(t, c)
	text := sha256.Sum256([]byte("A model of a provider reads this chat. The provider keeps it for 30 days."))
	agreement := `{"id": %q, "source": "desk-app", "type": "desk-agreement", "data": {"agreement": "cloud-chat", "chat": ["chat-1"], %s}}`
	send(t, h, `{"id": "form-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "West", "source": "user"}, {"id": "p2", "field": "member.card_number", "value": "LIB0042", "source": "user"}], "confirms": []}}`,
		fmt.Sprintf(agreement, "agree-1", fmt.Sprintf(`"text": "sha256:%x"`, text)))
	passes, err := store.Passes()
	if err != nil {
		t.Fatal(err)
	}
	send(t, h, fmt.Sprintf(`{"id": "ask-1", "source": "desk-app", "type": "desk-disclosure", "data": {"after": "%d", "function": "cloud-step", "parts": [], "card": [], "chat": ["chat-1"], "message": ["Can I renew a book in 2027?"]}}`, len(passes)))
	passes, err = store.Passes()
	if err != nil {
		t.Fatal(err)
	}
	asked := passes[len(passes)-1]
	_, keys, err := store.Read(ctx, KindKey)
	if err != nil {
		t.Fatal(err)
	}
	// release gives the status or the code for the request with the present state.
	release := func() string {
		t.Helper()
		state, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		r := core.Release(c.Declaration, c.Graph, c.Table, state, asked.Event, asked.Record, keys[len(passes)-1].Bytes)
		return r.Status + r.Reason
	}
	if got := release(); got != "ok" {
		t.Fatalf("immediately after the decision: %s", got)
	}
	send(t, h, fmt.Sprintf(agreement, "agree-2", `"withdraw": "yes"`))
	if got := release(); got != "refusedout-of-order" {
		t.Fatalf("after the withdrawal of the agreement: %s", got)
	}
}
