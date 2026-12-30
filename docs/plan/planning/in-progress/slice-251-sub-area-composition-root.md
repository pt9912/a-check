# slice-251 — Sub-Area für die Composition Root

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD unten.

**Bezug:** `BEO-HARNESS/composition-root-ohne-sub-area` (3×: slice-237, slice-238, slice-250); [ARC-006](../../../../spec/architecture.md#2-komponenten).

**Berührte Spec-Stellen:** —

**Verantwortlich:** Claude — Maintainer-Wort 2026-12-30: umsetzen.

**Autor:** Claude. **Datum:** 2026-12-30.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Die Modus-Deklaration in [`harness/conventions.md`](../../../../harness/conventions.md)
führt `cmd/` und `internal/cli/` mit eigenem Kürzel; ein Slice, der dort ändert, kann seinen
Sub-Area-Abschnitt vollständig ausfüllen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Alte Slices nachtragen.** *Bestand bleibt bewusst stehen*: sie sind archivierte Zeitdokumente.
- **slice-045 nachziehen.** *Bestand bleibt bewusst stehen*: er würde `internal/cli` ändern, ist aber ein ruhender
  Entwurf in älterer Form ohne §8 („jetzt nicht bauen"); die Sub-Area bekommt er, wenn sein Trigger ihn auf die
  heutige Form bringt. slice-231 und slice-244 lesen `cli.go` nur.
- **Vorhandene Beobachtungen umhängen.** *Bestand bleibt bewusst stehen*: der Pfad ist ihre Kennung.
- **Änderungen an `internal/cli/`.** *Schicht-Abgrenzung*: der Slice ändert nur Harness-Doku.

## 2. Definition of Done

- [x] Zeile in der Modus-Tabelle: Pfade, Kürzel, erfüllte Achsen (mindestens zwei), Modus mit
      Begründung.
- [x] Die offenen Slices mit §8, deren Plan `internal/cli/` ändert (slice-232, slice-233, slice-245), führen
      die neue Sub-Area dort.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben: der Eintrag trägt den Ausgang *verkörpert*.
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `harness/conventions.md` | update | neue Zeile; vorher der breite Pflicht-Blick laut `AGENTS.md` §1 |
| `docs/plan/planning/open/` (slice-232, slice-233, slice-245) | update | §8 nennt die neue Sub-Area; vor der Umsetzung nachgetragen |
| `docs/plan/planning/observations/` | update | Ausgang des Eintrags |
| `harness/rules/mess-regeln.md`, `.harness/skills/reviewer.md` | update | nachgetragen: Regel 1 um die Tiefe ergänzt, Ausgang eines Eintrags, den dieser Slice auf 3× hebt |
| `CHANGELOG.md` | update | nachgetragen: geänderte Regel |

## 4. Trigger

**Start** (`open` → `next`): Maintainer-Wort zur Priorisierung.

**Rückführungen — vorab benannt:**

- `in-progress` → `open`: `internal/cli/` erfüllt das Inklusionskriterium nicht — dann gehört die
  Zuordnung zu einer bestehenden Sub-Area entschieden.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Kürzel ist unveränderlich:** es wird Teil jeder künftigen Beobachtungs-Kennung; eine schlechte
  Wahl bleibt. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: `CLI` ist in der Tabelle frei, folgt dem Namen aus der Architektur, und der Review fand keinen Einwand.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Mess-Regel 1 verlangt jetzt neben dem Geltungsbereich die **Tiefe** einer
Messung, und eine Aufzählung nennt die Suche, aus der sie stammt. Anlass sind zwei Sätze dieses Slice, die mehr
sagten, als angesehen war (Review F-1, F-2).

**Geliefert:** Sub-Area „Composition Root / CLI", Kürzel `CLI`, in der Modus-Deklaration; §8 von slice-232, slice-233
und slice-245 nennt sie.

**Belege:** `make gates` und `make verify` grün. Offene Slices mit `internal/cli` oder `cli.go` im Text, gesucht über
alle Dateien in `open/`: slice-045, 231, 232, 233, 244, 245 — geändert wird die Sub-Area davon in 045, 232, 233, 245.

**Review:** [Report](../../../reviews/2026-12-30-slice-251-sub-area-composition-root.md) — 1 HIGH, 1 MEDIUM, 2 LOW,
1 INFO. F-1 bis F-4 behoben: Die Zeile behauptete „Spec vor Code" ohne Ausnahme (die Port-Scope-Meldung kam zuerst in
den Code) und grenzte sich nicht gegen `ADAPT` ab; slice-045 fehlte und ist jetzt in §1 mit Grund ausgenommen. F-5
(Sichtungen in slice-232, 233, 245 sind überholt) bleibt: sie werden beim Start neu gesichtet. Die Einordnung selbst
bestätigte der Review. Die Korrekturen und der Zusatz zu Mess-Regel 1 liefen nicht durch einen zweiten Review.

**Was hat funktioniert:** der Auftrag an den Reviewer, jede Aussage der Zeile einzeln gegen den Bestand zu prüfen.

**Was ging anders als geplant:** Eine Tabellenzeile brauchte einen HIGH-Fund, um zu stimmen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `harness/rules/mess-regeln.md` Regel 1 (`seit slice-251`).
Auslöser: `BEO-PLAN/vollstaendigkeits-haken-ohne-erschoepften-gegenstand` (3×).

**Beobachtungs-Register (`../observations/`):** `BEO-HARNESS/composition-root-ohne-sub-area` (3×) *verkörpert*;
`evidence/slice-251.md` in `BEO-PLAN/vollstaendigkeits-haken-ohne-erschoepften-gegenstand` (3×), *verkörpert*.

**Folge-Slices:** keine.

**Risiken aus §6:** *entfallen*, mit Begründung.

**Drei Paarungen:** Anker — der Zielort existiert und trägt `seit slice-251` · Folge-Slice — keiner genannt · Register —
beide Pfade existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-30).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `HARNESS` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-30): `BEO-HARNESS/composition-root-ohne-sub-area`
(3×, Stand *geplant* mit diesem Slice).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
