# ADR-0057 — Ein entfernter Blockkommentar hinterlässt ein Leerzeichen, wo sonst zwei Wörter zusammenwüchsen

- **Status:** Accepted
- **Datum:** 2027-01-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2027-01-01: GitHub-Issue #29 umsetzen)
- **Bezug:** [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0002](0002-text-heuristische-extraktion.md), [ADR-0034](0034-stripcomments-string-literale.md)
- **Schärft:** [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) — Schritt 4, was ein entfernter Blockkommentar hinterlässt.
- **Ergänzt:** [ADR-0034](0034-stripcomments-string-literale.md). Dort steht, wo ein Kommentar beginnt; hier, was an seiner Stelle bleibt. ADR-0034 gilt unverändert.

## Kontext

Die Vorbereitung der Quelle entfernt Blockkommentare und behält nur deren Zeilenumbrüche. Aus `import/* */java.sql.Connection` wird
`importjava.sql.Connection`. Das Import-Muster verlangt Leerraum hinter `import` und liest nichts: kein Befund, kein Hinweis, Exit 0. Gemessen mit
`v0.29.1` in Kotlin, Java, Go, Rust, C# und TypeScript. Bei `import static/* */…` (Java) und `using static/* */…` (C#) entsteht stattdessen ein falsches Symbol
(`staticjava.sql…`), ebenso vor einem Alias in Kotlin (`import a.B/* */as C` ergibt `a.Bas`) und Rust (`use a/* */as b` ergibt `aas`).

In allen sieben C-Syntax-Sprachen trennt ein Blockkommentar zwei Token. Gegengeprobt an den Sprachdefinitionen:

| Sprache | Quelle |
|---|---|
| Go | Spezifikation, *Comments*: ein Kommentar ohne Zeilenumbruch wirkt wie ein Leerzeichen, jeder andere wie ein Zeilenumbruch |
| Rust | Reference, *Comments*: Kommentare außer Doku-Kommentaren sind eine Form von Leerraum |
| Java | JLS §3.5: Kommentare können Token trennen |
| C# | Spezifikation §6.4.1: Kommentare sind keine Token, trennen sie aber |
| TypeScript | ECMAScript §12.4: Kommentare verhalten sich wie Leerraum |
| C++ | Entwurf, *lex.phases* Phase 3: jeder Kommentar wird durch ein Leerzeichen ersetzt |
| Kotlin | Grammatik: `DelimitedComment` steht neben `WS` in der Regel `Hidden`; einen Satz dazu führt die Spezifikation an der gelesenen Stelle nicht |

Die Muster von a-check sind aber keine Parser. Wo die Sprache Leerraum erlaubt, erlaubt ihn das Muster nicht überall — etwa in einem gepunkteten Namen.

## Entscheidung

Ein Blockkommentar **ohne** Zeilenumbruch hinterlässt **genau ein Leerzeichen**, wenn links von ihm ein Wortzeichen steht und rechts ein Wortzeichen oder `"`.
Sonst hinterlässt er nichts.

1. **Wortzeichen** sind Unicode-Buchstabe, Unicode-Ziffer, `_` und `$`.
2. **Kommentare direkt hintereinander** zählen wie einer: Links ist das letzte Zeichen vor dem ersten, rechts das erste nach dem letzten.
3. **Mit Zeilenumbruch** bleibt es bei den Umbrüchen; sie trennen schon. Die Zeilennummern ändern sich nicht.
4. Die Regel gilt für alles, was die vorbereitete Quelle liest: Importe, Deklarationen, `constructs`, `forbidden_constructs` und die Grenz-Hinweise.
5. Python bleibt ausgenommen; es kennt keine Blockkommentare.

**Beispieltabelle** — der umsetzende Slice macht sie zur Testtabelle:

| Quelle | vorbereitet | Bedingung, die die Zeile hält |
|---|---|---|
| `import/* */java.sql.X` | `import java.sql.X` | Wort und Wort |
| `import/**/java.sql.X` | `import java.sql.X` | auch ein leerer Kommentar |
| `import/* *//* */java.sql.X` | `import java.sql.X` | mehrere zählen wie einer |
| `import x/* */"evil"` | `import x "evil"` | rechts `"` |
| `java.sql./* */X` | `java.sql.X` | links kein Wortzeichen |
| `java.sql/* */.X` | `java.sql.X` | rechts kein Wortzeichen |
| `foo/* */(` | `foo(` | rechts kein Wortzeichen |
| `import /* */x` | `import x` (ein Leerzeichen) | links steht schon Leerraum |
| `a/*⏎*/b` | `a⏎b` | der Umbruch trennt |
| `größe/* */über` | `größe über` | Wortzeichen auch außerhalb von ASCII |
| `a$/* */from` | `a$ from` | `$` ist Wortzeichen |
| `f()/* */b` | `f()b` | links kein Wortzeichen |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun, Grenze dokumentieren | kein Risiko | ein Verstoß bleibt still grün, obwohl die Zeile übersetzt ([AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)) |
| B — immer ein Leerzeichen (Vorschlag im Issue) | eine Zeile Code, folgt der Sprache | `java.sql./* */Connection` ergäbe `java.sql.`, `foo/* */(` träfe ein Muster `foo(` nicht mehr: heute erkannte Fälle gingen still verloren |
| C — die Import-Muster ändern | Vorbereitung bleibt | nach dem Zusammenwachsen ist `importjava` nicht mehr von einem Namen zu unterscheiden |
| **D — Leerzeichen nur zwischen Wort und Wort oder `"` (gewählt)** | schließt die Lücke, ohne einen Import zu verlieren | eine Bedingung mehr; `import/* */{a}` bleibt wie `import{a}` ungelesen |

## Konsequenzen

- **Positiv:** Die genannten Schreibweisen werden gelesen; die falschen Symbole (`static…`, `…as`) entfallen.
- **Negativ:** Ein grüner Lauf kann rot werden, wenn eine solche Zeile einen Verstoß enthält — das ist die Absicht. Umgekehrt verliert ein
  `constructs`-Muster einen Treffer, der nur durch das Zusammenwachsen entstand (`foo/* */bar` traf `foobar`).
- **Grenze:** Ungelesen bleiben TypeScript `import` und `export` direkt vor `{` oder `*`, wenn `from` auf derselben Zeile steht, und Go `import"x"`, ebenso Gos Punkt-Import mit einem
  Kommentar statt Leerraum am Punkt (`import ./* */"x"`, `import/* */. "x"`): `.` ist kein Wortzeichen, weil `java.sql./* */X` zusammenwachsen muss.
  Verschachtelte Blockkommentare (Kotlin, Rust) enden weiter am ersten `*/`.
- **Folgepflicht:** Spezifikation, Handbuch und CHANGELOG nennen Regel und Grenze.

## Fitness Function

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Beispieltabelle oben, die Import-Zeilen je Sprache, je Bedingung eine Mutation | `make test` |
| a-check | Eigen-Architektur unverändert 0 Befunde | `make arch-check` |

## Re-Evaluierungs-Trigger

Ein Import-Muster liest eine Form nicht, weil an der Stelle eines Blockkommentars kein Leerzeichen steht — oder weil dort eines steht.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2027-01-01 | Proposed | slice-254 |
| 2027-01-01 | Accepted — unabhängiger Review geschlossen, kein HIGH oder MEDIUM offen | slice-254 |
