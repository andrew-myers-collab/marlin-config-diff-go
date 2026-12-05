package mcd

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Define is one #define record. JSON field order matches the original report.
type Define struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Name  string `json:"name"`
	State string `json:"state"` // "on" or "off"
	Value string `json:"value"`
	Kind  string `json:"kind"` // flag, number, array, string, expr, macro
	Guard string `json:"guard"`
}

// Key identifies a define inside one file: its name plus its guard text.
type Key struct {
	Name  string
	Guard string
}

// Key returns the pairing key of the define.
func (d Define) Key() Key { return Key{d.Name, d.Guard} }

// Issue is a parse finding (PARSE001, PARSE002).
type Issue struct {
	ID       string
	Severity string
	File     string
	Line     int
	Message  string
}

// ErrNotText marks input that holds a NUL byte.
var ErrNotText = errors.New("not a text file")

const ws = `[\s\v]`

var (
	offDefine = regexp.MustCompile(`^` + ws + `*//` + ws + `*#` + ws + `*define` + ws + `+([A-Za-z_]\w*)(.*)$`)
	directive = regexp.MustCompile(`^` + ws + `*#` + ws + `*([A-Za-z]+)\b` + ws + `*(.*)$`)
	nameRest  = regexp.MustCompile(`^([A-Za-z_]\w*)(.*)$`)
)

// DecodeText reads bytes as UTF-8 (BOM dropped), else as Latin-1.
// Data with a NUL byte is rejected.
func DecodeText(data []byte) (string, error) {
	if bytes.IndexByte(data, 0) >= 0 {
		return "", ErrNotText
	}
	if utf8.Valid(data) {
		return string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))), nil
	}
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes), nil
}

type logicalLine struct {
	no   int
	text string
}

// joinContinuations splits the text into lines and joins backslash
// continuations. Each logical line keeps the number of its first line.
func joinContinuations(text string) []logicalLine {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var out []logicalLine
	var pending strings.Builder
	open, first := false, 0
	for i, line := range lines {
		if !open {
			first, open = i+1, true
			pending.Reset()
		}
		if strings.HasSuffix(line, `\`) {
			pending.WriteString(line[:len(line)-1])
			continue
		}
		pending.WriteString(line)
		out = append(out, logicalLine{first, pending.String()})
		open = false
	}
	if open {
		out = append(out, logicalLine{first, pending.String()})
	}
	return out
}

// lineCommentAt returns the byte index of a // outside a string, or -1.
func lineCommentAt(s string) int {
	inStr := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr && c == '\\':
			i++
		case inStr && c == '"':
			inStr = false
		case inStr:
		case c == '"':
			inStr = true
		case strings.HasPrefix(s[i:], "//"):
			return i
		}
	}
	return -1
}

func stripLineComment(s string) string {
	if i := lineCommentAt(s); i >= 0 {
		return s[:i]
	}
	return s
}

// removeBlockComments blanks out /* ... */ comments, also across lines.
// Line comments stay, because they can hold a disabled //#define.
func removeBlockComments(lines []logicalLine, file string, issues *[]Issue) []logicalLine {
	out := make([]logicalLine, 0, len(lines))
	inBlock, start := false, 0
	for _, ln := range lines {
		t := ln.text
		var res strings.Builder
		inStr := false
		for i := 0; i < len(t); {
			if inBlock {
				j := strings.Index(t[i:], "*/")
				if j < 0 {
					i = len(t)
				} else {
					inBlock = false
					i += j + 2
					res.WriteByte(' ')
				}
				continue
			}
			c := t[i]
			switch {
			case inStr:
				res.WriteByte(c)
				if c == '\\' && i+1 < len(t) {
					res.WriteByte(t[i+1])
					i += 2
					continue
				}
				if c == '"' {
					inStr = false
				}
			case c == '"':
				inStr = true
				res.WriteByte(c)
			case strings.HasPrefix(t[i:], "//"):
				res.WriteString(t[i:])
				i = len(t)
				continue
			case strings.HasPrefix(t[i:], "/*"):
				inBlock, start = true, ln.no
				i += 2
				continue
			default:
				res.WriteByte(c)
			}
			i++
		}
		out = append(out, logicalLine{ln.no, res.String()})
	}
	if inBlock {
		*issues = append(*issues, Issue{"PARSE001", "warning", file, start, "unclosed block comment"})
	}
	return out
}

func makeDefine(file string, no int, name, rest, state, guard string) Define {
	value := Normalize(stripLineComment(rest))
	kind := KindOf(value)
	if strings.HasPrefix(rest, "(") {
		kind = "macro"
	}
	return Define{file, no, name, state, value, kind, guard}
}

type cond struct {
	text string
	line int
}

// Parse returns the defines of one header text in line order, plus parse issues.
// Guards are recorded as text and never evaluated.
func Parse(text, file string) ([]Define, []Issue) {
	var issues []Issue
	lines := removeBlockComments(joinContinuations(text), file, &issues)
	records := map[Key]Define{}
	var stack []cond

	guard := func() string {
		parts := make([]string, len(stack))
		for i, c := range stack {
			parts[i] = c.text
		}
		return strings.Join(parts, " && ")
	}
	add := func(d Define) {
		if old, ok := records[d.Key()]; ok {
			issues = append(issues, Issue{"PARSE002", "info", file, d.Line,
				fmt.Sprintf("duplicate define %s (first at line %d); last one wins", d.Name, old.Line)})
		}
		records[d.Key()] = d
	}

	for _, ln := range lines {
		if m := offDefine.FindStringSubmatch(ln.text); m != nil {
			add(makeDefine(file, ln.no, m[1], m[2], "off", guard()))
			continue
		}
		m := directive.FindStringSubmatch(ln.text)
		if m == nil {
			continue
		}
		word, rest := m[1], m[2]
		c := Normalize(stripLineComment(rest))
		switch word {
		case "define":
			if nm := nameRest.FindStringSubmatch(rest); nm != nil {
				add(makeDefine(file, ln.no, nm[1], nm[2], "on", guard()))
			}
		case "undef":
			if nm := nameRest.FindStringSubmatch(rest); nm != nil {
				k := Key{nm[1], guard()}
				if cur, ok := records[k]; ok && cur.State == "on" {
					cur.State = "off"
					records[k] = cur
				}
			}
		case "if", "ifdef", "ifndef":
			stack = append(stack, cond{wrapDefined(word, c), ln.no})
		case "elif", "elifdef", "elifndef", "else", "endif":
			top := len(stack) - 1
			switch {
			case top < 0:
				issues = append(issues, Issue{"PARSE001", "warning", file, ln.no, "#" + word + " without #if"})
			case word == "endif":
				stack = stack[:top]
			case word == "else":
				stack[top].text = "!(" + stack[top].text + ")"
			default:
				stack[top].text = "!(" + stack[top].text + ") && " + wrapDefined(word, c)
			}
		}
	}
	for _, c := range stack {
		issues = append(issues, Issue{"PARSE001", "warning", file, c.line, "#if has no #endif: " + c.text})
	}
	defines := make([]Define, 0, len(records))
	for _, d := range records {
		defines = append(defines, d)
	}
	sort.Slice(defines, func(i, j int) bool { return defines[i].Line < defines[j].Line })
	return defines, issues
}

// wrapDefined turns the operand of #ifdef/#elifdef into defined(X) and of
// #ifndef/#elifndef into !defined(X).
func wrapDefined(word, c string) string {
	switch word {
	case "ifdef", "elifdef":
		return "defined(" + c + ")"
	case "ifndef", "elifndef":
		return "!defined(" + c + ")"
	}
	return c
}
