package extract

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// TestKotlinStrip — ADR-0059, example table: the lexer decides what is a
// comment. Each case changes its result when the condition it names is dropped.
func TestKotlinStrip(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"opener in a raw string", "\"\"\"\n/*\n\"\"\"/* c */x// */", "\"\"\"\n/*\n\"\"\"x"},
		{"backtick in a raw string", "\"\"\"\n`\n\"\"\"\nimport/* */a.B", "\"\"\"\n`\n\"\"\"\nimport a.B"},
		{"quote in a raw string", `"""a "/*" b"""/* c */x// */`, `"""a "/*" b"""x`},
		{"string in a template", `"${"/*"}"/* c */x// */`, `"${"/*"}"x`},
		{"template in a raw string", `"""${"/*"}"""/* c */x// */`, `"""${"/*"}"""x`},
		{"dollar prefix", `$$"""${"/*"""/* c */x`, `$$"""${"/*"""x`},
		{"line comment sign in a raw string", "\"\"\"\n// a\n\"\"\"// b", "\"\"\"\n// a\n\"\"\""},
		{"comment in a template goes", `"${a/* c */+b}"`, `"${a+b}"`},
		{"quote in a comment", "/* \" */x/* \" */", "x"},
		{"comment separates words", "a/* */b", "a b"},
		{"comments in a row count as one", "a/* *//* */b", "a b"},
		{"comment next to a dot", "a./* */b", "a.b"},
		{"newlines stay", "a/* \n\n */b", "a\n\nb"},
		{"line comment at a CRLF", "a// c\r\nb", "a\nb"},
		{"block comment at a CRLF", "a/* c */\r\nb", "a\r\nb"},
		{"line comment in a template", "\"${a// \"\n}\"/* c */x", "\"${a\n}\"x"},
		{"dollar before a lone backtick", "\"$`\" \"\"\"\n/*\n\"\"\"/* c */x", "\"$`\" \"\"\"\n/*\n\"\"\"x"},
		{"line comment at a lone CR", "a// c\rb", "a\rb"},
		{"backticks on two lines", "\"\"\"$`\n/*\n\"\"\"/* c */+`y`", "\"\"\"$`\n/*\n\"\"\"+`y`"},
		{"backticks on two lines, lone CR", "\"\"\"$`\ra`\n/*\n\"\"\"/* c */x", "\"\"\"$`\ra`\n/*\n\"\"\"x"},
		{"too few dollars before a backtick", "$$\"$`\"+`y`+\"\"\"\n/*\n\"\"\"/* c */x", "$$\"$`\"+`y`+\"\"\"\n/*\n\"\"\"x"},
		{"dollar at the end", "x\"$", "x\"$"},
		{"dollar before two backticks", "\"$``\"/* c */x", "\"$``\"x"},
		{"dollar before a backtick name", "\"$`\"/*`\"/* c */x", "\"$`\"/*`\"x"},
		{"line comment at the end", "a// c", "a"},
		{"byte order mark stays", "\uFEFFa/* */b", "\uFEFFa b"},
		{"shebang is no comment", "#!/bin/x /* \na/* */b", "#!/bin/x /* \na b"},
		{"shebang behind a byte order mark", "\uFEFF#!/bin/x /* \na/* */b", "\uFEFF#!/bin/x /* \na b"},
		{"text around comments", "a /* 1 */ b /* 2 */ c", "a  b  c"},
		{"unreadable: falls back", "'\n/* c */ x", "'\n x"},
		{"unreadable: depth counts there too", "'\n/* /* */ */x", "'\nx"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := prepSource("kotlin", c.src); got != c.want {
				t.Fatalf("prepSource(%q) = %q, want %q", c.src, got, c.want)
			}
		})
	}
}

// TestImportsBehindKotlinStrings — AC-FA-EXTRACT-001 (happy, boundary): the
// files of issue #31, cases 1 and 2, with symbol and line.
func TestImportsBehindKotlinStrings(t *testing.T) {
	const tick, open = "@file:Suppress(\"\"\"\n`\n\"\"\")\npackage core\n\n", "@file:Suppress(\"\"\"\n/*\n\"\"\")\n"
	const rest = "/* Lizenz */\npackage core\n\nimport java.net.http.HttpClient\n\n// siehe **/x\n"
	cases := []struct {
		name, src string
		line      int
	}{
		{"comment behind import", tick + "import/* */java.net.http.HttpClient\n", 6},
		{"comment and spaces behind import", tick + "import /* */ java.net.http.HttpClient\n", 6},
		{"comment before import", tick + "/* */ import java.net.http.HttpClient\n", 6},
		{"no comment", tick + "import java.net.http.HttpClient\n", 6},
		{"opener in a raw string", open + rest, 7},
		{"opener in a template", "@file:Suppress(\"${\"/*\"}\")\n" + rest, 5},
		{"opener between quotes", "@file:Suppress(\"\"\"a \"/*\" b\"\"\")\n" + rest, 5},
		{"opener, then a comment in the import", open + "package core\n\nimport/* */java.net.http.HttpClient\n", 6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := []core.Import{{Symbol: "java.net.http.HttpClient", Line: c.line}}
			if got := newAdapter().importsFromSource("kotlin", prepSource("kotlin", c.src)); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

// TestKotlinStripInScan — a scan reads declarations and constructs from the
// stripped text and the imports from the lexer (ADR-0060), and the masked source of `strings: ignore` is
// stripped by the lexer too.
func TestKotlinStripInScan(t *testing.T) {
	dir := t.TempDir()
	src := "#!/bin/x /*\nval s = \"\"\"\n/*\n\"\"\"\n/* c */\nimport a.B; import a.C\nfun real() {}\nval x = java.sql.B\n// */\n"
	if err := os.WriteFile(filepath.Join(dir, "A.kt"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ignore := range []bool{false, true} {
		m := core.Model{Languages: map[string][]string{"kotlin": {"**/*.kt"}}, Constructs: javaSQL(t, ignore)}
		files, err := newAdapter().Extract(dir, m)
		if err != nil || len(files) != 1 {
			t.Fatalf("files %+v, err %v", files, err)
		}
		f := files[0]
		if want := []core.Import{{Symbol: "a.B", Line: 6}, {Symbol: "a.C", Line: 6}}; !reflect.DeepEqual(f.Imports, want) {
			t.Errorf("imports %+v, want %+v", f.Imports, want)
		}
		if want := []string{"real", "s", "x"}; !reflect.DeepEqual(f.Declarations, want) {
			t.Errorf("declarations %v, want %v", f.Declarations, want)
		}
		if f.Limits != nil {
			t.Errorf("limits %+v", f.Limits)
		}
		if h := f.ConstructHits; len(h) != 1 || h[0].Line != 8 || h[0].Form != "" {
			t.Errorf("constructs, strings ignored %v: %+v", ignore, h)
		}
	}
}

// TestKotlinLexerBounds — the lexer runs on every Kotlin file: a run of `$`
// costs linear time, and templates deeper than the limit make the file
// unreadable instead of exhausting the stack.
func TestKotlinLexerBounds(t *testing.T) {
	start := time.Now()
	if _, ok := stripKotlin(strings.Repeat("$", 1<<19)); !ok {
		t.Error("a run of $ is readable")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("run of $ took %v", d)
	}
	if maxTemplateDepth != 200 {
		t.Errorf("SPEC-EXTRACT-001 names 200 levels, the lexer allows %d", maxTemplateDepth)
	}
	nest := func(n int) string { return strings.Repeat(`"${`, n) + "1" + strings.Repeat(`}"`, n) }
	if _, ok := stripKotlin(nest(maxTemplateDepth)); !ok {
		t.Error("the limit itself is readable")
	}
	if _, ok := stripKotlin(nest(maxTemplateDepth + 1)); ok {
		t.Error("one level deeper is not")
	}
	if got, _ := maskKotlin("\"$``\"x"); got != "     x" {
		t.Errorf("two backticks are string text, got %q", got)
	}
	if _, ok := maskKotlin(nest(maxTemplateDepth + 1)); ok {
		t.Error("the limit holds for strings: ignore too")
	}
	if _, err := lexKotlin(nest(maxTemplateDepth + 1)); err == nil {
		t.Error("the limit holds for the token readers too")
	}
	if _, ok := stripKotlin(strings.Repeat(`"${1}"`, maxTemplateDepth+1)); !ok {
		t.Error("templates side by side do not add up")
	}
	if got := prepSource("kotlin", strings.Repeat(`"${`, 1<<20)+"\n/* c */x"); !strings.HasSuffix(got, "\nx") {
		t.Error("a file nested too deep is stripped by the fallback")
	}
}

// TestDollarRuns — a `$` run is code unless a quote follows it directly, also
// behind a run that was code.
func TestDollarRuns(t *testing.T) {
	for src, want := range map[string]string{
		`$a$$"/*"/* c */x`:             `$a$$"/*"x`,
		`$$$ "/*"/* c */x`:             `$$$ "/*"x`,
		`$ $$"${"/* c */$"/*"/* c */x`: `$ $$"${"$"/*"x`,
	} {
		if got, _ := stripKotlin(src); got != want {
			t.Errorf("stripKotlin(%q) = %q, want %q", src, got, want)
		}
	}
}
