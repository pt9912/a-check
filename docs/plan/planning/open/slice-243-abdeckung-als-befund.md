# slice-243 — Abdeckung als Befund: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #14; die Anforderung und Folge-ADR aus slice-242.

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** `Gen.kt` aus #14 (ohne Importe, außerhalb jeder Schicht) erscheint im
Abdeckungs-Hinweis und ist mit `coverage: fail` ein Befund `layer-unassigned`; `strict`-Wurzeln
und Modul-Marker wie in slice-242 festgelegt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Ein Folge-Slice hat ihn geliefert:* slice-242.

## 2. Definition of Done

- [ ] Hinweis-Korrektur: importlose Dateien gezählt (Test).
- [ ] Opt-ins: Schema fail-closed, Befunde `layer-unassigned`, Wurzel ohne Treffer,
      `module-undeclared`; ohne Schalter Befunde und Exit-Code unverändert (Test,
      Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go`, `internal/hexagon/core/rules.go` | update | Datei-Menge statt Kanten-Menge |
| `internal/adapter/driven/config/config.go` | update | Schema |
| Tests, Doku | update | Fixture aus #14 |

## 4. Trigger

**Start** (`open` → `next`): slice-242 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: drei Opt-ins plus Korrektur sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Modul-Marker brauchen einen Verzeichnis-Lauf,** der Dateien liest, die keine Quelldateien
  sind — er muss `exclude` und die Verzeichnis-Prunes ([ADR-0025](../../adr/0025-exclude-verzeichnis-prune.md))
  achten, sonst wird der Lauf auf großen Bäumen langsam. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
