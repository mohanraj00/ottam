// Command ottam-conform runs one operation of the core for the conformance runner.
//
// It reads one JSON object from the standard input: the member operation, and one member for each
// input of the operation, as a base64 string of the exact bytes. An input of replay
// that is a list is an array of these strings. It writes the result of the operation as one JSON object to the standard output.
// conformance/README.md gives this form.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/mohanraj00/ottam/core"
)

// maxCall is the limit of the bytes of a call. The largest vector is in this limit.
const maxCall = 64 << 20

func main() {
	// A fault of the call is not a refusal of the core (X-5), so it gets no result and an exit code that is not 0.
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ottam-conform:", err)
		os.Exit(2)
	}
}

type call struct {
	Operation                                                           string
	Activation, Declaration, Graph, Table, Scripts, State, Event, Calls *[]byte
	Key, After, Sourced, Calculations, Services, Last, View, Edit       *[]byte
	Rules, Text, Call, Sources, Output, Record, Store, Mark, Content    *[]byte
	Cause, Time                                                         *[]byte
	Files, Events, Records, Keys, Queued, Starts                        *[][]byte
	StartKeys                                                           *[][]byte `json:"start_keys"`
}

func run(in io.Reader, out io.Writer) error {
	data, err := io.ReadAll(io.LimitReader(in, maxCall+1))
	if err != nil {
		return err
	}
	if len(data) > maxCall {
		return fmt.Errorf("the call has more than %d bytes", maxCall)
	}
	// encoding/json reads a base64 string into a byte slice. A nil pointer is a member that is not there.
	var c call
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return fmt.Errorf("the call is not valid: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("the call has more than one JSON value")
	}
	result, err := operate(c)
	if err != nil {
		return err
	}
	_, err = out.Write(append(result.JSON(), '\n'))
	return err
}

// operate does the operation of the call. The call must have exactly the inputs of its operation.
func operate(c call) (core.Result, error) {
	single := []*[]byte{c.Activation, c.Declaration, c.Graph, c.Table, c.Scripts, c.State, c.Event, c.Calls, c.Key, c.After, c.Sourced, c.Calculations, c.Services, c.Last, c.View, c.Edit, c.Rules, c.Text, c.Call, c.Sources, c.Output, c.Record, c.Store, c.Mark, c.Content, c.Cause, c.Time}
	lists := []*[][]byte{c.Files, c.Events, c.Records}
	later := c.Queued != nil || c.Starts != nil || c.StartKeys != nil // Only for the operations of section 19.
	// exact tells if the call has exactly the wanted inputs. The names are in the order of single.
	exact := func(wanted ...*[]byte) bool {
		for _, input := range single {
			want := false
			for _, w := range wanted {
				want = want || (w != nil && w == input)
			}
			if (input != nil) != want {
				return false
			}
		}
		for _, w := range wanted {
			if w == nil {
				return false
			}
		}
		return c.Files == nil && c.Events == nil && c.Records == nil && c.Keys == nil && !later
	}
	fault := fmt.Errorf("the call does not have the inputs of the operation %q", c.Operation)
	switch c.Operation {
	case "check":
		if !exact(c.Declaration, c.Graph, c.Table) {
			return core.Result{}, fault
		}
		return core.Check(*c.Declaration, *c.Graph, *c.Table), nil
	case "start":
		// A start with no member activation is a start with no activation record (H-2).
		wanted := []*[]byte{c.Declaration, c.Graph, c.Table, c.Scripts}
		var activation []byte
		if c.Activation != nil {
			wanted = append(wanted, c.Activation)
			activation = append([]byte{}, *c.Activation...)
		}
		// A start with no member calculations registered no calculation (H-6).
		calculations := []byte("[]")
		if c.Calculations != nil {
			wanted = append(wanted, c.Calculations)
			calculations = *c.Calculations
		}
		// A start with no member services registered no service (Q-13).
		services := []byte("[]")
		if c.Services != nil {
			wanted = append(wanted, c.Services)
			services = *c.Services
		}
		if !exact(wanted...) {
			return core.Result{}, fault
		}
		return core.StartServicesJSON(activation, *c.Declaration, *c.Graph, *c.Table, *c.Scripts, calculations, services), nil
	case "view":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.View) {
			return core.Result{}, fault
		}
		return core.View(*c.Declaration, *c.Graph, *c.Table, *c.State, string(*c.View)), nil
	case "edit":
		if !exact(c.Declaration, c.Graph, c.Table, c.Edit) {
			return core.Result{}, fault
		}
		return core.Edit(*c.Declaration, *c.Graph, *c.Table, *c.Edit), nil
	case "reply":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event) {
			return core.Result{}, fault
		}
		return core.Reply(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event), nil
	case "display":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event) {
			return core.Result{}, fault
		}
		return core.Display(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event), nil
	case "release":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Record, c.Key) {
			return core.Result{}, fault
		}
		return core.Release(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Record, *c.Key), nil
	case "context":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Call, c.Sources) {
			return core.Result{}, fault
		}
		return core.Context(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Call, *c.Sources), nil
	case "model-output":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Call, c.Output) {
			return core.Result{}, fault
		}
		return core.ModelOutput(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Call, *c.Output), nil
	case "screen":
		if !exact(c.Rules, c.Text) {
			return core.Result{}, fault
		}
		return core.Screen(*c.Rules, *c.Text), nil
	case "intake":
		if !exact(c.Declaration, c.Graph, c.Table, c.Event) {
			return core.Result{}, fault
		}
		return core.Intake(*c.Declaration, *c.Graph, *c.Table, *c.Event), nil
	case "pass":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Calls) {
			return core.Result{}, fault
		}
		return core.PassJSON(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Calls), nil
	case "pass-2":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Calls, c.Key) {
			return core.Result{}, fault
		}
		return core.Pass2JSON(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Calls, *c.Key), nil
	case "pass-3":
		if !exact(c.Declaration, c.Graph, c.Table, c.State, c.Event, c.Calls, c.Key) {
			return core.Result{}, fault
		}
		return core.Pass3JSON(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Calls, *c.Key), nil
	case "seal", "check-seal":
		if c.Operation == "seal" && !exact(c.Store, c.Key, c.Content) || c.Operation == "check-seal" && !exact(c.Store, c.Key, c.Mark, c.Content) {
			return core.Result{}, fault
		}
		content, err := readContent(*c.Content)
		if err != nil {
			return core.Result{}, err
		}
		if c.Operation == "seal" {
			return core.Seal(string(*c.Store), *c.Key, content), nil
		}
		var mark struct{ Queue, Passes, Sent string }
		if err := strict(*c.Mark, &mark); err != nil {
			return core.Result{}, err
		}
		return core.CheckSeal(string(*c.Store), *c.Key, core.Mark{Queue: number(mark.Queue), Passes: number(mark.Passes), Sent: number(mark.Sent)}, content), nil
	case "restore":
		if c.Cause == nil || c.State == nil || c.Records == nil || c.Last == nil || c.Time == nil || c.Key == nil {
			return core.Result{}, fault
		}
		return core.Restore(string(*c.Cause), *c.State, *c.Records, string(*c.Last), string(*c.Time), *c.Key), nil
	case "withdraw":
		if c.Declaration == nil || c.Graph == nil || c.Table == nil || c.State == nil || c.Event == nil || c.Records == nil || c.Queued == nil || c.Key == nil {
			return core.Result{}, fault
		}
		return core.Withdraw(*c.Declaration, *c.Graph, *c.Table, *c.State, *c.Event, *c.Records, *c.Queued, *c.Key), nil
	case "replay-4":
		if c.Files == nil || c.Last == nil || c.Events == nil || c.Records == nil || c.Keys == nil || c.Starts == nil || c.StartKeys == nil {
			return core.Result{}, fault
		}
		return core.Replay4(*c.Files, *c.Last, *c.Events, *c.Records, *c.Keys, *c.Starts, *c.StartKeys), nil
	case "replay", "replay-2", "replay-3":
		third := c.Operation == "replay-3"
		second := third || c.Operation == "replay-2"
		for _, input := range single {
			if (input != nil) != (second && input == c.After || third && input == c.Sourced) {
				return core.Result{}, fault
			}
		}
		if later {
			return core.Result{}, fault
		}
		for _, input := range lists {
			if input == nil {
				return core.Result{}, fault
			}
		}
		if second != (c.After != nil) || third != (c.Sourced != nil) || second != (c.Keys != nil) {
			return core.Result{}, fault
		}
		if third {
			return core.Replay3(*c.Files, *c.Events, *c.Records, *c.After, *c.Sourced, *c.Keys), nil
		}
		if second {
			return core.Replay2(*c.Files, *c.Events, *c.Records, *c.After, *c.Keys), nil
		}
		return core.Replay(*c.Files, *c.Events, *c.Records), nil
	}
	return core.Result{}, fmt.Errorf("the operation %q is not an operation of the core", c.Operation)
}

// strict reads one JSON value with no unknown member.
func strict(data []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

// number gives the value of a count (N-5), or -1, which is not a count.
func number(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || strconv.Itoa(n) != s {
		return -1
	}
	return n
}

// readContent reads the content of a store for the operations of section 31. The bytes of a record are a base64 string.
func readContent(data []byte) (core.Content, error) {
	var in struct {
		Progress struct{ Queue, Passes, Effects, Sent, Records, Tag string }
		IDs      []struct{ ID, Tag string }
		Records  []struct {
			Kind, Sequence, Number, Tag string
			Bytes                       []byte
		}
	}
	if err := strict(data, &in); err != nil {
		return core.Content{}, err
	}
	p := in.Progress
	c := core.Content{Queue: number(p.Queue), Passes: number(p.Passes), Effects: number(p.Effects), Sent: number(p.Sent), Count: number(p.Records), Tag: p.Tag}
	for _, one := range in.IDs {
		c.IDs = append(c.IDs, core.SealedID{ID: one.ID, Tag: one.Tag})
	}
	for _, r := range in.Records {
		c.Records = append(c.Records, core.SealedRecord{Kind: r.Kind, Sequence: number(r.Sequence), Number: number(r.Number), Bytes: r.Bytes, Tag: r.Tag})
	}
	return c, nil
}
