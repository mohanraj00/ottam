// Command disclosure shows the disclosure gate of a library desk: the decision if one request to a cloud model is permitted, and its
// receipt. The program sends no request. It has no model, and it opens no network connection.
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

// desk is the application: one user, the store of this user and the output of the page.
type desk struct {
	h     *host.Host
	store *host.Memory
	out   io.Writer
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

// sequence gives the sequence of the state. An application makes a request from a state and names it in the request (DG-2).
func (d desk) sequence(ctx context.Context) (string, error) {
	state, err := d.h.State(ctx)
	if err != nil {
		return "", err
	}
	var held struct{ Sequence string }
	err = json.Unmarshal(state, &held)
	return held.Sequence, err
}

// statement is the text that the page shows before the member agrees. The declaration has its digest (AG-1).
const statement = "A model of a provider reads this chat. The provider keeps it for 30 days."

// agree sends the answer of the member for this chat: the agreement or its withdrawal (AG-3).
func (d desk) agree(ctx context.Context, id string, yes bool) error {
	data := map[string]any{"agreement": "cloud-chat", "chat": []string{"desk-chat"}}
	if yes {
		data["text"] = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(statement)))
	} else {
		data["withdraw"] = "yes"
	}
	return d.send(ctx, id, "desk-agreement", data)
}

// receipt is the member disclosure of a pass record (DG-6).
type receipt struct {
	Function, Destination, Message, Result, Code string
	Fields, Derived                              []string
	Agreements                                   []struct{ Agreement, Event string }
	Subject                                      struct{ ID string }
}

// receipts gives the text of each receipt in the store.
func (d desk) receipts(ctx context.Context) ([]string, error) {
	passes, err := host.Passes(ctx, d.store)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, pass := range passes {
		var record struct{ Disclosure json.RawMessage }
		if err := json.Unmarshal(pass.Record, &record); err != nil {
			return nil, err
		}
		if len(record.Disclosure) > 0 {
			out = append(out, string(record.Disclosure))
		}
	}
	return out, nil
}

// ask asks the gate about one request of the function cloud-step, and it shows the receipt. message has the current message of the
// member, or nothing.
func (d desk) ask(ctx context.Context, id string, message ...string) error {
	after, err := d.sequence(ctx)
	if err != nil {
		return err
	}
	if message == nil {
		message = []string{}
	}
	if err := d.send(ctx, id, "desk-disclosure", map[string]any{"after": after, "function": "cloud-step", "parts": []string{}, "card": []string{},
		"chat": []string{"desk-chat"}, "message": message}); err != nil {
		return err
	}
	all, err := d.receipts(ctx)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return errors.New("the request has no receipt")
	}
	var r receipt
	if err := json.Unmarshal([]byte(all[len(all)-1]), &r); err != nil {
		return err
	}
	if r.Result != "accepted" {
		fmt.Fprintln(d.out, strings.TrimRight("  refused: "+r.Code+" "+r.Subject.ID, " "))
		return nil
	}
	fmt.Fprintf(d.out, "  accepted: %s to %s\n", r.Function, r.Destination)
	fmt.Fprintln(d.out, "    fields:", strings.Join(r.Fields, " "))
	fmt.Fprintln(d.out, "    the list can tell:", strings.Join(r.Derived, " "))
	fmt.Fprintln(d.out, "    message:", r.Message)
	for _, a := range r.Agreements {
		fmt.Fprintf(d.out, "    agreement: %s from the event %s\n", a.Agreement, a.Event)
	}
	return nil
}

// replay shows how many passes have each result. It calls no application and asks the gate nothing (Y-1).
func (d desk) replay(ctx context.Context) error {
	r, err := d.h.Replay(ctx)
	if err != nil {
		return err
	}
	var result struct{ Passes []struct{ Result string } }
	if err := json.Unmarshal(r.JSON(), &result); err != nil {
		return err
	}
	count := map[string]int{}
	for _, pass := range result.Passes {
		count[pass.Result]++
	}
	var parts []string
	known := 0
	for _, name := range []string{"erased", "state-erased", "start", "equal"} {
		if count[name] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count[name], name))
			known += count[name]
		}
	}
	if known != len(result.Passes) {
		return errors.New("the replay of a pass is not equal")
	}
	fmt.Fprintln(d.out, "Replay:", strings.Join(parts, ", "))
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
	store := &host.Memory{}
	h, err := host.Start(ctx, host.Config{
		Activation:  fmt.Appendf(nil, `{"ottam": "activation/1", "version": "1", "declaration": "sha256:%x"}`, sha256.Sum256(declaration)),
		Declaration: declaration, Graph: graph, Table: table, Decide: admit, Authorize: allow,
		Scripts:  map[string]host.Call{"renew": script, "reserve": script, "collect": script},
		Services: map[string]host.Service{"renewals": unused, "collections": unused},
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

	fmt.Fprintln(out, "The member has a card and the branch North.")
	if err := d.send(ctx, "form-1", "member-form", map[string]any{"confirms": []string{}, "proposals": []map[string]string{
		{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"},
		{"id": "p2", "field": "member.branch", "value": "North", "source": "user"},
	}}); err != nil {
		return err
	}
	fmt.Fprintln(out, "The application asks: can cloud-step send a request?")
	if err := d.ask(ctx, "ask-1"); err != nil {
		return err
	}

	const question = "Can I renew a book in 2027?"
	fmt.Fprintln(out, "\nThe page shows:", statement)
	fmt.Fprintln(out, "The member agrees for this chat and writes:", question)
	if err := d.agree(ctx, "agree-1", true); err != nil {
		return err
	}
	if err := d.ask(ctx, "ask-2", question); err != nil {
		return err
	}
	// An accepted request is a decision and a receipt. This form of ottam gives no bytes for a remote function (CX-5).
	call, err := json.Marshal(map[string]any{"function": "cloud-step", "message": []string{question}})
	if err != nil {
		return err
	}
	r, err := h.Context(ctx, call, []byte(`[]`))
	if err != nil {
		return err
	}
	if r.Status == "ok" {
		return errors.New("a remote function got a context")
	}
	fmt.Fprintln(out, "  nothing is sent:", r.Reason)

	const number = "Call 555 0123 4567"
	fmt.Fprintln(out, "\nThe member writes:", number)
	if err := d.ask(ctx, "ask-3", number); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nThe member withdraws the agreement. The application asks again.")
	if err := d.agree(ctx, "agree-2", false); err != nil {
		return err
	}
	if err := d.ask(ctx, "ask-4"); err != nil {
		return err
	}

	all, err := d.receipts(ctx)
	if err != nil {
		return err
	}
	for _, one := range all {
		for _, value := range []string{"LIB0042", "North", question, number} {
			if strings.Contains(one, value) {
				return errors.New("a receipt has a value or a text of the member")
			}
		}
	}
	fmt.Fprintf(out, "\n%d receipts, and no receipt has a value or a text of the member\n", len(all))
	if err := d.replay(ctx); err != nil {
		return err
	}

	// Each pass used the outcome member-known, which needs the card number. Thus the withdrawal of this value erases each earlier
	// pass and its receipt (V-9, G-6).
	fmt.Fprintln(out, "\nThe member withdraws the card number.")
	if _, err := h.Withdraw(ctx, host.Withdrawal{ID: "card-1", Field: "member.card_number"}); err != nil {
		return err
	}
	if err := h.Run(ctx); err != nil {
		return err
	}
	if all, err = d.receipts(ctx); err != nil {
		return err
	}
	fmt.Fprintf(out, "%d receipts\n", len(all))
	return d.replay(ctx)
}

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "disclosure:", err)
		os.Exit(1)
	}
}
