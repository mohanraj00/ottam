package host

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/mohanraj00/ottam/core"
	vazhi "github.com/mohanraj00/vazhi/core"
)

// firstState is the state of a user before the first pass (P-6, Y-3).
const firstState = `{"ottam":"state/1","sequence":"0","timers":[],"notifications":[],"effects":[],"facts":[],"proposals":[],"tasks":[]}`

// Call is one call of the application (P-8). It gets one JSON object and gives the output bytes. It
// must be a pure function of its input.
type Call func(input []byte) []byte

// Config has the parts that the host starts from.
type Config struct {
	Activation  []byte // The activation record (H-1). nil is a start with no activation record (H-2).
	Declaration []byte // The declaration that the record names.
	Graph       []byte // The vazhi graph file of the declaration.
	Table       []byte // The vazhi table file of the declaration.

	Decide Call // The decision on the admission of a value (A-8).
	// DecideGroup is the decision on a group of changes (A-18). If it is nil, the gate refuses each group.
	DecideGroup Call
	Authorize   Call            // The decision on the actor and the tenant of an action (U-3).
	Scripts     map[string]Call // The script of each task, with the ID of the task as its name (K-4).

	// Calculations has the implementation of each local calculation of the declaration, with the ID of the
	// calculation as its name (H-6, M-5).
	Calculations map[string]Calculation

	// Services has each service of the declaration, with the ID of the service as its name (Q-3, Q-13).
	Services map[string]Service

	// Earlier has the files of each earlier declaration of the store, with its graph and its table, in each
	// order. Only Replay reads them: it finds each file by its digest (Y-2, Y-3). A pass whose files are not
	// here gets the result inputs-unavailable, and each later pass also (Y-8).
	Earlier [][]byte

	Store Store            // The store of the user.
	Seal  *Seal            // The seal of the store (SL-7). With nil, the host does not find a change of the store.
	Clock func() time.Time // The clock of the host (P-2, T-3). The core reads no clock.
}

// Calculation is the implementation of one local calculation (M-1, M-5).
type Calculation struct {
	Digest string // The digest that names this implementation. The declaration must have the same one.
	// Run gives the value for a request (M-4), or an error when it has no value. It must be a pure function
	// of the request: it reads no clock, no random source, no file and no network, and it changes nothing.
	// The host never writes the text of the error to the store.
	Run func(request []byte) (string, error)
}

// result gives the result of the calculation for a request (M-5).
func (c Calculation) result(request []byte) []byte {
	failed := []byte(`{"error":"calculation-failed"}`)
	text, err := c.Run(bytes.Clone(request))
	if err != nil || !utf8.ValidString(text) {
		return failed
	}
	result, err := encode(map[string]string{"value": text})
	if err != nil {
		return failed
	}
	return result
}

// Service does the work of one request (Q-7), and it tells if the work is done (Q-8). The duties of Q-8 apply to it: for one
// key it does the work one time maximum, it ends its wait with a time limit, and it sends no data of a user through a
// network connection. An error is an unknown result. The host never writes the text of the error to the store.
type Service func(request []byte) (Answer, error)

// Answer is the answer of a service (Q-8). Each text that is not empty is an ID.
type Answer struct {
	Status    string // "confirmed", "refused" or "unknown".
	Key       string // The key of the request that the answer is for. Not with the status unknown.
	Reference string // The reference of the work. Only with the status confirmed.
	Code      string // The reason of the service. Only with the status refused.
}

// unknownAnswer is the result when it is not known if the service did the work (Q-8).
func unknownAnswer() []byte { return []byte(`{"service":"unknown"}`) }

// result gives the result of the service for a request. An answer with a wrong form is an unknown result (Q-8).
func (s Service) result(request []byte) []byte {
	a, err := s(bytes.Clone(request))
	if err != nil {
		return unknownAnswer()
	}
	members := map[string]string{"service": a.Status, "key": a.Key}
	switch {
	case a.Status == "confirmed" && a.Code == "":
		members["reference"] = a.Reference
	case a.Status == "refused" && a.Reference == "":
		members["code"] = a.Code
	default:
		return unknownAnswer()
	}
	for _, text := range members {
		if !core.IsID(text) {
			return unknownAnswer()
		}
	}
	result, err := encode(members)
	if err != nil {
		return unknownAnswer()
	}
	return result
}

// Refusal is a refusal of a core operation that stops the host: for example a refusal of start (H-3), of pass (P-5) or
// of check-seal (SL-10).
type Refusal struct {
	Operation string // "start", "pass", "withdraw", "seal" or "check-seal".
	Result    core.Result
}

// Error names the operation, the reason code and the input. It has no data of a user.
func (r *Refusal) Error() string {
	return "ottam: " + r.Operation + " refused: " + r.Result.Reason + " (input " + r.Result.Input + ")"
}

// Status is the status of an event that the application sent (E-4, E-5).
type Status struct {
	Status   string       // "queued", "duplicate" or "refused".
	Sequence int          // Only with the status queued: the sequence of the event (P-2).
	Refusal  *core.Result // Only with the status refused: the refusal of intake (E-3), of a withdrawal (G-2) or of an edit (J-6).
}

// Host is the loop of one user in one process.
type Host struct {
	turn    turn // The call that uses the host has it. A call of the application can be long.
	c       Config
	stopped error
	// writer is the role of the writer of the store, or nil when the host does not have it (W-2).
	writer Writer
	// lost tells that the store refused a write with ErrWriterLost. The host then takes no role again (W-4).
	lost bool
	// digest is the digest of the activated declaration (F-10).
	digest string
	// search tells that the next Step must do the search of F-9: after the host gets the role of the writer,
	// and after a write of sent that gave an error.
	search bool
	// results has each result event that the store did not take (F-6). The next Step puts it in the
	// queue before it does a different effect or a pass.
	results []kept
	// rank does the call of a rank effect (R-4). A test replaces it.
	rank func(graph, table, request []byte) []byte
}

// localRank is a local call of the vazhi core. The result of vazhi has no change (R-4).
func localRank(graph, table, request []byte) []byte {
	return vazhi.Rank(graph, table, request).JSON()
}

// kept is a result event that is not in the queue.
type kept struct {
	id   string
	data []byte
}

// application gives the calls of the configuration to the core.
type application struct{ c *Config }

func (a application) Decide(input []byte) []byte      { return call(a.c.Decide, input) }
func (a application) DecideGroup(input []byte) []byte { return call(a.c.DecideGroup, input) }
func (a application) Authorize(input []byte) []byte   { return call(a.c.Authorize, input) }
func (a application) Script(task string, input []byte) []byte {
	return call(a.c.Scripts[task], input)
}

// call gives no output for a call that the application did not register. The core refuses that output.
func call(f Call, input []byte) []byte {
	if f == nil {
		return nil
	}
	return f(input)
}

// Start does the operation start of the core (H-2, H-3, H-5). If the core refuses, the loop does not
// start, and the error is a *Refusal.
func Start(ctx context.Context, c Config) (*Host, error) {
	if c.Store == nil || c.Clock == nil {
		return nil, errors.New("ottam: the host needs a store and a clock")
	}
	// The host keeps its own copy of each file and of the scripts. Thus a change of a buffer of the caller
	// after the start cannot change the declaration that the activation record names (H-2).
	c.Activation, c.Declaration = bytes.Clone(c.Activation), bytes.Clone(c.Declaration)
	c.Graph, c.Table, c.Earlier = bytes.Clone(c.Graph), bytes.Clone(c.Table), copyAll(c.Earlier)
	c.Scripts, c.Calculations, c.Services = maps.Clone(c.Scripts), maps.Clone(c.Calculations), maps.Clone(c.Services)
	scripts := make([]string, 0, len(c.Scripts))
	for name, script := range c.Scripts {
		if script != nil {
			scripts = append(scripts, name)
		}
	}
	registered := make([]core.Registration, 0, len(c.Calculations))
	for id, calculation := range c.Calculations {
		if calculation.Run != nil {
			registered = append(registered, core.Registration{ID: id, Digest: calculation.Digest})
		}
	}
	services := make([]string, 0, len(c.Services))
	for name, service := range c.Services {
		if service != nil {
			services = append(services, name)
		}
	}
	r := core.StartServices(c.Activation, c.Declaration, c.Graph, c.Table, scripts, registered, services)
	if r.Status != "ok" {
		return nil, &Refusal{Operation: "start", Result: r}
	}
	c, err := openSeal(ctx, c)
	if err != nil {
		return nil, err
	}
	if _, _, err := c.Store.Read(ctx); errors.Is(err, ErrCopyIncomplete) {
		return nil, copyRefusal("copy-incomplete", "store") // B-4
	} else if err != nil {
		return nil, err
	}
	return &Host{c: c, rank: localRank, digest: r.Digest}, nil
}

// envelope gives an event with its full envelope (E-1), as one JSON object.
func envelope(id, source, kind string, at time.Time, sequence int, data json.RawMessage) ([]byte, error) {
	return encode(struct {
		ID       string          `json:"id"`
		Source   string          `json:"source"`
		Type     string          `json:"type"`
		Time     string          `json:"time"`
		Sequence string          `json:"sequence"`
		Data     json.RawMessage `json:"data"`
	}{id, source, kind, at.UTC().Format("2006-01-02T15:04:05Z"), strconv.Itoa(sequence), data})
}

// encode writes JSON with no change of the characters of a string.
func encode(v any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}

// take gets the role of the writer, if the host does not have it (W-2). While a different host has the role,
// it gives ErrWriterBusy, and a later Step or Tick can try again.
func (h *Host) take(ctx context.Context) error {
	switch {
	case h.stopped != nil:
		return h.stopped
	case h.lost:
		return ErrWriterLost
	case h.writer != nil:
		return nil
	}
	writer, err := h.c.Store.Acquire(ctx)
	if err != nil {
		return err
	}
	h.writer, h.search = writer, true
	return nil
}

// written gives the error of a write of the writer. If the host lost the role, it does no other write, call
// or pass (W-4).
func (h *Host) written(err error) error {
	if errors.Is(err, ErrWriterLost) {
		h.lost, h.writer, h.results = true, nil, nil
	}
	return err
}

// Release returns the role of the writer to the store, for example when the queue is empty and a different
// process can do the next pass. The next Step or Tick takes the role again. If Release gives an error that
// is not ErrWriterLost, call it again with a context that did not end. If the store already took the role back, the second
// call gives ErrWriterLost. The role is then free, and a new Host continues.
func (h *Host) Release(ctx context.Context) error {
	if err := h.turn.lock(ctx); err != nil {
		return err
	}
	defer h.turn.unlock()
	if h.writer == nil {
		return nil
	}
	err := h.writer.Release(ctx)
	if err == nil {
		// A different host can withdraw a value now, so this host keeps no result of a call (G-8). The search of F-9
		// gives a result to the effect.
		h.writer, h.results = nil, nil
	}
	return h.written(err)
}

// queue is the part of Store and of Writer that takes an event.
type queue interface {
	Enqueue(ctx context.Context, id string, make func(sequence int) ([]byte, error)) (bool, error)
}

// enqueue puts an event in the queue with the time of the host and the next sequence (P-2).
func (h *Host) enqueue(ctx context.Context, to queue, id, source, kind string, data json.RawMessage) (bool, int, error) {
	sequence := 0
	queued, err := to.Enqueue(ctx, id, func(next int) ([]byte, error) {
		sequence = next
		return envelope(id, source, kind, h.c.Clock(), next, data)
	})
	return queued, sequence, err
}

// enqueueOwn puts an event of the host in the queue. It needs the role of the writer (W-2).
func (h *Host) enqueueOwn(ctx context.Context, id, kind string, data json.RawMessage) (bool, error) {
	queued, _, err := h.enqueue(ctx, h.writer, id, "host", kind, data)
	return queued, h.written(err)
}

// Submit takes an event from the application, with the members id, source, type and data. The event
// goes into the queue only if intake accepts it (E-3, E-4) and the store has no event with its ID (E-5). It
// needs no role, so it works while a different host is the writer (W-5).
func (h *Host) Submit(ctx context.Context, event []byte) (Status, error) {
	if err := h.turn.lock(ctx); err != nil {
		return Status{}, err
	}
	defer h.turn.unlock()
	if h.stopped != nil {
		return Status{}, h.stopped
	}
	if r := core.Intake(h.c.Declaration, h.c.Graph, h.c.Table, event); r.Status != "ok" {
		return Status{Status: "refused", Refusal: &r}, nil
	}
	var parts struct {
		ID, Source, Type string
		Data             json.RawMessage
	}
	if err := json.Unmarshal(event, &parts); err != nil {
		return Status{}, err
	}
	queued, sequence, err := h.enqueue(ctx, h.c.Store, parts.ID, parts.Source, parts.Type, parts.Data)
	switch {
	case err != nil:
		return Status{}, err
	case !queued:
		return Status{Status: "duplicate"}, nil
	}
	return Status{Status: "queued", Sequence: sequence}, nil
}

// Withdrawal asks for the withdrawal of the value of one field (G-2).
type Withdrawal struct {
	ID    string // An ID of 55 bytes maximum, with no value of a user.
	Field string // The field path.
	// UnknownSources is empty or "erase". A value from an earlier release has no known sources, so each withdrawal
	// erases it. With "erase", the application says that the person saw this and accepted it (G-12).
	UnknownSources string
}

// Withdraw puts the withdrawal of a value in the queue (G-2). The pass of its turn erases each value of the field, and
// each record and each item that the value reached. The application must check the person before this call, and it must
// tell the person the limits of G-12. If the withdrawal erases a value of a different field only because its sources are
// not known, the status is refused with the reason sources-unknown, and the store does not change. Withdraw needs no role.
func (h *Host) Withdraw(ctx context.Context, w Withdrawal) (Status, error) {
	if err := h.turn.lock(ctx); err != nil {
		return Status{}, err
	}
	defer h.turn.unlock()
	if h.stopped != nil {
		return Status{}, h.stopped
	}
	parts := map[string]string{"field": w.Field}
	if w.UnknownSources != "" {
		parts["unknown_sources"] = w.UnknownSources
	}
	data, err := encode(parts)
	if err != nil {
		return Status{}, err
	}
	const source, kind = "host", "withdrawal"
	id := "withdraw-" + w.ID
	event, err := envelope(id, source, kind, h.c.Clock(), 1, data)
	if err != nil || !core.IsWithdrawal(event) {
		return Status{}, errors.New("ottam: the ID, the field path or UnknownSources of a withdrawal is not correct")
	}
	state, err := h.state(ctx)
	if err != nil {
		return Status{}, err
	}
	if r := core.CheckWithdrawal(state, event); r.Reason == "sources-unknown" {
		return Status{Status: "refused", Refusal: &r}, nil
	} else if r.Status != "ok" {
		return Status{}, &Refusal{Operation: "withdraw", Result: r}
	}
	queued, sequence, err := h.enqueue(ctx, h.c.Store, id, source, kind, data)
	switch {
	case err != nil:
		return Status{}, err
	case !queued:
		return Status{Status: "duplicate"}, nil
	}
	return Status{Status: "queued", Sequence: sequence}, nil
}

// withdraw does the withdrawal event of the queue (G-3 to G-8). It gives the new state.
func (h *Host) withdraw(ctx context.Context, state, event []byte, sequence int, key []byte) (Transition, []byte, error) {
	_, records, err := h.c.Store.Read(ctx, KindEvent, KindPass, KindKey, KindEffect, KindDelivery, KindStart)
	if err != nil {
		return Transition{}, nil, err
	}
	var kept, queued []Record
	for _, r := range records {
		switch {
		case r.Kind == KindPass || r.Kind == KindStart:
			kept = append(kept, r)
		case r.Kind == KindEvent && r.Sequence > sequence:
			queued = append(queued, r)
		}
	}
	slices.SortFunc(kept, func(a, b Record) int { return cmp.Compare(a.Sequence, b.Sequence) })
	r := core.Withdraw(h.c.Declaration, h.c.Graph, h.c.Table, state, event, bytesOf(kept), bytesOf(queued), key)
	if r.Status != "ok" {
		h.stopped = &Refusal{Operation: "withdraw", Result: r}
		return Transition{}, nil, h.stopped
	}
	t := transition(sequence, r, key)
	for _, record := range records {
		if _, erased := slices.BinarySearch(r.Erase, record.Sequence); erased {
			t.Erase = append(t.Erase, record.Ref)
		}
	}
	for _, data := range r.Queued {
		var at string
		if err := member(data, "sequence", &at); err != nil {
			return Transition{}, nil, err
		}
		number, err := strconv.Atoi(at)
		if err != nil {
			return Transition{}, nil, err
		}
		ref := Ref{KindEvent, number, 1}
		t.Erase, t.Put = append(t.Erase, ref), append(t.Put, Record{ref, data})
	}
	return t, r.State, nil
}

// bytesOf gives the bytes of the records.
func bytesOf(records []Record) [][]byte {
	out := make([][]byte, 0, len(records))
	for _, r := range records {
		out = append(out, r.Bytes)
	}
	return out
}

// state gives the state of the user (F-13). A store with no committed pass has the first state.
func (h *Host) state(ctx context.Context) ([]byte, error) {
	progress, records, err := h.c.Store.Read(ctx, KindState)
	if err != nil {
		return nil, err
	}
	if progress.Passes == 0 && len(records) == 0 {
		return []byte(firstState), nil
	}
	if len(records) != 1 || records[0].Sequence != progress.Passes {
		return nil, errors.New("ottam: the store does not have the state of the last commit")
	}
	return withSent(records[0].Bytes, progress.Sent)
}

// withSent puts sent in the effects 1 to sent of the last commit (F-13). It changes no other value.
func withSent(state []byte, sent int) ([]byte, error) {
	if sent == 0 {
		return state, nil
	}
	members, raw, records, err := effectRecords(state)
	if err != nil {
		return nil, err
	}
	var last string
	if err := member(state, "sequence", &last); err != nil {
		return nil, err
	}
	found := 0
	for _, r := range records {
		if strconv.Itoa(r.sequence) != last || r.number > sent {
			continue
		}
		found++
		raw[r.at]["state"] = json.RawMessage(`"sent"`)
	}
	if found != sent {
		return nil, errors.New("ottam: the state does not have each effect that the store names as sent")
	}
	if members["effects"], err = encode(raw); err != nil {
		return nil, err
	}
	return encode(members)
}

// State gives the state of the user after the last committed pass (P-6), with the effects that are sent (F-13).
func (h *Host) State(ctx context.Context) ([]byte, error) {
	if err := h.turn.lock(ctx); err != nil {
		return nil, err
	}
	defer h.turn.unlock()
	return h.state(ctx)
}

// View gives the values that a view of the declaration shows, from the state after the last committed pass (J-3). The JSON of
// the result has the members of J-4.
func (h *Host) View(ctx context.Context, view string) (core.Result, error) {
	state, err := h.State(ctx)
	if err != nil {
		return core.Result{}, err
	}
	return core.View(h.c.Declaration, h.c.Graph, h.c.Table, state, view), nil
}

// Reply gives the text of the last reply, while no later event has a pass (Z-6). The JSON of the result has the members of Z-7.
// The second result is false when there is no such reply: the last event is not a reply, or its plan was refused. Call it
// immediately before the page shows the reply.
func (h *Host) Reply(ctx context.Context) (core.Result, bool, error) {
	return h.released(ctx, "reply", "no-reply", core.Reply)
}

// released does an operation that gives the text of the last event. none is the reason code for an event with no such text.
func (h *Host) released(ctx context.Context, name, none string, operation func(declaration, graph, table, state, event []byte) core.Result) (core.Result, bool, error) {
	if err := h.turn.lock(ctx); err != nil {
		return core.Result{}, false, err
	}
	defer h.turn.unlock()
	state, err := h.state(ctx)
	if err != nil {
		return core.Result{}, false, err
	}
	event, ok, err := h.lastEvent(ctx, state)
	if err != nil || !ok {
		return core.Result{}, false, err
	}
	r := operation(h.c.Declaration, h.c.Graph, h.c.Table, state, event)
	if r.Status != "ok" && r.Reason != none {
		return r, false, &Refusal{Operation: name, Result: r}
	}
	return r, r.Status == "ok", nil
}

// Display gives the text of the last display, while no later event has a pass (DS-6). The JSON of the result has the members of DS-7.
// The second result is false when there is no such display: the last event is not a display, or ottam refused it. Call it
// immediately before the page shows the text.
func (h *Host) Display(ctx context.Context) (core.Result, bool, error) {
	return h.released(ctx, "display", "no-display", core.Display)
}

// Context gives the context of one model call from the last event and its state (CX-5). call is a JSON object with the function and
// the current message, and sources is a JSON array with the text of each source that the call needs. Data of the result has the exact
// bytes for the model. A refusal is a result and not an error. The host calls no model. Call Context immediately before the model.
func (h *Host) Context(ctx context.Context, call, sources []byte) (core.Result, error) {
	return h.withLast(ctx, func(state, event []byte) core.Result {
		return core.Context(h.c.Declaration, h.c.Graph, h.c.Table, state, event, call, sources)
	})
}

// ModelOutput checks the output of a model for a context (MT-3). call is a JSON object with the function and the sequence of the
// result of Context, and output has the bytes that the model returned. The JSON of the result has the members of MT-7. A refusal is
// a result and not an error: show the result of Reply. Call ModelOutput immediately before the page shows the text.
func (h *Host) ModelOutput(ctx context.Context, call, output []byte) (core.Result, error) {
	return h.withLast(ctx, func(state, event []byte) core.Result {
		return core.ModelOutput(h.c.Declaration, h.c.Graph, h.c.Table, state, event, call, output)
	})
}

// withLast does an operation of the core on the state and on the event of its last pass.
func (h *Host) withLast(ctx context.Context, operation func(state, event []byte) core.Result) (core.Result, error) {
	if err := h.turn.lock(ctx); err != nil {
		return core.Result{}, err
	}
	defer h.turn.unlock()
	state, err := h.state(ctx)
	if err != nil {
		return core.Result{}, err
	}
	// With no event, the core gives the refusal invalid-event.
	event, _, err := h.lastEvent(ctx, state)
	if err != nil {
		return core.Result{}, err
	}
	return operation(state, event), nil
}

// lastEvent gives the event of the last pass of the state. The store has no event before the first pass and after a withdrawal.
func (h *Host) lastEvent(ctx context.Context, state []byte) ([]byte, bool, error) {
	var last string
	if err := member(state, "sequence", &last); err != nil {
		return nil, false, err
	}
	sequence, err := strconv.Atoi(last)
	if err != nil {
		return nil, false, err
	}
	return h.c.Store.Get(ctx, Ref{KindEvent, sequence, 1})
}

// Edit is an edit of a person in one view.
type Edit struct {
	ID, Source, Type string // The members of the event. Type is an event type of the kind submission.
	Edit             []byte // The edit (J-5), as JSON.
}

// SubmitEdit changes an edit into a submission and sends it as Submit does. If the operation edit refuses it, the status is
// refused, and the store does not change (J-6).
func (h *Host) SubmitEdit(ctx context.Context, e Edit) (Status, error) {
	r := core.Edit(h.c.Declaration, h.c.Graph, h.c.Table, e.Edit)
	if r.Status != "ok" {
		return Status{Status: "refused", Refusal: &r}, nil
	}
	event, err := encode(struct {
		ID     string          `json:"id"`
		Source string          `json:"source"`
		Type   string          `json:"type"`
		Data   json.RawMessage `json:"data"`
	}{e.ID, e.Source, e.Type, r.Data})
	if err != nil {
		return Status{}, err
	}
	return h.Submit(ctx, event)
}

// member reads one member of a JSON object.
func member(object []byte, name string, into any) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(object, &members); err != nil {
		return err
	}
	return json.Unmarshal(members[name], into)
}

// record is one effect record of the state, with the parts that the host reads.
type record struct {
	at, sequence, number         int // The position in the state, and the two numbers of the ID (F-3).
	id, kind, state, declaration string
	request                      json.RawMessage
}

// effectRecords reads the effect records of the state, in the order of the sequences and of the numbers of
// their IDs. It also gives the members of the state and the records as the state has them.
func effectRecords(state []byte) (map[string]json.RawMessage, []map[string]json.RawMessage, []record, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(state, &members); err != nil {
		return nil, nil, nil, err
	}
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(members["effects"], &raw); err != nil {
		return nil, nil, nil, err
	}
	records := make([]record, 0, len(raw))
	for at, item := range raw {
		r := record{at: at, request: item["request"]}
		for name, into := range map[string]*string{"id": &r.id, "kind": &r.kind, "state": &r.state, "declaration": &r.declaration} {
			if err := json.Unmarshal(item[name], into); err != nil {
				return nil, nil, nil, err
			}
		}
		if _, err := fmt.Sscanf(r.id, "e%d-%d", &r.sequence, &r.number); err != nil {
			return nil, nil, nil, errors.New("ottam: the state has an effect with an ID that is not correct")
		}
		records = append(records, r)
	}
	slices.SortFunc(records, func(a, b record) int {
		return cmp.Or(cmp.Compare(a.sequence, b.sequence), cmp.Compare(a.number, b.number))
	})
	return members, raw, records, nil
}

// call gives the call of an effect and, for a delivery, the request that the host records (R-4, T-7).
// Each check of the request occurs here, before the write of sent. Thus no fault of the request can leave
// an effect that is sent and has no call. For an effect of a different declaration, no call occurs (F-10).
func (h *Host) call(r record) (call func() []byte, delivery []byte, err error) {
	switch r.kind {
	case "rank":
		var request json.RawMessage
		if err := member(r.request, "request", &request); err != nil {
			return nil, nil, err
		}
		call = func() []byte { return h.rank(h.c.Graph, h.c.Table, request) }
	case "deliver":
		// T-7: the first release has no delivery channel. The write of sent also records the request.
		delivery = r.request
		call = func() []byte { return []byte(`{"delivery":"delivered"}`) }
	case "calculate":
		// A calculation of an earlier declaration can have no implementation now. Then no call occurs (F-10).
		var id string
		if err := member(r.request, "calculation", &id); err != nil {
			return nil, nil, err
		}
		calculation := h.c.Calculations[id]
		call = func() []byte { return calculation.result(r.request) }
	case "service":
		// A service of an earlier declaration can have no registration now. Then no call occurs (F-10).
		var name string
		if err := member(r.request, "service", &name); err != nil {
			return nil, nil, err
		}
		service := h.c.Services[name]
		call = func() []byte { return service.result(r.request) }
	default:
		return nil, nil, errors.New("ottam: the state has an effect of a kind that the host does not know")
	}
	if r.declaration != h.digest {
		result := `{"call":"none"}`
		switch r.kind {
		case "deliver":
			result = `{"delivery":"unknown"}`
		case "service":
			return unknownAnswer, nil, nil // Q-8
		}
		return func() []byte { return []byte(result) }, nil, nil
	}
	return call, delivery, nil
}

// putResult puts the result event of an effect in the queue (F-6). The queue takes one result for each
// effect (E-5), so a second copy changes nothing. If the store gives an error, the host keeps the result.
func (h *Host) putResult(ctx context.Context, effect string, result []byte) error {
	data, err := encode(struct {
		Effect string          `json:"effect"`
		Result json.RawMessage `json:"result"`
	}{effect, result})
	if err != nil {
		return err
	}
	if _, err := h.enqueueOwn(ctx, "result-"+effect, "effect-result", data); err != nil {
		if !h.lost {
			h.results = append(h.results, kept{id: "result-" + effect, data: data})
		}
		return err
	}
	return nil
}

// recoverSent gives a result to each effect that is sent and has no result event in the store (F-9). A
// rank call occurs again. A delivery and a call of a service do not occur again: their result is unknown. If the store has the
// result event of an effect, the queue does not take the second one (E-5), and nothing changes.
func (h *Host) recoverSent(ctx context.Context, state []byte) error {
	_, _, records, err := effectRecords(state)
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.state != "sent" {
			continue
		}
		call, delivery, err := h.call(r)
		if err != nil {
			return err
		}
		if delivery != nil {
			call = func() []byte { return []byte(`{"delivery":"unknown"}`) }
		}
		if r.kind == "service" {
			call = unknownAnswer // The service possibly did the work, so only a person asks again (Q-6, Q-8).
		}
		if err := h.putResult(ctx, r.id, call()); err != nil {
			return err
		}
	}
	return nil
}

// effects does each effect of the state that has no result: first the effects of F-9 after a new role or
// after a failed write, then each pending effect (F-5). For each pending effect, the host writes sent,
// does the call and puts the result event in the queue (F-4, F-6).
func (h *Host) effects(ctx context.Context, state []byte) error {
	// The host knows these results, so they come before the search of F-9.
	for len(h.results) > 0 {
		if _, err := h.enqueueOwn(ctx, h.results[0].id, "effect-result", h.results[0].data); err != nil {
			return err
		}
		h.results = h.results[1:]
	}
	if h.search {
		if err := h.recoverSent(ctx, state); err != nil {
			return err
		}
		h.search = false
	}
	_, _, records, err := effectRecords(state)
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.state != "pending" {
			continue
		}
		call, delivery, err := h.call(r)
		if err != nil {
			return err
		}
		// The host writes sent before it starts the call (F-4). If the write fails, no call occurs. The
		// store can have the write also after an error, and the call can stop with a panic. In these cases,
		// search stays true, so the next Step does the search of F-9 again.
		h.search = true
		if err := h.written(h.writer.WriteSent(ctx, r.sequence, r.number, delivery)); err != nil {
			return err
		}
		result := call()
		h.search = false
		if err := h.putResult(ctx, r.id, result); err != nil {
			return err
		}
	}
	return nil
}

// checkPending checks a state from the store that has a pending effect, before a call starts (F-5). A state with no pending effect
// needs no check here, because the pass checks it.
func (h *Host) checkPending(state []byte) error {
	_, _, records, err := effectRecords(state)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(records, func(r record) bool { return r.state == "pending" }) {
		return nil
	}
	if r := core.CheckPending(h.c.Declaration, h.c.Graph, h.c.Table, state); r.Status != "ok" {
		h.stopped = &Refusal{Operation: "pass", Result: r}
		return h.stopped
	}
	return nil
}

// Step does the pass of the next event of the queue (P-3) and then the effects of its transition
// (F-5). It takes the role of the writer, if the host does not have it (W-2). The first Step with a new role
// also gives a result to each effect that an earlier writer left with no result (F-9). If a different host has
// the role, the error is ErrWriterBusy. After ErrWriterLost, each later Step gives the same error (W-4).
//
// Step gives false when the queue has no event with no pass. After a failed commit, the store has no part of
// the transition, and the next Step does the pass again from the same state (P-9). A refusal of pass stops the
// loop of the user (P-5): each later call gives the same *Refusal.
func (h *Host) Step(ctx context.Context) (bool, error) {
	if err := h.turn.lock(ctx); err != nil {
		return false, err
	}
	defer h.turn.unlock()
	if err := h.take(ctx); err != nil {
		return false, err
	}
	state, err := h.state(ctx)
	if err != nil {
		return false, err
	}
	// The state before a pass has no pending effect (F-5). This call does the effects that an earlier
	// Step did not complete.
	if err := h.checkPending(state); err != nil {
		return false, err
	}
	if err := h.effects(ctx, state); err != nil {
		return false, err
	}
	if state, err = h.state(ctx); err != nil {
		return false, err
	}
	var last string
	if err := member(state, "sequence", &last); err != nil {
		return false, err
	}
	sequence, err := strconv.Atoi(last)
	if err != nil {
		return false, err
	}
	event, ok, err := h.c.Store.Get(ctx, Ref{KindEvent, sequence + 1, 1})
	if err != nil || !ok {
		return false, err
	}
	// P-13: each new pass gets its own key. rand.Read gives no error: it stops the program if the
	// system has no random source.
	key := make([]byte, 32)
	rand.Read(key)
	if core.IsWithdrawal(event) {
		t, next, err := h.withdraw(ctx, state, event, sequence+1, key)
		if err != nil {
			return false, err
		}
		if err := h.written(h.writer.Commit(ctx, t)); err != nil {
			return false, err
		}
		return true, h.effects(ctx, next)
	}
	// G-8: a suggestion can name a list that a withdrawal erased, and a stale reply or display can have a text that tells an erased value. The
	// pass then gets the event with no step or with no plan.
	late, replaced := core.LateSuggestion(state, event)
	if replaced {
		event = late
	}
	r := core.Pass3(h.c.Declaration, h.c.Graph, h.c.Table, state, event, application{&h.c}, key)
	if r.Status != "ok" {
		h.stopped = &Refusal{Operation: "pass", Result: r}
		return false, h.stopped
	}
	t := transition(sequence+1, r, key)
	if replaced {
		ref := Ref{KindEvent, sequence + 1, 1}
		t.Erase, t.Put = append(t.Erase, ref), append(t.Put, Record{ref, event})
	}
	if err := h.written(h.writer.Commit(ctx, t)); err != nil {
		return false, err
	}
	return true, h.effects(ctx, r.State)
}

// transition gives the records of a pass or of a withdrawal (P-17). The state of the commit before it goes out of the
// store.
func transition(sequence int, r core.Result, key []byte) Transition {
	t := Transition{Sequence: sequence, Effects: len(r.Effects), Put: []Record{
		{Ref{KindState, sequence, 1}, r.State}, {Ref{KindKey, sequence, 1}, key},
	}}
	if r.Start != nil {
		t.Put = append(t.Put, Record{Ref{KindStart, sequence, 1}, r.Start})
	} else {
		t.Put = append(t.Put, Record{Ref{KindPass, sequence, 1}, r.Record})
	}
	if sequence > 1 {
		t.Erase = []Ref{{KindState, sequence - 1, 1}}
	}
	for i, effect := range r.Effects {
		t.Put = append(t.Put, Record{Ref{KindEffect, sequence, i + 1}, effect})
	}
	return t
}

// Tick puts an event in the queue for each timer of the state that is due at the time of the host
// (T-3). It gives the number of the events that went into the queue. The ID of a timer event has the
// ID and the set of its timer, so a second Tick does not queue the event again (E-5). It takes the role of the
// writer as Step does.
func (h *Host) Tick(ctx context.Context) (int, error) {
	if err := h.turn.lock(ctx); err != nil {
		return 0, err
	}
	defer h.turn.unlock()
	if err := h.take(ctx); err != nil {
		return 0, err
	}
	state, err := h.state(ctx)
	if err != nil {
		return 0, err
	}
	var timers []struct{ ID, Type, Due, Set string }
	if err := member(state, "timers", &timers); err != nil {
		return 0, err
	}
	// The byte order of two times is their order in time (N-7).
	now, count := h.c.Clock().UTC().Format("2006-01-02T15:04:05Z"), 0
	for _, timer := range timers {
		if timer.Due > now {
			continue
		}
		data, err := encode(struct {
			Timer string `json:"timer"`
			Set   string `json:"set"`
		}{timer.ID, timer.Set})
		if err != nil {
			return count, err
		}
		queued, err := h.enqueueOwn(ctx, "timer-"+timer.ID+"-"+timer.Set, timer.Type, data)
		if err != nil {
			return count, err
		}
		if queued {
			count++
		}
	}
	return count, nil
}

// Run does Tick and Step until no timer is due and the queue has no event with no pass. It keeps the role of
// the writer. Release returns it.
func (h *Host) Run(ctx context.Context) error {
	for {
		due, err := h.Tick(ctx)
		if err != nil {
			return err
		}
		stepped := false
		for {
			ok, err := h.Step(ctx)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			stepped = true
		}
		if due == 0 && !stepped {
			return nil
		}
	}
}

// Replay does the replay of the core that the records of the store need, with the files of the configuration: replay-4
// after a withdrawal (G-9), replay-3 for a store with a record/3 (V-10), replay-2 for a store with a key (Y-11), and
// replay in each other case (Y-2). It calls no application and does no effect.
func (h *Host) Replay(ctx context.Context) (core.Result, error) {
	if err := h.turn.lock(ctx); err != nil {
		return core.Result{}, err
	}
	defer h.turn.unlock()
	// One read gives the kinds and the last commit, so a pass of a different host during the replay changes nothing here.
	progress, records, err := h.c.Store.Read(ctx, KindEvent, KindPass, KindKey, KindStart)
	if err != nil {
		return core.Result{}, err
	}
	return replay(append([][]byte{h.c.Declaration, h.c.Graph, h.c.Table}, h.c.Earlier...), records, progress.Passes)
}

// Pass is one committed pass: its event and its pass record.
type Pass struct {
	Event  []byte
	Record []byte
}

// Passes gives each committed pass of a store, in the order of the sequence. It needs no host. A pass that a withdrawal
// erased is not there, and a withdrawal is not a pass (G-8).
func Passes(ctx context.Context, store Store) ([]Pass, error) {
	_, records, err := store.Read(ctx, KindEvent, KindPass, KindStart)
	if err != nil {
		return nil, err
	}
	joined, err := passes(records)
	if err != nil {
		return nil, err
	}
	out := make([]Pass, 0, len(joined))
	for _, p := range joined {
		out = append(out, p.Pass)
	}
	return out, nil
}

// numbered is a pass with its sequence.
type numbered struct {
	Pass
	sequence int
}

// passes joins each pass record with its event. In a store with no start record, each sequence has its pass.
func passes(records []Record) ([]numbered, error) {
	events, out := map[int][]byte{}, []numbered{}
	starts := len(kindsOf(records, KindStart)) > 0
	for _, r := range records {
		switch r.Kind {
		case KindEvent:
			events[r.Sequence] = r.Bytes
		case KindPass:
			event, ok := events[r.Sequence]
			if !ok || (!starts && r.Sequence != len(out)+1) {
				return nil, errors.New("ottam: the store does not have each event and each record of its passes")
			}
			out = append(out, numbered{Pass{Event: event, Record: r.Bytes}, r.Sequence})
		}
	}
	return out, nil
}

// CheckCalculations runs each calculation with a current result again, and it compares the bytes of the two
// values (M-9). It gives the IDs of the calculations whose value is different, in byte order. A result of
// an earlier declaration is not current, so the check does not read it. The check changes nothing in the store.
func (h *Host) CheckCalculations(ctx context.Context) ([]string, error) {
	if err := h.turn.lock(ctx); err != nil {
		return nil, err
	}
	defer h.turn.unlock()
	state, err := h.state(ctx)
	if err != nil {
		return nil, err
	}
	var held struct {
		Facts        []struct{ Field, Revision, Value string }
		Calculations []struct {
			ID, Declaration, Status, Value string
			Inputs                         []struct{ Field, Revision string }
			Lists                          []core.CalculationList
		}
	}
	if err := json.Unmarshal(state, &held); err != nil {
		return nil, err
	}
	different := []string{}
	for _, entry := range held.Calculations {
		if entry.Status != "current" || entry.Declaration != h.digest {
			continue
		}
		calculation, inputs := h.c.Calculations[entry.ID], []core.CalculationInput{}
		// The entry is current, so the facts have the revisions of its inputs (M-4).
		for _, in := range entry.Inputs {
			for _, fact := range held.Facts {
				if fact.Field == in.Field && fact.Revision == in.Revision {
					inputs = append(inputs, core.CalculationInput{Field: in.Field, Revision: in.Revision, Value: fact.Value})
				}
			}
		}
		request := core.CalculationRequest(entry.ID, calculation.Digest, inputs, entry.Lists...)
		stored, err := encode(map[string]string{"value": entry.Value})
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(calculation.result(request), stored) {
			different = append(different, entry.ID)
		}
	}
	return different, nil
}
