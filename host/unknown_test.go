package host

import (
	"fmt"
	"strings"
	"testing"
)

// The answer "I do not know" from end to end (A-23 to A-25): a value, the answer, a later offer of a model, a copy of
// the page with the earlier revision, a new value and a withdrawal. Each expected part of the state comes from the rules.
func TestUnknownAnswer(t *testing.T) {
	store := &Memory{}
	c := proofDesk(t, store, (&counter{}).renew)
	c.Declaration = fixture(t, "desk-3-unknown.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h, err := Start(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	run := func() {
		t.Helper()
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	change := func(id, revision, member, value string) {
		t.Helper()
		s, err := h.SubmitEdit(ctx, Edit{ID: id, Source: "desk-app", Type: "member-form", Edit: fmt.Appendf(nil,
			`{"view": "member-card", "changes": [{"field": "member.branch", "expected_revision": %q, %q: %q}], "checks": []}`, revision, member, value)})
		if err != nil || s.Status != "queued" {
			t.Fatalf("the status is %+v, %v", s, err)
		}
		run()
	}
	check := func(want string, answer bool) {
		t.Helper()
		if got := shownText(t, h, "branch-list"); got != want {
			t.Errorf("the view shows %q and not %q", got, want)
		}
		r, err := h.View(ctx, "branch-list")
		if err != nil || strings.Contains(string(r.JSON()), `"answer":"unknown"`) != answer {
			t.Errorf("the view gives %s, %v", r.JSON(), err)
		}
		if replay, err := h.Replay(ctx); err != nil || replay.Status != "ok" || strings.Contains(string(replay.JSON()), "different") {
			t.Errorf("the replay gives %s, %v", replay.JSON(), err)
		}
	}
	change("edit-1", "0", "value", "North")
	check("member.branch North 1", false)
	change("edit-2", "1", "unknown", "yes")
	check("member.branch - 2", true)
	submit(t, h, `{"id": "chat-3", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "South", "source": "model"}], "confirms": []}}`, "queued")
	run()
	check("member.branch -?South 2", true)
	change("edit-4", "1", "value", "West") // The page shows the revision 1.
	check("member.branch -?South 2", true)
	change("edit-5", "2", "unknown", "yes") // The answer is also the decision on the offer.
	check("member.branch - 2", true)
	change("edit-6", "2", "value", "North")
	check("member.branch North 3", false)
	change("edit-7", "3", "unknown", "yes")
	if _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "member.branch"}); err != nil {
		t.Fatal(err)
	}
	run()
	check("member.branch - 5", false)
}
