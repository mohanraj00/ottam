// Command reply shows the replies of a library desk. Each reply has fixed text from the declaration and, if the plan offers a
// step, one card. It calls no model, and it opens no network connection.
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
func script([]byte) []byte {
	return []byte(`{"status": "active", "timers": [], "cancel": [], "notifications": []}`)
}

// unused is the service of each proof. This example does no action, so the host calls no service.
func unused([]byte) (host.Answer, error) { return host.Answer{}, errors.New("not used") }

// desk is the application: one user and the output of the page.
type desk struct {
	h   *host.Host
	out io.Writer
}

// send puts an event in the queue and does each pass that waits.
func (d desk) send(ctx context.Context, id, kind string, data any) error {
	event, err := json.Marshal(map[string]any{"id": id, "source": "desk-app", "type": kind, "data": data})
	if err != nil {
		return err
	}
	status, err := d.h.Submit(ctx, event)
	if err != nil {
		return err
	}
	if status.Status != "queued" {
		return errors.New("an event did not go into the queue: " + status.Status)
	}
	return d.h.Run(ctx)
}

// say sends values of the user: pairs of a field path and a value.
func (d desk) say(ctx context.Context, id string, pairs ...string) error {
	proposals := []map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		proposals = append(proposals, map[string]string{"id": fmt.Sprintf("p%d", i/2+1), "field": pairs[i], "value": pairs[i+1], "source": "user"})
	}
	return d.send(ctx, id, "member-form", map[string]any{"proposals": proposals, "confirms": []string{}})
}

// sequence gives the sequence of the state. An application makes a plan from a state and names it in the plan (Z-3).
func (d desk) sequence(ctx context.Context) (string, error) {
	state, err := d.h.State(ctx)
	if err != nil {
		return "", err
	}
	var held struct{ Sequence string }
	err = json.Unmarshal(state, &held)
	return held.Sequence, err
}

// plan sends the plan of a reply.
func (d desk) plan(ctx context.Context, id, after string, parts, card []string) error {
	return d.send(ctx, id, "desk-reply", map[string]any{"after": after, "parts": parts, "card": card})
}

// show prints the current reply, as a page shows it (Z-9).
func (d desk) show(ctx context.Context) error {
	r, ok, err := d.h.Reply(ctx)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(d.out, "  no current reply")
		return nil
	}
	var reply struct {
		Parts []struct{ Kind, Text string }
		Card  *struct {
			Step, Text string
			Ask        []string
		}
	}
	if err := json.Unmarshal(r.JSON(), &reply); err != nil {
		return err
	}
	for _, part := range reply.Parts {
		fmt.Fprintf(d.out, "  %s: %s\n", part.Kind, part.Text)
	}
	if c := reply.Card; c != nil {
		fmt.Fprintf(d.out, "  card: %s, missing: %s\n  reason: %s\n", c.Step, strings.Join(c.Ask, ", "), c.Text)
	}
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
	h, err := host.Start(ctx, host.Config{
		Activation:  fmt.Appendf(nil, `{"ottam": "activation/1", "version": "1", "declaration": "sha256:%x"}`, sha256.Sum256(declaration)),
		Declaration: declaration, Graph: graph, Table: table, Decide: admit, Authorize: allow,
		Scripts:  map[string]host.Call{"renew": script, "reserve": script, "collect": script},
		Services: map[string]host.Service{"renewals": unused, "collections": unused},
		Store:    &host.Memory{},
		Clock: func() time.Time {
			now = now.Add(time.Second)
			return now
		},
	})
	if err != nil {
		return err
	}
	d := desk{h, out}
	card := []string{"title-reason"}

	if err := d.say(ctx, "form-1", "member.card_number", "LIB0042", "member.branch", "South"); err != nil {
		return err
	}
	fmt.Fprintln(out, "The member writes: Use North. When do you close?")
	if err := d.say(ctx, "chat-1", "member.branch", "North"); err != nil {
		return err
	}
	after, err := d.sequence(ctx)
	if err != nil {
		return err
	}
	if err := d.plan(ctx, "reply-1", after, []string{"north-hours", "branch-changed"}, card); err != nil {
		return err
	}
	if err := d.show(ctx); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nThe member presses the card.")
	if after, err = d.sequence(ctx); err != nil {
		return err
	}
	if err := d.plan(ctx, "reply-2", after, []string{"title-request"}, card); err != nil {
		return err
	}
	if err := d.show(ctx); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nThe application makes a plan. Before it sends the plan, the member changes the branch to West.")
	if after, err = d.sequence(ctx); err != nil {
		return err
	}
	if err := d.say(ctx, "chat-2", "member.branch", "West"); err != nil {
		return err
	}
	if err := d.plan(ctx, "reply-3", after, []string{"north-hours", "branch-changed"}, card); err != nil {
		return err
	}
	if err := d.show(ctx); err != nil {
		return err
	}

	// The replay calls no application and shows nothing again (Y-1).
	replay, err := h.Replay(ctx)
	if err != nil {
		return err
	}
	var result struct{ Passes []struct{ Result string } }
	if err := json.Unmarshal(replay.JSON(), &result); err != nil {
		return err
	}
	for _, pass := range result.Passes {
		if pass.Result != "equal" {
			return errors.New("the replay of a pass is not equal")
		}
	}
	fmt.Fprintf(out, "\nReplay: %d passes, each one equal\n", len(result.Passes))
	return nil
}

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "reply:", err)
		os.Exit(1)
	}
}
