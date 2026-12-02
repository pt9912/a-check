package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

const valid = `version: 1
languages:
  go: ["**/*.go"]
layers:
  core: ["core/**"]
  adapters: ["adapters/**"]
edges:
  - {from: adapters, to: core}
adapter_sink: driver-common
tech:
  - {pattern: "net/http", adapter: "adapters/http"}
markers:
  ignore_symbols: ["Queue.h"]
`

func write(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".a-check.yml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestValidLoad(t *testing.T) { // AC-FA-CONF-001 happy
	m, err := New().Load(write(t, valid))
	if err != nil {
		t.Fatalf("valid config failed: %v", err)
	}
	if len(m.Layers) != 2 || len(m.Edges) != 1 || m.AdapterSink != "driver-common" {
		t.Fatalf("model not decoded as expected: %+v", m)
	}
	if len(m.IgnoreSymbols) != 1 || m.IgnoreSymbols[0] != "Queue.h" {
		t.Fatalf("markers not decoded: %+v", m.IgnoreSymbols)
	}
}

func TestUnknownKeyFailsClosed(t *testing.T) { // AC-FA-CONF-001 negative (strict decode)
	if _, err := New().Load(write(t, valid+"bogus: 1\n")); err == nil {
		t.Fatal("expected error on unknown key (fail-closed)")
	}
}

func TestMissingRequiredBlock(t *testing.T) { // AC-FA-CONF-001 boundary
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error: 'edges' missing")
	}
}

func TestMissingLanguagesBlock(t *testing.T) { // AC-FA-CONF-001 boundary: fehlender languages-Pflichtblock -> Fehler (Exit 2)
	body := "version: 1\nlayers:\n  core: [\"core/**\"]\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error: 'languages' missing (Pflichtblock)")
	}
}

func TestWrongVersion(t *testing.T) {
	if _, err := New().Load(write(t, "version: 2\nlanguages:\n  go: [\"a\"]\nlayers:\n  c: [\"c\"]\nedges:\n  - {from: c, to: c}\n")); err == nil {
		t.Fatal("expected error on unsupported version")
	}
}

func TestLayerObjectFormWithRole(t *testing.T) { // AC-FA-RULE-006 / AC-FA-CONF-001: Objektform mit role
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  geometry: {globs: [\"geometry/**\"], role: adapter}\n  core: [\"core/**\"]\nedges:\n  - {from: geometry, to: core}\n"
	m, err := New().Load(write(t, body))
	if err != nil {
		t.Fatalf("object-form layer failed: %v", err)
	}
	got := ""
	for _, l := range m.Layers {
		if l.Name == "geometry" {
			got = l.Role
		}
	}
	if got != "adapter" {
		t.Fatalf("expected geometry role 'adapter', got %q (%+v)", got, m.Layers)
	}
}

func TestLayerObjectUnknownKeyFailsClosed(t *testing.T) { // SPEC-CONF-001: strict auch im Objekt (yaml.Node-Gotcha)
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: {globs: [\"core/**\"], bogus: 1}\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error on unknown key inside a layer object (fail-closed)")
	}
}

func TestLayerInvalidRoleFailsClosed(t *testing.T) { // AC-FA-RULE-006: role nur domain|port|adapter
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: {globs: [\"core/**\"], role: domainx}\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error on invalid role")
	}
}

func TestLayerScalarFailsClosed(t *testing.T) { // SPEC-CONF-001: Scalar-Layer ist weder Glob-Liste noch Objekt
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: \"core/**\"\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for scalar layer value")
	}
}

func TestLayerSeqBadElementFailsClosed(t *testing.T) { // Glob-Liste mit Nicht-String-Element
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [{x: 1}]\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for non-string glob element")
	}
}

func TestLayerObjectBadGlobsTypeFailsClosed(t *testing.T) { // globs im Objekt muss eine Liste sein
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: {globs: \"core/**\", role: domain}\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for non-list globs in object form")
	}
}

func TestLayerRoleAppAccepted(t *testing.T) { // AC-FA-RULE-007: role: app wird akzeptiert (Positiv-Test)
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  application: {globs: [\"application/**\"], role: app}\n  core: [\"core/**\"]\nedges:\n  - {from: application, to: core}\n"
	m, err := New().Load(write(t, body))
	if err != nil {
		t.Fatalf("role: app sollte akzeptiert werden, got %v", err)
	}
	got := ""
	for _, l := range m.Layers {
		if l.Name == "application" {
			got = l.Role
		}
	}
	if got != "app" {
		t.Fatalf("expected application role 'app', got %q (%+v)", got, m.Layers)
	}
}

func TestLayerDirectionAccepted(t *testing.T) { // AC-FA-RULE-008: {role, direction} akzeptiert + dekodiert
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  cli: {globs: [\"cli/**\"], role: adapter, direction: driving}\n  api: {globs: [\"api/**\"], role: port, direction: inbound}\nedges:\n  - {from: cli, to: api}\n"
	m, err := New().Load(write(t, body))
	if err != nil {
		t.Fatalf("{role, direction} sollte akzeptiert werden, got %v", err)
	}
	got := map[string]string{}
	for _, l := range m.Layers {
		got[l.Name] = l.Direction
	}
	if got["cli"] != "driving" || got["api"] != "inbound" {
		t.Fatalf("direction nicht dekodiert: %+v", m.Layers)
	}
}

func TestLayerInvalidDirectionFailsClosed(t *testing.T) { // AC-FA-RULE-008: direction nur driving|driven
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  cli: {globs: [\"cli/**\"], role: adapter, direction: sideways}\nedges:\n  - {from: cli, to: cli}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error on invalid direction (driving|driven)")
	}
}

func TestLayerDirectionWithoutRoleRejected(t *testing.T) { // ADR-0036: Richtung ohne Port-/Adapter-Rolle ist ein Fehler
	// Bis 0.24.0 lud das stillschweigend ("inert"). Mit rollen-abhaengigem
	// Vokabular ist unbeantwortbar, WELCHES hier gaelte — und eine Richtung, die
	// keine Regel liest, ist eine Zusage ins Leere.
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  x: {globs: [\"x/**\"], direction: driving}\n  core: [\"core/**\"]\nedges:\n  - {from: x, to: core}\n"
	_, err := New().Load(write(t, body))
	if err == nil {
		t.Fatal("direction ohne Port-/Adapter-Rolle muss abgewiesen werden (ADR-0036)")
	}
	if !strings.Contains(err.Error(), "nur an role: port oder role: adapter") {
		t.Errorf("Meldung nennt die Bedingung nicht: %v", err)
	}
}

func TestLayerDirectionVokabelProRolle(t *testing.T) { // AC-FA-RULE-008: das Vokabular haengt an der Rolle
	// Tabelle mit BEIDEN Richtungen: die richtige Vokabel schweigt, die falsche
	// meldet — und die Meldung nennt die fuer DIESE Rolle gueltige Menge. Ohne
	// die Gruen-Faelle waere eine Validierung, die alles abweist, von einer
	// korrekten nicht zu unterscheiden.
	for _, c := range []struct {
		name, role, dir string
		wantErr         bool
		wantMenge       string
	}{
		{"ports_in", "port", "inbound", false, ""},
		{"ports_out", "port", "outbound", false, ""},
		{"ports_bad", "port", "driving", true, "inbound|outbound"},
		{"cli", "adapter", "driving", false, ""},
		{"db", "adapter", "driven", false, ""},
		{"cli_bad", "adapter", "inbound", true, "driving|driven"},
	} {
		body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  l: {globs: [\"l/**\"], role: " +
			c.role + ", direction: " + c.dir + "}\n  core: [\"core/**\"]\nedges:\n  - {from: l, to: core}\n"
		_, err := New().Load(write(t, body))
		switch {
		case c.wantErr && err == nil:
			t.Errorf("%s: role %s + direction %s muss abgewiesen werden", c.name, c.role, c.dir)
		case !c.wantErr && err != nil:
			t.Errorf("%s: role %s + direction %s muss akzeptiert werden, got %v", c.name, c.role, c.dir, err)
		case c.wantErr && !strings.Contains(err.Error(), c.wantMenge):
			t.Errorf("%s: Meldung nennt %q nicht: %v", c.name, c.wantMenge, err)
		}
	}
}
// techBody baut eine minimale gültige Config mit einem tech-Eintrag.
func techBody(entry string) string {
	return "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\n  adapters: [\"adapters/**\"]\nedges:\n  - {from: adapters, to: core}\ntech:\n  - " + entry + "\n"
}

func TestTechMatchRegexValid(t *testing.T) { // AC-FA-CONF-001 / ADR-0015: match: regex mit gültiger Regex lädt
	if _, err := New().Load(write(t, techBody(`{pattern: "Q[A-Za-z]", adapter: "adapters/ui", match: regex}`))); err != nil {
		t.Fatalf("match: regex mit gültiger Regex muss laden, got %v", err)
	}
}

func TestTechMatchSubstringExplicitValid(t *testing.T) { // AC-FA-CONF-001: explizites match: substring lädt
	if _, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http", match: substring}`))); err != nil {
		t.Fatalf("match: substring muss laden, got %v", err)
	}
}

func TestTechMatchUnknownFailsClosed(t *testing.T) { // AC-FA-CONF-001 negative: unbekannter match-Wert -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: "x", adapter: "adapters/ui", match: glob}`))); err == nil {
		t.Fatal("expected error on unknown match value (fail-closed)")
	}
}

func TestTechMatchInvalidRegexFailsClosed(t *testing.T) { // AC-FA-CONF-001 negative: nicht kompilierbare Regex -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: "Q[A-Za-z", adapter: "adapters/ui", match: regex}`))); err == nil {
		t.Fatal("expected error on uncompilable regex (fail-closed)")
	}
}

func TestTechMatchEmptyRegexFailsClosed(t *testing.T) { // AC-FA-CONF-001 negative: leeres regex-Pattern -> Exit 2 (würde jeden Import treffen)
	if _, err := New().Load(write(t, techBody(`{pattern: "", adapter: "adapters/ui", match: regex}`))); err == nil {
		t.Fatal("expected error on empty regex pattern (fail-closed)")
	}
}

func TestTechUnknownKeyFailsClosed(t *testing.T) { // AC-FA-CONF-001 negative: unbekannter Schlüssel im tech-Eintrag -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: "x", adapter: "adapters/ui", bogus: 1}`))); err == nil {
		t.Fatal("expected error on unknown key in tech entry (strict decode)")
	}
}

// --- slice-023 (AC-FA-RULE-003/AC-FA-CONF-001 0.14.0): adapter-Liste, composition_root, exclude ---

func TestTechAdapterListValid(t *testing.T) { // adapter als Pfad-LISTE dekodiert (Reihenfolge erhalten)
	m, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: [adapters/config, adapters/report]}`)))
	if err != nil {
		t.Fatalf("adapter-Liste muss laden, got %v", err)
	}
	a := m.Techs[0].Adapters
	if len(a) != 2 || a[0] != "adapters/config" || a[1] != "adapters/report" {
		t.Fatalf("adapter-Liste nicht korrekt dekodiert: %v", a)
	}
}

func TestTechAdapterScalarBackCompat(t *testing.T) { // Skalar == einelementige Liste (rückwärtskompatibel)
	m, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http"}`)))
	if err != nil || len(m.Techs[0].Adapters) != 1 || m.Techs[0].Adapters[0] != "adapters/http" {
		t.Fatalf("Skalar-adapter muss einelementige Liste ergeben, got %v / %v", err, m.Techs)
	}
}

func TestTechAdapterEmptyListFailsClosed(t *testing.T) { // leere Liste -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: []}`))); err == nil || !strings.Contains(err.Error(), "leere adapter-Liste") {
		t.Fatalf("leere adapter-Liste muss brechen, got %v", err)
	}
}

func TestTechAdapterEmptyListEntryFailsClosed(t *testing.T) { // leerer Listen-Eintrag -> Exit 2 (strikte neue Form)
	if _, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: [adapters/config, ""]}`))); err == nil || !strings.Contains(err.Error(), "leerer adapter-Listen-Eintrag") {
		t.Fatalf("leerer Listen-Eintrag muss brechen, got %v", err)
	}
}

func TestTechAdapterAbsentFailsClosed(t *testing.T) { // Review-R1 B1: fehlender adapter -> Exit 2 (Alt-Zustand war stiller Never-Leak)
	if _, err := New().Load(write(t, techBody(`{pattern: yaml}`))); err == nil || !strings.Contains(err.Error(), "adapter fehlt") {
		t.Fatalf("fehlender adapter muss brechen (kein stiller Never-Leak-Eintrag), got %v", err)
	}
}

func TestTechAdapterEmptyScalarFailsClosed(t *testing.T) { // Review-R1 B1/M2: leerer Skalar und null -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: ""}`))); err == nil || !strings.Contains(err.Error(), "leerer adapter") {
		t.Fatalf("leerer adapter-Skalar muss brechen, got %v", err)
	}
	if _, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: null}`))); err == nil || !strings.Contains(err.Error(), "leerer adapter") {
		t.Fatalf("adapter: null muss brechen, got %v", err)
	}
}

func TestTechAdapterAsMappingFailsClosed(t *testing.T) { // Review-R1: Mapping ist weder Pfad noch Pfad-Liste -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: yaml, adapter: {x: y}}`))); err == nil || !strings.Contains(err.Error(), "Pfad oder Pfad-Liste") {
		t.Fatalf("adapter als Mapping muss brechen, got %v", err)
	}
}

func TestTechAdapterAliasResolved(t *testing.T) { // Review-R1 M1: YAML-Alias auf adapter wird dereferenziert, nicht abgelehnt
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\n  adapters: [\"adapters/**\"]\nedges:\n  - {from: adapters, to: core}\nmarkers:\n  ignore_symbols: &adp [\"adapters/config\"]\ntech:\n  - {pattern: yaml, adapter: *adp}\n"
	m, err := New().Load(write(t, body))
	if err != nil {
		t.Fatalf("Alias-adapter muss laden (dereferenziert), got %v", err)
	}
	if a := m.Techs[0].Adapters; len(a) != 1 || a[0] != "adapters/config" {
		t.Fatalf("Alias muss zur Liste dereferenzieren, got %v", a)
	}
}

func TestTechCompositionRootDecode(t *testing.T) { // forbid -> Flag gesetzt; allow/weggelassen -> Default false
	m, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http", composition_root: forbid}`)))
	if err != nil || !m.Techs[0].ForbidCompositionRoot {
		t.Fatalf("composition_root: forbid muss das Flag setzen, got %v / %+v", err, m.Techs)
	}
	m2, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http", composition_root: allow}`)))
	if err != nil || m2.Techs[0].ForbidCompositionRoot {
		t.Fatalf("composition_root: allow ist der Default (Flag false), got %v / %+v", err, m2.Techs)
	}
	m3, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http"}`)))
	if err != nil || m3.Techs[0].ForbidCompositionRoot {
		t.Fatalf("ohne composition_root-Feld gilt allow (Flag false), got %v / %+v", err, m3.Techs)
	}
}

func TestTechCompositionRootInvalidFailsClosed(t *testing.T) { // Wert außerhalb {allow, forbid} -> Exit 2
	if _, err := New().Load(write(t, techBody(`{pattern: "net/http", adapter: "adapters/http", composition_root: maybe}`))); err == nil || !strings.Contains(err.Error(), "(allow|forbid)") {
		t.Fatalf("ungültiger composition_root-Wert muss brechen (Enum in der Meldung), got %v", err)
	}
}

func TestExcludeDecode(t *testing.T) { // AC-FA-CONF-001 / ADR-0018: exclude-Globs werden dekodiert
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\nedges:\n  - {from: core, to: core}\nexclude:\n  - \"**/*_test.go\"\n  - \"**/node_modules/**\"\n"
	m, err := New().Load(write(t, body))
	if err != nil || len(m.Exclude) != 2 || m.Exclude[0] != "**/*_test.go" {
		t.Fatalf("exclude muss dekodiert werden, got %v / %v", err, m.Exclude)
	}
}

func TestExcludeEmptyGlobFailsClosed(t *testing.T) { // ADR-0018: leerer Glob -> Exit 2 (stiller Match-Nichts-Eintrag)
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\nedges:\n  - {from: core, to: core}\nexclude:\n  - \"\"\n"
	if _, err := New().Load(write(t, body)); err == nil || !strings.Contains(err.Error(), "leerer Glob") {
		t.Fatalf("leerer exclude-Glob muss brechen, got %v", err)
	}
}

// resBody baut eine minimale gültige Config mit einem resolution-Eintrag. Es
// deklariert bewusst mehrere languages (config.Load prüft die Backend-Menge
// nicht — das tut extract), damit der resolution-Key-gegen-languages-Check
// (ADR-0016) nur bei absichtlich nicht-deklarierten Keys greift.
func resBody(entry string) string {
	return "version: 1\nlanguages:\n  go: [\"**/*.go\"]\n  cpp: [\"**/*.h\"]\n  kotlin: [\"**/*.kt\"]\n  typescript: [\"**/*.ts\"]\n  csharp: [\"**/*.cs\"]\nlayers:\n  core: [\"core/**\"]\nedges:\n  - {from: core, to: core}\nresolution:\n  " + entry + "\n"
}

func TestResolutionFixedRootValid(t *testing.T) { // AC-FA-CONF-001 / ADR-0016: fixed-root lädt + wird dekodiert
	m, err := New().Load(write(t, resBody(`kotlin: {mode: fixed-root, roots: ["src"], package_base: "com.x"}`)))
	if err != nil {
		t.Fatalf("fixed-root muss laden, got %v", err)
	}
	r := m.Resolution["kotlin"]
	if r.Mode != "fixed-root" || r.PackageBase != "com.x" || len(r.Roots) != 1 || r.Roots[0] != "src" {
		t.Fatalf("resolution nicht dekodiert: %+v", r)
	}
}

func TestResolutionReservedModeFailsClosed(t *testing.T) { // ADR-0016: reservierter mode (nur noch namespace, slice-022) -> Exit 2, Meldung nennt "reserviert"
	if _, err := New().Load(write(t, resBody(`csharp: {mode: namespace}`))); err == nil || !strings.Contains(err.Error(), "reserviert") {
		t.Fatalf("mode 'namespace' muss als reserviert brechen, got %v", err)
	}
}

func TestResolutionRelativeValid(t *testing.T) { // AC-FA-CONF-001 / ADR-0017: relative lädt + wird dekodiert
	m, err := New().Load(write(t, resBody(`typescript: {mode: relative}`)))
	if err != nil {
		t.Fatalf("mode relative muss laden (seit ADR-0017 gültig), got %v", err)
	}
	if r := m.Resolution["typescript"]; r.Mode != "relative" || len(r.Roots) != 0 || r.PackageBase != "" {
		t.Fatalf("relative nicht korrekt dekodiert: %+v", r)
	}
}

func TestResolutionRelativeRejectsRootsAndPackageBase(t *testing.T) { // ADR-0017: relative duldet kein roots/package_base (fail-closed)
	if _, err := New().Load(write(t, resBody(`typescript: {mode: relative, roots: ["src"]}`))); err == nil {
		t.Fatal("relative mit roots muss brechen (roots würden still ignoriert)")
	}
	if _, err := New().Load(write(t, resBody(`typescript: {mode: relative, package_base: "x"}`))); err == nil {
		t.Fatal("relative mit package_base muss brechen (würde still ignoriert)")
	}
}

func TestResolutionUndeclaredLanguageFailsClosed(t *testing.T) { // ADR-0016: resolution-Key ohne languages-Deklaration -> Exit 2 (kein stiller No-Op)
	if _, err := New().Load(write(t, resBody(`rust: {mode: path}`))); err == nil {
		t.Fatal("resolution für nicht deklarierte Sprache (rust) muss brechen — sonst Tippfehler = false-green")
	}
}

func TestResolutionPathWithRootsFailsClosed(t *testing.T) { // ADR-0016 (LOW): mode path duldet kein roots/package_base
	if _, err := New().Load(write(t, resBody(`go: {mode: path, roots: ["src"]}`))); err == nil {
		t.Fatal("mode: path mit roots muss brechen (roots würden still ignoriert)")
	}
}

func TestResolutionDegenerateFixedRootFailsClosed(t *testing.T) { // ADR-0016 (LOW): fixed-root ohne roots UND ohne package_base = No-Op -> Exit 2
	if _, err := New().Load(write(t, resBody(`go: {mode: fixed-root}`))); err == nil {
		t.Fatal("fixed-root ohne roots/package_base ist ein stiller No-Op und muss brechen")
	}
}

func TestResolutionEmptyRootFailsClosed(t *testing.T) { // ADR-0016 (LOW): leerer root -> Exit 2
	if _, err := New().Load(write(t, resBody(`cpp: {mode: fixed-root, roots: [""]}`))); err == nil {
		t.Fatal("leerer root muss brechen")
	}
}

func TestResolutionUnknownKeyFailsClosed(t *testing.T) { // ADR-0016 (F2): unbekannter Schlüssel im resolution-Eintrag -> Exit 2 (strict-decode)
	if _, err := New().Load(write(t, resBody(`go: {mode: path, bogus: 1}`))); err == nil {
		t.Fatal("unbekannter Schlüssel im resolution-Eintrag muss brechen (KnownFields)")
	}
}

func TestResolutionTrailingSlashRootNormalized(t *testing.T) { // ADR-0016 (LOW): "src/" wird zu "src" normalisiert
	m, err := New().Load(write(t, resBody(`cpp: {mode: fixed-root, roots: ["src/"]}`)))
	if err != nil || len(m.Resolution["cpp"].Roots) != 1 || m.Resolution["cpp"].Roots[0] != "src" {
		t.Fatalf("Trailing-Slash-Root muss zu 'src' normalisiert werden, got %v / %+v", err, m.Resolution)
	}
}

func TestResolutionUnknownModeFailsClosed(t *testing.T) { // ADR-0016: unbekannter mode -> Exit 2; Enum-Meldung nennt alle gültigen Modi (slice-022)
	_, err := New().Load(write(t, resBody(`go: {mode: bogus}`)))
	if err == nil {
		t.Fatal("unbekannter mode muss brechen (fail-closed)")
	}
	if !strings.Contains(err.Error(), "(path|fixed-root|relative)") {
		t.Fatalf("Enum-Meldung muss (path|fixed-root|relative) nennen, got %v", err)
	}
}

func TestResolutionPathEqualsOmitted(t *testing.T) { // ADR-0016: mode: path == weggelassen (beide -> mode path)
	m, err := New().Load(write(t, resBody(`go: {mode: path}`)))
	if err != nil || m.Resolution["go"].Mode != "path" {
		t.Fatalf("mode: path muss laden (mode=path), got %v / %+v", err, m.Resolution)
	}
	m2, err := New().Load(write(t, resBody(`go: {}`)))
	if err != nil || m2.Resolution["go"].Mode != "path" {
		t.Fatalf("resolution go: {} muss als mode=path laden, got %v / %+v", err, m2.Resolution)
	}
}

// kmpFlat is Config X from the belief-agent report: two roots sharing package_base
// with flat source-set globs. Pre-ADR-0022 the static guard rejected this at load;
// now the file-set-aware resolution ACCEPTS it (the phantom no longer wins by
// prefix) — the load half of slice-027's Fitness Function (AC4). Genuine same-FQN
// ambiguity is a scan-time concern (see cli_test.go E2E).
const kmpFlat = `version: 1
languages:
  kotlin: ["**/*.kt"]
layers:
  core: ["src/commonMain/**"]
  adapters: ["src/jvmMain/**"]
edges:
  - {from: adapters, to: core}
resolution:
  kotlin: {mode: fixed-root, roots: ["src/commonMain/kotlin/myapp", "src/jvmMain/kotlin/myapp"], package_base: "myapp"}
`

func TestResolutionMultiRootDisjointLoads(t *testing.T) { // AC-FA-CONF-001 / ADR-0022 (AC4): disjunkte Multi-Root-Config lädt (kein Ladezeit-Reject mehr)
	if _, err := New().Load(write(t, kmpFlat)); err != nil {
		t.Fatalf("disjunkte Multi-Root-Config muss laden (ADR-0022: statischer Guard entfällt), got %v", err)
	}
}

// --- slice-038: Layer-Tie-Break = Deklarationsreihenfolge (Konformität ADR-0013) ---

// TestLayerTieBreakUsesDeclarationOrder belegt end-to-end (über Load, NICHT LayerOf
// direkt — sonst wird der ordnungs-zerstörende Decode umgangen, genau die Blindstelle
// aus slice-038 §2), dass bei Literal-Präfix-Gleichstand die ZUERST DEKLARIERTE Schicht
// gewinnt. Die Namen sind bewusst so gewählt, dass die zuerst deklarierte NICHT die
// alphabetisch erste ist — so tötet der Test das faktisch alphabetische Alt-Verhalten.
func TestLayerTieBreakUsesDeclarationOrder(t *testing.T) { // ADR-0013 / slice-038
	const file = "app/orders/ports/repo.go" // matcht beide Globs; litPrefix beider = "app" (Gleichstand)
	mk := func(first, second string) string {
		return "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  " +
			first + ": [\"app/**\"]\n  " + second + ": [\"app/**/ports/**\"]\nedges:\n  - {from: " +
			first + ", to: " + second + "}\n"
	}
	// "zeta" zuerst deklariert, "alpha" zweitens: zeta > alpha alphabetisch -> nur die
	// Deklarationsreihenfolge kann zeta gewinnen lassen.
	m, err := New().Load(write(t, mk("zeta", "alpha")))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := core.LayerOf(file, m.Layers); got != "zeta" {
		t.Fatalf("Gleichstand muss die zuerst deklarierte 'zeta' liefern, got %q (Layers %+v)", got, m.Layers)
	}
	// Reihenfolge tauschen -> das Ergebnis flippt auf "alpha".
	m2, err := New().Load(write(t, mk("alpha", "zeta")))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := core.LayerOf(file, m2.Layers); got != "alpha" {
		t.Fatalf("nach Reihenfolge-Tausch muss 'alpha' gewinnen, got %q (Layers %+v)", got, m2.Layers)
	}
}

func TestDuplicateLayerNameFailsClosed(t *testing.T) { // slice-038 Review F-1: Node-Decode erkennt Duplikate nicht -> eigener Guard
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  core: [\"core/**\"]\n  core: [\"other/**\"]\nedges:\n  - {from: core, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error on duplicate layer name (fail-closed, Review F-1)")
	}
}

func TestLayersSequenceFailsClosed(t *testing.T) { // slice-038 Review F-2: Top-Level layers als Sequence -> Exit 2
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  - core\n  - adapters\nedges:\n  - {from: core, to: adapters}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for sequence layers block (Review F-2)")
	}
}

func TestLayersScalarFailsClosed(t *testing.T) { // slice-038 Review F-2: Top-Level layers als Scalar -> Exit 2
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers: nonsense\nedges:\n  - {from: a, to: b}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for scalar layers block (Review F-2)")
	}
}

func TestLayersEmptyMappingFailsClosed(t *testing.T) { // slice-038: layers: {} -> Pflichtblock Exit 2
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers: {}\nedges:\n  - {from: a, to: b}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for empty layers mapping")
	}
}

// TestLayersMergeKeyFailsClosed pinnt die einzige beobachtbare Verhaltensänderung des
// Node-Decodes (Review R-1): ein YAML-Merge-Key `<<` im layers-Block wird — anders als beim
// früheren map[string]yaml.Node-Decode — NICHT mehr expandiert, sondern als Schichtname "<<"
// gelesen und fail-closed abgewiesen (Exit 2, nicht silent-wrong). Dokumentierte Grenze
// (AC-QA-02); die Anker-Definition selbst scheitert ohnehin schon an der Top-Level-Strictness.
func TestLayersMergeKeyFailsClosed(t *testing.T) { // slice-038 Review R-1
	body := "version: 1\nlanguages:\n  go: [\"**/*.go\"]\nlayers:\n  <<: {core: [\"src/core/**\"]}\n  adapters: [\"src/adapters/**\"]\nedges:\n  - {from: adapters, to: core}\n"
	if _, err := New().Load(write(t, body)); err == nil {
		t.Fatal("expected error for a merge key in the layers block (R-1: fail-closed, not expanded)")
	}
}

// --- AC-FA-RULE-011: constructs-Block (ADR-0027) ----------------------------

func TestConstructsDecode(t *testing.T) { // AC-FA-CONF-001 happy: Skalar- und Listen-Zone
	body := valid + `constructs:
  - {pattern: 'dlopen\s*\(', match: regex, adapter: "adapters/plugin", composition_root: forbid}
  - {pattern: "dlsym(", adapter: ["adapters/plugin", "adapters/loader"]}
`
	m, err := New().Load(write(t, body))
	if err != nil {
		t.Fatalf("constructs-Block muss laden: %v", err)
	}
	if len(m.Constructs) != 2 {
		t.Fatalf("erwarte 2 Einträge, got %+v", m.Constructs)
	}
	if !m.Constructs[0].ForbidCompositionRoot || m.Constructs[0].Zones[0] != "adapters/plugin" {
		t.Fatalf("Eintrag 0 falsch dekodiert: %+v", m.Constructs[0])
	}
	if len(m.Constructs[1].Zones) != 2 || m.Constructs[1].ForbidCompositionRoot {
		t.Fatalf("Eintrag 1 falsch dekodiert: %+v", m.Constructs[1])
	}
	if !m.Constructs[0].Matches("  h = dlopen (p);") || m.Constructs[1].Matches("  dlopen(p);") {
		t.Fatal("Muster-Semantik (regex vs. substring) falsch übernommen")
	}
}

func TestNoConstructsBlock(t *testing.T) { // AC-FA-CONF-001 boundary: ohne Block keine Regel
	m, err := New().Load(write(t, valid))
	if err != nil {
		t.Fatalf("valid config failed: %v", err)
	}
	if m.Constructs != nil {
		t.Fatalf("ohne Block bleibt die Liste leer, got %+v", m.Constructs)
	}
}

func TestConstructsFailClosed(t *testing.T) { // AC-FA-CONF-001 negative: Exit 2 je Fehlerfall
	cases := map[string]string{
		"pattern fehlt":              `constructs:` + "\n" + `  - {adapter: "z"}` + "\n",
		"leeres pattern":             `constructs:` + "\n" + `  - {pattern: "", adapter: "z"}` + "\n",
		"adapter fehlt":              `constructs:` + "\n" + `  - {pattern: "dlopen("}` + "\n",
		"leerer adapter":             `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: ""}` + "\n",
		"leere adapter-Liste":        `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: []}` + "\n",
		"leerer Listen-Eintrag":      `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: ["a", ""]}` + "\n",
		"adapter kein Pfad":          `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: {a: b}}` + "\n",
		"unbekanntes match":          `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: "z", match: glob}` + "\n",
		"unbekanntes composition":    `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: "z", composition_root: maybe}` + "\n",
		"unkompilierbare Regex":      `constructs:` + "\n" + `  - {pattern: "dl(", adapter: "z", match: regex}` + "\n",
		"unbekannter Schlüssel":      `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: "z", zone: x}` + "\n",
		"unbekanntes strings":        `constructs:` + "\n" + `  - {pattern: "dlopen(", adapter: "z", strings: skip}` + "\n",
	}
	for name, block := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := New().Load(write(t, valid+block)); err == nil {
				t.Fatalf("erwarte fail-closed (Exit 2) für %s", name)
			}
		})
	}
}

// --- ADR-0033: forbidden_constructs fail-closed ------------------------------

// fcBase traegt eine Schicht MIT Rolle port (Namens-Inferenz `ports`) und eine
// mit Rolle domain (`core`) — beide Seiten des Entscheids in einer Fixture.
const fcBase = `version: 1
languages:
  go: ["**/*.go"]
layers:
  core: ["internal/core/**"]
  ports: ["internal/ports/**"]
  helpers: ["internal/helpers/**"]
edges:
  - {from: ports, to: core}
`

func TestForbiddenOnPortLayerLoads(t *testing.T) { // ADR-0033 Fall A: unveraendert
	m, err := New().Load(write(t, fcBase+"forbidden_constructs:\n  ports: [\"impl \"]\n"))
	if err != nil {
		t.Fatalf("Eintrag auf role=port muss laden: %v", err)
	}
	if len(m.Forbidden["ports"]) != 1 {
		t.Fatalf("Muster nicht dekodiert: %+v", m.Forbidden)
	}
}

// forbidden_constructs laedt an jeder Rolle, auch an einer Schicht ohne Rolle
// (AC-FA-RULE-014, ADR-0049 — loest Punkt 2 von ADR-0033 ab).
func TestForbiddenLoadsAtEveryRole(t *testing.T) {
	m, err := New().Load(write(t, fcBase+"forbidden_constructs:\n  core: [\"impl \"]\n  helpers: [\"x\"]\n"))
	if err != nil {
		t.Fatalf("Eintraege an domain und ohne Rolle muessen laden: %v", err)
	}
	if len(m.Forbidden["core"]) != 1 || len(m.Forbidden["helpers"]) != 1 {
		t.Fatalf("Muster nicht dekodiert: %+v", m.Forbidden)
	}
}

func TestForbiddenRejectsUnknownLayer(t *testing.T) { // ADR-0033 Fall C: Tippfehler
	_, err := New().Load(write(t, fcBase+"forbidden_constructs:\n  portz: [\"impl \"]\n"))
	if err == nil {
		t.Fatal("unbekannte Schicht muss brechen, war still")
	}
	if !strings.Contains(err.Error(), "unbekannte Schicht") || !strings.Contains(err.Error(), `"portz"`) {
		t.Fatalf("Meldung nennt den Tippfehler nicht: %v", err)
	}
}

func TestForbiddenRejectsEmptyPattern(t *testing.T) { // ADR-0033 Fall D
	_, err := New().Load(write(t, fcBase+"forbidden_constructs:\n  ports: [\"\"]\n"))
	if err == nil {
		t.Fatal("leeres Muster muss brechen, war still")
	}
	if !strings.Contains(err.Error(), "leeres Muster") {
		t.Fatalf("Meldung unerwartet: %v", err)
	}
}

func TestForbiddenRejectsEmptyList(t *testing.T) { // ADR-0033 Fall E
	_, err := New().Load(write(t, fcBase+"forbidden_constructs:\n  ports: []\n"))
	if err == nil {
		t.Fatal("leere Musterliste muss brechen, war still")
	}
	if !strings.Contains(err.Error(), "leere Musterliste") {
		t.Fatalf("Meldung unerwartet: %v", err)
	}
}

// Bei zwei Fehlern muss immer derselbe zuerst gemeldet werden, sonst haengt die
// Meldung an der Map-Iterationsreihenfolge (SPEC-DET-001).
func TestForbiddenErrorIsDeterministic(t *testing.T) { // AC-QA-01
	// EINE Datei, mehrfach geladen: ein zweites write() haette ein anderes
	// TempDir und damit einen anderen Pfad im Fehlertext — der Test haette die
	// Map-Reihenfolge nie geprueft, sondern seine eigene Fixture.
	p := write(t, fcBase+"forbidden_constructs:\n  core: [\"\"]\n  zzz: [\"b\"]\n")
	first := ""
	for i := 0; i < 8; i++ {
		_, err := New().Load(p)
		if err == nil {
			t.Fatal("erwartet Fehler")
		}
		if first == "" {
			first = err.Error()
		} else if err.Error() != first {
			t.Fatalf("Meldung nicht stabil:\n%s\n%s", first, err.Error())
		}
	}
	if !strings.Contains(first, `"core"`) {
		t.Fatalf("sortiert muss core vor zzz kommen: %s", first)
	}
}

// Ohne den Block bleibt alles wie zuvor — die Validierung darf keine
// Konfiguration brechen, die den Block gar nicht nutzt (der gemessene Bestand).
func TestForbiddenAbsentBlockUnchanged(t *testing.T) {
	if _, err := New().Load(write(t, fcBase)); err != nil {
		t.Fatalf("Config ohne den Block muss laden: %v", err)
	}
}

const shapesBase = valid + `shapes:
  - files: ["mod/build.gradle.kts"]
    dialect: kotlin
    mode: allow-statements
    allow:
      - 'plugins { kotlin("jvm") }'
      - {pattern: 'kotlin\{jvmToolchain\(\d+\)\}', match: regex}
`

func TestShapesDecode(t *testing.T) { // AC-FA-RULE-012, SPEC-CONF-001
	m, err := New().Load(write(t, shapesBase))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Shapes) != 1 || len(m.Shapes[0].Allow) != 2 || !m.Shapes[0].Allow[1].Regex || m.Shapes[0].Allow[0].Line == 0 {
		t.Fatalf("shapes: %+v", m.Shapes)
	}
}

func TestShapesDecodeFailClosed(t *testing.T) { // AC-FA-RULE-012 negative: Exit 2
	cases := map[string]string{
		"unbekannter Schluessel": strings.Replace(shapesBase, "mode: allow-statements", "mode: allow-statements\n    ignore: [version-literals]", 1),
		"allow-Objekt-Schluessel": strings.Replace(shapesBase, "match: regex}", "match: regex, flags: i}", 1),
		"allow-Liste statt String": strings.Replace(shapesBase, `- 'plugins { kotlin("jvm") }'`, `- [a, b]`, 1),
		"expect aus der Wurzel": strings.Replace(shapesBase, "mode: allow-statements", "mode: allow-statements\n    expect: ../x.kts", 1),
		"exact mit allow":       strings.Replace(shapesBase, "mode: allow-statements", "mode: exact\n    expect: s.kts", 1),
		"unused unbekannt":      strings.Replace(shapesBase, "mode: allow-statements", "mode: allow-statements\n    unused: warn", 1),
		"leeres files":          strings.Replace(shapesBase, `files: ["mod/build.gradle.kts"]`, `files: []`, 1),
	}
	for name, body := range cases {
		if _, err := New().Load(write(t, body)); err == nil {
			t.Errorf("%s: Exit-2-Fehler erwartet", name)
		}
	}
}

// allowed_imports: Strings und {pattern, match: regex} laden; jeder fail-closed-
// Fall ist ein Ladefehler mit dem Grund in der Meldung (AC-FA-RULE-014 Negative).
func TestAllowedImportsDecode(t *testing.T) {
	m, err := New().Load(write(t, fcBase+"allowed_imports:\n  core: [\"strings\", \"java.util.\", {pattern: 'kotlinx\\.serialization\\..*', match: regex}]\n"))
	if err != nil {
		t.Fatalf("gueltiger Block muss laden: %v", err)
	}
	if got := m.AllowedImports["core"]; len(got) != 3 || !got[2].Matches("kotlinx.serialization.Serializable") || got[2].Matches("kotlinx.coroutines.Job") {
		t.Fatalf("Eintraege nicht wie erwartet: %+v", got)
	}
	for name, c := range map[string][2]string{
		"Schicht":    {"  zzz: [\"x\"]\n", "unbekannte Schicht"},
		"leer":       {"  core: []\n", "leere Liste"},
		"Eintrag":    {"  core: [\"\"]\n", "leerer Eintrag"},
		"ohne match": {"  core: [{pattern: x}]\n", "match muss regex sein"},
		"match":      {"  core: [{pattern: x, match: substring}]\n", "match muss regex sein"},
		"Schluessel": {"  core: [{pattern: x, match: regex, zone: y}]\n", "unbekannter Schlüssel"},
		"Regex":      {"  core: [{pattern: 'a(', match: regex}]\n", "Regex"},
		"umhuellt":   {"  core: [{pattern: '\\Qa', match: regex}]\n", "umhüllt"},
		"fuer sich":  {"  core: [{pattern: 'a)|(b', match: regex}]\n", "Regex \"a)|(b\""},
		"doppelt":    {"  core: [{pattern: x, pattern: fmt, match: regex}]\n", "doppelter Schlüssel"},
		"null":       {"  core: [{pattern: ~, match: regex}]\n", "pattern muss ein String sein"},
		"Zahl im Obj": {"  core: [{pattern: 1.5, match: regex}]\n", "pattern muss ein String sein"},
		"Liste":      {"  core: [{pattern: [fmt], match: regex}]\n", "pattern muss ein String sein"},
		"Zahl":       {"  core: [42]\n", "kein String"},
	} {
		_, err := New().Load(write(t, fcBase+"allowed_imports:\n"+c[0]))
		if err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: Fehler mit %q erwartet, got %v", name, c[1], err)
		}
	}
}

// qualified_names (AC-FA-EXTRACT-003, ADR-0050): [kotlin] loads; every
// fail-closed case is an error naming the key; absent is false.
func TestQualifiedNames(t *testing.T) {
	kt := strings.Replace(fcBase, `go: ["**/*.go"]`, `kotlin: ["**/*.kt"]`, 1)
	m, err := New().Load(write(t, kt+"qualified_names: [kotlin]\n"))
	if err != nil || !m.QualifiedNames {
		t.Fatalf("qualified_names: [kotlin] laden: m=%v err=%v", m.QualifiedNames, err)
	}
	if m, err := New().Load(write(t, kt)); err != nil || m.QualifiedNames {
		t.Fatalf("ohne Schlüssel: false erwartet, got %v %v", m.QualifiedNames, err)
	}
	for name, c := range map[string][2]string{
		"java":         {kt + "qualified_names: [java]\n", `Sprache "java"`},
		"leer":         {kt + "qualified_names: []\n", "nicht leere Liste"},
		"skalar":       {kt + "qualified_names: kotlin\n", "nicht leere Liste"},
		"objekt":       {kt + "qualified_names: {kotlin: true}\n", "nicht leere Liste"},
		"kein kotlin":  {fcBase + "qualified_names: [kotlin]\n", "kotlin wird nicht gescannt"},
		"verschachtelt": {kt + "qualified_names: [[kotlin]]\n", "nicht unterstützt"},
	} {
		_, err := New().Load(write(t, c[0]))
		if err == nil || !strings.Contains(err.Error(), "qualified_names") || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: Fehler mit %q erwartet, got %v", name, c[1], err)
		}
	}
}

// TestCoverageAndStrict — AC-FA-RULE-016: coverage: fail and strict load; the
// listed other values and strict without roots are load errors (Exit 2 in the
// CLI, ADR-0052 point 4); each roots entry keeps its line and its spelling.
func TestCoverageAndStrict(t *testing.T) {
	kt := strings.Replace(fcBase, `go: ["**/*.go"]`, `kotlin: ["**/*.kt"]`, 1)
	res := "resolution:\n  kotlin:\n    mode: fixed-root\n    strict: %s\n    roots:\n      - ./a/\n      - b\n"
	m, err := New().Load(write(t, kt+"coverage: fail\n"+fmt.Sprintf(res, "true")))
	if err != nil || !m.Coverage {
		t.Fatalf("laden: coverage=%v err=%v", m.Coverage, err)
	}
	rc := m.Resolution["kotlin"]
	if !rc.Strict || !reflect.DeepEqual(rc.RootsRaw, []string{"./a/", "b"}) || !reflect.DeepEqual(rc.RootLines, []int{16, 17}) ||
		!reflect.DeepEqual(rc.Roots, []string{"./a", "b"}) {
		t.Fatalf("strict/roots: %+v", rc)
	}
	for v, on := range map[string]bool{"false": false, "False": false, "True": true, "TRUE": true} {
		m, err := New().Load(write(t, kt+fmt.Sprintf(res, v)))
		if err != nil || m.Resolution["kotlin"].Strict != on {
			t.Fatalf("strict: %s: Strict=%v erwartet, got %v err %v", v, on, m.Resolution["kotlin"].Strict, err)
		}
	}
	if m, _ := New().Load(write(t, kt)); m.Coverage {
		t.Fatal("ohne Schlüssel: coverage aus erwartet")
	}
	for name, c := range map[string][2]string{
		"coverage warn":   {kt + "coverage: warn\n", "coverage: ungültiger Wert"},
		"coverage leer":   {kt + "coverage:\n", "coverage: ungültiger Wert"},
		"coverage null":   {kt + "coverage: ~\n", "coverage: ungültiger Wert"},
		"coverage Liste":  {kt + "coverage: [fail]\n", "coverage: ungültiger Wert"},
		"strict zitiert":  {kt + fmt.Sprintf(res, `"true"`), "strict: ungültiger Wert"},
		"strict yes":      {kt + fmt.Sprintf(res, "yes"), "strict: ungültiger Wert"},
		"strict leer":     {kt + fmt.Sprintf(res, ""), "strict: ungültiger Wert"},
		"strict null":     {kt + fmt.Sprintf(res, "null"), "strict: ungültiger Wert"},
		"strict Liste":    {kt + fmt.Sprintf(res, "[true]"), "strict: ungültiger Wert"},
		"strict Tag zitiert": {kt + fmt.Sprintf(res, `!!bool "true"`), "strict: ungültiger Wert"},
		"strict Tag yes":  {kt + fmt.Sprintf(res, "!!bool yes"), "strict: ungültiger Wert"},
		"strict Tag 1":    {kt + fmt.Sprintf(res, "!!bool 1"), "strict: ungültiger Wert"},
		"strict Tag leer": {kt + fmt.Sprintf(res, `!!bool ""`), "strict: ungültiger Wert"},
		"strict Tag str":  {kt + fmt.Sprintf(res, "!!str true"), "strict: ungültiger Wert"},
		"roots Skalar":    {kt + "resolution:\n  kotlin: {mode: fixed-root, roots: src}\n", "cannot unmarshal"},
		"roots Mapping":   {kt + "resolution:\n  kotlin: {mode: fixed-root, roots: {a: b}}\n", "cannot unmarshal"},
		"strict ohne roots": {kt + "resolution:\n  kotlin: {mode: fixed-root, package_base: x, strict: true}\n", "braucht mode fixed-root mit roots"},
		"strict path":     {kt + "resolution:\n  kotlin: {mode: path, strict: true}\n", "braucht mode fixed-root mit roots"},
		"strict relative": {kt + "resolution:\n  kotlin: {mode: relative, strict: true}\n", "braucht mode fixed-root mit roots"},
	} {
		if _, err := New().Load(write(t, c[0])); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: Fehler mit %q erwartet, got %v", name, c[1], err)
		}
	}
	if _, err := New().Load(write(t, kt+"resolution:\n  kotlin: {mode: path, strict: false}\n")); err != nil {
		t.Fatalf("strict: false bei mode path muss laden: %v", err)
	}
	// a null entry is dropped from values and lines alike; an alias keeps its own line
	nul := kt + "resolution:\n  kotlin:\n    mode: fixed-root\n    roots:\n      - ~\n      - &r a\n      -\n      - *r\n      - &n ~\n      - *n\n"
	m, err = New().Load(write(t, nul))
	if rc := m.Resolution["kotlin"]; err != nil || !reflect.DeepEqual(rc.RootsRaw, []string{"a", "a"}) || !reflect.DeepEqual(rc.RootLines, []int{15, 17}) {
		t.Fatalf("Null-Eintrag: %+v err %v", m.Resolution["kotlin"], err)
	}
}

// TestConstructsStrings — AC-FA-RULE-011 (strings, ADR-0053): ignore sets the
// switch, match and the absent key leave it off.
func TestConstructsStrings(t *testing.T) {
	for v, want := range map[string]bool{"": false, ", strings: match": false, ", strings: ignore": true} {
		m, err := New().Load(write(t, valid+"constructs:\n  - {pattern: \"dlopen(\", adapter: \"z\""+v+"}\n"))
		if err != nil || len(m.Constructs) != 1 || m.Constructs[0].IgnoreStrings != want {
			t.Fatalf("%q: got %+v err %v", v, m.Constructs, err)
		}
	}
}

// TestTargetByFile — AC-FA-CONF-001 (ADR-0054 point 1): target_by_file loads
// as an unquoted true or false in any case, only with mode fixed-root (roots
// are not needed); every other value or mode is a load error (Exit 2 in the CLI).
func TestTargetByFile(t *testing.T) {
	kt := strings.Replace(fcBase, `go: ["**/*.go"]`, `kotlin: ["**/*.kt"]`, 1)
	res := "resolution:\n  kotlin:\n    mode: fixed-root\n    package_base: dev.example\n    target_by_file: %s\n"
	for v, on := range map[string]bool{"true": true, "True": true, "TRUE": true, "false": false, "False": false} {
		m, err := New().Load(write(t, kt+fmt.Sprintf(res, v)))
		if err != nil || m.Resolution["kotlin"].TargetByFile != on {
			t.Fatalf("target_by_file: %s: %v erwartet, got %v err %v", v, on, m.Resolution["kotlin"].TargetByFile, err)
		}
	}
	if m, err := New().Load(write(t, kt+"resolution:\n  kotlin: {mode: fixed-root, package_base: x}\n")); err != nil || m.Resolution["kotlin"].TargetByFile {
		t.Fatalf("ohne Schlüssel: aus erwartet, got %+v err %v", m.Resolution["kotlin"], err)
	}
	for name, c := range map[string][2]string{
		"zitiert":  {kt + fmt.Sprintf(res, `"true"`), "target_by_file: ungültiger Wert"},
		"yes":      {kt + fmt.Sprintf(res, "yes"), "target_by_file: ungültiger Wert"},
		"leer":     {kt + fmt.Sprintf(res, ""), "target_by_file: ungültiger Wert"},
		"null":     {kt + fmt.Sprintf(res, "~"), "target_by_file: ungültiger Wert"},
		"Liste":    {kt + fmt.Sprintf(res, "[true]"), "target_by_file: ungültiger Wert"},
		"Tag yes":  {kt + fmt.Sprintf(res, "!!bool yes"), "target_by_file: ungültiger Wert"},
		"Alias":    {kt + "resolution:\n  kotlin:\n    mode: fixed-root\n    package_base: x\n    strict: &s false\n    target_by_file: *s\n", "target_by_file: ungültiger Wert"},
		"path":     {kt + "resolution:\n  kotlin: {mode: path, target_by_file: true}\n", "target_by_file: true braucht mode fixed-root"},
		"relative": {kt + "resolution:\n  kotlin: {mode: relative, target_by_file: true}\n", "target_by_file: true braucht mode fixed-root"},
		"ohne mode": {kt + "resolution:\n  kotlin: {target_by_file: true}\n", "target_by_file: true braucht mode fixed-root"},
	} {
		if _, err := New().Load(write(t, c[0])); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: Fehler mit %q erwartet, got %v", name, c[1], err)
		}
	}
	if _, err := New().Load(write(t, kt+"resolution:\n  kotlin: {mode: path, target_by_file: false}\n")); err != nil {
		t.Fatalf("target_by_file: false bei mode path muss laden: %v", err)
	}
}
