package observe

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

// O-1, O-2: only the closed codes and duration leave the recorder. One terminal result wins.
func TestReport(t *testing.T) {
	r := newTestRecorder(t, 4, time.Minute)
	now := time.Now()
	r.now = func() time.Time { return now }
	first := r.Begin(Queue)
	now = now.Add(10 * time.Nanosecond)
	second := r.Begin(Commit)
	now = now.Add(20 * time.Nanosecond)
	first.End(OK)
	first.End(Refused)
	second.End(Outstanding)
	second.End(Result(255))
	r.Begin(Stage(255)).End(OK)
	got, err := json.Marshal(r.Snapshot())
	want := `{"version":1,"entries":[{"stage":1,"result":2,"elapsed_ns":30},{"stage":3,"result":1,"elapsed_ns":20}],"discarded":0}`
	if err != nil || string(got) != want {
		t.Fatalf("report = %s, %v; want %s", got, err, want)
	}
	second.End(Timeout)
	if got := r.Snapshot().Entries[1]; got.Result != Timeout || got.ElapsedNS != 20 {
		t.Fatalf("terminal entry = %+v", got)
	}
}

// O-3: a full ring and the end of retention each remove an entry, also if it is outstanding.
// A late end must not change the reused slot. The count saturates.
func TestBounds(t *testing.T) {
	r := newTestRecorder(t, 2, time.Second)
	now := time.Now()
	r.now = func() time.Time { return now }
	old := r.Begin(Queue)
	now = now.Add(time.Millisecond)
	r.Begin(Admission).End(Refused)
	now = now.Add(time.Millisecond)
	current := r.Begin(Effect)
	old.End(OK)
	want := []Entry{{Stage: Admission, Result: Refused}, {Stage: Effect, Result: Outstanding}}
	if got := r.Snapshot(); got.Discarded != 1 || !reflect.DeepEqual(got.Entries, want) {
		t.Fatalf("after overwrite: %+v", got)
	}
	now = now.Add(time.Second - time.Millisecond)
	if got := r.Snapshot(); got.Discarded != 2 || len(got.Entries) != 1 || got.Entries[0].ElapsedNS != int64(time.Second-time.Millisecond) {
		t.Fatalf("after expiry: %+v", got)
	}
	now = now.Add(time.Millisecond)
	current.End(Recovered)
	if got := r.Snapshot(); got.Discarded != 3 || len(got.Entries) != 0 {
		t.Fatalf("after late result: %+v", got)
	}
	r.discarded = math.MaxUint64
	r.Begin(Render)
	now = now.Add(time.Second)
	if got := r.Snapshot(); got.Discarded != math.MaxUint64 || len(got.Entries) != 0 {
		t.Fatalf("after count saturation: %+v", got)
	}
}

// O-4: a disabled and a closed observer can receive the same calls as an enabled observer.
func TestUnavailable(t *testing.T) {
	var disabled *Recorder
	for _, r := range []*Recorder{disabled, newTestRecorder(t, 1, time.Minute)} {
		a := r.Begin(Commit)
		r.Close()
		a.End(OK)
		r.Begin(Replay).End(OK)
		if got := r.Snapshot(); len(got.Entries) != 0 || got.Discarded != 0 {
			t.Fatalf("unavailable report: %+v", got)
		}
	}
	for _, n := range []int{0, -1, MaxEntries + 1} {
		if r, err := New(n, time.Minute); r != nil || err == nil {
			t.Fatalf("accepted size %d", n)
		}
	}
	for _, d := range []time.Duration{0, -1, MaxRetention + 1} {
		if r, err := New(1, d); r != nil || err == nil {
			t.Fatalf("accepted retention %v", d)
		}
	}
}

func newTestRecorder(t *testing.T, n int, d time.Duration) *Recorder {
	t.Helper()
	r, err := New(n, d)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
