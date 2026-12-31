# slice-244 — Ausnahmen als Vertrag: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** [welle-22-ausnahmen](../welle-22-ausnahmen.md)

**Bezug:** GitHub-Issue #13; [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004) (neu), [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes), [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus) (Determinismus trotz Datum).

**Berührte Spec-Stellen:** [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag).

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für `exceptions:` — je Eintrag `id`, `rule`, `scope` (Glob), `owner`,
`reason`, `approved_by`, `expires` als Pflicht, `symbol`, `pattern` und `ref` optional (`pattern` ergänzt am 2026-12-31, Review F-4); ein gedeckter Befund
bleibt sichtbar („gedeckt durch EX-1") und zählt nicht für den Exit-Code; abgelaufen und ohne
Treffer sind Befunde; unvollständig ist Exit 2; `--today YYYY-MM-DD`.

**Zu entscheiden (mit Begründung in der ADR):** Uhr ohne `--today` (Systemdatum in UTC) und wie
das mit [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus) verträglich ist (der Vertrag gilt „bei gleicher
Eingabe" — das Datum wird Eingabe); `exception-unused` als Befund immer oder per Schalter (das Issue
lässt beides offen); Abgrenzung zu `allow`/`edges`/`markers.ignore_symbols`/`exclude`, die bleiben; wie
ein gedeckter Befund im Klartext, in JSON und in JUnit erscheint.

**Abgleich mit dem Konsumenten:** #13 stammt von einem Konsumenten, der für ein anderes Prüfwerkzeug schon einen
Ausnahmevertrag führt. Er verlangt Kennung, Regel, Geltungsbereich, Owner, Begründung, Genehmigung, Ablauf und die Kennung
der auflösenden Arbeit; eine abgelaufene, unvollständige oder scope-fremde Ausnahme **blockiert** dort.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-245.
- **`exceptions_forbidden`** (verbotene Kombinationen). *Ein anderer Vorgang* — aus dem Ziel genommen am 2026-12-31, die in
  §4 vorab benannte Rückführung: der Block stünde in derselben Datei wie die Ausnahmen, und welche Sperre trägt, braucht
  einen echten Fall. Er steht im Out-of-Scope der [Welle](../welle-22-ausnahmen.md).
- **Ausnahmen für Hinweise** (Port-Scope, Abdeckung). *Bestand bleibt bewusst stehen*: die
  Port-Scope-Meldung hat ihre eigene Quittierung ([AC-FA-CONF-002](../../../../spec/lastenheft.md#ac-fa-conf-002)); Hinweise
  ändern keinen Exit-Code, eine Ausnahme hätte dort nichts zu decken.

## 2. Definition of Done

- [x] Lastenheft: neue Anforderung „Ausnahmen" — drei Pfade plus Out-of-Scope, Versions-Bump,
      Historie.
- [x] ADR „Ausnahmen als Vertrag" mit Index-Eintrag — gelesen gegen die heutige Befund-Zählung
      und Zusammenfassung in `cli.go`.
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
| ADR, Index | neu / update | Ausnahmen |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

## 4. Trigger

**Start** (`open` → `next`): [welle-22](../welle-22-ausnahmen.md) ist eröffnet und slice-233 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: der Vertrag braucht für `rule`, `scope` und `symbol` eine zweite Adressierung über
  Kennungen — dann ist die Zuordnung ein eigener Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Zu weiter Geltungsbereich:** `scope: "app/**"` deckt auch jeden **neuen** Verstoß derselben Regel darunter; das Gate
  bleibt grün. — **Ausgang:** *eingetreten*, Folge-Slice slice-245: a-check verhindert es nicht, die ADR nennt die Grenze;
  das Handbuch zeigt dort die enge Form zuerst.
- **Datum als Eingabe:** ohne `--today` hängt das Ergebnis vom Kalender ab; ein Gate kann über
  Nacht rot werden. Das ist die gewollte Wirkung (eine vergessene Ausnahme fällt auf) — die ADR
  benennt sie, und das Handbuch zeigt `--today` für reproduzierbare Läufe. — **Ausgang:** *entfallen*, gestrichen mit Begründung: der Stichtag ist im Vertrag Eingabe und steht in
  jedem Bericht; ohne `exceptions` hängt nichts vom Datum ab.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Wählt ein Vertrag unter Elementen der Ausgabe aus, nennt die ADR jede Stelle, an der der
Code vorher zusammenfasst, mit je einer Beispielzeile. Anlass: Die Entdoppelung hätte einen nicht genehmigten Verstoß hinter dem
gedeckten derselben Zeile verschwinden lassen, Exit 0 (Review F-1).

**Geliefert:** neue Anforderung [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004) (Lastenheft 0.42.0),
[ADR-0056](../../adr/0056-befristete-ausnahmen.md) mit 44 Beispielzeilen, Spezifikation 0.54.0, Architektur 0.8.0, CHANGELOG. Kein Code.

**Belege:**

- `make gates` und `make verify` grün auf dem Stand der Closure.
- Heutiges Verhalten am Image `v0.28.0` gemessen; das Verhalten **mit** Ausnahme ist aus dem Vertrag abgeleitet, weil es noch
  keine Umsetzung gibt.

**Review:** [Report](../../../reviews/2026-12-31-slice-244-ausnahmen-anforderung.md) — 2 HIGH, 5 MEDIUM, 5 LOW, 1 INFO, alle eingearbeitet;
die Nachprüfung gab mit 2 MEDIUM, 4 LOW, 1 INFO unter Auflage frei. N-1 bis N-7 sind eingearbeitet und liefen nicht durch eine
weitere Runde. N-1 ist dabei mehr als Text: Bei gleicher Zeile steht der offene Befund vor dem gedeckten
([SPEC-DET-001](../../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag)).

**Was hat funktioniert:** die Beispieltabelle; der Review fand an ihr, welche Lesart keine Zeile trennt.

**Was ging anders als geplant:** `pattern` kam als optionales Feld hinzu, weil `construct-leak` sonst nicht eingrenzbar ist.
Befunde an der Konfiguration (`shape-unused`, `root-unmatched`) sind nicht ausnehmbar.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
(`seit slice-244`). Auslöser: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (7×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-244.md` in
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (7×, *verkörpert*).

**Folge-Slices:** slice-245 (Umsetzung).

**Risiken aus §6:** eines *eingetreten* mit slice-245, eines *entfallen* mit Begründung.

**Drei Paarungen:** trägt die Closure der welle-22.

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, gegen den gemergten Stand neu gesichtet): die berührten Einträge
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`, `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` und
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` sind verkörpert; ihr Handgriff steht in `.claude/commands/slice.md` und gilt
hier: Ausgabe aus dem erzeugenden Code, Datum am Decoder gemessen, Beispieltabelle mit Formen über #13 hinaus.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
