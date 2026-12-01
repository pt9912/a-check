# slice-244 — Ausnahmen als Vertrag: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** geplant — Zeile *Gradle-Konsument: Ideen (#13, #17, #18)* unter *Nächste Wellen* der
[Roadmap](../in-progress/roadmap.md); eine Welle-Datei entsteht erst bei der Eröffnung.

**Bezug:** GitHub-Issue #13; [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes), [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus) (Determinismus trotz Datum).

**Berührte Spec-Stellen:** [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag).

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für `exceptions:` — je Eintrag `id`, `rule`, `scope` (Glob, optional
`symbol`), `owner`, `reason`, `approved_by`, `expires`, optional `ref`; ein gedeckter Befund
bleibt sichtbar („gedeckt durch EX-1") und zählt nicht für den Exit-Code; abgelaufen und ohne
Treffer sind Befunde; unvollständig ist Exit 2; `exceptions_forbidden`; `--today YYYY-MM-DD`.

**Zu entscheiden (mit Begründung in der ADR):** Uhr ohne `--today` (Systemdatum in UTC) und wie
das mit [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus) verträglich ist (der Vertrag gilt „bei gleicher
Eingabe" — das Datum wird Eingabe); `exception-unused` als Befund immer oder per Schalter (das Issue
lässt beides offen); Abgrenzung zu `edges`/`markers.ignore_symbols`/`exclude`, die bleiben; wie
ein gedeckter Befund im Klartext und im Bericht aus slice-233 erscheint.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-245.
- **Ausnahmen für Hinweise** (Port-Scope, Abdeckung). *Bestand bleibt bewusst stehen*: die
  Port-Scope-Meldung hat ihre eigene Quittierung ([AC-FA-CONF-002](../../../../spec/lastenheft.md#ac-fa-conf-002)); Hinweise
  ändern keinen Exit-Code, eine Ausnahme hätte dort nichts zu decken.

## 2. Definition of Done

- [ ] Lastenheft: neue Anforderung „Ausnahmen" — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [ ] ADR „Ausnahmen als Vertrag" mit Index-Eintrag — gelesen gegen die heutige Befund-Zählung
      und Zusammenfassung in `cli.go`.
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
| ADR, Index | neu / update | Ausnahmen |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

## 4. Trigger

**Start** (`open` → `next`): die Ideen-Welle ist eröffnet und slice-233 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: `exceptions_forbidden` trägt eine eigene Entscheidung — dann
  ausgliedern.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Datum als Eingabe:** ohne `--today` hängt das Ergebnis vom Kalender ab; ein Gate kann über
  Nacht rot werden. Das ist die gewollte Wirkung (eine vergessene Ausnahme fällt auf) — die ADR
  benennt sie, und das Handbuch zeigt `--today` für reproduzierbare Läufe. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
