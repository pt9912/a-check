package cli_test

import (
	"strings"
	"testing"
)

// tbfCfg is the issue-#24 tree: app-internal (a ** in the middle) before app,
// persistence below; two roots, fixed-root.
const tbfCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
  java: ["**/*.java"]
layers:
  app-internal: ["app/**/internal/**"]
  app: ["app/**"]
  persistence: ["adapters/persistence/**"]
edges:
  - {from: persistence, to: app}
  - {from: app-internal, to: app}
  - {from: app, to: app-internal}
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.example
    roots:
      - app/src/main/kotlin/dev/example
      - adapters/persistence/src/main/kotlin/dev/example
`

const (
	tbfApp  = "app/src/main/kotlin/dev/example/app/"
	tbfPers = "adapters/persistence/src/main/kotlin/dev/example/persistence/"
)

func tbfTree(imp string) map[string]string {
	return map[string]string{
		tbfApp + "internal/Secret.kt": "package dev.example.app.internal\n\nclass Secret\n",
		tbfApp + "api/Public.kt":      "package dev.example.app.api\n\nclass Public\n",
		tbfPers + "Peek.kt":           "package dev.example.persistence\n\nimport " + imp + "\n\nclass Peek\n",
	}
}

func tbfOn(cfg string) string {
	return strings.Replace(cfg, "    mode: fixed-root\n", "    mode: fixed-root\n    target_by_file: true\n", 1)
}

// TestTargetByFile_Issue24 — AC-FA-CONF-001 Happy: with the switch the import
// into app/**/internal/** is judged (wrong-direction); without it the output is
// as before (no finding). Boundary: a phantom, a package import and a file
// excluded from the scan behave as without the switch.
func TestTargetByFile_Issue24(t *testing.T) {
	imp := "dev.example.app.internal.Secret"
	code, out, errs := runCycles(t, tbfCfg, tbfTree(imp))
	if code != 0 || out != "" {
		t.Fatalf("ohne Schalter: exit %d out %q err %q", code, out, errs)
	}
	code, out, errs = runCycles(t, tbfOn(tbfCfg), tbfTree(imp))
	want := tbfPers + "Peek.kt:3: wrong-direction: persistence -> app-internal"
	if code != 1 || !strings.HasPrefix(out, want) {
		t.Fatalf("mit Schalter: exit %d\nout %q\nwant Präfix %q\nerr %q", code, out, want, errs)
	}
	// the enclosing layer is unchanged
	if code, out, errs := runCycles(t, tbfOn(tbfCfg), tbfTree("dev.example.app.api.Public")); code != 0 || out != "" {
		t.Fatalf("Datei in app: exit %d out %q err %q", code, out, errs)
	}
	// a phantom stays on the prefix path; the package import has no carrier
	for _, p := range []string{"dev.example.app.api.Ghost", "dev.example.app.internal.*"} {
		a, ao, _ := runCycles(t, tbfCfg, tbfTree(p))
		b, bo, _ := runCycles(t, tbfOn(tbfCfg), tbfTree(p))
		if a != b || ao != bo {
			t.Fatalf("%s: ohne (%d %q) mit (%d %q) müssen gleich sein", p, a, ao, b, bo)
		}
	}
	// a file the scan excludes carries nothing: as without the switch (Row 4)
	ex := tbfOn(tbfCfg) + "exclude: [\"app/**/internal/**\"]\n"
	a, ao, _ := runCycles(t, strings.Replace(ex, "    target_by_file: true\n", "", 1), tbfTree(imp))
	b, bo, _ := runCycles(t, ex, tbfTree(imp))
	if a != b || ao != bo {
		t.Fatalf("exclude: ohne (%d %q) mit (%d %q) müssen gleich sein", a, ao, b, bo)
	}
}

// TestTargetByFile_Rules — AC-FA-CONF-001: the target layer feeds import-unlisted
// and cycle too (ADR-0054 Row 20): without the switch the import is foreign to
// allowed_imports and no cycle edge exists; with it the import is no longer
// foreign and the cycle is found.
func TestTargetByFile_Rules(t *testing.T) {
	cfg := strings.Replace(tbfCfg, "  persistence: [\"adapters/persistence/**\"]\n", "  persistence: [\"adapters/persistence/**\"]\n", 1) +
		"cycles: fail\n"
	cfg = strings.Replace(cfg, "  - {from: persistence, to: app}\n", "  - {from: persistence, to: app-internal}\n  - {from: app-internal, to: persistence}\n", 1)
	cfg += "allowed_imports:\n  persistence: [\"kotlin.\"]\n"
	tree := tbfTree("dev.example.app.internal.Secret")
	tree[tbfApp+"internal/Secret.kt"] = "package dev.example.app.internal\n\nimport dev.example.persistence.Peek\n\nclass Secret\n"
	code, out, errs := runCycles(t, cfg, tree)
	if code != 1 || !strings.Contains(out, "import-unlisted") || strings.Contains(out, "cycle") {
		t.Fatalf("ohne Schalter: exit %d out %q err %q", code, out, errs)
	}
	code, out, errs = runCycles(t, tbfOn(cfg), tree)
	if strings.Contains(out, "import-unlisted") || !strings.Contains(out, "cycle:") || code != 1 {
		t.Fatalf("mit Schalter: exit %d out %q err %q", code, out, errs)
	}
}

// TestTargetByFile_Java — AC-FA-CONF-001 Boundary: a Java target with the
// switch is judged by the file layer (Row 12); without it the notice says
// 0 of 1 symbols resolve.
func TestTargetByFile_Java(t *testing.T) {
	cfg := strings.Replace(tbfCfg, "  kotlin:\n    mode: fixed-root\n", "  java:\n    mode: fixed-root\n", 1)
	cfg = strings.Replace(cfg, "app/src/main/kotlin/dev/example", "app/src/main/java/dev/example", 1)
	cfg = strings.Replace(cfg, "adapters/persistence/src/main/kotlin/dev/example", "adapters/persistence/src/main/java/dev/example", 1)
	tree := map[string]string{
		"app/src/main/java/dev/example/app/internal/Secret.java":                       "package dev.example.app.internal;\n\npublic class Secret {}\n",
		"adapters/persistence/src/main/java/dev/example/persistence/Peek.java":         "package dev.example.persistence;\n\nimport dev.example.app.internal.Secret;\n\npublic class Peek {}\n",
	}
	code, out, errs := runCycles(t, cfg, tree)
	if code != 0 || out != "" {
		t.Fatalf("ohne Schalter: exit %d out %q err %q", code, out, errs)
	}
	code, out, errs = runCycles(t, tbfOn(cfg), tree)
	if code != 1 || !strings.Contains(out, "wrong-direction: persistence -> app-internal") {
		t.Fatalf("mit Schalter: exit %d out %q err %q", code, out, errs)
	}
}

// TestTargetByFile_Ambiguous — AC-FA-CONF-001 Boundary (Mehrdeutigkeit): the
// same symbol real in two layers is Exit 2 with the switch (Row 19) and Exit 0
// without it, where the withdrawal hid one side.
func TestTargetByFile_Ambiguous(t *testing.T) {
	cfg := `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  ain: ["jvm/**/internal/**"]
  com: ["common/**"]
  jvm: ["jvm/**"]
  user: ["user/**"]
edges:
  - {from: user, to: com}
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.example
    roots:
      - common/src/main/kotlin/dev/example
      - jvm/src/main/kotlin/dev/example
      - user/src/main/kotlin/dev/example
`
	tree := map[string]string{
		"common/src/main/kotlin/dev/example/internal/Secret.kt": "package dev.example.internal\n\nexpect class Secret\n",
		"jvm/src/main/kotlin/dev/example/internal/Secret.kt":    "package dev.example.internal\n\nactual class Secret\n",
		"user/src/main/kotlin/dev/example/user/U.kt":            "package dev.example.user\n\nimport dev.example.internal.Secret\n\nclass U\n",
	}
	if code, out, errs := runCycles(t, cfg, tree); code != 0 {
		t.Fatalf("ohne Schalter: exit %d out %q err %q", code, out, errs)
	}
	if code, out, errs := runCycles(t, tbfOn(cfg), tree); code != 2 {
		t.Fatalf("mit Schalter: exit %d out %q err %q", code, out, errs)
	}
}
