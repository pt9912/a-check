package core

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// buildModel is the issue-#15 tree: domain, ports, app, persistence as Gradle
// modules, edges ports→domain, app→domain, app→ports, persistence→ports,
// persistence→domain.
func buildModel(t *testing.T, modules map[string]string, ignore ...string) Model {
	t.Helper()
	be, err := NewBuildEdges(BuildDialectGradleKotlin, []string{"**/build.gradle.kts"}, modules, ignore)
	if err != nil {
		t.Fatal(err)
	}
	return Model{
		Layers: []Layer{
			{Name: "domain", Globs: []string{"domain/**"}, Role: "domain"},
			{Name: "ports", Globs: []string{"ports/**"}, Role: "port"},
			{Name: "app", Globs: []string{"app/**"}, Role: "app"},
			{Name: "persistence", Globs: []string{"adapters/persistence/**"}, Role: "adapter"},
		},
		Edges: []Edge{
			{From: "ports", To: "domain"}, {From: "app", To: "domain"}, {From: "app", To: "ports"},
			{From: "persistence", To: "ports"}, {From: "persistence", To: "domain"},
		},
		BuildEdges: be,
	}
}

func buildModules() []string {
	return []string{".", "adapters/persistence", "app", "domain", "ports"}
}

func render(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Path+":"+itoaT(f.Line)+": "+f.Rule+": "+f.Msg)
	}
	return out
}

func itoaT(i int) string { return strconv.Itoa(i) }

func evalBuild(t *testing.T, m Model, scan BuildScan) ([]string, []LimitNote) {
	t.Helper()
	files, notes := BuildImports(m, scan)
	fs, err := EvaluateBuild(m, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	return render(fs), notes
}

// TestBuildEdges_Happy — the issue-#15 case: a project edge from the domain
// build file to the adapter is core-impurity at that file and line, with no
// import anywhere (AC-FA-EXTRACT-002 Happy).
func TestBuildEdges_Happy(t *testing.T) {
	m := buildModel(t, nil)
	got, notes := evalBuild(t, m, BuildScan{Modules: buildModules(), Files: []BuildFile{
		{Path: "domain/build.gradle.kts", Edges: []BuildEdge{{Line: 3, Project: ":adapters:persistence"}}},
	}})
	want := []string{`domain/build.gradle.kts:3: core-impurity: Kern importiert project(":adapters:persistence")`}
	if !reflect.DeepEqual(got, want) || len(notes) != 0 {
		t.Fatalf("got %v / %v, want %v", got, notes, want)
	}
}

// TestBuildEdges_AllowedEdgeAndCoordinate — an allowed edge is silent; a
// coordinate reports only through tech (AC-FA-EXTRACT-002 Boundary).
func TestBuildEdges_AllowedEdgeAndCoordinate(t *testing.T) {
	m := buildModel(t, nil)
	tech, err := NewTech("org.postgresql:", []string{"adapters/persistence"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	m.Techs = []Tech{tech}
	got, _ := evalBuild(t, m, BuildScan{Modules: buildModules(), Files: []BuildFile{
		{Path: "adapters/persistence/build.gradle.kts", Edges: []BuildEdge{{Line: 2, Project: ":domain"}, {Line: 3, Coordinate: "org.postgresql:postgresql"}}},
		{Path: "domain/build.gradle.kts", Edges: []BuildEdge{{Line: 4, Coordinate: "org.postgresql:postgresql"}, {Line: 5, Coordinate: "org.slf4j:slf4j-api"}}},
	}})
	want := []string{"domain/build.gradle.kts:4: core-impurity: Kern importiert org.postgresql:postgresql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestBuildEdges_ModuleResolution — the three stages: modules entry, convention
// in the module set, unique last segment; an ambiguous or missing module is a
// note, not an edge (ADR-0046 point 4).
func TestBuildEdges_ModuleResolution(t *testing.T) {
	mods := []string{"blf/ports/blf-api", "domain", "x/dup", "y/dup", "adapters/persistence"}
	m := buildModel(t, map[string]string{":legacy": "adapters/persistence"})
	m.Layers = append(m.Layers, Layer{Name: "blfports", Globs: []string{"blf/ports/**"}, Role: "port"})
	got, notes := evalBuild(t, m, BuildScan{Modules: mods, Files: []BuildFile{{Path: "domain/build.gradle.kts", Edges: []BuildEdge{
		{Line: 1, Project: ":legacy"},  // stage 1 → persistence
		{Line: 2, Project: ":blf-api"}, // stage 3 → blf/ports/blf-api
		{Line: 3, Project: ":dup"},     // ambiguous
		{Line: 4, Project: ":gone"},    // missing
		{Line: 5, Project: ":domain"},  // stage 2 → own layer, no finding
	}}}})
	want := []string{
		`domain/build.gradle.kts:1: core-impurity: Kern importiert project(":legacy")`,
		`domain/build.gradle.kts:2: core-impurity: Kern importiert project(":blf-api")`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Befunde: got %v, want %v", got, want)
	}
	wantNotes := []LimitNote{
		{Path: "domain/build.gradle.kts", Line: 3, Form: "Projektkante ohne Modulverzeichnis (:dup)"},
		{Path: "domain/build.gradle.kts", Line: 4, Form: "Projektkante ohne Modulverzeichnis (:gone)"},
	}
	if !reflect.DeepEqual(notes, wantNotes) {
		t.Fatalf("Hinweise: got %v, want %v", notes, wantNotes)
	}
}

// TestBuildEdges_LayerlessAndCompositionRoot — a build file in no layer is judged
// like a layer-less source (wrong-direction from "(ohne Schicht)"), and is
// silent with its notes once it is in composition_root; an edge to a module
// without a layer stays silent like an import to a layer-less target.
func TestBuildEdges_LayerlessAndCompositionRoot(t *testing.T) {
	m := buildModel(t, nil)
	scan := BuildScan{Modules: append(buildModules(), "test/it"), Files: []BuildFile{{Path: "build.gradle.kts",
		Edges: []BuildEdge{{Line: 2, Project: ":domain"}, {Line: 3, Project: ":test:it"}},
		Notes: []Limit{{Line: 4, Form: BuildFormOther}}}}}
	got, notes := evalBuild(t, m, scan)
	want := []string{"build.gradle.kts:2: wrong-direction: (ohne Schicht) -> domain (project(\":domain\"))"}
	if !reflect.DeepEqual(got, want) || len(notes) != 1 {
		t.Fatalf("schichtlos: got %v / %v, want %v und eine Zeile", got, notes, want)
	}
	m.CompositionRoot = []string{"build.gradle.kts"}
	got, notes = evalBuild(t, m, scan)
	if len(got) != 0 || len(notes) != 0 {
		t.Fatalf("composition_root: nichts erwartet, got %v / %v", got, notes)
	}
	files, _ := BuildImports(m, scan)
	m.CompositionRoot = nil
	if u := UncoveredFiles(m, append(files, FileImports{Path: "build.gradle.kts"})); !reflect.DeepEqual(u, []string{"build.gradle.kts"}) {
		t.Fatalf("Abdeckung: einmal erwartet, got %v", u)
	}
}

// TestBuildEdges_IgnoreSymbolsAndDedupe — markers.ignore_symbols drops an edge
// like an import; byte-identical findings of one line stand once.
func TestBuildEdges_IgnoreSymbolsAndDedupe(t *testing.T) {
	m := buildModel(t, nil)
	scan := BuildScan{Modules: buildModules(), Files: []BuildFile{{Path: "domain/build.gradle.kts", Edges: []BuildEdge{
		{Line: 2, Project: ":adapters:persistence"}, {Line: 2, Project: ":adapters:persistence"},
	}}}}
	if got, _ := evalBuild(t, m, scan); len(got) != 1 {
		t.Fatalf("Entdopplung: ein Befund erwartet, got %v", got)
	}
	m.IgnoreSymbols = []string{":adapters:persistence"}
	if got, _ := evalBuild(t, m, scan); len(got) != 0 {
		t.Fatalf("ignore_symbols: kein Befund erwartet, got %v", got)
	}
}

// TestBuildEdges_NoBlock — without build_edges nothing is converted.
func TestBuildEdges_NoBlock(t *testing.T) {
	files, notes := BuildImports(Model{}, BuildScan{Files: []BuildFile{{Path: "a/build.gradle.kts"}}})
	if files != nil || notes != nil {
		t.Fatalf("ohne Block: nichts erwartet, got %v / %v", files, notes)
	}
}

// TestNewBuildEdges_FailClosed — every load-time exit-2 case of SPEC-CONF-001.
func TestNewBuildEdges_FailClosed(t *testing.T) {
	cases := []struct {
		name    string
		dialect string
		files   []string
		mods    map[string]string
		ignore  []string
		want    string
	}{
		{"dialect fehlt", "", []string{"a"}, nil, nil, "dialect fehlt"},
		{"dialect unbekannt", "gradle-groovy", []string{"a"}, nil, nil, "unbekannter dialect"},
		{"files leer", BuildDialectGradleKotlin, nil, nil, nil, "files fehlt"},
		{"glob leer", BuildDialectGradleKotlin, []string{""}, nil, nil, "leerer files-Eintrag"},
		{"glob hinaus", BuildDialectGradleKotlin, []string{"../x"}, nil, nil, "aus der Scan-Wurzel"},
		{"glob absolut", BuildDialectGradleKotlin, []string{"/x"}, nil, nil, "aus der Scan-Wurzel"},
		{"modules ohne :", BuildDialectGradleKotlin, []string{"a"}, map[string]string{"app": "a"}, nil, "kein Projektpfad"},
		{"modules nur :", BuildDialectGradleKotlin, []string{"a"}, map[string]string{":": "a"}, nil, "kein Projektpfad"},
		{"modules leer", BuildDialectGradleKotlin, []string{"a"}, map[string]string{":a": ""}, nil, "leerer modules-Verzeichnis-Eintrag"},
		{"modules hinaus", BuildDialectGradleKotlin, []string{"a"}, map[string]string{":a": "../b"}, nil, "aus der Scan-Wurzel"},
		{"ignore leer", BuildDialectGradleKotlin, []string{"a"}, nil, []string{" "}, "ignore_configurations"},
		{"ignore Muster", BuildDialectGradleKotlin, []string{"a"}, nil, []string{"test["}, "kein gültiges Muster"},
	}
	for _, c := range cases {
		if _, err := NewBuildEdges(c.dialect, c.files, c.mods, c.ignore); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Fehler mit %q erwartet, got %v", c.name, c.want, err)
		}
	}
	b, err := NewBuildEdges(BuildDialectGradleKotlin, []string{"./a/**"}, map[string]string{":a": "./x/y/"}, []string{"kover"})
	if err != nil || b.Files[0] != "a/**" || b.Modules[":a"] != "x/y" {
		t.Fatalf("gültiger Block: got %+v, %v", b, err)
	}
}

// TestBuildEdges_NotesSortedAndDeduped — the build notice is sorted by (path,
// line, form) across files, and byte-identical notes stand once (SPEC-CLI-001).
func TestBuildEdges_NotesSortedAndDeduped(t *testing.T) {
	m := buildModel(t, nil)
	_, notes := BuildImports(m, BuildScan{Modules: buildModules(), Files: []BuildFile{
		{Path: "z/build.gradle.kts", Notes: []Limit{{Line: 1, Form: BuildFormOther}}},
		{Path: "a/build.gradle.kts", Notes: []Limit{{Line: 9, Form: BuildFormOther}, {Line: 2, Form: BuildFormOther}, {Line: 2, Form: BuildFormCatalog}, {Line: 2, Form: BuildFormOther}}},
	}})
	want := []LimitNote{ // "Versionskatalog …" sorts before "nicht erkannte Form" (byte order)
		{Path: "a/build.gradle.kts", Line: 2, Form: BuildFormCatalog},
		{Path: "a/build.gradle.kts", Line: 2, Form: BuildFormOther},
		{Path: "a/build.gradle.kts", Line: 9, Form: BuildFormOther},
		{Path: "z/build.gradle.kts", Line: 1, Form: BuildFormOther},
	}
	if !reflect.DeepEqual(notes, want) {
		t.Fatalf("got %v, want %v", notes, want)
	}
}
