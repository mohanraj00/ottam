// Command confirm shows the proof of an outcome at a library desk. A statement of the member does not complete a renewal or a
// collection: only the answer of a service does. The two services are synthetic and operate in this process. The program calls
// no model, and it opens no network connection.
//
// Run it in the folder of the library desk, because it reads the graph file and the table file from there.
package main

import (
	"context"
	"crypto/sha256"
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

//go:embed declaration.json
var declaration []byte

func admit([]byte) []byte { return []byte(`{"decision": "admit"}`) }
func allow([]byte) []byte { return []byte(`{"decision": "allow"}`) }

// script is the script of each task (T-6). The task ends with the result of the service, so the member can do the step again.
func script(input []byte) []byte {
	status := "active"
	var in struct{ Event struct{ Type string } }
	if json.Unmarshal(input, &in) == nil && in.Event.Type == "effect-result" {
		status = "completed"
	}
	return fmt.Appendf(nil, `{"status": "%s", "timers": [], "cancel": [], "notifications": []}`, status)
}

// library is the service of the renewals and of the collections. For one key it does the work one time, and it gives the same
// reference to each later request with that key (Q-8).
type library struct {
	done     map[string]string
	requests int
	lose     bool // The next answer does not arrive.
}

func (l *library) serve(request []byte) (host.Answer, error) {
	l.requests++
	var in struct{ Key string }
	if err := json.Unmarshal(request, &in); err != nil {
		return host.Answer{}, err
	}
	if l.done[in.Key] == "" {
		l.done[in.Key] = fmt.Sprintf("r-%d", 204+len(l.done))
	}
	if l.lose {
		l.lose = false
		return host.Answer{}, errors.New("the answer is lost")
	}
	return host.Answer{Status: "confirmed", Key: in.Key, Reference: l.done[in.Key]}, nil
}

// desk is the application: one user and the output of the page.
type desk struct {
	h     *host.Host
	store *host.Memory
	out   io.Writer
}

// send puts an event in the queue and does each pass that waits.
func (d desk) send(ctx context.Context, id, kind, data string) error {
	status, err := d.h.Submit(ctx, fmt.Appendf(nil, `{"id": "%s", "source": "desk-app", "type": "%s", "data": %s}`, id, kind, data))
	if err != nil {
		return err
	}
	if status.Status != "queued" {
		return errors.New("an event did not go into the queue: " + status.Status)
	}
	return d.h.Run(ctx)
}

// proof is the status of an outcome in the pass record (Q-11).
type proof struct{ Outcome, Status, Key, Reference string }

// proofs gives each proof of the last pass and the number of the passes.
func (d desk) proofs(ctx context.Context) ([]proof, int, error) {
	passes, err := host.Passes(ctx, d.store)
	if err != nil {
		return nil, 0, err
	}
	var record struct{ Proofs []proof }
	err = json.Unmarshal(passes[len(passes)-1].Record, &record)
	return record.Proofs, len(passes), err
}

// show prints the status of the two outcomes with a service, and the steps that the member can do.
func (d desk) show(ctx context.Context) error {
	proofs, _, err := d.proofs(ctx)
	if err != nil {
		return err
	}
	for _, outcome := range []string{"loan-renewed", "book-collected"} {
		for _, p := range proofs {
			if p.Outcome != outcome {
				continue
			}
			line := p.Status
			if p.Key != "" {
				line += ", key " + p.Key
			}
			if p.Reference != "" {
				line += ", reference " + p.Reference
			}
			fmt.Fprintf(d.out, "  %s: %s\n", outcome, line)
		}
	}
	state, err := d.h.State(ctx)
	if err != nil {
		return err
	}
	var held struct {
		Router struct{ List []struct{ Step string } }
	}
	if err := json.Unmarshal(state, &held); err != nil {
		return err
	}
	steps := []string{}
	for _, s := range held.Router.List {
		steps = append(steps, s.Step)
	}
	if len(steps) == 0 {
		steps = append(steps, "none")
	}
	fmt.Fprintf(d.out, "  steps: %s\n", strings.Join(steps, ", "))
	return nil
}

func run(ctx context.Context, out io.Writer) error {
	graph, err := os.ReadFile("graph.json")
	if err != nil {
		return err
	}
	table, err := os.ReadFile("table.json")
	if err != nil {
		return err
	}
	// The clock gives fixed times, so each run has the same events. An application gives the host a real clock.
	now := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	store, services := &host.Memory{}, &library{done: map[string]string{}}
	h, err := host.Start(ctx, host.Config{
		Activation:  fmt.Appendf(nil, `{"ottam": "activation/1", "version": "1", "declaration": "sha256:%x"}`, sha256.Sum256(declaration)),
		Declaration: declaration, Graph: graph, Table: table, Decide: admit, DecideGroup: admit, Authorize: allow,
		Scripts:  map[string]host.Call{"renew": script, "reserve": script, "collect": script},
		Services: map[string]host.Service{"renewals": services.serve, "collections": services.serve},
		Store:    store,
		Clock: func() time.Time {
			now = now.Add(time.Second)
			return now
		},
	})
	if err != nil {
		return err
	}
	d := desk{h, store, out}
	const (
		renew   = `{"step": "renew-loan", "actor": "m1", "tenant": "desk-1"}`
		collect = `{"step": "collect-book", "actor": "m1", "tenant": "desk-1"}`
	)
	for i, s := range []struct {
		title, kind, data string
		lose              bool
	}{
		{"The member fills in the form of the desk.", "member-form", `{"proposals": [
			{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"},
			{"id": "p2", "field": "member.branch", "value": "North", "source": "user"}], "confirms": []}`, false},
		{"The member writes: I renewed my book until 2027-01-20.", "member-form", `{"proposals": [
			{"id": "p1", "field": "loan.renewed_until", "value": "2027-01-20", "source": "user"}], "confirms": []}`, false},
		{`The member presses "Renew the loan". The service does the work.`, "desk-action", renew, false},
		{"The member reserves a book and has no fine.", "member-form", `{"proposals": [
			{"id": "p1", "field": "reservation.title", "value": "The Paper Boat", "source": "user"},
			{"id": "p2", "field": "loan.fine", "value": "0", "source": "user"}], "confirms": []}`, false},
		{`The member presses "Collect the book". The service does the work, but its answer is lost.`, "desk-action", collect, true},
		{`The member presses "Collect the book" again. The request has the same key.`, "desk-action", collect, false},
		{"The member has a new loan. The application removes the old date and starts a new period.", "member-form", `{"group": [
			{"id": "p1", "field": "loan.renewed_until", "source": "user", "expected_revision": "1", "remove": "yes"}], "checks": []}`, false},
		{`The member presses "Renew the loan". The request has a new key.`, "desk-action", renew, false},
	} {
		if i > 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, s.title)
		services.lose = s.lose
		if err := d.send(ctx, fmt.Sprintf("desk-%d", i+1), s.kind, s.data); err != nil {
			return err
		}
		if strings.Contains(s.data, `"remove"`) {
			// The event names the key of the proof that ends. A late copy of the event cannot end the new period (Q-17).
			proofs, _, err := d.proofs(ctx)
			if err != nil {
				return err
			}
			for _, p := range proofs {
				if p.Outcome == "loan-renewed" {
					if err := d.send(ctx, "period-1", "desk-period", fmt.Sprintf(`{"outcome": "loan-renewed", "proof": "%s"}`, p.Key)); err != nil {
						return err
					}
				}
			}
		}
		if err := d.show(ctx); err != nil {
			return err
		}
	}
	requests := services.requests
	fmt.Fprintf(out, "\nThe services got %d requests and did the work %d times.\n", requests, len(services.done))

	// The replay calls no service (Y-1).
	_, passes, err := d.proofs(ctx)
	if err != nil {
		return err
	}
	replay, err := h.Replay(ctx)
	if err != nil {
		return err
	}
	if n := strings.Count(string(replay.JSON()), `"result":"equal"`); n != passes || services.requests != requests {
		return fmt.Errorf("the replay of %d passes is equal, and the store has %d", n, passes)
	}
	fmt.Fprintf(out, "\nReplay: %d passes, each one equal\n", passes)
	return nil
}

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "confirm:", err)
		os.Exit(1)
	}
}
