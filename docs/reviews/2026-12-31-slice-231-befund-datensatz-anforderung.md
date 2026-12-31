# Review-Report: slice-231 — 2026-12-31

**Review-Art:** Vertrag (Lastenheft, ADR, Spezifikation) — unabhängiger Lauf in frischem Kontext, kein
Selbst-Review. Geprüft gegen Plan, Issues #17 und #18, Hard Rules und den Code, der die Ausgabe heute
erzeugt. Produkt-Code enthält der Gegenstand nicht.

**Gegenstand:** Commit `74c899b0`; Plan `slice-231`, Welle `welle-21`.

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-231`, Folge-Pläne `slice-232` und `slice-233`, GitHub-Issues #17 und #18
- `AC-FA-CONF-003`, `AC-FA-CLI-005`, `AC-FA-CLI-001`, `AC-FA-CLI-004` (Lastenheft 0.41.0)
- `SPEC-RULE-001`, `SPEC-CONF-001`, `SPEC-CLI-001`, `SPEC-DET-001` (Spezifikation 0.53.0), `ARC-005`, `ARC-006`
- `ADR-0055` (`Proposed`)
- `AGENTS.md` §3, `.harness/skills/reviewer.md`
- Code: `internal/hexagon/core/`, `internal/cli/cli.go`, `internal/adapter/driven/report/`, `internal/adapter/driven/config/config.go`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Der Vertrag widerspricht sich, ob eine Kennung die **Zahl** der Befunde ändert. Das Lastenheft sagt, die Zuordnung ändere nicht, „was ein Befund ist“, Spezifikation und ADR sagen zusätzlich, Zusammenfassung bzw. Zählzeilen änderten sich nicht. Beispielzeile 17 und `SPEC-RULE-001` machen aus **einem** Befund **zwei**, sobald zwei `shapes`-Einträge verschiedene `id` tragen. Gemessen an `v0.27.0`: zwei solche Einträge ergeben heute `shape-unlisted: 1`; nach Zeile 17 stünde dort `2`, und `summary.total` im JSON stiege mit. | `AC-FA-CONF-003`, `SPEC-RULE-001`, `SPEC-CLI-001`, `ADR-0055` | `spec/lastenheft.md:1313`; `spec/spezifikation.md:627-628`, `:791-792`; `docs/plan/adr/0055-befund-als-datensatz.md:102`, `:114`, `:208` | ja — Zeile 17 als Test samt Zählzeile | Vertragssätze widersprechen einander |
| F-2 | MEDIUM | Offen ist, auf **welchem** Stand entdoppelt wird. Die ADR ordnet `rule_ids` „nach der Auswertung“ zu; entdoppelt wird heute **in** der Auswertung (`EvaluateShapes`, `EvaluateBuild`, `RootFindings`). Fall: zwei `shapes`-Einträge melden dieselbe Anweisung, einer trägt `id: S-1`, der andere keine, und `{rule: shape-unlisted, id: S-1}` gilt. Nach der ADR-Reihenfolge entstehen zwei **byte-gleiche** Zeilen `[id=S-1 …]`, nach `SPEC-RULE-001` (verschieden nur bei verschiedener Kennung) eine. Keine Beispielzeile trägt den Fall. | `ADR-0055` Punkte 3 und 4, `SPEC-RULE-001` | `docs/plan/adr/0055-befund-als-datensatz.md:101`, `:114`; `spec/spezifikation.md:626-628`; `internal/hexagon/core/shapes.go` (`EvaluateShapes`) | ja — der genannte Fall als Test | Reihenfolge zweier Schritte im Vertrag offen |
| F-3 | MEDIUM | Die Zahlen für Build-Dateien sind nicht eindeutig und nach dem Verweis der ADR falsch umsetzbar. „Nach derselben Regel“ wie `LayerResolutions` geht nicht: Diese Funktion löst das **Symbol** über `targetLayer` auf und kennt vorab aufgelöste Build-Kanten (`Pre`/`Cand`, `importTarget`) nicht. Für `project(":web")` ergäbe sie `resolved_build_dependencies: 0`, obwohl derselbe Lauf daraus `app-impurity` mit Zielschicht `web` meldet. Offen ist auch, ob eine Projektkante **ohne** Modulverzeichnis zählt: Sie wird heute nur ein Hinweis und nie ein `Import`. Keine Beispielzeile nennt eine Zahl aus `scanned`. | `AC-FA-CLI-005` (Prüfmenge), `SPEC-CLI-001`, `ADR-0055` Punkt 6 | `docs/plan/adr/0055-befund-als-datensatz.md:145-148`; `spec/spezifikation.md:807-808`; `internal/hexagon/core/rules.go:603`, `:147`; `internal/hexagon/core/build.go` (`BuildImports`) | ja — Baum mit Build-Kante, JSON-Zahlen | Ausgabe ohne Gegenprobe am erzeugenden Code |
| F-4 | MEDIUM | Mehrere Bedingungen des Vertrags haben **keine** Beispielzeile, obwohl die ADR „je Bedingung eine Mutation“ zusagt. Grün blieben: (a) „mindestens ein genanntes Feld passt“ statt „alle“ — kein Fall, in dem `from` passt und `to` nicht; (b) `rule` beim Zuordnen übergehen — in Zeile 4 passt der Eintrag auch ohne `rule`, Zeile 10 prüft nur das Laden; (c) kein Rückfall auf `rule_ids`, wenn der auslösende `tech`-, `constructs`- oder `shapes`-Eintrag **keine** `id` hat; (d) `id` an `constructs` ohne Wirkung; (e) Anhängsel im Feld `message` von JSON bzw. im `message` des `failure`; (f) doppelter oder unbekannter Schlüssel in `rule_ids`; (g) `--format` neben `--version`, `--print-config`, `--print-graph` (Zeile 16 nennt nur `--print-mk`); (h) Vorrang von `--help`; (i) ungültiges UTF-8; (j) jede `kind` außer `coverage`, samt Fortfall der Abdeckung bei `coverage: fail`. | `ADR-0055` Fitness Function; `AC-FA-CONF-003`, `AC-FA-CLI-005` | `docs/plan/adr/0055-befund-als-datensatz.md:187-208` | ja — die genannten Mutationen | Bedingung ohne Mutation |
| F-5 | MEDIUM | Die ADR sagt fett zu: „Ein Eintrag, der nie passen kann, ist Exit 2“. Aufgezählt und in der Spezifikation festgelegt sind nur drei Fälle. Weitere Einträge passen nach dem Code ebenso nie und **laden**: `{rule: core-impurity, from: app}` (Quelle hat immer Rolle `domain`), `{rule: lateral-adapter, to: domain}`, `{rule: lateral-slice, from: persistence}`, `{rule: forbidden-construct, from: ports}`. Die Liste „**Kein** Fehler“ nennt sie nicht. Mit `Accepted` friert der zu weite Satz ein. | `ADR-0055` Punkt 3; `SPEC-CONF-001`; `harness/rules/mess-regeln.md` | `docs/plan/adr/0055-befund-als-datensatz.md:97-100`; `internal/hexagon/core/rules.go:171-223`; `internal/hexagon/core/lists.go` (`layerListFindings`) | ja — die Einträge laden | Zusage weiter als ihre Durchsetzung |
| F-6 | LOW | Die Architektur kennt die neue Berichtsform nicht: Die Fehlertabelle sagt „Befunde auf stdout, Zusammenfassung auf stderr“ und „Zusammenfassung auf stderr, Exit 0“, `ARC-005` formatiert „Befunde und Zusammenfassung“ (nicht die Hinweise), `ARC-006` zählt die Schalter ohne `--format` auf. Der geänderte `ReportPort` steht auch nicht unter den Konsequenzen der ADR. | `ARC-005`, `ARC-006`; Source Precedence | `spec/architecture.md:75-76`, `:167-168` | nein | Aufzählung hinkt der Vertragsänderung hinterher |
| F-7 | LOW | ADR Punkt 8 widerspricht sich: „alle drei Formen im Report-Adapter“, im nächsten Satz formatiert die Composition Root die Hinweise „für `text` wie heute“. Punkt 4 verlangt für Schichtnamen `oneLine`; es gibt zwei Funktionen dieses Namens mit verschiedener Wirkung (Kern: umkehrbar maskiert; `internal/cli`: Leerraum zusammengezogen). Welche gilt, sagt nur die Spezifikation („wie bei `shape-unused`“). | `ADR-0055` Punkte 4, 8 | `docs/plan/adr/0055-befund-als-datensatz.md:113`, `:184`; `internal/hexagon/core/shapes.go:327`; `internal/cli/cli.go:283` | nein | Entscheidungstext mehrdeutig |
| F-8 | LOW | Zwei Befunde können auch mit Meldung und Anhängsel **denselben** Testnamen tragen: Zwei gleichlautende `constructs`-Einträge melden heute zweimal dieselbe Zeile (gemessen; `SortFindings` nennt das ausdrücklich zulässig). Der Leser, dessentwegen die Namensform gewählt ist, zählt davon nur den ersten. Das Lastenheft schränkt auf „verschiedene Meldungen“ ein; die ADR nennt die Grenze nicht. | `ADR-0055` Punkt 7; `AC-FA-CLI-005` | `docs/plan/adr/0055-befund-als-datensatz.md:178` | ja — zwei gleiche Einträge | Grenze einer Zusage nicht benannt |
| F-9 | LOW | „`odata-recorder` (Go, neun Schichten)“ stimmt nicht: Die Konfiguration deklariert **acht** (`model`, `services`, `ports-inbound`, `ports-outbound`, `ports-support`, `adapters-driving`, `adapters-driven`, `tests`), durch Lesen und durch Zählen der Schlüssel; unverändert seit 2026-11-23. Trägt keine Entscheidung, friert aber mit der ADR ein. | `ADR-0055` Kontext | `docs/plan/adr/0055-befund-als-datensatz.md:30` | ja — Zählung | Zahl im Beleg falsch |
| F-10 | LOW | Die Schema-Absätze von `shapes` und `constructs` zählen ihre Schlüssel abschließend auf, ohne `id`; das Schema-Beispiel zeigt `id` nur als Kommentar. Den Schlüssel findet nur, wer den Absatz zu `rule_ids` liest. | `SPEC-CONF-001` | `spec/spezifikation.md:103`, `:109`, `:110`, `:113` | nein | Aufzählung hinkt der Vertragsänderung hinterher |
| F-11 | INFO | Die `id` am `tech`-Eintrag wirkt nur bei `tech-leak`. Importiert eine `domain`-, `app`- oder `port`-Schicht das Muster, heißt der Befund `*-impurity`, trägt sie nicht, und das Feld Muster ist leer. Zwei Tech-Regeln sind dort über `rule_ids` nicht zu trennen; auswertbar bleibt das Symbol. Als Out-of-Scope benannt und begründet; #18 verlangt „`id:` an `tech`“ ohne diese Einschränkung. | `AC-FA-CONF-003` Out-of-Scope; Issue #18 | `spec/lastenheft.md` (`AC-FA-CONF-003`); ADR-Beispielzeile 7 | nein | Vertrag enger als der gemeldete Bedarf, benannt |
| F-12 | INFO | Nicht festgelegt sind `--format` zweimal (`--format json --format text`: im Flag-Parser gewinnt der letzte) und „neben“ bei `--print-mk=false`. Für `--version` ist die Wertform festgelegt, für `--format` nicht. | `SPEC-CLI-001` | `spec/spezifikation.md:795-798` | ja — die zwei Aufrufe | Eingabeform im Vertrag nicht benannt |
| F-13 | INFO | Die CHANGELOG-Rubrik „Vertrag, noch nicht umgesetzt“ hat keinen Vorgänger. Sie ist ehrlich; ein Release zwischen `slice-231` und `slice-233` trüge sie nach außen. | Konvention | `CHANGELOG.md:9` | nein | Rubrik ohne Vorbild |

## Vorschläge

Vom Auftrag verlangt und unverbindlich; der Skill sieht sie nicht vor, der Implementer entscheidet.

| Finding | Vorschlag |
|---|---|
| F-1 | Entweder die Entdoppelung an den vier heutigen Feldern lassen (dann festlegen, wessen `id` gilt, etwa die des zuerst deklarierten Eintrags) und Zeile 17 ändern, oder die Ausnahme an allen vier Stellen nennen, zuerst im Lastenheft. Die erste Fassung hält die Zusage aus #18 ohne Ausnahme. |
| F-2 | Einen Satz: entdoppelt wird nach der Zuordnung, über den fertigen Befund — oder, mit der ersten Fassung zu F-1, davor. Dazu die Beispielzeile. |
| F-3 | Zählen „wie die Regeln das Ziel bestimmen“ (`importTarget`), und festlegen, ob Kanten ohne Modulverzeichnis zählen. Beispielzeile mit einer aufgelösten, einer unaufgelösten Projektkante und einer Koordinate. |
| F-4 | Zeilen für (a) bis (j) ergänzen; (a) bis (e) vor `slice-232`. |
| F-5 | Den Satz auf die drei Fälle beschränken und „ein Eintrag, dessen Rolle die Regel ausschließt, lädt“ zur Kein-Fehler-Liste nehmen. |
| F-6 | Architektur mit diesem Slice oder benannt mit `slice-233` nachziehen. |
| F-7 bis F-9 | Vor `Accepted` im Text richtigstellen. |
| F-10 | `id` in den drei Absätzen nennen, mit Verweis auf `rule_ids`. |

## Messungen

Image `v0.27.0` aus `a-check.mk`, `linux/amd64`, ohne Netz, an eigenen kleinen Bäumen. **Nicht** gemessen:
die neue Ausgabe (es gibt keinen Code), `make gates`/`make verify` (vom Auftraggeber als grün gemeldet,
nicht wiederholt), die Zahl der „neun geprüften Konsumenten-Konfigurationen“, die fünf eingebauten Verstöße
an `odata-recorder` und das Anzeige-Verhalten eines CI-Lesers.

| Lauf | Ergebnis |
|---|---|
| zwei `shapes`-Einträge, dieselbe Datei, dieselbe Anweisung | **ein** Befund, `shape-unlisted: 1` (F-1) |
| zwei gleichlautende `constructs`-Einträge | **zwei** byte-gleiche Zeilen, `construct-leak: 2` (F-8) |
| `a-check /src --format json` | scannt, Klartext, Exit 1 — wie die ADR sagt |
| `--help --bogus` / `--bogus --help` / `--print-mk --version` | Exit 0 / Exit 2 / Exit 2 — trägt „`--help` geht vor“ |
| `project(":web")` zweimal auf einer Zeile, dazu `project(":nix")` ohne Modul | ein `app-impurity`, ein Build-Hinweis; `:nix` ist kein Import (F-3) |
| `domain` importiert ein `tech`-Muster; `persistence` ebenso; Datei ohne Schicht ebenso | `core-impurity`; `lateral-adapter`; `tech-leak` — Meldungen ohne Schicht, wie die ADR sagt |
| GitLab, Unit test reports, gelesen 2026-12-31 | gleiche Testnamen: nur der erste; `system-out` nur am Testfall; `file` am Testfall — wie zitiert |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Feld-Tabelle gegen jede `Finding`-Stelle im Kern: alle 19 Regelnamen vorhanden, in ADR und Spezifikation gleich; kein Feld mit `—`, das die Regel füllen könnte; `from`/`to`-Verbote (Exit 2) treffen genau `shape-unused`, `layer-unassigned`, `root-unmatched` bzw. dazu die Regeln ohne Ziel | geprüft, ohne Befund |
| `cycle`: Fundstelle ist die erste Kante, ihre Quellschicht ist die erste Schicht des Zyklus; `implements`: Schichten aus `declFindings`; `tech-leak` unter `composition_root`: kein Ziel berechnet | geprüft, ohne Befund |
| Übrige Bestandsaussagen der ADR: Sortierung, Ort der Entdoppelung, sieben Hinweise samt Reihenfolge und Kürzung, Bedingung der Auflösungs-Diagnose, drei Listen aus `PortScopeAcks`, `layerMatches`, Flag-Parser | geprüft, ohne Befund |
| `d-check` und `pg-change-feed`: Schichtname `app` neben weiteren Schichten derselben Rolle | geprüft, ohne Befund |
| Beispielzeilen 1–16 gegen die Regel-Reihenfolge des Codes durchgespielt | geprüft, ohne Befund außer F-4 |
| Klartext ohne Kennung byte-gleich: die neuen Felder trennen keine heute entdoppelten Befunde (Symbol und Muster stehen umkehrbar in der Meldung; das Muster von `shape-unused` ohne Zeilenenden) | geprüft, ohne Befund |
| YAML-Eingabe: Zahl, leer, `null`, Alias, doppelter Schlüssel — umsetzbar mit rohem Knoten wie bei `implements`; `KnownFields` erreicht handdekodierte Objekte nicht, der Vertrag verlangt die Prüfung ausdrücklich | geprüft, ohne Befund außer F-4 (f) |
| JSON und JUnit: Maskierung, U+FFFD, XML-Zeichen, Totalordnung über alle Felder, keine Zeit- oder Host-Angabe; Exit 2 mit leerem stdout (heute liegt jeder Exit-2-Weg vor der ersten Ausgabe) | geprüft, ohne Befund |
| Issues #17 und #18: jeder Wunsch hat einen Vertragssatz; „Kanten“ heißt „aufgelöste Importe“, begründet; Bindung an einen Konsumenten durch Rollen, Regeln ohne Kotlin-Bezug und den `d-check`-Fall aufgelockert | geprüft, ohne Befund außer F-11 |
| Verworfene Vorschläge des Plans (Schicht vor Rolle als Vorrang, JUnit je Regel) sind in der ADR begründet | geprüft, ohne Befund |
| Hard Rules §3.3 bis §3.7: `Proposed` bis zum Review, Index-Zeile, keine ADR-, Slice- oder Commit-Verweise in den Spec-Straten, keine Chronik in Zustandsfeldern, keine erfundene Kennung | geprüft, ohne Befund |
| `AC`-Form, Anker, Versions-Bump und Historie in beiden Spec-Dateien, Lastenheft-Stand in der Release-Anleitung | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 4 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Vertragssätze widersprechen einander · Reihenfolge zweier Schritte im
Vertrag offen · Ausgabe ohne Gegenprobe am erzeugenden Code · Bedingung ohne Mutation · Zusage weiter als
ihre Durchsetzung · Aufzählung hinkt der Vertragsänderung hinterher · Entscheidungstext mehrdeutig · Grenze
einer Zusage nicht benannt · Zahl im Beleg falsch · Vertrag enger als der gemeldete Bedarf, benannt ·
Eingabeform im Vertrag nicht benannt · Rubrik ohne Vorbild

## Verdikt

**Blockierend:** ja — F-1 vor `Accepted`; F-2 bis F-5 ebenfalls vorher zu klären, weil die ADR danach
unveränderlich ist und `slice-232` die Tabellen als Testtabellen übernimmt. Die Richtung der Entscheidung
(Felder am Befund, Anhängsel nur mit Kennung, `--format`) trägt; kein Finding stellt sie in Frage.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure
§7. Der Report ersetzt keine Verifikation — DoD und Spec prüft der Verifier separat.

## Nachprüfung — 2026-12-31

**Gegenstand:** `74c899b0..b090ca2a`, nur die Korrekturen zu den Findings oben; derselbe Reviewer-Kontext wie
der Erstlauf. ADR, Lastenheft, Spezifikation und Architektur (0.7.0) gegeneinander gelesen, die Beispielzeilen
17 bis 29 gegen den Code. Kein neuer Volllauf.

| Finding | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Lastenheft, Spezifikation, ADR Punkt 3 und Zeile 17 sagen dasselbe: eine Kennung ändert die Zahl der Befunde nicht |
| F-2 | behoben | Reihenfolge steht: entdoppeln, dann zuordnen; Zeile 18 trägt den Fall. Neue Lücke der Zeilen 17 und 18: N-1 |
| F-3 | behoben | `importTarget` und `BuildImports` benannt, Kante ohne Modul zählt nicht; Spezifikation gleich. Zeile 29 an einem gleich gebauten Baum mit `v0.27.0` nachgestellt: die Projektkante auf `web` löst auf (`app-impurity`), `:nix` ist nur ein Hinweis, der externe Import und die Koordinate lösen nicht auf |
| F-4 | behoben | (a) bis (j) stehen in den Zeilen 19 bis 24 und 26 bis 28; jede ist nach dem Code erreichbar |
| F-5 | behoben | Zusage auf drei Fehler beschränkt, Rollen-Ausschluss unter „Kein Fehler“ in ADR und Spezifikation, Zeile 25 |
| F-6 | behoben | `ARC-005`, `ARC-006`, Fehlertabelle und die Konsequenz zum `ReportPort` stimmen mit ADR Punkt 8 überein |
| F-7 | behoben | Aufteilung und das gemeinte `oneLine` eindeutig |
| F-8 | behoben | Grenze steht an Punkt 7 |
| F-9 | behoben | acht Schichten |
| F-10 | behoben | `id` in den Absätzen zu `tech`, `constructs` und `shapes` |
| F-12 | behoben | `=false` und Wiederholung festgelegt; Rest siehe N-2 |

F-11 und F-13 bleiben nach Entscheidung des Implementers stehen; beide sind INFO.

**Neue Findings**

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | „Es bleibt der Befund des **zuerst deklarierten** Eintrags“ ist durch keine Beispielzeile belegt. In Zeile 17 (`S-1` vor `S-2`) und in Zeile 18 (ohne `id` vor `S-2`) ist der zuerst deklarierte zugleich der nach Kennung kleinste. Eine Umsetzung, die mit der verlängerten Totalordnung aus `SPEC-DET-001` (Kennung nach der Meldung) sortiert und dann den ersten Nachbarn behält, besteht beide Zeilen und liefert bei `S-2` vor `S-1` das Falsche. Der Fall liegt nahe: `EvaluateShapes` sortiert heute vor dem Entdoppeln, und zwar mit `sort.Slice`, das gleiche Schlüssel nicht in Eingabe-Reihenfolge hält. | `ADR-0055` Fitness Function; `SPEC-RULE-001`, `SPEC-DET-001` | `docs/plan/adr/0055-befund-als-datensatz.md` Beispielzeilen 17, 18; `spec/spezifikation.md:627-629`; `internal/hexagon/core/rules.go` (`sortFindings`) | ja — die genannte Mutation | Bedingung ohne Mutation |
| N-2 | INFO | `--format xml --format json` ist zweideutig: „ein anderer Wert“ ist Exit 2, „gilt der letzte Wert“ macht den Aufruf gültig. | `SPEC-CLI-001` | `spec/spezifikation.md:795-800` | ja — der Aufruf | Eingabeform im Vertrag nicht benannt |

**Vorschlag zu N-1** (unverbindlich): in Zeile 17 die Kennungen tauschen — `S-2` zuerst deklariert, `S-1` danach,
erwartet `S-2`.

**Negativbefund:** Die Korrekturen führen zwischen ADR, Lastenheft, Spezifikation und Architektur keinen neuen
Widerspruch ein; kein Abwärtsverweis in den Spec-Straten.

**Verdikt der Nachprüfung:** F-1 bis F-10 und F-12 sind behoben, die Entscheidung selbst ist widerspruchsfrei.
Vor `Accepted` bleibt N-1 zu klären, weil die Beispieltabelle danach einfriert; es ist eine Änderung an einer
Tabellenzeile und braucht keinen weiteren Review-Lauf.
