// Command marlin-config-diff-go compares two sets of Marlin firmware
// configuration headers and flags changes that weaken safety settings.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"example.com/marlin-config-diff-go/internal/mcd"
)

// fileNames are the two standard header names read in directory mode, in order.
var fileNames = []string{"Configuration.h", "Configuration_adv.h"}

const usage = `usage: marlin-config-diff-go {diff,risks,show,version,demo} ...

  diff OLD NEW [--format text|md|csv|json] [--fail-on critical|high|warning|info|none]
               [--out FILE] [--show changes|all]
  risks OLD NEW [--format text|md|csv|json] [--fail-on LEVEL] [--out FILE]
  show PATH [--enabled-only] [--grep REGEX] [--format text|csv|json]
  version PATH
  demo
`

// usageError is a bad command line or unreadable input: exit code 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command and returns the exit code: 0 no finding at or
// above --fail-on, 1 such findings, 2 usage or input error.
func run(args []string, stdout, stderr io.Writer) int {
	code, err := dispatch(args, stdout, stderr)
	var ue usageError
	switch {
	case errors.As(err, &ue):
		fmt.Fprintf(stderr, "error: %s\n", ue.msg)
		return 2
	case err != nil:
		fmt.Fprintf(stderr, "error: %s\n", err)
		return 1
	}
	return code
}

func dispatch(args []string, stdout, stderr io.Writer) (int, error) {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 0, usagef("a command is required")
	}
	if args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return 0, nil
	}
	spec, ok := commands[args[0]]
	if !ok {
		fmt.Fprint(stderr, usage)
		return 0, usagef("invalid command %q", args[0])
	}
	o, err := parseArgs(spec, args[1:])
	if err != nil {
		return 0, err
	}
	if o.help {
		fmt.Fprint(stdout, usage)
		return 0, nil
	}
	return spec.run(o, stdout, stderr)
}

// cmdSpec describes the arguments of one command.
type cmdSpec struct {
	positional []string
	values     map[string][]string // option -> allowed values (nil: any)
	defaults   map[string]string
	flags      map[string]bool
	run        func(o opts, stdout, stderr io.Writer) (int, error)
}

type opts struct {
	pos  []string
	val  map[string]string
	flag map[string]bool
	help bool
}

var (
	reportFormats = []string{"text", "md", "csv", "json"}
	failLevels    = []string{"critical", "high", "warning", "info", "none"}
	commands      map[string]cmdSpec
)

func init() {
	diffValues := map[string][]string{"--format": reportFormats, "--fail-on": failLevels, "--out": nil, "--show": {"changes", "all"}}
	diffDefaults := map[string]string{"--format": "text", "--fail-on": "high", "--show": "changes"}
	riskValues := map[string][]string{"--format": reportFormats, "--fail-on": failLevels, "--out": nil}
	commands = map[string]cmdSpec{
		"diff":    {[]string{"OLD", "NEW"}, diffValues, diffDefaults, nil, cmdDiff},
		"risks":   {[]string{"OLD", "NEW"}, riskValues, diffDefaults, nil, cmdRisks},
		"show":    {[]string{"PATH"}, map[string][]string{"--grep": nil, "--format": {"text", "csv", "json"}}, map[string]string{"--format": "text"}, map[string]bool{"--enabled-only": true}, cmdShow},
		"version": {[]string{"PATH"}, nil, nil, nil, cmdVersion},
		"demo":    {nil, nil, nil, nil, cmdDemo},
	}
}

// parseArgs reads options in any position, as "--opt value" or "--opt=value".
func parseArgs(spec cmdSpec, args []string) (opts, error) {
	o := opts{val: map[string]string{}, flag: map[string]bool{}}
	for k, v := range spec.defaults {
		o.val[k] = v
	}
	onlyPos := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case onlyPos || a == "-" || !strings.HasPrefix(a, "-"):
			o.pos = append(o.pos, a)
		case a == "--":
			onlyPos = true
		case a == "-h" || a == "--help":
			o.help = true
		case spec.flags[a]:
			o.flag[a] = true
		default:
			name, value, hasValue := strings.Cut(a, "=")
			allowed, known := spec.values[name]
			if !known {
				return o, usagef("unrecognized argument: %s", a)
			}
			if !hasValue {
				if i+1 >= len(args) {
					return o, usagef("%s: expected one argument", name)
				}
				i++
				value = args[i]
			}
			if allowed != nil && !contains(allowed, value) {
				return o, usagef("%s: invalid choice: %q (choose from %s)", name, value, strings.Join(allowed, ", "))
			}
			o.val[name] = value
		}
	}
	if len(o.pos) < len(spec.positional) && !o.help {
		return o, usagef("the following arguments are required: %s", strings.Join(spec.positional[len(o.pos):], ", "))
	}
	if len(o.pos) > len(spec.positional) {
		return o, usagef("unrecognized arguments: %s", strings.Join(o.pos[len(spec.positional):], " "))
	}
	return o, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// load parses a header file, or the standard headers of a directory.
func load(path string) (isDir bool, slots []mcd.Slot, issues []mcd.Issue, err error) {
	info, statErr := os.Stat(path)
	type file struct{ slot, path string }
	var files []file
	switch {
	case statErr == nil && info.IsDir():
		isDir = true
		for _, n := range fileNames {
			p := filepath.Join(path, n)
			if fi, e := os.Stat(p); e == nil && fi.Mode().IsRegular() {
				files = append(files, file{n, p})
			}
		}
		if len(files) == 0 {
			return false, nil, nil, usagef("%s: no %s found", path, strings.Join(fileNames, " or "))
		}
	case statErr == nil && info.Mode().IsRegular():
		files = []file{{"", path}}
	default:
		return false, nil, nil, usagef("%s: file or directory not found", path)
	}
	for _, f := range files {
		data, e := os.ReadFile(f.path)
		if e != nil {
			var pe *fs.PathError
			if errors.As(e, &pe) {
				e = pe.Err
			}
			return false, nil, nil, usagef("%s: %v", f.path, e)
		}
		text, e := mcd.DecodeText(data)
		if e != nil {
			return false, nil, nil, usagef("%s: %v", f.path, e)
		}
		defs, iss := mcd.Parse(text, filepath.Base(f.path))
		slots = append(slots, mcd.Slot{Name: f.slot, Defines: defs})
		issues = append(issues, iss...)
	}
	return isDir, slots, issues, nil
}

// allDefines joins the slots in standard file order.
func allDefines(slots []mcd.Slot) []mcd.Define {
	rank := func(s string) int {
		for i, n := range fileNames {
			if n == s {
				return i
			}
		}
		return 9
	}
	ordered := append([]mcd.Slot(nil), slots...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ri, rj := rank(ordered[i].Name), rank(ordered[j].Name)
		if ri != rj {
			return ri < rj
		}
		return ordered[i].Name < ordered[j].Name
	})
	var out []mcd.Define
	for _, s := range ordered {
		out = append(out, s.Defines...)
	}
	return out
}

func analyze(oldPath, newPath string, showAll bool) (mcd.Result, error) {
	oldDir, oldSlots, oldIss, err := load(oldPath)
	if err != nil {
		return mcd.Result{}, err
	}
	newDir, newSlots, newIss, err := load(newPath)
	if err != nil {
		return mcd.Result{}, err
	}
	if oldDir != newDir {
		return mcd.Result{}, usagef("OLD and NEW must both be files or both be directories")
	}
	all := mcd.Diff(oldSlots, newSlots, showAll)
	rows := all
	if !showAll {
		rows = nil
		for _, r := range all {
			if r.Status != "UNCHANGED" {
				rows = append(rows, r)
			}
		}
	}
	// One label per file slot; file mode uses the NEW file name.
	seen := map[string]bool{}
	for _, s := range append(append([]mcd.Slot(nil), oldSlots...), newSlots...) {
		seen[s.Name] = true
	}
	var labels []mcd.Label
	for s := range seen {
		name := s
		if name == "" {
			name = filepath.Base(newPath)
		}
		labels = append(labels, mcd.Label{Slot: s, Name: name})
	}
	sort.Slice(labels, func(i, j int) bool { return labels[i].Slot < labels[j].Slot })

	findings := mcd.RunRules(allDefines(oldSlots), allDefines(newSlots))
	for _, side := range []struct {
		label  string
		issues []mcd.Issue
	}{{"old", oldIss}, {"new", newIss}} {
		for _, i := range side.issues {
			findings = append(findings, mcd.Finding{ID: i.ID, Severity: i.Severity, Message: "[" + side.label + "] " + i.Message, File: i.File, Line: i.Line})
		}
	}
	mcd.SortFindings(findings)
	return mcd.Result{Old: oldPath, New: newPath, Labels: labels, Rows: rows, Summary: mcd.Count(all), Findings: findings}, nil
}

func failCode(findings []mcd.Finding, failOn string) int {
	if failOn == "none" {
		return 0
	}
	for _, f := range findings {
		if mcd.Severity[f.Severity] >= mcd.Severity[failOn] {
			return 1
		}
	}
	return 0
}

func emit(text, out string, stdout io.Writer) error {
	if out == "" {
		_, err := io.WriteString(stdout, text)
		return err
	}
	return os.WriteFile(out, []byte(text), 0o644)
}

func cmdDiff(o opts, stdout, _ io.Writer) (int, error) {
	res, err := analyze(o.pos[0], o.pos[1], o.val["--show"] == "all")
	if err != nil {
		return 0, err
	}
	if err := emit(mcd.RenderDiff(res, o.val["--format"]), o.val["--out"], stdout); err != nil {
		return 0, err
	}
	return failCode(res.Findings, o.val["--fail-on"]), nil
}

func cmdRisks(o opts, stdout, _ io.Writer) (int, error) {
	res, err := analyze(o.pos[0], o.pos[1], false)
	if err != nil {
		return 0, err
	}
	if err := emit(mcd.RenderRisks(res, o.val["--format"]), o.val["--out"], stdout); err != nil {
		return 0, err
	}
	return failCode(res.Findings, o.val["--fail-on"]), nil
}

func cmdShow(o opts, stdout, stderr io.Writer) (int, error) {
	_, slots, issues, err := load(o.pos[0])
	if err != nil {
		return 0, err
	}
	defs := allDefines(slots)
	if o.flag["--enabled-only"] {
		defs = filter(defs, func(d mcd.Define) bool { return d.State == "on" })
	}
	if pattern, ok := o.val["--grep"]; ok {
		rx, err := regexp.Compile(pattern)
		if err != nil {
			return 0, usagef("bad --grep pattern: %v", err)
		}
		defs = filter(defs, func(d mcd.Define) bool { return rx.MatchString(d.Name) })
	}
	for _, i := range issues {
		fmt.Fprintf(stderr, "%s %s:%d %s\n", i.ID, i.File, i.Line, i.Message)
	}
	_, err = io.WriteString(stdout, mcd.RenderShow(defs, o.val["--format"]))
	return 0, err
}

func filter(defs []mcd.Define, keep func(mcd.Define) bool) []mcd.Define {
	var out []mcd.Define
	for _, d := range defs {
		if keep(d) {
			out = append(out, d)
		}
	}
	return out
}

func cmdVersion(o opts, stdout, _ io.Writer) (int, error) {
	_, slots, _, err := load(o.pos[0])
	if err != nil {
		return 0, err
	}
	shown := false
	for _, d := range allDefines(slots) {
		if d.State == "on" && (d.Name == "CONFIGURATION_H_VERSION" || d.Name == "CONFIGURATION_ADV_H_VERSION") {
			fmt.Fprintf(stdout, "%s  %s %s = %s\n", d.File, d.Name, d.Value, mcd.DecodeVersion(d.Value))
			shown = true
		}
	}
	if !shown {
		fmt.Fprintln(stdout, "no version macro found")
	}
	return 0, nil
}

// cmdDemo runs the README demo of the original: diff stock against printer-b
// with --fail-on none, so it exits 0 while it lists the planted risks.
func cmdDemo(_ opts, stdout, stderr io.Writer) (int, error) {
	return dispatch([]string{"diff", "samples/stock", "samples/printer-b", "--fail-on", "none"}, stdout, stderr)
}
