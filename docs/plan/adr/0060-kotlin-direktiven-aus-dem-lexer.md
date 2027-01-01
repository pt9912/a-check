# ADR-0060 — Kotlin-Direktiven liest der Kotlin-Lexer

- **Status:** Accepted
- **Datum:** 2027-01-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2027-01-01: GitHub-Issue #31 umsetzen)
- **Bezug:** [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-EXTRACT-003](../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0002](0002-text-heuristische-extraktion.md)
- **Schärft:** [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) — wie `package` und `import` in Kotlin gelesen werden, Zeilenenden und der Kommentar in einem ausgeschriebenen Namen;
  [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) — wann Kotlin eine zweite Direktive meldet.
- **Supersedes:** [ADR-0050](0050-kotlin-namen-und-supertypen.md) — in Punkt 2, dass ein Kommentar eine Folge unterbricht und dass die ganze `package`- oder `import`-Zeile ausgenommen ist;
  [ADR-0059](0059-kotlin-kommentare-aus-dem-lexer.md) — die Aussage, eine Zeile `import a.B` zwischen `/*` und `*/` in einer Zeichenkette zähle als Import, gilt nicht mehr für lesbare Dateien. Alles Übrige gilt weiter.
- **Ergänzt:** [ADR-0035](0035-grenz-diagnose-gegen-globs.md) um zwei Formen des Hinweises für Kotlin.

## Kontext

a-check sucht Importe je Zeile mit einem Muster am Zeilenanfang und nimmt den ersten Treffer. Gemessen mit `v0.29.3` und einem `tech`-Muster, jeweils ohne Befund und ohne Hinweis (die ersten beiden ohne `qualified_names`, das den Namen hinter `@file:…` sonst als ausgeschriebenen liest):

- `import java.util.UUID import H` und `package core import H`: Kotlin verlangt zwischen Direktiven weder Umbruch noch `;`.
- `@file:Suppress("x") import H`: Die Zeile beginnt nicht mit der Direktive.
- `java.net/* */.http.HttpClient` als ausgeschriebener Name: Ein Kommentar unterbricht die Folge.
- Eine Datei mit Byte-Order-Mark: Das Muster passt nicht auf ihre erste Zeile.
- Eine Datei, deren Zeilen nur mit CR enden: Sie ist für a-check eine einzige Zeile.

Außerdem gilt eine ganze Zeile mit `import` oder `package` als Kopfzeile: Ein ausgeschriebener Name hinter `package core;` zählt nicht. Und ein `import` in einer mehrzeiligen Zeichenkette zählt als Import, obwohl er keiner ist.

Für Kommentare liest a-check jede Kotlin-Datei bereits mit dem Lexer ([ADR-0059](0059-kotlin-kommentare-aus-dem-lexer.md)).

## Entscheidung

1. In einer lesbaren Kotlin-Datei kommen die Importe aus den Token des Lexers. Eine **Direktive** beginnt mit `package` oder `import`, auf derselben Zeile gefolgt von einem Bezeichner, an einer dieser Stellen:
   am Anfang einer Zeile, hinter einer anderen Direktive oder hinter den Annotationen einer Zeile, die mit `@file:` beginnt, außerhalb von Klammern.
2. Zur Direktive gehören ihr Name, `.*`, `as` samt Alias und folgende `;`. Leerraum dazwischen stört nicht; ein Umbruch darf vor dem Punkt, vor `*`, vor `as` und vor `;` stehen, wie in Kotlin. Ein Kommentar ist kein Umbruch, auch wenn er einen enthält.
3. Backticks gehören nicht zum Symbol: ``a.`in`.B`` ergibt `a.in.B`. Sonst bleibt es wie bisher: Es endet vor dem ersten Zeichen, das kein ASCII-Bezeichnerzeichen und kein Punkt ist.
4. Nur die Token einer Direktive sind von den ausgeschriebenen Namen und den Deklarationen für `implements` ausgenommen, nicht mehr die ganze Zeile. Die Importe für `implements` kommen aus denselben Direktiven.
5. Ein Kommentar unterbricht einen ausgeschriebenen Namen nicht. Leerraum unterbricht ihn weiterhin.
6. Ein CR ohne folgendes LF ist in Kotlin ein Zeilenende, für alle Regeln, die die Datei lesen.
7. **Rückfall:** Kann der Lexer die Datei nicht lesen, gelten das bisherige Muster und der Hinweis „zweite Direktive auf derselben Zeile“. 
8. **Kein Import bleibt still:** In einer lesbaren Datei ist jedes `import` mit folgendem Namen, das keine Direktive nach Punkt 1 ist, eine Fundstelle `import hinter anderem Code — nicht extrahiert`. Eine Direktive ohne Symbol ist die Fundstelle
   `Import-Name beginnt nicht mit einem ASCII-Buchstaben oder _ — nicht extrahiert`. Beide stehen im Hinweis der Import-Zeilen. Als Name zählen `as`, `in`, `is` und `else` dort nicht.

**Beispieltabelle** — der umsetzende Slice macht sie zur Testtabelle; `H` steht für `java.net.http.HttpClient`, `⏎` für LF, `␍` für CR:

| Quelle | Importe | Bedingung, die die Zeile hält |
|---|---|---|
| `import a.B import H` | `a.B`, `H` | Direktive hinter Direktive |
| `package core import H` | `H` | auch hinter `package` |
| `import a.B; ; import H` | `a.B`, `H` | mehrere `;` |
| `import a.B as C import H` | `a.B`, `H` | Alias gehört zur Direktive |
| `import a.* import H` | `a.`, `H` | Stern gehört zur Direktive |
| `@file:Suppress("x", f(1)) import H` | `H` | hinter einer Datei-Annotation |
| `package core⏎;import H` | `H`, Zeile 2 | Umbruch vor `;` |
| `import a.B⏎as U import H` | `a.B`, `H` | Umbruch vor `as` |
| `import a.⏎* import H` | `a.`, `H` | Umbruch vor `*` |
| ``import `in`.B`` | `in.B` | Backticks |
| `@file:A(⏎import H⏎)` | keine, Hinweis | in Klammern beginnt keine Direktive |
| `import a⏎.B` | `a.B` | Umbruch vor dem Punkt |
| `import/*⏎*/a.B` | `a.B` | Kommentar ist kein Umbruch |
| `"""⏎import H⏎"""` | keine | Zeichenkette |
| `import(a)` | keine | kein Bezeichner dahinter |
| `x import H` | keine, Hinweis | nicht am Zeilenanfang |
| `import ü.B` | keine, Hinweis | kein Symbol |
| `<BOM>import H` | `H` | Byte-Order-Mark am Dateianfang |
| `package core␍␍import H␍` | `H`, Zeile 3 | CR beendet die Zeile |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nur melden (Mindestlösung im Issue) | klein | der Import bliebe ungeprüft |
| B — das Zeilenmuster wiederholt anwenden | kein Lexer nötig | `@file:` mit Klammern und Zeichenketten passt in kein Muster; die Kopfzeilen für Namen brauchten eine zweite Regel |
| C — nur den Dateikopf bis zur ersten Deklaration lesen | genau die Grammatik | ein Lesefehler im Kopf verlöre alle folgenden Importe still |
| **D — Direktiven aus den Token, an jeder Zeile der Datei (gewählt)** | eine Regel für Importe, Namen und `implements` | der Lexer erzeugt für jede Kotlin-Datei Token |

## Konsequenzen

- **Positiv:** Die Schreibweisen aus Issue #31 und `@file:… import H` ergeben denselben Befund wie die übliche.
- **Weniger falsche Befunde:** Ein `import` in einer mehrzeiligen Zeichenkette zählt in Kotlin nicht mehr. Deklarationen liest a-check weiter zeilenweise; dort bleibt diese Grenze.
- **Negativ:** Ein grüner Lauf kann rot werden, wenn dort ein Verstoß steht. Das ist die Absicht.
- **Grenze:** `import` ist in Kotlin auch als gewöhnlicher Name erlaubt. Heißt eine Annotation oder Variable so, kann a-check sie für eine Direktive halten (`@file:A @file:import import H` liefert `import` statt `H`) oder einen
  Hinweis ohne Grund geben (`mapOf(import to 1)`). Im Bestand kommt beides nicht vor.
- **Laufzeit:** linear in der Dateigröße; die Zahlen stehen in der Closure-Notiz des Slice.
- **Folgepflicht:** Lastenheft, Spezifikation, Handbuch und CHANGELOG nennen die Regel; die Grenze „nur die erste Direktive“ gilt für Kotlin nur noch bei nicht lesbaren Dateien.

## Fitness Function

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Beispieltabelle oben, die Dateien aus Issue #31, Laufzeit, je Bedingung eine Mutation | `make test` |
| a-check | Eigen-Architektur unverändert 0 Befunde | `make arch-check` |

## Re-Evaluierungs-Trigger

Ein gültiger Import in einer lesbaren Kotlin-Datei liefert weder ein Symbol noch einen Hinweis, außer neben einem Bezeichner, der selbst `import` heißt.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2027-01-01 | Proposed | slice-257 |
| 2027-01-01 | Accepted — unabhängiger Review geschlossen, kein HIGH oder MEDIUM offen | slice-257 |
