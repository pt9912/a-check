package cli_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// buildCfg is the issue-#15 tree in Kotlin: four Gradle modules as layers,
// fixed-root resolution per module, the five allowed edges, and build_edges.
const buildCfgHead = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain:      {globs: ["domain/**"], role: domain}
  ports:       {globs: ["ports/**"], role: port}
  app:         {globs: ["app/**"], role: app}
  persistence: {globs: ["adapters/persistence/**"], role: adapter}
edges:
  - {from: ports, to: domain}
  - {from: app, to: domain}
  - {from: app, to: ports}
  - {from: persistence, to: ports}
  - {from: persistence, to: domain}
`

const buildCfg = buildCfgHead + `build_edges:
  dialect: gradle-kotlin
  files: ["**/build.gradle.kts"]
`

func buildTree(domainGradle string) map[string]string {
	return map[string]string{
		"settings.gradle.kts":                    `include("domain", "ports", "app", "adapters:persistence")` + "\n",
		"domain/build.gradle.kts":                domainGradle,
		"ports/build.gradle.kts":                 "dependencies { implementation(project(\":domain\")) }\n",
		"app/build.gradle.kts":                   "dependencies {\n    implementation(project(\":domain\"))\n    implementation(project(\":ports\"))\n}\n",
		"adapters/persistence/build.gradle.kts":  "dependencies {\n    implementation(project(\":ports\"))\n    implementation(project(\":domain\"))\n}\n",
		"domain/src/main/kotlin/dev/example/domain/Order.kt": "package dev.example.domain\n\nclass Order\n",
		"adapters/persistence/src/main/kotlin/dev/example/adapters/persistence/JdbcOrderRepository.kt": "package dev.example.adapters.persistence\n\nclass JdbcOrderRepository\n",
	}
}

func runBuild(t *testing.T, cfgText string, files map[string]string) (int, string, string) {
	t.Helper()
	files[".a-check.yml"] = cfgText
	dir := writeRepo(t, files)
	var out, errb bytes.Buffer
	code := cli.Run([]string{dir}, &out, &errb)
	return code, out.String(), errb.String()
}

// TestBuildEdges_Issue15 — the issue's change: one line in domain/build.gradle.kts,
// no import anywhere, and the gate breaks at that line (AC-FA-EXTRACT-002 Happy).
// Without the line it is green; without build_edges the same tree is green too.
func TestBuildEdges_Issue15(t *testing.T) {
	bad := "plugins { kotlin(\"jvm\") }\n\ndependencies {\n    implementation(project(\":adapters:persistence\"))\n}\n"
	code, out, errs := runBuild(t, buildCfg, buildTree(bad))
	want := "domain/build.gradle.kts:4: core-impurity: Kern importiert project(\":adapters:persistence\")\n"
	if code != 1 || out != want {
		t.Fatalf("Issue #15: exit %d, out %q (stderr %q), want exit 1 und %q", code, out, errs, want)
	}
	good := "plugins { kotlin(\"jvm\") }\n"
	if code, out, errs := runBuild(t, buildCfg, buildTree(good)); code != 0 || out != "" {
		t.Fatalf("ohne die Zeile: exit %d, out %q, stderr %q", code, out, errs)
	}
	if code, out, _ := runBuild(t, buildCfgHead, buildTree(bad)); code != 0 || out != "" {
		t.Fatalf("ohne build_edges: exit %d, out %q — die Build-Datei darf nicht wirken", code, out)
	}
}

// TestBuildEdges_NoticeAndRoot — the build notice (header, line, remedy with the
// plugin boundary) and the root build file: layer-less and judged until it
// stands in composition_root (ADR-0046 points 5/6).
func TestBuildEdges_NoticeAndRoot(t *testing.T) {
	tree := buildTree("dependencies {\n    implementation(libs.postgresql)\n}\n")
	tree["build.gradle.kts"] = "dependencies {\n    kover(project(\":domain\"))\n}\n"
	code, out, errs := runBuild(t, buildCfg, tree)
	if code != 1 || !strings.Contains(out, "build.gradle.kts:2: wrong-direction: (ohne Schicht) -> domain (project(\":domain\"))") {
		t.Fatalf("Wurzel schichtlos: exit %d, out %q", code, out)
	}
	for _, w := range []string{
		"Hinweis: 1 gescannte Datei(en) liegen in keiner Schicht",
		"  build.gradle.kts\n",
		"Hinweis: 1 Build-Abhängigkeit(en) bleiben unbeurteilt:\n  domain/build.gradle.kts:2: Versionskatalog (libs.…)\n",
		"sieht a-check nicht.",
	} {
		if !strings.Contains(errs, w) {
			t.Fatalf("stderr fehlt %q:\n%s", w, errs)
		}
	}
	code, out, errs = runBuild(t, buildCfg+"composition_root: [\"build.gradle.kts\"]\n", tree)
	if code != 0 || out != "" || strings.Contains(errs, "in keiner Schicht") {
		t.Fatalf("Wurzel in composition_root: exit %d, out %q, stderr %q", code, out, errs)
	}
}

// TestBuildEdges_NoticeCap — more than ten notes are capped with the remainder
// named; the first lines are the lowest line numbers.
func TestBuildEdges_NoticeCap(t *testing.T) {
	var b strings.Builder
	b.WriteString("dependencies {\n")
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&b, "    implementation(libs.l%d)\n", i)
	}
	b.WriteString("}\n")
	_, _, errs := runBuild(t, buildCfg, buildTree(b.String()))
	if !strings.Contains(errs, "Hinweis: 12 Build-Abhängigkeit(en)") || !strings.Contains(errs, "  … und 2 weitere\n") ||
		!strings.Contains(errs, "domain/build.gradle.kts:2: ") || strings.Contains(errs, "domain/build.gradle.kts:13: ") {
		t.Fatalf("Deckel: %s", errs)
	}
}

// TestBuildEdges_ConfigErrors — load- and scan-time exit 2.
func TestBuildEdges_ConfigErrors(t *testing.T) {
	for name, c := range map[string][2]string{
		"dialect":   {buildCfgHead + "build_edges: {dialect: maven, files: [\"**/pom.xml\"]}\n", "build_edges: unbekannter dialect"},
		"schlüssel": {buildCfgHead + "build_edges: {dialect: gradle-kotlin, files: [\"**/build.gradle.kts\"], extra: 1}\n", "field extra not found"},
		"modules":   {buildCfgHead + "build_edges: {dialect: gradle-kotlin, files: [\"**/build.gradle.kts\"], modules: {app: app}}\n", "kein Projektpfad"},
		"kein Glob": {buildCfgHead + "build_edges: {dialect: gradle-kotlin, files: [\"nirgends/build.gradle.kts\"]}\n", "trifft keine Datei"},
	} {
		code, out, errs := runBuild(t, c[0], buildTree("plugins { }\n"))
		if code != 2 || out != "" || !strings.Contains(errs, c[1]) {
			t.Errorf("%s: exit %d, out %q, stderr %q — erwartet Exit 2 mit %q", name, code, out, errs, c[1])
		}
	}
}

// TestBuildEdges_Deterministic — two runs, byte-identical output (AC-QA-01).
func TestBuildEdges_Deterministic(t *testing.T) {
	tree := buildTree("dependencies {\n    implementation(project(\":adapters:persistence\"))\n    implementation(libs.x)\n    api(project(\":app\"))\n}\n")
	_, o1, e1 := runBuild(t, buildCfg, tree)
	_, o2, e2 := runBuild(t, buildCfg, buildTree("dependencies {\n    implementation(project(\":adapters:persistence\"))\n    implementation(libs.x)\n    api(project(\":app\"))\n}\n"))
	if o1 != o2 || e1 != e2 {
		t.Fatalf("nicht deterministisch:\n%s\n%s", o1+e1, o2+e2)
	}
}
