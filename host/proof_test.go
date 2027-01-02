package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// counter is a synthetic service of the library desk. It renews the loan one time for each key, as Q-8 tells. stop makes the
// next call give an error after the work, as a connection that ends before the answer.
type counter struct {
	calls int
	done  map[string]string
	stop  bool
}

func (s *counter) renew(request []byte) (Answer, error) {
	s.calls++
	var in struct{ Key string }
	if err := json.Unmarshal(request, &in); err != nil {
		return Answer{}, err
	}
	if s.done == nil {
		s.done = map[string]string{}
	}
	if s.done[in.Key] == "" {
		s.done[in.Key] = fmt.Sprintf("r-%d", 204+len(s.done))
	}
	if s.stop {
		s.stop = false
		return Answer{}, errors.New("a private text")
	}
	return Answer{Status: "confirmed", Key: in.Key, Reference: s.done[in.Key]}, nil
}

// proofDesk is the library desk with the third form. A script ends with the result of the service.
func proofDesk(t *testing.T, store Store, service Service) Config {
	now := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	c := desk(t, store, &now)
	c.Declaration = fixture(t, "desk-3.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.Scripts["renew"] = func(input []byte) []byte {
		if strings.Contains(string(input), `"type":"effect-result"`) {
			return []byte(strings.Replace(active, "active", "completed", 1))
		}
		return []byte(active)
	}
	c.Services = map[string]Service{"renewals": service, "collections": func([]byte) (Answer, error) { return Answer{}, errors.New("not used") }}
	return c
}

func press(n int) string { return strings.Replace(action, "act-1", fmt.Sprintf("act-%d", n), 1) }

// renewalStatus gives the status of the loan and the steps of the list.
func renewalStatus(t *testing.T, h *Host) string {
	t.Helper()
	state, err := h.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var held struct {
		Proofs []struct{ Status, Key, Reference string }
		Router struct{ List []struct{ Step string } }
	}
	if err := json.Unmarshal(state, &held); err != nil {
		t.Fatal(err)
	}
	text := "open"
	for _, p := range held.Proofs {
		text = strings.TrimSpace(p.Status + " " + p.Key + " " + p.Reference)
	}
	for _, s := range held.Router.List {
		text += " " + s.Step
	}
	return text
}

func send(t *testing.T, h *Host, events ...string) {
	t.Helper()
	for _, event := range events {
		submit(t, h, event, "queued")
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
}

// replayEqual checks that each pass of the store is equal in a replay and that the replay calls no service.
func replayEqual(t *testing.T, h *Host, store *Memory, s *counter) {
	t.Helper()
	calls := s.calls
	passes, _ := store.Passes()
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || s.calls != calls {
		t.Fatalf("the replay gave %s, %v with %d calls", replay.JSON(), err, s.calls-calls)
	}
}

// Q-6 to Q-9: two presses make one request. The answer of the service proves the outcome, and the step leaves the list.
func TestProof(t *testing.T) {
	store, service := &Memory{}, &counter{}
	h := start(t, proofDesk(t, store, service.renew))
	send(t, h, form)
	if got := renewalStatus(t, h); got != "open renew-loan reserve-book" || service.calls != 0 {
		t.Fatalf("before the action: %q with %d calls", got, service.calls)
	}
	send(t, h, press(1), press(2))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "proved e") || !strings.HasSuffix(got, " r-204 reserve-book") || service.calls != 1 {
		t.Fatalf("after the actions: %q with %d calls", got, service.calls)
	}
	passes, _ := store.Passes()
	pending := 0
	for _, p := range passes {
		pending += strings.Count(string(p.Record), `"code":"proof-pending"`)
	}
	if pending != 1 {
		t.Fatalf("%d records have proof-pending, want 1", pending)
	}
	replayEqual(t, h, store, service)
}

// Q-19, Q-20: a service gets the names of the borrowers only after the person confirmed the list. A borrower that the person adds
// later does not change the proof.
func TestServiceWithItems(t *testing.T) {
	store, service, requests := &Memory{}, &counter{}, []string{}
	c := proofDesk(t, store, func(request []byte) (Answer, error) {
		requests = append(requests, string(request))
		return service.renew(request)
	})
	c.Declaration = fixture(t, "desk-3-item-services.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	h := start(t, c)
	group := func(id, changes string) string {
		return fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "member-form", "data": {"group": [%s], "checks": []}}`, id, changes)
	}
	send(t, h, form, group("group-1", `{"id": "p1", "item": "borrower.b1", "source": "user", "add": "yes"}, {"id": "p2", "field": "borrower.b1.name", "source": "user", "expected_revision": "0", "value": "Ada"}`), press(1))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "open ") || len(requests) != 0 {
		t.Fatalf("before the confirmation: %q with the requests %q", got, requests)
	}
	send(t, h, group("group-2", `{"id": "p1", "list": "borrower", "source": "user", "complete": "yes", "items": ["borrower.b1"]}`), press(2))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "proved ") || len(requests) != 1 {
		t.Fatalf("after the confirmation: %q with the requests %q", got, requests)
	}
	const read = `"inputs":[{"field":"borrower.b1.name","revision":"1","value":"Ada"},{"field":"member.card_number","revision":"1","value":"LIB0042"}],"lists":[{"type":"borrower","complete":"yes","items":["borrower.b1"]}]}`
	if !strings.HasSuffix(requests[0], read) {
		t.Fatalf("the request is %s", requests[0])
	}
	send(t, h, group("group-3", `{"id": "p1", "item": "borrower.b2", "source": "user", "add": "yes"}`))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "proved ") || len(requests) != 1 {
		t.Fatalf("after the new borrower: %q with the requests %q", got, requests)
	}
	replayEqual(t, h, store, service)
}

// Q-7, Q-8: the answer does not arrive. The host sends nothing again, and the next action uses the same key, so the service
// does the work one time. The store never has the text of the error.
func TestProofAfterUnknown(t *testing.T) {
	store, service := &Memory{}, &counter{stop: true}
	h := start(t, proofDesk(t, store, service.renew))
	send(t, h, form, press(1))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "uncertain e") || !strings.HasSuffix(got, " renew-loan reserve-book") || service.calls != 1 {
		t.Fatalf("after the lost answer: %q with %d calls", got, service.calls)
	}
	send(t, h, press(2))
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "proved e") || service.calls != 2 || len(service.done) != 1 {
		t.Fatalf("after the second action: %q with %d calls and %d renewals", got, service.calls, len(service.done))
	}
	for sequence := 1; ; sequence++ {
		event, ok, err := store.Queued(sequence)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		if strings.Contains(string(event), "private") {
			t.Fatalf("the event is %s", event)
		}
	}
	replayEqual(t, h, store, service)
}

// Q-8: an answer with a wrong form is an unknown result. The host gives a different key to the pass.
func TestServiceResult(t *testing.T) {
	unknown := `{"service":"unknown"}`
	for name, item := range map[string]struct {
		answer Answer
		want   string
	}{
		"confirmed":                {Answer{Status: "confirmed", Key: "e1-1", Reference: "r-1"}, `{"key":"e1-1","reference":"r-1","service":"confirmed"}`},
		"refused":                  {Answer{Status: "refused", Key: "e1-1", Code: "loan-limit"}, `{"code":"loan-limit","key":"e1-1","service":"refused"}`},
		"unknown":                  {Answer{Status: "unknown"}, unknown},
		"no status":                {Answer{Key: "e1-1", Reference: "r-1"}, unknown},
		"other status":             {Answer{Status: "done", Key: "e1-1", Reference: "r-1"}, unknown},
		"no reference":             {Answer{Status: "confirmed", Key: "e1-1"}, unknown},
		"no key":                   {Answer{Status: "confirmed", Reference: "r-1"}, unknown},
		"a reference with a space": {Answer{Status: "confirmed", Key: "e1-1", Reference: "r 1"}, unknown},
		"a long reference":         {Answer{Status: "confirmed", Key: "e1-1", Reference: strings.Repeat("r", 65)}, unknown},
		"confirmed with a code":    {Answer{Status: "confirmed", Key: "e1-1", Reference: "r-1", Code: "loan-limit"}, unknown},
		"refused with a reference": {Answer{Status: "refused", Key: "e1-1", Reference: "r-1", Code: "loan-limit"}, unknown},
	} {
		service := Service(func([]byte) (Answer, error) { return item.answer, nil })
		if got := string(service.result(nil)); got != item.want {
			t.Errorf("%s: the result is %s, want %s", name, got, item.want)
		}
	}
}

// Q-8, F-9: the process stops at each write. No start of the host sends a request again: each call of the service has its own
// action of the person, and the loan is renewed one time.
func TestProofStopAtEachWrite(t *testing.T) {
	uncertain := 0
	for stop := range 2 * 20 {
		store, service := &disk{Memory: &Memory{}}, &counter{}
		c := proofDesk(t, store, service.renew)
		run := func(events ...string) error {
			h := start(t, c)
			for _, event := range events {
				if _, err := h.Submit(ctx, []byte(event)); err != nil {
					return err
				}
			}
			return h.Run(ctx)
		}
		store.boot(stop/2+1, stop%2 == 1)
		if err := run(form, press(1)); err != nil && !errors.Is(err, errStop) {
			t.Fatalf("stop %d: %v", stop, err)
		}
		store.boot(0, false)
		if err := run(form, press(1)); err != nil {
			t.Fatalf("stop %d: %v", stop, err)
		}
		h := start(t, c)
		got := renewalStatus(t, h)
		if service.calls > 1 || (!strings.HasPrefix(got, "proved ") && !strings.HasPrefix(got, "uncertain ")) {
			t.Fatalf("stop %d: %q with %d calls after one action", stop, got, service.calls)
		}
		if strings.HasPrefix(got, "uncertain ") {
			uncertain++
			store.boot(0, false)
			if err := run(press(2)); err != nil {
				t.Fatalf("stop %d: %v", stop, err)
			}
		}
		if got := renewalStatus(t, h); !strings.HasPrefix(got, "proved ") || len(service.done) != 1 {
			t.Fatalf("stop %d: %q with %d renewals at the end", stop, got, len(service.done))
		}
		replayEqual(t, h, store.Memory, service)
	}
	if uncertain == 0 {
		t.Fatal("no stop gave the status uncertain, so the test does not show the second action")
	}
}

// Q-8, F-10: a new declaration is active before the call. The host does no call, and the entry keeps its key.
func TestProofAfterChangedDeclaration(t *testing.T) {
	store, service := &disk{Memory: &Memory{}}, &counter{}
	c := proofDesk(t, store, service.renew)
	h := start(t, c)
	send(t, h, form)
	submit(t, h, press(1), "queued")
	store.arm(2, false) // The first write is the commit of the action, and the second write is sent.
	if err := h.Run(ctx); !errors.Is(err, errStop) {
		t.Fatalf("the run gave %v", err)
	}
	store.boot(0, false)
	c.Earlier = [][]byte{c.Declaration, c.Graph, c.Table}
	c.Declaration = fixture(t, "desk-3-version-2.declaration.json")
	c.Activation = activation("2", c.Declaration)
	h = start(t, c)
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := renewalStatus(t, h); !strings.HasPrefix(got, "uncertain e") || service.calls != 0 {
		t.Fatalf("after the change: %q with %d calls", got, service.calls)
	}
	results := ""
	for sequence := 1; sequence <= 5; sequence++ {
		event, _, _ := store.Queued(sequence)
		results += string(event)
	}
	if !strings.Contains(results, `{"service":"unknown"}`) {
		t.Fatalf("the queue has no unknown result: %s", results)
	}
	replayEqual(t, h, store.Memory, service)
}

// Q-13: the loop does not start when a service of the declaration is absent.
func TestStartWithServices(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no service":    func(c *Config) { c.Services = nil },
		"a nil service": func(c *Config) { c.Services["renewals"] = nil },
	} {
		c := proofDesk(t, &Memory{}, (&counter{}).renew)
		change(&c)
		var refusal *Refusal
		if _, err := Start(ctx, c); !errors.As(err, &refusal) || refusal.Result.Reason != "service-missing" {
			t.Errorf("%s: the start gave %v", name, err)
		}
	}
}
