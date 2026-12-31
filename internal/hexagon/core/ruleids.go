package core

import "fmt"

// This file holds the rule ids of AC-FA-CONF-003 (ADR-0055): which finding
// fields a rule can carry, the load-time check of rule_ids, and the assignment
// of ids to findings — a pure function over evaluated findings, read by no rule.

// RuleID is one rule_ids entry: every non-empty field must match, the first
// matching entry gives the finding its ID. From and To name a layer or, when no
// layer has that name, an effective role (layerMatches).
type RuleID struct {
	From string
	To   string
	Rule string
	ID   string
}

// ruleLayers says for a rule name whether its findings can carry a source and a
// target layer (the field table of SPEC-RULE-001); ok is false for a name that
// is no rule. A rule missing here cannot be named in rule_ids.
func ruleLayers(rule string) (source, target, ok bool) {
	switch rule {
	case "core-impurity", "app-impurity", "port-impurity", "lateral-adapter", "lateral-slice",
		"tech-leak", "port-direction-mismatch", "port-locality", "wrong-direction", "implements", "cycle":
		return true, true, true
	case "import-unlisted", "forbidden-construct", "construct-leak", "shape-unlisted", "shape-differs":
		return true, false, true
	case "shape-unused", "layer-unassigned", "root-unmatched", "exception-expired", "exception-unused":
		return false, false, true
	}
	return false, false, false
}

// ValidID reports whether s has the form of an id: an ASCII letter or digit,
// then letters, digits and . _ : / - (SPEC-CONF-001).
func ValidID(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case i > 0 && (c == '.' || c == '_' || c == ':' || c == '/' || c == '-'):
		default:
			return false
		}
	}
	return s != ""
}

// CheckRuleIDs rejects entries that name an unknown rule, a from/to that is
// neither a layer nor a role, or a rule together with a layer field this rule
// never carries. An entry whose role the rule excludes, a rule that is switched
// off and an entry hidden by an earlier one are no errors (ADR-0055 point 3).
func CheckRuleIDs(entries []RuleID, m Model) error {
	for i, e := range entries {
		for _, v := range []string{e.From, e.To} {
			if v != "" && !valueNamesLayer(v, m) {
				return fmt.Errorf("rule_ids[%d]: %q ist weder Schicht noch Rolle einer Schicht", i, v)
			}
		}
		if e.Rule == "" {
			continue
		}
		source, target, ok := ruleLayers(e.Rule)
		switch {
		case !ok:
			return fmt.Errorf("rule_ids[%d]: unbekannte Regel %q", i, e.Rule)
		case e.From != "" && !source:
			return fmt.Errorf("rule_ids[%d]: die Regel %s trägt nie eine Quellschicht, from passt nie", i, e.Rule)
		case e.To != "" && !target:
			return fmt.Errorf("rule_ids[%d]: die Regel %s trägt nie eine Zielschicht, to passt nie", i, e.Rule)
		}
	}
	return nil
}

// HasIDs reports whether the configuration carries at least one id — the
// condition of the suffix of EVERY finding line (ADR-0055 point 4).
func (m Model) HasIDs() bool {
	if len(m.RuleIDs) > 0 {
		return true
	}
	for _, t := range m.Techs {
		if t.ID != "" {
			return true
		}
	}
	for _, c := range m.Constructs {
		if c.ID != "" {
			return true
		}
	}
	for _, s := range m.Shapes {
		if s.ID != "" {
			return true
		}
	}
	return false
}

// AssignIDs gives every finding without the id of its own entry the id of the
// first matching rule_ids entry. It changes nothing but the field ID.
func AssignIDs(m Model, fs []Finding) {
	for i := range fs {
		if fs[i].ID != "" {
			continue
		}
		for _, e := range m.RuleIDs {
			if e.matches(fs[i], m) {
				fs[i].ID = e.ID
				break
			}
		}
	}
}

func (e RuleID) matches(f Finding, m Model) bool {
	return (e.Rule == "" || e.Rule == f.Rule) &&
		(e.From == "" || layerMatches(f.Source, e.From, m)) &&
		(e.To == "" || layerMatches(f.Target, e.To, m))
}
