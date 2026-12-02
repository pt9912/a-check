package cli_test

import (
	"strings"
	"testing"
)

// covCfg is the issue-#14 tree: domain and ports with their roots, Gen.kt
// without imports in no layer.
const covCfg = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  domain: ["domain/**"]
  ports:  ["ports/**"]
edges:
  - {from: ports, to: domain}
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.example
    roots:
      - domain/src/main/kotlin/dev/example
      - ports/src/main/kotlin/dev/example
`

func covTree() map[string]string {
	return map[string]string{
		"domain/src/main/kotlin/dev/example/domain/Order.kt": "package dev.example.domain\n\nclass Order\n",
		"ports/src/main/kotlin/dev/example/ports/Repo.kt":    "package dev.example.ports\n\nimport dev.example.domain.Order\n\ninterface Repo { fun save(o: Order) }\n",
		"tools/gen/src/main/kotlin/dev/example/tools/Gen.kt": "package dev.example.tools\n\nobject Gen\n",
	}
}

const genNotice = "Hinweis: 1 gescannte Datei(en) liegen in keiner Schicht und bleiben ungeprüft:\n  tools/gen/src/main/kotlin/dev/example/tools/Gen.kt\n"

// TestCoverage_Issue14 — AC-FA-RULE-016 Happy: the file without imports is a
// finding and the notice is gone; Boundary (ohne Schlüssel): notice, exit 0.
func TestCoverage_Issue14(t *testing.T) {
	code, out, errs := runCycles(t, covCfg+"coverage: fail\n", covTree())
	want := "tools/gen/src/main/kotlin/dev/example/tools/Gen.kt:1: layer-unassigned: Datei liegt in keiner Schicht\n"
	if code != 1 || out != want || strings.Contains(errs, "in keiner Schicht und bleiben") {
		t.Fatalf("coverage: fail: exit %d\nout %q\nerr %q", code, out, errs)
	}
	code, out, errs = runCycles(t, covCfg, covTree())
	if code != 0 || out != "" || !strings.Contains(errs, genNotice) {
		t.Fatalf("ohne coverage: exit %d out %q err %q", code, out, errs)
	}
}

// TestCoverage_StrictRoot — AC-FA-RULE-016 Happy (strict): a misspelt root is a
// finding at its line in .a-check.yml; spelled ./x/ it is the same root.
func TestCoverage_StrictRoot(t *testing.T) {
	cfg := strings.Replace(covCfg, "    roots:\n", "    strict: true\n    roots:\n", 1) +
		"      - domian/src/main/kotlin/dev/example\n      - ./domain/src/main/kotlin/dev/example/\n"
	code, out, errs := runCycles(t, cfg, covTree())
	want := ".a-check.yml:17: root-unmatched: resolution.kotlin: unter dem roots-Eintrag domian/src/main/kotlin/dev/example liegt keine gescannte Datei\n"
	if code != 1 || out != want {
		t.Fatalf("strict: exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
	if code, out, _ := runCycles(t, strings.Replace(cfg, "strict: true", "strict: false", 1), covTree()); code != 0 || out != "" {
		t.Fatalf("strict: false: exit %d out %q", code, out)
	}
	// AC-FA-RULE-016 Boundary (strict): a root with only an excluded file below is
	// a finding; the root stays put, the exclude takes its only file
	ex := strings.Replace(covCfg, "    roots:\n", "    strict: true\n    roots:\n", 1) + "exclude: [\"ports/**\"]\n"
	code, out, errs = runCycles(t, ex, covTree())
	want = ".a-check.yml:16: root-unmatched: resolution.kotlin: unter dem roots-Eintrag ports/src/main/kotlin/dev/example liegt keine gescannte Datei\n"
	if code != 1 || out != want {
		t.Fatalf("nur exclude darunter: exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
}

// TestCoverage_BuildFile — AC-FA-RULE-016 Boundary: a root build.gradle.kts in no
// layer that build_edges reads is a finding; under composition_root it is not.
func TestCoverage_BuildFile(t *testing.T) {
	tree := covTree()
	delete(tree, "tools/gen/src/main/kotlin/dev/example/tools/Gen.kt")
	tree["build.gradle.kts"] = "plugins { kotlin(\"jvm\") }\n"
	tree["domain/build.gradle.kts"] = "dependencies { }\n"
	be := "build_edges: {dialect: gradle-kotlin, files: [\"**/build.gradle.kts\"]}\ncoverage: fail\n"
	code, out, errs := runCycles(t, covCfg+be, tree)
	if want := "build.gradle.kts:1: layer-unassigned: Datei liegt in keiner Schicht\n"; code != 1 || out != want {
		t.Fatalf("Wurzel-Build-Datei: exit %d\nout %q\nerr %q", code, out, errs)
	}
	if code, out, _ := runCycles(t, covCfg+be+"composition_root: [\"build.gradle.kts\"]\n", tree); code != 0 || out != "" {
		t.Fatalf("unter composition_root: exit %d out %q", code, out)
	}
}
