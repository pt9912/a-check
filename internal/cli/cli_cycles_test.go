package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// cycleCfg is the issue-#21 tree: a second app-role layer billing, both
// directions between app and billing allowed.
const cycleCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain:  {globs: ["domain/**"], role: domain}
  app:     {globs: ["app/**"], role: app}
  billing: {globs: ["billing/**"], role: app}
edges:
  - {from: app, to: domain}
  - {from: app, to: billing}
  - {from: billing, to: app}
resolution:
  kotlin: {mode: fixed-root, package_base: dev.example, roots: ["app/src/main/kotlin/dev/example", "billing/src/main/kotlin/dev/example", "domain/src/main/kotlin/dev/example"]}
`

func cycleTree(back bool) map[string]string {
	invoice := "package dev.example.billing\n\nclass Invoice\n"
	if back {
		invoice = "package dev.example.billing\n\nimport dev.example.app.PlaceOrder\n\nclass Invoice\n"
	}
	return map[string]string{
		"app/src/main/kotlin/dev/example/app/PlaceOrder.kt": "package dev.example.app\n\nclass PlaceOrder\n",
		"app/src/main/kotlin/dev/example/app/Pricing.kt":    "package dev.example.app\n\nimport dev.example.billing.Invoice\n\nclass Pricing\n",
		"billing/src/main/kotlin/dev/example/billing/Invoice.kt": invoice,
	}
}

func runCycles(t *testing.T, cfgText string, files map[string]string, args ...string) (int, string, string) {
	t.Helper()
	files[".a-check.yml"] = cfgText
	dir := writeRepo(t, files)
	var out, errb bytes.Buffer
	code := cli.Run(append(args, dir), &out, &errb)
	return code, out.String(), errb.String()
}

// TestCycles_Issue21 — the issue's tree with cycles: fail is one finding; the
// acyclic tree is green; without the key the cyclic tree stays green.
func TestCycles_Issue21(t *testing.T) {
	code, out, errs := runCycles(t, cycleCfg+"cycles: fail\n", cycleTree(true))
	want := "app/src/main/kotlin/dev/example/app/Pricing.kt:3: cycle: Zyklus app -> billing -> app (app -> billing: app/src/main/kotlin/dev/example/app/Pricing.kt:3; billing -> app: billing/src/main/kotlin/dev/example/billing/Invoice.kt:3)\n"
	if code != 1 || out != want {
		t.Fatalf("Issue #21: exit %d\nout %q\nwant %q\nstderr %q", code, out, want, errs)
	}
	if code, out, _ := runCycles(t, cycleCfg+"cycles: fail\n", cycleTree(false)); code != 0 || out != "" {
		t.Fatalf("azyklisch: exit %d, out %q", code, out)
	}
	if code, out, _ := runCycles(t, cycleCfg, cycleTree(true)); code != 0 || out != "" {
		t.Fatalf("ohne cycles: exit %d, out %q", code, out)
	}
	for _, v := range []string{"warn", `""`, "", "~", "[fail]"} {
		if code, _, errs := runCycles(t, cycleCfg+"cycles: "+v+"\n", cycleTree(true)); code != 2 || !strings.Contains(errs, "cycles: ungültiger Wert") {
			t.Fatalf("cycles: %s: exit %d, stderr %q", v, code, errs)
		}
	}
}

// TestCycles_PrintGraphNotice — --print-graph names the cycle of the configured
// edges on stderr; stdout is the graph, exit 0.
func TestCycles_PrintGraphNotice(t *testing.T) {
	code, out, errs := runCycles(t, cycleCfg, cycleTree(true), "--print-graph")
	if code != 0 || errs != "Hinweis: die konfigurierten Kanten bilden einen Zyklus: app -> billing -> app\n" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	// stdout is exactly the graph the same config renders — the notice adds nothing there
	if strings.Contains(out, "Hinweis") || !strings.HasPrefix(out, "flowchart TB\n") || !strings.Contains(out, "-->") {
		t.Fatalf("stdout ist nicht der reine Graph: %q", out)
	}
	acyclic := strings.Replace(cycleCfg, "  - {from: billing, to: app}\n", "", 1)
	if _, _, errs := runCycles(t, acyclic, cycleTree(false), "--print-graph"); errs != "" {
		t.Fatalf("azyklisch: stderr leer erwartet, got %q", errs)
	}
}

// TestCycles_BuildEdgeClosesCycle — the scan hands the build edges to the rule:
// the back edge billing → app exists only in billing/build.gradle.kts.
func TestCycles_BuildEdgeClosesCycle(t *testing.T) {
	tree := cycleTree(false)
	tree["app/build.gradle.kts"] = "plugins { }\n"
	tree["billing/build.gradle.kts"] = "dependencies {\n    implementation(project(\":app\"))\n}\n"
	cfgText := cycleCfg + "cycles: fail\nbuild_edges:\n  dialect: gradle-kotlin\n  files: [\"**/build.gradle.kts\"]\n"
	code, out, errs := runCycles(t, cfgText, tree)
	if code != 1 || !strings.Contains(out, "cycle: Zyklus app -> billing -> app (app -> billing: app/src/main/kotlin/dev/example/app/Pricing.kt:3; billing -> app: billing/build.gradle.kts:2)") {
		t.Fatalf("Build-Kante schließt den Zyklus: exit %d\nout %q\nstderr %q", code, out, errs)
	}
}
