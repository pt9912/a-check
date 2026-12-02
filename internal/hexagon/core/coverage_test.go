package core

import (
	"reflect"
	"testing"
)

// TestCoverageFindings — AC-FA-RULE-016: one finding per file of the coverage
// diagnosis, composition_root excluded, a file read twice counts once, nothing
// without coverage: fail.
func TestCoverageFindings(t *testing.T) {
	m := Model{CompositionRoot: []string{"cmd/**"}}
	files := []FileImports{
		{Path: "domain/Order.kt", Layer: "domain"},
		{Path: "tools/gen/Gen.kt"}, // no layer, no imports
		{Path: "cmd/main.kt"},
		{Path: "build.gradle.kts"},
		{Path: "build.gradle.kts"}, // the same file as source and as build file
	}
	if got := CoverageFindings(m, files); got != nil {
		t.Fatalf("ohne coverage: nichts erwartet, got %+v", got)
	}
	m.Coverage = true
	want := []Finding{
		{Path: "build.gradle.kts", Line: 1, Rule: "layer-unassigned", Msg: "Datei liegt in keiner Schicht"},
		{Path: "tools/gen/Gen.kt", Line: 1, Rule: "layer-unassigned", Msg: "Datei liegt in keiner Schicht"},
	}
	if got := CoverageFindings(m, files); !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

// TestRootFindings — AC-FA-RULE-016 strict: a roots entry without a scanned file
// of its language below; compared cleaned (path.Clean), named as written,
// byte-identical findings once, an entry on two lines at each, a file under
// composition_root covers its root, nothing without strict.
func TestRootFindings(t *testing.T) {
	files := []FileImports{
		{Path: "domain/src/main/kotlin/dev/example/domain/Order.kt", Language: "kotlin"},
		{Path: "java/src/Main.java", Language: "java"},
		{Path: "exact.kt", Language: "kotlin"},
		{Path: "cmd/main.kt", Language: "kotlin"},
	}
	kt := ResolutionConfig{Mode: "fixed-root", Strict: true,
		RootsRaw:  []string{"./domain/src/main/kotlin/dev/example/", "domian/src", "java/src", "java/src", "../outside", "exact.kt", "domain/src/main/kotlin/dev/exam", "domian/src", "cmd"},
		RootLines: []int{3, 4, 5, 5, 6, 7, 8, 9, 11}}
	jv := ResolutionConfig{Mode: "fixed-root", Strict: true, RootsRaw: []string{"."}, RootLines: []int{10}}
	m := Model{Resolution: map[string]ResolutionConfig{"kotlin": kt, "java": jv}, CompositionRoot: []string{"cmd/**"}}
	msg := func(e string) string {
		return "resolution.kotlin: unter dem roots-Eintrag " + e + " liegt keine gescannte Datei"
	}
	want := []Finding{
		{Path: ".a-check.yml", Line: 4, Rule: "root-unmatched", Msg: msg("domian/src")},
		{Path: ".a-check.yml", Line: 5, Rule: "root-unmatched", Msg: msg("java/src")},
		{Path: ".a-check.yml", Line: 6, Rule: "root-unmatched", Msg: msg("../outside")},
		{Path: ".a-check.yml", Line: 8, Rule: "root-unmatched", Msg: msg("domain/src/main/kotlin/dev/exam")},
		{Path: ".a-check.yml", Line: 9, Rule: "root-unmatched", Msg: msg("domian/src")},
	}
	if got := RootFindings(m, files, ".a-check.yml"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	kt.Strict, jv.Strict = false, false
	m.Resolution = map[string]ResolutionConfig{"kotlin": kt, "java": jv}
	if got := RootFindings(m, files, ".a-check.yml"); got != nil {
		t.Fatalf("ohne strict: nichts erwartet, got %+v", got)
	}
}

// TestRootFindings_OrderAndEscape — findings of two strict languages come in the
// total order (by line); a control character in an entry is written on one line.
func TestRootFindings_OrderAndEscape(t *testing.T) {
	m := Model{Resolution: map[string]ResolutionConfig{
		"kotlin": {Mode: "fixed-root", Strict: true, RootsRaw: []string{"k"}, RootLines: []int{2}},
		"java":   {Mode: "fixed-root", Strict: true, RootsRaw: []string{"j\nx"}, RootLines: []int{9}},
	}}
	got := RootFindings(m, nil, ".a-check.yml")
	if len(got) != 2 || got[0].Line != 2 || got[1].Msg != `resolution.java: unter dem roots-Eintrag j\nx liegt keine gescannte Datei` {
		t.Fatalf("got %+v", got)
	}
}
