package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// price is the delivery price of the toy shop: two for each unit of weight, plus one for each zone after the
// zone 2. The weight 2 and the zone 4 give 6.00.
func price(request []byte) (string, error) {
	var in struct {
		Inputs []struct{ Field, Value string }
	}
	if err := json.Unmarshal(request, &in); err != nil {
		return "", err
	}
	values := map[string]int{}
	for _, item := range in.Inputs {
		var n int
		if _, err := fmt.Sscan(item.Value, &n); err != nil {
			return "", err
		}
		values[item.Field] = n
	}
	return fmt.Sprintf("%d.00", 2*values["parcel.weight"]+values["parcel.zone"]-2), nil
}

// shop gives the configuration of the toy shop. calls counts the calls of the calculation.
func shop(t testing.TB, store Store, calls *int) Config {
	read := func(name string) []byte { return fixture(t, name) }
	declaration := read("shop.declaration.json")
	var parts struct{ Calculations []struct{ Digest string } }
	if err := json.Unmarshal(declaration, &parts); err != nil {
		t.Fatal(err)
	}
	return Config{
		Activation:  activation("1", declaration),
		Declaration: declaration, Graph: read("shop.graph.json"), Table: read("shop.table.json"),
		Decide:  func([]byte) []byte { return []byte(`{"decision": "admit"}`) },
		Scripts: map[string]Call{"send": func([]byte) []byte { return []byte(active) }},
		Calculations: map[string]Calculation{"delivery-price": {Digest: parts.Calculations[0].Digest, Run: func(request []byte) (string, error) {
			*calls++
			return price(request)
		}}},
		Store: store,
		Clock: func() time.Time { return time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC) },
	}
}

func order(id string, values ...string) string {
	proposals := []string{}
	for i := 0; i < len(values); i += 2 {
		proposals = append(proposals, fmt.Sprintf(`{"id": "p%d", "field": "parcel.%s", "value": "%s", "source": "user"}`, i, values[i], values[i+1]))
	}
	return `{"id": "` + id + `", "source": "shop-app", "type": "order-form", "data": {"proposals": [` + strings.Join(proposals, ", ") + `], "confirms": []}}`
}

func shownPrice(t testing.TB, h *Host) string {
	t.Helper()
	state, err := h.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var held struct {
		Calculations []struct {
			Status, Value, Code string
			Marks               []struct{ Field, Code string }
		}
	}
	if err := json.Unmarshal(state, &held); err != nil || len(held.Calculations) != 1 {
		t.Fatalf("the state is %s, %v", state, err)
	}
	c := held.Calculations[0]
	text := strings.TrimSpace(c.Status + " " + c.Value + c.Code)
	for _, m := range c.Marks {
		text += ", refused: " + m.Field + " (" + m.Code + ")"
	}
	return text
}

// M-4 to M-9: the price before and after a change of the zone, a missing input, a refused input, a failure and
// the replay with no call of the calculation.
func TestCalculation(t *testing.T) {
	calls := 0
	store := &Memory{}
	c := shop(t, store, &calls)
	h := start(t, c)
	send := func(event, want string, wantCalls int) {
		t.Helper()
		submit(t, h, event, "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		if got := shownPrice(t, h); got != want || calls != wantCalls {
			t.Fatalf("the calculation is %q with %d calls, want %q with %d", got, calls, want, wantCalls)
		}
	}
	send(order("form-1", "weight", "2"), "failed calculation-input-missing", 0)
	send(order("form-2", "zone", "4"), "current 6.00", 1)
	send(order("form-3", "zone", "44"), "current 6.00, refused: parcel.zone (out-of-range)", 1)
	send(order("form-4", "zone", "5"), "current 7.00", 2)
	if different, err := h.CheckCalculations(ctx); err != nil || len(different) != 0 {
		t.Fatalf("the check gave %v, %v", different, err)
	}
	calls = 0
	passes, _ := store.Passes()
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || calls != 0 {
		t.Fatalf("the replay gave %s, %v with %d calls", replay.JSON(), err, calls)
	}
	// The same digest with a different program breaks the promise of M-1, and the check finds it.
	run := c.Calculations["delivery-price"]
	changed := run
	changed.Run = func([]byte) (string, error) { return "8.00", nil }
	c.Calculations = map[string]Calculation{"delivery-price": changed}
	if different, err := start(t, c).CheckCalculations(ctx); err != nil || fmt.Sprint(different) != "[delivery-price]" {
		t.Fatalf("the check of a different program gave %v, %v", different, err)
	}
	// An error of the application gives a code. The store never has its text.
	changed.Run = func([]byte) (string, error) { return "9.00", errors.New("a private text") }
	c.Calculations = map[string]Calculation{"delivery-price": changed}
	if err := h.Release(ctx); err != nil {
		t.Fatal(err)
	}
	h = start(t, c)
	send(order("form-5", "zone", "6"), "failed calculation-failed", 0)
	event, _, _ := store.Queued(len(passes) + 3)
	if !strings.Contains(string(event), `"error":"calculation-failed"`) || strings.Contains(string(event), "private") {
		t.Fatalf("the result event is %s", event)
	}
}

// Y-2: after a change of the declaration, the replay needs the files of the earlier declaration.
func TestReplayAfterChangedDeclaration(t *testing.T) {
	calls, store := 0, &Memory{}
	first := shop(t, store, &calls)
	run := func(c Config, event string) {
		t.Helper()
		h := start(t, c)
		submit(t, h, event, "queued")
		if err := errors.Join(h.Run(ctx), h.Release(ctx)); err != nil {
			t.Fatal(err)
		}
	}
	run(first, order("form-1", "weight", "2", "zone", "4"))
	second := first
	second.Declaration = []byte(strings.Replace(string(first.Declaration), `"version": "1"`, `"version": "2"`, 1))
	second.Activation = activation("2", second.Declaration)
	run(second, order("form-2", "zone", "5"))
	passes, _ := store.Passes()
	for name, want := range map[string]struct {
		earlier [][]byte
		result  string
	}{
		"the earlier file": {[][]byte{first.Declaration}, "equal"},
		"no file":          {nil, "inputs-unavailable"},
		"a wrong file":     {[][]byte{append([]byte(" "), first.Declaration...)}, "inputs-unavailable"},
	} {
		c := second
		c.Earlier = want.earlier
		replay, err := start(t, c).Replay(ctx)
		if got := strings.Count(string(replay.JSON()), `"result":"`+want.result+`"`); err != nil || got != len(passes) {
			t.Errorf("%s: the replay gave %s, %v", name, replay.JSON(), err)
		}
	}
}

// M-9: the check gives the calculation the same bytes as the first call, also for a value with a line end.
func TestCheckCalculationBytes(t *testing.T) {
	calls, requests := 0, []string{}
	c := shop(t, &Memory{}, &calls)
	c.Declaration = []byte(strings.Replace(string(c.Declaration), `["parcel.weight", "parcel.zone"],
     "result"`, `["parcel.note"],
     "result"`, 1))
	c.Activation = activation("1", c.Declaration)
	calculation := c.Calculations["delivery-price"]
	calculation.Run = func(request []byte) (string, error) {
		requests = append(requests, string(request))
		return "1.00", nil
	}
	c.Calculations = map[string]Calculation{"delivery-price": calculation}
	h := start(t, c)
	submit(t, h, order("form-1", "note", `a\nb <\u00e9>`), "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if different, err := h.CheckCalculations(ctx); err != nil || len(different) != 0 || len(requests) != 2 || requests[0] != requests[1] {
		t.Errorf("the check gave %v, %v, and the requests are %q", different, err, requests)
	}
}

func TestStartWithCalculations(t *testing.T) {
	calls := 0
	for reason, change := range map[string]func(*Config){
		"calculation-missing": func(c *Config) { c.Calculations = nil },
		"calculation-mismatch": func(c *Config) {
			c.Calculations["delivery-price"] = Calculation{Digest: "sha256:" + strings.Repeat("0", 64), Run: price}
		},
	} {
		c := shop(t, &Memory{}, &calls)
		change(&c)
		var refusal *Refusal
		if _, err := Start(ctx, c); !errors.As(err, &refusal) || refusal.Result.Reason != reason {
			t.Errorf("%s: the start gave %v", reason, err)
		}
	}
}

// F-9: the process stops at each write. The calculation occurs again after a lost result, with the same
// request, and the last price belongs to the last zone.
func TestCalculationStopAtEachWrite(t *testing.T) {
	for stop := range 2 * 16 {
		calls, store := 0, &disk{Memory: &Memory{}}
		c := shop(t, store, &calls)
		run := func() error {
			h := start(t, c)
			for _, event := range []string{order("form-1", "weight", "2", "zone", "4"), order("form-2", "zone", "5")} {
				if _, err := h.Submit(ctx, []byte(event)); err != nil {
					return err
				}
			}
			return h.Run(ctx)
		}
		store.boot(stop/2+1, stop%2 == 1)
		if err := run(); err != nil && !errors.Is(err, errStop) {
			t.Fatalf("stop %d: %v", stop, err)
		}
		store.boot(0, false)
		if err := run(); err != nil {
			t.Fatalf("stop %d: %v", stop, err)
		}
		h := start(t, c)
		passes, _ := store.Passes()
		replay, err := h.Replay(ctx)
		if got := shownPrice(t, h); got != "current 7.00" || len(passes) != 6 || err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 6 {
			t.Fatalf("stop %d: the price is %q after %d passes, and the replay gave %s, %v", stop, got, len(passes), replay.JSON(), err)
		}
	}
}

// The delivery price of the toy shop before and after a change of the zone.
func Example_calculation() {
	calls := 0
	t := &testing.T{}
	h, err := Start(ctx, shop(t, &Memory{}, &calls))
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, event := range []string{order("form-1", "weight", "2", "zone", "4"), order("form-2", "zone", "44"), order("form-3", "zone", "5")} {
		if _, err := h.Submit(ctx, []byte(event)); err != nil {
			fmt.Println(err)
			return
		}
		if err := h.Run(ctx); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(shownPrice(t, h))
	}
	replay, err := h.Replay(ctx)
	fmt.Println(strings.Count(string(replay.JSON()), `"result":"equal"`), "passes equal,", calls, "calls,", err)
	// Output:
	// current 6.00
	// current 6.00, refused: parcel.zone (out-of-range)
	// current 7.00
	// 7 passes equal, 2 calls, <nil>
}

// M-11 and M-12: a fee for each borrower of a complete list. The calculation runs again after each change of the list, and the
// check of M-9 and the replay find no difference.
func TestCalculationWithItems(t *testing.T) {
	store, requests := &Memory{}, []string{}
	c := proofDesk(t, store, (&counter{}).renew)
	c.Declaration = fixture(t, "desk-3-item-calculations.declaration.json")
	c.Activation = activation("1", c.Declaration)
	c.DecideGroup = func([]byte) []byte { return []byte(`{"decision": "admit"}`) }
	c.Calculations = map[string]Calculation{"borrower-fee": {Digest: "sha256:e631f6c2f0a7ada13e17c52efadb52871b4515ec85c4603c78305c7f04168ded", Run: func(request []byte) (string, error) {
		requests = append(requests, string(request))
		var in struct {
			Inputs []struct{ Value string }
			Lists  []struct {
				Complete string
				Items    []string
			}
		}
		if err := json.Unmarshal(request, &in); err != nil || len(in.Lists) != 1 || in.Lists[0].Complete != "yes" || len(in.Lists[0].Items) != len(in.Inputs) {
			return "", fmt.Errorf("the request is %s", request)
		}
		fee := 0
		for _, i := range in.Inputs {
			if i.Value < "2010" {
				fee += 2
			}
		}
		return fmt.Sprintf("%d.00", fee), nil
	}}}
	h := start(t, c)
	send := func(id, changes, want string, calls int) {
		t.Helper()
		submit(t, h, fmt.Sprintf(`{"id": %q, "source": "desk-app", "type": "member-form", "data": {"group": [%s], "checks": []}}`, id, changes), "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		if got := shownPrice(t, h); got != want || len(requests) != calls {
			t.Fatalf("after %s, the calculation is %q with %d calls, want %q with %d", id, got, len(requests), want, calls)
		}
	}
	add := `{"id": "p1", "item": "borrower.%s", "source": "user", "add": "yes"}, {"id": "p2", "field": "borrower.%[1]s.birth_year", "source": "user", "expected_revision": "0", "value": %q}`
	confirm := `{"id": "p3", "list": "borrower", "source": "user", "complete": "yes", "items": [%s]}`
	send("form-1", fmt.Sprintf(add, "b1", "1990"), "failed calculation-list-not-complete", 0)
	send("form-2", fmt.Sprintf(confirm, `"borrower.b1"`), "current 2.00", 1)
	send("form-3", fmt.Sprintf(add, "b2", "1985")+", "+fmt.Sprintf(confirm, `"borrower.b1", "borrower.b2"`), "current 4.00", 2)
	if different, err := h.CheckCalculations(ctx); err != nil || len(different) != 0 || len(requests) != 3 || requests[1] != requests[2] {
		t.Fatalf("the check gave %v, %v, and the requests are %q", different, err, requests)
	}
	send("form-4", `{"id": "p1", "item": "borrower.b1", "source": "user", "remove": "yes"}`, "failed calculation-list-not-complete", 3)
	send("form-5", fmt.Sprintf(confirm, `"borrower.b2"`), "current 2.00", 4)
	passes, _ := store.Passes()
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || len(requests) != 4 {
		t.Fatalf("the replay gave %s, %v with %d calls", replay.JSON(), err, len(requests))
	}
}
