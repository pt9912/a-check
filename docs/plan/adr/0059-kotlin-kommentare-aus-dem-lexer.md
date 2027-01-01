# ADR-0059 — Kotlin-Kommentare bestimmt der Kotlin-Lexer

- **Status:** Accepted
- **Datum:** 2027-01-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2027-01-01: GitHub-Issue #31 umsetzen)
- **Bezug:** [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0002](0002-text-heuristische-extraktion.md), [ADR-0034](0034-stripcomments-string-literale.md), [ADR-0041](0041-shapes-sollform-je-datei.md)
- **Schärft:** [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) — Schritt 4, womit Kotlin-Kommentare bestimmt werden, und die Lexik des Dialekts `kotlin`.
- **Ergänzt:** [ADR-0058](0058-verschachtelte-blockkommentare.md) — ihr Re-Evaluierungs-Trigger ist mit Issue #31 eingetreten. Für Kotlin gilt jetzt ihre Alternative C, ihre Punkte 1 und 2 bleiben dort der Rückfall.
  Für Rust gilt sie unverändert. Was ein Kommentar hinterlässt, regelt weiter [ADR-0057](0057-blockkommentar-trennt-woerter.md).

## Kontext

Der Kommentar-Strip kennt nur die Begrenzer `"`, `'` und `` ` ``. Eine mehrzeilige Kotlin-Zeichenkette endet für ihn an ihrer ersten Zeile. Gemessen mit `v0.29.3`, jeweils ohne Befund und ohne Hinweis:

- Ein `/*` in `"""…"""` vor den Importen öffnet einen Kommentar, der bis zu einem späteren `*/` reicht. Der Import dazwischen fehlt.
- Ein einzelner Backtick in `"""…"""` öffnet ein Literal bis zum Dateiende. Danach bleibt `import/* */a.B` mit Kommentar stehen und wird nicht erkannt.

Für `shapes`, `qualified_names`, `implements`, `build_edges` und `strings: ignore` liest a-check Kotlin bereits mit einem Lexer, der Roh-Zeichenketten, Vorlagen und verschachtelte Kommentare kennt. Er liest alle gut 27 300 Kotlin-Dateien
des lokalen Bestands vom 2027-01-01 ohne Fehler.

## Entscheidung

1. In **Kotlin** sind genau die Kommentare Kommentar, die der Lexer findet, auch die in einer Vorlage `${…}`. Aller andere Text bleibt, auch der Inhalt von Zeichenketten und eine Shebang-Zeile.
2. **Rückfall:** Kann der Lexer die Datei nicht lesen, gilt die Regel aus [ADR-0058](0058-verschachtelte-blockkommentare.md).
3. Der Lexer steigt höchstens **200** Vorlagen ineinander ab. Tiefer gilt die Datei als nicht lesbar.
4. Steht in einer Zeichenkette nach genügend `$` ein Backtick, ist das nur dann eine Vorlage, wenn auf derselben Zeile nach mindestens einem Zeichen ein zweiter folgt. Sonst ist beides Text, wie in der Kotlin-Grammatik;
   bisher war die Datei bei einem einzelnen Backtick nicht lesbar.
5. Hinter einem entfernten Zeilenkommentar endet die Zeile auch in einer CRLF-Datei nur mit `LF`, wie bisher.

**Beispieltabelle** — der umsetzende Slice macht sie zur Testtabelle; `⏎` steht für einen Zeilenumbruch (LF), `␍` für CR:

| Quelle | vorbereitet | Bedingung, die die Zeile hält |
|---|---|---|
| `"""⏎/*⏎"""/* c */x// */` | `"""⏎/*⏎"""x` | Roh-Zeichenkette ist Text |
| `` """⏎`⏎"""⏎import/* */a.B `` | `` """⏎`⏎"""⏎import a.B `` | ein Backtick darin öffnet nichts |
| `"""a "/*" b"""/* c */x// */` | `"""a "/*" b"""x` | ein einzelnes `"` schließt sie nicht |
| `"${"/*"}"/* c */x// */` | `"${"/*"}"x` | Zeichenkette in einer Vorlage |
| `$$"""${"/*"""/* c */x` | `$$"""${"/*"""x` | Dollar-Präfix: ein einzelnes `$` öffnet keine Vorlage |
| `"${a/* c */+b}"` | `"${a+b}"` | Kommentar in einer Vorlage |
| `/* " */x/* " */` | `x` | Anführungszeichen im Kommentar |
| `#!/bin/x /* ⏎a/* */b` | `#!/bin/x /* ⏎a b` | Shebang-Zeile |
| `` "$`"/* c */x `` | `` "$`"x `` | `$` vor einem einzelnen Backtick |
| `a// c␍⏎b` | `a⏎b` | Zeilenkommentar in einer CRLF-Datei |
| `'⏎/* c */ x` | `'⏎ x` | nicht lesbar: Rückfall |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Datei als unbeurteilt melden (Mindestlösung im Issue) | klein | der Hinweis müsste die Zeichenketten ohnehin erkennen; der Import bliebe ungeprüft |
| B — den Strip um `"""` erweitern | kein zweiter Weg je Sprache | deckt Vorlagen und Dollar-Präfixe nicht; es gäbe zwei Kotlin-Lexiken, die auseinanderlaufen |
| C — Lexer ohne Rückfall, unlesbare Datei als Fehler | keine alte Regel mehr | eine unfertige Datei bräche den ganzen Lauf ab |
| **D — Lexer mit Rückfall (gewählt)** | eine Lexik für alle Kotlin-Regeln, jede Datei bleibt lesbar | der Lexer läuft auf jeder Kotlin-Datei |

## Konsequenzen

- **Positiv:** Keine Zeichenkette vor oder zwischen den Importen versteckt in einer lesbaren Kotlin-Datei einen Import, eine Deklaration oder einen Muster-Treffer.
- **Negativ:** Ein grüner Lauf kann rot werden, wenn dort ein Verstoß steht. Das ist die Absicht.
- **Neue Treffer in Zeichenketten:** Text hinter `//` und zwischen `/*` und `*/` in einer mehrzeiligen Zeichenkette galt bisher als Kommentar und ist jetzt Text wie ihr übriger Inhalt. Darin können `constructs` und `forbidden_constructs`
  treffen, und zwischen `/*` und `*/` zählt eine Zeile `import a.B` als Import und eine Deklarations-Zeile als Deklaration. Das kann in gültigem Kotlin ein falscher Befund sein.
- **Weniger Treffer:** Ein Kommentar in einer Vorlage zählt nicht mehr als Text.
- **Laufzeit:** Der Aufwand ist linear in der Dateigröße. Dafür merkt sich der Lexer, bis wohin eine Folge von `$` Code ist; zuvor las er sie an jedem Zeichen neu (200 KB in 14 s).
- **Tiefengrenze:** Sie gilt für alles, was den Lexer nutzt. Eine `shapes`-Datei mit tieferen Vorlagen ist nicht zerlegbar statt ein Abbruch des Programms.
- **Folgepflicht:** Spezifikation, Handbuch und CHANGELOG nennen die Regel; die Grenze zu Zeichenketten gilt für Kotlin nur noch bei nicht lesbaren Dateien.

## Fitness Function

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Beispieltabelle oben, die Dateien aus Issue #31, Laufzeit und Tiefe, je Bedingung eine Mutation | `make test` |
| a-check | Eigen-Architektur unverändert 0 Befunde | `make arch-check` |

## Re-Evaluierungs-Trigger

Der Lexer hält eine gültige Kotlin-Datei eines Konsumenten für nicht lesbar.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2027-01-01 | Proposed | slice-256 |
| 2027-01-01 | Accepted — unabhängiger Review geschlossen, kein HIGH oder MEDIUM offen | slice-256 |
