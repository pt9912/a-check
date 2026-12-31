# Review-Report: slice-245 — 2026-12-31

**Review-Art:** Code und Handbuch — unabhängiger Lauf in frischem Kontext, kein Selbst-Review. Geprüft gegen
Plan, `ADR-0056`, Vertrag und Hard Rules.

**Gegenstand:** Commit `bd07612c`; Plan `slice-245`, Welle `welle-22`.

**Skill:** `.harness/skills/reviewer.md` @ `bd07612c` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:** Plan `slice-245`; `AC-FA-CONF-004`; `ADR-0056`; `SPEC-CONF-001`, `SPEC-RULE-001`,
`SPEC-CLI-001`, `SPEC-DET-001`; Report zu `slice-244`.

**Messungen:** Binary aus dem Bild `acheck-245`; ein Bau aus dem Quellstand ergab dieselbe SHA-256-Summe. Vergleich gegen das
Binary aus dem publizierten Bild `v0.28.0`. Mutationen als Overlay über `internal/cli` und `internal/hexagon/core`; die Basis war
grün. Andere Pakete liefen bei den Mutationen nicht mit.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | **Falscher Satz im Handbuch:** „Verletzt ein Import zwei Regeln, meldet a-check nur die vorrangige …; die andere ist mitgedeckt.“ Gemessen: `app/x.go` importiert `sqllib`, das ein `tech`-Muster trifft und nicht in `allowed_imports` steht. Es entstehen **zwei** Befunde, `app-impurity` und `import-unlisted`. Eine Ausnahme für `app-impurity` deckt nur den ersten, `import-unlisted` bleibt offen, Exit 1. Die Abweichung ist ungefährlich (rot statt grün); HIGH folgt aus der Liste des Skills (widerlegte Tatsachenbehauptung), nicht aus der Wirkung. | `SPEC-RULE-001`, Skill HIGH-Liste | `docs/user/benutzerhandbuch.md`, §4 „Wo eine Ausnahme mehr deckt als einen Verstoß“, vierter Punkt; `internal/hexagon/core/lists.go` (`layerListFindings`) | ja — der genannte Baum | Zusage weiter als ihre Durchsetzung |
| F-2 | MEDIUM | **Die Liste der Fälle, in denen eine Ausnahme mehr deckt, lässt zwei aus.** (a) Build-Datei mit `tech-leak`-Ausnahme ohne `symbol`: aus `implementation("org.evil:a:1")` werden drei Koordinaten auf derselben Zeile. Gemessen: vorher und nachher ein gedeckter Befund, Exit 0, stdout und Zählzeile gleich; die Klartext-Zeile nennt keine Koordinate. (b) `construct-leak`: `sleep(1)` wird zu `sleep(1) + sleep(2)` auf einer Zeile, ebenso unverändert. Der Code folgt dem Vertrag (Zeile 33, „ohne `symbol` einer“). Das Handbuch zählt aber abschließend auf, und der Absatz davor nennt die steigende Zahl als Hinweis; hier steigt sie nicht. Der Grenze-Satz in `SPEC-RULE-001` nennt beide Fälle ebenfalls nicht. | Plan `slice-245` DoD 3, `SPEC-RULE-001` | `docs/user/benutzerhandbuch.md`, §4, gleicher Abschnitt; `spec/spezifikation.md:652-655` | ja — je zwei Läufe | Wesentliche Grenze nicht benannt |
| F-3 | MEDIUM | **Der Commit ist an `make doc-structure` rot.** Gemessen in einem frischen Klon von `bd07612c`: Exit 2, `harness/README.md:91`, `section-cell-oversized` (Vertrags-Spalte, höchstens 250 Zeichen). Das ist weder Risiko-Ausgang noch Trigger-Audit. Der Arbeitsbaum trug während des Reviews eine uncommittete Kürzung dieser Zelle, die nicht von mir stammt. `make ci` prüft das Target nicht. | `AGENTS.md` §4 | `harness/README.md:91` | ja — `make doc-structure` | Gate am Commit rot |
| F-4 | MEDIUM | **Bedingungen ohne Mutation: Eingabe und Deckung.** Überlebt haben: (a) `pattern: ""` lädt als „kein Muster“. Zeile 37 verlangt Exit 2, weil das die Ausnahme still weitet; `TestExceptions_Exit2` prüft leere Werte an neun Schlüsseln, `pattern` fehlt. (b) `ex.Cover` läuft vor `CoverageFindings`: Eine Ausnahme für `layer-unassigned` deckt dann nie. (c) Für `import-unlisted`, `port-impurity`, `shape-unlisted`, `wrong-direction`, `implements` und `layer-unassigned` prüft kein Test, dass eine Ausnahme deckt; ein Vergleich, der die Regel ausnimmt, bleibt je Regel grün. | `ADR-0056` Fitness Function, Zeile 37 | `internal/cli/cli_exceptions_test.go:125`, `:177`; `internal/cli/cli.go` (`scan`) | ja — die Mutationen | Bedingung ohne Mutation |
| F-5 | MEDIUM | **Bedingungen ohne Mutation: Ausgabe.** Überlebt haben: (a) JUnit schreibt erst alle offenen, dann alle gedeckten Testfälle; Zeile 35 verlangt die Totalordnung „in Klartext und JUnit“, geprüft ist nur Klartext. (b) `skipped` nur, wenn etwas gedeckt ist, statt immer mit dem Block. (c) `exceptions.covered` in umgekehrter Reihenfolge. (d) `pattern` in `entries` immer leer; `pattern` und `match` in `covered` immer leer. (e) `scope` und `pattern` in der Meldung von `exception-unused` ohne `OneLine`; geprüft ist nur `symbol`. | `SPEC-CLI-001`, `ADR-0056` Punkte 7 bis 9, Zeile 35 | `internal/cli/cli_exceptions_test.go:309`, `:366`, `:392`, `:414` | ja — die Mutationen | Bedingung ohne Mutation |
| F-6 | MEDIUM | **Zeile 41 ist schwächer geprüft als benannt.** Erwartet ist „weiter gedeckt, `1 Befund(e) gedeckt`, die Meldung nennt `c`“. Der Test verwirft den Exit-Code, prüft die Zahl nicht und sucht `web` in der ganzen Ausgabe; dort steht es schon in den `wrong-direction`-Zeilen, die `EX-2` mitdeckt. Gemessen: Ohne `; Gruppe: …` in der Zyklus-Meldung bleibt `TestExceptions_Limits` grün (rot wird nur `TestCycle_GroupAndCanonicalPath`). | `ADR-0056` Zeile 41; Mess-Regel Testkommentar | `internal/cli/cli_exceptions_test.go:229-240` | ja — die Mutation | Testbeschreibung weiter als Assertion |
| F-7 | LOW | **Weitere Zeilen, deren Test weniger prüft als die Tabelle.** Zeile 38: `--print-graph=false` ist nur auf Exit 0 geprüft; ein Mutant, der dort den Graphen statt des Scans ausgibt, überlebt. Zeile 23: geprüft ist `exception-expired` mit `R-9`, die Tabelle nennt `exception-unused`. Der Kommentar von `TestExceptions_RuleFields` nennt Zeilen 14 und 18; die prüft `TestExceptions_Exit2`. | `ADR-0056` Tabelle | `internal/cli/cli_exceptions_test.go:77`, `:155`, `:469-476` | teilweise | Testbeschreibung weiter als Assertion |
| F-8 | LOW | **Der Code weicht im Weg von `ADR-0056` ab.** Laut Punkt 1 und Konsequenzen wandert die Entdoppelung aus drei Auswertungen hinter die Deckung; `EvaluateShapes` und `RootFindings` entdoppeln weiter vorher. Das Ergebnis ist heute in jedem Fall gleich (siehe Negativbefunde). Es hängt daran, dass `exceptionFields` an `shape-unlisted` und `shape-differs` weder `symbol` noch `pattern` zulässt und `shape-unused` und `root-unmatched` ganz ausschließt. Diese Kopplung steht an keiner der Stellen; wer dort ein Feld freigibt, bekommt den falsch grünen Fall aus Zeile 33 für `shapes`. | `ADR-0056` Punkt 1, `AGENTS.md` §3.7 (Kopplung) | `internal/hexagon/core/exceptions.go:31-47`; `internal/hexagon/core/shapes.go` (`EvaluateShapes`, `dedupeFindings`) | nein | Kopplung nicht benannt |
| F-9 | INFO | `scope: "././app/**"` verliert nur das erste `./` und trifft dann nie; `shapes.files` und `build_edges.files` entfernen alle. Der Vertrag sagt „ein führendes `./`“. Das Ergebnis ist `exception-unused`, also rot. | `SPEC-CONF-001` | `internal/adapter/driven/config/exceptions.go:70` | ja | Eingabeform im Vertrag nicht benannt |

## Vorschläge

Vom Auftrag verlangt und unverbindlich; der Skill sieht sie nicht vor, der Implementer entscheidet.

| Finding | Vorschlag |
|---|---|
| F-1 | Auf die Regeln der Erst-Treffer-Kette einschränken und `import-unlisted` als eigenen Befund nennen. |
| F-2 | Zwei Punkte im Handbuch: mehrere Koordinaten auf einer Zeile einer Build-Datei ohne `symbol`; mehrere Treffer eines `constructs`-Musters auf einer Zeile. Den Grenze-Satz der Spezifikation ergänzen. |
| F-3 | Die Kürzung committen, danach `make doc-structure` auf dem Commit. |
| F-4 | `pattern` an einer Regel, die es trägt, in die Schleife der leeren Werte; je Regel ein gedeckter Befund, wenigstens `layer-unassigned` als letzte Auswertung mit Deckung. |
| F-5 | Zeile 35 auch als JUnit; ein Lauf mit Block ohne Deckung auf `skipped="0"`; ein JSON-Fall mit zwei gedeckten `construct-leak` und gesetztem `pattern`; Zeilenumbruch in `scope` und `pattern`. |
| F-6 | Nur die Zyklus-Zeile prüfen, `Gruppe:` samt `web` darin, Exit-Code und Zahl. |
| F-7 | stdout und `ausnahmen:`-Zeile mitprüfen; Zeile 23 wie in der Tabelle; Kommentar berichtigen. |
| F-8 | Die Kopplung an `exceptionFields` in einem Satz nennen; die Abweichung in die Closure-Notiz. |

## Beispieltabelle gegen Tests

| Zeilen | Ergebnis |
|---|---|
| 1–11, 13–20, 22, 24, 25, 27, 29, 31–34, 36, 39, 40, 42–44 | je ein Test, dessen Assertion die Zeile trägt (gelesen) |
| 12 | geprüft, außer `pattern` (F-4) |
| 21 | geprüft an `core-impurity` in `domain/` statt `app-impurity` in `app/`; dieselbe Bedingung |
| 23, 38 | schwächer (F-7) |
| 26 | geprüft; `skipped` ohne Deckung nicht (F-5) |
| 28 | geprüft; die eingefrorenen Dateien gleichen der Ausgabe des Binaries `v0.28.0` (gemessen, alle drei Formen) |
| 30 | geprüft über den Exit-Code |
| 35 | nur Klartext (F-5) |
| 37 | `symbol`, `ref` und Alias geprüft, `pattern: ""` nicht (F-4) |
| 41 | schwächer (F-6) |

## Negativbefunde

- geprüft, ohne Befund: **Gleiches Ergebnis trotz unveränderter `EvaluateShapes` und `RootFindings`.** Dort fällt zusammen, was in
  Datei, Zeile, Regel und Meldung gleicht. An `shape-unlisted` und `shape-differs` vergleicht eine Ausnahme nur Regel und Datei, also
  haben zusammenfallende Befunde immer denselben deckenden Eintrag; die zwei Regeln an der Konfiguration sind nicht ausnehmbar.
  Hergeleitet aus dem Code, dazu ein Lauf mit zwei `shapes`-Einträgen auf eine Datei: ein Befund, gedeckt, Kennung des ersten Eintrags.
- geprüft, ohne Befund: **Zweimaliges `Cover`** — der zweite Aufruf setzt zurück und kommt zum selben Eintrag; Treffer an Befunden, die
  danach zusammenfallen, bleiben erhalten (gelesen).
- geprüft, ohne Befund: **Sortierung** — die Totalordnung bleibt total: Gleichen sich alle übrigen Felder, deckt derselbe Eintrag.
- geprüft, ohne Befund: **falsch grün über den Vertrag hinaus** — keinen Fall gefunden. F-2 ist vertragsgemäß.
- geprüft, ohne Befund: **ohne `exceptions` byte-gleich** — 72 Vergleiche gegen das Binary `v0.28.0` (12 Bäume, davon 8 fremde Repos,
  2 Testbäume und zweimal a-check selbst; drei Formen, mit und ohne `--today`): stdout, stderr und Exit-Code gleich. Nur
  drei der Bäume enden nicht mit Exit 0. `--help` und `--print-config` ändern sich bestimmungsgemäß.
- geprüft, ohne Befund: **Decoder** — Alias, Typen, Unicode-Leerraum, unmögliche Tage, Doppelschlüssel, `scope` außerhalb (gelesen, durch
  Tests gedeckt).
- geprüft, ohne Befund: **`--today` und Uhr** — `--version` davor und danach, Leerzeichen am Ende, zwei falsche Schalter zugleich,
  hinter dem Pfad (gemessen); UTC und „nicht gelesen“ (gelesen, durch Tests gedeckt).
- geprüft, ohne Befund: **Handbuch-Beispiel** — der YAML-Block aus §4 lädt; Befundzeile, `gesamt:` und `ausnahmen:` stimmen bis auf den
  gekürzten Pfad. Am 2027-02-01 `exception-expired`, Exit 1. JSON und JUnit wie in §3.8 beschrieben (gemessen).
- geprüft, ohne Befund: **`--print-config`** — der auskommentierte Block lädt nach dem Entfernen von `# ` (gemessen).
- geprüft, ohne Befund: **READMEs, CHANGELOG** — Aussagen stimmen mit dem Verhalten überein.
- geprüft, ohne Befund: **Hard Rules** — keine Suppression, `ADR-0056` unverändert, kein Verweis eines Spec-Stratums abwärts, Kommentare
  in den neuen Dateien beschreiben den Zustand.
- geprüft, ohne Befund: `make gates` Exit 0 (auf dem Arbeitsbaum mit der fremden Kürzung aus F-3).

**Nicht angesehen:** `make image-test` nur gelesen, nicht gefahren; Darstellung von `skipped` in einem CI-Werkzeug; arm64; DoD (Verifier).

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 5 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen:** Zusage weiter als ihre Durchsetzung · Wesentliche Grenze nicht benannt · Gate am Commit rot · Bedingung ohne
Mutation (2×) · Testbeschreibung weiter als Assertion (2×) · Kopplung nicht benannt · Eingabeform im Vertrag nicht benannt.

## Verdikt

**Nicht freigegeben**, bis F-1 bis F-6 geklärt sind. Am Produkt-Code ist kein falsches Ergebnis gefunden; die Befunde liegen im
Handbuch, in den Tests und an einer Tabellenzelle.

---

## Nachprüfung — 2026-12-31

**Gegenstand:** Commit `a6c829dc` gegen `bd07612c`, nur dieser Diff. Derselbe Reviewer-Kontext wie oben; die Korrektur stammt nicht
von ihm. **Messungen:** Binary aus einem eigenen Bau des Commits; 29 Mutationen als Overlay, wieder nur über `internal/cli` und
`internal/hexagon/core`; `make doc-structure`, `make doc-check` und `make verify-observations` in einem frischen Klon.

### Stand der Findings

| ID | Stand | Beleg |
|---|---|---|
| F-1 | behoben | `import-unlisted` bleibt neben `app-impurity` offen, wie das Handbuch jetzt sagt (gemessen); eigener Testfall. Rest: N-1. |
| F-2 | behoben | Beide Fälle in Handbuch und `SPEC-RULE-001` 0.54.1. Gemessen: drei Koordinaten ohne `symbol` ein gedeckter Befund, mit `symbol` einer gedeckt und einer offen, Exit 1. Rest: N-1. |
| F-3 | behoben | `make doc-structure` auf dem Commit Exit 0. |
| F-4 | behoben | Die Mutanten zu (a) und (b) und alle sechs Regeln aus (c) sind rot. Unvollständig war mein Finding: N-2. |
| F-5 | behoben | Alle Mutanten zu (a) bis (e) sind rot. |
| F-6 | behoben | Der Mutant macht `TestExceptions_Limits` rot. Die Ursache lag tiefer als im Finding: Mit der alten Fixture nachgestellt, meldet a-check den Zyklus aus zwei Schichten ohne `Gruppe:`; mit der Wurzel für `web` lautet die Meldung `Gruppe: app, billing, web`, an derselben Fundstelle (gemessen). |
| F-7 | behoben | Der Mutant zu `--print-graph=false` ist rot; Zeile 23 und Kommentar stimmen mit der Tabelle überein. |
| F-8 | behoben | Kopplung am Code benannt. Der Satz begründet `EvaluateShapes`; für `RootFindings` trägt der Ausschluss durch `ok`, den der Absatz davor nennt. Die Abweichung vom Weg der ADR gehört noch in die Closure-Notiz. |
| F-9 | angenommen | Bewusst unverändert; das Ergebnis ist rot. |

### Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | **Zwei neue Handbuch-Sätze sind weiter als das Verhalten.** (a) „Verletzt ein Import zwei Regeln über Schichten …, meldet a-check nur die vorrangige“: Mit `cycles: fail` meldet ein Import, der gegen die Richtung läuft und den Zyklus schließt, `wrong-direction` **und** `cycle`; die Ausnahme für den ersten lässt den zweiten offen, Exit 1 (gemessen). Als Ausnahme von der Regel nennt der Satz nur `import-unlisted`. (b) „Mehrere fremde Koordinaten auf einer Zeile …, die dasselbe `tech`-Muster treffen, sind ohne `symbol` ein gedeckter Befund“: Das gilt für `tech-leak`. In einer Build-Datei der Rolle `app` sind es drei `app-impurity`, drei gedeckte Befunde (gemessen). Beides irrt zur sicheren Seite. | `SPEC-RULE-001` | `docs/user/benutzerhandbuch.md:1160-1163` | ja — die zwei Bäume | Zusage weiter als ihre Durchsetzung |
| N-2 | MEDIUM | **Drei der 17 ausnehmbaren Regeln haben weiter keinen wirkenden Fall:** `lateral-slice`, `port-direction-mismatch`, `port-locality`. Je ein Mutant, der die Regel von der Deckung ausnimmt, überlebt. F-4 (c) nannte sie nicht; das war eine Lücke meines Laufs. Die Commit-Message sagt „je Regel ein gedeckter Fall“, und die neue Regel in `.claude/commands/slice.md` verlangt genau das. | `ADR-0056` Fitness Function; `.claude/commands/slice.md` (`seit slice-245`) | `internal/cli/cli_exceptions_test.go:182` (`TestExceptions_OtherRules`) | ja — drei Mutationen | Bedingung ohne Mutation |
| N-3 | LOW | **Die neue Regel ist an ihrem eigenen Beispiel nicht erfüllbar.** Sie verlangt, die Veränderung „am Befundtext“ zu belegen, und nennt als Beispiel „eine zweite Abweichung kommt hinzu“. `shape-differs` meldet nur die erste Abweichung; Zeile 42 sagt gerade, dass sich der Befund nicht ändert. Der Beleg muss dort anders entstehen, etwa an einem Lauf, in dem die erste Abweichung fehlt. `TestExceptions_Limits` führt für den `shapes`-Teil keinen solchen Beleg. | `SPEC-RULE-001` (`shape-differs`), `ADR-0056` Zeile 42 | `.claude/commands/slice.md:62-64`; `internal/cli/cli_exceptions_test.go` (`TestExceptions_Limits`) | nein | Regel widerspricht ihrem Beispiel |
| N-4 | LOW | **Der Registerbeleg gibt den Report ungenau wieder.** „Zehn weitere aus dem Review überlebten“ führt die Gruppe eines Zyklus mit auf. Dieser Mutant überlebte nur `TestExceptions_Limits`; die Suite war durch `TestCycle_GroupAndCanonicalPath` rot (F-6). Umgekehrt fehlen die sechs Regeln ohne wirkenden Fall aus F-4 (c). Der zweite Beleg nennt die fehlende Auflösungswurzel mit „(Review F-6)“; sie stammt aus der Korrektur, nicht aus dem Finding. Belege sind ab Merge unveränderlich. | F-4, F-6; `v6.13.0` · `regelwerk/modul-06-roadmap.md` §Das Beobachtungs-Register | `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` und `BEO-GATE/testbeschreibung-weiter-als-assertion`, je `evidence/slice-245.md` | nein — Lesen | Beleg gibt seine Quelle ungenau wieder |

### Vorschläge

Unverbindlich, wie oben.

| Finding | Vorschlag |
|---|---|
| N-1 | (a) `cycle` neben `import-unlisted` nennen; (b) auf `tech-leak` einschränken. |
| N-2 | Drei Zeilen in `TestExceptions_OtherRules`. |
| N-3 | „am Befundtext“ durch „an einer Ausgabe, die sich ohne sie anders verhält“ ersetzen oder das Beispiel streichen; im Test ein Lauf, in dem nur die zweite Abweichung steht. |
| N-4 | Zahl und Aufzählung am Report ausrichten, die Herkunft der Ursache trennen. |

### Negativbefunde

- geprüft, ohne Befund: Produktcode — der Diff ändert unter `internal/` außer Tests nur den Kommentar an `exceptionFields`.
- geprüft, ohne Befund: Grenze-Satz und Historie der Spezifikation 0.54.1, CHANGELOG-Verweis.
- geprüft, ohne Befund: `state.md` beider Beobachtungen — Zustand und Anker; die Zahl „vier Belege nach der Regel“ stimmt.
- geprüft, ohne Befund: `make gates` Exit 0.

**Nicht geprüft:** die Zahl „75 Mutationen“ im Registerbeleg. Ein weiterer Mutant, der alle führenden `./` beim Vergleich entfernt,
überlebt; er bildet F-9 ab und ist kein eigener Befund.

### Verdikt der Nachprüfung

**Freigegeben mit Auflage:** N-2 vor der Closure klären (drei Testzeilen) und N-4 vor dem Merge, weil Belege danach einfrieren.
F-1 bis F-8 sind behoben, F-9 ist angenommen. Am Produkt-Code weiter kein falsches Ergebnis.
