package host

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// book is a submission with a title and a fine. The two fields have different fact types.
func book(id, title, fine string) string {
	return fmt.Sprintf(`{"id":"%s","source":"desk-app","type":"member-form","data":{"proposals":[{"id":"p1","field":"reservation.title","value":"%s","source":"user"},{"id":"p2","field":"loan.fine","value":"%s","source":"user"}],"confirms":[]}}`, id, title, fine)
}

// withdraw asks for a withdrawal and checks the status.
func withdraw(t testing.TB, h *Host, id, field, want string) {
	t.Helper()
	if status, err := h.Withdraw(ctx, Withdrawal{ID: id, Field: field}); err != nil || status.Status != want {
		t.Fatalf("the status of the withdrawal is %q, %v, want %q", status.Status, err, want)
	}
}

// echo is the library desk with a script that puts each fact into a notification.
func echo(t *testing.T, store Store, now *time.Time) Config {
	c := desk(t, store, now)
	c.Scripts["renew"] = func(input []byte) []byte {
		var call struct {
			Facts []struct{ Value string }
			Event struct{ Type string }
		}
		if json.Unmarshal(input, &call) != nil {
			return nil
		}
		if call.Event.Type != "desk-action" {
			return []byte(active)
		}
		return []byte(fmt.Sprintf(`{"status":"active","timers":[],"cancel":[],"notifications":[{"id":"n1","body":{"text":"%v"}}]}`, call.Facts))
	}
	return c
}

// G-1 to G-10: after the withdrawal, no record of the store has the value or a part that a script made from it. The
// fine stays, although the same form gave it. The replay checks the store, and a page with the earlier revision gets
// stale-edit.
func TestWithdrawal(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	h := start(t, echo(t, store, &now))
	run := func() {
		t.Helper()
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}
	submit(t, h, form, "queued")
	submit(t, h, book("form-2", "Zanzibar", "4"), "queued")
	run()
	submit(t, h, action, "queued")
	run()
	has := func() int {
		n := 0
		for _, r := range contents(t, store).Records {
			n += bytes.Count(r.Bytes, []byte("Zanzibar"))
		}
		return n
	}
	if has() < 5 {
		t.Fatalf("the store has the value %d times before the withdrawal", has())
	}
	withdraw(t, h, "w1", "reservation.title", "queued")
	withdraw(t, h, "w1", "reservation.title", "duplicate")
	run()
	if n := has(); n != 0 {
		t.Fatalf("the store has the value %d times after the withdrawal", n)
	}
	state := storeState(t, store)
	if !bytes.Contains(state, []byte(`"field":"loan.fine","value":"4","revision":"1"`)) || !bytes.Contains(state, []byte(`"removed":[{"field":"reservation.title","revision":"2"}]`)) {
		t.Errorf("the state is %s", state)
	}
	submit(t, h, book("form-3", "Maps", "5"), "queued")
	submit(t, h, book("form-2", "Zanzibar", "4"), "duplicate")
	run()
	replay, err := h.Replay(ctx)
	if err != nil || !regexp.MustCompile(`^\{"status":"ok","passes":\[(\{"sequence":"\d+","result":"(equal|erased|state-erased|start)"\},?)+\]\}$`).Match(replay.JSON()) ||
		strings.Count(string(replay.JSON()), "erased") < 3 || strings.Count(string(replay.JSON()), "equal") < 3 {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
	passes, err := Passes(ctx, store)
	if err != nil || len(passes) == 0 || len(passes) >= contents(t, store).Progress.Passes {
		t.Errorf("the store has %d passes, %v", len(passes), err)
	}
	for id, field := range map[string]string{"W": "loan.fine", "w2": "fine", strings.Repeat("a", 56): "loan.fine"} {
		if status, err := h.Withdraw(ctx, Withdrawal{ID: id, Field: field}); err == nil {
			t.Errorf("a withdrawal with the ID %s and the field %s gave %v", id, field, status)
		}
	}
	submit(t, h, `{"id":"withdraw-w9","source":"desk-app","type":"member-form","data":{"proposals":[],"confirms":[]}}`, "refused")
}

// G-3, G-8, F-9: the process stops at each write, before it and after it. The next process completes the withdrawal, and
// the store has no value and one start record.
func TestStopDuringWithdrawal(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	stops := 0
	for at := range 60 {
		store := &disk{Memory: &Memory{}}
		c := echo(t, store, &now)
		process := func() error {
			h := start(t, c)
			for _, event := range []string{form, book("form-2", "Zanzibar", "4"), action} {
				if _, err := h.Submit(ctx, []byte(event)); err != nil {
					return err
				}
			}
			if _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "reservation.title"}); err != nil {
				return err
			}
			if err := h.Run(ctx); err != nil {
				return err
			}
			return h.Release(ctx)
		}
		store.boot(at/2+1, at%2 == 1)
		switch err := process(); {
		case errors.Is(err, errStop):
			stops++
		case err != nil:
			t.Fatalf("stop %d: the first process gave %v", at, err)
		}
		store.boot(0, false)
		if err := process(); err != nil {
			t.Fatalf("stop %d: the second process gave %v", at, err)
		}
		content := contents(t, store.Memory)
		for _, r := range content.Records {
			if bytes.Contains(r.Bytes, []byte("Zanzibar")) {
				t.Fatalf("stop %d: the record %v has the value", at, r.Ref)
			}
		}
		if starts := kindsOf(content.Records, KindStart); len(starts) != 1 || !bytes.Contains(starts[0].Bytes, []byte(`"value":"4"`)) {
			t.Fatalf("stop %d: the store has %d start records, or the fine is not there", at, len(starts))
		}
		if _, err := Copy(ctx, store.Memory, &Memory{}, files(c)); err != nil {
			t.Fatalf("stop %d: the copy gave %v", at, err)
		}
	}
	if stops < 20 {
		t.Errorf("the process stopped %d times", stops)
	}
}

// G-2, G-4: in a store of an earlier release, a withdrawal with no UnknownSources changes nothing, before and after the
// first pass of this release. The next event works, and the same ID works with UnknownSources.
func TestWithdrawalWithUnknownSources(t *testing.T) {
	for _, second := range []bool{false, true} {
		for _, passes := range []int{0, 1} {
			now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
			c := desk(t, store, &now)
			h := start(t, c)
			earlierPass(t, h, c, form, second)
			if passes == 1 {
				submit(t, h, book("form-2", "Maps", "4"), "queued")
				if err := h.Run(ctx); err != nil {
					t.Fatal(err)
				}
			}
			before := contents(t, store)
			status, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "member.branch"})
			if err != nil || status.Status != "refused" || status.Refusal == nil || status.Refusal.Reason != "sources-unknown" {
				t.Fatalf("the withdrawal gave %+v, %v", status, err)
			}
			if !reflect.DeepEqual(before, contents(t, store)) {
				t.Fatal("the refused withdrawal changed the store")
			}
			submit(t, h, book("form-3", "Atlas", "5"), "queued")
			if err := h.Run(ctx); err != nil {
				t.Fatal(err)
			}
			if state := storeState(t, store); !bytes.Contains(state, []byte("North")) || !bytes.Contains(state, []byte("LIB0042")) || !bytes.Contains(state, []byte("Atlas")) {
				t.Fatalf("the state after the next event is %s", state)
			}
			if _, err := h.Withdraw(ctx, Withdrawal{ID: "w1", Field: "member.branch", UnknownSources: "keep"}); err == nil {
				t.Fatal("a withdrawal with UnknownSources keep gave no error")
			}
			accepted := Withdrawal{ID: "w1", Field: "member.branch", UnknownSources: "erase"}
			if status, err := h.Withdraw(ctx, accepted); err != nil || status.Status != "queued" {
				t.Fatalf("the accepted withdrawal gave %+v, %v", status, err)
			}
			if err := h.Run(ctx); err != nil {
				t.Fatal(err)
			}
			for _, r := range contents(t, store).Records {
				if bytes.Contains(r.Bytes, []byte("North")) || bytes.Contains(r.Bytes, []byte("LIB0042")) {
					t.Errorf("the record %v has a value from the earlier release", r.Ref)
				}
			}
			// The state has no set all now, so the next withdrawal needs no UnknownSources.
			submit(t, h, book("form-4", "Birds", "6"), "queued")
			withdraw(t, h, "w2", "reservation.title", "queued")
			if err := h.Run(ctx); err != nil {
				t.Fatal(err)
			}
			if state := storeState(t, store); bytes.Contains(state, []byte("Birds")) || !bytes.Contains(state, []byte(`"field":"loan.fine","value":"6"`)) {
				t.Errorf("the state after the second withdrawal is %s", state)
			}
		}
	}
}

// G-8: a suggestion that comes after the withdrawal can name an erased list. The store does not keep its step.
func TestSuggestionAfterWithdrawal(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	const suggestion = `{"id":"%s","source":"desk-app","type":"desk-suggestion","data":{"rank":"e1-1","suggested":["renew-loan"]}}`
	submit(t, h, fmt.Sprintf(suggestion, "sug-1"), "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if event, _, _ := store.Queued(3); !bytes.Contains(event, []byte("renew-loan")) {
		t.Fatalf("the event of a suggestion for the present list is %s", event)
	}
	withdraw(t, h, "w1", "member.branch", "queued")
	submit(t, h, fmt.Sprintf(suggestion, "sug-2"), "queued") // In the queue at the withdrawal.
	if _, err := h.Step(ctx); err != nil {
		t.Fatal(err)
	}
	if event, _, _ := store.Queued(5); !bytes.Contains(event, []byte(`"suggested":[]`)) {
		t.Fatalf("the withdrawal did not change the event %s", event)
	}
	submit(t, h, fmt.Sprintf(suggestion, "sug-3"), "queued") // After the withdrawal.
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	for _, r := range contents(t, store).Records {
		if (r.Kind == KindEvent || r.Kind == KindPass) && bytes.Contains(r.Bytes, []byte(`"suggested":["renew-loan"]`)) {
			t.Errorf("the record %v has the step: %s", r.Ref, r.Bytes)
		}
	}
	if replay, err := h.Replay(ctx); err != nil || strings.Contains(string(replay.JSON()), "different") || replay.Status != "ok" {
		t.Errorf("the replay gave %s, %v", replay.JSON(), err)
	}
}

// G-8: a host that returned the role keeps no result. A different host withdraws the value, and the first host takes the
// role again.
func TestResultAfterRelease(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &faulty{Memory: &Memory{}}
	h := start(t, desk(t, store, &now))
	submit(t, h, form, "queued")
	store.fault = "result-e1-1"
	if err := h.Run(ctx); err == nil {
		t.Fatal("the write of the result gave no error")
	}
	if len(h.results) != 1 {
		t.Fatalf("the host keeps %d results", len(h.results))
	}
	if err := h.Release(ctx); err != nil || len(h.results) != 0 {
		t.Fatalf("the host keeps %d results after it returned the role, %v", len(h.results), err)
	}
	second := start(t, desk(t, store, &now))
	withdraw(t, second, "w1", "member.branch", "queued")
	if err := errors.Join(second.Run(ctx), second.Release(ctx), h.Run(ctx)); err != nil {
		t.Fatal(err)
	}
	for _, r := range contents(t, store.Memory).Records {
		if bytes.Contains(r.Bytes, []byte("North")) {
			t.Errorf("the record %v has the branch", r.Ref)
		}
	}
}

// G-11: a copy of a store after a withdrawal is complete. A lost or a changed record gives a refusal.
func TestCopyAfterWithdrawal(t *testing.T) {
	source, c, _ := memberStore(t)
	c.Store = source
	h := start(t, c)
	withdraw(t, h, "w1", "member.branch", "queued")
	submit(t, h, book("form-3", "Maps", "5"), "queued")
	if err := errors.Join(h.Run(ctx), h.Release(ctx)); err != nil {
		t.Fatal(err)
	}
	whole := contents(t, source)
	target := &Memory{}
	if out, err := Copy(ctx, source, target, files(c)); err != nil || out[KindStart] != 1 || !same(whole, contents(t, target)) {
		t.Fatalf("the copy gave %v, %v", out, err)
	}
	start := kindsOf(whole.Records, KindStart)[0]
	drop := func(gone func(Record) bool) func([]Record) []Record {
		return func(records []Record) []Record { return slices.DeleteFunc(records, gone) }
	}
	last := whole.Progress.Passes
	for name, test := range map[string]struct {
		change func([]Record) []Record
		reason string
	}{
		"no start record":    {drop(func(r Record) bool { return r.Kind == KindStart }), "source-invalid"},
		"no start key":       {drop(func(r Record) bool { return r.Kind == KindKey && r.Sequence == start.Sequence }), "replay-refused"},
		"no last pass":       {drop(func(r Record) bool { return r.Kind == KindPass && r.Sequence == last }), "source-invalid"},
		"a changed fine":     {replaceIn(KindStart, `"revision":"2"`, `"revision":"3"`), "replay-refused"},
		"a changed new fact": {replaceIn(KindEvent, "Maps", "Naps"), "replay-not-equal"},
		"a changed last event": {func(records []Record) []Record {
			for i, r := range records {
				if r.Kind == KindEvent && r.Sequence == last {
					records[i].Bytes = bytes.Replace(r.Bytes, []byte("2026-12-15"), []byte("2026-12-14"), 1)
				}
			}
			return records
		}, "replay-not-equal"},
	} {
		broken := &Memory{}
		content := contents(t, source)
		content.Records = test.change(content.Records)
		if ok, err := broken.BeginCopy(ctx, content); err != nil || !ok || broken.EndCopy(ctx) != nil {
			t.Fatal("the test did not make the store")
		}
		if _, err := Copy(ctx, broken, &Memory{}, files(c)); reason(err) != test.reason {
			t.Errorf("%s: the copy gave %v, want %s", name, err, test.reason)
		}
	}
}

func replaceIn(kind Kind, from, to string) func([]Record) []Record {
	return func(records []Record) []Record {
		for i, r := range records {
			if r.Kind == kind {
				records[i].Bytes = bytes.ReplaceAll(r.Bytes, []byte(from), []byte(to))
			}
		}
		return records
	}
}

func hash(input []byte) string { return fmt.Sprintf("c%x", sha256.Sum256(input))[:20] }

// leaky gives an application that puts a trace of the complete input of each call into its output. draw does not read
// an input.
func leaky(c Config, draw *rand.Rand) Config {
	c.Decide = func(input []byte) []byte {
		if draw.Intn(4) == 0 {
			return []byte(`{"decision":"refuse","code":"` + hash(input) + `"}`)
		}
		return []byte(`{"decision":"admit"}`)
	}
	c.DecideGroup = func(input []byte) []byte {
		var in struct{ Group []struct{ ID string } }
		_ = json.Unmarshal(input, &in)
		if draw.Intn(4) == 0 {
			return []byte(`{"decision":"refuse","failures":[{"id":"` + in.Group[0].ID + `","code":"` + hash(input) + `"}]}`)
		}
		return []byte(`{"decision":"admit"}`)
	}
	script := func(input []byte) []byte {
		status := []string{"active", "active", "completed"}[draw.Intn(3)]
		minute, _ := strconv.ParseInt(hash(input)[1:5], 16, 32)
		timers := fmt.Sprintf(`{"id":"r%d","type":"return-reminder","due":"2026-12-16T00:%02d:00Z"}`, draw.Intn(5), minute%60)
		switch draw.Intn(6) {
		case 0:
			return []byte(hash(input)) // An invalid output with a trace.
		case 1, 2:
			timers = ""
		}
		return []byte(fmt.Sprintf(`{"status":"%s","timers":[%s],"cancel":["r%d"],"notifications":[{"id":"n%d","body":{"text":"%s"}}]}`,
			status, timers, 5+draw.Intn(2), draw.Int31(), hash(input)))
	}
	for name := range c.Scripts {
		c.Scripts[name] = script
	}
	for id, calculation := range c.Calculations {
		calculation.Run = func(request []byte) (string, error) {
			n, _ := strconv.ParseInt(hash(request)[1:5], 16, 32)
			return strconv.Itoa(int(n % 100)), nil
		}
		c.Calculations[id] = calculation
	}
	return c
}

// story runs one random history. Before the withdrawal, a value of the field changed is the other value of its field.
func story(t *testing.T, seed int64, c Config, now *time.Time, fields map[string][2]string, form, withdrawn string, other bool) (*Host, int) {
	r := rand.New(rand.NewSource(seed))
	*now = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	h := start(t, leaky(c, rand.New(rand.NewSource(seed+1))))
	paths, open, at, rank := []string{}, []string{}, 5+r.Intn(12), ""
	for path := range fields {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for n := range 24 {
		if n == at {
			withdraw(t, h, "w1", withdrawn, "queued")
			other = false
		}
		state, err := h.State(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var held struct {
			Facts, Removed []struct{ Field, Revision string }
			Router         struct{ Effect string }
		}
		if err := json.Unmarshal(state, &held); err != nil {
			t.Fatal(err)
		}
		if held.Router.Effect != "" {
			rank = held.Router.Effect // The application can use it after the withdrawal.
		}
		revision := map[string]string{}
		for _, f := range append(held.Facts, held.Removed...) {
			revision[f.Field] = f.Revision
		}
		offer := func(path string) string {
			i := r.Intn(2)
			if other && path == withdrawn {
				i = 1 - i
			}
			return fields[path][i]
		}
		r.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
		id, typ, data := fmt.Sprintf("f-%d", n), form, ""
		switch draw := r.Intn(8); {
		case draw == 0 && form == "family-form":
			typ, data = "desk-action", `{"step":"`+[]string{"renew-loan", "reserve-book", "collect-book"}[r.Intn(3)]+`","actor":"m1","tenant":"desk-1"}`
		case draw == 1 && form == "family-form" && rank != "":
			typ, data = "desk-suggestion", `{"rank":"`+rank+`","suggested":["renew-loan"]}`
		case draw < 5:
			proposals, confirms := []string{}, []string{}
			for i, path := range paths[:1+r.Intn(2)] {
				source := []string{"user", "user", "model"}[r.Intn(3)]
				proposals = append(proposals, fmt.Sprintf(`{"id":"p%d","field":"%s","value":"%s","source":"%s"}`, i, path, offer(path), source))
				if source == "model" {
					open = append(open, fmt.Sprintf(`{"event":"%s","proposal":"p%d"}`, id, i))
				}
			}
			if len(open) > 1 && r.Intn(2) == 0 {
				confirms, open = append(confirms, open[0]), open[1:]
			}
			data = `{"proposals":[` + strings.Join(proposals, ",") + `],"confirms":[` + strings.Join(confirms, ",") + `]}`
		default:
			group := []string{}
			for i, path := range paths[:1+r.Intn(2)] {
				change := `"value":"` + offer(path) + `"`
				if r.Intn(3) == 0 {
					change = `"remove":"yes"`
				}
				group = append(group, fmt.Sprintf(`{"id":"p%d","field":"%s","source":"user","expected_revision":"%s",%s}`, i, path, cmp0(revision[path]), change))
			}
			data = `{"group":[` + strings.Join(group, ",") + `],"checks":[]}`
		}
		submit(t, h, `{"id":"`+id+`","source":"app","type":"`+typ+`","data":`+data+`}`, "queued")
		if r.Intn(6) == 0 {
			*now = now.Add(24 * time.Hour) // Each timer that is set is due.
			if _, err := h.Tick(ctx); err != nil {
				t.Fatal(err)
			}
		}
		for range r.Intn(4) {
			if _, err := h.Step(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	return h, at
}

func cmp0(revision string) string {
	if revision == "" {
		return "0"
	}
	return revision
}

// G-1, G-5 to G-8: two histories have a different value in one field, and the application puts a trace of each input into
// its outputs. After the withdrawal of that field, each record of the two stores is the same, apart from the keys and the
// tags. Thus no record has a value of the field or something made from it.
func TestWithdrawalLeavesNoTrace(t *testing.T) {
	var now time.Time
	tags, dependent, kept := regexp.MustCompile(`hmac-sha256:[0-9a-f]{64}`), 0, 0
	calls := 0
	for name, test := range map[string]struct {
		config func(Store) Config
		fields map[string][2]string
		form   string
	}{
		"shop": {func(s Store) Config { return shop(t, s, &calls) }, map[string][2]string{"parcel.weight": {"1", "2"}, "parcel.zone": {"1", "2"}, "parcel.note": {"a", "b"}}, "order-form"},
		"desk": {func(s Store) Config { return family(t, s) }, map[string][2]string{"member.branch": {"North", "South"}, "loan.fine": {"1", "2"}, "membership.persons": {"1", "2"}, "reservation.title": {"a", "b"}}, "family-form"},
	} {
		for seed := range int64(20) {
			for field := range test.fields {
				var stores [2]Contents
				for i := range stores {
					store := &Memory{}
					c := test.config(store)
					c.Clock = func() time.Time { return now }
					h, _ := story(t, seed, c, &now, test.fields, test.form, field, i == 1)
					replay, err := h.Replay(ctx)
					if err != nil || replay.Status != "ok" || strings.Contains(string(replay.JSON()), "different") || strings.Contains(string(replay.JSON()), "unavailable") {
						t.Fatalf("%s, seed %d, %s: the replay gave %s, %v", name, seed, field, replay.JSON(), err)
					}
					if h.Release(ctx) != nil {
						t.Fatal("the host did not return the role")
					}
					if _, err := Copy(ctx, store, &Memory{}, files(c)); err != nil {
						t.Fatalf("%s, seed %d, %s: the copy gave %v", name, seed, field, err)
					}
					stores[i] = contents(t, store)
				}
				a, b := stores[0].Records, stores[1].Records
				if len(a) != len(b) {
					t.Fatalf("%s, seed %d, %s: the stores have %d and %d records", name, seed, field, len(a), len(b))
				}
				for i := range a {
					x, y := tags.ReplaceAll(a[i].Bytes, nil), tags.ReplaceAll(b[i].Bytes, nil)
					if a[i].Ref != b[i].Ref || (a[i].Kind != KindKey && !bytes.Equal(x, y)) {
						t.Fatalf("%s, seed %d, %s: the record %v is\n%s\nand %v is\n%s", name, seed, field, a[i].Ref, x, b[i].Ref, y)
					}
				}
				kept += len(kindsOf(a, KindPass))
				dependent += stores[0].Progress.Passes - len(kindsOf(a, KindPass))
			}
		}
	}
	if dependent < 500 || kept < 500 {
		t.Errorf("the withdrawals erased %d passes and kept %d passes", dependent, kept)
	}
}

// G-7, G-10: each second pass of a long history has the withdrawn field, so the start record has 1,500 parts.
func TestWithdrawalOfManyPasses(t *testing.T) {
	store, calls := &Memory{}, 0
	h := start(t, shop(t, store, &calls))
	for i := range 3000 {
		field, value := "parcel.sent", "yes"
		if i%2 == 1 {
			field, value = "parcel.note", "a"
		}
		submit(t, h, fmt.Sprintf(`{"id":"f-%d","source":"app","type":"order-form","data":{"proposals":[{"id":"p1","field":"%s","value":"%s","source":"model"}],"confirms":[]}}`, i, field, value), "queued")
	}
	withdraw(t, h, "w1", "parcel.note", "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"erased"`) != 1500 || strings.Count(string(replay.JSON()), `"result":"state-erased"`) != 1499 {
		t.Errorf("the replay gave %d bytes, %v", len(replay.JSON()), err)
	}
}
