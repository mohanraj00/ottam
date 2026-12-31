// Package observe holds bounded, process-local diagnostics for the host (O-1 to O-4).
package observe

import (
	"errors"
	"math"
	"sync"
	"time"
)

// Stage and Result have the closed codes of O-1 and O-2.
type Stage uint8

const (
	Queue Stage = iota + 1
	Admission
	Commit
	Rank
	Calculation
	Effect
	Replay
	Render
	Recovery
)

type Result uint8

const (
	Outstanding Result = iota + 1
	OK
	Refused
	Timeout
	Aborted
	Failed
	Unknown
	Recovered
	Duplicate
)

// These are implementation limits. A host selects its own smaller limits before use (O-3).
const (
	MaxEntries   = 1024
	MaxRetention = 24 * time.Hour
)

// Entry contains only the closed codes and the monotonic elapsed time in nanoseconds.
type Entry struct {
	Stage     Stage  `json:"stage"`
	Result    Result `json:"result"`
	ElapsedNS int64  `json:"elapsed_ns"`
}

// Report is a copy of the entries, without the starts or the internal attempt references.
type Report struct {
	Version   uint8   `json:"version"`
	Entries   []Entry `json:"entries"`
	Discarded uint64  `json:"discarded"`
}

type slot struct {
	entry  Entry
	start  time.Time
	serial uint64
}

// Recorder is a fixed-size ring. The zero value and a nil Recorder are disabled. It has no application
// callback and no store or network dependency. All methods are safe in concurrent calls.
type Recorder struct {
	mu        sync.Mutex
	slots     []slot
	first     int
	size      int
	serial    uint64
	discarded uint64
	retention time.Duration
	now       func() time.Time // time.Now; a test can set this before use.
}

// New makes a recorder that retains at most capacity entries for at most retention since their start.
func New(capacity int, retention time.Duration) (*Recorder, error) {
	if capacity < 1 || capacity > MaxEntries || retention <= 0 || retention > MaxRetention {
		return nil, errors.New("ottam: invalid observer limits")
	}
	return &Recorder{slots: make([]slot, capacity), retention: retention, now: time.Now}, nil
}

// Attempt refers to one entry. It has no exported reference or identifier. A zero Attempt does nothing.
type Attempt struct {
	recorder *Recorder
	index    int
	serial   uint64
}

// Begin remembers an outstanding attempt. The host calls End after the operation returns.
func (r *Recorder) Begin(stage Stage) Attempt {
	if r == nil || stage < Queue || stage > Recovery {
		return Attempt{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.slots) == 0 {
		return Attempt{}
	}
	now := r.now()
	r.expire(now)
	if r.serial == math.MaxUint64 {
		r.countDiscarded()
		return Attempt{}
	}
	if r.size == len(r.slots) {
		r.removeFirst()
	}
	i := (r.first + r.size) % len(r.slots)
	r.serial++
	r.slots[i] = slot{entry: Entry{Stage: stage, Result: Outstanding}, start: now, serial: r.serial}
	r.size++
	return Attempt{recorder: r, index: i, serial: r.serial}
}

// End records the first terminal result. Unknown codes, a duplicate end, and an end after removal or
// close change nothing. It never changes the result that the operation gives to the host.
func (a Attempt) End(result Result) {
	r := a.recorder
	if r == nil || result < OK || result > Duplicate {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.slots) == 0 {
		return
	}
	now := r.now()
	r.expire(now)
	s := &r.slots[a.index]
	if s.serial == a.serial && s.entry.Result == Outstanding {
		s.entry.Result = result
		s.entry.ElapsedNS = now.Sub(s.start).Nanoseconds()
	}
}

// Snapshot removes expired entries and gives a copy of those that stay, in start order. It does not
// read any host record. A caller must not keep or send the report outside its local retention policy.
func (r *Recorder) Snapshot() Report {
	report := Report{Version: 1, Entries: []Entry{}}
	if r == nil {
		return report
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.slots) == 0 {
		return report
	}
	now := r.now()
	r.expire(now)
	report.Entries = make([]Entry, 0, r.size)
	for i := range r.size {
		s := r.slots[(r.first+i)%len(r.slots)]
		if s.entry.Result == Outstanding {
			s.entry.ElapsedNS = now.Sub(s.start).Nanoseconds()
		}
		report.Entries = append(report.Entries, s.entry)
	}
	report.Discarded = r.discarded
	return report
}

// Close clears the ring and disables the recorder, including for attempts still in progress.
func (r *Recorder) Close() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.slots)
	r.slots = nil
	r.first, r.size, r.discarded = 0, 0, 0
}

func (r *Recorder) expire(now time.Time) {
	for r.size > 0 && now.Sub(r.slots[r.first].start) >= r.retention {
		r.removeFirst()
	}
}

func (r *Recorder) removeFirst() {
	r.slots[r.first] = slot{}
	r.first = (r.first + 1) % len(r.slots)
	r.size--
	r.countDiscarded()
}

func (r *Recorder) countDiscarded() {
	if r.discarded < math.MaxUint64 {
		r.discarded++
	}
}
