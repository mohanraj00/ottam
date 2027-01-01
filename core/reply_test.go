package core

import (
	"encoding/json"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// Z-4: the core finds that a reply is too long before it builds a text. The plan has 8 texts, each text has 32 slots, and each
// slot has a value of 65,536 bytes. All texts together have 16 MiB, and the limit is 16,384 bytes.
func TestReplySizeBeforeText(t *testing.T) {
	read := func(name string) []byte {
		b, err := os.ReadFile("../conformance/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var d, v map[string]any
	for name, into := range map[string]*map[string]any{"fixtures/desk-3-replies.declaration.json": &d, "vectors/20-reply/reply-text-ok.json": &v} {
		if err := json.Unmarshal(read(name), into); err != nil {
			t.Fatal(err)
		}
	}
	slots, texts, ids := []any{}, []any{}, []any{}
	for range 32 {
		slots = append(slots, map[string]any{"field": "member.branch"})
	}
	for i := range 8 {
		id := "long-" + strconv.Itoa(i)
		ids = append(ids, id)
		texts = append(texts, map[string]any{"id": id, "kind": "answer", "text": slots})
	}
	d["replies"] = texts
	state, event := v["state"].(map[string]any)["json"].(map[string]any), v["event"].(map[string]any)["json"].(map[string]any)
	event["data"].(map[string]any)["parts"], event["data"].(map[string]any)["card"] = ids, []any{}
	// used gives the bytes that Reply allocates for a value of this length.
	used := func(length int, want string) int {
		for _, f := range state["facts"].([]any) {
			if f := f.(map[string]any); f["field"] == "member.branch" {
				f["value"] = strings.Repeat("a", length)
			}
		}
		var files [3][]byte
		for i, x := range []any{d, state, event} {
			files[i], _ = json.Marshal(x)
		}
		graph, table := read("fixtures/desk.graph.json"), read("fixtures/desk.table.json")
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		r := Reply(files[0], graph, table, files[1], files[2])
		runtime.ReadMemStats(&after)
		if got := r.Status + r.Reason; got != want {
			t.Fatalf("the result for %d bytes is %s, and not %s", length, got, want)
		}
		return int(after.TotalAlloc - before.TotalAlloc)
	}
	// 8 x 32 x 64 = 16,384, the limit.
	small := used(64, "ok")
	if large := used(65536, "refusedno-reply"); large-small > 2<<20 {
		t.Errorf("the refusal allocated %d bytes, and the accepted reply %d bytes", large, small)
	}
}
