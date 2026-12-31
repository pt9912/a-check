# slice-232 — Befund-Felder und Regel-IDs: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-21 — [Welle-Plan](../welle-21-befund-datensatz-und-bericht.md).

**Bezug:** GitHub-Issue #18; [AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003); die Anforderung und ADR aus slice-231. (#22 liegt seit dem Schnitt
nach #25 in slice-248.)

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-31: slice-232 umsetzen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Jeder Befund trägt Quell- und Zielschicht und — wo konfiguriert — eine Regel-ID;
`rule_ids` und `id:` an `tech`/`constructs`/
`shapes` werden geladen und fail-closed validiert, wie slice-231 es festlegt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **JSON und JUnit.** *Ein Folge-Slice übernimmt es:* slice-233 baut auf den Feldern hier auf.
- **Der Vertrag selbst.** *Ein Folge-Slice hat ihn geliefert:* slice-231; hier wird umgesetzt,
  nicht neu entschieden.

## 2. Definition of Done

- [x] Config: `rule_ids` und `id:`-Felder dekodiert, Fehlerfälle Exit 2 (Test je Fall).
- [x] Kern und Klartext: Befund trägt Quell-/Zielschicht und Regel-ID; Klartext wie in
      slice-231 festgelegt; ohne neue Konfiguration Befunde und Exit-Code unverändert (Test,
      Mutationsprobe am Befund).
- [x] Spezifikation, Benutzerhandbuch, README und CHANGELOG `[Unreleased]` nachgezogen.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/hexagon/core/model.go`, `rules.go` | update | Felder am Befund, Zuordnung der Regel-ID |
| `internal/adapter/driven/config/config.go` | update | Schema `rule_ids`, `id:` |
| `internal/cli/cli.go`, `internal/adapter/driven/report/` | update | Zuordnung nach der Auswertung, Anhängsel der Befundzeile |
| `*_test.go` je Paket | update | Happy/Boundary/Negative nach der AC aus slice-231 |
| Doku | update | Spezifikation, Handbuch, README, CHANGELOG |

## 4. Trigger

**Start** (`open` → `next`): slice-231 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Config, Kern und Ausgabe sprengen eine Review-Sitzung — dann an der
  Schicht-Grenze teilen (Config zuerst).

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Quell-/Zielschicht ist nicht für jede Regel an einer Stelle bekannt** (etwa `construct-leak`
  scan-weit, auch für Dateien ohne Schicht): dann bleibt das Feld leer, wie slice-231 es vorgibt,
  und die Lücke wird nicht durch eine Ableitung im Ausgabecode gefüllt. — **Ausgang:** *entfallen*, gestrichen mit Begründung: jede Regel
  setzt ihre Felder dort, wo der Befund entsteht; `TestFindingFields_Table` hält alle 19 Regeln gegen die Feld-Tabelle, leere
  Felder eingeschlossen.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Nennt ein Vertragssatz mehrere Stellen, an denen er gilt, bekommt jede Stelle ihren
Testfall, und in jeder Fixture haben die geprüften Felder verschiedene Werte. Anlass: Der Satz „es bleibt der Befund des zuerst
deklarierten Eintrags“ gilt für `shapes`, Build-Kanten und `roots`; getestet war er nur an `shapes`, und an den Build-Kanten
war der Code falsch (Review F-1). Zwei der vier Lücken aus F-2 blieben unsichtbar, weil im Zyklus aus zwei Schichten die zweite
auch die letzte ist und die Datei der Composition Root in keiner Schicht lag.

**Geliefert:** die Befund-Felder, der Regelkatalog und die Zuordnung (`internal/hexagon/core/ruleids.go`), `rule_ids` und `id`
an `tech`, `constructs` und `shapes`, das Anhängsel im Klartext —
[AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003), [ADR-0055](../../adr/0055-befund-als-datensatz.md) Punkte 1
bis 4. Handbuch 1.59, beide READMEs, `--print-config`, CHANGELOG. Die Spezifikation 0.53.0 brauchte keine Präzisierung.

**Belege:**

- `make gates` und `make verify` grün auf dem Stand der Closure.
- Ohne Kennung byte-gleich zum Image `v0.27.0` (stdout, stderr, Exit-Code) an 30 lokalen Bäumen; 13 davon laden, 17 enden in
  beiden Ständen mit Exit 2 und belegen nur die gleiche Fehlermeldung. Dauerhaft hält es `TestFrozenText_V0270`: alle 19 Regeln
  und alle sieben Hinweise, Sollausgabe aus dem veröffentlichten Image. Nicht darin: die Kürzung ab zehn Einträgen.
- Die Handbuch-Beispiele liefen am gebauten Image; ein Beispiel (`tech-leak` aus `app`) war falsch und ist ersetzt.

**Mutationen, je mit rotem Test:**

| Mutation | roter Test |
|---|---|
| `quelle-fehlt`, `ziel-fehlt`, `treffer-fehlt`, `shapes-ohne-quelle`, `techleak-ohne-ziel`, `techleak-root-ohne-quelle`, `cycle-letzte-schicht` | `TestFindingFields_Table` |
| `rule-ungeprueft`, `from-ungeprueft`, `to-ungeprueft`, `letzter-gewinnt`, `rule_ids-ueberschreibt-eintrag`, `shapes-erst-sortiert`, `zuordnung-vor-abdeckung`, `hasids-ohne-tech`, `hasids-ohne-constructs`, `hasids-ohne-shapes` | `TestRuleIDs_Table` |
| `entdoppelt-mit-kennung` | `TestEvaluateBuild_OneLineOnce`, `TestRuleIDs_Table` |
| `build-nach-kennung`, `forbid-zusatz`, `symbol-ungeprueft` | `TestEvaluateBuild_FirstDeclaredStays` |
| `quelle-mehrzeilig`, `ziel-mehrzeilig` | `TestRuleIDs_LayerNameOneLine` |
| `anhaengsel-immer` | `TestRuleIDs_EveryLine` |
| `hinweis-wortlaut` | `TestFrozenText_V0270` |
| `ordnung-endet-bei-msg` | `TestSortFindings_TotalOrder` |
| `id-beginnt-mit-strich` | `TestValidID` |
| `katalog-construct-leak-hat-ziel` | `TestRuleLayers_Never` |
| `id-zahl-erlaubt`, `doppelter-schluessel` | `TestRuleIDs_ConfigErrors` |

**Review:** [Report](../../../reviews/2026-12-31-slice-232-befund-felder-und-regel-ids.md) — 0 HIGH, 2 MEDIUM, 4 LOW;
Nachprüfung: 3 LOW, 1 INFO. F-1 bis F-6 und N-1 bis N-3 behoben, N-4 (Umformatierung im Korrektur-Commit) bleibt. Die Korrekturen
zu N-1 bis N-3 liefen nicht durch einen weiteren Review.

**Was hat funktioniert:** die Feld-Tabelle der ADR als eine Testtabelle über alle Regeln; sie trug auch die Fälle aus F-2, sobald
die Fixtures sie auslösten.

**Was ging anders als geplant:** die eingefrorene Ausgabe von `v0.27.0`, die die ADR verlangt, stand nicht im Plan und kam erst
durch den Review (F-3).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
(`seit slice-232`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (8×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-232.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (8×) und `BEO-GATE/testbeschreibung-weiter-als-assertion` (6×), beide
*verkörpert*.

**Folge-Slices:** slice-233 (geplant, welle-21).

**Risiken aus §6:** *entfallen*, mit Begründung.

**Drei Paarungen:** trägt die Closure der welle-21.

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, erneuert): `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(7×, verkörpert) — die Beispiel- und die Feld-Tabelle der ADR werden Testtabellen, je Bedingung eine Mutation;
`BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (3×, verkörpert) — je Decoder-Fall ein Test;
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×, verkörpert) — beide READMEs mit dem Handbuch. Offen:
`BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander` (1×) — weicht ein Testwert von der ADR ab, wird das benannt,
nicht still angepasst.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
