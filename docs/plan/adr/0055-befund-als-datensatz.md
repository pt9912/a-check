# ADR-0055 — Ein Befund ist ein Datensatz: Schichten, Symbol, Muster, Treffer und Kennung am Befund; Klartext ohne Kennung unverändert; JSON und JUnit per `--format`

- **Status:** Accepted
- **Datum:** 2026-12-31
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-31: Anforderung für den Bericht ausarbeiten)
- **Bezug:** [AC-FA-CONF-003](../../../spec/lastenheft.md#ac-fa-conf-003), [AC-FA-CLI-005](../../../spec/lastenheft.md#ac-fa-cli-005), [AC-FA-CLI-001](../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes), [AC-QA-01](../../../spec/lastenheft.md#ac-qa-01--determinismus), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)
- **Schärft:** [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Befund-Felder, Kennung), [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (`rule_ids`, `id`), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Anhängsel, `--format`, JSON, JUnit), [SPEC-DET-001](../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) (Totalordnung).

## Kontext

Zwei Issues eines Konsumenten wollen Befunde **auswerten**: #18 will jeden Befund einer eigenen
Regel-Kennung zuordnen und in jeder Meldung Quell- und Zielschicht finden, #17 einen Bericht als JSON
und JUnit XML, weil der Wortlaut des Klartexts kein Vertrag ist.

**Gelesen gegen den Code, der die Ausgabe heute erzeugt:**

| Form | Erzeugende Stelle | Was dort schon entschieden ist |
|---|---|---|
| Befund | `core.Finding` (`internal/hexagon/core/model.go`) | vier Felder `Path`, `Line`, `Rule`, `Msg`; Schichten stehen, wenn überhaupt, im Text |
| Sortierung | `sortFindings` (`rules.go`) | Pfad, Zeile, Regel, Meldung |
| Entdoppelung | `dedupeSorted` (`shapes.go`) | gleiche Nachbarn einmal — nur bei `shape-*`, `root-unmatched` und Build-Kanten |
| Befundzeile, Zählzeilen | `report.Adapter.Report` | `pfad:zeile: regel: meldung` auf stdout; je Regel eine Zählzeile (nach Name) und `gesamt: N Befund(e)` auf stderr; Exit-Code 0/1 |
| Hinweise | `Run` und sieben `write…Notice` (`internal/cli/cli.go`) | Reihenfolge Abdeckung, Heuristik-Grenze, Kotlin-Textmodell, `strings: ignore`, Build, Auflösung, Port-Scope; Kürzung ab zehn mit Restzahl; Abdeckung entfällt bei `coverage: fail`; Auflösung nur, wenn im ganzen Scan kein Symbol auflöst |
| Daten der Hinweise | `UncoveredFiles`, `HeuristicLimits`, `TextModelNotes`, `StringsNotes`, `scanResult.buildNotes`, `LayerResolutions`, `InertPortScopes`/`PortScopeAcks` | schon strukturiert und sortiert; Text werden sie erst in der Composition Root |
| Schicht oder Rolle als Wert | `layerMatches` (`implements.go`) | ein Schichtname geht vor; nur wenn keine Schicht so heißt, gilt der Wert als effektive Rolle |
| Schalter | `Run` (`cli.go`) | der Flag-Parser hört beim ersten Positionsargument auf |

**Gemessen (`v0.27.0`):**

- An einer Kopie von `odata-recorder` (Go, acht Schichten) mit fünf eingebauten Verstößen nennen
  `core-impurity`, `lateral-adapter` und `tech-leak` **keine** Schicht, `port-direction-mismatch` nennt
  beide, `import-unlisted` nur die Quelle. Die Lücke aus #18 ist also keine Kotlin-Eigenheit.
- `a-check /src --bogus`, `a-check /src --print-mk` und `a-check /src --format json` scannen, drucken
  Klartext und enden mit dem Exit-Code des Scans: ein Schalter hinter dem Pfad wird still übergangen.
- In zwei von neun geprüften Konsumenten-Konfigurationen meint ein Rollenwort zugleich **eine** von mehreren
  Schichten dieser Rolle: `d-check` (Schicht `app` neben `rules` und `coretest`, alle Rolle `app`) und
  `pg-change-feed` (Schicht `app` neben `application`, beide Rolle `app`).

**Aus der Dokumentation der Leser** ([GitLab, Unit test reports](https://docs.gitlab.com/ci/testing/unit_test_reports/), gelesen
2026-12-31): bei gleichen Testnamen zählt nur der erste Testfall, die übrigen werden ignoriert;
`system-out` wird nur an Testfällen gelesen, nicht an der Suite; `file` am Testfall wird gelesen. Eine
offizielle JUnit-XML-Spezifikation gibt es nicht ([Testmo, Common JUnit XML](https://github.com/testmoapp/junitxml)).

## Entscheidung

1. **Der Befund trägt die Angaben, nicht sein Text.** Neben den vier Feldern stehen `ID`, `Source`
   (Quellschicht), `Target` (Zielschicht), `Symbol`, `Pattern` (Muster) und `Match` (Treffer). Die Regel
   füllt, was sie bestimmt; der Ausgabecode leitet nichts nach. Quellschicht ist **immer** die Schicht,
   die `LayerOf` der Datei des Befunds gibt — auch bei `shape-*`, deren Dateien der Scan nicht als
   Quellen liest —, und leer, wo der Befund an `.a-check.yml` steht.

   | Regel | `Source` | `Target` | `Symbol` | `Pattern` | `Match` |
   |---|---|---|---|---|---|
   | `core-impurity`, `app-impurity`, `lateral-adapter`, `lateral-slice`, `port-direction-mismatch`, `port-locality`, `wrong-direction` | Schicht | Zielschicht | Import-Symbol | — | — |
   | `port-impurity` durch einen Import | Schicht | Zielschicht | Import-Symbol | — | — |
   | `port-impurity` durch `forbidden_constructs`, `forbidden-construct` | Schicht | — | — | Muster | — |
   | `tech-leak` | Schicht | Zielschicht; in der Composition Root leer | Import-Symbol | `tech`-Muster | — |
   | `import-unlisted` | Schicht | — (per Definition keine) | Import-Symbol | — | — |
   | `construct-leak` | Schicht | — | — | `constructs`-Muster | Treffer |
   | `implements` | Schicht der Klasse | Schicht der Schnittstelle | voller Name der Schnittstelle | — | — |
   | `cycle` | erste Schicht des Zyklus | zweite Schicht des Zyklus | — | — | — |
   | `shape-unlisted`, `shape-differs` | Schicht | — | — | — | — |
   | `shape-unused` | — | — | — | der `allow`-Eintrag | — |
   | `layer-unassigned`, `root-unmatched` | — | — | — | — | — |

   Eine Schicht oder Zielschicht, die es nicht gibt (Datei ohne Schicht, repo-externes Ziel), ist
   ebenso leer. Bei `cycle` sind es die Schichten der Kante, an deren Fundstelle der Befund steht; der
   ganze Zyklus bleibt in der Meldung.

2. **Der Treffer steht roh und ungekürzt im Feld.** `Match` ist `ConstructHit.Text` vor `oneLine`: bei
   `match: regex` der erste Treffer der Zeile, bei `match: substring` und bei leerem Treffer leer. Die
   Meldung bleibt, wie sie ist. Escapen ist Sache des Formats (Punkte 6 und 7).

3. **Kennungen: `rule_ids` plus `id` am Eintrag.**

   ```yaml
   rule_ids:
     - {from: adapter, to: adapter, id: R-03}            # Rolle → Rolle
     - {from: persistence, to: app-internal, id: R-07}   # Schicht → Schicht
     - {rule: port-impurity, id: R-11}                   # nur nach Regel
   tech:
     - {pattern: "java.sql.", adapter: persistence, id: T-01}
   ```

   - Ein Eintrag trägt `id` und mindestens eines von `from`, `to`, `rule`; alle genannten müssen passen.
     `from`/`to` werden mit `layerMatches` verglichen — **dieselbe** Bedeutung wie bei `implements`: der
     Name einer Schicht geht vor, sonst die effektive Rolle mindestens einer Schicht. In `d-check`
     meint `from: app` darum nur die Schicht `app`; wer alle drei will, schreibt drei Einträge.
   - Der **erste** passende Eintrag gewinnt. Eine leere Schicht passt auf keinen Wert.
   - `id` an einem `tech`-, `constructs`- oder `shapes`-Eintrag geht `rule_ids` vor und gilt für die
     Befunde `tech-leak`, `construct-leak` bzw. `shape-*` dieses Eintrags. **Nicht** für ein
     `core-`/`app-`/`port-impurity`, das ein `tech`-Muster ausgelöst hat: dort urteilt die Rolle der
     Schicht, nicht der Eintrag.
   - Form: ein YAML-String `[A-Za-z0-9][A-Za-z0-9._:/-]*`. Eine Zahl (`id: 7`) ist wie bei `implements`
     kein String und Exit 2; `id: "7"` geht. Ein vorhandener, aber leerer oder `null`-Wert ist Exit 2 —
     auch an `tech`/`constructs`/`shapes`, wo der Schlüssel fehlen darf.
   - **Drei Fehler in `rule_ids`, die einen Eintrag wirkungslos machten, sind Exit 2:** ein unbekannter Regelname; ein `from`/`to`, das
     weder Schicht noch Rolle ist; `rule` zusammen mit einem `from` oder `to`, das diese Regel nach der
     Tabelle in Punkt 1 nie füllt (etwa `{rule: construct-leak, to: app}`). **Kein** Fehler ist eine Regel, die nicht
     eingeschaltet ist (`rule: cycle` ohne `cycles: fail`), ein Eintrag, den ein früherer verdeckt, und eine
     Schicht, deren **Rolle** die Regel ausschließt (`{rule: core-impurity, from: app}`): diese Prüfung wäre
     eine zweite Fassung der Regeln.
   - Zugeordnet wird **nach** der Auswertung und **nach** der Entdoppelung, als reine Funktion über die Befunde.
     Keine Regel liest `rule_ids`. Entdoppelt wird weiter über Datei, Zeile, Regel und Meldung; melden zwei
     `shapes`-Einträge dieselbe Anweisung, bleibt der Befund des **zuerst deklarierten** — mit dessen `id`, oder ohne,
     wenn er keine hat (dann gilt `rule_ids`). So ändert eine Kennung nie die Zahl der Befunde.

4. **Klartext: ohne Kennung byte-gleich, mit Kennung ein Anhängsel an jeder Zeile.** Führt die
   Konfiguration mindestens eine Kennung (`rule_ids` oder ein `id` am Eintrag), endet **jede** Befundzeile auf

   ```text
   pfad:zeile: regel: meldung [id=R-03 quelle=persistence ziel=app-internal]
   ```

   mit `-` für einen leeren Wert. Es hängt an der Konfiguration, nicht am einzelnen Befund: so haben alle
   Zeilen eines Laufs dieselbe Form, wie #18 es verlangt. Hinter der Meldung steht es, damit ein Muster auf
   `pfad:zeile: regel:` weiter greift. Schichtnamen sind freie YAML-Schlüssel und werden mit dem `oneLine` des Kerns (umkehrbar: `\\`, `\n`, `\r`;
   nicht dem gleichnamigen der Composition Root) auf eine Zeile gebracht. Zählzeilen und Hinweise ändern sich nicht.

5. **`--format text|json|junit`**, Default `text`. `json` und `junit` schreiben **ein** Dokument auf
   stdout, stderr bleibt leer; Hinweise stehen darin **vollständig** (die Kürzung ist Darstellung des
   Klartexts), nur in einem Lauf, in dem auch der Klartext sie zeigt. Exit-Codes bleiben. Bei Exit 2 steht die Meldung als Text auf stderr und
   **nichts** auf stdout. Ebenfalls Exit 2: ein anderer Wert; `--format` neben `--version`,
   `--print-config`, `--print-mk` oder `--print-graph`, auch mit dem Wert `text` (ein auf `false` gesetzter Schalter zählt als nicht angegeben); und `--format` **hinter** dem Pfad,
   in jeder Schreibweise (`-format`, `--format=json`) — sonst bekäme eine CI still Klartext, wo sie JSON
   verlangt hat. Steht `--format` mehrfach vor dem Pfad, gilt der letzte Wert, und nur er wird geprüft.

6. **JSON** — ein Objekt, zwei Leerzeichen Einzug, Zeilenumbruch am Ende. Alle Schlüssel sind immer da, leer ist `""`,
   leere Listen sind `[]`:

   ```json
   {
     "schema": "a-check-report/1",
     "exit_code": 1,
     "scanned": {"files": 12, "layers": 4, "imports": 30, "resolved_imports": 18,
                 "build_files": 0, "build_dependencies": 0, "resolved_build_dependencies": 0},
     "summary": {"total": 1, "rules": [{"rule": "app-impurity", "count": 1}]},
     "findings": [
       {"rule": "app-impurity", "id": "", "file": "app/src/main/kotlin/dev/example/app/Leak.kt", "line": 3,
        "source_layer": "app", "target_layer": "persistence",
        "symbol": "dev.example.adapters.persistence.JdbcOrderRepository", "pattern": "", "match": "",
        "message": "Application importiert dev.example.adapters.persistence.JdbcOrderRepository"}
     ],
     "notices": [{"kind": "coverage", "file": "tools/Gen.kt"}]
   }
   ```

   - **Prüfmenge:** `imports` und `resolved_imports` sind die Summen von `Symbols` und `Resolved` aus
     `LayerResolutions` — Dateien in einer Schicht, ohne Composition Root; auch ein Import in die eigene Schicht löst auf.
     Der Name sagt „aufgelöst“, nicht „Kante“, weil genau das gezählt wird. Die Build-Zahlen
     stehen getrennt, weil die Auflösungs-Diagnose Build-Dateien ausnimmt, und werden **nicht** mit `LayerResolutions`
     gezählt: Build-Kanten kommen vorab aufgelöst an, ihr Ziel bestimmt `importTarget`. Gezählt wird, was
     `BuildImports` als Import liefert — eine Koordinate (nie aufgelöst) und eine Projektkante mit Modulverzeichnis; eine
     Projektkante **ohne** Modulverzeichnis zählt nicht, sie steht als Hinweis `build` im Bericht.
   - **`notices`:** Reihenfolge der Hinweise wie im Klartext; je Eintrag `kind` und eigene Felder — `coverage`
     {`file`} · `heuristic-limit`, `text-model`, `strings`, `build` je {`file`, `line`, `form`} · `resolution`
     {`layer`, `files`, `symbols`} · `port-scope-ack` {`layer`, `reason`, `globs`, `causes`} ·
     `port-scope` {`glob`, `scope`, `cause`, `layers`} · `port-scope-ack-unused` {`layer`, `reason`}. Die drei
     letzten sind genau die drei Listen aus `PortScopeAcks`. Abhilfe-Zeilen stehen nur im Klartext.
   - **Fremder Text** ist nach RFC 8259 escapet (ein ESC als `\u001b`); ein Byte, das kein gültiges UTF-8 ist,
     wird U+FFFD — JSON kann es nicht tragen. `<`, `>`, `&` bleiben unmaskiert.
   - **Schema-Kennung:** ein neues Feld, eine neue `kind`, ein neuer Regelname lassen sie stehen; ein entferntes oder
     umbenanntes Feld oder eine geänderte Bedeutung hebt sie.

7. **JUnit** — `testsuites` und **eine** `testsuite`, beide `name="a-check"` mit `tests` und `failures`:

   ```xml
   <testsuites name="a-check" tests="2" failures="1">
     <testsuite name="a-check" tests="2" failures="1">
       <testcase classname="a-check" name="Scan">
         <system-out>…</system-out>
       </testcase>
       <testcase classname="a-check.app-impurity" name="app/…/Leak.kt:3: Application importiert …" file="app/…/Leak.kt">
         <failure type="app-impurity" message="Application importiert …">app/…/Leak.kt:3: app-impurity: Application importiert …</failure>
       </testcase>
     </testsuite>
   </testsuites>
   ```

   - **Der Testfall `Scan` steht immer zuerst und ist immer bestanden** — er sagt, dass der Scan lief, nicht dass er
     befundfrei war. Er trägt Prüfmenge und Hinweise als `system-out`: je Zeile ein kompaktes JSON-Objekt, zuerst
     `{"scanned": …}`, dann je Hinweis das Objekt aus `notices`. An der Suite läse GitLab sie nicht, und
     ein befundfreier Lauf hätte keinen Testfall.
   - **Je Befund ein Testfall, dessen Name die Meldung (samt Anhängsel) einschließt.** `<datei>:<zeile>` allein ist nicht
     eindeutig: zwei `constructs`-Muster auf einer Zeile sind zwei Befunde, und GitLab zeigte nur den ersten.
     **Grenze:** zwei gleichlautende `constructs`-Einträge ergeben heute zwei byte-gleiche Befunde und damit zwei gleiche
     Testnamen; `failures` zählt beide, GitLab zeigt einen.
   - Zeichen, die XML 1.0 nicht erlaubt (ein ESC), und ungültiges UTF-8 werden U+FFFD. Das ist ein Verlust, den JSON
     nicht hat; Tab, LF und CR in Attributen werden Zeichenreferenzen.
   - Keine Zeit-, Host- oder Zeitstempel-Angabe: sie wäre nicht deterministisch.

8. **Ort.** Die Zuordnung der Kennungen liegt im Kern. Der Report-Adapter schreibt die Befunde in allen drei Formen und bei
   `json`/`junit` das ganze Dokument samt Hinweisen; den Klartext der Hinweise schreibt weiter die Composition Root,
   die sie als Daten sammelt. Gerendert wird mit der Standardbibliothek.

**Beispieltabelle.** Rollen wie in den Issues: `domain`, `ports`, `app` (Rolle `app`), `persistence` und `web`
(Rolle `adapter`), dazu `app-internal` (Rolle `domain`). Der umsetzende Slice macht sie zur Testtabelle.

| # | Konfiguration und Befund | Erwartet |
|---|---|---|
| 1 | **#18 A.** `{from: app, to: adapter, id: R-01}`; `app` importiert aus `persistence` | `app-impurity`, `[id=R-01 quelle=app ziel=persistence]` |
| 2 | **#18 B.** `{from: persistence, to: app-internal, id: R-07}`; `persistence` importiert daraus | `wrong-direction`, `[id=R-07 quelle=persistence ziel=app-internal]` |
| 3 | Zeile 1, dazu ein `construct-leak` ohne passenden Eintrag in einer Datei ohne Schicht | dessen Zeile endet auf `[id=- quelle=- ziel=-]` |
| 4 | `{rule: wrong-direction, id: A}` vor `{from: persistence, id: B}`; Befund aus Zeile 2 | `A`; in umgekehrter Reihenfolge `B` |
| 5 | Schichten `app` und `rules`, beide Rolle `app`; `{from: app, id: A}`; Befund aus `rules` | keine Kennung — der Schichtname geht vor |
| 6 | `tech` mit `id: T-01` und `{rule: tech-leak, id: A}`; ein `tech-leak` | `T-01` |
| 7 | `tech` mit `id: T-01`; `domain` importiert das `tech`-Muster (`core-impurity`), kein `rule_ids` | keine Kennung, `quelle=domain ziel=-` |
| 8 | `{from: app, id: A}`; Import einer Datei ohne Schicht nach `domain` (`wrong-direction`) | keine Kennung, `quelle=- ziel=domain` |
| 9 | `{to: adapter, id: A}`; ein `import-unlisted` in `ports` | keine Kennung — keine Zielschicht |
| 10 | `{rule: construct-leak, to: app, id: A}` · `{rule: root-unmatched, from: app, id: A}` · `{rule: tech-leek, id: A}` · `{from: ap, id: A}` · `{id: A}` · `{from: app}` | je Exit 2 |
| 11 | `id: 7` · `id: ""` · `id:` · `id: "R 1"` · `rule_ids: []` · `rule_ids:` · `tech: [{…, id: }]` | je Exit 2 |
| 12 | `{rule: cycle, id: A}` ohne `cycles: fail` | lädt; das Anhängsel erscheint an jeder Zeile |
| 13 | zwei `constructs` (Regex und Substring) treffen dieselbe Zeile, `--format junit` | zwei Testfälle mit **verschiedenen** Namen, `failures="2"`, `tests="3"` |
| 14 | Regex-Treffer mit ESC und Backslash | Feld `match` roh: JSON `\u001b` und `\\`; JUnit U+FFFD für das ESC |
| 15 | befundfreier Baum, zwölf ungedeckte Dateien | JSON: `findings: []`, zwölf `coverage`; JUnit: ein bestandener Testfall |
| 16 | `a-check /src --format json`, `a-check /src -format=json`, `--format xml`, `--format text --print-mk` | je Exit 2, stdout leer |
| 17 | zwei `shapes`-Einträge für dieselbe Datei melden dieselbe Anweisung; zuerst deklariert `id: S-2`, danach `S-1` | **ein** Befund mit `S-2` — die Deklaration entscheidet, nicht die Sortierung; `shape-unlisted: 1` |
| 18 | wie 17, der erste Eintrag ohne `id`, der zweite `S-2`; `{rule: shape-unlisted, id: A}` | ein Befund mit `A` |
| 19 | `{from: app, to: ports, id: A}`; Befund `app → persistence` | keine Kennung — alle genannten Felder müssen passen |
| 20 | `{rule: tech-leak, from: app, id: A}`; `app-impurity` aus `app` | keine Kennung — auch `rule` muss passen |
| 21 | ein `tech`-, ein `constructs`- und ein `shapes`-Eintrag **ohne** `id`, `rule_ids` je Regel `T`, `C`, `S` | `T`, `C`, `S` — Rückfall auf `rule_ids` |
| 22 | `constructs` mit `id: C-01` und `{rule: construct-leak, id: A}` | `C-01` |
| 23 | Zeile 1 als `json` und `junit` | Feld `message` und Attribut `message` ohne Anhängsel; Testname und Inhalt des `failure` mit |
| 24 | in `rule_ids` ein doppelter Schlüssel, ein unbekannter Schlüssel, ein Eintrag, der kein Objekt ist | je Exit 2 |
| 25 | `{rule: core-impurity, from: app, id: A}` | lädt, passt nie |
| 26 | `--format json` neben `--version`, `--print-config`, `--print-graph`; `--format xml --help`; `--format json --format text /src` | je Exit 2; Hilfe mit Exit 0; Klartext |
| 27 | ein Treffer mit einem Byte, das kein UTF-8 ist | in beiden Formen U+FFFD, das Dokument bleibt gültig |
| 28 | je Hinweis-Art ein Baum, der sie auslöst; der Baum mit Dateien ohne Schicht dazu mit `coverage: fail` | je `kind` die Felder aus Punkt 6; mit `coverage: fail` Befunde `layer-unassigned` und **kein** `coverage` |
| 29 | `app/build.gradle.kts` mit `project(":web")` (Modul in der Schicht `web`), `project(":nix")` (kein Modul) und einer Koordinate; eine `app`-Datei mit einem Import nach `persistence` und einem externen | `imports: 2`, `resolved_imports: 1`, `build_files: 1`, `build_dependencies: 2`, `resolved_build_dependencies: 1`, ein Hinweis `build` |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | Schichten fehlen in den Meldungen der meisten Regeln; Parsen findet nicht, was nicht dasteht |
| B — Schichten immer in den Klartext | eine Ausgabe | ändert jede Zeile jedes Konsumenten; bleibt Text; JUnit fehlt |
| **C — Felder am Befund, Anhängsel nur mit Kennung, `--format` (gewählt)** | alle Ausgaben aus denselben Feldern, Bestand unverändert | zwei Renderer und ein Schema zu pflegen |
| D — SARIF statt eigenem JSON | Standard, Anzeige in Code-Scanning | Schichten und Prüfmenge nur als freie Properties; kein Konsument fragt danach |

**Im Detail verworfen:** JUnit mit einem Testfall **je Regel** (zeigte Regeln als bestanden, die gar nicht eingeschaltet
sind) · Vorrang nach Genauigkeit in `rule_ids` (eine zweite Ordnung neben der sichtbaren) · `id` auch an `implements`,
`allowed_imports` und `forbidden_constructs` (`rule` mit `from` trägt es, und zwei der drei haben kein Eintrags-Objekt) ·
Hinweise zusätzlich auf stderr (zwei Quellen) · ein Schalter hinter dem Pfad **allgemein** als Fehler (änderte den
Exit-Code bestehender Aufrufe) · die Version des Werkzeugs im Bericht
([AC-FA-CLI-004](../../../spec/lastenheft.md#ac-fa-cli-004) nimmt sie aus der Scan-Ausgabe aus).

## Konsequenzen

- **Der `ReportPort` ändert sich:** er nimmt neben den Befunden Prüfmenge, Hinweise und Form entgegen.
- **Ein älteres a-check lehnt `rule_ids`, `id` und `--format` ab** (Exit 2): erst den Pin heben, dann die Konfiguration.
- **Wer die erste Kennung einträgt, ändert jede Befundzeile.** Ein Auswerter, der die Zeile bis zum Ende liest, sieht
  das Anhängsel.
- **Das Anhängsel ist lesbar, aber nicht der Vertrag für Maschinen:** eine Schicht darf `-` heißen oder ein Leerzeichen
  tragen. Eindeutig ist JSON.
- **Der Regelkatalog bekommt einen Ort im Kern,** gegen den `rule` geprüft wird. Eine neue Regel muss dort und in der
  Feld-Tabelle stehen; der umsetzende Slice hält beide mit einem Test zusammen.
- **Belegt ist der Bedarf an einem Konsumenten.** Die Beispieltabelle trägt darum Fälle aus `d-check` (Zeile 5) und
  Regeln, die der Konsument nicht nannte.

## Fitness Function

`make test` — die Beispieltabelle und die Feld-Tabelle als Testtabellen, je Bedingung eine Mutation; der Klartext ohne
Kennung samt aller sieben Hinweise gegen eine eingefrorene Ausgabe von `v0.27.0`; JSON und JUnit zweimal byte-gleich und
von einem unabhängigen Leser geparst. `make image-test` fährt `--format json` am gebauten Bild.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht ein drittes Format, oder ein CI-Leser zeigt die JUnit-Form nicht an.
- Eine neue Regel passt nicht in die Feld-Tabelle.
- Die Ausnahmen aus GitHub-Issue #13 werden geplant — dann prüfen, ob sie Befunde über Kennung und Felder ansprechen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | slice-231 |
| 2026-12-31 | Accepted, nach dem Review geschärft (Entdoppelung vor der Zuordnung, Zählung der Build-Kanten, 29 statt 17 Beispielzeilen) | Review-Report `2026-12-31-slice-231-befund-datensatz-anforderung` |
