# Review-Report: slice-232 — 2026-12-31

**Review-Art:** Code — unabhängiger Lauf in frischem Kontext, kein Selbst-Review. Geprüft gegen Plan,
Vertrag (`ADR-0055`, Lastenheft, Spezifikation) und Hard Rules.

**Gegenstand:** Commit `006344eb`; Plan `slice-232`, Welle `welle-21`.

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-232`, Folge-Plan `slice-233`, Report zu `slice-231`
- `AC-FA-CONF-003`; `SPEC-RULE-001`, `SPEC-CONF-001`, `SPEC-CLI-001`, `SPEC-DET-001`; `ADR-0055`
- `AGENTS.md` §3, `.harness/skills/reviewer.md`
- Code und Tests des Commits, dazu `importTarget`, `layerMatches`, `CycleFindings`, `Shapes` (Extraktion)

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Bei Build-Kanten bleibt nach der Entdoppelung **nicht** der Befund des zuerst deklarierten Eintrags. `EvaluateBuild` entdoppelt die von `Evaluate` bereits sortierte Liste, und die Sortierung führt die Kennung vor dem Symbol: es bleibt die alphabetisch kleinste Kennung. Die Spezifikation nennt Build-Kanten in genau diesem Satz. Gemessen: zwei `tech`-Einträge mit demselben Muster `org.sql` und derselben Zone, der erste `substring` mit `id: Z-first`, der zweite `regex` mit `id: A-second`; eine Zeile mit `org-sql:x:1` und `org.sql:x:1` ergibt `[id=A-second …]` statt `Z-first`. Hat nur der erste eine `id`, steht `id=-` da. Der Funktionskommentar beschreibt die abweichende Regel als gewollt; der Test prüft nur einen Eintrag. Der Fall ist selten (gleiche Meldung aus zwei Einträgen auf einer Zeile), die Zahl der Befunde stimmt. | `SPEC-RULE-001` (*Kennung*), `ADR-0055` Punkt 3 | `internal/hexagon/core/build.go:208-219`; `spec/spezifikation.md:627-629` | ja — der genannte Baum als Test | Code widerspricht Vertragssatz |
| F-2 | MEDIUM | Vier Bedingungen haben keinen Test, der ihren Wegfall bemerkt; jede Mutation lief mit `make test` **grün**: (a) `tech-leak` verliert seine Zielschicht (Feld-Tabelle: „Zielschicht“) — kein Test hat einen `tech-leak` mit Ziel in einer Schicht; (b) `tech-leak` in der Composition Root verliert seine Quellschicht — die einzige Testdatei dort liegt in keiner Schicht; (c) `cycle` nennt die **letzte** statt der zweiten Schicht als Ziel — der Testzyklus hat nur zwei Schichten, dort sind beide dieselbe; (d) `AssignIDs` läuft **vor** `CoverageFindings` und `RootFindings` — `rule_ids` auf `layer-unassigned` und `root-unmatched` wirkt dann nie. Am unveränderten Stand ist das Verhalten in (a), (b), (c) und für `layer-unassigned` in (d) richtig (gemessen). | `ADR-0055` Punkt 1 und Fitness Function („je Bedingung eine Mutation“) | `internal/hexagon/core/ruleids_test.go:48-151`; `internal/hexagon/core/rules.go:49`, `:150`; `internal/hexagon/core/cycles.go:83`; `internal/cli/cli.go:222` | ja — die vier Mutationen | Bedingung ohne Mutation |
| F-3 | LOW | Die Fitness Function verlangt den Klartext **ohne** Kennung samt aller sieben Hinweise gegen eine eingefrorene Ausgabe von `v0.27.0`. Einen solchen Test gibt es nicht: `TestRuleIDs_EveryLine` vergleicht den neuen Stand mit sich selbst, und eine Änderung, die beide Läufe trifft, bliebe dort unbemerkt. Der Plan nennt den Test nicht; `slice-233` nennt nur einen „gegen den heutigen Wortlaut“. Die Eigenschaft selbst hält (siehe Messungen). | `ADR-0055` Fitness Function; `AC-FA-CONF-003` Boundary (ohne Kennung) | `internal/cli/cli_ruleids_test.go` (`TestRuleIDs_EveryLine`) | ja — Suche nach der eingefrorenen Ausgabe | Zusage weiter als ihre Durchsetzung |
| F-4 | LOW | Ein YAML-Alias wird vertragsgemäß abgelehnt, die Meldung nennt aber den falschen Fehler. `id: *k` ergibt `id "k" ungültig (String der Form [A-Za-z0-9][A-Za-z0-9._:/-]*)`: `k` ist der Alias-Name, erfüllt die genannte Form und ist nicht der Wert. Ebenso `from: *a` mit „muss ein nicht leerer String sein“. Dass ein Alias nicht zählt, sagt nur die Spezifikation, das Handbuch nicht. | `AC-FA-CONF-003` Negative („Meldung, die Eintrag und Fehler nennt“) | `internal/adapter/driven/config/config.go:180-185`, `:234` | ja — `id: *k` an `constructs` | Fehlermeldung nennt falsche Ursache |
| F-5 | LOW | Das Handbuch beschreibt die Form der Kennung unvollständig: „String aus Buchstaben, Ziffern und `. _ : / -`“. Dass das **erste** Zeichen Buchstabe oder Ziffer sein muss, fehlt, und Umlaute sind nicht ausgeschlossen. Gemessen: `id: "-x"` endet mit Exit 2, nach dem Satz wäre es gültig. | `SPEC-CONF-001` | `docs/user/benutzerhandbuch.md:1038-1039` | ja — `id: "-x"` | Doku enger oder weiter als das Verhalten |
| F-6 | LOW | Zwei in diesem Commit neu gefasste Kommentare begründen im Konjunktiv über die verworfene Alternative: „without the later keys their order would depend on the input ordering“ und „with a non-total key the unstable sort.Slice would order those siblings by chance“. Beide tragen daneben eine Zusage (die Totalordnung), und der Halbsatz stand schon vorher da; darum nicht HIGH. | `AGENTS.md` §3.7 | `internal/hexagon/core/model.go:235-241`; `internal/hexagon/core/rules.go:366-370` | nein | Kommentar beschreibt verworfene Alternative |

## Messungen

Image `a-check:dev` aus `make build` am Gegenstand gegen `v0.27.0`, `linux/amd64`, ohne Netz.
Mutationen in Kopien, je `make test`.

| Lauf | Ergebnis |
|---|---|
| neun Konsumenten-Bäume mit ihrer `.a-check.yml`, unverändert | stdout, stderr und Exit-Code byte-gleich; acht mit Exit 0, einer mit Exit 2 in beiden Ständen. Alle **ohne** Befund — der Vergleich deckt hier nur Hinweise |
| vier dieser Bäume als Kopie, Kanten und Ausnahmen entfernt, `tech`-Zonen verbogen, `cycles: fail` | 1828, 314, 694 und 14226 Befunde, byte-gleich samt stderr. Gesehene Regeln: `app-impurity`, `core-impurity`, `cycle`, `lateral-adapter`, `tech-leak`, `wrong-direction` |
| eigener Baum mit doppelten `constructs`, zwei `shapes` auf einer Datei, `unused: fail`, `coverage: fail`, `composition_root: forbid` | byte-gleich ohne Kennung. **Nicht** verglichen: `implements`, `root-unmatched`, `import-unlisted`, `forbidden-construct`, `shape-differs`, die Port- und Slice-Regeln |
| zwei Bäume mit Kennungen, je fünf Läufe | stdout und stderr je byte-gleich |
| Zyklus über drei Schichten, `tech-leak` mit Ziel, `layer-unassigned`, je mit `rule_ids` bzw. `id` | `[id=Y quelle=a ziel=b]`, `[id=T quelle=b ziel=s]`, `[id=L quelle=- ziel=-]` |
| zwei `tech`-Einträge, eine Build-Zeile | F-1 |
| vier Mutationen aus F-2 | je Exit 0, `internal/cli` und `internal/hexagon/core` `ok` |
| YAML: Alias · Merge-Schlüssel in `rule_ids` · Merge-Schlüssel an `tech` · Anker am Wert · `!!str 7` · doppeltes `id` an `rule_ids` und an `tech` | Exit 2 (F-4) · Exit 2, unbekannter Schlüssel `<<` · lädt · lädt · Kennung `7` · je Exit 2 |

**Nicht** gemessen: `make gates`, `make verify`, `make image-test`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Feld-Tabelle gegen jede Stelle im Kern, die einen `Finding` baut: alle 19 Regeln; `port-impurity` in beiden Ursprüngen; `*-impurity` durch ein `tech`-Muster ohne Muster und ohne Kennung des Eintrags | geprüft, ohne Befund außer F-2 |
| Regelkatalog `ruleLayers` gegen Tabelle und ausgegebene Regelnamen; `from`/`to`-Verbote | geprüft, ohne Befund |
| Zuordnung: erster Eintrag, alle Felder, Eintrag vor `rule_ids`, Rückfall, leere Schicht, Schicht vor Rolle | geprüft, ohne Befund |
| Entdoppelung bei `shapes` (Eingabe in Deklarationsreihenfolge, vor dem Sortieren) und `root-unmatched` | geprüft, ohne Befund; Build-Kanten siehe F-1 |
| Totalordnung: jedes Feld nach der Meldung im Test einzeln entscheidend; Reihenfolge wie `SPEC-DET-001` | geprüft, ohne Befund |
| Beispielzeilen 1 bis 12, 17 bis 22, 24, 25: jede hat einen Testfall mit dem Wert der ADR; Fehlerfälle prüfen Exit 2, leeres stdout und Meldung | geprüft, ohne Befund |
| Anhängsel: an jeder Zeile, hängt an der Konfiguration, `-` für leer, Schichtname mit Zeilenumbruch auf einer Zeile, Zählzeilen und Hinweise unverändert | geprüft, ohne Befund |
| Umbau von `ruleFor` und der Finding-Literale: Reihenfolge der Regeln und Meldungen unverändert | geprüft, ohne Befund |
| Handbuch §2 und §4, beide READMEs, CHANGELOG, `--print-config` (Unterschied zu `v0.27.0`: nur die drei Kommentarzeilen); Beispielblock des Handbuchs geladen, zweite Beispielzeile in Form und Werten nachgestellt | geprüft, ohne Befund außer F-5 |
| Hard Rules §3.1 bis §3.6: keine Inline-Suppression, Spec und ADR unberührt, kein Gate gelockert | geprüft, ohne Befund |
| Abgrenzung des Plans: kein `--format`, keine Vertragsänderung | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 4 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Code widerspricht Vertragssatz · Bedingung ohne Mutation · Zusage weiter
als ihre Durchsetzung · Fehlermeldung nennt falsche Ursache · Doku enger oder weiter als das Verhalten ·
Kommentar beschreibt verworfene Alternative

## Verdikt

**Blockierend:** nein im Sinn der HIGH-Liste; F-1 und F-2 sind vor dem Abschluss zu klären. `ADR-0055` ist
unveränderlich und die Spezifikation nennt Build-Kanten ausdrücklich, F-1 trifft darum den Code.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure
§7. Der Report ersetzt keine Verifikation — DoD und Spec prüft der Verifier separat.
