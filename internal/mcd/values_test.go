package mcd

import "testing"

func TestToNumber(t *testing.T) {
	tests := []struct {
		in   string
		want string // exact rational, "" when not a number
	}{
		{"275", "275/1"},
		{"-5", "-5/1"},
		{"0x1F", "31/1"},
		{"0x10UL", "16/1"},
		{"10UL", "10/1"},
		{"0.5f", "1/2"},
		{".5", "1/2"},
		{"1e3", "1000/1"},
		{"BOARD_DEMO_ONE", ""},
		{"(BASE + 5)", ""},
		{"", ""},
	}
	for _, tc := range tests {
		n, ok := ToNumber(tc.in)
		got := ""
		if ok {
			got = n.rat.String()
		}
		if got != tc.want {
			t.Errorf("ToNumber(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNumberOverflowIsInfinite(t *testing.T) {
	big, _ := ToNumber("1e999")
	small, _ := ToNumber("-1e999")
	one, _ := ToNumber("1")
	if big.Cmp(one) != 1 || small.Cmp(one) != -1 || big.Cmp(big) != 0 {
		t.Error("infinite values compare wrong")
	}
}

func TestKindOf(t *testing.T) {
	tests := map[string]string{
		"":             "flag",
		"-5":           "number",
		`"DEMO"`:       "string",
		"{80,80,400}":  "array",
		"{}":           "array",
		"{80,X}":       "expr",
		"(BASE+5)":     "expr",
		"BOARD_DEMO_1": "expr",
	}
	for in, want := range tests {
		if got := KindOf(in); got != want {
			t.Errorf("KindOf(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"{ 80, 80 ,400 }", "{80,80,400}"},
		{"( BASE + 5 )", "(BASE + 5)"},
		{`"A  ( b )"`, `"A  ( b )"`},
		{"  a \t b  ", "a b"},
		{`x "s  1" ( y )`, `x "s  1"(y)`},
	}
	for _, tc := range tests {
		if got := Normalize(tc.in); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValuesEqual(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"275", "275.0", true},
		{"275", "276", false},
		{"0x113", "275", true},
		{"{80,400.0}", "{80,400}", true},
		{"{80,400}", "{80,400,1}", false},
		{"(BASE + 5)", Normalize("( BASE + 5 )"), true},
		{"(BASE + 5)", "(BASE+6)", false},
	}
	for _, tc := range tests {
		if got := ValuesEqual(tc.a, tc.b); got != tc.want {
			t.Errorf("ValuesEqual(%q, %q) = %v", tc.a, tc.b, got)
		}
	}
}

func TestDecodeVersion(t *testing.T) {
	tests := map[string]string{"02010300": "2.1.3.0", "02010208": "2.1.2.8", "2.1": "unknown", "0201030": "unknown"}
	for in, want := range tests {
		if got := DecodeVersion(in); got != want {
			t.Errorf("DecodeVersion(%q) = %s, want %s", in, got, want)
		}
	}
}
