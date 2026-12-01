# ADR-0050 — Kotlin-Textmodell: voll qualifizierte Namen als Kanten und Supertypen für `implements`, auf dem Lexer von `shapes`

- **Status:** Accepted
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

**Gemessen** (2026-12-01; Zeilen-Zähler mit `grep` und `perl`, die Kommentar und Zeichenkette
verschieden erkennen — 468 = 267 Code + 201 Kommentar mit `grep` im Review, 463 mit `perl`; eine erste
Zählung dieses Laufs ergab 452 und ist nicht reproduziert): voll qualifizierte Namen mit dem eigenen
Präfix stehen bei d-migrate in `src/main` auf rund 460 Zeilen außerhalb von `import`/`package`, davon rund 200 in
Kommentaren (KDoc-Referenzen `[dev.dmigrate.…]`) und rund 260 im Code (Parameter- und Feldtypen wie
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
   der Bezeichner `package` oder `import` ist und dem ein Bezeichner folgt (ein Aufruf `import(…)` ist
   keine solche Zeile) — die Zeile, nicht die Anweisung: eine Anweisung reicht im Zerleger über einen
   Stern-Import hinaus bis in die nächste Deklaration. Ein Name zählt, wenn er mit
   `<package_base>.` beginnt oder ein `tech`-Muster trifft; ohne `package_base` nur über `tech`. Das
   **Symbol** endet beim ersten Segment, das mit einem Großbuchstaben beginnt — Kotlins Konvention für
   Typen —, sonst ist es der ganze Name. Je Datei zählt jedes Symbol einmal (erste Zeile); ein Symbol,
   das die Datei importiert, zählt nur als Import. Die Kanten sind gewöhnliche Importe der Datei.
3. **Namen über Zeilenumbrüche.** Folgen Bezeichner (`.` Bezeichner)* — auch aus einem einzigen
   Segment —, die nur durch Zeilenumbrüche getrennt sind, an die je ein `.` grenzt, bilden eine
   **Verbindung** (`java` · `.sql` · `.Timestamp` über drei Zeilen; die Probe des Anfragenden). Trägt ihr
   erster Teil ein großgeschriebenes Segment, zählt er wie jeder Name — der Typ ist vollständig, was
   folgt, ist ein Aufruf (`dev.example.Config` und `.builder()` in der nächsten Zeile). Sonst zählt
   **kein** Teil — ein Paket-Präfix träfe sonst als Kante —, und beginnt die Verbindung mit
   `<package_base>.` oder trifft sie ein `tech`-Muster, steht sie im Hinweis (Punkt 7). Eine Kante
   aus der Verbindung zu machen, hieße eine Aufrufkette (`repo` · `.find()`) als Name zu lesen.
4. **Supertypen und Art.** Eine Deklaration ist ein Code-Token `class`, `object` oder `interface`, dem
   kein `::` vorausgeht, mit einem folgenden Bezeichner (der Name); ein `object` ohne folgenden
   Bezeichner ist anonym (`object : X`) oder — nach `companion` — das `Companion`. **Kopf:** nach dem
   Namen werden übergangen: Typparameter `<…>` (balanciert über `<`/`>`, ein `>` direkt nach `-` zählt
   nicht), Modifizierer, Annotationen `@a.b.Name` (auch `@Ziel:Name`) samt `(…)`, `constructor`, eine
   Parameterliste `(…)` (balanciert über `(`/`)`, ihr Inhalt zählt nicht). Folgt dann `:`, beginnt die
   **Supertyp-Liste**. **Liste:** die Ebene zählen nur `(`/`[`/`{`; die Liste endet an `{` oder am
   Bezeichner `where` auf Ebene 0, oder an einem Zeilenumbruch auf Ebene 0 **nachdem der erste
   Eintrag begonnen hat** (ein Typname gelesen oder ein Funktionstyp mit `(` geöffnet; eine Annotation
   beginnt keinen Eintrag), vor dem kein `,` steht und nach dem kein `,` folgt — ktlint bricht lange Köpfe nach `:`
   um (d-migrate: 44 Köpfe), und dieser Umbruch beendet nichts. **Eintrag:** Kommata auf Ebene 0
   trennen. Ein Eintrag beginnt nach optionalen Annotationen mit seinem **Typnamen** — Bezeichner
   (`.` Bezeichner)* —; ist das nächste Code-Token `<`, werden die Typargumente bis zum passenden `>`
   übergangen (Kommata und Umbrüche darin zählen nicht, `->` zählt nicht), und alles Weitere bis zum
   nächsten Komma auf Ebene 0 (Konstruktor-Argumente, `by …`) gehört zum Eintrag, ohne zu zählen. Ein
   Vergleich `a > b` steht damit immer in `(…)` oder `{…}` und berührt die Liste nicht. Ein Eintrag,
   der mit `(` beginnt (Funktionstyp), hat keinen Typnamen. Jede **benannte** Deklaration kommt mit
   ihrem **vollen Namen** — Paket der Datei, umschließende Deklarationen (deren Rumpf — das `{…}`, das die
   Supertyp-Liste beendet, sonst das erste `{` auf Ebene 0 nach Kopf, Liste oder `where`-Bedingungen —
   sie enthält; ein unbenanntes `companion object` heißt `Companion`), Name —, ihrer **Art**
   (`interface`, auch nach `fun`, `sealed`, `expect`; sonst Klasse) und ihrer Datei in den
   **Typ-Index**.
5. **Auflösung eines Supertyps** — Kotlins Reihenfolge, die erste Stufe gewinnt; `F` ist das erste
   Segment des Namens, `R` der Rest: (1) je umschließende Deklaration der implementierenden Klasse, von
   innen nach außen, deren voller Name + `.` + Name; (2) ein Import, dessen **lokaler Name** (der Alias,
   wenn es einen gibt, sonst das letzte Segment) `F` gleicht — der Import, gefolgt von `.` + `R`; (3)
   Paket der Datei + Name; (4) je Stern-Import `a.b.*` in Paketname-Reihenfolge `a.b.` + Name; (5) bei
   einem Namen mit Punkt der Name, wie er dasteht. Kotlin löst das erste Segment zuerst als Typ auf:
   `Outer.Inner` ist ein verschachtelter Typ, wenn `Outer` sichtbar ist, und erst sonst ein Paketpfad.
   Stufe (2) und (5) **entscheiden**, sobald sie greifen, auch für einen Typ außerhalb des Index —
   `import java.time.Clock` verdeckt wie in Kotlin ein `Clock` aus einem Stern-Import; die Stufen (1),
   (3) und (4) treffen, wenn der volle Name im Typ-Index steht, gleich welcher Art. Ein Index nur aus
   Schnittstellen könnte das nicht: eine Klasse oder ein fremder Typ auf höherer Stufe würde
   übersprungen und eine Schnittstelle tieferer Stufe fälschlich getroffen. Beurteilt wird nur eine
   Schnittstelle — ein voller Name mit mehreren Einträgen ist eine, wenn einer der Einträge eine ist;
   jeder fremde Supertyp (`Exception`, `Comparable`) wäre sonst Rauschen. Haben die Einträge einer
   Schnittstelle nicht alle dieselbe Schicht (keine Schicht ist ein eigener Wert; `expect`/`actual`
   über Module), ist sie mehrdeutig: nicht beurteilt, und der Hinweis nennt sie.
6. **Regel `implements`**, opt-in über `implements: [{iface_layer, impl_layer}]`; ein Wert trifft die
   Schicht dieses Namens, sonst jede Schicht dieser effektiven Rolle, und ein Wert, der weder Schicht
   noch die Rolle einer Schicht ist, ist Exit 2 (er könnte nie treffen). Für jede Deklaration aus
   Punkt 4 in einer Datei außerhalb `composition_root`, deren Schicht `impl_layer` trifft, und jeden
   aufgelösten Supertyp, dessen Datei in einer Schicht liegt, die `iface_layer` desselben Eintrags
   trifft — ein Befund an der Zeile der Deklaration: `<name> implementiert <voller Name der
   Schnittstelle> aus <iface-schicht> (<impl-schicht>)`; ein anonymes `object` heißt `object`, ein
   unbenanntes `companion object` heißt `Companion`.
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

- **Viele Kanten bei Konsumenten, die Typen ausschreiben** (d-migrate: rund 260 Code-Zeilen). Die
  meisten liegen auf erlaubten Kanten; welche Befunde entstehen, misst die Gegenprobe der Umsetzung.
- **Jede Kotlin-Datei wird ein zweites Mal gelesen**, wenn einer der Schalter gesetzt ist; ohne beide
  bleibt die Extraktion wie heute.
- **Großschreibung ist eine Annahme.** Ein Paket mit Großbuchstaben oder ein klein geschriebener Typ
  verschiebt das Symbol; die Auflösung findet dann keine Datei oder ein Paket-Verzeichnis.
- **Benannte Grenzen der Supertyp-Grammatik** — Formen, in denen sie falsch trennt oder früh endet,
  in d-migrate, belief-agent und open-iam je 0-mal gemessen: ein Komma in `<…>`, das nicht direkt
  dem Typnamen des Eintrags folgt (`(A) -> Map<K, V>`, `by create<A, B>()`), erzeugt einen
  Schein-Eintrag; ein `{` in einem `by`-Ausdruck (`by Clock { … }`, `by object : X { … }`) beendet die
  Liste. Ein Schein-Eintrag wird nur dann ein Befund, wenn er auf eine Schnittstelle des Index
  auflöst; die Gegenprobe der Umsetzung misst das.
- **Der Typ-Index kennt nur gescannte Kotlin-Dateien.** Ein gleichnamiger Typ in einer Java-Datei, unter
  `exclude` oder außerhalb des Baums verdeckt in den Stufen (1), (3) und (4) nichts; gemessen in den
  drei Konsumenten 0-mal.
- **Ein Import entscheidet ohne zu wissen, was er importiert.** Stufe (2) greift auch für den Import
  einer Funktion oder Property, deren Name dem ersten Segment gleicht (`import foo.dev` neben
  `class X : dev.x.Y`); der Supertyp gilt dann als fremd, wo Kotlin `dev.x.Y` träfe. Gemessen in den
  drei Konsumenten 0-mal.
- **Ein Symbol und ein Import vergleichen sich wörtlich.** Importiert eine Datei `a.b.Repo.Companion`
  und schreibt `a.b.Repo.Companion.of` aus, sind das zwei Symbole (`a.b.Repo.Companion` und `a.b.Repo`).

## Fitness Function (falls maschinell prüfbar)

`make test` — Namen: Treffer unter `package_base`, Treffer über `tech`, kein Treffer in Kommentar, KDoc,
Zeichenkette, Roh-Zeichenkette, Vorlage, `package`-/`import`-Zeile — auch nicht in der Deklaration nach
einem Stern-Import, die wird gelesen; Symbol bis zum Typ; einmal je Datei; Import geht vor; Verbindung
über mehrere Umbrüche, auch aus einzelnen Segmenten (`java` · `.sql` · `.Timestamp`), ohne Kante und im
Hinweis; Typ im ersten Teil als Kante; Aufrufkette ohne Hinweis; nicht lexbare Datei im Hinweis.
Supertypen: jede Form aus Punkt 4 (mehrzeilig, Annotation am Konstruktor, `by`, Typargumente mit
Komma, Funktionstyp mit `->`, `where`, anonymes `object`, `X::class` keine Deklaration), jede Stufe aus
Punkt 5 samt Alias, verschachtelter Schnittstelle und `Outer.Inner` über das erste Segment, Mehrdeutigkeit im Hinweis, fremder Supertyp ohne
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
| 2026-12-01 | Nach dem Delta-Review: Ebene nur über `(`/`[`/`{`, Typargumente nur nach einem Typnamen, Listen-Ende ohne Anweisungsgrenze, Auflösung in Kotlins Reihenfolge mit umschließenden Deklarationen, `Companion`, Bruchstück auch über `tech`, weiches `import` | Review-Report `2026-12-01-slice-236-jvm-textmodell-delta` |
| 2026-12-01 | Nach dem zweiten Delta-Review: Umbruch nach `:` beendet nichts, Typ-Index aller benannten Deklarationen mit Art, ausgeschriebener Name und Import entscheiden auch für fremde Typen, Rest des Bruchstücks, umschließende Deklaration über den Rumpf, qualifizierte Annotationen, benannte Grammatik-Grenzen | Review-Report `2026-12-01-slice-236-jvm-textmodell-delta2` |
| 2026-12-01 | Nach dem dritten Delta-Review: Auflösung über das erste Segment zuerst, ausgeschriebener Name zuletzt; Verbindung über mehrere Umbrüche auch aus einzelnen Segmenten; Rumpf bestimmt; Mehrdeutigkeit nur für Schnittstellen; Index kennt nur gescannte Dateien | Review-Report `2026-12-01-slice-236-jvm-textmodell-delta3` |
| 2026-12-01 | Nach dem vierten Delta-Review (nur LOW): Funktionstyp beginnt einen Eintrag, Rumpf nach `where`, Out-of-Scope bedingt, Import-Grenze benannt | Review-Report `2026-12-01-slice-236-jvm-textmodell-delta4` |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-236 (Closure) |
