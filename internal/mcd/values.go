// Package mcd parses Marlin configuration headers, pairs their defines,
// runs the risk rule table, and renders reports.
package mcd

import (
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	stringLit = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	hexNumber = regexp.MustCompile(`^[+-]?0[xX][0-9a-fA-F]+(?:[uU][lL]{0,2}|[lL]{1,2}[uU]?)?$`)
	decNumber = regexp.MustCompile(`^([+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?)(?:[fF]|[uU][lL]{0,2}|[lL]{1,2}[uU]?)?$`)
	intSuffix = regexp.MustCompile(`(?:[uU][lL]{0,2}|[lL]{1,2}[uU]?)$`)
	punctPad  = regexp.MustCompile(` ?([{},()]) ?`)
	version8  = regexp.MustCompile(`^[0-9]{8}$`)
)

// Num is an exact number: an integer or a float64 held as a rational,
// so that 275 equals 275.0 and large integers keep every digit.
type Num struct {
	rat *big.Rat
	inf int // +1 or -1 for a float that overflowed, else 0
}

// Cmp returns -1, 0, or +1.
func (a Num) Cmp(b Num) int {
	switch {
	case a.inf != 0 || b.inf != 0:
		return sign(a.inf - b.inf)
	default:
		return a.rat.Cmp(b.rat)
	}
}

// Sign returns -1, 0, or +1.
func (a Num) Sign() int {
	if a.inf != 0 {
		return a.inf
	}
	return a.rat.Sign()
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// ToNumber reads a C integer, hex, or float literal (with suffix).
// The bool is false when the text is not a number.
func ToNumber(value string) (Num, bool) {
	v := strings.TrimSpace(value)
	if hexNumber.MatchString(v) {
		i, ok := new(big.Int).SetString(intSuffix.ReplaceAllString(v, ""), 0)
		if !ok {
			return Num{}, false
		}
		return Num{rat: new(big.Rat).SetInt(i)}, true
	}
	m := decNumber.FindStringSubmatch(v)
	if m == nil {
		return Num{}, false
	}
	text := m[1]
	if strings.ContainsAny(text, ".eE") {
		f, _ := strconv.ParseFloat(text, 64) // overflow gives +-Inf, as in Python
		if math.IsInf(f, 0) {
			return Num{inf: int(math.Copysign(1, f))}, true
		}
		return Num{rat: new(big.Rat).SetFloat64(f)}, true
	}
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return Num{}, false
	}
	return Num{rat: new(big.Rat).SetInt(i)}, true
}

func isNumber(v string) bool {
	_, ok := ToNumber(v)
	return ok
}

// squeeze collapses white space runs and drops spaces next to { } , ( ).
func squeeze(s string) string {
	var b strings.Builder
	inSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
			}
			inSpace = true
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return punctPad.ReplaceAllString(b.String(), "${1}")
}

// Normalize collapses white space outside string literals and trims the ends.
func Normalize(value string) string {
	var b strings.Builder
	last := 0
	for _, loc := range stringLit.FindAllStringIndex(value, -1) {
		b.WriteString(squeeze(value[last:loc[0]]))
		b.WriteString(value[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(squeeze(value[last:]))
	return strings.TrimSpace(b.String())
}

// Elements returns the element texts of a {a,b,c} value.
func Elements(value string) []string {
	inner := value[1 : len(value)-1]
	if inner == "" {
		return nil
	}
	return strings.Split(inner, ",")
}

func isBraced(v string) bool {
	return len(v) >= 2 && strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}")
}

// KindOf classifies a normalized value as flag, number, array, string, or expr.
func KindOf(value string) string {
	switch {
	case value == "":
		return "flag"
	case isNumber(value):
		return "number"
	case isFullMatch(stringLit, value):
		return "string"
	case isBraced(value):
		for _, e := range Elements(value) {
			if !isNumber(e) {
				return "expr"
			}
		}
		return "array"
	}
	return "expr"
}

func isFullMatch(rx *regexp.Regexp, s string) bool {
	loc := rx.FindStringIndex(s)
	return loc != nil && loc[0] == 0 && loc[1] == len(s)
}

// ValuesEqual compares two normalized values as numbers, as arrays element
// by element, or else as text.
func ValuesEqual(a, b string) bool {
	na, okA := ToNumber(a)
	nb, okB := ToNumber(b)
	if okA && okB {
		return na.Cmp(nb) == 0
	}
	if KindOf(a) == "array" && KindOf(b) == "array" {
		ea, eb := Elements(a), Elements(b)
		if len(ea) != len(eb) {
			return false
		}
		for i := range ea {
			if !ValuesEqual(ea[i], eb[i]) {
				return false
			}
		}
		return true
	}
	return a == b
}

// DecodeVersion turns an 8-digit MMmmppbb value into M.m.p.b, else "unknown".
func DecodeVersion(raw string) string {
	raw = strings.TrimSpace(raw)
	if !version8.MatchString(raw) {
		return "unknown"
	}
	parts := make([]string, 0, 4)
	for i := 0; i < 8; i += 2 {
		n, _ := strconv.Atoi(raw[i : i+2])
		parts = append(parts, strconv.Itoa(n))
	}
	return strings.Join(parts, ".")
}
