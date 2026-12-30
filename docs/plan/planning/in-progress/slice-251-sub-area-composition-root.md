# slice-251 — Sub-Area für die Composition Root

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD unten.

**Bezug:** `BEO-HARNESS/composition-root-ohne-sub-area` (3×: slice-237, slice-238, slice-250); [ARC-006](../../../../spec/architecture.md#2-komponenten).

**Berührte Spec-Stellen:** —

**Verantwortlich:** Claude — Maintainer-Wort 2026-12-30: umsetzen.

**Autor:** Claude. **Datum:** 2026-12-30.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Die Modus-Deklaration in [`harness/conventions.md`](../../../../harness/conventions.md)
führt `cmd/` und `internal/cli/` mit eigenem Kürzel; ein Slice, der dort ändert, kann seinen
Sub-Area-Abschnitt vollständig ausfüllen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Alte Slices nachtragen.** *Bestand bleibt bewusst stehen*: sie sind archivierte Zeitdokumente.
- **Vorhandene Beobachtungen umhängen.** *Bestand bleibt bewusst stehen*: der Pfad ist ihre Kennung.
- **Änderungen an `internal/cli/`.** *Schicht-Abgrenzung*: der Slice ändert nur Harness-Doku.

## 2. Definition of Done

- [ ] Zeile in der Modus-Tabelle: Pfade, Kürzel, erfüllte Achsen (mindestens zwei), Modus mit
      Begründung.
- [ ] Die offenen Slices, deren Plan `internal/cli/` nennt (slice-232, slice-233, slice-245), führen die
      neue Sub-Area in ihrem §8.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben: der Eintrag trägt den Ausgang *verkörpert*.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/conventions.md` | update | neue Zeile; vorher der breite Pflicht-Blick laut `AGENTS.md` §1 |
| `docs/plan/planning/open/` (slice-232, slice-233, slice-245) | update | §8 nennt die neue Sub-Area; vor der Umsetzung nachgetragen |
| `docs/plan/planning/observations/` | update | Ausgang des Eintrags |

## 4. Trigger

**Start** (`open` → `next`): Maintainer-Wort zur Priorisierung.

**Rückführungen — vorab benannt:**

- `in-progress` → `open`: `internal/cli/` erfüllt das Inklusionskriterium nicht — dann gehört die
  Zuordnung zu einer bestehenden Sub-Area entschieden.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Kürzel ist unveränderlich:** es wird Teil jeder künftigen Beobachtungs-Kennung; eine schlechte
  Wahl bleibt. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `HARNESS` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-30): `BEO-HARNESS/composition-root-ohne-sub-area`
(3×, Stand *geplant* mit diesem Slice).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
