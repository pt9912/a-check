# slice-246 — Build-Kanten: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #15; [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012) (`shapes`, Kombination statt Ersatz), [AC-FA-RULE-003](../../../../spec/lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak) (`tech`), [AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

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

- [x] Lastenheft: neue Anforderung „Build-Kanten" — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [x] ADR „Build-Kanten aus `build.gradle.kts`" mit Index-Eintrag — die erkannten Formen an
      realen `build.gradle.kts` lokaler Konsumenten gemessen (zweiter Konsument, nicht nur das
      Issue-Beispiel).
- [x] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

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
  Gegenmaßnahme siehe DoD (Messung an lokalen Konsumenten-Builds). — **Ausgang:** *entfallen*,
  gestrichen mit Begründung: der Vertrag ist an drei Konsumenten gemessen (d-migrate, belief-agent,
  open-iam), nicht an einem — und genau der dritte widerlegte die Konventions-Auflösung des Entwurfs;
  der Delta-Review löste alle 472 Projektkanten der drei Bäume nach dem überarbeiteten Vertrag auf.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Drei Regeln, alle drei aus demselben Slice gelernt:

1. [`AGENTS.md`](../../../../AGENTS.md) §3.5 — `Accepted` setzt erst der Commit, der den
   unabhängigen Review des Slice schließt. [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md)
   stand im ersten Commit schon auf `Accepted` und wurde nach dem Review inhaltlich überarbeitet;
   dasselbe war mit [ADR-0045](../../adr/0045-port-scope-meldung-quittieren.md) in slice-229 geschehen. Ungepusht ist das für `doc-immutable` grün,
   für §3.5 aber ein Bruch — die Regel gilt ab dem ersten Commit.
2. [`.claude/commands/slice.md`](../../../../.claude/commands/slice.md) §Vor der ersten Änderung — eine
   Anforderung, die eine **Ausgabe** festlegt, nennt für jede Form die erzeugende Code-Stelle
   (dritter Beleg: die Grenz-Fundstellen hätten die Kopfzeile *Import-Zeilen* und die Baumfreiheit
   der bestehenden Diagnose gesprengt).
3. Ebendort — ein **Lexik- oder Grammatik-Vertrag** über eine fremde Sprache wird gegen ihre
   Spezifikation und gegen reale Dateien mindestens zweier Konsumenten gegengeprobt, und vor dem
   Spec-Commit laufen `make gates` **und** `make verify` (dritter Beleg: `$name` als Vorlage,
   `buildscript`, `subprojects`; die AC-Form prüft nur `verify`).

**Geliefert:** [AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002) (Lastenheft 0.32.0,
dazu der Verweis in [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)
und §5 mit vier Ebenen), [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) mit Index-Eintrag,
Spezifikation 0.42.0 ([SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema),
[SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion),
[SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung),
[SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes)),
CHANGELOG `[Unreleased]`, slice-247 auf den Vertrag nachgezogen.

**Review:** zwei Durchgänge in frischem Kontext. Der erste
([Report](../../../reviews/2026-12-01-slice-246-build-kanten-anforderung.md)) fand 3 HIGH, 7 MEDIUM, 4 LOW,
4 INFO — die tragenden: die Konventions-Auflösung trägt bei open-iam nicht (F-1), die Wurzel und
ausgenommene Build-Dateien brachen den ersten Lauf zweier Konsumenten (F-2/F-4), die Grenz-Fundstellen
lasen den Baum entgegen [ADR-0035](../../adr/0035-grenz-diagnose-gegen-globs.md) (F-3). Alle bis auf F-13 und F-16 sind im Delta behoben. Der zweite
([Report](../../../reviews/2026-12-01-slice-246-build-kanten-delta.md)) bestätigte das an allen 472
Projektkanten und 121 Build-Dateien und fand drei neue HIGH: die ADR war vor dem Review `Accepted`
(N-1/N-2, angenommen — Regel 1 oben) und eine falsche Zahl (N-3, 28 statt 38). F-13 ist in der ADR
begründet (Punkt 5), F-16 dort als Konsequenz benannt. N-12 (die Kennung [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) war in der
ungepushten Range zuvor an den zurückgenommenen Entwurf aus slice-231 vergeben) und N-13 (Größe von
slice-247) bleiben bewusst stehen: die erste ist mit `d847dc6` gegenstandslos, die zweite prüft der
Übergang `open → next` von slice-247.

**Was hat funktioniert:** die Messung an drei Konsumenten statt am Issue-Beispiel — der dritte
(open-iam) widerlegte den Entwurf, bevor Code entstand. Beide Reviews haben die Zahlen mit eigenem
Zähler nachgemessen statt sie zu übernehmen.

**Was ging anders als geplant:** der Vertrag brauchte zwei Review-Runden statt einer, und die ADR
wechselte zweimal ihre Kernaussage (Modulauflösung, Ort der Fundstellen). Die erste Fassung war aus
dem Issue und zwei Konsumenten geschrieben, die zufällig der Gradle-Konvention folgen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `AGENTS.md §3.5` (Status-Regel) und in
`.claude/commands/slice.md §Vor der ersten Änderung` (Ausgabe aus dem Code, Lexik gegengeprobt,
beide Aggregate). Auslöser: `BEO-HARNESS/adr-vor-dem-review-akzeptiert` (slice-229, slice-246 — 2×),
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (slice-229, slice-230, slice-246 — 3×),
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (slice-209, slice-210, slice-246 — 3×).

**Beobachtungs-Register (`../observations/`):** `BEO-HARNESS/adr-vor-dem-review-akzeptiert/` neu
angelegt mit `evidence/slice-229.md` und `evidence/slice-246.md` (2×, verkörpert);
`evidence/slice-246.md` in `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest/` und in
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe/` ergänzt — beide stehen damit bei 3× und sind
verkörpert. `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) bekommt keinen Beleg: der Vertrag
ist an drei Konsumenten gemessen.

**Folge-Slices:** keine neuen; slice-247 setzt den Vertrag um.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
