package core

import (
	"errors"
	"unicode/utf8"
)

const (
	maxBytes = 1 << 20 // C-4, H-3, E-3: the size of a declaration, an activation record, an event and an edit (J-6).
	maxDepth = 8       // N-1, vazhi F-4.
)

type kind int

const (
	kindOther  kind = iota // A JSON number, true, false or null. str has its text.
	kindString             // str has the unescaped bytes (vazhi N-1).
	kindArray
	kindObject
)

// value is one JSON value. An object keeps the order of its members.
type value struct {
	kind    kind
	str     string
	items   []value
	members []member
}

type member struct {
	name  string
	value value
}

// get gives the member with this name. N-1 makes the name unique.
func (v value) get(name string) (value, bool) {
	for _, m := range v.members {
		if m.name == name {
			return m.value, true
		}
	}
	return value{}, false
}

// text gives the string of the member with this name. The shape check of the caller comes first.
func (v value) text(name string) string {
	m, _ := v.get(name)
	return m.str
}

// list gives the items of the member with this name. The shape check of the caller comes first.
func (v value) list(name string) []value {
	m, _ := v.get(name)
	return m.items
}

// with gives a copy of an object in which the member has the new value. A new member goes to the end.
func (v value) with(name string, item value) value {
	out := value{kind: kindObject, members: make([]member, 0, len(v.members)+1)}
	found := false
	for _, m := range v.members {
		if m.name == name {
			m.value, found = item, true
		}
		out.members = append(out.members, m)
	}
	if !found {
		out.members = append(out.members, member{name, item})
	}
	return out
}

func str(s string) value { return value{kind: kindString, str: s} }

func arr(items ...value) value { return value{kind: kindArray, items: items} }

func strs(items []string) value {
	v := value{kind: kindArray, items: make([]value, 0, len(items))}
	for _, s := range items {
		v.items = append(v.items, str(s))
	}
	return v
}

// obj makes an object from pairs of a name and a value. A value is a value or a string.
func obj(pairs ...any) value {
	v := value{kind: kindObject, members: make([]member, 0, len(pairs)/2)}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := pairs[i].(string)
		switch item := pairs[i+1].(type) {
		case value:
			v.members = append(v.members, member{name, item})
		case string:
			v.members = append(v.members, member{name, str(item)})
		}
	}
	return v
}

// isObject tells if v is an object with exactly these member names.
func isObject(v value, names ...string) bool {
	if v.kind != kindObject || len(v.members) != len(names) {
		return false
	}
	for _, name := range names {
		if _, ok := v.get(name); !ok {
			return false
		}
	}
	return true
}

// isString tells if the member with this name is a string.
func isString(v value, name string) bool {
	m, ok := v.get(name)
	return ok && m.kind == kindString
}

// isArray tells if the member with this name is an array.
func isArray(v value, name string) bool {
	m, ok := v.get(name)
	return ok && m.kind == kindArray
}

// onlyText tells if each value in v is a string, an array or an object (N-1).
func onlyText(v value) bool {
	switch v.kind {
	case kindOther:
		return false
	case kindArray:
		for _, item := range v.items {
			if !onlyText(item) {
				return false
			}
		}
	case kindObject:
		for _, m := range v.members {
			if !onlyText(m.value) {
				return false
			}
		}
	}
	return true
}

// same tells if two values are equal as JSON values. The order of the members of an object does not count.
func same(a, b value) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case kindArray:
		if len(a.items) != len(b.items) {
			return false
		}
		for i := range a.items {
			if !same(a.items[i], b.items[i]) {
				return false
			}
		}
		return true
	case kindObject:
		if len(a.members) != len(b.members) {
			return false
		}
		for _, m := range a.members {
			other, ok := b.get(m.name)
			if !ok || !same(m.value, other) {
				return false
			}
		}
		return true
	default:
		return a.str == b.str
	}
}

// json gives the value as one JSON text with no white space.
func (v value) json() []byte { return v.appendJSON(nil) }

func (v value) appendJSON(out []byte) []byte {
	switch v.kind {
	case kindString:
		return appendString(out, v.str)
	case kindArray:
		out = append(out, '[')
		for i, item := range v.items {
			if i > 0 {
				out = append(out, ',')
			}
			out = item.appendJSON(out)
		}
		return append(out, ']')
	case kindObject:
		out = append(out, '{')
		for i, m := range v.members {
			if i > 0 {
				out = append(out, ',')
			}
			out = appendString(out, m.name)
			out = append(out, ':')
			out = m.value.appendJSON(out)
		}
		return append(out, '}')
	default:
		return append(out, v.str...)
	}
}

const hexDigits = "0123456789abcdef"

func appendString(out []byte, s string) []byte {
	out = append(out, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			out = append(out, '\\', c)
		case c < 0x20:
			out = append(out, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
		default:
			out = append(out, c)
		}
	}
	return append(out, '"')
}

var errJSON = errors.New("not strict JSON")

type reader struct {
	data []byte
	pos  int
}

// readJSON reads JSON that N-1 permits: strict JSON in UTF-8 (vazhi F-1), no member name two times
// (vazhi F-2) and a nesting depth of 8 maximum (vazhi F-4).
func readJSON(data []byte) (value, error) {
	// A byte order mark and each byte that is not UTF-8 fail here or at the first token.
	if !utf8.Valid(data) {
		return value{}, errJSON
	}
	r := &reader{data: data}
	v, err := r.value(1)
	if err != nil {
		return value{}, err
	}
	r.space()
	if r.pos != len(r.data) {
		return value{}, errJSON
	}
	return v, nil
}

func (r *reader) space() {
	for r.pos < len(r.data) {
		switch r.data[r.pos] {
		case ' ', '\t', '\n', '\r':
			r.pos++
		default:
			return
		}
	}
}

// peek gives the next byte after the white space, or 0 at the end of the input.
func (r *reader) peek() byte {
	r.space()
	if r.pos < len(r.data) {
		return r.data[r.pos]
	}
	return 0
}

// value reads one value. depth is the depth that an array or an object gets at this position.
func (r *reader) value(depth int) (value, error) {
	switch c := r.peek(); {
	case c == '"':
		s, err := r.string()
		return str(s), err
	case c == '{' || c == '[':
		// The reader stops at the depth limit, so the input cannot make the call stack deep.
		if depth > maxDepth {
			return value{}, errJSON
		}
		r.pos++
		if c == '{' {
			return r.object(depth)
		}
		return r.array(depth)
	case c == 't':
		return r.literal("true")
	case c == 'f':
		return r.literal("false")
	case c == 'n':
		return r.literal("null")
	default:
		return r.number()
	}
}

func (r *reader) literal(word string) (value, error) {
	if len(r.data)-r.pos < len(word) || string(r.data[r.pos:r.pos+len(word)]) != word {
		return value{}, errJSON
	}
	r.pos += len(word)
	return value{kind: kindOther, str: word}, nil
}

func (r *reader) digits() int {
	start := r.pos
	for r.pos < len(r.data) && r.data[r.pos] >= '0' && r.data[r.pos] <= '9' {
		r.pos++
	}
	return r.pos - start
}

// number reads the number grammar of RFC 8259 and keeps its text.
func (r *reader) number() (value, error) {
	first := r.pos
	if r.pos < len(r.data) && r.data[r.pos] == '-' {
		r.pos++
	}
	start := r.pos
	if n := r.digits(); n == 0 || (n > 1 && r.data[start] == '0') {
		return value{}, errJSON
	}
	if r.pos < len(r.data) && r.data[r.pos] == '.' {
		r.pos++
		if r.digits() == 0 {
			return value{}, errJSON
		}
	}
	if r.pos < len(r.data) && (r.data[r.pos] == 'e' || r.data[r.pos] == 'E') {
		r.pos++
		if r.pos < len(r.data) && (r.data[r.pos] == '+' || r.data[r.pos] == '-') {
			r.pos++
		}
		if r.digits() == 0 {
			return value{}, errJSON
		}
	}
	return value{kind: kindOther, str: string(r.data[first:r.pos])}, nil
}

func (r *reader) array(depth int) (value, error) {
	v := value{kind: kindArray}
	if r.peek() == ']' {
		r.pos++
		return v, nil
	}
	for {
		item, err := r.value(depth + 1)
		if err != nil {
			return value{}, err
		}
		v.items = append(v.items, item)
		switch r.peek() {
		case ',':
			r.pos++
		case ']':
			r.pos++
			return v, nil
		default:
			return value{}, errJSON
		}
	}
}

func (r *reader) object(depth int) (value, error) {
	v := value{kind: kindObject}
	if r.peek() == '}' {
		r.pos++
		return v, nil
	}
	names := map[string]bool{}
	for {
		if r.peek() != '"' {
			return value{}, errJSON
		}
		name, err := r.string()
		if err != nil || names[name] || r.peek() != ':' {
			return value{}, errJSON
		}
		names[name] = true
		r.pos++
		item, err := r.value(depth + 1)
		if err != nil {
			return value{}, err
		}
		v.members = append(v.members, member{name, item})
		switch r.peek() {
		case ',':
			r.pos++
		case '}':
			r.pos++
			return v, nil
		default:
			return value{}, errJSON
		}
	}
}

// string reads a string from its first quote and gives the unescaped bytes.
func (r *reader) string() (string, error) {
	r.pos++
	var out []byte
	for r.pos < len(r.data) {
		c := r.data[r.pos]
		r.pos++
		switch {
		case c == '"':
			return string(out), nil
		case c < 0x20:
			return "", errJSON
		case c != '\\':
			out = append(out, c)
			continue
		}
		if r.pos == len(r.data) {
			break
		}
		c = r.data[r.pos]
		r.pos++
		switch c {
		case '"', '\\', '/':
			out = append(out, c)
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			point, ok := r.hex4()
			// Vazhi F-1: a high surrogate is valid only with a low surrogate immediately after it.
			if ok && point >= 0xD800 && point <= 0xDBFF {
				low, pair := rune(0), false
				if r.pos+1 < len(r.data) && r.data[r.pos] == '\\' && r.data[r.pos+1] == 'u' {
					r.pos += 2
					low, pair = r.hex4()
				}
				ok = pair && low >= 0xDC00 && low <= 0xDFFF
				point = 0x10000 + (point-0xD800)<<10 + (low - 0xDC00)
			} else if point >= 0xDC00 && point <= 0xDFFF {
				ok = false
			}
			if !ok {
				return "", errJSON
			}
			out = utf8.AppendRune(out, point)
		default:
			return "", errJSON
		}
	}
	return "", errJSON
}

func (r *reader) hex4() (rune, bool) {
	if len(r.data)-r.pos < 4 {
		return 0, false
	}
	var point rune
	for _, c := range r.data[r.pos : r.pos+4] {
		switch {
		case c >= '0' && c <= '9':
			point = point<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			point = point<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			point = point<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	r.pos += 4
	return point, true
}
