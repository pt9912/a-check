package extract

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// placeholder is the `H` of the tables below.
var placeholder = regexp.MustCompile(`\bH\b`)

// scanKotlin runs a whole scan over one Kotlin file.
func scanKotlin(t *testing.T, src string, m core.Model) core.FileImports {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "A.kt"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Languages = map[string][]string{"kotlin": {"**/*.kt"}}
	files, err := newAdapter().Extract(dir, m)
	if err != nil || len(files) != 1 {
		t.Fatalf("files %+v, err %v", files, err)
	}
	return files[0]
}

// TestKotlinDirectives — ADR-0060, example table. Each case changes its result
// when the condition it names is dropped; `H` stands for the type of issue #31.
func TestKotlinDirectives(t *testing.T) {
	const h = "java.net.http.HttpClient"
	cases := []struct {
		name, src string
		want      map[string]int // symbol → line
	}{
		{"one per line", "package core\n\nimport a.B\nimport H\n", map[string]int{"a.B": 3, h: 4}},
		{"two imports", "import java.util.UUID import H\n", map[string]int{"java.util.UUID": 1, h: 1}},
		{"behind package", "package core import H\n", map[string]int{h: 1}},
		{"behind package and semicolon", "package core; import H\n", map[string]int{h: 1}},
		{"several semicolons", "import a.B; ; import H", map[string]int{"a.B": 1, h: 1}},
		{"semicolon without space", "import a.B;import H", map[string]int{"a.B": 1, h: 1}},
		{"alias", "import a.B as C import H", map[string]int{"a.B": 1, h: 1}},
		{"alias in backticks", "import a.B as `C` import H", map[string]int{"a.B": 1, h: 1}},
		{"star", "import a.* import H", map[string]int{"a.": 1, h: 1}},
		{"backtick segment", "import a.`in`.B import H", map[string]int{"a.in.B": 1, h: 1}},
		{"backtick first", "import `in`.B import H", map[string]int{"in.B": 1, h: 1}},
		{"other letters", "import firma.b\u00fcro.Akte import H", map[string]int{"firma.b": 1, h: 1}},
		{"file annotation", "@file:Suppress(\"x\", f(1)) import H", map[string]int{h: 1}},
		{"file annotations in brackets", "@file:[A B(\")\")] package core import H", map[string]int{h: 1}},
		{"file annotation over lines", "@file:A(\n\"x\"\n) import H", map[string]int{h: 3}},
		{"annotation ends at its line", "@file:A\nval x = 1\nimport H", map[string]int{h: 3}},
		{"file, space, colon", "@file :A import H", map[string]int{h: 1}},
		{"file annotation behind a line end", "@file:\nA import H", map[string]int{h: 2}},
		{"file annotation, comment with a line end", "@file:A/*\n*/(1) import H", map[string]int{h: 2}},
		{"semicolon behind a space", "import a.B ; import H", map[string]int{"a.B": 1, h: 1}},
		{"semicolon behind a line end", "package core\n;import H", map[string]int{h: 2}},
		{"second semicolon behind a line end", "import a.B;\n;import H", map[string]int{"a.B": 1, h: 2}},
		{"nothing behind file annotation", "@file:", nil},
		{"alias behind a line end", "import a.B\nas U import H", map[string]int{"a.B": 1, h: 2}},
		{"star behind a space", "import a. * import H", map[string]int{"a.": 1, h: 1}},
		{"star behind a line end", "import a.\n* import H", map[string]int{"a.": 1, h: 2}},
		{"twice", "import H import H", map[string]int{h: 1}},
		{"import as a name", "val a = import as X\nval b = import in c || import is D\nval e = if (f) import else g", nil},
		{"open annotation", "@file:A(\nimport H\n", map[string]int{h: 2}},
		{"file annotation list over lines", "@file:[A\nB] import H", map[string]int{h: 2}},
		{"line end, then a comment", "import\n/* c */H", nil},
		{"spaces at the dot", "import a . B", map[string]int{"a.B": 1}},
		{"line end before the dot", "import a\n.B", map[string]int{"a.B": 1}},
		{"line end behind the dot", "import a.\nB", map[string]int{"a.": 1}},
		{"comment with a line end", "import/*\n*/a./*\n*/B/*\n*/import H", map[string]int{"a.B": 1, h: 4}},
		{"comment before", "/* c */ import H", map[string]int{h: 1}},
		{"comment over lines before", "val x/*\n*/import H", map[string]int{h: 2}},
		{"space before", "  import H", map[string]int{h: 1}},
		{"byte order mark", "\uFEFFimport H", map[string]int{h: 1}},
		{"raw string", "val s = \"\"\"\nimport H\n\"\"\"\n", nil},
		{"call", "import(a)\nimport\nH\nimport 1", nil},
		{"variable", "val import = H", nil},
		{"unreadable, byte order mark", "\uFEFFimport H\nval s = \"open\n", map[string]int{h: 1}},
		{"lone CR", "package core\r\rimport H\r", map[string]int{h: 3}},
		{"CRLF", "package core\r\n\r\nimport H\r\n", map[string]int{h: 3}},
		{"unreadable: line pattern", "import a.B; import H\nval s = \"open\n", map[string]int{"a.B": 1}},
		{"unreadable, lone CR", "package core\rimport H\rval s = \"open\r", map[string]int{h: 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := scanKotlin(t, placeholder.ReplaceAllString(c.src, h), core.Model{})
			got := map[string]int{}
			for _, imp := range f.Imports {
				got[imp.Symbol] = imp.Line
			}
			if len(f.Imports) != len(c.want) || len(c.want) > 0 && !reflect.DeepEqual(got, c.want) {
				t.Errorf("imports %v, want %v", got, c.want)
			}
			limits := 0
			if c.name == "unreadable: line pattern" {
				limits = 1
			}
			if len(f.Limits) != limits || f.TextNotes != nil {
				t.Errorf("limits %+v, notes %+v", f.Limits, f.TextNotes)
			}
		})
	}
}

// TestKotlinUnreadImports — an import the scan does not read is a notice.
func TestKotlinUnreadImports(t *testing.T) {
	cases := []struct {
		name, src string
		want      []core.Limit
	}{
		{"behind code", "x import a.B", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"behind a semicolon", "\n;import a.B", []core.Limit{{Line: 2, Form: formUnreadImport}}},
		{"no name before it", "import \"x\" import a.B", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"other annotation", "@A import `a`.B", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"other annotation target", "@get:A import a.B", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"file without colon", "@file A B import a.B", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"inside an annotation", "@file:A(\nx import a.B\n)", []core.Limit{{Line: 2, Form: formUnreadImport}}},
		{"line in an annotation", "@file:A(\nimport a.B\n)", []core.Limit{{Line: 2, Form: formUnreadImport}}},
		{"in an annotation list", "@file:[import a.B]", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"behind the line of an annotation", "@file:A\nx import a.B", []core.Limit{{Line: 2, Form: formUnreadImport}}},
		{"annotation named import", "@file:import class K", []core.Limit{{Line: 1, Form: formUnreadImport}}},
		{"other letters first", "import \u00fc.B", []core.Limit{{Line: 1, Form: formUnreadName}}},
		{"package with other letters", "package \u00fc", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := scanKotlin(t, c.src, core.Model{})
			if !reflect.DeepEqual(f.Limits, c.want) || f.Imports != nil {
				t.Errorf("limits %+v, want %+v; imports %+v", f.Limits, c.want, f.Imports)
			}
		})
	}
}

// TestKotlinDirectiveItems — only the items of a directive are left out of the
// names and the declarations, not the rest of its line; a comment does not
// break a name, whitespace does.
func TestKotlinDirectiveItems(t *testing.T) {
	const h = "java.net.http.HttpClient"
	names := []struct {
		name, src string
		line      int // 0: no name
	}{
		{"behind package", "package core; val c: H? = null", 1},
		{"behind an import", "import a.B; val c: H? = null", 1},
		{"in a file annotation", "@file:A(H::class) package core", 1},
		{"comment before the dot", "val c: java.net/* */.http.HttpClient? = null", 1},
		{"comment behind the dot", "val c: java.net./* */http.HttpClient? = null", 1},
		{"comments on both sides", "val c: java/* *//**/./**/net.http.HttpClient? = null", 1},
		{"comment with a line end", "\nval c: java.net/*\n*/.http.HttpClient? = null", 2},
		{"space before the dot", "val c: java.net .http.HttpClient? = null", 0},
		{"space beside a comment", "val c: java.net./* */ http.HttpClient? = null", 0},
		{"package name", "package H", 0},
		{"alias", "import a.B as H", 0},
	}
	for _, c := range names {
		t.Run(c.name, func(t *testing.T) {
			f := scanKotlin(t, placeholder.ReplaceAllString(c.src, h), core.Model{QualifiedNames: true, Techs: []core.Tech{javaNetTech(t)}})
			line := 0
			for _, imp := range f.Imports {
				if imp.Symbol == h {
					line = imp.Line
				}
			}
			if line != c.line {
				t.Errorf("line %d, want %d: %+v", line, c.line, f.Imports)
			}
		})
	}
	for _, src := range []string{
		"val c: java.net.\nhttp.HttpClient? = null", "val c: java.net/* */.\nhttp.HttpClient? = null", "val c: java.net\n./* */http.HttpClient? = null",
	} {
		f := scanKotlin(t, src, core.Model{QualifiedNames: true, Techs: []core.Tech{javaNetTech(t)}})
		if want := []core.Limit{{Line: 1, Form: formNameLineBreak}}; !reflect.DeepEqual(f.TextNotes, want) || f.Imports != nil {
			t.Errorf("%q: notes %+v, imports %+v", src, f.TextNotes, f.Imports)
		}
	}
	if f := scanKotlin(t, "val x = a\n./* */", core.Model{QualifiedNames: true}); f.Imports != nil || f.TextNotes != nil {
		t.Errorf("a dot at the end of the file: %+v, %+v", f.Imports, f.TextNotes)
	}
	f := scanKotlin(t, "val x = java.net.\nimport a.B\n", core.Model{QualifiedNames: true, Techs: []core.Tech{javaNetTech(t)}})
	if f.TextNotes != nil || len(f.Imports) != 2 {
		t.Errorf("a directive ends the name before it: %+v, %+v", f.Imports, f.TextNotes)
	}
	src := "@file:A package p.`in`; import a.* import b.X as Y import c.`Z` ; class K : Y\nimport d.V as `W`\nimport e.object as U\n"
	f = scanKotlin(t, src, core.Model{Implements: []core.ImplementsEntry{{IfaceLayer: "a", ImplLayer: "b"}}})
	want := core.KotlinScope{Package: "p.in", Stars: []string{"a"}, Explicit: map[string]string{"Y": "b.X", "Z": "c.Z", "W": "d.V", "U": "e.object"}}
	if !reflect.DeepEqual(f.Scope, want) {
		t.Errorf("scope %+v, want %+v", f.Scope, want)
	}
	if len(f.Types) != 1 || f.Types[0].FullName != "p.in.K" {
		t.Errorf("types %+v", f.Types)
	}
}

// TestKotlinLoneCR — declarations and constructs see the same lines as the
// imports.
func TestKotlinLoneCR(t *testing.T) {
	src := "package core\rfun real() {}\r\nval x = java.sql.B\r"
	for _, ignore := range []bool{false, true} {
		f := scanKotlin(t, src, core.Model{Constructs: javaSQL(t, ignore)})
		if want := []string{"real", "x"}; !reflect.DeepEqual(f.Declarations, want) {
			t.Errorf("declarations %v, want %v", f.Declarations, want)
		}
		if h := f.ConstructHits; len(h) != 1 || h[0].Line != 3 {
			t.Errorf("constructs, strings ignored %v: %+v", ignore, h)
		}
	}
	if got := loneCR("a\r\r\nb\r"); got != "a\n\r\nb\n" {
		t.Errorf("loneCR: %q", got)
	}
}

// TestKotlinWordTokens — joining word characters in the lexer changes no item.
func TestKotlinWordTokens(t *testing.T) {
	for _, src := range []string{
		"import a.B1 as _c\nval x9 = 12ab + b\u00fcro.\u00c4kte3 // c\n",
		"fun f() = \"${a + 1}b\" + 'c' + `d e`.f /* g */ h\r\n\u0661x x\u0661",
	} {
		one, err1 := lexKotlin(src)
		run, err2 := lexKotlinWords(src)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		if len(run) >= len(one) {
			t.Errorf("%d tokens, %d with words joined", len(one), len(run))
		}
		if a, b := ktItems(one), ktItems(run); !reflect.DeepEqual(a, b) {
			t.Errorf("items differ:\n%+v\n%+v", a, b)
		}
	}
}

// TestKotlinWordToken — a word of ASCII characters is one token.
func TestKotlinWordToken(t *testing.T) {
	if toks, err := lexKotlinWords("_aZ09"); err != nil || len(toks) != 1 {
		t.Errorf("tokens %+v, err %v", toks, err)
	}
}

// TestKotlinHeaderRuntime — long identifiers and unclosed annotations cost
// linear time.
func TestKotlinHeaderRuntime(t *testing.T) {
	for name, src := range map[string]string{
		"identifier":  strings.Repeat("a", 1<<20),
		"letters":     strings.Repeat("\u00fc", 1<<19),
		"annotations": strings.Repeat("@file:A(\n", 1<<17),
		"directives":  strings.Repeat("import a ", 1<<16),
		"comments":    "import a" + strings.Repeat("/**/", 1<<18),
	} {
		start := time.Now()
		if got := readKotlinText(src, core.Model{QualifiedNames: true}); !got.lexed {
			t.Errorf("%s: unreadable", name)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s took %v", name, d)
		}
	}
}

func javaNetTech(t *testing.T) core.Tech {
	t.Helper()
	tech, err := core.NewTech("java.net", []string{"adapters/http"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return tech
}
