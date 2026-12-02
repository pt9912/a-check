package cli_test

import (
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
	javaLine := "domain/src/main/java/dev/example/domain/Text.java:3: construct-leak: Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence\n"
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
