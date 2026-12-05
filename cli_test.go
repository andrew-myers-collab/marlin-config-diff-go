package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// runCLI runs one command line and returns exit code, stdout, and stderr.
func runCLI(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// lf normalizes line ends, so a CRLF checkout on Windows compares equal.
func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

type goldenCase struct {
	output string
	code   int
	args   []string
}

// readManifest reads golden/manifest.tsv: output file, exit code, arguments.
func readManifest(t *testing.T) []goldenCase {
	t.Helper()
	data, err := os.ReadFile("golden/manifest.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var cases []goldenCase
	for _, line := range strings.Split(strings.TrimSpace(lf(string(data))), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			t.Fatalf("bad manifest line %q", line)
		}
		code, err := strconv.Atoi(f[1])
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, goldenCase{f[0], code, strings.Fields(f[2])})
	}
	return cases
}

// checkGolden runs every manifest row of one case folder and compares the
// output and the exit code with the files made by the original tool.
func checkGolden(t *testing.T, folder string) {
	n := 0
	for _, gc := range readManifest(t) {
		if !strings.HasPrefix(gc.output, "golden/"+folder+"/") {
			continue
		}
		n++
		t.Run(filepath.Base(gc.output), func(t *testing.T) {
			want, err := os.ReadFile(gc.output)
			if err != nil {
				t.Fatal(err)
			}
			code, got, _ := runCLI(gc.args...)
			if code != gc.code {
				t.Errorf("exit code %d, want %d", code, gc.code)
			}
			if got != lf(string(want)) {
				t.Errorf("output differs from %s\n--- got ---\n%s\n--- want ---\n%s", gc.output, got, want)
			}
		})
	}
	if n < 10 {
		t.Fatalf("only %d manifest rows for golden/%s", n, folder)
	}
}

func TestGoldenClean(t *testing.T)   { checkGolden(t, "clean") }
func TestGoldenDefects(t *testing.T) { checkGolden(t, "defects") }
func TestGoldenEdge(t *testing.T)    { checkGolden(t, "edge") }
func TestGoldenRules(t *testing.T)   { checkGolden(t, "rules") }

func TestDemoExitsZeroWithPlantedRisks(t *testing.T) {
	code, out, _ := runCLI("demo")
	if code != 0 {
		t.Fatalf("demo exit %d, want 0", code)
	}
	first := strings.Split(strings.SplitN(out, "RISKS (9)\n", 2)[1], "\n")[0]
	if !strings.HasPrefix(first, "CRITICAL  RISK002") {
		t.Errorf("first risk line %q", first)
	}
	if !strings.Contains(out, "moved 1") {
		t.Error("demo output has no moved row")
	}
}

func TestExitCodes(t *testing.T) {
	tmp := t.TempDir()
	empty := filepath.Join(tmp, "empty.h")
	binary := filepath.Join(tmp, "bin.h")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte{0, 1, 2}, 0o644); err != nil {
		t.Fatal(err)
	}
	stock, a, b := "samples/stock", "samples/printer-a", "samples/printer-b"
	tests := []struct {
		name string
		args []string
		code int
		err  string
	}{
		{"safe printer passes default gate", []string{"diff", stock, a}, 0, ""},
		{"planted risks fail default gate", []string{"risks", stock, b}, 1, ""},
		{"fail-on critical", []string{"risks", stock, b, "--fail-on", "critical"}, 1, ""},
		{"fail-on info with info only", []string{"risks", stock, a, "--fail-on", "info"}, 1, ""},
		{"fail-on none", []string{"risks", stock, b, "--fail-on", "none"}, 0, ""},
		{"option with equals sign", []string{"risks", stock, a, "--fail-on=info", "--format=json"}, 1, ""},
		{"empty files", []string{"diff", empty, empty}, 0, ""},
		{"missing file", []string{"diff", stock, "samples/nope"}, 2, "not found"},
		{"binary file", []string{"show", binary}, 2, "not a text file"},
		{"directory without headers", []string{"show", tmp}, 2, "no Configuration.h or Configuration_adv.h found"},
		{"file against directory", []string{"diff", "samples/stock/Configuration.h", stock}, 2, "both be files"},
		{"bad format value", []string{"diff", stock, a, "--format", "xml"}, 2, "invalid choice"},
		{"bad fail-on value", []string{"risks", stock, a, "--fail-on", "low"}, 2, "invalid choice"},
		{"wrong option", []string{"diff", stock, a, "--bogus"}, 2, "unrecognized"},
		{"option without value", []string{"diff", stock, a, "--format"}, 2, "expected one argument"},
		{"one path only", []string{"diff", "only-one"}, 2, "required"},
		{"extra path", []string{"version", stock, a}, 2, "unrecognized"},
		{"unknown command", []string{"merge", stock, a}, 2, "invalid command"},
		{"no command", nil, 2, "required"},
		{"bad grep pattern", []string{"show", stock, "--grep", "("}, 2, "bad --grep pattern"},
		{"help", []string{"--help"}, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := runCLI(tc.args...)
			if code != tc.code {
				t.Errorf("exit %d, want %d", code, tc.code)
			}
			if !strings.Contains(errOut, tc.err) {
				t.Errorf("stderr %q has no %q", errOut, tc.err)
			}
		})
	}
}

func TestEmptyFilesReport(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.h")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, out, _ := runCLI("diff", empty, empty)
	for _, want := range []string{"empty.h  changed 0", "(no changes)", "RISKS (0)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output has no %q:\n%s", want, out)
		}
	}
	if _, out, _ := runCLI("show", empty, "--format", "json"); out != "[]\n" {
		t.Errorf("show json = %q", out)
	}
	if _, out, _ := runCLI("version", empty); out != "no version macro found\n" {
		t.Errorf("version = %q", out)
	}
}

func TestOutFileLeavesStdoutEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.json")
	code, out, _ := runCLI("risks", "samples/stock", "samples/printer-b", "--format", "json", "--out", path)
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Risks []struct{ ID string } `json:"risks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Risks[0].ID != "RISK002" {
		t.Errorf("first risk %s", doc.Risks[0].ID)
	}
}

func TestShowPrintsParseIssuesOnStderr(t *testing.T) {
	_, _, errOut := runCLI("show", "samples/broken/Configuration.h")
	for _, want := range []string{"PARSE002 Configuration.h:20", "PARSE001 Configuration.h:52"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr has no %q: %s", want, errOut)
		}
	}
}

func TestFakeDefineInCommentNeverShown(t *testing.T) {
	for _, args := range [][]string{
		{"diff", "samples/stock", "samples/printer-b", "--show", "all"},
		{"show", "samples/stock"},
		{"show", "samples/stock", "--format", "json"},
	} {
		if _, out, _ := runCLI(args...); strings.Contains(out, "FAKE_IN_COMMENT") {
			t.Errorf("%v shows FAKE_IN_COMMENT", args)
		}
	}
}

func TestInputFilesNotChanged(t *testing.T) {
	path := "samples/stock/Configuration.h"
	before, _ := os.ReadFile(path)
	runCLI("diff", "samples/stock", "samples/printer-b")
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Error("input file changed")
	}
}

func TestDefectsJSONMatchesOriginalSample(t *testing.T) {
	// The original ships samples/expected/printer-b.json; paths aside it is the golden diff.json.
	want, err := os.ReadFile("samples/expected/printer-b.json")
	if err != nil {
		t.Fatal(err)
	}
	_, got, _ := runCLI("diff", "samples/stock", "samples/printer-b", "--format", "json")
	if got != lf(string(want)) {
		t.Errorf("output differs from samples/expected/printer-b.json")
	}
}
