package cli_test

import (
	"strings"
	"testing"
)

// TestConstructText_Issue22 — AC-FA-RULE-011 Happy (Treffer-Text) and Boundary:
// the regex entry names the first match, a substring entry keeps its message.
func TestConstructText_Issue22(t *testing.T) {
	tree := map[string]string{
		"domain/src/main/kotlin/dev/example/domain/Row.kt": "package dev.example.domain\n\n\nfun read(rs: java.sql.ResultSet) = rs\nval x: java.sql.Connection? = null; val y: java.sql.Driver? = null\n",
	}
	regexCfg := strings.Replace(strCfg, "%s", "", 1)
	code, out, errs := runCycles(t, regexCfg, tree)
	want := "domain/src/main/kotlin/dev/example/domain/Row.kt:4: construct-leak: Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.ResultSet\n" +
		"domain/src/main/kotlin/dev/example/domain/Row.kt:5: construct-leak: Konstrukt java\\.sql\\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.Connection\n"
	if code != 1 || out != want {
		t.Fatalf("Regex: exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
	subCfg := strings.Replace(regexCfg, "'java\\.sql\\.[A-Za-z]+', match: regex", "'java.sql.'", 1)
	code, out, _ = runCycles(t, subCfg, tree)
	wantSub := "domain/src/main/kotlin/dev/example/domain/Row.kt:4: construct-leak: Konstrukt java.sql. außerhalb persistence\n" +
		"domain/src/main/kotlin/dev/example/domain/Row.kt:5: construct-leak: Konstrukt java.sql. außerhalb persistence\n"
	if code != 1 || out != wantSub {
		t.Fatalf("Substring byte-gleich erwartet: exit %d\nout %q\nwant %q", code, out, wantSub)
	}
}
