# slice-246 — Build-Kanten: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #15; [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012) (`shapes`, Kombination statt Ersatz), [AC-FA-RULE-003](../../../../spec/lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak) (`tech`), [AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für `build_edges: {dialect: gradle-kotlin, files: [...], modules:
{":adapters:persistence": "adapters/persistence"}}`: jede erkannte Projektkante
(`project(":…")`) läuft durch dieselben `edges`- und Rollenregeln wie ein Import, eine
Maven-Koordinate durch `tech`; die Meldung nennt die einzelne Kante mit Zeile.

**Zu entscheiden (mit Begründung in der ADR):** welche Formen als Kante gelten
(`implementation`/`api`/`testImplementation`/… mit `project(…)`, Typesafe-Accessoren
`projects.adapters.persistence`, Version-Catalog `libs.…` — gegengeprobt an der Gradle-Kotlin-DSL,
nicht aus dem Gedächtnis); Zuordnung Datei → Quellschicht; Behandlung von Test-Konfigurationen;
Grenz-Hinweis „was ein Plugin einträgt".

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Groovy-DSL, Maven-POM.** *Ein anderer Vorgang*: Welle §6.
- **Code.** *Schicht-Abgrenzung*: slice-247.

## 2. Definition of Done

- [ ] Lastenheft: neue Anforderung „Build-Kanten" — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [ ] ADR „Build-Kanten aus `build.gradle.kts`" mit Index-Eintrag — die erkannten Formen an
      realen `build.gradle.kts` lokaler Konsumenten gemessen (zweiter Konsument, nicht nur das
      Issue-Beispiel).
- [ ] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | neue AC |
| ADR, Index | neu / update | Build-Kanten |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

Vor dem Schreiben gelesen: `internal/adapter/driven/extract/kotlin_shape.go` (der vorhandene
Kotlin-Zerleger für `shapes`).

## 4. Trigger

**Start** (`open` → `next`): Welle eröffnet, WIP-Limit frei — erster Slice der Welle (#25: #15 zuerst).

**Rückführungen — vorab benannt:**

- `in-progress` → `open`: die Kanten lassen sich ohne Gradle-Auswertung nicht verlässlich
  erkennen — dann ist das Issue auf `shapes` zurückzuschneiden, mit Begründung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Vertrag an einem Konsumenten** (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 2×):
  Gegenmaßnahme siehe DoD (Messung an lokalen Konsumenten-Builds). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
