package core

import (
	"fmt"
	"sort"
	"strings"
)

// This file is the rule implements (AC-FA-RULE-015, ADR-0050 points 4–6): a
// Kotlin class, object or enum whose supertype resolves to an interface of a
// layer named by iface_layer, in a layer named by impl_layer, is a finding —
// whatever the import edges allow.

// ImplementsEntry is one `implements` entry: a value names a layer, or — when
// no layer has that name — every layer of that effective role.
type ImplementsEntry struct {
	IfaceLayer string
	ImplLayer  string
}

// TypeDecl is one Kotlin declaration of the text model (ADR-0050 point 4).
type TypeDecl struct {
	FullName  string   // package, enclosing declarations, name; "" for an anonymous object
	Display   string   // the name in a finding: the simple name, "object", "Companion"
	Interface bool     // interface (also fun / sealed / expect interface)
	Line      int      // line of the keyword
	Supers    []string // the type names of the supertype list, as written
	Enclosing []string // full names of the enclosing declarations, innermost first
}

// KotlinScope is what a file says about name lookup: its package, its explicit
// imports by local name (the alias, else the last segment) and its star imports.
type KotlinScope struct {
	Package  string
	Explicit map[string]string // local name -> imported full name
	Stars    []string          // "a.b" for import a.b.*
}

// FormAmbiguousInterface is the text-model form for a supertype that resolves to
// an interface declared in files of different layers (SPEC-RULE-001).
const FormAmbiguousInterface = "Schnittstelle mehrdeutig (%s)"

// NewImplements validates the implements entries against the layers: a value
// that is neither a layer name nor the effective role of a layer can never
// match and is an error (Exit 2, SPEC-CONF-001).
func NewImplements(entries []ImplementsEntry, m Model) error {
	for i, e := range entries {
		for _, v := range []string{e.IfaceLayer, e.ImplLayer} {
			if !valueNamesLayer(v, m) {
				return fmt.Errorf("implements[%d]: %q ist weder Schicht noch Rolle einer Schicht", i, v)
			}
		}
	}
	return nil
}

func valueNamesLayer(v string, m Model) bool {
	for _, l := range m.Layers {
		if l.Name == v || EffectiveRole(l) == v {
			return true
		}
	}
	return false
}

// layerMatches reports whether layer is named by v: by its name, or — when no
// layer has the name v — by its effective role.
func layerMatches(layer, v string, m Model) bool {
	if layer == "" {
		return false
	}
	if layerByName(v, m).Name != "" {
		return layer == v
	}
	return roleOf(layer, m) == v
}

// typeEntry is one index entry of a full name.
type typeEntry struct {
	iface bool
	layer string
}

// typeIndex maps every full name of a scanned Kotlin declaration to its entries.
func typeIndex(files []FileImports) map[string][]typeEntry {
	idx := map[string][]typeEntry{}
	for _, f := range files {
		for _, d := range f.Types {
			if d.FullName != "" {
				idx[d.FullName] = append(idx[d.FullName], typeEntry{iface: d.Interface, layer: f.Layer})
			}
		}
	}
	return idx
}

// resolveSuper resolves a supertype name in Kotlin's order (ADR-0050 point 5).
// ok is false when no stage hits; a decided name outside the index is returned
// with ok true and judged as foreign by the caller.
func resolveSuper(name string, d TypeDecl, sc KotlinScope, idx map[string][]typeEntry) (string, bool) {
	first, rest, dotted := strings.Cut(name, ".")
	for _, e := range d.Enclosing {
		if _, hit := idx[e+"."+name]; hit {
			return e + "." + name, true
		}
	}
	if imp, hit := sc.Explicit[first]; hit {
		if dotted {
			return imp + "." + rest, true
		}
		return imp, true
	}
	if full := qualify(sc.Package, name); idx[full] != nil {
		return full, true
	}
	for _, s := range sortedStars(sc.Stars) {
		if _, hit := idx[s+"."+name]; hit {
			return s + "." + name, true
		}
	}
	return name, dotted
}

func qualify(pkg, name string) string {
	if pkg == "" {
		return name
	}
	return pkg + "." + name
}

// interfaceLayer reports the layer of an interface full name; ok is false for a
// foreign name or a class; ambiguous is true when its entries disagree on the
// layer (no layer is a value of its own).
func interfaceLayer(entries []typeEntry) (layer string, ok, ambiguous bool) {
	isIface := false
	for _, e := range entries {
		isIface = isIface || e.iface
	}
	if !isIface {
		return "", false, false
	}
	for _, e := range entries[1:] {
		if e.layer != entries[0].layer {
			return "", false, true
		}
	}
	return entries[0].layer, true, false
}

// ImplementsFindings evaluates the rule over the scanned files. It returns the
// findings and the text-model places of ambiguous interfaces. Without entries it
// returns nothing.
func ImplementsFindings(m Model, files []FileImports) ([]Finding, []LimitNote) {
	if len(m.Implements) == 0 {
		return nil, nil
	}
	idx := typeIndex(files)
	var out []Finding
	var notes []LimitNote
	for _, f := range files {
		if !judged(m, f) {
			continue
		}
		for _, d := range f.Types {
			if d.Interface {
				continue // an interface extending another is no implementation (AC-FA-RULE-015 Out-of-Scope)
			}
			fs, ns := declFindings(m, f, d, idx)
			out = append(out, fs...)
			notes = append(notes, ns...)
		}
	}
	return out, notes
}

// judged reports whether the rule judges the declarations of f: a file in a
// layer that impl_layer of an entry names, outside composition_root. Only these
// can carry a finding, so only these carry an ambiguity place.
func judged(m Model, f FileImports) bool {
	if f.Layer == "" || matchesAny(f.Path, m.CompositionRoot) {
		return false
	}
	for _, e := range m.Implements {
		if layerMatches(f.Layer, e.ImplLayer, m) {
			return true
		}
	}
	return false
}

func declFindings(m Model, f FileImports, d TypeDecl, idx map[string][]typeEntry) ([]Finding, []LimitNote) {
	var out []Finding
	var notes []LimitNote
	seen := map[string]bool{}
	for _, s := range d.Supers {
		full, ok := resolveSuper(s, d, f.Scope, idx)
		if !ok || seen[full] {
			continue
		}
		seen[full] = true
		layer, isIface, ambiguous := interfaceLayer(idx[full])
		if ambiguous {
			notes = append(notes, LimitNote{Path: f.Path, Line: d.Line, Form: fmt.Sprintf(FormAmbiguousInterface, full)})
			continue
		}
		if isIface && entryMatches(m, layer, f.Layer) {
			out = append(out, Finding{Path: f.Path, Line: d.Line, Rule: "implements",
				Msg:    fmt.Sprintf("%s implementiert %s aus %s (%s)", d.Display, full, layer, f.Layer),
				Source: f.Layer, Target: layer, Symbol: full})
		}
	}
	return out, notes
}

func entryMatches(m Model, ifaceLayer, implLayer string) bool {
	for _, e := range m.Implements {
		if layerMatches(implLayer, e.ImplLayer, m) && layerMatches(ifaceLayer, e.IfaceLayer, m) {
			return true
		}
	}
	return false
}

// sortedStars returns the star imports in package-name order (ADR-0050 point 5).
func sortedStars(stars []string) []string {
	out := append([]string(nil), stars...)
	sort.Strings(out)
	return out
}
