# Review-Report: slice-246 — 2026-12-01

**Review-Art:** Plan — unabhängiger Lauf (frischer Kontext, kein Selbst-Review). Geprüft wird der
Vertrag (Lastenheft, ADR, Spezifikation) gegen den Slice-Plan, die berührten ADRs, die Hard Rules
und gegen den Code, auf dem die Umsetzung aufsetzt; die Messaussagen der ADR an den lokalen
Checkouts der drei genannten Konsumenten nachgemessen (nur gelesen).

**Gegenstand:** Commit `337b525` (slice-246, AC-FA-EXTRACT-002, ADR-0046) — nicht gepusht,
`origin/main` steht bei `3b297b3`.

**Skill:** `.harness/skills/reviewer.md` @ `5b349a7` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein; er zitiert Kennungen, nicht Adressen. Baseline-Stellen
> als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `337b525` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-246 (in `in-progress/`), Welle-Plan welle-19, Folge-Slice slice-247 (Plan)
- GitHub-Issue #15 (Volltext aus dem Issue-Export des Laufs)
- ADR-0046 (neu), ADR-0035, ADR-0031, ADR-0041, ADR-0013, ADR-0043 (Präzedenz Teil-Ablösung)
- AC-FA-EXTRACT-002 (neu), AC-FA-EXTRACT-001, AC-FA-CONF-001, AC-FA-RULE-012, AC-QA-02
- SPEC-CONF-001, SPEC-EXTRACT-001, SPEC-RULE-001, SPEC-CLI-001 (Stand 0.42.0)
- Code: `internal/adapter/driven/extract/{kotlin_shape.go,kotlin_split.go,shapes.go,extract.go}`,
  `internal/hexagon/core/rules.go`, `internal/cli/cli.go`
- `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-04-adrs.md` §Kernidee;
  `v6.13.0` · `templates/docs/plan/adr/NNNN-titel.template.md`
- Register: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (2×),
  `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (2×),
  `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×)
- Konsumenten (lokale Checkouts, nur gelesen): d-migrate, belief-agent, open-iam — je
  `.a-check.yml`, `settings.gradle.kts`, alle getrackten `build.gradle.kts`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Die ADR stellt als Messergebnis über alle drei Konsumenten fest, die Modulverzeichnisse folgten der Gradle-Konvention `:a:b` → `a/b`; open-iam folgt ihr nicht: seine 43 Artefakte stehen flach (`include(name)`, `projectDir = file("$directory/$name")`), alle 70 `project(…)`-Kanten tragen flache Pfade wie `:blf-api`, und kein abgeleitetes Verzeichnis (`blf-api/`) existiert. Auf dieser Aussage ruhen die Konsequenz „überschreibbar per `modules`" als Randfall und die Verwerfung „`settings.gradle.kts` lesen … für einen Fall, den `modules` deckt". | ADR-0046 §Kontext; Mess-Regel 1 (Geltungsbereich) | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:39-40`, `:138-140` | ja — Lesen von `settings.gradle.kts` und `git ls-files '*build.gradle.kts'` im open-iam-Checkout; ein Lauf mit `build_edges` ohne `modules` gegen open-iam meldete 70 × *ohne Modulverzeichnis* | Messaussage über mehrere Konsumenten an einem Teil gemessen |
| F-2 | HIGH | Die Konsequenz „Ein Konsument mit `files: ["**/build.gradle.kts"]` sieht die Wurzel-Build-Datei einmal … gemessen an allen drei Konsumenten genau eine Datei" trifft nur belief-agent: d-migrate hat 18 schichtlose Build-Dateien außerhalb `composition_root` (Wurzel + 17 unter `test/`), open-iam 5 (Wurzel, `build-logic`, zwei `bom`-Module, eine Fixture unter `tools/`). Unter ihren bestehenden `exclude`-Listen (`test/**` bzw. `build-logic/**`, `tools/**`) enden beide mit diesem Glob nach dem eigenen fail-closed-Fall sogar in Exit 2 statt in einem Hinweis. | ADR-0046 §Konsequenzen; Mess-Regel 2 (zweiter Zähler) | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:148-150` | ja — `git ls-files` gegen die `layers`/`composition_root`/`exclude`-Globs der drei `.a-check.yml` | Messaussage über mehrere Konsumenten an einem Teil gemessen |
| F-3 | HIGH | ADR-0046 lässt zwei Formen der Grenz-Diagnose den Baum lesen und meldet eine syntaktisch auflösbare Projektkante, die im Baum kein Ziel findet; ADR-0035 (Accepted) Entscheidung 2 legt für die Diagnose fest „bleibt tree-frei … nie den Datei-Index" und „ein Symbol, das syntaktisch auflösbar wäre und im konkreten Baum nur kein Ziel findet, wird weiterhin **nicht** gemeldet". ADR-0046 nennt ADR-0035 nur unter `Bezug:`, trägt kein `Supersedes`, und der Index-Eintrag nennt keine Teil-Ablösung (Präzedenz: ADR-0043 „löst Punkt 1 … von ADR-0039 ab"). | `AGENTS.md` §3.5; ADR-0035 Entscheidung 2 und Re-Evaluierungs-Trigger | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:1-17`, `:116-121`; `docs/plan/adr/README.md` (Zeile ADR-0046) | ja — `grep -n Supersedes` in ADR-0046 leer; Wortlaut ADR-0035 Entscheidung 2 | Accepted-ADR in einem Punkt abgelöst ohne `Supersedes` |
| F-4 | MEDIUM | Die getroffene, aber per `exclude` ausgenommene Datei ist für `build_edges` Exit 2 — eine Regel aus `shapes`, wo Dateien einzeln benannt werden; zusammen mit dem breiten Glob, den Lastenheft-Happy-Pfad, ADR-Beispiel und SPEC-CONF-001-Beispiel zeigen, bricht sie an zwei der drei gemessenen Konsumenten den ersten Lauf. Keine der drei Stellen nennt diese Wechselwirkung als Konsequenz oder Risiko. | ADR-0046 §Entscheidung 1 und §Konsequenzen; AC-FA-EXTRACT-002 Negative | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:57`, `:64-67`; `spec/lastenheft.md:537`, `:556-561`; `spec/spezifikation.md:74`, `:100` | ja — wie F-2 | Fail-closed-Regel aus einem Nachbar-Vertrag ohne Prüfung an der neuen Eingabeform übernommen |
| F-5 | MEDIUM | ADR §5 nimmt von „eine Build-Datei unter `composition_root` erzeugt keinen dieser Einträge" die Einträge aus, „die einen `tech`-Eintrag mit `composition_root: forbid` betreffen könnten"; SPEC-EXTRACT-001 Schritt 5 sagt ohne Ausnahme „Eine Build-Datei unter `composition_root` liefert keine Grenz-Fundstelle". | ADR-0046 §Entscheidung 5 ↔ SPEC-EXTRACT-001 | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:115-117`; `spec/spezifikation.md:376` | ja — Wortvergleich | Widerspruch ADR ↔ Spezifikation |
| F-6 | MEDIUM | SPEC-CLI-001 hängt Klasse 3 an, lässt aber den Rahmen stehen, dem sie widerspricht: „Import-Zeilen, deren Schreibweise … nicht zu einer beurteilbaren Kante führt", „Zwei Klassen zählen, beide ohne den Datei-Baum entscheidbar", „Nicht gemeldet wird ein Symbol, das … im Baum nur kein Ziel findet". Ebenso offen bleiben Kopf- und Abhilfe-Zeile, die der Code heute schreibt (`Hinweis: N Import-Zeile(n) … bleiben unbeurteilt`, `Abhilfe: Schreibweise ändern, resolution-Modus anpassen …`), obwohl Form *ohne Modulverzeichnis* eine beurteilte Kante und Form *in keiner Schicht* keine Zeile einer Anweisung ist. | SPEC-CLI-001; `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` | `spec/spezifikation.md:622-652`; `internal/cli/cli.go:286-299` | ja — Lesen beider Stellen | Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben |
| F-7 | MEDIUM | Offen bleibt, ob Build-Dateien für die übrigen Diagnosen als gescannte Dateien zählen: `UncoveredFiles` (Abdeckungs-Diagnose) und `LayerResolutions` (Auflösungs-Diagnose) laufen heute über dieselbe `files`-Liste, die `Evaluate` bekommt; ob eine schichtlose Build-Datei zusätzlich dort erscheint, ob Build-Symbole als „extrahierte Symbole" zählen und was gilt, wenn ein `languages`-Glob (`**/*.kts`) dieselbe Datei auch als Quelle scannt, entscheidet der Vertrag nicht. | SPEC-CLI-001 (Abdeckungs-/Auflösungs-Diagnose); SPEC-EXTRACT-001 *Build-Kanten* | `spec/spezifikation.md:339-341`, `:610-621`; `internal/hexagon/core/rules.go:342-352`, `:549-585`; `internal/cli/cli.go:123-127` | ja — Lesen der drei Funktionen gegen den Vertrag | Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben |
| F-8 | MEDIUM | „einfache Zeichenkette" und „Vorlage" sind im neuen Vertrag nicht definiert, und der vorhandene Lexer kennt als Vorlage nur `${…}` und `` $`…` ``; die einfache Kotlin-Vorlage `$name` (in d-migrate real: `"io.ktor:ktor-server-core:$ktorVersion"`), Escapes (`\$`) und Dollar-präfixierte Zeichenketten bleiben ungeklärt — ob `project(":$x")` eine Vorlage im Pfad oder der wörtliche Pfad `:$x` ist, muss die Umsetzung raten. | SPEC-EXTRACT-001 *Build-Kanten* Schritt 3; `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` | `spec/spezifikation.md:347-356`; `spec/lastenheft.md:529-531`; `internal/adapter/driven/extract/kotlin_shape.go:264-280` | ja — Kotlin-Sprachreferenz *String templates* gegen den Vertragstext | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| F-9 | MEDIUM | Der Plan verlangt die Formen „gegengeprobt an der Gradle-Kotlin-DSL, nicht aus dem Gedächtnis"; die ADR belegt sie an `grep`-Zählungen der Konsumenten und am Code, nicht an der DSL. Zwei DSL-Kontexte, in denen ein `dependencies { … }`-Block keine Modulkante trägt, sind weder Kante noch Grenze benannt: der Build-Klassenpfad `buildscript { dependencies { classpath("…") } }` (nach der Definition „auf jeder Tiefe" eine Koordinate gegen `tech`) und `project()` ohne Argument in einer JVM-Test-Suite. | slice-246 §1 (Zu entscheiden); ADR-0046 §Kontext | `docs/plan/planning/in-progress/slice-246-build-kanten-anforderung.md` §1; `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:24-48`; `spec/spezifikation.md:339-343` | nein — Urteil über die Herkunft eines Vertragstexts | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| F-10 | MEDIUM | ADR-0046 trägt keinen Re-Evaluierungs-Trigger (weder Bedingung noch *permanent*) und keine Geschichte; Modul 4 verlangt den Trigger für jede ADR, und ADR-0035 verweist für genau diese Diagnose auf ihren eigenen. | `v6.13.0` · `regelwerk/modul-04-adrs.md` §Kernidee (Modul 4); ADR-Ziel-Form | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md` (Abschnitte enden mit §Fitness Function, Z. 161) | ja — `grep -n '^## '` | ADR ohne Re-Evaluierungs-Trigger |
| F-11 | LOW | Die Lastenheft-Beschreibung nennt „Zwei Zielformen" mit wörtlicher Schreibweise; die `kotlin("…")`-Kurzform, die ADR, Spezifikation und CHANGELOG als Koordinate führen, fehlt dort und in der Historie-Zeile 0.32.0. §5 nennt `:a:b` → `a/b` „die einzige Build-Konvention", während die Zielschicht zusätzlich über den angenommenen Dateinamen `<modulverzeichnis>/build.gradle.kts` bestimmt wird. | AC-FA-EXTRACT-002; Lastenheft §5 | `spec/lastenheft.md:517-520`, `:938-940`, Historie 0.32.0 | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| F-12 | LOW | Randfälle der Grenz-Zuordnung bleiben offen: Form 1/2 prüfen, ob das *Ziel* mit `libs.`/`projects.` beginnt, sodass `implementation(platform(libs.x))` und `testFixtures(projects.x)` als *nicht erkannte Form* landen; ein `dependencies { … }` als Anweisung eines gelesenen Blocks ist „selbst ein Block" und zugleich „jede andere Anweisung"; zwei gleiche Fundstellen auf einer Zeile ergeben zwei gleiche Hinweiszeilen, ohne dass eine Entdoppelung gesagt ist (für Befunde ist sie gesagt). | SPEC-EXTRACT-001 *Build-Kanten* Schritte 2 und 5 | `spec/spezifikation.md:345-346`, `:363-374` | ja — Testfall je Randfall in slice-247 | Randfälle einer Vorrang-Folge nicht entschieden |
| F-13 | LOW | Eine Projektkante auf ein vorhandenes Modulverzeichnis, das in keiner Schicht liegt, bleibt still (Zielschicht leer), während dieselbe Kante auf ein fehlendes Verzeichnis gemeldet wird; die ADR begründet die Meldung damit, dass eine Projektkante immer intern ist — dieses Argument trüge auch den ersten Fall und ist dort nicht abgewogen. | ADR-0046 §Entscheidung 5 | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:111-121`; `spec/spezifikation.md:576-581` | nein — Abwägungsfrage | Begründung trägt weiter als die Entscheidung, die sie stützt |
| F-14 | LOW | Lastenheft, ADR und Spezifikation sagen, eine Build-Kante werde „wie ein Import" beurteilt; eine schichtlose Quelldatei bekommt im Code aber weiterhin `tech-leak` (`ruleFor` läuft auch bei leerer Schicht), eine schichtlose Build-Datei liefert dagegen gar keine Kante — auch keine Koordinate gegen `tech`. Die Abweichung steht im Text, ist aber nicht begründet. | AC-FA-EXTRACT-002; SPEC-RULE-001 *Build-Kanten* | `spec/lastenheft.md:521-527`; `spec/spezifikation.md:576-577`; `internal/hexagon/core/rules.go:17-40`, `:121-133` | ja — Code-Lesen | Zusage „wie X" weiter als ihre Ausnahmen |
| F-15 | INFO | slice-247 §1 verlangt „Quell- und Zielschicht in der Meldung"; der Vertrag aus slice-246 übernimmt die Meldungen der Import-Regeln unverändert (`Kern importiert project("…")`; `tech-leak` nennt das Symbol gar nicht). Hinweis an den Planner von slice-247. | slice-247 §1; SPEC-RULE-001 | `spec/spezifikation.md:578-580`; `internal/hexagon/core/rules.go:121-181` | ja — Wortvergleich | — |
| F-16 | INFO | `markers.ignore_symbols` und `tech` sind Teilstring-Abgleiche (`ignored`, `Tech.matches`); mit `build_edges` wirken bestehende, für Paketnamen geschriebene Einträge auch auf `project("…")`-Symbole und Koordinaten. Der Vertrag sagt das („dieselbe Wirkung"); ob das Handbuch es ausweist, entscheidet slice-247. | SPEC-RULE-001 *Build-Kanten* | `internal/adapter/driven/extract/extract.go:516-523`; `internal/hexagon/core/rules.go:1360-1366` | ja | — |
| F-17 | INFO | Die Beispiele für KMP schreiben `sourceSets { … { dependencies { … } } }`; belief-agent schreibt durchgängig `commonMain.dependencies { … }` (23 Blöcke). Die Definition „Bezeichner `dependencies`, unmittelbar gefolgt von `{`" deckt beide; die Fitness Function nennt nur die erste Form. | ADR-0046 §Fitness Function | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:73-74`, `:161-168`; `spec/spezifikation.md:340-341` | ja | — |
| F-18 | INFO | ADR-0046 ist im selben Commit `Accepted`, den dieser Review prüft, und noch nicht auf `origin/main`. Ob F-1 bis F-5 und F-10 als Änderung an ADR-0046 oder nur als Folge-ADR behoben werden dürfen, entscheiden Implementer und Architect (`AGENTS.md` §3.5, `make doc-immutable` über die Range). | `AGENTS.md` §3.5 | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:3` | ja — `make doc-immutable RANGE=…` | — |

### Adversarische Verifikation der HIGH-Findings

- **F-1:** Gegenlesart geprüft — vielleicht meint der Satz nur d-migrate und belief-agent. Er sagt
  „alle drei Konfigurationen" im selben Spiegelstrich und steht unter „Gemessen an drei lokalen
  Kotlin-Konsumenten". open-iam: `settings.gradle.kts` Z. 21-25 (Funktion `artifacts`), 43
  Artefakte in den `artifacts(…)`-Aufrufen plus `include("referenzanwendung")`; zweiter Zähler:
  `grep -ho 'project(":[^"]*")'` über alle Build-Dateien liefert 70 Treffer, alle ohne zweites `:`.
  d-migrate und belief-agent folgen der Konvention (`include("hexagon:core")` usw.) — der Befund
  betrifft einen von drei.
- **F-2:** Gegenlesart geprüft — „genau eine Datei" könnte heißen „die Wurzel-Build-Datei ist eine
  Datei". Dann trüge das Wort „gemessen" nichts, und der Vordersatz („sieht … einmal im
  Grenz-Hinweis") bliebe für d-migrate und open-iam trotzdem falsch, weil dort Exit 2 eintritt.
  Zähler 1: `git ls-files '*build.gradle.kts'` gegen die `layers`-Globs (d-migrate 50 Dateien:
  30 in Schichten, 2 unter `adapters/driving/` zugleich in `composition_root`, 1 Wurzel, 17 unter
  `test/`; open-iam 47: 41 in Schichten, 6 außerhalb, davon `referenzanwendung` in
  `composition_root` — es bleiben Wurzel, `build-logic`, `blf/bom/blf-bom`, `iam/bom/open-iam-bom`
  und die `tools/`-Fixture, also 5). Zähler 2: `find
  -name build.gradle.kts` gefiltert auf die `exclude`-Präfixe — d-migrate 17 unter `test/`, open-iam
  `build-logic/build.gradle.kts` und eine unter `tools/`; beide Zähler stimmen. Die übrigen Zahlen
  der ADR (50/24/47 Build-Dateien; 304 direkte + 35 gehüllte Projektkanten in d-migrate mit der
  genannten Verteilung; 63 in belief-agent; 70 in open-iam; 38 `kover` nur in der Wurzel; `libs.`
  nur in `build-logic` und einem Modul; kein `projects.`) bestätigt.
- **F-3:** Gegenlesart geprüft — ADR-0035 könnte nur Klasse 2 regeln. Entscheidung 2 spricht von
  „der Diagnose" und von jedem Symbol, das im Baum kein Ziel findet; SPEC-CLI-001 führt Klasse 3
  als Teil derselben Diagnose. ADR-0035 sieht den Fall selbst vor (Re-Evaluierungs-Trigger: „Dann
  trägt Entscheidung 2 nicht mehr und die Diagnose braucht eine eigene Antwort"). Dass ADR-0046
  die Abweichung offen benennt, macht sie nicht still — die Form der Ablösung fehlt.
  Widerspricht der Implementer einem der drei HIGH, läuft der Konflikt-Pfad über den Architect
  (`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz); eine
  Herabstufung allein auf Widerspruch hin ist nicht vorgesehen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.4 — Spec-Straten referenzieren abwärts | geprüft, ohne Befund: die neuen Lastenheft- und Spezifikations-Texte nennen keine ADR, keinen Slice, keine Welle, keinen Hash; die Historie-Zeile 0.32.0 nennt GitHub-Issue #15 (Präzedenz Zeile 0.31.0 mit #7) |
| AC-Form AC-FA-EXTRACT-002 (`harness/rules/ac-form.md`) | geprüft, ohne Befund: Happy, Boundary (vier), Negative, Determinismus, Out-of-Scope vorhanden, Given/When/Then-Stil; `make doc-structure` nicht selbst gelaufen |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.6 | geprüft, ohne Befund: kein Code, keine Lint-/Gate-Konfiguration, kein Move im Commit; keine Schwelle gesenkt |
| Rückwärtskompatibilität | geprüft, ohne Befund: ohne `build_edges` ändert der Vertrag nichts; der YAML-Decoder läuft mit `KnownFields(true)`, ein älteres a-check lehnt den Block also mit Exit 2 ab, wie CHANGELOG und Lastenheft sagen |
| Abweichung von #15 (keine Laufzeit-Zeile zur Plugin-Grenze) | geprüft, ohne Befund: im Lastenheft-Out-of-Scope benannt, in ADR §6 begründet; das Handbuch, auf das die ADR verweist, steht in der DoD von slice-247 |
| Grammatik gegen die DSL-Signaturen | geprüft, ohne Befund für die genannten Formen: `project(path, configuration?)`, `testFixtures(…)`, `platform(…)`, `enforcedPlatform(…)`, `kotlin(module, version?)` → `org.jetbrains.kotlin:kotlin-<module>[:<version>]` entsprechen der Kotlin-DSL; Lücken siehe F-8/F-9 |
| Rauschen an realen Build-Dateien | geprüft, ohne Befund: zeilenbasierte Näherung (Kommentare und Zeichenketten grob entfernt, Klammer-Stapel je Zeile, mehrzeilige Anweisungen nur mit ihrer ersten Zeile) — als *nicht erkannt* blieben in d-migrate 2 × `constraints { … }`, 1 × `val` (in `composition_root`) und 5 × `"testImplementation"(…)` (in der schichtlosen Wurzel, also aufgefangen); in open-iam 1 × `libs.` (plus 2 in `build-logic`); in belief-agent keine. Geltungsbereich: nur die drei Konsumenten, nur getrackte `build.gradle.kts` |
| Implementierbarkeit Zeilen-Zuordnung und Zielschicht | geprüft, ohne Befund: „Zeile des ersten Codezeichens" ist eindeutig, verlangt aber Zerlegung auf Token-Ebene, weil `kotlin_split.go` Zeilen nur je Top-Level-Anweisung führt; Zielschicht über `LayerOf` auf einem Pfad ohne Datei ist mit dem reinen Glob-Abgleich umsetzbar und ausdrücklich gegen `layerOfCand` abgegrenzt; `lateral`, `lateralSlice`, `portLocality`, `adapter_sink` arbeiten auf einem solchen Pfad ohne Dateizugriff |
| Sortierung, Entdoppelung der Befunde, Determinismus | geprüft, ohne Befund: totale Ordnung aus SPEC-DET-001 greift; „byte-gleiche Befundzeilen einmal" ist eindeutig; die Glob-Auflösung von `shapes` sortiert und entdoppelt |
| Index, Versions-Bumps, CHANGELOG, `docs/user/releasing.md` | geprüft, ohne Befund: ADR-Index-Zeile vorhanden, Lastenheft 0.32.0 und Spezifikation 0.42.0 mit Historie-Zeile, CHANGELOG `[Unreleased]` trägt den Eintrag, `releasing.md` nennt 0.32.0 |
| Kommentar-Klassen (`AGENTS.md` §3.7) im Diff | geprüft, ohne Befund: der Diff enthält Vertragstext und eine YAML-Kommentarzeile im Schema-Beispiel (Zusage), keine Chronik |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 7 |
| LOW | 4 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Messaussage über mehrere Konsumenten an einem Teil gemessen ·
Accepted-ADR in einem Punkt abgelöst ohne `Supersedes` · Fail-closed-Regel aus einem
Nachbar-Vertrag ohne Prüfung an der neuen Eingabeform übernommen · Widerspruch ADR ↔ Spezifikation ·
Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben · Lexik-Vertrag ohne
Gegenprobe an der Sprache · ADR ohne Re-Evaluierungs-Trigger · Formen-Liste zwischen Straten nicht
deckungsgleich · Randfälle einer Vorrang-Folge nicht entschieden · Begründung trägt weiter als die
Entscheidung, die sie stützt · Zusage „wie X" weiter als ihre Ausnahmen

Zwei Klassen treffen offene Register-Einträge, die bei 2× stehen:
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (F-6, F-7 — ein Vorgang) und
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (F-8, F-9 — ein Vorgang). F-1/F-2 berühren
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (Risiko in §6 des Plans): gemessen wurde an drei
Konsumenten, die Schlüsse gelten für einen bzw. zwei. Zuordnung und Zähler entscheidet die
Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja — drei HIGH (F-1, F-2: nachweislich falsche Messaussagen in einer
Accepted-ADR; F-3: Teil-Ablösung von ADR-0035 ohne `Supersedes`) und sieben MEDIUM. Der Kern der
Entscheidung — Lexik von `shapes`, Kanten durch dieselben Regeln, Grenz-Hinweis statt Stille — ist
an den Konsumenten tragfähig: die erkannten Formen decken dort praktisch alle realen Anweisungen,
und die Zahlen der ADR stimmen. Was nicht trägt, sind zwei Folgerungen aus der Messung (Konvention
`:a:b` → `a/b`, eine schichtlose Datei) und damit die Kosten, mit denen ein Konsument den Block
einschaltet.

**Übergabe:** Findings an den Implementer von slice-246. Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
