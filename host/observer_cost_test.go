package host

// The opt-in measurement of the direct cost of the recorder. observe/README.md gives the method.

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/host/observe"
)

func TestObserverDirectCost(t *testing.T) {
	out := os.Getenv("OTTAM_OBSERVER_COST")
	if out == "" {
		t.Skip("measurement is opt-in")
	}
	const trials, batches, pairs, capacity = 60, 60, 105_000, 64
	var samples []observerSample
	var sequence []time.Duration
	for range trials {
		meter := &observerMeter{}
		elapsed, _ := observerTrial(t, meter)
		if samples != nil && len(meter.samples) != len(samples) {
			t.Fatalf("a sequence has %d attempts, not %d", len(meter.samples), len(samples))
		}
		samples = meter.samples
		sequence = append(sequence, elapsed)
	}
	attempts := len(samples)
	if attempts != 21 {
		t.Fatalf("a sequence has %d attempts, not 21", attempts)
	}
	slices.Sort(sequence)
	p50 := percentile(sequence, 50)

	// One result of measure is the upper estimate of the share of the
	// recorder in one sequence. The ring is full, so each Begin also removes
	// an entry. delay is an extra wait for each attempt.
	measure := func(delay time.Duration, pairs int) (float64, []float64, float64) {
		var perPair []float64
		for range batches {
			r, err := observe.New(capacity, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			for i := range capacity {
				r.Begin(samples[i%attempts].stage).End(samples[i%attempts].result)
			}
			start := time.Now()
			for i := range pairs {
				s := samples[i%attempts]
				a := r.Begin(s.stage)
				if delay > 0 {
					for wait := time.Now(); time.Since(wait) < delay; {
					}
				}
				a.End(s.result)
			}
			perPair = append(perPair, float64(time.Since(start).Nanoseconds())/float64(pairs))
			report := r.Snapshot()
			if len(report.Entries) != capacity || report.Discarded != uint64(pairs) {
				t.Fatalf("%d entries and %d discarded", len(report.Entries), report.Discarded)
			}
			for i, e := range report.Entries {
				if s := samples[(pairs-capacity+i)%attempts]; e.Stage != s.stage || e.Result != s.result {
					t.Fatalf("entry %d is %+v", i, e)
				}
			}
		}
		const lives = 10_000
		start := time.Now()
		for range lives {
			r, err := observe.New(capacity, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			r.Snapshot()
			r.Close()
		}
		life := float64(time.Since(start).Nanoseconds()) / lives
		sorted := slices.Sorted(slices.Values(perPair))
		worst := sorted[(95*batches+99)/100-1]
		return 100 * (worst*float64(attempts) + life) / float64(p50.Nanoseconds()), perPair, life
	}
	share, perPair, life := measure(0, pairs)
	// The control adds 10% of the sequence. The method must find it.
	control, _, _ := measure(p50/10/time.Duration(attempts), 210)

	var times []int64
	for _, d := range sequence {
		times = append(times, d.Nanoseconds())
	}
	pass := share <= 5 && control > 5
	data, _ := json.Marshal(map[string]any{
		"attempts": attempts, "sequence_p50_ns": p50.Nanoseconds(), "sequence_ns_sorted": times,
		"pair_ns_of_each_batch": perPair, "life_ns": life,
		"share_percent": share, "control_share_percent": control, "pass": pass,
	})
	if err := os.WriteFile(out, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("share %.4f%%, control %.2f%%, sequence p50 %v, life %.0f ns", share, control, p50, life)
	if !pass {
		t.Fatal("the direct cost is above the target, or the control is not found")
	}
}
