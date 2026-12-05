package mcd

import (
	"reflect"
	"strings"
	"testing"
)

func risks(old, new string) []Finding {
	o, _ := Parse(old, "C.h")
	n, _ := Parse(new, "C.h")
	return RunRules(o, n)
}

func ids(f []Finding) []string {
	out := []string{}
	for _, x := range f {
		out = append(out, x.ID)
	}
	return out
}

func TestRules(t *testing.T) {
	const bedOn = "#define THERMAL_PROTECTION_BED\n"
	const bedOff = "//#define THERMAL_PROTECTION_BED\n"
	tests := []struct {
		name     string
		old, new string
		want     []string
		msg      string // part of the first message, if set
	}{
		{"RISK001 fires", "#define THERMAL_PROTECTION_HOTENDS\n", "//#define THERMAL_PROTECTION_HOTENDS\n", []string{"RISK001"}, "THERMAL_PROTECTION_HOTENDS disabled"},
		{"RISK001 silent when still on", "#define THERMAL_PROTECTION_HOTENDS\n", "#define THERMAL_PROTECTION_HOTENDS\n", []string{}, ""},
		{"RISK002 fires with bed sensor", bedOn + "#define TEMP_SENSOR_BED 1\n", bedOff + "#define TEMP_SENSOR_BED 1\n", []string{"RISK002"}, "TEMP_SENSOR_BED = 1"},
		{"RISK002 silent without bed", bedOn + "#define TEMP_SENSOR_BED 1\n", bedOff + "#define TEMP_SENSOR_BED 0\n", []string{"RISK011"}, ""},
		{"RISK002 sensor unset", bedOn, bedOff, []string{"RISK002"}, "TEMP_SENSOR_BED = (unset)"},
		{"RISK003 chamber", "#define THERMAL_PROTECTION_CHAMBER\n", "#define TEMP_SENSOR_CHAMBER 5\n", []string{"RISK003"}, "TEMP_SENSOR_CHAMBER = 5"},
		{"RISK004 absent counts as off", "#define PREVENT_COLD_EXTRUSION\n", "", []string{"RISK004"}, ""},
		{"RISK005 decrease", "#define EXTRUDE_MINTEMP 170\n", "#define EXTRUDE_MINTEMP 140\n", []string{"RISK005"}, "EXTRUDE_MINTEMP lowered 170 -> 140"},
		{"RISK005 increase silent", "#define EXTRUDE_MINTEMP 170\n", "#define EXTRUDE_MINTEMP 180\n", []string{}, ""},
		{"RISK006 heater 3", "#define HEATER_3_MAXTEMP 275\n", "#define HEATER_3_MAXTEMP 300\n", []string{"RISK006"}, "HEATER_3_MAXTEMP raised 275 -> 300"},
		{"RISK006 heater 8 not in table", "#define HEATER_8_MAXTEMP 275\n", "#define HEATER_8_MAXTEMP 300\n", []string{}, ""},
		{"RISK006 hex and float", "#define BED_MAXTEMP 0x96\n", "#define BED_MAXTEMP 150.5\n", []string{"RISK006"}, ""},
		{"RISK006 equal number silent", "#define BED_MAXTEMP 150\n", "#define BED_MAXTEMP 150.0\n", []string{}, ""},
		{"RISK007 increase", "#define WATCH_TEMP_PERIOD 40\n", "#define WATCH_TEMP_PERIOD 60\n", []string{"RISK007"}, ""},
		{"RISK007 decrease silent", "#define WATCH_TEMP_PERIOD 40\n", "#define WATCH_TEMP_PERIOD 20\n", []string{}, ""},
		{"RISK008", "#define WATCH_BED_TEMP_INCREASE 2\n", "#define WATCH_BED_TEMP_INCREASE 1\n", []string{"RISK008"}, ""},
		{"RISK009 to zero", "#define BED_MINTEMP 5\n", "#define BED_MINTEMP 0\n", []string{"RISK009"}, ""},
		{"RISK009 above zero silent", "#define BED_MINTEMP 5\n", "#define BED_MINTEMP 1\n", []string{}, ""},
		{"RISK010", "#define MIN_SOFTWARE_ENDSTOPS\n", "//#define MIN_SOFTWARE_ENDSTOPS\n", []string{"RISK010"}, ""},
		{"RISK011 sensor change", "#define TEMP_SENSOR_0 1\n", "#define TEMP_SENSOR_0 5\n", []string{"RISK011"}, "re-check PID and protection values"},
		{"RISK012 overshoot", "#define HOTEND_OVERSHOOT 15\n", "#define HOTEND_OVERSHOOT 30\n", []string{"RISK012"}, ""},
		{"RISK013", "#define PREVENT_LENGTHY_EXTRUDE\n", "//#define PREVENT_LENGTHY_EXTRUDE\n", []string{"RISK013"}, ""},
		{"RISK014 element list", "#define DEFAULT_AXIS_STEPS_PER_UNIT { 80, 80, 400, 500 }\n", "#define DEFAULT_AXIS_STEPS_PER_UNIT { 80, 90, 400, 93 }\n",
			[]string{"RISK014"}, "[1] 80 -> 90, [3] 500 -> 93"},
		{"RISK014 longer list", "#define DEFAULT_MAX_FEEDRATE { 1, 2 }\n", "#define DEFAULT_MAX_FEEDRATE { 1, 2, 3 }\n", []string{"RISK014"}, "[2] (none) -> 3"},
		{"RISK015", "#define BAUDRATE 250000\n", "#define BAUDRATE 115200\n", []string{"RISK015"}, "BAUDRATE changed: 250000 -> 115200"},
		{"RISK099 expression", "#define HEATER_0_MAXTEMP 275\n", "#define HEATER_0_MAXTEMP (BASE + 5)\n", []string{"RISK099"}, "RISK006 not checked for HEATER_0_MAXTEMP"},
		{"RISK099 silent when unchanged", "#define HEATER_0_MAXTEMP (BASE + 5)\n", "#define HEATER_0_MAXTEMP (BASE + 5)\n", []string{}, ""},
		{"VER001 and VER002", "#define CONFIGURATION_H_VERSION 02010300\n#define CONFIGURATION_ADV_H_VERSION 02010300\n",
			"#define CONFIGURATION_H_VERSION 02010300\n#define CONFIGURATION_ADV_H_VERSION 02010208\n", []string{"VER001", "VER002"}, "(2.1.2.8)"},
		{"no change no finding", "#define THERMAL_PROTECTION_BED\n#define BAUDRATE 1\n", "#define THERMAL_PROTECTION_BED\n#define BAUDRATE 1\n", []string{}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			found := risks(tc.old, tc.new)
			if got := ids(found); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ids %v, want %v", got, tc.want)
			}
			if tc.msg != "" && !strings.Contains(found[0].Message, tc.msg) {
				t.Errorf("message %q has no %q", found[0].Message, tc.msg)
			}
		})
	}
}

func TestRuleSeverityAndLocation(t *testing.T) {
	f := risks("#define A 1\n#define THERMAL_PROTECTION_HOTENDS\n", "#define A 1\n\n//#define THERMAL_PROTECTION_HOTENDS\n")
	want := Finding{"RISK001", "critical", "THERMAL_PROTECTION_HOTENDS", "THERMAL_PROTECTION_HOTENDS disabled", "C.h", 3}
	if len(f) != 1 || f[0] != want {
		t.Errorf("got %+v", f)
	}
}

func TestEffectiveLastOnRecordWins(t *testing.T) {
	defs, _ := Parse("#if A\n#define BAUDRATE 1\n#else\n#define BAUDRATE 2\n#endif\n//#define BAUDRATE 3\n", "C.h")
	e := effective(defs)["BAUDRATE"]
	if !e.on || e.value != "2" || e.rec.Line != 4 {
		t.Errorf("got %+v", e)
	}
}

func TestRuleTableIDsUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Rules {
		if seen[r.ID] {
			t.Errorf("duplicate rule ID %s", r.ID)
		}
		seen[r.ID] = true
		if _, ok := Severity[r.Severity]; !ok {
			t.Errorf("%s has unknown severity %s", r.ID, r.Severity)
		}
	}
	if len(Rules) != 20 {
		t.Errorf("rule table has %d rows, want 20", len(Rules))
	}
}

func TestSortFindings(t *testing.T) {
	f := []Finding{
		{ID: "RISK015", Severity: "info", File: "a", Line: 1},
		{ID: "VER001", Severity: "warning", File: "a", Line: 1},
		{ID: "RISK005", Severity: "warning", File: "b", Line: 1},
		{ID: "RISK005", Severity: "warning", File: "a", Line: 9},
		{ID: "RISK002", Severity: "critical", File: "z", Line: 1},
	}
	SortFindings(f)
	var got []string
	for _, x := range f {
		got = append(got, x.ID+"@"+x.File)
	}
	want := []string{"RISK002@z", "RISK005@a", "RISK005@b", "VER001@a", "RISK015@a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
