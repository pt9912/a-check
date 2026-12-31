# slice-245 — Ausnahmen: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** [welle-22-ausnahmen](../welle-22-ausnahmen.md)

**Bezug:** GitHub-Issue #13; [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004), [ADR-0056](../../adr/0056-befristete-ausnahmen.md).

**Berührte Spec-Stellen:** [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Das Beispiel aus #13 (`{id: EX-1, rule: app-impurity, scope: "app/**", expires: 2027-01-31}`),
ergänzt um die übrigen Pflichtfelder nach [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004), lädt; der Befund erscheint als „gedeckt durch EX-1" und zählt nicht für den Exit-Code; mit
`--today 2027-02-01` ist EX-1 ein Befund `exception-expired`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Ein anderer Slice liefert ihn:* slice-244.
- **`exceptions_forbidden`.** *Ein anderer Vorgang:* Out-of-Scope der [Welle](../welle-22-ausnahmen.md).

## 2. Definition of Done

- [ ] Config und Flag: `exceptions`, `--today` dekodiert, Pflichtfelder
      fail-closed (Test je Fehlerfall).
- [ ] Kern und Ausgabe: Deckung, Ablauf, ungenutzte Ausnahme; gedeckte
      Befunde in Klartext und Bericht; ohne `exceptions` byte-gleich (Test, Mutationsprobe am
      Befund).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`. Das Handbuch zeigt die enge Ausnahme (eine Datei, ein
      `symbol` oder `pattern`) zuerst und nennt, wo eine Ausnahme mehr deckt als einen Verstoß (Risiko aus slice-244).
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/config/config.go` | update | Schema |
| `internal/hexagon/core/` | update | Deckung nach der Regel-Auswertung |
| `internal/cli/cli.go`, `internal/adapter/driven/report/` | update | `--today`, Ausgabe |
| Tests, Doku | update | Fixture aus #13 |

## 4. Trigger

**Start** (`open` → `next`): slice-244 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Config, Kern und Ausgabe sprengen eine Review-Sitzung — dann
  Deckung zuerst, Ablauf danach.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Uhr im Kern:** der Kern ist rein; das Datum kommt als Wert über die CLI herein, nie über
  einen Zeit-Aufruf im Kern (`arch-check` und Test). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-22.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
