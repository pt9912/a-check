# slice-233 — Maschinenlesbarer Bericht: `--format text|json|junit`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-21 — [Welle-Plan](../welle-21-befund-datensatz-und-bericht.md).

**Bezug:** GitHub-Issue #17; [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005); die Anforderung und ADR aus slice-231; [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-31: slice-233 umsetzen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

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

- [x] `--format` dekodiert, unbekannter Wert Exit 2; Kombination mit `--print-graph`/
      `--print-mk`/`--print-config` wie in slice-231 festgelegt.
- [x] JSON- und JUnit-Ausgabe nach Spezifikation, deterministisch (zwei Läufe byte-gleich), gültig
      gegen das beschriebene Schema bzw. eine JUnit-Struktur, die gängige CI-Leser annehmen (Test).
- [x] Spezifikation, Benutzerhandbuch (CI-Beispiel), README und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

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
  heutigen Wortlaut: `TestFrozenText_V0270`, Sollausgabe aus dem Image `v0.27.0`). — **Ausgang:** *entfallen*,
  gestrichen mit Begründung: die Hinweise werden einmal als Daten gesammelt, der Klartext daraus ist byte-gleich zu `v0.27.0`
  (`TestFrozenText_V0270` und 29 lokale Bäume), die Kürzung ab zehn hält `TestFormat_Uncapped`.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Schreibt ein Slice ein Ausgabeformat, setzt der Test fremden Text an jede Stelle, an der
das Format ihn ausgibt. Anlass: Der Test setzte `&`, `<` und Steuerzeichen nur in den Treffer; ohne Maskierung im Attribut `file`
oder in `system-out` wäre das Dokument unlesbar geworden, und kein Test hätte es gemeldet (Review F-2).

**Geliefert:** `--format text|json|junit` — [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005),
[ADR-0055](../../adr/0055-befund-als-datensatz.md) Punkte 5 bis 8. Die Berichtsdaten stehen in `internal/hexagon/core/reportdata.go`,
die Renderer im Report-Adapter, die Hinweise sammelt `internal/cli/notices.go` einmal für alle Formen. Handbuch 1.60 (Abschnitt 3.8
mit CI-Beispiel), beide READMEs, CHANGELOG, `make image-test`. Die Spezifikation 0.53.0 brauchte keine Präzisierung.

**Belege:**

- `make gates`, `make verify` und `make image-test` grün auf dem Stand der Korrekturen, `gates` und `verify` erneut auf dem der Closure.
- Ohne `--format` byte-gleich zum Image `v0.27.0` (stdout, stderr, Exit-Code) an 29 lokalen Bäumen; 11 davon laden, 18 enden in
  beiden Ständen mit Exit 2 und belegen nur die gleiche Fehlermeldung.
- Zwei Läufe je Format sind byte-gleich. JSON liest im Test der YAML-Leser; beide Formate liest `make image-test` mit `python3`
  (Expat) und vergleicht Befunde und Hinweise. Fehlt `python3` auf dem Host, steht dort eine WARNUNG und dieser Teil entfällt.
- Nicht belegt: die Anzeige in einem CI-Werkzeug. Das CI-Beispiel des Handbuchs lief nicht in GitLab.

**Mutationen, je mit rotem Test:**

| Mutation | roter Test |
|---|---|
| `format-hinter-pfad`, `format-ein-strich`, `format-ohne-gleich`, `format-nur-zweites-argument`, `format-text-neben-print`, `format-neben-print-config`, `format-neben-print-mk`, `format-neben-print-graph`, `format-wert-ungeprueft` | `TestFormat_UsageErrors` |
| `message-mit-anhaengsel`, `quelle-ziel-vertauscht`, `symbol-fehlt` | `TestFormat_JSONDocument` |
| `junit-name-ohne-meldung`, `junit-message-mit-anhaengsel`, `junit-inhalt-ohne-anhaengsel`, `junit-tests-ohne-scan` | `TestFormat_JUnitDocument` |
| `html-maskiert`, `pattern-fehlt`, `junit-unmaskiert`, `junit-tab-roh-im-attribut`, `junit-lf-roh`, `junit-cr-roh`, `junit-datei-roh`, `junit-systemout-roh` | `TestFormat_ForeignText` |
| `findings-null`, `exit-code-fest`, `hinweise-auch-auf-stderr` | `TestFormat_Clean` |
| `grenze-gekappt`, `scope-gekappt` | `TestFormat_Uncapped` |
| `junit-ohne-hinweise`, `reihenfolge-hinweise`, `aufloesung-mit-null-symbolen` | `TestFormat_Notices` |
| `abdeckung-trotz-fail`, `aufloesung-je-schicht` | `TestFormat_NoticeConditions` |
| `ack-reason-mehrzeilig`, `unused-reason-mehrzeilig` | `TestFormat_PortScopeAcks` |
| `build-schichtlos-zaehlt`, `build-root-zaehlt`, `build-ziel-ungeprueft`, `build-ziel-ohne-schicht`, `importe-nur-aufgeloest` | `TestFormat_Scanned` |
| `regeln-unsortiert` | `TestFormat_FormsAgree` |

**Review:** [Report](../../../reviews/2026-12-31-slice-233-bericht-json-junit.md) — 0 HIGH, 3 MEDIUM, 4 LOW, 1 INFO; am Verhalten
keine Abweichung vom Vertrag. F-1 bis F-7 behoben. F-8 bleibt: Ein Schreibfehler auf stdout ändert den Exit-Code nicht, in keiner
Form; das ist Bestand. Die Korrekturen liefen nicht durch einen weiteren Review.

**Was hat funktioniert:** Hinweise einmal als Daten zu sammeln; der eingefrorene Klartext aus slice-232 zeigte sofort, dass der
Umbau nichts verschiebt.

**Was ging anders als geplant:** `make verify` lief erst nach dem ersten Commit und war rot (Zellengrenze im Gate-Index, F-1).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
(`seit slice-233`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (9×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-233.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (9×) und `BEO-GATE/testbeschreibung-weiter-als-assertion` (7×), beide
*verkörpert*.

**Folge-Slices:** keine.

**Risiken aus §6:** *entfallen*, mit Begründung.

**Drei Paarungen:** trägt die Closure der welle-21.

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, erneuert): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(6×, verkörpert) — weicht die Umsetzung von der Spezifikation ab, wird das benannt; `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(8×, verkörpert) — die Beispielzeilen 13–16, 23 und 26–29 der ADR werden Testtabelle, je Bedingung eine Mutation, je Stelle eines
Vertragssatzes ein Fall; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×, verkörpert) — beide READMEs mit dem Handbuch. Offen:
`BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander` (1×).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
