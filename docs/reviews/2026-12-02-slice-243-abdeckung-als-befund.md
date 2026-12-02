# Review-Report: slice-243 (Abdeckung als Befund, Umsetzung) — 2026-12-02

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0052 (Accepted), gegen den Vertrag in der
Spezifikation (SPEC-CONF-001 `coverage`/`strict`, SPEC-RULE-001 `layer-unassigned`/`root-unmatched`,
SPEC-CLI-001 Abdeckungs-Diagnose) und gegen die Hard Rules. Die DoD prüft der Verifier.

**Gegenstand:** Commit `f4189ca` (slice-243, AC-FA-RULE-016, ADR-0052). Plan: slice-243
(`in-progress/`). Auslöser: GitHub-Issue #14.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `f4189ca` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-243; Spec-Review zu slice-242 (`2026-12-02-slice-242-abdeckung-als-befund-anforderung`,
  F-14 zu den Zeilen der `roots`)
- AC-FA-RULE-016; SPEC-CONF-001, SPEC-RULE-001, SPEC-CLI-001 (Stand 0.47.0); ADR-0052, ADR-0029
- `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz
- Code: der gesamte Diff, dazu `UncoveredFiles`, `sortFindings`, `dedupeSorted`, `oneLine` (core),
  `cleanRoots`, `resolveImport`, `fileIndex.strength`, `BuildImports` (Sprache der Build-Dateien)
- Mutations-Katalog des Implementers (`mutate243.py`, `report.txt` im Scratch des Implementer-Laufs,
  nur gelesen)
- Konsumenten (nur gelesen, Konfiguration als Overlay): d-migrate, open-iam

**Gelaufene Sensoren und Proben:**

- `make build` (Bild `a-check:dev` aus `f4189ca`): Exit 0 · `make test`: Exit 0 · `make doc-check`:
  Exit 0, 0 Befunde · `make suppression-check`: Exit 0. Mutationen sind in diesem Lauf **nicht**
  gefahren; die Lücken in L-1 bis L-3 sind aus dem Lesen der Tests abgeleitet und als Mutation
  beschrieben.
- **Verhaltensgleichheit ohne die Schlüssel, Decoding von `roots`:** 22 Konfigurationen über dem Baum
  aus #14, je mit `a-check:dev` und `a-check:old` (Stand vor slice-242); verglichen stdout, stderr und
  Exit-Code. Fälle: `roots:` leer, `~`, Skalar, Mapping, Zahl als Eintrag, `[]` (bei `fixed-root` und
  bei `path`), `[""]`, Null-Eintrag, verschachtelte Liste, Anker auf der Liste, Anker/Alias je Eintrag,
  Merge-Schlüssel, doppelter `roots`-Schlüssel, unbekanntes Feld im Eintrag, `roots` bei `path`,
  `relative`, `namespace`, unbekanntem `mode`, `fixed-root` ohne alles, Sprache nicht deklariert,
  Eintrag `/`. **Alle 22 identisch**, Fehlermeldungen eingeschlossen. Geltungsbereich: Ladepfad von
  `resolution` und Scan dieses einen Baums; andere Schlüssel nicht variiert.
- **Probe-Bäume mit `a-check:dev`** (Ergebnisse in Findings und Negativbefunden): Null-Eintrag vor
  einem vertippten Eintrag; Tag-Formen von `strict` (`!!bool "true"`, `!!bool yes|on|1|""`, Alias);
  `coverage` als `"fail"`, `!!str fail`, `Fail`, `true`; ein Baum mit Wurzeln über `composition_root`-,
  `exclude`-, Java- und Build-Datei, einer exakten Datei als Wurzel und einer Wurzel, die nur am
  Segment vorbeiläuft; ein Eintrag zweimal auf verschiedenen Zeilen; Flow-Liste mit Dublette, `./x/`,
  `a\b`, `../x`, `.`, `/abs`; Merge-Schlüssel mit eigenem `roots` vor und nach `<<`.
- **Gegenprobe an den Konsumenten:** d-migrate mit `coverage: fail` und `strict: true`: 0 Befunde,
  Exit 0. open-iam: Exit 1, 72 Befunde `root-unmatched` (28 `kotlin`, 44 `java`), 0
  `layer-unassigned`, kein Abdeckungs-Hinweis. Zweiter Zähler: `awk` auf die dritte Feldspalte ergibt
  72, `wc -l` auf stdout 72; die beiden `roots`-Listen tragen zusammen 88 Einträge (`grep -c`). Ohne
  die Schalter sind stdout und stderr beider Konsumenten byte-gleich zu `a-check:old`. Die Zahlen des
  Implementers und der ADR stimmen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | MEDIUM | `yamlRoots.UnmarshalYAML` nimmt die Zeilen aus `n.Content`, die Werte aus `n.Decode`. `yaml.v3` überspringt beim Decodieren in `[]string` einen Null-Eintrag (`- ~` oder `-`), die Zeilenliste behält ihn. Ab dem Null-Eintrag sind `RootLines` und `RootsRaw` gegeneinander verschoben. Probe: `roots: [~, domain/…, domian/…]` in Blockform, `domian/…` auf Zeile 17 → `.a-check.yml:16: root-unmatched: … domian/…`. Zeile 16 trägt den **richtigen** Eintrag `domain/…`. Die Kommentare „keeps each entry's line“ und „(parallel to RootsRaw)“ gelten für diese Eingabe nicht. | AC-FA-RULE-016 Happy (`strict`): „an der Zeile des … Eintrags“; SPEC-RULE-001 `root-unmatched` | `internal/adapter/driven/config/config.go:75-90`; `internal/hexagon/core/model.go:103`; `internal/hexagon/core/coverage.go:46` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| M-2 | MEDIUM | `decodeStrict` prüft den Tag (`!!bool`), nicht die Schreibweise. Mit explizitem Tag entscheidet der Code gegen den Vertrag: `strict: !!bool "true"` (zitiert) schaltet die Regel ein, Exit 1. `strict: !!bool yes`, `!!bool on`, `!!bool 1` und `!!bool ""` laden mit Exit 0 und **ausgeschalteter** Regel, auch bei `mode: path`. Lastenheft und SPEC-CONF-001 verlangen Exit 2 für jeden Wert außer unzitiertem `true`/`false`, „leer“, „zitiert“ und `yes`/`on` ausdrücklich eingeschlossen. Der Feldkommentar („damit nur ein unzitiertes true/false gilt“), der Funktionskommentar („only an unquoted YAML boolean counts — empty, null, "true" or yes are an error“) und die Commit-Message sagen dasselbe zu. Die Eingabe ist ungewöhnlich, die Wirkung aber fail-open: Der Schalter ist still aus. | AC-FA-RULE-016 Negative; SPEC-CONF-001 `resolution` (`strict`); ADR-0052 Punkt 4 | `internal/adapter/driven/config/config.go:72`, `:621-635` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| M-3 | MEDIUM | Zwei Testkommentare sagen mehr zu, als ihre Assertions prüfen. (1) `TestCoverageAndStrict`: „every other value … is Exit 2“. Geprüft wird eine Aufzählung von neun Werten, und zwar der Ladefehler, nicht der Exit-Code. Die Tag-Formen aus M-2 sind „andere Werte“ und liefern **keinen** Fehler; keine Fixture enthält sie. (2) `TestRootFindings`: „languages sorted“. In der Fixture trifft die Java-Wurzel `.`, es gibt also keinen Java-Befund, und `sortFindings` ordnet ohnehin total. Die Mutation „`sort.Strings` in `sortedResolutionLangs` entfernt“ ändert keine Ausgabe. | `AGENTS.md` §5 Regel 15 (Mess-Regeln, Testkommentar ↔ Assertion) | `internal/adapter/driven/config/config_test.go:803-805`; `internal/hexagon/core/coverage_test.go:33-35`; `internal/hexagon/core/coverage.go:69-76` | ja — Lesen der Fixture; Probe zu (1) | Testkommentar sagt mehr zu, als seine Assertion prüft |
| L-1 | LOW | Die Boundary (`strict`) des Lastenhefts nennt zwei Bedingungen, für die kein Test rot wird: (a) Eine Datei der Sprache **unter `composition_root`** deckt die Wurzel. Mutation: In `cli.go` erhält `RootFindings` nur Dateien außerhalb von `composition_root`. Weder `TestRootFindings` noch `TestCoverage_StrictRoot` hat eine Wurzel, unter der nur eine `composition_root`-Datei liegt; die Mutation bliebe grün. (b) Unter der Wurzel liegen **nur `exclude`-Dateien** → Befund. Dafür gibt es keinen Test; die Bedingung hält der Walk, nicht neuer Code. Das Verhalten stimmt (Probe-Baum: `app/` unter `composition_root` ohne Befund, `ex/` in `exclude` mit Befund). | AC-FA-RULE-016 Boundary (`strict`); SPEC-RULE-001 `root-unmatched` („`composition_root` eingeschlossen“); ADR-0052 §Fitness Function | `internal/hexagon/core/coverage_test.go:36-66`; `internal/cli/cli_coverage_test.go:53-66` | ja — Mutation beschrieben, nicht gefahren | Vertragsbedingung ohne Test, der bei ihrer Mutation rot wird |
| L-2 | LOW | „Ein Eintrag, der zweimal in `roots` steht, meldet an jeder seiner Zeilen“: Die einzige Dublette der Tests (`java/src`) steht beide Male auf Zeile 5. Mutation: Entdoppelung über (Pfad, Regel, Meldung) ohne Zeile, oder ein bereits gesehener Roh-Eintrag wird übersprungen. Beides bliebe grün und verlöre den Befund an der zweiten Zeile. Das Verhalten stimmt (Probe: Zeilen 15 und 17, zwei Befunde). | SPEC-RULE-001 `root-unmatched` | `internal/hexagon/core/coverage_test.go:42-44` | ja — Mutation beschrieben, nicht gefahren | Vertragsbedingung ohne Test, der bei ihrer Mutation rot wird |
| L-3 | LOW | Der Fehlerpfad von `yamlRoots.UnmarshalYAML` ist ungetestet. Mutation: Der Fehler von `n.Decode` wird verschluckt (`return nil`). `roots: domain/src` (Skalar) oder `roots: {a: b}` neben einem `package_base` lüde dann still ohne Wurzel. Weder `config_test.go` noch die CLI-Tests laden einen Skalar oder ein Mapping unter `roots`. Genau diesen Umbau nennt §6 des Plans als Risiko. Heute stimmt das Verhalten (22 Fälle byte-gleich, siehe Proben). | slice-243 §6; SPEC-CONF-001 (striktes Decoding) | `internal/adapter/driven/config/config.go:82-85` | ja — Mutation beschrieben, nicht gefahren | Vertragsbedingung ohne Test, der bei ihrer Mutation rot wird |
| L-4 | LOW | Das Handbuch zeigt als Konfigurationsbeispiel zwei `roots` in einer Flow-Liste (ohne `domian`). Der Ausgabe-Block darunter lautet `.a-check.yml:17: root-unmatched: … domian/src/main/kotlin/dev/example …`. Weder der Eintrag noch Zeile 17 kommen im Beispiel vor; die Ausgabe stammt aus dem Test-Baum. | SPEC-RULE-001 `root-unmatched` (Verortung) | `docs/user/benutzerhandbuch.md:951-958`, `:980-982` | ja — Wortvergleich | Beispielausgabe passt nicht zum Beispiel daneben |
| L-5 | LOW | Der Commit ändert SPEC-RULE-001 (`root-unmatched`: einzeilige Meldung mit `\\`, `\n`, `\r` wie bei `shape-unused`). Er hebt die Version nicht und ergänzt die Historie-Zeile 0.47.0 nicht; sie nennt das Escaping nicht. Präzedenz: Die Präzisierung aus der Umsetzung von AC-FA-RULE-015 bekam eine eigene Zeile (0.46.0). | `harness/conventions.md` §Anforderungs-Anlege-Prozess (Versions-Bump + Historie, sinngemäß für die Spezifikation) | `spec/spezifikation.md:570`, `:1017` | ja — `git show f4189ca -- spec/` | Historie-Zeile hinter dem Delta zurück |
| I-1 | INFO | Vor und nach dem Slice gleich: Ein Null-Eintrag in `roots` wird still verworfen. `roots: [~]` neben `package_base` lädt ohne Wurzel, `[~, x]` mit nur `x`. Ein leerer String bricht dagegen mit „leerer root“ ab. Spezifikation und Handbuch nennen den Null-Eintrag nicht. Das ist kein Befund an diesem Diff, aber die Ursache von M-1. | SPEC-CONF-001 `resolution` | `internal/adapter/driven/config/config.go:82-90`, `:642-655` | ja — Probe, alt = neu | — |
| I-2 | INFO | Der Mutations-Katalog führt K4 („strict braucht fixed-root“) als **überlebend**. Die Bedingung ist aus dem Code entfernt; nachgemessen hält `validateMode` sie: `roots` bei `path`/`relative`/`namespace`/unbekanntem `mode` bricht zuerst ab. `strict: true` ohne `roots` bei `path`/`relative` endet in „strict: true braucht mode fixed-root mit roots“, `namespace` mit „reserviert“. Die Fälle „strict path“ und „strict relative“ werden über `hasRoots` rot (K5). Die Closure-Notiz sollte K4 als entfallene Bedingung führen, nicht als überlebende Mutation. | ADR-0052 §Fitness Function (Katalog in der Closure-Notiz) | `internal/adapter/driven/config/config.go:573-640` | ja — Probe | — |
| I-3 | INFO | Plan §3 nennt `internal/hexagon/core/rules.go` als Ort der Befunde. Die Umsetzung legt dafür die neue Datei `coverage.go` an; der Plan ist nicht nachgezogen. Inhaltlich folgenlos. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/in-progress/slice-243-abdeckung-als-befund.md` §3 | ja — Wortvergleich | Plan-Abweichung ohne Plan-Änderung |

### Adversarische Verifikation

Kein HIGH-Finding. Geprüfte HIGH-Kandidaten:

- **M-2 als „nachweislich falsche Tatsachenbehauptung“?** Feldkommentar, Funktionskommentar und
  Commit-Message sagen „nur unzitiertes `true`/`false`“ zu, und die Probe widerlegt das für die
  Tag-Formen. Die Behauptung betrifft aber eine Randform, die kein Konsument schreibt. Einordnung
  wie bei vergleichbaren Kommentar/Code-Abweichungen in Randformen früherer Reports: kein Blocker,
  vor dem Abschluss zu klären. Wegen der fail-open-Wirkung als MEDIUM, nicht als LOW.
- **Verstoß gegen eine Hard Rule?** `make suppression-check` ist grün, es gibt keinen Move, keine
  Schwelle ist gesenkt, ADR-0052 und ADR-0029 sind unverändert. Die `+`-Zeile unter `spec/` nennt
  keine ADR, keinen Slice und keinen Hash.
- **Verhaltensänderung ohne die Schlüssel?** 22 Konfigurationen und zwei Konsumenten sind
  byte-gleich (siehe Proben); der Umbau von `resolutionEntry` behält Reihenfolge und Wortlaut der
  Fehler.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `layer-unassigned`: Menge, Ausnahmen, Zeile, Hinweis | geprüft, ohne Befund: `CoverageFindings` iteriert über `UncoveredFiles`, also dieselbe Menge, dieselben Ausnahmen (`composition_root`; `exclude` vor der Extraktion) und dieselbe Entdoppelung einer Quell- und Build-Datei; Zeile 1, Meldungstext wie im Vertrag; der Hinweis entfällt nur mit `coverage: fail`, die übrigen Hinweise bleiben. Probe: Build-Datei unter einer Wurzel ohne Schicht → Befund, Wurzel-`build.gradle.kts` unter `composition_root` → keiner |
| `root-unmatched`: Vergleich | geprüft, ohne Befund: `path.Clean` des Roh-Eintrags; `.` trifft jede Datei der Sprache; `../x` und `/abs` treffen keine; Gleichheit (Datei als Wurzel) und Präfix nur an der Segmentgrenze (`dev/exam` → Befund); nur Dateien derselben Sprache (Java-Datei unter Kotlin-Wurzel → Befund); Build-Dateien tragen keine Sprache (`BuildImports`) und gehen nicht an `RootFindings`. Die Auflösung bei ≥ 2 Wurzeln vergleicht ebenfalls bereinigt (`fileIndex.strength`) |
| `root-unmatched`: Meldung, Ort, Entdoppelung, Reihenfolge | geprüft, ohne Befund außer M-1: Ort `.a-check.yml` und Zeile des Eintrags, auch in Flow-Listen, bei einem Alias als Eintrag (Zeile des Alias), bei einer per Anker geteilten Liste und mit Merge-Schlüssel vor und nach `<<`; Meldung wie geschrieben mit dem `oneLine` des Kerns (`a\b` → `a\\b`); Dublette auf einer Zeile einmal; Gesamtordnung nach SPEC-DET-001 |
| fail-closed beim Laden | geprüft, ohne Befund außer M-2: `coverage` nur als String `fail` (`"fail"` und `!!str fail` sind dieser String, `Fail`/`true`/leer/`~`/Liste → Exit 2); `strict` zitiert, `yes`, leer, `null`, Liste, Alias → Exit 2; `True`/`TRUE`/`False` gelten; `strict: true` ohne `roots` (auch `roots: []` oder nur Null-Einträge) → Exit 2; `strict: false` bei `path` lädt |
| Entfernte Bedingung „braucht `fixed-root`“ (Frage des Implementers) | geprüft, ohne Befund: `validateMode` lehnt `roots` bei `path` und `relative` ab, bevor `decodeStrict` läuft, und bei `namespace` sowie unbekanntem `mode` endet der Lauf vorher. `hasRoots` ist also nur bei `fixed-root` wahr. Fehler-Reihenfolge: Sprache → `mode`/`roots` → leerer Root → `strict` (siehe I-2) |
| Verhaltensgleichheit ohne die Schlüssel | geprüft, ohne Befund: siehe Proben (22 Konfigurationen, zwei Konsumenten); `KnownFields` reicht weiter in `yamlResolution` (unbekanntes Feld im Eintrag → derselbe Fehler); `n.Decode` in `UnmarshalYAML` erbt `KnownFields` nicht, für `[]string` ist das ohne Wirkung |
| Mutations-Katalog des Implementers | geprüft: Die 22 Einträge treffen je eine Code-Bedingung, die Meldungen der roten Läufe sind genannt (Mess-Regel „rot, und woran“). Fehlend: L-1 bis L-3; Kommentar-Zusagen ohne Gegenstück: M-3 |
| Doku gegen Verhalten | geprüft, ohne Befund außer L-4: Handbuch §2, §3.4 (Regeltabelle), §4 (Absatz, Optionalblock-Liste), Glossar und Historie 1.54; README/README.de; die Meldungstexte stimmen mit der Ausgabe überein; CHANGELOG `[Unreleased]` trägt den Eintrag (aus slice-242) und widerspricht dem Verhalten nicht |
| `AGENTS.md` §3.1–§3.6 | geprüft, ohne Befund (siehe Adversarische Verifikation) |
| `AGENTS.md` §3.7 (Kommentare im Diff) | geprüft, ohne Befund außer M-1/M-2 (Zusagen, die der Code nicht hält): Die neuen Kommentare tragen Zusage, Kopplung oder Abgrenzung im Indikativ. Der Halbsatz „though yaml.v3 would decode yes into a bool“ grenzt gegen das Bibliotheksverhalten ab und ist keine verworfene Alternative |
| Gegenprobe des Implementers (Frage 5) | geprüft, ohne Befund: d-migrate 0, open-iam 72 (28 + 44) mit zwei Zählern; ohne Schalter byte-gleich |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Code entscheidet eine Randform anders als der Vertragswortlaut
(M-1, M-2) · Testkommentar sagt mehr zu, als seine Assertion prüft · Vertragsbedingung ohne Test, der
bei ihrer Mutation rot wird (L-1, L-2, L-3) · Beispielausgabe passt nicht zum Beispiel daneben ·
Historie-Zeile hinter dem Delta zurück · Plan-Abweichung ohne Plan-Änderung

M-3 trägt die Klasse von `BEO-GATE/testbeschreibung-weiter-als-assertion`. *Code entscheidet eine
Randform anders als der Vertragswortlaut* und *Historie-Zeile hinter dem Delta zurück* haben denselben
Namen wie Klassen früherer Reports. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser
Report.

## Verdikt

**Merge-blockierend:** nein, kein HIGH. Die drei MEDIUM sind vor dem Abschluss zu klären: M-1
(Zeilen der `roots` bei einem Null-Eintrag), M-2 (Tag-Formen von `strict` gegen den fail-closed-Vertrag)
und M-3 (zwei Testkommentare gegen ihre Assertions).

Inhaltlich setzt der Code den Vertrag in allen geprüften Hauptfällen um: Menge und Ausnahmen von
`layer-unassigned`, der Vergleich und die Verortung von `root-unmatched` und das fail-closed-Laden der
gewöhnlichen Schreibweisen. Ohne die Schlüssel ist die Ausgabe an 22 Konfigurationen und zwei
Konsumenten byte-gleich, und die Zahlen der Gegenprobe stimmen.

**Übergabe:** Findings an den Implementer von slice-243. Widerspricht er einem MEDIUM, genügt
Annahme oder Begründung; den Konflikt-Pfad über den Architect braucht es erst ab HIGH. Dieser Report
ist Lauf-Beleg, keine Verifikation — die DoD prüft der Verifier getrennt (Modul 11).
