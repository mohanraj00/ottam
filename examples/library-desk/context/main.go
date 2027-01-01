// Command context shows the exact bytes that a model on the device would get for a reply of a library desk, and the check of the
// output of a model. The program calls no model: fixed outputs take its place. It opens no network connection.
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

// show prints the fixed text of the current reply (Z-9).
func (d desk) show(ctx context.Context) error {
	r, ok, err := d.h.Reply(ctx)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(d.out, "  no current reply")
		return nil
	}
	var reply struct{ Parts []struct{ Text string } }
	if err := json.Unmarshal(r.JSON(), &reply); err != nil {
		return err
	}
	for _, part := range reply.Parts {
		fmt.Fprintln(d.out, "  fixed text:", part.Text)
	}
	return nil
}

// sources has the text of each source that the plans of this example need. The declaration has the digest of each one.
const sources = `[{"id": "desk-hours", "text": "North closes at 18:00."}]`

// context shows the context of one model call, or the reason code of its refusal. An application with a model on the device gives
// the model exactly these bytes.
// chat is the ID of the chat for a function that gets earlier turns, or an empty string (section 28).
func (d desk) context(ctx context.Context, function, message, chat string) error {
	input := map[string]any{"function": function, "message": []string{message}}
	if chat != "" {
		input["chat"] = chat
	}
	call, err := json.Marshal(input)
	if err != nil {
		return err
	}
	r, err := d.h.Context(ctx, call, []byte(sources))
	if err != nil {
		return err
	}
	if r.Status != "ok" {
		fmt.Fprintf(d.out, "  function %s: no context, %s\n", function, r.Reason)
		return nil
	}
	fmt.Fprintf(d.out, "  function %s: %d bytes\n  %s\n", function, len(r.Data), r.Data)
	return nil
}

// Two outputs that take the place of a model. The second one has the value of the branch and not its slot.
const (
	goodOutput = `{"parts": [{"id": "hours", "text": "The desk closes at 18:00.", "cites": ["p1"]}, {"id": "branch-changed", "text": "The branch is now [member.branch].", "cites": []}]}`
	badOutput  = `{"parts": [{"id": "hours", "text": "The desk closes at 18:00.", "cites": ["p1"]}, {"id": "branch-changed", "text": "The branch is now North.", "cites": []}]}`
)

// model shows the checked text of an output of a model, or the reason code of its refusal. sequence is the sequence of the context.
// After a refusal, the application shows the fixed text (MT-9).
func (d desk) model(ctx context.Context, sequence, output string) error {
	r, err := d.h.ModelOutput(ctx, []byte(`{"function": "desk-writer", "sequence": "`+sequence+`"}`), []byte(output))
	if err != nil {
		return err
	}
	if r.Status != "ok" {
		fmt.Fprintln(d.out, "  model text refused:", r.Reason)
		return nil
	}
	var reply struct {
		Parts []struct {
			Text  string
			Cites []struct{ Source, Version, Start, End string }
		}
	}
	if err := json.Unmarshal(r.JSON(), &reply); err != nil {
		return err
	}
	for _, part := range reply.Parts {
		fmt.Fprintln(d.out, "  model text:", part.Text)
		for _, c := range part.Cites {
			fmt.Fprintf(d.out, "    from %s %s, bytes %s to %s\n", c.Source, c.Version, c.Start, c.End)
		}
	}
	return nil
}

// display asks ottam to release the output of the model, and it shows the released text (section 27). The pass record then says that
// the text came from a model. The message and the reply become a turn of the chat (section 28).
func (d desk) display(ctx context.Context, id, after, output, message string) error {
	err := d.send(ctx, id, "desk-display", map[string]any{"after": after, "parts": []string{"hours", "branch-changed"}, "card": []string{},
		"function": []string{"desk-writer"}, "output": []json.RawMessage{json.RawMessage(output)}, "chat": []string{"desk-chat"}, "message": []string{message}})
	if err != nil {
		return err
	}
	r, ok, err := d.h.Display(ctx)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(d.out, "  display: refused")
		return nil
	}
	var shown struct {
		By    string
		Parts []struct{ Text string }
	}
	if err := json.Unmarshal(r.JSON(), &shown); err != nil {
		return err
	}
	fmt.Fprintln(d.out, "  display: text of the", shown.By)
	for _, part := range shown.Parts {
		fmt.Fprintln(d.out, "   ", part.Text)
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
	if err := d.say(ctx, "form-1", "member.card_number", "LIB0042", "member.branch", "South"); err != nil {
		return err
	}
	const message = "Use North. When do you close?"
	fmt.Fprintln(out, "The member writes:", message)
	if err := d.say(ctx, "chat-1", "member.branch", "North"); err != nil {
		return err
	}
	after, err := d.sequence(ctx)
	if err != nil {
		return err
	}
	if err := d.plan(ctx, "reply-1", after, []string{"hours", "branch-changed"}, []string{}); err != nil {
		return err
	}
	for _, function := range []string{"desk-writer", "hours", "hours-remote"} {
		if err := d.context(ctx, function, message, ""); err != nil {
			return err
		}
	}
	if err := d.show(ctx); err != nil {
		return err
	}
	sequence, err := d.sequence(ctx)
	if err != nil {
		return err
	}
	for _, output := range []string{goodOutput, badOutput} {
		if err := d.model(ctx, sequence, output); err != nil {
			return err
		}
	}
	if err := d.display(ctx, "display-1", sequence, goodOutput, message); err != nil {
		return err
	}

	const next = "And tomorrow?"
	fmt.Fprintln(out, "\nThe member writes:", next)
	after, err = d.sequence(ctx)
	if err != nil {
		return err
	}
	if err := d.plan(ctx, "reply-2", after, []string{"hours"}, []string{}); err != nil {
		return err
	}
	if err := d.context(ctx, "hours-chat", next, "desk-chat"); err != nil {
		return err
	}

	fmt.Fprintln(out, "\nThe member changes the branch to West. A new context and the first output come too late.")
	if err := d.say(ctx, "chat-2", "member.branch", "West"); err != nil {
		return err
	}
	if err := d.context(ctx, "desk-writer", message, ""); err != nil {
		return err
	}
	if err := d.model(ctx, sequence, goodOutput); err != nil {
		return err
	}
	if err := d.display(ctx, "display-2", sequence, goodOutput, message); err != nil {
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
		fmt.Fprintln(os.Stderr, "context:", err)
		os.Exit(1)
	}
}
