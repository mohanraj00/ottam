package host

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/mohanraj00/ottam/core"
)

// F-5: a writer of the store adds a pending service effect to the last state. The host refuses the state before it calls a
// service, and it does not stop with a panic. The first case is the positive pair: each part agrees, as after a stop.
func TestForgedPending(t *testing.T) {
	const inputs = `{"field":"member.card_number","revision":"1","value":"LIB0042"}`
	for name, c := range map[string]struct {
		service, outcome, inputs string
		proof                    bool
		calls                    int
	}{
		"each part agrees":                 {"renewals", "loan-renewed", inputs, true, 1},
		"no proof entry":                   {"renewals", "loan-renewed", inputs, false, 0},
		"no proof, unknown service":        {"absent", "loan-renewed", inputs, false, 0},
		"an unknown service":               {"absent", "loan-renewed", inputs, true, 0},
		"a service of a different outcome": {"renewals", "book-collected", inputs, true, 0},
		"a different period":               {"renewals", "loan-renewed", `{"field":"member.card_number","revision":"1","value":"LIB0042"}`, true, 0},
		"no input":                         {"renewals", "loan-renewed", "", true, 0},
		"a field that is not declared":     {"renewals", "loan-renewed", `{"field":"member.branch","revision":"1","value":"North"}`, true, 0},
	} {
		t.Run(name, func(t *testing.T) {
			store, s := &Memory{}, &counter{}
			h := start(t, proofDesk(t, store, s.renew))
			submit(t, h, form, "queued")
			if err := h.Run(ctx); err != nil {
				t.Fatal(err)
			}
			state, err := h.State(ctx)
			if err != nil {
				t.Fatal(err)
			}
			effect := fmt.Sprintf(`{"id":"e2-1","kind":"service","request":{"service":%q,"outcome":%q,"period":"once","key":"e2-1","inputs":[%s]},"declaration":%q,"state":"pending","event":"act-1","task":"t2-1"}`,
				c.service, c.outcome, c.inputs, h.digest)
			if name == "a different period" {
				effect = strings.Replace(effect, `"period":"once"`, `"period":"repeated"`, 1)
			}
			state = bytes.Replace(state, []byte(`],"facts":`), []byte(`,`+effect+`],"facts":`), 1)
			state = bytes.Replace(state, []byte(`"effects":["c"]`), []byte(`"effects":["c","c"]`), 1)
			if c.proof {
				entry := fmt.Sprintf(`"proofs":[{"outcome":%q,"service":%q,"status":"waiting","key":"e2-1","effect":"e2-1","declaration":%q}],"router":`, c.outcome, c.service, h.digest)
				state = bytes.Replace(state, []byte(`"router":`), []byte(entry), 1)
				state = bytes.Replace(state, []byte(`"calculations":[],"router":"c"`), []byte(`"calculations":[],"proofs":["c"],"router":"c"`), 1)
			}
			store.write(Record{Ref{KindState, 2, 1}, state})
			store.progress.Effects, store.progress.Sent = 1, 0
			_, err = h.Step(ctx)
			var refusal *Refusal
			if refused := errors.As(err, &refusal) && strings.Contains(err.Error(), "invalid-state"); refused != (c.calls == 0) {
				t.Errorf("the error is %v", err)
			}
			if s.calls != c.calls {
				t.Errorf("the service got %d calls, and not %d", s.calls, c.calls)
			}
		})
	}
}

// F-5, Q-20: the lists and the inputs of a stored request must agree with the lists of the service.
func TestPendingLists(t *testing.T) {
	declaration := fixture(t, "desk-3-item-services.declaration.json")
	graph, table := fixture(t, "desk.graph.json"), fixture(t, "desk.table.json")
	input := func(field string) string { return fmt.Sprintf(`{"field":%q,"revision":"1","value":"v"}`, field) }
	list := func(typ, complete, items string) string {
		return fmt.Sprintf(`{"type":%q,"complete":%q,"items":[%s]}`, typ, complete, items)
	}
	card, ada, ben := input("member.card_number"), input("borrower.b1.name"), input("borrower.b2.name")
	for name, c := range map[string]struct {
		inputs, lists string
		ok            bool
	}{
		"each part agrees":                       {ada + "," + ben + "," + card, list("borrower", "yes", `"borrower.b1","borrower.b2"`), true},
		"an empty list":                          {card, list("borrower", "yes", ""), true},
		"no lists":                               {card, "", false},
		"a list with no answer":                  {ada + "," + card, list("borrower", "no", `"borrower.b1"`), false},
		"a missing input":                        {ada + "," + card, list("borrower", "yes", `"borrower.b1","borrower.b2"`), false},
		"a field that the service does not read": {input("borrower.b1.birth_year") + "," + ada + "," + card, list("borrower", "yes", `"borrower.b1"`), false},
		"a different field":                      {input("borrower.b1.birth_year") + "," + card, list("borrower", "yes", `"borrower.b1"`), false},
		"a different type":                       {card, list("animal", "yes", ""), false},
		"one more type":                          {card, list("animal", "yes", "") + "," + list("borrower", "yes", ""), false},
	} {
		t.Run(name, func(t *testing.T) {
			lists, digest := "", fmt.Sprintf("sha256:%x", sha256.Sum256(declaration))
			if c.lists != "" {
				lists = `,"lists":[` + c.lists + `]`
			}
			state := fmt.Sprintf(`{"ottam":"state/2","sequence":"1","facts":[],"proposals":[],"tasks":[],"timers":[],"notifications":[],"effects":[{"id":"e1-1","kind":"service","request":{"service":"renewals","outcome":"loan-renewed","period":"once","key":"e1-1","inputs":[%s]%s},"declaration":%q,"state":"pending","event":"act-1","task":"t1-1"}],"calculations":[],"proofs":[{"outcome":"loan-renewed","service":"renewals","status":"waiting","key":"e1-1","effect":"e1-1","declaration":%[3]q}],"sources":{"fields":[],"facts":[],"proposals":[],"tasks":[],"timers":[],"notifications":[],"effects":[""],"calculations":[],"proofs":[""]}}`,
				c.inputs, lists, digest)
			if r := core.CheckPending(declaration, graph, table, []byte(state)); (r.Status == "ok") != c.ok {
				t.Errorf("the result is %s", r.JSON())
			}
		})
	}
}
