# Welle welle-21: Befund als Datensatz und maschinenlesbarer Bericht (#18, #17)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-21-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** pt9912 (Maintainer, Abnahme); Planner und Implementer: Claude.
**Datum:** 2026-12-31.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Ein Befund wird **auswertbar**, nicht nur lesbar. Zwei der drei Ideen aus GitHub-Issue #25:

| # | Issue | Was ein Konsument danach kann |
|---|---|---|
| 1 | #18 Regel-Kennung und Schichten je Befund | jeden Befund einer eigenen Architekturregel zuordnen, ohne Tabelle von Paket auf Schicht |
| 2 | #17 Bericht als JSON und JUnit XML | Befunde in der CI anzeigen, ohne den Klartext zu zerlegen |

**Leitplanke.** Ohne neue Konfiguration und ohne `--format` bleiben stdout, stderr und Exit-Code
byte-gleich zu `v0.27.0`.

**Register gesichtet (Eröffnung, 2026-12-31).** Berührte Sub-Areas: `SPEC`, `ADR`, `KERN`, `ADAPT`,
`CLI`, `USER`. Verkörperte Einträge, die am Handgriff greifen:
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (5×) — die Welle legt fast nur Ausgabe
fest; `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (3×) — #17 und #18 stammen von einem
Konsumenten; `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (3×) — `rule_ids` samt Decoder;
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×). Offen unter der Schwelle und berührt:
`BEO-SPEC/vertragstabelle-und-testtabelle-laufen-auseinander` (1×) — die Feld-Tabelle je Regel aus
slice-231 wird in slice-232 zur Testtabelle. Kein Eintrag erreicht durch die Eröffnung 3×.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- Maintainer-Wort, slice-231 umzusetzen (2026-12-31) — die zweite Hälfte des Triggers der Zeile
  *Gradle-Konsument: Ideen* unter *Nächste Wellen*.
- [welle-20](done/welle-20-results.md) liegt in `done/`: der Treffer von `construct-leak` steht in der Meldung.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

Das *Mehr* sind zwei Gegenproben über Felder und Formate zugleich; jeder Slice sieht nur seine Hälfte.

- Alle Slices aus §4 liegen in `done/`.
- `make ci` Exit 0 auf dem finalen Stand — Ausgabe in eine Datei, Exit-Code getrennt geprüft
  (Replay-Ersatz laut [MR-028](../../../harness/conventions.md#mr-028)).
- **Gegenprobe vorwärts:** die Beispielbäume aus #18 und #17 in **einem** Lauf je Format, mit
  `rule_ids` und einem Eintrags-`id` — dieselben Befunde, Kennungen und Schichten in Klartext, JSON
  und JUnit, am Befund gesehen, nicht am Exit-Code; dazu eine Nicht-Kotlin-Konfiguration.
- **Gegenprobe rückwärts:** jede lokal vorhandene, von `v0.27.0` ladbare Konsumenten-Konfiguration
  liefert ohne neue Schlüssel byte-gleiches stdout und stderr und denselben Exit-Code wie `v0.27.0`.
- Ergebnis-Notiz `done/welle-21-results.md` geschrieben.

**Kein Teil des Closure-Triggers:** Release und Schließen der Issues — Maintainer-Aktion nach außen
([`docs/user/releasing.md`](../../user/releasing.md)).

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-231](in-progress/slice-231-befund-datensatz-anforderung.md) | Befund als Datensatz: Anforderung und ADR | #18, #17 |
| [slice-232](open/slice-232-befund-felder-und-regel-ids.md) | Befund-Felder und Regel-IDs: Umsetzung | #18 |
| [slice-233](open/slice-233-bericht-json-junit.md) | Maschinenlesbarer Bericht | #17 |

**Reihenfolge:** wie gelistet; jeder Slice baut auf dem davor auf.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: keine Welle zwingend. Die Ausnahmen (#13, [slice-244](open/slice-244-ausnahmen-anforderung.md))
  können Befunde über Regel und Kennung ansprechen, sobald es sie gibt; der Abgleich gehört dorthin.
- Wird blockiert von: keiner Welle.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- **Ausnahmen (#13).** *Ein anderer Vorgang:* sie ändern, **ob** etwas ein Befund ist; diese Welle
  ändert nur, was er trägt. Die Zeile bleibt mit eigenem Trigger unter *Nächste Wellen*.
- **Weitere Formate** (SARIF, Checkstyle). *Ein anderer Vorgang:* kein Konsument hat danach gefragt.
- **Schalter hinter dem Pfad allgemein ablehnen** (`a-check /src --bogus` scannt heute und übergeht
  den Schalter still). *Bestand bleibt bewusst stehen:* das änderte den Exit-Code bestehender
  Aufrufe; die Welle regelt nur ihren eigenen Schalter.
- **Release und Schließen der Issues.** *Anderer Vorgang*, siehe §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-21-results.md` — Geschwister im Ruheort `done/`
Zähler: `../observations/` — das Beobachtungs-Register, eine Ebene über dem Ruheort
