# ADR-0050 — Kotlin-Textmodell: voll qualifizierte Namen als Kanten und Supertypen für `implements`, auf dem Lexer von `shapes`

- **Status:** Proposed
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-EXTRACT-003](../../../spec/lastenheft.md#ac-fa-extract-003),
  [AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015),
  [AC-FA-EXTRACT-001](../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [ADR-0002](0002-text-heuristische-extraktion.md) (Text-Heuristik), [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md)
  (Kotlin-Deklarationsindex), [ADR-0041](0041-shapes-sollform-je-datei.md) (Kotlin-Lexer),
  [ADR-0031](0031-heuristik-grenzen-diagnose.md) (Grenz-Diagnose)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`qualified_names`, `implements`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (Namen und Supertypen), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Regel `implements`), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)
  (zwei neue Grenz-Formen).

## Kontext

GitHub-Issues #20 (voll qualifizierte Namen ohne Import) und #19 („implementiert"), beide für ein
Kotlin-Gradle-Projekt (#25). Beide erweitern, was a-check aus einer Kotlin-Datei liest: über die
Import-Zeilen hinaus die Namen im Code und die Supertypen einer Klasse.

Gelesen gegen den Code: Die Import-Extraktion arbeitet zeilenweise auf der kommentar-bereinigten Quelle
(`prepSource`, Zeichenketten bleiben stehen, [ADR-0034](0034-stripcomments-string-literale.md)); ein
Name in einer Zeichenkette sähe dort aus wie Code. Der Deklarationsindex ([ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md))
liest Top-Level-Namen per Regex, ohne Art und ohne Supertypen. Der Kotlin-Lexer von `shapes`
(`lexKotlin`, [ADR-0041](0041-shapes-sollform-je-datei.md)) kennt Zeichenketten, Roh-Zeichenketten,
Vorlagen, verschachtelte Kommentare und Backtick-Bezeichner vollständig und liefert Token mit Zeile;
er bricht bei einer unvollständigen Datei mit einem Fehler ab. Die Grenz-Diagnose kennt Klasse 1
(*nicht extrahiert*, aus der Schreibweise, baumfrei) über `FileImports.Limits`.

**Gemessen** (2026-12-01): voll qualifizierte Namen mit dem eigenen Präfix stehen bei d-migrate fast
nur in KDoc-Referenzen (`[dev.dmigrate.core.cancel.CancellationToken]`) — in Kommentaren, die der Lexer
ausschließt; ein zeilenweiser Regex über die bereinigte Quelle fände sie nicht, aber ein Zeichenketten-
Inhalt wäre dort ein Fehlgriff. Supertyp-Listen in d-migrate und belief-agent stehen in den Formen
`class X(…) : Port {`, `data object Y : Decision`, `internal object Z : Provider<T> {`, `data class
F(val f: Boolean) : Konfiguration {`.

## Entscheidung

1. **Nur Kotlin, auf dem Lexer von `shapes`.** Beide Leser arbeiten auf den Token von `lexKotlin`:
   Kommentare und Zeichenketten sind damit nie Code. **Java ist ausgenommen** — seine Kommentare sind
   nicht verschachtelt (`/* /* */` endet beim ersten `*/`), seine Textblöcke maskieren anders; der
   Kotlin-Lexer verschluckte dort Code, die eine nicht fail-sichere Fehlrichtung. Lässt sich eine Datei
   nicht lexen, entfallen für sie Namen und Supertypen, und die Grenz-Diagnose nennt sie
   (`Datei für Namen und Supertypen nicht lesbar`); der Scan bricht nicht ab — die Importe der Datei
   liest die zeilenweise Extraktion wie bisher.
2. **`qualified_names: [kotlin]`** (Liste, geschlossene Menge) schaltet die Namen ein. Ein **Name** ist
   eine Folge Bezeichner (`.` Bezeichner)+ aus Code-Token ohne Leerraum-Token dazwischen, maximal
   ausgedehnt; Token in der `package`-Zeile und in `import`-Zeilen zählen nicht. Er zählt, wenn er mit
   `<package_base>.` der Kotlin-Auflösung beginnt **oder** ein `tech`-Muster trifft. Das **Symbol** endet
   beim ersten Segment, das mit einem Großbuchstaben beginnt — Kotlins Konvention für Typen —, sonst ist
   es der ganze Name. Je Datei zählt jedes Symbol einmal (erste Zeile), und ein Symbol, das die Datei
   importiert, zählt nur als Import. Die Kanten sind gewöhnliche Importe der Datei: Auflösung, alle
   Regeln, `allowed_imports`, `ignore_symbols`.
3. **Umbruch im Grenz-Hinweis.** Endet ein Name mit `.` vor einem Zeilenumbruch, oder beginnt eine Zeile
   mit `.` direkt nach einem Namen, und beginnt die Verbindung beider mit `<package_base>.`, nennt die
   Grenz-Diagnose die Zeile (`voll qualifizierter Name über Zeilenumbruch`). Die Form ist aus Schreibweise
   und Konfiguration entscheidbar, also Klasse 1 — baumfrei wie die übrigen.
4. **Supertypen und Art.** Zu jeder `class`-, `object`- (auch `companion object`, anonymes `object :`) und
   `enum class`-Deklaration auf jeder Tiefe liest der Leser die Supertyp-Liste: nach dem Kopf (Name,
   Typparameter, Modifizierer, `constructor`, Parameterliste in Klammern) folgt `:`, dann durch Kommata
   auf oberster Klammer-Ebene getrennte Einträge bis `{`, `where` oder dem Ende der Anweisung; je
   Eintrag zählt der Typname ohne Typargumente, Konstruktor-Aufruf und `by …`. Jede `interface`-Deklaration
   (auch `fun interface`, `sealed interface`) kommt mit Paket, Name und Datei in einen Index der
   Schnittstellen.
5. **Auflösung eines Supertyps** — die erste Stufe gewinnt: der ausgeschriebene Name (`a.b.C`); ein
   Import mit gleichem letzten Segment (auch mit `as`-Alias: der Alias ist der lokale Name); eine
   Schnittstelle gleichen Namens im eigenen Paket; ein Stern-Import `a.b.*`, wenn `a.b.C` im Index
   steht. Führt keine Stufe auf eine Schnittstelle im Index, wird der Supertyp nicht beurteilt — er ist
   eine Klasse oder fremd, und jeder fremde Supertyp (`Exception`, `Comparable`) wäre sonst Rauschen.
6. **Regel `implements`**, opt-in über `implements: [{iface_layer, impl_layer}]` (Schicht vor Rolle):
   für jede Deklaration aus Punkt 4 in einer Datei, deren Schicht `impl_layer` trifft, und jeden
   aufgelösten Supertyp, dessen Datei in einer Schicht liegt, die `iface_layer` trifft — ein Befund an
   der Zeile der Deklaration: `<klasse> implementiert <schnittstelle> aus <iface-schicht>
   (<impl-schicht>)` (ein anonymes `object` heißt `object`). Unabhängig von Kanten und Importen; die
   Composition Root ist ausgenommen.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | der Umweg am Import vorbei bleibt eine Lücke jeder Regel; „implementiert" ist unsichtbar |
| B — Regex über die kommentar-bereinigte Quelle | wenige Zeilen | Zeichenketten bleiben stehen (ADR-0034) — ein Name in einem Text würde Kante; Supertyp-Listen über mehrere Zeilen und mit Klammern sind per Regex nicht zu fassen |
| C — Kotlin **und** Java auf demselben Lexer | eine Lösung für die JVM | der Kotlin-Lexer verschluckt Java-Code hinter `/* /* */` — die nicht fail-sichere Richtung |
| **D — Kotlin auf `lexKotlin`, Java ausgenommen (gewählt)** | eine geprüfte Lexik; Kommentare, KDoc und Zeichenketten sind nie Code; belegter Konsument ist Kotlin | Java braucht einen eigenen Lexer, wenn ein Konsument kommt |

## Konsequenzen

- **Jede Kotlin-Datei wird ein zweites Mal gelesen**, wenn einer der Schalter gesetzt ist; ohne beide
  bleibt die Extraktion wie heute.
- **Großschreibung ist eine Annahme.** Ein Paket mit Großbuchstaben oder ein klein geschriebener Typ
  verschiebt das Symbol; die Auflösung findet dann keine Datei oder ein Paket-Verzeichnis — die Kante
  bleibt extern oder trifft die Schicht des Pakets.
- **Supertyp-Auflösung über einfache Namen** kann bei gleichnamigen Schnittstellen in zwei Paketen nur
  über Import oder Paket entscheiden; ein Stern-Import auf beide Pakete wählt die erste Fundstelle nach
  Paketname — benannt, nicht gemessen.

## Fitness Function (falls maschinell prüfbar)

`make test` — Namen: Treffer unter `package_base`, Treffer über `tech`, kein Treffer in Kommentar, KDoc,
Zeichenkette, Roh-Zeichenkette, Vorlage, `package`/`import`; Symbol bis zum Typ; einmal je Datei;
Import geht vor; Umbruch im Grenz-Hinweis; nicht lexbare Datei im Grenz-Hinweis. Supertypen: jede Form
aus Punkt 4 (mehrzeilig, Annotation am Konstruktor, `by`, Typargumente, `where`, anonymes `object`),
jede Stufe aus Punkt 5, fremder Supertyp ohne Befund; Regel mit Schicht und Rolle, Composition Root,
ohne Block byte-gleich. Gegenprobe an Kopien von d-migrate und belief-agent.

## Re-Evaluierungs-Trigger

- Ein Java-Konsument fragt Namen oder `implements` an (dann ein eigener Java-Lexer).
- Ein Konsument findet in der Gegenprobe mehr als vereinzelte Fehlkanten aus der Großschreibungs-Annahme.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-236 |
