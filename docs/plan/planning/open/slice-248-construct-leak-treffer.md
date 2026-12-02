# slice-248 — `construct-leak` nennt den getroffenen Text

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-20 — [Welle-Plan](../welle-20-gradle-konsument-nice-to-have.md).

**Bezug:** GitHub-Issue #22; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Meldung `construct-leak`), [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Konstrukt-Treffer).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-02: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `construct-leak` aus einem Eintrag mit `match: regex` nennt neben dem Muster den
getroffenen Text — am Beispiel aus #22 `java.sql.ResultSet` für das Muster `java\.sql\.[A-Za-z]+`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Befund-Felder, Regel-Kennungen, maschinenlesbarer Bericht** (#18, #17). *Ein Folge-Slice
  übernimmt es:* slice-231 und slice-232/slice-233 in der Ideen-Welle; dort bekommt der Treffer ein
  eigenes Feld im Bericht. Hier wird nur die Meldung erweitert.
- **`match: substring`.** *Bestand bleibt bewusst stehen*: der Treffer gliche dem Muster, die
  Meldung bliebe nur länger.

## 2. Definition of Done

- [ ] Anforderung: Änderung an [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)
      (Treffer in der Meldung, welcher Treffer bei mehreren auf einer Zeile, drei Pfade, Versions-Bump)
      — gelesen gegen `constructHits` und `constructFindings`, nicht nur gegen das Issue.
- [ ] Code: die Extraktion liefert bei Regex-Einträgen den ersten Treffer der vorbereiteten Zeile,
      die Meldung hängt ihn an; Substring-Einträge byte-gleich (Test, Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch, CHANGELOG `[Unreleased]` (`Changed`: der Wortlaut ändert
      sich für jeden Konsumenten mit Regex-`constructs`).
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | AC-Änderung |
| `internal/hexagon/core/model.go`, `rules.go` | update | `ConstructHit` trägt den Treffer, Meldung |
| `internal/adapter/driven/extract/extract.go` | update | Treffer aus der Regex |
| Tests, Doku | update | Fixture aus #22 |

## 4. Trigger

**Start** (`open` → `next`): die Welle *Nice to have* ist eröffnet.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Änderung braucht eine ADR (etwa weil der Treffer eine eigene
  Ausgabe-Form braucht) — dann Anforderung und Umsetzung trennen.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Wortlaut-Änderung ohne Opt-in:** jeder Konsument mit Regex-`constructs` sieht eine längere
  Meldung; Befund, Zeile und Exit-Code bleiben gleich. Benannt im CHANGELOG. — **Ausgang:** wird bei
  Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-20.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `KERN` (1, 2, 3 ✓), `ADAPT`
(2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-02): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(4×, verkörpert) trifft diesen Slice — er ändert eine Meldung; die Anforderung wird gegen den Code
geschrieben, der sie erzeugt (`constructFindings`, und seit `strings: ignore` auch `constructHits` in
`strings_mask.go`: bei einem Eintrag mit `strings: ignore` stammt der Treffer aus der ausgeblendeten Zeile).
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (4×, verkörpert) trifft ebenso: eine Mutation je
Bedingung, auch an der Ausgabe. Keine weiteren Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
