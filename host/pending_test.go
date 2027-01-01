package host

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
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
