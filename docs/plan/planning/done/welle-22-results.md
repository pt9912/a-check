# Welle welle-22 — Befristete Ausnahmen als Vertrag (#13) — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link.

**Welle:** welle-22-ausnahmen
**Abschluss:** 2026-12-31
**Verantwortlich:** Claude (Planner); Abnahme beim Maintainer.

## Was wurde geliefert?

- **Vertrag** (slice-244): [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004), Lastenheft 0.42.0,
  [ADR-0056](../../adr/0056-befristete-ausnahmen.md) `Accepted` mit 44 Beispielzeilen.
- **Umsetzung** (slice-245): `exceptions` und `--today`; gedeckte Befunde bleiben in Klartext, JSON und JUnit sichtbar und zählen nicht,
  `exception-expired` und `exception-unused` sind Befunde. Spezifikation 0.54.1, Handbuch 1.61.

## Was hat funktioniert?

- Die Beispieltabelle der ADR als Testtabelle: Nach dem Review der Umsetzung änderte sich am Produktcode nur ein Kommentar.
- Der Review vor `Accepted`: Er fand im Vertrag, dass die Entdoppelung einen nicht genehmigten Verstoß hinter dem gedeckten derselben
  Zeile hätte verschwinden lassen.

## Was ging anders als geplant?

- `pattern` kam als optionales Feld hinzu, weil `construct-leak` sonst nicht eingrenzbar ist.
- Der Umsetzungs-Commit `bd07612c` ist an `make doc-structure` rot; er wurde abgeschickt, bevor das Ergebnis gelesen war. `a6c829dc`
  behebt es, beide wurden zusammen gepusht.
- Neun der 17 ausnehmbaren Regeln hatten zunächst keinen Test, in dem eine Ausnahme wirkt; ein Test bezeugte einen Fall, den seine
  Fixture nicht enthielt.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — hier stehen nur Beobachtungen, die im Register 3× erreicht
haben.

- **`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`** (7×; in dieser Welle slice-244) — war verkörpert, geschärft: Ein Vertrag,
  der unter Ausgabe-Elementen auswählt, nennt jede Stelle, an der der Code vorher zusammenfasst — liegt in
  `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-244`).
- **`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`** (10×; slice-245) und **`BEO-GATE/testbeschreibung-weiter-als-assertion`** (8×;
  slice-245) — waren verkörpert, geschärft: Eine Fixture, die etwas verändern soll, belegt die Veränderung; bei einer Zusage für eine
  Tabelle von Regeln bekommt jede Regel einen wirkenden Fall — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
  (`seit slice-245`). Beide Belege kamen trotz der Regel; gefangen hat sie der Review. Kein Sensor, Begründung in den `state.md`.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht im [Beobachtungs-Register](../observations/README.md). Neue Einträge in dieser Welle: keine.

**Lese-Schritt:** Jeder Eintrag ab 3× trägt einen Ausgang; keiner steht offen.

**Bestand in `open/`, Lese-Schritt:** zwei Slices haben diese Closure unverändert überstanden, slice-013 und slice-045: **bestätigt**,
beide sind trigger-gebunden, und die Welle löst keinen der Trigger aus.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

- Keine neuen.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — Replay-Ersatz nach
[MR-028](../../../../harness/conventions.md#mr-028).

- Beide Slices der Welle in `done/`; `make ci` und `make verify` Exit 0 auf `822ef3cf` (lokal, Ausgabe in Datei, Exit-Code
  getrennt gelesen). Coverage gesamt 97,4 % (Schwelle 90 %). Carveouts: keine.
- **Gegenprobe vorwärts** (Image dieses Stands, Stichtag 2026-12-31, eine Ausnahme für `app-impurity`, je Baum ein Lauf in `text`, `json` und
  `junit`): im Kotlin-Baum aus #13 gültig zwei Befunde gedeckt und einer offen, abgelaufen und ungenutzt je vier offen, darunter
  `exception-expired` bzw. `exception-unused`; im TypeScript-Baum gültig einer gedeckt und zwei offen, sonst ebenso vier offen. Regel,
  Fundstelle, Deckung und Status der Ausnahme stimmen in allen drei Formen überein, verglichen mit einem Leser außerhalb des Repos.
- **Gegenprobe rückwärts** (35 lokale Konfigurationen, Image dieses Stands gegen `v0.28.0`, je `text`, `json` und `junit`, mit und ohne
  `--today`): stdout, stderr und Exit-Code **byte-gleich in allen 35**. 34 laden: 33 mit Exit 0, eine mit Exit 1 und Befunden. Eine endet
  in **beiden** Ständen mit Exit 2 (ungültige `direction`) und belegt nur die gleiche Fehlermeldung. 14 der ladenden, alle vom Konsumenten
  hinter #13, liefen mit der Nutzer-ID des Hosts (`docker run -u`): Der Standard-Nutzer des Images darf dort ein Cache-Verzeichnis
  nicht lesen, und `shapes` bricht dann mit Exit 2 ab, in `v0.28.0` ebenso. Die Closure-Notiz zu slice-245 zählt diese 14 noch als nicht
  ladend. **Grenze des Belegs:** alle Regeln und Hinweise zusammen deckt nur `TestFrozen_V0280`.
- **Nicht belegt:** wie ein CI-Werkzeug `skipped` anzeigt; ein Lauf auf arm64.
- `make doc-immutable RANGE=v0.28.0..HEAD`: Exit 0.
- **Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 1 fällig, **bestätigt**:
  [ADR-0055](../../adr/0055-befund-als-datensatz.md) verlangt eine Prüfung, sobald #13 geplant wird. Ergebnis: Ausnahmen sprechen Befunde über die
  Felder Regel, Pfad, Symbol und Muster an, bewusst nicht über Kennungen aus `rule_ids`;
  [ADR-0056](../../adr/0056-befristete-ausnahmen.md) ergänzt sie nur für Konfigurationen mit `exceptions`. Deren eigene Trigger sind nicht
  eingetreten · Hard Rule 0.
- **Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016)
  [`MR-019`](../../../../harness/conventions.md#mr-019)
  [`MR-025`](../../../../harness/conventions.md#mr-025)
  [`MR-027`](../../../../harness/conventions.md#mr-027)
  [`MR-028`](../../../../harness/conventions.md#mr-028)
  [`MR-029`](../../../../harness/conventions.md#mr-029)
  [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).
- **Drei Paarungen:** Anker — der Zielort der Steering-Loop-Einträge (`.claude/commands/slice.md`) existiert und trägt
  `seit slice-244` und `seit slice-245` · Folge-Slice — keiner genannt · Register — alle genannten Pfade
  existieren als Verzeichnis mit nicht leerem `evidence/` (`make verify-observations` im `verify`-Lauf).
