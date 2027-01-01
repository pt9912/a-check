# slice-259 — Kotlin: Bezeichner in Backticks in Namen und Supertypen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md), [ADR-0060](../../adr/0060-kotlin-direktiven-aus-dem-lexer.md). Auslöser: GitHub-Issue #32.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Deklarations-Extraktion und Kotlin-Textmodell, Punkte 1 und 2.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** Ein Bezeichner in Backticks zählt in `qualified_names`, in `implements` und im Index der Top-Level-Deklarationen wie derselbe Bezeichner ohne Backticks.

**Erweitert nach dem Review (F-1, 2027-01-01):** Der Index kam hinzu. Er entscheidet bei mehreren Wurzeln, auf welche Schicht ein Name oder Import auflöst; ohne ihn bliebe ein Verstoß auf diesem Weg weiter still.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Leerraum am Punkt** (`java.net . http.HttpClient`). *Bestand bleibt bewusst stehen:* Das Handbuch nennt die Grenze; sie trennt Namen von Aufrufketten.
- **Vorlagen in Zeichenketten** (`"${java.net.http.HttpClient}"`). *Bestand bleibt bewusst stehen:* Out-of-Scope im Lastenheft, unabhängig von Backticks.
- **Das Symbol eines Imports hinter einem Nicht-ASCII-Zeichen** (``import a.`b c`.D`` ergibt `a.b`). *Ein anderer Vorgang:* Das ist die Import-Extraktion, nicht das Textmodell.
- **Die übrigen Sprachen.** *Ein anderer Vorgang:* `qualified_names` und `implements` lesen nur Kotlin.

## 2. Messung

Stand `v0.29.4`, je Zeile eine Datei. Namen: `tech`-Muster `java.net.http`, `qualified_names: [kotlin]`. Supertypen: `d.port.Clock` ist eine Schnittstelle in `iface_layer`, `package_base: d`.

| Quelle | heute | Soll |
|---|---|---|
| ``val c: java.net.`http`.HttpClient?`` | still | `java.net.http.HttpClient` |
| ``val c: `java`.net.http.HttpClient?`` | still | `java.net.http.HttpClient` |
| ``val c: `java`.`net`.`http`.`HttpClient`?`` | still | `java.net.http.HttpClient` |
| ``val c: java.net.http.`HttpClient`?`` | Symbol `java.net.http` | `java.net.http.HttpClient` |
| ``val c: java.net.`http`/* x */.HttpClient?`` | still | `java.net.http.HttpClient` |
| ``@java.net.`http`.HttpClient class A`` | still | `java.net.http.HttpClient` |
| ``class A : d.`port`.Clock`` | still | Befund `implements` |
| ``class A : `d`.port.Clock`` | still | Befund `implements` |
| ``class A : d.port.`Clock` `` | still | Befund `implements` |
| ``class `A` : d.port.Clock`` | still | Befund `implements` |
| ``import d.port.Clock⏎class A : `Clock` `` | kein Befund `implements` | Befund `implements` |
| ``import d.port.`My Port`⏎class A : `My Port` `` | kein Befund `implements` | Befund `implements` |
| ``class `Repo` `` in einem Paket über zwei Wurzeln, dazu `val r: dev.example.p.Repo?` oder ein Import | still | Befund wie bei `class Repo` |

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [ ] [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003) und [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015): Jede Zeile der Tabelle aus §2 ergibt ihr Soll; die Tabelle ist Teil der Testtabelle, und je Bedingung war eine Mutation rot.
- [ ] Lastenheft, neue ADR samt Index, Spezifikation, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regel.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §7 trägt einen Ausgang.
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 4. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — die Liste liefert die Pfad-Kandidaten für §9.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | der Fall steht dort unter Out-of-Scope |
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | was ein Backtick-Bezeichner zählt, verworfene Alternativen |
| `spec/spezifikation.md` | update | Kotlin-Textmodell |
| `internal/adapter/driven/extract/` | update | Bezeichner in `kotlin_names.go` und `kotlin_types.go` samt Tests |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung |

**Reihenfolge:** Lastenheft → ADR → Spezifikation → Code → Tests.

**ADR nötig?** Ja. Die Regel ändert, welche Namen zählen, und kann grüne Läufe rot machen.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort liegt vor; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Die Supertypen brauchen eine andere Regel als die Namen.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Kotlin-Dateien zeigt falsche Befunde.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Falsche Befunde:** Backtick-Bezeichner sind vor allem Testnamen (``fun `liest java.net.http`()``). Einer davon könnte als Name oder Supertyp gelten. — **Ausgang:** wird bei Closure gesetzt.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt)*

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (14×, verkörpert) — trifft zu, darum die Mutation je Bedingung und je Aufrufstelle.
- `ADAPT`: `BEO-ADAPT/laufzeit-unguenstiger-eingaben-ungeprueft` (3×, verkörpert) — trifft zu, darum die Laufzeitmessung alt gegen neu.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (6×, verkörpert) — trifft zu, darum der Vergleich über den Bestand.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (5×, verkörpert) — trifft zu: Jeder Satz nennt Kotlin.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
