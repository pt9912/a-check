# slice-233 — Maschinenlesbarer Bericht: `--format text|json|junit`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** geplant — Zeile *Gradle-Konsument: Ideen (#13, #17, #18)* unter *Nächste Wellen* der
[Roadmap](../in-progress/roadmap.md); eine Welle-Datei entsteht erst bei der Eröffnung.

**Bezug:** GitHub-Issue #17; die Anforderung und ADR aus slice-231; [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** —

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
  heutigen Wortlaut). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — die READMEs werden mit dem
Handbuch nachgezogen. `BEO-KERN/dirvocab-portfor-auseinander` (2×) bleibt unberührt.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
