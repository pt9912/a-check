# ADR-0046 — Kanten aus `build.gradle.kts`: Projektkanten und Koordinaten im `dependencies`-Block, beurteilt wie Importe, auf der Lexik von `shapes`

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002),
  [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [AC-FA-RULE-012](../../../spec/lastenheft.md#ac-fa-rule-012) (die Lexik, auf der aufgesetzt wird),
  [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze),
  [ADR-0041](0041-shapes-sollform-je-datei.md) (Dialekt `kotlin`),
  [ADR-0018](0018-exclude-scan-scope.md) (`exclude`), [ADR-0029](0029-abdeckungs-diagnose-advisory.md)
  (Abdeckungs-Diagnose), [ADR-0031](0031-heuristik-grenzen-diagnose.md) und
  [ADR-0035](0035-grenz-diagnose-gegen-globs.md) (Grenz-Diagnose der Importe — unberührt, siehe
  Punkt 6), [ADR-0013](0013-layerof-laengster-praefix.md) (Schicht-Zuordnung eines Pfads)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (Block `build_edges`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (Lesen der Build-Datei, Modulauflösung), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Beurteilung einer Build-Kante), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)
  (Build-Hinweis, Abdeckung).

## Kontext

GitHub-Issue #15: In einem Gradle-Mehrmodulprojekt steht eine verbotene Kante zuerst in
`build.gradle.kts`, oft ohne Import. `shapes` ([ADR-0041](0041-shapes-sollform-je-datei.md)) kann
die Datei gegen eine Positivliste halten, meldet aber den ganzen `dependencies`-Block und kennt keine
Schichten; `edges` und `tech` gelten dafür nicht. #25 stuft #15 als wichtigstes Issue ein.

**Gemessen an drei lokalen Kotlin-Konsumenten** (d-migrate 50, belief-agent 24, open-iam 47
`build.gradle.kts`; 2026-12-01, `grep` über alle Build-Dateien außerhalb von `build/`, im Review mit
einem zweiten Zähler bestätigt):

- Projektkanten stehen fast ausschließlich als `<konfiguration>(project("<pfad>"))` — 304 Fundstellen
  in d-migrate über acht Konfigurationen (`testImplementation` 145, `implementation` 64, `kover` 38,
  `api` 31, `testRuntimeOnly` 15, `testFixturesApi` 5, `runtimeOnly` 5, `testFixturesImplementation`
  1), 63 in belief-agent, 70 in open-iam. Eingehüllt kommt nur `testFixtures(project(…))` vor (35 in
  d-migrate). Typesafe-Accessoren `projects.…` kommen **nicht** vor. Kotlin-Multiplatform schreibt
  `commonMain.dependencies { … }` (23 in belief-agent).
- Die 38 `kover(project(…))` stehen in der **Wurzel**-Build-Datei von d-migrate, die nur aggregiert
  und in keiner Schicht liegt.
- Koordinaten stehen als `"<gruppe>:<artefakt>:<version>"`, die Version oft als Vorlage
  (`${rootProject.properties[…]}`); ein Versionskatalog `libs.…` steht in open-iam in der
  `build-logic` und in **einem** Modul (`runtimeOnly(libs.postgresql)`).
- **Die Modulverzeichnisse folgen nicht überall der Konvention.** d-migrate und belief-agent folgen
  `include("hexagon:core")` → `hexagon/core`. open-iam nicht: seine Module heißen flach
  (`:blf-api`) und liegen per `projectDir = file("$directory/$name")` in einer Schleife der
  `settings.gradle.kts` unter `blf/ports/blf-api` — ein Text-Leser kann die Schleife nicht auswerten.
  Gemessen: die **letzten Pfadteile** der Modulverzeichnisse sind in allen drei Bäumen eindeutig
  (open-iam 46 Verzeichnisse, d-migrate und belief-agent ebenso), und jede der 70 Projektkanten von
  open-iam findet über ihren letzten Pfadteil genau ein Verzeichnis.
- **Nicht jede Build-Datei liegt in einer Schicht.** d-migrate: die Wurzel und 17 Module unter
  `test/` (per `exclude` ausgenommen); open-iam: die Wurzel, `referenzanwendung` (in
  `composition_root`), zwei BOM-Module ohne `dependencies`-Block, die per `exclude` ausgenommene
  `build-logic` und ein Fixture unter dem ausgenommenen `tools/`.

Gelesen gegen den Code: Der Dialekt `kotlin` von `shapes` lext Zeichenketten, Roh-Zeichenketten,
Vorlagen `${…}`, verschachtelte Kommentare und Backtick-Bezeichner und zerlegt mit Klammer-Stapel
(`internal/adapter/driven/extract/kotlin_shape.go`); eine Vorlage der Kurzform `$name` bleibt dort
Inhalt der Zeichenkette. Importe erreichen die Regeln als `core.FileImports`; die Regeln laufen in
`ruleFor` in fester Erst-Treffer-Reihenfolge, eine schichtlose Quelldatei wird beurteilt
(`wrong-direction` mit Quelle `(ohne Schicht)`, `tech-leak`) und erscheint im Abdeckungs-Hinweis,
`composition_root` nimmt eine Datei vor allen Schicht-Regeln aus (`internal/hexagon/core/rules.go`).
Die Grenz-Diagnose der Importe (`writeLimitNotice` in `internal/cli/cli.go`) hat eine feste Kopfzeile
über *Import-Zeilen* und eine eigene Abhilfe-Zeile; [ADR-0035](0035-grenz-diagnose-gegen-globs.md)
hält sie baumfrei.

## Entscheidung

1. **Ein Block, ein Dialekt.**

   ```yaml
   build_edges:
     dialect: gradle-kotlin              # Pflicht, geschlossene Menge
     files: ["**/build.gradle.kts"]      # Pflicht, Globs relativ zur Scan-Wurzel
     modules:                            # optional: Projektpfad → Verzeichnis, wo die Auflösung (Punkt 4) nicht trägt
       ":app": "application"
     ignore_configurations: [kover]      # optional: Konfigurationen, deren Kanten nicht zählen
   ```

   Ein Objekt, keine Liste: es gibt einen Dialekt. `files` folgt der Glob-Semantik von `layers`;
   kein Glob und kein `modules`-Verzeichnis darf aus der Scan-Wurzel hinauszeigen, ein Glob ohne
   Treffer ist Exit 2, kein Symlink im literalen Präfix wird verfolgt. **Eine Datei, die `exclude`
   ausnimmt, wird übersprungen** — anders als bei `shapes`, das eine Datei benennt: `files` ist hier
   eine Menge (`**/build.gradle.kts`), und `exclude` ist die deklarierte Grenze des Scans
   ([ADR-0018](0018-exclude-scan-scope.md)); ein Exit 2 bräche den ersten Lauf an zwei der drei
   gemessenen Konsumenten. Die Build-Dateien brauchen keine Sprache aus `languages`.

2. **Lesen auf der Lexik von `shapes`.** Vorbereitet wird mit Lexik, Normalisierung und
   Klammer-Stapel des Dialekts `kotlin` ([ADR-0041](0041-shapes-sollform-je-datei.md)); was sich dort
   nicht zerlegen lässt, ist Exit 2. Gesucht wird **jeder** Block `dependencies { … }` auf jeder
   Tiefe (auch `commonMain.dependencies { … }`), **außer** innerhalb eines Blocks `buildscript { … }`
   (Klassenpfad des Build-Skripts), `subprojects { … }` oder `allprojects { … }` (Abhängigkeiten
   **anderer** Projekte, die die Wurzel nur einträgt — der Datei der Wurzel zugerechnet, wären sie
   falsch verortet). Gelesen werden die
   **Anweisungen auf seiner obersten Ebene**; ihre Zeile ist die ihres ersten Codezeichens. Ein
   `dependencies`-Block, der selbst Anweisung eines gelesenen ist, ist ein eigener Block, keine
   Fundstelle.

3. **Erkannte Formen.** Eine Anweisung `<konfiguration>(<ziel>)`, optional gefolgt von einem Block
   `{ … }`, mit `<konfiguration>` als Bezeichner. `<ziel>` wird zuerst **einmal** aus `testFixtures(…)`,
   `platform(…)` oder `enforcedPlatform(…)` gelöst, dann eingeordnet:

   | Form | Beispiel | Ergebnis |
   |---|---|---|
   | Projektkante | `project(":a:b")`, `project(path = ":a:b")`, `project(":a:b", "conf")`, `project(path = ":a:b", configuration = "conf")` | Kante auf das Modul `:a:b` |
   | Eigenbezug | `project()` | keine Kante, keine Fundstelle |
   | Koordinate | `"org.postgresql:postgresql:42.7.4"`, `"g:a"` | Symbol `g:a` — Version und alles danach entfallen |
   | benannte Koordinate | `group = "g", name = "a", version = "1"` | Symbol `g:a` |
   | Kotlin-Kurzform | `kotlin("test")`, `kotlin("test", "2.1.0")` | Symbol `org.jetbrains.kotlin:kotlin-test` |

   Eine **einfache Zeichenkette** ist ein Literal `"…"` ohne Dollar-Präfix und ohne Roh-Form; eine
   **Vorlage** ist jedes `$` in ihr (`${…}` wie `$name`). Projektpfad, Gruppe und Artefakt müssen
   einfache Zeichenketten ohne `$`, ohne `\` und ohne Leerraum sein; der Projektpfad beginnt mit `:`
   und ist mehr als `:`. Eine Anweisung mit einer Konfiguration aus `ignore_configurations` entfällt
   samt ihren Fundstellen.

4. **Modulverzeichnis — drei Stufen, die erste trifft.** Die **Modul-Menge** sind die Verzeichnisse
   aller Dateien, die `files` trifft, **vor** `exclude` (ein Ziel unter `test/` bleibt auflösbar, auch
   wenn seine Build-Datei nicht gelesen wird). Für eine Projektkante auf `:a:b`: (1) `modules[":a:b"]`;
   (2) `a/b`, wenn es in der Modul-Menge liegt; (3) das **eine** Verzeichnis der Modul-Menge, dessen
   letzter Pfadteil `b` ist. Trifft keine Stufe oder ist Stufe 3 mehrdeutig, bleibt die Kante **ohne
   Ziel** und wird im Build-Hinweis ausgewiesen (Punkt 6). Stufe 3 deckt den gemessenen Fall
   open-iam ohne Konfiguration; sie ist eine Heuristik über die Datei-Menge, keine Gradle-Auswertung.

5. **Beurteilt wie ein Import der Build-Datei.** Quellschicht ist die Schicht der Build-Datei,
   Zielschicht die Schicht, der `<modulverzeichnis>/build.gradle.kts` zugeordnet würde — beide über
   **dieselbe** Zuordnung wie eine gescannte Quelldatei (Glob-Treffer, längster literaler Präfix,
   [ADR-0013](0013-layerof-laengster-praefix.md)); dieser Pfad ist auch der Kandidat für
   `lateral-adapter`, `lateral-slice` und `port-locality`. Es gelten **dieselben Regeln in derselben
   Erst-Treffer-Reihenfolge** wie für einen Import, `composition_root` eingeschlossen, und
   **dieselbe Behandlung einer schichtlosen Datei**: eine Build-Datei in keiner Schicht wird
   beurteilt wie eine schichtlose Quelldatei (`wrong-direction` mit `(ohne Schicht)`, `tech-leak`)
   und erscheint im Abdeckungs-Hinweis ([ADR-0029](0029-abdeckungs-diagnose-advisory.md)). Der
   vorgesehene Ort der Wurzel-Build-Datei ist `composition_root` — sie verdrahtet. Das Symbol einer
   Projektkante ist `project(":a:b")`, das einer Koordinate `g:a`; eine Koordinate löst auf keine
   Schicht auf und meldet nur über `tech`. `markers.ignore_symbols` und die Teilstring-Muster von
   `tech` greifen auf diese Symbole wie auf Import-Symbole. Byte-gleiche Befundzeilen stehen einmal.
   Die Meldungen sind die der Import-Regeln — `wrong-direction` nennt beide Schichten,
   `core-impurity` das Symbol. Eine Kante auf ein **vorhandenes** Modul ohne Schicht bleibt still wie
   ein Import auf ein schichtloses Ziel — die Quell-Seite dieses Moduls zeigt der Abdeckungs-Hinweis;
   eine Kante **ohne** auffindbares Modul ist dagegen ein Fehler der Zuordnung, den nur der
   Build-Hinweis sichtbar macht.

6. **Ein eigener Build-Hinweis, nicht die Grenz-Diagnose der Importe.** Was gelesen, aber nicht als
   Kante beurteilt werden kann, steht in einem **eigenen** Hinweis-Block auf stderr, nach der
   Grenz-Diagnose, advisory, Exit-Code unberührt, sortiert nach (Pfad, Zeile, Form), byte-gleiche Zeilen
   einmal, gedeckelt wie die anderen Hinweise; er steht nach der Grenz-Diagnose und vor der
   Auflösungs-Diagnose:

   ```text
   Hinweis: 2 Build-Abhängigkeit(en) bleiben unbeurteilt:
     domain/build.gradle.kts:7: Versionskatalog (libs.…)
     app/build.gradle.kts:12: Projektkante ohne Modulverzeichnis (:legacy)
     Abhilfe: modules ergänzen, Form ändern oder die Grenze bewusst hinnehmen — was ein Plugin oder ein Konventions-Plugin als Abhängigkeit einträgt, sieht a-check nicht.
   ```

   Formen, in dieser Vorrang-Folge (je Anweisung höchstens eine): `Versionskatalog (libs.…)` ·
   `Projekt-Accessor (projects.…)` · `Vorlage im Projektpfad oder in der Koordinate` ·
   `nicht erkannte Form` (jede andere Anweisung, auch `files(…)`, `constraints { … }`, ein `if`) ·
   `Projektkante ohne Modulverzeichnis (<pfad>)`. Eine Build-Datei unter `composition_root` liefert
   keine Zeile. Der Block steht **getrennt**, weil die Grenz-Diagnose der Importe
   ([ADR-0035](0035-grenz-diagnose-gegen-globs.md)) baumfrei bleibt und ihre Kopfzeile über
   *Import-Zeilen* spricht; der Build-Hinweis liest die Modul-Menge, und das ist hier zulässig, weil
   eine Projektkante immer **intern** ist — ihr fehlendes Ziel ist kein Zeichen für repo-externen
   Code. Ohne `build_edges` entsteht er nie.

7. **Die Plugin-Grenze steht in der Abhilfe-Zeile, nicht in jedem Lauf.** #15 wünscht sie „im
   Hinweis"; sie steht dort, **wenn** der Build-Hinweis erscheint, und in Lastenheft, Spezifikation
   und Handbuch. Eine Zeile, die jeder Lauf wiederholt, liest niemand (dieselbe Erfahrung, aus der
   [AC-FA-CONF-002](../../../spec/lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)
   entstand).

8. **Was die Build-Kanten nicht berühren.** Die Auflösungs-Diagnose zählt weder Build-Dateien noch
   Build-Kanten; eine
   Build-Datei, die zugleich ein `languages`-Glob trifft (`**/*.kts`), wird **zusätzlich** als
   Quelldatei gescannt und erscheint im Abdeckungs-Hinweis höchstens einmal.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun, auf `shapes` verweisen | kein Aufwand | trifft den ganzen Block, kennt keine Schicht, die Erlaubnis muss je Modul als Regex wiederholt werden — genau die Klage aus #15 |
| B — Gradle auswerten (Tooling-API oder `gradle dependencies`) | vollständig, auch Plugins, Vererbung, `projectDir` | bricht die Hermetik ([AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): Netz, JVM, Build-Zeit im Image |
| C — Zeilen-Regex über den Rohtext (`project\("…"\)`) | wenige Zeilen Code | sieht Kommentare und Zeichenketten als Code, verliert umbrochene Aufrufe, kennt keinen `dependencies`-Block |
| **D — Lexik von `shapes`, Anweisungen im `dependencies`-Block, Kanten wie Importe, Modulauflösung über die Datei-Menge (gewählt)** | eine geprüfte Lexik statt einer zweiten; jede Regel, `edges`, `tech`, `composition_root` und die Behandlung schichtloser Dateien gelten unverändert; open-iam braucht keine `modules`-Einträge | ein Dialekt; Konfigurations-Vererbung und Plugins bleiben unsichtbar; Stufe 3 kann bei gleichnamigen Modulen nicht entscheiden (dann Hinweis) |

**Verworfen im Detail:** eine Liste von `build_edges`-Einträgen (kein Bedarf) · `settings.gradle.kts`
lesen (open-iam setzt `projectDir` in einer Schleife — ein Text-Leser kann sie nicht auswerten; die
Datei-Menge kann es) · Test-Konfigurationen per Default ausnehmen (eine Testabhängigkeit des Kerns auf
einen Adapter ist ein Verstoß, den ein Konsument sehen will; `ignore_configurations` nimmt sie aus) ·
eine schichtlose Build-Datei still überspringen (anders als eine schichtlose Quelldatei — die
Abweichung wäre unbegründet, und die Wurzel gehört sichtbar in `composition_root`) · eine von
`exclude` getroffene Datei als Exit 2 (siehe Punkt 1) · die Build-Fundstellen in die Grenz-Diagnose
der Importe mischen (ihre Kopfzeile und ihre Baumfreiheit gälten nicht mehr).

## Konsequenzen

- **Die Wurzel-Build-Datei meldet beim ersten Lauf**, solange sie weder in `composition_root` steht
  noch aus `files` genommen ist — bei d-migrate 28 `wrong-direction` aus den 38 `kover(project(…))`;
  die übrigen 10 zeigen auf schichtlose `test/`-Module und bleiben still (Delta-Review, nachgemessen).
  Das ist dieselbe Wirkung, die eine schichtlose Quelldatei mit Importen hat; das Handbuch zeigt die
  Wurzel in `composition_root` und `kover` in `ignore_configurations`. Daneben erscheinen beim ersten
  Lauf einige schichtlose Build-Dateien im Abdeckungs-Hinweis (je Baum eine bis drei) und wenige
  Zeilen im Build-Hinweis.
- **Testabhängigkeiten zählen.** d-migrate hat 145 `testImplementation(project(…))`; wer dort
  Test-Fixtures quer über Schichten zieht, sieht sie als Befunde, bis er `testImplementation` in
  `ignore_configurations` nennt.
- **Bestehende Teilstring-Muster greifen auf neue Symbole.** Ein `tech`-Muster `org.postgresql` trifft
  künftig auch die Koordinate `org.postgresql:postgresql`; ein `ignore_symbols`-Eintrag ebenso. Das
  ist gewollt (dieselbe Abhängigkeit, zweiter Weg), aber eine Wirkung auf bestehende Einträge, sobald
  `build_edges` eingeschaltet ist.
- **Die Regeln bleiben unverändert**; die Extraktion liefert eine zweite Sorte Kante, deren Ziel
  nicht über `resolution`, sondern über die Modul-Menge aufgelöst wird. Eine Zyklus-Regel (#21) sieht
  beide Sorten.
- **Benannte Grenzen:** eine Abhängigkeit, die ein Plugin, ein Konventions-Plugin (`buildSrc`,
  `build-logic`) oder ein `subprojects { … }`-Block der Wurzel einträgt, erscheint in keiner gelesenen
  Anweisung; ein Versionskatalog wird nicht gelesen; Stufe 3 der Modulauflösung verlässt sich auf
  eindeutige letzte Pfadteile.

## Fitness Function (falls maschinell prüfbar)

`make test` — je Zeile der Tabelle aus Punkt 3 ein Fall (Befund an Datei und Zeile), ein
verschachteltes `dependencies` und `commonMain.dependencies`, ein `buildscript`-Block ohne Kante, ein
Kommentar und eine Zeichenkette mit `project("…")` ohne Befund, `$name` und `${…}` als Vorlage, alle
drei Stufen der Modulauflösung samt Mehrdeutigkeit, eine schichtlose Build-Datei (Befund und
Abdeckungs-Hinweis), die Wurzel in `composition_root` ohne Zeile, eine per `exclude` ausgenommene
Datei übersprungen, jede Form des Build-Hinweises, jeder Exit-2-Fall aus Punkt 1, eine Konfiguration
ohne `build_edges` byte-gleich; je Zusage eine Mutations-Probe auf den Befund. Gegenprobe an Kopien
realer `build.gradle.kts` der drei gemessenen Konsumenten.

## Re-Evaluierungs-Trigger

- Ein Konsument meldet eine Build-Datei, deren Kanten in einer nicht erkannten Form stehen und die
  der Build-Hinweis bei ihm **mehrheitlich** füllt (Versionskatalog, Accessoren) — dann trägt der
  Dialekt den Bestand nicht mehr, und ein Lesen des Versionskatalogs ist neu zu entscheiden.
- Ein Konsument mit gleichnamigen Modulverzeichnissen, bei dem Stufe 3 regelmäßig mehrdeutig ist.
- Ein zweiter Build-Dialekt (Groovy-DSL, Maven) wird angefragt.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Angelegt mit `Status: Accepted` — **zu früh**, vor dem unabhängigen Review (Konventions-Auflösung, Grenz-Fundstellen in der Grenz-Diagnose, Exit 2 bei `exclude`) | slice-246, Commit `337b525` |
| 2026-12-01 | Inhaltlich überarbeitet nach dem Review, vor dem ersten Push — ein Verstoß gegen [`AGENTS.md`](../../../AGENTS.md) §3.5, im Delta-Review als N-1 benannt und angenommen: Modulauflösung über die Datei-Menge, schichtlose Build-Datei wie Quelldatei, `exclude` überspringt, eigener Build-Hinweis, `buildscript` und Eigenbezug, Vorlage = jedes `$` | Review-Report `2026-12-01-slice-246-build-kanten-anforderung`, Commit `08f0ea9` |
| 2026-12-01 | Zurück auf `Proposed` bis zum Schluss des Reviews; Delta-Befunde eingearbeitet (`subprojects`/`allprojects`, Zählung der Wurzel-Befunde, Ort und Sortierung des Build-Hinweises) | Review-Report `2026-12-01-slice-246-build-kanten-delta` |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-246 (Closure) |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes ADR-NNNN` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
