# Welle welle-21 — Befund als Datensatz und maschinenlesbarer Bericht (#18, #17) — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link.

**Welle:** welle-21-befund-datensatz-und-bericht
**Abschluss:** 2026-12-31
**Verantwortlich:** Claude (Planner); Abnahme beim Maintainer.

## Was wurde geliefert?

- **Vertrag** (slice-231): [AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003) und
  [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005), Lastenheft 0.41.0, Spezifikation 0.53.0,
  [ADR-0055](../../adr/0055-befund-als-datensatz.md) `Accepted`.
- **#18** (slice-232): `rule_ids` und `id` an `tech`-, `constructs`- und `shapes`-Einträgen; mit mindestens einer Kennung nennt
  jede Befundzeile Kennung, Quell- und Zielschicht.
- **#17** (slice-233): `--format json|junit`, ein Dokument mit Prüfmenge, Befunden und ungekürzten Hinweisen.

## Was hat funktioniert?

- Vertrag und ADR für beide Issues zuerst: Die Spezifikation brauchte in keiner der zwei Umsetzungen eine Präzisierung.
- Der eingefrorene Klartext aus dem veröffentlichten Image `v0.27.0`: Er deckt alle Regeln und Hinweise und hielt den Umbau der
  Hinweise in slice-233 ohne eine Abweichung.

## Was ging anders als geplant?

- JUnit trägt einen Testfall je Befund statt je Regel, wie #17 es als eine von zwei Formen nannte: je Regel zeigte der Bericht Regeln
  als bestanden, die nicht eingeschaltet sind.
- Jeder der drei Reviews fand Bedingungen ohne Testfall; bei slice-232 steckte dahinter ein Fehler im Code (Build-Kanten).

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — hier stehen nur Beobachtungen, die im Register 3× erreicht
haben.

- **`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`** (9×; in dieser Welle slice-231, slice-232, slice-233) — war verkörpert, je
  Slice geschärft: Vorrang-Regeln mit widersprechender Ordnung (`seit slice-231`), ein Fall je genannter Stelle (`seit slice-232`),
  fremder Text an jeder Ausgabestelle (`seit slice-233`) — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung. Die drei
  Belege kamen trotz der Regel; gefangen hat sie die feste Reviewer-Klasse. Kein Sensor, Begründung im `state.md`.
- **`BEO-GATE/testbeschreibung-weiter-als-assertion`** (7×; slice-232, slice-233) und
  **`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`** (6×; slice-231) — waren verkörpert; der Review fing beide. Kein weiterer
  Handgriff.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht im [Beobachtungs-Register](../observations/README.md). Neue Einträge in dieser Welle: keine.

**Lese-Schritt:** Jeder Eintrag ab 3× trägt einen Ausgang; keiner steht offen.

**Bestand in `open/`, Lese-Schritt:** vier Slices haben diese Closure unverändert überstanden. *Ausnahmen (#13)* — slice-244,
slice-245: **bestätigt**, der Trigger (Bedarf an #13 oder Maintainer-Wort) ist nicht gefeuert; sie können Befunde jetzt über Regel und
Kennung ansprechen. *Trigger-gebunden* — slice-013, slice-045: **bestätigt**, die Welle löst keinen der beiden Trigger aus.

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

- Alle drei Slices der Welle in `done/`; `make ci` und `make verify` Exit 0 auf `dfb8a10a` (lokal, Ausgabe in Datei, Exit-Code
  getrennt gelesen). Coverage gesamt 97,3 % (Schwelle 90 %). Carveouts: keine.
- **Gegenprobe vorwärts** (Image dieses Stands, je Baum ein Lauf in `text`, `json` und `junit`): im Kotlin-Beispielbaum aus #18 und
  #17 drei Befunde, `Leak.kt:3` mit `R-03` von `app` nach `persistence`, `Peek.kt:3` mit `R-04` von `persistence` nach
  `app-internal`, `Db.kt:3` ohne Kennung und Ziel; in einem TypeScript-Baum drei Befunde, darunter `leak.ts:2` mit der
  Eintrags-Kennung `C-01`. Regel, Fundstelle, Meldung, Kennung und Schichten stimmen in allen drei Formen überein, verglichen mit
  einem Leser außerhalb des Repos (`json`, Expat).
- **Gegenprobe rückwärts** (27 lokale Bäume mit `.a-check.yml`, Image dieses Stands gegen `v0.27.0`): stdout, stderr und Exit-Code
  **byte-gleich in allen 27**. Elf laden: zehn mit Exit 0 ohne Befund, grid-gym mit Exit 1 und 36 Befunden. Sechzehn enden in
  **beiden** Ständen mit Exit 2 und belegen nur die gleiche Fehlermeldung. **Grenze des Belegs:** die Zahl der lokalen Bäume
  schwankte im Lauf der Welle (30, 29, 27); alle Regeln und Hinweise zusammen deckt nur `TestFrozenText_V0270`.
- **Nicht belegt:** die Anzeige des JUnit-Berichts in einem CI-Werkzeug.
- `make doc-immutable RANGE=v0.27.0..HEAD`: Exit 0.
- **Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig (die Trigger von
  [ADR-0055](../../adr/0055-befund-als-datensatz.md) — drittes Format, ein CI-Leser zeigt JUnit nicht an, neue Regel, Planung von
  #13 — sind nicht eingetreten) · Hard Rule 0.
- **Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016)
  [`MR-019`](../../../../harness/conventions.md#mr-019)
  [`MR-025`](../../../../harness/conventions.md#mr-025)
  [`MR-027`](../../../../harness/conventions.md#mr-027)
  [`MR-028`](../../../../harness/conventions.md#mr-028)
  [`MR-029`](../../../../harness/conventions.md#mr-029)
  [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).
- **Drei Paarungen:** Anker — der Zielort der Steering-Loop-Einträge (`.claude/commands/slice.md`) existiert und trägt
  `seit slice-231`, `seit slice-232` und `seit slice-233` · Folge-Slice — keiner genannt · Register — alle genannten Pfade
  existieren als Verzeichnis mit nicht leerem `evidence/` (`make verify-observations` im `verify`-Lauf).
