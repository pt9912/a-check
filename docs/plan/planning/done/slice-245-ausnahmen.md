# slice-245 — Ausnahmen: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** [welle-22-ausnahmen](../welle-22-ausnahmen.md)

**Bezug:** GitHub-Issue #13; [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004), [ADR-0056](../../adr/0056-befristete-ausnahmen.md).

**Berührte Spec-Stellen:** [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Das Beispiel aus #13 (`{id: EX-1, rule: app-impurity, scope: "app/**", expires: 2027-01-31}`),
ergänzt um die übrigen Pflichtfelder nach [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004), lädt; der Befund erscheint als „gedeckt durch EX-1" und zählt nicht für den Exit-Code; mit
`--today 2027-02-01` ist EX-1 ein Befund `exception-expired`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Ein anderer Slice liefert ihn:* slice-244.
- **`exceptions_forbidden`.** *Ein anderer Vorgang:* Out-of-Scope der [Welle](../welle-22-ausnahmen.md).

## 2. Definition of Done

- [x] Config und Flag: `exceptions`, `--today` dekodiert, Pflichtfelder
      fail-closed (Test je Fehlerfall).
- [x] Kern und Ausgabe: Deckung, Ablauf, ungenutzte Ausnahme; gedeckte
      Befunde in Klartext und Bericht; ohne `exceptions` byte-gleich (Test, Mutationsprobe am
      Befund).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`. Das Handbuch zeigt die enge Ausnahme (eine Datei, ein
      `symbol` oder `pattern`) zuerst und nennt, wo eine Ausnahme mehr deckt als einen Verstoß (Risiko aus slice-244).
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/config/config.go` | update | Schema |
| `internal/hexagon/core/` | update | Deckung nach der Regel-Auswertung |
| `internal/cli/cli.go`, `internal/adapter/driven/report/` | update | `--today`, Ausgabe |
| Tests, Doku | update | Fixture aus #13 |

## 4. Trigger

**Start** (`open` → `next`): slice-244 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Config, Kern und Ausgabe sprengen eine Review-Sitzung — dann
  Deckung zuerst, Ablauf danach.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Uhr im Kern:** der Kern ist rein; das Datum kommt als Wert über die CLI herein, nie über
  einen Zeit-Aufruf im Kern (`arch-check` und Test). — **Ausgang:** *entfallen*, gestrichen mit Begründung: `TestCoreReadsNoClock`
  und `make arch-check` halten den Kern frei; die CLI liest die Uhr nur mit `exceptions` und ohne `--today` (`TestToday_Clock`).

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Soll eine Fixture etwas verändern, belegt der Test zuerst die Veränderung am Befundtext; gilt
eine Zusage für eine Tabelle von Regeln, bekommt jede Regel einen Fall, in dem sie wirkt. Anlass: Der Test „ein gewachsener Zyklus
bleibt gedeckt“ war grün, obwohl der Zyklus gar nicht wuchs (Review F-6).

**Geliefert:** `exceptions` und `--today` nach [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004) und
[ADR-0056](../../adr/0056-befristete-ausnahmen.md). Treffen, Decken und die zwei neuen Regeln stehen in
`internal/hexagon/core/exceptions.go`, Decoder und Ausgabe in den Adaptern. Handbuch 1.61, Spezifikation 0.54.1, beide READMEs,
CHANGELOG, `make image-test` Schritt (6).

**Belege:**

- `make gates` und `make image-test` grün auf dem Stand der Korrekturen, `make gates` und `make verify` auf dem der Closure.
- Ohne `exceptions` byte-gleich zum Image `v0.28.0` (Ausgabe und Exit-Code, drei Formen, mit und ohne `--today`) an 35 lokalen
  Konfigurationen; 20 davon laden, 15 enden in beiden Ständen mit Exit 2 und belegen nur die gleiche Fehlermeldung. Gemessen vor den
  Review-Korrekturen; sie ändern am Produktcode nur einen Kommentar.
- Der Kotlin-Baum aus #13 und ein TypeScript-Baum, je gültig, abgelaufen und ungenutzt, zeigen in Klartext, JSON und JUnit denselben Stand.
- Nicht belegt: wie ein CI-Werkzeug `skipped` anzeigt; das Verhalten auf arm64.

**Mutationen, je mit rotem Test** (je einer der roten Tests):

| Mutation | roter Test |
|---|---|
| `abgelaufen-deckt`, `letzter-deckt`, `nur-deckender-trifft`, `scope-egal`, `zeile-fest` | `TestExceptions_Entries` |
| `alias-erlaubt`, `doppelte-id-erlaubt`, `doppelter-schluessel`, `expires-typ-egal`, `expires-ungeprueft`, `leere-liste-erlaubt`, `leerraum-ascii`, `leerraum-erlaubt`, `pattern-leer-erlaubt`, `pflicht-approved_by`, `pflicht-expires`, `pflicht-id`, `pflicht-owner`, `pflicht-reason`, `pflicht-rule`, `pflicht-scope`, `scope-absolut-erlaubt`, `scope-eltern-erlaubt`, `scope-leer-erlaubt`, `scope-unnormalisiert`, `unbekannt-erlaubt`, `zahl-erlaubt` | `TestExceptions_Exit2` |
| `einzeilig-approved`, `einzeilig-owner`, `einzeilig-reason`, `einzeilig-ref`, `ungenutzt-vor-abgelaufen`, `unused-ohne-symbol`, `unused-symbol-mehrzeilig` | `TestExceptions_ForeignText` |
| `json-covered-alle`, `json-covered-null`, `json-exit`, `json-findings-alle`, `json-rules`, `json-total`, `symbol-egal` | `TestExceptions_JSON` |
| `deckung-nur-build`, `json-covered-umgekehrt`, `json-entry-pattern-leer`, `nie-gedeckt-construct-leak` | `TestExceptions_JSONPattern` |
| `junit-block-vor-hinweisen`, `junit-failures`, `junit-offene-zuerst`, `junit-skipped-als-failure`, `junit-skipped-fehlt`, `junit-skipped-nur-bei-deckung` | `TestExceptions_JUnit` |
| `nie-gedeckt-cycle`, `nie-gedeckt-shape-differs`, `nie-gedeckt-wrong-direction`, `zusatz-ohne-datum`, `zyklus-ohne-gruppe` | `TestExceptions_Limits` |
| `build-ohne-deckung-vorher`, `entdoppelung-ohne-deckung`, `gedeckt-vor-offen`, `gesamt-zaehlt-gedeckte`, `nie-gedeckt-tech-leak`, `ordnung-ohne-deckung` | `TestExceptions_OneLineTwoViolations` |
| `deckung-nur-vor-abdeckung`, `nie-gedeckt-core-impurity`, `nie-gedeckt-forbidden-construct`, `nie-gedeckt-implements`, `nie-gedeckt-import-unlisted`, `nie-gedeckt-lateral-adapter`, `nie-gedeckt-lateral-slice`, `nie-gedeckt-layer-unassigned`, `nie-gedeckt-port-direction-mismatch`, `nie-gedeckt-port-impurity`, `nie-gedeckt-port-locality`, `nie-gedeckt-shape-unlisted`, `pattern-egal`, `pattern-teilstring` | `TestExceptions_OtherRules` |
| `expires-nur-str` | `TestExceptions_RuleFields` |
| `expires-nur-timestamp`, `kennung-vor-ausnahmebefund`, `punkt-slash-bleibt`, `regel-egal`, `regelnamen-fehlen-in-rule-ids`, `symbol-teilstring`, `zaehlzeile-zaehlt-gedeckte` | `TestExceptions_Text` |
| `ablauf-am-letzten-tag`, `rule-ids-loesen-anhaengsel`, `unused-ohne-pattern`, `unused-pattern-mehrzeilig`, `unused-scope-mehrzeilig` | `TestExceptions_UnusedOneLine` |
| `junit-skipped-immer` | `TestFrozen_V0280` |
| `ausnahmezeile-nur-bei-deckung`, `exit-zaehlt-gedeckte`, `nie-gedeckt-app-impurity`, `uhr-immer`, `uhr-lokal` | `TestToday_Clock` |
| `print-graph-false-gibt-graph`, `today-ein-strich`, `today-leer-erlaubt`, `today-neben-print`, `today-nur-zweites-argument`, `today-ohne-gleich`, `today-ungeprueft` | `TestToday_UsageErrors` |

**Review:** [Report](../../../reviews/2026-12-31-slice-245-ausnahmen-umsetzung.md) — 1 HIGH, 5 MEDIUM, 2 LOW, 1 INFO; am Produktcode kein
falsches Ergebnis. F-1 bis F-8 sind eingearbeitet. F-9 bleibt: `scope: "././app/**"` trifft nie und fällt als `exception-unused` rot auf.
Die Nachprüfung gab unter Auflage frei (1 MEDIUM, 3 LOW). N-1 bis N-4 sind eingearbeitet und liefen nicht durch eine weitere Runde; für
N-2 belegt je Regel eine Mutation (`nie-gedeckt-…`), dass alle 17 ausnehmbaren Regeln einen wirkenden Fall haben.

**Was hat funktioniert:** die Beispieltabelle der ADR als Testtabelle; der Code brauchte nach dem Review keine Änderung.

**Was ging anders als geplant:**

- [ADR-0056](../../adr/0056-befristete-ausnahmen.md) nennt drei Auswertungen, deren Entdoppelung hinter die Deckung wandert; geändert ist nur die der Build-Dateien. An
  `shapes` haben gleiche Zeilen immer dieselbe Deckung, `root-unmatched` ist nicht ausnehmbar; ein Kommentar an `exceptionFields` hält die Bedingung fest.
- Der Umsetzungs-Commit war an `make doc-structure` rot (zu lange Tabellenzelle), weil er abgeschickt wurde, bevor das Ergebnis gelesen
  war. Der Korrektur-Commit behebt es; gepusht war der rote Stand nicht.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-245`).
Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` und `BEO-GATE/testbeschreibung-weiter-als-assertion`.

**Beobachtungs-Register (`../observations/`):** `evidence/slice-245.md` in `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (10×,
*verkörpert*) und `BEO-GATE/testbeschreibung-weiter-als-assertion` (8×, *verkörpert*).

**Folge-Slices:** keine.

**Risiken aus §6:** eines *entfallen* mit Begründung.

**Drei Paarungen:** trägt die Closure der welle-22.

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`CLI` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, neu gesichtet): `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` und
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` sind verkörpert, ihr Handgriff steht in `.claude/commands/slice.md`;
`BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander` (1×, offen) trat nicht auf.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
