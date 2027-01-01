# ADR-0058 — In Kotlin und Rust zählt der Kommentar-Strip die Verschachtelung mit

- **Status:** Accepted
- **Datum:** 2027-01-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2027-01-01: GitHub-Issue #30 umsetzen)
- **Bezug:** [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0002](0002-text-heuristische-extraktion.md), [ADR-0034](0034-stripcomments-string-literale.md)
- **Schärft:** [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) — Schritt 4, wo ein Blockkommentar endet.
- **Ergänzt:** [ADR-0034](0034-stripcomments-string-literale.md) — deren Leitplanke schränkt §Konsequenzen für Kotlin und Rust ein — und [ADR-0057](0057-blockkommentar-trennt-woerter.md). Deren Grenze „Verschachtelte Blockkommentare (Kotlin, Rust) enden weiter am ersten `*/`“ entfällt; was ein Kommentar
  hinterlässt, gilt unverändert.

## Kontext

Kotlin und Rust verschachteln Blockkommentare: Jedes innere `/*` braucht sein eigenes `*/`. a-check beendet jeden Blockkommentar am ersten `*/`. Gemessen mit
`v0.29.2`, in beide Richtungen falsch:

- `/* /* */ */ import java.net.http.HttpClient` bleibt ohne Befund und ohne Hinweis, Exit 0.
- `/* /* */⏎import evil.X⏎*/` meldet einen Import, der auskommentiert ist.

Java, Go, C#, C++ und ECMAScript (TypeScript) verschachteln nicht.

## Entscheidung

1. In **Kotlin** und **Rust** zählt innerhalb eines Blockkommentars jedes `/*` eine Ebene hinauf und jedes `*/` eine herunter, von links nach rechts, je zwei Zeichen auf einmal. Der
   Kommentar endet, wenn die Zahl null erreicht.
2. **Rückfall:** Erreicht sie null bis zum Dateiende nicht, endet der Kommentar am ersten `*/` hinter seinem Anfang, und ohne ein solches am Dateiende.
3. In allen anderen Sprachen endet der Kommentar am ersten `*/`.
4. Anführungszeichen und `//` haben im Kommentar keine Bedeutung.

**Beispieltabelle** — der umsetzende Slice macht sie zur Testtabelle:

| Sprache | Quelle | vorbereitet | Bedingung, die die Zeile hält |
|---|---|---|---|
| Kotlin | `import/* /* */ */a.B` | `import a.B` | Tiefe zählt; was bleibt, regelt [ADR-0057](0057-blockkommentar-trennt-woerter.md) |
| Kotlin | `/* /* */⏎import a.B⏎*/` | zwei Umbrüche | der Import steht im Kommentar |
| Rust | `/* /* */ */ use a::b;` | ` use a::b;` | auch Rust |
| Java | `/* /* */ x */` | ` x */` | nur Kotlin und Rust |
| Kotlin | `/* /* /* */ */ */x` | `x` | mehr als zwei Ebenen |
| Kotlin | `/* /* */ /* */ */x` | `x` | zwei Kommentare auf derselben Ebene |
| Kotlin | `/*/* a */*/x` | `x` | Zeichen direkt nebeneinander |
| Kotlin | `/*/ */x` | `x` | der Schrägstrich des Anfangs schließt nicht |
| Kotlin | `/* /*/ */ */x` | `x` | ebenso innen |
| Kotlin | `/* " /* a */ */x` | `x` | Anführungszeichen ohne Bedeutung |
| Kotlin | `/* don't /* a */ */x` | `x` | Apostroph ohne Bedeutung |
| Rust | `` /* ` /* a */ */x `` | `x` | Backtick ohne Bedeutung |
| Kotlin | `/* // /* a */ */x` | `x` | `//` ohne Bedeutung |
| Kotlin | `/* /* */⏎x` | `⏎x` | Rückfall: nie geschlossen |
| Kotlin | `/* /*/ x` | ` x` | Rückfall auf das erste `*/`, auch wenn es sich mit `/*` ein Zeichen teilt |
| Kotlin | `/*/ /* */x` | `x` | Rückfall: der Schrägstrich des Anfangs schließt auch hier nicht |
| Kotlin | `/* /* a */ /*/ x` | ein Leerzeichen | Rückfall: der offene innere Kommentar hält den äußeren offen |
| Kotlin | `/* /* x` | leer | kein `*/` in der Datei |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Grenze belassen, Datei als unbeurteilt melden (Mindestlösung im Issue) | keine neue Lexik | der falsche Befund bleibt; der Hinweis müsste die Verschachtelung ohnehin erkennen |
| B — Tiefe zählen ohne Rückfall | folgt der Sprache genau | ein `/*` in einer mehrzeiligen Roh-Zeichenkette (`"""…/api/*…"""`) zählte den nächsten Kommentar als innere Ebene und verschluckte den Rest der Datei, still |
| C — jede Zeichenkette der Sprache erkennen | schließt auch den Phantom-Kommentar; für Kotlin gibt es mit `shapes` und `strings: ignore` schon einen Lexer | der Lexer bricht bei einer offenen Zeichenkette ab, der Strip muss jede Datei lesen können; für Rust gibt es keinen. Der Umbau ist größer als der Fehler, und der Fall kommt im gemessenen Bestand nicht vor ([ADR-0002](0002-text-heuristische-extraktion.md)) |
| **D — Tiefe zählen mit Rückfall (gewählt)** | liest jeden gültigen Kommentar richtig und verschluckt ohne überzähliges `*/` nicht mehr als bisher | die Grenze unten |

## Konsequenzen

- **Positiv:** Importe hinter einem verschachtelten Kommentar werden gelesen, auskommentierte nicht mehr gemeldet.
- **Negativ:** Ein grüner Lauf kann rot werden, wenn hinter einem solchen Kommentar ein Verstoß steht — das ist die Absicht.
- **Grenze:** Ein `/*` in einer Zeichenkette, die der Scanner nicht erkennt, öffnet weiter einen Phantom-Kommentar. In Kotlin und Rust sind das etwa Roh-Zeichenketten über mehrere Zeilen oder mit `"`
  darin, in Rust auch gewöhnliche mehrzeilige Zeichenketten und die Zeichenkette hinter `r"a\"`, in Kotlin auch Zeichenketten in einer Vorlage (`"${f("/api/*")}"`). Er endet wie bisher am ersten `*/` — **außer** weiter unten steht ein
  überzähliges `*/`, etwa `// siehe **/x` oder `"**/*.kt"`, und gleicht die Zählung aus: Dann endet er erst dort, und a-check liest **weniger** als `v0.29.2`, ohne Hinweis. Die Leitplanke aus
  [ADR-0034](0034-stripcomments-string-literale.md) („nie mehr verschlucken als zuvor“) gilt für Kotlin und Rust damit nur noch ohne ein solches `*/`. Hingenommen, weil die alte Fassung häufigere, gültige
  Dateien falsch las: Im Bestand vom 2027-01-01 (28 338 Kotlin- und Rust-Dateien) ändert sich der vorbereitete Text in neun, überall fiel nur Kommentartext weg.
- **Laufzeit:** Die Enden aller Kommentare einer Datei entstehen in einem Durchlauf von hinten; der Aufwand ist linear in der Dateigröße, auch wenn sich kein Kommentar schließt.
- **Folgepflicht:** Spezifikation, Handbuch und CHANGELOG nennen Regel und Grenze.

## Fitness Function

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Beispieltabelle oben, die Import-Zeilen in Kotlin und Rust, je Bedingung eine Mutation | `make test` |
| a-check | Eigen-Architektur unverändert 0 Befunde | `make arch-check` |

## Re-Evaluierungs-Trigger

Ein Konsument verliert hinter einer nicht erkannten Zeichenkette mit `/*` einen Import, einen `constructs`- oder `forbidden_constructs`-Treffer oder eine Deklaration — dann Alternative C für genau diese Sprache.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2027-01-01 | Proposed | slice-255 |
| 2027-01-01 | Accepted — unabhängiger Review geschlossen, kein HIGH oder MEDIUM offen | slice-255 |
