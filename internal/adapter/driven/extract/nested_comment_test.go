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

// TestNestedBlockComment — ADR-0058, example table: where a block comment ends.
// Each case changes its result when the condition it names is read differently.
func TestNestedBlockComment(t *testing.T) {
	cases := []struct{ name, lang, src, want string }{
		{"depth counts, then ADR-0057", "kotlin", "import/* /* */ */a.B", "import a.B"},
		{"import inside the comment", "kotlin", "/* /* */\nimport a.B\n*/", "\n\n"},
		{"rust nests", "rust", "/* /* */ */ use a::b;", " use a::b;"},
		{"java does not nest", "java", "/* /* */ x */", " x */"},
		{"go does not nest", "go", "/* /* */ x */", " x */"},
		{"csharp does not nest", "csharp", "/* /* */ x */", " x */"},
		{"cpp does not nest", "cpp", "/* /* */ x */", " x */"},
		{"typescript does not nest", "typescript", "/* /* */ x */", " x */"},
		{"three levels", "kotlin", "/* /* /* */ */ */x", "x"},
		{"two comments on one level", "kotlin", "/* /* */ /* */ */x", "x"},
		{"no gap between the marks", "kotlin", "/*/* a */*/x", "x"},
		{"slash of the opener does not close", "kotlin", "/*/ */x", "x"},
		{"nor does it inside", "kotlin", "/* /*/ */ */x", "x"},
		{"star of the closer does not open", "kotlin", "/* /* */* */x", "x"},
		{"double quote has no meaning", "kotlin", "/* \" /* a */ */x", "x"},
		{"apostrophe has no meaning", "kotlin", "/* don't /* a */ */x", "x"},
		{"backtick has no meaning", "rust", "/* ` /* a */ */x", "x"},
		{"line comment has no meaning", "kotlin", "/* // /* a */ */x", "x"},
		{"doc comment", "kotlin", "/** /** a */ b */x", "x"},
		{"never closed, one close", "kotlin", "/* /* */\nx", "\nx"},
		{"never closed, two closes", "kotlin", "/* /* /* */ a */ b", " a */ b"},
		{"never closed, close shares a sign", "kotlin", "/* /*/ x", " x"},
		{"never closed, opener slash is no close", "kotlin", "/*/ /* */x", "x"},
		{"never closed, inner opener overlaps a close", "kotlin", "/* /* a */ /*/ x", " "},
		{"never closed, no close", "kotlin", "/* /* x", ""},
		{"never closed, newline before the close", "kotlin", "/* /*\n*/\nx", "\n\nx"},
		{"raw string opens a phantom", "kotlin", "\"\"\"\n/a/*\n\"\"\"\n/** doc */\nx", "\"\"\"\n/a\n\n\nx"},
		{"phantom closed by a later sign", "kotlin", "\"\"\"\n/a/*\n\"\"\"\n/** doc */\nx\n// **/*.kt\ny", "\"\"\"\n/a\n\n\n\n*.kt\ny"},
		{"unclosed comments in a row", "kotlin", "/* /* */a/* /* */b", "a b"},
		{"closed comment behind an unclosed one", "kotlin", "/* /* */ x /* a /* b */ c */ y", " x  y"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := prepSource(c.lang, c.src); got != c.want {
				t.Fatalf("prepSource(%q) = %q, want %q", c.src, got, c.want)
			}
		})
	}
}

// TestImportsWithNestedComment — AC-FA-EXTRACT-001 (happy, boundary, negative):
// symbol and line behind, inside and next to a nested comment.
func TestImportsWithNestedComment(t *testing.T) {
	cases := []struct {
		lang, src, want string
		line            int // 0: no import
	}{
		{"kotlin", "import/* /* */ */java.net.http.HttpClient", "java.net.http.HttpClient", 1},
		{"kotlin", "/* /* */ */ import java.net.http.HttpClient", "java.net.http.HttpClient", 1},
		{"kotlin", "/* a /* b */ c\n*/ import java.net.http.HttpClient", "java.net.http.HttpClient", 2},
		{"kotlin", "import java.net./* /* */ */http.HttpClient", "java.net.http.HttpClient", 1},
		{"kotlin", "/*/* a */*/import evil.Tight", "evil.Tight", 1},
		{"kotlin", "/* /* */\nimport evil.InComment\n*/", "", 0},
		{"kotlin", "/*/ */import evil.Slash", "evil.Slash", 1},
		{"kotlin", "/* /* */\nimport java.net.http.HttpClient", "java.net.http.HttpClient", 2},
		{"kotlin", "val g = \"\"\"\n/api/*\n\"\"\"\n/** doc */\nimport evil.AfterRaw", "evil.AfterRaw", 5},
		{"rust", "use/* /* */ */evil::x;", "evil", 1},
		{"rust", "/* /* */ */ use evil::x;", "evil", 1},
		{"rust", "/* /* */\nuse evil::x;\n*/", "", 0},
		{"rust", "const G: &str = r#\"\n/api/*\n\"#;\n/** doc */\nuse evil::x;", "evil", 5},
		{"java", "/* /* */ import evil.X;", "evil.X", 1},
		{"go", `/* /* */ import "evil"`, "evil", 1},
		{"csharp", "/* /* */ using evil;", "evil", 1},
		{"cpp", "/* /* */\n#include \"evil.h\"", "evil.h", 2},
		{"typescript", `/* /* */ import {a} from "evil"`, "evil", 1},
	}
	for _, c := range cases {
		t.Run(c.lang+" "+c.src, func(t *testing.T) {
			var want []core.Import
			if c.line > 0 {
				want = []core.Import{{Symbol: c.want, Line: c.line}}
			}
			got := newAdapter().importsFromSource(c.lang, prepSource(c.lang, c.src))
			if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

// TestNestedCommentScan — the scan of a tree and the masked source of
// `strings: ignore` read nested comments too, not only prepSource.
func TestNestedCommentScan(t *testing.T) {
	root := t.TempDir()
	src := "/* /* */\nimport evil.InComment\n*/ import evil.X\n/* /* */ java.sql.A */\nval c: java.sql.B\n"
	if err := os.WriteFile(filepath.Join(root, "A.kt"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ignore := range []bool{false, true} {
		m := core.Model{Languages: map[string][]string{"kotlin": {"**/*.kt"}}, Constructs: javaSQL(t, ignore)}
		files, err := newAdapter().Extract(root, m)
		if err != nil || len(files) != 1 {
			t.Fatalf("Extract: %v, %+v", err, files)
		}
		if want := []core.Import{{Symbol: "evil.X", Line: 3}}; !reflect.DeepEqual(files[0].Imports, want) {
			t.Fatalf("imports: got %+v, want %+v", files[0].Imports, want)
		}
		hits := files[0].ConstructHits
		if len(hits) != 1 || hits[0].Line != 5 || hits[0].Form != "" {
			t.Fatalf("constructs, strings ignored %v: got %+v, want line 5", ignore, hits)
		}
	}
}

// TestUnclosedCommentsStayLinear — half a megabyte that never closes, in step
// with the scan and shifted by one sign, takes milliseconds; one search per
// comment would take over ten seconds.
func TestUnclosedCommentsStayLinear(t *testing.T) {
	for _, part := range []string{"/* /* */\n", "*/* /* /* /* */ \n", "/*/", "*/* /* "} {
		src := strings.Repeat(part, 1<<19/len(part))
		start := time.Now()
		got := stripComments(src, true)
		if d := time.Since(start); d > 3*time.Second {
			t.Fatalf("%q took %v", part, d)
		}
		if want := strings.Count(src, "\n"); strings.Count(got, "\n") != want {
			t.Fatalf("%q: newlines lost", part)
		}
	}
}
