# slice-242 — Abdeckung als Befund: Anforderung und Folge-ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #14; [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze); [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) (Abdeckung advisory, kein Strenge-Schlüssel).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Abdeckungs-Hinweis), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für die Opt-ins aus #14: (a) `coverage: fail` — eine Datei der
`languages`-Globs oder eine gelesene Build-Datei außerhalb jeder Schicht (nicht `exclude`, nicht
`composition_root`) ist ein Befund `layer-unassigned`; (b) `resolution.<sprache>.strict: true` — ein
`roots`-Eintrag ohne gescannte Datei darunter ist ein Befund `root-unmatched`. Neue Anforderung
[AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016), Folge-ADR
[ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md).

**Plan-Änderung vor dem Code** (2026-12-02, gemessen, nicht angenommen):

- **Die „Korrektur“ entfällt.** Das Issue meldet, eine schichtlose Datei ohne Importe fehle im
  Hinweis. Nachgestellt mit dem Beispiel aus dem Issue (`tools/gen/…/Gen.kt`, `object Gen`, ohne
  Importe) nennen v0.24.0 (der Digest aus dem Issue) und `main` die Datei im Hinweis, Exit 0 —
  `Extract` behält jede Datei der `languages`-Globs. Es gibt nichts zu korrigieren; der Melder wird
  bei der Issue-Antwort nach seiner Konfiguration gefragt.
- **(c) Modul-Marker entfällt** als eigener Schlüssel: `build_edges` liest jede Build-Datei seiner
  `files`-Globs, auch ohne Kanten, und eine in keiner Schicht zählt zur Abdeckung — mit
  `coverage: fail` ist sie ein Befund. Begründung und Re-Evaluierungs-Trigger in
  [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) Punkt 3. Die Rückführung aus §4 greift
  damit nicht.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ziel-seitige Abdeckung** ([slice-045](../open/slice-045-intern-extern-dateimenge.md)). *Bestand bleibt
  bewusst stehen*: Punkt 3 aus [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) gilt
  weiter.
- **Code.** *Schicht-Abgrenzung*: slice-243.

## 2. Definition of Done

- [x] Lastenheft: Änderung an [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)
      bzw. neue Anforderung für die beiden Opt-ins — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [x] Folge-ADR mit `Supersedes` für Punkt 2 aus [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md)
      (Strenge-Schlüssel jetzt opt-in), Index-Eintrag — gelesen gegen den heutigen Hinweis-Code.
- [x] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | Opt-ins |
| ADR, Index | neu / update | Folge-ADR |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

## 4. Trigger

**Start** (`open` → `next`): slice-238 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Modul-Marker (c) tragen eine eigene Entscheidung — dann als
  eigenes Paar Anforderung/Umsetzung ausgliedern.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Die Korrektur am Hinweis ändert stderr für Bestands-Konsumenten** (eine importlose Datei
  erscheint neu im Hinweis). — **Ausgang:** *entfallen*, gestrichen mit Begründung: die Korrektur
  entfällt, die Lücke ist mit v0.24.0 und `main` nicht nachstellbar (§1; Review F-12, neun Varianten).
- **Der Melder vermisst den Marker-Schlüssel** (er hat ihn gewünscht). — **Ausgang:** *entfallen*,
  gestrichen mit Begründung: `build_edges` mit `coverage: fail` liefert dieselbe Aussage für
  Gradle-Kotlin, und die Bedingung, unter der der Schlüssel doch kommt, steht als
  Re-Evaluierungs-Trigger in [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md).

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel** (zwei). Erstens: Die Plan-Änderung stand in §1, aber die
DoD desselben Slice und der Umsetzungs-Slice slice-243 trugen weiter die alte Zusage (Review F-6,
F-10) — zum dritten Mal dieselbe Klasse. Geschärft in [`docs/plan/planning/README.md`](../README.md)
§Beim Kopieren der Slice-Ziel-Form: eine Plan-Änderung zieht jede Stelle nach, die die alte Zusage
trägt, auch andere Slices und den Welle-Plan, gefunden per `grep`. Zweitens: Der Vertrag für
`root-unmatched` las den `roots`-Eintrag anders als die Auflösung (`path.Clean`), und seine Begründung
galt nur bei mehreren Wurzeln (F-1, F-2). Geschärft in `.claude/commands/slice.md`: die Bedeutung eines
bestehenden Konfigurationswerts kommt aus dem Code, der ihn heute auslegt.

**Geliefert:** [AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016) (Lastenheft 0.36.0;
[AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) verweist
auf beide Schlüssel), [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) (Accepted mit diesem
Commit, löst Punkt 2 von [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) ab), Spezifikation
0.47.0, CHANGELOG `[Unreleased]`; slice-243 und der Welle-Plan auf den neuen Umfang nachgezogen.

**Belege:** `make gates` grün. Nachstellung des Issue-Baums mit dem Image aus #14 (v0.24.0) und
`a-check:dev`: `Gen.kt` ohne Importe steht im Hinweis, Exit 0 — der Reviewer bestätigte das mit neun
weiteren Varianten. Gegenprobe der Schalter: `coverage: fail` an d-migrate und open-iam grün (beide
vollständig gedeckt); `strict: true` an d-migrate 0 von 29 Wurzeln ohne Datei, an open-iam 72 von 88
(vorab eingetragene Wurzeln; Maintainer-Wort 2026-12-02: „wenn strict verlangt wurde machen wir das
auch“ — als Konsequenz in [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) benannt). Die
open-iam-Konfiguration schließt `tools/**` aus; das erklärt den fehlenden Hinweis im Issue.

**Review:** [Report](../../../reviews/2026-12-02-slice-242-abdeckung-als-befund-anforderung.md) —
3 HIGH, 3 MEDIUM, 5 LOW, alle behoben (Normalisierung und einzige Wurzel, Begründung auf mehrere
Wurzeln eingegrenzt, Handbuch-Zusage als Pflicht der Umsetzung, Wahrheitswert geschlossen, Kosten von
`build_edges`, Plan-Änderung nachgezogen, `strict` in den Schlüssel-Listen, Zitat-Ort, Meldung wie
geschrieben und Entdoppelung, Historie-Reihenfolge); F-14 (Zeile der Wurzel fehlt im Decoding) ist
Risiko von slice-243.

**Was hat funktioniert:** die Nachstellung vor dem Schreiben — sie strich einen Liefer-Punkt, bevor
Code entstand.

**Was ging anders als geplant:** zwei der vier Gegenstände aus #14 entfielen; `strict` färbt den
Konsumenten, der es verlangt hat, rot, solange er Wurzeln vorab einträgt.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in [`docs/plan/planning/README.md`](../README.md)
§Beim Kopieren der Slice-Ziel-Form (`seit slice-242`), Auslöser
`BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen` (3×); geschärfte Regel — liegt in
`.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-242`), Auslöser
`BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (1×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-242.md` in
`BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen` (3×, Stand verkörpert); neu
`BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (1×, verkörpert).

**Folge-Slices:** keine — slice-243 war schon geplant.

**Risiken aus §6:** beide tragen den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
