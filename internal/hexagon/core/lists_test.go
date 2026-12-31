package core

import (
	"reflect"
	"testing"
)

// TestAllowEntry_Matches — a string matches exactly; with a trailing separator
// it is a prefix; a regex matches the whole symbol (AC-FA-RULE-014 Boundary).
func TestAllowEntry_Matches(t *testing.T) {
	entries, err := NewAllowedImports(map[string][]AllowSpec{"d": {
		{Pattern: "path"}, {Pattern: "java.util."}, {Pattern: "golang.org/x/"}, {Pattern: "std::"},
		{Pattern: `kotlinx\.serialization\..*`, Regex: true},
	}}, []Layer{{Name: "d"}})
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{
		"path": true, "path/filepath": false, "pathx": false,
		"java.util.UUID": true, "java.util.concurrent.Executor": true, "java.utilities.X": false, "java.util": false,
		"golang.org/x/text/language": true, "std::fmt": true,
		"kotlinx.serialization.Serializable": true, "kotlinx.coroutines.Job": false, "my.kotlinx.serialization.X": false,
	}
	for sym, want := range cases {
		if got := allowedBy(entries["d"], sym); got != want {
			t.Errorf("%s: got %v, want %v", sym, got, want)
		}
	}
}

func listModel(t *testing.T) Model {
	t.Helper()
	m := Model{
		Layers: []Layer{
			{Name: "domain", Globs: []string{"domain/**"}, Role: "domain"},
			{Name: "app", Globs: []string{"app/**"}, Role: "app"},
			{Name: "ports", Globs: []string{"ports/**"}, Role: "port"},
			{Name: "types", Globs: []string{"types/**"}},
		},
		Edges:           []Edge{{From: "app", To: "domain"}, {From: "types", To: "domain"}},
		CompositionRoot: []string{"types/main/**"},
	}
	allowed, err := NewAllowedImports(map[string][]AllowSpec{"types": {{Pattern: "java.util."}, {Pattern: "java.time."}}}, m.Layers)
	if err != nil {
		t.Fatal(err)
	}
	m.AllowedImports = allowed
	return m
}

// TestLayerLists — forbidden_constructs names the finding by role (port-impurity
// at port, forbidden-construct elsewhere); allowed_imports reports foreign
// imports only — not own layers, not build edges, not composition_root.
func TestLayerLists(t *testing.T) {
	m := listModel(t)
	files := []FileImports{
		{Path: "app/a.kt", Layer: "app", ForbiddenHits: []Import{{Symbol: "java.sql.", Line: 4}}},
		{Path: "ports/p.kt", Layer: "ports", ForbiddenHits: []Import{{Symbol: "impl ", Line: 2}}},
		{Path: "types/t.kt", Layer: "types", Imports: []Import{
			{Symbol: "java.util.UUID", Line: 1},
			{Symbol: "java.math.BigDecimal", Line: 2},
			{Symbol: "domain/Order", Line: 3},
			{Symbol: "org.postgresql:postgresql", Line: 4, Pre: true},
		}},
		{Path: "types/main/Wire.kt", Layer: "types", Imports: []Import{{Symbol: "java.sql.Connection", Line: 1}}},
	}
	got, err := Evaluate(m, files)
	if err != nil {
		t.Fatal(err)
	}
	want := []Finding{
		{Path: "app/a.kt", Line: 4, Rule: "forbidden-construct", Msg: "verbotenes Konstrukt: java.sql.", Source: "app", Pattern: "java.sql."},
		{Path: "ports/p.kt", Line: 2, Rule: "port-impurity", Msg: "verbotenes Konstrukt: impl ", Source: "ports", Pattern: "impl "},
		{Path: "types/t.kt", Line: 2, Rule: "import-unlisted", Msg: "Schicht types erlaubt java.math.BigDecimal nicht (allowed_imports)", Source: "types", Symbol: "java.math.BigDecimal"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

// TestNewAllowedImports_FailClosed — unknown layer, empty list, empty entry,
// a regex that compiles only alone or not at all.
func TestNewAllowedImports_FailClosed(t *testing.T) {
	layers := []Layer{{Name: "d"}}
	for name, raw := range map[string]map[string][]AllowSpec{
		"Schicht":  {"x": {{Pattern: "a"}}},
		"leer":     {"d": {}},
		"Eintrag":  {"d": {{Pattern: ""}}},
		"Regex":    {"d": {{Pattern: "a(", Regex: true}}},
		"umhüllt":  {"d": {{Pattern: `\Qa`, Regex: true}}},
	} {
		if _, err := NewAllowedImports(raw, layers); err == nil {
			t.Errorf("%s: Fehler erwartet", name)
		}
	}
}
