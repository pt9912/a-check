package cli_test

import (
	"strings"
	"testing"
)

// qnCfg is the issue-#20 tree: a domain and a persistence adapter, Kotlin with
// fixed-root resolution.
const qnCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain:      {globs: ["domain/**"], role: domain}
  persistence: {globs: ["adapters/persistence/**"], role: adapter}
edges:
  - {from: persistence, to: domain}
tech:
  - {pattern: "java.sql", adapter: "adapters/persistence"}
resolution:
  kotlin: {mode: fixed-root, package_base: dev.example, roots: ["domain/src/main/kotlin/dev/example", "adapters/persistence/src/main/kotlin/dev/example"]}
`

func qnTree(fqn string) map[string]string {
	return map[string]string{
		"domain/src/main/kotlin/dev/example/domain/Fqn.kt": "package dev.example.domain\n\nclass Holder {\n" + fqn + "}\n",
		"adapters/persistence/src/main/kotlin/dev/example/adapters/persistence/JdbcOrderRepository.kt": "package dev.example.adapters.persistence\n\nclass JdbcOrderRepository\n",
	}
}

const issue20 = "    val repo: dev.example.adapters.persistence.JdbcOrderRepository? = null\n"

// TestQualifiedNames_Issue20 — AC-FA-EXTRACT-003 Happy: the written-out name is
// an edge like an import, the finding stands at its line; without the switch
// the output is the one of today (Boundary ohne Schalter).
func TestQualifiedNames_Issue20(t *testing.T) {
	code, out, _ := runCycles(t, qnCfg+"qualified_names: [kotlin]\n", qnTree(issue20))
	if code != 1 || !strings.Contains(out, "domain/src/main/kotlin/dev/example/domain/Fqn.kt:4: core-impurity:") ||
		!strings.Contains(out, "dev.example.adapters.persistence.JdbcOrderRepository") {
		t.Fatalf("Befund core-impurity an Zeile 4 erwartet, code %d:\n%s", code, out)
	}
	offCode, offOut, offErr := runCycles(t, qnCfg, qnTree(issue20))
	if offCode != 0 || offOut != "" || offErr != "gesamt: 0 Befund(e)\n" {
		t.Fatalf("ohne Schalter: grün ohne Hinweis erwartet, code %d out %q err %q", offCode, offOut, offErr)
	}
}

// TestQualifiedNames_TechAndNotice — a tech name in the domain is judged like
// the import of it (the domain's first hit is core-impurity); a
// name broken over lines is no finding but a line of the text-model notice.
func TestQualifiedNames_TechAndNotice(t *testing.T) {
	src := "    fun read(rs: java.sql.ResultSet) = 1\n    val x = dev.example.adapters.\n        persistence.JdbcOrderRepository()\n"
	code, out, errs := runCycles(t, qnCfg+"qualified_names: [kotlin]\n", qnTree(src))
	if code != 1 || strings.Count(out, "Fqn.kt:") != 1 || !strings.Contains(out, "Fqn.kt:4: core-impurity: Kern importiert java.sql.ResultSet") {
		t.Fatalf("genau ein Befund an Zeile 4 wie für den Import erwartet, code %d:\n%s", code, out)
	}
	want := "Hinweis: 1 Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:\n" +
		"  domain/src/main/kotlin/dev/example/domain/Fqn.kt:5: voll qualifizierter Name über Zeilenumbruch\n" +
		"  Abhilfe: Namen auf einer Zeile schreiben, Schnittstellen eindeutig benennen oder die Grenze bewusst hinnehmen.\n"
	if !strings.Contains(errs, want) {
		t.Fatalf("Hinweis fehlt:\n%s", errs)
	}
}

// TestQualifiedNames_ImportWins — imported and written out on another line: one
// finding, the import's (Risiko „Doppelte Kante").
func TestQualifiedNames_ImportWins(t *testing.T) {
	tree := qnTree(issue20)
	tree["domain/src/main/kotlin/dev/example/domain/Fqn.kt"] = "package dev.example.domain\n\nimport dev.example.adapters.persistence.JdbcOrderRepository\n\nclass Holder {\n" + issue20 + "}\n"
	_, out, _ := runCycles(t, qnCfg+"qualified_names: [kotlin]\n", tree)
	if strings.Count(out, "core-impurity") != 1 || !strings.Contains(out, "Fqn.kt:3: core-impurity:") {
		t.Fatalf("genau ein Befund am Import (Zeile 3) erwartet:\n%s", out)
	}
}

// TestQualifiedNames_NoticePlaceAndCap — the text-model notice stands after the
// limit notice and BEFORE the build notice, sorted by line and capped at ten
// with the rest count (SPEC-CLI-001).
func TestQualifiedNames_NoticePlaceAndCap(t *testing.T) {
	var body strings.Builder
	body.WriteString("package dev.example.domain\n\nclass Many {\n")
	for i := 0; i < 12; i++ {
		body.WriteString("    val v" + string(rune('a'+i)) + " = dev.example.adapters.\n        persistence.X()\n")
	}
	body.WriteString("}\n")
	tree := buildTree("dependencies {\n    implementation(libs.postgresql)\n}\n")
	tree["domain/src/main/kotlin/dev/example/domain/Many.kt"] = body.String()
	cfg := buildCfg + "qualified_names: [kotlin]\nresolution:\n  kotlin: {mode: fixed-root, package_base: dev.example, roots: [\"domain/src/main/kotlin/dev/example\"]}\n"
	_, _, errs := runBuild(t, cfg, tree)
	text := strings.Index(errs, "Hinweis: 12 Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:\n" +
		"  domain/src/main/kotlin/dev/example/domain/Many.kt:4: voll qualifizierter Name über Zeilenumbruch\n" +
		"  domain/src/main/kotlin/dev/example/domain/Many.kt:6: voll qualifizierter Name über Zeilenumbruch\n")
	build := strings.Index(errs, "Hinweis: 1 Build-Abhängigkeit(en)")
	if text < 0 || build < 0 || text > build || !strings.Contains(errs[text:build], "  … und 2 weitere\n") {
		t.Fatalf("Hinweis des Kotlin-Textmodells sortiert, gedeckelt und vor dem Build-Hinweis erwartet:\n%s", errs)
	}
}
