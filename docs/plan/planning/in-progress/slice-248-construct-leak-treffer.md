# slice-248 — `construct-leak` nennt den getroffenen Text

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-20 — [Welle-Plan](../welle-20-gradle-konsument-nice-to-have.md).

**Bezug:** GitHub-Issue #22; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Meldung `construct-leak`), [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Konstrukt-Treffer).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-02: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `construct-leak` aus einem Eintrag mit `match: regex` nennt neben dem Muster den
getroffenen Text — am Beispiel aus #22 `java.sql.ResultSet` für das Muster `java\.sql\.[A-Za-z]+`.

**Mitgenommen** (Frage des Maintainers „Ist das Handbuch aktuell“, 2026-12-02): §2 des Benutzerhandbuchs
verweist auf die drei Hinweise, die bisher nur bei ihrem Schlüssel in §4 standen — das Handbuch wird in
diesem Slice ohnehin angefasst.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Befund-Felder, Regel-Kennungen, maschinenlesbarer Bericht** (#18, #17). *Ein Folge-Slice
  übernimmt es:* slice-231 und slice-232/slice-233 in der Ideen-Welle; dort bekommt der Treffer ein
  eigenes Feld im Bericht. Hier wird nur die Meldung erweitert.
- **`match: substring`.** *Bestand bleibt bewusst stehen*: der Treffer gliche dem Muster, die
  Meldung bliebe nur länger.

## 2. Definition of Done

- [x] Anforderung: Änderung an [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)
      (Treffer in der Meldung, welcher Treffer bei mehreren auf einer Zeile, drei Pfade, Versions-Bump)
      — gelesen gegen `constructHits` und `constructFindings`, nicht nur gegen das Issue.
- [x] Code: die Extraktion liefert bei Regex-Einträgen den ersten Treffer der vorbereiteten Zeile,
      die Meldung hängt ihn an; Substring-Einträge byte-gleich (Test, Mutationsprobe am Befund).
- [x] Spezifikation, Benutzerhandbuch, CHANGELOG `[Unreleased]` (`Changed`: der Wortlaut ändert
      sich für jeden Konsumenten mit Regex-`constructs`).
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | AC-Änderung |
| `internal/hexagon/core/model.go`, `rules.go` | update | `ConstructHit` trägt den Treffer, Meldung |
| `internal/adapter/driven/extract/strings_mask.go` | update | Treffer aus der Regex (`constructHits`) |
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
  Meldung; Befund, Zeile und Exit-Code bleiben gleich. Benannt im CHANGELOG. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: der Wortlaut ändert sich — das ist die gewollte Wirkung des Slice, kein Risiko, das übrig bliebe —,
  der CHANGELOG nennt ihn unter `Changed`, und die Gegenprobe zeigt an Kopien von open-iam (5 Befunde) und
  ci-runners (2 Befunde) mit eingefügten Verstößen nur das Suffix `, Treffer: …`; Befund, Zeile und Exit-Code
  bleiben (Review). Dritter Beleg für `BEO-PLAN/risiko-ausgang-fuer-gewollte-wirkung`.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel** (zwei). Erstens schrieb die Spezifikation „bei `composition_root:
forbid` mit dem Zusatz“, der Code setzt den Zusatz aber nur, wenn die **Datei** unter `composition_root` liegt
(Review F-1) — aus dem Gedächtnis verkürzt, obwohl der Code gelesen war. Geschärft in
`.claude/commands/slice.md`: eine Bedingung der Ausgabe steht mit der Größe in der Spezifikation, an der der Code
sie entscheidet (Datei oder Eintrag), wörtlich übernommen. Zweitens war der Mutations-Katalog aus dem Diff des
Codes abgeleitet; fünf Bedingungen aus den Sätzen des Vertrags blieben ohne rote Mutation (F-2). Geschärft: der
Katalog wird aus den Sätzen des Vertrags abgeleitet. Beide Einträge stehen jetzt bei 5×; die Prosa-Regel gilt
als ausgeschöpft, die festen Reviewer-Klassen (*Spec-Slice ohne Gegenprobe*, *Bedingung ohne Mutation*) fingen
beides — **kein Sensor möglich**, Begründung in den `state.md`-Dateien der Einträge.

**Geliefert:** `construct-leak` nennt bei `match: regex` den ersten Treffer der abgeglichenen Zeile
([AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
Lastenheft 0.38.0, Spezifikation 0.50.0): `Construct.Find` und `compileRegexp` (`rules.go`), `ConstructHit.Text`
(`model.go`), `constructHits` (`strings_mask.go`); Benutzerhandbuch 1.56 (§2 mit Verweis auf die drei Hinweise, §3.4,
§4), CHANGELOG `Changed`.

**Belege:** `make gates` grün. **Katalog der Mutationen** (je am genannten Test rot, abgeleitet aus den Sätzen des
Vertrags): A letzter statt erster Treffer · L1 `Longest` statt leftmost-first · B leerer Treffer · C Substring trifft
immer · D Substring nennt das Muster · L4 Rune- statt Byte-Index (`TestConstructFind`) · E Zusatz auch ohne Text · F
Reihenfolge des Zusatzes · G Zeile bringen · H Trenner · L2 Zusatz am Eintrag statt an der Datei
(`TestConstructFindings_Text`) · I Text weiterreichen · L3 Text des ersten Eintrags für alle · L5 Text aus der
Rohzeile (`TestConstructHits_Text`) · J Regex speichern · K `tech`-Matcher (`TestConstructText_Issue22` und die
bestehenden `tech`-Tests). Gegenprobe: zwölf lokale Konfigurationen byte-gleich zu `v0.25.0`; **schwach**, weil
kein Konsument heute einen `construct-leak`-Befund hat — die Wirkung des Wortlauts zeigen nur die Kopien mit
eingefügten Verstößen (open-iam, ci-runners).

**Review:** [Report](../../../reviews/2026-12-02-slice-248-construct-leak-treffer.md) — 0 HIGH, 2 MEDIUM, 4 LOW,
2 INFO. F-1, F-2, F-3, F-4, F-6 behoben; F-5 (`Matches` hat keinen Produktions-Aufrufer mehr) bleibt bewusst:
Config- und Kern-Tests prüfen Muster darüber, und `Matches` ist `Find` ohne Text; F-7 (`oneLine` escaped Tab, ESC
und ungültiges UTF-8 nicht) geht als Punkt 5 in den Entscheidungen von slice-231; F-8 (bei literalem Regex
wiederholt der Treffer das Muster) ohne Aktion.

**Was hat funktioniert:** die Gegenprobe mit eingefügten Verstößen an Kopien — sie zeigte den Wortlaut dort, wo
die Originale keinen Befund haben.

**Was ging anders als geplant:** ein kombinierter Slice (Vertrag, Code, Doku) statt eines Paares — der Vertrag war
klein, der Review fand ihn aber ungenau; und das Handbuch war nach der Frage des Maintainers in §2 unvollständig.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
(`seit slice-248`). Auslöser: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (5×) und
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (5×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-248.md` in beiden genannten Einträgen (je 5×,
Stand verkörpert) und in `BEO-PLAN/risiko-ausgang-fuer-gewollte-wirkung` (3×, Stand offen — der Ausgang wird im
Lese-Schritt der Closure von welle-20 zugewiesen).

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen*, gestrichen mit Begründung — eine gewollte
Wirkung, im CHANGELOG benannt und an Kopien belegt. Der Sensor `make verify-risiko-ausgaenge` wies die erste
Fassung („eingetreten, im Slice aufgelöst“) ab: die Dreier-Menge kennt sie nicht.

**Drei Paarungen:** trägt die Closure der welle-20 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).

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
