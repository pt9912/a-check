# Welle welle-22: Befristete Ausnahmen als Vertrag (#13)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-22-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** pt9912 (Maintainer, Abnahme); Planner und Implementer: Claude.
**Datum:** 2026-12-31.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Ein Team kann einen Befund **befristet und sichtbar** hinnehmen (GitHub-Issue #13): mit Kennung, Owner,
Begründung, Genehmigung und Ablaufdatum in der Konfiguration. Der gedeckte Befund bleibt in jeder
Berichtsform stehen; eine abgelaufene und eine ungenutzte Ausnahme fallen als Befund auf.

**Leitplanke.** Ohne `exceptions` in der Konfiguration bleiben stdout, stderr und Exit-Code byte-gleich
zu `v0.28.0`, und kein Ergebnis hängt vom Datum ab.

**Register gesichtet (Eröffnung, 2026-12-31).** Berührte Sub-Areas: `SPEC`, `ADR`, `KERN`, `ADAPT`,
`CLI`, `USER`. Verkörperte Einträge, die am Handgriff greifen:
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`, `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(der Decoder liest ein Datum als eigenen Typ), `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (#13 stammt
von einem Konsumenten), `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (zwei neue Regelnamen),
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`. Kein Eintrag erreicht durch die Eröffnung 3×.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- Maintainer-Wort, #13 anzugehen (2026-12-31) — die zweite Hälfte des Triggers der Zeile
  *Gradle-Konsument: Ausnahmen (#13)* unter *Nächste Wellen*.
- [welle-21](done/welle-21-results.md) liegt in `done/`: Befunde tragen Regel, Datei und Symbol als Felder, und
  es gibt einen maschinenlesbaren Bericht.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

Das *Mehr* sind die Gegenproben am fertigen Bild über alle Formate und über fremde Konfigurationen.

- Alle Slices aus §4 liegen in `done/`.
- `make ci` Exit 0 auf dem finalen Stand — Ausgabe in eine Datei, Exit-Code getrennt geprüft
  (Replay-Ersatz laut [MR-028](../../../harness/conventions.md#mr-028)).
- **Gegenprobe vorwärts:** der Beispielbaum aus #13 und ein Nicht-Kotlin-Baum mit einem eingebauten
  Verstoß, je einmal gültig, abgelaufen und ungenutzt — derselbe Stand der Ausnahme in Klartext, JSON und
  JUnit, am Befund gesehen, nicht am Exit-Code.
- **Gegenprobe rückwärts:** jede lokal vorhandene, von `v0.28.0` ladbare Konsumenten-Konfiguration
  liefert byte-gleiches stdout und stderr und denselben Exit-Code wie `v0.28.0`, mit und ohne `--today`.
- Ergebnis-Notiz `done/welle-22-results.md` geschrieben.

**Kein Teil des Closure-Triggers:** Release und Schließen des Issues — Maintainer-Aktion nach außen
([`docs/user/releasing.md`](../../user/releasing.md)).

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-244](in-progress/slice-244-ausnahmen-anforderung.md) | Ausnahmen als Vertrag: Anforderung und ADR | #13 |
| [slice-245](open/slice-245-ausnahmen.md) | Ausnahmen: Umsetzung | #13 |

**Reihenfolge:** wie gelistet.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: keine Welle.
- Wird blockiert von: keiner Welle.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- **Verbotene Kombinationen** (`exceptions_forbidden`, in #13 als optional genannt). *Ein anderer
  Vorgang:* der Block stünde in derselben Datei wie die Ausnahmen, wer das eine ändert, ändert auch das andere;
  welche Sperre trägt, braucht eine eigene Entscheidung an einem echten Fall.
- **Ob ein Ticket oder Slice hinter `ref` noch offen ist.** *Schicht-Abgrenzung:* a-check liest netzlos den
  Quellbaum und kennt den Planungsstand des Konsumenten nicht; der Bericht nennt `ref`, prüfen kann ihn der Konsument.
- **Ablösung von `allow`, `markers.ignore_symbols` und `exclude`.** *Bestand bleibt bewusst stehen:*
  sie ändern die Regel, nicht das Urteil über einen Befund.
- **Release und Schließen des Issues.** *Anderer Vorgang*, siehe §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-22-results.md` — Geschwister im Ruheort `done/`
Zähler: `../observations/` — das Beobachtungs-Register, eine Ebene über dem Ruheort
