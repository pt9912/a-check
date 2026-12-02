package extract

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

func javaSQL(t *testing.T, ignore bool) []core.Construct {
	t.Helper()
	c, err := core.NewConstruct(`\bjava\.sql\.`, []string{"persistence"}, "regex", "")
	if err != nil {
		t.Fatal(err)
	}
	c.IgnoreStrings = ignore
	return []core.Construct{c}
}

// TestStringsIgnore_Table — the example table of ADR-0053 as test table
// (source → lines with a hit, and the form they carry).
func TestStringsIgnore_Table(t *testing.T) {
	cases := []struct {
		name, lang, src string
		lines           []int
		form            string
	}{
		{"Issue #23", "kotlin", `val text = "Bitte nicht java.sql.Connection verwenden"`, nil, ""},
		{"d-migrate ValueSerializer.kt:76", "kotlin", `emit("W201", table, column, value, "java.sql.Struct is not supported in 0.3.0; using toString()")`, nil, ""},
		{"comment", "kotlin", "// java.sql.Connection im Kommentar", nil, ""},
		{"code", "kotlin", "val c: java.sql.Connection? = null", []int{1}, ""},
		{"template expression is code", "kotlin", `val m = "${java.sql.Connection::class.simpleName} fehlt"`, []int{1}, ""},
		{"string in a template", "kotlin", `val m = "${f("java.sql.Connection")}"`, nil, ""},
		{"simple template, then text", "kotlin", `val m = "Typ $java.sql.Connection"`, nil, ""},
		{"char literal in a template", "kotlin", `val u = "pw=${'$'}{java.sql.Connection}"`, nil, ""},
		{"escaped dollar", "kotlin", `val p = "\${java.sql.Connection}"`, nil, ""},
		{"apostrophe in a string", "kotlin", `val s = "'Stop' java.sql.Connection"`, nil, ""},
		{"raw string over lines", "kotlin", "val q = \"\"\"\n  java.sql.Connection\n\"\"\"\nval c: java.sql.Connection", []int{4}, ""},
		{"multi-dollar", "kotlin", `val m = $$"""${java.sql.Connection}"""`, nil, ""},
		{"escaped quote", "kotlin", `val q = "a\" java.sql.Connection"`, nil, ""},
		{"char literal ends", "kotlin", `val c = '"'; val d: java.sql.Connection`, []int{1}, ""},
		{"Go raw string", "go", "msg := `java.sql.Connection`", nil, ""},
		{"Go escaped quote", "go", `s := "\"java.sql.Connection"`, nil, ""},
		{"Go char literal ends", "go", `c := '"'; x := java.sql.Connection`, []int{1}, ""},
		{"Go import path", "go", `import "java.sql.Connection/x"`, nil, ""},
		{"Go raw string over lines", "go", "r := `zeile\njava.sql.X`\nx := java.sql.Connection", []int{3}, ""},
		{"Kotlin unlexable", "kotlin", "val c: java.sql.Connection\nval s = \"offen", []int{1}, formStringsUnreadable},
		{"Go unlexable", "go", "x := java.sql.Connection\ns := \"offen", []int{1}, formStringsUnreadable},
		{"Java not masked", "java", `String s = "java.sql.Connection";`, []int{1}, "Zeichenketten in java nicht erkannt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hits := constructHits(prepSource(c.lang, c.src), c.src, c.lang, javaSQL(t, true))
			var lines []int
			for _, h := range hits {
				lines = append(lines, h.Line)
				if h.Form != c.form {
					t.Fatalf("Form %q, want %q", h.Form, c.form)
				}
			}
			if !reflect.DeepEqual(lines, c.lines) {
				t.Fatalf("lines %v, want %v", lines, c.lines)
			}
		})
	}
}

// TestConstructHits_Text — AC-FA-RULE-011 (Treffer-Text): the hit carries the first
// match of the line the entry matched against — the prepared line, or with
// strings: ignore the line without its strings.
func TestConstructHits_Text(t *testing.T) {
	src := "val m = \"java.sql.Connection\"; val c: java.sql.ResultSet\nval d: java.sql.Driver java.sql.Types // java.sql.Comment"
	plain := javaSQL(t, false)
	text := func(cs []core.Construct) []string {
		var out []string
		for _, h := range constructHits(prepSource("kotlin", src), src, "kotlin", cs) {
			out = append(out, h.Text)
		}
		return out
	}
	if got, want := text(plain), []string{"java.sql.", "java.sql."}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ohne ignore: got %q, want %q", got, want)
	}
	re, _ := core.NewConstruct(`java\.sql\.[A-Za-z]+`, []string{"persistence"}, "regex", "")
	ignore := re
	ignore.IgnoreStrings = true
	if got, want := text([]core.Construct{re}), []string{"java.sql.Connection", "java.sql.Driver"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Regex, erster Treffer je Zeile: got %q, want %q", got, want)
	}
	if got, want := text([]core.Construct{ignore}), []string{"java.sql.ResultSet", "java.sql.Driver"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Regex mit ignore, ohne Zeichenketten: got %q, want %q", got, want)
	}
	// two regex entries on one line: each names its own first match
	one, _ := core.NewConstruct(`java\.sql\.[A-Za-z]+`, []string{"persistence"}, "regex", "")
	two, _ := core.NewConstruct(`sql\.[A-Za-z]+`, []string{"persistence"}, "regex", "")
	line := "val c: java.sql.Connection"
	var got []string
	for _, h := range constructHits(prepSource("kotlin", line), line, "kotlin", []core.Construct{one, two}) {
		got = append(got, h.Text)
	}
	if want := []string{"java.sql.Connection", "sql.Connection"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("zwei Einträge je Zeile: got %q, want %q", got, want)
	}
	// the text comes from the prepared line: a comment before the hit is gone
	cm := "val r = /* sql.inline */ sql.real"
	sq, _ := core.NewConstruct(`sql\.[a-z]+`, []string{"persistence"}, "regex", "")
	hits := constructHits(prepSource("kotlin", cm), cm, "kotlin", []core.Construct{sq})
	if len(hits) != 1 || hits[0].Text != "sql.real" {
		t.Fatalf("Treffer aus der vorbereiteten Zeile erwartet, got %+v", hits)
	}
}

// TestStringsIgnore_WithoutSwitch — without strings: ignore a hit in a string
// stays and carries no form (ADR-0053 point 7).
func TestStringsIgnore_WithoutSwitch(t *testing.T) {
	src := `val text = "java.sql.Connection"`
	hits := constructHits(prepSource("kotlin", src), src, "kotlin", javaSQL(t, false))
	if want := []core.ConstructHit{{Entry: 0, Line: 1, Text: "java.sql."}}; !reflect.DeepEqual(hits, want) {
		t.Fatalf("got %+v, want %+v", hits, want)
	}
}

// TestMaskKotlin_Rewrite — the edge cases of the rewrite (ADR-0053, second
// table): what stays as code; length and line ends never change.
func TestMaskKotlin_Rewrite(t *testing.T) {
	cases := []struct{ src, code string }{
		{`"$1"`, ""}, {`"$"`, ""}, {`"$ "`, ""}, {`"$."`, ""},
		{`"$_"`, "_"}, {`"$ä"`, "ä"},
		{`$$"$$$x"`, "x"},
		{`$$"$x"`, ""},
		{"\"$`a b`\"", "`a b`"},
		{"\"a `b` c\"", ""},
		{`""""x"""`, ""},
		{`"${a + "b"}"`, "{a + }"},
		{`'x'`, ""},
		{"\uFEFF" + `val s = "x"`, "\uFEFFval s ="},
		{"#!/usr/bin/env -S kotlin \"a\nval s = \"x\"", "#!/usr/bin/env -S kotlin \"a val s ="},
		{`"a\"b"`, ""},
	}
	for _, c := range cases {
		m, ok := maskKotlin(c.src)
		if !ok || len(m) != len(c.src) || strings.Count(m, "\n") != strings.Count(c.src, "\n") {
			t.Fatalf("%q: ok=%v masked %q", c.src, ok, m)
		}
		if got := strings.Join(strings.Fields(m), " "); got != c.code {
			t.Errorf("%q: code %q, want %q", c.src, got, c.code)
		}
	}
}

// TestMaskGo_RawCarriageReturn — a raw string's end comes from the source even
// when the scanner's literal drops carriage returns.
func TestMaskGo_RawCarriageReturn(t *testing.T) {
	src := "r := `a\r\nb`\nx := 1"
	m, ok := maskGo(src)
	if !ok || len(m) != len(src) || strings.Join(strings.Fields(m), " ") != "r := x := 1" {
		t.Fatalf("ok=%v masked %q", ok, m)
	}
	src = "c := 'x'; d := \"y\""
	if m, ok := maskGo(src); !ok || strings.Join(strings.Fields(m), " ") != "c := ; d :=" {
		t.Fatalf("Zeichen-Literal: ok=%v masked %q", ok, m)
	}
}
