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

- [ ] Config: `rule_ids` und `id:`-Felder dekodiert, Fehlerfälle Exit 2 (Test je Fall).
- [ ] Kern und Klartext: Befund trägt Quell-/Zielschicht und Regel-ID; Klartext wie in
      slice-231 festgelegt; ohne neue Konfiguration Befunde und Exit-Code unverändert (Test,
      Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch, README und CHANGELOG `[Unreleased]` nachgezogen.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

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
  und die Lücke wird nicht durch eine Ableitung im Ausgabecode gefüllt. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt; die drei Paarungen trägt die
Closure der welle-21)*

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
