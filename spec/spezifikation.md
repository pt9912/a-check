# Spezifikation — a-check

**Version:** 0.56.0

**Status:** Draft

**Stratum:** Technik (verbindlich, fortschreibbar; ADR-Schärfung erlaubt)

**Autor:** pt9912, **Datum:** 2026-06-21.

---

## Zweck und Einordnung

Dieses Dokument ist das **Technik-Stratum**. Es *präzisiert* die
Anforderungen des [Lastenhefts](lastenheft.md) (Vertrag) — es **erweitert
sie nie**; bei Konflikt sticht das Lastenheft. Es ist **sprachneutral und
meilensteinfrei**: die sprachkonkrete Übersetzung und die Begründungen
leben in den ADRs, nicht hier.

`SPEC-<BEREICH>-<NNN>`-Kennungen präzisieren je eine Lastenheft-Anforderung.
Bereiche: `CONF`, `EXTRACT`, `RULE`, `CLI`, `DET`, `DIST`.

## SPEC-CONF-001 — Konfigurationsschema

Präzisiert [AC-FA-CONF-001](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml).

`.a-check.yml` wird **strikt** dekodiert: jeder unbekannte Schlüssel und
jeder Typfehler ist ein Konfigurationsfehler (Exit-Code 2, siehe
[SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) — kein
stiller Default. Top-Level-Schlüssel:

```yaml
version: 1                      # Schema-Version (Pflicht; unbekannte Version → Exit 2)
languages:                      # Sprache → Datei-Globs (wählt das Extraktions-Backend)
  go:    ["**/*.go"]
  cpp:   ["**/*.h", "**/*.hpp", "**/*.cpp"]
layers:                         # Schicht → Pfad-Muster (Globs, repo-relativ)
  core:     ["hexagon/core/**"]
  ports:    ["hexagon/ports/**"]
  adapters: ["hexagon/adapters/**"]
edges:                          # erlaubte gerichtete Schicht-Kanten (from → to)
  - {from: adapters, to: ports}
  - {from: ports,    to: core}  # Ports dürfen Domänentypen referenzieren (AC-FA-RULE-004)
adapter_sink: driver-common     # gemeinsame Senke, die Adapter importieren dürfen (optional)
tech:                           # Tech-/Framework-Muster → zugeordnete(r) Adapter (optional)
  - {pattern: "net/http", adapter: http}
  - {pattern: "sqlite3*", adapter: persistence}
  - {pattern: "Q[A-Za-z]", adapter: ui, match: regex}  # RE2 statt Substring (Default: match: substring)
  - {pattern: "yaml", adapter: [config, report]}       # Pfad-LISTE: in jedem gelisteten Adapter erlaubt
  - {pattern: "net/http", adapter: http, composition_root: forbid}  # tech-leak auch in der Composition Root
exclude:                        # Datei-Globs: vor der Extraktion vom Scan ausgenommen (optional)
  - "**/*_test.go"
  - "**/node_modules/**"
composition_root: ["hexagon/main/**"]   # Ausnahme von Schicht-Regeln + tech-leak (letzteres je tech-Eintrag via composition_root: forbid abschaltbar; optional)
allow:                          # explizit erlaubte Sonderkanten/Re-Exports (optional)
  - {from: ports, to: ports, reason: "Re-Export"}
markers:                        # Heuristik-Grenze: Allowlist/Marker-Ausnahmen (optional)
  ignore_symbols: ["Queue.h"]
forbidden_constructs:           # Schicht → verbotene Text-Muster (jede Rolle, optional)
  ports: ["impl "]
allowed_imports:                # Schicht → erlaubte fremde Importe (optional, fail-closed)
  core: ["strings", "fmt", {pattern: 'golang\.org/x/text/.*', match: regex}]
constructs:                     # Roh-Text-Monopol: Muster → erlaubte Zone(n) (optional)
  - {pattern: 'dlopen\s*\(', match: regex, adapter: adapters/plugin, composition_root: forbid}
shapes:                         # Sollform je Datei: nur gelistete Anweisungen erlaubt (optional)
  - files: ["domain/build.gradle.kts"]
    dialect: kotlin
    mode: allow-statements      # oder: exact — dann expect: <pfad> statt allow
    unused: fail                # optional: ein allow-Eintrag ohne Treffer ist ein Befund
    allow:
      - 'plugins { kotlin("jvm") }'                                   # literal, wie die Datei normalisiert
      - {pattern: 'kotlin\{jvmToolchain\(\d+\)\}', match: regex}      # RE2, voll verankert
cycles: fail                    # Zyklen zwischen Schichten als Befund (optional, einziger Wert)
coverage: fail                  # schichtlose Dateien als Befund statt Hinweis (optional, einziger Wert)
qualified_names: [kotlin]       # voll qualifizierte Namen als Kanten (optional, heute nur kotlin)
implements:                     # woher implementierte Schnittstellen kommen (optional)
  - {iface_layer: app, impl_layer: adapter}
rule_ids:                       # eigene Kennungen je Befund (optional): der erste passende Eintrag gilt
  - {from: adapter, to: adapter, id: R-03}      # Schichtname oder, wenn keine Schicht so heißt, Rolle
  - {rule: port-impurity, id: R-11}             # nach Regelname; id auch an tech/constructs/shapes-Einträgen
exceptions:                     # befristet hingenommene Befunde (optional)
  - id: EX-1
    rule: app-impurity          # Regelname
    scope: "app/legacy/Leak.kt" # Datei-Glob
    symbol: com.x.db.Repo       # optional: nur Befunde mit genau diesem Symbol (pattern: genau diesem Muster)
    owner: team-orders
    reason: "Umbau auf den Port läuft"
    approved_by: architektur
    expires: 2027-01-31         # letzter Tag, an dem sie gilt
    ref: "#4711"                # optional
build_edges:                    # Kanten aus Build-Dateien (optional)
  dialect: gradle-kotlin
  files: ["**/build.gradle.kts"]
  modules: {":app": "application"}   # nur, wo die dreistufige Modulauflösung nicht trägt
  ignore_configurations: [kover]
resolution:                     # Symbol→Layer-Auflösung je Sprache (optional)
  go:     {mode: path}                          # Default (== weggelassen)
  cpp:    {mode: fixed-root, roots: ["src"]}
  kotlin: {mode: fixed-root, roots: ["src/main/kotlin"], package_base: "com.x", strict: true}  # strict: Root ohne Datei = Befund
  typescript: {mode: relative}                  # datei-relativ (./x, ../y)
```

- **Globs** in `languages`, `layers`, `composition_root`, `exclude`, `exceptions.scope`, `shapes.files` und `build_edges.files`
  gelten dem ganzen Pfad relativ zur Scan-Wurzel: `**` steht für beliebig viele Zeichen auch über `/` hinweg, außer einem Zeilenumbruch (ein `/`
  direkt dahinter gehört dazu), `*` für beliebig viele und `?` für genau ein Zeichen ohne `/`; jedes andere Zeichen trifft sich
  selbst, auch außerhalb von ASCII. Verglichen werden Unicode-Codepunkte **ohne Normalisierung**: `ü` als ein Codepunkt trifft
  nicht `u` mit Kombinationszeichen (U+0308).
- **Pflichtblöcke:** `version`, `languages`, `layers`, `edges`. Die `languages`-Schlüssel müssen aus
  der Backend-Menge von [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion) stammen; ein
  unbekannter Schlüssel → Exit 2 (die Menge steht **normativ nur** dort, hier bloß verwiesen —
  **kein Duplikat**).
- **Optionalblöcke:** `adapter_sink`, `tech`, `composition_root`, `allow`,
  `markers`, `forbidden_constructs`, `allowed_imports`, `constructs`, `shapes`, `build_edges`, `cycles`, `coverage`, `qualified_names`, `implements`, `rule_ids`, `exceptions`, `resolution`, `exclude`. Fehlt ein Optionalblock, entfällt die
  zugehörige Prüfung — nicht still, sondern bewusst nicht-konfiguriert. Die je
  Block präzisierte Anforderung:
  - `adapter_sink` → gemeinsame Senke aus [AC-FA-RULE-002](lastenheft.md#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter); fehlt sie, darf **kein** Adapter einen anderen importieren (strengere Auslegung).
  - `tech` → [AC-FA-RULE-003](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak), je Eintrag optional mit `id` (siehe `rule_ids`); fehlt es, entfällt `tech-leak` (gedeckt durch die Boundary von [AC-FA-CONF-001](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)). `adapter` ist ein nicht-leeres Pfad-Fragment **oder** eine Pfad-**Liste** (das Symbol ist in **jedem** gelisteten Adapter erlaubt; nicht-leerer Skalar ≡ einelementige Liste, rückwärtskompatibel; eine **leere** Liste, ein leerer Listen-Eintrag, ein **leerer oder fehlender** Skalar → Exit 2 — der leere Adapter war vor 0.14.0 ein stiller Never-Leak-Eintrag, dieselbe fail-closed-Linie wie der leere `resolution`-Root). Der Adapter-Abgleich ist ein **Teilstring**-Vergleich auf dem Dateipfad, nicht segmentgrenzen-bewusst (dokumentierte Grenze, wie vor 0.14.0). Je Eintrag optional `match: substring|regex` (Default `substring`): `substring` = Teilstring-Vergleich, `regex` = **RE2**, unverankerter Suchlauf (`regexp.MatchString`) gegen das extrahierte Symbol ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)); und optional `composition_root: allow|forbid` (Default `allow` = Composition-Root-Ausnahme wie bisher; `forbid` schaltet **nur** die `tech-leak`-Ausnahme der Composition Root für diesen Eintrag ab, [SPEC-RULE-001](#spec-rule-001--regel-auswertung)) — anderer Wert → Exit 2. Unbekannter `match`-Wert, leere oder nicht kompilierbare Regex → Exit 2 (strict-decode; ein leeres Regex-Muster würde jeden Import treffen und ist unzulässig). RE2 ist linear und deterministisch ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)).
  - `composition_root` → deklarierte `tech-leak`-Ausnahme ([AC-FA-RULE-003](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak) Boundary).
  - `allow` → konfigurativ erlaubte Sonderkante/Re-Export ([AC-FA-RULE-005](lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction) / [AC-FA-RULE-004](lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) Boundary).
  - `markers` → dokumentierte Heuristik-Ausnahme ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
  - `forbidden_constructs` → schichtbezogen verbotene Konstrukte ([AC-FA-RULE-004](lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity), [AC-FA-RULE-014](lastenheft.md#ac-fa-rule-014)); als Text-Muster geprüft (siehe [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)), an **jeder** Schicht. **Fail-closed beim Laden — jeder Eintrag, der nie melden kann, ist Exit 2:** (a) die genannte Schicht existiert **nicht** in `layers`; (b) ein **leeres Muster**; (c) eine **leere Musterliste**. Die Schicht-Schlüssel werden **sortiert** geprüft, damit bei mehreren Fehlern stets derselbe zuerst gemeldet wird ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)). Der Befund heißt an einer Schicht mit effektiver Rolle `port` `port-impurity`, an jeder anderen `forbidden-construct` ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)).
  - `allowed_imports` → **erlaubte fremde Importe je Schicht** ([AC-FA-RULE-014](lastenheft.md#ac-fa-rule-014)): Map Schicht → Liste von Einträgen; ein Eintrag ist ein String (trifft das Import-Symbol **genau**; endet er auf `.`, `/` oder `:`, trifft er jeden Import, der mit ihm beginnt) **oder** ein Objekt `{pattern, match: regex}` (`match` Pflicht) (RE2, muss für sich **und** umhüllt als `^(?:<pattern>)$` kompilieren und wird umhüllt gegen den ganzen Import geprüft). Verglichen wird das Symbol in der Form der Extraktion ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)): bei Rust nur die Crate-Wurzel, bei Python `from a import b` nur `a`, bei TypeScript der Specifier — dort ist ein Eintrag `.` oder `..` ein Präfix aller relativen Specifier. Ein Import, den die Grenz-Diagnose ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) als für die Kanten-Regeln unbeurteilt ausweist, löst auf keine Schicht auf und unterliegt der Liste. **Fail-closed beim Laden (Exit 2):** unbekannte Schicht, leere Liste, leerer Eintrag, unbekannter Schlüssel im Objekt, `match` fehlt oder ist nicht `regex`, nicht kompilierbare Regex; Schicht-Schlüssel sortiert geprüft. Fehlt der Block, entfällt `import-unlisted`.
  - `constructs` → **Roh-Text-Monopol** je Muster ([AC-FA-RULE-011](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)): Liste von Einträgen `{pattern, adapter}` mit optionalem `id` (siehe `rule_ids`), optionalem `match: substring|regex` (Default `substring`; `regex` = **RE2**, unverankerter Suchlauf), optionalem `composition_root: allow|forbid` (Default `allow`) und optionalem `strings: match|ignore` (Default `match`; `ignore` blendet in Kotlin- und Go-Dateien Zeichenketten vor dem Abgleich aus, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion); ein anderer Wert → Exit 2). `adapter` ist die **Zone** — ein nicht-leeres Pfad-Fragment **oder** eine Pfad-**Liste**; das Muster ist in **jeder** gelisteten Zone erlaubt, der Zonen-Abgleich ist derselbe Teilstring-Vergleich auf dem Dateipfad wie bei `tech`. Schlüssel, Defaults und fail-closed-Fälle sind mit `tech` **deckungsgleich**, bis auf `strings`, das `tech` nicht kennt — leeres/fehlendes `pattern`, leeres/fehlendes `adapter` (Skalar wie Liste), leerer Listen-Eintrag, unbekanntes `match`, unbekanntes `composition_root` oder eine nicht kompilierbare Regex → Exit 2. Anders als bei `tech` ist auch bei `match: substring` ein **leeres** `pattern` unzulässig (es wäre ein stiller Never-Match). Unterschied zu `tech`: gematcht wird **Roh-Quelltext** statt eines extrahierten Import-Symbols ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)); Unterschied zu `forbidden_constructs`: das Scoping ist **zonen**-gebunden und scan-weit statt schicht-gebunden, der Befund heißt `construct-leak` ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)). Fehlt der Block, entfällt `construct-leak`.
  - `shapes` → **Sollform je Datei** ([AC-FA-RULE-012](lastenheft.md#ac-fa-rule-012)): Liste von Einträgen mit optionalem `id` (siehe `rule_ids`) und den Schlüsseln `files` (Pflicht, nicht-leere Liste von Globs relativ zur Scan-Wurzel, dieselbe Glob-Semantik wie `layers`; ein führendes `./` wird entfernt), `dialect` (Pflicht, geschlossene Menge `{kotlin, gomod, json}`; der Dialekt wird **erklärt, nicht erraten** — Dateiname und Endung der getroffenen Dateien werden nicht geprüft; vorgesehener Gegenstand sind `*.kt`/`*.kts`, `go.mod` bzw. JSON-Dateien wie `package.json`, keine Bedingung), `mode` (Pflicht, `{allow-statements, exact}`), `allow` (Pflicht genau bei `allow-statements`, nicht-leere Liste), `unused` (optional, nur bei `allow-statements`, Wert `fail`; fehlt er, wird ein trefferloser Eintrag nicht gemeldet) und `expect` (Pflicht genau bei `exact`, ein Pfad relativ zur Scan-Wurzel). Weder ein `files`-Glob noch `expect` darf aus der Scan-Wurzel hinauszeigen: ein absoluter Pfad oder ein Pfad, der nach lexikalischer Normalisierung mit `..` beginnt, ist ein Konfigurationsfehler (Hermetik, [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Ein `allow`-Eintrag ist **entweder** ein String (≡ `{pattern: <string>, match: literal}`) **oder** ein Objekt `{pattern, match}` mit `match ∈ {literal, regex}` (Default `literal`). Ein `literal`-Eintrag wird **wie die geprüfte Datei** normalisiert ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) und muss dabei genau **eine** Anweisung ergeben. Ein `regex`-Eintrag ist **RE2**; er muss **für sich und** umhüllt als `^(?:<pattern>)$` kompilieren und wird in der umhüllten Form gegen die ganze normalisierte Anweisung geprüft — voll verankert, kein Suchlauf. Die Prüfung am Roh-Muster ist tragend: ein Muster wie `a)|(.*` kompiliert nur umhüllt und träfe dann jede Anweisung. **Grenze der Regex-Einträge** ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): der Regex sieht die normalisierte Anweisung als **Text**, nicht als Token-Folge — ein `.*`, das für den Inhalt einer Zeichenkette gemeint ist, überspannt auch Code (`version=".*"` trifft `version="1"+run{…}+""`). Für variablen Zeichenketten-Inhalt ist darum eine Klasse zu schreiben, die keinen Begrenzer und keine Vorlage durchquert (`"[^"$\\]*"`); diese Form ist die dokumentierte, nicht die erzwungene. **Fail-closed beim Laden (Exit 2):** unbekannter Schlüssel im Eintrag oder im `allow`-Objekt; fehlendes oder leeres `files`, leerer Glob; ein Glob oder `expect`, das aus der Scan-Wurzel hinauszeigt; unbekannter `dialect`, `mode`, `match` oder `unused`-Wert; `allow` fehlt oder ist leer bei `allow-statements`; `allow` oder `unused` bei `exact`; `expect` fehlt bei `exact` oder steht bei `allow-statements`; leeres `pattern`; ein Regex-Muster, das für sich **oder** umhüllt nicht kompiliert (`\Qfoo` kompiliert nur für sich). Der Konfigurations-Adapter prüft dabei nur Schlüssel, Werte und Regex; **die Zerlegbarkeit der `literal`-Einträge** prüft die Extraktion ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) in ihrem validierenden Einstieg, **vor** jedem Dateizugriff — ein `literal`-Eintrag, der sich nicht zerlegen lässt oder **mehr als eine** Anweisung ergibt, ist damit Exit 2 im Scan **und** im no-scan-Pfad `--print-graph` ([SPEC-CLI-002](#spec-cli-002--graph-renderer-vertrag)). **Fail-closed beim Scan (Exit 2,** vor jeder Ausgabe auf stdout, stderr nennt Eintrag und Glob bzw. Datei**):** ein `files`-Glob, der **keine** Datei trifft; ein `files`-Glob, dessen literaler Verzeichnis-Präfix einen **Symlink** enthält (er wird nicht verfolgt — unterhalb des Präfixes folgt die Suche ohnehin keinem Symlink und nimmt nur reguläre Dateien); eine getroffene Datei, die zugleich ein `exclude`-Glob ausnimmt (Widerspruch der Konfiguration); eine fehlende `expect`-Datei oder eine, die **keine reguläre Datei** ist; ein `expect`-Pfad, in dem **irgendein** Bestandteil ein Symlink ist (er wird nicht verfolgt — er könnte aus der Scan-Wurzel hinauszeigen); eine `expect`-Datei, die **dieselbe Datei** ist wie eine von den `files` des Eintrags getroffene — nach lexikalischer Normalisierung des Pfads (`d//b.kts`, `x/../d/b.kts`) oder als Hardlink (der Eintrag könnte nie melden); eine geprüfte oder `expect`-Datei, die sich nicht zerlegen lässt. Die Einträge werden in **Deklarationsreihenfolge** geprüft, sodass bei mehreren Fehlern stets derselbe zuerst gemeldet wird ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)). `shapes` ist von `languages`, `layers` und `composition_root` **unabhängig**: eine Datei braucht weder eine Sprache noch eine Schicht, und die Composition Root ist nicht ausgenommen. Trifft ein Glob dieselbe Datei in **zwei** Einträgen, wird sie in beiden geprüft. **Byte-gleiche** `shape-*`-Befundzeilen werden **einmal** ausgegeben — gleich ob sie aus zwei Einträgen oder aus zwei gleichen Anweisungen auf einer Zeile stammen; die Zeile trägt keine weitere Information. Fehlt der Block, entfallen `shape-unlisted`, `shape-differs` und `shape-unused`.
  - `qualified_names` → **voll qualifizierte Namen** ([AC-FA-EXTRACT-003](lastenheft.md#ac-fa-extract-003)): Liste von Sprachen aus der geschlossenen Menge `{kotlin}`; eine leere Liste, eine andere Sprache, ein anderer Typ oder `kotlin`, ohne dass `languages` den Schlüssel `kotlin` trägt → Exit 2. Ohne `package_base` in `resolution.kotlin` zählen nur Namen, die ein `tech`-Muster treffen. Fehlt der Schlüssel, liest a-check keine Namen.
  - `implements` → **Herkunft implementierter Schnittstellen** ([AC-FA-RULE-015](lastenheft.md#ac-fa-rule-015)): Liste von Einträgen mit genau den Schlüsseln `iface_layer` und `impl_layer` (beide Pflicht); ein Wert ist der Name einer Schicht oder, wenn keine Schicht so heißt, die effektive Rolle mindestens einer Schicht. Fehlender, doppelter oder unbekannter Schlüssel, ein Wert, der kein nicht leerer String ist oder keines von beiden trifft, ein Eintrag, der kein Objekt ist, ein Wert von `implements`, der keine nicht leere Liste ist, oder `implements`, ohne dass `languages` den Schlüssel `kotlin` trägt → Exit 2. Fehlt der Block, gibt es die Regel nicht.
  - `rule_ids` → **Kennungen je Befund** ([AC-FA-CONF-003](lastenheft.md#ac-fa-conf-003)): nicht leere Liste von Objekten mit den Schlüsseln `id` (Pflicht) und `from`, `to`, `rule` (mindestens einer Pflicht). `from`/`to` nennen den Namen einer Schicht oder, wenn keine Schicht so heißt, die **effektive** Rolle mindestens einer Schicht — dieselbe Bedeutung wie bei `implements`. `rule` nennt einen Regelnamen aus der Tabelle in [SPEC-RULE-001](#spec-rule-001--regel-auswertung). Jeder Wert ist ein nicht leerer YAML-String (`id: 7` ist keiner, `id: "7"` schon; ein Alias zählt nicht), `id` in der Form `[A-Za-z0-9][A-Za-z0-9._:/-]*`. Dieselbe Bedingung gilt für das optionale **`id`** an `tech`-, `constructs`- und `shapes`-Einträgen: fehlt es, hat der Eintrag keine Kennung; steht es leer oder als `null` da, ist das ein Fehler. **Fail-closed beim Laden (Exit 2,** die Meldung nennt Eintrag und Fehler**):** `rule_ids` ist leer, `null` oder keine Liste; ein Eintrag ist kein Objekt; ein Schlüssel ist unbekannt oder doppelt; `id` fehlt; keiner der drei anderen Schlüssel steht da; ein Wert verletzt seine Bedingung; `rule` steht mit einem `from`, obwohl die Regel nach der Feld-Tabelle in [SPEC-RULE-001](#spec-rule-001--regel-auswertung) **nie** eine Quellschicht trägt, oder mit einem `to`, obwohl sie nie eine Zielschicht trägt. **Kein** Fehler: eine Regel, die nicht eingeschaltet ist; ein Eintrag, den ein früherer verdeckt; ein `from`/`to`, dessen Rolle die Regel ausschließt (`{rule: core-impurity, from: app}`). Fehlen Block und jedes `id`, tragen alle Befunde eine leere Kennung.
  - `exceptions` → **befristete Ausnahmen** ([AC-FA-CONF-004](lastenheft.md#ac-fa-conf-004)): nicht leere Liste von Objekten mit den Pflichtschlüsseln `id`, `rule`, `scope`, `owner`, `reason`, `approved_by`, `expires` und den optionalen `symbol`, `pattern` und `ref`. Außer `expires` ist jeder Wert ein YAML-String mit mindestens einem Zeichen, das kein Leerraum ist (`owner: 7` ist keiner; Leerraum ist hier jeder Unicode-Leerraum) — auch an einem optionalen Schlüssel: `symbol: ""` ist ein Fehler, nicht „kein Symbol“. Ein Alias zählt an **keinem** Schlüssel, auch nicht an `expires`. `id` hat die Form der Kennungen aus `rule_ids` und ist in der Liste eindeutig, ist aber keine Kennung eines Befunds. `rule` nennt einen Regelnamen aus der Tabelle in [SPEC-RULE-001](#spec-rule-001--regel-auswertung), und keine Regel, deren Befunde an `.a-check.yml` stehen (`shape-unused`, `root-unmatched`, `exception-expired`, `exception-unused`). `scope` ist **ein** Glob relativ zur Scan-Wurzel mit der Semantik von `layers`, ein führendes `./` entfällt, auch in Meldung und Bericht. `symbol` ist nur an einer Regel zulässig, deren Befunde nach *Befund-Felder* ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)) ein Symbol tragen können, `pattern` nur, wo sie ein Muster tragen können. `expires` ist ein Kalendertag in genau der Form `JJJJ-MM-TT`, zitiert oder nicht. **Fail-closed beim Laden (Exit 2,** die Meldung nennt Eintrag und Fehler**):** fehlender, leerer, doppelter oder unbekannter Schlüssel; ein Wert, der die Bedingung seines Schlüssels nicht erfüllt; ein `scope`, der absolut ist oder nach lexikalischer Normalisierung über die Scan-Wurzel hinausführt; zwei Einträge mit derselben `id`; ein Eintrag, der kein Objekt ist; ein Wert von `exceptions`, der keine nicht leere Liste ist. **Kein** Fehler ist eine Regel, die nicht eingeschaltet ist, und ein `scope`, unter dem keine Datei liegt. Fehlt der Block, gibt es keine Ausnahme.
  - `cycles` → **Zyklen zwischen Schichten** ([AC-FA-RULE-013](lastenheft.md#ac-fa-rule-013)): einziger zulässiger Wert `fail`, er schaltet die Regel `cycle` ein ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)); jeder andere Wert → Exit 2, auch ein leerer oder `null`. Fehlt der Schlüssel, gibt es die Regel nicht.
  - `coverage` → **Abdeckung als Befund** ([AC-FA-RULE-016](lastenheft.md#ac-fa-rule-016)): einziger zulässiger Wert `fail`, er schaltet die Regel `layer-unassigned` ein ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)) und die Abdeckungs-Diagnose ab ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)); jeder andere Wert → Exit 2, auch ein leerer oder `null`. Fehlt der Schlüssel, gilt die Diagnose ohne Befund.
  - `build_edges` → **Kanten aus Build-Dateien** ([AC-FA-EXTRACT-002](lastenheft.md#ac-fa-extract-002)): ein Objekt mit den Schlüsseln `dialect` (Pflicht, geschlossene Menge `{gradle-kotlin}`), `files` (Pflicht, nicht-leere Liste von Globs relativ zur Scan-Wurzel, dieselbe Glob-Semantik wie `layers`, ein führendes `./` entfällt), `modules` (optional, Map **Gradle-Projektpfad → Verzeichnis** relativ zur Scan-Wurzel) und `ignore_configurations` (optional, Liste von Namen oder Mustern in Dateinamen-Glob-Syntax — `*`, `?`, `[…]`, `\\` maskiert —, verglichen mit der ganzen **wirksamen** Konfiguration, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). **Fail-closed beim Laden (Exit 2):** unbekannter Schlüssel; `dialect` fehlt oder ist unbekannt; `files` fehlt oder ist leer, ein leerer Glob; ein Glob oder ein `modules`-Verzeichnis, das absolut ist oder nach lexikalischer Normalisierung mit `..` beginnt; ein `modules`-Schlüssel, der nicht mit `:` beginnt oder nur `:` ist; ein leeres `modules`-Verzeichnis; ein leerer oder als Muster nicht übersetzbarer Eintrag in `ignore_configurations`. **Fail-closed beim Scan (Exit 2,** vor jeder Ausgabe auf stdout**):** ein `files`-Glob ohne Treffer; ein Glob, dessen literaler Verzeichnis-Präfix einen Symlink enthält; eine gelesene Build-Datei, die sich nach dem Dialekt nicht zerlegen lässt ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). Eine getroffene Datei, die `exclude` ausnimmt, wird **übersprungen** (sie zählt aber zur Modul-Menge, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). Die Build-Dateien brauchen weder eine Sprache aus `languages` noch einen eigenen Schicht-Eintrag. Fehlt der Block, gibt es keine Build-Kanten und keinen Build-Hinweis.
  - `resolution` → Symbol→Layer-Auflösung **je Sprache** (Map Sprache → `{mode, roots, package_base, strict, target_by_file}`); `mode ∈ {path (Default), fixed-root, relative}`, `namespace` **reserviert** → Exit 2. `fixed-root`: `roots` vorangestellt; **bei gesetztem `package_base`** (gepunktete Sprache) zusätzlich Präfix-Strip + `.`→`/` (eine Pfad-Sprache wie C++ behält ihre `.`-Endungen); greift nur, wenn der Paket-Baum den Verzeichnis-Baum spiegelt ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). `relative`: Specifier, die `.`/`..` sind oder mit `./`/`../` beginnen, werden lexikalisch gegen das **Verzeichnis der importierenden Datei** normalisiert (`path.Clean`-Semantik); alle anderen Specifier (Bare-Imports) sowie Wurzel-Escapes (führendes `..` **nach** der Normalisierung) liefern eine **leere** Kandidatenmenge — das Roh-Symbol wird nicht als Pfad-Kandidat weitergereicht (kein Geister-Match, [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); `roots`/`package_base` sind bei `relative` unzulässig → Exit 2; Endungs-Agnostik gilt, solange die `layers`-Glob-Präfixe oberhalb der Dateiebene enden (verzeichnisbasierte Globs). **Mehr-Wurzel-Auflösung (deklarations-bewusst, fail-closed):** `fixed-root` mit **≥ 2** `roots` löst den internen FQN gegen die **real gescannten Dateien** auf. Für ein **deklarations-bewusstes** Backend (Kotlin, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) gilt eine Evidenz-Rangfolge, stärkste zuerst: (1) **deklariert** — eine gescannte Datei im Paket-Verzeichnis `root/pkg/` trägt das Symbol als **Top-Level-Deklaration** (unabhängig vom Dateinamen); (2) **nur-Paketverzeichnis** — `root/pkg/` existiert, aber keine Datei deklariert das Symbol (eine gleichnamige, das Symbol **nicht** deklarierende Datei — und ein **Wildcard-/Paket-Import** `a.b.*` → `a/b/`, der ein ganzes Paket-Verzeichnis trifft — zählt nur hier); (3) **keine** (Phantom, extern). Die echte Deklaration **sticht** damit den bloßen Datei-Namens-Match. Für die übrigen (nicht deklarations-bewussten) Backends gilt unverändert der Datei-Namens-Match (endungs-agnostisch, package==directory: ein Wildcard-/Paket-Import — Symbol mit Trailing-Dot — trifft das Paket-Verzeichnis, ein Symbol dessen Datei mit gestrippter Endung oder sein Paket-Verzeichnis). Die Schicht wird am Pfad des **auflösenden** Kandidaten via [SPEC-RULE-001](#spec-rule-001--regel-auswertung) bestimmt, nicht am Wurzel-Präfix. Es entscheidet die **stärkste vorhandene Evidenzstufe**; auf ihr löst **genau ein** Root (oder alle dieselbe Schicht). ≥ 2 Roots **verschiedener** Schichten auf der stärksten Stufe: auf Stufe **deklariert** (bzw. für nicht deklarations-bewusste Backends: Datei-Match) ⇒ echte Mehrdeutigkeit, **Exit 2 nach dem Scan** (ein FQN muss in höchstens eine Schicht auflösen; `expect`/`actual` same-layer löst sauber); auf Stufe **nur-Paketverzeichnis** (kein Deklarations-Treffer) ⇒ **extern** (fail-open — ohne Deklaration nicht diskriminierbar). Die Stufe *nur-Paketverzeichnis* **löst** damit rückwärtskompatibel, solange sie eindeutig ist; ganz ohne Evidenz ⇒ extern. Grenzen ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): ein intern gemeintes Symbol ohne Top-Level-Deklaration in gescanntem Code (verschachtelte Klasse, `object`-Member, generiert, Star-Import) bleibt still extern; die Deklarations-Auflösung ist **Kotlin-only** (übrige Backends: package==directory); datei-tiefe Globs sind eine heuristische Grenze. Fehlt der Block (oder eine Sprache) → Import-als-Pfad. Nutzt Sprache **und Pfad** der Quelldatei ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)/[SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). **`strict`** (optional, ein unzitierter YAML-Wahrheitswert `true` oder `false`; `false` ≡ fehlend) schaltet für diese Sprache die Regel `root-unmatched` ein ([AC-FA-RULE-016](lastenheft.md#ac-fa-rule-016), [SPEC-RULE-001](#spec-rule-001--regel-auswertung)); jeder andere Wert — leer, `null`, zitiert (`"true"`), `yes`/`on` oder ein anderer Typ — oder `strict: true` bei einem anderen `mode` als `fixed-root` oder ohne `roots` → Exit 2. Unzitiert heißt auch: ein erzwungener Tag (`!!bool "true"`, `!!bool yes`) → Exit 2. Ein Null-Eintrag in `roots` (`- ~`, `-`) wird übergangen und ist kein Eintrag. **`target_by_file`** (optional, ein unzitierter YAML-Wahrheitswert `true` oder `false` in jeder Schreibweise des YAML-Kerns (`True`, `TRUE`), `false` ≡ fehlend; dieselbe Strenge wie `strict`: leer, `null`, zitiert, `yes`, ein Alias, ein erzwungener Tag oder eine Liste → Exit 2) macht für diese Sprache die Schicht der real gefundenen Datei zur Zielschicht ([SPEC-RULE-001](#spec-rule-001--regel-auswertung), [AC-FA-CONF-001](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)); `true` bei einem anderen `mode` als `fixed-root` — auch bei fehlendem `mode`, dem Default `path` — → Exit 2. `roots` sind dafür nicht nötig (`fixed-root` mit nur `package_base` genügt).
  - `exclude` → **Scan-Scope**: Datei-Globs relativ zur Scan-Wurzel (dieselbe Glob-Semantik wie `layers`/`languages`); eine matchende Datei wird **vor** der Extraktion vollständig vom Scan ausgenommen — sie existiert für keine Prüfung (weder Import- noch `forbidden_constructs`- noch `constructs`-Erkennung, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). Der Ausschluss wirkt auf den **Verzeichnis-Walk**: ein Verzeichnis, dessen **ganzer Teilbaum** von einem rekursiven Muster (`**` oder `<präfix>/**`) gedeckt ist, wird **beschnitten** (nicht betreten) statt durchlaufen und dann datei-weise gefiltert — der Prune greift **vor** dem Lesen des Verzeichnisinhalts, sodass ein ausgeschlossener Teilbaum auch unlesbar oder sehr groß sein darf, ohne den Quelltext-Scan abzubrechen (für die Dateisuche von `shapes` und `build_edges` gilt das nicht, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion) Punkt 1); er ist beweisbar output-äquivalent zum Datei-Ausschluss (nicht-teilbaum-deckende Muster wie `<dir>/*` prunen **nicht**, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). Ein leerer Glob → Exit 2 (der ungültige Fall der ansonsten totalen Glob-Engine). Fehlt der Block, wird jede `languages`-Glob-Datei gescannt — byte-identisch zum bisherigen Verhalten ([AC-FA-CONF-001](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)).
- **Schicht-Rollen** ([AC-FA-RULE-006](lastenheft.md#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)): ein `layers`-Eintrag ist **entweder** eine Glob-Liste (`name: [globs]`) **oder** ein Objekt `{globs: [...], role: domain|app|port|adapter, direction: ...}` (`direction` optional). Fehlt `role`, wird es aus konventionellen Namen abgeleitet (`core`→`domain`, `ports`→`port`, `adapters`→`adapter`, `application`/`app`→`app`); `role:` hat Vorrang. Die Reinheits-Regeln (`core-impurity`/`app-impurity`/`port-impurity`/`lateral-adapter`) greifen über die Rolle, nicht den Namen — fremd benannte Schichten sind damit voll prüfbar. Optional trägt eine `port`-/`adapter`-Schicht zusätzlich eine **Richtung**, deren Wertebereich **rollen-abhängig** ist ([AC-FA-RULE-008](lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch), **orthogonal** zur Rolle): an `role: port` `inbound|outbound`, an `role: adapter` `driving|driven`. **Jede andere Kombination ist ein Konfigurationsfehler** (Exit 2); die Meldung nennt Schicht, Wert und die für **diese Rolle** gültige Menge — eine feste Menge zu nennen schickte den Leser auf die falsche Hälfte. Die Connectivity-Regel `port-direction-mismatch` prüft, dass ein Adapter nur Ports **seiner** Seite importiert — ohne `direction` keine Prüfung. Eine Schicht mit **effektiver** Rolle `port` kann zusätzlich `acknowledge: {port-scope: "<Begründung>"}` tragen ([AC-FA-CONF-002](lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)): eine Map **Meldung → Begründung**, zugelassen ist genau der Schlüssel `port-scope`, der Wert ein String, der nach Entfernen von Leerraum nicht leer ist. **Konfigurationsfehler** (Exit 2, die Meldung nennt Schicht und Fehler): `acknowledge` an einer Schicht, deren effektive Rolle (explizit oder per Namens-Inferenz) nicht `port` ist; ein anderer Schlüssel als `port-scope`; ein `acknowledge`, das keine Map, eine leere Map oder ein doppelter Schlüssel ist; eine Begründung, die fehlt, `null`, kein String oder nur Leerraum ist. Ein `a-check`, der den Schlüssel nicht kennt, lehnt ihn wie jeden unbekannten Schlüssel mit Exit 2 ab — eine Übergangsform gibt es nicht.
- Kein Include/Vererbung zwischen Config-Dateien (Lastenheft-Out-of-Scope).

## SPEC-EXTRACT-001 — Import-Extraktion

Präzisiert [AC-FA-EXTRACT-001](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)
und [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze).

Pro Datei, die einem Schicht-Glob entspricht, liefert das über `languages`
gewählte Backend die Menge der importierten Symbole/Module:

1. **Scan-Scope (`exclude`).** Der Verzeichnis-Walk wird an ausgeschlossenen
   Teilbäumen **beschnitten**, nicht nur die Datei-Extraktion gefiltert
   ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)):
   - Ein **Verzeichnis** wird **nicht betreten** (Prune), wenn ein `exclude`-Glob
     seinen **ganzen Teilbaum** deckt — d. h. der Glob ist `**` oder hat die Form
     `<präfix>/**`, dessen `<präfix>` das Verzeichnis matcht (`.security/**` prunt
     `.security`, `**/node_modules/**` jedes `…/node_modules`, `dist/**` `dist`).
     **Nur** solche rekursiven Teilbaum-Muster prunen: ein Single-Segment-`<dir>/*`,
     ein rand-genaues `<dir>/` oder ein Datei-Muster (`<dir>/*.go`) deckt nur
     **einen Teil** des Teilbaums und prunt **nicht** — sonst fielen Dateien, die
     der Glob gar nicht matcht, still aus dem Scope (False-Green,
     [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
     So bleibt der Prune **beweisbar output-äquivalent** zum Datei-Ausschluss:
     jede Datei unter einem geprunten Verzeichnis wäre ohnehin datei-ausgeschlossen.
     Die Scan-Wurzel selbst wird nie geprunet.
   - Eine **Datei**, die einem `exclude`-Glob entspricht, wird **vor** der
     Extraktion vollständig ausgenommen — sie wird nicht gelesen und liefert
     weder Import- noch `forbidden_constructs`- noch `constructs`-Treffer.
   Der Prune greift **vor** dem Lesen des Verzeichnisinhalts: ein unlesbarer
   oder sehr großer ausgeschlossener Teilbaum bricht den Scan nicht ab. Ein
   **nicht** ausgeschlossener unlesbarer Ordner bricht dagegen weiterhin
   fail-closed ab (kein stilles Überspringen —
   [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
   Dieser Punkt gilt für den Quelltext-Scan. Die **Dateisuche der `files`-Globs**
   von `shapes` und `build_edges` beschneidet nicht nach `exclude`, weil ein
   Treffer dort gesehen werden muss (Widerspruch bzw. Modul-Menge). Sie betritt
   nur Verzeichnisse, unter denen der Glob treffen kann: bis zum ersten `**`
   steht ein Glob-Segment für genau ein Pfad-Segment, das letzte für die Datei;
   im Segment mit `**` muss der Text davor zum Anfang des Pfad-Segments passen,
   danach zählt jede Tiefe. Ein Verzeichnis namens `.git` überspringt sie, außer
   das feste Anfangsverzeichnis des Globs liegt darunter (`.git/hooks/…`). Ein
   unlesbarer Ordner bricht ab, wenn die Suche ihn betritt, **auch** wenn
   `exclude` ihn nennt.
2. Die Datei wird zeilenweise gelesen.
3. Je Sprache werden konfigurierbare Muster angewandt (Defaults). **Bezeichner** in diesen Mustern bestehen aus
   ASCII-Buchstaben, Ziffern und `_` (in TypeScript auch `$`); ein Ziel in Anführungszeichen wird ganz gelesen. Bei Kotlin, Java, Rust und Python
   `import` endet das Symbol vor dem ersten anderen Zeichen und wird gekürzt aufgelöst (`firma.büro.Akte` → `firma.b`; auch
   eine falsche Schicht ist möglich); steht es am Anfang, entsteht kein Symbol, bei Java `import static` das Symbol `static`.
   Steht es in einem C#-Namensraum oder -Alias, im Modulpfad von Python `from`, in einem Go-Alias oder in den Namen links vom
   Ziel in TypeScript, passt die Zeile dann nicht und liefert nichts
   ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)):
   - **C++:** `#include "…"` / `#include <…>`
   - **Go:** `import "…"` sowie Block-Form `import ( … )`
   - **Rust:** `use …;` und `extern crate …;` inkl. Alias-Form (`use x as y;` → `x`)
   - **Kotlin:** `import …`, gelesen aus der Lexik des Dialekts `kotlin` (Absatz *Sollform-Anweisungen* unten). Eine **Direktive** beginnt mit dem Bezeichner `package` oder `import`, dem auf derselben Zeile ein
     Bezeichner folgt (auch in Backticks), und steht am Anfang einer Zeile, hinter einer anderen Direktive derselben Zeile oder hinter den Annotationen nach `@file:` am Zeilenanfang, dort außerhalb von `(…)` und `[…]` bis zum Zeilenende. Zu ihr gehören der Name
     (Bezeichner und Punkte), `.*`, `as` mit Alias und folgende `;`. Leerraum dazwischen ist erlaubt, ein Umbruch nur vor `.`, `*`, `as` und `;`. Ein Kommentar ist kein Umbruch, auch wenn er einen enthält. Backticks gehören nicht zum Symbol (``a.`in`.B`` → `a.in.B`). Jede `import`-Direktive
     liefert ihr Symbol an der Zeile von `import`; beginnt ihr Name nicht mit einem ASCII-Buchstaben oder `_`, liefert sie keines und ist eine Fundstelle der Grenz-Diagnose, ebenso ein `import` mit folgendem Namen im Code, das keine Direktive ist (`as`, `in`, `is` und `else` zählen nicht als Name: dort ist `import` selbst ein Bezeichner). Eine Zeile in einer Zeichenkette ist keine Direktive. Lässt sich die Datei nicht lexen, gilt das Muster `import …` am Zeilenanfang der kommentarfreien Quelle, mit
     höchstens einem Symbol je Zeile. In Kotlin beendet auch ein CR ohne folgendes LF eine Zeile, für alles, was aus der Datei gelesen wird
   - **Java:** `import …;` inkl. `import static …;` (das `static` wird übersprungen, das `;` ignoriert)
   - **Python:** `import a.b.c` (inkl. Alias-Form `import a.b as x` → `a.b`) sowie
     `from a.b import c` → Modulpfad `a.b` (die importierten Namen werden nicht
     expandiert); **relative** Importe (führender Punkt: `from . import x`,
     `from ..pkg import y`) werden **nicht** gegriffen — eine dokumentierte
     Grenze der Python-Extraktion
     ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)),
     unabhängig vom `relative`-Auflösungs-Modus
     ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)), den
     Specifier-Sprachen wie TypeScript nutzen
   - **C#** (Schlüssel `csharp`): `using`-**Direktiven** → gepunkteter Namespace —
     `using A.B;` (inkl. `global using …;` und `using static …;`, Schlüsselwörter
     übersprungen) sowie Alias-Form `using X = A.B;` → `A.B` (das Ziel; der
     Alias-Name wird nie geliefert). Das `;` **direkt nach** dem gepunkteten Namen
     ist Teil des Musters — `using`-**Statements** (`using var x = …;`,
     `using (…)`, `using T x = …;`) matchen dadurch nie. Typ-Aliasse auf
     generische Typen, `extern alias`, `global::`-Qualifizierer und
     `namespace`-Deklarationen werden nicht gegriffen
   - **TypeScript** (Schlüssel `typescript`): ES-Module-Formen → **Modul-Specifier**
     (String in `'…'` **oder** `"…"`, gleichwertig; Semikolon optional/ASI, nicht
     Teil des Musters): `import … from '…'` (inkl. `import type` und
     Inline-`type`-Modifier), Seiteneffekt `import '…'`, Re-Export
     `export … from '…'` (inkl. `export * from`, `export * as ns from`,
     `export type … from`), Interop `import X = require('…')` sowie die
     Fortsetzungszeile `} from '…'` mehrzeilig umbrochener Imports/Re-Exports.
     Der Mittelteil zwischen `import`/`export` und `from` ist auf
     Import-Clause-Zeichen beschränkt (Bezeichner, `{ } * ,`, Whitespace — kein
     `=`, `(`, `.`, keine Quotes) — Ausdrucks-Zeilen (`export const q =
     knex.from('users')`, dynamisches `import(…)`/`require(…)`) matchen nie;
     Triple-Slash-Direktiven fallen dem Kommentar-Strip zu; Template-Literale
     und JSX-Textzeilen sind die bestehende String-Grenze
     ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
     Weitere dokumentierte Grenzen: Specifier mit `//` (URL-Importe) fallen dem
     Kommentar-Strip zu; `import`/`export` direkt vor `{` oder `*` mit `from` auf derselben Zeile
     sowie ein nacktes `from '…'` auf eigener (nicht `}`-geführter) Zeile
     werden nicht gegriffen
4. Import-ähnliche Zeilen in Zeilen-/Block-Kommentaren werden **nicht**
   gewertet (`//` und `/* */` werden entfernt). Das C-artige Kommentar-Stripping
   gilt **nur für die C-Syntax-Sprachen**; **Python** wird nicht C-gestrippt —
   seine `#`-Kommentarzeilen werden von den zeilen-verankerten Mustern nie
   gewertet, und eine `/*`-artige Bytefolge in einem Python-String-Literal
   (z. B. das Glob `"**/*.py"`) darf keine echten Imports verschlucken.

   **Kotlin:** Kommentar ist genau, was die Lexik des Dialekts `kotlin` (Absatz *Sollform-Anweisungen* unten) als Zeilen- oder Block-Kommentar liest, auch in einem Vorlagen-Ausdruck `${…}`. Aller andere Text
   bleibt, auch der Inhalt der Zeichenketten und eine Shebang-Zeile; ein `/*`, `//` oder Backtick in einer Zeichenkette hat keine Bedeutung. Lässt sich die Datei so nicht lexen, gelten für sie
   die folgenden Regeln dieses Schritts wie für die übrigen Sprachen. Was ein Kommentar hinterlässt, ist in beiden Fällen gleich.

   **Wo ein Blockkommentar endet:** am ersten `*/`. In **Kotlin** und **Rust** braucht jedes `/*` darin ein eigenes `*/`, von links nach rechts gezählt, ohne Rücksicht auf Anführungszeichen und `//`;
   `/* /* */ */ import a.B` liefert `a.B`, und ein Import zwischen innerem und äußerem Ende zählt nicht. Schließt sich der Kommentar so bis zum Dateiende nicht, endet er auch dort am
   ersten `*/`, ohne ein solches am Dateiende.

   **Was ein Blockkommentar hinterlässt:** seine Zeilenumbrüche. Hat er keinen, bleibt genau **ein Leerzeichen**, wenn links von ihm ein
   Wortzeichen (Unicode-Buchstabe, Unicode-Ziffer, `_`, `$`) steht und rechts ein Wortzeichen oder `"`; sonst bleibt nichts. Kommentare direkt
   hintereinander zählen wie einer. `import/* */java.sql.X` wird so zu `import java.sql.X`, `java.sql./* */X` zu `java.sql.X`. Grenzen
   ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)):
   - **TypeScript**, ohne Import: `import` oder `export` direkt vor `{` oder `*`, wenn `from` auf derselben Zeile steht, mit oder ohne Kommentar dazwischen (`import{a} from …`, `import/* */{a} from …`).
   - **Go**, ohne Import: kein Leerraum und kein Kommentar vor dem Pfad (`import"…"`, `import x"…"`); der Punkt-Import, wenn ein Kommentar statt Leerraum direkt vor oder hinter dem Punkt steht
     (`import/* */. "…"`, `import ./* */"…"`).

   **Zeichenketten-Literale werden dabei übersprungen**, damit ein `/*` oder `//`
   **darin** keinen Kommentar öffnet: der Scanner kennt die Begrenzer `"`, `'` und
   `` ` `` und übernimmt ihren Inhalt verbatim. Ein Backslash escapt das nächste
   Byte (nicht in Backtick-Literalen); `"`- und `'`-Literale enden **auch am
   Zeilenumbruch** (mehrzeilig ist davon nur das `"`-Literal in Rust; ein unbalancierter Begrenzer kostet damit
   höchstens seine Zeile), Backtick-Literale laufen bis zum schließenden Begrenzer.
   **Leitplanke:** der Scanner verschluckt im Zweifel **weniger** — ein
   stehengebliebener Kommentar ist ein sichtbares Falsch-Positiv, eine verschluckte
   Zeile ein stilles Falsch-Negativ. **Ausgewiesene Grenzen** hierzu: ein
   unbalanciertes Apostroph (Rust-Lifetime `&'a str`) lässt die Kommentare **seiner
   Zeile** stehen — für die zeilen-verankerten Import-Muster folgenlos, wirksam nur
   für `constructs`/`forbidden_constructs` in derselben Zeile; und Raw-String-Formen
   mit eigener Syntax (C++ `R"(…)"`, Rust `r#"…"#`, Text-Blöcke in Java und C#, C# `@"…"`),
   mehrzeilige `"`-Literale in Rust und Zeichenketten innerhalb einer Vorlage (C# `$"{f("…")}"`, TypeScript `` `${f(`…`)}` ``)
   werden **nicht** erkannt; endet eine solche Form auf `\` (Rust `r"a\"`, C# `@"a\"`), gilt das auch für die nächste Zeichenkette der Zeile. Ein `/*` darin gilt als Kommentaranfang; was bis zum nächsten `*/` folgt, wird nicht gelesen. Für eine nicht lesbare Kotlin-Datei gilt das ebenso. **In Rust und in einer solchen Kotlin-Datei gilt die Leitplanke dann nicht
   uneingeschränkt:** Steht weiter unten ein überzähliges `*/`, auch in einem Zeilenkommentar oder einer Zeichenkette, und gleicht es die Zählung aus, endet der Kommentar erst dort.

   Import-ähnliche Zeilen in **String-Literalen** bleiben eine **ausgewiesene
   Heuristik-Grenze**: steht das Literal auf einer Zeile, greift kein Muster darin. In einer mehrzeiligen
   Zeichenkette ist ihr Inhalt Text wie jeder andere: Eine Import-Zeile darin zählt als Import, in **Python**, **Go** und **TypeScript** auch zwischen `/*` und `*/`. In **Kotlin** zählt sie nur, wenn sich die Datei nicht lexen lässt;
   eine Deklarations-Zeile an Spalte 0 zählt dort immer als Deklaration. Wo die Heuristik an
   ihre Grenze stößt (z. B. ein framework-fremdes `Queue.h` unter einem
   `Q[A-Za-z]`-Muster oder ein Treffer in einem String), wird die Grenze
   ausgewiesen, nicht verschwiegen; `markers.ignore_symbols` erlaubt eine
   dokumentierte Ausnahme.
5. Ergebnis je Datei: eine **deduplizierte, stabil sortierte** Symbolmenge
   (siehe [SPEC-DET-001](#spec-det-001--determinismus-vertrag)).

**Deklarations-Extraktion (deklarations-bewusste Backends):** zusätzlich zur Import-Menge
liefert ein deklarations-bewusstes Backend die Menge der **Top-Level-Deklarationsnamen** einer
Datei — für **Kotlin** (ein Name in Backticks zählt ohne diese): `fun` (inkl. Extension `fun R.name`, gewertet wird der Deklarationsname
`name`), `val`/`var`/`const val`, `class` (inkl. `data`/`sealed`/`enum`/`annotation class`),
`object`, `interface`, `sealed interface`, `typealias`; an **Spalte 0** verankert (eingerückte
Member zählen nicht) und **Kommentar-gestrippt** wie die Import-Muster (eine Deklarations-ähnliche
Zeile in einem Kommentar zählt **nicht**) — eine solche Zeile in einem **mehrzeiligen
String-Literal** bleibt die ausgewiesene Heuristik-Grenze
([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Nur
**Top-Level**-Deklarationen (verschachtelte/Member-Deklarationen und Deklarationen in nicht
gescanntem/generiertem Code werden nicht indiziert). Die Menge — dedupliziert und stabil sortiert
([SPEC-DET-001](#spec-det-001--determinismus-vertrag)) — speist die **deklarations-bewusste
Mehr-Wurzel-Auflösung** ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)). In dieser Fassung
ist **Kotlin** das einzige deklarations-bewusste Backend; alle übrigen liefern ein **leeres**
Deklarations-Set (No-op, kein Verhaltenswechsel).

Nur direkte Imports (keine transitive Auflösung über Modulgrenzen);
Toolchain-gestützte Backends sind Lastenheft-Out-of-Scope.

**Zulässige Backend-Menge** (normativ, Owner dieser Spec): genau `{cpp, go, rust, kotlin, java, python, csharp, typescript}`.
Ein `languages`-Schlüssel außerhalb dieser Menge ist ein **Konfigurationsfehler** (Exit 2,
[SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) — der Extraktions-Adapter
validiert die `languages`-Schlüssel gegen seine Backend-Registry, **bevor** er Dateien liest
(kein stiller No-Op / falsch-grün für nicht unterstützte Sprachen). Ein neues Backend erweitert
die Registry — die Menge lebt an **einer** Stelle.

Neben Importen erkennt das Backend optionale `forbidden_constructs`-Muster
([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)) text-heuristisch je
Schicht — dieselbe Muster-Mechanik, anderer Treffertyp (Sprachkonstrukt statt
Import), je Muster und Datei **ein** Treffer an der ersten Zeile; sie speist `port-impurity` an
Port-Schichten und `forbidden-construct` an allen anderen
([SPEC-RULE-001](#spec-rule-001--regel-auswertung)).

**Konstrukt-Treffer (`constructs`).** Ebenfalls text-heuristisch, aber **zonen**-statt
schicht-gebunden ([AC-FA-RULE-011](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)):
je gescannter Datei wird **jeder** `constructs`-Eintrag zeilenweise gegen die **vorbereitete**
Quelle geprüft — **dieselbe** Vorbereitung wie für Importe und `forbidden_constructs`
(Schritt 4), keine eigene — außer für einen Eintrag mit `strings: ignore` (unten). Für die **C-Syntax-Sprachen** sind Kommentare damit entfernt
(Zeilennummern erhalten): ein Treffer, der ausschließlich in einem Kommentar steht, entsteht
dort nicht — eine bewusste, ausgewiesene Divergenz zu einer `grep`-Referenz
([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Für **Python**
gilt das **nicht**: seine Quelle wird nach Schritt 4 bewusst **nicht** C-gestrippt, und ein
`#`-Strip wäre hier die schlechtere Wahl — ein `#` in einem String-Literal würde den Zeilenrest
verschlucken und einen echten Treffer **verbergen** (False-Green, die schwerere Fehlerklasse).
Ein `constructs`-Treffer in einem Python-Kommentar wird also gemeldet; das ist die ausgewiesene
Grenze, keine stille Setzung. String-Literale bleiben die bestehende Grenze — außer für einen
Eintrag mit **`strings: ignore`** in einer **Kotlin**- oder **Go**-Datei: dort wird die Datei für
diesen Eintrag zerlegt und **vor** der Vorbereitung aus Schritt 4 umgeschrieben, indem jede
Zeichenkette und jedes Zeichen-Literal **samt Anführungszeichen** Byte für Byte durch Leerzeichen
ersetzt wird; ein Zeilenumbruch darin bleibt, die Zeilennummern also auch. Für diesen Eintrag ist die
Vorbereitung damit eine eigene. Kommentare bleiben stehen (Schritt 4 entfernt sie danach wie bisher).
**Kotlin** wird mit dem Lexer des Dialekts `kotlin` zerlegt (Absatz *Sollform-Anweisungen* unten):
Zeichenketten sind `"…"` und `"""…"""`, auch mit `n` führenden `$` (`$$"…"`), Zeichen-Literale `'…'`.
**Code bleibt** innerhalb einer Zeichenkette ein Vorlagen-Ausdruck — `{…}` nach mindestens `n` `$`,
samt Inhalt bis zur passenden `}` — und eine einfache Vorlage: der Bezeichner nach mindestens `n` `$`
(ein Buchstabe oder `_`, dann Buchstaben, Ziffern und `_`, Unicode wie in Kotlin; die `$` selbst
werden ausgeblendet). Eine Zeichenkette **in** einem Vorlagen-Ausdruck ist wieder eine Zeichenkette
und wird ausgeblendet, ihre Vorlagen wieder nach derselben Regel. Code ist auch ein Backtick-Bezeichner
außerhalb einer Zeichenkette und als Vorlage `` $`name` `` (nach mindestens `n` `$`); ein Backtick im
übrigen Text einer Zeichenkette ist Text.
**Go** wird mit dem Scanner der Go-Standardbibliothek zerlegt: Zeichenketten sind interpretierte
(`"…"`) und Roh-Zeichenketten (`` `…` ``), Zeichen-Literale `'…'`; Vorlagen gibt es nicht. Auch ein
Import-Pfad ist in Go eine Zeichenkette und wird ausgeblendet. Meldet der
Zerleger der Sprache einen Fehler — eine offene Zeichenkette, ein offener Kommentar, ein unzulässiges
Zeichen —, oder ist die Datei weder Kotlin noch Go, gleicht der Eintrag die Vorbereitung aus Schritt 4
ungekürzt ab, und jeder Treffer trägt eine **Form** für den Hinweis aus
[SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes): `Datei für Zeichenketten nicht
lesbar` bzw. `Zeichenketten in <sprache> nicht erkannt` (`<sprache>` ist der `languages`-Schlüssel). Ohne `strings: ignore` tragen Treffer keine Form. Die Prüfung läuft über **alle** gescannten Dateien,
auch über solche in **keinem** `layers`-Glob (das Monopol ist eine Aussage über den Baum, nicht
über eine Schicht); `exclude` greift wie bisher davor. Je Treffer werden der **Index des
`constructs`-Eintrags**, die Zeile und — bei `match: regex` — der **erste Treffer** der Regex in dieser Zeile geliefert (am weitesten links, bei mehreren die Wahl der RE2-Auswertung wie `regexp.FindString`, nicht die längste; aus der Zeile, gegen die abgeglichen wurde — der **vorbereiteten**, also ohne Kommentare (Schritt 4) und mit `strings: ignore` ohne die ausgeblendeten Zeichenketten, deren Zeichen dort Leerzeichen sind; der Treffer ist darum nicht immer ein Teilstring der Quelle; ein leerer Treffer wird nicht geliefert) — nicht bloß der Mustertext, damit die
Regel-Auswertung die Zone am Eintrag selbst entscheidet und zwei Einträge mit gleichem Muster,
aber verschiedenen Zonen nicht verwechselt werden können. Ergebnis je Datei: dedupliziert je
(Eintrag, Zeile) und stabil sortiert nach (Eintrag, Zeile)
([SPEC-DET-001](#spec-det-001--determinismus-vertrag)). Die Treffer speisen die
`construct-leak`-Regel ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)).

**Sollform-Anweisungen (`shapes`).** Unabhängig vom Walk über `languages` und `layers` liest die
Extraktion jede Datei, die ein `shapes`-Eintrag nennt, sowie dessen `expect`-Datei, und liefert
je Datei die Folge ihrer **Anweisungen auf oberster Ebene** — je Anweisung die normalisierte Form
und die Original-Zeile ([AC-FA-RULE-012](lastenheft.md#ac-fa-rule-012)). Die Vorbereitung ist
**eigen**, nicht die der Import-Extraktion: sie muss Zeichenketten vollständig kennen, weil eine
Klammer in einer Zeichenkette sonst die Zerlegung verschöbe. Dialekt **`kotlin`**:

1. **Lexik.** Gelesen wird UTF-8; ein BOM am Dateianfang entfällt. Ein **Zeilenende** ist `LF`,
   `CRLF` oder ein einzelnes `CR` (jeweils genau eines); **Leerraum** sind Leerzeichen, Tabulator,
   Seitenvorschub und Zeilenende — jedes andere Zeichen, auch anderer Unicode-Leerraum, ist Code.
   Erkannt werden: Zeilen-Kommentar `//` bis Zeilenende; Block-Kommentar `/* … */`,
   **verschachtelt** (jedes `/*` erhöht, jedes `*/` senkt die Tiefe); eine Shebang-Zeile `#!` als
   erste Zeile wie ein Zeilen-Kommentar; Zeichenkette `"…"` mit Backslash-Escape, endet spätestens
   am Zeilenende (danach offen ⇒ Fehler); Roh-Zeichenkette `"""…"""`, mehrzeilig, ohne Escape,
   endet an der ersten Folge von mindestens drei `"` — überzählige `"` davor gehören zum Inhalt;
   beide Zeichenketten-Formen dürfen ein **Dollar-Präfix** tragen — `n ≥ 2` Zeichen `$` unmittelbar
   vor dem öffnenden `"` (`$$"…"`, `$$$"""…"""`); ohne Präfix gilt `n = 1`. Eine **Vorlage** beginnt
   in der Zeichenkette erst, wenn vor `{` eine Folge von **mindestens** `n` Zeichen `$` steht — die
   letzten `n` gehören zur Vorlage, davor stehende sind Inhalt; eine kürzere Folge ist Inhalt, ebenso
   `$` vor einem gewöhnlichen Bezeichner. Steht nach einer Folge von **mindestens** `n` Zeichen `$` ein
   **Backtick** und auf derselben Zeile nach mindestens einem Zeichen ein weiterer, ist das eine Vorlage mit Backtick-Bezeichner:
   sie reicht bis zu diesem Backtick, und ein `"` darin beendet die Zeichenkette **nicht**. Sonst sind `$` und Backtick Inhalt. Gezählt wird **vorwärts** beim Lexen, nicht rückwärts vom `{`: ein
   Backslash in `"…"` maskiert das **nächste** Zeichen, und ein maskiertes `\$` ist Inhalt und
   **beendet** eine laufende `$`-Folge. Beispiele, Zeichen für Zeichen gezählt: `"\${x}"` —
   `\$` maskiert, vor `{` keine Folge, **Text**; `$$"\$${x}"` (Zeichen `\ $ $ {`) — das erste `$`
   ist maskiert, vor `{` steht eine Folge der Länge **1** < `n = 2`, **Text**; `$$"\$$${x}"`
   (Zeichen `\ $ $ $ {`) — vor `{` eine Folge der Länge **2**, **Vorlage**, das maskierte `$`
   davor ist Inhalt. In `"""…"""` gibt es keine Maskierung. Das Ende einer Vorlage wird über die
   **Klammer-Tiefe** des eingebetteten Ausdrucks gefunden (der Ausdruck kann selbst Zeichenketten,
   Kommentare und `{}` enthalten und wird dafür rekursiv gelext; mehr als **200** Vorlagen ineinander sind ein Fehler); eine Folge von `$` direkt vor
   `"`, die nicht in einer Zeichenkette steht, ist immer ein Präfix; Zeichen-Literal `'…'` mit Backslash-Escape (`'{'` ist kein Block; ein Zeilenende vor dem schließenden `'` ist ein Fehler, auch direkt nach einem Backslash);
   Bezeichner in Backticks `` `…` `` als ein Token. Alles andere ist Code.
2. **Normalisierung.** Kommentare entfallen. Zeichenketten, Zeichen-Literale und
   Backtick-Bezeichner bleiben **byte-genau** stehen, einschließlich ihres Inhalts an Leerraum,
   Kommentar-ähnlichem Text und Vorlagen. Leerraum im Code — auch Zeilenumbrüche, auch der Platz,
   den ein entfernter Kommentar hinterlässt — entfällt, **außer** er trennt zwei **Wortzeichen**
   (Unicode-Buchstabe, -Ziffer, `_`) oder zwei **Operatorzeichen** (jedes andere druckbare Zeichen
   außer `( ) [ ] { } , ; .` und den Begrenzern von Zeichenketten und Literalen); dann wird er zu
   genau einem Leerzeichen. Ein Zeilenende, das eine Anweisung beendet (Schritt 3), wird **nicht**
   zu Leerraum, sondern zur Grenze.
3. **Zerlegung.** Geführt wird ein Stapel offener Klammern `(`, `[`, `{`; eine schließende Klammer
   muss zur obersten offenen passen. Eine **Grenze** liegt bei `;` und bei einem Zeilenende, wenn
   (a) die oberste offene Klammer `{` ist oder keine offen ist — innerhalb von `(` und `[` ist ein
   Zeilenende Leerraum —, (b) die nächste Zeile mit Code nicht mit `{`, `.` oder `?.` beginnt und
   (c) der letzte Code vor dem Zeilenende nicht auf ein Operatorzeichen, `,` oder `.` endet. Eine Grenze
   **auf oberster Ebene** beendet die Anweisung; eine Grenze **innerhalb** von `{…}` wird als
   genau ein `;` in die Anweisung geschrieben, wobei aufeinanderfolgende Grenzen zu einer
   zusammenfallen und eine Grenze direkt nach `{` oder direkt vor `}` entfällt. Leere Anweisungen
   entstehen nicht. Die **Original-Zeile** einer Anweisung ist die Zeile ihres ersten Zeichens, das weder Leerraum
   noch Kommentar ist — der Beginn einer Zeichenkette, eines Zeichen-Literals oder eines
   Backtick-Bezeichners zählt dazu. Eine Datei ohne Code hat **null** Anweisungen; ihre
   **Zeilenzahl** (für Meldungen ohne eigene Anweisung) ist die Zahl ihrer Zeilen, mindestens 1.
4. **Fehler (Exit 2).** Eine Datei, an deren Ende ein Kommentar, eine Zeichenkette, eine Vorlage
   oder eine Klammer offen ist, oder in der eine schließende Klammer nicht zur offenen passt, lässt
   sich **nicht zerlegen**; die Meldung nennt Datei und Zeile der Ursache. Es gibt keine teilweise
   Auswertung.

Die Zerlegung ist eine **Fortsetzungsregel, keine Grammatik**; beide Fehlrichtungen sind
fail-safe — zu fein getrennt muss jedes Stück erlaubt sein, zu grob getrennt das Ganze. Sie kann
eine legitime Datei rot färben, aber keine unerlaubte Anweisung in eine erlaubte einbetten
(ausgewiesene Grenze, [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
Dieselbe Vorbereitung gilt für die `literal`-Einträge in `allow`
([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)); sie geschieht im **validierenden
Einstieg** der Extraktion, ohne Datei-Walk, und liegt damit auch dem no-scan-Pfad
`--print-graph` zugrunde. Der Kern erhält die `literal`-Einträge normalisiert und liest selbst nichts.

**Kotlin-Textmodell: Namen und Supertypen** ([AC-FA-EXTRACT-003](lastenheft.md#ac-fa-extract-003),
[AC-FA-RULE-015](lastenheft.md#ac-fa-rule-015)). Ist `qualified_names` gesetzt oder `implements`
konfiguriert, lext die Extraktion jede gescannte Kotlin-Datei zusätzlich mit der Lexik des
`shapes`-Dialekts `kotlin` (oben); Kommentare (auch KDoc), Zeichenketten und Vorlagen darin sind damit
nie Code. Lässt sich die Datei nicht lexen, entfallen für sie Namen und Supertypen (Fundstelle
`Datei für Namen und Supertypen nicht lesbar`, Zeile 1); ihre Importe bleiben.

1. **Namen** (nur mit `qualified_names: [kotlin]`). Ein Name ist eine maximale Folge
   Bezeichner (`.` Bezeichner)+ aus Code-Token ohne Leerraum dazwischen; Kommentare dazwischen zählen nicht
   (Bezeichner: Wortzeichen, nicht mit einer Ziffer beginnend, oder ein Backtick-Bezeichner; die Backticks
   gehören nicht zum Namen). Nicht gelesen werden die Token einer **Direktive** (Schritt 3, **Kotlin**; ein Aufruf
   `import(…)` ist keine); was auf ihrer Zeile sonst steht, zählt. Ein Name zählt, wenn er mit `<package_base>.` aus `resolution.kotlin`
   beginnt oder ein `tech`-Muster trifft. Sein **Symbol** reicht bis einschließlich des ersten Segments,
   das mit einem Großbuchstaben beginnt, sonst ist es der ganze Name. **Umbruch:** Folgen
   Bezeichner (`.` Bezeichner)* — auch aus einem einzigen Segment —, die nur durch Zeilenumbrüche
   getrennt sind, an die je ein `.` grenzt (letztes Code-Token vor dem Umbruch oder erstes danach),
   bilden eine **Verbindung**: ihre Teile, mit `.` verbunden, in Lesereihenfolge. Trägt der **erste**
   Teil ein großgeschriebenes Segment, zählt er wie jeder Name (der Typ ist vollständig, was folgt,
   ist ein Aufruf); sonst zählt kein Teil der Verbindung als Name, und beginnt die Verbindung mit
   `<package_base>.` oder trifft sie ein `tech`-Muster, ist sie eine Fundstelle `voll qualifizierter
   Name über Zeilenumbruch` an der Zeile ihres ersten Teils. Je Datei wird jedes Symbol einmal übernommen (an der ersten Zeile),
   und nicht, wenn die Import-Extraktion dasselbe Symbol in dieser Datei liefert. Die Symbole stehen bei
   den Importen der Datei und durchlaufen Auflösung, Regeln, `allowed_imports` und
   `markers.ignore_symbols` wie diese.
2. **Supertypen und Art** (nur mit `implements`). Bezeichner sind dieselben wie in Punkt 1; ein
   Backtick-Bezeichner ist nie eines der unten genannten Schlüsselwörter (`` `where` `` ist ein Name). Eine Deklaration ist ein Code-Token `class`, `object`
   oder `interface`, dem nicht `::` vorausgeht, mit folgendem Bezeichner (der Name); ein `object`, auf
   das kein Bezeichner folgt, ist nach `companion` das `Companion`, sonst anonym. **Kopf:** nach dem
   Namen werden übergangen — Typparameter `<…>` (balanciert über `<`/`>`; ein `>` direkt nach `-`
   zählt nicht), Modifizierer, Annotationen `@` Bezeichner (`.` Bezeichner)* (auch `@Ziel:Name`) mit
   optionalem `(…)`, `constructor`, eine Parameterliste `(…)` (balanciert über `(`/`)`). Ist das
   nächste Code-Token `:`, beginnt die **Supertyp-Liste**; sonst hat die Deklaration keine.
   **Liste:** die Ebene zählen nur `(`, `[`, `{`; die Liste endet an `{` oder am Bezeichner `where` auf
   Ebene 0, oder an einem Zeilenumbruch auf Ebene 0, **nachdem der erste Eintrag begonnen hat** — ein
   Typname gelesen oder ein Funktionstyp mit `(` geöffnet; eine Annotation beginnt keinen Eintrag —, wenn das
   letzte Code-Token davor kein `,` und das erste danach kein `,` ist — Umbrüche zwischen `:` und dem
   ersten Eintrag beenden nichts —, an `;` auf Ebene 0 und an einer schließenden Klammer, die Ebene 0
   unterschreitet (`foo(object : X)`). Kommata auf Ebene 0 trennen Einträge. **Eintrag:** nach optionalen
   Annotationen der **Typname** — Bezeichner (`.` Bezeichner)* —; ist das nächste Code-Token `<`,
   werden die Typargumente bis zum passenden `>` übergangen (Kommata und Umbrüche darin trennen und
   beenden nicht, `->` zählt nicht); was danach bis zum nächsten Komma auf Ebene 0 steht
   (Konstruktor-Argumente, `by …`), zählt nicht. Ein Eintrag, der mit `(` beginnt, hat keinen
   Typnamen. Jede benannte Deklaration kommt mit ihrem **vollen Namen** — Paket der Datei,
   umschließende Deklarationen, Name —, ihrer **Art** (`interface`, auch nach `fun`, `sealed`,
   `expect`; sonst Klasse) und ihrer Datei in den **Typ-Index**. Eine Deklaration **umschließt** eine
   andere, wenn deren Token im **Rumpf** der ersten liegen — dem `{…}` (balanciert über `{`/`}`), das ihre
   Supertyp-Liste beendet, sonst dem ersten `{` auf Ebene 0 nach dem Ende des Kopfs, der Liste oder der
   `where`-Bedingungen (auch über einen Zeilenumbruch, Allman), wenn bis dahin kein Code-Token außerhalb
   dieser steht; ein `{` in einem `by`-Ausdruck, das die Liste beendet, gilt dabei als Rumpf; ein unbenanntes
   `companion object` heißt dabei `Companion`, ein anonymes `object` umschließt nichts. Eine `class`-,
   `object`- oder `enum class`-Deklaration trägt ihre Typnamen, ihre umschließenden Deklarationen und
   ihre Zeile weiter.

**Build-Kanten (`build_edges`).** Unabhängig vom Walk über `languages` liest die Extraktion jede
Datei, die ein `files`-Glob des Blocks trifft und `exclude` nicht ausnimmt
([AC-FA-EXTRACT-002](lastenheft.md#ac-fa-extract-002)), und liefert je Datei ihre Kanten und ihre
Build-Fundstellen. Dialekt **`gradle-kotlin`**:

1. **Vorbereitung.** Lexik, Normalisierung und Klammer-Stapel des `shapes`-Dialekts `kotlin`
   (oben); was sich dort nicht zerlegen lässt, ist Exit 2 mit Datei und Zeile. Kommentare und der
   Inhalt von Zeichenketten sind damit nie Code — ein `project(":x")` im Kommentar oder in einem
   Text ist keine Kante.
2. **Blöcke.** Ein **`dependencies`-Block** ist der Bezeichner `dependencies`, unmittelbar gefolgt
   von `{` (Leerraum und Kommentare dazwischen zählen nicht; ein vorangestellter Empfänger wie in
   `commonMain.dependencies {` ändert nichts). Gesucht wird auf **jeder** Tiefe, auch innerhalb
   anderer Blöcke (`kotlin { sourceSets { … } }`), **außer** innerhalb eines Blocks, dessen
   einleitender Bezeichner `buildscript` (Klassenpfad des Build-Skripts), `subprojects` oder
   `allprojects` (Abhängigkeiten **anderer** Projekte, die diese Datei nur einträgt) ist. Gelesen
   werden die **Anweisungen auf der obersten Ebene** des Blocks, getrennt wie in der Zerlegung des
   Dialekts `kotlin`; eine Anweisung, die selbst ein `dependencies`-Block ist, ist ein eigener Block
   und keine Fundstelle. Die **Zeile** einer Anweisung ist die Zeile ihres ersten Codezeichens.
3. **Formen.** Eine **einfache Zeichenkette** ist ein Literal `"…"` ohne Dollar-Präfix und ohne
   Roh-Form (`"""…"""`); eine **Vorlage** ist jedes `$` in ihrem Inhalt. Eine Anweisung ist
   — normalisiert — `<konfiguration>(<argumente>)`, optional gefolgt von **einem** Block `{…}`;
   `<konfiguration>` ist ein Bezeichner aus Wortzeichen, der nicht mit einer Ziffer beginnt. Die
   Argumente werden zuerst **einmal** aus `testFixtures(…)`, `platform(…)` oder
   `enforcedPlatform(…)` gelöst und dann eingeordnet, `P`, `G`, `A` je eine einfache Zeichenkette
   ohne `$`, `\` und Leerraum, `P` beginnt mit `:` und ist mehr als `:`:
   - `project(P)`, `project(P,"…")`, `project(path=P)`, `project(path=P,configuration="…")` →
     **Projektkante** auf `P`;
   - `project()` → **Eigenbezug**: keine Kante, keine Fundstelle;
   - `"G:A"` oder `"G:A:…"` (was nach dem zweiten `:` steht, ist beliebig und darf eine Vorlage
     enthalten), `group=G,name=A` mit optionalen weiteren benannten Argumenten → **Koordinate** mit
     dem Symbol `G:A`;
   - `kotlin("<modul>")` oder `kotlin("<modul>","…")`, `<modul>` wie `A` → **Koordinate** mit dem
     Symbol `org.jetbrains.kotlin:kotlin-<modul>`.

   Die **wirksame Konfiguration** einer Anweisung ist `<konfiguration>`, im
   Kotlin-Multiplatform-**Quellsatz** dessen Name mit großgeschriebenem `<konfiguration>`
   (`commonTest` + `implementation` → `commonTestImplementation`). Einen Quellsatz gibt es nur
   innerhalb eines `sourceSets { … }`-Blocks; dort ist er der Empfänger in `X.dependencies {`; sonst der Block, der den `dependencies`-Block direkt umschließt, wenn er direkt
   in `sourceSets { … }` steht — sein Bezeichner (`X { … }`) oder bei `val X by getting { … }` bzw.
   `by creating` der Name `X`. Eine Anweisung, deren wirksame Konfiguration ein Eintrag aus
   `ignore_configurations` trifft (Glob-Syntax: `*` beliebig viele, `?` ein Zeichen, `[…]` eine
   Zeichenklasse; verglichen mit dem ganzen Namen), entfällt samt ihren Fundstellen.
4. **Modul-Menge und Modulverzeichnis.** Die **Modul-Menge** sind die Verzeichnisse aller Dateien,
   die ein `files`-Glob trifft — **vor** `exclude`. Das Modulverzeichnis einer Projektkante auf `P`
   ist, in dieser Reihenfolge: (1) `modules[P]`; (2) `P` ohne führendes `:` mit `:` → `/`, wenn es
   in der Modul-Menge liegt; (3) das **eine** Verzeichnis der Modul-Menge, dessen letzter Pfadteil
   dem letzten `:`-Teil von `P` gleicht. Trifft keine Stufe oder trifft Stufe 3 mehr als ein
   Verzeichnis, hat die Kante **kein** Modulverzeichnis.
5. **Build-Fundstellen** (je `pfad:zeile: form`, für den Build-Hinweis in
   [SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)), je Anweisung höchstens eine,
   in dieser Vorrang-Folge nach dem Lösen der Hülle aus Schritt 3:
   1. die Argumente beginnen mit `libs.` → `Versionskatalog (libs.…)`;
   2. mit `projects.` → `Projekt-Accessor (projects.…)`;
   3. eine sonst passende Projektkante oder Koordinate, deren `P`, `G` oder `A` ein `$` enthält →
      `Vorlage im Projektpfad oder in der Koordinate`;
   4. jede andere Anweisung im Block (auch `files(…)`, `constraints { … }`, ein `if`) →
      `nicht erkannte Form`;
   5. eine Projektkante ohne Modulverzeichnis → `Projektkante ohne Modulverzeichnis (<P>)`; die
      Kante entfällt.

   Eine Build-Datei unter `composition_root` liefert keine Fundstelle. Was ein Plugin, ein
   Konventions-Plugin (`buildSrc`, `build-logic`) oder ein `subprojects { … }`-Block der Wurzel als
   Abhängigkeit einträgt, steht in keiner gelesenen Anweisung und bleibt unsichtbar (ausgewiesene
   Grenze, [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).

**Dialekt `gomod`** — abgeleitet aus der Go-Modulreferenz, Abschnitt *Lexical elements* der
`go.mod`-Dateien. Wo die Referenz schweigt, eine Form verbietet oder ein Verhalten des
Go-Werkzeugs nur erinnert wäre, ist der Fall **fail-closed** (Fehler, Exit 2), nicht geraten —
das schließt auch aus, dass zwei verschiedene Quellen auf dieselbe Normalform fallen.

1. **Lexik.** UTF-8; ein BOM am Dateianfang entfällt. **Leerraum** sind Leerzeichen, Tabulator,
   `CR` und `LF`; **nur `LF` ist signifikant** (ein Zeilenende, das Anweisungen trennt), ein `CR`
   ist gewöhnlicher Leerraum und zählt auch für die Zeilennummer nicht. **Kommentar** ist `//` bis
   zum Zeilenende, wo ein Token beginnen kann (am Zeilenanfang oder nach Leerraum).
   **Zeichenketten:** interpretiert `"…"` (ein Backslash maskiert das nächste Zeichen) und roh
   `` `…` `` (ohne Maskierung); eine Zeichenkette beginnt nur, wo ein Token beginnen kann.
   **Interpunktion** sind die Tokens `(`, `)` und `=>`; alle übrigen Folgen von
   Nicht-Leerraum-Zeichen sind **Bezeichner**. **Fehler** — außerhalb von Zeichenketten: `/*`
   (die Referenz verbietet Block-Kommentare); `;` (es ist das Trennzeichen der Normalform); ein
   `//`, `"` oder `` ` `` direkt hinter einem Nicht-Leerraum-Zeichen; ein `(` oder `)` innerhalb
   eines längeren Tokens, außer der leeren Klammer `()`; ein Token, das `=>` enthält, ohne `=>` zu
   sein (`a=>b`, `==>`). In Zeichenketten: ein Zeilenende (beide Formen, auch direkt nach einem
   Backslash) und eine nicht geschlossene Zeichenkette.
2. **Normalisierung.** Kommentare entfallen; die Tokens einer Zeile werden durch **genau ein**
   Leerzeichen getrennt; Zeichenketten bleiben byte-genau.
3. **Zerlegung.** Eine **Anweisung** ist eine Zeile mit mindestens einem Token auf oberster Ebene.
   Endet eine Zeile auf dem Token `(`, öffnet sie einen **Block**: der Kopf sind die Tokens davor
   (leer ⇒ Fehler), jede folgende Zeile mit Tokens ist ein **Eintrag**, bis eine Zeile, die nur
   aus `)` besteht, den Block schließt. Eine Zeile **auf oberster Ebene**, die auf `( )` oder
   `()` endet, ist ein **leerer Block**; ein `()` an jeder anderen Stelle — mitten in einer Zeile
   oder in einem Eintrag — ist ein Fehler. Ein Block ist **eine** Anweisung, normalisiert als
   `<Kopf> (<Eintrag>;<Eintrag>;…)`, leer als `<Kopf> ()`. **Fehler:** ein `(` am Zeilenende
   innerhalb eines Blocks (keine Schachtelung), eine Zeile mit `)` außerhalb eines Blocks oder mit
   weiteren Tokens neben dem schließenden `)`, ein am Dateiende offener Block, ein `(`, `)` oder
   `()` als Token an jeder anderen als den beschriebenen Stellen (etwa `module ( x`), ein leerer
   Block ohne Kopf (eine Zeile nur aus `()`). Die
   **Original-Zeile** ist die Zeile des ersten Tokens; die **Zeilenzahl** zählt `LF`.

Eine Zeile, die sich nur durch ihren **Umbruch** unterscheidet — eine `require`-Zeile auf zwei
Zeilen verteilt —, ist in `gomod` eine **andere** Anweisungsfolge: Das Zeilenende ist dort
Grammatik, nicht Formatierung.

**Dialekt `json`** — abgeleitet aus RFC 8259; dieselbe fail-closed-Haltung.

1. **Lexik.** UTF-8; ein BOM am Dateianfang entfällt. **Leerraum** sind Leerzeichen, Tabulator,
   `LF` und `CR` (RFC 8259 §2); ein **Zeilenende** für Zeilennummer und Zeilenzahl ist `LF`,
   `CRLF` oder ein einzelnes `CR`. **Zeichenkette** ist `"…"`, ein Backslash maskiert das nächste
   Zeichen (RFC 8259 §7). **Strukturzeichen** sind `{ } [ ] : ,`. Außerhalb von Zeichenketten sind
   sonst nur die Zeichen von Zahlen und Literalen zulässig (`0-9`, `+`, `-`, `.`, `e`, `E` und die
   Buchstaben von `true`, `false`, `null`) — JSON kennt **keine Kommentare**. **Fehler:** ein
   anderes Zeichen außerhalb einer Zeichenkette (etwa `/`, `#`, `'`); **Leerraum zwischen zwei
   Tokens, von denen keines ein Strukturzeichen ist** (`nu ll`, `1 2`, `"a" "b"` — sonst fielen sie
   auf `null`, `12` bzw. `"a""b"`); ein
   unmaskiertes Steuerzeichen (U+0000–U+001F, also auch ein Zeilenende) in einer Zeichenkette;
   eine nicht geschlossene Zeichenkette.
2. **Gültigkeit.** Die Datei muss **gültiges JSON** nach RFC 8259 sein — jede Abweichung ist ein
   Fehler: die Wert-Grammatik (Objekt, Array, Komma und Doppelpunkt an ihrer Stelle, kein
   abschließendes Komma, auch nicht verschachtelt), Zahlen nach §6 (keine führende Null, kein
   `+` am Anfang, kein `.5`), genau die Literale `true`, `false`, `null`, Escape-Folgen nach §7
   (`\"` `\\` `\/` `\b` `\f` `\n` `\r` `\t` `\uXXXX`) und UTF-8 nach §8.1. Die Fehlerliste unter 1 und
   das fehlende `:` unter 4 sind Fälle dieser Regel, keine abschließende Aufzählung; die Wurzel als
   Objekt (4) verlangt der Dialekt **zusätzlich** — RFC 8259 lässt jeden Wert als Wurzel zu.
3. **Normalisierung.** Leerraum außerhalb von Zeichenketten **entfällt** — die Lexik oben stellt
   sicher, dass er nirgends zwei Tokens trennt; Zeichenketten bleiben byte-genau.
4. **Zerlegung.** Die Wurzel muss ein **Objekt** sein. Eine **Anweisung** ist ein **Mitglied des
   Wurzel-Objekts** — Schlüssel, `:` und der ganze Wert —, getrennt durch die `,` auf Tiefe 1
   (Tiefe über `{`/`[`). `{}` hat null Anweisungen. **Fehler:** eine Wurzel, die kein Objekt ist;
   Inhalt nach der schließenden Klammer der Wurzel; unpaarige oder falsch gepaarte Klammern; ein
   leeres Mitglied (`{,}`, ein abschließendes Komma); ein Mitglied, das nicht mit einer
   Zeichenkette beginnt oder kein `:` auf Tiefe 1 trägt. Die **Original-Zeile** ist die Zeile des
   ersten Zeichens des Mitglieds.

Für beide Dialekte gilt die Zerlegung als **vollständige Zerlegung**, nicht als Fortsetzungsregel:
Die Grammatik legt die Grenze fest, und was sie nicht trägt, ist ein Fehler.

**`literal`-Einträge** werden mit dem Dialekt ihres Eintrags zerlegt und müssen genau **eine**
Anweisung ergeben. Sie stehen in **Quellform**, nicht in Normalform: Ein `json`-Eintrag ist ein
Mitglied (`"name": "x"`) und wird vor dem Zerlegen in `{ }` eingeschlossen; ein `gomod`-Block wird
mehrzeilig geschrieben (in YAML etwa mit `|`). Ein `json`-Eintrag, der selbst schon in `{ }`
steht, ergibt nach dem Einschluss kein Mitglied und ist ein Fehler (Exit 2). Eine Befund-Meldung
ist **maskiert** (Ausgabe-Regel in [SPEC-RULE-001](#spec-rule-001--regel-auswertung)) und darum
nicht wörtlich als Eintrag übernehmbar: bei `json` nach dem Entmaskieren (`\\` → `\`, `\n`,
`\r`), bei einem `gomod`-Block auch dann nicht.

## SPEC-RULE-001 — Regel-Auswertung

Präzisiert die Regel-Anforderungen `AC-FA-RULE-*`; die Anwendung der Schicht-Regeln über
**Layer-Rollen** statt Namen regelt [AC-FA-RULE-006](lastenheft.md#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung). Eingabe: die
Symbolmengen je Datei ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion))
und das Schicht-/Kanten-/Tech-Modell ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)).
Jede verletzende Datei erzeugt einen Befund (Datei, Zeile, Regelname,
Meldung); ≥ 1 **offener** Befund ⇒ Exit-Code 1 (Absatz *Ausnahmen*).

| Regelname | Auswertung | präzisiert |
|---|---|---|
| `core-impurity` | Datei mit Rolle `domain` importiert ein Symbol, das auf eine `app`-, `port`- oder `adapter`-Rolle oder ein `tech`-Muster auflöst — `domain` ist die innerste Schicht, **kategorisch** | [AC-FA-RULE-001](lastenheft.md#ac-fa-rule-001--kern-reinheit-regel-core-impurity) |
| `app-impurity` | Datei mit Rolle `app` importiert eine `adapter`-Rolle oder ein `tech`-Muster; `domain`- und `port`-Referenzen sind erlaubt (Richtung edge-regiert) | [AC-FA-RULE-007](lastenheft.md#ac-fa-rule-007--rolle-app-und-strenge-domain) |
| `lateral-adapter` | Datei mit Rolle `adapter` importiert eine *andere* `adapter`-Schicht (Layer-Identität) oder — in derselben Schicht — eine andere Adapter-Sub-Einheit (relativ zum Schicht-Glob-Präfix; bei einem Pfad-Rest **ohne weiteres Verzeichnis** entscheidet die Blatt-Klassifikation: datei-förmig (`.`) → **Root-Sub-Einheit `''`** — Sub-Einheiten sind Verzeichnisse, keine Dateinamen —, verzeichnis-förmig (z. B. Go-Paket-Pfad) → das Blatt **ist** die Sub-Einheit); nicht `adapter_sink`. Sub-Einheit **und** `adapter_sink`-Ausnahme werden auf dem gemäß `resolution` normalisierten Ziel-**Kandidaten** geprüft, nicht am Roh-Symbol (ein relativer Specifier trägt den Schicht-Präfix nie; im `path`-Modus sind beide identisch). **Kategorisch** (nicht über `edges`/`allow` aufhebbar) | [AC-FA-RULE-002](lastenheft.md#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter) |
| `lateral-slice` | Datei mit Rolle `app` importiert ein `app`-Ziel **derselben Schicht** (`tl == f.Layer`) mit **anderer Slice-Identität** — `sliceOf(quelle) ≠ sliceOf(kandidat)`, wobei `sliceOf(p)` = das **längste `app`-Rollen-Glob-Literalpräfix**, das `p` als Segment-Run matcht (kanonisch, modul-präfix-tolerant wie die Ziel-Auflösung). Trägt die `app`-Schicht nur **ein** Glob, sind alle ihre Dateien dieselbe Slice (Regel inert, opt-in). **Getrennte `app`-Schichten** (verschiedene Layer) sind **edge-regiert** (`wrong-direction`/`allow`), **nicht** `lateral-slice`. **Kategorisch innerhalb der Schicht** (nicht über `edges`/`allow` aufhebbar) | [AC-FA-RULE-009](lastenheft.md#ac-fa-rule-009--slice-isolation-regel-lateral-slice) |
| `tech-leak` | ein `tech`-Muster (Substring oder RE2-Regex, je `match`) erscheint außerhalb **aller** seiner zugeordneten Adapter (`adapter` als Pfad oder Pfad-Liste) — und außerhalb `composition_root`, sofern der Eintrag nicht `composition_root: forbid` deklariert (dann prüft `tech-leak` auch dort; die Meldung nennt alle gelisteten Adapter in Deklarationsreihenfolge) | [AC-FA-RULE-003](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak) |
| `port-impurity` | Datei mit Rolle `port` importiert eine `adapter`-Rolle oder ein `tech`-Muster **oder** enthält ein `forbidden_constructs`-Muster (text-heuristisch erkannt). **Kern-Referenzen sind erlaubt** (Ports sprechen die Sprache des Kerns) und werden über `edges`/`allow` regiert — eine undeklarierte `ports → core`-Kante fällt unter `wrong-direction` | [AC-FA-RULE-004](lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) |
| `port-direction-mismatch` | Datei mit Rolle `adapter` und Richtung X importiert eine `port`-Rolle mit Richtung Y, wobei X und Y **nicht das Paar bilden** (`driving`↔`inbound`, `driven`↔`outbound`; **beide gesetzt**) — ein treibender Adapter spricht nur eingehende Ports, ein getriebener nur ausgehende. Geprüft wird eine **Paarung**, keine String-Gleichheit: die beiden Seiten führen verschiedene Vokabulare ([AC-FA-RULE-008](lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch)). **Orthogonal** zur Rolle, ohne `direction` keine Prüfung. **Kategorisch** (nicht über `edges`/`allow` aufhebbar, wie `lateral-adapter`) | [AC-FA-RULE-008](lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch) |
| `port-locality` | Datei mit Rolle `app` importiert ein **im Application-Baum geschachteltes** `port`-Ziel, dessen **Scope-Verzeichnis** ihren Pfad nicht enthält — `portScope ≠ "" ∧ appTreeContains(portScope) ∧ segIndex(quelle, portScope) < 0`, wobei `portScope(k)` = das **längste `port`-Rollen-Glob-Literalpräfix**, das `k` matcht, **minus seinem letzten Pfad-Segment** (Port-Ordner-Marker, typisch `ports`); endet das Glob auf einem Segment, das dem an **dieser** Schicht deklarierten `direction`-Wert entspricht, fällt auch dieses — das Richtungssegment liegt **unter** dem Port-Ordner (`…/ports/outbound/**`), nicht darüber —, **sofern** der Port im App-Baum liegt und der Scope durch den zusätzlichen Schnitt in ihn **gelangt**, statt über ihn hinauszugehen: use-case-lokal (`…/createorder`) ⊂ business-area (`…/order`) ⊂ app-weit (`…/application`). `appTreeContains(s)` = `s` ist Vorfahr eines `app`-Glob-Präfixes (der Port liegt *im* App-Baum). **Geschwister-Ports** (klassisch, `…/ports` neben `…/services`) → `appTreeContains` false → **inert**. **Nur `app`-Importeure** (ein Adapter, der einen Port implementiert, ist nicht erfasst). **Kategorisch** (nicht über `edges`/`allow` aufhebbar) | [AC-FA-RULE-010](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality) |
| `wrong-direction` | ein Import quert eine Schicht-Kante entgegen `edges`/`allow` | [AC-FA-RULE-005](lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction) |
| `construct-leak` | ein `constructs`-Muster (Substring oder RE2, je `match`) erscheint im **Roh-Quelltext** einer Datei außerhalb **aller** seiner Zonen (`adapter` als Pfad oder Pfad-Liste) — und außerhalb `composition_root`, sofern der Eintrag nicht `composition_root: forbid` deklariert. Meldung `Konstrukt <muster> außerhalb <zonen>` (mehrere Zonen mit `|` verbunden, in Deklarationsreihenfolge); liegt die **Datei** unter `composition_root` — dort melden nur Einträge mit `composition_root: forbid` —, folgt der Zusatz ` (composition_root: forbid)`, nicht schon bei jedem Treffer eines solchen Eintrags; bei einem Eintrag mit `match: regex`, dessen Treffer nicht leer ist, zuletzt `, Treffer: <text>` — der Treffer wie im Absatz *Konstrukt-Treffer* ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)), auf eine Zeile gebracht wie bei `shape-unused` (`\` als `\\`, Wagenrücklauf als `\r`). **Nicht** import-, sondern **datei**-bezogen: die Regel wertet die Konstrukt-Treffer je Datei aus (wie der konstrukt-basierte Zweig von `port-impurity`) und gilt **scan-weit**, auch für Dateien in **keinem** `layers`-Glob | [AC-FA-RULE-011](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) |
| `shape-unlisted` | `mode: allow-statements`: eine Anweisung einer `shapes`-Datei ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) ist **keinem** `allow`-Eintrag gleich (`literal`: Zeichenketten-Gleichheit der normalisierten Formen; `regex`: voll verankerter Treffer). Je solcher Anweisung ein Befund (byte-gleiche Befundzeilen einmal, [SPEC-CONF-001](#spec-conf-001--konfigurationsschema)), Zeile = Original-Zeile, Meldung = die normalisierte Anweisung. **Mengen-Semantik:** Reihenfolge und Wiederholung erlaubter Anweisungen sind gleichgültig | [AC-FA-RULE-012](lastenheft.md#ac-fa-rule-012) |
| `shape-differs` | `mode: exact`: die Anweisungsfolge der Datei ist nicht gleich der der `expect`-Datei (Anweisung für Anweisung, Zeichenketten-Gleichheit). **Genau ein** Befund je Eintrag und Datei (steht dieselbe Datei in zwei `exact`-Einträgen, prüft jeder für sich), an der **ersten** Position `i`, an der sich die Folgen unterscheiden: ist `i` in der Datei vorhanden, Zeile = Original-Zeile ihrer `i`-ten Anweisung und Meldung = diese Anweisung, gefolgt von ` (erwartet: <Sollform-Anweisung>)` oder ` (nicht in der Sollform)`; fehlt `i` in der Datei (sie ist kürzer), Zeile = Zeilenzahl der Datei ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) und Meldung = `fehlt: <Sollform-Anweisung>` | [AC-FA-RULE-012](lastenheft.md#ac-fa-rule-012) |
| `shape-unused` | `mode: allow-statements` mit `unused: fail`: ein `allow`-Eintrag trifft in **keiner** Datei seines `shapes`-Eintrags. Ein Befund je solchem `allow`-Eintrag, verortet an der **`.a-check.yml`** und der Zeile des Eintrags dort, Meldung = `literal: ` bzw. `regex: ` gefolgt vom Eintrag in seiner deklarierten Form ohne abschließende Zeilenenden, geschrieben nach der Ausgabe-Regel unten (einzeilig, umkehrbar) — das Präfix unterscheidet die beiden Arten eindeutig | [AC-FA-RULE-012](lastenheft.md#ac-fa-rule-012) |
| `forbidden-construct` | ein per `forbidden_constructs` einer Schicht verbotenes Muster steht in einer Datei dieser Schicht (nicht unter `composition_root`), deren effektive Rolle **nicht** `port` ist (an `port` heißt derselbe Befund `port-impurity`); Meldung `verbotenes Konstrukt: <muster>`, **ein** Befund je Muster und Datei an der ersten Zeile mit Treffer, außerhalb der Erst-Treffer-Kette | [AC-FA-RULE-014](lastenheft.md#ac-fa-rule-014) |
| `import-unlisted` | ein Import-Symbol einer **Quelldatei** der Schicht mit `allowed_imports` (nicht unter `composition_root`; Build-Kanten zählen nicht), dessen Ziel auf **keine** Schicht auflöst, trifft keinen Eintrag; Meldung `Schicht <schicht> erlaubt <symbol> nicht (allowed_imports)`, je Import ein Befund, außerhalb der Erst-Treffer-Kette — ein Import kann zugleich einen Befund der Kette tragen | [AC-FA-RULE-014](lastenheft.md#ac-fa-rule-014) |
| `implements` | nur mit `implements`: eine Kotlin-Klasse, ein `object` oder `enum` in einer Schicht, die `impl_layer` eines Eintrags trifft, hat einen Supertyp, der auf eine Schnittstelle aus einer Schicht auflöst, die `iface_layer` desselben Eintrags trifft (Absatz *Schnittstellen-Herkunft* unten); außerhalb der Erst-Treffer-Kette | [AC-FA-RULE-015](lastenheft.md#ac-fa-rule-015) |
| `cycle` | nur mit `cycles: fail`: eine stark zusammenhängende Komponente aus mindestens zwei Schichten im Graphen der **beobachteten** Kanten (Importe und Build-Kanten, ohne `composition_root`, ohne Kanten innerhalb einer Schicht) — auch wenn jede Kante erlaubt ist; ein Befund je Komponente (Absatz *Zyklen* unten) | [AC-FA-RULE-013](lastenheft.md#ac-fa-rule-013) |
| `layer-unassigned` | nur mit `coverage: fail`: jede Datei der Menge der Abdeckungs-Diagnose ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) — eine gescannte Datei oder eine gelesene Build-Datei in **keiner** Schicht, nicht unter `composition_root`, nicht von `exclude` ausgenommen, mit oder ohne Importe; eine Datei, die als Quelle und als Build-Datei gelesen wird, einmal. **Ein** Befund je Datei an Zeile `1` (auch bei leerer Datei), Meldung `Datei liegt in keiner Schicht`; außerhalb der Erst-Treffer-Kette — ein Import derselben Datei kann zugleich `wrong-direction` sein | [AC-FA-RULE-016](lastenheft.md#ac-fa-rule-016) |
| `root-unmatched` | nur mit `strict: true` in `resolution.<sprache>` ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)): ein `roots`-Eintrag, unter dem **keine** gescannte Datei dieser Sprache liegt — verglichen wird der Eintrag **lexikalisch normalisiert** wie in der Auflösung (`path.Clean`-Semantik: `./a/` ist `a`, `a/./b` ist `a/b`): eine Datei liegt darunter, wenn ihr Pfad relativ zur Scan-Wurzel gleich dem normalisierten Eintrag ist oder mit `<normalisiert>/` beginnt; `.` trifft jede Datei, ein Eintrag mit führendem `..` keine. Das gilt auch für eine **einzige** Wurzel, obwohl sie über den Abgleich mit den Schicht-Globs auch ohne Datei darunter auflösen kann. Gezählt werden die Dateien des Walks nach `exclude`, `composition_root` eingeschlossen; Build-Dateien und Dateien anderer Sprachen zählen nicht. Ein Befund je Eintrag, verortet an der **`.a-check.yml`** und der Zeile des Eintrags dort, Meldung `resolution.<sprache>: unter dem roots-Eintrag <eintrag> liegt keine gescannte Datei` mit dem Eintrag **wie geschrieben**, auf eine Zeile gebracht wie bei `shape-unused` (`\` als `\\`, Zeilenumbruch als `\n`, Wagenrücklauf als `\r`); ein Eintrag, der zweimal in `roots` steht, meldet an jeder seiner Zeilen, byte-gleiche Befundzeilen (zweimal auf einer Zeile) erscheinen einmal | [AC-FA-RULE-016](lastenheft.md#ac-fa-rule-016) |
| `exception-expired` | ein `exceptions`-Eintrag, dessen `expires` **vor** dem Stichtag liegt ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)), auch wenn er keinen Befund träfe. Ein Befund je Eintrag, an `.a-check.yml` und der Zeile, an der der Eintrag beginnt; Meldung `Ausnahme <id> galt bis <expires> (<owner>): <reason>` | [AC-FA-CONF-004](lastenheft.md#ac-fa-conf-004) |
| `exception-unused` | ein `exceptions`-Eintrag, der nicht abgelaufen ist und **keinen** Befund trifft (Absatz *Ausnahmen* unten). Ein Befund je Eintrag, verortet wie `exception-expired`; Meldung `Ausnahme <id> trifft keinen Befund: <rule> in <scope>`, gefolgt von ` (<symbol>)`, wo `symbol`, und ` (Muster <pattern>)`, wo `pattern` steht | [AC-FA-CONF-004](lastenheft.md#ac-fa-conf-004) |

**Befund-Felder.** Neben Datei, Zeile, Regelname und Meldung trägt jeder Befund Quellschicht,
Zielschicht, Symbol, Muster, Treffer und Kennung ([AC-FA-CONF-003](lastenheft.md#ac-fa-conf-003),
[AC-FA-CLI-005](lastenheft.md#ac-fa-cli-005)). Die **Quellschicht** ist die Schicht der Datei des Befunds nach
der Zuordnung unten, auch wo die Datei nicht als Quelle gescannt wird (`shape-*`, Build-Dateien); steht der Befund an
`.a-check.yml`, ist sie leer. `—` heißt: die Regel füllt das Feld **nie**. Ein Feld ohne `—` ist leer, wenn es
den Wert im Einzelfall nicht gibt (Datei ohne Schicht, repo-externes Ziel):

| Regel | Quellschicht | Zielschicht | Symbol | Muster | Treffer |
|---|---|---|---|---|---|
| `core-impurity`, `app-impurity`, `lateral-adapter`, `lateral-slice`, `port-direction-mismatch`, `port-locality`, `wrong-direction` | ja | Zielschicht des Imports | Import-Symbol | — | — |
| `port-impurity` | ja | durch einen Import: seine Zielschicht; durch `forbidden_constructs`: leer | durch einen Import: Import-Symbol, sonst leer | durch `forbidden_constructs`: das Muster, sonst leer | — |
| `forbidden-construct` | ja | — | — | das Muster | — |
| `tech-leak` | ja | Zielschicht des Imports; für eine Datei unter `composition_root` leer | Import-Symbol | `tech`-Muster | — |
| `import-unlisted` | ja | — | Import-Symbol | — | — |
| `construct-leak` | ja | — | — | `constructs`-Muster | der Treffer aus *Konstrukt-Treffer* ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)), **roh und ungekürzt**; leer bei `match: substring` und bei leerem Treffer |
| `implements` | Schicht der Klasse | Schicht der Schnittstelle | voller Name der Schnittstelle | — | — |
| `cycle` | erste Schicht des Zyklus | zweite Schicht des Zyklus | — | — | — |
| `shape-unlisted`, `shape-differs` | ja | — | — | — | — |
| `shape-unused` | — | — | — | der `allow`-Eintrag in deklarierter Form ohne abschließende Zeilenenden | — |
| `layer-unassigned`, `root-unmatched`, `exception-expired`, `exception-unused` | — | — | — | — | — |

Ein Befund aus einer **Build-Kante** füllt die Felder wie ein Import; das Symbol ist das ihrer Meldung.

**Kennung.** Ein `tech-leak`, `construct-leak` oder `shape-*` trägt die `id` des `tech`-, `constructs`- bzw.
`shapes`-Eintrags, der ihn erzeugt, wenn dieser eine hat. Jeder andere Befund — auch ein
`core-`/`app-`/`port-impurity`, das ein `tech`-Muster auslöst — trägt die `id` des **ersten**
`rule_ids`-Eintrags in Deklarationsreihenfolge, dessen genannte Schlüssel **alle** passen: `rule` gleicht dem
Regelnamen, `from` trifft die Quell-, `to` die Zielschicht ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)). Eine
leere Schicht trifft kein Wert. Passt keiner, ist die Kennung leer. Zugeordnet wird **nach** der
Regel-Auswertung; ob etwas ein Befund ist, hängt nicht davon ab, auch nicht ihre Zahl: Wo byte-gleiche Befundzeilen einmal
ausgegeben werden (`shape-*`, `root-unmatched`, Build-Kanten), entscheiden Datei, Zeile, Regelname und Meldung **ohne** Anhängsel,
und es bleibt der Befund des zuerst deklarierten Eintrags — mit dessen `id`, sonst mit der aus `rule_ids`.

**Ausnahmen** ([AC-FA-CONF-004](lastenheft.md#ac-fa-conf-004)). Nach der Auswertung **aller** Regeln und vor der Zuordnung der Kennungen wird je Befund
bestimmt, ob ihn ein `exceptions`-Eintrag deckt — **bevor** byte-gleiche Befundzeilen zusammengefasst werden (`shape-*`, Build-Kanten).
Zusammengefasst wird dann nur, was **denselben** deckenden Eintrag hat oder gemeinsam offen ist: Zwei Verstöße mit derselben Zeile, von denen einer
gedeckt ist, ergeben zwei Befunde. Was heute nicht zusammengefasst wird (zwei gleiche `constructs`-Treffer), wird es auch mit `exceptions` nicht. Gezählt
wird überall nach dem Zusammenfassen. Ein Eintrag **trifft** einen Befund, wenn `rule`
dem Regelnamen gleicht, `scope` auf die Datei des Befunds passt und `symbol` und `pattern`, wo sie stehen, genau dem Symbol bzw. dem Muster des
Befunds gleichen (kein Teilstring). **Gedeckt**
ist ein Befund durch den **zuerst deklarierten nicht abgelaufenen** Eintrag, der ihn trifft; jeder andere Befund ist **offen**. Ein Eintrag,
der trifft, wo ein früherer deckt, gilt nicht als ungenutzt. **Grenze:** Gedeckt wird der Befund als Ganzes. Wo eine Regel mehrere Verstöße in
einem Befund meldet — `cycle` je Komponente, `shape-differs` die erste Abweichung, `forbidden-construct` und das
`port-impurity` aus `forbidden_constructs` den ersten Treffer je Muster und Datei, `construct-leak` einen je Eintrag und Zeile, gleiche
Befundzeilen einer Build-Datei mit demselben deckenden Eintrag — oder ein Import mehrere Regeln verletzt und nur die vorrangige gemeldet wird
(`import-unlisted` und `cycle` werden zusätzlich gemeldet), deckt die Ausnahme alle; kommt dort ein Verstoß hinzu, ändert sich die Zahl der gedeckten Befunde nicht. `exception-expired` und `exception-unused` entstehen danach, sind immer offen und
erhalten ihre Kennung aus `rule_ids` wie jeder Befund. ≥ 1 **offener** Befund ⇒ Exit-Code 1.
In Meldung und Bericht stehen `owner`, `reason`, `approved_by` und `ref` mit zusammengezogenem Leerraum auf einer Zeile; `scope`, `symbol`
und `pattern` schreibt die Meldung nach der Ausgabe-Regel der `shape-*`-Meldungen unten.

Die Schicht einer Datei ergibt sich aus dem **spezifischsten** passenden `layers`-Glob
(längster **literaler** Präfix vor dem ersten Wildcard-Segment, konsistent mit der
Symbol-Auflösung unten; bei Gleichstand die zuerst deklarierte Schicht), ihre
**Rolle** aus `role:` (Vorrang) oder Namens-Inferenz ([AC-FA-RULE-006](lastenheft.md#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)).
Vor der Auflösung wird ein Import-Symbol gemäß dem `resolution`-`mode` seiner **Quelldatei-Sprache**
normalisiert — die Auflösung kennt dazu Sprache **und Pfad** der importierenden Datei
(`fixed-root`: `roots` voran; bei gesetztem `package_base` zusätzlich Präfix-Strip + `.`→`/`;
`relative`: relative Specifier (`.`/`..`/`./…`/`../…`) lexikalisch gegen das Verzeichnis der
importierenden Datei, nicht-relative Specifier und Wurzel-Escapes → **leere** Kandidatenmenge;
`path`/Default: unverändert) — so lösen gepunktete (JVM/Python/C#), `src`-gewurzelte (C++) oder
datei-relative (TypeScript) Importe auf, sofern der Paket-Baum den Verzeichnis-Baum spiegelt
bzw. die `layers`-Globs verzeichnisbasiert sind. Dann werden Symbole über die `layers`-Globs des Zielpfads aufgelöst
(**spezifischster/längster** literaler Präfix gewinnt) — die Ziel-Rolle ist die **des aufgelösten Layers**; die Reinheits-Regeln
dispatchen über die Rolle, nicht den Namen.

**Rückzug bei unauflösbarem Ziel-Glob.**
Ein Glob mit **Wildcard in der Mitte** (`…/application/**/ports/**`) trägt keinen literalen Präfix
und kann als Import-**Ziel** nie matchen. Der Kandidat darf dann **nicht** auf das nächst-passende,
umschließende Glob zurückfallen — das ergäbe einen Befund über eine Schicht, in der das Ziel
womöglich gar nicht liegt (ein legitimer `adapter → ports`-Import würde als
`wrong-direction: adapter -> application` gemeldet). Stattdessen wird die Zuordnung
**zurückgezogen**: das Ziel gilt als **extern** (fail-open, kein Befund) — dieselbe Linie wie bei
der schwachen Evidenzstufe der Mehr-Wurzel-Auflösung. Der Rückzug greift **nur**, wenn ein Glob
einer **anderen** Schicht alle drei Bedingungen erfüllt: sein literaler **Kopf** (vor dem ersten
Wildcard-Segment) **und** sein literaler **Tail-Marker** (nach dem letzten Wildcard-Segment, z. B.
`ports`) kommen beide als Segment-Run im Kandidaten vor, **und** der Kopf ist mindestens so
spezifisch wie der Präfix der gewählten Schicht. Der Tail-Marker ist tragend: ohne ihn würde
`…/application/**/ports/**` jeden Application-Import zurückziehen und die Schicht still abschalten.
Ein Prefix, das auf dem Wildcard-Segment endet (kein Tail-Marker, z. B. `a/**/**`), zieht nie
zurück. Die Prüfung ist eine reine Existenz-Aussage über die Glob-Menge — reihenfolge-unabhängig
([SPEC-DET-001](#spec-det-001--determinismus-vertrag)). Die **Quell**-Seite (Datei → Schicht) ist
unberührt: sie bewertet den literalen Kopf und löst solche Globs korrekt auf — die Asymmetrie
bleibt, wird aber ausgewiesen statt in einen Fehlbefund übersetzt
([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Die **`tech`-Muster** dagegen lösen in
**Deklarationsreihenfolge** auf (**Erst-Treffer** gewinnt, `matchTech`) — uniform für
`match: substring` und `match: regex`; es gibt für `tech` **kein** „längster Präfix"
([AC-FA-RULE-003](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak)).

**Zielschicht aus der gefundenen Datei (`target_by_file`).** Mit `target_by_file: true` an `resolution.<sprache>` ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)) bestimmt die Zielauflösung für einen Kandidaten, den gescannte Dateien **tragen**, die Schicht aus diesen Dateien — dieselbe Zuordnung, die eine Datei als Quelle bekäme (volle Glob-Semantik, auch `**` in der Mitte; spezifischster literaler Kopf, bei Gleichstand die zuerst deklarierte Schicht). **Träger** sind die Dateien der stärksten Stufe der datei-mengen-bewussten Auflösung ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)): auf der Stufe *deklariert* alle gescannten Dateien des Verzeichnisses, die das Symbol als Top-Level-Deklaration tragen (deklarations-bewusstes Backend), sonst alle gescannten Dateien, deren Pfad ohne Endung der Kandidat ist — auch eine gleichnamige, die das Symbol nicht deklariert; auf der Stufe *nur Verzeichnis* und ohne Treffer gibt es keinen Träger. Liegen alle Träger in **einer** Schicht, ist sie die Zielschicht; liegen sie in **keiner**, ist das Ziel **extern** — der Treffer eines literalen Präfixes mitten im Kandidaten und der Rückzug entfallen für diesen Kandidaten. Liegen sie in **mehreren verschiedenen** Schichten (auch einer Schicht neben „keiner“), ist der Kandidat nicht entscheidbar und wird wie ohne den Schalter über literale Präfixe aufgelöst, ohne Hinweis und ohne Exit 2 aus dieser Menge. **Ohne Träger** (nur das Paket-Verzeichnis, ein Phantom, ein externes Symbol, eine von `exclude` ausgenommene Datei) gilt die Auflösung über literale Präfixe **unverändert**, einschließlich des Rückzugs. Die Filterung der Kandidaten und die Mehrdeutigkeit (Exit 2) der Mehr-Wurzel-Auflösung gelten weiter, **ihre Eingabe** ist aber die Schicht aus der Datei: ein Scan kann mit Exit 2 enden, der ohne den Schalter grün war (dasselbe Symbol real in zwei Schichten, wo der Rückzug eine Seite verbarg), und umgekehrt. Mehrere Kandidaten **derselben** Schicht: der von einer Datei getragene vor dem über Präfix aufgelösten, unter gleichen der früheste. Die Zielschicht lesen `wrong-direction`, die lateralen Regeln, `port-locality`, `port-direction-mismatch`, `cycle`, `import-unlisted` und die Auflösungs-Diagnose aus dieser einen Auflösung; **unverändert** bleiben der Kandidatenpfad, den die lateralen Regeln und `port-locality` über wörtliche Präfixe lesen, die Grenz-Diagnose (nur Konfiguration), `implements` (es liest die Schicht der deklarierenden Datei) und die Build-Kanten (ihr Ziel wird schon über die Datei zugeordnet). Ohne den Schlüssel ist die Auflösung unverändert. **Grenzen** ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): nur Ziele, die als Datei im Scan liegen (keine verschachtelte Klasse, kein `object`-Member); die Modul-Präfix-Toleranz der Präfix-Auflösung gilt für ein getragenes Ziel nicht mehr, wie für Quellen; bei Gleichstand des literalen Kopfes entscheidet die Deklarationsreihenfolge der Schichten.

**Slice-Identität und Port-Scope** ([AC-FA-RULE-009](lastenheft.md#ac-fa-rule-009--slice-isolation-regel-lateral-slice)/[AC-FA-RULE-010](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality))
nutzen dieselbe **segment-basierte, modul-präfix-tolerante** Kandidaten-Auflösung wie die Ziel-Rolle
(längstes Rollen-Glob-**Literalpräfix** als Segment-Run, `segIndex`): `sliceOf(p)` = das längste `app`-
Glob-Literalpräfix, `portScope(k)` = das längste `port`-Glob-Literalpräfix **minus dem letzten Segment**
(Port-Ordner-Marker) und, wenn das Glob auf dem `direction`-Wert **dieser** `port`-Schicht endet,
**minus diesem Richtungssegment zusätzlich** — ein Richtungssegment unter dem Port-Ordner
(`…/ports/outbound/**`) darf eine andere kategorische Regel nicht abschalten
([AC-FA-RULE-008](lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch)) —
jedoch nur dort, wo der Port im App-Baum liegt und der Schnitt den Scope **in** ihn bringt, statt
über ihn hinaus: Der Schnitt darf den Scope nie weiter machen als der Marker-Schnitt allein. Beide vergleichen **kanonisch** (das Glob-Präfix ist für Quelle wie Kandidat dieselbe
Zeichenkette), sodass der Modul-Präfix eines Kandidaten (`hexslice/example/internal/…`) nicht stört.
`lateral-slice` greift nur **innerhalb einer** `app`-Schicht (`tl == f.Layer`) — Slices sind die
per-Glob-Untereinheiten *einer* Schicht; verschiedene `app`-**Layer** sind edge-regiert. `port-locality`
greift nur, wenn `portScope` im **App-Baum** liegt (`appTreeContains`) — Geschwister-Ports (klassisches
Hexagonal) haben keine per-Slice-Lokalität.
**Voraussetzung** ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): die `app`-/`port`-
Globs müssen als Import-**Ziel** auflösen, also ein **sauberes literales Präfix** tragen (per-Slice
`…/createorder/**`, per-Port-Ordner `…/ports/**`); ein Glob mit Wildcard **in der Mitte** (`…/**/ports/**`)
oder Datei-Endung (`…/*.go`) hat kein solches Präfix und löst als Ziel **nicht** auf — dann bleiben die
beiden Regeln (wie schon die bestehende Ziel-Rollen-Auflösung) für dieses Ziel wirkungslos, eine
ausgewiesene Grenze, kein stiller Fehlbefund.

Pro (Datei, Import) gilt **deterministische Erst-Treffer-Reihenfolge** in der
Tabellen-Reihenfolge (`core-impurity` → `app-impurity` → `port-impurity` →
`lateral-adapter` → `lateral-slice` → `tech-leak` → `port-direction-mismatch` →
`port-locality` → `wrong-direction`); ein Import erzeugt höchstens einen Befund.
**`construct-leak` steht außerhalb dieser Kette**: es bewertet keine Importe, sondern die
Roh-Text-Treffer einer Datei ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) — je
Treffer außerhalb seiner Zone genau ein Befund. Treffen zwei `constructs`-Muster **dieselbe
Zeile** und liegen beide außerhalb ihrer Zone, entstehen **zwei** Befunde; ihre Reihenfolge ist
über die Totalordnung aus [SPEC-DET-001](#spec-det-001--determinismus-vertrag) festgelegt.
**Die Meldung jedes `shape-*`-Befunds ist einzeilig und umkehrbar:** in der Anweisung eines `shape-unlisted`, in beiden Teilen eines `shape-differs` und im Eintrag eines `shape-unused` wird ein Backslash als `\\`, ein `LF` als `\n` und ein `CR` als `\r` geschrieben (ein `CRLF` also als `\r\n`) — die Abbildung ist eindeutig, zwei verschiedene Texte ergeben nie dieselbe Meldung. Verglichen wird stets die **unveränderte** normalisierte Form; die Schreibweise betrifft nur die Ausgabe, damit ein Befund **ein** Datensatz bleibt ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)).
**Die drei `shape-*`-Befunde stehen ebenfalls außerhalb der Kette**: sie bewerten keine Importe
und keinen Roh-Text, sondern die Anweisungsfolge der in `shapes` genannten Dateien
([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)), unabhängig von Schicht, Sprache und
`composition_root`. Ein `allow`-Eintrag wird über **alle** Dateien seines `shapes`-Eintrags
gezählt; `shape-unused` meldet ihn erst, wenn er in keiner trifft. Die Auswertung ist rein: sie
erhält die normalisierten Anweisungen und `literal`-Einträge fertig und liest selbst nichts.
`port-locality` steht **vor** `wrong-direction`, damit eine erlaubte `app → port`-Kante die
Lokalitäts-Verletzung nicht maskiert (kategorisch).
Dateien unter `composition_root` sind als Verdrahtungspunkt von **allen**
Schicht-Regeln ausgenommen — sie importieren bestimmungsgemäß quer über die
Schichten — und von `tech-leak` bzw. `construct-leak` **je Eintrag**: bei
`composition_root: allow` (Default) wie bisher, bei `composition_root: forbid`
prüft die jeweilige Regel den Eintrag auch dort weiter
([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)); die
Schicht-Regel-Ausnahme bleibt davon unberührt. `exclude`-Dateien erreichen die
Regel-Auswertung nie (Scan-Scope, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)).

**Schnittstellen-Herkunft (`implements`)** ([AC-FA-RULE-015](lastenheft.md#ac-fa-rule-015)), nur mit
`implements`: Ein Typname aus der Supertyp-Liste ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion))
wird in Kotlins Reihenfolge aufgelöst — die erste Stufe gewinnt; `F` ist das erste Segment des
Namens, `R` der Rest: (1) je umschließende Deklaration der implementierenden Klasse, von innen nach
außen, deren voller Name + `.` + Name; (2) ein Import, dessen **lokaler Name** (der `as`-Alias, sonst
das letzte Segment) `F` gleicht: der Import, gefolgt von `.` + `R`, wenn es `R` gibt; (3) Paket der
Datei + Name; (4) je Stern-Import `a.b.*` (in Paketname-Reihenfolge) `a.b.` + Name; (5) bei einem Namen
mit Punkt der Name, wie er dasteht. Stufe (2) und (5) **entscheiden**, sobald sie greifen, auch wenn der
volle Name nicht im Typ-Index steht (dann ist der Typ fremd); die Stufen (1), (3) und (4) treffen, wenn
der volle Name im Typ-Index steht, gleich welcher Art. Ein voller Name, der mehrfach im Index steht,
ist eine Schnittstelle, wenn einer seiner Einträge eine ist. Ist der getroffene Typ keine
Schnittstelle, fremd, oder trifft keine Stufe, wird der Supertyp nicht beurteilt. Ist er eine
Schnittstelle und haben die Dateien seiner Index-Einträge nicht alle dieselbe Schicht (keine Schicht
ist ein eigener Wert), wird er nicht beurteilt und ist eine Fundstelle `Schnittstelle mehrdeutig
(<voller Name>)` an der Zeile der Deklaration. Beurteilt werden nur Deklarationen der Art Klasse
(`class`, `object`, `enum class`) — eine Schnittstelle, die eine andere erweitert, nicht — in einer
Datei (nicht unter `composition_root`), deren Schicht `impl_layer` eines Eintrags trifft; nur für
sie entsteht auch die Fundstelle der Mehrdeutigkeit. Supertypen werden nicht transitiv verfolgt:
eine Klasse, die eine Schnittstelle nur über eine Zwischen-Schnittstelle erreicht, ist kein Befund. Für eine solche Deklaration, deren
Schicht `impl_layer` trifft, und einen aufgelösten Supertyp, dessen Datei in einer Schicht liegt, die
`iface_layer` desselben Eintrags trifft (ein Wert trifft eine Schicht über ihren Namen, sonst über
ihre effektive Rolle), entsteht ein Befund an der Zeile der Deklaration mit der Meldung
`<name> implementiert <voller Name der Schnittstelle> aus <iface-schicht> (<impl-schicht>)`; ein
anonymes `object` heißt `object`, ein unbenanntes `companion object` `Companion`. Je Deklaration und Schnittstelle ein Befund.

**Zyklen (`cycle`)** ([AC-FA-RULE-013](lastenheft.md#ac-fa-rule-013)), nur mit `cycles: fail`,
außerhalb der Erst-Treffer-Kette und **nach** der übrigen Auswertung: Der Graph hat je Paar
(Quellschicht, Zielschicht) eine Kante, wenn ein Import oder eine Build-Kante einer Datei, die
**nicht** unter `composition_root` liegt, von einer bestimmten Schicht auf eine **andere** bestimmte
Schicht zeigt — die Zielschicht wie in jeder anderen Regel bestimmt, gleich ob die Kante erlaubt ist
oder einen anderen Befund trägt. Die **Fundstelle** einer Kante ist ihr Vorkommen mit kleinster
(Datei, Zeile). Je stark zusammenhängender Komponente mit **mindestens zwei** Schichten entsteht
**ein** Befund `cycle`. Sein Zyklus beginnt bei der nach Name kleinsten Schicht der Komponente und ist
ein kürzester Weg innerhalb der Komponente zurück zu ihr (Breitensuche, Nachfolger nach Name
sortiert, der erste gefundene Weg gilt). Der Befund steht an der Fundstelle der ersten Kante; die
Meldung lautet `Zyklus <s0> -> <s1> -> … -> <s0> (<s0> -> <s1>: <datei>:<zeile>; …)` mit je einer
Fundstelle in Zyklus-Reihenfolge, gefolgt von `; Gruppe: <s>, <s>, …` (nach Name), wenn die
Komponente mehr Schichten hat als der Zyklus. „Nach Name" heißt hier wie überall Byte-Reihenfolge.
Die Befunde stehen in der Totalordnung aus [SPEC-DET-001](#spec-det-001--determinismus-vertrag) wie
jeder Befund.

**Build-Kanten** ([AC-FA-EXTRACT-002](lastenheft.md#ac-fa-extract-002)) werden beurteilt wie
Importe der Build-Datei — dieselben Regeln in derselben Erst-Treffer-Reihenfolge (außer
`import-unlisted`, das nur Quelldateien prüft), dieselbe
Ausnahme für `composition_root`, dieselbe Wirkung von `markers.ignore_symbols` und der
`tech`-Muster auf das Symbol. Die **Quellschicht** ist die Schicht der Build-Datei nach der
Zuordnung einer gescannten Datei (Glob-Treffer, längster literaler Präfix); eine Build-Datei in
**keiner** Schicht wird beurteilt wie eine schichtlose Quelldatei. Bei einer **Projektkante** ist der
aufgelöste Kandidat der Pfad `<modulverzeichnis>/build.gradle.kts`
([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)), und die **Zielschicht** ist die Schicht,
der dieser Pfad nach derselben Zuordnung angehört — leer, wenn er in keiner liegt; das Symbol in der
Meldung ist `project("<P>")`. Eine **Koordinate** löst auf keine Schicht auf; sie meldet nur, wenn ein
`tech`-Muster ihr Symbol `G:A` trifft. Die Meldungen sind die der Import-Regeln. Byte-gleiche
Befundzeilen aus Build-Kanten werden einmal ausgegeben.

## SPEC-CLI-001 — Aufruf, Scan-Wurzel und Exit-Codes

Präzisiert [AC-FA-CLI-001](lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes).

- Aufruf: `a-check [pfad]`; Default-Scan-Wurzel `/src` (Container-Mount).
- `.a-check.yml` wird aus der Scan-Wurzel gelesen.
- **Exit-Codes:** `0` kein offener Befund · `1` ≥ 1 offener Befund (offen ist, was keine Ausnahme deckt, [SPEC-RULE-001](#spec-rule-001--regel-auswertung)) · `2` Nutzungs-/
  Konfigurationsfehler (fehlende/ungültige Config, unbekanntes Flag); eine
  ungültige Config wird gemeldet — **mit Zeilenangabe, wo die Fehlerquelle eine
  Zeile hat** (Schema-/Sprach-Validierungen ohne Positionsbezug melden ohne Zeile).
- **Befunde** auf stdout, ein Datensatz je Zeile im Format
  `pfad:zeile: regelname: meldung`; **Zusammenfassung** (Anzahl je Regel,
  Gesamtzahl) auf stderr — die Form `text`.
- **Anhängsel bei Kennungen** ([AC-FA-CONF-003](lastenheft.md#ac-fa-conf-003)): führt die **Konfiguration**
  mindestens eine Kennung (`rule_ids` oder ein `id` an einem `tech`-, `constructs`- oder `shapes`-Eintrag),
  folgt in **jeder** Befundzeile auf die Meldung ` [id=<kennung> quelle=<quellschicht> ziel=<zielschicht>]`,
  ein leerer Wert als `-`, ein Schichtname auf eine Zeile gebracht wie bei `shape-unused`
  ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)). Ohne Kennung entfällt es. Zusammenfassung und Hinweise
  ändern sich nicht.
- **Stichtag `--today JJJJ-MM-TT`** ([AC-FA-CONF-004](lastenheft.md#ac-fa-conf-004)): der Tag, gegen den `expires` geprüft wird; ohne den Schalter das
  Systemdatum in **UTC**. Führt die Konfiguration kein `exceptions`, wird der Wert geprüft und bleibt ohne Wirkung, und die Uhr wird nicht
  gelesen. **Nutzungsfehler (Exit 2, vor jeder anderen Ausgabe):** ein Wert, der kein Kalendertag in genau dieser Form ist, auch ein leerer;
  `--today` neben `--version`, `--print-config`, `--print-mk` oder `--print-graph` (auf `false` gesetzt zählt ein Schalter als nicht angegeben); ein Argument **hinter** dem ersten Positionsargument, das
  `--today` oder `-today` ist oder mit `--today=` oder `-today=` beginnt. Mehrfach vor dem Positionsargument gilt der letzte Wert, und nur er
  wird geprüft. `--help` geht vor wie bei `--version`.
- **Ausgabe bei Ausnahmen:** führt die Konfiguration `exceptions`, steht ein gedeckter Befund an seinem Platz der Totalordnung auf stdout und
  endet, hinter dem Anhängsel der Kennungen, auf ` [gedeckt durch <id> bis <expires>]`. Die Zählzeilen und `gesamt: N Befund(e)` zählen nur offene
  Befunde; direkt auf `gesamt:` folgt immer `ausnahmen: <n> deklariert, <m> Befund(e) gedeckt, Stichtag <tag>`.
- **Berichtsform `--format text|json|junit`** ([AC-FA-CLI-005](lastenheft.md#ac-fa-cli-005)), Default `text`: die
  Klartext-Ausgabe dieser Sektion. Bei `json` und `junit` steht **ein** Dokument auf stdout, stderr bleibt leer. Exit-Codes wie oben;
  bei Exit 2 steht die Meldung als Text auf stderr und nichts auf stdout. **Nutzungsfehler (Exit 2, vor
  jeder anderen Ausgabe):** ein anderer Wert; `--format` — mit jedem Wert, auch `text` — neben `--version`,
  `--print-config`, `--print-mk` oder `--print-graph` (auf `false` gesetzt zählt ein Schalter als nicht angegeben); ein Argument **hinter** dem ersten Positionsargument, das
  `--format` oder `-format` ist oder mit `--format=` oder `-format=` beginnt. `--help` geht vor wie bei `--version`.
  Steht `--format` mehrfach vor dem Positionsargument, gilt der letzte Wert, und nur er wird geprüft.
- **JSON** (`--format json`): UTF-8, zwei Leerzeichen Einzug, ein Zeilenumbruch am Ende. Schlüssel in dieser Reihenfolge,
  **alle immer vorhanden** außer `exceptions`, ein leerer Wert `""`, eine leere Liste `[]`:
  - `schema`: `"a-check-report/1"`. Ein hinzukommendes Feld, eine neue `kind` oder ein neuer Regelname lässt sie
    stehen; ein entferntes oder umbenanntes Feld oder eine geänderte Bedeutung hebt die Zahl.
  - `exit_code`: `0` oder `1`.
  - `scanned`: `files` (gescannte Quelldateien nach `exclude`), `layers` (Einträge in `layers`), `imports`
    (Import-Symbole der gescannten Dateien, die in einer Schicht und nicht unter `composition_root` liegen, nach
    `markers.ignore_symbols`), `resolved_imports` (davon die, die auf eine Schicht auflösen, auch auf die eigene) —
    die Zählung der Auflösungs-Diagnose —, `build_files` (gelesene Build-Dateien), `build_dependencies`
    (Koordinaten und Projektkanten mit Modulverzeichnis aus Build-Dateien, für die dieselben Bedingungen gelten; eine Projektkante
    **ohne** Modulverzeichnis zählt nicht, sie ist ein Hinweis) und `resolved_build_dependencies` (davon die, deren Ziel in einer Schicht liegt); ohne `build_edges` sind die drei `0`.
  - `summary`: `total` und `rules`, je Regel mit Befund `{rule, count}`, nach Regelname sortiert.
  - `findings`: in der Ordnung aus [SPEC-DET-001](#spec-det-001--determinismus-vertrag), je Befund `rule`, `id`, `file`,
    `line`, `source_layer`, `target_layer`, `symbol`, `pattern`, `match`, `message` — `message` **ohne** das Anhängsel.
  - `notices`: die Hinweise dieses Laufs, **ungekürzt** und ohne Abhilfe-Zeilen, in der Reihenfolge des Klartexts und innerhalb
    eines Hinweises in dessen Reihenfolge. Je Eintrag `kind` und: `coverage` → `file` · `heuristic-limit`, `text-model`,
    `strings`, `build` → `file`, `line`, `form` · `resolution` → `layer`, `files`, `symbols` · `port-scope-ack`
    (quittierte Schicht) → `layer`, `reason`, `globs`, `causes` · `port-scope` (nicht quittierter Glob) → `glob`, `scope`, `cause`,
    `layers` · `port-scope-ack-unused` → `layer`, `reason`. Ursachen heißen `direction` und `coarse-app`; `reason` steht
    auf einer Zeile wie im Klartext. Zeigt der Klartext einen Hinweis nicht, fehlt er auch hier.
  - `exceptions`: **nur vorhanden, wenn die Konfiguration den Block führt**, als letzter Schlüssel. `findings`, `summary` und `exit_code` führen
    dann nur die offenen Befunde. Felder: `today` (der Stichtag) · `entries`, in Deklarationsreihenfolge je `id`, `rule`, `scope`, `symbol`, `pattern`,
    `owner`, `reason`, `approved_by`, `expires`, `ref`, `status` (`active`, `expired` oder `unused`) und `covered` (Zahl der Befunde, die dieser
    Eintrag deckt) · `covered`, die gedeckten Befunde in der Totalordnung, je `exception` (die `id`) und danach die Felder aus `findings`.
  - Zeichenketten sind nach RFC 8259 maskiert; `<`, `>` und `&` stehen unmaskiert. Ein Byte, das kein gültiges UTF-8 ist,
    steht als U+FFFD.
- **JUnit** (`--format junit`): XML-Deklaration, dann `testsuites` mit **einer** `testsuite`, beide mit `name="a-check"`,
  `tests` (Zahl der Testfälle) und `failures` (Zahl der offenen Befunde).
  - Zuerst **immer** der bestandene Testfall `classname="a-check" name="Scan"` mit einem `system-out`: je Zeile ein kompaktes
    JSON-Objekt, zuerst `{"scanned": …}`, dann je Eintrag aus `notices` dieses Objekt.
  - Dann je offenem Befund ein Testfall mit `classname="a-check.<regel>"`, `name="<datei>:<zeile>: <meldung>"` samt Anhängsel und
    `file="<datei>"`; darin ein `failure` mit `type="<regel>"`, `message="<meldung>"` (ohne Anhängsel) und der ganzen
    Klartext-Zeile als Inhalt.
  - Führt die Konfiguration `exceptions`: ein gedeckter Befund steht an seinem Platz der Totalordnung als Testfall mit denselben drei Attributen
    und `<skipped message="gedeckt durch <id> bis <expires>"/>` statt des `failure`; `tests` zählt ihn, `failures` nicht, und
    beide Suiten tragen nach `failures` das Attribut `skipped` mit der Zahl der gedeckten. Letzte Zeile des `system-out` ist
    `{"exceptions": {"today": …, "entries": […]}}`.
  - Ein Zeichen, das XML 1.0 nicht erlaubt, und ein Byte, das kein gültiges UTF-8 ist, steht als U+FFFD; Tab, Zeilenumbruch
    und Wagenrücklauf in einem Attribut stehen als Zeichenreferenz. Keine Zeit- oder Host-Angabe.
- **Usage-Ausgabe** (`--help`, präzisiert
  [AC-FA-CLI-003](lastenheft.md#ac-fa-cli-003--usage-ausgabe-und-handbuch-verweis)): vier
  Bestandteile in dieser Reihenfolge — Kurzbeschreibung, `Aufruf:`-Block mit
  `a-check [optionen] [pfad]`, Options-Liste, `Konfiguration:`-Hinweis auf `.a-check.yml`, und
  abschließend `Benutzerhandbuch:` mit der URL. Sie geht auf **stderr**, wie jede Diagnose; bei
  `--help` ist der Exit-Code `0`, bei unbekanntem Flag `2`. **Zugesichert ist die Anwesenheit der
  Bestandteile, nicht ihr Wortlaut** — Tests binden sich an die URL und an die Marken
  (`Aufruf:`, `Konfiguration:`, `Benutzerhandbuch:`), nicht an Formulierungen dazwischen.
- **Handbuch-URL**, an **einer** Stelle im Code definiert und von zwei Ausgaben geteilt: der
  Usage-Ausgabe und dem Kopfkommentar des Fragments aus
  [SPEC-DIST-001](#spec-dist-001--laufzeitform-und-distribution). Sie ist **tag-frei**
  (`…/blob/main/…`), obwohl das Binary seine Version kennt: ein Bau ohne Release-Version hat keinen
  Stand zum Verlinken, und das Fragment überdauert im fremden Repo die Version, die es erzeugt hat.
- **No-scan-Modus `--version`** ([AC-FA-CLI-004](lastenheft.md#ac-fa-cli-004)): gibt genau
  `a-check <version>` und einen Zeilenumbruch auf **stdout** aus, nichts auf stderr, Exit 0.
  `<version>` ist der beim Bau eingesetzte Wert, **unverändert** ausgegeben
  ([SPEC-DIST-001](#spec-dist-001--laufzeitform-und-distribution)). Der Modus öffnet weder
  `.a-check.yml` noch eine Quelldatei. Er steht **allein**: ist neben `--version` ein weiterer
  Schalter gesetzt oder ein Positionsargument vorhanden, endet der Lauf **vor** jeder anderen Ausgabe
  mit einer Meldung auf stderr und Exit 2 — auch ein Schalter **nach** einem Positionsargument, weil
  schon das Positionsargument der Fehler ist, und auch `--version` selbst **hinter** einem
  Positionsargument (`a-check /src --version`): es startet keinen Scan. Gesetzt ist ein Schalter, der auf der Kommandozeile
  steht, auch in der Form `--print-mk=false`; `--version=false` fordert die Ausgabe nicht an. Ein unbekannter Schalter bleibt der allgemeine
  Nutzungsfehler (Usage auf stderr, Exit 2). `--help` geht vor: steht es vor dem ersten
  Positionsargument und vor einem unbekannten Schalter, erscheint die Usage-Ausgabe mit Exit 0.
- **Abdeckungs-Diagnose** (advisory, auf stderr **nach** der Zusammenfassung): Gescannte Dateien,
  die in **keinem** `layers`-Glob liegen, unterliegen keiner Schicht-Regel — eine bewusste
  fail-open-Grenze ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)),
  die **ausgewiesen** wird: der Scan nennt ihre Anzahl und ihre Pfade. **Der Exit-Code bleibt davon
  unberührt** — ein befundfreier Lauf endet auch mit ungedeckten Dateien mit `0`. Nicht gezählt
  werden Dateien unter `composition_root` (bestimmungsgemäß schichtlos) und `exclude`-Dateien (nie
  im Scan, [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)). Gezählt wird ausschließlich
  die **Quell**-Seite (die gescannte Datei), **nicht** die Ziel-Seite eines Imports: ein Ziel ohne
  auflösbare Schicht ist von repo-**externem** Code nicht sicher unterscheidbar. Die Pfade sind
  **stabil sortiert** ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)); ab **zehn** Dateien
  wird die Liste gekürzt und die **Restzahl genannt** (keine stille Kappung). Sind alle gescannten
  Dateien gedeckt, entsteht **keine** Ausgabe. Mit `build_edges` zählen die gelesenen Build-Dateien
  wie gescannte Dateien ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)); eine Datei, die
  zugleich ein `languages`-Glob trifft, steht einmal.
  Mit `coverage: fail` ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)) entfällt die
  Diagnose: dieselben Dateien sind dann Befunde `layer-unassigned`
  ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)) — auch eine Datei ohne Importe, die der Scan
  wie jede Datei der `languages`-Globs führt.
- **Grenz-Diagnose** (advisory, auf stderr **nach** der Abdeckungs-Diagnose): Import-Zeilen, deren
  **Schreibweise** das Werkzeug per Konstruktion nicht zu einer beurteilbaren Kante führt, werden als
  `pfad:zeile: form` ausgewiesen — die Einlösung von
  [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) am geprüften Baum statt
  nur in der Doku. Zwei Klassen zählen, beide **ohne den Datei-Baum** entscheidbar — aus der
  Schreibweise und der Konfiguration, nie aus dem Index:
  1. **Nicht extrahiert** — die Zeile greift kein Backend-Muster: ein **relativer Python-Import**
     (führender Punkt) und eine **zweite Direktive auf derselben Zeile** (`import a, b`,
     `using A; using B;`; in Kotlin nur in einer nicht lexbaren Datei, sonst die Formen
     `import hinter anderem Code — nicht extrahiert` und `Import-Name beginnt nicht mit einem ASCII-Buchstaben oder _ — nicht extrahiert`); alles benannte Grenzen aus
     [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion).
  2. **Extrahiert, aber durch die Konfiguration unauflösbar** — ein Symbol mit `./`- oder
     `../`-Präfix unter einem Auflösungs-Modus, der **nicht** `relative` ist
     ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)), **und** kein Glob-Präfix der
     `layers` kommt in einem seiner Auflösungs-Kandidaten segmentweise vor. Beide Hälften zählen:
     die Schreibweise **allein** genügt nicht. Unter `path` wird das Symbol wörtlich zum Kandidaten
     und die Schicht-Zuordnung sucht das Glob-Präfix segmentweise **an beliebiger Stelle** — ein
     `../adapters/db/x.h` gegen `adapters/**` löst also auf und wird **nicht** gemeldet. Unter
     `relative` löst dieselbe Zeile ohnehin auf. Geprüft werden Modus und Globs, beides
     Konfiguration; der Datei-Index bleibt außen vor.

  **Nicht** gemeldet wird ein Symbol, das syntaktisch auflösbar wäre und im Baum nur kein Ziel
  findet — das ist von repo-**externem** Code nicht unterscheidbar, dieselbe Grenze, an der die
  Abdeckungs-Diagnose die Ziel-Seite ausnimmt. **Der Exit-Code bleibt unberührt**; die Meldung
  erscheint auch bei **null** Befunden. Stabil sortiert nach (Pfad, Zeile)
  ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)); ab **zehn** Zeilen wird gekürzt und die
  **Restzahl genannt**. Ein Baum ohne solche Zeilen erzeugt **keine** Ausgabe.
- **Hinweis des Kotlin-Textmodells** (advisory, auf stderr **nach** der Grenz-Diagnose und **vor**
  dem Build-Hinweis, nur mit `qualified_names` oder `implements`): die Fundstellen aus
  [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion) (*Kotlin-Textmodell*) und
  [SPEC-RULE-001](#spec-rule-001--regel-auswertung) (*Schnittstellen-Herkunft*) — Kopfzeile
  `Hinweis: <n> Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:`, je Fundstelle
  `  <pfad>:<zeile>: <form>`, sortiert nach (Pfad, Zeile, Form), byte-gleiche Zeilen einmal, ab
  **zehn** gekürzt mit Restzahl, zuletzt `  Abhilfe: Namen auf einer Zeile schreiben, Schnittstellen
  eindeutig benennen oder die Grenze bewusst hinnehmen.` Ohne Fundstelle keine Ausgabe; Exit-Code
  unberührt. Getrennt von der Grenz-Diagnose der Importe, weil er keine Import-Zeilen nennt und für
  die Mehrdeutigkeit den Typ-Index liest.
- **Hinweis zu `strings: ignore`** (advisory, auf stderr **nach** dem Hinweis des
  Kotlin-Textmodells und **vor** dem Build-Hinweis, nur mit einem `constructs`-Eintrag mit
  `strings: ignore`): jeder Treffer mit Form ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion),
  *Konstrukt-Treffer*), der ein Befund `construct-leak` wird — Kopfzeile
  `Hinweis: <n> Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:`,
  je Fundstelle `  <pfad>:<zeile>: <form>`, sortiert nach (Pfad, Zeile, Form), byte-gleiche Zeilen
  einmal (zwei Einträge mit Treffer auf derselben Zeile ergeben eine Zeile; `<n>` zählt die Zeilen
  nach dieser Entdoppelung, vor der Kürzung), ab **zehn** gekürzt mit `  … und <n> weitere`, zuletzt
  `  Abhilfe: strings: ignore blendet nur Zeichenketten in zerlegbaren Kotlin- und Go-Dateien aus.` Ohne solche
  Fundstelle keine Ausgabe; Exit-Code unberührt — der Treffer ist ohnehin ein Befund.
- **Build-Hinweis** (advisory, auf stderr **nach** dem Hinweis zu `strings: ignore` und **vor** der
  Auflösungs-Diagnose, nur mit `build_edges`):
  die Build-Fundstellen aus [SPEC-EXTRACT-001](#spec-extract-001--import-extraktion) (*Build-Kanten*,
  Schritt 5) — eine Kopfzeile `Hinweis: <n> Build-Abhängigkeit(en) bleiben unbeurteilt:`, dann je
  Fundstelle `  <pfad>:<zeile>: <form>`, stabil sortiert nach (Pfad, Zeile, Form), byte-gleiche
  Zeilen einmal, ab **zehn** gekürzt mit `  … und <n> weitere`, zuletzt
  `  Abhilfe: modules ergänzen, Form ändern oder die Grenze bewusst hinnehmen — was ein Plugin oder ein Konventions-Plugin als Abhängigkeit einträgt, sieht a-check nicht.`
  Ohne Fundstelle entsteht **keine** Ausgabe; der Exit-Code bleibt unberührt. Der Hinweis ist von der
  Grenz-Diagnose getrennt, weil er die Modul-Menge liest: eine Projektkante ist immer intern, ihr
  fehlendes Ziel kein Zeichen für repo-externen Code. Die Auflösungs-Diagnose zählt weder
  Build-Dateien noch Build-Kanten — weder in ihren Symbolen noch in ihrer Zahl der Dateien.
- **Auflösungs-Diagnose** (advisory, auf stderr **nach** der Grenz-Diagnose): Löst im **gesamten
  Scan** kein einziges extrahiertes Symbol auf eine Schicht auf, obwohl Symbole extrahiert wurden,
  nennt der Scan je Schicht mit Symbolen eine Zeile:
  `Schicht <name>: N Datei(en), 0 von M Import-Symbolen lösen auf eine Schicht auf`. Das ist die
  gefährlichste Konfiguration, die dieses Werkzeug zulässt — alle Dateien in Schichten, alle
  Symbole extrahiert, und trotzdem wird keine Kante beurteilt, weil jedes Ziel über den fail-open-Pfad
  ([SPEC-RULE-001](#spec-rule-001--regel-auswertung)) als repo-extern gilt.

  Die Auslöse-Bedingung ist **repo-weit, nicht je Schicht**: eine einzelne Schicht ohne auflösende
  Symbole ist legitim (ein abhängigkeitsfreier Kern importiert nur die Standardbibliothek) und von
  einer falsch konfigurierten Auflösung nicht zu unterscheiden — dieselbe Grenze, an der die
  Abdeckungs-Diagnose die Ziel-Seite ausnimmt. Ein Scan, in dem **nirgends** eine Kante entsteht,
  ist dagegen sicher beurteilbar. Daraus folgt ausdrücklich: der **Teil**ausfall (eine von mehreren
  Schichten falsch aufgelöst) bleibt **still**. Schichten **ohne** extrahierte Symbole werden nicht
  genannt; `composition_root`-Dateien zählen nicht. Stabil nach Schichtnamen sortiert
  ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)); **Exit-Code unberührt**, Meldung auch bei
  **null** Befunden.
- **Port-Scope-Diagnose** (advisory, auf stderr **nach** der Auflösungs-Diagnose): Nennt je `port`-
  Glob eine Zeile `<glob> -> Scope <verzeichnis> (Ursache: <ursache>)`, wenn das **Verzeichnis** des
  Globs im App-Baum liegt, der daraus abgeleitete **Scope** ihn aber **nicht** erreicht — die
  Konfigurationsform, in der [`port-locality`](#spec-rule-001--regel-auswertung) still bleibt,
  obwohl Lokalität für diesen Port sinnvoll wäre. Das **Kriterium** ist der **Defekt, nicht seine
  Ursache**; die Ursache wählt nur die Abhilfe und ist eine von zwei: **`direction`** — das letzte
  Segment des Globs ist eine Richtung (`inbound`/`outbound`), und ein Schnitt um dieses und das
  Port-Ordner-Segment erreichte den App-Baum; die Richtung der Schicht fehlt oder passt nicht zum
  Segment (ein Tippfehler oder eine anders benannte Richtungsebene sehen von hier aus gleich aus).
  **`App-Glob ist groeber als der Scope`** — sonst: der Scope liegt unterhalb des App-Präfixes
  (etwa ein einziges App-Glob für ein ganzes Modul), oder das letzte Segment ist keine Richtung;
  **keine** Richtung ändert das, und eine gesetzte, passende Richtung beseitigt die Meldung nicht.
  Je vorkommender Ursache folgt **eine** Abhilfe-Zeile, solange mindestens ein **nicht quittierter**
  Port-Glob sie trägt. **Quittieren** ([AC-FA-CONF-002](lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)):
  Eine Schicht mit `acknowledge: {port-scope: …}` macht die Meldung **kürzer, nicht stumm** — an die
  Stelle der Glob-Zeilen ihrer **auslösenden** Port-Globs tritt **eine** Zeile
  `  Schicht <name>: quittiert — <Begründung> (<n> Port-Glob(s), Ursache: <ursache>)`; haben die Globs
  verschiedene Ursachen, stehen alle, `direction` vor `App-Glob ist groeber als der Scope`. Reihenfolge:
  Kopfzeile (zählt **alle** auslösenden Port-Globs, auch quittierte), die Zeilen der quittierten
  Schichten in **Schicht-Reihenfolge**, die Glob-Zeilen der nicht quittierten Schichten nach Glob
  sortiert, die Restzahl, die Abhilfe-Zeilen. Der Deckel und die Restzahl gelten nur für die
  Glob-Zeilen nicht quittierter Schichten. Ein Glob, den mehrere Schichten tragen, gilt als quittiert,
  wenn **jede** tragende Schicht quittiert. Eine **überflüssige** Quittierung — keiner der Port-Globs der
  Schicht löst die Meldung aus, je Schicht und vor der Quittierung gemessen, ein geteilter Glob zählt
  für jede tragende Schicht — steht als eigene Zeile
  `Hinweis: Schicht <name>: Quittierung ohne Anlass — die Schicht löst die Port-Scope-Meldung nicht aus (Begründung: <Begründung>)`,
  **auch wenn sonst keine Meldung entsteht**. Die Begründung steht auf **einer** Zeile (Leerraum
  zusammengezogen). Die Quittierung ändert **weder** Befunde **noch** Exit-Code **noch** die
  Scope-Ableitung.

  **Geschwister-Ports werden nicht gemeldet** — ihre Verzeichnisse liegen schon außerhalb des
  App-Baums, und ihre Inertheit ist
  [`AC-FA-RULE-010`](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality) ausdrücklich
  zugesagt; eine Meldung dort wäre auf jedem klassisch-hexagonalen Repo Rauschen und würde
  abgeschaltet statt befolgt. Geprüft wird die **Konfiguration**, nicht ein Import: ein Baum ohne
  Import auf einen solchen Port hat dieselbe Lücke, wartend auf den ersten. Stabil nach Glob
  sortiert ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)); **Exit-Code unberührt**, Meldung
  auch bei **null** Befunden, ab zehn Globs gekürzt **mit Restzahl**.
- **Read-only:** der geprüfte Baum wird nie beschrieben (Mount `:ro`).
- **No-scan-Modus `--print-graph`** ([AC-FA-CLI-002](lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe)):
  `a-check --print-graph [pfad]` liest **nur** `pfad/.a-check.yml` und gibt einen Graphen aus
  ([SPEC-CLI-002](#spec-cli-002--graph-renderer-vertrag)) — **kein** Quell-Scan. Es gilt
  **load-time/config-validation-Parität** zum Scan: das strikte Schema-Decoding
  ([SPEC-CONF-001](#spec-conf-001--konfigurationsschema)) **und** die Sprach-Backend-Prüfung
  gegen die Registry ([SPEC-EXTRACT-001](#spec-extract-001--import-extraktion)) laufen als
  **validation-only**-Schritt **ohne** Datei-Walk; jeder ladezeitige Fehler → Exit 2 (unbekannter
  Schlüssel, ungültige `role`/`direction`/`tech`, **unbekannte Sprache** u. a.). Zusätzlich brechen
  ein unbekanntes Flag **und** — nur in diesem Modus — ein weiteres Positionsargument/Flag **nach**
  dem optionalen `pfad` (`--print-graph <pfad> --bogus`) mit Exit 2 (Go-`flag` parst nach dem ersten
  Positionsargument nicht weiter; das darf nicht still als zweites Argument ignoriert werden).
  Bewusst **keine** Parität für scanzeitige, datei-mengenabhängige Fehler (Mehr-Wurzel-Auflösungs-
  Mehrdeutigkeit, [SPEC-CONF-001](#spec-conf-001--konfigurationsschema)) — der Modus liest keine
  Quellen. Erfolgreiche Ausgabe → Exit 0, read-only.

## SPEC-CLI-002 — Graph-Renderer-Vertrag

Präzisiert [AC-FA-CLI-002](lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe).

Der Renderer bildet das geladene Config-Modell **pur** (kein I/O) auf einen
Mermaid-`flowchart`-String ab; die Composition Root schreibt ihn nach stdout.

- **Knoten:** ein Knoten je `layers`-Eintrag. Layer-Namen sind freie YAML-Map-Keys und taugen
  **nicht** als Mermaid-Knoten-IDs; der Renderer vergibt **stabile interne IDs** (`L0`, `L1`, … in
  Sortier-Reihenfolge) und gibt den Rohnamen **nur als escaptes Label** aus. `composition_root` wird
  als **ein** isolierter Notizknoten (`C0`) mit seinen Globs als Labels gerendert, `adapter_sink` als
  **ein** isolierter Ausnahme-/Notizknoten (`S0`) mit dem Pfadfragment — beide **ohne** gezeichnete
  Kanten und ohne Layer-Klasse; fehlen sie, entsteht **kein** leerer Sonderknoten.
- **Kanten:** eine Kante `Lᵢ --> Lⱼ` je `edges`-Eintrag (interne IDs, nie Rohnamen); je `allow`-Eintrag
  eine **abgesetzte** (gestrichelte, gelabelte) Kante. Ein `edges`/`allow`-Endpunkt, der auf **keinen**
  deklarierten Layer zeigt, wird als deterministischer **Dangling-Knoten** (`D0`, `D1`, …) gerendert —
  der no-scan-Modus führt **keine** neue Config-Strenge ein (kein Exit 2 für einen Endpunkt, den der
  Loader heute akzeptiert, [SPEC-CONF-001](#spec-conf-001--konfigurationsschema)).
- **Rollen-Farbe:** ein `classDef` je **effektiver** Rolle (explizites `role:` oder Kern-Namens-Inferenz
  `core`→`domain`/`ports`→`port`/`adapters`→`adapter`/`application`,`app`→`app`,
  [SPEC-RULE-001](#spec-rule-001--regel-auswertung)); es gilt **derselbe** Resolver wie in der
  Regel-Engine, keine kopierte Inferenz.
- **Richtung:** Layer mit `direction` ∈ {`driving`, `driven`} werden in **stabilen** Mermaid-Subgraphs
  gruppiert; Layer ohne `direction` bleiben außerhalb, behalten aber Rolle und Kanten. Kanten dürfen
  Subgraph-Grenzen queren.
- **Legende:** die impliziten, kategorischen Constraints (`core-impurity`, `lateral-adapter`,
  `lateral-slice`, `port-direction-mismatch`, `port-locality`) erscheinen als Legende/Notiz, **nicht** als gezeichnete Kante
  — ebenso das Roh-Text-Monopol `construct-leak`
  ([AC-FA-RULE-011](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)), das
  gar keine Schicht-Kante hat: die Legende ist der **normative Ort** für Nicht-Kanten-Semantik
  ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze): ehrliche Ausgabe, keine
  Semantik-Behauptung über den realen Code).
- **Escaping-Vertrag:** jeder nutzergesteuerte Text (Layer-Namen, `composition_root`-Globs,
  `adapter_sink`, Legenden-Text) wird zuerst einzeilig normalisiert (`\r`/`\n`/`\t` → Leerzeichen,
  übrige Steuerzeichen → `?`) und dann in fester Reihenfolge kodiert: `&`→`&amp;`, `"`→`&quot;`,
  `<`→`&lt;`, `>`→`&gt;`, `[`→`&#91;`, `]`→`&#93;`, `|`→`&#124;`, `\`→`&#92;`, `` ` ``→`&#96;`. Die
  Renderer-eigene Struktur (`["…"]`, feste `<br/>`-Trenner) wird erst **danach** um den kodierten Text
  gelegt; nutzergesteuerter Text erzeugt nie Mermaid-Syntax.
- **Determinismus** ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)): Knoten stabil nach
  Layer-Name sortiert, Kanten nach (`from`, dann `to`), `classDef` in fester Reihenfolge — **byte-
  identische** Ausgabe bei identischer Config, unabhängig von der internen Map-/Slice-Ordnung des
  Modells. `tech` wird in v1 nicht gerendert.

**Hinweis bei zyklischen Kanten** ([AC-FA-RULE-013](lastenheft.md#ac-fa-rule-013)): Bilden die
konfigurierten Kanten (`edges` und `allow`, je als gerichtetes Paar) eine stark zusammenhängende
Komponente mit mindestens zwei Schichten, schreibt `--print-graph` **nach** dem Graphen je Komponente
eine Zeile `Hinweis: die konfigurierten Kanten bilden einen Zyklus: <s0> -> … -> <s0>` auf **stderr**
(Zyklus wie bei der Regel `cycle`, Komponenten nach ihrer kleinsten Schicht geordnet). stdout und
Exit-Code bleiben unverändert; der Hinweis hängt nicht an `cycles`.

## SPEC-DET-001 — Determinismus-Vertrag

Präzisiert [AC-QA-01](lastenheft.md#ac-qa-01--determinismus).

Identische Eingabe (Repo-Stand + `.a-check.yml` + Image-Digest) ⇒
**byte-identische** Ausgabe und identischer Exit-Code. Führt die Konfiguration `exceptions`, gehört der
Stichtag ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) zur Eingabe. Befunde werden nach
einer Totalordnung sortiert: `pfad`, dann `zeile`, dann `regelname`, dann
**`meldung`**, dann — nur mit `exceptions` — offen vor gedeckt, dann Kennung, Quellschicht, Zielschicht, Symbol, Muster und Treffer
([SPEC-RULE-001](#spec-rule-001--regel-auswertung), *Befund-Felder*). Die Schlüssel ab `meldung` machen
die Ordnung erst total: dieselbe Datei/Zeile kann mehrere Befunde **derselben** Regel tragen (zwei
`constructs`-Muster oder zwei `forbidden_constructs`-Muster in einer Zeile), und ohne sie hinge deren
Reihenfolge an der internen Eingabe-Ordnung. Der Vertrag gilt für jede Berichtsform.
Extraktions-Symbolmengen werden stabil sortiert. Keine Zeitstempel,
Zufalls- oder locale-abhängige Reihenfolgen in der Ausgabe; der Stichtag ist kein Zeitstempel, sondern die Eingabe selbst.

## SPEC-DIST-001 — Laufzeitform und Distribution

Präzisiert [AC-FA-DIST-001](lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk),
[AC-FA-DIST-002](lastenheft.md#ac-fa-dist-002),
[AC-FA-CLI-004](lastenheft.md#ac-fa-cli-004),
[AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)
und [AC-QA-03](lastenheft.md#ac-qa-03--reproduzierbarkeit).

- **Laufzeitform:** ein einzelnes, in sich geschlossenes, **statisch
  gelinktes** Artefakt auf einem **distroless/static** Basis-Image; läuft
  **netzlos** (`--network none`) mit read-only gemountetem Prüfbaum. (Diese
  Form ist sprachneutral spezifiziert; die Implementierungssprache, die sie
  realisiert, ist eine ADR-Entscheidung.)
- **Plattformen:** genau `linux/amd64` und `linux/arm64`. Das Artefakt wird für beide aus
  demselben Quellstand **cross-kompiliert**; die Laufzeit-Stufe führt keinen Befehl aus, ein
  Emulator ist für den Bau nicht nötig. Der Index trägt nur diese zwei Plattform-Bilder — keine
  Attestierungs- oder SBOM-Einträge.
- **Image** ist `@sha256:`-digest-gepinnt; der Pin ist der Digest des **Image-Index** und löst auf
  beiden Plattformen auf. Pin-Hebung ist ein bewusster Commit.
- **Getestet = veröffentlicht:** der Index wird **einmal** gebaut und ohne Bild-Tag
  hochgeladen; der Image-Test läuft je Plattform auf einem Rechner **dieser** Plattform gegen
  **diesen** Digest, einschließlich des Versions-Labels. Derselbe Scan einer festen Fixture liefert
  auf beiden Plattformen byte-identische Ausgabe und denselben Exit-Code; die Pipeline vergleicht
  beide. Erst wenn beide Tests und der Vergleich grün sind, erhält derselbe Digest den Bild-Tag
  `vX.Y.Z` (und bei stabilen Releases `latest`). Ein roter Test lässt den Index ohne Bild-Tag.
  Ein neuer Bau desselben Commits ist **nicht** zugesagt, denselben Digest zu ergeben.
- **Spiegel:** der Index wird **unverändert kopiert**, nicht neu hochgeladen. Gleichheit heißt:
  derselbe Index-Digest auf Quelle und Spiegel und dieselbe Plattform-Menge; geprüft nach dem
  Kopieren, fail-closed.
- **Version:** der Bau nimmt **einen** Versionswert entgegen und setzt ihn an zwei Stellen ein: in das
  Artefakt (Ausgabe von `--version`,
  [SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) und in das Label
  `org.opencontainers.image.version`. Schreibweise ohne führendes `v`; ohne Angabe ist er
  `0.0.0-dev`. Der Image-Test hält beide Stellen gegen die erwartete Version, je Plattform, und lehnt
  eine erwartete Version ab, die leer ist oder nicht mit `X.Y.Z` beginnt.
- `--print-config`: gibt ein **kommentiertes** `.a-check.yml`-Gerüst auf
  stdout aus; schreibt nichts.
- `--print-mk`: gibt ein include-bares Makefile-Fragment auf stdout aus —
  mit `A_CHECK_IMAGE`, einem `a-check`-Scan-Target **und** einem
  `a-check-graph`-Target; schreibt nichts. Das `a-check-graph`-Target führt
  `--print-graph` aus ([SPEC-CLI-002](#spec-cli-002--graph-renderer-vertrag):
  Mermaid nach stdout, read-only, kein Scan) über **dasselbe** `A_CHECK_IMAGE`
  und denselben netzlosen read-only-Mount — kein zweiter Digest.
  - `A_CHECK_IMAGE` trägt im **erzeugten** Fragment einen **Platzhalter** statt
    eines konkreten Digests: das Binary kann den Digest des Image, in dem es läuft, nicht kennen — er
    entsteht erst beim Push. Der Platzhalter ist so gewählt, dass eine
    unveränderte Übernahme **sichtbar abbricht** statt ein fremdes Release zu
    ziehen. Die im Repo **committete** `a-check.mk` trägt dagegen den echten
    Digest des aktuellen Release; sie ist das gepinnte Artefakt, das erzeugte
    Fragment die Vorlage dafür.
  - Die Container-Runtime steht als `DOCKER ?= docker` im Fragment und wird als
    `$(DOCKER)` aufgerufen, damit ein Konsument mit eigener Runtime nicht die
    Hälfte seiner Targets anders fährt als die andere.
- Ein unbekanntes Flag ⇒ Exit-Code 2.

## Historie

Regeln dieser Sektion: **kein ADR- und kein Slice-Verweis.** Die Decken-Regel gilt für alle drei
Spec-Straten — welche ADR eine Festlegung schärft, deklariert die ADR aufwärts in ihrem
`Schärft:`-Feld (Baseline-Regelwerk `modul-03-spec.md` §Ziel-Form: Spezifikation).

| Version | Datum | Änderung |
|---|---|---|
| 0.1.0 | 2026-06-21 | Erstfassung (Technik-Stratum): `SPEC-CONF/EXTRACT/RULE/CLI/DET/DIST-001` präzisieren die Lastenheft-Verträge (Config-Schema, Extraktions-Algorithmus, Regel-Auswertung, CLI/Exit-Codes, Determinismus, Laufzeit-/Distributionsform). Sprachneutral. |
| 0.2.0 | 2026-06-22 | `SPEC-RULE-001` `port-impurity` nachgezogen: Port-Befund bei Adapter-/`tech`-Import statt bei Kern-Import; `ports → core` ist edge-regiert. Folgt [`AC-FA-RULE-004`](lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) 0.2.0. |
| 0.3.0 | 2026-06-22 | `SPEC-RULE-001`/`SPEC-CONF-001` rollen-basiert: die Reinheits-Regeln dispatchen über eine Layer-Rolle (`domain`/`port`/`adapter`, aus `role:` oder Namens-Inferenz); `lateral-adapter` cross-layer + kategorisch; `layers`-Eintrag als Glob-Liste oder `{globs, role}`. Folgt [`AC-FA-RULE-006`](lastenheft.md#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) 0.3.0. |
| 0.4.0 | 2026-06-22 | `SPEC-RULE-001`: `adapterSeg` layer-relativ (Adapter-Sub-Einheit nach dem Schicht-Glob-Präfix, namensunabhängig) + `targetLayer` längster-Präfix-Auflösung. Folgt [`AC-FA-RULE-006`](lastenheft.md#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) 0.4.0. |
| 0.5.0 | 2026-06-22 | `SPEC-RULE-001`: neue Rolle `app` (Befund `app-impurity` bei Adapter-/`tech`-Import) + `core-impurity` verschärft (`domain` importiert nur `domain`, kategorisch); Schema-Enum `role` um `app`. Folgt [`AC-FA-RULE-007`](lastenheft.md#ac-fa-rule-007--rolle-app-und-strenge-domain) 0.5.0. |
| 0.6.0 | 2026-06-23 | `SPEC-RULE-001`: neue Regel `port-direction-mismatch` (Adapter-Richtung ≠ Ziel-Port-Richtung, beide gesetzt; in der Erst-Treffer-Kette vor `wrong-direction`) + Schicht-Zuordnung einer Datei auf **spezifischsten/längsten** Glob-Präfix umgestellt (Angleichung an `targetLayer`); `SPEC-CONF-001`-Schema: Objekt-Form um `direction` (und das fehlende `app`) ergänzt. Folgt [`AC-FA-RULE-008`](lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch) 0.6.0. |
| 0.7.0 | 2026-06-23 | `SPEC-EXTRACT-001`: Java-Muster (`import …;`, inkl. `import static …;` — `static` übersprungen) als fünftes Backend. Folgt [`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) 0.7.0. |
| 0.8.0 | 2026-07-01 | `SPEC-CONF-001`: `tech`-Eintrag um optionales `match: substring\|regex` (Default `substring`; `regex` = RE2, unverankert, gegen das extrahierte Symbol); unbekannter Wert/nicht kompilierbare Regex → Exit 2. `SPEC-RULE-001`: Präzedenz der `tech`-Muster als **Deklarationsreihenfolge/Erst-Treffer** richtiggestellt (kein „längster Präfix" für `tech` — das gilt nur für `layers`-Globs; `matchTech` liefert real schon Erst-Treffer). Folgt [`AC-FA-RULE-003`](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak)/[`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.8.0. |
| 0.9.0 | 2026-07-01 | `SPEC-EXTRACT-001` nennt die zulässige Backend-Menge `{cpp,go,rust,kotlin,java}` **normativ** (Owner) + Validierung der `languages`-Schlüssel gegen die Backend-Registry (unbekannt → Exit 2, kein stiller No-Op); `SPEC-CONF-001` **verweist** darauf (kein Duplikat). Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.9.0. |
| 0.10.0 | 2026-07-01 | `SPEC-CONF-001`: `resolution`-Block (Map Sprache → `{mode, roots, package_base}`; `mode ∈ {path, fixed-root}`, `relative`/`namespace` reserviert → Exit 2). `SPEC-RULE-001`: Import-Symbol wird **vor** der Layer-Auflösung gemäß dem `mode` seiner **Quelldatei-Sprache** normalisiert (`fixed-root`: `roots` voran, bei gesetztem `package_base` zusätzlich Strip + `.`→`/`) — Grenze Paket==Verzeichnis. Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.10.0. |
| 0.11.0 | 2026-07-02 | `SPEC-EXTRACT-001`: Python-Muster (`import a.b.c` inkl. Alias, `from a.b import c` → Modulpfad; relative Importe nicht gegriffen — reservierter `relative`-Modus) als sechstes Backend; Backend-Menge → `{cpp,go,rust,kotlin,java,python}`. Folgt [`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) 0.11.0. |
| 0.12.0 | 2026-07-02 | `SPEC-EXTRACT-001`: C#-Muster (`using`-Direktiven inkl. `global`/`static`/Alias-Ziel; Pflicht-`;` nach dem Namen schließt `using`-Statements aus) als siebtes Backend; Backend-Menge → `{cpp,go,rust,kotlin,java,python,csharp}`. Folgt [`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) 0.12.0. |
| 0.13.0 | 2026-07-03 | `SPEC-EXTRACT-001`: TypeScript-Muster (ES-Module-Formen → Modul-Specifier in `'…'`/`"…"`, Semikolon optional; `import … from` inkl. `type`, Seiteneffekt, Re-Exports, `import X = require(…)`, Fortsetzungszeile `} from '…'`; Mittelteil auf Import-Clause-Zeichen beschränkt) als achtes Backend; Backend-Menge → `{cpp,go,rust,kotlin,java,python,csharp,typescript}`. Folgt [`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) 0.13.0. |
| 0.13.0 | 2026-07-03 | `SPEC-CONF-001`/`SPEC-RULE-001`: `mode: relative` gültig (Specifier `.`/`..`/`./…`/`../…` lexikalisch gegen das Verzeichnis der importierenden Datei; Bare-Imports/Wurzel-Escape → **leere** Kandidatenmenge; `roots`/`package_base` unzulässig → Exit 2; nur `namespace` reserviert); die Symbol-Normalisierung kennt Sprache **und Pfad** der Quelldatei (Quellpfad-Threading). Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.13.0. |
| 0.14.0 | 2026-07-03 | `SPEC-CONF-001`/`SPEC-RULE-001`: `tech.adapter` auch als Pfad-**Liste** (Symbol in jedem gelisteten Adapter erlaubt; leere Liste/leerer Eintrag → Exit 2; Meldung nennt alle Adapter) + `tech.composition_root: allow\|forbid` je Eintrag (Default `allow`; `forbid` schaltet nur die `tech-leak`-Ausnahme der Composition Root ab, Schicht-Regel-Ausnahme unberührt). Folgt [`AC-FA-RULE-003`](lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak)/[`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.14.0. |
| 0.14.0 | 2026-07-03 | `SPEC-CONF-001`/`SPEC-EXTRACT-001`: optionaler **`exclude`**-Block (Datei-Globs relativ zur Scan-Wurzel) nimmt matchende Dateien **vor** der Extraktion vollständig vom Scan aus (auch `forbidden_constructs`); leerer Glob → Exit 2; ohne Block byte-identisch. Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.14.0. |
| 0.15.0 | 2026-07-03 | `SPEC-RULE-001`: `lateral-adapter`-Sub-Einheiten — Blatt-Klassifikation für Pfad-Reste ohne weiteres Verzeichnis: datei-förmig (`.`) → **Root-Sub-Einheit `''`** (Verzeichnisse, keine Dateinamen), verzeichnis-förmig (Go-Paket-Pfad) → das Blatt ist die Sub-Einheit; Root↔Root same-layer kein Befund mehr, Root↔Unterverzeichnis/Cross-Paket/Cross-Layer unverändert. Folgt [`AC-FA-RULE-002`](lastenheft.md#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter) 0.15.0. |
| 0.16.0 | 2026-07-04 | `SPEC-CONF-001`: **Mehr-Wurzel-Guard (fail-closed)** — `mode: fixed-root` mit ≥ 2 `roots`, von denen zwei Roots je eine andere Schicht erzwingen (längster passender Glob-Präfix am Root, `segIndex >= 0`, wie die Import-Auflösung), bricht mit Exit 2 statt still Phantom-Kandidaten fehlzuklassifizieren. Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.16.0. |
| 0.17.0 | 2026-07-05 | `SPEC-CONF-001`: **datei-mengen-bewusste Mehr-Wurzel-Auflösung** (Stufe 2) — `fixed-root` mit ≥ 2 `roots` löst den FQN gegen die real gescannten Dateien auf (endungs-agnostisch, package==directory); Schicht am realen Kandidaten-Pfad, Phantom bleibt extern; der Ladezeit-Guard aus 0.16.0 entfällt. Gleicher FQN real in ≥ 2 Roots + **verschiedene** Schichten → Exit 2 **nach dem Scan** (distinct-layer; `expect`/`actual` same-layer löst sauber). Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.17.0. |
| 0.18.0 | 2026-07-06 | `SPEC-CONF-001`/`SPEC-EXTRACT-001`: **deklarations-bewusste Mehr-Wurzel-Auflösung** (Stufe 3) — bei `fixed-root` mit ≥ 2 `roots` gewinnt für ein deklarations-bewusstes Backend (Kotlin) die **reale Top-Level-Deklaration** über den bloßen Datei-Namens-Match (Evidenz-Rangfolge deklariert > Paketverzeichnis > keine); genau ein deklarierender Root ⇒ eindeutig, ≥ 2 deklarierende Roots verschiedener Schichten ⇒ Exit 2, kein Treffer ⇒ extern (fail-open). `SPEC-EXTRACT-001`: **Kotlin** liefert zusätzlich Top-Level-Deklarationen (`fun`/Extension/`val`/`class`/`object`/`interface`/`typealias`), übrige Backends no-op (leeres Set). Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)/[`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) 0.18.0. |
| 0.19.0 | 2026-07-09 | Neu `SPEC-CLI-002` (Graph-Renderer-Vertrag: Config-Modell→Mermaid **pur**; stabile interne IDs + escaptes Label je nutzergesteuertem Text; Kante je `edges`, abgesetzte `allow`-Kante; Dangling-/Composition-Root-/Adapter-Sink-Sonderknoten; `classDef` je effektiver Rolle via geteiltem Resolver; `direction`-Subgraphs; implizite Regeln als Legende; Escaping-Vertrag; Determinismus-Ordnung; `tech` v1 deferred). `SPEC-CLI-001` um den no-scan-`--print-graph`-Modus präzisiert (load-time/config-validation-Parität inkl. unbekannter Sprache; Restargument nach dem Pfad → Exit 2; **keine** scanzeitige Fehler-Parität). Folgt [`AC-FA-CLI-002`](lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe) 0.19.0. |
| 0.56.0 | 2027-01-01 | `SPEC-EXTRACT-001`, **Kotlin**-Textmodell: Ein Backtick-Bezeichner zählt in Namen, Deklarationen und Supertypen wie derselbe ohne Backticks; bisher unterbrach er die Folge. Dasselbe gilt für den Index der Top-Level-Deklarationen. |
| 0.55.0 | 2027-01-01 | `SPEC-EXTRACT-001`: **Kotlin**-Direktiven kommen aus der Lexik des Dialekts `kotlin` — jede Direktive einer Zeile, auch hinter `package` und `@file:…`, keine aus einer Zeichenkette; CR allein beendet eine Zeile; nicht lexbare Dateien wie bisher. Voll qualifizierte Namen: Ein Kommentar unterbricht sie nicht, und nur die Direktive ist ausgenommen, nicht ihre Zeile; dasselbe gilt für die Deklarationen von `implements`. `SPEC-CLI-001`: Die zweite Direktive wird in Kotlin nur noch für nicht lexbare Dateien gemeldet; neu sind zwei Formen für ein `import`, das kein Symbol liefert. Backticks gehören in Kotlin nicht zum Symbol. Folgt [`AC-FA-EXTRACT-001`](lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)/[`AC-FA-EXTRACT-003`](lastenheft.md#ac-fa-extract-003) 0.43.0. |
| 0.54.6 | 2027-01-01 | `SPEC-EXTRACT-001` Schritt 4: In **Kotlin** bestimmt die Lexik des Dialekts `kotlin`, was Kommentar ist; nur für eine nicht lesbare Datei gilt die bisherige Regel. Die Grenze zu Roh-Zeichenketten und Vorlagen entfällt für lesbare Kotlin-Dateien. Dialekt `kotlin`: höchstens 200 Vorlagen ineinander, darüber ein Fehler; `$` vor einem Backtick ohne Gegenstück auf der Zeile ist Inhalt, kein Fehler. |
| 0.54.5 | 2027-01-01 | `SPEC-EXTRACT-001` Schritt 4: In Kotlin und Rust endet ein Blockkommentar erst, wenn jedes innere `/*` geschlossen ist; schließt er sich bis zum Dateiende nicht, am ersten `*/`. Die Grenze für Kotlin und Rust entfällt; neu genannt ist, welche Zeichenketten der Scanner nicht erkennt und wie weit ein `/*` darin reicht. |
| 0.54.4 | 2027-01-01 | `SPEC-EXTRACT-001` Schritt 4: Ein entfernter Blockkommentar ohne Zeilenumbruch hinterlässt ein Leerzeichen, wenn er zwei Wörter oder Wort und `"` trennt; genannt sind auch die Grenzen in TypeScript, Go, Kotlin und Rust. |
| 0.54.3 | 2026-12-31 | `SPEC-CONF-001` neuer Punkt *Globs*: was `**`, `*`, `?` und jedes andere Zeichen trifft, auch außerhalb von ASCII, ohne Unicode-Normalisierung. `SPEC-EXTRACT-001` Punkt 3 nennt die ASCII-Grenze der Import-Bezeichner. |
| 0.54.2 | 2026-12-31 | `SPEC-EXTRACT-001` Punkt 1, `SPEC-CONF-001` `exclude`: Die Dateisuche von `shapes` und `build_edges` betritt nur Verzeichnisse, unter denen der `files`-Glob treffen kann; die Beschneidung nach `exclude` gilt nur für den Quelltext-Scan. |
| 0.54.1 | 2026-12-31 | `SPEC-RULE-001` Absatz *Ausnahmen*: die Grenze nennt zusätzlich `construct-leak` (ein Befund je Eintrag und Zeile) und gleiche Befundzeilen einer Build-Datei; `import-unlisted` und `cycle` werden neben der vorrangigen Regel gemeldet und sind nicht mitgedeckt. |
| 0.54.0 | 2026-12-31 | **Befristete Ausnahmen:** `SPEC-CONF-001` Block `exceptions` mit Pflichtfeldern und fail-closed-Fällen. `SPEC-RULE-001`: Absatz *Ausnahmen* (treffen, decken, offen), Regeln `exception-expired` und `exception-unused`. `SPEC-CLI-001`: Exit-Code 1 bei offenen Befunden, `--today`, Zusatz und Zählzeile im Klartext, Schlüssel `exceptions` in JSON, `skipped` in JUnit. `SPEC-DET-001`: mit `exceptions` gehört der Stichtag zur Eingabe. Folgt [`AC-FA-CONF-004`](lastenheft.md#ac-fa-conf-004). |
| 0.53.0 | 2026-12-31 | **Befund als Datensatz:** `SPEC-RULE-001` neue Absätze *Befund-Felder* (Quell-/Zielschicht, Symbol, Muster, Treffer je Regel, Tabelle) und *Kennung* (Eintrags-`id` vor dem ersten passenden `rule_ids`-Eintrag). `SPEC-CONF-001`: Block `rule_ids`, `id` an `tech`/`constructs`/`shapes`, fail-closed-Fälle. `SPEC-CLI-001`: Anhängsel der Befundzeile bei mindestens einer Kennung; `--format text\|json\|junit` mit Schema `a-check-report/1` und JUnit-Abbildung, `--format` hinter dem Pfad ist Exit 2. `SPEC-DET-001`: Totalordnung um die Befund-Felder verlängert. Folgt [`AC-FA-CONF-003`](lastenheft.md#ac-fa-conf-003) und [`AC-FA-CLI-005`](lastenheft.md#ac-fa-cli-005). |
| 0.52.0 | 2026-12-30 | **Versions-Ausgabe:** `SPEC-CLI-001` No-scan-Modus `--version` (eine Zeile `a-check <version>` auf stdout, Exit 0; steht allein, sonst Exit 2; `--help` geht vor); Begründung der tag-freien Handbuch-URL neu gefasst. `SPEC-DIST-001`: ein Versionswert je Bau, eingesetzt in Artefakt und Label, Default `0.0.0-dev`, beide vom Image-Test geprüft. Folgt [`AC-FA-CLI-004`](lastenheft.md#ac-fa-cli-004). |
| 0.51.0 | 2026-12-02 | **Zielschicht aus der gefundenen Datei:** `SPEC-CONF-001` `resolution.<sprache>` erhält `target_by_file` (unzitierter Wahrheitswert wie `strict`, `true` nur bei `fixed-root`, sonst Exit 2). `SPEC-RULE-001` neuer Absatz: für einen Kandidaten, den eine gescannte Datei trägt, ist die Zielschicht die Schicht dieser Datei (dieselbe Zuordnung wie für Quellen, auch bei `**` in der Mitte); eine reale Datei in keiner Schicht ist extern; verschiedene Träger-Schichten eines Kandidaten sind nicht entscheidbar (Präfix-Auflösung); ohne tragende Datei bleibt die Auflösung über literale Präfixe samt Rückzug; die Mehrdeutigkeit (Exit 2) liest die Schicht aus der Datei. Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.39.0. |
| 0.50.0 | 2026-12-02 | **`construct-leak` nennt den getroffenen Text:** `SPEC-RULE-001` Meldung `Konstrukt <muster> außerhalb <zonen>[ (composition_root: forbid)]` und bei `match: regex` mit nicht leerem Treffer `, Treffer: <text>`; `SPEC-EXTRACT-001` *Konstrukt-Treffer* liefert je Treffer zusätzlich den ersten Treffer der Regex in der abgeglichenen Zeile. Folgt [`AC-FA-RULE-011`](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) 0.38.0. |
| 0.49.0 | 2026-12-02 | **`constructs` nimmt Zeichenketten aus:** `SPEC-CONF-001` Schlüssel `strings: match|ignore` am `constructs`-Eintrag (fail-closed). `SPEC-EXTRACT-001` *Konstrukt-Treffer*: mit `ignore` werden Kotlin-Dateien mit dem Lexer des Dialekts `kotlin` und Go-Dateien mit dem Scanner der Go-Standardbibliothek zerlegt, Zeichenketten samt Anführungszeichen und Zeichen-Literale vor dem Abgleich durch Leerzeichen ersetzt; in Kotlin bleiben Vorlagen-Ausdrücke, einfache Vorlagen und Backtick-Bezeichner Code, Zeichenketten in Vorlagen werden wieder ausgeblendet; nicht zerlegbare Dateien und andere Sprachen gleichen ungekürzt ab, ihre Treffer tragen eine Form. `SPEC-CLI-001`: neuer **Hinweis zu `strings: ignore`** zwischen dem Hinweis des Kotlin-Textmodells und dem Build-Hinweis. Folgt [`AC-FA-RULE-011`](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) 0.37.0. |
| 0.48.0 | 2026-12-02 | **Abdeckung als Befund, präzisiert:** `SPEC-RULE-001` `root-unmatched` nennt den Eintrag auf eine Zeile gebracht wie `shape-unused`. `SPEC-CONF-001`: `strict` mit erzwungenem Tag (`!!bool "true"`, `!!bool yes`) ist Exit 2; ein Null-Eintrag in `roots` wird übergangen (wie zuvor) und ist kein Eintrag. Folgt [`AC-FA-RULE-016`](lastenheft.md#ac-fa-rule-016) 0.36.0. |
| 0.47.0 | 2026-12-02 | **Abdeckung als Befund:** `SPEC-CONF-001` neuer Schlüssel `coverage` (einziger Wert `fail`) und `strict` an `resolution.<sprache>` (Wahrheitswert; `strict: true` nur bei `fixed-root` mit `roots`), beide fail-closed. `SPEC-RULE-001` neue Regeln `layer-unassigned` (Menge der Abdeckungs-Diagnose, ein Befund je Datei an Zeile 1) und `root-unmatched` (Eintrag ohne gescannte Datei der Sprache darunter, verortet an `.a-check.yml`). `SPEC-CLI-001`: mit `coverage: fail` entfällt die Abdeckungs-Diagnose. Folgt [`AC-FA-RULE-016`](lastenheft.md#ac-fa-rule-016) 0.36.0. |
| 0.46.0 | 2026-12-01 | **Kotlin-Textmodell, präzisiert:** `SPEC-EXTRACT-001` Supertyp-Liste endet auch an `;` und an einer Klammer unter Ebene 0; Rumpf nach `where` auch über einen Umbruch; ein `{` im `by`-Ausdruck gilt als Rumpf (benannt). `SPEC-RULE-001` `implements` beurteilt nur Deklarationen der Art Klasse, und die Mehrdeutigkeit entsteht nur, wo die Regel beurteilt. `SPEC-CONF-001` `implements`: doppelter Schlüssel, Nicht-String-Wert und Nicht-Objekt-Eintrag ausdrücklich Exit 2. |
| 0.45.0 | 2026-12-01 | **Kotlin-Textmodell:** `SPEC-CONF-001` Schlüssel `qualified_names` (Menge `{kotlin}`, Kotlin muss gescannt werden) und Block `implements` (`iface_layer`, `impl_layer`, Schicht vor Rolle, ein Wert muss treffen können), je fail-closed. `SPEC-EXTRACT-001` Absatz *Kotlin-Textmodell*: Lexik von `shapes`; Namen als maximale Bezeichner-Punkt-Folgen außerhalb der `package`-/`import`-Zeilen, gezählt mit `package_base`-Präfix oder `tech`-Treffer, Symbol bis zum ersten großgeschriebenen Segment, über Zeilenumbrüche verbundene Teile zählen nur mit Typ im ersten Teil (sonst Hinweis, wenn die Verbindung träfe), einmal je Datei, Import geht vor; Supertyp-Listen von `class`/`object`/`enum` (auch anonym): Ebene nur über `(`/`[`/`{`, Typargumente nur nach einem Typnamen übergangen, Ende an `{`/`where` oder einem Zeilenumbruch ohne Komma nach dem ersten Eintrag; Typ-Index aller benannten Deklarationen mit Art. `SPEC-RULE-001` Regel `implements` mit fünfstufiger Auflösung in Kotlins Reihenfolge (umschließende Deklarationen, Import über das erste Segment, Paket, Stern-Import, zuletzt der ausgeschriebene Name; Import und ausgeschriebener Name entscheiden auch für fremde Typen), Mehrdeutigkeit über verschiedene Schichten. `SPEC-CLI-001` eigener **Hinweis des Kotlin-Textmodells** (Umbruch, nicht lesbare Datei, mehrdeutige Schnittstelle) |
| 0.44.0 | 2026-12-01 | **Listen je Schicht:** `SPEC-CONF-001` — `forbidden_constructs` an jeder Schicht (die Rollen-Prüfung entfällt, die übrigen fail-closed-Fälle bleiben), neuer Block `allowed_imports` (genaue Einträge, Präfix nur mit Trenner am Ende, oder voll verankerte RE2; fail-closed). `SPEC-RULE-001` — Regeln `forbidden-construct` (außerhalb `port`; an `port` weiter `port-impurity`) und `import-unlisted` (nur Import-Symbole der Quelldateien auf Ziele ohne Schicht, ohne `composition_root`, ohne Build-Kanten), beide außerhalb der Erst-Treffer-Kette. |
| 0.43.0 | 2026-12-01 | **Zyklen zwischen Schichten:** `SPEC-CONF-001` Schlüssel `cycles: fail` (einziger Wert, sonst Exit 2). `SPEC-RULE-001` Regel `cycle` außerhalb der Erst-Treffer-Kette: Graph der beobachteten Kanten (Importe und Build-Kanten, ohne `composition_root`, ohne Kanten innerhalb einer Schicht), je stark zusammenhängender Komponente mit ≥ 2 Schichten ein Befund, kanonischer kürzester Zyklus ab der kleinsten Schicht, Fundstelle je Kante, Gruppe bei größerer Komponente. `SPEC-CLI-002`: `--print-graph` nennt auf stderr Zyklen der konfigurierten Kanten. |
| 0.42.0 | 2026-12-01 | **Kanten aus Build-Dateien:** `SPEC-CONF-001` Optionalblock `build_edges` (`dialect: gradle-kotlin`, `files`, `modules`, `ignore_configurations`) mit fail-closed-Fällen beim Laden und beim Scan; von `exclude` ausgenommene Build-Dateien werden übersprungen. `SPEC-EXTRACT-001` neuer Absatz *Build-Kanten*: Vorbereitung mit der Lexik des Dialekts `kotlin`, jeder `dependencies`-Block auf jeder Tiefe außer in `buildscript`, Anweisungen auf seiner obersten Ebene; Projektkanten (`project(P)` mit `path`/Konfiguration, einmal gehüllt in `testFixtures`/`platform`/`enforcedPlatform`), Eigenbezug `project()`, Koordinaten (`"G:A[:…]"`, `group=…,name=…`, `kotlin("m")`); Vorlage = jedes `$`; Modulverzeichnis in drei Stufen (`modules`, Konvention in der Modul-Menge, eindeutiger letzter Pfadteil); fünf Formen von Build-Fundstellen in fester Vorrang-Folge. `SPEC-RULE-001`: Build-Kanten wie Importe der Build-Datei, schichtlose Build-Datei wie schichtlose Quelldatei, Zielschicht über `<modulverzeichnis>/build.gradle.kts`, Koordinaten nur über `tech`. `SPEC-CLI-001`: eigener **Build-Hinweis** nach der Grenz-Diagnose mit Abhilfe-Zeile zur Plugin-Grenze; die Abdeckungs-Diagnose zählt gelesene Build-Dateien. `ignore_configurations` vergleicht Namen oder Muster (`*`, `?`) mit der **wirksamen** Konfiguration, im Kotlin-Multiplatform-Quellsatz mit dessen Präfix (`commonTestImplementation`). |
| 0.41.0 | 2026-11-06 | `SPEC-CONF-001`/`SPEC-CLI-001`: **Port-Scope-Meldung je Schicht quittieren** ([AC-FA-CONF-002](lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)) — neuer Schlüssel `acknowledge: {port-scope: <Begründung>}` am Schicht-Objekt (nur effektive Rolle `port`; Konfigurationsfehler sind Exit 2) und die Zeilenformen der Meldung: eine Zeile je quittierter Schicht, eine eigene Zeile für eine überflüssige Quittierung. Befunde, Exit-Code und Scope-Ableitung unverändert; keine Übergangsform für ältere Versionen. [ADR-0045](../docs/plan/adr/0045-port-scope-meldung-quittieren.md), slice-230. |
| 0.40.0 | 2026-11-05 | `SPEC-CLI-001` (Port-Scope-Diagnose): jede Zeile trägt ihre **Ursache** — `direction` (das letzte Segment des Globs ist eine Richtung, und die Richtung der Schicht fehlt oder passt nicht dazu) oder `App-Glob ist groeber als der Scope` (der Scope liegt unterhalb des App-Präfixes, oder das letzte Segment ist keine Richtung) — und die Abhilfe-Zeile folgt der Ursache; eine gesetzte, passende Richtung beseitigt die zweite nicht. Kriterium (Defekt, nicht Ursache), Sortierung, Kürzung und Exit-Code unverändert; ein Quittieren der Meldung ist ausdrücklich nicht zugesagt. |
| 0.39.0 | 2026-10-07 | `SPEC-DIST-001`: **Multi-Arch** — Plattformen `linux/amd64` und `linux/arm64` per Cross-Compile, der Pin ist der **Index-Digest**, getestet je Plattform nativ gegen den hochgeladenen Digest samt Ausgabe-Vergleich beider Plattformen und erst danach getaggt (ein Neubau ist nicht als reproduzierbar zugesagt); der Spiegel kopiert den Index unverändert, Gleichheit = Index-Digest und Plattform-Menge. Präzisiert die Lastenheft-Fassung 0.30.0 von [AC-FA-DIST-001](lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk) und [AC-FA-DIST-002](lastenheft.md#ac-fa-dist-002). |
| 0.38.0 | 2026-10-07 | `SPEC-EXTRACT-001` (`json`): die Datei muss **gültiges JSON** nach RFC 8259 sein (Wert-Grammatik, Zahlen, Literale, Escape-Folgen, UTF-8); jede Abweichung ist ein Fehler — die bisher aufgezählten Fälle sind Beispiele dieser Regel. Vorher wurden etwa `tru`, `01`, `"\x"` und ein fehlendes Komma angenommen. |
| 0.37.0 | 2026-10-07 | `SPEC-EXTRACT-001` (`gomod`): die Fehlerliste nennt ausdrücklich ein `(`, `)` oder `()` als Token an jeder anderen als den beschriebenen Stellen und einen leeren Block ohne Kopf — beides war über die Generalklausel schon fail-closed. |
| 0.36.0 | 2026-10-07 | `SPEC-CONF-001`/`SPEC-EXTRACT-001`/`SPEC-RULE-001` (`shapes`): zwei benannte Dialekte — **`gomod`** (Lexik nach der Go-Modulreferenz: nur `LF` signifikant, `//` nur am Token-Anfang; fail-closed bei `/*`, `;`, verklebtem `=>`, Klammer im Token, Zeilenende in Zeichenkette; Anweisung = Zeile, ein Block `Kopf ( … )` ist eine Anweisung mit `;`-getrennten Einträgen, `()` leerer Block) und **`json`** (Lexik nach RFC 8259, keine Kommentare, Leerraum entfällt, Leerraum zwischen Zahl-/Literal-Zeichen ist ein Fehler; Anweisung = Mitglied des Wurzel-Objekts). `literal`-Einträge in Quellform (`json`-Mitglied wird in `{ }` eingeschlossen). Die Meldung jedes `shape-*`-Befunds ist einzeilig und umkehrbar (`\\`, `\n`, `\r`); verglichen wird unverändert. `shape-unused` nennt die Art des Eintrags als Präfix (`literal: `/`regex: `) statt des Zusatzes ` (regex)`. JSON: Leerraum zwischen zwei Nicht-Strukturzeichen-Tokens ist ein Fehler; `()` nur als leerer Block am Ende einer Zeile auf oberster Ebene. |
| 0.35.0 | 2026-10-06 | `SPEC-CONF-001`/`SPEC-RULE-001` (`shapes`, Modi `exact` und `unused`): ein `files`-Glob mit Symlink im literalen Präfix ist Exit 2 (die Suche folgte ihm sonst aus der Scan-Wurzel hinaus); die `expect`-Datei muss eine reguläre Datei sein, kein Bestandteil ihres Pfads darf ein Symlink sein (kein Verfolgen aus der Scan-Wurzel), und sie darf nicht dieselbe Datei sein wie eine von den `files` ihres Eintrags getroffene (lexikalisch normalisiert oder als Hardlink) — beides Exit 2, sonst bliebe der Eintrag still grün. `shape-differs` meldet genau einen Befund je Eintrag **und** Datei. Die `shape-unused`-Meldung ist einzeilig festgelegt (Zeilenenden als `\n`, Zusatz ` (regex)`). |
| 0.34.0 | 2026-10-06 | `SPEC-EXTRACT-001`: die Kotlin-Lexik kennt die **Vorlage mit Backtick-Bezeichner** in Zeichenketten (`n` Zeichen `$` vor einem Backtick) — ein `"` im Bezeichner beendet die Zeichenkette nicht; vorher schloss sie zu früh, und ein späteres `/*` verschluckte Code. Zeichen-Literal: ein Zeilenende vor dem schließenden `'` ist auch direkt nach einem Backslash ein Fehler. `SPEC-CONF-001`/`SPEC-RULE-001`: ein führendes `./` in `files` wird entfernt; byte-gleiche `shape-*`-Befundzeilen werden generell einmal ausgegeben. |
| 0.33.0 | 2026-10-06 | `SPEC-CONF-001`/`SPEC-EXTRACT-001`/`SPEC-RULE-001`: neuer Optionalblock **`shapes`** (Sollform je Datei) — Einträge `{files, dialect, mode}` mit `allow` (String oder `{pattern, match: literal\|regex}`) und optionalem `unused: fail` bei `allow-statements` bzw. `expect` bei `exact`; fail-closed beim Laden und beim Scan (Glob ohne Treffer, Widerspruch zu `exclude`, fehlende `expect`-Datei, nicht zerlegbare Datei → Exit 2). Eigene Vorbereitung für den Dialekt `kotlin`: Lexik (UTF-8, BOM, `LF`/`CRLF`/`CR`; verschachtelte Block-Kommentare, Roh-Zeichenketten, Dollar-Präfix `$$"…"`, `${…}`-Vorlagen über die Klammer-Tiefe mit vorwärts gezählter `$`-Folge (maskiertes `\$` ist Inhalt), Zeichen-Literale, Backtick-Bezeichner), Normalisierung (Kommentare weg, Zeichenketten byte-genau, Leerraum nur zwischen zwei Wort- oder zwei Operatorzeichen erhalten) und Zerlegung in Anweisungen auf oberster Ebene über eine Fortsetzungsregel; Grenzen innerhalb eines Blocks werden zu `;`. `literal`-Einträge werden wie die Datei normalisiert, `regex`-Einträge müssen für sich kompilieren und werden voll verankert (benannte Grenze: `.*` überspannt auch Code); `files` und `expect` bleiben in der Scan-Wurzel. Drei Befunde außerhalb der Erst-Treffer-Kette: `shape-unlisted` (Menge), `shape-differs` (erste Abweichung), `shape-unused` (Opt-in, verortet in der `.a-check.yml`). Folgt [`AC-FA-RULE-012`](lastenheft.md#ac-fa-rule-012)/[`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.28.0. |
| 0.32.0 | 2026-09-19 | `SPEC-RULE-001`: **`portScope` überspringt ein abschließendes Richtungssegment** — die Ableitung nahm das längste `port`-Glob-Literalpräfix **minus seinem letzten Segment** („Port-Ordner-Marker, typisch `ports`"). Endet der Glob auf dem **Richtungssegment** (`…/ports/outbound/**`), war der Marker das Richtungssegment selbst: Der Scope fiel auf `…/ports`, `appTreeContains` wurde false, und `port-locality` **schwieg** — kein Befund, Exit 0, bei einem echten Verstoß. Damit schaltete genau die Konfiguration, die `direction` an einer Port-Schicht deklariert und so `port-direction-mismatch` scharf macht, die **andere** kategorische Regel still; gemessen an einem Konsumenten, der den Umbau nach `ports/inbound|outbound` vollzogen hatte. Die Ableitung zieht jetzt zusätzlich das Richtungssegment ab, wenn es dem an **dieser** Schicht deklarierten `direction`-Wert entspricht — der Ordner-Name wird nicht geraten. **Ergänzend** eine weitere Advisory-Diagnose ([SPEC-CLI-001](#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)) für die Restfälle, in denen die Ableitung den Port-Baum weiterhin nicht erreicht. Kein Lastenheft-Bump: [AC-FA-RULE-010](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality) ist unverändert, nur seine Ableitung war unterbestimmt ([ADR-0040](../docs/plan/adr/0040-portscope-richtungssegment.md)). slice-194. |
| 0.31.0 | 2026-08-15 | `SPEC-EXTRACT-001`: **der Kommentar-Strip überspringt Zeichenketten-Literale** — ein `/*` oder `//` in einem String öffnete bisher einen Phantom-Kommentar bis zum nächsten `*/`, wodurch Importe, `forbidden_constructs`, `constructs` und Deklarationen dahinter **still** verschwanden (sieben C-Syntax-Backends; Python war gegen genau das ausgenommen). Der Scanner kennt jetzt die Begrenzer `"`, `'` und Backtick, mit Backslash-Escape (nicht bei Backtick) und Zeilen-Ende für `"`/`'`. **Leitplanke:** im Zweifel weniger verschlucken — ein stehengebliebener Kommentar ist ein sichtbares Falsch-Positiv, eine verschluckte Zeile ein stilles Falsch-Negativ. Ausgewiesene Grenzen: unbalanciertes Apostroph (Rust-Lifetime) wirkt auf die **nicht** zeilen-verankerten Muster seiner Zeile; Raw-String-Formen (`R"(…)"`, `r#"…"#`, Text-Blöcke) bleiben unerkannt. **Verhaltensänderung:** bei Konsumenten können zuvor verschluckte Verstöße sichtbar werden ([ADR-0034](../docs/plan/adr/0034-stripcomments-string-literale.md)). slice-090. |
| 0.30.0 | 2026-08-09 | `SPEC-CONF-001`: **`forbidden_constructs` fail-closed beim Laden** — der Block wurde bisher ungeprüft durchgereicht und hatte **vier** stille Ausgänge, die alle mit Exit 0 endeten: unbekannte Schicht (Tippfehler), Schicht ohne Rolle `port`, leeres Muster, leere Musterliste. Alle vier sind jetzt **Exit 2**; Schicht-Schlüssel sortiert geprüft ([SPEC-DET-001](#spec-det-001--determinismus-vertrag)). Schließt dieselbe falsch-grüne Klasse, die `constructs`/`tech`/`languages` längst fail-closed behandeln ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); die Bindung an `role: port` bleibt, weil sie [AC-FA-RULE-004](lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) („Port-Disziplin") **einlöst** — eine Ausweitung wäre eine Lastenheft-Änderung. Der Fehlertext nennt `constructs` als Gegenstück, nicht als Ersatz; die Schicht-Blacklist außerhalb `port` bleibt eine ausgewiesene Angebots-Lücke. Kein Lastenheft-Bump ([ADR-0033](../docs/plan/adr/0033-forbidden-constructs-fail-closed.md)). slice-086. |
| 0.29.0 | 2026-08-09 | `SPEC-CLI-001`: **Auflösungs-Diagnose** (advisory, nach der Grenz-Diagnose) — löst im **gesamten Scan** kein extrahiertes Symbol auf eine Schicht auf, obwohl Symbole extrahiert wurden, nennt der Scan je Schicht mit Symbolen `Schicht <name>: N Datei(en), 0 von M Import-Symbolen lösen auf eine Schicht auf`. Deckt die gefährlichste Konfiguration ab: alle Dateien in Schichten, alle Symbole extrahiert, jedes Ziel per fail-open extern — **vollständig grün, vollständig blind**. Auslösung **repo-weit, nicht je Schicht**: eine einzelne Schicht ohne auflösende Symbole ist legitim (abhängigkeitsfreier Kern) und von kaputter Auflösung nicht unterscheidbar; daraus folgt ausdrücklich, dass der **Teil**ausfall still bleibt. Schichten ohne Symbole werden nicht genannt, `composition_root` zählt nicht, stabil nach Schichtnamen sortiert, **Exit-Code unberührt**, Meldung auch bei null Befunden. Kein Lastenheft-Bump ([ADR-0032](../docs/plan/adr/0032-aufloesungs-diagnose-repoweit.md)). slice-085. |
| 0.28.0 | 2026-08-09 | `SPEC-CLI-001`: **Grenz-Diagnose** (advisory, nach der Abdeckungs-Diagnose) — ein Scan weist als `pfad:zeile: form` die Import-Zeilen aus, deren **Schreibweise** per Konstruktion zu keiner beurteilbaren Kante führt: (1) **nicht extrahiert** (relativer Python-Import, zweite Direktive auf derselben Zeile) und (2) **extrahiert, aber strukturell unauflösbar** (`./`/`../`-Präfix unter einem Modus ≠ `relative`; unter `relative` still). Ein Symbol, das nur im konkreten Baum kein Ziel findet, wird **nicht** gemeldet — von repo-externem Code nicht unterscheidbar. **Exit-Code unberührt**, Meldung auch bei null Befunden, stabil nach (Pfad, Zeile) sortiert, ab zehn Zeilen gekürzt **mit Restzahl**; ein Baum ohne solche Zeilen bleibt still. Löst die Doku-Zusage von [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) am geprüften Baum ein, ohne eine Grenze zu verschieben; kein Lastenheft-Bump ([ADR-0031](../docs/plan/adr/0031-heuristik-grenzen-diagnose.md)). slice-081. |
| 0.27.0 | 2026-08-09 | `SPEC-DIST-001`: `A_CHECK_IMAGE` trägt im **erzeugten** Fragment einen **Platzhalter** statt eines Digests ([ADR-0030](../docs/plan/adr/0030-kein-digest-im-generierten-fragment.md)) — das Binary kann den Digest seines eigenen Image nicht kennen, der eingebackene Wert nannte immer den Vorgänger. Die committete `a-check.mk` trägt weiterhin den echten Digest. Zusätzlich als Fragment-Bestandteil ausgewiesen: `DOCKER ?= docker` + `$(DOCKER)`-Aufruf (slice-082). Folgt [`AC-QA-03`](lastenheft.md#ac-qa-03--reproduzierbarkeit) 0.23.0. slice-083. |
| 0.20.0 | 2026-07-09 | `SPEC-DIST-001`: das `--print-mk`-Fragment liefert zusätzlich ein `a-check-graph`-Target, das `--print-graph` ([`SPEC-CLI-002`](#spec-cli-002--graph-renderer-vertrag)) über dasselbe digest-gepinnte `A_CHECK_IMAGE` + netzlosen read-only-Mount ausführt (Mermaid→stdout, kein Scan); kein zweiter Digest. Folgt [`AC-FA-DIST-001`](lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk) 0.20.0. |
| 0.26.0 | 2026-07-25 | `SPEC-CLI-001`: **Abdeckungs-Diagnose** (advisory) — ein Scan nennt auf stderr nach der Zusammenfassung die gescannten Dateien, die in **keinem** `layers`-Glob liegen; der **Exit-Code bleibt unberührt**. `composition_root`-Dateien zählen nicht, `exclude`-Dateien sind nie im Scan; gezählt wird nur die **Quell**-Seite (ein Import-Ziel ohne Schicht ist von repo-externem Code nicht unterscheidbar). Pfade stabil sortiert, ab zehn Dateien gekürzt **mit ausgewiesener Restzahl**; vollständige Abdeckung erzeugt keine Ausgabe. Macht die bewusste fail-open-Grenze aus [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) sichtbar, ohne sie zu verschieben; kein Lastenheft-Bump ([ADR-0029](../docs/plan/adr/0029-abdeckungs-diagnose-advisory.md)). |
| 0.25.0 | 2026-07-25 | `SPEC-RULE-001`: **Rückzug bei unauflösbarem Ziel-Glob** — ein Glob mit Wildcard in der Mitte (`…/application/**/ports/**`) kann als Import-**Ziel** nie matchen; der Kandidat fällt jetzt **nicht mehr** auf das umschließende Glob zurück, sondern gilt als **extern** (fail-open). Der Rückfall erzeugte einen **Fehlbefund** (`wrong-direction` auf eine deklarierte `adapter → ports`-Kante), dessen naheliegende Reparatur ein dauerhaftes Falsch-Negativ nach sich zieht. Rückzug eng gefasst: literaler **Kopf** *und* **Tail-Marker** des anderen Globs müssen im Kandidaten vorkommen, und der Kopf muss mindestens so spezifisch sein wie der gewählte Präfix; ohne Tail-Marker kein Rückzug. Quell-Seite (Datei→Schicht) unberührt; reihenfolge-unabhängig ([AC-QA-01](lastenheft.md#ac-qa-01--determinismus)), kein Lastenheft-Bump ([ADR-0028](../docs/plan/adr/0028-ziel-glob-schattenwurf.md)). |
| 0.24.0 | 2026-07-25 | `SPEC-CONF-001`/`SPEC-EXTRACT-001`/`SPEC-RULE-001`: neuer Optionalblock **`constructs`** — Roh-Text-Muster mit erlaubter **Zone** (`adapter` als Pfad/Pfad-Liste, `match: substring\|regex`, `composition_root: allow\|forbid`; Schlüssel/Defaults/fail-closed-Fälle deckungsgleich mit `tech`, zusätzlich leeres `pattern` auch bei `substring` → Exit 2) und die Regel **`construct-leak`**: jedes Vorkommen außerhalb aller Zonen ist ein Befund. Auswertung **datei**- statt import-bezogen (außerhalb der Erst-Treffer-Kette) und **scan-weit** inkl. Dateien in keinem `layers`-Glob; gematcht wird die **vorbereitete** (kommentar-bereinigte) Quelle — ausgewiesene Divergenz zur `grep`-Referenz ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); Treffer tragen den **Eintrags-Index**, nicht den Mustertext. `SPEC-DET-001`: Befund-Totalordnung um **`meldung`** als letzten Schlüssel erweitert (dieselbe Datei/Zeile/Regel kann mehrfach auftreten). `SPEC-CLI-002`: Legende nennt `construct-leak` als Nicht-Kanten-Semantik. Folgt [`AC-FA-RULE-011`](lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)/[`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.22.0 ([ADR-0027](../docs/plan/adr/0027-constructs-roh-text-monopol.md)). |
| 0.23.0 | 2026-07-24 | `SPEC-CLI-002`: die Graph-Legende nennt jetzt **alle fünf** kategorischen Regeln — `lateral-slice` und `port-locality` ([AC-FA-RULE-009](lastenheft.md#ac-fa-rule-009--slice-isolation-regel-lateral-slice)/[AC-FA-RULE-010](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality), 0.22.0) ergänzen `core-impurity`/`lateral-adapter`/`port-direction-mismatch`; reine Legenden-Notiz, keine gezeichnete Kante ([AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Nachzug zu [`AC-FA-CLI-002`](lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe). |
| 0.22.0 | 2026-07-24 | `SPEC-RULE-001`: zwei neue kategorische Regeln über das Rollenmodell — **`lateral-slice`** (`app`-Datei importiert `app`-Ziel anderer Slice-Identität; `sliceOf` = längstes `app`-Glob-Literalpräfix; opt-in über per-Slice-Globs) und **`port-locality`** (`app`-Datei importiert `port` außerhalb dessen `portScope` = längstes `port`-Glob-Literalpräfix minus letztem Segment; nur `app`-Importeure). Erst-Treffer-Kette um beide erweitert (`port-locality` vor `wrong-direction`). Voraussetzung: als Import-Ziel auflösbare `app`/`port`-Globs (sauberes literales Präfix; `**/…/**`/`*.go` lösen nicht auf — [AC-QA-02](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)-Grenze). Folgt [`AC-FA-RULE-009`](lastenheft.md#ac-fa-rule-009--slice-isolation-regel-lateral-slice)/[`AC-FA-RULE-010`](lastenheft.md#ac-fa-rule-010--port-lokalität-regel-port-locality) 0.21.0 ([ADR-0026](../docs/plan/adr/0026-hexslice-vertical-slice-regeln.md)). |
| 0.21.0 | 2026-07-23 | `SPEC-EXTRACT-001`/`SPEC-CONF-001`: **`exclude` beschneidet den Verzeichnis-Walk** (Prune), nicht nur die Datei-Extraktion — ein Verzeichnis wird nicht betreten, wenn ein **rekursives Teilbaum-Muster** (`**` oder `<präfix>/**`) seinen ganzen Teilbaum deckt (`.security/**`, `**/node_modules/**`, `dist/**`); nicht-teilbaum-deckende Muster (`<dir>/*`, `<dir>/`, Datei-Globs) prunen **nicht** (sonst False-Green), der Prune ist so beweisbar output-äquivalent zum Datei-Ausschluss; Scan-Wurzel nie geprunet. Prune **vor** dem Lesen des Verzeichnisinhalts ⇒ ein unlesbarer/sehr großer ausgeschlossener Teilbaum bricht den Scan nicht mehr ab; ein **nicht** ausgeschlossener unlesbarer Ordner bleibt fail-closed ([`AC-QA-02`](lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Realisiert die Verzeichnis-Absicht von [ADR-0018](../docs/plan/adr/0018-exclude-scan-scope.md) ([ADR-0025](../docs/plan/adr/0025-exclude-verzeichnis-prune.md)). Folgt [`AC-FA-CONF-001`](lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) 0.20.0 (kein Lastenheft-Bump — Schärfung des Wie). |
