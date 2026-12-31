package core

import (
	"reflect"
	"strings"
	"testing"
)

func cycleModel(layers ...string) Model {
	m := Model{Cycles: true}
	for _, l := range layers {
		m.Layers = append(m.Layers, Layer{Name: l, Globs: []string{l + "/**"}, Role: "app"})
	}
	return m
}

func imp(sym string, line int) Import { return Import{Symbol: sym, Line: line} }

// TestCycle_Issue21 — app and billing import each other, both edges allowed:
// exactly one finding naming the cycle with both sites (AC-FA-RULE-013 Happy).
func TestCycle_Issue21(t *testing.T) {
	m := cycleModel("app", "billing")
	m.Edges = []Edge{{From: "app", To: "billing"}, {From: "billing", To: "app"}}
	files := []FileImports{
		{Path: "billing/Invoice.kt", Layer: "billing", Imports: []Import{imp("app/PlaceOrder", 3)}},
		{Path: "app/Pricing.kt", Layer: "app", Imports: []Import{imp("billing/Invoice", 3), imp("billing/Other", 7)}},
	}
	got := CycleFindings(m, files, nil)
	want := []Finding{{Path: "app/Pricing.kt", Line: 3, Rule: "cycle",
		Msg:    "Zyklus app -> billing -> app (app -> billing: app/Pricing.kt:3; billing -> app: billing/Invoice.kt:3)",
		Source: "app", Target: "billing"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	// the order of the files does not change the output (AC-QA-01)
	if again := CycleFindings(m, []FileImports{files[1], files[0]}, nil); !reflect.DeepEqual(again, want) {
		t.Fatalf("reihenfolge-abhängig: %+v", again)
	}
	m.Cycles = false
	if off := CycleFindings(m, files, nil); off != nil {
		t.Fatalf("ohne cycles: nichts erwartet, got %+v", off)
	}
}

// TestCycle_GroupAndCanonicalPath — a group of four layers with two cycles is
// one finding; the cycle starts at the smallest layer and is a shortest one; a
// larger group names all its layers.
func TestCycle_GroupAndCanonicalPath(t *testing.T) {
	m := cycleModel("a", "b", "c", "d")
	files := []FileImports{
		{Path: "a/x", Layer: "a", Imports: []Import{imp("b/y", 1), imp("c/y", 2)}},
		{Path: "b/x", Layer: "b", Imports: []Import{imp("d/y", 1)}},
		{Path: "c/x", Layer: "c", Imports: []Import{imp("a/y", 1)}},
		{Path: "d/x", Layer: "d", Imports: []Import{imp("a/y", 1)}},
	}
	got := CycleFindings(m, files, nil)
	if len(got) != 1 {
		t.Fatalf("ein Befund je Gruppe erwartet, got %+v", got)
	}
	want := "Zyklus a -> c -> a (a -> c: a/x:2; c -> a: c/x:1); Gruppe: a, b, c, d"
	if got[0].Msg != want || got[0].Path != "a/x" || got[0].Line != 2 {
		t.Fatalf("got %+v, want Msg %q an a/x:2", got[0], want)
	}
}

// TestCycle_IgnoredEdges — edges inside a layer, from layer-less files and from
// composition_root do not count; a build edge does.
func TestCycle_IgnoredEdges(t *testing.T) {
	m := cycleModel("app", "billing")
	m.CompositionRoot = []string{"app/main/**"}
	files := []FileImports{
		{Path: "app/main/Wire.kt", Layer: "app", Imports: []Import{imp("billing/Invoice", 1)}},
		{Path: "tools/x.kt", Layer: "", Imports: []Import{imp("billing/Invoice", 1)}},
		{Path: "app/a.kt", Layer: "app", Imports: []Import{imp("app/b", 1)}},
		{Path: "billing/Invoice.kt", Layer: "billing", Imports: []Import{imp("app/PlaceOrder", 1)}},
	}
	if got := CycleFindings(m, files, nil); len(got) != 0 {
		t.Fatalf("keine zählende Rückkante — kein Befund erwartet, got %+v", got)
	}
	builds := []FileImports{{Path: "app/build.gradle.kts", Layer: "app",
		Imports: []Import{{Symbol: `project(":billing")`, Line: 4, Pre: true, Cand: "billing/build.gradle.kts"}}}}
	got := CycleFindings(m, files, builds)
	if len(got) != 1 || got[0].Path != "app/build.gradle.kts" || got[0].Line != 4 {
		t.Fatalf("Build-Kante schließt den Zyklus: got %+v", got)
	}
}

// TestCycle_TieBreak — two equally short cycles through the smallest layer: the
// successors in name order decide (b before c), whatever the import order.
func TestCycle_TieBreak(t *testing.T) {
	m := cycleModel("a", "b", "c")
	files := []FileImports{
		{Path: "a/x", Layer: "a", Imports: []Import{imp("c/y", 1), imp("b/y", 2)}},
		{Path: "b/x", Layer: "b", Imports: []Import{imp("a/y", 1)}},
		{Path: "c/x", Layer: "c", Imports: []Import{imp("a/y", 1)}},
	}
	got := CycleFindings(m, files, nil)
	if len(got) != 1 || !strings.HasPrefix(got[0].Msg, "Zyklus a -> b -> a ") {
		t.Fatalf("Gleichstand: a -> b -> a erwartet, got %+v", got)
	}
}

// TestEdgeCycles — the configured edges and allow form cycles in the same
// canonical form; an acyclic list has none.
func TestEdgeCycles(t *testing.T) {
	m := Model{Edges: []Edge{{From: "b", To: "a"}, {From: "x", To: "y"}}, Allow: []Edge{{From: "a", To: "b"}, {From: "y", To: "y"}}}
	got := EdgeCycles(m)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Path, []string{"a", "b"}) {
		t.Fatalf("got %+v", got)
	}
	if got := EdgeCycles(Model{Edges: []Edge{{From: "a", To: "b"}}}); len(got) != 0 {
		t.Fatalf("azyklisch: nichts erwartet, got %+v", got)
	}
}

// TestTextModelNotes — flattened over files, sorted by path, line and form,
// byte-equal entries once (SPEC-CLI-001).
func TestTextModelNotes(t *testing.T) {
	files := []FileImports{
		{Path: "b.kt", TextNotes: []Limit{{Line: 2, Form: "y"}, {Line: 2, Form: "x"}, {Line: 2, Form: "x"}}},
		{Path: "a.kt", TextNotes: []Limit{{Line: 9, Form: "x"}}},
	}
	want := []LimitNote{{Path: "a.kt", Line: 9, Form: "x"}, {Path: "b.kt", Line: 2, Form: "x"}, {Path: "b.kt", Line: 2, Form: "y"}}
	if got := TextModelNotes(files); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}
