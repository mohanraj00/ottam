package core_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mohanraj00/ottam/core"
	vazhi "github.com/mohanraj00/vazhi/core"
)

// leakyApp puts a trace of the complete input of each call into its output: into the code of a refusal and into the
// status, the timers and the notifications of a script. draw does not read the input.
type leakyApp struct {
	desk
	draw *rand.Rand
}

func trace(input []byte) string { return fmt.Sprintf("c%x", sha256.Sum256(input))[:20] }

func (a *leakyApp) Decide(input []byte) []byte {
	if a.draw.Intn(4) == 0 {
		return []byte(`{"decision":"refuse","code":"` + trace(input) + `"}`)
	}
	return []byte(`{"decision":"admit"}`)
}

func (a *leakyApp) DecideGroup(input []byte) []byte {
	var in struct{ Group []struct{ ID string } }
	_ = json.Unmarshal(input, &in)
	if a.draw.Intn(4) == 0 {
		return []byte(`{"decision":"refuse","failures":[{"id":"` + in.Group[0].ID + `","code":"` + trace(input) + `"}]}`)
	}
	return []byte(`{"decision":"admit"}`)
}

// The names of the timers and of the notifications do not depend on the input. Their content does.
func (a *leakyApp) Script(_ string, input []byte) []byte {
	status := []string{"active", "active", "completed"}[a.draw.Intn(3)]
	minute, _ := strconv.ParseInt(trace(input)[1:5], 16, 32)
	timers := fmt.Sprintf(`{"id":"r%d","type":"return-reminder","due":"2027-01-01T%02d:%02d:00Z"}`, a.draw.Intn(3), minute%24, minute%60)
	if a.draw.Intn(6) == 0 {
		return []byte(trace(input)) // An invalid output with a trace.
	}
	if a.draw.Intn(2) == 0 {
		timers = ""
	}
	return []byte(fmt.Sprintf(`{"status":"%s","timers":[%s],"cancel":["r%d"],"notifications":[{"id":"n%d","body":{"text":"%s"}}]}`,
		status, timers, 3+a.draw.Intn(2), a.draw.Int31(), trace(input)))
}

// swapped gives a value of the first run or, in the second run, the other value of its field. The two runs then have
// the same equal values, so they have the same revisions.
func swapped(field, value, changed string) string {
	if other := map[string]string{"1": "2", "2": "1", "a": "b", "b": "a", "North": "South", "South": "North", "yes": "no", "no": "yes"}[value]; field == changed && other != "" {
		return other
	}
	return value
}

// otherDecision gives a version of the declaration whose calculation does not read the branch. A history activates it after
// the pass 15, so the old decision has a source that the new calculation does not have (Q-16).
func otherDecision(declaration []byte) []byte {
	return bytes.Replace(declaration, []byte(`"fields": [
        "member.branch",
        "member.card_number"
      ],
      "result"`), []byte(`"fields": [
        "member.card_number"
      ],
      "result"`), 1)
}

// history does the passes of one random history. In the fields of changed, it offers the other value. The desk with a decision has
// no action, because vazhi accepts an action or not by the decision, and the two histories would have different items.
func history(t *testing.T, seed int64, fields map[string][]string, declaration, graph, table []byte, changed string) (states, records [][]byte) {
	r := rand.New(rand.NewSource(seed))
	app := &leakyApp{draw: rand.New(rand.NewSource(seed + 1))}
	paths := []string{}
	for path := range fields {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	state, results, open := []byte(firstState), []string{}, []string{}
	var held struct {
		Facts, Removed []struct{ Field, Revision string }
		Timers         []struct{ ID, Set string }
		Router         struct{ Effect string }
	}
	form := map[bool]string{true: "family-form", false: "order-form"}[fields["member.branch"] != nil]
	if bytes.Contains(declaration, []byte(`"member-form"`)) {
		form = "member-form"
	}
	for sequence := 1; sequence <= 30; sequence++ {
		if sequence == 16 {
			declaration = otherDecision(declaration)
		}
		held.Facts, held.Removed, held.Timers = nil, nil, nil
		if err := json.Unmarshal(state, &held); err != nil {
			t.Fatal(err)
		}
		revision := map[string]string{}
		for _, f := range append(held.Facts, held.Removed...) {
			revision[f.Field] = f.Revision
		}
		r.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
		offer := func(path string) string { return swapped(path, fields[path][r.Intn(len(fields[path]))], changed) }
		id, source, typ, data := fmt.Sprintf("f-%d", sequence), "app", "", ""
		switch draw := r.Intn(8); {
		case len(results) > 0 && draw < 3:
			part := strings.SplitN(results[0], " ", 2)
			results = results[1:]
			id, source, typ, data = "result-"+part[0], "host", "effect-result", `{"effect":"`+part[0]+`","result":`+part[1]+`}`
		case len(held.Timers) > 0 && draw == 3:
			due := held.Timers[r.Intn(len(held.Timers))]
			id, source, typ, data = "timer-"+due.ID+"-"+due.Set, "host", "return-reminder", `{"timer":"`+due.ID+`","set":"`+due.Set+`"}`
		case draw == 4 && form == "family-form":
			typ, data = "desk-action", `{"step":"`+[]string{"renew-loan", "reserve-book", "collect-book"}[r.Intn(3)]+`","actor":"m1","tenant":"desk-1"}`
		case draw < 6:
			typ = form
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
			typ = form
			group := []string{}
			for i, path := range paths[:1+r.Intn(2)] {
				change := `"value":"` + offer(path) + `"`
				if r.Intn(3) == 0 {
					change = `"remove":"yes"`
				}
				if revision[path] == "" {
					revision[path] = "0"
				}
				group = append(group, fmt.Sprintf(`{"id":"p%d","field":"%s","source":"user","expected_revision":"%s",%s}`, i, path, revision[path], change))
			}
			data = `{"group":[` + strings.Join(group, ",") + `],"checks":[]}`
		}
		event := []byte(fmt.Sprintf(`{"id":"%s","source":"%s","type":"%s","time":"2026-12-15T09:00:00Z","sequence":"%d","data":%s}`, id, source, typ, sequence, data))
		out := core.Pass3(declaration, graph, table, state, event, app, make([]byte, 32))
		if out.Status != "ok" {
			t.Fatalf("seed %d, pass %d: %s for %s", seed, sequence, out.JSON(), event)
		}
		for _, e := range out.Effects {
			var made struct {
				ID, Kind string
				Request  struct {
					Calculation string
					Request     json.RawMessage
				}
			}
			if err := json.Unmarshal(e, &made); err != nil {
				t.Fatal(err)
			}
			result := `{"delivery":"delivered"}`
			switch made.Kind {
			case "rank":
				result = string(vazhi.Rank(graph, table, made.Request.Request).JSON())
			case "calculate":
				n, _ := strconv.ParseInt(trace(e)[1:5], 16, 32)
				result = fmt.Sprintf(`{"value":"%d"}`, n%100)
				if made.Request.Calculation == "membership" {
					result = `{"value":"` + []string{"met", "met", "not-met"}[n%3] + `"}`
				}
			}
			results = append(results, made.ID+" "+result)
		}
		state = []byte(strings.ReplaceAll(string(out.State), `"state":"pending"`, `"state":"sent"`))
		states, records = append(states, state), append(records, out.Record)
	}
	return states, records
}

// has tells if a set of a state has the field (V-3).
func has(table []any, set, field string) bool {
	if set == "all" {
		return true
	}
	at := slices.Index(table, any(field))
	if at < 0 {
		return false
	}
	digit, _ := strconv.ParseUint(set[at/4:at/4+1], 16, 8)
	return digit&(8>>(at%4)) != 0
}

// V-5 to V-9: two histories have a different value in one field only, and the application puts a trace of each input
// into its outputs. An item with no such source, and a record with no such field in from, must be equal in the two
// histories. The sets do not depend on the values, so they are also equal.
func TestSourcesShowEachValue(t *testing.T) {
	for name, fields := range map[string]map[string][]string{
		"shop": {"parcel.weight": {"1", "2", "99999"}, "parcel.zone": {"1", "2"}, "parcel.note": {"a", "b"}},
		"desk-family": {"member.branch": {"North", "South"}, "member.card_number": {"LIB0042", "LIB0043"}, "loan.fine": {"1", "2"},
			"membership.persons": {"1", "2"}, "reservation.title": {"a", "b"}},
		"desk-3-decided": {"member.branch": {"North", "South"}, "member.card_number": {"LIB0042", "LIB0043"}, "loan.fine": {"1", "2"},
			"reservation.title": {"a", "b"}},
	} {
		files := strings.SplitN(name, "-", 2)[0]
		declaration, graph, table := fixture(t, name+".declaration.json"), fixture(t, files+".graph.json"), fixture(t, files+".table.json")
		independent, dependent := 0, 0
		for seed := range int64(60) {
			states, records := history(t, seed, fields, declaration, graph, table, "")
			for changed := range fields {
				if changed == "member.card_number" {
					continue // Its two values have no other value in swapped.
				}
				otherStates, otherRecords := history(t, seed, fields, declaration, graph, table, changed)
				for i := range states {
					var a, b map[string]any
					if json.Unmarshal(states[i], &a) != nil || json.Unmarshal(otherStates[i], &b) != nil {
						t.Fatal("a state is not JSON")
					}
					sources := a["sources"].(map[string]any)
					if !reflect.DeepEqual(sources, b["sources"]) {
						t.Fatalf("%s, seed %d, pass %d: the sources depend on the value of %s", name, seed, i+1, changed)
					}
					paths := sources["fields"].([]any)
					check := func(what string, set any, x, y any) {
						if has(paths, set.(string), changed) {
							dependent++
						} else if independent++; !reflect.DeepEqual(x, y) {
							t.Fatalf("%s, seed %d, pass %d: %s does not have the source %s, and it is %v and %v", name, seed, i+1, what, changed, x, y)
						}
					}
					for _, list := range []string{"facts", "proposals", "tasks", "timers", "notifications", "effects", "removed"} {
						sets, _ := sources[list].([]any)
						for at, set := range sets {
							check(list, set, a[list].([]any)[at], b[list].([]any)[at])
						}
					}
					entries, _ := sources["calculations"].([]any)
					for at, entry := range entries {
						x, y := a["calculations"].([]any)[at].(map[string]any), b["calculations"].([]any)[at].(map[string]any)
						for m, set := range entry.(map[string]any)["marks"].([]any) {
							check("a mark", set, x["marks"].([]any)[m], y["marks"].([]any)[m])
						}
						delete(x, "marks")
						delete(y, "marks")
						check("a result", entry.(map[string]any)["result"], x, y)
					}
					if set, ok := sources["router"]; ok {
						check("router", set, a["router"], b["router"])
					}
					var record, other map[string]any
					if json.Unmarshal(records[i], &record) != nil || json.Unmarshal(otherRecords[i], &other) != nil {
						t.Fatal("a record is not JSON")
					}
					if from, ok := record["from"].([]any); ok && !slices.Contains(from, any(changed)) {
						independent++
						if !reflect.DeepEqual(record, other) {
							t.Fatalf("%s, seed %d, pass %d: from does not have %s, and the records are\n%s\n%s", name, seed, i+1, changed, records[i], otherRecords[i])
						}
					}
				}
			}
		}
		if independent < 1000 || dependent < 1000 {
			t.Errorf("%s: the test compared %d independent items and found %d dependent items", name, independent, dependent)
		}
	}
}

// The memory of a pass grows with the number of the unknown fields of a submission, and not with its square: four times
// the fields need less than five times the memory. With one set of all fields for each field, it was seven times.
func TestManyUnknownFields(t *testing.T) {
	declaration, graph, table := fixture(t, "desk.declaration.json"), fixture(t, "desk.graph.json"), fixture(t, "desk.table.json")
	used := func(fields int) uint64 {
		proposals := []string{}
		for i := range fields {
			proposals = append(proposals, fmt.Sprintf(`{"id":"p%d","field":"x.f%d","value":"","source":"user"}`, i, i))
		}
		event := []byte(`{"id":"form-1","source":"app","type":"member-form","time":"2026-12-15T09:00:00Z","sequence":"1","data":{"proposals":[` +
			strings.Join(proposals, ",") + `],"confirms":[]}}`)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if out := core.Pass3(declaration, graph, table, []byte(firstState), event, &desk{}, make([]byte, 32)); out.Status != "ok" {
			t.Fatal(string(out.JSON()))
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	if few, many := used(4000), used(16000); many > 5*few {
		t.Errorf("4000 fields used %d bytes, and 16000 fields used %d bytes", few, many)
	}
}
