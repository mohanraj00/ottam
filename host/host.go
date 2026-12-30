package host

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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

	Decide    Call            // The decision on the admission of a value (A-8).
	Authorize Call            // The decision on the actor and the tenant of an action (U-3).
	Scripts   map[string]Call // The script of each task, with the ID of the task as its name (K-4).

	Store Store            // The store of the user.
	Clock func() time.Time // The clock of the host (P-2, T-3). The core reads no clock.
}

// Refusal is a refusal of a core operation that stops the host: a refusal of start (H-3) or of pass (P-5).
type Refusal struct {
	Operation string // "start" or "pass".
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
	Refusal  *core.Result // Only with the status refused: the refusal of intake (E-3).
}

// Host is the loop of one user in one process.
type Host struct {
	mu      sync.Mutex
	c       Config
	stopped error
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

func (a application) Decide(input []byte) []byte    { return call(a.c.Decide, input) }
func (a application) Authorize(input []byte) []byte { return call(a.c.Authorize, input) }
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
func Start(c Config) (*Host, error) {
	if c.Store == nil || c.Clock == nil {
		return nil, errors.New("ottam: the host needs a store and a clock")
	}
	// The host keeps its own copy of each file and of the scripts. Thus a change of a buffer of the caller
	// after the start cannot change the declaration that the activation record names (H-2).
	c.Activation, c.Declaration = bytes.Clone(c.Activation), bytes.Clone(c.Declaration)
	c.Graph, c.Table = bytes.Clone(c.Graph), bytes.Clone(c.Table)
	c.Scripts = maps.Clone(c.Scripts)
	scripts := make([]string, 0, len(c.Scripts))
	for name, script := range c.Scripts {
		if script != nil {
			scripts = append(scripts, name)
		}
	}
	if r := core.Start(c.Activation, c.Declaration, c.Graph, c.Table, scripts); r.Status != "ok" {
		return nil, &Refusal{Operation: "start", Result: r}
	}
	return &Host{c: c, rank: localRank}, nil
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

// enqueue puts an event in the queue with the time of the host and the next sequence (P-2).
func (h *Host) enqueue(id, source, kind string, data json.RawMessage) (bool, int, error) {
	sequence := 0
	queued, err := h.c.Store.Enqueue(id, func(next int) ([]byte, error) {
		sequence = next
		return envelope(id, source, kind, h.c.Clock(), next, data)
	})
	return queued, sequence, err
}

// Submit takes an event from the application, with the members id, source, type and data. The event
// goes into the queue only if intake accepts it (E-3, E-4) and the store has no event with its ID (E-5).
func (h *Host) Submit(event []byte) (Status, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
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
	queued, sequence, err := h.enqueue(parts.ID, parts.Source, parts.Type, parts.Data)
	switch {
	case err != nil:
		return Status{}, err
	case !queued:
		return Status{Status: "duplicate"}, nil
	}
	return Status{Status: "queued", Sequence: sequence}, nil
}

// state gives the state of the user. A store with no committed pass has the first state.
func (h *Host) state() ([]byte, error) {
	state, err := h.c.Store.State()
	if err == nil && state == nil {
		state = []byte(firstState)
	}
	return state, err
}

// State gives the state of the user after the last committed pass (P-6).
func (h *Host) State() ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state()
}

// member reads one member of a JSON object.
func member(object []byte, name string, into any) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(object, &members); err != nil {
		return err
	}
	return json.Unmarshal(members[name], into)
}

// number gives the number of an effect in its pass, from its ID (F-3).
func number(id string) int {
	n, _ := strconv.Atoi(id[strings.LastIndex(id, "-")+1:])
	return n
}

// effects does each pending effect of the state, in the order of the pass that made them (F-5). For
// each effect, the host writes sent, does the call and puts the result event in the queue (F-4, F-6).
func (h *Host) effects(state []byte) error {
	// The effect of a kept result is sent, so no later call does it again. The queue takes one result
	// for each effect (E-5), so a second copy changes nothing.
	for len(h.results) > 0 {
		if _, _, err := h.enqueue(h.results[0].id, "host", "effect-result", h.results[0].data); err != nil {
			return err
		}
		h.results = h.results[1:]
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(state, &members); err != nil {
		return err
	}
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(members["effects"], &records); err != nil {
		return err
	}
	type pending struct {
		at       int
		id, kind string
		request  json.RawMessage
	}
	var todo []pending
	for at, record := range records {
		var id, kind, status string
		for name, into := range map[string]*string{"id": &id, "kind": &kind, "state": &status} {
			if err := json.Unmarshal(record[name], into); err != nil {
				return err
			}
		}
		if status == "pending" {
			todo = append(todo, pending{at: at, id: id, kind: kind, request: record["request"]})
		}
	}
	slices.SortFunc(todo, func(a, b pending) int { return number(a.id) - number(b.id) })
	for _, effect := range todo {
		records[effect.at]["state"] = json.RawMessage(`"sent"`)
		list, err := encode(records)
		if err != nil {
			return err
		}
		members["effects"] = list
		sent, err := encode(members)
		if err != nil {
			return err
		}
		// Each check of the request comes before the write of sent. Thus no fault of the request can
		// leave an effect that is sent and has no call.
		var delivery []byte
		var call func() []byte
		switch effect.kind {
		case "rank":
			var request json.RawMessage
			if err := member(effect.request, "request", &request); err != nil {
				return err
			}
			call = func() []byte { return h.rank(h.c.Graph, h.c.Table, request) }
		case "deliver":
			// T-7: the first release has no delivery channel. The write of sent also records the request.
			delivery = effect.request
			call = func() []byte { return []byte(`{"delivery":"delivered"}`) }
		default:
			return errors.New("ottam: the state has an effect of a kind that the host does not know")
		}
		// The host writes sent before it starts the call (F-4). If the write fails, no call occurs.
		if err := h.c.Store.WriteSent(sent, delivery); err != nil {
			return err
		}
		result := call()
		data, err := encode(struct {
			Effect string          `json:"effect"`
			Result json.RawMessage `json:"result"`
		}{effect.id, result})
		if err != nil {
			return err
		}
		if _, _, err := h.enqueue("result-"+effect.id, "host", "effect-result", data); err != nil {
			h.results = append(h.results, kept{id: "result-" + effect.id, data: data})
			return err
		}
	}
	return nil
}

// Step does the pass of the next event of the queue (P-3) and then the effects of its transition
// (F-5). It gives false when the queue has no event with no pass. After a failed commit, the store
// has no part of the transition, and the next Step does the pass again from the same state (P-9).
// A refusal of pass stops the loop of the user (P-5): each later call gives the same *Refusal.
func (h *Host) Step() (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped != nil {
		return false, h.stopped
	}
	state, err := h.state()
	if err != nil {
		return false, err
	}
	// The state before a pass has no pending effect (F-5). This call does the effects that an earlier
	// Step did not complete.
	if err := h.effects(state); err != nil {
		return false, err
	}
	if state, err = h.state(); err != nil {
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
	event, ok, err := h.c.Store.Queued(sequence + 1)
	if err != nil || !ok {
		return false, err
	}
	// P-13: each new pass gets its own key. rand.Read gives no error: it stops the program if the
	// system has no random source.
	key := make([]byte, 32)
	rand.Read(key)
	r := core.Pass2(h.c.Declaration, h.c.Graph, h.c.Table, state, event, application{&h.c}, key)
	if r.Status != "ok" {
		h.stopped = &Refusal{Operation: "pass", Result: r}
		return false, h.stopped
	}
	if err := h.c.Store.Commit(Transition{Sequence: sequence + 1, State: r.State, Effects: r.Effects, Record: r.Record, Key: key}); err != nil {
		return false, err
	}
	return true, h.effects(r.State)
}

// Tick puts an event in the queue for each timer of the state that is due at the time of the host
// (T-3). It gives the number of the events that went into the queue. The ID of a timer event has the
// ID and the set of its timer, so a second Tick does not queue the event again (E-5).
func (h *Host) Tick() (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped != nil {
		return 0, h.stopped
	}
	state, err := h.state()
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
		queued, _, err := h.enqueue("timer-"+timer.ID+"-"+timer.Set, "host", timer.Type, data)
		if err != nil {
			return count, err
		}
		if queued {
			count++
		}
	}
	return count, nil
}

// Run does Tick and Step until no timer is due and the queue has no event with no pass.
func (h *Host) Run() error {
	for {
		due, err := h.Tick()
		if err != nil {
			return err
		}
		stepped := false
		for {
			ok, err := h.Step()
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

// Replay does the operation replay-2 of the core on each committed pass of the store (Y-11), with the
// files of the configuration. The range starts at the first pass that has a key. For a store with no key,
// for example a store that only the release v0.1.0 wrote, it does the operation replay (Y-2). It calls no
// application and does no effect.
func (h *Host) Replay() (core.Result, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	passes, err := h.c.Store.Passes()
	if err != nil {
		return core.Result{}, err
	}
	events, records := make([][]byte, 0, len(passes)), make([][]byte, 0, len(passes))
	for _, pass := range passes {
		events, records = append(events, pass.Event), append(records, pass.Record)
	}
	files := [][]byte{h.c.Declaration, h.c.Graph, h.c.Table}
	kept, err := h.c.Store.Keys()
	if err != nil {
		return core.Result{}, err
	}
	if len(kept) == 0 {
		return core.Replay(files, events, records), nil
	}
	// A lost key gives a refusal: the number of the keys or the form of an earlier record is not correct.
	keys := make([][]byte, 0, len(kept))
	for _, k := range kept {
		keys = append(keys, k.Key)
	}
	after := strconv.Itoa(kept[0].Sequence - 1)
	return core.Replay2(files, events, records, []byte(after), keys), nil
}
