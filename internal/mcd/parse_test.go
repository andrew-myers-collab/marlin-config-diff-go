package mcd

import (
	"reflect"
	"strings"
	"testing"
)

func parseOne(t *testing.T, text string) Define {
	t.Helper()
	defs, _ := Parse(text, "T.h")
	if len(defs) != 1 {
		t.Fatalf("want 1 define, got %v", defs)
	}
	return defs[0]
}

func TestParseOneDefine(t *testing.T) {
	tests := []struct {
		name, text                   string
		wantName, state, value, kind string
		line                         int
	}{
		{"on", "#define TEMP_SENSOR_BED 1\n", "TEMP_SENSOR_BED", "on", "1", "number", 1},
		{"commented is off", "//#define CUSTOM_MACHINE_NAME \"DEMO Printer\"\n", "CUSTOM_MACHINE_NAME", "off", `"DEMO Printer"`, "string", 1},
		{"commented with space", "// #define FLAG_X\n", "FLAG_X", "off", "", "flag", 1},
		{"trailing comment dropped", "#define THERMAL_PROTECTION_PERIOD 40        // (seconds)\n", "THERMAL_PROTECTION_PERIOD", "on", "40", "number", 1},
		{"slashes in string kept", "#define U \"http://x.invalid\"\n", "U", "on", `"http://x.invalid"`, "string", 1},
		{"continuation keeps first line", "#define ARR \\\n  { 1, \\\n    2 }\n", "ARR", "on", "{1,2}", "array", 1},
		{"function macro", "#define CLAMP(v) ((v) < 0 ? 0 : (v))\n", "CLAMP", "on", "(v)((v)< 0 ? 0 :(v))", "macro", 1},
		{"undef turns off", "#define X 1\n#undef X\n", "X", "off", "1", "number", 1},
		{"spaced hash", "  #  define  Y  2\n", "Y", "on", "2", "number", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := parseOne(t, tc.text)
			got := []any{d.Name, d.State, d.Value, d.Kind, d.Line}
			want := []any{tc.wantName, tc.state, tc.value, tc.kind, tc.line}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestParseBlockComments(t *testing.T) {
	tests := []string{
		"/* #define HIDDEN 1 */\n#define SHOWN 2\n",
		"/* start\n#define HIDDEN 1\nend */ #define SHOWN 2\n",
	}
	for _, text := range tests {
		defs, issues := Parse(text, "T.h")
		if len(defs) != 1 || defs[0].Name != "SHOWN" || len(issues) != 0 {
			t.Errorf("%q: defs %v issues %v", text, defs, issues)
		}
	}
}

func TestParseGuards(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"#ifdef A\n#define L en\n#else\n#define L de\n#endif\n", []string{"defined(A)", "!(defined(A))"}},
		{"#if A\n#define V 1\n#elif B\n#define V 2\n#elifdef C\n#define V 3\n#endif\n",
			[]string{"A", "!(A) && B", "!(!(A) && B) && defined(C)"}},
		{"#if A\n#ifndef B\n#define V 1\n#endif\n#endif\n", []string{"A && !defined(B)"}},
		{"#define TOP 1\n", []string{""}},
	}
	for _, tc := range tests {
		defs, _ := Parse(tc.text, "T.h")
		var got []string
		for _, d := range defs {
			got = append(got, d.Guard)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: guards %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestParseIssues(t *testing.T) {
	tests := []struct {
		name, text string
		want       []Issue
	}{
		{"stray endif and open if", "#endif\n#if A\n", []Issue{
			{"PARSE001", "warning", "T.h", 1, "#endif without #if"},
			{"PARSE001", "warning", "T.h", 2, "#if has no #endif: A"},
		}},
		{"unclosed block comment", "#define A 1\n/* never closed\n", []Issue{
			{"PARSE001", "warning", "T.h", 2, "unclosed block comment"},
		}},
		{"duplicate key", "#define A 1\n#define A 2\n", []Issue{
			{"PARSE002", "info", "T.h", 2, "duplicate define A (first at line 1); last one wins"},
		}},
		{"clean", "#define A 1\n", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, issues := Parse(tc.text, "T.h")
			if !reflect.DeepEqual(issues, tc.want) {
				t.Errorf("issues %v, want %v", issues, tc.want)
			}
		})
	}
}

func TestDuplicateLastWins(t *testing.T) {
	d := parseOne(t, "#define A 1\n#define A 2\n")
	if d.Line != 2 || d.Value != "2" {
		t.Errorf("got %v", d)
	}
}

func TestCRLFEqualsLF(t *testing.T) {
	text := "#define A 1\n#if X\n#define B { 1, 2 }\n#endif\n"
	a, ia := Parse(text, "T.h")
	b, ib := Parse(strings.ReplaceAll(text, "\n", "\r\n"), "T.h")
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(ia, ib) {
		t.Errorf("CRLF parse differs: %v vs %v", a, b)
	}
}

func TestDecodeText(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want string
		err  bool
	}{
		{"utf8", []byte("caf\xc3\xa9"), "café", false},
		{"bom dropped", []byte("\xef\xbb\xbfA"), "A", false},
		{"latin1 fallback", []byte("caf\xe9"), "café", false},
		{"nul rejected", []byte{'a', 0}, "", true},
	}
	for _, tc := range tests {
		got, err := DecodeText(tc.in)
		if (err != nil) != tc.err || got != tc.want {
			t.Errorf("%s: got %q, %v", tc.name, got, err)
		}
	}
}
