# slice-243 — Abdeckung als Befund: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #14; [AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016), [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) (aus slice-242).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** `Gen.kt` aus #14 (ohne Importe, außerhalb jeder Schicht) ist mit `coverage: fail` ein
Befund `layer-unassigned`, und der Abdeckungs-Hinweis entfällt; mit `strict: true` ist ein
`roots`-Eintrag ohne gescannte Datei darunter ein Befund `root-unmatched` — beides wie in
[AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016) festgelegt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Bestand bleibt bewusst stehen:* slice-242 hat ihn geliefert.
- **Hinweis-Korrektur und Modul-Marker (`module-undeclared`).** *Bestand bleibt bewusst stehen:*
  die Korrektur ist nicht nachstellbar, der Marker ist durch `build_edges` gedeckt
  ([ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) Punkt 3, slice-242 §1).

## 2. Definition of Done

- [ ] `coverage: fail`: Schema fail-closed, Befund `layer-unassigned` (auch ohne Importe, Build-Dateien
      eingeschlossen), Hinweis entfällt (Test, Mutation je Bedingung).
- [ ] `strict: true`: Schema fail-closed, Befund `root-unmatched` an der Zeile des Eintrags,
      Normalisierung wie die Auflösung; ohne Schalter Ausgabe byte-gleich (Test, Mutation je Bedingung).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go`, `internal/hexagon/core/rules.go` | update | Befunde aus der Menge von `UncoveredFiles`, Hinweis abschalten |
| `internal/adapter/driven/config/config.go` | update | Schema; `roots` mit Zeilen (`yaml.Node`) |
| Tests, Doku | update | Fixture aus #14 |

## 4. Trigger

**Start** (`open` → `next`): slice-242 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die beiden Schalter sprengen eine Review-Sitzung — dann `strict` als
  eigener Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Die Zeile eines `roots`-Eintrags fehlt heute:** `yamlResolution.Roots` wird als `[]string`
  gelesen; der Umbau auf `yaml.Node` darf das bestehende Decoding (leerer Root, `relative` ohne
  `roots`) nicht ändern. — **Ausgang:** wird bei Closure gesetzt.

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
