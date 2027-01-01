package core

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode"
)

// I-4: the classes come from one version of Unicode. A Go release with a different version needs a change of the specification.
func TestScreenUnicodeVersion(t *testing.T) {
	if unicode.Version != "17.0.0" {
		t.Fatalf("the tables have the version %s, and I-4 names 17.0.0", unicode.Version)
	}
}

// I-10, I-11: a refusal is one of four fixed results, so it has no part of the text. A text that passes with the mode remove also
// passes with the mode refuse, and a second screen of a text that passes changes nothing.
func TestScreenResults(t *testing.T) {
	const rules = `{"mode": "MODE", "digits": "5", "permitted": ["2026"], "identifiers": ["LIB##", "A12#", "FIER##"]}`
	refuseRules := []byte(strings.Replace(rules, "MODE", "refuse", 1))
	removeRules := []byte(strings.Replace(rules, "MODE", "remove", 1))
	fixed := map[string]bool{}
	for _, kind := range findingTypes {
		fixed[`{"status":"refused","reason":"`+kind.code+`","input":"text"}`] = true
	}
	pieces := []string{"1", "2", "34", "2026", "A12", "lib", "LIB0", "a", "@", "b@c", " ", "  ", "-", "\n", "(", "\u200b", "\u200d", "\u0301", "\uff11", "\u2460", "\u4e66", "]"}
	random := rand.New(rand.NewPCG(57, 1))
	refused, changed := map[string]bool{}, 0
	for range 50000 {
		var text strings.Builder
		for range random.IntN(14) {
			text.WriteString(pieces[random.IntN(len(pieces))])
		}
		for _, rules := range [][]byte{refuseRules, removeRules} {
			r := Screen(rules, []byte(text.String()))
			if r.Status == "refused" {
				if !fixed[string(r.JSON())] {
					t.Fatalf("the refusal of %q is %s", text.String(), r.JSON())
				}
				refused[r.Reason] = true
				continue
			}
			if r.Text != strings.Join(strings.FieldsFunc(text.String(), func(c rune) bool { return c == ' ' || c == '\n' }), " ") {
				changed++
			}
			if again := Screen(refuseRules, []byte(r.Text)); again.Status != "ok" || again.Text != r.Text {
				t.Fatalf("%q gives %q, and its second screen gives %s", text.String(), r.Text, again.JSON())
			}
		}
	}
	if len(refused) != len(findingTypes) || changed < 1000 {
		t.Fatalf("the texts gave the codes %v and %d changed texts", refused, changed)
	}
}
