package host

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// shownText gives each binding of a view as "field value revision", and then the value of each open proposal with "?".
func shownText(t *testing.T, h *Host, view string) string {
	t.Helper()
	r, err := h.View(ctx, view)
	if err != nil || r.Status != "ok" {
		t.Fatalf("the view gives %s, %v", r.JSON(), err)
	}
	var shown struct {
		Bindings []struct {
			Field, Revision string
			Value           *string
			Proposals       []struct{ Value string }
		}
	}
	if err := json.Unmarshal(r.JSON(), &shown); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, b := range shown.Bindings {
		value := "-"
		if b.Value != nil {
			value = *b.Value
		}
		for _, p := range b.Proposals {
			value += "?" + p.Value
		}
		out = append(out, b.Field+" "+value+" "+b.Revision)
	}
	return strings.Join(out, ", ")
}

// The link from end to end (section 22): an edit, a second edit from the earlier revision, a value out of the range, a
// confirmed proposal and a withdrawal. Each expected view comes from the rules of the gate.
func TestLink(t *testing.T) {
	store := &Memory{}
	c := proofDesk(t, store, (&counter{}).renew)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h, err := Start(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	edit := func(id, field, revision, value string) {
		t.Helper()
		s, err := h.SubmitEdit(ctx, Edit{ID: id, Source: "desk-app", Type: "member-form", Edit: fmt.Appendf(nil,
			`{"view": "member-card", "changes": [{"field": %q, "expected_revision": %q, "value": %q}], "checks": []}`, field, revision, value)})
		if err != nil || s.Status != "queued" {
			t.Fatalf("the status is %+v, %v", s, err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	submit := func(id, data string) {
		t.Helper()
		s, err := h.Submit(ctx, fmt.Appendf(nil, `{"id": %q, "source": "desk-app", "type": "member-form", "data": %s}`, id, data))
		if err != nil || s.Status != "queued" {
			t.Fatalf("the status is %+v, %v", s, err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// code gives the code of the first entry of admission of the last submission.
	code := func() string {
		t.Helper()
		passes, err := Passes(ctx, store)
		if err != nil {
			t.Fatal(err)
		}
		found := ""
		for _, pass := range passes {
			var r struct {
				Admission []struct{ Result, Code string }
			}
			if err := json.Unmarshal(pass.Record, &r); err != nil {
				t.Fatal(err)
			}
			if len(r.Admission) > 0 {
				found = strings.TrimSpace(r.Admission[0].Result + " " + r.Admission[0].Code)
			}
		}
		return found
	}
	check := func(wantCode, want string) {
		t.Helper()
		if got := code(); got != wantCode {
			t.Errorf("the admission gives %q and not %q", got, wantCode)
		}
		if got := shownText(t, h, "member-card"); got != want {
			t.Errorf("the view shows %q and not %q", got, want)
		}
	}
	edit("edit-1", "member.branch", "0", "North")
	check("admitted", "member.card_number - 0, member.branch North 1, reservation.title - 0")
	edit("edit-2", "member.branch", "0", "West")
	check("refused stale-edit", "member.card_number - 0, member.branch North 1, reservation.title - 0")
	edit("edit-3", "member.branch", "1", "Moon")
	check("refused out-of-range", "member.card_number - 0, member.branch North 1, reservation.title - 0")
	submit("chat-4", `{"proposals": [{"id": "p1", "field": "member.branch", "value": "South", "source": "model"}], "confirms": []}`)
	check("proposed", "member.card_number - 0, member.branch North?South 1, reservation.title - 0")
	submit("form-5", `{"proposals": [], "confirms": [{"event": "chat-4", "proposal": "p1"}]}`)
	check("admitted", "member.card_number - 0, member.branch South 2, reservation.title - 0")
	if got := shownText(t, h, "branch-list"); got != "member.branch South 2" {
		t.Errorf("the second view shows %q", got)
	}
	if _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "member.branch"}); err != nil {
		t.Fatal(err)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := shownText(t, h, "branch-list"); got != "member.branch - 3" {
		t.Errorf("after the withdrawal, the view shows %q", got)
	}
}

// J-6: an edit that the core refuses does not go into the queue.
func TestEditRefused(t *testing.T) {
	store := &Memory{}
	h, err := Start(ctx, proofDesk(t, store, (&counter{}).renew))
	if err != nil {
		t.Fatal(err)
	}
	for reason, change := range map[string]string{
		"binding-read-only": `{"field": "reservation.title", "expected_revision": "0", "value": "Birds"}`,
		"unknown-binding":   `{"field": "loan.fine", "expected_revision": "0", "value": "1"}`,
		"invalid-edit":      `{"field": "member.branch", "value": "North"}`,
	} {
		s, err := h.SubmitEdit(ctx, Edit{ID: "edit-1", Source: "desk-app", Type: "member-form", Edit: []byte(`{"view": "member-card", "changes": [` + change + `], "checks": []}`)})
		if err != nil || s.Status != "refused" || s.Refusal.Reason != reason {
			t.Errorf("%s: the status is %+v, %v", reason, s, err)
		}
	}
	progress, records, err := store.Read(ctx, KindEvent)
	if err != nil || progress.Queue != 0 || len(records) != 0 {
		t.Errorf("the store has %d events, %v", len(records), err)
	}
	if r, err := h.View(ctx, "loan-card"); err != nil || r.Reason != "unknown-view" {
		t.Errorf("the view gives %s, %v", r.JSON(), err)
	}
}

// The items of a view from end to end (J-9, J-10): an empty list, a new item with a value, a confirmation of an older
// list, a confirmation, a second item and a withdrawal. Each expected view comes from A-30 and A-31.
func TestListInView(t *testing.T) {
	store := &Memory{}
	c := proofDesk(t, store, (&counter{}).renew)
	c.Declaration = fixture(t, "desk-3-item-views.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h, err := Start(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		r, err := h.View(ctx, "borrowers")
		if err != nil {
			t.Fatal(err)
		}
		var shown struct {
			Lists []struct {
				Complete string
				Items    []struct {
					Item     string
					Bindings []struct{ Value, Revision string }
				}
			}
		}
		if err := json.Unmarshal(r.JSON(), &shown); err != nil || len(shown.Lists) != 1 {
			t.Fatalf("the view gives %s, %v", r.JSON(), err)
		}
		got := shown.Lists[0].Complete
		for _, i := range shown.Lists[0].Items {
			got += ", " + i.Item + " " + i.Bindings[1].Value + " " + i.Bindings[1].Revision
		}
		if got != want {
			t.Errorf("the view shows %q and not %q", got, want)
		}
	}
	edit := func(id, changes, want string) {
		t.Helper()
		s, err := h.SubmitEdit(ctx, Edit{ID: id, Source: "desk-app", Type: "member-form",
			Edit: fmt.Appendf(nil, `{"view": "borrowers", "changes": [%s], "checks": []}`, changes)})
		if err != nil || s.Status != "queued" {
			t.Fatalf("the status is %+v, %v", s, err)
		}
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		check(want)
	}
	check("no")
	edit("edit-1", `{"item": "borrower.b1", "add": "yes"}, {"field": "borrower.b1.birth_year", "expected_revision": "0", "value": "1990"}`, "no, borrower.b1 1990 1")
	edit("edit-2", `{"list": "borrower", "complete": "yes", "items": []}`, "no, borrower.b1 1990 1")
	edit("edit-3", `{"list": "borrower", "complete": "yes", "items": ["borrower.b1"]}`, "yes, borrower.b1 1990 1")
	edit("edit-4", `{"item": "borrower.b0", "add": "yes"}`, "no, borrower.b0  0, borrower.b1 1990 1")
	edit("edit-5", `{"item": "borrower.b0", "remove": "yes"}, {"list": "borrower", "complete": "yes", "items": ["borrower.b1"]}`, "yes, borrower.b1 1990 1")
	if _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "borrower.b1.birth_year"}); err != nil {
		t.Fatal(err)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	check("yes, borrower.b1  2")
	if s, err := h.SubmitEdit(ctx, Edit{ID: "edit-6", Source: "desk-app", Type: "member-form",
		Edit: []byte(`{"view": "borrower-names", "changes": [{"item": "borrower.b2", "add": "yes"}], "checks": []}`)}); err == nil && s.Status == "queued" {
		t.Error("the queue has an edit that the view does not permit")
	}
}
