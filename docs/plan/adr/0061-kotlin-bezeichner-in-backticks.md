# ADR-0061 — Kotlin-Bezeichner in Backticks zählen wie ohne

- **Status:** Accepted
- **Datum:** 2027-01-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2027-01-01: GitHub-Issue #32 umsetzen)
- **Bezug:** [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-EXTRACT-003](../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)
- **Schärft:** [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) — was im Kotlin-Textmodell und im Index der Top-Level-Deklarationen ein Bezeichner ist.
- **Ergänzt:** [ADR-0050](0050-kotlin-namen-und-supertypen.md), Punkte 2 und 4. [ADR-0060](0060-kotlin-direktiven-aus-dem-lexer.md) Punkt 3 regelt dasselbe für Importe. [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md): der Index.

## Kontext

Der Kotlin-Lexer liefert einen Bezeichner in Backticks als ein Token, das Textmodell behandelte es wie eine Zeichenkette. Gemessen mit `v0.29.4`, jeweils ohne Befund und ohne Hinweis:

- ``val c: java.net.`http`.HttpClient?`` mit `qualified_names` und dem `tech`-Muster `java.net.http`.
- ``class A : d.`port`.Clock``, ``class A : `Clock` `` und ``class `A` : d.port.Clock`` mit `implements`.
- ``class `Repo` `` in einem Paket, das auf zwei Wurzeln verteilt ist: Der Index kennt `Repo` nicht, und ein Name oder Import darauf löst auf keine Schicht auf.

Für Kotlin sind beide Schreibweisen derselbe Name, und der Import ``import java.net.`http`.HttpClient`` zählt bereits so.

## Entscheidung

1. Im Kotlin-Textmodell ist ein Bezeichner in Backticks ein Bezeichner wie jeder andere: als Segment eines ausgeschriebenen Namens an jeder Stelle, als Name einer Deklaration, als Supertyp und in einer Annotation.
2. Die Backticks gehören nicht zum Namen. Der Text dazwischen bleibt, wie er ist, auch mit Leerzeichen. Die Regel, dass das Symbol am ersten großgeschriebenen Segment endet, gilt für ihn genauso.
3. Ein Bezeichner in Backticks ist nie ein Schlüsselwort: ``class A : `where` `` hat den Supertyp `where`.
4. Der Index der Top-Level-Deklarationen liest einen Namen in Backticks ohne diese. Ein Empfänger oder eine Annotation mit Backticks verdeckt die Deklaration nicht.

**Beispieltabelle** — der umsetzende Slice macht sie zur Testtabelle; `H` steht für `java.net.http.HttpClient`:

| Quelle | Ergebnis | Bedingung, die die Zeile hält |
|---|---|---|
| ``val c: java.net.`http`.HttpClient?`` | Name `H` | Segment in der Mitte |
| ``val c: `java`.net.http.HttpClient?`` | Name `H` | erstes Segment |
| ``val c: java.net.http.`HttpClient`?`` | Name `H` | letztes Segment, Großschreibung ohne Backtick gemessen |
| ``val c = java.net.`http`⏎.HttpClient()`` | Hinweis | Umbruch hinter einem Backtick-Segment |
| ``val c = java.net.⏎`http`.HttpClient()`` | Hinweis | Umbruch davor |
| ``val x = `a`.dev.example.a.Repo`` mit `package_base: dev.example` | nichts | der Name beginnt beim Backtick-Segment |
| ``fun `java.net.http.X geht`() {}`` | nichts | ein einzelner Bezeichner ist kein ausgeschriebener Name |
| `"x".java.net.http.HttpClient` | Name `H` | eine Zeichenkette ist kein Segment |
| `java.net.http."x".HttpClient` | Name `java.net.http` | auch nicht hinter dem Punkt |
| ``class `A` : d.`port`.Clock`` | `A` mit Supertyp `d.port.Clock` | Deklaration und Supertyp |
| ``class A : `where`, B`` | Supertypen `where`, `B` | kein Schlüsselwort |
| ``fun Pool.`asJdbc`()`` in Spalte 0 | Index: `asJdbc` | Name der Funktion, nicht des Empfängers |
| ``class A @`x`.`Inject` constructor() : B`` | Supertyp `B` | Annotation im Kopf |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nur einen Hinweis geben (Mindestlösung im Issue) | klein | der Verstoß bliebe grün, obwohl der Name eindeutig ist |
| B — nur `qualified_names` ändern | deckt das Issue | dieselbe Lücke bliebe in `implements` still |
| **C — ein Bezeichner-Begriff für alle Leser (gewählt)** | eine Regel für Namen, Supertypen und Index, dieselbe wie bei Importen | mehr Testzeilen |

## Konsequenzen

- **Positiv:** Namen und Supertypen mit Backticks ergeben denselben Befund wie ohne.
- **Negativ:** Ein grüner Lauf kann rot werden, wenn dort ein Verstoß steht. Das ist die Absicht.
- **Weniger falsche Befunde:** In `` `x`.dev.example.a.Repo`` zählte bisher der Teil hinter dem Backtick als Name unter `package_base`; jetzt ist der ganze Ausdruck ein Name und trifft nicht, wie ohne Backticks.
- **Exit 2:** Steht ``class `Repo` `` in einer Wurzel und eine gleichnamige Deklaration in einer zweiten mit anderer Schicht, ist die Auflösung mehrdeutig und bricht mit Exit 2 ab, wie ohne Backticks. Bisher blieb der Lauf grün.
- **Index:** In ``val Pool.`size` `` galt bisher der Empfänger `Pool` als deklariert; jetzt ist es `size`.
- **Folgen des vollständigen Namens:** ``java.net.http.`x`⏎.Foo()`` war ein Befund für `java.net.http` und steht jetzt wie ohne Backticks im Hinweis zum Zeilenumbruch; trägt der erste Teil schon den Typ, bleibt es ein Befund. ``class A : Clock.`Nope` `` galt als `Clock` und löst jetzt als `Clock.Nope` auf.
- **Grenze:** Ein `tech`-Muster trifft auch im Text eines Bezeichners. ``super.`nutzt ktor`()`` trifft das Muster `ktor`, wie heute `super.nutztktor()`. Ein allein stehender Testname trifft nie.
- **Folgepflicht:** Lastenheft, Spezifikation, Handbuch und CHANGELOG nennen die Regel.

## Fitness Function

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Beispieltabelle oben, je Bedingung eine Mutation | `make test` |
| a-check | Eigen-Architektur unverändert 0 Befunde | `make arch-check` |

## Re-Evaluierungs-Trigger

Ein Name oder Supertyp mit Backticks ergibt ein anderes Ergebnis als derselbe ohne, obwohl beide in Kotlin gültig sind.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2027-01-01 | Proposed | slice-259 |
| 2027-01-01 | Accepted — unabhängiger Review geschlossen, kein HIGH oder MEDIUM offen | slice-259 |
