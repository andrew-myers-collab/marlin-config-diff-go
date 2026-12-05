package mcd

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"
)

func oneSlot(text string) []Slot {
	defs, _ := Parse(text, "C.h")
	return []Slot{{"", defs}}
}

func slot(name, text string) Slot {
	defs, _ := Parse(text, name)
	return Slot{name, defs}
}

func statuses(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Status+" "+r.Key.Name)
	}
	return out
}

func TestDiffStatuses(t *testing.T) {
	tests := []struct {
		name     string
		old, new string
		showAll  bool
		want     []string
	}{
		{"added", "", "#define A 1\n", false, []string{"ADDED A"}},
		{"removed", "#define A 1\n", "", false, []string{"REMOVED A"}},
		{"enabled", "//#define A\n", "#define A\n", false, []string{"ENABLED A"}},
		{"disabled", "#define A\n", "//#define A\n", false, []string{"DISABLED A"}},
		{"changed and unchanged", "#define A 1\n#define B 2\n", "#define A 5\n#define B 2.0\n", true,
			[]string{"CHANGED A", "UNCHANGED B"}},
		{"off value change hidden", "//#define A 1\n", "//#define A 2\n", false, []string{"UNCHANGED A"}},
		{"off value change with show all", "//#define A 1\n", "//#define A 2\n", true, []string{"CHANGED A"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := statuses(Diff(oneSlot(tc.old), oneSlot(tc.new), tc.showAll))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDiffMovedWithValueChange(t *testing.T) {
	old := []Slot{slot("Configuration_adv.h", "#define A 1\n"), slot("Configuration.h", "")}
	new := []Slot{slot("Configuration.h", "#define A 2\n"), slot("Configuration_adv.h", "")}
	rows := Diff(old, new, false)
	if len(rows) != 1 || rows[0].Status != "MOVED" || rows[0].Also != "CHANGED" || rows[0].Slot != "Configuration.h" {
		t.Errorf("rows %+v", rows)
	}
}

func TestDiffGuardIsPartOfKey(t *testing.T) {
	got := statuses(Diff(oneSlot("#if X\n#define A 1\n#endif\n"), oneSlot("#if Y\n#define A 1\n#endif\n"), false))
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"ADDED A", "REMOVED A"}) {
		t.Errorf("got %v", got)
	}
}

func TestDiffRowOrderFileThenLine(t *testing.T) {
	old := []Slot{slot("Configuration.h", "#define B 1\n#define A 1\n"), slot("Configuration_adv.h", "#define C 1\n")}
	new := []Slot{slot("Configuration.h", "#define B 2\n#define A 2\n"), slot("Configuration_adv.h", "#define C 2\n")}
	var got []string
	for _, r := range Diff(old, new, false) {
		got = append(got, r.Rec().File+" "+r.Key.Name)
	}
	want := []string{"Configuration.h B", "Configuration.h A", "Configuration_adv.h C"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestCountsJSONKeepsStatusOrder(t *testing.T) {
	c := Count([]Row{{Status: "CHANGED"}, {Status: "CHANGED"}, {Status: "MOVED"}})
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ADDED":0,"REMOVED":0,"MOVED":1,"ENABLED":0,"DISABLED":0,"CHANGED":2,"UNCHANGED":0}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}
