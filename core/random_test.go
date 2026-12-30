package core_test

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/mohanraj00/ottam/core"
	vazhi "github.com/mohanraj00/vazhi/core"
)

// randomApp refuses a group or gives no output for some calls.
type randomApp struct {
	desk
	r *rand.Rand
}

func (a *randomApp) DecideGroup(input []byte) []byte {
	var in struct{ Group []struct{ ID string } }
	_ = json.Unmarshal(input, &in)
	switch a.r.Intn(6) {
	case 0:
		return []byte(`{"decision":"refuse","failures":[{"id":"` + in.Group[0].ID + `","code":"no"}]}`)
	case 1:
		return nil
	}
	return []byte(`{"decision":"admit"}`)
}

// A-17 to A-21 with random events: groups, removals, submissions of the other form, confirmations, results,
// calculations and changes of the declaration. No revision comes back, pass-2 reads each state that it wrote,
// and the replay of each pass gives equal.
func TestRandomGroups(t *testing.T) {
	graph, table := fixture(t, "shop.graph.json"), fixture(t, "shop.table.json")
	declarations := [][]byte{fixture(t, "shop.declaration.json"), fixture(t, "shop-2.declaration.json")}
	for seed := int64(0); seed < 300; seed++ {
		r := rand.New(rand.NewSource(seed))
		app := &randomApp{r: r}
		state, active := []byte(firstState), 0
		var events, records, keys [][]byte
		var results, open []string
		last := map[string]int{}
		for sequence := 1; sequence <= 40; sequence++ {
			var s struct {
				Facts, Removed []struct{ Field, Revision string }
			}
			if err := json.Unmarshal(state, &s); err != nil {
				t.Fatal(err)
			}
			now := map[string]string{}
			for _, f := range append(s.Facts, s.Removed...) {
				now[f.Field] = f.Revision
			}
			if r.Intn(8) == 0 {
				active = 1 - active
			}
			id, source, typ, data := fmt.Sprintf("f-%d", sequence), "shop-app", "order-form", ""
			field := func(name string) (string, string) {
				revision := now["parcel."+name]
				if revision == "" {
					revision = "0"
				}
				if r.Intn(8) == 0 {
					revision = "1"
				}
				return "parcel." + name, revision
			}
			value := map[string][]string{"weight": {"1", "2", "99"}, "zone": {"1", "2", "44"}, "note": {"a", "b", ""}, "sent": {"yes"}}
			names := []string{"weight", "zone", "note", "sent"}
			r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
			switch {
			case len(results) > 0 && r.Intn(2) == 0:
				at := r.Intn(len(results))
				part := strings.SplitN(results[at], " ", 2)
				results = append(results[:at:at], results[at+1:]...)
				id, source, typ = "result-"+part[0], "host", "effect-result"
				data = `{"effect":"` + part[0] + `","result":` + part[1] + `}`
			case r.Intn(3) == 0:
				confirms := []string{}
				if len(open) > 0 {
					confirms = append(confirms, open[len(open)-1])
				}
				data = fmt.Sprintf(`{"proposals":[{"id":"p1","field":"parcel.%s","value":"%s","source":"user"},{"id":"p2","field":"parcel.zone","value":"%d","source":"model"}],"confirms":[%s]}`,
					map[bool]string{true: "note", false: "weight"}[r.Intn(2) == 0], []string{"1", "2"}[r.Intn(2)], 1+r.Intn(9), strings.Join(confirms, ","))
				open = append(open, `{"event":"`+id+`","proposal":"p2"}`)
			default:
				group := []string{}
				for i, name := range names[:1+r.Intn(3)] {
					path, revision := field(name)
					change := `"value":"` + value[name][r.Intn(len(value[name]))] + `"`
					if r.Intn(3) == 0 {
						change = `"remove":"yes"`
					}
					group = append(group, fmt.Sprintf(`{"id":"p%d","field":"%s","source":"user","expected_revision":"%s",%s}`, i, path, revision, change))
				}
				path, revision := field(names[3])
				data = fmt.Sprintf(`{"group":[%s],"checks":[{"field":"%s","expected_revision":"%s"}]}`, strings.Join(group, ","), path, revision)
			}
			event := []byte(fmt.Sprintf(`{"id":"%s","source":"%s","type":"%s","time":"2026-12-15T09:00:00Z","sequence":"%d","data":%s}`, id, source, typ, sequence, data))
			key := make([]byte, 32)
			r.Read(key)
			out := core.Pass2(declarations[active], graph, table, state, event, app, key)
			if out.Status != "ok" {
				t.Fatalf("seed %d, pass %d: %s for %s", seed, sequence, out.JSON(), event)
			}
			for _, e := range out.Effects {
				var made struct {
					ID, Kind string
					Request  struct {
						Request     json.RawMessage
						Calculation string
					}
				}
				if err := json.Unmarshal(e, &made); err != nil {
					t.Fatal(err)
				}
				result := `{"value":"1"}`
				if made.Kind == "rank" {
					result = string(vazhi.Rank(graph, table, made.Request.Request).JSON())
				} else if made.Request.Calculation == "delivery-days" {
					result = `{"value":"1 day"}`
				}
				results = append(results, made.ID+" "+result)
			}
			state = []byte(strings.ReplaceAll(string(out.State), `"state":"pending"`, `"state":"sent"`))
			s.Facts, s.Removed = nil, nil
			if err := json.Unmarshal(state, &s); err != nil {
				t.Fatal(err)
			}
			for _, f := range append(s.Facts, s.Removed...) {
				var n int
				_, _ = fmt.Sscan(f.Revision, &n)
				if n < last[f.Field] {
					t.Fatalf("seed %d, pass %d: the revision of %s went from %d to %d", seed, sequence, f.Field, last[f.Field], n)
				}
				last[f.Field] = n
			}
			events, records, keys = append(events, event), append(records, out.Record), append(keys, key)
		}
		replay := core.Replay2([][]byte{declarations[0], declarations[1], graph, table}, events, records, []byte("0"), keys)
		if n := strings.Count(string(replay.JSON()), `"result":"equal"`); n != len(events) {
			t.Fatalf("seed %d: %d of %d passes are equal: %s", seed, n, len(events), replay.JSON())
		}
	}
}
