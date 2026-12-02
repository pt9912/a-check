# Review-Report: slice-235 (Umsetzung, nach dem Code) — 2026-12-02

**Review-Art:** unabhängiger Lauf, Code-Diff (Modul 10 §Drei Review-Arten) — geprüft gegen den Slice-Plan
`slice-235`, `ADR-0054` (Proposed, Entscheidung Punkte 1–6, Beispieltabelle mit 23 Zeilen), `AC-FA-CONF-001`
(Lastenheft 0.39.0), `SPEC-CONF-001`/`SPEC-RULE-001` (Spezifikation 0.51.0), die Hard Rules `AGENTS.md`
§3.1–§3.7 und die vorab benannten Klassen `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`,
`BEO-GATE/testbeschreibung-weiter-als-assertion`, `BEO-GATE/zusage-weiter-als-ihre-durchsetzung`,
`BEO-HARNESS/hard-rule-37-ohne-sensor`. Nicht geprüft: DoD-Haken, Closure-Notiz (gibt es noch nicht; Sache des
Verifiers). Der Vorläufer-Report (Vertrag vor dem Code) ist `2026-12-02-slice-235-ziel-glob-doppelstern-mitte-anforderung`;
seine Findings F-1 bis F-16 werden hier nicht wiederholt, nur gegen den Code gelesen, wo sie ihn betreffen.

**Gegenstand:** Commit `7ff232d6` („feat(core): slice-235 target_by_file …“) auf Basis des Vertrags aus
`c5c91574`, `4017a420`, `aeba79a7`; Diff `aeba79a7..7ff232d6` (8 Dateien, +445/−12); Slice-Plan `slice-235`,
Welle `welle-20`; GitHub-Issue #24.

**Skill:** `.harness/skills/reviewer.md` @ Stand `e0aed944` · **Modell:** claude-sonnet-5-5 ·
**Datum:** 2026-12-02

**Eingangs-Kontext:**

- `git diff aeba79a7..7ff232d6` (rules.go, model.go, config.go, drei Testdateien, ADR-0054, Slice-Plan)
- ADR-0054 vollständig; Vertragsstellen in Spezifikation (`SPEC-RULE-001` Absatz „Zielschicht aus der gefundenen
  Datei“, `SPEC-CONF-001`), Lastenheft (`AC-FA-CONF-001`, 0.39.0), Benutzerhandbuch (§3.4, §4), CHANGELOG
  `[Unreleased]`
- Code: `internal/hexagon/core/rules.go` (`Evaluate`, `ruleFor`, `importTarget`, `lateralRule`, `directionRule`,
  `lateral`, `lateralSlice`, `portLocality`, `portScope`, `adapterSeg`, `LayerResolutions`, `HeuristicLimits`,
  `anyCandHitsGlob`, `fileIndex`/`newFileIndex`/`strength`/`carrierLayer`, `filterReal`, `targetLayer`,
  `layerOfTarget`, `layerOfCand`, `shadowedByWildcardGlob`, `LayerOf`, `matchSpecificity`, `literalHead`),
  `cycles.go`, `lists.go`, `implements.go`, `build.go`, `coverage.go`,
  `internal/adapter/driven/config/config.go` (`resolutionEntry`, `validateMode`, `decodeStrict`,
  `decodeTargetByFile`, `decodeBoolSwitch`), `internal/adapter/driven/extract/extract.go` (Herkunft von
  `FileImports.Layer`), `internal/cli/cli.go` (Ort des Auflösungs-Hinweises)
- Tests: `internal/hexagon/core/target_by_file_test.go`, `internal/cli/cli_target_by_file_test.go`,
  `TestTargetByFile` in `internal/adapter/driven/config/config_test.go`

**Geltungsbereich der Messungen:** (a) `make test` (Exit 0), `make lint` (Exit 0, 0 issues), `make arch-check`
(Exit 0) auf dem unveränderten Commit; Ausgabe jeweils in eine Datei, Exit-Code getrennt gelesen.
(b) **17 Mutationen am Code** (je eine Datei, eine Stelle, danach `git checkout -- <Datei>`; Working Tree am Ende
sauber, `git status --short` leer) und **1 Mutation an der Testtabelle** (Zeile 11); jede mit `make test`
gefahren, die rote Meldung genannt, nicht nur der Exit-Code. Die Mutationen decken die Sätze der ADR-Entscheidung
Punkte 1–4; sie sind **nicht** der Katalog des Implementers (der steht erst in der Closure-Notiz). (c) Zeilen-Zuordnung
Tabelle → Test **zweimal verschieden** gezählt: einmal aus den Testnamen (Tabelle in `target_by_file_test.go`, CLI-
und Decoder-Tests), einmal aus der ADR-Tabelle Zeile für Zeile. Ergebnis beider: 23 von 23 Zeilen haben einen
Test (17 in der Kerntabelle — Zeilen 1, 2, 3, 5–11, 13–19 —, Zeile 4 im CLI-`exclude`-Fall, Zeile 12 im CLI-Java-Fall,
Zeile 20 im CLI-Regeltest, Zeilen 21–23 im Decoder-Test). **Nicht** gemessen: Overlay-Messung an Konsumenten-
Konfigurationen (Sache der Closure-Notiz), Konsumenten-Bestand, Verhalten auf Sprachen außer Kotlin/Java im
Scan (die CLI-Tests fahren Kotlin und Java).

## Findings

### F-1 — ADR-0054 Zeile 11: die als „am Image gemessen“ ausgewiesene Spalte „ohne Schalter“ ist falsch; Test und ADR widersprechen sich

- `kategorie`: HIGH
- `quelle`: `ADR-0054` Kopf der Beispieltabelle („Die Spalte *ohne Schalter* ist am Image **gemessen**“) und
  Konsequenzen (drittes Glied: „… die Deklarationsreihenfolge entscheidet erst bei Gleichstand (Zeile 11), nicht
  der längste Präfix, der irgendwo im Kandidaten steht“); `AGENTS.md` §3.4-Geist („nachweislich falsche
  Tatsachenbehauptung“, Klassifikation des Skills); Mess-Regel *Zusage nennt den Lauf*
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:98` (Zeile 11: `app` | `app`);
  `internal/hexagon/core/target_by_file_test.go:68-69` (Zeile 11: `off` = `""`, `on` = `"app"`);
  `internal/hexagon/core/rules.go:1237-1259` (`shadowedByWildcardGlob`)
- `befund`: Die ADR sagt für „zwei Globs gleicher literaler Kopflänge (`app/**/internal/**` und `app/**`), `app` zuerst
  deklariert“ ohne Schalter `app`. Der Code liefert **extern**: `layerOfCand` wählt `app` (Kopf 3), und
  `shadowedByWildcardGlob` zieht die Zuordnung zurück, weil Kopf (`app`, 3) und Tail (`internal`) im Kandidaten stehen und
  `len(head) >= bestLen` gilt. Der Test hat den Wert still auf `""` gesetzt; ADR, Spezifikation-Absatz und Handbuch
  wurden nicht angeglichen, der Commit-Text nennt die Abweichung nicht. **Adversarisch gegengeprüft:** Setzt man in der
  Testtabelle `off` für Zeile 11 auf `"app"` (die ADR-Fassung), wird `TestTargetByFile_Table/11_equal_literal_head,_app_declared_first`
  rot: `ohne Schalter: got "" err <nil>, want "app"`. Folge für den Konsequenz-Satz: Zeile 11 zeigt als Änderung
  *extern → `app`* (ein neu beurteilter Import), nicht *Präfix-Reihenfolge → Deklarationsreihenfolge*; keine Tabellenzeile
  belegt einen Fall, in dem ohne Schalter eine andere zutreffende Schicht gewinnt als mit — die Aussage „drei Fälle ändern
  sich zusätzlich“ trägt für das zweite Glied nur als Behauptung. (Der Vorläufer-Report maß „Zeile 11“ der **alten**
  Nummerierung — `**` am Anfang —; die neue Zeile 11 ist nach dem Review hinzugekommen und nie gemessen worden.)
- `verifizierbar`: ja — `make test` mit `off: "app"` in Zeile 11; Lesen von `shadowedByWildcardGlob`.
- `klasse`: Spalte als gemessen ausgewiesen, Wert weicht vom Code ab

### F-2 — Die Auflösungs-Diagnose liest `targetLayer` (ADR-0054 Punkt 5), aber nichts macht ihr Ausbleiben rot; der Testkommentar sagt mehr zu

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Entscheidung Punkt 5 („… die Auflösungs-Diagnose, geht dafür durch `targetLayer`“), Tabellenzeile
  12 („ohne Schalter: Hinweis ‚0 von 1 Import-Symbolen lösen auf‘“); `.harness/skills/reviewer.md` *Bedingung ohne Mutation*;
  Mess-Regel *Ein Testkommentar sagt nicht mehr zu, als seine Assertion prüft*
- `pfad`: `internal/hexagon/core/rules.go:603-629` (`LayerResolutions`, ruft `targetLayer` mit `m.Resolution[f.Language]`);
  `internal/cli/cli.go:285` (Hinweis auf stderr); `internal/cli/cli_target_by_file_test.go:105-125`
  (`TestTargetByFile_Java`, Kommentar: „without it the notice says 0 of 1 symbols resolve“)
- `befund`: **Mutation:** `LayerResolutions` ruft `targetLayer` mit einer `ResolutionConfig` ohne `TargetByFile` (Diagnose
  ignoriert den Schalter) → `make test` Exit 0, kein Test rot. Der Java-Test verwirft `stderr` (`code, out, errs`, nur
  `code`/`out` geprüft) und behauptet im Kommentar den Hinweis ohne Schalter; mit Schalter prüft er nur `wrong-direction`,
  nicht, dass der Hinweis **verschwindet**. Die Zusage des Vertrags (Diagnose liest die Datei-Schicht, Zeile 12) hat damit
  weder in der Tabelle noch im CLI-Test eine Assertion.
- `verifizierbar`: ja — Mutation wie beschrieben; `make test`.
- `klasse`: Bedingung des Vertrags ohne Test, der ihre Mutation rot macht; Testkommentar sagt mehr zu als die Assertion

### F-3 — „Eine Schicht neben ‚keiner‘ ist nicht entscheidbar“ (ADR Punkt 3, Spezifikation) hat keine Zeile und keinen Test

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Punkt 3 („auch eine Schicht neben `""`“), Fitness Function („je Bedingung eine Mutation“);
  `SPEC-RULE-001` Absatz „Zielschicht aus der gefundenen Datei“ („auch einer Schicht neben ‚keiner‘“);
  `.harness/skills/reviewer.md` *Bedingung ohne Mutation*
- `pfad`: `internal/hexagon/core/rules.go:1057-1073` (`carrierLayer`, `len(set) != 1`);
  `internal/hexagon/core/target_by_file_test.go:36-85` (Kerntabelle)
- `befund`: **Mutation:** in `carrierLayer` vor `len(set) != 1` den Eintrag `""` aus einer zweielementigen Menge entfernen
  (aus `{"", X}` wird `X`, die Datei außerhalb jeder Schicht fiele aus der Entscheidung) → `make test` Exit 0, kein Test rot.
  Die Zeilen 15/15b/17 prüfen zwei **benannte** Schichten, Zeile 6 prüft die Menge `{""}`; der gemischte Fall, den
  ADR, Spezifikation und Handbuch („… auch eine Schicht neben ‚keiner‘“) ausdrücklich nennen, hat keine Fixture.
- `verifizierbar`: ja — Mutation wie beschrieben.
- `klasse`: Bedingung des Vertrags ohne Test, der ihre Mutation rot macht

### F-4 — „Der von einer Datei getragene Kandidat vor dem über Präfix aufgelösten, unter gleichen der früheste“ ist nur auf `layerOfTarget`-Ebene geprüft; die Wahl des Kandidaten bleibt ungeprüft

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Punkt 4 letzter Satz; `SPEC-RULE-001` („der von einer Datei getragene vor dem über Präfix aufgelösten,
  unter gleichen der früheste“); Zeile 18 („… früheste Kandidatin“); `.harness/skills/reviewer.md` *Bedingung ohne Mutation*
- `pfad`: `internal/hexagon/core/rules.go:1168-1170` (`case n > bestLen`); `internal/hexagon/core/target_by_file_test.go:97-111`
  (die Tabelle liest nur die erste Rückgabe `_`-verworfen: `got, _, err := targetLayer(…)`) und `:122-137`
  (`TestLayerOfTarget_FileEvidence`)
- `befund`: **Mutation:** `case n > bestLen` → `case n >= bestLen` (bei Gleichstand gewinnt der **späteste** Kandidat) →
  `make test` Exit 0. Die Tabelle wertet nur die Schicht aus; der Kandidat (zweiter Rückgabewert), den `lateral`,
  `lateralSlice` und `portLocality` lesen, hat in Zeile 18 und sonst keine Assertion. `TestLayerOfTarget_FileEvidence`
  fängt `fileEvidence` selbst (Mutation `return l, 0` → rot), nicht aber, dass `targetLayer` den getragenen Kandidaten
  tatsächlich behält. Die `>`-Stelle ist Bestand (die Mutation ist auch ohne Schalter grün) — neu ist der Satz der ADR, der
  sie für getragene Kandidaten zusagt.
- `verifizierbar`: ja — Mutation wie beschrieben.
- `klasse`: Bedingung des Vertrags ohne Test, der ihre Mutation rot macht

### F-5 — Formatierung: vier Stellen weichen von der gofmt-Ausrichtung ab, und kein Gate fängt es

- `kategorie`: LOW
- `quelle`: Konvention (Go-Standardformat); `.golangci.yml` führt keinen Formatter, `Makefile`/`Dockerfile` keinen
  Format-Lauf
- `pfad`: `internal/hexagon/core/model.go:107` (`TargetByFile bool    // …` zwischen ausgerichteten Feldern);
  `internal/adapter/driven/config/config.go:74` (`TargetByFile yaml.Node` …); `internal/adapter/driven/config/config_test.go`
  (`"ohne mode": {` in der Map neben kürzeren Schlüsseln); `internal/cli/cli_target_by_file_test.go:118-119` (Map-Literal
  mit abweichenden Leerzeichen)
- `befund`: Die neuen Felder sind länger als die Spaltenbreite des bestehenden Blocks und nicht neu ausgerichtet; die
  übrigen Felder der Struktur stehen weiter in der alten Breite. `make lint` ist grün (0 issues), weil kein Formatter
  aktiv ist.
- `verifizierbar`: ja (Formatter-Lauf im Container; es gibt dafür kein `make`-Target)
- `klasse`: Format-Abweichung ohne Sensor

### F-6 — Zwei Kommentare beschreiben nur noch die Präfix-Route

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §3.7 (Kopplung / Rang-Zeiger)
- `pfad`: `internal/hexagon/core/rules.go:1136-1150` (Doc von `targetLayer`: „… by testing whether a layer glob's path prefix
  occurs in the resolved candidate … Per candidate the most specific (longest) matching prefix wins“);
  `internal/hexagon/core/rules.go:694-700` (Doc von `anyCandHitsGlob`: „It deliberately uses layerOfCand, the same
  attribution the rules use“)
- `befund`: Mit `target_by_file` entscheidet die Schicht je Kandidat `layerOfTarget`, nicht mehr nur der längste Präfix;
  der Doc-Kommentar von `targetLayer` nennt die zweite Route und den Zeiger auf `layerOfTarget` nicht. Der von
  `anyCandHitsGlob` („dieselbe Zuordnung, die die Regeln benutzen“) stimmt nur ohne Schalter; dass die Grenz-Diagnose
  bewusst bei `layerOfCand` bleibt, sagt die ADR (Punkt 5), der Code-Kommentar nicht.
- `verifizierbar`: nein (Urteil über Text)
- `klasse`: Kommentar beschreibt nur eine von zwei Routen

### F-7 — Testlesbarkeit: ein Zeilenname trifft seine Fixture nicht, ein Zweig hat keine Zeile, tote Anweisung im Regeltest

- `kategorie`: LOW
- `quelle`: Mess-Regel *Ein Testkommentar sagt nicht mehr zu, als seine Assertion prüft*
- `pfad`: `internal/hexagon/core/target_by_file_test.go:41-42` (Zeile „3b phantom, two roots: no real candidate, prefix“);
  `internal/cli/cli_target_by_file_test.go:89` (`strings.Replace(tbfCfg, "  persistence: [\"adapters/persistence/**\"]\n", "  persistence: [\"adapters/persistence/**\"]\n", 1)`)
- `befund`: In 3b hat der Kandidat der ersten Root ein existierendes Elternverzeichnis (`…/app/api/`), liegt also auf
  `strength` 1 und überlebt `filterReal` als schwacher Kandidat; „no real candidate“ (der `best == 0`-Zweig, `filterReal`
  gibt `nil`) wird von keiner Zeile erreicht. Die Zeile läuft grün über denselben Weg wie 3a. Im Regeltest ersetzt eine
  `strings.Replace` die Zeichenkette durch sich selbst (wirkungslos).
- `verifizierbar`: ja — Lesen; `make test` bleibt bei Entfernen der `Replace`-Zeile unverändert.
- `klasse`: Zeilenbeschreibung trifft die Fixture nicht

### F-8 — CHANGELOG nennt die folgenreichste Änderung nicht: den neuen Exit 2

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §6 Schritt 7 (CHANGELOG-Zeile gehört zum Slice, kuratierte Begründung); `ADR-0054` Konsequenzen
  (erstes Glied, Zeile 19)
- `pfad`: `CHANGELOG.md:11-17` (Eintrag unter `[Unreleased]` → `Added`)
- `befund`: Der Eintrag nennt als Nebenwirkung die Datei in keiner Schicht (extern) und die Deklarationsreihenfolge bei
  Gleichstand, **nicht** dass ein Scan mit dem Schalter mit Exit 2 enden kann, der ohne ihn grün war. Handbuch, ADR und
  Spezifikation nennen es; der CHANGELOG ist die Stelle, die ein Konsument beim Heben des Pins liest.
- `verifizierbar`: nein (Urteil über Text)
- `klasse`: Folge für Konsumenten in einer Fassung der Dokumente genannt, in einer nicht

### F-9 — Handbuch: Importe in eine Mittel-`**`-Schicht sind „beurteilt“, aber `lateral`-Untereinheit, `lateral-slice` und `port-locality` bleiben dafür blind

- `kategorie`: INFO
- `quelle`: `ADR-0054` Punkt 5 (zweiter Satz: der Kandidatenpfad, den die lateralen Regeln und `port-locality` über wörtliche
  Präfixe lesen, ist **nicht** geändert); `SPEC-RULE-001` („unverändert bleiben der Kandidatenpfad …“)
- `pfad`: `docs/user/benutzerhandbuch.md:1226-1230` („Importe in eine Schicht, die nur ein solcher Glob beschreibt, werden
  beurteilt“); `internal/hexagon/core/rules.go:752-765` (`portScope`: `segIndex(cand, globPrefix(g))`, das Präfix trägt das
  Wildcard), `:1533-1550` (`adapterSeg`)
- `befund`: Spezifikation und ADR benennen die Grenze; das Handbuch (Rang 6, was ein Konsument liest) sagt „beurteilt“,
  ohne dass `port-locality` und die Untereinheit der lateralen Regel für eine `…/ports/**`-Schicht mit `**` in der Mitte —
  das ADR-0028-Beispiel — weiter nichts melden. Kein Widerspruch zum Vertrag, eine Lücke im Nutzer-Stratum. Hinweis ohne
  erwartete Aktion im Slice; Zuständigkeit Planner.
- `verifizierbar`: nein
- `klasse`: Grenze steht im Vertrag, nicht im Nutzer-Stratum

### F-10 — Zwei nicht benannte Randfälle der Kandidaten-Auswahl

- `kategorie`: INFO
- `quelle`: `ADR-0054` Punkt 3/4 und Zeile 22
- `pfad`: `internal/hexagon/core/rules.go:1154-1171` (`targetLayer`: `case l == ""`);
  `internal/adapter/driven/config/config_test.go` (`TestTargetByFile`, Zeile 22)
- `befund`: (a) Liegt von zwei Kandidaten einer im Scan in **keiner** Schicht (`""`, extern) und der andere in `X`, ist das
  Ergebnis `X` ohne Exit 2 — die bestehende Regel („`""` trägt nichts bei“), jetzt auf wirkliche Schichten angewandt; die
  ADR nennt den Fall nicht. (b) Zeile 22 (`fixed-root` nur mit `package_base`, ohne `roots`) ist nur als **Decoder**-Fall
  getestet; ein Scan mit leerer Root-Liste und Schalter hat keinen Test. Beides ohne Befund im Code, beides ohne Zeile.
- `verifizierbar`: ja (Probe-Baum), nicht ausgeführt
- `klasse`: Randfall der Auswahlregel nicht benannt

### F-11 — Commit-Text: „24 Zeilen“ und „18 Mutationen, alle rot“

- `kategorie`: INFO
- `quelle`: Mess-Regel *Zusage nennt den Lauf*
- `pfad`: Commit `7ff232d6`, Message („Tests: ADR-Tabelle (24 Zeilen) … 18 Mutationen, alle rot“)
- `befund`: Die ADR-Tabelle hat 23 Zeilen; die Testtabelle hat 21 Einträge (davon 3 Zusatzzeilen 5b/14b/15b) plus CLI- und
  Decoder-Fälle. Der Mutationskatalog ist im Repo noch nicht niedergelegt (Closure-Notiz offen), die Aussage „alle rot“
  ist hier nicht prüfbar; drei der 17 Mutationen dieses Laufs (F-2, F-3, F-4) blieben grün. Hinweis an die Closure: Der
  Katalog gehört dorthin, mit der roten Meldung je Mutation.
- `verifizierbar`: nein
- `klasse`: Zählung in der Commit-Message trägt nicht

## Mutations-Protokoll (Geltungsbereich: die Sätze der ADR-Entscheidung Punkte 1–4; `make test`, je Mutation einzeln)

| Mutation | Satz der ADR | Ergebnis |
|---|---|---|
| A: `carrierLayer` ohne Stufe 3 (`declCarriers`) | Punkt 2 Stufe 3 | rot: Zeilen 13, 14b, 16 |
| B: `carrierLayer` ohne Stufe-2-Rückfall | Punkt 2 Stufe 2 | rot: Zeile 14, `TestTargetByFile_Java` |
| D: `len(set) != 1` → `== 0` (mehrere Schichten: irgendeine) | Punkt 3 nicht entscheidbar | rot: Zeilen 15, 17 |
| E: Schicht `""` zählt als „kein Träger“ | Punkt 3 extern | rot: Zeile 6 |
| F: `""` aus der Menge löschen, dann zählen | Punkt 3 extern | rot: Zeile 6 |
| **F2: `{"", X}` → `X`** | Punkt 3 „auch neben `""`“ | **grün (F-3)** |
| G: `fileEvidence` → 0 | Punkt 4 | rot: `TestLayerOfTarget_FileEvidence` |
| **P: `n > bestLen` → `>=`** | Punkt 4 „der früheste“ | **grün (F-4)** |
| I: Paket-Import-Wächter (`HasSuffix "/"`) entfernt | Punkt 3 ohne Träger | rot: Zeile 5b |
| L: Schalter-Prüfung in `layerOfTarget` immer wahr | Punkt 6 ohne Schlüssel unverändert | rot: mehr als ein Dutzend Tests (Auswahl: Zeilen 1, 6, 7; CLI-Fälle; Bestands-Tests der Mehr-Wurzel-Auflösung) |
| **H: Diagnose ohne Schalter** | Punkt 5 Diagnose | **grün (F-2)** |
| Q: `cycle`-Kanten ohne Datei-Index | Punkt 5 `cycle` | rot: `TestTargetByFile_Rules`, zwei Bestands-Zyklus-Tests |
| R: `import-unlisted` ohne Datei-Index | Punkt 5 `import-unlisted` | rot: `TestTargetByFile_Rules` |
| J2: `true` nur bei `mode == path` verboten | Punkt 1 | rot: `TestTargetByFile` (relative) |
| N: Decoder bekommt immer `fixed-root` | Punkt 1 | rot: `TestTargetByFile` |
| J, K: `mode == ""` zusätzlich erlaubt / verboten | Punkt 1 fehlender `mode` | grün, **äquivalent**: `resolutionEntry` setzt leeres `mode` vor dem Decoder auf `path` |
| Tabelle: Zeile 11 `off` → `"app"` (ADR-Wert) | Beispieltabelle | rot (F-1) |

Zusammen: 17 Code-Mutationen — 12 rot, 3 grün (H, P, F2), 2 äquivalent (J, K).

## Negativbefunde

- **(1) Trägt der Code jeden Satz der ADR-Entscheidung?** Geprüft, ohne Befund außer F-2 bis F-4:
  Träger-Menge Stufe 3 vor Stufe 2 (`carrierLayer`: `declCarriers`, sonst `fileCarriers`; die Stufen stimmen mit `strength`
  überein — `decls` und `declCarriers` werden an derselben Stelle gefüllt, `stripped` und `fileCarriers` über dieselbe
  `stripExt`); eine Schicht → sie; keine Schicht → extern (Zeile 6, Mutationen E/F rot); mehrere → Präfix-Auflösung ohne
  Exit 2 und ohne Hinweis (Zeilen 15/17; der Zweig erzeugt in `carrierLayer` keinen Fehler); kein Träger / Paket-Import /
  Phantom → unverändert samt Rückzug (Zeilen 3, 5, 5b); Exit 2 als Folge der neuen Eingabe (Zeile 19, `TestTargetByFile_Ambiguous`,
  Ohne-Schalter-Hälfte Exit 0); Dekoder-Strenge: unzitiert, jede Schreibweise von `true`/`false`, `null`/leer/`yes`/Liste/Alias/erzwungener
  Tag → Fehler, `true` nur bei `fixed-root` (`ohne mode` mit der Meldung `target_by_file: true braucht mode fixed-root`),
  `roots` nicht nötig (Zeile 22); `decodeBoolSwitch` ist ein reiner Auszug der bisherigen `decodeStrict`-Prüfung, deren
  Tests unverändert grün sind.
- **(1b) Andere Leser einer Zielschicht — vergessen?** Geprüft, ohne Befund. Alle Leser der Schicht laufen über `targetLayer`:
  `ruleFor` via `importTarget` (alle Regeln in `connectivityRule`/`impurityFinding`), `collectEdges` (`cycle`) via
  `importTarget`, `layerListFindings` (`import-unlisted`) via `importTarget`, `LayerResolutions` (Diagnose) direkt. Die
  Aufrufer von `layerOfCand` außerhalb von `targetLayer` sind `anyCandHitsGlob` (Grenz-Diagnose, nur Konfiguration, vom
  Vertrag als unverändert genannt, F-6 zum Kommentar) und die Präfix-Leser `sliceOf`/`portScope`/`appTreeContains`/`adapterSeg`
  (der vom Vertrag genannte Kandidatenpfad). `implements` liest `FileImports.Layer` der deklarierenden Datei, Build-Kanten
  (`importTarget`, `imp.Pre`) gehen über `LayerOf` — beides im Vertrag als unverändert genannt und im Code so. Ein
  zusätzlicher Leser, den der Vertrag vergaß, wurde nicht gefunden (`grep` über `layerOfCand`, `LayerOf(`, `segIndex(`,
  `targetLayer(`, `importTarget(`).
- **(2) Spezifikation/Lastenheft/Handbuch/CHANGELOG ↔ Code:** geprüft; außer F-1 (Zeile 11 der ADR), F-8 und F-9 ohne
  Befund. Die Sätze im `SPEC-RULE-001`-Absatz (Träger-Stufen, einer/keiner/mehrere, ohne Träger unverändert, Mehrdeutigkeit
  auf Eingabe, „der von einer Datei getragene vor dem über Präfix aufgelösten“, Leserliste, unveränderte Leser, Grenzen)
  stimmen mit `carrierLayer`/`layerOfTarget`/`targetLayer` überein. `SPEC-CONF-001`/Lastenheft nennen `target_by_file` in der
  Schlüssel-Aufzählung (der Vorläufer-Befund F-7 ist behoben). Kein Spec-Stratum nennt ADR, Slice oder Welle in den neuen
  Absätzen (Mustersuche über `ADR-`/`slice-`/`welle-`). ADR-0054 bleibt `Proposed` (`AGENTS.md` §3.5); die Änderung „4 → 3“ an
  der Zahl der `fixed-root`-Konfigurationen steht in einer `Proposed`-ADR und ist zulässig; die Zahl selbst ist in diesem
  Lauf nicht nachgemessen.
- **(3) Tabellenzeilen 1–23 gegen Tests:** siehe Geltungsbereich (c); jede Zeile hat einen Test. Die Spalte „ohne Schalter“
  der Kerntabelle ist in 17 Zeilen gegen den Code grün; Zeile 11 ist F-1. Zeilen, deren Ergebnis von der Bedingung nicht
  abhängt: keine gefunden (die Mutationen A, B, D, E, G, I, L töten je mindestens eine Zeile).
- **(4) Determinismus (AC-QA-01):** geprüft, ohne Befund. `newFileIndex` und `addCarrier` bauen nur Mengen (kein Iterieren,
  kein Anhängen in Map-Reihenfolge); `carrierLayer` iteriert über `layerSet` **nur** bei `len(set) == 1` — der Rückgabewert
  hängt nicht von der Iterationsreihenfolge ab; `targetLayer` iteriert über die geordnete Kandidatenliste von `resolveImport`
  (Root-Reihenfolge); `LayerResolutions` sortiert die Ausgabe wie vorher. Die Reihenfolge der Eingabedateien ändert keine
  Menge (Mengen-Vereinigung).
- **(5) Kommentare nach `AGENTS.md` §3.7 im neuen Code:** geprüft; `fileIndex`-Felder, `layerSet`, `carrierLayer`,
  `fileEvidence`, `layerOfTarget`, `decodeTargetByFile`, `decodeBoolSwitch`, das `ResolutionConfig`-Feld und die YAML-Feld-Zeile
  tragen Zusage, Kopplung oder Grenze im Indikativ, keine Chronik, keine verworfene Alternative. Ausnahme: F-6 (zwei
  bestehende Kommentare, die der Diff nicht anfasst, aber unvollständig macht).
- **Hard Rules `AGENTS.md` §3.1–§3.3, §3.5, §3.6:** geprüft, ohne Befund (kein Host-Toolchain-Aufruf — alle Läufe über `make`
  und Docker; keine `//nolint`; kein Move; ADR bleibt `Proposed`; keine Gate-Lockerung — Coverage-Schwelle und Lint-Profil
  unberührt, `make lint` 0 issues, `make arch-check` Exit 0).
- **Traceability (`AGENTS.md` §5):** geprüft, ohne Befund — der Commit nennt `slice-235`, `AC-FA-CONF-001`, `ADR-0054`;
  ein Commit, ein Gegenstand.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Spalte als gemessen ausgewiesen, Wert weicht vom Code ab · Bedingung des Vertrags ohne
Test, der ihre Mutation rot macht · Testkommentar sagt mehr zu als die Assertion · Format-Abweichung ohne Sensor ·
Kommentar beschreibt nur eine von zwei Routen · Zeilenbeschreibung trifft die Fixture nicht · Folge für Konsumenten in
einer Fassung genannt, in einer nicht · Grenze steht im Vertrag, nicht im Nutzer-Stratum · Randfall der Auswahlregel nicht
benannt · Zählung in der Commit-Message trägt nicht

## Verdikt

**Merge-blockierend:** ja, bis F-1 geklärt ist. Der Code trägt die Sätze der ADR-Entscheidung — alle Leser einer
Zielschicht laufen über den einen Einstieg, die Träger-Stufen stimmen mit `strength` überein, der Dekoder ist streng,
Determinismus und Hard Rules sind ohne Befund. Offen ist **Vertrag gegen Code in Zeile 11**: Die ADR weist die Spalte als
gemessen aus und trägt einen Wert, den der Code nicht liefert; der Test wurde still angepasst. Vor `Accepted` ist zu entscheiden,
welche Seite gilt — der Code folgt hier dem bestehenden Rückzug aus `ADR-0028`, die ADR-Zeile (und der Konsequenz-Satz zum
zweiten Glied) ist die abweichende Seite. F-2 bis F-4 sind drei Bedingungen des Vertrags ohne Mutation (Diagnose,
„Schicht neben keiner“, Auswahl des Kandidaten) und vor der Closure zu schließen; F-5 bis F-8 sind Nachzug ohne
Auswirkung auf das Verhalten.

**Übergabe:** Findings an den Implementer; **Verdikt-Bedarf beim Architect** für F-1 (ADR-Zeile 11 angleichen oder den Code
gegen den Vertrag ändern — die Entscheidung berührt die Aussage „drei Fälle ändern sich zusätzlich“). Ein Rollen-Widerspruch
besteht nicht; der Konflikt-Pfad ist nicht ausgelöst. Dieser Report ist Lauf-Beleg, keine Verifikation — DoD-/Spec-Konformität
prüft der Verifier separat (Modul 11).
