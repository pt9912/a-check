# Review-Report: slice-236 (dritter Delta-Re-Review) — 2026-12-01

**Review-Art:** dritter, eng begrenzter Delta-Re-Review (Modul 10). Der Lauf ist unabhängig und hat
einen frischen Kontext, er ist kein Selbst-Review. Geprüft wird das Fix-Delta gegen die Findings H-7,
H-8, M-12, M-13 und L-14 bis L-16 des zweiten Delta-Reviews. Geprüft wird außerdem, ob die geänderten
Regeln neue Fehler einführen. Die Häufigkeiten habe ich an den lokalen Checkouts von d-migrate,
belief-agent und open-iam selbst gemessen. Ich habe dort nur gelesen, die Zähl-Skripte liegen im
Scratch-Verzeichnis des Laufs.

**Gegenstand:** Commit `c66246a` (slice-236, AC-FA-EXTRACT-003, AC-FA-RULE-015, ADR-0050). Das ist das
Fix-Delta auf `82ea1ee`.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `c66246a` fest.

**Eingangs-Kontext:**

- Zweiter Delta-Review dieses Slice (`2026-12-01-slice-236-jvm-textmodell-delta2.md`)
- ADR-0050 (Stand `c66246a`, Proposed), Punkte 3 bis 5 und Konsequenzen
- AC-FA-EXTRACT-003, AC-FA-RULE-015 samt Historie-Zeile 0.35.0 des Lastenhefts
- SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkte 1 und 2, SPEC-RULE-001 *Schnittstellen-Herkunft*,
  SPEC-CLI-001 *Hinweis des Kotlin-Textmodells*, Historie-Zeile 0.45.0 der Spezifikation
- `AGENTS.md` §3
- Kotlin-Spezifikation *Linked scopes* und Auflösung qualifizierter Typen: das erste Segment wird
  zuerst als Klassifizierer im Gültigkeitsbereich gesucht, erst dann als Paket
- Konsumenten (nur gelesen): d-migrate (`0d43baf82`), belief-agent, open-iam

---

## Stand der Findings des zweiten Delta-Reviews

| ID | Stand | Begründung |
|---|---|---|
| H-7 | teilweise | Spezifikation und ADR sind behoben. Ein Umbruch beendet die Liste erst, „nachdem ein Eintrag begonnen hat“. Gemessen mit einem Perl-Zähler, der die neue Regel nachbildet: alle **44** Köpfe in d-migrate, die mit `:` enden, liefern mindestens einen Eintrag (39-mal einen, 5-mal zwei). `YamlWrittenScalars.kt:95`, `:100`, `:105`, `:110` und `:115` liefern je `…Node` und `WrittenScalar`. Konstruktor-Argumente über mehrere Zeilen und Lambda-Argumente (`…ContractTests({ … })`) liegen auf Ebene ≥ 1. belief-agent und open-iam haben 0 solcher Köpfe. In gültigem Kotlin folgt auf `:` immer ein Eintrag, also läuft keine Liste in die nächste Deklaration. `data object X : Y` und danach `data object Z : Y` enden nach `Y`. Typargumente über mehrere Zeilen sind geregelt („Kommata und Umbrüche darin trennen und beenden nicht“). **Offen ist das Lastenheft.** Es ist unverändert → H-7 unten |
| H-8 | behoben | Historie 0.45.0 der Spezifikation: Ebene über `(`/`[`/`{`, Typargumente nur nach einem Typnamen, Ende nach dem ersten Eintrag, Typ-Index mit Art, fünf Stufen. Historie 0.35.0 des Lastenhefts: fünf Stufen, Hinweis nur „wenn es mit dem Rest träfe“. Beides deckt sich wörtlich mit dem jeweiligen Rumpf. Die Köpfe stehen unverändert auf 0.45.0 und 0.35.0 |
| M-12 | behoben, neuer Fehler | Das Beispiel aus M-12 stimmt jetzt. Mit `import java.time.Clock` und `import dev.x.domain.*` entscheidet Stufe (3), der Typ ist fremd, es gibt keinen Befund. Eine gleichnamige Klasse in einer umschließenden Deklaration trifft Stufe (2) und verdeckt, weil der Index jetzt alle benannten Deklarationen führt. Die Regel ist deterministisch: Stufen fest geordnet, Stern-Importe in Paketname-Reihenfolge. Dass Stufe (1) „entscheidet“, schneidet aber jeden Namen mit Punkt von den Stufen (2) bis (5) ab → M-14. Reste des Typ-Index → L-17 |
| M-13 | teilweise | Der **Rest** ist definiert, und für einen einzelnen Umbruch ist er eindeutig. `java.sql.` + Umbruch + `ResultSet` und `java.sql` + Umbruch + `.ResultSet` ergeben `java.sql.ResultSet` und stehen im Hinweis. Das Bruchstück selbst muss aber weiter ein *Name* sein, also mindestens zwei Segmente haben. Eine Kette von Umbrüchen liefert außerdem nur ein Segment Rest. Ein realer Fall fällt durch → M-13 unten |
| L-14 | teilweise | Die Zähler sind jetzt beschrieben. Die Beschreibung trifft aber nicht zu → L-14 unten |
| L-15 | teilweise | Die Mehrdeutigkeit ist eindeutig („keine Schicht ist ein eigener Wert“), und ein anonymes `object` umschließt nichts. Welches `{` der Rumpf einer Deklaration ist, sagt weiter kein Stratum → L-15 unten |
| L-16 | behoben | Der Kopf übergeht `@a.b.Name` und `@Ziel:Name`. „Ist das nächste Code-Token `<`“ erlaubt Leerraum vor `<`, Umbrüche in Typargumenten sind geregelt. (a) Funktionstyp- und `by`-Kommata und (b) `{` im `by`-Ausdruck stehen als benannte Grenzen in den ADR-Konsequenzen, mit Messung und mit dem Lauf, der den Schein-Eintrag misst (Gegenprobe der Umsetzung) |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-7 | HIGH | Die Beschreibung von AC-FA-RULE-015 ist unverändert. Dort reicht die Liste „nach `:` bis zum Rumpf, bis `where` oder bis zu einem Zeilenende ohne Komma“. Das Zeilenende von `class X(…) :` ist ein Zeilenende ohne Komma, also endet die Liste dort ohne Eintrag. Die Spezifikation sagt jetzt das Gegenteil („Umbrüche zwischen `:` und dem ersten Eintrag beenden nichts“). Bei einem Widerspruch gilt das Lastenheft, also gewinnt die Regel, die die 44 ktlint-Köpfe verliert. Das Kriterium *Boundary (Formen)* sagt weiter nur „über mehrere Zeilen verteilt“, ohne Umbruch nach `:`. | AC-FA-RULE-015 ↔ SPEC-EXTRACT-001 Punkt 2; Source Precedence (`AGENTS.md` §2); Reviewer-Skill HIGH „Spec-Slice ohne Gegenprobe“ | `spec/lastenheft.md:568`, `:588-591` | ja — Wortvergleich; Durchspielen von `class A(x: X) :` + Umbruch + `B(x), I {` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| M-13 | MEDIUM | Ein Bruchstück muss ein *Name* sein, also Bezeichner (`.` Bezeichner)**+**. Ein Rest endet am nächsten Umbruch. open-iam hat für genau diese Klasse eine eigene Probe: `B5Umbruch.kt` mit `val wert: java` + Umbruch + `.sql` + Umbruch + `.Timestamp`, dazu `tech` `java.sql` in derselben Probe-Konfiguration. Der README der Probe erwartet: „kein Befund … Gematcht wird je Zeile“. `java`, `sql` und `Timestamp` sind je ein einzelnes Segment. Kein Token-Lauf ist ein Name, es gibt kein Bruchstück, keine Kante und keine Zeile im Hinweis. Das Lastenheft verspricht im Out-of-Scope ohne Bedingung „Namen über einen Zeilenumbruch (sie stehen im Hinweis des Kotlin-Textmodells)“, und dieser Satz ist unverändert. Gemessen ist das die einzige solche Stelle in den drei Konsumenten (Stamm `dev`/`java`/`io`/`org`/`com`/`kotlin` allein vor einem Umbruch: d-migrate 0, belief-agent 0, open-iam 1). Sie ist aber die Probe des Anfragenden. | AC-FA-EXTRACT-003 (Out-of-Scope) ↔ SPEC-EXTRACT-001 Punkt 1; ADR-0050 §3; AC-QA-02 | `spec/spezifikation.md:356-361`; `spec/lastenheft.md:807-808`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:63-68` | ja — Durchspielen der Token von `java⏎.sql⏎.Timestamp` | Zusage weiter als ihre Definition |
| M-14 | MEDIUM | „Stufe (1) und (3) **entscheiden**, sobald sie greifen — ein Name mit Punkt …“. Damit entscheidet Stufe (1) für **jeden** Namen mit Punkt, auch für `Outer.Inner`. Der volle Name `Outer.Inner` steht nicht im Index, dort steht `pkg.Outer.Inner`. Der Typ gilt also als fremd und wird nicht beurteilt. Kotlin sucht das erste Segment zuerst als Klassifizierer: umschließend, importiert, im selben Paket, über einen Stern-Import. Erst danach sucht es ein Paket. `class Proceed : Gate.Decision` mit `import a.b.Gate` oder im Paket von `Gate` implementiert damit `a.b.Gate.Decision`, und laut Vertrag verschwindet dieser Befund still. Der zweite Delta-Review führte `Outer.Inner` über die Stufen (3) und (4) noch als „ohne Befund“. Mit diesem Commit ist der Teil von Stufe (3) „der Import + der Rest des Namens“ unerreichbar, weil jeder Name mit Rest schon an Stufe (1) entschieden ist. ADR und Lastenheft nennen das weiter „Kotlins Reihenfolge“. Gemessen mit zwei Zählern (Perl über die Supertyp-Listen, `grep` je Zeile): Supertypen der Form `Groß.Groß` gibt es in d-migrate 2-mal (`StringQuotingChecker.Default` aus Jackson, `ParquetReader.Builder`, beide fremd), in belief-agent und open-iam 0-mal. Ein Verlust ist also nicht gemessen. | SPEC-RULE-001 *Schnittstellen-Herkunft*; ADR-0050 §5; AC-FA-RULE-015; Kotlin-Auflösung qualifizierter Typen | `spec/spezifikation.md:650-656`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:90-97`; `spec/lastenheft.md:569-572` | ja — Testfall `import a.b.Gate` + `class P : Gate.Decision` mit `interface Decision` in `Gate` | Auflösungs-Regel deckt eine Sprachform nicht |
| L-14 | LOW | Die ADR nennt „drei Zeilen-Zähler über `grep`“. Einer der beiden Zähler des Delta-Reviews war Perl („Perl, ohne Zeichenketten“). Der Zähler mit 452 Zeilen („mit Kommentar nur am Zeilenanfang“) bleibt ohne Befehl, und nachrechnen lässt er sich nicht. `grep` über `src/main` von d-migrate ergibt 468 Zeilen, davon 267 ohne und 201 mit Kommentar am Zeilenanfang. Wie ein Zähler Kommentare erkennt, ändert die Gesamtzahl nicht. | ADR-0050 §Kontext; Mess-Regeln 1 und 2 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:37-39` | ja — Abgleich mit dem Delta-Review; Nachzählung | unbelegte Messzahl mit falscher Herkunftsangabe |
| L-15 | LOW | „Umschließt“ hängt jetzt am „Rumpf `{…}`“ einer Deklaration. Wo dieser Rumpf beginnt, sagt kein Stratum. Bei einer Liste, die an `{` endet, ist es klar. Für eine Deklaration ohne Liste (`class Marker` und in der nächsten Zeile `fun f() { class L : P }`) und für eine Liste, die am Umbruch endet und auf die ein `{` in der nächsten Zeile folgt (Allman), ist offen, ob das nächste `{` ihr Rumpf ist. Gemessen: Klassenrümpfe im Allman-Stil in d-migrate, belief-agent und open-iam je 0. | SPEC-EXTRACT-001 Punkt 2 | `spec/spezifikation.md:382-385` | ja — Wortvergleich | Auflösungs-Regel deckt eine Sprachform nicht |
| L-17 | LOW | Nebenwirkungen des Typ-Index aller Deklarationen. (a) Die Mehrdeutigkeit gilt jetzt für jeden vollen Namen des Index, also auch für Klassen. Ein Klassen-Supertyp, dessen voller Name in Dateien verschiedener Schichten steht, wird zur Fundstelle `Schnittstelle mehrdeutig (<Klasse>)`. Das Lastenheft beschränkt den Hinweis auf „Schnittstellen in verschiedenen Schichten“. (b) Haben die Einträge eines vollen Namens verschiedene Art, sagt kein Stratum, welche Art gilt. (c) Ein Typ außerhalb des Scans (Java-Datei, `exclude`) verdeckt im eigenen Paket nicht. Stufe (5) kann dann eine Schnittstelle aus einem Stern-Import treffen, und keine Grenze nennt das. Gemessen: doppelte volle Namen auf oberster Ebene gibt es in d-migrate 3-mal (Testklassen), in open-iam 17-mal (Probe-Fixtures), in belief-agent 0-mal; keiner davon steht als Supertyp. Volle Namen mit gemischter Art: 0. Java-Dateien: je 0. | AC-FA-RULE-015 ↔ SPEC-RULE-001; ADR-0050 §5 | `spec/spezifikation.md:657-661`; `spec/lastenheft.md:574-576` | ja — Wortvergleich; Testfall Klasse in zwei Schichten | Auflösungs-Regel deckt eine Sprachform nicht |
| L-18 | LOW | Die ADR sagt, die Liste endet am Umbruch „**nach dem ersten Eintrag**“. Die Spezifikation sagt „**nachdem ein Eintrag begonnen hat**“. Wer „nach dem ersten Eintrag“ als „nach seinem Ende“ liest (am Komma), lässt eine Liste mit einem Eintrag und ohne Rumpf bis zum nächsten `{` laufen. Das wäre die Frage aus dem Auftrag, ob eine Liste in die nächste Deklaration läuft. Ebenfalls offen ist, ob eine Annotation einen Eintrag beginnt (`:` + Umbruch + `@Ann` + Umbruch + `B`). Gemessen: Einträge mit Annotation je 0. | ADR-0050 §4 ↔ SPEC-EXTRACT-001 Punkt 2 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:77-80`; `spec/spezifikation.md:373-375` | ja — Wortvergleich | Lexik-Vertrag ohne Gegenprobe an der Sprache |

### Adversarische Verifikation der HIGH-Findings

- **H-7 (Rest im Lastenheft):** Gegenlesart: Das Lastenheft sei gröber, und die Spezifikation verfeinere
  es nur. Eine Verfeinerung darf aber einengen und nicht widersprechen. Hier fällt genau der Umbruch
  nach `:` unter die Lastenheft-Regel („ein Zeilenende ohne Komma“), und die Spezifikation nimmt ihn
  ausdrücklich aus. Zweite Gegenlesart: „bis zu einem Zeilenende“ meine stillschweigend „nach einem
  Eintrag“. Das steht nicht da, und genau diese Lesart hat der zweite Delta-Review für alle drei
  Straten widerlegt. Der Commit hat sie nur in Spezifikation und ADR nachgezogen. `git show c66246a --
  spec/lastenheft.md` zeigt, dass die Zeile 568 bis zum Wort „Komma“ unberührt ist. Nach Source
  Precedence (`AGENTS.md` §2) gewinnt bei einem Widerspruch das Lastenheft. Ein Abnahmetest, der dem
  Wortlaut folgt, bildet also den Fehler ab, den H-7 gemessen hat. Das Finding wird nicht
  herabgestuft, nur weil zwei der drei Straten behoben sind.

Widerspricht der Implementer einem HIGH, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz). Ein Finding
wird nicht herabgestuft, nur weil widersprochen wird.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Listen-Ende gegen ktlint-Köpfe | geprüft, ohne Befund in Spezifikation und ADR. 44 von 44 Köpfen in d-migrate liefern einen Eintrag, darunter `GenericContainer<…>(…)` und mehrzeilige `ApplicationException(`. Ausnahmen: H-7 (Lastenheft), L-18 |
| Deklarationen ohne Rumpf | geprüft, ohne Befund: `data object X : Y` + `data object Z : Y`; `class A : B` + `class C : D {`; `sealed interface R` + `data class Ok(…) : R`. Die Liste endet jeweils am Umbruch nach dem Eintrag |
| Typargumente über Zeilen | geprüft, ohne Befund: `B<` + Umbruch + `C,` + Umbruch + `D>` wird übergangen; das nächste Code-Token erlaubt Leerraum vor `<` |
| Auflösung bei Namen ohne Punkt | geprüft, ohne Befund: Import vor Paket vor Stern-Import, eine Klasse auf höherer Stufe verdeckt, `import java.time.Clock` verdeckt einen Stern-Import. Die Stern-Importe sind deterministisch geordnet. Ausnahmen: M-14 (Namen mit Punkt), L-17 |
| Rest des Bruchstücks bei einem Umbruch | geprüft, ohne Befund: `dev.example.adapters.` + `persistence.X`, `java.sql.` + `ResultSet`, `java.sql` + `.ResultSet`, `dev.example` + `.adapters` + `.X` (Rest `adapters` reicht für `package_base`). Ausnahme: M-13 |
| Historie ↔ Rumpf | geprüft, ohne Befund (H-8 behoben) |
| Lastenheft ↔ ADR ↔ Spezifikation | geprüft, ohne Befund: fünf Stufen, Stufe (1)/(3) entscheiden, Typ-Index mit Art, Hinweis bei Bruchstück + Rest. Ausnahmen: H-7, M-13, L-17, L-18 |
| `AGENTS.md` §3.4 im Delta | geprüft, ohne Befund: Die `+`-Zeilen unter `spec/` nennen keine ADR, keinen Slice, keine Welle, keinen Hash, kein `ktlint` und kein `d-migrate` (`grep`) |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.5/§3.6/§3.7 | geprüft, ohne Befund: kein Code, kein Move. ADR-0050 ist `Proposed`, die Geschichte-Zeile nennt den zweiten Delta-Review. Der Konjunktiv „Ein Index nur aus Schnittstellen könnte das nicht …“ steht in der ADR, wo die Abwägung hingehört (§3.7) |
| Commit-Traceability | geprüft, ohne Befund: Die Message nennt slice-236, beide `AC-*` und ADR-0050 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 2 |
| LOW | 4 |
| INFO | 0 |

Stand des zweiten Delta-Reviews: behoben sind H-8 und L-16. M-12 ist behoben, die Fassung führt aber
einen neuen Fehler ein (M-14). Teilweise behoben sind H-7 (im Lastenheft offen), M-13, L-14 und L-15.
Neu sind M-14, L-17 und L-18.

**Finding-Klassen dieses Laufs:** Lexik-Vertrag ohne Gegenprobe an der Sprache (H-7, L-18) ·
Auflösungs-Regel deckt eine Sprachform nicht (M-14, L-15, L-17) · Zusage weiter als ihre Definition ·
unbelegte Messzahl mit falscher Herkunftsangabe

M-14 entsteht wie H-7 im Fix selbst. Die neue Regel „Stufe (1) entscheidet“ ist gegen das Beispiel
aus M-12 geprüft worden, aber nicht gegen die Namensform, die der vorige Review als funktionierend
geführt hatte (`Outer.Inner`). Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser
Report.

## Verdikt

**Merge-blockierend:** ja, wegen eines HIGH und zweier MEDIUM.

- H-7: Das Lastenheft beendet die Liste weiterhin am Zeilenende nach `:`. Es widerspricht damit der
  behobenen Spezifikation und gewinnt nach Source Precedence.
- M-13: Ein Umbruch nach einem einzelnen Segment (`java` + `.sql` + `.Timestamp`, die Probe B5 von
  open-iam) gibt weder eine Kante noch eine Zeile im Hinweis.
- M-14: Stufe (1) entscheidet für jeden Namen mit Punkt. `Outer.Inner` wird damit fremd, und der
  Import plus Rest in Stufe (3) wird nie erreicht.

Tragfähig ist der Kern des Deltas. Die Ende-Regel in Spezifikation und ADR hält alle 44 ktlint-Köpfe,
der Typ-Index mit Art löst das Verdecken für Namen ohne Punkt, und die Historie-Zeilen stimmen.

**Übergabe:** Findings an den Implementer von slice-236. Dieser Report ist Lauf-Beleg, keine
Verifikation; DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
