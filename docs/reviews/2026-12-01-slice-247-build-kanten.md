# Review-Report: slice-247 (Build-Kanten, Umsetzung) — 2026-12-01

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0046 (Accepted), gegen die Folge-ADR ADR-0047
(Proposed, Teil dieses Reviews) und gegen die Hard Rules. Die DoD prüft der Verifier.

**Gegenstand:** Commit-Range `cf600f5..d940a25`: `555dfd4` (Plan-Änderung), `231632f` (Code),
`d940a25` (Doku, ADR-0047). Plan: slice-247 (`in-progress/`). Auslöser: GitHub-Issue #15.

**Skill:** `.harness/skills/reviewer.md` @ `5b349a7` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `d940a25` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-247 samt Plan-Änderung; Reviews zu slice-246 (`2026-12-01-slice-246-build-kanten-anforderung`,
  `2026-12-01-slice-246-build-kanten-delta`)
- AC-FA-EXTRACT-002; SPEC-CONF-001 (`build_edges`), SPEC-EXTRACT-001 (*Build-Kanten*), SPEC-RULE-001
  (*Build-Kanten*), SPEC-CLI-001 (Abdeckungs-Diagnose, Build-Hinweis, Auflösungs-Diagnose)
- ADR-0046, ADR-0047; `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR);
  `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice
- Code: der gesamte Diff, dazu `rules.go` (`Evaluate`, `ruleFor`, `directionRule`, `impurityFinding`),
  `extract.go` (`filterIgnored`), `kotlin_shape.go` (Lexer), `cli.go` (`Run`, Hinweis-Reihenfolge)
- Konsumenten (nur gelesen, Kopien der getrackten `*.kt`, `*.kts` und `.a-check.yml` im Scratch des
  Laufs): d-migrate, belief-agent, open-iam

**Gelaufene Sensoren und Proben:**

- `make doc-check`: Exit 0, 0 Befunde · `make doc-structure`: Exit 0 ·
  `make doc-immutable RANGE=cf600f5..HEAD`: Exit 0, 0 Befunde · `make suppression-check`: Exit 0
- `make test` mit einer lokalen Probe-Datei (26 Eingaben an `gradleKotlinEdges`, danach gelöscht):
  Ergebnisse in den Findings und Negativbefunden.
- **Mutation 1** (`sortNotes` ohne Sortierung **und** ohne Entdopplung): `make test` Exit 0, die ganze
  Suite grün → M-1. **Kontroll-Mutation** an derselben Funktion (erste Fundstelle verworfen):
  `make test` Exit 2, rot in `TestBuildEdges_ModuleResolution` (`Hinweise: got [… :gone], want [… :dup … :gone]`),
  `TestBuildEdges_NoticeAndRoot`, `TestBuildEdges_NoticeCap` und `TestBuildEdges_LayerlessAndCompositionRoot`.
  Die Mutation erreicht also die Tests. Beide Mutationen sind zurückgesetzt, `git status` ist sauber.
- **Byte-Gleichheit ohne `build_edges`:** Bild aus `cf600f5` (temporärer Worktree, danach entfernt)
  gegen `a-check:dev` aus `d940a25`. Verglichen wurden stdout, stderr und Exit-Code an vier Bäumen
  (Kopien von d-migrate, belief-agent, open-iam und a-check selbst). Alle vier sind identisch.
  Geltungsbereich: Scan-Ausgabe von Bäumen ohne `shapes`. `shapes` deckt die Suite (14
  Kotlin-Shape-Tests, grün); `--print-config` unterscheidet sich absichtlich (I-2).
- **Gegenprobe der ADR-0047-Zahlen** mit `a-check:dev`. Nur `build_edges`: d-migrate 58 Befunde. Davon
  stehen 28 in `build.gradle.kts` (Wurzel); die übrigen 30 nach Konfiguration, zweiter Zähler über
  `sed` auf die Befundzeilen: `testRuntimeOnly` 15, `testImplementation` 14,
  `testFixturesImplementation` 1. belief-agent: 2 Befunde, beide in `commonTest.dependencies`. open-iam:
  0. Mit der Handbuch-Empfehlung (`composition_root` + `ignore_configurations: ["test*", "*Test*", kover]`)
  haben alle drei 0 Befunde und Exit 0. Die Quellsatz-Form in belief-agent: 11 × `commonMain.dependencies`
  und 12 × `commonTest.dependencies`, also 23. Die Zahlen der ADR stimmen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | MEDIUM | `sortNotes` sortiert und entdoppelt die Build-Fundstellen. Ohne beides bleibt die ganze Suite grün (Mutation 1). Die Sortierung ist tragend: `BuildImports` hängt erst die Fundstellen der Anweisungen an, dann die der Projektkanten ohne Modulverzeichnis. Eine `:gone`-Kante auf Zeile 2 stünde ohne Sortierung hinter einem `libs.…` auf Zeile 5. Der Kommentar von `TestBuildEdges_NoticeCap` sagt „sorted by (path, line)“ zu. Die Assertion prüft nur, ob Zeile 2 vorkommt und Zeile 13 fehlt, und alle zwölf Fundstellen kommen dort aus derselben, schon geordneten Quelle. Keine Fixture enthält zwei byte-gleiche Fundstellen. | `AGENTS.md` §5 Regel 15 (Mess-Regeln); SPEC-CLI-001 (Build-Hinweis: Sortierung, byte-gleiche Zeilen einmal) | `internal/hexagon/core/build.go:232`; `internal/cli/cli_build_test.go:101-102` | ja — Mutation 1 grün, Kontroll-Mutation rot | Testkommentar sagt mehr zu, als seine Assertion prüft |
| M-2 | MEDIUM | ADR-0047 löst einen Satz der `Accepted` ADR-0046 ab. Ihr Kopf hat aber kein Feld `Supersedes`; die Ablösung steht nur im Titel und im Fließtext von `Bezug:`. Die MADR-Ziel-Form führt `Supersedes` als Kopf-Feld, und die beiden bisherigen ablösenden ADRs (ADR-0022, ADR-0044) tragen es. Der Plan schreibt „`Supersedes` den letzten Satz von Punkt 3“, die ADR nicht. Wer ADR-0046 Punkt 3 liest, findet dort keinen Verweis; ADR-0046 ist immutabel und kann keinen bekommen. Als Zeiger bleiben nur dieses Kopf-Feld und der Index. | `AGENTS.md` §3.5; `v6.13.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR) | `docs/plan/adr/0047-ignore-configurations-wirksame-konfiguration.md:3-11` | ja — Kopf gegen ADR-0022/ADR-0044 | Kopf-Feld der ADR unvollständig zur Entscheidung |
| M-3 | MEDIUM | Die Plan-Änderung nennt ADR-0047 ausdrücklich einen „vierten Liefer-Punkt neben den dreien des DoD“ und erklärt ihn für „gebündelt mit dem Konfigurations-Punkt“. Die DoD ist unverändert: Der Konfigurations-Punkt nennt weder ADR-0047 noch die wirksame Konfiguration oder die Muster. Damit steht die Bündelung nur in der Prosa. `make doc-structure` misst die Größenregel an der DoD und sieht drei Punkte, der Plan selbst zählt vier. Modul 5 nennt mehr als drei Liefer-Punkte „zu groß“; die vorab benannte Rückführung (§4) ist nicht erwogen. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice; `AGENTS.md` §6 Schritt 4 | `docs/plan/planning/in-progress/slice-247-build-kanten.md:30-38`, `:46-52` | ja — `make doc-structure` (grün, misst die DoD) gegen den Plantext | Plan-Änderung ohne Nachzug in der DoD |
| L-1 | LOW | Die benannte Koordinate wird nur erkannt, wenn **jedes** weitere benannte Argument ein Literal ist. SPEC-EXTRACT-001 Schritt 3 lässt „optionale weitere benannte Argumente“ ohne Formvorgabe zu. Probe: `implementation(group = "g", name = "a", version = libs.versions.x.get())` wird zur Fundstelle *nicht erkannte Form*, nicht zur Koordinate `g:a`. Die Kante bleibt im Build-Hinweis sichtbar und geht nicht still verloren. | SPEC-EXTRACT-001 *Build-Kanten* Schritt 3 | `internal/adapter/driven/extract/gradle_kotlin.go:447-455` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| L-2 | LOW | Ein Literal mit Dollar-Präfix ohne `$` im Inhalt (`implementation($$"g:a:1")`) wird zur Fundstelle *Vorlage …*. Nach dem Vertrag ist es keine einfache Zeichenkette und enthält keine Vorlage („jedes `$` in ihrem **Inhalt**“). Es ist damit *nicht erkannte Form*. `literalForm` prüft den ganzen Token-Text samt Präfix. Beide Formen landen im Hinweis. | SPEC-EXTRACT-001 *Build-Kanten* Schritt 3/5 | `internal/adapter/driven/extract/gradle_kotlin.go:500-505` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| L-3 | LOW | `ignore_configurations` gilt mit der Semantik von `path.Match`: Neben `*` und `?` sind Zeichenklassen `[…]` und `\`-Escapes wirksam. Probe: `[k]over` nimmt `kover` aus. Vertrag (ADR-0047 Punkt 2, SPEC-CONF-001, SPEC-EXTRACT-001) und Handbuch nennen nur `*` und `?`. Der Code-Kommentar sagt ebenfalls nur „`*` and `?` as in path.Match“. Das Beispiel `test[` für Exit 2 setzt `[` stillschweigend als Syntax voraus. | ADR-0047 Punkt 2; SPEC-CONF-001 | `internal/hexagon/core/build.go:89`; `internal/adapter/driven/extract/gradle_kotlin.go:314-322` | ja — Probe | Implementierung legt fest, was der Vertrag offenlässt |
| L-4 | LOW | Die Quellsatz-Regel erkennt den Quellsatz an der Schreibweise, nicht daran, dass einer gemeint ist. Jeder Empfänger in `X.dependencies {` wird zum Präfix. Probe: `project.dependencies { implementation(…) }` ergibt `projectImplementation`, `kotlin { sourceSets { main { dependencies { … } } } }` ergibt `mainImplementation`. Nach Gradles Konvention für den Quellsatz `main` (ohne Präfix) heißt die Konfiguration `implementation`; im Repo ist das nicht belegt. Meist ist das die fail-sichere Richtung, aber nicht immer: `project.dependencies { testImplementation(…) }` ergibt `projectTestImplementation`, und das trifft `*Test*`, obwohl Gradles `testImplementation` es nicht trifft. Die Kante entfiele dann still. „So benennt Gradle sie“ (ADR-0047 Punkt 1) gilt für KMP-Quellsätze. Die Konsequenzen nennen nur die *nicht erkannte* Schreibweise, keine falsch erkannte. | ADR-0047 Punkt 1 und §Konsequenzen | `internal/adapter/driven/extract/gradle_kotlin.go:188-213`; `docs/plan/adr/0047-ignore-configurations-wirksame-konfiguration.md:34-41`, `:63-65` | teils — Probe für die Präfixe; Gradles `main`-Regel nein | Erkennung an der Schreibweise statt am Gegenstand |
| L-5 | LOW | Ausgenommen sind nur Blöcke, deren Kopf wörtlich `buildscript`, `subprojects` oder `allprojects` heißt. ADR-0046 begründet die Ausnahme damit, dass dort „Abhängigkeiten **anderer** Projekte“ stehen, die der Datei sonst falsch zugerechnet würden. Dieselbe Begründung trifft auf `project(":x") { dependencies { … } }`, `configure(subprojects) { dependencies { … } }` und `subprojects.forEach { it.dependencies { … } }` zu. Probe: alle drei liefern Kanten, die der lesenden Datei zugerechnet werden. Der Code folgt dem Wortlaut der Spezifikation. Bei der Wurzel in `composition_root` (Handbuch-Empfehlung) bleiben die Schicht-Regeln still. | ADR-0046 Punkt 2; SPEC-EXTRACT-001 *Build-Kanten* Schritt 2 | `internal/adapter/driven/extract/gradle_kotlin.go:24-30`; `spec/spezifikation.md:340-345` | ja — Probe | Erkennung an der Schreibweise statt am Gegenstand |
| L-6 | LOW | Handbuch-Historie 1.49 und der `--print-config`-Kommentar nennen die Modulauflösung als „`a/b` oder eindeutiger Verzeichnisname, sonst `modules`“. Im Code ist `modules` die **erste** Stufe und gewinnt auch gegen einen Treffer der Stufen 2 und 3. Der Handbuch-Absatz „Wo das Modul liegt“ sagt „sucht a-check das Verzeichnis `a/b`“, ohne die Bedingung, dass dort eine von `files` getroffene Build-Datei liegt. | SPEC-EXTRACT-001 *Build-Kanten* Schritt 4; ADR-0046 Punkt 4 | `docs/user/benutzerhandbuch.md:854-858`, `:1263`; `internal/cli/cli.go:446` | ja — Wortvergleich gegen `moduleIndex.resolve` | Doku nennt die Auflösungs-Reihenfolge anders als der Code |
| L-7 | LOW | §1 schließt weiterhin „**Der Vertrag.** *Ein Folge-Slice hat ihn geliefert:* slice-246“ aus. Direkt darüber steht die Plan-Änderung, mit der der Slice eine Vertragsänderung mitnimmt (ADR-0047, SPEC-CONF-001, SPEC-EXTRACT-001). Der Ausschluss ist nicht angepasst. slice-246 ist zudem Vorgänger, kein Folge-Slice. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice (Klasse 1 der Abgrenzung) | `docs/plan/planning/in-progress/slice-247-build-kanten.md:40-42` | ja — Wortvergleich | Teilersetzung lässt alten Wortlaut stehen |
| L-8 | LOW | In `555dfd4` und `231632f` existiert ADR-0047 noch nicht. Die Plan-Änderung verlinkt sie also ins Leere, und der Code-Commit setzt ihre Semantik (wirksame Konfiguration, Muster) um und nennt sie in der Message, bevor die ADR im Baum steht. Sie entsteht erst in `d940a25`. Für die Sub-Area `ADR` gilt nach `harness/conventions.md` „ADR vor Code“. `make doc-check` auf HEAD ist grün, auf den beiden Zwischenständen hätte es einen toten Link. | `harness/conventions.md` §Modus-Deklaration (`ADR`: Greenfield); `AGENTS.md` §5 Regel 1 | Commits `555dfd4`, `231632f` | ja — `git ls-tree -r --name-only 231632f docs/plan/adr` (keine 0047) | Code vor seiner ADR committet |
| I-1 | INFO | Fail-sicher und sichtbar, aber vom Konsumenten kaum steuerbar: Der Aufruf als Zeichenkette (`"kover"(project(…))`), Backtick-Konfigurationen und `if`-Ausdrücke werden zu *nicht erkannte Form*. Die Ausnahme aus `ignore_configurations` erreicht sie nicht, weil die Konfiguration kein Bezeichner ist. Quellsätze in `getByName(…)`/`named(…)` und JVM-Test-Suites (`testing { suites { … } }`) bleiben ohne Präfix und werden beurteilt. Das ist vertragskonform; Re-Evaluierungs-Trigger von ADR-0046/ADR-0047. | ADR-0046 Punkt 3; ADR-0047 §Re-Evaluierungs-Trigger | `gradle_kotlin.go:289-292` | ja — Probe | — |
| I-2 | INFO | `--print-config` gibt jetzt fünf Kommentarzeilen zu `build_edges` aus und ist damit nicht mehr byte-gleich zum Stand vor dem Slice. Die Boundary „ohne Block byte-gleich“ des Lastenhefts spricht vom Scan. Die Vorlage ist kein Scan; die Änderung ist beabsichtigt. | AC-FA-EXTRACT-002 Boundary (ohne Block) | `internal/cli/cli.go:443-447` | ja — `diff` der beiden `--print-config` | — |
| I-3 | INFO | `markers.ignore_symbols` verwirft eine aufgelöste Kante wie einen Import. Eine Projektkante **ohne** Modulverzeichnis erscheint aber im Build-Hinweis, auch wenn ihr Symbol `project("…")` ein `ignore_symbols`-Eintrag trifft. Der Vertrag lässt das offen. `ignoredSymbol` dupliziert `ignored` aus `extract.go` (gleiche Semantik, zwei Orte). | ADR-0046 Punkt 5 | `internal/hexagon/core/build.go:135-151`, `:220-229` | ja — Code-Lesen | — |
| I-4 | INFO | Quell- und Zielschicht hängen daran, dass ein `layers`-Glob die **Build-Datei** im Modulverzeichnis trifft. Sind die Schicht-Globs auf `src/` geschnitten (`domain/src/**`), bleibt die Kante still. Das ist sichtbar nur über den Abdeckungs-Hinweis, der die Build-Datei der Quelle nennt. Das Handbuch sagt es nicht als Bedingung. Die drei Konsumenten schneiden auf Modulverzeichnisse und sind nicht betroffen. | SPEC-RULE-001 *Build-Kanten*; ADR-0046 Punkt 5 | `docs/user/benutzerhandbuch.md:825-886` | nein — Urteil über eine Erwartung | — |

### Adversarische Verifikation

Kein HIGH-Finding. Geprüfte HIGH-Kandidaten:

- **Accepted-ADR überschrieben?** `git diff cf600f5..d940a25 -- docs/plan/adr/0046-*` ist leer,
  `make doc-immutable RANGE=cf600f5..HEAD` liefert 0 Befunde. Die Korrektur läuft als Folge-ADR; das ist
  die richtige Form nach `AGENTS.md` §3.5. Das fehlende Kopf-Feld steht als M-2.
- **Nachweislich falsche Zahl in ADR-0047?** Alle Zahlen sind mit einem zweiten Zähler nachgemessen
  und stimmen (siehe Proben).
- **Stiller Kantenverlust?** Der einzige gefundene Pfad, auf dem eine echte Kante ohne Fundstelle
  verschwindet, braucht `project.dependencies { test…(…) }` zusammen mit einem Muster, das nur über
  das falsche Präfix trifft (L-4). Gemessen kommt er in keinem der drei Konsumenten vor.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Formen (ADR-0046 Punkt 3, Tabelle) | geprüft, ohne Befund außer L-1/L-2: alle vier Projektkanten-Formen, Eigenbezug, Koordinate mit und ohne Version, die Version als Vorlage (`"g:a:${foo("x")}"`), `kotlin(m)`/`kotlin(m, v)`, die Hüllen einmal gelöst; doppelte Hülle → *nicht erkannte Form* |
| Kotlin-Lexik (Probe) | geprüft, ohne Befund: `;`-getrennte Anweisungen (zwei Kanten, Zeile 1), Umbruch mitten im Aufruf (Zeile der ersten Codezeichen), Block- und Zeilenkommentar im Aufruf und davor, Klammer in einer Zeichenkette, Zeichenliteral `'{'`, escapte Anführungszeichen (`\` im Projektpfad → *nicht erkannte Form*), Roh-Zeichenkette → *nicht erkannte Form*, nachgestellter Block auf der Folgezeile, `X . dependencies` mit Umbruch und Kommentaren dazwischen |
| Vorrang-Folge der Fundstellen | geprüft, ohne Befund: Hülle zuerst gelöst (`platform(libs.bom)` → Versionskatalog), dann Katalog · Accessor · Vorlage · andere; ohne Modulverzeichnis nur bei erkannter Projektkante |
| Blöcke | geprüft, ohne Befund außer L-5: jede Tiefe, `commonMain.dependencies`, verschachteltes `dependencies` einmal als eigener Block, `buildscript`/`subprojects`/`allprojects` samt Verschachtelung ausgenommen, Kommentar und Zeichenkette mit `dependencies { … }` keine Kante |
| Modulauflösung | geprüft, ohne Befund außer L-6: drei Stufen in der Reihenfolge des Vertrags, Modul-Menge vor `exclude`, mehrdeutige Stufe 3 → Fundstelle |
| Quell-/Zielschicht, Kandidat, `composition_root`, schichtlose Build-Datei | geprüft, ohne Befund: `importTarget` ordnet `Cand` über `LayerOf` zu; der Kandidat speist `lateral-adapter`/`lateral-slice`/`port-locality`; `composition_root` über `Evaluate` (Schicht-Regeln aus, `tech-leak` mit `forbid` aktiv) und ohne Fundstelle; schichtlos → `wrong-direction` aus `(ohne Schicht)` |
| `exclude`, Entdopplung, Sortierung und Ort des Build-Hinweises | geprüft: Überspringen und Modul-Menge vor `exclude` getestet; Ort nach der Grenz- und vor der Auflösungs-Diagnose, Kappung wie bei den übrigen Hinweisen; Sortierung und Entdopplung umgesetzt, aber ungetestet (M-1) |
| Abdeckung und Auflösungs-Diagnose | geprüft, ohne Befund: gelesene Build-Dateien zählen in `UncoveredFiles`, eine zugleich gescannte Datei einmal; `LayerResolutions` sieht nur die Quelldateien (der offene Punkt N-10 aus dem Delta-Review zu slice-246 ist damit eindeutig) |
| Geteilte Stellen (Frage 3) | geprüft, ohne Befund: Die Token-Spur des `splitter` hängt nur an und berührt `stmts` nicht; `lexKotlin` verliert nur den ungenutzten Rückgabewert; `importTarget` ruft für Importe ohne `Pre` `targetLayer` mit unveränderten Argumenten; `UncoveredFiles` ist für eindeutige Pfade unverändert; `InsideRoot` hat denselben Meldungstext. Gemessen: Byte-Gleichheit an vier Bäumen (siehe Proben) |
| Konfiguration, fail-closed | geprüft, ohne Befund: jeder Ladefall aus SPEC-CONF-001 in `TestNewBuildEdges_FailClosed`, unbekannter Schlüssel über `KnownFields` (CLI-Test) |
| `AGENTS.md` §3.1–§3.6 | geprüft, ohne Befund: `make suppression-check` grün, kein Move, keine Schwelle gesenkt, ADR-0046 unverändert; die `+`-Zeilen unter `spec/` nennen keine ADR, keinen Slice und keinen Hash |
| `AGENTS.md` §3.7 (Kommentare im Diff) | geprüft, ohne Befund: Die neuen Kommentare tragen Zusage, Kopplung oder Abgrenzung im Indikativ; keiner beschreibt eine verworfene Alternative oder einen abwesenden Text. Den Kommentar in `ignoredConfiguration` erfasst L-3 |
| Doku gegen Verhalten | geprüft, ohne Befund außer L-6/I-4: Die Beispielmeldung `core-impurity: Kern importiert project(":adapters:persistence")` und der Hinweis-Block im Handbuch entsprechen der Ausgabe; die Empfehlung `["test*", "*Test*", kover]` bringt alle drei Konsumenten auf 0 Befunde; README/README.de und CHANGELOG `[Unreleased]` widersprechen dem Verhalten nicht |
| ADR-0047 Begründung (Frage 4) | geprüft: Die Kontext-Zahlen sind nachgemessen; die Namensregel stimmt für KMP-Quellsätze (`commonTest` + `implementation` → `commonTestImplementation`); die Folge-ADR ist die richtige Form. Befunde M-2, L-3, L-4 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 8 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Testkommentar sagt mehr zu, als seine Assertion prüft · Kopf-Feld der
ADR unvollständig zur Entscheidung · Plan-Änderung ohne Nachzug in der DoD · Code entscheidet eine
Randform anders als der Vertragswortlaut · Implementierung legt fest, was der Vertrag offenlässt ·
Erkennung an der Schreibweise statt am Gegenstand · Doku nennt die Auflösungs-Reihenfolge anders als der
Code · Teilersetzung lässt alten Wortlaut stehen · Code vor seiner ADR committet

M-1 trägt die Klasse von `BEO-GATE/testbeschreibung-weiter-als-assertion`. Die Regel steht seit
slice-215 im Reviewer-Skill und bindet den Schreibenden über `harness/rules/mess-regeln.md`.
*Teilersetzung lässt alten Wortlaut stehen* hat denselben Namen wie N-7 aus dem Delta-Review zu
slice-246. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** nein, kein HIGH. Die drei MEDIUM sind vor dem Abschluss zu klären: M-1 (Test
für Sortierung und Entdopplung des Build-Hinweises), M-2 (Kopf-Feld der Folge-ADR, solange sie
`Proposed` ist) und M-3 (DoD und Größenregel gegen die Plan-Änderung).

Inhaltlich setzt der Code den Vertrag in allen geprüften Punkten um. Abweichungen gibt es nur in
Randformen (L-1, L-2, L-3), und sie bleiben im Build-Hinweis sichtbar. Ohne `build_edges` ist die
Ausgabe an vier Bäumen byte-gleich, und die Zahlen der Gegenprobe stimmen.

**Übergabe:** Findings an den Implementer von slice-247. Widerspricht er einem MEDIUM, genügt
Annahme oder Begründung; den Konflikt-Pfad über den Architect braucht es erst ab HIGH. Dieser Report
ist Lauf-Beleg, keine Verifikation — die DoD prüft der Verifier getrennt (Modul 11).
