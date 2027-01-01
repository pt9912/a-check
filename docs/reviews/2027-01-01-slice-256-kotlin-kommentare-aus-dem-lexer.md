# Review-Report: slice-256 — 2027-01-01

**Review-Art:** Plan und Code — gegen Slice-Plan, ADRs, Spezifikation und Hard Rules; unabhängiger Lauf in
frischem Kontext.

**Gegenstand:** Commits `c9b88f08` (ADR und Spezifikation) und `72f2dac3` (Code, Tests, Handbuch, CHANGELOG).

**Skill:** `.harness/skills/reviewer.md` @ Stand `72f2dac3` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

**Zitier-Form:** Kennung, nicht Adresse; `pfad`-Felder halten den Stand des Laufs fest.

**Eingangs-Kontext:**

- Slice-Plan slice-256; GitHub-Issue #31, Fälle 1 und 2 (Fälle 3 bis 5 gehören zu slice-257 und sind nicht geprüft)
- [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) (`Proposed`),
  [ADR-0058](../plan/adr/0058-verschachtelte-blockkommentare.md),
  [ADR-0057](../plan/adr/0057-blockkommentar-trennt-woerter.md)
- [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion)
- `AGENTS.md` §3

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | In Dateien mit CRLF lässt ein `//`-Kommentar jetzt das `\r` stehen, zuvor fiel es mit weg. Die Spezifikation sagt, was ein Kommentar hinterlässt, sei mit und ohne Lexer gleich; das ist falsch, und ein `constructs`-Treffer aus `v0.29.3` geht ohne Hinweis verloren (Messung 1). | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 4 | `spec/spezifikation.md:236`, `internal/adapter/driven/extract/extract.go:559`, `kotlin_strip_test.go:31` (hält das neue Verhalten fest) | ja — Go-Test über beide Wege | Zusage weiter als ihre Durchsetzung |
| F-2 | MEDIUM | Der Lexer lehnt gültiges Kotlin ab: ein `$` vor einem einzelnen Backtick in einer Zeichenkette. Der Import aus Issue #31 Fall 2 bleibt dann still unsichtbar (Messung 2). Der Re-Evaluierungs-Trigger der ADR ist damit vor `Accepted` erfüllt; ADR, Handbuch und CHANGELOG nennen die Form nicht. Keine Verschlechterung gegen `v0.29.3`. | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) §Re-Evaluierungs-Trigger; Dialekt `kotlin` in der Spezifikation | `internal/adapter/driven/extract/kotlin_shape.go:335`, `docs/user/benutzerhandbuch.md:1626` | ja — Vergleich mit dem Lexer des Kotlin-Compilers | Lexik-Vertrag ohne Sprach-Gegenprobe |
| F-3 | MEDIUM | Ein Import oder eine Deklaration zwischen `/*` und `*/` in einer mehrzeiligen Zeichenkette zählt jetzt als echt; eine gültige, bisher grüne Datei wird rot (Messung 3). ADR und CHANGELOG nennen als neue Treffer nur `// …` bei `constructs` und `forbidden_constructs`. | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) §Konsequenzen | `docs/plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md:54`, `CHANGELOG.md:14` | ja — Lauf mit Messung 3 | fehlende Konsequenz in der ADR |
| F-4 | MEDIUM | Drei Zusagen ohne rote Mutation: die Grenze **200** (50 und 5000 bleiben grün), die Grenze für `strings: ignore` (dort abgeschaltet: grün), ein `//`-Kommentar in einer Vorlage (dort nicht erfasst: grün). Die ADR sagt je Bedingung eine Mutation zu. | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) §Fitness Function | `internal/adapter/driven/extract/kotlin_strip_test.go:111`, `kotlin_shape.go:54`, `:106`, `:347` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |
| F-5 | LOW | Die Spezifikation sagt weiter, importähnliche Zeilen in Zeichenketten würden nicht gewertet, weil das Literal übersprungen werde; das Handbuch sagt „nicht gegriffen“. Für mehrzeilige Kotlin-Zeichenketten stimmt das nicht. Der Widerspruch ist älter, mit F-3 aber weiter und steht jetzt neben dem neuen Kotlin-Absatz. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 4 | `spec/spezifikation.md:267`, `docs/user/benutzerhandbuch.md:1627` | ja — Lauf mit Messung 3 | sprachgebundene Aussage verallgemeinert |
| F-6 | LOW | `Bezug` nennt [ADR-0034](../plan/adr/0034-stripcomments-string-literale.md) nicht, obwohl deren Begrenzer-Regel und Leitplanke für lesbare Kotlin-Dateien nicht mehr gelten. | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) | `docs/plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md:6` | nein | Bezug unvollständig |
| F-7 | LOW | In der Handbuch-Historie steht 1.66 vor 1.65, die Tabelle ist sonst aufsteigend. | Maintainability | `docs/user/benutzerhandbuch.md:1770` | nein | Historie-Zeile falsch einsortiert |
| F-8 | LOW | Der Kommentar an `step` nennt als Nutzer des Modus ohne Tokens über eine ganze Datei nur `maskKotlin`; `stripKotlin` ist der zweite. | `AGENTS.md` §3.7 | `internal/adapter/driven/extract/kotlin_shape.go:88` | nein | Kommentar hinter dem Code zurück |
| F-9 | INFO | Mit `qualified_names` kostet ein einzelner Bezeichner quadratisch viel Zeit: 50 000, 100 000 und 200 000 Zeichen brauchen 0,8 s, 2,9 s und 9,3 s. Ursache ist das Anhängen je Zeichen in `ktItems`, nicht der Lexer. Der Code ist älter als dieser Slice. | Maintainability | `internal/adapter/driven/extract/kotlin_names.go:53` | ja — Zeitmessung | Laufzeit ungünstiger Eingaben ungeprüft |

## Belege

`a-check:v0.29.3` ist das veröffentlichte Image, `a-check:dev` der neue Stand; `⏎` steht für einen Zeilenumbruch.

**Messung 1 (F-1).** `constructs`-Muster `^legacyInit\(\)$` mit `match: regex`, Datei unter `src/core/`:

| Datei | `v0.29.3` | neu |
|---|---|---|
| `package core⏎legacyInit()// c⏎`, Zeilenende LF | Exit 1 | Exit 1 |
| dieselbe, Zeilenende CRLF | Exit 1, `A.kt:2: construct-leak` | **Exit 0, kein Hinweis** |
| ohne Kommentar, CRLF | Exit 0 | Exit 0 |

In der Funktion `f` ist dieselbe Zeile gültiges Kotlin (der Compiler 2.4.20 übersetzt sie); vorbereitet ergibt sie
alt `legacyInit()⏎`, neu `legacyInit()\r⏎`. Betroffen sind nur Muster, die am Zeilenende verankert sind. Die dritte
Zeile zeigt, dass sie in CRLF-Dateien ohne Kommentar auch vorher nicht trafen.

**Messung 2 (F-2).** ```` @file:Suppress("$`", """⏎/*⏎""") ````, `/* Lizenz */`, `package core`,
`import java.net.http.HttpClient`, `// siehe **/x` ergibt alt und neu Exit 0 ohne Hinweis. Der Kotlin-Compiler 2.4.20
übersetzt die Datei mit Exit 0. Er liest `$` nur dann als Vorlage, wenn der Backtick-Bezeichner auf derselben Zeile schließt.

**Messung 3 (F-3).** `val t = """⏎/* Beispiel⏎import java.net.http.HttpClient⏎*/⏎"""` ergibt alt Exit 0, neu Exit 1
mit `A.kt:5: app-impurity`. Der Compiler übersetzt die Datei. Ebenso liefert `fun ghost() {}` an dieser Stelle jetzt die Deklaration `ghost`.

**Gegenprobe der Lexik.** Der Lexer des Kotlin-Compilers 2.4.20 als unabhängige Referenz, verglichen sind die
Byte-Bereiche aller Kommentare:

| Menge | abgelehnt | abweichende Kommentare | verlorene Importe und Deklarationen |
|---|---|---|---|
| 24 638 Dateien `*.kt` unter dem lokalen Entwicklungsordner | 0 | 0 | 0 |
| 300 000 zufällige, lexikalisch gültige Texte | 4 580, alle mit `$` vor Backtick (F-2) | 0 | 1, siehe unten |

Geltungsbereich: Lexik, nicht Grammatik; `*.kts`-Dateien sind nicht dabei, Dateien mit `\r` nur ohne den Vergleich der
Bereiche. Nicht gewertet sind Texte, die mit `#!` beginnen und keinen Zeilenumbruch haben; dort erkennt der
Referenz-Lexer die Shebang-Zeile nicht. Der eine Verlust ist ein Import mitten in einer Codezeile, den der alte Strip
durch einen falsch erkannten Kommentar an den Zeilenanfang rückte; gültige Grammatik ist das nicht. Verloren ging in
71 Dateien mit geändertem Text kein Import und keine Deklaration; `constructs`-Muster hat dieser Vergleich nicht geprüft.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Issue #31, Fälle 1 und 2, am Image | geprüft, ohne Befund: je ein Import-Kommentar hinter Backtick, `/*` in `"""…"""` und in einer Vorlage alt Exit 0, neu Exit 1 |
| Zeilennummern, BOM, Shebang, verschachtelte Kommentare, Zeichen-Literale, Dollar-Präfixe | geprüft, ohne Befund (Referenz-Vergleich, Mutationen rot) |
| Laufzeit: 61 Wiederholfolgen hinter vier Anfängen, für Kommentar-Strip, `strings: ignore`, `qualified_names`, `shapes` (Kotlin) und JSON, 40 KB und 160 KB | geprüft, nur F-9; `implements` und `build_edges` liefen nicht mit |
| Folge aus 200 000 `$` mit `qualified_names` am Image | geprüft, ohne Befund: 10,8 s alt, 1,4 s neu, unter Fremdlast |
| 8 Millionen offene Vorlagen ineinander mit `qualified_names` | geprüft, ohne Befund: alt Abbruch mit `stack overflow`, neu Exit 0 mit Hinweis |
| Tiefengrenze in `shapes`, `qualified_names`, `strings: ignore` | Verhalten geprüft, ohne Befund: jeweils nicht lesbar; die fehlenden Tests stehen in F-4 |
| Laufzeit auf dem Bestand | geprüft, ohne Befund: Lexer 2,3 s, alter Strip 3,1 s für 24 638 Dateien |
| Mutationen an `stripKotlin`, `run`, `dollarPrefixedString`, `templateExpr`, `maskedLines` | geprüft; grün blieben außer F-4 nur gleichwertige |
| Handbuch-Beispiele für Rust und C# | geprüft, ohne Befund: mit `/*` kein Befund, ohne `/*` ein Befund |
| Grenzen für C++, Java und TypeScript | nicht nachgemessen; der Text ist inhaltlich unverändert |
| Zahlen in ADR und Plan (27 341 und 27 328 Dateien, 14 s) | nicht exakt nachgemessen; Größenordnung passt |
| Spec-Richtung, ADR-Status, ADR-Index, CHANGELOG-Eintrag, Suppressions, Gates | geprüft, ohne Befund |
| Abgrenzung aus §1 des Plans | geprüft, ohne Befund: nichts Ausgeschlossenes mitgenommen |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Zusage weiter als ihre Durchsetzung · Lexik-Vertrag ohne Sprach-Gegenprobe ·
fehlende Konsequenz in der ADR · Testtabelle ohne Mutation je Bedingung · sprachgebundene Aussage verallgemeinert ·
Bezug unvollständig · Historie-Zeile falsch einsortiert · Kommentar hinter dem Code zurück ·
Laufzeit ungünstiger Eingaben ungeprüft

## Verdikt

**Merge-blockierend:** ja — F-1 (HIGH) sowie F-2 bis F-4 (MEDIUM).

**Übergabe:** an den Implementer. Der Report ersetzt keine Verifikation gegen die DoD.

## Nachprüfung

**Gegenstand:** Commit `5201f992` (Diff `bbe4cb19..5201f992`), gleicher Reviewer, 2027-01-01. Geprüft ist nur dieser Diff.

| Befund | Stand |
|---|---|
| F-1 | behoben: Messung 1 mit CRLF alt und neu Exit 1; 300 000 zufällige Texte aus Kommentaren, LF und CRLF ergeben mit Lexer und altem Strip dasselbe |
| F-2 | behoben: Messung 2 jetzt Exit 1; im Referenz-Vergleich 0 statt 4 580 Texte abgelehnt, 0 abweichende Kommentare |
| F-3 | behoben: ADR und CHANGELOG nennen Importe zwischen `/*` und `*/`, die ADR auch Deklarationen |
| F-4 | behoben: alle drei Mutationen sind rot |
| F-5 | in der Spezifikation behoben, im Handbuch nur für Kotlin, siehe F-11 |
| F-6, F-7, F-8 | behoben |
| F-9 | im Plan von slice-257 aufgenommen |

**Neue Befunde:**

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-10 | MEDIUM | Vier Bedingungen ohne rote Mutation: „auf derselben Zeile“ (`\r` und `\n` aus der Suche genommen), „mindestens `n`“ vor dem Backtick (`run >= n` entfernt), die Prüfung auf das Dateiende in `backtickName` (ohne sie läse `"$` am Dateiende hinter den Text) und LF nach dem CR (ein einzelnes CR hinter `//` fiele mit weg). | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) Punkte 4 und 5, §Fitness Function | `internal/adapter/driven/extract/kotlin_shape.go:333`, `:348`, `:351`, `internal/adapter/driven/extract/extract.go:575` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |
| F-11 | LOW | Die Handbuch-Zeile zu Import-Zeilen in mehrzeiligen Zeichenketten nennt nur Kotlin. Gemessen zählen sie auch in Python, Java, Go, TypeScript, Rust und C# als Import; die frühere Erwähnung der Docstrings ist ersatzlos entfallen. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 4 | `docs/user/benutzerhandbuch.md:1628` | ja — Lauf je Sprache | sprachgebundene Aussage verallgemeinert |
| F-12 | LOW | Punkt 4 der ADR sagt für jeden übrigen Fall, die Datei sei bisher nicht lesbar gewesen. Für zwei Backticks direkt hintereinander war sie lesbar. | [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md) Punkt 4 | `docs/plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md:27` | ja — Go-Test am alten Stand | Zusage weiter als ihre Durchsetzung |
| F-13 | LOW | Der CHANGELOG nennt nicht, dass `shapes` eine Datei mit `$` vor einem einzelnen Backtick jetzt zerlegt, statt sie als nicht zerlegbar abzulehnen. | `AGENTS.md` §6 Schritt 7 | `CHANGELOG.md:11` | nein | fehlende Konsequenz im CHANGELOG |

**Geprüft, ohne Befund:** `backtickName` gegen die Lexer-Regel des Kotlin-Compilers (`` `[^`\n]+` ``) und gegen den Referenz-Lexer;
17 Wiederholfolgen um `$`, Backtick und `//` hinter vier Anfängen mit 400 KB, keine über 150 ms; die 24 638 lokalen `*.kt`-Dateien
unverändert ohne Ablehnung, Abweichung oder verlorenen Import. Nicht geprüft: `make gates`, `make verify`, die DoD.

**Summary der Nachprüfung:** HIGH 0 · MEDIUM 1 · LOW 3 · INFO 0.

**Verdikt der Nachprüfung:** **merge-blockierend: ja**, nur wegen F-10 (fehlende Tests). Der Code ist in allen vier Punkten
richtig; am Verhalten ist kein Fehler offen.

## Zweite Nachprüfung

**Gegenstand:** Commit `34b17723` (Diff `5201f992..34b17723`), gleicher Reviewer, 2027-01-01. Geprüft ist nur dieser Diff.

| Befund | Stand |
|---|---|
| F-5, F-11 | behoben: Eine Import-Zeile in einer mehrzeiligen Zeichenkette zählt gemessen in allen acht Sprachen als Import |
| F-10 | behoben: alle vier Mutationen sind rot, ebenso die zehn übrigen aus der ersten Nachprüfung |
| F-12 | behoben |
| F-13 | behoben: Kommentar-Strip, `strings: ignore` und `shapes` lesen die Form gemessen; `qualified_names`, `implements` und `build_edges` rufen denselben Lexer auf |

**Neuer Befund:**

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-14 | LOW | Spezifikation und Handbuch nennen für Import-Zeilen zwischen `/*` und `*/` in einer mehrzeiligen Zeichenkette nur Kotlin. Gemessen zählen sie auch in Python, Go (Roh-Zeichenkette) und TypeScript (Vorlage); in Java, Rust, C# und C++ nicht. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 4 | `spec/spezifikation.md:269`, `docs/user/benutzerhandbuch.md:1628` | ja — Lauf je Sprache | sprachgebundene Aussage verallgemeinert |

**Summary der zweiten Nachprüfung:** HIGH 0 · MEDIUM 0 · LOW 1 · INFO 0.

**Verdikt der zweiten Nachprüfung:** **merge-blockierend: nein.** Kein HIGH oder MEDIUM ist offen. Nicht geprüft: `make gates`, `make verify`, die DoD.
