# ADR-0056 — Eine Ausnahme deckt einen Befund, sie löscht ihn nicht: `exceptions` mit Ablauf, Stichtag als Eingabe, abgelaufen und ungenutzt sind Befunde

- **Status:** Accepted
- **Datum:** 2026-12-31
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-31: #13 angehen)
- **Bezug:** [AC-FA-CONF-004](../../../spec/lastenheft.md#ac-fa-conf-004), [AC-FA-CLI-001](../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes), [AC-FA-CLI-005](../../../spec/lastenheft.md#ac-fa-cli-005), [AC-QA-01](../../../spec/lastenheft.md#ac-qa-01--determinismus), [ADR-0055](0055-befund-als-datensatz.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (`exceptions`), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Deckung, zwei Regelnamen), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (`--today`, Ausgabe), [SPEC-DET-001](../../../spec/spezifikation.md#spec-det-001--determinismus-vertrag) (Stichtag als Eingabe), [ARC-006](../../../spec/architecture.md) (Uhr in der Composition Root).
- **Ergänzt:** [ADR-0055](0055-befund-als-datensatz.md) **nur für Konfigurationen mit `exceptions`** — Punkt 3 (Entdoppelung getrennt nach Deckung),
  Punkt 6 (ein Schlüssel, der ohne den Block fehlt), Punkt 7 (Testfall mit `skipped`). Ohne den Block gilt ADR-0055 unverändert.

## Kontext

GitHub-Issue #13: Ein Team nimmt einen Verstoß bewusst und befristet hin. Heute geht das nur, indem die Regel geändert wird
(`allow`, `edges`, `markers.ignore_symbols`, `exclude`). Keiner dieser Wege kennt Ablauf, Owner oder Begründung als
Pflicht, und der Verstoß ist danach unsichtbar.

Der meldende Konsument führt für ein anderes Prüfwerkzeug schon einen Ausnahmevertrag. Dessen Pflichtfelder sind
Kennung, Regel, Geltungsbereich, Owner, Begründung, Genehmigung, Ablauf und die Kennung der auflösenden Arbeit; eine
abgelaufene, unvollständige oder scope-fremde Ausnahme blockiert dort.

**Gelesen gegen den Code, der die Ausgabe heute erzeugt:**

| Form | Erzeugende Stelle | Was dort schon entschieden ist |
|---|---|---|
| Reihenfolge | `scan` (`internal/cli/cli.go`) | alle Regeln, dann `AssignIDs`, dann `SortFindings` |
| Exit-Code 0/1 | `exitCode` (`internal/adapter/driven/report/report.go`) | `1`, sobald die Befundliste nicht leer ist |
| Befundzeile, Zählzeilen | `reportText`, `findingLine`, `countRules` | Zeile je Befund auf stdout, dahinter das Anhängsel der Kennungen; je Regel eine Zählzeile und `gesamt: N Befund(e)` auf stderr |
| JSON | `reportJSON` | `findings`, `summary.total` und `exit_code` aus derselben Liste |
| JUnit | `reportJUnit` | `tests` = Befunde + 1, `failures` = Befunde |
| Befund an der Konfiguration | `EvaluateShapes` (`shapes.go`) | `shape-unused` steht an `.a-check.yml` mit der Zeile des Eintrags |
| Regelkatalog | `ruleLayers` (`ruleids.go`) | je Regelname, ob sie Quell- und Zielschicht trägt; ein Name außerhalb ist keiner |
| Entdoppelung | `dedupeFindings` (`shapes.go`), gerufen in `EvaluateBuild`, `EvaluateShapes`, `RootFindings` | gleiche Datei, Zeile, Regel und Meldung einmal, **innerhalb** der Auswertung; der erste bleibt, sein Symbol auch |
| Einzeilige Begründung | `oneLine` (`cli.go`) | Leerraum zusammengezogen, für die Quittierung der Port-Scope-Meldung |
| Uhr | keine | kein Zeit-Aufruf in `internal/` und `cmd/` |

**Gemessen:**

- `v0.28.0` lehnt `exceptions` mit Exit 2 ab, ebenso `--today` vor dem Pfad. **Hinter** dem Pfad wird `--today` still
  übergangen, der Lauf endet mit dem Exit-Code des Scans.
- Im Beispielbaum mit zwei verschiedenen Verstößen gegen `app-impurity` unter `app/` (ein Adapter-Import, ein Tech-Import)
  träfe der Eintrag aus #13, `scope: "app/**"`, **beide**.
- Zwei Koordinaten auf **einer** Zeile einer Build-Datei, die dasselbe `tech`-Muster treffen, ergeben **einen** `tech-leak` mit dem
  kleineren Symbol; die andere steht nirgends.
- Ein Import, der `lateral-adapter` und `tech-leak` zugleich ist, wird nur als `lateral-adapter` gemeldet.
- Der YAML-Decoder liefert `2027-01-31` als `!!timestamp`, `"2027-01-31"` als `!!str`. Unmögliche Tage (`2027-02-30`,
  `2027-02-29`) kommen **unzitiert** als `!!str` an, `2027-1-31` und `2027-01-31T00:00:00Z` als `!!timestamp`, `20270131` als
  `!!int`. Der Typ allein entscheidet also nichts.
- Keine lokal vorhandene Konsumenten-Konfiguration führt den Schlüssel `exceptions`.

## Entscheidung

1. **Eine Ausnahme urteilt über Befunde, nicht über Regeln.** Alle Regeln laufen unverändert; danach, **vor** der Entdoppelung und vor der
   Zuordnung der Kennungen, wird je Befund bestimmt, ob ihn eine Ausnahme deckt. Entdoppelt wird getrennt: zusammen fällt nur, was
   denselben deckenden Eintrag hat oder gemeinsam offen ist. Sonst verschwände der zweite, nicht genehmigte Verstoß derselben Zeile hinter dem
   gedeckten ersten. Gezählt wird nach der Entdoppelung. Entdoppelt wird nur, was heute entdoppelt wird,
   je Auswertung für sich: `shapes`, Build-Kanten, `root-unmatched`. Zwei gleichlautende `constructs`-Einträge oder zwei Importe auf einer Zeile
   bleiben zwei Befunde, mit und ohne den Block. Keine Regel liest `exceptions`. `allow`, `edges`,
   `markers.ignore_symbols` und `exclude` bleiben, was sie sind: Änderungen der Regel ohne Frist.

2. **Der Eintrag.**

   ```yaml
   exceptions:
     - id: EX-1
       rule: app-impurity                    # Regelname
       scope: "app/src/main/kotlin/dev/example/app/Leak.kt"   # Datei-Glob
       symbol: dev.example.adapters.persistence.JdbcOrderRepository   # optional
       owner: team-orders
       reason: "Umbau auf den Port läuft"
       approved_by: architektur
       expires: 2027-01-31                   # letzter Tag, an dem sie gilt
       ref: "#4711"                          # optional
   # statt oder neben symbol: pattern — das Muster eines construct-leak, forbidden-construct oder tech-leak
   ```

   - Pflicht sind alle Felder außer `symbol`, `pattern` und `ref`. #13 zeigt im Beispiel einen Eintrag nur mit vier Feldern, nennt eine
     unvollständige Ausnahme aber selbst Exit 2; der Ausnahmevertrag des Konsumenten verlangt alle sieben.
   - `ref` bleibt optional: a-check liest netzlos einen Quellbaum und kann nicht sagen, ob ein Vorgang offen ist. Wer es
     verlangt, prüft es am JSON-Bericht, der jede Ausnahme mit allen Feldern nennt.
   - `id` hat die Form der Kennungen aus [ADR-0055](0055-befund-als-datensatz.md) Punkt 3 und ist in der Liste eindeutig. Sie ist
     **keine** Kennung eines Befunds: `exceptions` allein löst das Anhängsel `[id=… quelle=… ziel=…]` nicht aus.
   - `scope` ist **ein** Glob mit der Semantik von `layers`; ein führendes `./` entfällt. Absolut oder über die Scan-Wurzel
     hinaus ist Exit 2. Verglichen wird mit der Datei des **Befunds**: bei `cycle` ist das die Fundstelle der Kante. Das
     führende `./` entfällt auch in Meldung und Bericht.
   - **Keine Ausnahme für Befunde an der Konfiguration** (`shape-unused`, `root-unmatched`): Exit 2. Beide sind eingeschaltete Prüfungen über die
     Konfiguration selbst; wer sie nicht will, ändert den Eintrag oder nimmt den Schalter weg. Ein Befund `root-unmatched` trägt zudem kein Feld, das eine
     Ausnahme eingrenzt; sie deckte jeden künftigen blinden Root.
   - `symbol` und `pattern` vergleichen **genau** mit den Feldern `Symbol` und `Pattern` des Befunds, nicht als Teilstring: das volle
     Symbol, wie es der JSON-Bericht nennt. An einer Regel, die das Feld nie füllt, sind sie Exit 2 — die Ausnahme könnte nie treffen:

     | Regel | `symbol` | `pattern` |
     |---|---|---|
     | `core-impurity`, `app-impurity`, `lateral-adapter`, `lateral-slice`, `port-direction-mismatch`, `port-locality`, `wrong-direction`, `import-unlisted`, `implements` | ja | — |
     | `tech-leak`, `port-impurity` | ja | ja |
     | `construct-leak`, `forbidden-construct` | — | ja |
     | `cycle`, `shape-unlisted`, `shape-differs`, `layer-unassigned` | — | — |

   - `expires` nimmt `!!timestamp` und `!!str` an und verlangt genau die Form `JJJJ-MM-TT` und einen Tag, den es gibt.
   - Jeder andere Wert ist ein YAML-String mit mindestens einem Zeichen, das kein Leerraum ist (Unicode), auch an den optionalen Schlüsseln: ein
     leeres `symbol` als „kein Symbol“ zu lesen, weitete die Ausnahme still. Ein Alias zählt nirgends, auch nicht an `expires`.

3. **Der Stichtag ist Eingabe.** `--today JJJJ-MM-TT` legt ihn fest, sonst liest die **Composition Root** das Systemdatum in
   UTC. Der Kern bekommt ihn als Wert und ruft keine Uhr auf. Gelesen wird die Uhr nur, wenn die Konfiguration `exceptions`
   führt. Ohne den Block hängt damit kein Ergebnis am Kalender; mit ihm nennt jede Berichtsform den Stichtag, damit ein
   Lauf wiederholbar ist. `expires` ist der letzte gültige Tag: gültig ist, was nicht **vor** dem Stichtag endet.
   - `--today` ist Exit 2 bei einem anderen Wert, neben `--print-config`, `--print-mk`, `--print-graph` oder `--version` und hinter dem
     Pfad, in den Schreibweisen von `--format`. Ohne `exceptions` ist es ein geprüfter Schalter ohne Wirkung: eine CI darf ihn immer
     setzen. Mehrfach angegeben gilt der letzte Wert, und nur er wird geprüft; ein auf `false` gesetzter Schalter zählt als nicht angegeben, `--help` geht vor.

4. **Deckung.** Eine Ausnahme **trifft** einen Befund, wenn `rule` und `scope` passen und `symbol` und `pattern`, wo sie stehen. Deckt wird er von
   der **zuerst deklarierten gültigen** Ausnahme, die ihn trifft. Eine abgelaufene deckt nicht, verhindert aber auch nicht, dass
   eine spätere gültige es tut.

5. **Zwei Befunde an der Konfiguration**, je Eintrag höchstens einer, an `.a-check.yml` und der Zeile, an der der Eintrag beginnt:
   - `exception-expired`: `expires` liegt vor dem Stichtag — unabhängig davon, ob sie noch etwas träfe. Meldung
     `Ausnahme EX-1 galt bis 2027-01-31 (team-orders): Umbau auf den Port läuft`. Der Stichtag steht **nicht** darin, sonst änderte
     sich Meldung und JUnit-Testname jeden Tag. Ändert ein Team Owner oder Begründung, ändert sich der Testname; das geschieht nur mit einem Commit.
   - `exception-unused`: gültig, aber sie trifft keinen Befund. Meldung `Ausnahme EX-1 trifft keinen Befund: app-impurity in app/**`, gefolgt von
     ` (<symbol>)` und ` (Muster <pattern>)`, wo sie stehen. **Immer** ein Befund, ohne Schalter: Eine liegen gebliebene Ausnahme deckte den nächsten
     Verstoß an derselben Stelle, ohne dass jemand ihn genehmigt hat. „Trifft“ zählt auch, wo eine frühere Ausnahme deckt; das Ergebnis
     hängt so nicht an der Reihenfolge.
   - Beide sind von Ausnahmen ausgenommen: als `rule` in `exceptions` Exit 2. In `rule_ids` sind sie Regelnamen wie andere, ohne
     Schichten.

6. **Klartext.** Ein gedeckter Befund bleibt an seinem Platz in der Totalordnung auf stdout; gleichen sich Datei, Zeile, Regel und Meldung, steht
   der **offene vor dem gedeckten** (in jeder Berichtsform). Er endet, hinter dem Anhängsel der
   Kennungen, auf ` [gedeckt durch EX-1 bis 2027-01-31]`. Die Zählzeilen und `gesamt: N Befund(e)` zählen nur **offene** Befunde. Direkt
   danach folgt mit `exceptions` **immer** eine Zeile

   ```text
   ausnahmen: 2 deklariert, 3 Befund(e) gedeckt, Stichtag 2026-12-31
   ```

7. **JSON.** `findings`, `summary` und `exit_code` führen nur offene Befunde; ihre Bedeutung bleibt, wie ein Auswerter von `v0.28.0`
   sie kennt. Mit `exceptions` kommt als **letzter** Schlüssel des Dokuments hinzu:

   ```json
   "exceptions": {
     "today": "2026-12-31",
     "entries": [
       {"id": "EX-1", "rule": "app-impurity", "scope": "app/**", "symbol": "", "pattern": "", "owner": "team-orders",
        "reason": "Umbau auf den Port läuft", "approved_by": "architektur", "expires": "2027-01-31", "ref": "#4711",
        "status": "active", "covered": 1}
     ],
     "covered": [{"exception": "EX-1", "rule": "app-impurity", "…": "die übrigen Felder eines Befunds"}]
   }
   ```

   `entries` steht in Deklarationsreihenfolge, `covered` in der Totalordnung. `status` ist `active`, `expired` oder `unused`; `covered` am
   Eintrag ist die Zahl der Befunde, die **diese** Ausnahme deckt. Der Schlüssel fehlt ohne den Block — die eine Abweichung von „alle Schlüssel
   sind immer da“ aus [ADR-0055](0055-befund-als-datensatz.md) Punkt 6: so bleibt der Bericht jeder heutigen Konfiguration
   byte-gleich. Die Schema-Kennung bleibt `a-check-report/1`, weil nur ein Feld hinzukommt.

8. **JUnit.** Ein gedeckter Befund ist ein Testfall mit demselben `classname`, `name` und `file` wie ein offener, aber mit
   `<skipped message="gedeckt durch EX-1 bis 2027-01-31"/>` statt `failure`. So bleibt es derselbe Testfall, wenn die Ausnahme abläuft. Bei gleichem Namen steht der offene zuerst (Punkt 6): GitLab zeigt laut
   [ADR-0055](0055-befund-als-datensatz.md) nur den ersten, und das muss der Fehler sein. Welche Koordinate offen ist, sagen Klartext und JUnit in diesem
   Fall nicht; das JSON nennt das Symbol.
   `tests` zählt ihn mit, `failures` nicht; mit `exceptions` tragen `testsuites` und `testsuite` zusätzlich `skipped`. Im `system-out`
   von `Scan` folgt als letzte Zeile `{"exceptions": {"today": …, "entries": […]}}`.

9. **Einzeilig.** `owner`, `reason`, `approved_by` und `ref` werden in Meldung und Bericht mit zusammengezogenem Leerraum geschrieben, wie die
   Begründung einer Quittierung. `scope`, `symbol` und `pattern` schreibt die Meldung nach der umkehrbaren Regel der `shape-*`-Meldungen, JSON roh.

**Beispieltabelle.** Baum wie im Kontext: `app/Leak.kt` importiert `dev.example.adapters.Repo` (unten `…Repo`, in der Konfiguration ausgeschrieben), `app/Db.kt`
importiert `java.sql.Connection`, beides `app-impurity`. In der Totalordnung steht `Db.kt` vor `Leak.kt`. `V` steht für die übrigen Pflichtfelder. Der umsetzende Slice macht die Tabelle zur Testtabelle.

| # | Konfiguration und Stichtag | Erwartet |
|---|---|---|
| 1 | `{EX-1, app-impurity, app/**, 2027-01-31, V}`, Stichtag 2027-01-31 | beide Befunde gedeckt, `gesamt: 0`, `ausnahmen: 1 deklariert, 2 Befund(e) gedeckt, Stichtag 2027-01-31`, Exit 0 |
| 2 | wie 1, Stichtag 2027-02-01 | beide offen, dazu `exception-expired`; Zählzeilen `app-impurity: 2` und `exception-expired: 1`, `gesamt: 3`, Exit 1 |
| 3 | wie 1 mit `symbol: …Repo` | `Leak.kt` gedeckt, `Db.kt` offen; Zählzeile `app-impurity: 1`, `gesamt: 1`, Exit 1 |
| 4 | wie 1 mit `scope: app/Leak.kt` | wie 3 |
| 5 | wie 1 mit `scope: domain/**` | beide offen, dazu `exception-unused`, Exit 1 |
| 6 | wie 5, Stichtag 2027-02-01 | beide offen, `exception-expired`, **kein** `exception-unused` |
| 7 | wie 1 mit `rule: core-impurity` | beide offen, `exception-unused` |
| 8 | `EX-2` (`app/**`) vor `EX-1` (`app/Leak.kt`), beide gültig | beide durch `EX-2` gedeckt; `EX-1` `active`, `covered: 0`, kein `exception-unused` |
| 9 | `EX-1` abgelaufen vor `EX-2` gültig, beide `app/**` | beide durch `EX-2` gedeckt, `exception-expired` für `EX-1`, Exit 1 |
| 10 | `expires`: `2027-1-31` · `2027-02-30` · `"2027-02-29"` · `20270131` · `2027-01-31T00:00:00Z` · leer · `~` | je Exit 2 |
| 11 | `expires: "2027-01-31"` · `2028-02-29` | lädt |
| 12 | je ein Pflichtfeld fehlt · ist `""` · ist `" "` · ist eine Zahl (`owner: 7`) · steht doppelt; ein unbekannter Schlüssel; ein Alias als Wert; ein Eintrag, der kein Objekt ist | je Exit 2, die Meldung nennt Eintrag und Feld |
| 13 | `exceptions: []` · `exceptions:` · zweimal `EX-1` · `id: "EX 1"` | je Exit 2 |
| 14 | `rule: app-impure` · `rule: exception-unused` · `rule: exception-expired` | je Exit 2 |
| 15 | jede Regel der Tabelle in Punkt 2 mit `symbol` und mit `pattern` | lädt, wo „ja“ steht, sonst Exit 2 |
| 16 | `scope`: `/app/**` · `../x/**` · `app/../../x` · `""` | je Exit 2; `./app/**` lädt und wirkt wie `app/**` |
| 17 | `rule: cycle` ohne `cycles: fail` | lädt, `exception-unused` |
| 18 | `rule: root-unmatched` · `rule: shape-unused`, `scope: .a-check.yml` | je Exit 2 |
| 19 | `rule: cycle` an der Datei der Fundstelle, `cycles: fail` | gedeckt, Exit 0; an der Datei einer anderen Kante des Zyklus: offen und `exception-unused` |
| 20 | Go-Baum, `tech-leak` in `cmd/x/main.go`, `symbol: net/http` | gedeckt, Exit 0 |
| 21 | Build-Kante `project(":web")` als `app-impurity` in `app/build.gradle.kts`, `scope` diese Datei | gedeckt |
| 22 | wie 1, dazu `rule_ids: [{rule: app-impurity, id: R-1}]` | Zeile endet auf `[id=R-1 quelle=app ziel=…] [gedeckt durch EX-1 bis 2027-01-31]` |
| 23 | wie 5, dazu `rule_ids: [{rule: exception-unused, id: R-9}]`; mit `from: app` am selben Eintrag | Befund trägt `R-9`; Exit 2 |
| 24 | wie 1 ohne `rule_ids` | kein Anhängsel `[id=…]` |
| 25 | wie 3 als `json` | `findings` und `summary.total` 1, `summary.rules` `app-impurity: 1`, `exit_code` 1; `exceptions.covered` 1 mit `…Repo`; `entries[0].status` `active` |
| 26 | wie 3 als `junit` | `tests="3" failures="1" skipped="1"`; der Name des gedeckten Testfalls ist gleich dem in Zeile 2 |
| 27 | `reason` als Block-Skalar über zwei Zeilen; `&`, `<`, `"` in jedem Textfeld | Klartext einzeilig; JSON gültig, XML wohlgeformt |
| 28 | kein `exceptions`; mit und ohne `--today 2027-01-01`, in allen drei Formen | byte-gleich zu `v0.28.0` |
| 29 | `--today 2027-1-1` · `--today heute` · `--today=` · `--today 2027-01-01` neben `--print-graph`, `--print-config`, `--print-mk`, `--version` · `/src --today 2027-01-01` · `/src -today=2027-01-01` | je Exit 2, stdout leer |
| 30 | `--today 2027-02-01 --today 2027-01-31 /src` mit Zeile 1 | Exit 0, Stichtag 2027-01-31 |
| 31 | ohne `--today`, Uhr des Prozesses 2027-01-31 23:30 UTC und 2027-02-01 00:30 in UTC+1 | derselbe Zeitpunkt: Stichtag 2027-01-31, gültig |
| 32 | `--print-graph` mit abgelaufener bzw. mit unvollständiger Ausnahme | Graph, Exit 0 · Exit 2 |
| 33 | eine Zeile einer Build-Datei mit `org.evil:aaa:1` und `org.evil:bbb:1`, beide `tech-leak` mit derselben Meldung; Ausnahme mit `symbol: org.evil:aaa` | **zwei** Befunde: zuerst `bbb` offen, dann `aaa` gedeckt, in JUnit `failure` vor `skipped`, Exit 1; mit `symbol: org.evil:bbb` umgekehrt, kein `exception-unused`; ohne `symbol` **einer**, gedeckt; ohne Block **einer**, offen |
| 34 | wie 3 mit `symbol: Repo` · `symbol: dev.example.adapters.Rep` | je beide offen und `exception-unused` — kein Teilstring |
| 35 | wie 1 mit `symbol: java.sql.Connection` | die gedeckte Zeile `Db.kt` steht **vor** der offenen `Leak.kt`, in Klartext und JUnit |
| 36 | zwei `constructs`-Muster `Thread.sleep` und `Runtime.exec` in einer Datei; Ausnahme mit `pattern: Thread.sleep` | `Runtime.exec` offen, Exit 1; mit `pattern: Thread` beide offen und `exception-unused` |
| 37 | `symbol: ""` · `pattern: ""` · `ref: ""` · `expires: *frist` | je Exit 2 |
| 38 | `--today heute --today 2027-01-31 /src` · `--today 2027-01-31` mit `--print-graph=false` bzw. `--version=false` und `/src` · `--today heute --help` | Scan · Scan · Hilfe, Exit 0 |
| 39 | drei Einträge: `EX-3` abgelaufen, `EX-1` ungenutzt, `EX-2` gültig, in dieser Reihenfolge | `entries` in dieser Reihenfolge mit `expired`, `unused`, `active`; die zwei Befunde an der Zeile **ihres** Eintrags; in JUnit ist die `exceptions`-Zeile die letzte des `system-out`, auch hinter Hinweisen |
| 40 | kein `exceptions`, eine Uhr, deren Aufruf den Test scheitern lässt | der Lauf ruft sie nicht auf; ebenso mit `exceptions` und `--today` |
| 41 | **Grenze.** `cycle` über `a`, `b` gedeckt; `c` tritt dem Zyklus bei, die Fundstelle bleibt | weiter gedeckt, `1 Befund(e) gedeckt`, die Meldung nennt `c` |
| 42 | **Grenze.** `shape-differs` gedeckt, eine zweite Abweichung hinter der ersten · ein zweiter Treffer desselben `forbidden_constructs`-Musters in der Datei | weiter gedeckt, Zahl unverändert |
| 43 | **Grenze.** Import, der `lateral-adapter` und `tech-leak` zugleich ist; Ausnahme für `lateral-adapter` | gedeckt, Exit 0, kein `tech-leak`; Ausnahme für `tech-leak`: `lateral-adapter` offen und `exception-unused` |
| 44 | zwei gleichlautende `constructs`-Einträge auf eine Stelle; ohne Block · mit einer Ausnahme für das `pattern` | **zwei** offene Befunde wie heute · zwei gedeckte |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Datum im Ergebnis | ein hingenommener Verstoß bleibt unsichtbar und unbefristet |
| B — `expires`, `owner` an `allow` | kein neuer Block | `allow` kennt nur Kanten zwischen Schichten; `tech-leak`, `construct-leak` und `shape-*` blieben ohne Ausnahme; der Befund verschwände weiter |
| **C — eigener Block, urteilt über Befunde (gewählt)** | gilt für jede Regel über Quell- und Build-Dateien, der Befund bleibt sichtbar | der Stichtag wird Eingabe |
| D — Baseline-Datei mit dem Ist-Stand der Befunde | deckt viele Altbefunde auf einmal | niemand begründet den einzelnen; eine Datei mehr, die altert |

**Im Detail verworfen:** gedeckte Befunde in `findings` mit einem Zusatzfeld (kehrt die Bedeutung „Liste nicht leer heißt rot“ um und
höbe das Schema) · gedeckte Befunde als Hinweis auf stderr (Hinweise sind keine Befunde) · `exception-unused` hinter einem Schalter wie
`shape-unused` (dort ist ein ungenutzter Eintrag harmlos, hier deckt er den nächsten Verstoß) · die abgelaufene Ausnahme als Exit 2 (der Bericht fiele
aus, gerade wenn man ihn braucht) · `scope` als Liste (ein Eintrag, ein Grund) · Ansprechen über die Kennungen aus `rule_ids` (eine Änderung
an `rule_ids` verschöbe still, was gedeckt ist) · die Zeilennummer im Eintrag (jede Einfügung darüber bräche ihn) · `exceptions_forbidden`
(stünde in derselben Datei wie die Ausnahmen; wer das eine ändert, ändert das andere).

## Konsequenzen

- **Ein Gate kann über Nacht rot werden, ohne dass jemand etwas geändert hat.** Das ist die gewollte Wirkung des Ablaufs. Wer einen Lauf
  wiederholen will, setzt `--today`; wer damit einen Ablauf umgeht, tut es sichtbar, weil der Stichtag im Bericht steht.
- **Ein weiter `scope` deckt auch künftige Verstöße derselben Regel.** a-check verhindert das nicht; wo jeder Verstoß ein eigener
  Befund ist, steigt die Zahl der gedeckten in jeder Berichtsform. Das Handbuch zeigt die enge Form — eine Datei, ein `symbol` oder `pattern` — zuerst.
- **Eine Ausnahme ist nie feiner als der Befund, und dort steigt auch die Zahl nicht.** `cycle` meldet je Gruppe, `shape-differs` die erste Abweichung,
  `forbidden_constructs` den ersten Treffer je Muster und Datei; ein Import mit zwei Verstößen wird unter der vorrangigen Regel gemeldet. Wer
  hier eine Ausnahme genehmigt, gibt die Gruppe, die Datei bzw. den Import frei, bis sie abläuft (Zeilen 41 bis 43). Das Handbuch nennt es an der
  Stelle, an der es die Ausnahme erklärt. Es zu ändern hieße, die Regeln anders melden zu lassen, also jede heutige Ausgabe.
- **Mit `exceptions` heißt „stdout nicht leer“ nicht mehr „rot“.** Maßgeblich ist der Exit-Code.
- **Ein älteres a-check lehnt `exceptions` und `--today` ab** (Exit 2): erst den Pin heben, dann die Konfiguration.
- **Der Regelkatalog im Kern bekommt je Regel zwei weitere Angaben:** ob ihre Befunde ein Symbol und ob sie ein Muster tragen.
- **Die Entdoppelung wandert** aus den drei Auswertungen hinter die Deckung. Ohne `exceptions` bleibt ihr Ergebnis gleich, auch welcher von
  mehreren Befunden stehen bleibt.
- **Der Stichtag hängt an der Uhr des Rechners.** Eine falsch gestellte Uhr bemerkt a-check nicht; der Bericht nennt das Datum.
- **Belegt ist der Bedarf an einem Konsumenten.** Die Beispieltabelle trägt darum Fälle, die er nicht nannte (Go, Build-Kante, Zyklus,
  Befund an der Konfiguration).
- **Nicht gemessen:** wie ein CI-Werkzeug `skipped` darstellt.

## Fitness Function

`make test` — die Beispieltabelle als Testtabelle, je Bedingung eine Mutation; der Klartext, JSON und JUnit ohne `exceptions` gegen
eingefrorene Ausgaben von `v0.28.0`; die Uhr als eingesetzter Wert. `make arch-check` hält den Kern frei von Adaptern; dass er keine
Uhr liest, prüft ein Test über seine Importe.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht eine Sperre bestimmter Ausnahmen, eine Höchstdauer oder eine Vorwarnung vor dem Ablauf.
- Eine Ausnahme mit weitem `scope` deckt nachweislich einen neuen, nicht genehmigten Verstoß.
- Ein CI-Leser zeigt `skipped` nicht oder als Fehler an.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | slice-244 |
| 2026-12-31 | Accepted | slice-244, nach unabhängigem Review und Nachprüfung |
