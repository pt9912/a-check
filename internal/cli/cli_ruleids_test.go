package cli_test

import (
	"strings"
	"testing"
)

// idCfg is the layer set of the example table in ADR-0055; %-free so that the
// cases append their blocks.
const idCfg = `version: 1
languages:
  go: ["**/*.go"]
layers:
  domain:       {globs: ["domain/**"], role: domain}
  app-internal: {globs: ["appint/**"], role: domain}
  ports:        {globs: ["ports/**"], role: port}
  app:          {globs: ["app/**"], role: app}
  rules:        {globs: ["rules/**"], role: app}
  persistence:  {globs: ["persistence/**"], role: adapter}
edges:
  - {from: app, to: ports}
`

const (
	appLeak  = "app/leak.go"      // app -> persistence: app-impurity
	persLeak = "persistence/p.go" // persistence -> app-internal: wrong-direction
)

func goFile(imp string) string { return "package p\n\nimport \"" + imp + "\"\n" }

func shapesBlock(first, second string) string {
	entry := func(id string) string {
		return "  - {files: [\"m.kts\"], dialect: kotlin, mode: allow-statements, allow: [\"a()\"]" + id + "}\n"
	}
	return "shapes:\n" + entry(first) + entry(second)
}

// TestRuleIDs_Table — the text rows of the example table (ADR-0055), one case
// per row: the finding line ends in the suffix.
func TestRuleIDs_Table(t *testing.T) {
	sql := "tech:\n  - {pattern: sqllib, adapter: persistence, id: T-01}\n"
	hash := "constructs:\n  - {pattern: danger, adapter: persistence, id: C-01}\n"
	const kts = "m.kts"
	cases := []struct{ name, cfg, file, body, want string }{
		{"1 Rolle", "rule_ids:\n  - {from: app, to: adapter, id: R-01}\n", appLeak, goFile("x/persistence"),
			"app-impurity: Application importiert x/persistence [id=R-01 quelle=app ziel=persistence]"},
		{"2 Schicht", "rule_ids:\n  - {from: persistence, to: app-internal, id: R-07}\n", persLeak, goFile("x/appint"),
			"wrong-direction: persistence -> app-internal (x/appint) [id=R-07 quelle=persistence ziel=app-internal]"},
		{"3 leer", "rule_ids:\n  - {from: app, to: adapter, id: R-01}\n" + strings.Replace(hash, ", id: C-01", "", 1), "loose.go", "package p\n\nvar danger = 1\n",
			"construct-leak: Konstrukt danger außerhalb persistence [id=- quelle=- ziel=-]"},
		{"4 erster gewinnt", "rule_ids:\n  - {rule: wrong-direction, id: A}\n  - {from: persistence, id: B}\n", persLeak, goFile("x/appint"), "[id=A quelle=persistence ziel=app-internal]"},
		{"4 umgekehrt", "rule_ids:\n  - {from: persistence, id: B}\n  - {rule: wrong-direction, id: A}\n", persLeak, goFile("x/appint"), "[id=B quelle=persistence ziel=app-internal]"},
		{"5 Schicht vor Rolle", "rule_ids:\n  - {from: app, id: A}\n", "rules/r.go", goFile("x/persistence"), "[id=- quelle=rules ziel=persistence]"},
		{"6 Eintrag vor rule_ids", sql + "rule_ids:\n  - {rule: tech-leak, id: A}\n", "loose.go", goFile("sqllib"), "[id=T-01 quelle=- ziel=-]"},
		{"7 Reinheit ohne tech-id", sql, "domain/d.go", goFile("sqllib"), "core-impurity: Kern importiert sqllib [id=- quelle=domain ziel=-]"},
		{"8 leere Quelle", "rule_ids:\n  - {from: app, id: A}\n", "loose.go", goFile("x/domain"), "[id=- quelle=- ziel=domain]"},
		{"9 leeres Ziel", "allowed_imports:\n  ports: [\"fmt\"]\nrule_ids:\n  - {to: adapter, id: A}\n", "ports/p.go", goFile("os"), "[id=- quelle=ports ziel=-]"},
		{"12 Regel aus", "rule_ids:\n  - {rule: cycle, id: A}\n", appLeak, goFile("x/persistence"), "[id=- quelle=app ziel=persistence]"},
		{"17 zuerst deklariert", shapesBlock(", id: S-2", ", id: S-1"), kts, "b()\n", "m.kts:1: shape-unlisted: b() [id=S-2 quelle=- ziel=-]"},
		{"18 erster ohne id", shapesBlock("", ", id: S-2") + "rule_ids:\n  - {rule: shape-unlisted, id: A}\n", kts, "b()\n", "[id=A quelle=- ziel=-]"},
		{"19 alle Felder", "rule_ids:\n  - {from: app, to: ports, id: A}\n", appLeak, goFile("x/persistence"), "[id=- quelle=app ziel=persistence]"},
		{"20 auch rule", "rule_ids:\n  - {rule: tech-leak, from: app, id: A}\n", appLeak, goFile("x/persistence"), "[id=- quelle=app ziel=persistence]"},
		{"21 Rückfall tech", strings.Replace(sql, ", id: T-01", "", 1) + "rule_ids:\n  - {rule: tech-leak, id: T}\n", "loose.go", goFile("sqllib"), "[id=T quelle=- ziel=-]"},
		{"21 Rückfall constructs", strings.Replace(hash, ", id: C-01", "", 1) + "rule_ids:\n  - {rule: construct-leak, id: C}\n", "app/c.go", "package p\n\nvar danger = 1\n", "[id=C quelle=app ziel=-]"},
		{"21 Rückfall shapes", shapesBlock("", "") + "rule_ids:\n  - {rule: shape-unlisted, id: S}\n", kts, "b()\n", "[id=S quelle=- ziel=-]"},
		{"22 constructs", hash + "rule_ids:\n  - {rule: construct-leak, id: A}\n", "app/c.go", "package p\n\nvar danger = 1\n", "[id=C-01 quelle=app ziel=-]"},
		{"Kennung nur an constructs", hash, "app/c.go", "package p\n\nvar danger = 1\n", "[id=C-01 quelle=app ziel=-]"},
		{"Datei ohne Schicht", "coverage: fail\nrule_ids:\n  - {rule: layer-unassigned, id: A}\n", "loose.go", "package p\n", "[id=A quelle=- ziel=-]"},
		{"Wurzel ohne Datei", "resolution:\n  go: {mode: fixed-root, package_base: x, roots: [gone], strict: true}\nrule_ids:\n  - {rule: root-unmatched, id: A}\n", "app/a.go", "package p\n", "[id=A quelle=- ziel=-]"},
		{"25 Rolle ausgeschlossen", "rule_ids:\n  - {rule: core-impurity, from: app, id: A}\n", appLeak, goFile("x/persistence"), "[id=- quelle=app ziel=persistence]"},
	}
	for _, c := range cases {
		code, out, errs := runCycles(t, idCfg+c.cfg, map[string]string{c.file: c.body})
		if code != 1 || strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, c.want+"\n") || !strings.Contains(errs, "gesamt: 1 Befund(e)\n") {
			t.Errorf("%s: exit %d\nout  %q\nwant …%q\nerr %q", c.name, code, out, c.want, errs)
		}
	}
}

// TestRuleIDs_EveryLine — one id in the configuration gives EVERY finding line
// the suffix; the count lines and notices stay as they are.
func TestRuleIDs_EveryLine(t *testing.T) {
	tree := func() map[string]string {
		return map[string]string{appLeak: goFile("x/persistence"), persLeak: goFile("x/appint"), "loose.go": "package p\n"}
	}
	_, plain, plainErr := runCycles(t, idCfg, tree())
	_, tagged, taggedErr := runCycles(t, idCfg+"rule_ids:\n  - {to: adapter, id: R-01}\n", tree())
	if strings.Contains(plain, "[id=") || strings.Count(plain, "\n") != 2 {
		t.Fatalf("ohne Kennung kein Anhängsel, zwei Befunde: %q", plain)
	}
	want := strings.NewReplacer("x/persistence\n", "x/persistence [id=R-01 quelle=app ziel=persistence]\n",
		"(x/appint)\n", "(x/appint) [id=- quelle=persistence ziel=app-internal]\n").Replace(plain)
	if tagged != want || taggedErr != plainErr {
		t.Fatalf("out %q\nwant %q\nerr %q\nwant %q", tagged, want, taggedErr, plainErr)
	}
}

// TestRuleIDs_LayerNameOneLine — a layer name is a free YAML key; a line break
// in it must not break the finding line.
func TestRuleIDs_LayerNameOneLine(t *testing.T) {
	src := strings.Replace(idCfg, "  app:          {", "  \"a\\nb\":       {", 1)
	src = strings.Replace(src, "{from: app, to: ports}", "{from: rules, to: ports}", 1)
	tgt := strings.Replace(idCfg, "  persistence:  {", "  \"p\\nq\":       {", 1)
	for cfgText, want := range map[string]string{
		src: ` [id=R quelle=a\nb ziel=persistence]` + "\n",
		tgt: ` [id=R quelle=app ziel=p\nq]` + "\n",
	} {
		_, out, errs := runCycles(t, cfgText+"rule_ids:\n  - {to: adapter, id: R}\n", map[string]string{appLeak: goFile("x/persistence")})
		if !strings.HasSuffix(out, want) || strings.Count(out, "\n") != 1 {
			t.Errorf("out %q want …%q err %q", out, want, errs)
		}
	}
}

// TestRuleIDs_ConfigErrors — rows 10, 11 and 24: exit 2, nothing on stdout, and
// a message that names the entry and the error.
func TestRuleIDs_ConfigErrors(t *testing.T) {
	list := func(e string) string { return "rule_ids:\n  - {rule: cycle, id: ok}\n  - " + e + "\n" }
	tech := func(id string) string { return "tech:\n  - {pattern: sqllib, adapter: persistence, " + id + "}\n" }
	cases := []struct{ name, cfg, want string }{
		{"to nie", list("{rule: construct-leak, to: app, id: A}"), "rule_ids[1]: die Regel construct-leak trägt nie eine Zielschicht"},
		{"from nie", list("{rule: root-unmatched, from: app, id: A}"), "rule_ids[1]: die Regel root-unmatched trägt nie eine Quellschicht"},
		{"Regel", list("{rule: tech-leek, id: A}"), `rule_ids[1]: unbekannte Regel "tech-leek"`},
		{"from", list("{from: ap, id: A}"), `rule_ids[1]: "ap" ist weder Schicht noch Rolle`},
		{"to", list("{to: ap, id: A}"), `rule_ids[1]: "ap" ist weder Schicht noch Rolle`},
		{"nur id", list("{id: A}"), "rule_ids[1]: mindestens eines von from, to, rule fehlt"},
		{"ohne id", list("{from: app}"), "rule_ids[1]: id fehlt"},
		{"Zahl", list("{from: app, id: 7}"), `rule_ids[1]: id "7" ungültig`},
		{"leere id", list(`{from: app, id: ""}`), `rule_ids[1]: id "" ungültig`},
		{"null id", list("{from: app, id: }"), `rule_ids[1]: id "" ungültig`},
		{"Leerzeichen", list(`{from: app, id: "R 1"}`), `rule_ids[1]: id "R 1" ungültig`},
		{"Liste als id", list("{from: app, id: [A]}"), "rule_ids[1]: id"},
		{"leeres from", list(`{from: "", id: A}`), "rule_ids[1]: from muss ein nicht leerer String sein"},
		{"Zahl als rule", list("{rule: 1, id: A}"), "rule_ids[1]: rule muss ein nicht leerer String sein"},
		{"Liste als to", list("{to: [app], id: A}"), "rule_ids[1]: to muss ein nicht leerer String sein"},
		{"Alias", "rule_ids:\n  - {from: &a app, id: A}\n  - {from: *a, id: B}\n", "rule_ids[1]: from: der YAML-Alias *a zählt nicht als Wert"},
		{"Alias als id", "rule_ids:\n  - {from: &k app, id: *k}\n", "rule_ids[0]: id: der YAML-Alias *k zählt nicht als Wert"},
		{"doppelt", list("{from: app, from: ports, id: A}"), `rule_ids[1]: doppelter Schlüssel "from"`},
		{"doppelte id", list("{from: app, id: A, id: B}"), `rule_ids[1]: doppelter Schlüssel "id"`},
		{"unbekannt", list("{from: app, id: A, note: x}"), `rule_ids[1]: unbekannter Schlüssel "note"`},
		{"kein Objekt", list("app"), "rule_ids[1]: erwartet ein Objekt"},
		{"leere Liste", "rule_ids: []\n", "rule_ids: erwartet eine nicht leere Liste"},
		{"null", "rule_ids:\n", "rule_ids: erwartet eine nicht leere Liste"},
		{"Objekt statt Liste", "rule_ids: {from: app, id: A}\n", "rule_ids: erwartet eine nicht leere Liste"},
		{"tech null", tech("id: "), `tech-Muster "sqllib": id "" ungültig`},
		{"tech Zahl", tech("id: 7"), `tech-Muster "sqllib": id "7" ungültig`},
		{"constructs leer", "constructs:\n  - {pattern: x, adapter: app, id: \"\"}\n", `constructs-Muster "x": id "" ungültig`},
		{"shapes null", shapesBlock("", ", id: "), `shapes[1]: id "" ungültig`},
	}
	for _, c := range cases {
		code, out, errs := runCycles(t, idCfg+c.cfg, map[string]string{appLeak: goFile("x/persistence")})
		if code != 2 || out != "" || !strings.Contains(errs, ".a-check.yml: "+c.want) {
			t.Errorf("%s: exit %d out %q\nerr  %q\nwant %q", c.name, code, out, errs, c.want)
		}
	}
}
