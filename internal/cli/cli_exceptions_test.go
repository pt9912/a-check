package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/pt9912/a-check/internal/cli"
)

// The tree of the example table in ADR-0056: two app-impurity findings below
// app/ with different symbols; db.go sorts before leak.go.
const (
	exDB       = "app/db.go"
	exLeak     = "app/leak.go"
	symDB      = "x/persistence/conn"
	symRepo    = "x/persistence/repo"
	dbLine     = "app/db.go:3: app-impurity: Application importiert x/persistence/conn"
	leakLine   = "app/leak.go:3: app-impurity: Application importiert x/persistence/repo"
	coveredEX1 = " [gedeckt durch EX-1 bis 2027-01-31]"
	lastDay    = "2027-01-31"
	dayAfter   = "2027-02-01"
)

func exTree() map[string]string {
	return map[string]string{exDB: goFile(symDB), exLeak: goFile(symRepo)}
}

// exEntry is one complete entry; more holds further keys, each with a leading ", ".
func exEntry(id, rule, scope, expires, more string) string {
	return fmt.Sprintf("  - {id: %s, rule: %s, scope: %q, owner: team, reason: Umbau, approved_by: arch, expires: %s%s}\n", id, rule, scope, expires, more)
}

func exApp(id, scope, more string) string { return exEntry(id, "app-impurity", scope, lastDay, more) }

func exBlock(entries ...string) string { return "exceptions:\n" + strings.Join(entries, "") }

// exLineNo is the line of the n-th entry of a block right behind idCfg.
func exLineNo(n int) string { return fmt.Sprintf(".a-check.yml:%d: ", strings.Count(idCfg, "\n")+2+n) }

// TestExceptions_Text — the rows of the example table whose result shows in the
// text form: stdout and stderr are compared as a whole.
func TestExceptions_Text(t *testing.T) {
	const unused = "exception-unused: Ausnahme EX-1 trifft keinen Befund: "
	expired := exLineNo(0) + "exception-expired: Ausnahme EX-1 galt bis 2027-01-31 (team): Umbau"
	bothOpen := dbLine + "\n" + leakLine
	cases := []struct {
		name, cfg, day string
		code           int
		out, sum       string
	}{
		{"1 letzter Tag", exBlock(exApp("EX-1", "app/**", "")), lastDay, 0, dbLine + coveredEX1 + "\n" + leakLine + coveredEX1, "gesamt: 0 Befund(e)\nausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"2 abgelaufen", exBlock(exApp("EX-1", "app/**", "")), dayAfter, 1, expired + "\n" + bothOpen, "app-impurity: 2\nexception-expired: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-02-01"},
		{"3 Symbol", exBlock(exApp("EX-1", "app/**", ", symbol: "+symRepo)), lastDay, 1, dbLine + "\n" + leakLine + coveredEX1, "app-impurity: 1\ngesamt: 1 Befund(e)\nausnahmen: 1 deklariert, 1 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"4 enger Scope", exBlock(exApp("EX-1", exLeak, "")), lastDay, 1, dbLine + "\n" + leakLine + coveredEX1, "app-impurity: 1\ngesamt: 1 Befund(e)\nausnahmen: 1 deklariert, 1 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"5 fremder Scope", exBlock(exApp("EX-1", "domain/**", "")), lastDay, 1, exLineNo(0) + unused + "app-impurity in domain/**\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"6 abgelaufen und ungenutzt", exBlock(exApp("EX-1", "domain/**", "")), dayAfter, 1, expired + "\n" + bothOpen, "app-impurity: 2\nexception-expired: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-02-01"},
		{"7 andere Regel", exBlock(exEntry("EX-1", "core-impurity", "app/**", lastDay, "")), lastDay, 1, exLineNo(0) + unused + "core-impurity in app/**\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"8 zuerst deklariert", exBlock(exApp("EX-2", "app/**", ""), exApp("EX-1", exLeak, "")), lastDay, 0,
			strings.ReplaceAll(dbLine+coveredEX1+"\n"+leakLine+coveredEX1, "EX-1", "EX-2"), "gesamt: 0 Befund(e)\nausnahmen: 2 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"9 abgelaufen vor gültig", exBlock(exEntry("EX-1", "app-impurity", "app/**", "2027-01-30", ""), exApp("EX-2", "app/**", "")), lastDay, 1,
			strings.Replace(expired, lastDay, "2027-01-30", 1) + "\n" + strings.ReplaceAll(dbLine+coveredEX1+"\n"+leakLine+coveredEX1, "EX-1", "EX-2"),
			"exception-expired: 1\ngesamt: 1 Befund(e)\nausnahmen: 2 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"11 zitiert", exBlock(exEntry("EX-1", "app-impurity", "app/**", `"2027-01-31"`, "")), lastDay, 0, dbLine + coveredEX1 + "\n" + leakLine + coveredEX1, "gesamt: 0 Befund(e)\nausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"11 Schalttag", exBlock(exEntry("EX-1", "app-impurity", "app/**", "2028-02-29", "")), "2028-02-29", 0, strings.ReplaceAll(dbLine+coveredEX1+"\n"+leakLine+coveredEX1, lastDay, "2028-02-29"), "gesamt: 0 Befund(e)\nausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2028-02-29"},
		{"16 führendes ./", exBlock(exApp("EX-1", "./domain/**", "")), lastDay, 1, exLineNo(0) + unused + "app-impurity in domain/**\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"16 führendes ./ trifft", exBlock(exApp("EX-1", "./app/**", "")), lastDay, 0, dbLine + coveredEX1 + "\n" + leakLine + coveredEX1, "gesamt: 0 Befund(e)\nausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"17 Regel aus", exBlock(exEntry("EX-1", "cycle", "app/**", lastDay, "")), lastDay, 1, exLineNo(0) + unused + "cycle in app/**\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"22 Kennung", exBlock(exApp("EX-1", "app/**", "")) + "rule_ids:\n  - {rule: app-impurity, id: R-1}\n", lastDay, 0,
			dbLine + " [id=R-1 quelle=app ziel=persistence]" + coveredEX1 + "\n" + leakLine + " [id=R-1 quelle=app ziel=persistence]" + coveredEX1, "gesamt: 0 Befund(e)\nausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"23 Kennung an exception-unused", exBlock(exApp("EX-1", "domain/**", "")) + "rule_ids:\n  - {rule: exception-unused, id: R-9}\n", lastDay, 1,
			exLineNo(0) + unused + "app-impurity in domain/** [id=R-9 quelle=- ziel=-]\n" + dbLine + " [id=- quelle=app ziel=persistence]\n" + leakLine + " [id=- quelle=app ziel=persistence]", "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"Kennung an exception-expired", exBlock(exApp("EX-1", "app/**", "")) + "rule_ids:\n  - {rule: exception-expired, id: R-9}\n", dayAfter, 1,
			expired + " [id=R-9 quelle=- ziel=-]\n" + dbLine + " [id=- quelle=app ziel=persistence]\n" + leakLine + " [id=- quelle=app ziel=persistence]", "app-impurity: 2\nexception-expired: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-02-01"},
		{"34 Teilstring hinten", exBlock(exApp("EX-1", "app/**", ", symbol: repo")), lastDay, 1, exLineNo(0) + unused + "app-impurity in app/** (repo)\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"34 Teilstring vorn", exBlock(exApp("EX-1", "app/**", ", symbol: x/persistence/rep")), lastDay, 1, exLineNo(0) + unused + "app-impurity in app/** (x/persistence/rep)\n" + bothOpen, "app-impurity: 2\nexception-unused: 1\ngesamt: 3 Befund(e)\nausnahmen: 1 deklariert, 0 Befund(e) gedeckt, Stichtag 2027-01-31"},
		{"35 gedeckt vor offen", exBlock(exApp("EX-1", "app/**", ", symbol: "+symDB)), lastDay, 1, dbLine + coveredEX1 + "\n" + leakLine, "app-impurity: 1\ngesamt: 1 Befund(e)\nausnahmen: 1 deklariert, 1 Befund(e) gedeckt, Stichtag 2027-01-31"},
	}
	for _, c := range cases {
		code, out, errs := runCycles(t, idCfg+c.cfg, exTree(), "--today", c.day)
		if code != c.code || out != c.out+"\n" || errs != c.sum+"\n" {
			t.Errorf("%s: exit %d want %d\nout\n%swant\n%s\nerr\n%swant\n%s", c.name, code, c.code, out, c.out, errs, c.sum)
		}
	}
}

// TestExceptions_Exit2 — every rejected entry stops the load, in the scan and in
// --print-graph, with a message that names the entry; stdout stays empty.
func TestExceptions_Exit2(t *testing.T) {
	entry := func(from, to string) string {
		e := exApp("EX-1", "app/**", ", symbol: s, ref: r")
		if !strings.Contains(e, from) {
			t.Fatalf("%q fehlt in %q", from, e)
		}
		return exBlock(exApp("EX-0", "app/**", ""), strings.Replace(e, from, to, 1))
	}
	cases := []struct{ name, cfg, want string }{
		{"leere Liste", "exceptions: []\n", "exceptions: erwartet eine nicht leere Liste"},
		{"null", "exceptions:\n", "exceptions: erwartet eine nicht leere Liste"},
		{"Objekt statt Liste", "exceptions: {id: EX-1}\n", "exceptions: erwartet eine nicht leere Liste"},
		{"kein Objekt", "exceptions:\n  - EX-1\n", "exceptions[0]: erwartet ein Objekt"},
		{"Alias als Eintrag", "exceptions:\n  - &e {id: EX-1, rule: cycle, scope: a, owner: o, reason: r, approved_by: a, expires: 2027-01-31}\n  - *e\n", "exceptions[1]: erwartet ein Objekt"},
		{"doppelte id", exBlock(exApp("EX-1", "app/**", ""), exApp("EX-1", "ports/**", "")), `exceptions[1]: id "EX-1" ist schon vergeben`},
		{"Form der id", entry("id: EX-1", `id: "EX 1"`), `exceptions[1]: id "EX 1" ungültig`},
		{"unbekannter Schlüssel", entry("ref: r", "note: r"), `exceptions[1]: unbekannter Schlüssel "note"`},
		{"unbekannte Regel", entry("rule: app-impurity", "rule: app-impure"), `exceptions[1]: unbekannte Regel "app-impure"`},
		{"exception-unused", entry("rule: app-impurity", "rule: exception-unused"), "exceptions[1]: für die Regel exception-unused gibt es keine Ausnahme"},
		{"exception-expired", entry("rule: app-impurity", "rule: exception-expired"), "exceptions[1]: für die Regel exception-expired gibt es keine Ausnahme"},
		{"root-unmatched", entry("rule: app-impurity", "rule: root-unmatched"), "exceptions[1]: für die Regel root-unmatched gibt es keine Ausnahme"},
		{"shape-unused", entry("rule: app-impurity", "rule: shape-unused"), "exceptions[1]: für die Regel shape-unused gibt es keine Ausnahme"},
		{"scope absolut", entry("app/**", "/app/**"), `exceptions[1]: scope "/app/**" liegt nicht unter der Scan-Wurzel`},
		{"scope darüber", entry("app/**", "../x/**"), `exceptions[1]: scope "../x/**" liegt nicht unter der Scan-Wurzel`},
		{"scope normalisiert darüber", entry("app/**", "app/../../x"), `exceptions[1]: scope "app/../../x" liegt nicht unter der Scan-Wurzel`},
		{"scope ist das Elternverzeichnis", entry("app/**", "app/../.."), "exceptions[1]: scope"},
		{"scope nur ./", entry("app/**", "./"), `exceptions[1]: scope "" liegt nicht unter der Scan-Wurzel`},
		{"from an exception-unused", exBlock(exApp("EX-1", "app/**", "")) + "rule_ids:\n  - {rule: exception-unused, from: app, id: R}\n", "die Regel exception-unused trägt nie eine Quellschicht"},
	}
	for _, v := range []string{"2027-1-31", "2027-02-30", `"2027-02-29"`, "20270131", "2027-01-31T00:00:00Z", "", "~", `" 2027-01-31"`, "[2027-01-31]", "!!binary 2027-01-31"} {
		cases = append(cases, struct{ name, cfg, want string }{"expires " + v, entry("expires: 2027-01-31", "expires: "+v), "exceptions[1]: expires"})
	}
	full := map[string]string{"id": "EX-1", "rule": "app-impurity", "scope": `"app/**"`, "owner": "team", "reason": "Umbau", "approved_by": "arch", "expires": lastDay, "symbol": "s", "ref": "r"}
	for k, v := range full {
		pair := k + ": " + v
		if k != "symbol" && k != "ref" {
			missing := entry(pair+", ", "")
			cases = append(cases, struct{ name, cfg, want string }{k + " fehlt", missing, "exceptions[1]: " + k + " fehlt"})
		}
		for _, bad := range []string{`""`, `" "`, "\"\u00a0\"", "7", "~", "[a]", "*anker"} {
			want := "exceptions[1]: " + k
			if bad == "*anker" {
				want += ": der YAML-Alias *anker zählt nicht als Wert"
			}
			if k == "id" { // pattern stands only at a rule that carries one
				cases = append(cases, struct{ name, cfg, want string }{"pattern = " + bad, "version: &anker 1\n" + exBlock(exApp("EX-0", "app/**", ""), exEntry("EX-1", "tech-leak", "app/**", lastDay, ", pattern: "+bad)), "exceptions[1]: pattern"})
			}
			cases = append(cases, struct{ name, cfg, want string }{k + " = " + bad, "version: &anker 1\n" + entry(pair, k+": "+bad), want})
		}
		cases = append(cases, struct{ name, cfg, want string }{k + " doppelt", entry(pair, pair+", "+pair), `exceptions[1]: doppelter Schlüssel "` + k + `"`})
	}
	for _, c := range cases {
		text := idCfg + c.cfg
		if strings.HasPrefix(c.cfg, "version:") {
			text = strings.TrimPrefix(idCfg, "version: 1\n") + c.cfg
		}
		for _, mode := range [][]string{nil, {"--print-graph"}} {
			code, out, errs := runCycles(t, text, exTree(), mode...)
			if code != 2 || out != "" || !strings.Contains(errs, c.want) {
				t.Errorf("%s %v: exit %d, out %q, err %q, want %q", c.name, mode, code, out, errs, c.want)
			}
		}
	}
}

// TestExceptions_RuleFields — row 15: symbol and pattern load exactly at
// the rules of the table in ADR-0056 point 2.
func TestExceptions_RuleFields(t *testing.T) {
	both, sym, pat, none := "sp", "s", "p", ""
	rules := map[string]string{
		"core-impurity": sym, "app-impurity": sym, "lateral-adapter": sym, "lateral-slice": sym, "port-direction-mismatch": sym,
		"port-locality": sym, "wrong-direction": sym, "import-unlisted": sym, "implements": sym, "tech-leak": both, "port-impurity": both,
		"construct-leak": pat, "forbidden-construct": pat, "cycle": none, "shape-unlisted": none, "shape-differs": none, "layer-unassigned": none,
	}
	for rule, fields := range rules {
		for key, letter := range map[string]string{"symbol": "s", "pattern": "p", "ref": ""} {
			code, _, errs := runCycles(t, idCfg+exBlock(exEntry("EX-1", rule, "app/**", lastDay, ", "+key+": v")), exTree(), "--today", lastDay)
			rejected := !strings.Contains(fields, letter)
			if rejected != (code == 2) || rejected != strings.Contains(errs, key+" passt nie") {
				t.Errorf("%s mit %s: exit %d, abgelehnt erwartet: %v, %q", rule, key, code, rejected, errs)
			}
		}
	}
}

// sliceCfg is one app layer of two slices; createorder owns an outbound port, web
// is a driving adapter.
const sliceCfg = `version: 1
languages:
  go: ["**/*.go"]
layers:
  ports: {globs: ["app/order/createorder/ports/outbound/**"], role: port, direction: outbound}
  app:   {globs: ["app/order/createorder/**", "app/order/cancelorder/**"], role: app}
  web:   {globs: ["web/**"], role: adapter, direction: driving}
edges:
  - {from: app, to: ports}
  - {from: web, to: ports}
`

// TestExceptions_OtherRules — rows 19 to 21, 36, 41 to 44: findings of other
// rules. want lists the parts of each output line in order.
func TestExceptions_OtherRules(t *testing.T) {
	const pricing = "app/src/main/kotlin/dev/example/app/Pricing.kt"
	const invoice = "billing/src/main/kotlin/dev/example/billing/Invoice.kt"
	cyc := func(scope string) string {
		return cycleCfg + "cycles: fail\n" + exBlock(exEntry("EX-1", "cycle", scope, lastDay, ""))
	}
	two := "constructs:\n  - {pattern: Thread.sleep, adapter: persistence}\n  - {pattern: Runtime.exec, adapter: persistence}\n"
	same := "constructs:\n  - {pattern: Thread.sleep, adapter: persistence}\n  - {pattern: Thread.sleep, adapter: persistence}\n"
	calls := func() map[string]string {
		return map[string]string{"app/c.go": "package p\n\nvar a = Thread.sleep\nvar b = Runtime.exec\n"}
	}
	once := func() map[string]string { return map[string]string{"app/c.go": "package p\n\nvar a = Thread.sleep\n"} }
	construct := func(more string) string { return exBlock(exEntry("EX-1", "construct-leak", "app/**", lastDay, more)) }
	forbidden := "forbidden_constructs:\n  app: [danger]\n" + exBlock(exEntry("EX-1", "forbidden-construct", "app/**", lastDay, ""))
	lateral := strings.Replace(idCfg, "edges:", "  web:          {globs: [\"web/**\"], role: adapter}\nedges:", 1) + "tech:\n  - {pattern: x/persistence, adapter: persistence}\n"
	lateralTree := func() map[string]string { return map[string]string{"web/w.go": goFile("x/persistence")} }
	cases := []struct {
		name, cfg string
		files     map[string]string
		code      int
		want      []string
	}{
		{"19 Zyklus an der Fundstelle", cyc(pricing), cycleTree(true), 0, []string{pricing + ":3: cycle: |" + coveredEX1}},
		{"19 Zyklus an der anderen Kante", cyc(invoice), cycleTree(true), 1, []string{"exception-unused: ", pricing + ":3: cycle: "}},
		{"20 tech-leak in cmd", idCfg + "tech:\n  - {pattern: net/http, adapter: persistence}\n" + exBlock(exEntry("EX-1", "tech-leak", "cmd/**", lastDay, ", symbol: net/http")),
			map[string]string{"cmd/x/main.go": goFile("net/http")}, 0, []string{"cmd/x/main.go:3: tech-leak: |" + coveredEX1}},
		{"20 tech-leak mit Muster", idCfg + "tech:\n  - {pattern: net/http, adapter: persistence}\n" + exBlock(exEntry("EX-1", "tech-leak", "cmd/**", lastDay, ", pattern: net/http")),
			map[string]string{"cmd/x/main.go": goFile("net/http")}, 0, []string{"cmd/x/main.go:3: tech-leak: |" + coveredEX1}},
		{"21 Build-Kante", buildCfg + exBlock(exEntry("EX-1", "core-impurity", "domain/build.gradle.kts", lastDay, "")),
			buildTree("dependencies { implementation(project(\":app\")) }\n"), 0, []string{"domain/build.gradle.kts:1: core-impurity: |" + coveredEX1}},
		{"36 ein Muster", idCfg + two + construct(", pattern: Thread.sleep"), calls(), 1, []string{"app/c.go:3: construct-leak: Konstrukt Thread.sleep |" + coveredEX1, "app/c.go:4: construct-leak: Konstrukt Runtime.exec "}},
		{"36 Teil des Musters", idCfg + two + construct(", pattern: Thread"), calls(), 1, []string{"trifft keinen Befund: construct-leak in app/** (Muster Thread)", "app/c.go:3: ", "app/c.go:4: "}},
		{"44 gleiche Einträge ohne Ausnahme", idCfg + same, once(), 1, []string{"app/c.go:3: construct-leak: ", "app/c.go:3: construct-leak: "}},
		{"44 gleiche Einträge gedeckt", idCfg + same + construct(", pattern: Thread.sleep"), once(), 0, []string{"app/c.go:3: |" + coveredEX1, "app/c.go:3: |" + coveredEX1}},
		{"42 zweiter Treffer desselben Musters", idCfg + forbidden, map[string]string{"app/c.go": "package p\n\nvar danger = 1\nvar x = danger\n"}, 0, []string{"app/c.go:3: forbidden-construct: |" + coveredEX1}},
		{"43 vorrangige Regel gedeckt", lateral + exBlock(exEntry("EX-1", "lateral-adapter", "web/**", lastDay, "")), lateralTree(), 0, []string{"web/w.go:3: lateral-adapter: |" + coveredEX1}},
		{"import-unlisted", idCfg + "allowed_imports:\n  ports: [\"fmt\"]\n" + exBlock(exEntry("EX-1", "import-unlisted", "ports/**", lastDay, ", symbol: os")), map[string]string{"ports/p.go": goFile("os")}, 0, []string{"ports/p.go:3: import-unlisted: |" + coveredEX1}},
		{"import-unlisted neben der vorrangigen Regel", idCfg + "tech:\n  - {pattern: sqllib, adapter: persistence}\nallowed_imports:\n  app: [\"fmt\"]\n" + exBlock(exEntry("EX-1", "app-impurity", "app/**", lastDay, "")), map[string]string{"app/x.go": goFile("sqllib")}, 1, []string{"app/x.go:3: app-impurity: |" + coveredEX1, "app/x.go:3: import-unlisted: "}},
		{"port-impurity aus Import", idCfg + exBlock(exEntry("EX-1", "port-impurity", "ports/**", lastDay, ", symbol: x/persistence")), map[string]string{"ports/p.go": goFile("x/persistence")}, 0, []string{"ports/p.go:3: port-impurity: |" + coveredEX1}},
		{"port-impurity aus Muster", idCfg + "forbidden_constructs:\n  ports: [danger]\n" + exBlock(exEntry("EX-1", "port-impurity", "ports/**", lastDay, ", pattern: danger")), map[string]string{"ports/p.go": "package p\n\nvar danger = 1\n"}, 0, []string{"ports/p.go:3: port-impurity: |" + coveredEX1}},
		{"lateral-slice", sliceCfg + exBlock(exEntry("EX-1", "lateral-slice", "app/**", lastDay, ", symbol: x/app/order/createorder")), map[string]string{"app/order/cancelorder/h.go": goFile("x/app/order/createorder"), "app/order/createorder/c.go": "package p\n"}, 0, []string{"h.go:3: lateral-slice: |" + coveredEX1}},
		{"port-locality", sliceCfg + exBlock(exEntry("EX-1", "port-locality", "app/**", lastDay, ", symbol: x/app/order/createorder/ports/outbound")), map[string]string{"app/order/cancelorder/h.go": goFile("x/app/order/createorder/ports/outbound")}, 0, []string{"h.go:3: port-locality: |" + coveredEX1}},
		{"port-direction-mismatch", sliceCfg + exBlock(exEntry("EX-1", "port-direction-mismatch", "web/**", lastDay, ", symbol: x/app/order/createorder/ports/outbound")), map[string]string{"web/w.go": goFile("x/app/order/createorder/ports/outbound")}, 0, []string{"web/w.go:3: port-direction-mismatch: |" + coveredEX1}},
		{"wrong-direction", idCfg + exBlock(exEntry("EX-1", "wrong-direction", "persistence/**", lastDay, ", symbol: x/appint")), map[string]string{persLeak: goFile("x/appint")}, 0, []string{persLeak + ":3: wrong-direction: |" + coveredEX1}},
		{"shape-unlisted, zwei Einträge", idCfg + shapesBlock("", "") + exBlock(exEntry("EX-1", "shape-unlisted", "m.kts", lastDay, "")), map[string]string{"m.kts": "b()\n", "app/a.go": "package p\n"}, 0, []string{"m.kts:1: shape-unlisted: b()|" + coveredEX1}},
		{"layer-unassigned", idCfg + "coverage: fail\n" + exBlock(exEntry("EX-1", "layer-unassigned", "loose.go", lastDay, "")), map[string]string{"loose.go": "package p\n"}, 0, []string{"loose.go:1: layer-unassigned: |" + coveredEX1}},
		{"implements", implCfg + "implements:\n  - {iface_layer: app, impl_layer: adapter}\n" + exBlock(exEntry("EX-1", "implements", "adapters/**", lastDay, ", symbol: dev.example.app.Clock")), implTree(), 0, []string{"SystemClock.kt:5: implements: |" + coveredEX1}},
		{"zweiter Treffer auf der Zeile", idCfg + two + construct(""), map[string]string{"app/c.go": "package p\n\nvar a = Thread.sleep + Thread.sleep\n"}, 0, []string{"app/c.go:3: construct-leak: |" + coveredEX1}},
		{"43 nachrangige Regel genannt", lateral + exBlock(exEntry("EX-1", "tech-leak", "web/**", lastDay, "")), lateralTree(), 1, []string{"exception-unused: ", "web/w.go:3: lateral-adapter: "}},
	}
	for _, c := range cases {
		code, out, errs := runCycles(t, c.cfg, c.files, "--today", lastDay)
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		ok := code == c.code && len(lines) == len(c.want)
		for i := 0; ok && i < len(lines); i++ {
			part, end, covered := strings.Cut(c.want[i], "|")
			ok = strings.Contains(lines[i], part) && strings.HasSuffix(lines[i], end) && covered == strings.Contains(lines[i], "gedeckt durch")
		}
		if !ok {
			t.Errorf("%s: exit %d want %d\n%swant %q\n%s", c.name, code, c.code, out, c.want, errs)
		}
	}
}

// TestExceptions_Limits — rows 41 and 42: a cycle that grows and a second
// deviation behind the first stay one covered finding.
func TestExceptions_Limits(t *testing.T) {
	cfg3 := strings.Replace(cycleCfg, "layers:\n", "layers:\n  web: {globs: [\"web/**\"]}\n", 1)
	cfg3 = strings.Replace(cfg3, `roots: [`, `roots: ["web/src/main/kotlin/dev/example", `, 1)
	grown := cycleTree(true)
	grown["web/src/main/kotlin/dev/example/web/Page.kt"] = "package dev.example.web\n\nimport dev.example.app.PlaceOrder\n\nclass Page\n"
	grown["billing/src/main/kotlin/dev/example/billing/Z.kt"] = "package dev.example.billing\n\nimport dev.example.web.Page\n\nclass Z\n"
	block := exBlock(exEntry("EX-1", "cycle", "app/**", lastDay, ""), exEntry("EX-2", "wrong-direction", "**", lastDay, ""))
	code, out, errs := runCycles(t, cfg3+"cycles: fail\n"+block, grown, "--today", lastDay)
	var cycles []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, ": cycle: ") {
			cycles = append(cycles, l)
		}
	}
	if code != 0 || len(cycles) != 1 || !strings.Contains(cycles[0], "; Gruppe: app, billing, web") || !strings.HasSuffix(cycles[0], coveredEX1) ||
		!strings.Contains(errs, fmt.Sprintf(" %d Befund(e) gedeckt", strings.Count(out, "\n"))) {
		t.Errorf("gewachsener Zyklus: exit %d\n%s%s", code, out, errs)
	}
	shape := idCfg + "shapes:\n  - {files: [m.kts], dialect: kotlin, mode: exact, expect: soll.kts}\n" + exBlock(exEntry("EX-1", "shape-differs", "m.kts", lastDay, ""))
	for _, body := range []string{"x()\nb()\n", "x()\ny()\n"} {
		code, out, errs := runCycles(t, shape, map[string]string{"soll.kts": "a()\nb()\n", "m.kts": body, "app/a.go": "package p\n"}, "--today", lastDay)
		if code != 0 || out != "m.kts:1: shape-differs: x() (erwartet: a())"+coveredEX1+"\n" || !strings.Contains(errs, "1 Befund(e) gedeckt") {
			t.Errorf("shape-differs %q: exit %d\n%s%s", body, code, out, errs)
		}
	}
	// the second deviation is one: alone it is a finding of its own
	if _, out, _ := runCycles(t, shape, map[string]string{"soll.kts": "a()\nb()\n", "m.kts": "a()\ny()\n", "app/a.go": "package p\n"}, "--today", lastDay); !strings.HasPrefix(out, "m.kts:2: shape-differs: y() (erwartet: b())") {
		t.Errorf("zweite Abweichung allein: %s", out)
	}
}

// TestExceptions_OneLineTwoViolations — row 33: two dependencies on one line
// share the finding line; covering one must not hide the other.
func TestExceptions_OneLineTwoViolations(t *testing.T) {
	const line = `domain/build.gradle.kts:1: `
	base := buildCfg + "tech:\n  - {pattern: org.evil, adapter: persistence}\n"
	run := func(entries ...string) (int, string, string, string) {
		cfg := base
		if len(entries) > 0 {
			cfg += exBlock(entries...)
		}
		files := func() map[string]string {
			tree := buildTree("")
			delete(tree, "domain/build.gradle.kts")
			tree["build.gradle.kts"] = "dependencies { implementation(\"org.evil:bbb:1\"); implementation(\"org.evil:aaa:1\") }\n"
			return tree
		}
		code, out, errs := runCycles(t, cfg, files(), "--today", lastDay)
		_, unit, _ := runCycles(t, cfg, files(), "--today", lastDay, "--format", "junit")
		return code, out, errs, unit
	}
	code, out, _, _ := run()
	if code != 1 || strings.Count(out, "\n") != 1 || strings.HasPrefix(out, line) {
		t.Fatalf("ohne Block: exit %d\n%s", code, out)
	}
	bare := strings.TrimSuffix(out, "\n")
	tech := func(id, more string) string { return exEntry(id, "tech-leak", "build.gradle.kts", lastDay, more) }
	for _, sym := range []string{"org.evil:aaa", "org.evil:bbb"} {
		code, out, errs, unit := run(tech("EX-1", ", symbol: \""+sym+"\""))
		if code != 1 || out != bare+"\n"+bare+coveredEX1+"\n" || !strings.Contains(errs, "gesamt: 1 Befund(e)\nausnahmen: 1 deklariert, 1 Befund(e) gedeckt") {
			t.Errorf("%s: exit %d\n%s%s", sym, code, out, errs)
		}
		if f, s := strings.Index(unit, "<failure"), strings.Index(unit, "<skipped"); f < 0 || s < f {
			t.Errorf("%s: JUnit zeigt den offenen Befund nicht zuerst (%d, %d)", sym, f, s)
		}
	}
	if code, out, errs, _ := run(tech("EX-1", "")); code != 0 || out != bare+coveredEX1+"\n" || !strings.Contains(errs, "1 Befund(e) gedeckt") {
		t.Errorf("ohne symbol: exit %d\n%s%s", code, out, errs)
	}
	// EX-2 matches only the dependency that collapses into the other one: used.
	if code, out, errs, _ := run(tech("EX-1", ""), tech("EX-2", `, symbol: "org.evil:bbb"`)); code != 0 || out != bare+coveredEX1+"\n" {
		t.Errorf("Treffer am zusammengefassten Befund: exit %d\n%s%s", code, out, errs)
	}
}

func decodeYAML(t *testing.T, s string, into any) {
	t.Helper()
	if err := yaml.Unmarshal([]byte(s), into); err != nil {
		t.Fatalf("kein gültiges Dokument: %v\n%s", err, s)
	}
}

type exJSON struct {
	Today   string           `yaml:"today"`
	Entries []map[string]any `yaml:"entries"`
	Covered []map[string]any `yaml:"covered"`
}

// TestExceptions_JSON — row 25: the open findings alone in findings, summary and
// exit_code; the block is the last key, its text is compared as a whole.
func TestExceptions_JSON(t *testing.T) {
	code, out, errs := runCycles(t, idCfg+exBlock(exApp("EX-1", "app/**", ", symbol: "+symRepo+`, ref: "#4711"`)), exTree(), "--today", lastDay, "--format", "json")
	d := readJSON(t, out)
	if code != 1 || errs != "" || d.ExitCode != 1 || d.Summary.Total != 1 || len(d.Findings) != 1 || d.Findings[0]["file"] != exDB ||
		len(d.Summary.Rules) != 1 || fmt.Sprint(d.Summary.Rules[0]["count"]) != "1" {
		t.Fatalf("offene Befunde: exit %d, %+v, stderr %q", code, d, errs)
	}
	want := `  "exceptions": {
    "today": "2027-01-31",
    "entries": [
      {
        "id": "EX-1",
        "rule": "app-impurity",
        "scope": "app/**",
        "symbol": "x/persistence/repo",
        "pattern": "",
        "owner": "team",
        "reason": "Umbau",
        "approved_by": "arch",
        "expires": "2027-01-31",
        "ref": "#4711",
        "status": "active",
        "covered": 1
      }
    ],
    "covered": [
      {
        "exception": "EX-1",
        "rule": "app-impurity",
        "id": "",
        "file": "app/leak.go",
        "line": 3,
        "source_layer": "app",
        "target_layer": "persistence",
        "symbol": "x/persistence/repo",
        "pattern": "",
        "match": "",
        "message": "Application importiert x/persistence/repo"
      }
    ]
  }
}
`
	if !strings.HasSuffix(out, want) {
		t.Errorf("Block exceptions:\n%s\nwant\n%s", out, want)
	}
	code, out, _ = runCycles(t, idCfg+exBlock(exApp("EX-1", "app/**", "")), exTree(), "--today", lastDay, "--format", "json")
	if d := readJSON(t, out); code != 0 || d.ExitCode != 0 || d.Summary.Total != 0 || len(d.Findings) != 0 {
		t.Errorf("alles gedeckt: exit %d, %+v", code, d)
	}
	if _, out, _ := runCycles(t, idCfg+exBlock(exApp("EX-1", "domain/**", "")), exTree(), "--today", lastDay, "--format", "json"); !strings.Contains(out, "\"covered\": []\n") {
		t.Errorf("leere Liste fehlt:\n%s", out)
	}
}

// TestExceptions_JSONPattern — pattern and match reach the block, and the covered
// findings stand in the total order.
func TestExceptions_JSONPattern(t *testing.T) {
	cfgText := idCfg + "constructs:\n  - {pattern: 'slee.', match: regex, adapter: persistence}\n" + exBlock(exEntry("EX-1", "construct-leak", "app/**", lastDay, ", pattern: slee."))
	_, out, _ := runCycles(t, cfgText, map[string]string{"app/c.go": "package p\n\nvar a = sleep\nvar b = sleet\n"}, "--today", lastDay, "--format", "json")
	var doc struct {
		Exceptions exJSON `yaml:"exceptions"`
	}
	decodeYAML(t, out, &doc)
	var got []string
	for _, c := range doc.Exceptions.Covered {
		got = append(got, fmt.Sprint(c["line"], " ", c["pattern"], " ", c["match"]))
	}
	if strings.Join(got, "; ") != "3 slee. sleep; 4 slee. sleet" || doc.Exceptions.Entries[0]["pattern"] != "slee." {
		t.Errorf("%v\n%s", got, out)
	}
}

// TestExceptions_JUnit — row 26 and the last line of system-out: the covered case
// keeps the name it has when open, tests counts it, failures does not.
func TestExceptions_JUnit(t *testing.T) {
	cfgText := idCfg + exBlock(exApp("EX-1", "app/**", ", symbol: "+symRepo))
	tree := exTree()
	tree["loose.go"] = "package p\n" // one notice before the exceptions line
	code, out, _ := runCycles(t, cfgText, tree, "--today", lastDay, "--format", "junit")
	d := readJUnit(t, out)
	if code != 1 || strings.Count(out, `name="a-check" tests="3" failures="1" skipped="1">`) != 2 {
		t.Fatalf("Kopf: exit %d\n%s", code, out)
	}
	cases := d.Suites[0].Cases
	if cases[1].Name != "app/db.go:3: Application importiert "+symDB || cases[1].Failure == nil || cases[2].Failure != nil || cases[2].File != exLeak || cases[2].Class != "a-check.app-impurity" ||
		!strings.Contains(out, `<skipped message="gedeckt durch EX-1 bis 2027-01-31"/>`) {
		t.Errorf("Testfälle: %+v\n%s", cases, out)
	}
	_, later, _ := runCycles(t, cfgText, exTree(), "--today", dayAfter, "--format", "junit")
	if l := readJUnit(t, later).Suites[0].Cases; l[3].Name != cases[2].Name || l[3].Failure == nil {
		t.Errorf("Name nach Ablauf: %q, vorher %q", l[3].Name, cases[2].Name)
	}
	if strings.Count(later, `tests="4" failures="3" skipped="0">`) != 2 {
		t.Errorf("skipped steht auch ohne gedeckten Befund:\n%s", later)
	}
	_, first, _ := runCycles(t, idCfg+exBlock(exApp("EX-1", "app/**", ", symbol: "+symDB)), exTree(), "--today", lastDay, "--format", "junit")
	if f, s := strings.Index(first, "<failure"), strings.Index(first, "<skipped"); s < 0 || f < s {
		t.Errorf("Totalordnung: db.go (gedeckt) steht vor leak.go (offen):\n%s", first)
	}
	lines := strings.Split(strings.TrimSpace(*cases[0].SystemOut), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[2], `{"exceptions":{"today":"2027-01-31","entries":[{"id":"EX-1",`) || !strings.HasSuffix(lines[2], `"status":"active","covered":1}]}}`) {
		t.Errorf("system-out: %q", lines)
	}
}

// TestExceptions_Entries — rows 8 and 39: entries in declaration order with their
// states; each finding points at the line of its own entry.
func TestExceptions_Entries(t *testing.T) {
	block := exBlock(exEntry("EX-3", "app-impurity", "app/**", "2027-01-30", ""), exApp("EX-1", "domain/**", ""), exApp("EX-2", "app/**", ""), exApp("EX-4", exLeak, ""))
	_, out, _ := runCycles(t, idCfg+block, exTree(), "--today", lastDay, "--format", "json")
	var doc struct {
		Exceptions exJSON `yaml:"exceptions"`
	}
	decodeYAML(t, out, &doc)
	var got []string
	for _, e := range doc.Exceptions.Entries {
		got = append(got, fmt.Sprint(e["id"], " ", e["status"], " ", e["covered"]))
	}
	if strings.Join(got, "; ") != "EX-3 expired 0; EX-1 unused 0; EX-2 active 2; EX-4 active 0" {
		t.Errorf("entries: %v", got)
	}
	_, text, _ := runCycles(t, idCfg+block, exTree(), "--today", lastDay)
	if !strings.HasPrefix(text, exLineNo(0)+"exception-expired: Ausnahme EX-3 ") || !strings.Contains(text, "\n"+exLineNo(1)+"exception-unused: Ausnahme EX-1 ") {
		t.Errorf("Fundzeilen:\n%s", text)
	}
}

// TestExceptions_ForeignText — row 27: foreign text at every place a form writes
// it; owner, reason, approved_by and ref on one line.
func TestExceptions_ForeignText(t *testing.T) {
	entry := func(scope, more string) string {
		return "exceptions:\n  - id: EX-1\n    rule: app-impurity\n    scope: '" + scope + "'\n    owner: \"o & <a>\\n  \\\"b\\\"\"\n    reason: |\n      r & <a>\n      \"b\"\n    approved_by: \"p & <a>\\n\\\"b\\\"\"\n    ref: \"f & <a>\\n\\\"b\\\"\"\n    expires: 2027-01-31\n" + more
	}
	for _, day := range []string{lastDay, dayAfter} {
		cfgText := idCfg + entry(`n & <a> "b"/**`, `    symbol: "s & <a>\n\"b\""`+"\n")
		_, out, _ := runCycles(t, cfgText, exTree(), "--today", day)
		want := `exception-unused: Ausnahme EX-1 trifft keinen Befund: app-impurity in n & <a> "b"/** (s & <a>\n"b")`
		if day == dayAfter {
			want = `exception-expired: Ausnahme EX-1 galt bis 2027-01-31 (o & <a> "b"): r & <a> "b"`
		}
		if first, _, _ := strings.Cut(out, "\n"); !strings.HasSuffix(first, want) || strings.Count(out, "\n") != 3 {
			t.Errorf("%s: Klartext\n%swant …%s", day, out, want)
		}
		_, out, _ = runCycles(t, cfgText, exTree(), "--today", day, "--format", "json")
		var doc struct {
			Exceptions exJSON `yaml:"exceptions"`
		}
		decodeYAML(t, out, &doc)
		e := doc.Exceptions.Entries[0]
		if e["owner"] != `o & <a> "b"` || e["reason"] != `r & <a> "b"` || e["approved_by"] != `p & <a> "b"` || e["ref"] != `f & <a> "b"` ||
			e["scope"] != `n & <a> "b"/**` || e["symbol"] != "s & <a>\n\"b\"" {
			t.Errorf("JSON: %q", e)
		}
		_, out, _ = runCycles(t, cfgText, exTree(), "--today", day, "--format", "junit")
		if c := readJUnit(t, out).Suites[0].Cases; !strings.HasSuffix(c[1].Name, strings.SplitN(want, ": ", 2)[1]) || !strings.Contains(*c[0].SystemOut, `"owner":"o & <a> \"b\""`) {
			t.Errorf("JUnit: %q\n%s", c[1].Name, *c[0].SystemOut)
		}
	}
}

// TestExceptions_UnusedOneLine — scope and pattern of exception-unused are
// written on one line.
func TestExceptions_UnusedOneLine(t *testing.T) {
	block := exBlock(exEntry("EX-1", "tech-leak", "a", lastDay, `, pattern: "p\nq"`))
	_, out, _ := runCycles(t, idCfg+strings.Replace(block, `"a"`, `"a\nb"`, 1), map[string]string{"app/a.go": "package p\n"}, "--today", lastDay)
	if want := exLineNo(0) + `exception-unused: Ausnahme EX-1 trifft keinen Befund: tech-leak in a\nb (Muster p\nq)` + "\n"; out != want {
		t.Errorf("out  %q\nwant %q", out, want)
	}
}

// TestToday_UsageErrors — rows 29 and 30, 38: exit 2 with an empty stdout, the
// same with and without exceptions.
func TestToday_UsageErrors(t *testing.T) {
	tree := exTree()
	tree[".a-check.yml"] = idCfg + exBlock(exApp("EX-1", "app/**", ""))
	dir := writeRepo(t, tree)
	bare := exTree()
	bare[".a-check.yml"] = idCfg
	plain := writeRepo(t, bare)
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := cli.Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	for _, args := range [][]string{
		{"--today", "2027-1-1", dir}, {"--today", "heute", dir}, {"--today=", dir}, {"--today", "heute", plain}, {"--today=", plain},
		{"--today", lastDay, "--print-graph", dir}, {"--today", lastDay, "--print-config"}, {"--today", lastDay, "--print-mk"}, {"--today", lastDay, "--version"},
		{dir, "--today", lastDay}, {dir, "-today", lastDay}, {dir, "--today=" + lastDay}, {dir, "-today=" + lastDay}, {dir, "x", "--today"},
		{"--today", lastDay, "--today", "heute", dir},
	} {
		if code, out, errs := run(args...); code != 2 || out != "" || !strings.Contains(errs, "a-check: ") {
			t.Errorf("%v: exit %d, out %q, err %q", args, code, out, errs)
		}
	}
	for _, args := range [][]string{
		{"--today", dayAfter, "--today", lastDay, dir}, {"--today", "heute", "--today", lastDay, dir}, {"-today=" + lastDay, dir},
		{"--today", lastDay, "--print-graph=false", dir}, {"--today", lastDay, "--version=false", dir}, {"--today", "heute", "--help"},
	} {
		scanned := args[len(args)-1] == "--help" || strings.Contains(run3(run(args...)), "Stichtag 2027-01-31\n")
		if code, out, errs := run(args...); code != 0 || !scanned || strings.Contains(out, "flowchart") {
			t.Errorf("%v: exit %d\n%s%s", args, code, out, errs)
		}
	}
}

func run3(_ int, _, errs string) string { return errs }

// TestToday_Clock — rows 31, 32 and 40: the clock counts in UTC and is asked only
// for a scan with exceptions and without --today.
func TestToday_Clock(t *testing.T) {
	run := func(cfgText string, now func() time.Time, args ...string) (int, string) {
		tree := exTree()
		tree[".a-check.yml"] = cfgText
		var out, errb bytes.Buffer
		code := cli.RunAt(append(args, writeRepo(t, tree)), now, &out, &errb)
		return code, errb.String()
	}
	with := idCfg + exBlock(exApp("EX-1", "app/**", ""))
	east := func() time.Time { return time.Date(2027, 2, 1, 0, 30, 0, 0, time.FixedZone("", 3600)) }
	west := func() time.Time { return time.Date(2027, 1, 31, 23, 30, 0, 0, time.FixedZone("", -3600)) }
	if code, errs := run(with, east); code != 0 || !strings.Contains(errs, "Stichtag 2027-01-31\n") {
		t.Errorf("östlich von UTC: exit %d, %q", code, errs)
	}
	if code, errs := run(with, west); code != 1 || !strings.Contains(errs, "Stichtag 2027-02-01\n") {
		t.Errorf("westlich von UTC: exit %d, %q", code, errs)
	}
	never := func() time.Time { t.Error("die Uhr wurde gelesen"); return time.Time{} }
	run(idCfg, never)
	run(with, never, "--today", lastDay)
	if code, _ := run(idCfg+exBlock(exEntry("EX-1", "app-impurity", "app/**", "2000-01-01", "")), never, "--print-graph"); code != 0 {
		t.Errorf("--print-graph wertet den Ablauf aus: exit %d", code)
	}
}

// TestFrozen_V0280 — row 28: without exceptions every form equals the output of
// the PUBLISHED image v0.28.0 byte for byte, with and without --today. The text
// form of v0.28.0 equals that of v0.27.0.
func TestFrozen_V0280(t *testing.T) {
	read := func(p ...string) string {
		b, err := os.ReadFile(filepath.Join(append([]string{"testdata"}, p...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, name := range []string{"hinweise", "regeln"} {
		want := map[string][2]string{
			"text":  {read("v0.27.0", name, "stdout.txt"), read("v0.27.0", name, "stderr.txt")},
			"json":  {read("v0.28.0", name, "json.txt"), ""},
			"junit": {read("v0.28.0", name, "junit.txt"), ""},
		}
		for form, w := range want {
			for _, day := range [][]string{nil, {"--today", "2027-01-01"}} {
				var out, errb bytes.Buffer
				args := append([]string{"--format", form}, day...)
				code := cli.Run(append(args, filepath.Join("testdata", "v0.27.0", name, "tree")), &out, &errb)
				if code != 1 || out.String() != w[0] || errb.String() != w[1] {
					t.Errorf("%s %s %v: exit %d weicht ab\n%s%s", name, form, day, code, out.String(), errb.String())
				}
			}
		}
	}
}
