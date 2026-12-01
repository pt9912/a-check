# slice-239 — Zyklen zwischen Schichten als Regel (Opt-in)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #21; [AC-FA-RULE-005](../../../../spec/lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction) (Schicht-Richtung), [AC-FA-CLI-002](../../../../spec/lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe) (`--print-graph`).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-002](../../../../spec/spezifikation.md#spec-cli-002--graph-renderer-vertrag).

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Mit `cycles: fail` ist ein Zyklus über die **tatsächlich beobachteten** Schicht-Kanten
ein Befund `cycle`, auch wenn jede Kante erlaubt ist; die Meldung nennt den Zyklus
(`app → billing → app`) mit je einer Fundstelle. `--print-graph` weist eine zyklische
`edges`-Liste als Hinweis aus.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Zyklen über Build-Kanten.** *Ein Folge-Slice übernimmt es:* slice-247 speist seine Kanten in
  denselben Graphen; die Regel hier ist kanten-quellen-neutral gebaut.
- **Zyklen innerhalb einer Schicht** (zwischen Paketen). *Ein anderer Vorgang*: das Issue fragt
  Schicht-Zyklen an; Paket-Zyklen sind eine andere Granularität.
- **Default an.** Welle §1, Leitplanke.

## 2. Definition of Done

- [ ] Anforderung (neue Regel, drei Pfade plus Out-of-Scope, Versions-Bump) und ADR: Zyklus-
      Erkennung (stark zusammenhängende Komponenten), Meldungsform, Fundstellen-Wahl,
      Determinismus — gelesen gegen den heutigen Graph-Code (`internal/adapter/driven/graph/`).
- [ ] Code: Schalter, Regel, `--print-graph`-Hinweis; Fixture aus #21 rot mit Zyklus-Zeile,
      azyklisch grün, ohne Schalter byte-gleich (Test, Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md`, ADR, Index | update / neu | Vertrag |
| `internal/hexagon/core/rules.go` | update | SCC über beobachtete Schicht-Kanten |
| `internal/adapter/driven/config/config.go` | update | Schalter |
| `internal/adapter/driven/graph/graph.go`, `internal/cli/cli.go` | update | Hinweis bei zyklischer `edges`-Liste |
| Tests, Doku | update | Fixture aus #21 |

## 4. Trigger

**Start** (`open` → `next`): slice-238 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Anforderung und Umsetzung passen nicht in eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Meldungsform ohne Ausgabecode festgelegt** (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  2×): die ADR liest die heutige Befund-Ausgabe, bevor sie die Zyklus-Zeile festlegt. —
  **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (1, 2, 3 ✓), `KERN`
(1, 2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) berührt; §6 führt die
Gegenmaßnahme. `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×): READMEs nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
