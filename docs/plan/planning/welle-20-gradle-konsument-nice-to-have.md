# Welle welle-20: Gradle-Konsument — Nice to have (#22, #24)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-20-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** pt9912 (Maintainer, Abnahme); Planner und Implementer: Claude.
**Datum:** 2026-12-02.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Die Stufe *Nice to have* aus GitHub-Issue #25 (Priorisierung aus Nutzersicht) — zwei Wünsche, die das
Gate eines Gradle/Kotlin-Mehrmodulprojekts nicht erst möglich, aber angenehmer machen:

| # | Issue | Was das Gate danach kann |
|---|---|---|
| 1 | #22 `construct-leak` nennt den Treffer | die Meldung nennt neben dem Muster den getroffenen Text — `java.sql.ResultSet` statt nur `java\.sql\.[A-Za-z]+` |
| 2 | #24 Zielschicht über `**` in der Mitte | ein Import in eine Schicht, deren Glob `**` in der Mitte trägt (`app/**/internal/**`), wird der Schicht zugeordnet — mit einem neuen Schalter |

Beide Issues beschreiben denselben Beispielbaum wie die Welle davor (Kotlin, Gradle-Module
`domain`/`ports`/`app`/`adapters/persistence`, `fixed-root` mit `roots` je Modul) und je eine Änderung
daran. Daran misst sich das Ziel: **Für jedes Issue wird die Änderung am Beispielbaum zum gewünschten
Befund, oder ein benannter Teil ist begründet zurückgeschnitten.**

**Leitplanke.** Was eine bestehende Konfiguration heute grün lässt, lässt sie nach der Welle grün;
Befund, Zeile, Regel und Exit-Code bleiben. Zwei Dinge ändern sich, beide benannt:

- #24 schaltet sich nur über einen neuen Schlüssel ein (Maintainer-Entscheid 2026-12-01: „Option statt
  Verhaltensänderung“); die Folge-ADR
  [ADR-0054](../adr/0054-zielschicht-aus-der-gefundenen-datei.md) ergänzt
  [ADR-0013](../adr/0013-layerof-laengster-praefix.md) und
  [ADR-0028](../adr/0028-ziel-glob-schattenwurf.md) ohne `Supersedes` — beide enthalten keine Entscheidung, die ein
  Opt-in überschriebe ([`AGENTS.md`](../../../AGENTS.md) §3.5).
- #22 ändert den **Wortlaut** der Meldung von `construct-leak` bei Regex-Einträgen, ohne Schalter: jeder
  Konsument mit Regex-`constructs` sieht eine längere Zeile. Das ist keine Verhaltensänderung im Sinn
  der Leitplanke, aber eine sichtbare — der CHANGELOG nennt sie unter `Changed`, und die Gegenprobe
  rückwärts (§3) weist sie je Fall aus.

**Register gesichtet (Eröffnung, 2026-12-02).** Berührt die Welle ihre Sub-Areas (`SPEC`, `ADR`, `KERN`,
`ADAPT`, `USER`), betreffen sie diese Einträge: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(4×, verkörpert) — slice-248 ändert eine Meldung und liest den Code, der sie erzeugt;
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (4×, verkörpert, feste Reviewer-Klasse) — eine
Mutation je Bedingung, auch der Ausgabe; `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (2×,
verkörpert) — slice-235 legt die Bedeutung bestehender Globs fest und liest dazu den Code, der sie
auslegt, samt Decoder; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×, verkörpert) und
`BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen` (3×, verkörpert) — beide am Handgriff, nicht an
einem Sensor. **Ein Eintrag steht unter der Schwelle und würde mit einem Beleg zur Lücke:**
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×). #24 ist an **einem** Konsumenten belegt — gemessen
trägt nur open-iam `**` in der Mitte eines Schicht-Globs (10 Globs); slice-235 §6 führt die
Gegenmaßnahme. Kein weiterer Eintrag trifft.

**Die Welle davor** ([welle-19](done/welle-19-results.md)) hat die Stufe *Wichtig* geliefert; die
Ideen (#13, #17, #18) warten auf einen eigenen Trigger unter *Nächste Wellen* der
[Roadmap](in-progress/roadmap.md).

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- [welle-19](done/welle-19-results.md) liegt in `done/` (die Zeile *Nice to have* unter
  *Nächste Wellen* nennt genau das).
- Die Issues #22 und #24 liegen vor, mit reproduzierbarem Ist gegen `v0.24.0`; ihre Einstufung als
  *Nice to have* steht in #25.
- Der Maintainer hat die Eröffnung angewiesen (2026-12-02).

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

Das *Mehr* sind zwei Gegenproben über beide Slices zugleich. Sie stehen in keiner einzelnen DoD, weil
jeder Slice nur seine eigene Änderung sieht — und die beiden berühren Dinge, die einander lesen: die
Zielschicht, die #24 neu bestimmt, speist `wrong-direction`, `cycle`, `import-unlisted` und die lateralen Regeln
(`implements` liest die Schicht der deklarierenden Datei und ist schon datei-basiert); der Treffer, den
#22 nennt, kommt aus derselben Zeile, die `strings: ignore` ausblendet.

- Alle Slices aus §4 liegen in `done/`.
- `make ci` Exit 0 auf dem finalen Stand — Ausgabe in eine Datei, Exit-Code getrennt geprüft, nie in
  eine Pipe (Replay-Ersatz laut [MR-028](../../../harness/conventions.md#mr-028)).
- **Gegenprobe vorwärts (Kombination):** ein Beispielbaum in der Form der Issues, mit beiden Änderungen
  und allen Schlüsseln der Welle davor geschaltet (`cycles`, `allowed_imports`, `implements`,
  `strings: ignore`), ergibt den gewünschten Befund je Issue — gesehen am Befund, nicht am Exit-Code.
  Sie prüft, dass die neue Zielauflösung die Regeln, die eine Zielschicht lesen, nicht stumm schaltet
  (ein Import in `app/**/internal/**` ist nicht mehr „fremd“ für `allowed_imports`, er gehört zu einer
  Schicht), und dass der genannte Treffer mit `strings: ignore` aus dem Code stammt, nicht aus einer
  ausgeblendeten Zeichenkette.
- **Gegenprobe rückwärts (Bestand):** jede lokal vorhandene Konsumenten-Konfiguration (`.a-check.yml`
  in den Nachbar-Repos unter `/Development`) liefert mit dem Stand der Welle **dieselben Befunde**
  (Datei, Zeile, Regel) und **denselben Exit-Code** wie `v0.25.0` auf demselben Baum. Eine Abweichung
  in der Meldung ist nur dort zulässig, wo #22 sie ändert (Regex-`constructs` mit Befund), und dann je
  Fall benannt. Wo ein Konsument keinen Befund hat, belegt die Probe nur „kein neuer Befund“ — das steht
  in der Ergebnis-Notiz, nicht verschwiegen (Grenze aus welle-19).
- Ergebnis-Notiz `done/welle-20-results.md` geschrieben.

**Kein Teil des Closure-Triggers:** das Release und das Schließen der Issues auf GitHub. Beides ist eine
Maintainer-Aktion nach außen ([`docs/user/releasing.md`](../../user/releasing.md)); bis dahin sammelt
`CHANGELOG.md` die Änderungen unter `[Unreleased]`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-248](done/slice-248-construct-leak-treffer.md) | `construct-leak` nennt den getroffenen Text | #22 |
| [slice-235](in-progress/slice-235-ziel-glob-doppelstern-mitte.md) | Zielschicht über Globs mit `**` in der Mitte (Opt-in) | #24 |

**Reihenfolge:** slice-248 zuerst — ein kleiner Wortlaut-Slice ohne ADR; slice-235 danach, mit
Folge-ADR und Eingriff in die Zielauflösung (der größere der beiden).

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: die Ideen-Welle (#13, #17, #18). Ihr Slice
  [slice-231](open/slice-231-befund-datensatz-anforderung.md) macht den Treffer aus #22 zu einem Feld
  im Bericht; dazu muss die Meldung den Treffer schon tragen.
- Wird blockiert von: keiner Welle. [welle-19](done/welle-19-results.md) liegt in `done/`.
  [slice-045](open/slice-045-intern-extern-dateimenge.md) (Ziel-seitige Abdeckung) bleibt
  trigger-gebunden; slice-235 berührt Ziele, deren Datei gefunden wird, und löst ihren Trigger nicht aus.
  [slice-225](open/slice-225-lint-pin-und-go-direktive-1272.md) (wellenlos, wartet auf ein Lint-Release)
  kreuzt diese Welle nicht.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- **Die Ideen** (#13 Ausnahmen, #17 JSON/JUnit-Bericht, #18 Regel-IDs und Befund-Felder). *Ein anderer
  Vorgang:* eigene Welle mit eigenem Trigger; #25 stuft sie für den belegten Anwendungsfall als
  „derzeit nicht nötig“ ein.
- **Ein Default-Wechsel für #24** (die neue Zielauflösung immer an). *Bestand bleibt bewusst stehen:*
  ein Konsument mit `**` in der Mitte hat heute Kanten, die still „fremd“ sind; sie würden nach einem
  Default-Wechsel plötzlich beurteilt.
- **Der `**`-Glob als Quelle.** *Bestand bleibt bewusst stehen:* als Quelle einer Kante funktioniert er
  (#24 sagt es selbst); nur das Ziel ändert sich.
- **`construct-leak` mit `match: substring`.** *Bestand bleibt bewusst stehen:* der Treffer gliche dem
  Muster, die Meldung bliebe nur länger (slice-248 §1).
- **Release und Schließen der Issues.** *Anderer Vorgang:* Maintainer-Aktion nach außen, siehe §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-20-results.md` — Geschwister im Ruheort `done/`
Zähler: `../observations/` — das Beobachtungs-Register, eine Ebene über dem Ruheort
