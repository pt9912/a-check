# slice-238 — Deklarationsart und Supertypen, Regel `implements`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #19; die Anforderung und ADR aus slice-236.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Deklarationsindex trägt Art und Supertypen; die Regel `implements` meldet am
Beispiel aus #19 „`SystemClock` (persistence) implementiert `Clock` aus app" — auch wenn die
Import-Kante erlaubt ist.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Voll qualifizierte Namen.** *Ein Folge-Slice hat sie geliefert:* slice-237; ein voll
  qualifizierter Supertyp nutzt deren Auflösung.
- **Typauflösung.** Welle §6.

## 2. Definition of Done

- [ ] Index: Art und Supertypen je Deklaration (Kotlin) — Testtabelle aus jeder Grammatikform der ADR und jedem Randfall der vier Review-Reports zu slice-236 (Eingabe → Einträge), plus Gegenprobe an d-migrate und open-iam.
- [ ] Regel und Schema: `implements`-Einträge dekodiert (fail-closed), Befund mit Klasse,
      Schnittstelle und beiden Schichten; ohne Eintrag keine Änderung (Test, Mutation je Bedingung
      der Auflösung am Befund).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/kotlin_types.go` (neu), `kotlin_names.go`, `extract.go` | neu / update | Art, Supertypen, ein Lexer-Lauf je Datei |
| `internal/hexagon/core/implements.go` (neu), `model.go` | neu / update | Regel `implements`, Typ-Index, Auflösung |
| `internal/adapter/driven/config/config.go` | update | Schema |
| `internal/cli/cli.go` | update | Befunde und Mehrdeutigkeit in die Ausgabe |
| Tests, Doku | update | Fixture aus #19; neue Regel in den vier Katalogen ([SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), Handbuch §3.4, Glossar, READMEs) |

**Plan-Änderung 2026-12-01 (vor dem Code):** die DoD nannte eine Kennung je Eintrag; der Vertrag
([AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015) Out-of-Scope) schließt sie aus — sie
gehört zu einem eigenen Vorgang. Die Tabelle nennt jetzt auch CLI und Kataloge.

## 4. Trigger

**Start** (`open` → `next`): slice-237 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Index (Adapter) und Regel (Kern) sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Supertyp nicht eindeutig zuordenbar:** die Auflösung folgt Kotlins Reihenfolge (die erste Stufe
  gewinnt); mehrdeutig ist nur ein voller Name mit Schnittstellen in verschiedenen Schichten — kein
  Befund, sondern eine Zeile im Hinweis des Kotlin-Textmodells, nie eine geratene Kante. —
  **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓; Handbuch und READMEs), `SPEC` (Achsen 1, 2, 3 ✓; Spezifikation 0.46.0 nach dem
Review). **`internal/cli/`** (Verdrahtung der Befunde) hat in der Modus-Deklaration keine Zeile —
`BEO-HARNESS/composition-root-ohne-sub-area`, zweites Auftreten (Review slice-238 L-5).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(2×) — die Umsetzung misst den Lexik-Vertrag aus dem Anforderungs-Slice an Fixtures je Sprache;
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
