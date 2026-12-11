package core

import (
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	deep := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	for _, c := range []struct {
		name, text string
		valid      bool
	}{
		{"object", `{"a": ["b", {"c": "d"}]}`, true},
		{"white space", " \t\r\n{}\n", true},
		{"number", `{"a": -1.5e3}`, true},
		{"escapes", `"\"\\\/\b\f\n\r\té"`, true},
		{"surrogate pair", `"😀"`, true},
		{"depth 8", deep(8), true},
		{"depth 9", deep(9), false},
		{"member two times", `{"a": "1", "a": "2"}`, false},
		{"member two times by escape", `{"a": "1", "a": "2"}`, false},
		{"two values", `{} {}`, false},
		{"empty", ``, false},
		{"byte order mark", "\xef\xbb\xbf{}", false},
		{"not UTF-8", "\"\xff\"", false},
		{"control byte in a string", "\"a\nb\"", false},
		{"high surrogate alone", `"\ud83d"`, false},
		{"low surrogate alone", `"\ude00"`, false},
		{"high surrogate two times", `"\ud83d\ud83d"`, false},
		{"unknown escape", `"\x"`, false},
		{"leading zero", `01`, false},
		{"no fraction digit", `1.`, false},
		{"comma at the end", `["a",]`, false},
		{"single quote", `{'a': "b"}`, false},
		{"literal with other case", `True`, false},
		{"form feed as white space", "\f{}", false},
		{"string with no end", `"a`, false},
	} {
		if _, err := readJSON([]byte(c.text)); (err == nil) != c.valid {
			t.Errorf("%s: valid is %v, want %v", c.name, err == nil, c.valid)
		}
	}
}

func TestJSONRoundTrip(t *testing.T) {
	const text = `{"a":["b",{"c":"d\"\\\u0001é"}],"e":{}}`
	v, err := readJSON([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	again, err := readJSON(v.json())
	if err != nil || !same(v, again) {
		t.Errorf("the value changed: %s", v.json())
	}
	other, _ := readJSON([]byte(`{"e":{},"a":["b",{"c":"d\"\\\u0001é"}]}`))
	if !same(v, other) {
		t.Error("the order of the members of an object changed the comparison")
	}
}

func TestNames(t *testing.T) {
	for text, valid := range map[string]bool{
		"2026-12-11T09:00:00Z": true, "2028-02-29T23:59:59Z": true, "2026-02-29T00:00:00Z": false, "2100-02-29T00:00:00Z": false,
		"2000-02-29T00:00:00Z": true, "2026-13-01T00:00:00Z": false, "2026-00-10T00:00:00Z": false, "2026-04-31T00:00:00Z": false,
		"2026-12-11T24:00:00Z": false, "2026-12-11T09:60:00Z": false, "2026-12-11T09:00:60Z": false, "2026-12-11t09:00:00Z": false,
		"2026-12-11T09:00:00+00:00": false, "2026-12-11 09:00:00Z": false, "": false,
	} {
		if isTime(text) != valid {
			t.Errorf("isTime(%q) is %v", text, !valid)
		}
	}
	for text, want := range map[string]int64{"0": 0, "50": 50_000_000, "0.5": 500_000, "-1.25": -1_250_000, "999999999.999999": 999_999_999_999_999} {
		if got, ok := decimal(text); !ok || got != want {
			t.Errorf("decimal(%q) is %d, %v", text, got, ok)
		}
	}
	for _, text := range []string{"", "-0", "-0.0", "01", "1.", ".5", "1.1234567", "1234567890", "1e3", "+1", " 1"} {
		if _, ok := decimal(text); ok {
			t.Errorf("decimal(%q) is valid", text)
		}
	}
	for _, text := range []string{"", "01", "1234567890", "-1", "1.0"} {
		if _, ok := count(text); ok {
			t.Errorf("count(%q) is valid", text)
		}
	}
	if !isID("a-1") || isID("a--1") || isID("-a") || isID("A") || isID(strings.Repeat("a", 65)) || !isID(strings.Repeat("a", 64)) {
		t.Error("isID does not follow N-2")
	}
	if !isFieldPath("member.card_number") || isFieldPath("member") || isFieldPath("member.card-number") || isFieldPath("a.b.c") {
		t.Error("isFieldPath does not follow N-3")
	}
}
