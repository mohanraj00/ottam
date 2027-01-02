package core

import (
	"slices"
	"unicode"
	"unicode/utf8"
)

// The screen of a free text (section 24). It uses the character tables of the Go release, and a test holds their version (I-4).

const (
	maxScreenText  = 1 << 16 // I-1.
	maxScreenDigit = 16      // I-2.
	maxPermitted   = 256     // I-2.
	maxForms       = 64      // I-2.
	maxForm        = 64      // I-2: the characters of a form and of a permitted number.
	minForm        = 4       // I-2.
	maxSeparators  = 3       // I-4.
)

type class int

const (
	classSeparator class = iota
	classLetter
	classDigit
	classMark   // It does not count between two characters.
	classJoiner // It does not count between two characters.
	classHidden // It does not count between two characters, and it is a finding (I-8).
)

func classOf(r rune) class {
	switch {
	case r >= 0x200C && r <= 0x200F, r == 0xFE0E, r == 0xFE0F:
		return classJoiner
	case unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co), r == 0x034F, r == 0x115F, r == 0x1160, r == 0x17B4, r == 0x17B5,
		r >= 0x180B && r <= 0x180D, r == 0x180F, r == 0x3164, r >= 0xFE00 && r <= 0xFE0D, r == 0xFFA0, r >= 0xE0100 && r <= 0xE01EF:
		return classHidden
	case unicode.Is(unicode.N, r):
		return classDigit
	case unicode.Is(unicode.L, r):
		return classLetter
	case unicode.Is(unicode.M, r):
		return classMark
	}
	return classSeparator
}

// finding is a part of the normal text. kind is an index of findingTypes.
type finding struct{ from, to, kind int }

const (
	foundIdentifier = iota
	foundAddress
	foundNumber
	foundHidden
)

// findingTypes has the types and their codes in the order of I-9.
var findingTypes = [...]struct{ name, code string }{
	{"identifier", "text-has-identifier"}, {"address", "text-has-address"},
	{"number", "text-has-number"}, {"hidden", "text-has-hidden-character"},
}

type screenRules struct {
	remove    bool
	digits    int
	permitted map[string]bool
	forms     []string
}

func readScreenRules(rules []byte) (screenRules, bool) {
	v, err := readJSON(rules)
	if err != nil {
		return screenRules{}, false
	}
	return screenRulesOf(v)
}

// screenRulesOf reads the rules of I-2 from a file or from the member screen of a declaration (DG-9).
func screenRulesOf(v value) (screenRules, bool) {
	if !isObject(v, "mode", "digits", "permitted", "identifiers") || !isString(v, "mode") || !isString(v, "digits") ||
		!isArray(v, "permitted") || !isArray(v, "identifiers") {
		return screenRules{}, false
	}
	mode := v.text("mode")
	digits, ok := count(v.text("digits"))
	if !ok || digits < 1 || digits > maxScreenDigit || (mode != "refuse" && mode != "remove") ||
		len(v.list("permitted")) > maxPermitted || len(v.list("identifiers")) > maxForms {
		return screenRules{}, false
	}
	out := screenRules{remove: mode == "remove", digits: digits, permitted: map[string]bool{}}
	for _, item := range v.list("permitted") {
		if item.kind != kindString || len(item.str) > maxForm || !allDigits(item.str) || out.permitted[item.str] {
			return screenRules{}, false
		}
		out.permitted[item.str] = true
	}
	for _, item := range v.list("identifiers") {
		if item.kind != kindString || !isForm(item.str) || slices.Contains(out.forms, item.str) {
			return screenRules{}, false
		}
		out.forms = append(out.forms, item.str)
	}
	return out, true
}

func isForm(s string) bool {
	if len(s) < minForm || len(s) > maxForm {
		return false
	}
	any := false
	for _, r := range s {
		any = any || r == '#'
		if r != '#' && !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return any
}

// Screen finds the written forms of section 24 in a free text. It gives the text that an application can send, or a refusal with
// no part of the text (I-11). It is a pure function, and it is not a part of a pass.
func Screen(rules, text []byte) Result {
	if len(rules) > maxBytes {
		return refuse("file-too-large", "rules").result()
	}
	r, ok := readScreenRules(rules)
	switch {
	case !ok:
		return refuse("invalid-screen-rules", "rules").result()
	case len(text) > maxScreenText:
		return refuse("screen-text-too-large", "text").result()
	case !utf8.Valid(text):
		return refuse("invalid-screen-text", "text").result()
	}
	normal := normalText(string(text))
	found, complete := r.find(normal)
	first := func(found []finding) Result { return refuse(firstCode(found), "text").result() }
	removed := arr()
	if len(found) > 0 {
		if !r.remove {
			return first(found)
		}
		if !complete {
			return refuse(findingTypes[foundAddress].code, "text").result()
		}
		var has [len(findingTypes)]bool
		normal, has = replace(normal, found)
		if again, _ := r.find(normal); len(again) > 0 {
			return first(again)
		}
		for kind, is := range has {
			if is {
				removed.items = append(removed.items, str(findingTypes[kind].name))
			}
		}
	}
	return Result{Status: "ok", Text: string(normal), json: obj("status", "ok", "text", string(normal), "removed", removed)}
}

// firstCode gives the code of the first type of I-9 in the findings.
func firstCode(found []finding) string {
	return findingTypes[slices.MinFunc(found, func(a, b finding) int { return a.kind - b.kind }).kind].code
}

// normalText has one space for each sequence of white space, and no space at the two ends (I-3).
func normalText(text string) []rune {
	out := make([]rune, 0, len(text))
	for _, r := range text {
		if !unicode.Is(unicode.White_Space, r) {
			out = append(out, r)
		} else if len(out) > 0 && out[len(out)-1] != ' ' {
			out = append(out, ' ')
		}
	}
	if len(out) > 0 && out[len(out)-1] == ' ' {
		out = out[:len(out)-1]
	}
	return out
}

// find gives each finding of I-5 to I-8. complete is false when an address is not complete (I-7).
func (r screenRules) find(text []rune) (found []finding, complete bool) {
	complete = true
	classes := make([]class, len(text))
	for i, c := range text {
		classes[i] = classOf(c)
		if classes[i] == classHidden {
			found = append(found, finding{i, i + 1, foundHidden})
		}
	}
	found = append(found, r.numbers(text, classes)...)
	for _, form := range r.forms {
		for i := range text {
			if end, ok := matchForm(form, text, classes, i); ok {
				found = append(found, finding{i, end, foundIdentifier})
			}
		}
	}
	for from := 0; from < len(text); from++ {
		to := from
		for ; to < len(text) && text[to] != ' '; to++ {
		}
		has := false
		for i := from; i < to; i++ {
			if text[i] == '@' || text[i] == 0xFE6B || text[i] == 0xFF20 {
				has = true
				before := i > from && (classes[i-1] == classLetter || classes[i-1] == classDigit || classes[i-1] == classMark)
				after := i+1 < to && (classes[i+1] == classLetter || classes[i+1] == classDigit)
				complete = complete && before && after
			}
		}
		if has {
			found = append(found, finding{from, to, foundAddress})
		}
		from = to
	}
	return found, complete
}

// next gives the next letter or digit that is connected to the character before i (I-4).
func next(classes []class, i int) (at, separators int, ok bool) {
	for ; i < len(classes); i++ {
		switch classes[i] {
		case classLetter, classDigit:
			return i, separators, true
		case classSeparator:
			if separators++; separators > maxSeparators {
				return 0, 0, false
			}
		}
	}
	return 0, 0, false
}

// numbers gives each number with enough digits that the rules do not permit (I-5).
func (r screenRules) numbers(text []rune, classes []class) (found []finding) {
	for i := 0; i < len(text); i++ {
		if classes[i] != classDigit {
			continue
		}
		from, last, total := i, i, 0
		part := []rune{text[i]}
		end := func() {
			if !r.permitted[string(part)] {
				total += len(part)
			}
		}
		for {
			at, separators, ok := next(classes, last+1)
			if !ok || classes[at] != classDigit {
				break
			}
			if separators > 0 {
				end()
				part = part[:0]
			}
			part = append(part, text[at])
			last = at
		}
		end()
		if total >= r.digits {
			found = append(found, finding{from, last + 1, foundNumber})
		}
		i = last
	}
	return found
}

// matchForm tells if the form matches from the character i, and gives the end of the match (I-6).
func matchForm(form string, text []rune, classes []class, i int) (int, bool) {
	if classes[i] != classLetter && classes[i] != classDigit {
		return 0, false
	}
	for n := range len(form) {
		if n > 0 {
			at, _, ok := next(classes, i+1)
			if !ok {
				return 0, false
			}
			i = at
		}
		if form[n] == '#' && classes[i] != classDigit || form[n] != '#' && plain(text[i]) != plain(rune(form[n])) {
			return 0, false
		}
	}
	return i + 1, true
}

// plain gives the small ASCII letter or the ASCII digit for a character of ASCII or of its wide form (I-6).
func plain(r rune) rune {
	if r >= 0xFF10 && r <= 0xFF5A {
		r -= 0xFF10 - '0'
	}
	if r >= 'A' && r <= 'Z' {
		r += 'a' - 'A'
	}
	return r
}

// replace puts the type of each combined finding in the place of its characters (I-10).
func replace(text []rune, found []finding) (out []rune, has [len(findingTypes)]bool) {
	slices.SortFunc(found, func(a, b finding) int { return a.from - b.from })
	at := 0
	for i := 0; i < len(found); {
		whole := found[i]
		for i++; i < len(found) && found[i].from < whole.to; i++ {
			whole.to, whole.kind = max(whole.to, found[i].to), min(whole.kind, found[i].kind)
		}
		out = append(append(out, text[at:whole.from]...), []rune("["+findingTypes[whole.kind].name+"]")...)
		has[whole.kind] = true
		at = whole.to
	}
	return append(out, text[at:]...), has
}
