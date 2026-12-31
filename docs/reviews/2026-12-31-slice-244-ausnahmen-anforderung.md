# Review-Report: slice-244 — 2026-12-31

**Review-Art:** Vertrag (Lastenheft, ADR, Spezifikation) — unabhängiger Lauf in frischem Kontext, kein
Selbst-Review. Geprüft gegen Plan, Issue #13, Hard Rules und den Code, der die Ausgabe heute erzeugt.
Produkt-Code enthält der Gegenstand nicht.

**Gegenstand:** Commit `5e143e8d`; Plan `slice-244`, Welle `welle-22`.

**Skill:** `.harness/skills/reviewer.md` @ `5e143e8d` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-244`, Folge-Plan `slice-245`, Welle `welle-22`, GitHub-Issue #13
- `AC-FA-CONF-004`, `AC-FA-CONF-003`, `AC-FA-CLI-001`, `AC-FA-CLI-005`, `AC-QA-01` (Lastenheft 0.42.0)
- `SPEC-CONF-001`, `SPEC-RULE-001`, `SPEC-CLI-001`, `SPEC-DET-001` (Spezifikation 0.54.0)
- `ADR-0056` (`Proposed`), `ADR-0055` (`Accepted`)
- Code: `internal/cli/cli.go`, `internal/adapter/driven/report/`, `internal/adapter/driven/config/config.go`, `internal/hexagon/core/`

**Messungen:** am publizierten Bild `v0.28.0`, `--network none`, an selbst gebauten Kleinbäumen (Kotlin, Go,
Gradle-Build-Datei, `shapes`). Sie zeigen, welche Befunde **heute** entstehen. Dass eine Ausnahme sie deckt,
ist aus dem Vertrag abgeleitet, nicht gemessen: Umgesetzt ist sie nicht.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | **Falsch grün durch die Entdoppelung.** Gedeckt wird „nach der Auswertung aller Regeln“; an Build-Dateien ist dann schon entdoppelt, über Pfad, Zeile, Regel und Meldung **ohne** Symbol, und die Meldung von `tech-leak` nennt das Symbol nicht. Fall: `dependencies { implementation("org.evil:aaa:1"); implementation("org.evil:bbb:1") }` auf einer Zeile. Gemessen: **ein** Befund mit `symbol` `org.evil:aaa`, `bbb` steht nirgends. Mit `symbol: org.evil:aaa` in der Ausnahme: gedeckt, Exit 0, der Verstoß `bbb` ungenehmigt und unsichtbar. Das bricht `AC-FA-CONF-004` Boundary (Symbol). Umgekehrt trifft `symbol: org.evil:bbb` nie und ergibt `exception-unused`, obwohl der Verstoß da ist. Bisher war der Verlust harmlos, weil der verbleibende Befund den Lauf rot hielt. Weder Vertrag noch Tabelle erwähnen die Entdoppelung. | `AC-FA-CONF-004`, `SPEC-RULE-001`, `ADR-0056` Punkte 1 und 4 | `docs/plan/adr/0056-befristete-ausnahmen.md:88`; `spec/spezifikation.md:644`; `internal/hexagon/core/build.go` (`EvaluateBuild`); `internal/hexagon/core/shapes.go` (`dedupeFindings`) | ja — der Fall als Test | Reihenfolge zweier Schritte im Vertrag offen |
| F-2 | HIGH | **Ein Befund steht bei mehreren Regeln für mehr als einen Verstoß; die Ausnahme deckt den Rest mit, und die Zahl der gedeckten steigt nicht.** Gemessen, jeweils unveränderte Befundzahl nach einem zweiten Verstoß: `shape-differs` meldet nur die **erste** Abweichung (`b()`→`x()`; danach zusätzlich `c()`→`evil()`: dieselbe eine Zeile, byte-gleich); `forbidden-construct` nur den ersten Treffer je Muster und Datei; `cycle` einen Befund je Gruppe (kommt `web` hinzu, bleibt es ein Befund an `a0/a.go:3`, nur die Meldung wächst um `Gruppe: …`). Nach dem Vertrag bleibt der Lauf mit Ausnahme grün. Die ADR nennt als Gegenmittel, „die Zahl der gedeckten Befunde steht in jeder Berichtsform“ und die enge Form „eine Datei, ein `symbol`“ — beides versagt hier: Die Zahl bleibt gleich, und `symbol` ist an diesen Regeln Exit 2. | `ADR-0056` Konsequenzen; Issue #13 („bewusst hinnehmen“) | `docs/plan/adr/0056-befristete-ausnahmen.md:197-199`; `internal/hexagon/core/shapes.go` (`firstDifference`); `internal/hexagon/core/cycles.go` (`CycleFindings`); `internal/hexagon/core/lists.go` (`layerListFindings`) | ja — zwei Läufe je Regel | Zusage weiter als ihre Durchsetzung |
| F-3 | MEDIUM | **Erst-Treffer verdeckt einen Verstoß gegen eine andere Regel.** Ein Import trägt höchstens einen Befund der Kette. Gemessen: Eine Adapter-Datei importiert `x/pers/sql`, das zugleich ein `tech`-Muster außerhalb der Zone trifft; gemeldet wird nur `lateral-adapter`. Eine Ausnahme für `lateral-adapter` nimmt damit den `tech-leak` stillschweigend mit, Exit 0. „Alle Regeln laufen unverändert“ stimmt, sagt aber nicht, dass nur die erste urteilt. Als Konsequenz oder Grenze steht das nirgends. | `ADR-0056` Punkt 1, Konsequenzen; `SPEC-RULE-001` | `docs/plan/adr/0056-befristete-ausnahmen.md:46`; `internal/hexagon/core/rules.go` (`ruleFor`, `lateralRule`) | ja — der genannte Baum | Wesentliche Grenze in der ADR nicht benannt |
| F-4 | MEDIUM | **`construct-leak`, `forbidden-construct` und `root-unmatched` lassen sich nicht auf den einzelnen Verstoß eingrenzen.** Gemessen: Zwei `constructs`-Einträge (`Thread.sleep`, `Runtime.exec`) melden zwei Befunde in **einer** Datei; das Feld Symbol ist leer, unterscheidbar sind sie im Datensatz nur über Muster. Eine für `Thread.sleep` genehmigte Ausnahme deckt `Runtime.exec` mit. Ebenso zwei `roots` ohne Datei: beide Befunde an `.a-check.yml`, eine Ausnahme deckt jeden, auch künftigen — also genau die Prüfung, dass die Auflösung nicht blind ist. Weder unter „Im Detail verworfen“ noch im Out-of-Scope steht, warum das Muster nicht ansprechbar ist. | `AC-FA-CONF-004`, `ADR-0056` Punkt 2 | `docs/plan/adr/0056-befristete-ausnahmen.md:74`, `:186-191`; `internal/hexagon/core/rules.go` (`constructFindings`) | ja — JSON-Bericht des Baums | Wesentliche Grenze in der ADR nicht benannt |
| F-5 | MEDIUM | **Beispielzeile 3 widerspricht dem Vertragssatz, den sie belegen soll.** `symbol` vergleicht „genau“. Zeile 3 deckt mit `symbol: Repo`; das Feld Symbol eines Adapter-Imports ist aber das ganze Import-Symbol (gemessen: `x/pers/Repo`; in der ADR selbst `dev.example.adapters.persistence.JdbcOrderRepository`). Wörtlich ergäbe Zeile 3 zwei offene Befunde und `exception-unused`; als Testtabelle gelesen legt sie einen Vergleich am Ende des Symbols nahe. Zeilen 25 und 26 hängen daran. Keine Zeile prüft einen Beinahe-Treffer (`…Repo` gegen `…RepoFactory`): Teilstring statt Gleichheit bliebe grün. | `ADR-0056` Punkt 2 und Tabelle; `SPEC-RULE-001` | `docs/plan/adr/0056-befristete-ausnahmen.md:74`, `:146`, `:168-169` | ja — Zeile 3 wörtlich | Beispiel widerspricht Vertragssatz |
| F-6 | MEDIUM | **Bedingungen ohne Beispielzeile.** Grün blieben: (a) Ausgabe „erst offene, dann gedeckte“ statt Totalordnung — in Zeilen 3 und 4 steht der offene Befund (`Db.kt`) ohnehin vor dem gedeckten (`Leak.kt`), in Zeile 9 sortiert `.a-check.yml` ohnehin vor `app/`, in den übrigen sind alle gedeckt oder alle offen; gilt für Klartext und JUnit; (b) `symbol: ""` oder `ref: ""` wie fehlend behandelt — Zeile 12 nennt nur Pflichtfelder, und ein leeres `symbol` als „kein Symbol“ **weitet** die Ausnahme still; (c) Zählzeile je Regel und `summary.rules` zählen gedeckte mit — die Tabelle nennt nur `gesamt` und `summary.total`; (d) ein ungültiger Wert vor einem gültigen (`--today heute --today 2027-01-31`) — Zeile 30 hat zwei gültige; (e) `--today` neben `--print-config` und `--print-mk`; (f) `symbol` an `shape-differs`, `shape-unused`, `root-unmatched` und umgekehrt das **Laden** an den neun Regeln mit Symbol, die keine Zeile nennt (gezählt: elf tragen eines, `app-impurity` und `tech-leak` kommen vor); (g) `status` `expired` und `unused` sowie `entries` in Deklarationsreihenfolge; (h) die Uhr wird ohne `exceptions` nicht gelesen; (i) die `exceptions`-Zeile als letzte des `system-out`; (j) Fundzeile des Eintrags bei mehreren Einträgen. | `ADR-0056` Fitness Function („je Bedingung eine Mutation“) | `docs/plan/adr/0056-befristete-ausnahmen.md:142-175` | ja — die genannten Mutationen | Bedingung ohne Mutation |
| F-7 | MEDIUM | **Stehengebliebene Sätze widersprechen dem neuen Vertrag.** `AC-FA-CLI-005`: „Das JUnit-Dokument trägt je Befund einen fehlgeschlagenen Testfall“ — ein gedeckter Befund ist `skipped`; rangmäßig gewinnt das Lastenheft. `AC-FA-CLI-001`: `0` heißt „kein Befund“, nur bei `1` steht die Ausnahme. `SPEC-RULE-001`, Einleitung: „≥ 1 Befund ⇒ Exit-Code 1“, 60 Zeilen später „≥ 1 **offener** Befund“. `SPEC-CLI-001`: JSON-Schlüssel „**alle immer vorhanden**“ gegen `exceptions` „nur vorhanden, wenn …“; `failures` ist „Zahl der Befunde“. | `AC-FA-CLI-005`, `AC-FA-CLI-001`, `SPEC-RULE-001`, `SPEC-CLI-001` | `spec/lastenheft.md:1015`; `spec/spezifikation.md:585`, `:833`, `:859` | nein — Lesen | Vertragssätze widersprechen einander |
| F-8 | LOW | **Zwei Lesarten bei Werten.** (a) `scope: "./app/**"`: Steht im Bericht und in der Meldung von `exception-unused` der geschriebene oder der gekürzte Glob? „`./` entfällt“ und „JSON roh“ zeigen in verschiedene Richtungen. (b) `expires: *frist`: In der ADR gilt „ein Alias zählt nicht“ für „jeden anderen Wert“, in der Spezifikation steht der Halbsatz im Satz „Außer `expires`“; ein gemeinsames Fristdatum per Anker ist naheliegend. (c) „Leerraum“: Die Spezifikation definiert ihn für `shapes` als ASCII-Menge, `oneLine` der CLI zieht jeden Unicode-Leerraum zusammen; `owner` aus einem geschützten Leerzeichen ist je nach Lesart gültig oder leer. | `SPEC-CONF-001`, `ADR-0056` Punkte 2 und 9 | `spec/spezifikation.md:124`; `docs/plan/adr/0056-befristete-ausnahmen.md:71-78`, `:136-137`; `internal/cli/cli.go` (`oneLine`) | ja — je ein Test | Eingabeform im Vertrag nicht benannt |
| F-9 | LOW | **`--today` erbt von `--format` nicht alles, was dort geregelt ist.** Für `--format` steht, dass ein auf `false` gesetzter Schalter als nicht angegeben zählt und `--help` vorgeht; für `--today` fehlt beides. `--today 2027-01-01 --print-graph=false /src` ist damit Exit 2 oder ein Scan. | `SPEC-CLI-001` | `spec/spezifikation.md:816-821` | ja — der Aufruf | Eingabeform im Vertrag nicht benannt |
| F-10 | LOW | **Abweichung von einer `Accepted`-ADR ohne Kopf-Kennzeichen.** Punkt 7 weicht erklärt von `ADR-0055` Punkt 6 ab („alle Schlüssel sind immer da“), Punkt 8 unerklärt von deren Punkt 7 (je Befund ein Testfall mit `failure`). Der Kopf führt `ADR-0055` nur unter `Bezug`; wer dort liest, findet keinen Hinweis, und der Index sagt es auch nicht. | `AGENTS.md` §3.5 | `docs/plan/adr/0056-befristete-ausnahmen.md:6`, `:127-134` | nein | Bezug unvollständig |
| F-11 | LOW | **Beispielzeile 18 lässt die Voraussetzung weg.** Ein Root ohne Datei ergibt nur mit `strict: true` einen Befund (gemessen: ohne den Schalter 0 Befunde, mit ihm einer je Eintrag). Ohne ihn ist das Ergebnis der Zeile `exception-unused`, Exit 1 statt 0. | `ADR-0056` Tabelle, `SPEC-CONF-001` | `docs/plan/adr/0056-befristete-ausnahmen.md:161` | ja — beide Läufe | Beispiel widerspricht Vertragssatz |
| F-12 | INFO | Die Meldung von `exception-expired` enthält `owner` und `reason`. Ändert ein Team die Begründung, ändert sich der JUnit-Testname; die ADR begründet das Weglassen des Stichtags genau mit stabilen Testnamen. Anders als der Stichtag ändert sich die Begründung nur mit einem Commit. | `ADR-0056` Punkt 5 | `docs/plan/adr/0056-befristete-ausnahmen.md:94-96` | nein | Grenze einer Zusage nicht benannt |
| F-13 | LOW | Die Architektur kennt die Uhr nicht: `ARC-006` nennt die Schalter mit `--format`, aber weder `--today` noch, dass die Composition Root das Systemdatum liest und dem Kern als Wert gibt; die Zeile „Kein Befund“ → Exit 0 der Fehlertabelle deckt den gedeckten Befund nicht. Die Uhr ist die erste Eingabe außerhalb von Baum, Konfiguration und Schaltern. | `ARC-006`; `ADR-0056` Punkt 3 | `spec/architecture.md:76`, `:167-168` | nein | Aufzählung hinkt der Vertragsänderung hinterher |

## Vorschläge

Vom Auftrag verlangt und unverbindlich; der Skill sieht sie nicht vor, der Implementer entscheidet.

| Finding | Vorschlag |
|---|---|
| F-1 | Vor der Entdoppelung decken oder das Symbol in den Vergleich der Entdoppelung nehmen, sobald `exceptions` steht. Das Zweite ändert die Befundzahl nur mit dem Block und hält „ohne `exceptions` byte-gleich“. Eine Regel reicht: Ein zusammengefasster Befund ist nur gedeckt, wenn jeder zusammengefasste gedeckt ist. Dazu die Beispielzeile. |
| F-2 | Entweder für `shape-differs`, `cycle` und `forbidden_constructs` benennen, dass die Ausnahme die ganze Datei bzw. Gruppe freigibt, und den Satz über die Zahl einschränken; oder die Ausnahme an diesen Regeln an die Meldung binden. Mindestens Konsequenz, Handbuch-Auftrag an `slice-245` und je eine Beispielzeile. |
| F-3 | Als Konsequenz in die ADR, mit dem Fall `lateral-adapter` vor `tech-leak`; Beispielzeile dazu. |
| F-4 | Ein optionales Feld `pattern` neben `symbol`, nach derselben Regel (nur wo die Regel es füllt) — oder die Grenze mit Begründung ins Out-of-Scope. |
| F-5 | In Zeile 3 das volle Symbol schreiben; Zeile für einen Beinahe-Treffer ergänzen. |
| F-6 | Zeilen für (a) bis (j); (a), (b) und (c) zuerst. Für (a) genügt eine Ausnahme auf `Db.kt` statt `Leak.kt`. |
| F-7 | Die fünf Sätze nachziehen, zuerst `AC-FA-CLI-005`. |
| F-8, F-9 | Je einen Halbsatz in der Spezifikation. |
| F-10 | Im Kopf nennen, welche Punkte von `ADR-0055` ergänzt werden. |
| F-11 | `strict: true` in die Zeile. |
| F-13 | Mit diesem Slice oder benannt mit `slice-245` nachziehen. |

## Beispieltabelle, Zeile für Zeile

| Zeilen | Ergebnis |
|---|---|
| 1, 2, 4–9 | Ergebnis folgt aus dem Vertrag; Grenztag, Regel, Glob, Vorrang und Ablauf sind ergebnisrelevant. Zeile 8 trennt „zuerst deklariert“ von „engster Glob“, Zeile 9 „gültig“ von „zuerst deklariert“. |
| 3, 25, 26 | F-5; die Zahlen in 25 und 26 stimmen unter der gemeinten Lesart. |
| 10, 11 | stimmt; je Wert eine eigene Bedingung. |
| 12–17 | stimmt; Lücken F-6 (b), (f). |
| 18 | F-11. |
| 19 | stimmt mit `cycleFinding` (Fundstelle ist die erste Kante); Lücke F-2. |
| 20–24 | stimmt; 20 setzt voraus, dass `cmd/x` nicht unter `composition_root` mit `allow` liegt, 22 prüft die Reihenfolge der Anhängsel. |
| 27–32 | stimmt; Lücken F-6 (d), (e), (h). |

## Negativbefunde

- geprüft, ohne Befund: **Tabelle „Gelesen gegen den Code“** — alle neun Zeilen an `scan`, `exitCode`, `reportText`, `reportJSON`, `reportJUnit`, `EvaluateShapes`, `ruleLayers`, `oneLine` nachgelesen; kein `time`-Import in `internal/` und `cmd/` (Textsuche).
- geprüft, ohne Befund: **„Gemessen“** — `exceptions` und `--today` vor dem Pfad Exit 2, `/src --today …` scannt und endet mit dem Exit-Code des Scans (gemessen). `2027-02-30` und `2027-02-29` kommen als `!!str` an (gemessen: als `id` in `rule_ids` laden sie); `2027-01-31`, `2027-1-31`, `20270131`, `2027-01-31T00:00:00Z` sind kein `!!str` (gemessen). Welchen anderen Typ sie tragen, ist **nicht** gemessen.
- geprüft, ohne Befund: **Konsumenten-Bestand** — keine `.a-check.yml` unter `/Development` bis Tiefe 4 führt `exceptions` auf oberster Ebene (Textsuche).
- geprüft, ohne Befund: **Regeln ohne Symbol** — die Liste der ADR deckt sich mit der Feld-Tabelle und mit den Stellen, die `Symbol` setzen; `port-impurity` trägt es nur beim Import, „tragen können“ ist richtig formuliert.
- geprüft, ohne Befund: **Kennungen und Sortierung** — Deckung vor Kennung ändert kein Ergebnis, weil `AssignIDs` nur `ID` schreibt; die Totalordnung bleibt total.
- geprüft, ohne Befund: **Trennung abgelaufen/ungenutzt**, Deckung bei mehreren Einträgen, Selbstbezug der zwei neuen Regeln.
- geprüft, ohne Befund: **Hard Rules** — `ADR-0056` ist `Proposed`, Index und CHANGELOG nachgezogen, kein Verweis eines Spec-Stratums auf ADR oder Slice in den neuen Absätzen, keine Lockerung eines Gates.
- geprüft, ohne Befund: **Abgleich mit #13** — jeder Wunsch ist aufgenommen oder mit Grund ausgeschlossen (`exceptions_forbidden`).
- geprüft, ohne Befund: `make doc-check` Exit 0 vor Anlage dieses Reports.

**Nicht angesehen:** `make gates` als Ganzes; das Verhalten eines CI-Werkzeugs bei `skipped`; DoD (Verifier).

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 5 |
| LOW | 5 |
| INFO | 1 |

**Finding-Klassen:** Reihenfolge zweier Schritte im Vertrag offen · Zusage weiter als ihre Durchsetzung ·
Wesentliche Grenze in der ADR nicht benannt (2×) · Beispiel widerspricht Vertragssatz (2×) · Bedingung ohne
Mutation · Vertragssätze widersprechen einander · Eingabeform im Vertrag nicht benannt (2×) · Bezug
unvollständig · Grenze einer Zusage nicht benannt · Aufzählung hinkt der Vertragsänderung hinterher.

## Verdikt

**Nicht freigegeben.** F-1 und F-2 sind Fälle, in denen ein nicht genehmigter Verstoß das Gate grün lässt; F-1 bricht
ein Akzeptanzkriterium des eigenen Vertrags. Beide gehören vor `Accepted`, ebenso F-3 bis F-7, weil Tabelle und
Konsequenzen danach unveränderlich sind.

---

## Nachprüfung — 2026-12-31

**Gegenstand:** Commit `2f03b0d0` gegen `5e143e8d`. Derselbe Reviewer-Kontext wie oben; die Korrektur stammt nicht von
ihm. **Messungen** wieder am Bild `v0.28.0`: Sie zeigen die heutigen Befunde, nicht das Verhalten einer Ausnahme.

### Stand der Findings

| ID | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Deckung vor Entdoppelung in ADR Punkt 1, `SPEC-RULE-001` und `AC-FA-CONF-004`; Zeile 33. Folgen: N-1, N-2. |
| F-2 | behoben | als Grenze in Lastenheft (Out-of-Scope), Spezifikation und Konsequenzen benannt; Zeilen 41, 42 entsprechen den Messungen des ersten Laufs. |
| F-3 | behoben | Konsequenz und Zeile 43; entspricht der Messung. |
| F-4 | behoben | `pattern`; `root-unmatched` nicht mehr ausnehmbar. Begründung teils falsch: N-3. |
| F-5 | behoben | Zeile 3 mit vollem Symbol, Zeile 34 mit zwei Beinahe-Treffern. |
| F-6 | behoben bis auf einen Rest | (a) 35, (b) 37, (d) 38, (e) 29, (f) 15, (g), (i), (j) 39, (h) 40. (c): JSON in Zeile 25; im Klartext nennt keine Zeile mit **gedecktem** Befund die Zählzeile je Regel — Zeile 2 hat nur offene. |
| F-7 | behoben | alle fünf Sätze. |
| F-8 | behoben | (a) gekürzt überall, (b) Alias nirgends, (c) Unicode. |
| F-9 | teilweise | `--print-*=false` und `--help` geregelt; `--version=false` nicht: N-6. |
| F-10 | behoben | Feld `Ergänzt` mit den drei Punkten. |
| F-11 | entfallen | Zeile 18 ist jetzt Exit 2. |
| F-12 | behoben | in Punkt 5 benannt. |
| F-13 | behoben | `ARC-006` und beide Zeilen der Fehlertabelle. |

### Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | **Der offene Verstoß verschwindet im Testbericht.** Zeile 33 erzeugt zwei Testfälle mit gleichem `classname`, `name` und `file`: Die Meldung nennt das Symbol nicht. In der Totalordnung steht `aaa` (gedeckt, `skipped`) vor `bbb` (offen, `failure`). Nach dem in `ADR-0055` zitierten Leser zählt bei gleichen Namen nur der erste Testfall; angezeigt würde der übersprungene, der Fehler fiele weg. Auch im Klartext stehen dann zwei bis auf das Anhängsel gleiche Zeilen, ohne dass eine sagt, **welche** Koordinate offen ist. Der Exit-Code bleibt 1. `ADR-0055` benennt gleiche Namen nur für zwei `failure`, wo nichts verloren geht. | `ADR-0056` Punkte 1 und 8, `ADR-0055` Kontext | `docs/plan/adr/0056-befristete-ausnahmen.md:150-155`, `:196` | ja — Zeile 33 als `junit` | Grenze einer Zusage nicht benannt |
| N-2 | MEDIUM | **Offen ist, wie weit die gewanderte Entdoppelung reicht.** Die ADR zieht sie „aus den drei Auswertungen hinter die Deckung“, sagt aber nicht, dass sie auf deren Befunde beschränkt bleibt; die Spezifikation deutet es nur in einer Klammer an. Läuft sie über die ganze Liste, ändert sich die Ausgabe auch ohne `exceptions`. Gemessen, heute je **zwei** Befunde mit gleicher Zeile: zwei gleichlautende `constructs`-Einträge; zwei Symbole desselben `tech`-Musters auf einer Kotlin-Quellzeile (`org.evil.Aaa`, `org.evil.Bbb` mit `qualified_names`). Der erste Fall ist in `ADR-0055` Punkt 7 ausdrücklich zugesagt. Keine Beispielzeile trennt beide Lesarten; Zeile 28 sagt „byte-gleich“, ohne einen solchen Baum zu verlangen. | `ADR-0056` Punkt 1, Konsequenzen; `SPEC-RULE-001` | `docs/plan/adr/0056-befristete-ausnahmen.md:237-238`; `spec/spezifikation.md:645`; `internal/cli/cli.go` (`scan`) | ja — die zwei Bäume | Reihenfolge zweier Schritte im Vertrag offen |
| N-3 | LOW | „Ihre Befunde trügen kein Feld, das eine Ausnahme eingrenzt“ stimmt für `root-unmatched`, nicht für `shape-unused`: Dessen Feld Muster trägt den `allow`-Eintrag (gemessen: `"pattern": "b()"`; ebenso Feld-Tabelle und `unusedFindings`). Das Verbot trägt der erste Grund allein; der falsche fröre mit ein. | `ADR-0056` Punkt 2, `SPEC-RULE-001` Feld-Tabelle | `docs/plan/adr/0056-befristete-ausnahmen.md:83-85` | ja — JSON-Bericht | Tatsachenbehauptung im Beleg falsch |
| N-4 | LOW | „… ergeben **einen** `tech-leak` mit dem Symbol der ersten“ stimmt nicht: Es bleibt das **kleinere** Symbol. Gemessen mit `bbb` vor `aaa` auf der Zeile: `org.evil:aaa`. So steht es auch am Kommentar von `EvaluateBuild`. | `ADR-0056` „Gemessen“ | `docs/plan/adr/0056-befristete-ausnahmen.md:42-43` | ja — der Baum | Tatsachenbehauptung im Beleg falsch |
| N-5 | LOW | Die gewählte Option C führt als Vorteil weiter „gilt für jede Regel“; seit der Korrektur sind `shape-unused` und `root-unmatched` ausgeschlossen. | `ADR-0056` Alternativen | `docs/plan/adr/0056-befristete-ausnahmen.md:214` | nein | Vertragssätze widersprechen einander |
| N-6 | LOW | `--today 2027-01-31 --version=false /src`: Die Klammer nennt nur `--print-*`-Schalter; ob `--version=false` als „neben `--version`“ gilt, bleibt offen. Für `--format` gilt sie jedem Schalter. | `SPEC-CLI-001` | `spec/spezifikation.md:825`, `:835` | ja — der Aufruf | Eingabeform im Vertrag nicht benannt |
| N-7 | INFO | Der Slice-Plan nennt im Ziel nur `symbol` und `ref` als optional; `pattern` kam im Review hinzu. | `AGENTS.md` §6 Schritt 4 | Plan `slice-244` §1 | nein | Plan hinkt dem Vertrag hinterher |

### Vorschläge (unverbindlich)

| Finding | Vorschlag |
|---|---|
| N-1 | Als Grenze in Punkt 8 benennen — oder im Fall gleicher Namen das Symbol an den Testnamen hängen; das betrifft nur Konfigurationen mit `exceptions`. In Zeile 33 die JUnit-Form nennen. |
| N-2 | Ein Satz: Entdoppelt werden je für sich die Befunde aus `shapes`, aus Build-Kanten und aus `root-unmatched`, sonst keine. Beispielzeile mit zwei gleichlautenden `constructs`-Einträgen: zwei Befunde, mit und ohne Ausnahme. |
| N-3 bis N-5 | Halbsatz streichen bzw. „kleineres Symbol“ und „gilt für jede Regel über Quell- und Build-Dateien“ schreiben. |
| N-6 | „ein auf `false` gesetzter Schalter“ wie bei `--format`. |
| F-6 (c) | In Zeile 3 die Zählzeile `app-impurity: 1` nennen. |

### Negativbefunde

- geprüft, ohne Befund: **Tabelle Regel/`symbol`/`pattern`** gegen `ruleFor`, `techLeak`, `constructFindings`, `layerListFindings`, `declFindings` und `ruleLayers` (gelesen) — 17 Regeln plus die zwei ausgeschlossenen ergeben die 19 des Katalogs. `app-impurity` durch ein `tech`-Muster trägt kein Muster, die Tabelle ist richtig. `port-impurity` mit `symbol` **und** `pattern` trifft nie, wird aber als `exception-unused` sichtbar.
- geprüft, ohne Befund: **Sortierung zweier gleicher Zeilen** — Symbol und Muster stehen in der Totalordnung; gleiche Schlüssel haben immer dieselbe Deckung, die Ordnung bleibt eindeutig (gelesen).
- geprüft, ohne Befund: **Zählung** nach der Entdoppelung je Deckung; `shape-*` kann sich nicht aufspalten, weil gleiche Zeilen dort kein unterscheidendes ansprechbares Feld haben (gelesen).
- geprüft, ohne Befund: **Alias-Verbot**, in ADR, Spezifikation und Zeile 37 gleich.
- geprüft, ohne Befund: **`spec/architecture.md`** — kein Abwärtsverweis, Uhr nur in der Composition Root, verträglich mit §3 und §4.
- geprüft, ohne Befund: **Beispielzeilen** 3, 15, 18, 25 und 33 bis 43 folgen aus dem Vertrag; 33 (ohne Block), 36, 41, 42 und 43 stimmen zusätzlich mit gemessenen Befundlisten überein.
- `make doc-check` Exit 0.

### Verdikt der Nachprüfung

**Freigegeben unter Auflage:** Kein HIGH mehr offen, F-1 und F-2 sind geschlossen. N-1 bis N-5 sind Textkorrekturen an der
ADR und gehören vor `Accepted`, weil sie danach nicht mehr änderbar sind; N-6 kann mit. Eine weitere Prüfrunde ist dafür
nicht nötig, solange nur diese Sätze und Zeilen geändert werden.

**Zahlen der Nachprüfung:** 0 HIGH · 2 MEDIUM · 4 LOW · 1 INFO.
