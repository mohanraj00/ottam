package host

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// family gives the library desk with the membership type. The desk admits a group only if the facts after it
// agree: a membership of the type single has one person.
func family(t testing.TB, store Store) Config {
	declaration := fixture(t, "desk-family.declaration.json")
	return Config{
		Activation:  activation("1", declaration),
		Declaration: declaration, Graph: fixture(t, "desk.graph.json"), Table: fixture(t, "desk.table.json"),
		Decide: func([]byte) []byte { return []byte(`{"decision": "admit"}`) },
		DecideGroup: func(input []byte) []byte {
			var in struct {
				Group []struct{ ID, Field string }
				Facts []struct{ Field, Value string }
			}
			if json.Unmarshal(input, &in) != nil {
				return nil
			}
			facts := map[string]string{}
			for _, f := range in.Facts {
				facts[f.Field] = f.Value
			}
			if facts["membership.kind"] != "single" || facts["membership.persons"] == "1" {
				return []byte(`{"decision": "admit"}`)
			}
			failures := []string{}
			for _, c := range in.Group {
				if c.Field == "membership.persons" || c.Field == "membership.kind" {
					failures = append(failures, fmt.Sprintf(`{"id": "%s", "code": "one-person"}`, c.ID))
				}
			}
			return []byte(`{"decision": "refuse", "failures": [` + strings.Join(failures, ", ") + `]}`)
		},
		Scripts: map[string]Call{"renew": func([]byte) []byte { return []byte(active) }, "reserve": func([]byte) []byte { return []byte(active) },
			"collect": func([]byte) []byte { return []byte(active) }},
		Store: store,
		Clock: func() time.Time { return time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC) },
	}
}

// edit gives a submission with a group. Each change has the text "field expected-revision value", and
// the value "-" removes the fact.
func edit(id string, changes ...string) string {
	group := []string{}
	for i, change := range changes {
		part := strings.SplitN(change, " ", 3)
		if part[2] == "-" { // The change removes the fact.
			group = append(group, fmt.Sprintf(`{"id": "p%d", "field": "membership.%s", "source": "user", "expected_revision": "%s", "remove": "yes"}`, i+1, part[0], part[1]))
			continue
		}
		group = append(group, fmt.Sprintf(`{"id": "p%d", "field": "membership.%s", "source": "user", "expected_revision": "%s", "value": "%s"}`, i+1, part[0], part[1], part[2]))
	}
	return `{"id": "` + id + `", "source": "desk-app", "type": "member-form", "data": {"group": [` + strings.Join(group, ", ") + `], "checks": []}}`
}

// The person changes the type of the membership and the number of the persons, and removes the name of the
// second person, in one edit. A second page
// sends an edit from the earlier revision.
func Example_group() {
	t, store := &testing.T{}, &Memory{}
	h, err := Start(ctx, family(t, store))
	if err != nil {
		fmt.Println(err)
		return
	}
	// The two pages send their edits before the first pass, so the queue has both.
	for _, event := range []string{
		edit("form-1", "kind 0 family", "persons 0 2", "second_name 0 Ana"),
		edit("form-2", "kind 1 single"),
		edit("form-3", "kind 1 single", "persons 1 1", "second_name 1 -"),
		edit("form-4", "kind 1 family", "persons 1 3"),
	} {
		if _, err := h.Submit(ctx, []byte(event)); err != nil {
			fmt.Println(err)
			return
		}
	}
	if err := h.Run(ctx); err != nil {
		fmt.Println(err)
		return
	}
	passes, _ := store.Passes()
	for _, pass := range passes[:4] {
		var record struct {
			Admission []struct{ Field, Result, Revision, Code string }
		}
		if err := json.Unmarshal(pass.Record, &record); err != nil {
			fmt.Println(err)
			return
		}
		entries := []string{}
		for _, entry := range record.Admission {
			entries = append(entries, strings.TrimPrefix(entry.Field, "membership.")+" "+entry.Result+" "+entry.Revision+entry.Code)
		}
		fmt.Println(strings.Join(entries, ", "))
	}
	replay, err := h.Replay(ctx)
	fmt.Println(strings.Count(string(replay.JSON()), `"result":"equal"`), "of", len(passes), "passes equal,", err)
	// Output:
	// kind admitted 1, persons admitted 1, second_name admitted 1
	// kind refused refused-by-application
	// kind admitted 2, persons admitted 2, second_name admitted 2
	// kind refused stale-edit, persons refused stale-edit
	// 6 of 6 passes equal, <nil>
}

// A-18: with no call for a group, the gate refuses the group. It does not use Decide.
func TestGroupWithNoCall(t *testing.T) {
	store := &Memory{}
	c := family(t, store)
	c.DecideGroup = nil
	h := start(t, c)
	submit(t, h, edit("form-1", "kind 0 family"), "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	passes, _ := store.Passes()
	if !strings.Contains(string(passes[0].Record), `"code":"invalid-decision-output"`) || strings.Contains(string(storeState(t, store)), "family") {
		t.Errorf("the record is %s", passes[0].Record)
	}
}
