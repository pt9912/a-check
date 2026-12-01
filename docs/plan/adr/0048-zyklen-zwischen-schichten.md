# ADR-0048 — Zyklen zwischen Schichten: ein Befund je stark zusammenhängender Gruppe beobachteter Kanten, opt-in über `cycles: fail`

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-RULE-013](../../../spec/lastenheft.md#ac-fa-rule-013),
  [AC-FA-RULE-005](../../../spec/lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction),
  [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002) (Build-Kanten),
  [ADR-0046](0046-build-kanten-gradle-kotlin.md), [ADR-0013](0013-layerof-laengster-praefix.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`cycles`), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Regel
  `cycle`), [SPEC-CLI-002](../../../spec/spezifikation.md#spec-cli-002--graph-renderer-vertrag)
  (Hinweis bei zyklischen `edges`).

## Kontext

GitHub-Issue #21: Zwei Schichten dürfen einander je in eine Richtung nutzen, weil die Konfiguration
beide Kanten erlaubt. Ein Zyklus zwischen ihnen ist trotzdem unerwünscht, und heute verhindert ihn nur
eine von Hand azyklisch gehaltene `edges`-Liste. #25 stuft #21 als zweitwichtigstes Issue ein — nach den
Build-Kanten, die ein Zyklus ausdrücklich mitsehen soll.

Gelesen gegen den Code: Die Schicht-Richtung beurteilt jede Kante einzeln (`wrongDirection` in
`internal/hexagon/core/rules.go`: `tl != f.Layer && !edgeAllowed(…)`), in der Erst-Treffer-Kette je
Import; eine Kante, die schon einen anderen Befund trägt, erreicht `wrong-direction` nicht. Die
Zielschicht jedes Imports bestimmt `importTarget` (Importe über `resolution`, Build-Kanten vorab
aufgelöst, [ADR-0046](0046-build-kanten-gradle-kotlin.md)). Dateien unter `composition_root` sind von
allen Schicht-Regeln ausgenommen. Befunde tragen Datei, Zeile, Regel und Meldung und werden total
sortiert; die Zusammenfassung zählt je Regel. Der Graph-Renderer zeichnet die **konfigurierten**
Kanten, nie beobachtete ([SPEC-CLI-002](../../../spec/spezifikation.md#spec-cli-002--graph-renderer-vertrag)), und schreibt nur auf stdout.

## Entscheidung

1. **Opt-in.** Ein Schlüssel `cycles: fail` auf oberster Ebene schaltet die Regel ein; jeder andere
   Wert ist Exit 2. Ohne ihn gibt es die Regel nicht — ein bestehender zyklischer Baum bleibt grün
   (Leitplanke der Welle: keine grüne Konfiguration wird rot).
2. **Graph der beobachteten Kanten.** Eine Kante ist das Paar (Quellschicht, Zielschicht) eines
   Imports oder einer Build-Kante, wenn beide Schichten bestimmt und verschieden sind und die Datei
   nicht unter `composition_root` liegt. Gezählt wird **jede** solche Kante — erlaubt oder nicht, mit
   oder ohne anderen Befund: der Zyklus ist eine Eigenschaft des Graphen, nicht einer Kante. Die
   **Fundstelle** einer Kante ist ihr kleinstes Vorkommen nach (Datei, Zeile).
3. **Ein Befund je Gruppe.** Die Gruppen sind die stark zusammenhängenden Komponenten mit mindestens
   zwei Schichten. Je Gruppe **ein** Befund `cycle`; eine Gruppe enthält oft viele elementare Zyklen,
   und sie einzeln zu melden zählte dieselbe Verflechtung mehrfach.
4. **Der genannte Zyklus ist kanonisch.** Er beginnt bei der nach Name kleinsten Schicht der Gruppe
   und ist ein **kürzester** Weg zurück zu ihr innerhalb der Gruppe; gleich lange Wege entscheidet die
   Breitensuche mit nach Name sortierten Nachfolgern. Damit hängt er nicht von der Reihenfolge der
   Dateien ab ([AC-QA-01](../../../spec/lastenheft.md#ac-qa-01--determinismus)).
5. **Meldung und Ort.** Der Befund steht an der Fundstelle der ersten Kante des Zyklus. Die Meldung:

   ```text
   app/src/…/Pricing.kt:3: cycle: Zyklus app -> billing -> app (app -> billing: app/src/…/Pricing.kt:3; billing -> app: billing/src/…/Invoice.kt:3)
   ```

   Hat die Gruppe mehr Schichten als der Zyklus, folgt `; Gruppe: a, b, c` (nach Name sortiert).
6. **`--print-graph` warnt bei zyklischen `edges`.** Bilden schon die konfigurierten Kanten (`edges`
   und `allow`) eine Gruppe, schreibt `--print-graph` nach dem Graphen auf **stderr** je Gruppe eine
   Zeile `Hinweis: die konfigurierten Kanten bilden einen Zyklus: app -> billing -> app` (derselbe
   kanonische Zyklus); stdout und Exit-Code bleiben unverändert. Unabhängig von `cycles`: der Hinweis
   betrifft die Konfiguration, nicht den Code, und ändert kein Gate.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun; die `edges`-Liste azyklisch halten | kein Aufwand | hängt an Handpflege; eine `allow`-Sonderkante öffnet die Rückrichtung still — genau die Klage aus #21 |
| B — Zyklen der **konfigurierten** Kanten als Befund | prüft die Absicht | meldet eine Konfiguration, auch wenn der Code den Zyklus nie nutzt; trifft keinen Zyklus über Kanten, die schon `wrong-direction` sind |
| C — ein Befund je Kante eines Zyklus | jede Fundstelle eine eigene Zeile | eine Verflechtung zählt mehrfach, die Zusammenfassung wächst mit der Zahl der Kanten statt der Zyklen |
| **D — beobachtete Kanten, ein Befund je Gruppe, kanonischer Zyklus, opt-in (gewählt)** | prüft den Code; eine Zahl je Verflechtung; deterministisch; Build-Kanten ohne Sonderfall | ein Zyklus wird genannt, andere Wege derselben Gruppe nur über die Schichtliste |

## Konsequenzen

- **Ein Zyklus über eine verbotene Kante meldet zweimal**: die Kante selbst (etwa `wrong-direction`)
  und die Gruppe (`cycle`). Das ist beabsichtigt — zwei Aussagen, zwei Befunde.
- **Kanten über die Heuristik-Grenze** (repo-externe Ziele, unauflösbare Importe) erzeugen keinen
  Zyklus; sie haben keine Zielschicht. Das steht als Grenze im Lastenheft.
- **Kein neues Kanten-Modell**: die Regel liest dieselben Zielschichten, die die übrigen Regeln
  bestimmen (`importTarget`), und läuft nach der Regel-Auswertung über Quell- und Build-Dateien.

## Fitness Function (falls maschinell prüfbar)

`make test` — der Baum aus #21 (ein Befund, beide Fundstellen), azyklisch (kein Befund), drei Schichten
im Kreis (ein Befund, Gruppe), eine Kante nur als Build-Kante, eine Kante aus `composition_root` und aus
einer schichtlosen Datei (zählen nicht), derselbe Baum in anderer Datei-Reihenfolge (gleiche Ausgabe),
ohne `cycles` byte-gleich, `cycles: warn` als Exit 2, `--print-graph` mit zyklischen `edges` (stderr,
Exit 0); je Zusage eine Mutations-Probe auf den Befund.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht Zyklen innerhalb einer Schicht (Pakete) — eine eigene Granularität.
- Ein Konsument meldet, dass eine Gruppe mit mehreren Zyklen schwer zu beheben ist, weil nur einer
  genannt wird.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-239 |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-239 (Closure) |
