# slice-243 — Abdeckung als Befund: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #14; [AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016), [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) (aus slice-242).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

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

- [x] `coverage: fail`: Schema fail-closed, Befund `layer-unassigned` (auch ohne Importe, Build-Dateien
      eingeschlossen), Hinweis entfällt (Test, Mutation je Bedingung).
- [x] `strict: true`: Schema fail-closed, Befund `root-unmatched` an der Zeile des Eintrags,
      Normalisierung wie die Auflösung; ohne Schalter Ausgabe byte-gleich (Test, Mutation je Bedingung).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go`, `internal/hexagon/core/coverage.go` (neu) | update / neu | Befunde aus der Menge von `UncoveredFiles`, Hinweis abschalten, `root-unmatched` |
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
  `roots`) nicht ändern. — **Ausgang:** *entfallen*, gestrichen mit Begründung: `yamlRoots` decodiert
  zuerst wie bisher als `[]string` (dieselben Fehler); der Reviewer verglich 22 `roots`-Fälle
  (null, Skalar, Mapping, Zahl, `[]`, Anker, Alias, Merge, doppelter und unbekannter Schlüssel, alle
  `mode`-Fehler) mit dem Image vor dem Slice — stdout, stderr und Exit-Code gleich.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Zwei der drei MEDIUM des Reviews kamen aus der
YAML-Schicht, nicht aus dem Vertrag: ein Null-Eintrag in `roots` fällt beim Decodieren still heraus
und verschob die Zeilen gegen die Werte (M-1), und ein erzwungener Tag (`!!bool "true"`,
`!!bool yes`) trug den Tag `!!bool`, ohne unzitiert `true` oder `false` zu sein (M-2). Der Code
prüfte, was der Vertrag sagte, aber nicht, was die Bibliothek vor ihm schon entschieden hatte —
dieselbe Klasse wie die Normalisierung der Wurzel in slice-242, eine Schicht tiefer. Geschärft in
`.claude/commands/slice.md`: zum Code, der einen Konfigurationswert auslegt, gehört der Decoder
(Null-Einträge, Aliase, erzwungene Tags).

**Geliefert:** Regeln `layer-unassigned` und `root-unmatched` nach
[AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016) und
[ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) — `internal/hexagon/core/coverage.go` (neu),
Schlüssel `coverage` und `strict` mit Zeilen der `roots` (`internal/adapter/driven/config/config.go`),
Hinweis abgeschaltet und Befunde angehängt (`internal/cli/cli.go`); Spezifikation 0.48.0,
Benutzerhandbuch 1.54, READMEs, CHANGELOG.

**Belege:** `make gates` grün. **Katalog der Mutationen** (je am genannten Test rot): C1 ohne
Schalter (`TestCoverageFindings`) · C2 Zeile 1 · C3 Menge aus `UncoveredFiles` (`TestCoverageFindings`,
`TestCoverage_BuildFile`) · C4 Hinweis entfällt (`TestCoverage_Issue14`) · C5 Build-Dateien gezählt ·
C6 Befunde angehängt (`TestCoverage_BuildFile`) · R1 ohne `strict` · R2 `path.Clean` · R3 `.` trifft
jede Datei · R4 Gleichheit mit dem Pfad · R5 Segmentgrenze · R6 nur dieselbe Sprache · R7
Entdoppelung · R9 Zeile des Eintrags · L1 `composition_root` deckt (`TestRootFindings`) · R8 eine
Zeile (`TestRootFindings_OrderAndEscape`) · R10 Befunde angehängt (`TestCoverage_StrictRoot`) · K1
`coverage` nur `fail` · K2 Tag `!!bool` · K3 Groß-/Kleinschreibung · K5 braucht `roots` · K6 Zeilen der
`roots` · K7 Eintrag wie geschrieben · N1 Null-Eintrag übergangen · N3 zitiert · N4 Schreibweise
(`TestCoverageAndStrict`). **Entfallene Bedingungen** (die Mutation überlebte, weil die Bedingung
nichts entschied — der Code ist vereinfacht): „`strict` braucht `mode: fixed-root`“ (`validateMode`
lehnt `roots` bei den anderen Modi vorher ab) und die eigene Alias-Auflösung vor `ShortTag` (er folgt
dem Alias selbst; der Testfall Alias auf Null bleibt). Zwei Proben kompilierten zuerst nicht und
wurden neu gefahren. Gegenprobe mit dem Image dieses Slice: d-migrate 0 Befunde mit beiden
Schaltern; open-iam 72 `root-unmatched` (28 `kotlin`, 44 `java`), 0 `layer-unassigned`; ohne
Schalter beide unverändert (der Reviewer bestätigte byte-gleich zum Image davor).

**Review:** [Report](../../../reviews/2026-12-02-slice-243-abdeckung-als-befund.md) — 0 HIGH,
3 MEDIUM, 5 LOW, 3 INFO; alle behoben (Null-Eintrag hält Werte und Zeilen parallel, `strict` prüft
Tag, Stil und Schreibweise, Testkommentare auf das Geprüfte eingegrenzt, Tests für
`composition_root`, `exclude`, Eintrag auf zwei Zeilen und Fehlerpfad der `roots`, Beispiel im
Handbuch, Spezifikation 0.48.0, Plan §3; I-2 als entfallene Bedingung oben).

**Was hat funktioniert:** der Mutations-Katalog vor dem Review — er fand eine Bedingung, die nichts
entschied, und der Review fand die beiden Formen, die keine Mutation treffen konnte, weil der Test
sie nicht kannte.

**Was ging anders als geplant:** die beiden MEDIUM aus der YAML-Schicht; ein Liefer-Punkt weniger als
geplant (Korrektur und Marker waren schon in slice-242 entfallen).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-243`). Auslöser: `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (2×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-243.md` in
`BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (2×).

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
