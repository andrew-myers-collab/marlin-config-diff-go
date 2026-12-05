package mcd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Label names one file slot in the summary.
type Label struct {
	Slot string
	Name string
}

// Result is everything a diff or risks report needs.
type Result struct {
	Old      string
	New      string
	Labels   []Label   // in report order
	Rows     []Row     // already filtered by --show
	Summary  Counts    // over all rows, before the filter
	Findings []Finding // sorted
}

func slashPath(p string) string { return strings.ReplaceAll(p, `\`, "/") }

func loc(d *Define) string { return d.File + ":" + strconv.Itoa(d.Line) }

func describe(d *Define) string {
	if d == nil {
		return ""
	}
	return strings.TrimSpace(d.State + " " + d.Value)
}

func detail(r Row) string {
	switch r.Status {
	case "ADDED":
		return "-> " + describe(r.New)
	case "REMOVED":
		return describe(r.Old) + " ->"
	case "UNCHANGED":
		return describe(r.New)
	case "CHANGED":
		return r.Old.Value + " -> " + r.New.Value
	case "MOVED":
		extra := ""
		if r.Also != "" {
			extra = fmt.Sprintf("  (%s: %s -> %s)", strings.ToLower(r.Also), describe(r.Old), describe(r.New))
		}
		return "from " + loc(r.Old) + extra
	}
	return describe(r.Old) + " -> " + describe(r.New) // ENABLED, DISABLED
}

func rowName(r Row) string {
	if r.Key.Guard != "" {
		return r.Key.Name + "  [if " + r.Key.Guard + "]"
	}
	return r.Key.Name
}

// pad left-aligns s in a field of w characters (not bytes).
func pad(s string, w int) string {
	if n := utf8.RuneCountInString(s); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

func rstrip(s string) string { return strings.TrimRightFunc(s, unicode.IsSpace) }

func width(items []string) int {
	w := 0
	for _, s := range items {
		if n := utf8.RuneCountInString(s); n > w {
			w = n
		}
	}
	return w
}

func fileCounts(res Result) []Counts {
	out := make([]Counts, len(res.Labels))
	for i, l := range res.Labels {
		c := Counts{}
		for _, s := range Statuses {
			c[s] = 0
		}
		for _, r := range res.Rows {
			if r.Slot == l.Slot {
				c[r.Status]++
			}
		}
		out[i] = c
	}
	return out
}

func summaryLine(label string, c Counts) string {
	return fmt.Sprintf("%s  changed %d  enabled %d  disabled %d  added %d  removed %d  moved %d",
		label, c["CHANGED"], c["ENABLED"], c["DISABLED"], c["ADDED"], c["REMOVED"], c["MOVED"])
}

func riskLines(findings []Finding) []string {
	lines := []string{fmt.Sprintf("RISKS (%d)", len(findings))}
	for _, f := range findings {
		lines = append(lines, fmt.Sprintf("%s  %s  %s  (%s:%d)",
			pad(strings.ToUpper(f.Severity), 8), pad(f.ID, 8), f.Message, f.File, f.Line))
	}
	return lines
}

func changeLines(rows []Row) []string {
	locs := make([]string, len(rows))
	names := make([]string, len(rows))
	for i, r := range rows {
		locs[i], names[i] = loc(r.Rec()), rowName(r)
	}
	w1, w2 := width(locs), width(names)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = rstrip(fmt.Sprintf("%s %s  %s  %s", pad(r.Status, 9), pad(locs[i], w1), pad(names[i], w2), detail(r)))
	}
	return out
}

func header(res Result) string {
	return "marlin-config-diff: " + slashPath(res.Old) + " -> " + slashPath(res.New)
}

func joinLines(lines []string) string { return strings.Join(lines, "\n") + "\n" }

// TextDiff renders the plain text diff report.
func TextDiff(res Result) string {
	lines := []string{header(res), ""}
	for i, c := range fileCounts(res) {
		lines = append(lines, summaryLine(res.Labels[i].Name, c))
	}
	lines = append(lines, "")
	if changes := changeLines(res.Rows); len(changes) > 0 {
		lines = append(lines, changes...)
	} else {
		lines = append(lines, "(no changes)")
	}
	lines = append(lines, "")
	return joinLines(append(lines, riskLines(res.Findings)...))
}

// TextRisks renders the plain text risk report.
func TextRisks(res Result) string {
	return joinLines(append([]string{header(res), ""}, riskLines(res.Findings)...))
}

func cell(v string) string { return strings.ReplaceAll(v, "|", `\|`) }

// Markdown renders the Markdown report; withChanges=false gives risks only.
func Markdown(res Result, withChanges bool) string {
	out := []string{"# " + header(res), ""}
	if withChanges {
		out = append(out, "## Summary", "", "| File | Changed | Enabled | Disabled | Added | Removed | Moved |",
			"|---|---|---|---|---|---|---|")
		for i, c := range fileCounts(res) {
			out = append(out, fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d |", cell(res.Labels[i].Name),
				c["CHANGED"], c["ENABLED"], c["DISABLED"], c["ADDED"], c["REMOVED"], c["MOVED"]))
		}
		out = append(out, "", "## Changes", "", "| Status | Location | Name | Change |", "|---|---|---|---|")
		for _, r := range res.Rows {
			out = append(out, fmt.Sprintf("| %s | %s | %s | %s |", r.Status, cell(loc(r.Rec())), cell(rowName(r)), cell(detail(r))))
		}
		out = append(out, "")
	}
	out = append(out, fmt.Sprintf("## Risks (%d)", len(res.Findings)), "",
		"| Severity | ID | Name | Message | Location |", "|---|---|---|---|---|")
	for _, f := range res.Findings {
		out = append(out, fmt.Sprintf("| %s | %s | %s | %s | %s:%d |",
			strings.ToUpper(f.Severity), f.ID, cell(f.Name), cell(f.Message), cell(f.File), f.Line))
	}
	return joinLines(out)
}

// csvField quotes a field the way the original's CSV writer does (minimal quoting).
func csvField(s string) string {
	if strings.ContainsAny(s, ",\"\r\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func csvText(header []string, rows [][]string) string {
	var b strings.Builder
	for _, row := range append([][]string{header}, rows...) {
		for i, f := range row {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(csvField(f))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func stateValue(d *Define) (string, string) {
	if d == nil {
		return "", ""
	}
	return d.State, d.Value
}

// CSVDiff lists the change rows as CSV.
func CSVDiff(res Result) string {
	rows := make([][]string, 0, len(res.Rows))
	for _, r := range res.Rows {
		rec := r.Rec()
		os, ov := stateValue(r.Old)
		ns, nv := stateValue(r.New)
		rows = append(rows, []string{r.Status, rec.File, strconv.Itoa(rec.Line), r.Key.Name, r.Key.Guard, os, ov, ns, nv})
	}
	return csvText([]string{"status", "file", "line", "name", "guard", "old_state", "old_value", "new_state", "new_value"}, rows)
}

// CSVRisks lists the findings as CSV.
func CSVRisks(res Result) string {
	rows := make([][]string, 0, len(res.Findings))
	for _, f := range res.Findings {
		rows = append(rows, []string{f.ID, f.Severity, f.Name, f.Message, f.File, strconv.Itoa(f.Line)})
	}
	return csvText([]string{"id", "severity", "name", "message", "file", "line"}, rows)
}

type jsonChange struct {
	Status string  `json:"status"`
	File   string  `json:"file"`
	Line   int     `json:"line"`
	Name   string  `json:"name"`
	Guard  string  `json:"guard"`
	Also   string  `json:"also"`
	Old    *Define `json:"old"`
	New    *Define `json:"new"`
}

type jsonDoc struct {
	Old     string        `json:"old"`
	New     string        `json:"new"`
	Summary Counts        `json:"summary"`
	Changes *[]jsonChange `json:"changes,omitempty"`
	Risks   []Finding     `json:"risks"`
}

// encodeJSON writes 2-space indented JSON with raw UTF-8 and a final newline.
func encodeJSON(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(err) // only plain structs, strings, and ints are encoded
	}
	return b.String()
}

// JSONDiff renders the JSON report; withChanges=false leaves out "changes".
func JSONDiff(res Result, withChanges bool) string {
	doc := jsonDoc{Old: slashPath(res.Old), New: slashPath(res.New), Summary: res.Summary, Risks: res.Findings}
	if doc.Risks == nil {
		doc.Risks = []Finding{}
	}
	if withChanges {
		changes := make([]jsonChange, 0, len(res.Rows))
		for _, r := range res.Rows {
			rec := r.Rec()
			changes = append(changes, jsonChange{r.Status, rec.File, rec.Line, r.Key.Name, r.Key.Guard, r.Also, r.Old, r.New})
		}
		doc.Changes = &changes
	}
	return encodeJSON(doc)
}

// RenderDiff renders the diff command output in one of text, md, csv, json.
func RenderDiff(res Result, format string) string {
	switch format {
	case "md":
		return Markdown(res, true)
	case "csv":
		return CSVDiff(res)
	case "json":
		return JSONDiff(res, true)
	}
	return TextDiff(res)
}

// RenderRisks renders the risks command output in one of text, md, csv, json.
func RenderRisks(res Result, format string) string {
	switch format {
	case "md":
		return Markdown(res, false)
	case "csv":
		return CSVRisks(res)
	case "json":
		return JSONDiff(res, false)
	}
	return TextRisks(res)
}

// RenderShow lists parsed defines as text, csv, or json.
func RenderShow(defs []Define, format string) string {
	switch format {
	case "csv":
		rows := make([][]string, 0, len(defs))
		for _, d := range defs {
			rows = append(rows, []string{d.File, strconv.Itoa(d.Line), d.Name, d.State, d.Value, d.Kind, d.Guard})
		}
		return csvText([]string{"file", "line", "name", "state", "value", "kind", "guard"}, rows)
	case "json":
		if defs == nil {
			defs = []Define{}
		}
		return encodeJSON(defs)
	}
	locs := make([]string, len(defs))
	names := make([]string, len(defs))
	for i, d := range defs {
		locs[i], names[i] = loc(&d), d.Name
	}
	w1, w2 := width(locs), width(names)
	var b strings.Builder
	for i, d := range defs {
		guard := ""
		if d.Guard != "" {
			guard = "  [if " + d.Guard + "]"
		}
		b.WriteString(rstrip(fmt.Sprintf("%s  %s  %s  %s%s", pad(locs[i], w1), pad(names[i], w2), pad(d.State, 3), d.Value, guard)))
		b.WriteByte('\n')
	}
	return b.String()
}
