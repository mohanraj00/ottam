// Command library-desk runs four passes of the loop of ottam for one user of a library desk, with the
// router of vazhi. Then it replays each pass. It calls no model, and it opens no network connection.
//
// The files of the application are in this folder: the declaration, the vazhi graph file, the vazhi
// table file and the activation record. Each name and each number is synthetic.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mohanraj00/ottam/host"
)

var (
	//go:embed declaration.json
	declaration []byte
	//go:embed graph.json
	graph []byte
	//go:embed table.json
	table []byte
	//go:embed activation.json
	activation []byte
)

// The three events that the application sends. The host adds the time and the sequence (P-2).
const (
	// A submission with two facts. The two facts meet the need member-known.
	form = `{"id": "form-1", "source": "desk-app", "type": "member-form", "data": {"proposals": [
		{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"},
		{"id": "p2", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}}`
	// An action for a step that is possible.
	renew = `{"id": "act-3", "source": "desk-app", "type": "desk-action", "data": {"step": "renew-loan", "actor": "m1", "tenant": "desk-1"}}`
	// An action for a step that is not possible: the outcome book-reserved is not met.
	collect = `{"id": "act-4", "source": "desk-app", "type": "desk-action", "data": {"step": "collect-book", "actor": "m1", "tenant": "desk-1"}}`
)

// The application decides each admission and each actor (A-8, U-3). This desk admits each value that
// passed the checks of the gate, and it allows each actor.
func decide([]byte) []byte    { return []byte(`{"decision": "admit"}`) }
func authorize([]byte) []byte { return []byte(`{"decision": "allow"}`) }

// script is the script of each task (T-6). The task stays active, and it asks for no timer and no notification.
func script([]byte) []byte {
	return []byte(`{"status": "active", "timers": [], "cancel": [], "notifications": []}`)
}

// record has the members of a pass record that the example prints (L-1).
type record struct {
	Event     struct{ ID, Type string }
	Admission []struct{ Field, Result, Revision, Code string }
	Action    *struct {
		Step, Result, Instance, Code string
		Vazhi                        struct{ Reason string }
	}
	Ranked *struct {
		List    []struct{ Step, Score string }
		Limited []struct{ Step string }
	}
	Effects []struct{ ID, Kind string }
	Tasks   []struct{ ID, Task, Status string }
	Needs   []string
}

func list(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

func run(ctx context.Context, out io.Writer) error {
	// The clock of the example gives a fixed time and adds one second for each read. Thus each run has
	// the same events. An application gives the host a real clock.
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	store := &host.Memory{}
	h, err := host.Start(ctx, host.Config{
		Activation: activation, Declaration: declaration, Graph: graph, Table: table,
		Decide: decide, Authorize: authorize,
		Scripts: map[string]host.Call{"renew": script, "reserve": script, "collect": script},
		Store:   store,
		Clock: func() time.Time {
			now = now.Add(time.Second)
			return now
		},
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Library desk: four passes of the loop, then the replay of each pass.")
	fmt.Fprintln(out, "\nStart: ok, version 1 of the declaration")
	// The first Run does two passes: the submission, and the result of its rank effect.
	for _, event := range []string{form, renew, collect} {
		status, err := h.Submit(ctx, []byte(event))
		if err != nil {
			return err
		}
		if status.Status != "queued" {
			return errors.New("an event did not go into the queue: " + status.Status)
		}
		if err := h.Run(ctx); err != nil {
			return err
		}
	}
	passes, err := host.Passes(ctx, store)
	if err != nil {
		return err
	}
	for i, pass := range passes {
		var r record
		if err := json.Unmarshal(pass.Record, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "\nPass %d: the event %s of the type %s\n", i+1, r.Event.ID, r.Event.Type)
		for _, entry := range r.Admission {
			fmt.Fprintf(out, "  admission: %s, %s, revision %s\n", entry.Field, entry.Result, entry.Revision)
		}
		if r.Ranked != nil {
			var ranked, limited []string
			for _, entry := range r.Ranked.List {
				ranked = append(ranked, entry.Step+" (score "+entry.Score+")")
			}
			for _, entry := range r.Ranked.Limited {
				limited = append(limited, entry.Step)
			}
			fmt.Fprintf(out, "  ranked list: %s\n  list after the list limit: %s\n", list(ranked), list(limited))
		}
		if a := r.Action; a != nil && a.Result == "accepted" {
			fmt.Fprintf(out, "  action: %s, accepted, task instance %s\n", a.Step, a.Instance)
		} else if a != nil {
			fmt.Fprintf(out, "  action: %s, refused, code %s, vazhi reason %s\n", a.Step, a.Code, a.Vazhi.Reason)
		}
		var effects, tasks []string
		for _, effect := range r.Effects {
			effects = append(effects, effect.ID+" ("+effect.Kind+")")
		}
		for _, task := range r.Tasks {
			tasks = append(tasks, task.ID+" (task "+task.Task+", "+task.Status+")")
		}
		fmt.Fprintf(out, "  needs met: %s\n  effects: %s\n  task instances: %s\n", list(r.Needs), list(effects), list(tasks))
	}
	// The replay reads only the store and the three files. It calls no application (Y-1).
	replay, err := h.Replay(ctx)
	if err != nil {
		return err
	}
	var result struct {
		Passes []struct{ Sequence, Result string }
	}
	if err := json.Unmarshal(replay.JSON(), &result); err != nil {
		return err
	}
	fmt.Fprintln(out, "\nReplay")
	equal := len(result.Passes) == len(passes)
	for _, pass := range result.Passes {
		fmt.Fprintf(out, "  pass %s: %s\n", pass.Sequence, pass.Result)
		equal = equal && pass.Result == "equal"
	}
	if !equal {
		return errors.New("the replay of a pass is not equal")
	}
	return nil
}

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "library-desk:", err)
		os.Exit(1)
	}
}
