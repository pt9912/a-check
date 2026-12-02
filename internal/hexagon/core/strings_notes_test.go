package core

import (
	"reflect"
	"testing"
)

// TestStringsNotes — ADR-0053 points 5–6: a place for every hit with a form that
// is a construct-leak finding; a hit in the zone, in composition_root (allow) or
// without a form is none; two entries on one line give one place.
func TestStringsNotes(t *testing.T) {
	a, _ := NewConstruct("java.sql.", []string{"persistence"}, "", "")
	b, _ := NewConstruct("sql.", []string{"persistence"}, "", "")
	f, _ := NewConstruct("java.sql.", []string{"persistence"}, "", "forbid")
	m := Model{Constructs: []Construct{a, b, f}, CompositionRoot: []string{"cmd/**"}}
	const form = "Zeichenketten in java nicht erkannt"
	files := []FileImports{
		{Path: "b.java", ConstructHits: []ConstructHit{{Entry: 0, Line: 3, Form: form}, {Entry: 1, Line: 3, Form: form}, {Entry: 0, Line: 5}}},
		{Path: "persistence/c.java", ConstructHits: []ConstructHit{{Entry: 0, Line: 1, Form: form}}},
		{Path: "cmd/main.java", ConstructHits: []ConstructHit{{Entry: 0, Line: 2, Form: form}, {Entry: 2, Line: 4, Form: form}}},
		{Path: "a.kt", ConstructHits: []ConstructHit{{Entry: 0, Line: 7, Form: "Datei für Zeichenketten nicht lesbar"}}},
	}
	want := []LimitNote{
		{Path: "a.kt", Line: 7, Form: "Datei für Zeichenketten nicht lesbar"},
		{Path: "b.java", Line: 3, Form: form},
		{Path: "cmd/main.java", Line: 4, Form: form},
	}
	if got := StringsNotes(m, files); !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

// TestParseStrings — ADR-0053 point 1: match (default) and ignore, else an error.
func TestParseStrings(t *testing.T) {
	for v, want := range map[string]bool{"": false, "match": false, "ignore": true} {
		if got, err := ParseStrings("p", v); err != nil || got != want {
			t.Fatalf("%q: got %v err %v", v, got, err)
		}
	}
	for _, v := range []string{"Ignore", "skip", " ignore"} {
		if _, err := ParseStrings("p", v); err == nil {
			t.Fatalf("%q: Fehler erwartet", v)
		}
	}
}
