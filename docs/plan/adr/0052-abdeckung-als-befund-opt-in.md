# ADR-0052 — Abdeckung als Befund, opt-in: `coverage: fail` und `strict` an `roots` (löst Punkt 2 von ADR-0029 ab)

- **Status:** Accepted
- **Datum:** 2026-12-02
- **Supersedes:** [ADR-0029](0029-abdeckungs-diagnose-advisory.md) — Punkt 2 („Kein Config-Schlüssel, keine Strenge"); die Punkte 1, 3, 4 und 5 gelten weiter, Punkt 1 als Verhalten ohne Schlüssel
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-RULE-016](../../../spec/lastenheft.md#ac-fa-rule-016), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0029](0029-abdeckungs-diagnose-advisory.md), [ADR-0046](0046-build-kanten-gradle-kotlin.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schlüssel `coverage`, `resolution.<sprache>.strict`), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Regeln `layer-unassigned`, `root-unmatched`), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Abdeckungs-Diagnose).

## Kontext

[ADR-0029](0029-abdeckungs-diagnose-advisory.md) Punkt 2 führt keine Strenge für die Abdeckung ein;
ihre verworfene Alternative „Opt-in `strict_coverage` mitliefern" nennt das „verworfen für **jetzt**,
nicht grundsätzlich" und „Folge-Entscheidung, sobald ein Konsument sie will". Ein
Konsument will sie (GitHub-Issue #14, Gradle-Mehrmodulprojekt): Sein Gate soll zusagen, dass jeder
Code in einer Schicht liegt, und dafür reicht ein Hinweis ohne Exit-Code nicht.

Das Issue nennt drei Wünsche und eine Beobachtung:

1. `coverage: fail` — eine schichtlose Datei ist ein Befund, auch ohne Importe.
2. `resolution.<sprache>.strict: true` — ein `roots`-Eintrag ohne Treffer ist ein Befund. Heute
   bleibt ein vertippter oder veralteter Root still: bei **mehreren** Wurzeln ist ein Import, der
   nur über ihn auflösen würde, extern (fail-open); bei einer **einzigen** Wurzel löst er über den
   Abgleich mit den Schicht-Globs oft trotzdem auf. Die Auflösungs-Diagnose meldet erst, wenn im
   **ganzen** Scan kein einziges Symbol auflöst.
3. `modules: {marker: "build.gradle.kts"}` — ein Verzeichnis mit Markerdatei außerhalb jeder
   Schicht ist ein Befund.
4. Beobachtung: eine schichtlose Datei **ohne** Importe fehle im Abdeckungs-Hinweis. **Nachgemessen
   ist das nicht so:** Mit dem Image aus dem Issue (v0.24.0) und mit dem Stand von `main` nennt der
   Hinweis die Datei `tools/gen/src/main/kotlin/dev/example/tools/Gen.kt` aus dem Beispiel, mit und
   ohne Import — die Extraktion behält jede Datei der `languages`-Globs, unabhängig von ihren
   Importen. Der Code ändert sich dafür nicht.

## Entscheidung

1. **`coverage: fail`** (oberste Ebene, einziger Wert `fail`, wie `cycles`): Jede Datei, die die
   Abdeckungs-Diagnose aus Punkt 1 von ADR-0029 nennen würde — dieselbe Menge, dieselben Ausnahmen
   (`composition_root`, `exclude`), Build-Dateien aus `build_edges` eingeschlossen, eine Datei, die
   als Quelle und als Build-Datei gelesen wird, einmal —, ist **ein** Befund `layer-unassigned` an
   Zeile 1 der Datei, Meldung `Datei liegt in keiner Schicht`. Die Abdeckungs-Diagnose **entfällt**
   in diesem Lauf: Sie nennte dieselben Dateien ein zweites Mal.
2. **`strict: true`** an einem `resolution.<sprache>`-Eintrag mit `mode: fixed-root` und mindestens
   einem `roots`-Eintrag: Jeder `roots`-Eintrag, unter dem **keine gescannte Datei dieser Sprache**
   liegt, ist ein Befund `root-unmatched` — auch die einzige Wurzel. Verglichen wird der Eintrag
   lexikalisch normalisiert wie in der Auflösung (`path.Clean`: `./a/` ist `a`); eine Datei liegt
   darunter, wenn ihr Pfad gleich dem normalisierten Eintrag ist oder mit `<eintrag>/` beginnt, `.`
   trifft jede Datei. Der Befund ist verortet an `.a-check.yml` und der Zeile des Eintrags — wie
   `shape-unused` ([ADR-0041](0041-shapes-sollform-je-datei.md)). „Treffer" heißt **eine Datei liegt
   darunter**, nicht „ein Import löst darüber auf": Die äußerste Schicht eines Hexagons importiert
   niemand, ein Treffer über Importe meldete also gesunde Konfigurationen. Die Meldung nennt den
   Eintrag wie geschrieben; byte-gleiche Befundzeilen erscheinen einmal.
3. **Kein Schlüssel für Modul-Marker.** Der Wunsch aus Punkt 3 des Kontexts ist mit
   [ADR-0046](0046-build-kanten-gradle-kotlin.md) und Punkt 1 schon erfüllbar: `build_edges` liest jede
   Build-Datei seiner `files`-Globs, auch ohne Kanten, und eine Build-Datei in keiner Schicht zählt zur
   Abdeckung. Ein Modul, dessen `build.gradle.kts` in keiner Schicht liegt, ist mit `coverage: fail`
   also ein Befund `layer-unassigned` an der Build-Datei. Ein zweiter Weg zur selben Aussage wäre ein
   zweiter Ort, an dem sie driften kann.
4. **Fail-closed beim Laden (Exit 2):** `coverage` mit einem anderen Wert als `fail` (auch leer oder
   `null`); `strict` mit einem anderen Wert als unzitiertem `true` oder `false` — leer, `null`,
   `"true"`, `yes`/`on` eingeschlossen, auch wenn `yaml.v3` sie in ein `bool` annähme; `strict: true` bei einem anderen
   `mode` als `fixed-root` oder ohne `roots` — ein Schalter, der nie melden kann, ist ein
   Konfigurationsfehler. `strict: false` ist gleichbedeutend mit dem fehlenden Schlüssel.
5. **Ohne die Schlüssel byte-gleich.** Der Default bleibt Punkt 1 von ADR-0029: Hinweis, kein
   Exit-Code. Ein älterer a-check lehnt beide Schlüssel ab (strenges Decoding), es gibt keine
   Übergangsform.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun, ADR-0029 Punkt 2 gilt weiter | kein Aufwand | der Konsument, auf den ADR-0029 wartete, ist da; sein Gate kann „jeder Code liegt in einer Schicht" nicht zusagen |
| B — Hinweis bei `coverage: fail` zusätzlich behalten | wer stderr liest, sieht nichts Neues | jede Datei steht zweimal; die Befundzeile trägt Pfad und Regel schon |
| C — `root-unmatched` über aufgelöste Importe statt über Dateien | fängt auch einen Root, unter dem Dateien liegen, über den aber nichts auflöst | meldet die äußerste Schicht jedes Hexagons; ein Opt-in, das bei gesunder Konfiguration rot wird, schaltet niemand ein |
| D — `modules: {marker: …}` wie gewünscht | genau die Form aus dem Issue | zweiter Weg zu Punkt 1; für Module ohne `build_edges` müsste a-check Build-Dateien suchen, die es sonst nicht liest |
| **E — `coverage: fail` und `strict` mit Datei-Treffer, ohne Marker-Schlüssel (gewählt)** | eine Menge für Hinweis und Befund; `strict` misst, was der Konsument verlangt hat — liegt Quelltext unter dem Root | ein Modul ohne `build_edges` und ohne Quelldateien in den `languages`-Globs bleibt ungeprüft; `strict` meldet auch vorgemerkte Wurzeln und die einzige Wurzel, die über die Schicht-Globs noch auflöste (Konsequenzen) |

## Konsequenzen

- Ein Konsument mit `coverage: fail` muss eine bestimmungsgemäß schichtlose Datei ausdrücklich
  einordnen: die Wurzel-`build.gradle.kts` eines Mehrmodulprojekts (sie verdrahtet die Module) gehört
  nach `composition_root`, ein Werkzeug-Verzeichnis in `exclude` oder in eine Schicht.
- **Grenze:** Ein Verzeichnis ohne Datei der `languages`-Globs und ohne Build-Datei, die
  `build_edges` liest, sieht a-check nicht — weder als Hinweis noch als Befund. Das ist dieselbe
  Grenze wie heute; das Benutzerhandbuch nennt sie mit der Umsetzung.
- **`build_edges` als Ersatz für den Marker trägt zwei Kosten:** Es kennt nur den Dialekt
  `gradle-kotlin` — Groovy-`build.gradle`, Maven und andere Ökosysteme deckt es nicht. Und wer es
  nur für die Abdeckung einschaltet, bekommt zugleich die Kanten-Beurteilung der Build-Dateien, den
  Build-Hinweis und dessen Exit-2-Fälle (ein `files`-Glob ohne Treffer, eine nicht zerlegbare Datei).
- **`strict` an einem Konsumenten, gemessen:** open-iam trägt `roots` für jedes Modul vorab ein, auch
  für Module mit nur einer `build.gradle.kts` und `java`-Wurzeln in reinen Kotlin-Modulen; dort
  meldet `strict: true` 72 von 88 Einträgen (`kotlin` 28 von 44, `java` 44 von 44). Wer `strict`
  einschaltet, trägt Wurzeln erst mit dem ersten Quelltext ein. d-migrate bleibt grün (0 von 29).
- Die Ziel-Seite bleibt außen vor (Punkt 3 von ADR-0029 gilt weiter).
- `root-unmatched` und die Auflösungs-Diagnose können gemeinsam erscheinen; die eine nennt einen Root,
  die andere eine Schicht ohne auflösende Symbole.

## Fitness Function (falls maschinell prüfbar)

`make test` — je Bedingung aus Punkt 1, 2 und 4 ein Fall, der durch eine Mutation rot wird (Katalog in
der Closure-Notiz des umsetzenden Slice); ein Lauf ohne die Schlüssel ist byte-gleich zum Stand davor;
`make arch-check` bleibt bei 0 Befunden.

## Re-Evaluierungs-Trigger

- Ein Konsument hat Module, die weder Quelldateien in den `languages`-Globs noch eine von
  `build_edges` gelesene Build-Datei tragen — auch weil sein Build kein Gradle-Kotlin ist —, und will
  sie als Lücke sehen; dann erst einen Marker-Schlüssel.
- Ein Konsument will Wurzeln vorab eintragen **und** `strict` nutzen — dann eine Form, die vorgemerkte
  Wurzeln von vertippten trennt.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Proposed | slice-242 |
| 2026-12-02 | Nach dem Review geschärft (Normalisierung der Wurzel, einzige Wurzel, Wahrheitswert, Kosten von `build_edges`, Messung an open-iam) | Review-Report `2026-12-02-slice-242-abdeckung-als-befund-anforderung` |
| 2026-12-02 | Accepted — mit dem Commit, der den Review schließt | slice-242 (Closure) |
