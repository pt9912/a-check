# slice-241 — Import-Listen je Schicht: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #16; die Anforderung und Folge-ADR aus slice-240.

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** `forbidden_constructs: {app: ["java.sql."]}` lädt und meldet am Beispiel aus #16;
`allowed_imports` meldet jedes nicht gelistete Import-Symbol einer Quelldatei auf ein fremdes Ziel als
`import-unlisted` (Build-Kanten zählen nicht).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Ein Folge-Slice hat ihn geliefert:* slice-240.

## 2. Definition of Done

- [ ] Config: Validierung nach der Folge-ADR (fail-closed bleibt für unbekannte Schicht, leere
      Muster, leere Liste), `allowed_imports` dekodiert (Test je Fehlerfall).
- [ ] Kern: Blacklist je Rolle, Allowlist je Schicht; heute gültige Konfigurationen byte-gleich
      (Test, Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch (§4 „bekannte Lücke" auflösen), README, CHANGELOG
      `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/config/config.go` | update | Validierung, Schema |
| `internal/hexagon/core/rules.go`, `model.go` | update | Auswertung |
| Tests, Doku | update | Fixture aus #16 |

## 4. Trigger

**Start** (`open` → `next`): slice-240 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Blacklist und Allowlist sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Fehlertext von [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md)** nennt
  `constructs` als Gegenstück und „ausgewertet wird nur port" — er muss mit der Folge-ADR
  wechseln, sonst widerspricht die Meldung dem Verhalten (Test auf den Wortlaut). — **Ausgang:** wird bei Closure gesetzt.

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
