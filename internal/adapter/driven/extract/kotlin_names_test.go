package extract

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

func javaSQLTech(t *testing.T) core.Tech {
	t.Helper()
	tech, err := core.NewTech("java.sql", []string{"adapters/persistence"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return tech
}

// TestQualifiedNames_Table — every form of ADR-0050 points 2–3 and the edge
// cases of the slice-236 reviews (input → names, notes). This table is the
// grammar contract as test (.claude/commands/slice.md, seit slice-236).
func TestQualifiedNames_Table(t *testing.T) {
	r := nameReader{pkgBase: "dev.example", m: core.Model{Techs: []core.Tech{javaSQLTech(t)}}}
	type want struct {
		names []core.Import
		notes []core.Limit
	}
	imp := func(sym string, line int) []core.Import { return []core.Import{{Symbol: sym, Line: line}} }
	brk := func(line int) []core.Limit { return []core.Limit{{Line: line, Form: formNameLineBreak}} }
	cases := []struct {
		name string
		src  string
		want want
	}{
		{"issue #20", "val repo: dev.example.adapters.persistence.JdbcOrderRepository? = null\n",
			want{names: imp("dev.example.adapters.persistence.JdbcOrderRepository", 1)}},
		{"line comment", "// dev.example.adapters.persistence.X\nval a = 1\n", want{}},
		{"KDoc reference", "/** See [dev.example.core.cancel.CancellationToken]. */\nclass A\n", want{}},
		{"nested block comment", "/* /* dev.example.a.X */ dev.example.a.Y */\n", want{}},
		{"string", "val s = \"dev.example.a.Repo\"\n", want{}},
		{"raw string", "val s = \"\"\"\ndev.example.a.Repo\n\"\"\"\n", want{}},
		{"template", "val s = \"${dev.example.a.Repo.NAME}\"\n", want{}},
		{"foreign name", "val n = order.items.size\n", want{}},
		{"symbol to the type", "val x = dev.example.a.Repo.Companion.of()\n",
			want{names: imp("dev.example.a.Repo", 1)}},
		{"no type: whole name", "val f = dev.example.a.repoFactory()\n",
			want{names: imp("dev.example.a.repoFactory", 1)}},
		{"package line", "package dev.example.app.Foo\n", want{}},
		{"import line", "import dev.example.a.Repo\n", want{}},
		{"declaration after a star import (review H-4)",
			"import dev.example.x.*\n\nclass A(val r: dev.example.b.Repo)\n",
			want{names: imp("dev.example.b.Repo", 3)}},
		{"call import( ) is no header line (L-10)", "import(dev.example.a.Repo())\n",
			want{names: imp("dev.example.a.Repo", 1)}},
		{"tech", "fun read(rs: java.sql.ResultSet) = 1\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"annotation", "@dev.example.adapters.Ann\nclass A\n", want{names: imp("dev.example.adapters.Ann", 1)}},
		{"type argument", "val l: List<dev.example.a.Repo> = emptyList()\n", want{names: imp("dev.example.a.Repo", 1)}},
		{"once per file, first line", "val a: dev.example.a.Repo? = null\nval b: dev.example.a.Repo? = null\n",
			want{names: imp("dev.example.a.Repo", 1)}},
		{"package_base alone is no name", "val p = dev.example\n", want{}},
		{"decimal number", "val d = 1.5\n", want{}},
		{"backticks in the middle (issue #32)", "val x: java.`sql`.ResultSet? = null\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"backticks around the first segment", "val x: `java`.sql.ResultSet? = null\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"backticks around the type", "val x: java.sql.`ResultSet`.Y? = null\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"backticks with a space", "val x = dev.example.`odd name`.X\n", want{names: imp("dev.example.odd name.X", 1)}},
		{"backticks and a comment at the dot", "val x = java.`sql`/* c */.ResultSet\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"backticks before the break", "val x = java.`sql`\n    .timestamp()\n", want{notes: brk(1)}},
		{"backticks after the dot and the break", "val x = java.\n    `sql`.timestamp()\n", want{notes: brk(1)}},
		{"backticks after the break and the dot", "val x = java\n    .`sql`.timestamp()\n", want{notes: brk(1)}},
		{"backticks start a foreign name", "val x = `a`.dev.example.a.Repo\n", want{}},
		{"one identifier in backticks is no qualified name", "fun `java.sql.ResultSet works`() {}\n", want{}},
		{"a string is no first segment", "val x = \"s\".java.sql.ResultSet\n", want{names: imp("java.sql.ResultSet", 1)}},
		{"a string after the dot is no segment", "val x = java.sql.\"s\".ResultSet\n", want{names: imp("java.sql", 1)}},
		{"backticks in a directive", "import java.`sql`.ResultSet\n", want{}},
		{"break after the dot", "val x = dev.example.adapters.\n    persistence.X()\n", want{notes: brk(1)}},
		{"break before the dot", "val x = dev.example.adapters\n    .persistence.X()\n", want{notes: brk(1)}},
		{"connection of single segments (B5)", "val t = java\n    .sql\n    .Timestamp(0)\n", want{notes: brk(1)}},
		{"type in the first part counts", "val c = dev.example.Config\n    .builder()\n",
			want{names: imp("dev.example.Config", 1)}},
		{"call chain", "val r = repo\n    .find()\n    .first()\n", want{}},
		{"call chain on a foreign name", "val r = order.items\n    .size\n", want{}},
		{"comment between parts, no line break", "val x = dev.example./* c */adapters.X()\n", want{names: imp("dev.example.adapters.X", 1)}},
		{"space before the dot", "val x = dev.example .adapters.X()\n", want{}},
		{"space without line break after the dot", "val x = dev.example. adapters.X()\n", want{}},
		{"line comment before the break", "val x = dev.example.adapters // weiter\n    .persistence.X()\n", want{notes: brk(1)}},
		{"call before the break", "val r = foo()\n    .bar()\n", want{}},
		{"not-null before the break", "val r = foo!!\n    .bar\n", want{}},
		{"safe call after the break", "val r = x\n    ?.y\n", want{}},
		{"member chain after a call is read as a name (L-3)", "val r = foo()\n    .dev.example.a.Repo\n",
			want{names: imp("dev.example.a.Repo", 2)}},
		{"a number is no identifier", "val x = 2.dev.example.a.Repo\n", want{names: imp("dev.example.a.Repo", 1)}},
		{"unlexable file", "val s = \"open\n", want{notes: []core.Limit{{Line: 1, Form: formUnlexable}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			names, notes := r.qualifiedNames(c.src)
			if !reflect.DeepEqual(names, c.want.names) || !reflect.DeepEqual(notes, c.want.notes) {
				t.Fatalf("names %+v notes %+v\nwant names %+v notes %+v", names, notes, c.want.names, c.want.notes)
			}
		})
	}
}

// TestQualifiedNames_NoPackageBase — without package_base only tech counts.
func TestQualifiedNames_NoPackageBase(t *testing.T) {
	r := nameReader{m: core.Model{Techs: []core.Tech{javaSQLTech(t)}}}
	names, _ := r.qualifiedNames("val a: dev.example.a.Repo? = null\nfun f(rs: java.sql.ResultSet) = 1\n")
	if want := []core.Import{{Symbol: "java.sql.ResultSet", Line: 2}}; !reflect.DeepEqual(names, want) {
		t.Fatalf("got %+v, want %+v", names, want)
	}
}

// TestQualifiedNames_ImportAndIgnore — the two cases the slice-236 review handed
// to this slice: an import and a written-out name compare literally (ADR-0050
// §Konsequenzen), and ignore_symbols sees the cut symbol.
func TestQualifiedNames_ImportAndIgnore(t *testing.T) {
	dir := t.TempDir()
	src := "package dev.example.d\n\nimport dev.example.a.Outer.Inner\n\nval x: dev.example.a.Outer.Inner? = null\n"
	p := writeFile(t, dir, "d/F.kt", src)
	m := core.Model{Languages: map[string][]string{"kotlin": {"**/*.kt"}}, QualifiedNames: true,
		Resolution: map[string]core.ResolutionConfig{"kotlin": {Mode: "fixed-root", PackageBase: "dev.example"}}}
	fi, _, err := newAdapter().fileImports(p, "d/F.kt", m)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.Import{{Symbol: "dev.example.a.Outer", Line: 5}, {Symbol: "dev.example.a.Outer.Inner", Line: 3}}
	if !reflect.DeepEqual(fi.Imports, want) {
		t.Fatalf("got %+v, want %+v", fi.Imports, want)
	}
	m.IgnoreSymbols = []string{"Outer.Inner"}
	fi, _, _ = newAdapter().fileImports(p, "d/F.kt", m)
	if want := []core.Import{{Symbol: "dev.example.a.Outer", Line: 5}}; !reflect.DeepEqual(fi.Imports, want) {
		t.Fatalf("ignore_symbols: got %+v, want %+v", fi.Imports, want)
	}
}

func writeFile(t *testing.T, dir, rel, body string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
