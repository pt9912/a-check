# Review-Report: slice-242 — 2026-12-02

**Review-Art:** Plan — unabhängiger Lauf (frischer Kontext, kein Selbst-Review). Geprüft wird der
Vertrag (Lastenheft, ADR, Spezifikation, CHANGELOG) gegen den Slice-Plan mit seiner Plan-Änderung,
gegen ADR-0029, die Hard Rules und gegen den Code, der die Abdeckungs-Diagnose und die
`resolution` heute erzeugt bzw. liest. Die Plan-Änderung (Lücke aus #14 nicht nachstellbar) ist mit
eigenen Bäumen gegen das Image `v0.24.0` (Digest aus dem Issue) und `a-check:dev` nachgemessen; die
Wirkung der neuen Schalter an den lokalen Checkouts von d-migrate und open-iam (nur gelesen).

**Gegenstand:** Commit `c0b7428` (slice-242, AC-FA-RULE-016, ADR-0052) — nicht gepusht,
`origin/main` steht bei `3b297b3`.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form.** Dieser Report friert ein; er zitiert Kennungen, nicht Adressen. Baseline-Stellen
> als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `c0b7428` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-242 (in `in-progress/`, §1 mit Plan-Änderung), Folge-Slice slice-243 (Plan,
  `open/`), Welle-Plan welle-19
- GitHub-Issue #14 (Volltext aus `gh issue view 14 --json`, nur gelesen)
- ADR-0052 (neu, Proposed), ADR-0029 (Accepted, Punkt 2 abgelöst), ADR-0046, ADR-0049 (Präzedenz
  Teil-Ablösung im Index)
- AC-FA-RULE-016 (neu), AC-FA-CONF-001, AC-FA-EXTRACT-002, AC-QA-02
- SPEC-CONF-001, SPEC-RULE-001, SPEC-CLI-001 (Stand 0.47.0)
- Code: `core.UncoveredFiles`, `Evaluate`, `ruleFor`/`directionRule`/`layerLabel`,
  `resolveImport`, `targetLayer`, `filterReal`, `fileIndex.strength`
  (`internal/hexagon/core/rules.go`); `BuildImports` (`internal/hexagon/core/build.go`); Verortung
  von `shape-unused` (`internal/hexagon/core/shapes.go`); `Run`, `scan`, `writeCoverageNotice`
  (`internal/cli/cli.go`); `Extract`, `fileImports`, `langFor`, `dirAction`
  (`internal/adapter/driven/extract/extract.go`), Exclude-Behandlung in `BuildEdges`
  (`gradle_kotlin.go`); `yamlResolution`, `resolutionEntry`, `cleanRoots`
  (`internal/adapter/driven/config/config.go`)
- `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als
  Rollen-Sequenz; `v6.13.0` · `templates/docs/plan/adr/NNNN-titel.template.md`
- Register: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`
- Benutzerhandbuch (Abdeckungs-Hinweis, `build_edges`), weil ADR-0052 auf es verweist
- Konsumenten (lokale Checkouts, nur gelesen): d-migrate, open-iam (Lauf auf einer Kopie ohne
  `build/`-Verzeichnisse, siehe F-13), b-cad (nur `.a-check.yml` gelesen)

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | `root-unmatched` vergleicht den `roots`-Eintrag nur nach Abschneiden abschließender `/` als Pfad-Präfix; die Auflösung, die denselben Eintrag heute liest, normalisiert ihn lexikalisch (`fileIndex.strength` über `path.Clean`, bei einer Wurzel der Segment-Treffer in `layerOfCand`). Ein Eintrag `./src/main/kotlin/dev/example` löst heute mit einer und mit zwei Wurzeln korrekt auf (gemessen: `core-impurity` gemeldet) und wäre nach dem Vertrag ein Befund `root-unmatched` — ebenso `src//main/…` oder `x/../src/…`. Die Geschwister-Schlüssel `build_edges.files` und `shapes.files` entfernen ein führendes `./` ausdrücklich, `roots` nicht. Damit trägt auch die Begründung der gewählten Option E („jeder Schalter meldet nur echte Lücken") nicht. | ADR-0052 Punkt 2 und §Verglichene Alternativen (E); SPEC-RULE-001 `root-unmatched`; SPEC-CONF-001 `resolution` | `spec/spezifikation.md:570`; `docs/plan/adr/0052-abdeckung-als-befund-opt-in.md:38-43`, `:69`; `internal/adapter/driven/config/config.go:581-597`; `internal/hexagon/core/rules.go:957-982`, `:1172-1179` | ja — Baum mit `roots: ["./src/main/kotlin/dev/example"]` (und mit zweiter Wurzel) gegen `a-check:dev`: Exit 1 mit `core-impurity`, also aufgelöst | Vertrag deutet eine Eingabe anders als der Code, der sie heute liest |
| F-2 | HIGH | Lastenheft („ein `roots`-Eintrag, unter dem keine Datei liegt, lässt jeden Import dorthin still extern bleiben") und ADR-0052 Kontext 2 („jeder Import, der nur über ihn auflösen würde, ist extern") gelten nur bei **≥ 2** `roots`, wo `filterReal` dateilose Kandidaten verwirft. Bei **einer** Wurzel wird nicht gefiltert, und der Kandidat trifft eine Schicht über den Segment-Abgleich: `roots: ["src/main/kotlin/dev/example"]` ohne jede Datei darunter, Schichten `domain/**`, `adapters/**` — der Import `dev.example.adapters.Db` löst auf `adapters` auf und ergibt `core-impurity`. | AC-FA-RULE-016 (Ergänzt); ADR-0052 §Kontext | `spec/lastenheft.md:615-617`; `docs/plan/adr/0052-abdeckung-als-befund-opt-in.md:20-23`; `internal/hexagon/core/rules.go:1023-1026`, `:1060-1100` | ja — Baum wie beschrieben gegen `a-check:dev`: Exit 1, `core-impurity: Kern importiert dev.example.adapters.Db` | Aussage über Code-Verhalten nur an einem Teil der Fälle geprüft |
| F-3 | HIGH | ADR-0052 §Konsequenzen: „Ein Verzeichnis ohne Datei der `languages`-Globs und ohne Build-Datei, die `build_edges` liest, sieht a-check nicht … Das ist dieselbe Grenze wie heute; **sie steht im Handbuch**." Das Benutzerhandbuch nennt diese Grenze heute nirgends (Abschnitt Abdeckungs-Hinweis und `build_edges` gelesen, Suche nach den Wendungen ohne Treffer); die Handbuch-Pflege steht erst in der DoD von slice-243. | Mess-Regel 5 (Zusage nennt ihren Träger); AC-QA-02 („Grenze wird ausgewiesen") | `docs/plan/adr/0052-abdeckung-als-befund-opt-in.md:76-78`; `docs/user/benutzerhandbuch.md:112-125`, `:972-990` | ja — Lesen des Handbuchs | Zusage verweist auf einen Träger, den es noch nicht gibt |
| F-4 | MEDIUM | Für `strict` sagt der Vertrag nur „ein Wert, der kein Wahrheitswert ist → Exit 2"; anders als bei `coverage` („auch ein leerer oder `null`") bleibt offen, ob `strict:` (leer) und `strict: null` Exit 2 oder „fehlend" sind, und ob YAML-1.1-Formen (`yes`/`on`, die `yaml.v3` beim Decodieren in ein `bool` annimmt) und ein zitiertes `"true"` als Wahrheitswert gelten. Ein naheliegendes Decoding in `bool` oder `*bool` macht `null` still zu „fehlend" — die Präzedenz `cycles` liest deshalb roh (`yaml.Node`). | SPEC-CONF-001 `resolution`; AC-FA-RULE-016 Negative | `spec/spezifikation.md:113` (Satz zu `strict`); `spec/lastenheft.md:648-650`; `internal/adapter/driven/config/config.go:67-72`, `:103` | nein — Urteil über eine Lücke im Text, kein Code vorhanden | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| F-5 | MEDIUM | ADR-0052 Punkt 3 ersetzt den Marker-Schlüssel durch `build_edges` und nennt das „einen zweiten Weg zur selben Aussage". Nicht als Konsequenz genannt: (a) `build_edges` kennt nur den Dialekt `gradle-kotlin` — Groovy-`build.gradle`, Maven `pom.xml` oder Marker anderer Ökosysteme deckt es nicht, der Wunsch (c) aus #14 ist ein generischer Marker; (b) wer `build_edges` nur für die Abdeckung einschaltet, bekommt zugleich die Kanten-Beurteilung der Build-Dateien (laut Handbuch werden die Kanten einer schichtlosen Build-Datei als `wrong-direction` aus `(ohne Schicht)` gemeldet), den Build-Hinweis und die fail-closed-Fälle beim Scan (Glob ohne Treffer, nicht zerlegbare Datei → Exit 2). Der Re-Evaluierungs-Trigger erfasst nur Module ohne jede gelesene Datei, nicht Projekte außerhalb von Gradle-Kotlin. | ADR-0052 §Entscheidung 3, §Konsequenzen, §Re-Evaluierungs-Trigger; AC-FA-EXTRACT-002 | `docs/plan/adr/0052-abdeckung-als-befund-opt-in.md:47-52`, `:72-80`, `:89-93`; `internal/cli/cli.go:171-175`; `docs/user/benutzerhandbuch.md:981-984` | ja — `scan` ruft `EvaluateBuild` über alle gelesenen Build-Dateien; Dialekt-Menge in SPEC-CONF-001 | Fehlende wesentliche Konsequenz einer ADR |
| F-6 | MEDIUM | Die Plan-Änderung aus slice-242 §1 (Korrektur entfällt, Marker entfällt) ist im Nehmer nicht nachgezogen: slice-243 verlangt in §2 weiter „Hinweis-Korrektur: importlose Dateien gezählt" und den Befund `module-undeclared`, nennt in §1 „Modul-Marker wie in slice-242 festgelegt", in §3 „Datei-Menge statt Kanten-Menge", in §4 „drei Opt-ins plus Korrektur" und in §6 ein Risiko zum Marker-Verzeichnislauf; die Zeile in welle-19 §4 nennt „Modul-Marker". Die DoD von slice-243 widerspricht damit dem Out-of-Scope von AC-FA-RULE-016. | `AGENTS.md` §6 Schritt 4 (Plan-Änderung vor dem Code); `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice (Adresse nimmt an) | `docs/plan/planning/open/slice-243-abdeckung-als-befund.md` §1, §2, §3, §4, §6; `docs/plan/planning/welle-19-gradle-konsument-wuensche.md:105` | ja — Wortvergleich | Plan-Änderung nicht in den Nehmer-Slice übertragen |
| F-7 | LOW | Die Schlüsselmenge von `resolution` steht in Lastenheft und Spezifikation weiter als „Map Sprache → `{mode, roots, package_base}`"; `strict` ist nur am Ende angehängt. | AC-FA-CONF-001; SPEC-CONF-001 | `spec/lastenheft.md:987`; `spec/spezifikation.md:113` | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| F-8 | LOW | ADR-0052 schreibt Punkt 2 von ADR-0029 zu, die Strenge „ausdrücklich **für jetzt**" verworfen zu haben, mit dem Zitat „Folge-Entscheidung, sobald ein Konsument sie will"; beides steht in ADR-0029 §Verworfene Alternativen, Punkt 2 selbst sagt „Kein Config-Schlüssel, keine Strenge" ohne Zeitvorbehalt. | ADR-0052 §Kontext ↔ ADR-0029 | `docs/plan/adr/0052-abdeckung-als-befund-opt-in.md:12-14` | ja — Wortvergleich | Zitat einer ADR-Stelle falsch verortet |
| F-9 | LOW | Für `root-unmatched` offen: ob `<eintrag>` in der Meldung wie geschrieben oder nach dem Abschneiden des `/` erscheint, und was bei zwei gleichen Einträgen auf **einer** Zeile (Fluss-Form `roots: [a, a]`) gilt — „an jeder seiner Zeilen" ergibt dort zwei byte-gleiche Befundzeilen; für `shape-*` sagt die Spezifikation „byte-gleiche Befundzeilen einmal", hier nicht. | SPEC-RULE-001 `root-unmatched` | `spec/spezifikation.md:570`, vgl. `:107` (Satz zu byte-gleichen `shape-*`-Zeilen) | ja — Testfall je Randfall in slice-243 | Randfälle einer Ausgabe-Regel nicht entschieden |
| F-10 | LOW | slice-242 trägt nach der Plan-Änderung Reste des alten Umfangs: die DoD nennt „die drei Opt-ins", §6 Risiko 1 beschreibt die entfallene Korrektur am Hinweis als Änderung von stderr. | slice-242 §2, §6 | `docs/plan/planning/in-progress/slice-242-abdeckung-als-befund-anforderung.md` §2, §6 | ja — Wortvergleich | Plan-Änderung nicht in den Nehmer-Slice übertragen |
| F-11 | LOW | Die Historie-Zeile 0.47.0 der Spezifikation steht zwischen 0.46.0 und 0.45.0; der Abschnitt läuft ab 0.45.0 absteigend, 0.46.0 stand schon vorher außer der Reihe. Der Bestand wird fortgeschrieben, nicht geordnet. | SPEC-Historie | `spec/spezifikation.md:1017-1019` | ja — Zeilenfolge | Historie-Tabelle außer der Reihe |
| F-12 | INFO | Die Plan-Änderung hält: Die Lücke aus #14 ist nicht nachstellbar. Baum wie im Issue (vier Schichten mit Rollen, `fixed-root` mit je Modul einer Wurzel bis `dev/example`, `tools/gen/…/Gen.kt` mit `object Gen` ohne Importe) — `v0.24.0` (Digest `188ae45…` aus dem Issue) und `a-check:dev` nennen `Gen.kt` im Hinweis, Exit 0; mit Import zusätzlich `wrong-direction: (ohne Schicht) -> domain`, wie im Issue. Aktiv gesucht und ohne Lücke: `qualified_names` + `implements` + `build_edges`, leere Datei, BOM + CRLF, `languages`-Globs je Modul, zweite Sprache, `cycles: fail`, Modulverzeichnis als Symlink (Datei erscheint unter dem Zielpfad). `Extract` behält jede Datei der `languages`-Globs unabhängig von Importen; `UncoveredFiles` filtert nur über Schicht und `composition_root`. Geltungsbereich: Kotlin, die genannten neun Varianten; ein Lauf über `a-check.mk` ändert die Ausgabe nicht (das Fragment reicht stderr durch). | slice-242 §1 | `internal/adapter/driven/extract/extract.go:131-170`, `:218-250`; `internal/hexagon/core/rules.go:352-366` | ja — Läufe gegen beide Images | — |
| F-13 | INFO | Gegenprobe an Konsumenten: **d-migrate** — heute kein Abdeckungs-Hinweis, also `coverage: fail` grün; `strict` für `kotlin`: 0 von 29 Wurzeln ohne Datei (zwei Zähler: `find` und `git ls-files`), grün. **open-iam** — Lauf auf dem Original endet mit Exit 2 (`permission denied` unter `build-logic/build/…` im `shapes`-Glob, unabhängig von diesem Slice); auf einer Kopie ohne `build/` kein Abdeckungs-Hinweis, also `coverage: fail` grün; `strict` für `kotlin`: **28 von 44** Wurzeln ohne Datei (vorbereitete Module mit nur `build.gradle.kts`, z. B. `blf-micronaut`, die Connectoren, `bom`), für `java`: 44 von 44 (das Repo führt keine `.java`-Datei). Der Konsument koppelt laut Kommentar jedes neue Modul an einen `roots`-Eintrag — mit `strict` würde er für leere Module rot. **b-cad** — `.a-check.yml` lädt mit `a-check:dev` nicht (`direction "driving"` an `role: port`), nicht gemessen; eine `cpp`-Wurzel `src`. | `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` | `.a-check.yml` der lokalen Checkouts von d-migrate, open-iam und b-cad (nur gelesen) | ja | — |
| F-14 | INFO | Für die Verortung von `root-unmatched` an der Zeile des Eintrags trägt das heutige Modell keine Zeileninformation: `yamlResolution.Roots` wird als `[]string` decodiert. Die Umsetzung in slice-243 muss die Einträge mit Zeile lesen, wie es `shapes` für `allow` tut. Hinweis an den Implementer von slice-243. | SPEC-RULE-001 `root-unmatched` | `internal/adapter/driven/config/config.go:67-72`; `internal/hexagon/core/shapes.go:12-17` | ja | — |

### Adversarische Verifikation der HIGH-Findings

- **F-1:** Gegenlesart geprüft — vielleicht ist ein `./`-Eintrag heute ohnehin wirkungslos, dann wäre
  der Befund berechtigt. Gemessen ist das Gegenteil: Baum `src/main/kotlin/dev/example/{domain,adapter}`,
  Schichten über die vollen Pfade, `roots: ["./src/main/kotlin/dev/example"]` → Exit 1,
  `core-impurity: Kern importiert dev.example.adapter.Db`; mit einer zweiten Wurzel
  (`./src/test/kotlin/dev/example`) dasselbe Ergebnis, weil `strength` den Kandidaten mit
  `path.Clean` normalisiert. Die Dateipfade des Walks beginnen nie mit `./` (`filepath.Rel`), der
  Präfix-Test aus SPEC-RULE-001 träfe also keine Datei. Zweite Gegenlesart — „nach dem Abschneiden
  abschließender `/`" könnte als Normalisierung gemeint sein: Der Satz nennt genau eine Operation,
  und `cleanRoots` tut heute genau diese eine.
- **F-2:** Gegenlesart geprüft — „dorthin" könnte „in die Schicht unter dem Root" meinen, die es
  ohne Datei nicht gibt. Im Gegenbeispiel löst der Import über den dateilosen Root auf eine
  vorhandene Schicht auf; die Aussage „bleibt still extern" ist dort falsch, und der Kontext-Satz
  der ADR („jeder Import, der nur über ihn auflösen würde, ist extern") ebenso. Für den Fall aus #14
  (je Modul eine Wurzel, also ≥ 2) stimmt sie — der Befund betrifft die Allgemeinheit der Aussage,
  nicht die Entscheidung.
- **F-3:** Gegenlesart geprüft — vielleicht ist die allgemeine Aussage des Hinweises („worüber
  a-check nichts aussagt") gemeint. Sie handelt von **gescannten** Dateien ohne Schicht; dass ein
  Verzeichnis ohne gescannte Datei gar nicht erscheint, steht dort nicht. Die ADR sagt Präsens
  („steht"), nicht Plan.

Widerspricht der Implementer einem der drei HIGH, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz); eine
Herabstufung allein auf Widerspruch hin ist nicht vorgesehen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Menge von `layer-unassigned` gegen `UncoveredFiles` | geprüft, ohne Befund: Quelldateien und gelesene Build-Dateien ohne Schicht, ohne `composition_root`; `exclude`-Dateien erreichen weder `Extract` noch `BuildEdges`; eine Datei, die Quelle und Build-Datei ist, einmal (`seen`); stabil nach Pfad sortiert; „mit oder ohne Importe" entspricht `fileImports` (`keep` hängt nur an der Sprache) |
| Zeile 1, leere Datei, Exit-Code, Sortierung | geprüft, ohne Befund: ein Befund geht über `report.Report` in den Exit-Code 1; die totale Ordnung aus SPEC-DET-001 gilt auch für `.a-check.yml`-Befunde (Präzedenz `shape-unused`); Zeile 1 ist ohne Datei-Inhalt bestimmbar |
| Wechselwirkung mit `wrong-direction`, `tech-leak`, `cycle` | geprüft, ohne Befund: `ruleFor` läuft auch für schichtlose Quellen; `directionRule` meldet `wrong-direction` mit `(ohne Schicht)`, wie die Spezifikation sagt; `cycle` zählt schichtlose Dateien nicht, unberührt |
| Wegfall der Diagnose bei `coverage: fail` | geprüft, ohne Befund: die Diagnose wird in `Run` nach dem Report geschrieben; ihr Wegfall ist ein Schalter an einer Stelle, die übrigen Hinweise (Grenze, Textmodell, Build, Auflösung, Port-Scope) bleiben in ihrer Reihenfolge |
| `strict` an Dateien der Sprache, `composition_root`, `exclude`, Build-Dateien | geprüft, ohne Befund bis auf F-1: die Sprache einer Datei ist `langFor` (erste Sprache nach Name); Dateien unter `composition_root` sind im Walk, Build-Dateien nicht; „nur von `exclude` ausgenommene Dateien → Befund" folgt aus dem Walk |
| fail-closed-Fälle `coverage` / `strict` gegen `resolutionEntry` | geprüft, ohne Befund bis auf F-4: `strict: true` ohne `roots` oder außerhalb `fixed-root` ist neben den bestehenden Modus-Prüfungen umsetzbar; `strict: false` bei `mode: path` widerspricht keiner heutigen Prüfung |
| `AGENTS.md` §3.4 — Spec-Straten referenzieren abwärts | geprüft, ohne Befund: neue Lastenheft- und Spezifikations-Texte nennen keine ADR, keinen Slice, keinen Hash; die Historie-Zeile 0.36.0 nennt Issue #14 (Präzedenz 0.33.0 mit #21) |
| ADR schärft nur die Spezifikation | geprüft, ohne Befund: `Schärft:` nennt SPEC-CONF-001, SPEC-RULE-001, SPEC-CLI-001; die Anforderung entsteht im Lastenheft selbst |
| AC-Form AC-FA-RULE-016 (`harness/rules/ac-form.md`) | geprüft, ohne Befund: Happy (zwei), Boundary (drei), Negative, Determinismus, Out-of-Scope mit Begründung je Punkt; Given/When/Then-Stil; `make doc-structure` selbst gelaufen, Exit 0 |
| ADR-Form, Supersedes, Index | geprüft, ohne Befund: alle Abschnitte der Ziel-Form vorhanden, `Supersedes` nennt Punkt 2 und die weiter geltenden Punkte; Index-Zeile mit „löst Punkt 2 … ab" wie Präzedenz ADR-0049; Status `Proposed` gemäß `AGENTS.md` §3.5 |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.6 | geprüft, ohne Befund: kein Code, kein Move im Commit, keine Schwelle gesenkt — die Schalter sind opt-in, ohne sie ändert sich nichts |
| Konsistenz Lastenheft ↔ Spezifikation ↔ ADR ↔ CHANGELOG | geprüft, ohne Befund bis auf F-7: Meldungstext `Datei liegt in keiner Schicht` in ADR und Spezifikation gleich; fail-closed-Fälle in allen vier deckungsgleich; Versionen (Lastenheft 0.36.0, Spezifikation 0.47.0, `releasing.md`) gezogen; CHANGELOG `[Unreleased]` trägt den Eintrag (Präzedenz Vertrags-Slices slice-240, slice-246) |
| Kommentar-Klassen und Zustandsfelder (`AGENTS.md` §3.7) im Diff | geprüft, ohne Befund: zwei YAML-Kommentare im Schema-Beispiel (Zusage), keine Chronik |
| `make doc-check`, `make doc-structure` | selbst gelaufen auf `c0b7428`, Ausgabe in Datei: je Exit 0, „834 Datei(en) geprüft, 0 Befund(e)" vor dem Anlegen dieses Reports, mit ihm „835 … 0 Befund(e)" |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 3 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Vertrag deutet eine Eingabe anders als der Code, der sie heute
liest · Aussage über Code-Verhalten nur an einem Teil der Fälle geprüft · Zusage verweist auf einen
Träger, den es noch nicht gibt · Lexik-Vertrag ohne Gegenprobe an der Sprache · Fehlende
wesentliche Konsequenz einer ADR · Plan-Änderung nicht in den Nehmer-Slice übertragen · Formen-Liste
zwischen Straten nicht deckungsgleich · Zitat einer ADR-Stelle falsch verortet · Randfälle einer
Ausgabe-Regel nicht entschieden · Historie-Tabelle außer der Reihe

F-1 und F-2 berühren `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (der Treffer-Begriff
einer neuen Ausgabe ist nicht gegen den Code gelesen, der die Eingabe heute deutet — ein Vorgang),
F-4 `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`. F-13 ist die Gegenprobe zu
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`: an zwei Konsumenten gemessen, `coverage: fail` an
beiden grün, `strict` an einem grün und am anderen 28-fach rot. Zuordnung und Zähler entscheidet die
Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja — drei HIGH. F-1 macht eine heute funktionierende Konfiguration unter
`strict` rot und widerlegt die Begründung der gewählten Option; F-2 und F-3 sind nachweislich falsche
Aussagen im Vertrag bzw. in der ADR. Der Kern trägt: Die Plan-Änderung ist belegt — die gemeldete
Lücke existiert in `v0.24.0` und auf `main` nicht —, die Menge von `layer-unassigned` ist genau die
Menge, die `UncoveredFiles` heute liefert, und `coverage: fail` wäre an beiden gemessenen Konsumenten
grün. Offen bleiben die Deutung eines `roots`-Eintrags, die Lexik von `strict`, die Kosten des
Marker-Ersatzes und der Nachzug der Plan-Änderung in slice-243.

**Übergabe:** Findings an den Implementer von slice-242. Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
