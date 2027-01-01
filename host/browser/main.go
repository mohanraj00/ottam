//go:build js && wasm

// Command browser is the browser form of the host: one WebAssembly build of the host, of the ottam core and of the vazhi
// core. It sets the global function ottamCall, which only ottam.js uses. README.md in this folder gives the use.
//
// The store of each user is a host.Memory. The program writes nothing to a store of the browser and makes no network call,
// so the end of the page or of the worker ends the data.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"syscall/js"
	"time"

	"github.com/mohanraj00/ottam/core"
	"github.com/mohanraj00/ottam/host"
)

// loop is one host with its store.
type loop struct {
	host  *host.Host
	store *host.Memory
}

// loops has each open host by its number. The program of a browser has one thread, and no operation waits between a read and
// a write of the map, so it needs no lock.
var (
	loops = map[int]loop{}
	last  int
)

// fault is an error as a JavaScript object. Only a refusal of the core has a result.
func fault(err error) js.Value {
	out := js.Global().Get("Object").New()
	out.Set("message", err.Error())
	if refusal := (*host.Refusal)(nil); errors.As(err, &refusal) {
		out.Set("operation", refusal.Operation)
		out.Set("result", string(refusal.Result.JSON()))
	}
	return out
}

// async does an operation of the host with the number at, in its own goroutine, and gives a promise of its JSON text. An
// operation can wait for a different one of the same host, and the event loop of the browser must continue.
//
// A panic, for example from a clock with no number, closes this host: its state is then not known. It is not a refusal
// (X-5), and it does not stop the program, so each other host continues.
func async(at int, do func(context.Context) (string, error)) js.Value {
	var executor js.Func
	executor = js.FuncOf(func(_ js.Value, settle []js.Value) any {
		go func() {
			defer executor.Release()
			defer func() {
				if recover() != nil {
					delete(loops, at)
					settle[1].Invoke(fault(errors.New("ottam: a fault closed the host")))
				}
			}()
			text, err := do(context.Background())
			if err != nil {
				settle[1].Invoke(fault(err))
				return
			}
			settle[0].Invoke(text)
		}()
		return nil
	})
	return js.Global().Get("Promise").New(executor)
}

func file(v js.Value) []byte {
	if v.Type() != js.TypeObject {
		return nil // A start with no activation record (H-2).
	}
	out := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(out, v)
	return out
}

// config reads the configuration. ottam.js checked the type of each member. call is the one function for each call of the
// application: it gives a JSON text, or undefined for no output.
func config(v js.Value, store host.Store) host.Config {
	call := v.Get("call")
	registered := func(kind, name string) host.Call {
		return func(input []byte) []byte {
			if out := call.Invoke(kind, name, string(input)); out.Type() == js.TypeString {
				return []byte(out.String())
			}
			return nil
		}
	}
	c := host.Config{Activation: file(v.Get("activation")), Declaration: file(v.Get("declaration")), Graph: file(v.Get("graph")), Table: file(v.Get("table")),
		Decide: registered("decide", ""), Authorize: registered("authorize", ""), Scripts: map[string]host.Call{}, Calculations: map[string]host.Calculation{}, Services: map[string]host.Service{}, Store: store, Clock: time.Now}
	if v.Get("group").Bool() {
		c.DecideGroup = registered("decideGroup", "")
	}
	for i := range v.Get("scripts").Length() {
		name := v.Get("scripts").Index(i).String()
		c.Scripts[name] = registered("script", name)
	}
	for i := range v.Get("calculations").Length() {
		item := v.Get("calculations").Index(i)
		id := item.Get("id").String()
		c.Calculations[id] = host.Calculation{Digest: item.Get("digest").String(), Run: func(request []byte) (string, error) {
			if out := call.Invoke("calculation", id, string(request)); out.Type() == js.TypeString {
				return out.String(), nil
			}
			return "", errors.New("the calculation gave no text")
		}}
	}
	for i := range v.Get("services").Length() {
		name := v.Get("services").Index(i).String()
		c.Services[name] = func(request []byte) (host.Answer, error) {
			return answer(v.Get("serve").Invoke(name, string(request)))
		}
	}
	if clock := v.Get("clock"); clock.Type() == js.TypeFunction {
		// Float panics for a value that is not a number, and ottam.js gives no number for a clock with a fault.
		c.Clock = func() time.Time { return time.UnixMilli(int64(clock.Invoke().Float())) }
	}
	return c
}

// answer waits for the promise of a service. ottam.js settles it with a JSON text, or with undefined for no answer. Each call of
// a service is in the goroutine of an operation, so the event loop of the browser continues during the wait.
func answer(promise js.Value) (host.Answer, error) {
	got := make(chan js.Value, 1)
	settled := js.FuncOf(func(_ js.Value, args []js.Value) any {
		got <- args[0]
		return nil
	})
	defer settled.Release()
	promise.Call("then", settled)
	out := <-got
	if out.Type() != js.TypeString {
		return host.Answer{}, errors.New("the service gave no answer")
	}
	var a host.Answer
	err := json.Unmarshal([]byte(out.String()), &a)
	return a, err
}

func text(v any) (string, error) {
	out, err := json.Marshal(v)
	return string(out), err
}

func status(s host.Status, err error) (string, error) {
	if err != nil {
		return "", err
	}
	out := map[string]any{"status": s.Status}
	if s.Status == "queued" {
		out["sequence"] = s.Sequence
	}
	if s.Refusal != nil {
		out["refusal"] = json.RawMessage(s.Refusal.JSON())
	}
	return text(out)
}

func result(r core.Result, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return string(r.JSON()), nil
}

// operate does one operation on an open host. input is a string.
func (l loop) operate(ctx context.Context, operation, input string) (string, error) {
	switch operation {
	case "submit":
		return status(l.host.Submit(ctx, []byte(input)))
	case "submitEdit":
		var e struct {
			ID, Source, Type string
			Edit             json.RawMessage
		}
		if err := json.Unmarshal([]byte(input), &e); err != nil {
			return "", err
		}
		return status(l.host.SubmitEdit(ctx, host.Edit{ID: e.ID, Source: e.Source, Type: e.Type, Edit: e.Edit}))
	case "view":
		r, err := l.host.View(ctx, input)
		if err == nil && r.Status != "ok" {
			err = &host.Refusal{Operation: "view", Result: r}
		}
		return result(r, err)
	case "reply":
		r, current, err := l.host.Reply(ctx)
		if err == nil && !current {
			return "null", nil
		}
		return result(r, err)
	case "withdraw":
		var w host.Withdrawal
		if err := json.Unmarshal([]byte(input), &w); err != nil {
			return "", err
		}
		return status(l.host.Withdraw(ctx, w))
	case "run":
		return "null", l.host.Run(ctx)
	case "step":
		more, err := l.host.Step(ctx)
		if err != nil {
			return "", err
		}
		return text(more)
	case "tick":
		count, err := l.host.Tick(ctx)
		if err != nil {
			return "", err
		}
		return text(count)
	case "state":
		state, err := l.host.State(ctx)
		return string(state), err
	case "records":
		passes, err := host.Passes(ctx, l.store)
		if err != nil {
			return "", err
		}
		records := make([]json.RawMessage, 0, len(passes))
		for _, pass := range passes {
			records = append(records, pass.Record)
		}
		return text(records)
	case "replay":
		return result(l.host.Replay(ctx))
	case "checkCalculations":
		different, err := l.host.CheckCalculations(ctx)
		if err != nil {
			return "", err
		}
		return text(append([]string{}, different...))
	}
	return "", errors.New("ottam: the operation is not known")
}

func main() {
	js.Global().Set("ottamCall", js.FuncOf(func(_ js.Value, args []js.Value) any {
		operation, at, input := args[0].String(), args[1].Int(), args[2]
		switch operation {
		case "start":
			return async(0, func(ctx context.Context) (string, error) {
				store := &host.Memory{}
				h, err := host.Start(ctx, config(input, store))
				if err != nil {
					return "", err
				}
				last++
				loops[last] = loop{h, store}
				return text(last)
			})
		case "close":
			// The store has no other reference, so its memory becomes free.
			delete(loops, at)
			return js.Undefined()
		}
		l, open := loops[at]
		return async(at, func(ctx context.Context) (string, error) {
			if !open {
				return "", errors.New("ottam: the host is closed")
			}
			return l.operate(ctx, operation, input.String())
		})
	}))
	select {} // The function stays available while the program runs.
}
