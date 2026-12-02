package cli_test

import (
	"fmt"
	"strings"
	"testing"
)

// strCfg is the issue-#23 tree with a Java file beside it: one constructs entry
// for java.sql outside persistence.
const strCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
  java: ["**/*.java"]
layers:
  domain:      ["domain/**"]
  persistence: ["adapters/persistence/**"]
edges:
  - {from: persistence, to: domain}
constructs:
  - {pattern: 'java\.sql\.[A-Za-z]+', match: regex, adapter: persistence%s}
`

func strTree() map[string]string {
	return map[string]string{
		"domain/src/main/kotlin/dev/example/domain/Hinweis.kt": "package dev.example.domain\n\n" +
			"// java.sql.Connection im Kommentar\nval text = \"Bitte nicht java.sql.Connection verwenden\"\n",
		"domain/src/main/java/dev/example/domain/Text.java": "package dev.example.domain;\n\nclass Text { String s = \"java.sql.Connection\"; }\n",
	}
}

// TestStrings_Issue23 — AC-FA-RULE-011 Happy (strings: ignore) and Boundary
// (nicht erkannt, ohne Schalter): the Kotlin string is gone, the Java string
// stays a finding and is named in the notice; without the key both report and
// no notice appears.
func TestStrings_Issue23(t *testing.T) {
	cfg := strings.Replace(strCfg, "%s", ", strings: ignore", 1)
	code, out, errs := runCycles(t, cfg, strTree())
	javaLine := "domain/src/main/java/dev/example/domain/Text.java:3: construct-leak: Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.Connection\n"
	if code != 1 || out != javaLine {
		t.Fatalf("ignore: exit %d\nout %q\nerr %q", code, out, errs)
	}
	notice := "Hinweis: 1 Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:\n" +
		"  domain/src/main/java/dev/example/domain/Text.java:3: Zeichenketten in java nicht erkannt\n" +
		"  Abhilfe: strings: ignore blendet nur Zeichenketten in zerlegbaren Kotlin- und Go-Dateien aus.\n"
	if !strings.Contains(errs, notice) {
		t.Fatalf("Hinweis fehlt:\n%s", errs)
	}
	code, out, errs = runCycles(t, strings.Replace(strCfg, "%s", "", 1), strTree())
	if code != 1 || strings.Count(out, "construct-leak") != 2 || strings.Contains(errs, "strings: ignore") {
		t.Fatalf("ohne Schalter: exit %d\nout %q\nerr %q", code, out, errs)
	}
}

// TestStrings_NoticeCapAndOrder — SPEC-CLI-001 (Hinweis zu strings: ignore):
// <n> counts every place before the cap, ten are listed, the rest is counted,
// and the notice stands after the text-model notice and before the build notice.
func TestStrings_NoticeCapAndOrder(t *testing.T) {
	var body strings.Builder
	body.WriteString("package dev.example.domain\n\n")
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&body, "val a%d: java.sql.Connection? = null\n", i)
	}
	body.WriteString("val s = \"offen\n")
	tree := buildTree("dependencies {\n    implementation(libs.postgresql)\n}\n")
	tree["domain/src/main/kotlin/dev/example/domain/Open.kt"] = body.String()
	cfg := buildCfg + "qualified_names: [kotlin]\nresolution:\n  kotlin: {mode: fixed-root, package_base: dev.example, roots: [\"domain/src/main/kotlin/dev/example\"]}\n" +
		"constructs:\n  - {pattern: 'java\\.sql\\.', match: regex, adapter: persistence, strings: ignore}\n"
	_, _, errs := runBuild(t, cfg, tree)
	head := "Hinweis: 12 Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:\n" +
		"  domain/src/main/kotlin/dev/example/domain/Open.kt:3: Datei für Zeichenketten nicht lesbar\n"
	text := strings.Index(errs, "Hinweis: 1 Stelle(n) des Kotlin-Textmodells")
	str := strings.Index(errs, head)
	build := strings.Index(errs, "Hinweis: 1 Build-Abhängigkeit(en)")
	if text < 0 || str < 0 || build < 0 || text > str || str > build {
		t.Fatalf("Reihenfolge Textmodell < strings < Build erwartet:\n%s", errs)
	}
	part := errs[str:build]
	if strings.Count(part, ": Datei für Zeichenketten nicht lesbar\n") != 10 || !strings.Contains(part, "  … und 2 weitere\n") ||
		!strings.Contains(part, "Open.kt:12: ") || strings.Contains(part, "Open.kt:13: ") {
		t.Fatalf("zehn Zeilen, Restzahl 2 erwartet:\n%s", part)
	}
}
