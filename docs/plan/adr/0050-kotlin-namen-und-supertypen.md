# ADR-0050 — Kotlin-Textmodell: voll qualifizierte Namen als Kanten und Supertypen für `implements`, auf dem Lexer von `shapes`

- **Status:** Proposed
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-EXTRACT-003](../../../spec/lastenheft.md#ac-fa-extract-003),
  [AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015),
  [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [ADR-0002](0002-text-heuristische-extraktion.md) (Text-Heuristik),
  [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md) (Kotlin-Deklarationsindex),
  [ADR-0041](0041-shapes-sollform-je-datei.md) (Kotlin-Lexer), [ADR-0035](0035-grenz-diagnose-gegen-globs.md)
  (Grenz-Diagnose der Importe — unberührt, siehe Punkt 7), [ADR-0046](0046-build-kanten-gradle-kotlin.md)
  (Vorbild des eigenen Hinweis-Blocks)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`qualified_names`, `implements`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (Namen und Supertypen), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Regel `implements`), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)
  (Hinweis des Kotlin-Textmodells).

## Kontext

GitHub-Issues #20 (voll qualifizierte Namen ohne Import) und #19 („implementiert"), beide für ein
Kotlin-Gradle-Projekt (#25). Beide erweitern, was a-check aus einer Kotlin-Datei liest: über die
Import-Zeilen hinaus die Namen im Code und die Supertypen einer Klasse.

Gelesen gegen den Code: Die Import-Extraktion arbeitet zeilenweise auf der kommentar-bereinigten Quelle
(`prepSource`, Zeichenketten bleiben stehen, [ADR-0034](0034-stripcomments-string-literale.md)); ein
Name in einer Zeichenkette sähe dort aus wie Code. Der Deklarationsindex liest Top-Level-Namen per
Regex, ohne Art und ohne Supertypen. Der Kotlin-Lexer von `shapes` (`lexKotlin`,
[ADR-0041](0041-shapes-sollform-je-datei.md)) kennt Zeichenketten, Roh-Zeichenketten, Vorlagen,
verschachtelte Kommentare und Backtick-Bezeichner und liefert Token mit Zeile — eine Vorlage `${…}` ist
dort Teil des Zeichenketten-Tokens, nicht Code; Klammern `<`/`>` sind für ihn gewöhnliche Zeichen. Er
bricht bei einer unvollständigen Datei mit einem Fehler ab. Die Grenz-Diagnose der Importe
(`writeLimitNotice`) spricht in Kopf- und Abhilfe-Zeile über *Import-Zeilen* und bleibt baumfrei
([ADR-0035](0035-grenz-diagnose-gegen-globs.md)).

**Gemessen** (2026-12-01, nachgezählt im Review): voll qualifizierte Namen mit dem eigenen Präfix stehen
bei d-migrate in `src/main` auf 452 Zeilen außerhalb von `import`/`package`, davon rund 200 in
Kommentaren (KDoc-Referenzen `[dev.dmigrate.…]`) und rund 250 im Code (Parameter- und Feldtypen wie
`options: dev.dmigrate.driver.data.ImportOptions = …`, Typargumente `List<dev.dmigrate.…>`). Der
Schalter liefert dort also viele Kanten; ob sie Befunde sind, entscheiden die Kanten-Regeln, und das
zeigt die Gegenprobe der Umsetzung. Supertyp-Listen in d-migrate und belief-agent stehen in den Formen
`class X(…) : Port {`, `data object Y : Decision`, `internal object Z : Provider<T> {`.

## Entscheidung

1. **Nur Kotlin, auf dem Lexer von `shapes`.** Beide Leser arbeiten auf den Token von `lexKotlin`:
   Kommentare, Zeichenketten und Vorlagen darin sind nie Code. **Java ist ausgenommen** — seine
   Kommentare sind nicht verschachtelt (`/* /* */` endet beim ersten `*/`), seine Textblöcke maskieren
   anders; der Kotlin-Lexer verschluckte dort Code, die nicht fail-sichere Fehlrichtung.
2. **`qualified_names: [kotlin]`** (geschlossene Menge; Exit 2, wenn `languages` Kotlin nicht scannt).
   Ein **Name** ist eine maximale Folge Bezeichner (`.` Bezeichner)+ aus Code-Token ohne Leerraum- oder
   Kommentar-Token dazwischen. Nicht gelesen werden die Token einer **Zeile**, deren erstes Code-Token
   der Bezeichner `package` oder `import` ist — die Zeile, nicht die Anweisung: eine Anweisung reicht im
   Zerleger über einen Stern-Import hinaus bis in die nächste Deklaration. Ein Name zählt, wenn er mit
   `<package_base>.` beginnt oder ein `tech`-Muster trifft; ohne `package_base` nur über `tech`. Das
   **Symbol** endet beim ersten Segment, das mit einem Großbuchstaben beginnt — Kotlins Konvention für
   Typen —, sonst ist es der ganze Name. Je Datei zählt jedes Symbol einmal (erste Zeile); ein Symbol,
   das die Datei importiert, zählt nur als Import. Die Kanten sind gewöhnliche Importe der Datei.
3. **Bruchstück am Umbruch.** Ein Name **ohne** Typ-Segment, auf den `.` und ein Zeilenumbruch folgen
   oder dem eine Zeile folgt, die mit `.` beginnt, ist ein Bruchstück: er zählt **nicht** — sonst
   träfe sein Paket-Präfix als Kante —, und wenn die Verbindung beider Teile mit `<package_base>.`
   beginnt, steht er im Hinweis (Punkt 7). Ein Name **mit** Typ-Segment vor einem Umbruch
   (`dev.example.Config` und `.builder()` in der nächsten Zeile) zählt wie jeder andere: der Typ ist
   vollständig, was folgt, ist ein Aufruf.
4. **Supertypen und Art.** Eine Deklaration ist ein Code-Token `class`, `object` oder `interface`, dem
   kein `::` vorausgeht, mit einem folgenden Bezeichner (der Name) — oder `object` direkt gefolgt von `:`
   (anonym). Nach dem Namen werden Typparameter `<…>`, Modifizierer, Annotationen samt Argumenten,
   `constructor` und eine Parameterliste `(…)` übergangen; folgt `:`, reicht die **Supertyp-Liste** bis
   `{`, bis zum Bezeichner `where` oder bis zum Ende der Anweisung. Getrennt wird an Kommata auf oberster
   Ebene, wobei `(`, `[`, `{` **und** `<` öffnen und `)`, `]`, `}` und `>` schließen — ein `>`, dem `-`
   vorausgeht (`->` in Funktionstypen), schließt nicht. Je Eintrag ist der **Typname** die führende
   Folge Bezeichner (`.` Bezeichner)*; ein Eintrag, der mit `(` beginnt (Funktionstyp), hat keinen.
   Jede `interface`-Deklaration (auch nach `fun`, `sealed`, `expect`) kommt mit ihrem **vollen Namen**
   in den Schnittstellen-Index — Paket der Datei, umschließende Deklarationen, Name
   (`pkg.Outer.Inner`) — samt Datei.
5. **Auflösung eines Supertyps** — die erste Stufe gewinnt: (1) der Name, wie er dasteht, als voller
   Name; (2) Paket der Datei + Name (auch für `Outer.Inner`); (3) ein Import, dessen **lokaler Name**
   (der Alias, wenn es einen gibt, sonst das letzte Segment) dem ersten Segment des Namens gleicht —
   Import + Rest des Namens; (4) je Stern-Import `a.b.*` in Paketname-Reihenfolge `a.b.` + Name. Eine
   Stufe trifft, wenn der volle Name im Index steht. Trifft keine, wird der Supertyp nicht beurteilt —
   jeder fremde (`Exception`, `Comparable`) wäre sonst Rauschen. Steht ein voller Name im Index für
   Dateien in **verschiedenen** Schichten (`expect`/`actual` über Module), ist er mehrdeutig: nicht
   beurteilt, und der Hinweis nennt ihn.
6. **Regel `implements`**, opt-in über `implements: [{iface_layer, impl_layer}]`; ein Wert trifft die
   Schicht dieses Namens, sonst jede Schicht dieser effektiven Rolle, und ein Wert, der weder Schicht
   noch die Rolle einer Schicht ist, ist Exit 2 (er könnte nie treffen). Für jede Deklaration aus
   Punkt 4 in einer Datei außerhalb `composition_root`, deren Schicht `impl_layer` trifft, und jeden
   aufgelösten Supertyp, dessen Datei in einer Schicht liegt, die `iface_layer` desselben Eintrags
   trifft — ein Befund an der Zeile der Deklaration: `<name> implementiert <voller Name der
   Schnittstelle> aus <iface-schicht> (<impl-schicht>)`; ein anonymes `object` heißt `object`.
7. **Ein eigener Hinweis-Block**, wie der Build-Hinweis ([ADR-0046](0046-build-kanten-gradle-kotlin.md)):
   `Hinweis: <n> Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:`, je Fundstelle
   `pfad:zeile: form`, sortiert, gedeckelt, Abhilfe-Zeile. Formen: `voll qualifizierter Name über
   Zeilenumbruch`, `Datei für Namen und Supertypen nicht lesbar` (Zeile 1 — die Datei lässt sich nicht
   lexen; ihre Importe liest die zeilenweise Extraktion weiter), `Schnittstelle mehrdeutig (<name>)`.
   Er steht nach der Grenz-Diagnose der Importe; deren Kopfzeile über *Import-Zeilen* und ihre
   Baumfreiheit bleiben unberührt (die Mehrdeutigkeit liest den Index).

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | der Umweg am Import vorbei bleibt eine Lücke jeder Regel; „implementiert" ist unsichtbar |
| B — Regex über die kommentar-bereinigte Quelle | wenige Zeilen | Zeichenketten bleiben stehen (ADR-0034) — ein Name in einem Text würde Kante; Supertyp-Listen über mehrere Zeilen und mit Klammern sind per Regex nicht zu fassen |
| C — Kotlin **und** Java auf demselben Lexer | eine Lösung für die JVM | der Kotlin-Lexer verschluckt Java-Code hinter `/* /* */` — die nicht fail-sichere Richtung |
| **D — Kotlin auf `lexKotlin`, Java ausgenommen, eigener Hinweis-Block (gewählt)** | eine geprüfte Lexik; Kommentare, KDoc und Zeichenketten sind nie Code; belegter Konsument ist Kotlin | Java braucht einen eigenen Lexer, wenn ein Konsument kommt |

## Konsequenzen

- **Viele Kanten bei Konsumenten, die Typen ausschreiben** (d-migrate: rund 250 Code-Zeilen). Die
  meisten liegen auf erlaubten Kanten; welche Befunde entstehen, misst die Gegenprobe der Umsetzung.
- **Jede Kotlin-Datei wird ein zweites Mal gelesen**, wenn einer der Schalter gesetzt ist; ohne beide
  bleibt die Extraktion wie heute.
- **Großschreibung ist eine Annahme.** Ein Paket mit Großbuchstaben oder ein klein geschriebener Typ
  verschiebt das Symbol; die Auflösung findet dann keine Datei oder ein Paket-Verzeichnis.
- **Ein Symbol und ein Import vergleichen sich wörtlich.** Importiert eine Datei `a.b.Repo.Companion`
  und schreibt `a.b.Repo.Companion.of` aus, sind das zwei Symbole (`a.b.Repo.Companion` und `a.b.Repo`).

## Fitness Function (falls maschinell prüfbar)

`make test` — Namen: Treffer unter `package_base`, Treffer über `tech`, kein Treffer in Kommentar, KDoc,
Zeichenkette, Roh-Zeichenkette, Vorlage, `package`-/`import`-Zeile — auch nicht in der Deklaration nach
einem Stern-Import, die wird gelesen; Symbol bis zum Typ; einmal je Datei; Import geht vor; Bruchstück
am Umbruch ohne Kante und im Hinweis; Typ vor Umbruch als Kante; nicht lexbare Datei im Hinweis.
Supertypen: jede Form aus Punkt 4 (mehrzeilig, Annotation am Konstruktor, `by`, Typargumente mit
Komma, Funktionstyp mit `->`, `where`, anonymes `object`, `X::class` keine Deklaration), jede Stufe aus
Punkt 5 samt Alias und verschachtelter Schnittstelle, Mehrdeutigkeit im Hinweis, fremder Supertyp ohne
Befund; Regel mit Schicht und Rolle, Composition Root, jeder Exit-2-Fall, ohne Schalter byte-gleich.
Gegenprobe an Kopien von d-migrate und belief-agent.

## Re-Evaluierungs-Trigger

- Ein Java-Konsument fragt Namen oder `implements` an (dann ein eigener Java-Lexer).
- Die Gegenprobe oder ein Konsument zeigt Fehlkanten aus der Großschreibungs-Annahme.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-236 |
| 2026-12-01 | Nach dem Review überarbeitet (Messung korrigiert, `<…>` als Klammer, `import`-Zeile statt -Anweisung, Bruchstück am Umbruch, Alias, verschachtelte Schnittstellen, eigener Hinweis-Block, Exit 2 für wirkungslose Konfiguration) | Review-Report `2026-12-01-slice-236-jvm-textmodell-anforderung` |
