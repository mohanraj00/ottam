package host

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mohanraj00/ottam/core"
)

// taskCompleted tells that one pass record names a completed instance, and that the state has no instance (K-7).
func taskCompleted(t *testing.T, store *Memory) bool {
	t.Helper()
	passes, _ := store.Passes()
	named := 0
	for _, pass := range passes {
		for _, task := range read(t, pass.Record, "tasks").([]any) {
			if task.(map[string]any)["status"] == "completed" {
				named++
			}
		}
	}
	return named == 1 && len(read(t, storeState(t, store), "tasks").([]any)) == 0
}

const completedOutput = `{"status": "completed", "timers": [], "cancel": [], "notifications": []}`

func renewal(n int) string {
	return fmt.Sprintf(`{"id": "act-%d", "source": "desk-app", "type": "desk-action", "data": {"step": "renew-loan", "actor": "member-7", "tenant": "north"}}`, n)
}

func offer(n int, value string) string {
	return fmt.Sprintf(`{"id": "chat-%d", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "%s", "source": "model"}], "confirms": []}}`, n, value)
}

// K-7, A-22: the size of the state does not grow with the number of the completed tasks, of the revisions and of the
// proposals that no person confirms.
func TestStateSizeOfEndedEntries(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	c := desk(t, store, &now)
	ran := 0
	c.Scripts["renew"] = func([]byte) []byte { ran++; return []byte(completedOutput) }
	h := start(t, c)
	submit(t, h, form, "queued")
	const rounds = 150
	sizes := map[int]int{}
	for n := 1; n <= rounds; n++ {
		value := []string{"North", "South"}[n%2]
		submit(t, h, renewal(n), "queued")
		submit(t, h, offer(n, value), "queued")
		submit(t, h, fmt.Sprintf(`{"id": "branch-%d", "source": "desk-app", "type": "member-form", "data": {"proposals": [{"id": "p1", "field": "member.branch", "value": "%s", "source": "user"}], "confirms": []}}`, n, value), "queued")
		if err := h.Run(ctx); err != nil {
			t.Fatal(err)
		}
		sizes[n] = len(storeState(t, store))
	}
	state := storeState(t, store)
	if ran != rounds {
		t.Fatalf("%d tasks ran", ran)
	}
	// Only the counts and the IDs with more digits make the state longer.
	if sizes[rounds]-sizes[2] > 40 || len(read(t, state, "tasks").([]any)) != 0 || len(read(t, state, "proposals").([]any)) != 1 {
		t.Errorf("the state has %d bytes after 2 rounds and %d bytes after %d: %s", sizes[2], sizes[rounds], rounds, state)
	}
	passes, _ := store.Passes()
	if replay, err := h.Replay(ctx); err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != len(passes) {
		t.Errorf("the replay does not give equal for each of the %d passes: %v", len(passes), err)
	}
}

// K-7, A-22, V-4: a store of v0.2.0 has completed instances and earlier open proposals. The host continues it. The first
// new pass removes the instances, and the next offer removes the proposals. The replay of each pass is equal.
func TestEarlierStoreWithEndedEntries(t *testing.T) {
	now, store := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), &Memory{}
	c := desk(t, store, &now)
	c.Scripts["renew"] = func([]byte) []byte { return []byte(completedOutput) }
	h := start(t, c)
	writer, err := store.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state := []byte(firstState)
	for i, event := range []string{form, renewal(1), renewal(2), offer(1, "North"), offer(2, "South")} {
		submit(t, h, event, "queued")
		queued, _, _ := store.Queued(i + 1)
		key := bytes.Repeat([]byte{byte(i)}, 32)
		r := core.Pass2(c.Declaration, c.Graph, c.Table, state, queued, application{&c}, key)
		if r.Status != "ok" {
			t.Fatalf("the earlier pass %d gave %s", i+1, r.JSON())
		}
		if err := writer.Commit(ctx, transition(i+1, r, key)); err != nil {
			t.Fatal(err)
		}
		for number := range r.Effects {
			if err := writer.WriteSent(ctx, i+1, number+1, nil); err != nil {
				t.Fatal(err)
			}
		}
		if state, err = h.State(ctx); err != nil { // The effects of this commit are sent (F-12).
			t.Fatal(err)
		}
	}
	if err := writer.Release(ctx); err != nil {
		t.Fatal(err)
	}
	count := func(tasks, proposals int) {
		t.Helper()
		now := storeState(t, store)
		if len(read(t, now, "tasks").([]any)) != tasks || len(read(t, now, "proposals").([]any)) != proposals {
			t.Fatalf("the state is %s, want %d tasks and %d proposals", now, tasks, proposals)
		}
	}
	count(2, 2)
	if err := h.Run(ctx); err != nil { // The result of the rank effect of the first form.
		t.Fatal(err)
	}
	count(0, 2)
	submit(t, h, offer(3, "West"), "queued")
	if err := h.Run(ctx); err != nil {
		t.Fatal(err)
	}
	count(0, 1)
	if replay, err := h.Replay(ctx); err != nil || strings.Count(string(replay.JSON()), `"result":"equal"`) != 7 {
		t.Fatalf("the replay gave %s, %v", replay.JSON(), err)
	}
}
