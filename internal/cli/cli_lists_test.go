package cli_test

import (
	"bytes"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// TestLayerLists_Issue16 — the issue's change forbidden_constructs: {app:
// ["java.sql."]} loads and reports forbidden-construct (it was exit 2), and an
// allowlist on the domain reports a foreign import (AC-FA-RULE-014 Happy).
func TestLayerLists_Issue16(t *testing.T) {
	cfgText := `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain: {globs: ["domain/**"], role: domain}
  app:    {globs: ["app/**"], role: app}
edges:
  - {from: app, to: domain}
forbidden_constructs:
  app: ["java.sql."]
allowed_imports:
  domain: ["java.util."]
`
	dir := writeRepo(t, map[string]string{
		".a-check.yml":        cfgText,
		"app/Repo.kt":         "package dev.example.app\n\nfun load(c: java.sql.Connection) {}\n",
		"domain/Order.kt":     "package dev.example.domain\n\nimport java.util.UUID\nimport java.math.BigDecimal\n\nclass Order\n",
	})
	var out, errb bytes.Buffer
	code := cli.Run([]string{dir}, &out, &errb)
	want := "app/Repo.kt:3: forbidden-construct: verbotenes Konstrukt: java.sql.\n" +
		"domain/Order.kt:4: import-unlisted: Schicht domain erlaubt java.math.BigDecimal nicht (allowed_imports)\n"
	if code != 1 || out.String() != want {
		t.Fatalf("exit %d\nout  %q\nwant %q\nstderr %q", code, out.String(), want, errb.String())
	}
}
