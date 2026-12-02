package core

import "testing"

// TestConstructFind — AC-FA-RULE-011 (Treffer-Text): the first, leftmost match
// of a regex entry; no text for a substring entry or an empty match; ok is the
// Matches answer.
func TestConstructFind(t *testing.T) {
	re, _ := NewConstruct(`java\.sql\.[A-Za-z]+`, []string{"z"}, "regex", "")
	sub, _ := NewConstruct("dlopen(", []string{"z"}, "", "")
	empty, _ := NewConstruct(`x*`, []string{"z"}, "regex", "")
	first, _ := NewConstruct(`a|ab`, []string{"z"}, "regex", "")
	cases := []struct {
		name string
		c    Construct
		line string
		text string
		ok   bool
	}{
		{"regex, one hit", re, "fun read(rs: java.sql.ResultSet)", "java.sql.ResultSet", true},
		{"regex, leftmost of two", re, "java.sql.Connection java.sql.ResultSet", "java.sql.Connection", true},
		{"regex, no hit", re, "fun read(rs: Row)", "", false},
		{"regex, empty match", empty, "abc", "", true},
		{"regex, leftmost-first, not the longest", first, "ab", "a", true},
		{"regex, multibyte before the hit", re, "äöü java.sql.ResultSet", "java.sql.ResultSet", true},
		{"substring hit has no text", sub, "h = dlopen(p);", "", true},
		{"substring, no hit", sub, "h = dlclose(p);", "", false},
	}
	for _, c := range cases {
		text, ok := c.c.Find(c.line)
		if text != c.text || ok != c.ok || c.c.Matches(c.line) != c.ok {
			t.Errorf("%s: Find(%q) = %q, %v; want %q, %v", c.name, c.line, text, ok, c.text, c.ok)
		}
	}
}

// TestConstructFindings_Text — the message names the text after the zones and
// after the composition_root note, escaped to one line; an entry without text
// keeps its message byte for byte; the note stands only for a file under
// composition_root, not for every hit of a forbid entry.
func TestConstructFindings_Text(t *testing.T) {
	a, _ := NewConstruct(`java\.sql\.[A-Za-z]+`, []string{"persistence"}, "regex", "")
	f, _ := NewConstruct(`java\.sql\.[A-Za-z]+`, []string{"persistence"}, "regex", "forbid")
	s, _ := NewConstruct("dlopen(", []string{"plugin"}, "", "")
	m := Model{Constructs: []Construct{a, f, s}, CompositionRoot: []string{"cmd/**"}}
	file := FileImports{Path: "domain/Row.kt", ConstructHits: []ConstructHit{
		{Entry: 0, Line: 4, Text: "java.sql.ResultSet"},
		{Entry: 2, Line: 5},
		{Entry: 0, Line: 6, Text: "a\\b\r"},
		{Entry: 0, Line: 7},
		{Entry: 1, Line: 8, Text: "java.sql.Driver"},
	}}
	want := []string{
		"Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.ResultSet",
		"Konstrukt dlopen( außerhalb plugin",
		"Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: a\\\\b\\r",
		"Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence",
		"Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.Driver",
	}
	got := constructFindings(m, file, false)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, g := range got {
		if g.Msg != want[i] || g.Rule != "construct-leak" {
			t.Errorf("finding %d: %q, want %q", i, g.Msg, want[i])
		}
	}
	root := FileImports{Path: "cmd/main.kt", ConstructHits: []ConstructHit{{Entry: 1, Line: 2, Text: "java.sql.Driver"}}}
	rf := constructFindings(m, root, true)
	if len(rf) != 1 || rf[0].Msg != "Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence (composition_root: forbid), Treffer: java.sql.Driver" {
		t.Fatalf("composition_root: %+v", rf)
	}
}
