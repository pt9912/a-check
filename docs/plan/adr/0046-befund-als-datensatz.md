# ADR-0046 — Ein Befund ist ein Datensatz: Schichten, Treffer und Kennung am Befund, Klartext unverändert ohne Kennung, JSON und JUnit als Opt-in

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-CONF-003](../../../spec/lastenheft.md#ac-fa-conf-003),
  [AC-FA-CLI-004](../../../spec/lastenheft.md#ac-fa-cli-004),
  [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
  [AC-FA-CLI-001](../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes),
  [AC-QA-01](../../../spec/lastenheft.md#ac-qa-01--determinismus)
- **Schärft:** [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Felder
  je Regel), [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`rule_ids`, `id`), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)
  (Klartext-Anhängsel, `--format`, JSON, JUnit),
  [SPEC-DET-001](../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) (Sortierung der
  erweiterten Befunde).

## Kontext

Drei Issues desselben Konsumenten (#22, #18, #17) fragen dieselbe Sache von drei Seiten an: Ein
Befund soll **auswertbar** sein, nicht nur lesbar. #22 will bei einem Regex-`constructs`-Muster den
konkreten Treffer sehen, #18 jedem Befund eine eigene Regel-Kennung zuordnen und in jeder Meldung
Quell- und Zielschicht finden, #17 einen maschinenlesbaren Bericht (JSON, JUnit), weil der Klartext
kein Vertrag ist.

Gelesen gegen den **heutigen Ausgabecode**, nicht gegen die Issues:

- `core.Finding` trägt genau vier Felder — `Path`, `Line`, `Rule`, `Msg` — und deren Reihenfolge ist
  die totale Sortierung ([SPEC-DET-001](../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag)).
  Was eine Regel über Schichten weiß, steht nur im Text von `Msg`, und dort uneinheitlich:
  `wrong-direction` nennt `quelle -> ziel (symbol)`, `port-direction-mismatch` nennt beide mit
  Richtung, `app-impurity`/`core-impurity`/`port-impurity` nennen nur das Symbol,
  `construct-leak` nur Muster und Zone (`internal/hexagon/core/rules.go`, `ruleFor`,
  `impurityFinding`, `constructFindings`).
- `report.Adapter.Report` schreibt je Befund `pfad:zeile: regel: meldung` auf stdout, danach je Regel
  eine Zählzeile und `gesamt: N Befund(e)` auf stderr; der Exit-Code ist 1 bei mindestens einem
  Befund (`internal/adapter/driven/report/report.go`).
- Vier Hinweise folgen auf stderr, jeweils mit eigenem Format, gedeckelt bei zehn Einträgen mit
  Restzahl (`noticeLimit`): Abdeckung, Heuristik-Grenze, Auflösung, Port-Scope
  (`internal/cli/cli.go`, `writeCoverageNotice` … `writePortScopeNotice`). Die Daten dahinter liefert
  der Kern strukturiert (`UncoveredFiles`, `HeuristicLimits`, `LayerResolutions`,
  `InertPortScopes`/`PortScopeAcks`); formatiert wird erst in der Composition Root.
- `construct-leak` kennt den Treffer nicht: die Extraktion prüft je Zeile `Construct.Matches` (ein
  Bool) und liefert nur Eintrags-Index und Zeile (`core.ConstructHit`,
  `internal/adapter/driven/extract/extract.go`, `constructHits`). Gematcht wird auf der
  **vorbereiteten** Quelle (Kommentare entfernt).

## Entscheidung

1. **Der Befund trägt die Angaben, nicht der Text.** `core.Finding` bekommt sechs Felder neben den
   vier bestehenden: `ID`, `Source` (Quellschicht), `Target` (Zielschicht), `Symbol`, `Pattern`,
   `Match`. Jede Regel füllt, was sie **an ihrer Stelle** weiß; nicht Bestimmtes bleibt leer — der
   Ausgabecode leitet nichts nach:

   | Regel(n) | `Source` | `Target` | `Symbol` | `Pattern` | `Match` |
   |---|---|---|---|---|---|
   | `core-`/`app-`/`port-impurity` (Import), `lateral-adapter`, `lateral-slice`, `port-direction-mismatch`, `port-locality`, `wrong-direction` | Schicht der Datei | Zielschicht der Kante (leer, wenn repo-extern) | Import-Symbol | — | — |
   | `tech-leak` | Schicht der Datei | Zielschicht (meist leer: Fremdpaket) | Import-Symbol | `tech`-Muster | — |
   | `port-impurity` (`forbidden_constructs`) | Schicht der Datei | — | — | Muster | — |
   | `construct-leak` | Schicht der Datei (leer, wenn ohne Schicht) | — | — | Muster | erster Treffer der Zeile (nur `match: regex`) |
   | `shape-unlisted`, `shape-differs` | Schicht der Datei (leer, wenn ohne Schicht) | — | — | — | — |
   | `shape-unused` | — (die Fundstelle ist `.a-check.yml`) | — | — | — | — |

   Die totale Sortierung bleibt `Path, Line, Rule, Msg` und wird um `ID, Source, Target, Symbol,
   Pattern, Match` verlängert — zwei Befunde, die in den vier ersten Feldern gleich sind, hatten auch
   bisher eine stabile Reihenfolge nur, weil sie gleich waren; die Verlängerung hält das für die neuen
   Felder fest.

2. **Treffer bei `construct-leak` (#22).** Für einen Eintrag mit `match: regex` liefert die Extraktion
   neben der Zeile den **ersten, am weitesten links stehenden** Treffer in der vorbereiteten Zeile
   (`FindString` der RE2-Regex); die Meldung hängt ihn an: `Konstrukt <muster> außerhalb <zone>:
   <treffer>` (mit `(composition_root: forbid)` vor dem Doppelpunkt, wo es heute steht). Für
   `match: substring` ist der Treffer das Muster selbst; die Meldung bleibt dort **unverändert**, und
   `Match` bleibt leer — ein Feld, das nur das Muster wiederholt, trägt nichts. Ein Eintrag mit
   mehreren Treffern auf einer Zeile bleibt **ein** Befund, wie bisher.

3. **Regel-Kennungen (#18): `rule_ids` plus `id` am Eintrag.**

   ```yaml
   rule_ids:
     - {from: adapter, to: adapter, id: R-03}            # Rolle → Rolle
     - {from: persistence, to: app-internal, id: R-07}   # Schicht → Schicht
     - {rule: port-impurity, id: R-11}                   # nur nach Regel
   tech:
     - {pattern: "java.sql.", adapter: persistence, id: T-01}
   ```

   - Ein Eintrag trägt `id` und mindestens eines von `from`, `to`, `rule`. `from`/`to` passen auf den
     **Namen** einer Schicht; heißt keine Schicht so, auf ihre **effektive Rolle**
     (`domain|app|port|adapter`). Ein Wert, der weder Schichtname noch Rolle ist, ist Exit 2 — sonst
     liefe ein Tippfehler still ins Leere. `rule` muss ein Regelname aus dem festen Katalog sein.
   - Der **erste** passende Eintrag in Deklarationsreihenfolge gewinnt. Das ist die Regel, die der
     Konsument beim Lesen der Datei sieht; eine Spezifität (Schicht vor Rolle über mehrere Einträge)
     wäre eine zweite Ordnung neben der sichtbaren.
   - Ein leeres `Source`/`Target` passt auf **keinen** `from`/`to`-Wert.
   - `id` am `tech`-, `constructs`- oder `shapes`-Eintrag gilt für die Befunde, die **dieser**
     Eintrag erzeugt (`tech-leak`, `construct-leak`, `shape-*`), und geht `rule_ids` vor: dort ist die
     fachliche Regel der Eintrag selbst.
   - Form der Kennung: `[A-Za-z0-9][A-Za-z0-9._:/-]*` — kein Leerraum, keine Klammer; sie steht im
     Klartext ohne Maskierung.
   - Die Zuordnung läuft im Kern, **nach** der Regel-Auswertung, als reine Funktion über die
     Befundliste — keine Regel kennt `rule_ids`.

4. **Klartext: unverändert ohne Kennung, ein Anhängsel mit.** Deklariert die Konfiguration
   **mindestens eine** Kennung (`rule_ids` nicht leer oder ein `id` an einem Eintrag), trägt **jede**
   Befundzeile das Anhängsel

   ```text
   pfad:zeile: regel: meldung [id=R-03 quelle=persistence ziel=app-internal]
   ```

   mit `-` für einen leeren Wert — bei allen Regeln dieselbe Form, wie #18 es verlangt. Ohne jede
   Kennung bleibt die Zeile byte-gleich zu heute; #18 sagt selbst „ohne Konfiguration bleibt alles wie
   heute". Das Anhängsel steht **hinter** der Meldung, damit ein vorhandenes Muster auf den Zeilenkopf
   `pfad:zeile: regel:` weiter greift. Die Zusammenfassung auf stderr bleibt unverändert.

5. **`--format text|json|junit` (#17).** Default `text`. `json` und `junit` schreiben **ein**
   Dokument auf stdout; **stderr bleibt leer** außer bei Exit 2 — Zusammenfassung und Hinweise stehen
   im Dokument, und zwei Kanäle mit demselben Inhalt in verschiedener Form wären zwei Quellen. Die
   Hinweise stehen **vollständig**: die Kürzung auf zehn Einträge ist Darstellung des Klartexts, nicht
   Inhalt. `--format` zusammen mit `--print-config`, `--print-mk` oder `--print-graph` ist Exit 2 — das
   Flag gilt als gesetzt, sobald es auf der Kommandozeile steht, auch mit dem Wert `text`.

6. **JSON.** Ein Objekt, zwei Leerzeichen Einzug, abschließender Zeilenumbruch, Zeichen wie `<`, `>`,
   `&` unmaskiert:

   ```json
   {
     "schema": "a-check-report/1",
     "exit_code": 1,
     "scanned": {"files": 12, "layers": 4, "imports": 30, "edges": 18},
     "summary": {"total": 1, "rules": [{"rule": "app-impurity", "count": 1}]},
     "findings": [
       {"rule": "app-impurity", "id": "", "file": "app/…/Leak.kt", "line": 3,
        "source_layer": "app", "target_layer": "persistence",
        "symbol": "dev.example.adapters.persistence.JdbcOrderRepository",
        "pattern": "", "match": "", "message": "Application importiert …"}
     ],
     "notices": [{"kind": "coverage", "file": "tools/gen/…/Gen.kt"}]
   }
   ```

   - `scanned`: `files` = gescannte Quelldateien (nach `exclude`), `layers` = deklarierte Schichten,
     `imports` = extrahierte Import-Symbole aller gescannten Dateien, `edges` = Import-Symbole von
     Dateien **in einer Schicht** (ohne Composition Root), die auf eine Schicht auflösen — dieselbe
     Zählung, auf der die Auflösungs-Diagnose steht (`LayerResolutions`, Summe von `Resolved`).
   - `summary.rules` nach Regelname sortiert, wie die Zählzeilen des Klartexts.
   - `notices`: flache Liste, je Eintrag `kind` plus eigene Felder, in der Reihenfolge des Klartexts
     und innerhalb einer Art in dessen Reihenfolge:
     `coverage` {`file`} · `heuristic-limit` {`file`, `line`, `form`} · `resolution` {`layer`,
     `files`, `symbols`, `resolved`} — nur wenn der Klartext die Auflösungs-Diagnose zeigt ·
     `port-scope` {`glob`, `scope`, `cause`, `layers`, `acknowledged`} · `port-scope-ack` {`layer`,
     `reason`} · `port-scope-ack-unused` {`layer`, `reason`}.
   - **Schema-Kennung:** ein hinzukommendes Feld oder eine neue `kind` ändert sie nicht; ein
     entferntes oder umbenanntes Feld oder eine geänderte Bedeutung hebt sie (`a-check-report/2`).

7. **JUnit.** Ein `testsuites`/`testsuite`-Paar namens `a-check`; je Befund ein `testcase` mit
   `classname="a-check.<regel>"`, `name="<datei>:<zeile>"` und einem `failure`
   (`type="<regel>"`, `message="<meldung>"`, Inhalt die Klartext-Zeile samt Anhängsel). Ohne Befund
   steht **ein** bestandener `testcase` (`classname="a-check"`, `name="Architektur"`). Prüfmenge und
   Hinweise stehen als Zeilen im `system-out` der Suite. Keine Zeit- oder Host-Attribute — sie wären
   die einzige nicht deterministische Stelle des Dokuments.

8. **Exit-Codes bleiben 0/1/2 in jedem Format**; Fehler (Exit 2) gehen als Text auf stderr, stdout
   bleibt leer. Gerendert wird mit der Standardbibliothek (`encoding/json`, `encoding/xml`) im
   Report-Adapter; die Composition Root reicht Befunde, Prüfmenge und Hinweise als Daten durch.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun; Konsumenten parsen den Klartext | kein Aufwand | der Wortlaut ist kein Vertrag; Schichten fehlen bei der Hälfte der Regeln, der Treffer fehlt ganz — Parsen findet nicht, was nicht dasteht |
| B — Klartext immer um Schichten und Treffer erweitern, kein neues Format | eine Ausgabe, sofort für alle sichtbar | ändert jede Befundzeile jedes Konsumenten (bestehende Muster brechen); bleibt Text, also kein Vertrag; JUnit fehlt weiter |
| **C — Felder am Befund; Klartext nur mit Kennung erweitert; JSON/JUnit per `--format` (gewählt)** | Daten an der Quelle, alle Ausgaben aus denselben Feldern; ohne neue Konfiguration bleibt der Klartext gleich (bis auf den Regex-Treffer) | zwei Renderer mehr; das Schema muss gepflegt werden (Schema-Kennung) |
| D — SARIF statt eigenem JSON | Standard mit Code-Scanning-Anzeige | kennt keine Prüfmenge und keine Schichten als Felder (nur als freie Properties); fragt kein Issue an; ein drittes Format kann später neben JSON kommen |

**Verworfen im Detail:** eine Kennung **statt** des Regelnamens (bräche jede Zählung und jedes
bestehende Muster; die Kennung tritt daneben) · Spezifitäts-Vorrang in `rule_ids` (siehe Punkt 3) ·
ein Treffer-Feld auch für `substring` (wiederholt das Muster) · Hinweise in JSON zusätzlich auf
stderr (zwei Quellen).

## Konsequenzen

- **Ein Regex-`construct-leak` ändert seinen Wortlaut** für jeden Konsumenten, der solche Einträge
  führt — Befund, Zeile und Exit-Code bleiben gleich. Das ist die eine benannte Änderung am Klartext
  ohne neue Konfiguration; der CHANGELOG nennt sie unter `Changed`.
- **Der Kern kennt die Schichten jeder Kante ohnehin** (`ruleFor` bestimmt `tl`); die Felder machen
  sichtbar, was bisher nur in einem Teil der Meldungen stand.
- **Die Extraktion liefert bei Regex-Einträgen den Treffer** — `ConstructHit` bekommt ein Feld; die
  Muster-Semantik bleibt im Kern (`Construct`), der Adapter fragt nur ab.
- **Die Hinweise werden zu Daten, bevor sie Text werden**: die Composition Root formatiert sie für
  `text` wie bisher und reicht sie für `json`/`junit` strukturiert an den Report-Adapter. Der
  Klartext der Hinweise muss dabei byte-gleich bleiben (Test gegen den heutigen Wortlaut).
- **Benannte Grenze:** `edges` zählt nur Import-Kanten aus Dateien mit Schicht; Build-Kanten (#15)
  und voll qualifizierte Namen (#20) kommen erst mit ihren Slices dazu und ändern dann die Zahl, nicht
  das Feld.

## Fitness Function

`make test` — je Regel die Felder aus Punkt 1 (ein Test je Tabellenzeile); der Regex-Treffer
(leftmost) und die unveränderte Substring-Meldung; `rule_ids` mit Rolle, Schicht, Regel, Vorrang
erster Eintrag, Vorrang Eintrags-`id`, und jeder Exit-2-Fall; der Klartext ohne Kennung byte-gleich
gegen eine eingefrorene Ausgabe; JSON und JUnit gegen eingefrorene Dokumente, zwei Läufe
byte-identisch, `--format` mit `--print-*` als Exit 2. Je Zusage eine Mutations-Probe auf das Feld,
nicht auf den Exit-Code. `make image-test` fährt `--format json` einmal gegen das gebaute Bild.
