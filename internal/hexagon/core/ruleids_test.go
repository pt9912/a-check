package core

import (
	"reflect"
	"strings"
	"testing"
)

// fieldModel carries one trigger per import-bound rule; the entry ids are set
// so that the test sees which rules take the id of their entry.
func fieldModel(t *testing.T) Model {
	t.Helper()
	m := Model{
		Layers: []Layer{
			{Name: "dom", Globs: []string{"dom/**"}, Role: "domain"},
			{Name: "slicep", Globs: []string{"app/orders/ports/**"}, Role: "port"},
			{Name: "app", Globs: []string{"app/orders/**", "app/billing/**"}, Role: "app"},
			{Name: "in", Globs: []string{"in/**"}, Role: "port", Direction: "inbound"},
			{Name: "web", Globs: []string{"web/**"}, Role: "adapter", Direction: "driving"},
			{Name: "db", Globs: []string{"db/**"}, Role: "adapter", Direction: "driven"},
			{Name: "misc", Globs: []string{"misc/**"}},
		},
		CompositionRoot: []string{"cmd/**", "misc/main/**"},
	}
	tech, err := NewTech("sqllib", []string{"db"}, "", "forbid")
	if err != nil {
		t.Fatal(err)
	}
	tech.ID = "T-1"
	con, err := NewConstruct(`ba[rz]`, []string{"db"}, "regex", "")
	if err != nil {
		t.Fatal(err)
	}
	con.ID = "C-1"
	m.Techs, m.Constructs = []Tech{tech}, []Construct{con}
	m.AllowedImports, err = NewAllowedImports(map[string][]AllowSpec{"misc": {{Pattern: "fmt"}}}, m.Layers)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func one(path string, line int, sym string) FileImports {
	return FileImports{Path: path, Imports: []Import{{Symbol: sym, Line: line}}}
}

// TestFindingFields_Table — the field table of ADR-0055 point 1 / SPEC-RULE-001:
// every rule once, every field after Msg exact, an undetermined one empty.
func TestFindingFields_Table(t *testing.T) {
	m := fieldModel(t)
	files := []FileImports{
		one("dom/a.go", 1, "x/app/orders"),
		one("app/orders/a.go", 2, "x/db/repo"),
		one("app/orders/b.go", 2, "sqllib/conn"),
		one("in/a.go", 3, "x/db/repo"),
		one("web/a.go", 4, "x/db/repo"),
		one("app/orders/c.go", 5, "x/app/billing/q"),
		one("web/b.go", 6, "sqllib/conn"),
		one("cmd/m.go", 7, "sqllib/conn"),
		one("misc/main/m.go", 7, "sqllib/conn"),
		one("web/d.go", 15, "x/in/sqllib"),
		one("db/a.go", 8, "x/in/api"),
		one("app/billing/a.go", 9, "x/app/orders/ports/p"),
		one("loose.go", 10, "x/dom/e"),
		one("misc/a.go", 11, "os"),
		{Path: "in/f.go", ForbiddenHits: []Import{{Symbol: "impl ", Line: 12}}},
		{Path: "dom/f.go", ForbiddenHits: []Import{{Symbol: "sql", Line: 13}}},
		{Path: "web/c.go", ConstructHits: []ConstructHit{{Entry: 0, Line: 14, Text: "ba\x1br\\"}}},
	}
	for i := range files {
		files[i].Layer = LayerOf(files[i].Path, m.Layers)
	}
	got := mustEval(t, m, files)

	cyc := cycleModel("a", "b", "c")
	cyc.Cycles = true
	got = append(got, CycleFindings(cyc, []FileImports{
		{Path: "a/x.go", Layer: "a", Imports: []Import{imp("b/y", 1)}},
		{Path: "b/y.go", Layer: "b", Imports: []Import{imp("c/z", 2)}},
		{Path: "c/z.go", Layer: "c", Imports: []Import{imp("a/x", 3)}},
	}, nil)...)

	impls, _ := ImplementsFindings(implModel(appToAdapter()), []FileImports{
		iface("app/Clock.kt", "app", "dev.app", "Clock"),
		impl("persistence/C.kt", "persistence", KotlinScope{Package: "dev.app"}, "Clock"),
	})
	got = append(got, impls...)

	list := mustShape(t, ShapeAllowSpec{Pattern: "never()\n", Line: 21})
	list.ID, list.Unused = "S-1", true
	exact := exactShape(t)
	exact.ID = "S-2"
	sm := Model{Layers: []Layer{{Name: "mod", Globs: []string{"mod/**"}}}, Shapes: []Shape{list, exact}}
	got = append(got, EvaluateShapes(sm, ShapeScan{
		Literals: [][]string{{"never()"}, nil}, Expected: [][]Statement{nil, {{Text: "a()", Line: 1}}},
		Files: []ShapeFile{
			{Entry: 0, Path: "mod/l.kts", Lines: 1, Statements: []Statement{{Text: "b()", Line: 1}}},
			{Entry: 1, Path: "mod/x.kts", Lines: 1, Statements: []Statement{{Text: "c()", Line: 1}}},
		}}, ".a-check.yml")...)

	cov := Model{Coverage: true, Resolution: map[string]ResolutionConfig{
		"go": {Mode: "fixed-root", Strict: true, RootsRaw: []string{"gone"}, RootLines: []int{31}}}}
	got = append(got, CoverageFindings(cov, []FileImports{{Path: "loose.go"}})...)
	got = append(got, RootFindings(cov, nil, ".a-check.yml")...)

	want := map[string]Finding{ // key: path + rule
		"dom/a.go core-impurity":          {Line: 1, Source: "dom", Target: "app", Symbol: "x/app/orders"},
		"app/orders/a.go app-impurity":    {Line: 2, Source: "app", Target: "db", Symbol: "x/db/repo"},
		"app/orders/b.go app-impurity":    {Line: 2, Source: "app", Symbol: "sqllib/conn"},
		"in/a.go port-impurity":           {Line: 3, Source: "in", Target: "db", Symbol: "x/db/repo"},
		"web/a.go lateral-adapter":        {Line: 4, Source: "web", Target: "db", Symbol: "x/db/repo"},
		"app/orders/c.go lateral-slice":   {Line: 5, Source: "app", Target: "app", Symbol: "x/app/billing/q"},
		"web/b.go tech-leak":              {Line: 6, ID: "T-1", Source: "web", Symbol: "sqllib/conn", Pattern: "sqllib"},
		"cmd/m.go tech-leak":              {Line: 7, ID: "T-1", Symbol: "sqllib/conn", Pattern: "sqllib"},
		"misc/main/m.go tech-leak":        {Line: 7, ID: "T-1", Source: "misc", Symbol: "sqllib/conn", Pattern: "sqllib"},
		"web/d.go tech-leak":              {Line: 15, ID: "T-1", Source: "web", Target: "in", Symbol: "x/in/sqllib", Pattern: "sqllib"},
		"db/a.go port-direction-mismatch": {Line: 8, Source: "db", Target: "in", Symbol: "x/in/api"},
		"app/billing/a.go port-locality":  {Line: 9, Source: "app", Target: "slicep", Symbol: "x/app/orders/ports/p"},
		"loose.go wrong-direction":        {Line: 10, Target: "dom", Symbol: "x/dom/e"},
		"misc/a.go import-unlisted":       {Line: 11, Source: "misc", Symbol: "os"},
		"in/f.go port-impurity":           {Line: 12, Source: "in", Pattern: "impl "},
		"dom/f.go forbidden-construct":    {Line: 13, Source: "dom", Pattern: "sql"},
		"web/c.go construct-leak":         {Line: 14, ID: "C-1", Source: "web", Pattern: "ba[rz]", Match: "ba\x1br\\"},
		"a/x.go cycle":                    {Line: 1, Source: "a", Target: "b"},
		"persistence/C.kt implements":     {Line: 7, Source: "persistence", Target: "app", Symbol: "dev.app.Clock"},
		"mod/l.kts shape-unlisted":        {Line: 1, ID: "S-1", Source: "mod"},
		"mod/x.kts shape-differs":         {Line: 1, ID: "S-2", Source: "mod"},
		".a-check.yml shape-unused":       {Line: 21, ID: "S-1", Pattern: "never()"},
		"loose.go layer-unassigned":       {Line: 1},
		".a-check.yml root-unmatched":     {Line: 31},
	}
	rules := map[string]bool{}
	for _, f := range got {
		k := f.Path + " " + f.Rule
		w, ok := want[k]
		if !ok {
			t.Errorf("unerwartet: %+v", f)
			continue
		}
		delete(want, k)
		rules[f.Rule] = true
		w.Path, w.Rule, w.Msg = f.Path, f.Rule, f.Msg
		if f != w {
			t.Errorf("%s:\n got %+v\nwant %+v", k, f, w)
		}
		// what a rule fills, rule_ids may name
		source, target, known := ruleLayers(f.Rule)
		if !known || (f.Source != "" && !source) || (f.Target != "" && !target) {
			t.Errorf("%s: Regelkatalog verneint ein gefülltes Feld", k)
		}
	}
	for k := range want {
		t.Errorf("fehlt: %s", k)
	}
	if len(rules) != 19 {
		t.Errorf("19 Regeln erwartet, %d gesehen", len(rules))
	}
}

// TestRuleLayers_Never — the `—` of the field table for the layer columns: the
// combinations CheckRuleIDs rejects, and only those.
func TestRuleLayers_Never(t *testing.T) {
	m := Model{Layers: []Layer{{Name: "a"}}}
	never := map[string]string{ // rule -> fields it never carries
		"import-unlisted": "to", "forbidden-construct": "to", "construct-leak": "to", "shape-unlisted": "to", "shape-differs": "to",
		"shape-unused": "from to", "layer-unassigned": "from to", "root-unmatched": "from to",
	}
	for _, r := range []string{"core-impurity", "app-impurity", "port-impurity", "lateral-adapter", "lateral-slice", "tech-leak",
		"port-direction-mismatch", "port-locality", "wrong-direction", "implements", "cycle"} {
		never[r] = ""
	}
	for rule, no := range never {
		if err := CheckRuleIDs([]RuleID{{Rule: rule, ID: "x"}}, m); err != nil {
			t.Errorf("%s allein lädt: %v", rule, err)
		}
		if err := CheckRuleIDs([]RuleID{{Rule: rule, From: "a", ID: "x"}}, m); (err != nil) != strings.Contains(no, "from") {
			t.Errorf("%s mit from: %v", rule, err)
		}
		if err := CheckRuleIDs([]RuleID{{Rule: rule, To: "a", ID: "x"}}, m); (err != nil) != strings.Contains(no, "to") {
			t.Errorf("%s mit to: %v", rule, err)
		}
	}
}

func TestValidID(t *testing.T) {
	for _, s := range []string{"R-03", "7", "a.b_c:d/e-f", "Z"} {
		if !ValidID(s) {
			t.Errorf("%q ist gültig", s)
		}
	}
	for _, s := range []string{"", "-a", ".a", "_a", ":a", "/a", "R 1", "a\n", "ä", "a]", "a@"} {
		if ValidID(s) {
			t.Errorf("%q ist ungültig", s)
		}
	}
}

// TestSortFindings_TotalOrder — SPEC-DET-001: each field after the message
// decides when all before it are equal, in this order.
func TestSortFindings_TotalOrder(t *testing.T) {
	want := []Finding{
		{Match: "b"}, {Pattern: "b", Match: "a"}, {Symbol: "b", Pattern: "a"}, {Target: "b", Symbol: "a"},
		{Source: "b", Target: "a"}, {ID: "b", Source: "a"}, {Msg: "b", ID: "a"},
	}
	got := make([]Finding, 0, len(want))
	for i := range want {
		got = append(got, want[len(want)-1-i])
	}
	SortFindings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

// TestEvaluateBuild_OneLineOnce — two dependencies on one line hit the same
// tech pattern: one finding line, one finding, and always the smaller symbol.
func TestEvaluateBuild_OneLineOnce(t *testing.T) {
	m := Model{Layers: []Layer{{Name: "web", Globs: []string{"web/**"}, Role: "adapter"}},
		Techs: []Tech{{Pattern: "org.sql", Adapters: []string{"db"}, ID: "T-1"}}}
	for _, syms := range [][]string{{"org.sql:a", "org.sql:b"}, {"org.sql:b", "org.sql:a"}} {
		f := FileImports{Path: "web/build.gradle.kts", Layer: "web"}
		for _, s := range syms {
			f.Imports = append(f.Imports, Import{Symbol: s, Line: 2, Pre: true})
		}
		fs, err := EvaluateBuild(m, []FileImports{f}, nil)
		if err != nil || len(fs) != 1 || fs[0].Symbol != "org.sql:a" || fs[0].ID != "T-1" {
			t.Errorf("%v: %+v %v", syms, fs, err)
		}
	}
}

// TestEvaluateBuild_FirstDeclaredStays — two entries with one pattern text and
// one zone give the same message; the finding of the first declared one stays,
// against the order of the ids and of the symbols, also with equal ids and in a
// composition root both entries forbid.
func TestEvaluateBuild_FirstDeclaredStays(t *testing.T) {
	entry := func(match, id string) Tech {
		tech, err := NewTech("org.sql", []string{"db"}, match, "forbid")
		if err != nil {
			t.Fatal(err)
		}
		tech.ID = id
		return tech
	}
	f := FileImports{Path: "web/build.gradle.kts", Layer: "web", Imports: []Import{
		{Symbol: "org-sql:x", Line: 2, Pre: true}, {Symbol: "org.sql:x", Line: 2, Pre: true}}}
	for _, root := range [][]string{nil, {"web/**"}} {
		for _, ids := range [][2]string{{"Z", "A"}, {"A", "Z"}, {"Z", ""}, {"", "A"}, {"Z", "Z"}, {"", ""}} {
			m := Model{Layers: []Layer{{Name: "web", Globs: []string{"web/**"}, Role: "adapter"}},
				Techs: []Tech{entry("", ids[0]), entry("regex", ids[1])}, CompositionRoot: root}
			fs, err := EvaluateBuild(m, []FileImports{f}, nil)
			if err != nil || len(fs) != 1 || fs[0].ID != ids[0] || fs[0].Symbol != "org.sql:x" {
				t.Errorf("root %q, %q: %+v %v", root, ids, fs, err)
			}
		}
	}
}
