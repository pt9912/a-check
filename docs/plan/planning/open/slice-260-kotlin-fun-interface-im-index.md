# slice-260 — Kotlin: `fun interface` im Index der Top-Level-Deklarationen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml);
[ADR-0023](../../adr/0023-deklarations-bewusste-mehr-wurzel-aufloesung.md). Auslöser: Review zu slice-259, Z-1.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Deklarations-Extraktion.

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** Eine `fun interface` in Spalte 0 steht im Index der Top-Level-Deklarationen wie jede andere Schnittstelle.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Den Index aus dem Lexer lesen** statt aus Zeilenmustern. *Ein anderer Vorgang:* Das wäre ein neuer Weg für alle Deklarationsformen und braucht eine eigene Entscheidung.

## 2. Messung

Stand nach slice-259; ein Paket liegt unter zwei Wurzeln verschiedener Schichten, die Deklaration in der zweiten, `import dev.example.p.Repo` in der ersten.

| Quelle | heute | Soll |
|---|---|---|
| `interface Repo` | Befund | Befund |
| `fun interface Repo { fun x() }` | still | Befund |
| `public fun interface Repo { fun x() }` | nicht gemessen | Befund |

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [ ] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion): Jede Zeile der Tabelle aus §2 ergibt ihr Soll, und je Bedingung war eine Mutation rot.
- [ ] Lastenheft, Spezifikation, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Form.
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
| `spec/lastenheft.md`, `spec/spezifikation.md` | update | Liste der erfassten Formen |
| `internal/adapter/driven/extract/` | update | Muster in `kotlinDeclPatterns` samt Tests |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung |

**Reihenfolge:** Lastenheft → Spezifikation → Code → Tests.

**ADR nötig?** Nein. Die Form gehört zu den Schnittstellen, die [ADR-0023](../../adr/0023-deklarations-bewusste-mehr-wurzel-aufloesung.md) bereits erfasst.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort liegt vor; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Weitere Deklarationsformen fehlen, und die Zeilenmuster reichen nicht.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Kotlin-Dateien zeigt verlorene Deklarationen.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Neuer Abbruch:** Ein Name in zwei Wurzeln verschiedener Schichten kann jetzt Exit 2 ergeben. — **Ausgang:** wird bei Closure gesetzt.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt)*

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (15×, verkörpert) — trifft zu, darum die Mutation je Bedingung und je Aufrufstelle.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (6×, verkörpert) — trifft zu, darum der Vergleich über den Bestand.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (5×, verkörpert) — trifft zu: Jeder Satz nennt Kotlin, nicht „alle Backends“.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
