# slice-258 — Byte-Order-Mark und Zeilenende CR in den übrigen Sprachen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0002](../../adr/0002-text-heuristische-extraktion.md). Auslöser: Messung beim Umsetzen von slice-257.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Vorbereitung des Quelltexts.

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** Ein Import in der ersten Zeile hinter einem Byte-Order-Mark wird in jeder Sprache gelesen. Ein CR ohne folgendes LF beendet die Zeile in den Sprachen, die das erlauben.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Kotlin.** *Ein anderer Vorgang:* slice-257 deckt beides.
- **Andere Kodierungen** (UTF-16). *Bestand bleibt bewusst stehen:* a-check liest UTF-8.

## 2. Messung

Stand nach slice-256, je Zeile eine Datei in einer Domänen-Schicht mit `tech`-Muster `evil`; `␍` steht für CR.

| Quelle | heute | Soll |
|---|---|---|
| `<BOM>using evil;` (C#) | still | `evil` |
| `<BOM>import evil.X;` (Java) | still | `evil.X` |
| `<BOM>import evil` (Python) | still | `evil` |
| `<BOM>import {a} from 'evil'` (TypeScript) | still | `evil` |
| `<BOM>#include <evil.h>` (C++) | still | `evil.h` |
| `<BOM>use evil::x;` (Rust) | still | `evil` |
| `import os␍import evil␍` (Python) | still | `evil` |
| `import {b} from "b"␍import {a} from "evil"␍` (TypeScript) | still | `evil` |
| `using System;␍using evil;␍` (C#) | Hinweis, kein Befund | `evil` |
| `package d;␍␍import evil.X;␍` (Java) | Hinweis, kein Befund | `evil.X` |

In Go steht `package` vor jedem Import; die erste Zeile ist dort nie ein Import. Ob C++, Go und Rust ein CR allein als Zeilenende kennen, ist vor der Umsetzung zu belegen.

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [ ] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion): Jede Zeile der Tabelle aus §2 ergibt ihr Soll; die Tabelle ist Teil der Testtabelle, und je Bedingung war eine Mutation rot.
- [ ] Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regel je Sprache.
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
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | welche Sprache ein CR allein als Zeilenende liest, verworfene Alternativen |
| `spec/spezifikation.md` | update | Vorbereitung des Quelltexts |
| `internal/adapter/driven/extract/` | update | Byte-Order-Mark und CR vor allen Lesern samt Tests |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung |

**Reihenfolge:** ADR → Spezifikation → Code → Tests.

**ADR nötig?** Ja. Die Regel ändert, welche Importe a-check liest, und kann grüne Läufe rot machen.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort liegt vor; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Eine Sprache braucht für CR eine eigene Regel statt der gemeinsamen Vorbereitung.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Dateien zeigt verlorene Importe.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Andere Zeilennummern:** In einer Datei mit einzelnen CR verschieben sich die Zeilen der Befunde gegenüber `v0.29.3`. — **Ausgang:** wird bei Closure gesetzt.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt)*

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (12×, verkörpert) — trifft zu, darum die Mutation je Bedingung und je Aufrufstelle.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert) — trifft zu, darum der Vergleich über den Bestand.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (4×, verkörpert) — trifft zu: Jeder Satz nennt Kotlin, nicht „alle Backends“.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
