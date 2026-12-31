package core

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// AllowSpec is one raw allowed_imports entry as the config adapter decoded it:
// a string (Regex false) or {pattern, match: regex}.
type AllowSpec struct {
	Pattern string
	Regex   bool
}

// AllowEntry is one validated allowed_imports entry (AC-FA-RULE-014, ADR-0049).
type AllowEntry struct {
	Pattern string
	re      *regexp.Regexp // fully anchored; nil for a string entry
}

// Matches reports whether an import symbol is allowed by the entry: a regex
// must match the whole symbol; a string matches exactly, or — when it ends on
// a separator `.`, `/` or `:` — every symbol it prefixes. A string without a
// trailing separator never allows a sub-package (`path` is not `path/filepath`).
func (e AllowEntry) Matches(sym string) bool {
	if e.re != nil {
		return e.re.MatchString(sym)
	}
	if strings.HasSuffix(e.Pattern, ".") || strings.HasSuffix(e.Pattern, "/") || strings.HasSuffix(e.Pattern, ":") {
		return strings.HasPrefix(sym, e.Pattern)
	}
	return sym == e.Pattern
}

// NewAllowedImports validates the allowed_imports block fail-closed (exit 2,
// SPEC-CONF-001): a known layer, a non-empty list, non-empty patterns, and a
// regex that compiles on its own AND wrapped. Layer keys are checked in sorted
// order (SPEC-DET-001).
func NewAllowedImports(raw map[string][]AllowSpec, layers []Layer) (map[string][]AllowEntry, error) {
	names := make([]string, 0, len(raw))
	for n := range raw {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make(map[string][]AllowEntry, len(raw))
	for _, name := range names {
		if layerByName(name, Model{Layers: layers}).Name == "" {
			return nil, fmt.Errorf("allowed_imports[%q]: unbekannte Schicht — kein Eintrag in layers", name)
		}
		if len(raw[name]) == 0 {
			return nil, fmt.Errorf("allowed_imports[%q]: leere Liste unzulässig (sie erlaubte nichts und meldete jeden fremden Import — dafür ist eine leere Liste nicht gedacht)", name)
		}
		for _, sp := range raw[name] {
			e, err := newAllowEntry(sp)
			if err != nil {
				return nil, fmt.Errorf("allowed_imports[%q]: %w", name, err)
			}
			out[name] = append(out[name], e)
		}
	}
	return out, nil
}

func newAllowEntry(sp AllowSpec) (AllowEntry, error) {
	if sp.Pattern == "" {
		return AllowEntry{}, fmt.Errorf("leerer Eintrag unzulässig")
	}
	if !sp.Regex {
		return AllowEntry{Pattern: sp.Pattern}, nil
	}
	if _, err := regexp.Compile(sp.Pattern); err != nil {
		return AllowEntry{}, fmt.Errorf("die Regex %q: %w", sp.Pattern, err)
	}
	re, err := regexp.Compile("^(?:" + sp.Pattern + ")$")
	if err != nil {
		return AllowEntry{}, fmt.Errorf("die Regex %q umhüllt: %w", sp.Pattern, err)
	}
	return AllowEntry{Pattern: sp.Pattern, re: re}, nil
}

// layerListFindings are the two per-layer lists of AC-FA-RULE-014 for one
// non-composition-root file, both outside the first-match chain:
// forbidden_constructs hits (port-impurity at role port, forbidden-construct at
// every other role — one per pattern and file, as the extraction delivers them)
// and allowed_imports (import-unlisted for every source import whose target
// resolves to no layer and that no entry allows; build edges are Pre and stay
// with tech, ADR-0049 point 2).
func layerListFindings(m Model, f FileImports, idx fileIndex) []Finding {
	var fs []Finding
	rule := "forbidden-construct"
	if roleOf(f.Layer, m) == "port" {
		rule = "port-impurity"
	}
	for _, c := range f.ForbiddenHits {
		fs = append(fs, Finding{Path: f.Path, Line: c.Line, Rule: rule, Msg: "verbotenes Konstrukt: " + c.Symbol,
			Source: f.Layer, Pattern: c.Symbol})
	}
	list := m.AllowedImports[f.Layer]
	if len(list) == 0 {
		return fs
	}
	for _, imp := range f.Imports {
		if imp.Pre || allowedBy(list, imp.Symbol) {
			continue
		}
		// an ambiguous resolution (err) never reaches here: ruleFor ran over the
		// same import first and Evaluate returned exit 2
		if tl, _, err := importTarget(m, f, imp, idx); err == nil && tl == "" {
			fs = append(fs, Finding{Path: f.Path, Line: imp.Line, Rule: "import-unlisted", Msg: "Schicht " + f.Layer + " erlaubt " + imp.Symbol + " nicht (allowed_imports)",
				Source: f.Layer, Symbol: imp.Symbol})
		}
	}
	return fs
}

func allowedBy(list []AllowEntry, sym string) bool {
	for _, e := range list {
		if e.Matches(sym) {
			return true
		}
	}
	return false
}
