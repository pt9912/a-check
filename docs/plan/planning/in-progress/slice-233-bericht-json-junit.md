# slice-233 — Maschinenlesbarer Bericht: `--format text|json|junit`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-21 — [Welle-Plan](../welle-21-befund-datensatz-und-bericht.md).

**Bezug:** GitHub-Issue #17; [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005); die Anforderung und ADR aus slice-231; [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-31: slice-233 umsetzen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** `a-check --format json` und `--format junit` geben den Bericht aus slice-231 auf stdout
aus — Befunde mit stabilen Feldern, Prüfmenge, Hinweise als eigene Einträge; `--format text` ist
der heutige Klartext; der Exit-Code bleibt 0/1/2.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Befund-Felder und Regel-IDs.** *Ein Folge-Slice hat sie geliefert:* slice-232; hier werden sie
  nur serialisiert.
- **Weitere Formate.** *Ein anderer Vorgang*, siehe slice-231 §1.

## 2. Definition of Done

- [ ] `--format` dekodiert, unbekannter Wert Exit 2; Kombination mit `--print-graph`/
      `--print-mk`/`--print-config` wie in slice-231 festgelegt.
- [ ] JSON- und JUnit-Ausgabe nach Spezifikation, deterministisch (zwei Läufe byte-gleich), gültig
      gegen das beschriebene Schema bzw. eine JUnit-Struktur, die gängige CI-Leser annehmen (Test).
- [ ] Spezifikation, Benutzerhandbuch (CI-Beispiel), README und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go` | update | Flag, Weiche |
| `internal/adapter/driven/report/` | update/neu | JSON- und JUnit-Renderer (nur Standardbibliothek) |
| `*_test.go`, `tools/image-test.sh` | update | Formate, Determinismus, Image-Akzeptanz |
| Doku | update | Spezifikation, Handbuch, README, CHANGELOG |

## 4. Trigger

**Start** (`open` → `next`): slice-232 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `open`: der Renderer braucht eine Bibliothek außerhalb der Standardbibliothek
  — dann ist das eine Abhängigkeits-Entscheidung (ADR), nicht Teil dieses Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Hinweise sind heute freie stderr-Zeilen** ohne eigene Struktur; sie als Einträge zu führen
  kann ihre Erzeugung umbauen. Der Klartext muss dabei byte-gleich bleiben (Test gegen den
  heutigen Wortlaut: `TestFrozenText_V0270`, Sollausgabe aus dem Image `v0.27.0`). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt; die drei Paarungen trägt die
Closure der welle-21)*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, erneuert): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(6×, verkörpert) — weicht die Umsetzung von der Spezifikation ab, wird das benannt; `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(8×, verkörpert) — die Beispielzeilen 13–16, 23 und 26–29 der ADR werden Testtabelle, je Bedingung eine Mutation, je Stelle eines
Vertragssatzes ein Fall; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×, verkörpert) — beide READMEs mit dem Handbuch. Offen:
`BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander` (1×).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
