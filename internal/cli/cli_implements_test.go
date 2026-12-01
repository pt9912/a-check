package cli_test

import (
	"strings"
	"testing"
)

// implCfg is the issue-#19 tree: Clock in app, SystemClock in the persistence
// adapter; the import edge persistence -> app is allowed.
const implCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain:      {globs: ["domain/**"], role: domain}
  app:         {globs: ["app/**"], role: app}
  persistence: {globs: ["adapters/persistence/**"], role: adapter}
edges:
  - {from: app, to: domain}
  - {from: persistence, to: app}
resolution:
  kotlin: {mode: fixed-root, package_base: dev.example, roots: ["app/src/main/kotlin/dev/example", "adapters/persistence/src/main/kotlin/dev/example", "domain/src/main/kotlin/dev/example"]}
`

func implTree() map[string]string {
	return map[string]string{
		"app/src/main/kotlin/dev/example/app/Clock.kt": "package dev.example.app\n\ninterface Clock {\n    fun now(): Long\n}\n",
		"adapters/persistence/src/main/kotlin/dev/example/persistence/SystemClock.kt": "package dev.example.persistence\n\nimport dev.example.app.Clock\n\n" +
			"class SystemClock : Clock {\n    override fun now() = 0L\n}\n",
	}
}

// TestImplements_Issue19 — AC-FA-RULE-015 Happy and Boundary (ohne Block).
func TestImplements_Issue19(t *testing.T) {
	code, out, _ := runCycles(t, implCfg+"implements:\n  - {iface_layer: app, impl_layer: adapter}\n", implTree())
	want := "adapters/persistence/src/main/kotlin/dev/example/persistence/SystemClock.kt:5: implements: SystemClock implementiert dev.example.app.Clock aus app (persistence)"
	if code != 1 || !strings.Contains(out, want) || strings.Count(out, "implements:") != 1 {
		t.Fatalf("ein Befund implements erwartet, code %d:\n%s", code, out)
	}
	if code, out, errs := runCycles(t, implCfg, implTree()); code != 0 || out != "" || errs != "gesamt: 0 Befund(e)\n" {
		t.Fatalf("ohne Block: grün und still erwartet, code %d out %q err %q", code, out, errs)
	}
}

// TestImplements_ConfigErrors — AC-FA-RULE-015 Negative: Exit 2.
func TestImplements_ConfigErrors(t *testing.T) {
	for name, body := range map[string]string{
		"leer":        "implements: []\n",
		"ohne impl":   "implements:\n  - {iface_layer: app}\n",
		"unbekannt":   "implements:\n  - {iface_layer: app, impl_layer: adapter, id: X}\n",
		"kein Treffer": "implements:\n  - {iface_layer: app, impl_layer: ui}\n",
		"Liste":       "implements:\n  - {iface_layer: [app], impl_layer: adapter}\n",
		"doppelt":     "implements:\n  - {iface_layer: app, iface_layer: port, impl_layer: adapter}\n",
		"skalar":      "implements:\n  - app\n",
	} {
		if code, _, errs := runCycles(t, implCfg+body, implTree()); code != 2 || !strings.Contains(errs, "implements") {
			t.Errorf("%s: Exit 2 mit implements erwartet, code %d: %s", name, code, errs)
		}
	}
	noKotlin := strings.Replace(implCfg, `kotlin: ["**/*.kt"]`, `go: ["**/*.go"]`, 1)
	noKotlin = noKotlin[:strings.Index(noKotlin, "resolution:")]
	if code, _, errs := runCycles(t, noKotlin+"implements:\n  - {iface_layer: app, impl_layer: adapter}\n", implTree()); code != 2 || !strings.Contains(errs, "kotlin wird nicht gescannt") {
		t.Fatalf("ohne Kotlin: Exit 2 erwartet, code %d: %s", code, errs)
	}
}

// TestImplements_AmbiguityNotice — the same interface name in two layers is no
// finding but a line of the text-model notice (review slice-238 L-4).
func TestImplements_AmbiguityNotice(t *testing.T) {
	tree := implTree()
	tree["domain/src/main/kotlin/dev/example/app/Clock.kt"] = "package dev.example.app\n\ninterface Clock\n"
	tree["adapters/persistence/src/main/kotlin/dev/example/persistence/SystemClock.kt"] = "package dev.example.app\n\nclass SystemClock : Clock\n"
	code, out, errs := runCycles(t, implCfg+"implements:\n  - {iface_layer: app, impl_layer: adapter}\n", tree)
	want := "Hinweis: 1 Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:\n" +
		"  adapters/persistence/src/main/kotlin/dev/example/persistence/SystemClock.kt:3: Schnittstelle mehrdeutig (dev.example.app.Clock)\n"
	if code != 0 || strings.Contains(out, "implements:") || !strings.Contains(errs, want) {
		t.Fatalf("kein Befund, eine Hinweis-Zeile erwartet, code %d out %q:\n%s", code, out, errs)
	}
}
