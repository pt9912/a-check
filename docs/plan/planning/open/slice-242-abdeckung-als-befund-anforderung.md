# slice-242 — Abdeckung als Befund: Anforderung und Folge-ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #14; [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze); [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) (Abdeckung advisory, kein Strenge-Schlüssel).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Abdeckungs-Hinweis), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für drei Opt-ins aus #14 und eine Korrektur: (a) `coverage: fail` —
eine Datei der `languages`-Globs außerhalb jeder Schicht (nicht `exclude`, nicht
`composition_root`) ist ein Befund `layer-unassigned`; (b) `resolution.<sprache>.strict: true`
— ein `roots`-Eintrag ohne Treffer ist ein Befund; (c) `modules: {marker: …}` — ein Verzeichnis
mit Markerdatei außerhalb jeder Schicht ist ein Befund `module-undeclared`. **Korrektur:** der
heutige Abdeckungs-Hinweis übersieht Dateien ohne Importe; das ist ein Fehler im Hinweis selbst
(er zählt laut [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) *gescannte* Dateien), und
seine Behebung ändert keinen Exit-Code.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ziel-seitige Abdeckung** ([slice-045](../open/slice-045-intern-extern-dateimenge.md)). *Bestand bleibt
  bewusst stehen*: Punkt 3 aus [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) gilt
  weiter.
- **Code.** *Schicht-Abgrenzung*: slice-243.

## 2. Definition of Done

- [ ] Lastenheft: Änderung an [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)
      bzw. neue Anforderung für die drei Opt-ins — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [ ] Folge-ADR mit `Supersedes` für Punkt 2 aus [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md)
      (Strenge-Schlüssel jetzt opt-in), Index-Eintrag — gelesen gegen den heutigen Hinweis-Code.
- [ ] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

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
  erscheint neu im Hinweis). Zulässig, weil Hinweis und Exit-Code getrennt sind; der
  CHANGELOG nennt sie als `Fixed`. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
