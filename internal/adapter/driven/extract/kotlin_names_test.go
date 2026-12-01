package extract

import (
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
		{"number", "val d = 1.5\n", want{}},
		{"backtick breaks the name", "val x = dev.example.`odd name`.X\n", want{}},
		{"break after the dot", "val x = dev.example.adapters.\n    persistence.X()\n", want{notes: brk(1)}},
		{"break before the dot", "val x = dev.example.adapters\n    .persistence.X()\n", want{notes: brk(1)}},
		{"connection of single segments (B5)", "val t = java\n    .sql\n    .Timestamp(0)\n", want{notes: brk(1)}},
		{"type in the first part counts", "val c = dev.example.Config\n    .builder()\n",
			want{names: imp("dev.example.Config", 1)}},
		{"call chain", "val r = repo\n    .find()\n    .first()\n", want{}},
		{"call chain on a foreign name", "val r = order.items\n    .size\n", want{}},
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
