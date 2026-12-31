package cli_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/pt9912/a-check/internal/cli"
)

type junitDoc struct {
	Name     string `xml:"name,attr"`
	Tests    int    `xml:"tests,attr"`
	Failures int    `xml:"failures,attr"`
	Suites   []struct {
		Name     string `xml:"name,attr"`
		Tests    int    `xml:"tests,attr"`
		Failures int    `xml:"failures,attr"`
		Cases    []struct {
			Class     string  `xml:"classname,attr"`
			Name      string  `xml:"name,attr"`
			File      string  `xml:"file,attr"`
			SystemOut *string `xml:"system-out"`
			Failure   *struct {
				Type    string `xml:"type,attr"`
				Message string `xml:"message,attr"`
				Text    string `xml:",chardata"`
			} `xml:"failure"`
		} `xml:"testcase"`
	} `xml:"testsuite"`
}

type jsonDoc struct {
	Schema   string           `yaml:"schema"`
	ExitCode int              `yaml:"exit_code"`
	Scanned  map[string]int   `yaml:"scanned"`
	Findings []map[string]any `yaml:"findings"`
	Notices  []map[string]any `yaml:"notices"`
	Summary  struct {
		Total int              `yaml:"total"`
		Rules []map[string]any `yaml:"rules"`
	} `yaml:"summary"`
}

// readJSON reads the document with the YAML reader: JSON is a subset of YAML,
// and the reader shares no code with the encoder under test.
func readJSON(t *testing.T, s string) jsonDoc {
	t.Helper()
	var d jsonDoc
	if err := yaml.Unmarshal([]byte(s), &d); err != nil {
		t.Fatalf("kein gültiges Dokument: %v\n%s", err, s)
	}
	return d
}

func readJUnit(t *testing.T, s string) junitDoc {
	t.Helper()
	var d junitDoc
	if err := xml.Unmarshal([]byte(s), &d); err != nil {
		t.Fatalf("nicht wohlgeformt: %v\n%s", err, s)
	}
	if len(d.Suites) != 1 || d.Name != "a-check" || d.Suites[0].Name != "a-check" ||
		d.Tests != d.Suites[0].Tests || d.Failures != d.Suites[0].Failures || d.Tests != len(d.Suites[0].Cases) {
		t.Fatalf("Kopf passt nicht zum Inhalt: %+v", d)
	}
	return d
}

// runForm runs one form twice: the output is byte-identical (AC-QA-01) and
// stderr stays empty.
func runForm(t *testing.T, form, cfgText string, files map[string]string) (int, string) {
	t.Helper()
	code, out, errs := runCycles(t, cfgText, files, "--format", form)
	code2, out2, _ := runCycles(t, cfgText, files, "--format="+form)
	if errs != "" || code != code2 || out != out2 {
		t.Fatalf("%s: stderr %q, zwei Läufe gleich: %v", form, errs, out == out2)
	}
	return code, out
}

// TestFormat_JSONDocument — the exact document: key order, indent, every key
// present, the message without the suffix (row 23).
func TestFormat_JSONDocument(t *testing.T) {
	code, out := runForm(t, "json", idCfg+"rule_ids:\n  - {from: app, to: adapter, id: R-01}\n", map[string]string{appLeak: goFile("x/persistence")})
	want := `{
  "schema": "a-check-report/1",
  "exit_code": 1,
  "scanned": {
    "files": 1,
    "layers": 6,
    "imports": 1,
    "resolved_imports": 1,
    "build_files": 0,
    "build_dependencies": 0,
    "resolved_build_dependencies": 0
  },
  "summary": {
    "total": 1,
    "rules": [
      {
        "rule": "app-impurity",
        "count": 1
      }
    ]
  },
  "findings": [
    {
      "rule": "app-impurity",
      "id": "R-01",
      "file": "app/leak.go",
      "line": 3,
      "source_layer": "app",
      "target_layer": "persistence",
      "symbol": "x/persistence",
      "pattern": "",
      "match": "",
      "message": "Application importiert x/persistence"
    }
  ],
  "notices": []
}
`
	if code != 1 || out != want {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// TestFormat_JUnitDocument — the exact document (row 23): the suffix stands in
// the case name and in the content, not in the attribute message.
func TestFormat_JUnitDocument(t *testing.T) {
	code, out := runForm(t, "junit", idCfg+"rule_ids:\n  - {from: app, to: adapter, id: R-01}\n",
		map[string]string{appLeak: goFile("x/persistence"), "loose.go": "package p\n"})
	want := `<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="a-check" tests="2" failures="1">
  <testsuite name="a-check" tests="2" failures="1">
    <testcase classname="a-check" name="Scan">
      <system-out>{"scanned":{"files":2,"layers":6,"imports":1,"resolved_imports":1,"build_files":0,"build_dependencies":0,"resolved_build_dependencies":0}}
{"kind":"coverage","file":"loose.go"}
</system-out>
    </testcase>
    <testcase classname="a-check.app-impurity" name="app/leak.go:3: Application importiert x/persistence [id=R-01 quelle=app ziel=persistence]" file="app/leak.go">
      <failure type="app-impurity" message="Application importiert x/persistence">app/leak.go:3: app-impurity: Application importiert x/persistence [id=R-01 quelle=app ziel=persistence]</failure>
    </testcase>
  </testsuite>
</testsuites>
`
	if code != 1 || out != want {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// TestFormat_SameLine — row 13: two patterns on one line are two cases with
// different names.
func TestFormat_SameLine(t *testing.T) {
	cfgText := idCfg + "constructs:\n  - {pattern: \"dan.er\", adapter: persistence, match: regex}\n  - {pattern: danger, adapter: persistence}\n"
	code, out := runForm(t, "junit", cfgText, map[string]string{"app/a.go": "package p\n\nvar danger = 1\n"})
	d := readJUnit(t, out)
	if code != 1 || d.Failures != 2 || d.Tests != 3 || d.Suites[0].Cases[1].Name == d.Suites[0].Cases[2].Name {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// TestFormat_ForeignText — rows 14 and 27: markup, quotes, a control character,
// a backslash and a byte that is no UTF-8 keep both documents readable — in the
// hit, in the path of a finding and in the path of a notice.
func TestFormat_ForeignText(t *testing.T) {
	cfgText := idCfg + "constructs:\n  - {pattern: \"BEGIN.*END\", adapter: persistence, match: regex}\n"
	file := "app/a&<b\"\r\nc.go"
	tree := map[string]string{file: "package p\n\nvar x = `BEGIN<&>\"'\\\t\x1b\xffEND`\n", "c&d<e.go": "package p\n"}

	_, out := runForm(t, "json", cfgText, tree)
	if !strings.Contains(out, `"match": "BEGIN<&>\"'\\\t\u001b`) {
		t.Errorf("Treffer nicht roh maskiert:\n%s", out)
	}
	got := readJSON(t, out).Findings[0]
	if got["match"] != "BEGIN<&>\"'\\\t\x1b\uFFFDEND" || got["pattern"] != "BEGIN.*END" || got["file"] != file {
		t.Errorf("match %q, pattern %q, file %q", got["match"], got["pattern"], got["file"])
	}

	_, out = runForm(t, "junit", cfgText, tree)
	cases := readJUnit(t, out).Suites[0].Cases
	f := cases[1]
	want := "Konstrukt BEGIN.*END außerhalb persistence, Treffer: BEGIN<&>\"'\\\\\t\uFFFD\uFFFDEND"
	if f.Failure == nil || f.Failure.Message != want || f.Failure.Text != file+":3: construct-leak: "+want || f.Name != file+":3: "+want || f.File != file {
		t.Errorf("got  %+v\nwant %q", f, want)
	}
	if !strings.HasSuffix(*cases[0].SystemOut, "{\"kind\":\"coverage\",\"file\":\"c&d<e.go\"}\n") {
		t.Errorf("system-out %q", *cases[0].SystemOut)
	}
	for _, attr := range []string{`file="app/a&amp;&lt;b&#34;&#xD;&#xA;c.go"`, "\\&#x9;"} {
		if !strings.Contains(out, attr) {
			t.Errorf("%s fehlt:\n%s", attr, out)
		}
	}
}

// TestFormat_Clean — row 15: no finding, twelve files without a layer, all
// twelve listed; the text form caps at ten.
func TestFormat_Clean(t *testing.T) {
	tree := map[string]string{}
	for i := range 12 {
		tree[fmt.Sprintf("loose/f%02d.go", i)] = "package p\n"
	}
	code, out := runForm(t, "json", idCfg, tree)
	d := readJSON(t, out)
	if code != 0 || d.ExitCode != 0 || !strings.Contains(out, "\"findings\": []") || !strings.Contains(out, "\"rules\": []") || len(d.Notices) != 12 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	for i, n := range d.Notices {
		if want := map[string]any{"kind": "coverage", "file": fmt.Sprintf("loose/f%02d.go", i)}; !reflect.DeepEqual(n, want) {
			t.Errorf("%d: %v", i, n)
		}
	}
	code, out = runForm(t, "junit", idCfg, tree)
	j := readJUnit(t, out)
	if code != 0 || j.Tests != 1 || j.Failures != 0 || strings.Contains(out, "<failure") || strings.Count(*j.Suites[0].Cases[0].SystemOut, "\n") != 13 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if _, _, errs := runCycles(t, idCfg, tree); !strings.Contains(errs, "… und 2 weitere") {
		t.Errorf("Klartext kürzt weiter: %s", errs)
	}
}

// TestFormat_UsageErrors — rows 16 and 26: exit 2, a message on stderr, nothing
// on stdout.
func TestFormat_UsageErrors(t *testing.T) {
	dir := writeRepo(t, map[string]string{".a-check.yml": idCfg, appLeak: goFile("x/persistence")})
	bad := writeRepo(t, map[string]string{".a-check.yml": "kein: schema\n"})
	for _, args := range [][]string{
		{dir, "--format", "json"}, {dir, "-format=json"}, {dir, "--format=json"}, {dir, "-format", "json"},
		{dir, "x", "--format=text"}, {"--print-config", dir, "--format", "json"},
		{"--format", "xml", dir}, {"--format", "", dir}, {"--format", "JSON", dir}, {"--format"},
		{"--format", "text", "--print-mk"}, {"--format", "json", "--print-config"}, {"--print-graph", "--format", "json", dir},
		{"--format", "json", "--version"}, {"--format", "text", "--version"},
		{"--format", "json", bad}, {"--format", "junit", bad},
	} {
		var out, errb bytes.Buffer
		if code := cli.Run(args, &out, &errb); code != 2 || out.Len() != 0 || errb.Len() == 0 {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errb.String())
		}
	}
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		return cli.Run(args, &out, &errb), out.String(), errb.String()
	}
	if code, out, errs := run("--format", "xml", "--help"); code != 0 || out != "" || !strings.Contains(errs, "Aufruf:") {
		t.Errorf("--help geht vor: exit %d %q", code, errs)
	}
	wantCode, wantOut, wantErr := run(dir)
	for _, args := range [][]string{{"--format", "text", dir}, {"--format", "json", "--format", "text", dir}, {"--format", "xml", "--format", "text", dir}, {"--print-mk=false", "--format", "text", dir}} {
		if code, out, errs := run(args...); code != wantCode || out != wantOut || errs != wantErr {
			t.Errorf("%v: Klartext erwartet, exit %d %q %q", args, code, out, errs)
		}
	}
	if code, out, _ := run(dir, "--bogus"); code != wantCode || out != wantOut {
		t.Errorf("ein anderer Schalter hinter dem Pfad bleibt, wie er war: exit %d %q", code, out)
	}
}

// TestFormat_FormsAgree — over the tree with all rules, the three forms carry
// the same findings in the same order, and the summary counts them.
func TestFormat_FormsAgree(t *testing.T) {
	tree := filepath.Join("testdata", "v0.27.0", "regeln", "tree")
	run := func(form string) string {
		var out, errb bytes.Buffer
		if code := cli.Run([]string{"--format", form, tree}, &out, &errb); code != 1 {
			t.Fatalf("%s: exit %d %s", form, code, errb.String())
		}
		return out.String()
	}
	lines := strings.Split(strings.TrimSuffix(run("text"), "\n"), "\n")
	j, x := readJSON(t, run("json")), readJUnit(t, run("junit"))
	if len(j.Findings) != len(lines) || x.Failures != len(lines) || j.Summary.Total != len(lines) {
		t.Fatalf("Klartext %d, JSON %d, JUnit %d", len(lines), len(j.Findings), x.Failures)
	}
	counts := map[any]int{}
	for i, l := range lines {
		f, c := j.Findings[i], x.Suites[0].Cases[i+1]
		counts[f["rule"]]++
		if got := fmt.Sprintf("%v:%v: %v: %v", f["file"], f["line"], f["rule"], f["message"]); got != l || c.Failure.Text != l {
			t.Errorf("%d:\ntext  %s\njson  %s\njunit %s", i, l, got, c.Failure.Text)
		}
		if c.Class != "a-check."+c.Failure.Type || c.File != f["file"] || c.Failure.Type != f["rule"] {
			t.Errorf("%d: %+v", i, c)
		}
	}
	last := ""
	for _, r := range j.Summary.Rules {
		name := fmt.Sprint(r["rule"])
		if r["count"] != counts[name] || name <= last {
			t.Errorf("summary %v, gezählt %d, davor %q", r, counts[name], last)
		}
		last = name
	}
	if len(j.Summary.Rules) != 19 {
		t.Errorf("19 Regeln erwartet, %d", len(j.Summary.Rules))
	}
}

// TestFormat_Notices — row 28: the seven notices of the text form with exactly
// their fields, in its order; the Scan case carries the same objects. The two
// acknowledgement kinds are in TestFormat_PortScopeAcks.
func TestFormat_Notices(t *testing.T) {
	tree := filepath.Join("testdata", "v0.27.0", "hinweise", "tree")
	var out, errb bytes.Buffer
	cli.Run([]string{"--format", "json", tree}, &out, &errb)
	want := []map[string]any{
		{"kind": "coverage", "file": "loose/A.kt"},
		{"kind": "heuristic-limit", "file": "web/page.ts", "line": 1, "form": `relativer Pfad, den der Auflösungs-Modus "path" nicht auflöst`},
		{"kind": "text-model", "file": "web/Page.kt", "line": 5, "form": "Schnittstelle mehrdeutig (dev.example.Clock)"},
		{"kind": "strings", "file": "web/page.ts", "line": 2, "form": "Zeichenketten in typescript nicht erkannt"},
		{"kind": "build", "file": "web/build.gradle.kts", "line": 2, "form": "Versionskatalog (libs.…)"},
		{"kind": "resolution", "layer": "domain", "files": 1, "symbols": 1},
		{"kind": "resolution", "layer": "web", "files": 2, "symbols": 2},
		{"kind": "port-scope", "glob": "app/orders/ports/inbound/**", "scope": "app/orders/ports", "cause": "direction", "layers": []any{"ports"}},
	}
	if got := readJSON(t, out.String()).Notices; !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	out.Reset()
	cli.Run([]string{"--format", "junit", tree}, &out, &errb)
	var got []map[string]any
	for i, l := range strings.Split(strings.TrimSpace(*readJUnit(t, out.String()).Suites[0].Cases[0].SystemOut), "\n") {
		var n map[string]any
		if err := yaml.Unmarshal([]byte(l), &n); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if n["scanned"] == nil {
				t.Errorf("erste Zeile ist die Prüfmenge: %s", l)
			}
			continue
		}
		got = append(got, n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("system-out %v", got)
	}
}

// TestFormat_Uncapped — each notice the text form caps at ten is complete in the
// document: twelve entries per kind.
func TestFormat_Uncapped(t *testing.T) {
	const n = 12
	tree := map[string]string{"domain/Order.kt": "package dev.example\n\ninterface Clock\n", "app/orders/Clock.kt": "package dev.example\n\ninterface Clock\n"}
	globs := make([]string, n)
	for i := range n {
		globs[i] = fmt.Sprintf(`"app/orders/s%02d/ports/inbound/**"`, i)
		tree[fmt.Sprintf("loose/f%02d.kt", i)] = "package dev.example\n"
		tree[fmt.Sprintf("web/p%02d.kt", i)] = "package dev.example\n\nclass Page : Clock\n"
		tree[fmt.Sprintf("web/p%02d.ts", i)] = "import { a } from \"./a\";\nconst s = \"danger\";\n"
		tree[fmt.Sprintf("web/m%02d/build.gradle.kts", i)] = "dependencies {\n    implementation(libs.sql)\n}\n"
	}
	cfgText := `version: 1
languages:
  kotlin: ["**/*.kt"]
  typescript: ["**/*.ts"]
layers:
  domain: {globs: ["domain/**"], role: domain}
  ports:  {globs: [` + strings.Join(globs, ", ") + `], role: port}
  app:    {globs: ["app/orders/**"], role: app}
  web:    {globs: ["web/**"], role: adapter}
edges:
  - {from: app, to: domain}
constructs:
  - {pattern: "danger", adapter: adapters/db, strings: ignore}
implements:
  - {iface_layer: app, impl_layer: adapter}
build_edges:
  dialect: gradle-kotlin
  files: ["web/*/build.gradle.kts"]
`
	_, out := runForm(t, "json", cfgText, tree)
	got := map[any]int{}
	for _, e := range readJSON(t, out).Notices {
		got[e["kind"]]++
	}
	for _, kind := range []string{"coverage", "heuristic-limit", "text-model", "strings", "build", "port-scope"} {
		if got[kind] != n {
			t.Errorf("%s: %d Einträge, want %d", kind, got[kind], n)
		}
	}
	if _, _, errs := runCycles(t, cfgText, tree); strings.Count(errs, "… und 2 weitere") != 6 {
		t.Errorf("der Klartext kürzt alle sechs:\n%s", errs)
	}
}

// TestFormat_PortScopeAcks — the three port-scope kinds: an acknowledged layer
// with a reason on one line, an open glob of the other cause, an
// acknowledgement without an occasion.
func TestFormat_PortScopeAcks(t *testing.T) {
	cfgText := `version: 1
languages:
  go: ["**/*.go"]
layers:
  ports:
    globs: ["app/a/ports/inbound/**", "app/b/ports/inbound/**"]
    role: port
    acknowledge:
      port-scope: |
        zwei
        Zeilen
  open:  {globs: ["app/a/ports/other/**"], role: port}
  clean: {globs: ["ports/**"], role: port, acknowledge: {port-scope: "ohne\nAnlass"}}
  app:   {globs: ["app/a/**", "app/b/**"], role: app}
edges:
  - {from: app, to: ports}
`
	_, out := runForm(t, "json", cfgText, map[string]string{"app/a/x.go": "package p\n"})
	want := []map[string]any{
		{"kind": "port-scope-ack", "layer": "ports", "reason": "zwei Zeilen", "globs": []any{"app/a/ports/inbound/**", "app/b/ports/inbound/**"}, "causes": []any{"direction"}},
		{"kind": "port-scope", "glob": "app/a/ports/other/**", "scope": "app/a/ports", "cause": "coarse-app", "layers": []any{"open"}},
		{"kind": "port-scope-ack-unused", "layer": "clean", "reason": "ohne Anlass"},
	}
	if got := readJSON(t, out).Notices; !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

// TestFormat_NoticeConditions — a notice the text form does not show is absent:
// coverage with coverage: fail (the files are findings), resolution as soon as
// one symbol of the scan resolves.
func TestFormat_NoticeConditions(t *testing.T) {
	tree := map[string]string{"loose.go": "package p\n", appLeak: goFile("x/persistence"), "rules/r.go": goFile("os")}
	_, out := runForm(t, "json", idCfg+"coverage: fail\n", tree)
	d := readJSON(t, out)
	if len(d.Notices) != 0 || len(d.Findings) != 2 || d.Findings[1]["rule"] != "layer-unassigned" {
		t.Fatalf("%s", out)
	}
}

// TestFormat_Scanned — row 29 with the conditions of the count: files outside
// every layer and in composition_root do not count, an ignored symbol neither;
// a project edge without a module is a notice and no dependency; a module
// outside every layer is a dependency that does not resolve.
func TestFormat_Scanned(t *testing.T) {
	cfgText := `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  app:         {globs: ["app/**"], role: app}
  web:         {globs: ["web/**"], role: adapter}
  persistence: {globs: ["persistence/**"], role: adapter}
edges:
  - {from: persistence, to: app}
composition_root: ["app/main/**", "app/root/**"]
markers:
  ignore_symbols: ["ignoriert"]
resolution:
  kotlin: {mode: fixed-root, package_base: persistence, roots: ["persistence", "web"]}
build_edges:
  dialect: gradle-kotlin
  files: ["**/build.gradle.kts"]
`
	gradle := "dependencies {\n    implementation(project(\":web\"))\n    implementation(project(\":nix\"))\n    implementation(project(\":tools\"))\n    implementation(\"org.example:lib:1.0\")\n}\n"
	kt := "package p\n\nimport persistence.Repo\nimport java.util.UUID\nimport ignoriert.X\n"
	_, out := runForm(t, "json", cfgText, map[string]string{
		"app/build.gradle.kts": gradle, "app/A.kt": kt, "app/main/M.kt": kt, "loose/L.kt": kt,
		"app/root/build.gradle.kts": gradle, "loose/build.gradle.kts": gradle,
		"web/build.gradle.kts": "plugins {}\n", "tools/build.gradle.kts": "plugins {}\n", "persistence/Repo.kt": "package persistence\n",
	})
	d := readJSON(t, out)
	want := map[string]int{"files": 4, "layers": 3, "imports": 2, "resolved_imports": 1,
		"build_files": 5, "build_dependencies": 3, "resolved_build_dependencies": 1}
	if !reflect.DeepEqual(d.Scanned, want) {
		t.Errorf("got  %v\nwant %v", d.Scanned, want)
	}
	var build []any
	for _, n := range d.Notices {
		if n["kind"] == "build" {
			build = append(build, n["file"])
		}
	}
	if !reflect.DeepEqual(build, []any{"app/build.gradle.kts", "loose/build.gradle.kts"}) {
		t.Errorf("Hinweise build: %v", build)
	}
}
