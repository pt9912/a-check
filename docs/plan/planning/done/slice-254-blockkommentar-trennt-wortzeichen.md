# slice-254 — Ein Blockkommentar trennt zwei Wörter auch ohne Leerzeichen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0002](../../adr/0002-text-heuristische-extraktion.md), [ADR-0034](../../adr/0034-stripcomments-string-literale.md).
Auslöser: GitHub-Issue #29.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Schritt 4.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** Steht ein einzeiliger Blockkommentar ohne Leerzeichen zwischen zwei Wörtern oder zwischen Wort und `"`, liest a-check
die Zeile so, als stünde dort ein Leerzeichen. `import/* */java.sql.Connection` liefert dann `java.sql.Connection`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Import-Muster ändern.** Kompakte Formen ohne Leerraum: TypeScript `import{a} from "…"`, Go `import"…"`. *Bestand bleibt bewusst stehen:* Sie werden auch ohne
  Kommentar nicht gelesen; das liegt an den Import-Mustern, nicht am Entfernen der Kommentare. Für TypeScript nennt die Spezifikation die Grenze
  schon, und `import/* */{a}` fällt weiter darunter. Für Go nennt sie sie nicht; das ergänzt der Slice, ebenso Gos Punkt-Import mit Kommentar am Punkt (Review F-1).
- **Anweisungen über mehrere Zeilen**, auch durch einen Kommentar mit Zeilenumbruch. *Bestand bleibt bewusst stehen:* Die Extraktion liest
  zeilenweise; der Zeilenumbruch im Kommentar bleibt erhalten und trennt schon heute.
- **Verschachtelte Blockkommentare** (Kotlin, Rust). *Ein anderer Vorgang:* Dort geht es darum, wo ein Kommentar endet, hier darum, was er
  hinterlässt.
- **`shapes`, `build_edges` und `qualified_names`.** *Schicht-Abgrenzung:* Sie lesen die Quelle mit eigener Lexik und nutzen diese
  Kommentar-Entfernung nicht.

## 2. Messung

Veröffentlichtes Image `v0.29.1`, ein Baum mit je einer Datei pro Zeile unter `domain/` (Rolle `domain`), `tech`-Muster `java.sql` und `evil`. Jede
gelesene Zeile ergibt `core-impurity`. Die Messung deckt die Import-Erkennung; `constructs`, `forbidden_constructs` und Deklarationen
deckt sie nicht.

| Sprache | Zeile | heute | Soll |
|---|---|---|---|
| Kotlin | `import/* */java.sql.Connection` | still | `java.sql.Connection` |
| Kotlin | `import/**/java.sql.Connection` | still | `java.sql.Connection` |
| Kotlin | `import/* *//* */java.sql.Connection` | still | `java.sql.Connection` |
| Kotlin | `import java.sql./* */Connection` | `java.sql.Connection` | unverändert |
| Kotlin | `import java.sql/* */.Connection` | `java.sql.Connection` | unverändert |
| Java | `import/* */java.sql.Connection;` | still | `java.sql.Connection` |
| Java | `import static/* */java.sql.Types.INTEGER;` | `staticjava.sql.Types.INTEGER` | `java.sql.Types.INTEGER` |
| Go | `import/* */"evil"` | still | `evil` |
| Go | `import x/* */"evil"`, auch im Block `import ( … )` | still | `evil` |
| Go | `import/* */x "evil"` | still | `evil` |
| Rust | `use/* */evil::x;` | still | `evil` |
| Rust | `extern/* */crate evil;`, `extern crate/* */evil;` | still | `evil` |
| C# | `using/* */evil;`, `global/* */using evil;` | still | `evil` |
| C# | `using static/* */evil;` | `staticevil` | `evil` |
| TypeScript | `import/* */a from "evil"`, `import a/* */from "evil"` | still | `evil` |
| TypeScript | `import/* */"evil"`, `import a from/* */"evil"` | `evil` | unverändert |
| TypeScript | `import/* */{a} from "evil"`, `export/* */* from "evil"` | still | unverändert (Grenze, §1) |

„Still“ heißt: kein Befund und kein Hinweis auf die Zeile. C++ ist am Code gelesen, nicht gemessen: Das Muster verlangt hinter `include` keinen Leerraum.

**Ursache:** `skipBlock` in `internal/adapter/driven/extract/extract.go` schreibt für einen Blockkommentar nur dessen Zeilenumbrüche. Ohne Umbruch
wachsen die Nachbarn zusammen.

**Vorkommen** (2027-01-01, `grep` zeilenweise über 27 978 C-Syntax-Quelldateien unter allen lokalen Konfigurationen; ein Ordner war nicht lesbar): keine
Import-Zeile mit Blockkommentar. Ein Blockkommentar zwischen Wortzeichen und Wortzeichen oder `"` kommt außerhalb dieses Repos nur in Zeichenketten
und Kommentaren vor; dort greift die Regel nicht.

**Warum nicht immer ein Leerzeichen**, wie das Issue vorschlägt (an den Mustern gelesen): Aus `java.sql./* */Connection` würde
`java.sql. Connection`, und das Import-Muster läse nur `java.sql.`; ein `tech`-Muster `java.sql.Connection` griffe still nicht mehr. Ebenso träfe ein
`constructs`-Muster `foo(` die Zeile `foo/* */(` nicht mehr.

**Regel:** Ein Blockkommentar ohne Zeilenumbruch hinterlässt genau ein Leerzeichen, wenn links ein Wortzeichen steht und rechts ein Wortzeichen oder
`"`; sonst nichts. Mehrere Kommentare direkt hintereinander zählen wie einer. Wortzeichen sind Unicode-Buchstabe, -Ziffer und `_` wie bei
`shapes`, dazu `$` (TypeScript-Bezeichner).

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [x] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion): Jede Zeile der Tabelle aus §2
      ergibt ihr Soll; die Tabelle ist die Testtabelle, dazu C++, je ein Fall für `constructs`, `forbidden_constructs` und eine Kotlin-Deklaration
      und je Bedingung der Regel eine Mutation, die rot war. Zeilennummern bleiben gleich.
- [x] Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regel und die Grenzen aus §1.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §7 trägt einen Ausgang.
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 4. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — die Liste liefert die Pfad-Kandidaten für §9.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | Regel, verworfene Alternative „immer ein Leerzeichen“ |
| `spec/spezifikation.md` | update | Schritt 4: was ein entfernter Blockkommentar hinterlässt; Go-Grenze `import"…"` in Schritt 3 |
| `internal/adapter/driven/extract/extract.go` (`stripComments`, `skipBlock`) | update | Regel aus §2 |
| `internal/adapter/driven/extract/extract_test.go` | update | Happy, Boundary, Negative nach [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung und Grenzen |

**Reihenfolge:** ADR → Spezifikation → Code → Tests. Vor dem Spec-Commit wird die Regel gegen die Sprachdefinitionen der sieben C-Syntax-Sprachen
gegengeprobt: Trennt ein Kommentar dort zwei Token wie Leerraum?

**ADR nötig?** Ja. Die Regel ändert die Vorbereitung der Quelle für alle C-Syntax-Sprachen, kann grüne Läufe rot machen und hat eine begründet verworfene
Alternative — dieselbe Lage wie bei [ADR-0034](../../adr/0034-stripcomments-string-literale.md), die unverändert weiter gilt. Das Lastenheft bleibt unberührt.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort, erteilt am 2027-01-01; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Die Regel braucht je Sprache eine eigene Fassung.
- `in-progress` → `open` (blockiert): Die Gegenprobe zeigt eine Sprache, in der ein Kommentar zwei Token nicht trennt; dann ist zuerst die Regel zu klären.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle aus §2 ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Ein `constructs`-Muster verliert einen Treffer**, der nur durch das Zusammenwachsen entstand (`foo/* */bar` traf `foobar`). — **Ausgang:** *entfallen*, gestrichen mit Begründung: Die Wirkung ist gewollt, steht im CHANGELOG und ist am Test belegt; 22 lokale Konfigurationen melden unverändert.
- **Das Handbuch verallgemeinert die Regel auf alle Sprachen**, obwohl Python keine Blockkommentare kennt und nicht bearbeitet wird; das wäre das dritte Auftreten von
  `BEO-USER/sprachgebundene-aussage-verallgemeinert`. — **Ausgang:** *entfallen*, gestrichen mit Begründung: Der Satz zu Python ist richtig. Die Klasse trat an anderer Stelle auf (Review F-1, F-2, N-1), ist behoben und steht im Register.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Lerneintrag — Form: geschärfte Regel.** Ein Satz über mehrere Sprachen entsteht aus einer gemessenen Tabelle Sprache × Form. Die Regel aus slice-253
verlangt einen Baum je **genannter** Form; falsch waren diesmal die nicht genannten (Gos Punkt-Import, umgebrochene TypeScript-Importe), weil der Satz sie
stillschweigend einschloss.

**Geliefert:** `stripComments` lässt zwischen zwei Wörtern und zwischen Wort und `"` ein Leerzeichen; [ADR-0057](../../adr/0057-blockkommentar-trennt-woerter.md),
Spezifikation 0.54.4, Handbuch 1.64, CHANGELOG.

**Belege:** `make gates` und `make verify` mit Exit 0 auf dem Endstand, `make image-test` mit Exit 0 auf dem letzten Stand mit geändertem Code. Alle Zeilen
aus §2 ergeben ihr Soll (Tests und `a-check:dev`). 22 lokale Konfigurationen (bis vier Ebenen unter dem Entwicklungsordner) melden wie mit `v0.29.1`.

**Mutationen** (18, alle rot in `TestBlockCommentGap`): nie ein Leerzeichen · immer eines · links egal · rechts egal · ohne `"` rechts · `"` auch links · auch `'`
rechts · auch Backtick rechts · `)` auch links · ohne `_` · ohne `$` · ohne Ziffer · Buchstaben nur ASCII · Ziffern nur ASCII · links byteweise · rechts byteweise ·
Index über das Ende · Zeilenumbruch verloren. Vier davon überlebten zuerst, zwei im eigenen Lauf, zwei im Review.

**Review:** [Report](../../../reviews/2027-01-01-slice-254-blockkommentar-trennt-woerter.md) — 1 HIGH, 2 MEDIUM, 2 LOW, 2 INFO, keiner an der Regel oder ihrem Code. F-1 bis F-5
behoben, F-1 als genannte Grenze. Die erste Nachprüfung fand N-1 (MEDIUM) und N-2 bis N-4 (LOW), behoben. Die zweite fand N-5 (LOW), behoben und danach
nicht erneut geprüft, und N-6 (INFO: `import/* */*` mit Umbruch hinter `*`), ohne Änderung.

**Was hat funktioniert:** die Messreihe vor dem Plan. Sie zeigte, dass der Fehler sechs Sprachen trifft und dass der Vorschlag im Issue erkannte Importe verloren hätte.

**Was ging anders als geplant:** Der Code stand nach einem Lauf; die Sätze über seine Grenzen brauchten vier Fassungen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-254`).
Auslöser: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (slice-241, slice-253, slice-254 — 3×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-254.md` in `BEO-USER/sprachgebundene-aussage-verallgemeinert` ergänzt (3×, verkörpert).
`BEO-GATE/platzhalter-je-sensor-verschieden` neu angelegt (1×, offen).

**Folge-Slices:** keine. *Benannt, ohne Slice — der Maintainer entscheidet:* Rust `pub use …` und `use ::…`, Go `import ("…")` auf einer Zeile und Go-Pfade in Backticks
ergeben weder Befund noch Hinweis, und keine Quelle nennt die Grenze (Review F-7). Das Lastenheft sagt, TypeScript-Ziele mit `//` gingen
verloren; sie werden gelesen (F-6).

**Risiken aus §7:** beide *entfallen*, mit Begründung.

**Drei Paarungen:** Anker — der Zielort trägt `seit slice-254` · Folge-Slice — keiner genannt · Register — beide Pfade
existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2027-01-01).

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (11×, verkörpert) — trifft zu, darum die Mutation je Bedingung in der DoD. Die zwei offenen
  Einträge (Hermetik, Tiefengrenze) treffen nicht.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert) — trifft zu, darum die Gegenprobe in §4.
  `BEO-SPEC/bestandsvertrag-weicht-vom-code-ab` (2×, offen) — kein Treffer: Die Spezifikation sagt nicht, was ein entfernter Kommentar hinterlässt.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (2×, offen) — möglicher dritter Beleg, als Risiko in §7.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
