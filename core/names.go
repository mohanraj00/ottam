package core

import (
	"crypto/sha256"
	"encoding/hex"
)

func lowerOrDigit(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') }

// isWord tells if s is a full match of [a-z0-9]+(<sep>[a-z0-9]+)* with 64 bytes maximum.
func isWord(s string, sep byte) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	run := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case lowerOrDigit(c):
			run++
		case c == sep && run > 0:
			run = 0
		default:
			return false
		}
	}
	return run > 0
}

// isID tells if s is an ID (N-2).
func isID(s string) bool { return isWord(s, '-') }

// IsID tells if s is an ID (N-2). A host uses it to check the answer of a service (Q-8).
func IsID(s string) bool { return isID(s) }

// isFieldName tells if s is a field name (N-3).
func isFieldName(s string) bool { return isWord(s, '_') }

// splitPath gives the two parts of a field path (N-3): the ID of the fact type and the field name.
func splitPath(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return s[:i], s[i+1:], isID(s[:i]) && isFieldName(s[i+1:])
		}
	}
	return "", "", false
}

func isFieldPath(s string) bool {
	_, _, ok := splitPath(s)
	return ok
}

func allDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// count gives the value of a count (N-5): a full match of 0|[1-9][0-9]{0,8}.
func count(s string) (int, bool) {
	if !allDigits(s) || len(s) > 9 || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}

func countText(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	pos := len(digits)
	for ; n > 0; n /= 10 {
		pos--
		digits[pos] = byte('0' + n%10)
	}
	return string(digits[pos:])
}

// decimal gives the value of a decimal (N-4, vazhi N-2) in units of 0.000001. The value is exact:
// the part before the decimal point has 9 digits maximum, and the fraction has 6 digits maximum.
func decimal(s string) (int64, bool) {
	negative := len(s) > 0 && s[0] == '-'
	if negative {
		s = s[1:]
	}
	whole, fraction, point := s, "", false
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			whole, fraction, point = s[:i], s[i+1:], true
			break
		}
	}
	if !allDigits(whole) || len(whole) > 9 || (len(whole) > 1 && whole[0] == '0') {
		return 0, false
	}
	if point && (!allDigits(fraction) || len(fraction) > 6) {
		return 0, false
	}
	var n int64
	for i := 0; i < len(whole); i++ {
		n = n*10 + int64(whole[i]-'0')
	}
	for i := 0; i < 6; i++ {
		n *= 10
		if i < len(fraction) {
			n += int64(fraction[i] - '0')
		}
	}
	// A decimal with a minus sign and a value of zero is not valid.
	if negative && n == 0 {
		return 0, false
	}
	if negative {
		n = -n
	}
	return n, true
}

// decimals gives the number of digits after the decimal point of a decimal (A-26).
func decimals(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return len(s) - i - 1
		}
	}
	return 0
}

// isTime tells if s is a time (N-7): the fixed form in UTC, and a valid date and time. The check reads
// no clock. A second of 60 is not valid, because the core cannot know the dates of the leap seconds.
func isTime(s string) bool {
	const form = "0000-00-00T00:00:00Z"
	if len(s) != len(form) {
		return false
	}
	for i := 0; i < len(form); i++ {
		if form[i] == '0' {
			if s[i] < '0' || s[i] > '9' {
				return false
			}
		} else if s[i] != form[i] {
			return false
		}
	}
	two := func(i int) int { return int(s[i]-'0')*10 + int(s[i+1]-'0') }
	year, month, day := two(0)*100+two(2), two(5), two(8)
	if month < 1 || month > 12 || day < 1 || two(11) > 23 || two(14) > 59 || two(17) > 59 {
		return false
	}
	days := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[month-1]
	if month == 2 && year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		days = 29
	}
	return day <= days
}

// isDigest tells if s has the form of a digest (N-6).
func isDigest(s string) bool {
	const prefix = "sha256:"
	if len(s) != len(prefix)+64 || s[:len(prefix)] != prefix {
		return false
	}
	for i := len(prefix); i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// digest gives the digest of the exact bytes (N-6).
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// smallest keeps the smallest string in byte order (C-6, vazhi N-6).
type smallest struct {
	id    string
	found bool
}

func (s *smallest) add(id string) {
	if !s.found || id < s.id {
		s.id, s.found = id, true
	}
}
