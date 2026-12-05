package mcd

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Severity ranks the severity names; a higher number is worse.
var Severity = map[string]int{"critical": 3, "high": 2, "warning": 1, "info": 0}

// Finding is one rule hit. JSON field order matches the original report.
type Finding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Name     string `json:"name"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// eff is the effective state of one name on one side: on when any record is
// on, with the value of the last on record.
type eff struct {
	on    bool
	value string
	kind  string
	rec   *Define // the last on record, else the last record
}

type side map[string]*eff

func (s side) on(name string) *eff {
	if e := s[name]; e != nil && e.on {
		return e
	}
	return nil
}

func effective(defines []Define) side {
	out := side{}
	for i := range defines {
		d := &defines[i]
		if d.Kind == "macro" {
			continue
		}
		cur := out[d.Name]
		if d.State == "on" || cur == nil || !cur.on {
			out[d.Name] = &eff{d.State == "on", d.Value, d.Kind, d}
		}
	}
	return out
}

type ctx struct{ old, new side }

// hit is one rule result. A nil rec means "use the location of the name".
type hit struct {
	msg string
	rec *Define
}

// unsupported says that a numeric rule met an expression value.
type unsupported struct{ msg string }

func (u unsupported) Error() string { return u.msg }

type testFunc func(c ctx, name string) ([]hit, error)

// Rule is one row of the rule table. Names nil means the test runs once.
type Rule struct {
	ID       string
	Severity string
	Names    *regexp.Regexp
	test     testFunc
}

func one(msg string) []hit { return []hit{{msg: msg}} }

func turnedOff(c ctx, name string) ([]hit, error) {
	if c.old.on(name) != nil && c.new.on(name) == nil {
		return one(name + " disabled"), nil
	}
	return nil, nil
}

func offWithSensor(sensor string) testFunc {
	return func(c ctx, name string) ([]hit, error) {
		if c.old.on(name) == nil || c.new.on(name) != nil {
			return nil, nil
		}
		shown := "(unset)"
		if s := c.new.on(sensor); s != nil {
			if n, ok := ToNumber(s.value); ok && n.Sign() == 0 {
				return nil, nil // no sensor fitted, so no protection needed
			}
			shown = s.value
		}
		return one(fmt.Sprintf("%s disabled while %s = %s", name, sensor, shown)), nil
	}
}

// numericRule fires when pred(old, new) holds for two numeric values that are on.
func numericRule(id, word string, pred func(a, b Num) bool) testFunc {
	return func(c ctx, name string) ([]hit, error) {
		o, n := c.old.on(name), c.new.on(name)
		if o == nil || n == nil {
			return nil, nil
		}
		if o.kind == "expr" || n.kind == "expr" {
			if ValuesEqual(o.value, n.value) {
				return nil, nil
			}
			return nil, unsupported{fmt.Sprintf("%s not checked for %s: value is an expression (%s -> %s)",
				id, name, o.value, n.value)}
		}
		a, okA := ToNumber(o.value)
		b, okB := ToNumber(n.value)
		if !okA || !okB || !pred(a, b) {
			return nil, nil
		}
		return one(fmt.Sprintf("%s %s %s -> %s", name, word, o.value, n.value)), nil
	}
}

func lowered(a, b Num) bool       { return b.Cmp(a) < 0 }
func raised(a, b Num) bool        { return b.Cmp(a) > 0 }
func loweredToZero(a, b Num) bool { return b.Cmp(a) < 0 && b.Sign() <= 0 }

// changedBothOn returns the two sides when both are on and the values differ.
func changedBothOn(c ctx, name string) (*eff, *eff) {
	o, n := c.old.on(name), c.new.on(name)
	if o == nil || n == nil || ValuesEqual(o.value, n.value) {
		return nil, nil
	}
	return o, n
}

func sensorChanged(c ctx, name string) ([]hit, error) {
	if o, n := changedBothOn(c, name); o != nil {
		return one(fmt.Sprintf("%s changed %s -> %s; re-check PID and protection values", name, o.value, n.value)), nil
	}
	return nil, nil
}

func listChanged(c ctx, name string) ([]hit, error) {
	o, n := changedBothOn(c, name)
	if o == nil {
		return nil, nil
	}
	if o.kind != "array" || n.kind != "array" {
		return one(fmt.Sprintf("%s changed: %s -> %s", name, o.value, n.value)), nil
	}
	a, b := Elements(o.value), Elements(n.value)
	var parts []string
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := "(none)", "(none)"
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y && !ValuesEqual(x, y) {
			parts = append(parts, fmt.Sprintf("[%d] %s -> %s", i, x, y))
		}
	}
	return one(name + " changed: " + strings.Join(parts, ", ")), nil
}

func valueChanged(c ctx, name string) ([]hit, error) {
	if o, n := changedBothOn(c, name); o != nil {
		return one(fmt.Sprintf("%s changed: %s -> %s", name, o.value, n.value)), nil
	}
	return nil, nil
}

// versionDiffers compares the raw text of a version macro on both sides.
func versionDiffers(c ctx, name string) ([]hit, error) {
	o, n := c.old.on(name), c.new.on(name)
	if o == nil || n == nil || o.value == n.value {
		return nil, nil
	}
	msg := fmt.Sprintf("%s differs: %s (%s) -> %s (%s)",
		name, o.value, DecodeVersion(o.value), n.value, DecodeVersion(n.value))
	return []hit{{msg, n.rec}}, nil
}

// versionPair checks that the two version macros agree on each side.
func versionPair(c ctx, _ string) ([]hit, error) {
	var out []hit
	for _, s := range []struct {
		label string
		side  side
	}{{"old", c.old}, {"new", c.new}} {
		h, a := s.side.on("CONFIGURATION_H_VERSION"), s.side.on("CONFIGURATION_ADV_H_VERSION")
		if h != nil && a != nil && h.value != a.value {
			out = append(out, hit{fmt.Sprintf("%s side: CONFIGURATION_H_VERSION %s differs from CONFIGURATION_ADV_H_VERSION %s",
				s.label, h.value, a.value), a.rec})
		}
	}
	return out, nil
}

func names(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:` + pattern + `)$`)
}

// Rules is the whole rule table. The tool checks only these settings.
// Rules without a test are raised elsewhere (RISK099 by the numeric rules,
// PARSE001/PARSE002 by the parser); they are listed here for completeness.
var Rules = []Rule{
	{"RISK001", "critical", names(`THERMAL_PROTECTION_HOTENDS`), turnedOff},
	{"RISK002", "critical", names(`THERMAL_PROTECTION_BED`), offWithSensor("TEMP_SENSOR_BED")},
	{"RISK003", "high", names(`THERMAL_PROTECTION_CHAMBER`), offWithSensor("TEMP_SENSOR_CHAMBER")},
	{"RISK004", "high", names(`PREVENT_COLD_EXTRUSION`), turnedOff},
	{"RISK005", "warning", names(`EXTRUDE_MINTEMP`), numericRule("RISK005", "lowered", lowered)},
	{"RISK006", "high", names(`HEATER_[0-7]_MAXTEMP|BED_MAXTEMP|CHAMBER_MAXTEMP`),
		numericRule("RISK006", "raised", raised)},
	{"RISK007", "warning", names(`THERMAL_PROTECTION_PERIOD|THERMAL_PROTECTION_HYSTERESIS|WATCH_TEMP_PERIOD|` +
		`THERMAL_PROTECTION_BED_PERIOD|THERMAL_PROTECTION_BED_HYSTERESIS|WATCH_BED_TEMP_PERIOD`),
		numericRule("RISK007", "raised", raised)},
	{"RISK008", "warning", names(`WATCH_TEMP_INCREASE|WATCH_BED_TEMP_INCREASE`),
		numericRule("RISK008", "lowered", lowered)},
	{"RISK009", "high", names(`HEATER_[0-7]_MINTEMP|BED_MINTEMP`),
		numericRule("RISK009", "lowered", loweredToZero)},
	{"RISK010", "high", names(`MIN_SOFTWARE_ENDSTOPS|MAX_SOFTWARE_ENDSTOPS`), turnedOff},
	{"RISK011", "warning", names(`TEMP_SENSOR_(?:[0-9]+|BED)`), sensorChanged},
	{"RISK012", "warning", names(`HOTEND_OVERSHOOT|BED_OVERSHOOT`), numericRule("RISK012", "raised", raised)},
	{"RISK013", "warning", names(`PREVENT_LENGTHY_EXTRUDE`), turnedOff},
	{"RISK014", "info", names(`DEFAULT_AXIS_STEPS_PER_UNIT|DEFAULT_MAX_FEEDRATE|DEFAULT_MAX_ACCELERATION`), listChanged},
	{"RISK015", "info", names(`MOTHERBOARD|SERIAL_PORT|BAUDRATE`), valueChanged},
	{"RISK099", "info", nil, nil},
	{"VER001", "warning", names(`CONFIGURATION_H_VERSION|CONFIGURATION_ADV_H_VERSION`), versionDiffers},
	{"VER002", "warning", nil, versionPair},
	{"PARSE001", "warning", nil, nil},
	{"PARSE002", "info", nil, nil},
}

// location gives the file and line of a name: the new side first.
func (c ctx) location(name string) (string, int) {
	e := c.new[name]
	if e == nil {
		e = c.old[name]
	}
	if e == nil {
		return "", 0
	}
	return e.rec.File, e.rec.Line
}

// RunRules runs the rule table on the old and new defines of all files.
func RunRules(oldDefs, newDefs []Define) []Finding {
	c := ctx{effective(oldDefs), effective(newDefs)}
	var found []Finding
	for _, rule := range Rules {
		if rule.test == nil {
			continue
		}
		for _, name := range c.namesFor(rule.Names) {
			hits, err := rule.test(c, name)
			if u, ok := err.(unsupported); ok {
				file, line := c.location(name)
				found = append(found, Finding{"RISK099", "info", name, u.msg, file, line})
				continue
			}
			for _, h := range hits {
				f := Finding{ID: rule.ID, Severity: rule.Severity, Name: name, Message: h.msg}
				if h.rec == nil {
					f.File, f.Line = c.location(name)
				} else {
					f.File, f.Line, f.Name = h.rec.File, h.rec.Line, h.rec.Name
				}
				found = append(found, f)
			}
		}
	}
	return found
}

// namesFor returns the sorted names of both sides that match rx, or one
// empty name for a rule that runs once.
func (c ctx) namesFor(rx *regexp.Regexp) []string {
	if rx == nil {
		return []string{""}
	}
	set := map[string]bool{}
	for _, s := range []side{c.old, c.new} {
		for n := range s {
			if rx.MatchString(n) {
				set[n] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// SortFindings orders findings by severity (worst first), ID, file, line, name.
func SortFindings(f []Finding) {
	sort.SliceStable(f, func(i, j int) bool {
		a, b := f[i], f[j]
		switch {
		case Severity[a.Severity] != Severity[b.Severity]:
			return Severity[a.Severity] > Severity[b.Severity]
		case a.ID != b.ID:
			return a.ID < b.ID
		case a.File != b.File:
			return a.File < b.File
		case a.Line != b.Line:
			return a.Line < b.Line
		}
		return a.Name < b.Name
	})
}
