# slice-239 — Zyklen zwischen Schichten als Regel (Opt-in)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #21; [AC-FA-RULE-005](../../../../spec/lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction) (Schicht-Richtung), [AC-FA-CLI-002](../../../../spec/lastenheft.md#ac-fa-cli-002--architektur-graph-ausgabe) (`--print-graph`).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-002](../../../../spec/spezifikation.md#spec-cli-002--graph-renderer-vertrag).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Mit `cycles: fail` ist ein Zyklus über die **tatsächlich beobachteten** Schicht-Kanten —
Import-Kanten **und** die Build-Kanten aus slice-247 — ein Befund `cycle`, auch wenn jede Kante erlaubt ist; die Meldung nennt den Zyklus
(`app → billing → app`) mit je einer Fundstelle. `--print-graph` weist eine zyklische
`edges`-Liste als Hinweis aus.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Zyklen innerhalb einer Schicht** (zwischen Paketen). *Ein anderer Vorgang*: das Issue fragt
  Schicht-Zyklen an; Paket-Zyklen sind eine andere Granularität.
- **Default an.** Welle §1, Leitplanke.

## 2. Definition of Done

- [x] Anforderung (neue Regel, drei Pfade plus Out-of-Scope, Versions-Bump) und ADR: Zyklus-
      Erkennung (stark zusammenhängende Komponenten), Meldungsform, Fundstellen-Wahl,
      Determinismus — gelesen gegen den heutigen Graph-Code (`internal/adapter/driven/graph/`).
- [x] Code: Schalter, Regel, `--print-graph`-Hinweis; Fixture aus #21 rot mit Zyklus-Zeile,
      azyklisch grün, ohne Schalter byte-gleich (Test, Mutationsprobe am Befund).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md`, ADR, Index | update / neu | Vertrag |
| `internal/hexagon/core/rules.go` | update | SCC über beobachtete Schicht-Kanten |
| `internal/adapter/driven/config/config.go` | update | Schalter |
| `internal/adapter/driven/graph/graph.go`, `internal/cli/cli.go` | update | Hinweis bei zyklischer `edges`-Liste |
| Tests, Doku | update | Fixture aus #21 |

## 4. Trigger

**Start** (`open` → `next`): slice-247 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Anforderung und Umsetzung passen nicht in eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Meldungsform ohne Ausgabecode festgelegt** (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  2×): die ADR liest die heutige Befund-Ausgabe, bevor sie die Zyklus-Zeile festlegt. —
  **Ausgang:** *entfallen*, gestrichen mit Begründung: die ADR hat die Meldungsform aus dem
  Befund- und Sortiercode abgeleitet (Kontext von [ADR-0048](../../adr/0048-zyklen-zwischen-schichten.md)),
  und der Review fand keinen Widerspruch zwischen Meldung und Code — nur eine Ordnungs-Aussage, die
  `SortFindings` ohnehin überschreibt (L-2, in der Spezifikation korrigiert).

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Eine neue Regel muss in **vier** Katalogen nachgezogen
werden — Regel-Tabelle in [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), Regel-Tabelle in Handbuch §3.4, der Glossar-Eintrag, der auf
sie zeigt, und die Regel-Liste beider READMEs mit ihrer Zahl. Ich hatte die Regel im neuen Absatz des
Handbuchs beschrieben, die Tabellen aber nicht ergänzt; der Review fand es als HIGH (H-1), weil der
Glossar-Eintrag die Tabelle ausdrücklich als vollständig ausweist. Verkörpert in
`.claude/commands/slice.md §Zum Abschluss` (Schritt 7). Ein Sensor ist möglich (Regelnamen aus dem
Code gegen die Tabellen), ist aber erst beim dritten Beleg fällig.

**Geliefert:** [AC-FA-RULE-013](../../../../spec/lastenheft.md#ac-fa-rule-013) (Lastenheft 0.33.0),
[ADR-0048](../../adr/0048-zyklen-zwischen-schichten.md), Spezifikation 0.43.0
([SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema),
[SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung),
[SPEC-CLI-002](../../../../spec/spezifikation.md#spec-cli-002--graph-renderer-vertrag)); die Regel
`cycle` über Quell- und Build-Kanten (`core/cycles.go`), der Schlüssel `cycles: fail`, der Hinweis von
`--print-graph` auf stderr; Handbuch 1.50, READMEs, CHANGELOG.

**Review:** [Report](../../../reviews/2026-12-01-slice-239-zyklen.md): 1 HIGH, 2 MEDIUM, 6 LOW, 4 INFO —
alle angenommen und behoben bis auf die INFO-Punkte. H-1 Regeltabellen (Lerneintrag oben); M-1 der
Gleichstand der Breitensuche war ungetestet (Mutation „unsortiert" überlebte, jetzt rot — sie hängt
ohne Sortierung an der Map-Reihenfolge und trifft darum nicht in jedem Lauf); M-2 die Übergabe der
Build-Kanten im Scan war ungetestet (jetzt ein CLI-Test, in dem eine Build-Kante den Zyklus schließt);
L-3 `cycles:` leer oder `null` schaltete still ab, jetzt Exit 2. I-1 (die Ausnahme schichtloser
Dateien ist durch Konstruktion nicht beobachtbar) bleibt als Aussage stehen.

**Was hat funktioniert:** ein Kern-Baustein (`canonicalCycles`) trägt Regel und Hinweis; die
Mutationen des Reviews zeigten genau die zwei Zusagen, die kein Test hielt.

**Was ging anders als geplant:** der Plan nannte `rules.go` und `graph.go`; umgesetzt ist die Regel in
einer eigenen Datei und der Hinweis in der Composition Root, weil der Graph-Renderer rein bleibt und
nur stdout kennt (I-3 im Review).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md §Zum Abschluss`.
Auslöser: `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (slice-223, slice-239 — 2×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-239.md` in
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach/` ergänzt — Zähler steht damit bei 2×, verkörpert.

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (1, 2, 3 ✓), `KERN`
(1, 2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) berührt; §6 führt die
Gegenmaßnahme. `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×): READMEs nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
