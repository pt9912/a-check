package core

import (
	"fmt"
	"path"
	"strings"
)

// This file holds the time-limited exceptions of AC-FA-CONF-004 (ADR-0056): the
// load-time check, which finding an entry covers, and the two findings an entry
// can become itself. No rule reads them. The core reads no clock: the reference
// day arrives as a value.

// Exception is one exceptions entry. Expires is the last valid day as
// YYYY-MM-DD, so days compare as strings. Owner, Reason, ApprovedBy and Ref are
// on one line, Scope has no leading ./.
type Exception struct {
	ID         string
	Rule       string
	Scope      string
	Symbol     string
	Pattern    string
	Owner      string
	Reason     string
	ApprovedBy string
	Expires    string
	Ref        string
	Line       int // line of the entry in the configuration
}

// exceptionFields says for a rule whether its findings can carry a symbol and a
// pattern (field table of SPEC-RULE-001). ok is false for the rules whose
// findings lie in the configuration file; no exception covers those.
//
// EvaluateShapes and RootFindings collapse equal lines BEFORE Cover, unlike
// EvaluateBuild. That is sound only because a shape rule has neither field here:
// equal lines then have the same covering entry. Whoever gives one of them a
// field must cover before that collapse.
func exceptionFields(rule string) (symbol, pattern, ok bool) {
	switch rule {
	case "tech-leak", "port-impurity":
		return true, true, true
	case "core-impurity", "app-impurity", "lateral-adapter", "lateral-slice", "port-direction-mismatch",
		"port-locality", "wrong-direction", "import-unlisted", "implements":
		return true, false, true
	case "construct-leak", "forbidden-construct":
		return false, true, true
	case "cycle", "shape-unlisted", "shape-differs", "layer-unassigned":
		return false, false, true
	}
	return false, false, false
}

// CheckExceptions rejects an unknown or excluded rule, a symbol or pattern the
// rule never carries, a scope outside the scan root and a repeated id. A rule
// that is switched off and a scope without a file are no errors.
func CheckExceptions(entries []Exception) error {
	seen := map[string]bool{}
	for i, e := range entries {
		symbol, pattern, ok := exceptionFields(e.Rule)
		_, _, known := ruleLayers(e.Rule)
		clean := path.Clean(e.Scope)
		switch {
		case !known:
			return fmt.Errorf("exceptions[%d]: unbekannte Regel %q", i, e.Rule)
		case !ok:
			return fmt.Errorf("exceptions[%d]: für die Regel %s gibt es keine Ausnahme, ihre Befunde stehen an der Konfiguration", i, e.Rule)
		case e.Symbol != "" && !symbol:
			return fmt.Errorf("exceptions[%d]: die Regel %s trägt nie ein Symbol, symbol passt nie", i, e.Rule)
		case e.Pattern != "" && !pattern:
			return fmt.Errorf("exceptions[%d]: die Regel %s trägt nie ein Muster, pattern passt nie", i, e.Rule)
		case e.Scope == "" || path.IsAbs(e.Scope) || clean == ".." || strings.HasPrefix(clean, "../"):
			return fmt.Errorf("exceptions[%d]: scope %q liegt nicht unter der Scan-Wurzel", i, e.Scope)
		case seen[e.ID]:
			return fmt.Errorf("exceptions[%d]: id %q ist schon vergeben", i, e.ID)
		}
		seen[e.ID] = true
	}
	return nil
}

// The states of an entry in the report.
const (
	ExceptionActive  = "active"
	ExceptionExpired = "expired"
	ExceptionUnused  = "unused"
)

// ExceptionRun applies the entries to the findings of one scan and remembers
// which entry matched. A nil run covers nothing.
type ExceptionRun struct {
	today   string
	entries []Exception
	hit     []bool
}

// NewExceptionRun starts a run for the reference day today (YYYY-MM-DD).
func NewExceptionRun(entries []Exception, today string) *ExceptionRun {
	return &ExceptionRun{today: today, entries: entries, hit: make([]bool, len(entries))}
}

func (r *ExceptionRun) expired(e Exception) bool { return e.Expires < r.today }

// Cover sets the field Exception of every finding to the id of the first
// declared entry that matches and has not expired. It runs before equal finding
// lines collapse, so that an entry whose finding collapses still counts as used
// and an open finding never hides behind a covered one. A second call changes
// nothing.
func (r *ExceptionRun) Cover(fs []Finding) {
	if r == nil {
		return
	}
	for i := range fs {
		fs[i].Exception = ""
		for j, e := range r.entries {
			if !e.matches(fs[i]) {
				continue
			}
			r.hit[j] = true
			if fs[i].Exception == "" && !r.expired(e) {
				fs[i].Exception = e.ID
			}
		}
	}
}

func (e Exception) matches(f Finding) bool {
	return e.Rule == f.Rule && matchesAny(f.Path, []string{e.Scope}) &&
		(e.Symbol == "" || e.Symbol == f.Symbol) && (e.Pattern == "" || e.Pattern == f.Pattern)
}

// Findings returns exception-expired for every expired entry and
// exception-unused for every other entry that matched no finding, located at the
// entry in configPath. The messages carry no reference day: a JUnit case keeps
// its name from day to day.
func (r *ExceptionRun) Findings(configPath string) []Finding {
	var out []Finding
	for i, e := range r.entries {
		f := Finding{Path: configPath, Line: e.Line}
		switch r.status(i) {
		case ExceptionExpired:
			f.Rule, f.Msg = "exception-expired", fmt.Sprintf("Ausnahme %s galt bis %s (%s): %s", e.ID, e.Expires, e.Owner, e.Reason)
		case ExceptionUnused:
			f.Rule, f.Msg = "exception-unused", fmt.Sprintf("Ausnahme %s trifft keinen Befund: %s in %s", e.ID, e.Rule, OneLine(e.Scope))
			if e.Symbol != "" {
				f.Msg += " (" + OneLine(e.Symbol) + ")"
			}
			if e.Pattern != "" {
				f.Msg += " (Muster " + OneLine(e.Pattern) + ")"
			}
		default:
			continue
		}
		out = append(out, f)
	}
	return out
}

func (r *ExceptionRun) status(i int) string {
	switch {
	case r.expired(r.entries[i]):
		return ExceptionExpired
	case !r.hit[i]:
		return ExceptionUnused
	}
	return ExceptionActive
}

// ExceptionReport is what a report says about the exceptions.
type ExceptionReport struct {
	Today   string
	Entries []ExceptionEntry // in declaration order
}

// ExceptionEntry is one entry with its state and the number of findings it covers.
type ExceptionEntry struct {
	Exception
	Status  string
	Covered int
}

// Report counts the covered findings of the finished list fs; nil without entries.
func (r *ExceptionRun) Report(fs []Finding) *ExceptionReport {
	if len(r.entries) == 0 {
		return nil
	}
	count := map[string]int{}
	for _, f := range fs {
		count[f.Exception]++
	}
	rep := &ExceptionReport{Today: r.today}
	for i, e := range r.entries {
		rep.Entries = append(rep.Entries, ExceptionEntry{Exception: e, Status: r.status(i), Covered: count[e.ID]})
	}
	return rep
}

// Expires returns the last valid day of the entry with the given id.
func (r *ExceptionReport) Expires(id string) string {
	for _, e := range r.Entries {
		if e.ID == id {
			return e.Expires
		}
	}
	return ""
}
