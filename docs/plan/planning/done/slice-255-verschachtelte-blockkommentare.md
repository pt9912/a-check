# slice-255 — Verschachtelte Blockkommentare in Kotlin und Rust

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0002](../../adr/0002-text-heuristische-extraktion.md), [ADR-0034](../../adr/0034-stripcomments-string-literale.md),
[ADR-0057](../../adr/0057-blockkommentar-trennt-woerter.md). Auslöser: GitHub-Issue #30.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Schritt 4.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** In Kotlin und Rust endet ein Blockkommentar dort, wo die Sprache ihn enden lässt: Jedes innere `/*` braucht sein eigenes `*/`. Ein Import
dahinter wird gelesen, ein Import darin nicht.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Java, Go, C#, C++, TypeScript.** *Bestand bleibt bewusst stehen:* Dort endet ein Blockkommentar am ersten `*/`; Mitzählen wäre falsch.
- **Roh-Zeichenketten** (Kotlin `"""…"""`, Rust `r#"…"#`). *Ein anderer Vorgang:* Ein `/*` darin öffnet schon heute einen Phantom-Kommentar, das ist die in
  [ADR-0034](../../adr/0034-stripcomments-string-literale.md) benannte Grenze. Dieser Slice sorgt nur dafür, dass ein solcher Kommentar nicht den Rest der Datei verschluckt.
- **Eine Meldung „unbeurteilt“** für solche Dateien (Mindestlösung im Issue). *Ein anderer Vorgang:* Sie wird gegenstandslos, wenn die Zeilen gelesen werden.
- **Weitere ungelesene Importformen** (Rust `pub use`, Go `import ("…")` auf einer Zeile). *Ein anderer Vorgang:* Dort geht es um die Import-Muster, nicht um Kommentare.
- **`shapes`, `build_edges`, `qualified_names`.** *Schicht-Abgrenzung:* Sie lesen Kotlin mit eigener Lexik, die Verschachtelung schon kennt.

## 2. Messung

Veröffentlichtes Image `v0.29.2`, ein Baum mit je einer Datei pro Zeile unter `domain/` (Rolle `domain`), `tech`-Muster `java.net.http` und `evil`; `⏎` steht für
einen Zeilenumbruch.

| Sprache | Quelle | heute | Soll |
|---|---|---|---|
| Kotlin | `import/* /* */ */java.net.http.HttpClient` | still | `java.net.http.HttpClient` |
| Kotlin | `/* /* */ */ import java.net.http.HttpClient` | still | `java.net.http.HttpClient` |
| Kotlin | `/* a /* b */ c⏎*/ import java.net.http.HttpClient` | still | `java.net.http.HttpClient`, Zeile 2 |
| Kotlin | `import java.net./* /* */ */http.HttpClient` | still | `java.net.http.HttpClient` |
| Kotlin | `/*/* a */*/import evil.Tight` | still | `evil.Tight` |
| Kotlin | `/* /* */⏎import evil.InComment⏎*/` | **falscher Befund** | kein Import |
| Rust | `use/* /* */ */evil::x;` | still | `evil` |
| Rust | `/* /* */ */ use evil::x;` | still | `evil` |
| Rust | `/* /* */⏎use evil::x;⏎*/` | **falscher Befund** | kein Import |
| Kotlin | `/*/ */import evil.Slash` | `evil.Slash` | unverändert |
| Kotlin | `/* /* */⏎import java.net.http.HttpClient` (nie geschlossen) | `java.net.http.HttpClient` | unverändert |
| Kotlin | `"""⏎/api/*⏎"""⏎/** doc */⏎import evil.AfterRaw` | `evil.AfterRaw` | unverändert |
| Rust | `r#"⏎/api/*⏎"#;⏎/** doc */⏎use evil::x;` | `evil` | unverändert |
| Java, Go, C#, C++, TypeScript | `/* /* */` und dahinter ein Import | gelesen | unverändert |

„Still“ heißt: kein Befund und kein Hinweis auf die Zeile. Das Issue nennt die beiden ersten Zeilen; der falsche Befund fehlt dort.

**Ursache:** `skipBlock` in `internal/adapter/driven/extract/extract.go` beendet jeden Blockkommentar am ersten `*/`.

**Sprachdefinitionen:** Kotlin-Grammatik, `DelimitedComment`: `'/*' { DelimitedComment | <any character> } '*/'`. Rust Reference, *Comments*: „Nested block comments are
supported.“ JLS §3.7, C#-Spezifikation §6.3.3 und C++-Entwurf *lex.comment*: Kommentare verschachteln nicht. Go: Ein Kommentar endet am ersten `*/`. ECMAScript §12.4
sagt dasselbe; der Wortlaut war nur als Zusammenfassung zugänglich.

**Regel:** In Kotlin und Rust zählt jedes `/*` eine Ebene hinauf und jedes `*/` eine herunter; der Kommentar endet bei null. Erreicht er null bis zum
Dateiende nicht, endet er wie bisher am ersten `*/`. Der Rückfall hält die vorletzten Zeilen der Tabelle: Was sich nicht schließt, ist kein gültiger Kommentar oder
ein `/*` in einer Roh-Zeichenkette.

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [x] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion): Jede Zeile der Tabelle aus §2
      ergibt ihr Soll; die Tabelle ist die Testtabelle, und je Bedingung der Regel war eine Mutation rot. Zeilennummern bleiben gleich.
- [x] Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regel und ihre Grenze; die alte Grenze ist überall gestrichen.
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
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | Regel und Rückfall, verworfene Alternativen |
| `spec/spezifikation.md` | update | Schritt 4: wo ein Blockkommentar endet |
| `internal/adapter/driven/extract/extract.go` (`prepSource`, `stripComments`, `skipBlock`) | update | Regel aus §2 |
| `internal/adapter/driven/extract/comment_gap_test.go` und neue Testdatei | update / neu | Testtabelle aus §2 |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung und Grenze |

**Reihenfolge:** ADR → Spezifikation → Code → Tests. Danach ein Vergleich alt gegen neu über alle lokalen Kotlin- und Rust-Dateien und über die lokalen Konfigurationen.

**ADR nötig?** Ja. Die Regel ändert, wo ein Kommentar endet, kann grüne Läufe rot machen und hat mit dem Rückfall eine begründete Abweichung von der Sprache. Sie ergänzt
[ADR-0057](../../adr/0057-blockkommentar-trennt-woerter.md), die die Verschachtelung ausdrücklich offen lässt. Das Lastenheft bleibt unberührt.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort, erteilt am 2027-01-01; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Die Regel lässt sich ohne eigene Lexik für Roh-Zeichenketten nicht halten.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Dateien zeigt verlorene Importe, die der Rückfall nicht auffängt.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle aus §2 ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Ein Phantom-Kommentar verschluckt mehr als bisher:** Öffnet ein `/*` in einer Roh-Zeichenkette und gleicht ein einzelnes `*/` weiter unten (etwa in `"**/*.kt"`) die Tiefe
  zufällig aus, greift der Rückfall nicht. — **Ausgang:** *weiter offen*, im Beobachtungs-Register als `BEO-ADAPT/phantom-kommentar-reicht-weiter`.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Lerneintrag — Form: geschärfte Regel.** Die Testtabelle prüfte die Regel an der Hilfsfunktion; dass die beiden Aufrufer sie mit der richtigen Sprache aufrufen, prüfte nichts. Zudem verdeckte der
Rückfall vier Bedingungen, weil er in den Testzeilen zufällig dasselbe Ergebnis lieferte.

**Geliefert:** In Kotlin und Rust endet ein Blockkommentar, wenn jedes innere `/*` geschlossen ist, sonst am ersten `*/`; [ADR-0058](../../adr/0058-verschachtelte-blockkommentare.md), Spezifikation 0.54.5,
Handbuch 1.65, CHANGELOG.

**Belege:** `make ci`, `make gates` und `make verify` mit Exit 0. Jede Zeile aus §2 ergibt ihr Soll (Tests und `a-check:dev`). 26 lokale Konfigurationen melden wie `v0.29.2`. In gut 28 300 lokalen Kotlin- und
Rust-Dateien sind die Importe gleich; in neun Dateien fällt Text weg, in allen nur Kommentartext. Gleichheit mit der naiven Zählung: 7,4 Mio. Eingaben ohne Abweichung (Review).

**Mutationen** (22, alle rot). In `TestNestedBlockComment`, `TestBlockCommentGap` oder `TestImportsWithBlockComment`: nie verschachtelt · immer verschachtelt · ohne Kotlin · ohne Rust · auch Java · ohne
Rückfall · Öffner zählt nicht · offener innerer, äußerer zählt weiter · Öffner ein Zeichen weit · Schließer ein Zeichen weit · Start hinter einem Zeichen · Rückfall sucht ein Zeichen früher · Rückfall auf das letzte
Ende · ohne Ende nichts entfernt · Umbrüche verloren · offen gilt als Dateiende · Anführungszeichen beachtet · Apostroph beachtet · Backtick beachtet · Zeilenkommentar beachtet. In `TestNestedCommentScan`: Scan ohne
Verschachtelung · Maske ohne Verschachtelung. Fünf überlebten zwischendurch und bekamen einen Testfall oder eine bessere Mutation.

**Review:** [Report](../../../reviews/2027-01-01-slice-255-verschachtelte-blockkommentare.md) — 1 HIGH, 5 MEDIUM, 3 LOW, 2 INFO. F-1 bis F-10 behoben, darunter eine quadratische Laufzeit. Die erste
Nachprüfung fand N-1 (MEDIUM: Laufzeit bei versetzten Anfängen) und N-2, N-3 (LOW), behoben. Die zweite fand N-4 (LOW), behoben und danach nicht erneut geprüft.

**Was hat funktioniert:** der Vergleich über den lokalen Bestand. Er zeigte den Nutzen an echten Dateien (KDoc mit `/* … */`-Beispielen) und dass kein Code verloren geht.

**Was ging anders als geplant:** Die Laufzeit stand nicht im Plan. Die erste Korrektur merkte sich einzelne Enden und deckte nur einen Teil der Eingaben; linear für jede Eingabe wurde es erst mit einem
Durchlauf von hinten.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-255`).
Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (erneut).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-255.md` in `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` und `BEO-USER/sprachgebundene-aussage-verallgemeinert` ergänzt. Neu, je 1×, offen:
`BEO-ADAPT/phantom-kommentar-reicht-weiter`, `BEO-ADAPT/laufzeit-unguenstiger-eingaben-ungeprueft`.

**Folge-Slices:** keine angelegt. *Benannt, ohne Slice — der Maintainer entscheidet:* Rust `pub use …` und `use ::…`, Go `import ("…")` auf einer Zeile und Go-Pfade in Backticks bleiben still ungelesen (aus
slice-254). Ein Rust-Lifetime vor einem Kommentaranfang führt zu einem falschen Import-Befund (Review F-11, Vorbestand).

**Risiko aus §7:** *weiter offen*, im Register.

**Drei Paarungen:** Anker — der Zielort trägt `seit slice-255` · Folge-Slice — keiner genannt · Register — alle vier Pfade
existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2027-01-01).

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (11×, verkörpert) — trifft zu, darum die Mutation je Bedingung in der DoD.
  `BEO-ADAPT/rekursiver-pruefer-ohne-tiefengrenze` (1×, offen) — kein Treffer: Die Tiefe ist ein Zähler, keine Rekursion.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert) — trifft zu, darum die Sprachdefinitionen in §2 und der Vergleich in §4.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (3×, verkörpert) — trifft zu: Jeder Satz nennt Kotlin und Rust, nicht „die C-Syntax-Sprachen“.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
