# Welle welle-20 — Gradle-Konsument: Nice to have (#22, #24) — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link.

**Welle:** welle-20-gradle-konsument-nice-to-have
**Abschluss:** 2026-12-02
**Verantwortlich:** Claude (Planner); Abnahme beim Maintainer.

## Was wurde geliefert?

- **#22** (slice-248): `construct-leak` nennt bei `match: regex` den getroffenen Text (`, Treffer: <text>`);
  [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), Lastenheft 0.38.0.
- **#24** (slice-235): `resolution.<sprache>.target_by_file` — die Zielschicht eines Imports ist, auf Wunsch,
  die Schicht der real gefundenen Datei, auch für Globs mit `**` in der Mitte; [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), Lastenheft 0.39.0,
  [ADR-0054](../../adr/0054-zielschicht-aus-der-gefundenen-datei.md) `Accepted`.

## Was hat funktioniert?

- Der Probe-Baum am Image **vor** dem Vertrag: die Spalte „ohne Schalter“ der Beispieltabelle ist größtenteils
  gemessen, nicht angenommen.
- Der eingebaute Verstoß in einer open-iam-Kopie als einzige Wirkungs-Probe an einem Konsumenten, dessen
  Konfiguration sonst 0 Befunde liefert.
- Der Mutationskatalog aus den Sätzen des Vertrags (19 Mutationen für #24); der Review fand trotzdem drei Lücken.

## Was ging anders als geplant?

- Der Vertrag von slice-235 brauchte zwei Review-Runden (Träger-Menge statt „die Datei“, Exit 2 als Folge der neuen
  Eingabe der Mehrdeutigkeits-Regel); die Umsetzung eine (HIGH: eine als „gemessen“ bezeichnete ADR-Zeile stimmte nicht).
- „Vier `fixed-root`-Konfigurationen“ stand in ADR und Plan, gezählt waren es drei.
- Die lokalen Konsumenten-Konfigurationen waren bei dieser Closure zehn (die Closure der welle-19 nannte 13).

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — hier stehen nur Beobachtungen, die im Register 3× erreicht
haben.

- **`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`** (3×: slice-209, slice-212, slice-235) —
  verkörpert: ein Vertrag, der an einem Konsumenten belegt ist, trägt Formen, die ein Konsument haben könnte, und wird
  mit dem neuen Schlüssel gemessen, nicht ohne — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
  (`seit welle-20`). Kein Sensor möglich, Begründung im `state.md`.
- **`BEO-PLAN/risiko-ausgang-fuer-gewollte-wirkung`** (4×: slice-121, slice-122, slice-235, slice-248) — verkörpert: eine
  gewollte Wirkung trägt den Ausgang *entfallen*, gestrichen mit Begründung — liegt in
  `.claude/commands/slice.md` §Zum Abschluss (`seit welle-20`); `make verify-risiko-ausgaenge` weist die falsche Form
  ohnehin ab.
- **`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`** (6×) und **`BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen`**
  (4×) — waren verkörpert; die Belege der Welle kamen nach der Regel, die feste Reviewer-Klasse fing sie. Kein weiterer
  Handgriff, Begründung „kein Sensor“ in den `state.md`.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht im [Beobachtungs-Register](../observations/README.md). Neu in dieser Welle:
`BEO-SPEC/bestandsvertrag-weicht-vom-code-ab` (1×) und `BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander`
(1×), beide offen unter der Schwelle.

**Lese-Schritt:** die zwei Einträge ab 3×, die noch `offen` standen, tragen jetzt einen Ausgang (verkörpert); keiner
steht offen.

**Bestand in `open/`, Lese-Schritt:** acht Slices haben diese Closure unverändert überstanden. *Ideen-Welle* —
slice-231, slice-232, slice-233, slice-244, slice-245: **bestätigt**, der Trigger (konkreter Bedarf oder Maintainer-Wort)
ist nicht gefeuert; slice-231 kann den Treffer aus #22 jetzt aufnehmen. *Trigger-gebunden* — slice-013, slice-045:
**bestätigt**, slice-235 löst den Trigger von slice-045 nicht aus. *Extern* — slice-225 (wartet auf ein Lint-Release):
**bestätigt**, nicht neu geprüft.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

- Keine neuen. Die Ideen-Welle führt slice-231 bis slice-233, slice-244 und slice-245 schon.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — Replay-Ersatz nach
[MR-028](../../../../harness/conventions.md#mr-028).

- Beide Slices der Welle in `done/`; `make ci` Exit 0 auf `10b8da4a` (lokal, Ausgabe in Datei, Exit-Code getrennt
  gelesen), danach `make gates` und `make verify` Exit 0. Coverage gesamt 96,7 % (Schwelle 90 %). Carveouts: keine.
- **Gegenprobe vorwärts** (Beispielbaum mit `target_by_file`, `cycles`, `allowed_imports`, `implements` und `strings: ignore`
  zugleich, Image dieses Stands): `cycle` zwischen `app-internal` und `persistence` (nur mit dem Schalter sichtbar),
  kein `import-unlisted` (das Ziel hat jetzt eine Schicht), `implements` an `Peek.kt:6`, und `construct-leak` an der
  Code-Zeile 8 mit `, Treffer: dlopen(handle` — die Zeichenkette in Zeile 9 löst nichts aus. Die Schlüssel schalten
  einander nicht stumm.
- **Gegenprobe rückwärts** (alle zehn lokalen Konsumenten-Konfigurationen, Image dieses Stands gegen das Release
  `v0.25.0`, derselbe Baum): stdout, stderr und Exit-Code **byte-gleich in allen zehn**. Neun enden mit Exit 0 und 0
  Befunden; b-cad endet in **beiden** Ständen mit Exit 2 (`direction: driving` an einer Port-Schicht, ungültig seit
  [ADR-0036](../../adr/0036-port-richtung-inbound-outbound.md)) — Konfiguration des Konsumenten, nicht die Welle. **Grenze des Belegs:** ohne Befunde zeigt die Probe nur
  „kein neuer Befund und kein neuer Hinweis“; `target_by_file` ist dort ohnehin aus. Die Wirkung mit Treffern messen
  die Slice-Gegenproben: slice-248 an Kopien von open-iam (5 Befunde) und ci-runners (2 Befunde) mit eingefügten
  Verstößen, slice-235 am Overlay (3 `fixed-root`-Konfigurationen, Ausgabe unverändert) und an der open-iam-Kopie mit
  Verstoß (`lateral-adapter` zusätzlich).
- `make doc-immutable RANGE=v0.25.0..HEAD`: 0 Befunde.
- **Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig (der
  Re-Evaluierungs-Trigger von [ADR-0054](../../adr/0054-zielschicht-aus-der-gefundenen-datei.md), ein zweiter Konsument mit `**` in der Mitte, ist nicht eingetreten) · Hard Rule 0.
- **Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016)
  [`MR-019`](../../../../harness/conventions.md#mr-019)
  [`MR-025`](../../../../harness/conventions.md#mr-025)
  [`MR-027`](../../../../harness/conventions.md#mr-027)
  [`MR-028`](../../../../harness/conventions.md#mr-028)
  [`MR-029`](../../../../harness/conventions.md#mr-029)
  [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).
- **Drei Paarungen:** Anker — der Zielort der Steering-Loop-Einträge (`.claude/commands/slice.md`) existiert und
  trägt `seit welle-20` · Folge-Slice — keiner genannt · Register — alle genannten Pfade existieren als Verzeichnis
  mit nicht leerem `evidence/` (`make verify-observations` im `verify`-Lauf).
