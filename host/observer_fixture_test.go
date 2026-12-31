package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/host/observe"
)

// observerMeter times the same operation in the baseline and observed trials. The recorder gets only
// the stage and result. The independent timings also include the work of the recorder.
type observerSample struct {
	stage   observe.Stage
	result  observe.Result
	elapsed time.Duration
}

type observerMeter struct {
	recorder *observe.Recorder
	samples  []observerSample
}

func (m *observerMeter) begin(stage observe.Stage) func(observe.Result) {
	start := time.Now()
	a := m.recorder.Begin(stage)
	return func(result observe.Result) {
		a.End(result)
		m.samples = append(m.samples, observerSample{stage, result, time.Since(start)})
	}
}

func observerFailure(err error) observe.Result {
	switch {
	case err == nil:
		return observe.OK
	case errors.Is(err, context.DeadlineExceeded):
		return observe.Timeout
	case errors.Is(err, context.Canceled):
		return observe.Aborted
	case errors.Is(err, errStop):
		return observe.Unknown
	default:
		return observe.Failed
	}
}

// observerDisk adds timing around the actual store transaction. It has two one-time faults before a
// write. The disk of the recovery tests gives the stop after the write of sent (F-9).
type observerDisk struct {
	*disk
	meter         *observerMeter
	cancelQueue   bool
	timeoutCommit bool
}

func (d *observerDisk) Enqueue(ctx context.Context, id string, makeEvent func(int) ([]byte, error)) (bool, error) {
	if d.cancelQueue {
		d.cancelQueue = false
		return false, context.Canceled
	}
	return d.disk.Enqueue(ctx, id, makeEvent)
}

func (d *observerDisk) Acquire(ctx context.Context) (Writer, error) {
	w, err := d.disk.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return &observerWriter{Writer: w, disk: d}, nil
}

type observerWriter struct {
	Writer
	disk *observerDisk
}

func (w *observerWriter) Commit(ctx context.Context, tr Transition) (err error) {
	end := w.disk.meter.begin(observe.Commit)
	defer func() { end(observerFailure(err)) }()
	if w.disk.timeoutCommit {
		w.disk.timeoutCommit = false
		return context.DeadlineExceeded
	}
	return w.Writer.Commit(ctx, tr)
}

func (w *observerWriter) WriteSent(ctx context.Context, sequence, number int, delivery []byte) error {
	if delivery == nil {
		return w.Writer.WriteSent(ctx, sequence, number, delivery)
	}
	// The synthetic process always stops after this write. A write of sent alone is not evidence of
	// delivery. The next process uses the retained store to reconcile the result.
	end := w.disk.meter.begin(observe.Effect)
	err := w.Writer.WriteSent(ctx, sequence, number, delivery)
	end(observe.Unknown)
	return err
}

func observerRank(h *Host, meter *observerMeter) {
	rank := h.rank
	h.rank = func(graph, table, request []byte) []byte {
		end := meter.begin(observe.Rank)
		result := rank(graph, table, request)
		var status string
		if member(result, "status", &status) == nil && status == "ok" {
			end(observe.OK)
		} else {
			end(observe.Refused)
		}
		return result
	}
}

// observerTrial uses the actual host, the same declaration and the same independent expectations in
// all modes. No observer result is used to decide what happens next.
func observerTrial(t *testing.T, meter *observerMeter) (time.Duration, [][]byte) {
	t.Helper()
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	disk := &observerDisk{disk: &disk{Memory: &Memory{}}, meter: meter, cancelQueue: true}
	told := ""
	c := reminder(t, disk, &now, &told)
	decisions, scripts := 0, 0
	c.Decide = func(input []byte) []byte {
		end := meter.begin(observe.Admission)
		decisions++
		var value string
		if member(input, "value", &value) == nil && value == "South" {
			end(observe.Refused)
			return []byte(`{"decision":"refuse","code":"policy"}`)
		}
		end(observe.OK)
		return []byte(`{"decision":"admit"}`)
	}
	script := c.Scripts["renew"]
	c.Scripts["renew"] = func(input []byte) []byte {
		scripts++
		return script(input)
	}
	h := start(t, c)
	observerRank(h, meter)
	send := func(event, want string, wantErr error) {
		t.Helper()
		end := meter.begin(observe.Queue)
		status, err := h.Submit(ctx, []byte(event))
		result := observerFailure(err)
		switch status.Status {
		case "refused":
			result = observe.Refused
		case "duplicate":
			result = observe.Duplicate
		}
		end(result)
		if status.Status != want || !errors.Is(err, wantErr) {
			t.Fatalf("intake = %q, %v; want %q, %v", status.Status, err, want, wantErr)
		}
	}
	trialStart := time.Now()
	send(form, "", context.Canceled)
	send(form, "queued", nil)
	send(form, "duplicate", nil)
	send(`{}`, "refused", nil)
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	edit := `{"id":"edit-1","source":"desk-app","type":"member-form","data":{"proposals":[{"id":"p3","field":"member.branch","value":"South","source":"user"}],"confirms":[]}}`
	send(edit, "queued", nil)
	disk.timeoutCommit = true
	if ok, err := h.Step(ctx); ok || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v, %v", ok, err)
	}
	if p, err := disk.Passes(); err != nil || len(p) != 2 {
		t.Fatalf("the timeout wrote a pass: %d, %v", len(p), err)
	}
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	passes, err := disk.Passes()
	if err != nil || len(passes) != 3 || read(t, passes[2].Record, "admission").([]any)[0].(map[string]any)["result"] != "refused" {
		t.Fatalf("the edit did not give one refusal: %d, %v", len(passes), err)
	}
	send(action, "queued", nil)
	disk.arm(2, true) // The action commit and the write of sent for its delivery.
	if done, err := h.Step(ctx); !done || !errors.Is(err, errStop) {
		t.Fatalf("stop = %v, %v", done, err)
	}
	if len(disk.Deliveries()) != 1 || told != "" {
		t.Fatal("the stop did not leave one delivery with no result")
	}
	disk.boot(0, false)
	endRecovery := meter.begin(observe.Recovery)
	h = start(t, c)
	observerRank(h, meter)
	if err := h.Run(ctx); err != nil {
		endRecovery(observerFailure(err))
		t.Fatal(err)
	}
	endRecovery(observe.Recovered)
	if told != "unknown" || len(disk.Deliveries()) != 1 {
		t.Fatalf("recovery gave %q and %d delivery records", told, len(disk.Deliveries()))
	}
	// The first result wins (E-5, F-9). The earlier process gives a late result with the same event ID.
	endLate := meter.begin(observe.Queue)
	queued, err := h.enqueueOwn(ctx, "result-e4-1", "effect-result", []byte(`{"effect":"e4-1","result":{"delivery":"delivered"}}`))
	if queued || err != nil {
		t.Fatalf("late result = %v, %v", queued, err)
	}
	endLate(observe.Duplicate)
	state := storeState(t, disk.Memory)
	if read(t, state, "facts").([]any)[0].(map[string]any)["value"] != "North" ||
		read(t, state, "facts").([]any)[0].(map[string]any)["revision"] != "1" ||
		!taskCompleted(t, disk.Memory) ||
		len(read(t, state, "notifications").([]any)) != 0 {
		t.Fatalf("unexpected final state: %s", state)
	}
	passes, err = disk.Passes()
	if err != nil || len(passes) != 5 || decisions != 4 || scripts != 2 {
		t.Fatalf("passes %d, decisions %d, scripts %d, error %v", len(passes), decisions, scripts, err)
	}
	beforeWrites := disk.writes
	endReplay := meter.begin(observe.Replay)
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 5 {
		endReplay(observe.Failed)
		t.Fatalf("replay = %s, %v", replay.JSON(), err)
	}
	endReplay(observe.OK)
	elapsed := time.Since(trialStart)
	if disk.writes != beforeWrites || decisions != 4 || scripts != 2 || len(disk.Deliveries()) != 1 {
		t.Fatal("replay did an application call or a write")
	}
	// Compare the state and each record between modes. Per-pass keys and event tags are random by P-13.
	// Each individual replay verifies its original tag and exact input, before this comparison.
	records := [][]byte{state, replay.JSON()}
	for _, p := range passes {
		var record map[string]json.RawMessage
		if err := json.Unmarshal(p.Record, &record); err != nil {
			t.Fatal(err)
		}
		delete(record, "event_tag")
		data, err := encode(record)
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, p.Event, data)
	}
	return elapsed, records
}

// O-1 to O-4: the expected sequence follows E-5, A-8, P-9, R-2, F-9, K-7 and Y-12.
func TestObserverHostFixture(t *testing.T) {
	_, baseline := observerTrial(t, &observerMeter{})
	r, err := observe.New(64, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	meter := &observerMeter{recorder: r}
	_, observed := observerTrial(t, meter)
	if !reflect.DeepEqual(baseline, observed) {
		t.Fatal("the observation changed the state or a pass")
	}
	want := []observe.Entry{
		{Stage: observe.Queue, Result: observe.Aborted},
		{Stage: observe.Queue, Result: observe.OK},
		{Stage: observe.Queue, Result: observe.Duplicate},
		{Stage: observe.Queue, Result: observe.Refused},
		{Stage: observe.Admission, Result: observe.OK},
		{Stage: observe.Admission, Result: observe.OK},
		{Stage: observe.Commit, Result: observe.OK},
		{Stage: observe.Rank, Result: observe.OK},
		{Stage: observe.Commit, Result: observe.OK},
		{Stage: observe.Queue, Result: observe.OK},
		{Stage: observe.Admission, Result: observe.Refused},
		{Stage: observe.Commit, Result: observe.Timeout},
		{Stage: observe.Admission, Result: observe.Refused},
		{Stage: observe.Commit, Result: observe.OK},
		{Stage: observe.Queue, Result: observe.OK},
		{Stage: observe.Commit, Result: observe.OK},
		{Stage: observe.Effect, Result: observe.Unknown},
		{Stage: observe.Recovery, Result: observe.Recovered},
		{Stage: observe.Commit, Result: observe.OK},
		{Stage: observe.Queue, Result: observe.Duplicate},
		{Stage: observe.Replay, Result: observe.OK},
	}
	report := r.Snapshot()
	if report.Discarded != 0 || len(report.Entries) != len(want) {
		t.Fatalf("report = %+v", report)
	}
	for i, entry := range report.Entries {
		if entry.ElapsedNS < 0 || entry.Stage != want[i].Stage || entry.Result != want[i].Result {
			t.Fatalf("entry %d = %+v; want %+v", i, entry, want[i])
		}
	}
	// No marker from the host may enter a report, including known synthetic identifiers and errors.
	data, err := json.Marshal(report)
	if err != nil || bytes.Contains(data, []byte("LIB0042")) || bytes.Contains(data, []byte("North")) ||
		bytes.Contains(data, []byte("result-e4-1")) || bytes.Contains(data, []byte("policy")) || bytes.Contains(data, []byte(errStop.Error())) {
		t.Fatalf("report has a marker: %s, %v", data, err)
	}
	// Failure of the diagnostics storage (closed) does not prevent the operations. A one-entry ring
	// also drops all but its newest attempt, with the same final result.
	for _, capacity := range []int{1, 64} {
		failed, err := observe.New(capacity, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if capacity == 64 {
			failed.Close()
		}
		_, records := observerTrial(t, &observerMeter{recorder: failed})
		if !reflect.DeepEqual(baseline, records) {
			t.Fatal("failed observer changed a host result")
		}
		got := failed.Snapshot()
		if capacity == 1 && (got.Discarded != uint64(len(want)-1) || len(got.Entries) != 1) {
			t.Fatalf("truncated report = %+v", got)
		}
		if capacity == 64 && (got.Discarded != 0 || len(got.Entries) != 0) {
			t.Fatalf("closed report = %+v", got)
		}
	}
}

// M-5, M-9: successful and failed local calculation calls are distinct. Replay calls neither.
func TestObserverCalculation(t *testing.T) {
	r, err := observe.New(64, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	calls, store := 0, &Memory{}
	c := shop(t, store, &calls)
	calc := c.Calculations["delivery-price"]
	run := calc.Run
	calc.Run = func(request []byte) (string, error) {
		a := r.Begin(observe.Calculation)
		if calls == 1 {
			calls++
			a.End(observe.Failed)
			return "", errors.New("synthetic private error")
		}
		value, err := run(request)
		a.End(observerFailure(err))
		return value, err
	}
	c.Calculations["delivery-price"] = calc
	h := start(t, c)
	submit(t, h, order("form-1", "weight", "2", "zone", "4"), "queued")
	if err := h.Run(ctx); err != nil || shownPrice(t, h) != "current 6.00" || calls != 1 {
		t.Fatalf("calculation gave %v, with %d calls", err, calls)
	}
	submit(t, h, order("form-2", "zone", "5"), "queued")
	if err := h.Run(ctx); err != nil || shownPrice(t, h) != "failed calculation-failed" || calls != 2 {
		t.Fatalf("failed calculation gave %v with %d calls", err, calls)
	}
	passes, _ := store.Passes()
	replay, err := h.Replay(ctx)
	if err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) || calls != 2 {
		t.Fatalf("replay = %s, %v, calls = %d", replay.JSON(), err, calls)
	}
	got := r.Snapshot()
	if len(got.Entries) != 2 || got.Entries[0].Stage != observe.Calculation || got.Entries[0].Result != observe.OK ||
		got.Entries[1].Stage != observe.Calculation || got.Entries[1].Result != observe.Failed {
		t.Fatalf("calculation report = %+v", got)
	}
}

// TestObserverMeasurement has a fixed workload and sample size specified in observe/README.md. It
// is opt-in to keep the normal test slot short. All pairs and all attempts are included in the table.
func TestObserverMeasurement(t *testing.T) {
	if os.Getenv("OTTAM_OBSERVER_MEASURE") != "1" {
		t.Skip("measurement is opt-in")
	}
	// The control of the trial has no recorder in either mode.
	control := os.Getenv("OTTAM_OBSERVER_CONTROL") == "1"
	const pairs = 60
	type key struct {
		stage  observe.Stage
		result observe.Result
	}
	all := [2]map[key][]time.Duration{make(map[key][]time.Duration), make(map[key][]time.Duration)}
	for i := range pairs {
		for _, mode := range []int{i % 2, 1 - i%2} {
			meter := &observerMeter{}
			if mode == 1 && !control {
				var err error
				meter.recorder, err = observe.New(64, time.Minute)
				if err != nil {
					t.Fatal(err)
				}
			}
			elapsed, _ := observerTrial(t, meter)
			all[mode][key{}] = append(all[mode][key{}], elapsed)
			for _, sample := range meter.samples {
				k := key{sample.stage, sample.result}
				all[mode][k] = append(all[mode][k], sample.elapsed)
			}
			if mode == 1 && !control {
				report := meter.recorder.Snapshot()
				if report.Discarded != 0 || len(report.Entries) != len(meter.samples) {
					t.Fatalf("pair %d lost observations: %+v", i, report)
				}
			}
		}
	}
	keys := make([]key, 0, len(all[0]))
	for k := range all[0] {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].stage != keys[j].stage {
			return keys[i].stage < keys[j].stage
		}
		return keys[i].result < keys[j].result
	})
	fmt.Println("stage result mode n total_ns p50_ns p95_ns")
	for _, k := range keys {
		if len(all[0][k]) != len(all[1][k]) {
			t.Fatalf("stage %d result %d: modes have different counts", k.stage, k.result)
		}
		for mode := range 2 {
			v := all[mode][k]
			sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
			var total time.Duration
			for _, d := range v {
				total += d
			}
			fmt.Printf("%d %d %d %d %d %d %d\n", k.stage, k.result, mode, len(v), total.Nanoseconds(), percentile(v, 50).Nanoseconds(), percentile(v, 95).Nanoseconds())
		}
	}
	normal, observed := percentile(all[0][key{}], 95), percentile(all[1][key{}], 95)
	fmt.Printf("complete sequence p95 overhead = %.2f%%\n", 100*(float64(observed)/float64(normal)-1))
}

func percentile(sorted []time.Duration, p int) time.Duration {
	return sorted[(p*len(sorted)+99)/100-1]
}
