package extract

import (
	"reflect"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// TestBlockCommentGap — ADR-0057, example table: what a removed block comment
// leaves behind. Each case changes its result when the condition it names is
// read differently.
func TestBlockCommentGap(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"word and word", "import/* */java.sql.X", "import java.sql.X"},
		{"empty comment", "import/**/java.sql.X", "import java.sql.X"},
		{"adjacent comments count as one", "import/* *//* */java.sql.X", "import java.sql.X"},
		{"quote on the right", `import x/* */"evil"`, `import x "evil"`},
		{"quote on the left", `"a"/* */b`, `"a"b`},
		{"single quote on the right", `a/* */'x'`, `a'x'`},
		{"dot on the left", "java.sql./* */X", "java.sql.X"},
		{"backtick on the right", "a/* */`x`", "a`x`"},
		{"paren on the left", "f()/* */b", "f()b"},
		{"dot on the right", "java.sql/* */.X", "java.sql.X"},
		{"paren on the right", "foo/* */(", "foo("},
		{"brace on the right", "import/* */{a}", "import{a}"},
		{"space on the left", "import /* */x", "import x"},
		{"space on the right", "import/* */ x", "import x"},
		{"newline inside", "a/*\n*/b", "a\nb"},
		{"newline in the second of two", "a/* *//*\n*/b", "a\nb"},
		{"letters beyond ASCII", "größe/* */über", "größe über"},
		{"letter beyond ASCII next to the comment", "maß/* */über", "maß über"},
		{"digits", "a1/* */2b", "a1 2b"},
		{"digits beyond ASCII", "٣/* */٤", "٣ ٤"},
		{"sign beyond ASCII on the right", "a/* */×", "a×"},
		{"underscore", "a_/* */_b", "a_ _b"},
		{"dollar", "a$/* */$b", "a$ $b"},
		{"comment at the start", "/* */a", "a"},
		{"comment at the end", "a/* */", "a"},
		{"unterminated", "a/* b", "a"},
		{"unterminated, star last", "a/* b*", "a"},
		{"ends at the first close", "a/* /* */b */c", "a b */c"},
		{"inside a literal", `"a/* */b"`, `"a/* */b"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := stripComments(c.src); got != c.want {
				t.Fatalf("stripComments(%q) = %q, want %q", c.src, got, c.want)
			}
		})
	}
}

// TestImportsWithBlockComment — AC-FA-EXTRACT-001 (happy, boundary, negative):
// the import lines listed here yield the symbol in want, or none.
func TestImportsWithBlockComment(t *testing.T) {
	cases := []struct {
		lang, src string
		want      []string
	}{
		{"kotlin", "import/* */java.sql.Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import/**/java.sql.Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import/* *//* */java.sql.Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import /* */ java.sql.Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import java.sql./* */Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import java.sql/* */.Connection", []string{"java.sql.Connection"}},
		{"kotlin", "import/*\n*/java.sql.Connection", nil},
		{"java", "import/* */java.sql.Connection;", []string{"java.sql.Connection"}},
		{"java", "import/**/java.sql.Connection;", []string{"java.sql.Connection"}},
		{"java", "import java.sql./* */Connection;", []string{"java.sql.Connection"}},
		{"java", "import static/* */java.sql.Types.INTEGER;", []string{"java.sql.Types.INTEGER"}},
		{"java", "import/* */static/* */java.sql.Types.INTEGER;", []string{"java.sql.Types.INTEGER"}},
		{"go", `import/* */"evil"`, []string{"evil"}},
		{"go", `import x/* */"evil"`, []string{"evil"}},
		{"go", `import/* */x "evil"`, []string{"evil"}},
		{"go", "import (\n\tx/* */\"evil\"\n)", []string{"evil"}},
		{"go", `import"evil"`, nil},
		{"rust", "use/* */evil::x;", []string{"evil"}},
		{"rust", "extern/* */crate evil;", []string{"evil"}},
		{"rust", "extern crate/* */evil;", []string{"evil"}},
		{"csharp", "using/* */evil;", []string{"evil"}},
		{"csharp", "global/* */using evil;", []string{"evil"}},
		{"csharp", "using static/* */evil;", []string{"evil"}},
		{"typescript", `import/* */a from "evil"`, []string{"evil"}},
		{"typescript", `import a/* */from "evil"`, []string{"evil"}},
		{"typescript", `import/* */"evil"`, []string{"evil"}},
		{"typescript", `import a from/* */"evil"`, []string{"evil"}},
		{"typescript", `import a from/* */'evil'`, []string{"evil"}},
		{"typescript", `import/* */{a} from "evil"`, nil},
		{"typescript", `export/* */* from "evil"`, nil},
		{"kotlin", "import a.B/* */as C", []string{"a.B"}},
		{"kotlin", "import/* /* */ */a.B", nil},
		{"rust", "use evil/* */as e;", []string{"evil"}},
		{"rust", "use/* /* */ */evil::x;", nil},
		{"go", `import . "evil"`, []string{"evil"}},
		{"go", `import ./* */"evil"`, nil},
		{"go", `import/* */. "evil"`, nil},
		{"typescript", `import"evil"`, []string{"evil"}},
		{"cpp", `#include/* */"evil.h"`, []string{"evil.h"}},
		{"cpp", `#include/* */<evil.h>`, []string{"evil.h"}},
		{"cpp", `#/* */include "evil.h"`, []string{"evil.h"}},
	}
	for _, c := range cases {
		t.Run(c.lang+" "+c.src, func(t *testing.T) {
			if got := syms(newAdapter().importsFromSource(c.lang, prepSource(c.lang, c.src))); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

// TestBlockCommentGapElsewhere — ADR-0057 point 4: declarations, constructs,
// forbidden_constructs and the limit notes read the same prepared source.
func TestBlockCommentGapElsewhere(t *testing.T) {
	if got := newAdapter().declarations(prepSource("kotlin", "fun/* */real() {}\n")); !reflect.DeepEqual(got, []string{"real"}) {
		t.Fatalf("declarations: got %q", got)
	}
	src := "x\ndl/* */open() + dlopen/* */()"
	c, err := core.NewConstruct("dl open(", []string{"plugin"}, "substring", "")
	if err != nil {
		t.Fatal(err)
	}
	if hits := constructHits(prepSource("cpp", src), src, "cpp", []core.Construct{c}); len(hits) != 1 || hits[0].Line != 2 {
		t.Fatalf("constructs: got %+v", hits)
	}
	got := constructsFromSource(prepSource("cpp", src), []string{"dl open(", "dlopen("})
	if want := []core.Import{{Symbol: "dl open(", Line: 2}, {Symbol: "dlopen(", Line: 2}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("forbidden_constructs: got %+v, want %+v", got, want)
	}
	if got := newAdapter().limitsFromSource("java", prepSource("java", "import a.B; import/* */c.D;")); len(got) != 1 {
		t.Fatalf("limits: got %+v", got)
	}
}
