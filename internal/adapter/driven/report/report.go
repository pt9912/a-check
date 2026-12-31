// Package report is the reporting adapter (ARC-005): in the text form it renders
// findings on stdout and a per-rule summary on stderr, in the forms json and
// junit the whole document on stdout, and it yields the finding exit code
// (0 = none open, 1 = at least one open finding) per SPEC-CLI-001. Exit code 2
// (usage/config error) is owned by the composition root (ARC-006).
package report

import (
	"fmt"
	"io"
	"sort"

	"github.com/pt9912/a-check/internal/hexagon/core"
	"github.com/pt9912/a-check/internal/hexagon/port"
)

// Adapter implements port.ReportPort.
type Adapter struct {
	out io.Writer
	err io.Writer
}

// New returns a reporting adapter writing to out (findings or the document) and
// err (summary of the text form).
func New(out, err io.Writer) port.ReportPort { return Adapter{out: out, err: err} }

// Report renders r deterministically and returns the exit code 0/1, which is the
// same in every form.
func (a Adapter) Report(r core.Report) int {
	switch r.Format {
	case core.FormatJSON:
		a.reportJSON(r)
	case core.FormatJUnit:
		a.reportJUnit(r)
	default:
		a.reportText(r)
	}
	return exitCode(open(r))
}

func (a Adapter) reportText(r core.Report) {
	for _, f := range r.Findings {
		covered := ""
		if f.Exception != "" {
			covered = " [" + coveredBy(r, f) + "]"
		}
		writef(a.out, "%s%s\n", findingLine(r, f), covered)
	}
	left := open(r)
	for _, c := range countRules(left) {
		writef(a.err, "%s: %d\n", c.Rule, c.Count)
	}
	writef(a.err, "gesamt: %d Befund(e)\n", len(left))
	if x := r.Exceptions; x != nil {
		writef(a.err, "ausnahmen: %d deklariert, %d Befund(e) gedeckt, Stichtag %s\n", len(x.Entries), len(r.Findings)-len(left), x.Today)
	}
}

func exitCode(findings []core.Finding) int {
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// findingLine is the finding line of the text form, without a line break.
func findingLine(r core.Report, f core.Finding) string {
	return fmt.Sprintf("%s:%d: %s: %s%s", f.Path, f.Line, f.Rule, f.Msg, suffix(r, f))
}

// countRules counts the findings per rule, sorted by rule name.
func countRules(findings []core.Finding) []ruleCount {
	counts := map[string]int{}
	for _, f := range findings {
		counts[f.Rule]++
	}
	rules := make([]string, 0, len(counts))
	for r := range counts {
		rules = append(rules, r)
	}
	sort.Strings(rules)
	out := make([]ruleCount, 0, len(rules))
	for _, r := range rules {
		out = append(out, ruleCount{Rule: r, Count: counts[r]})
	}
	return out
}

// suffix returns ` [id=… quelle=… ziel=…]`, an empty value as `-` and a layer
// name on one line (SPEC-CLI-001); nothing without a configured id.
func suffix(r core.Report, f core.Finding) string {
	if !r.IDs {
		return ""
	}
	return " [id=" + orDash(f.ID) + " quelle=" + orDash(core.OneLine(f.Source)) + " ziel=" + orDash(core.OneLine(f.Target)) + "]"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// writef writes to a CLI stream; stream write errors are intentionally ignored
// (a broken pipe is handled by the OS) — kept explicit, no inline suppression
// (AGENTS.md §3.2).
func writef(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
