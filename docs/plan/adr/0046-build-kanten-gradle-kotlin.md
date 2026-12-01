# ADR-0046 — Kanten aus `build.gradle.kts`: Projektkanten und Koordinaten im `dependencies`-Block, beurteilt wie Importe, auf der Lexik von `shapes`

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002),
  [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [AC-FA-RULE-012](../../../spec/lastenheft.md#ac-fa-rule-012) (die Lexik, auf der aufgesetzt wird),
  [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze),
  [ADR-0041](0041-shapes-sollform-je-datei.md) (Dialekt `kotlin`),
  [ADR-0031](0031-heuristik-grenzen-diagnose.md) und [ADR-0035](0035-grenz-diagnose-gegen-globs.md)
  (Grenz-Diagnose), [ADR-0013](0013-layerof-laengster-praefix.md) (Schicht-Zuordnung eines Pfads)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (Block `build_edges`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (Lesen der Build-Datei), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Beurteilung einer Build-Kante), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)
  (neue Formen der Grenz-Diagnose).

## Kontext

GitHub-Issue #15: In einem Gradle-Mehrmodulprojekt steht eine verbotene Kante zuerst in
`build.gradle.kts`, oft ohne Import. `shapes` ([ADR-0041](0041-shapes-sollform-je-datei.md)) kann
die Datei gegen eine Positivliste halten, meldet aber den ganzen `dependencies`-Block und kennt keine
Schichten; `edges` und `tech` gelten dafür nicht. #25 stuft #15 als wichtigstes Issue ein.

**Gemessen an drei lokalen Kotlin-Konsumenten** (d-migrate 50, belief-agent 24, open-iam 47
`build.gradle.kts`; 2026-12-01, `grep` über alle Build-Dateien außerhalb von `build/`):

- Projektkanten stehen fast ausschließlich als `<konfiguration>(project("<pfad>"))` — 304 Fundstellen
  in d-migrate über acht Konfigurationen (`testImplementation` 145, `implementation` 64, `kover` 38,
  `api` 31, `testRuntimeOnly` 15, `testFixturesApi` 5, `runtimeOnly` 5, `testFixturesImplementation`
  1), 63 in belief-agent, 70 in open-iam. Eingehüllt kommt nur `testFixtures(project(…))` vor (35 in
  d-migrate). Typesafe-Accessoren `projects.…` kommen **nicht** vor.
- Die 38 `kover(project(…))` stehen in der **Wurzel**-Build-Datei, die nur aggregiert und in keiner
  Schicht liegt.
- Koordinaten stehen als `"<gruppe>:<artefakt>:<version>"`, die Version oft als Vorlage
  (`${rootProject.properties[…]}`); ein Versionskatalog `libs.…` steht in open-iam in der
  `build-logic` und in **einem** Modul (`runtimeOnly(libs.postgresql)`).
- Die Modulverzeichnisse folgen der Gradle-Konvention (`include("hexagon:core")` → `hexagon/core`),
  und alle drei Konfigurationen schneiden Schichten an Modulverzeichnissen (`hexagon/core/**`,
  `adapters/driven/**`) — die Schicht einer Build-Datei ist also die ihres Moduls.

Gelesen gegen den Code: Der Dialekt `kotlin` von `shapes` lext Zeichenketten, Roh-Zeichenketten,
Vorlagen, verschachtelte Kommentare und Backtick-Bezeichner vollständig und zerlegt in Anweisungen
mit Klammer-Stapel (`internal/adapter/driven/extract/kotlin_shape.go`). Importe erreichen die Regeln
als `core.FileImports` (Pfad, Schicht, Symbol, Zeile); die Zielschicht bestimmt `targetLayer` aus dem
Symbol, die Regeln laufen in `ruleFor` in fester Erst-Treffer-Reihenfolge, `composition_root`
nimmt eine Datei vor allen Schicht-Regeln aus (`internal/hexagon/core/rules.go`).

## Entscheidung

1. **Ein Block, ein Dialekt.**

   ```yaml
   build_edges:
     dialect: gradle-kotlin              # Pflicht, geschlossene Menge
     files: ["**/build.gradle.kts"]      # Pflicht, Globs relativ zur Scan-Wurzel
     modules:                            # optional: Projektpfad → Verzeichnis, wo es von :a:b → a/b abweicht
       ":app": "application"
     ignore_configurations: [kover]      # optional: Konfigurationen, deren Kanten nicht zählen
   ```

   Ein Objekt, keine Liste: es gibt einen Dialekt, und eine Liste von Einträgen mit überlappenden
   `files` wäre eine zweite Ordnung ohne Bedarf. `files` folgt den Regeln von `shapes`: dieselbe
   Glob-Semantik, kein Glob und kein `modules`-Verzeichnis darf aus der Scan-Wurzel hinauszeigen, ein
   Glob ohne Treffer und eine getroffene, aber per `exclude` ausgenommene Datei sind Exit 2, kein
   Symlink im literalen Präfix wird verfolgt. Die Build-Dateien brauchen weder `languages` noch eine
   eigene Schicht-Deklaration.

2. **Lesen auf der Lexik von `shapes`.** Die Build-Datei wird mit Lexik, Normalisierung und
   Klammer-Stapel des Dialekts `kotlin` ([ADR-0041](0041-shapes-sollform-je-datei.md)) vorbereitet;
   was sich dort nicht zerlegen lässt, ist hier ebenfalls Exit 2. Gesucht wird **jeder** Block
   `dependencies { … }` — auf jeder Tiefe, weil Kotlin-Multiplatform ihn in `sourceSets { …
   { dependencies { … } } }` schachtelt. Gelesen werden die **Anweisungen auf seiner obersten
   Ebene**; ihre Zeile ist die ihres ersten Codezeichens.

3. **Zwei Zielformen sind Kanten.** Eine Anweisung `<konfiguration>(<ziel>)`, optional gefolgt von
   einem Block `{ … }` (Ausschlüsse), mit `<konfiguration>` als Bezeichner und `<ziel>`:

   | Form | Beispiel | Kante |
   |---|---|---|
   | Projektkante | `project(":a:b")`, `project(path = ":a:b")` | auf das Modul `:a:b` |
   | eingehüllte Projektkante | `testFixtures(project(":a:b"))`, `platform(…)`, `enforcedPlatform(…)` | auf das Modul `:a:b` |
   | Koordinate | `"org.postgresql:postgresql:42.7.4"`, `"g:a"`, auch in `platform(…)`/`enforcedPlatform(…)` | Symbol `g:a` — Version und alles danach entfallen |
   | Kotlin-Kurzform | `kotlin("test")` | Symbol `org.jetbrains.kotlin:kotlin-test` |

   Der Projektpfad muss mit `:` beginnen und darf keine Vorlage enthalten; Gruppe und Artefakt einer
   Koordinate ebenso nicht (die Version darf). Eine Anweisung mit einer Konfiguration aus
   `ignore_configurations` zählt nicht.

4. **Eine Projektkante ist ein Import der Build-Datei auf ihr Modulverzeichnis.** Das Verzeichnis
   ist `modules[<pfad>]` oder, ohne Eintrag, der Pfad ohne führendes `:` mit `:` → `/`. Quellschicht
   ist die Schicht der Build-Datei, Zielschicht die Schicht, der `<verzeichnis>/build.gradle.kts`
   zugeordnet würde — beide über **dieselbe** Zuordnung wie eine gescannte Quelldatei (Glob-Treffer,
   längster literaler Präfix, [ADR-0013](0013-layerof-laengster-praefix.md)); dieser Pfad ist auch
   der Kandidat für die Regeln, die einen aufgelösten Pfad lesen (`lateral-adapter`,
   `lateral-slice`, `port-locality`). Gemeldet wird die Kante mit dem Symbol `project(":a:b")` —
   in der Meldung erkennbar als Build-Kante. Es gelten **dieselben Regeln in derselben
   Erst-Treffer-Reihenfolge** wie für einen Import, `composition_root` eingeschlossen; eine
   Koordinate zeigt auf keine Schicht und kann nur über `tech` melden. `markers.ignore_symbols`
   greift auf dasselbe Symbol wie bei Importen. Byte-gleiche Befundzeilen aus Build-Kanten stehen
   einmal.

5. **Was nicht gelesen werden kann, wird ausgewiesen.** Die Grenz-Diagnose bekommt Formen für
   Build-Dateien, je Fundstelle `pfad:zeile: form`:
   - *Build-Abhängigkeit als Versionskatalog (`libs.…`)*,
   - *Build-Abhängigkeit als Projekt-Accessor (`projects.…`)*,
   - *Build-Abhängigkeit mit Vorlage im Projektpfad oder in der Koordinate*,
   - *Build-Abhängigkeit in nicht erkannter Form* (jede andere Anweisung im Block, auch `files(…)`,
     ein verschachtelter Block wie `constraints { … }` oder ein `if`),
   - *Projektkante ohne Modulverzeichnis im Baum* (das abgeleitete Verzeichnis existiert nicht —
     ein abweichendes `projectDir` ohne `modules`-Eintrag),
   - *Build-Datei in keiner Schicht — liefert keine Kante* (Zeile 1).

   Eine Build-Datei unter `composition_root` erzeugt keinen dieser Einträge außer denen, die einen
   `tech`-Eintrag mit `composition_root: forbid` betreffen könnten — sie verdrahtet bestimmungsgemäß;
   das ist der vorgesehene Ort für die Wurzel-Build-Datei. Die Formen *in keiner Schicht* und
   *ohne Modulverzeichnis* sind die erste Stelle, an der die Grenz-Diagnose den **Baum** liest;
   [ADR-0035](0035-grenz-diagnose-gegen-globs.md) hält sie tree-frei, weil ein Import-Ziel ohne Datei
   von repo-externem Code nicht unterscheidbar ist. Eine Projektkante ist **immer** intern — der
   Grund jener Regel trifft hier nicht zu.

6. **Keine Laufzeit-Zeile über die Plugin-Grenze.** Was ein Plugin selbst einträgt, sieht a-check
   nicht; das steht in Lastenheft, Spezifikation und Handbuch, nicht in jeder Ausgabe — eine Zeile,
   die jeder Lauf wiederholt, liest niemand (dieselbe Erfahrung, aus der
   [AC-FA-CONF-002](../../../spec/lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)
   entstand). #15 wünschte sie „im Hinweis"; das ist die eine bewusste Abweichung.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun, auf `shapes` verweisen | kein Aufwand | trifft den ganzen Block, kennt keine Schicht, die Erlaubnis muss je Modul als Regex wiederholt werden — genau die Klage aus #15 |
| B — Gradle auswerten (Tooling-API oder `gradle dependencies`) | vollständig, auch Plugins und Vererbung | bricht die Hermetik ([AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)): Netz, JVM, Build-Zeit im Image |
| C — Zeilen-Regex über den Rohtext (`project\("…"\)`) | wenige Zeilen Code | sieht Kommentare und Zeichenketten als Code, verliert umbrochene Aufrufe, kennt keinen `dependencies`-Block — ein Treffer in einem `/* … */` wäre ein Befund |
| **D — Lexik von `shapes`, Anweisungen im `dependencies`-Block, Kanten wie Importe (gewählt)** | eine geprüfte Lexik statt einer zweiten; jede Regel, `edges`, `tech` und `composition_root` gelten unverändert; was nicht passt, steht im Grenz-Hinweis | ein Dialekt; Konfigurations-Vererbung und Plugins bleiben unsichtbar (benannt) |

**Verworfen im Detail:** eine Liste von `build_edges`-Einträgen (kein Bedarf, siehe Punkt 1) ·
`settings.gradle.kts` lesen, um `projectDir` zu finden (eine zweite Datei-Grammatik für einen Fall,
den `modules` deckt, und den die Grenz-Diagnose als „ohne Modulverzeichnis" meldet) · Test-
Konfigurationen per Default ausnehmen (eine Testabhängigkeit des Kerns auf einen Adapter ist ein
Verstoß, den ein Konsument sehen will; wer es anders sieht, nennt sie in `ignore_configurations`) ·
die Wurzel-Build-Datei still überspringen (sie muss dem Konsumenten einmal begegnen — in
`composition_root` oder aus `files` genommen, nicht im Werkzeug versteckt).

## Konsequenzen

- **Ein Konsument mit `files: ["**/build.gradle.kts"]` sieht die Wurzel-Build-Datei einmal im
  Grenz-Hinweis**, bis er sie in `composition_root` aufnimmt oder aus `files` nimmt. Das ist eine
  Zeile, gemessen an allen drei Konsumenten genau eine Datei.
- **Testabhängigkeiten zählen.** d-migrate hat 145 `testImplementation(project(…))`; wer dort
  Test-Fixtures quer über Schichten zieht, sieht sie als Befunde, bis er `testImplementation` in
  `ignore_configurations` nennt. Das Handbuch zeigt beides.
- **Die Regeln bleiben unverändert**; die Extraktion liefert eine zweite Sorte Kante, deren Ziel
  nicht über `resolution` aufgelöst wird, sondern über das Modulverzeichnis. Eine Zyklus-Regel
  (#21) sieht beide Sorten, ohne sie zu unterscheiden.
- **Benannte Grenze:** eine Abhängigkeit, die ein Konventions-Plugin (`buildSrc`, `build-logic`)
  oder ein `subprojects { … }`-Block der Wurzel einträgt, erscheint in keiner Build-Datei des Moduls
  und bleibt unsichtbar.

## Fitness Function

`make test` — je Zeile der Tabelle aus Punkt 3 ein Fall (Befund an Datei und Zeile), ein
KMP-verschachteltes `dependencies`, ein Kommentar und eine Zeichenkette mit `project("…")` ohne
Befund, `ignore_configurations`, `modules`, jede Form der Grenz-Diagnose aus Punkt 5, die Wurzel in
`composition_root` ohne Eintrag, jeder Exit-2-Fall aus Punkt 1, und eine Konfiguration ohne
`build_edges` byte-gleich; je Zusage eine Mutations-Probe auf den Befund. Gegenprobe an Kopien
realer `build.gradle.kts` der drei gemessenen Konsumenten.
