# Review-Report: slice-246 (Delta-Re-Review) — 2026-12-01

**Review-Art:** Delta-Re-Review (Modul 10). Unabhängiger Lauf in frischem Kontext, kein
Selbst-Review. Geprüft wird das Fix-Delta gegen die Findings F-1 bis F-18 des ersten Reviews dieses
Slice und darauf, ob es neue Widersprüche erzeugt hat: zwischen Lastenheft, ADR und Spezifikation,
gegenüber dem Code, auf dem die Umsetzung aufsetzt, und gegenüber den Hard Rules. Die Messaussagen
habe ich an den lokalen Checkouts der drei genannten Konsumenten selbst nachgemessen (nur gelesen,
Kopien der Build-Dateien im Scratch-Verzeichnis des Laufs).

**Gegenstand:** Commit `08f0ea9` (slice-246, AC-FA-EXTRACT-002, ADR-0046), Fix-Delta auf
`337b525`. Beide Commits sind nicht gepusht; `origin/main..HEAD` umfasst 17 Commits.

**Skill:** `.harness/skills/reviewer.md` @ `5b349a7` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein; er zitiert Kennungen, nicht Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `08f0ea9` fest.

**Eingangs-Kontext:**

- erster Review dieses Slice (`2026-12-01-slice-246-build-kanten-anforderung.md`, F-1 bis F-18)
- Slice-Plan slice-246 (`in-progress/`), Folge-Slice slice-247 (`open/`)
- ADR-0046 (Stand `08f0ea9` und `337b525`), ADR-0035, ADR-0029, ADR-0013
- AC-FA-EXTRACT-002, Lastenheft §5, SPEC-CONF-001, SPEC-EXTRACT-001 (*Build-Kanten*),
  SPEC-RULE-001 (*Build-Kanten*), SPEC-CLI-001 (Abdeckungs-, Grenz-, Auflösungs- und
  Port-Scope-Diagnose, Build-Hinweis)
- Code: `internal/hexagon/core/rules.go` (`Evaluate`, `ruleFor`, `directionRule`, `edgeAllowed`,
  `UncoveredFiles`, `LayerResolutions`), `internal/cli/cli.go` (Hinweis-Reihenfolge, `noticeLimit`),
  `internal/adapter/driven/extract/kotlin_shape.go` (`$`-Behandlung), `tools/archive-wave/` (Umgang
  mit Review-Reports)
- `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-04-adrs.md` §Hard Rule für Accepted-ADRs und
  §Nachzug ist keine Überschreibung; `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad
  als Rollen-Sequenz
- Konsumenten (nur gelesen): open-iam (`c444cda`), d-migrate, belief-agent — je `.a-check.yml`,
  `settings.gradle.kts`, alle `build.gradle.kts`

**Gelaufene Sensoren:**

- `make doc-immutable RANGE=origin/main..HEAD`: Exit 0, 0 Befunde
- `make doc-immutable RANGE=337b525..HEAD`: Exit 2, ein Befund `core-drift-vcs` an
  `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:3`
- `make doc-structure`: Exit 2, ein Befund `section-marker-missing` an `spec/lastenheft.md:501`.
  Derselbe Befund kommt auch auf `337b525` (gemessen in einem Worktree).
- `make doc-check`: Exit 0
- Zerlegbarkeit: Das veröffentlichte `a-check:dev` lief mit `shapes` (Dialekt `kotlin`,
  `files: ["**/build.gradle.kts"]`) über Kopien **aller** Build-Dateien der drei Konsumenten
  (47 / 50 / 24). Ergebnis jeweils Exit 1 mit `shape-unlisted`-Befunden in jeder Datei; es gab
  **keinen** Exit 2. Jede Datei lässt sich zerlegen.

---

## Status der Findings aus dem ersten Review

| Finding | Status | Beleg |
|---|---|---|
| F-1 (HIGH, Konvention `:a:b` → `a/b`) | **behoben** | Nachgemessen über die drei Stufen (Modul-Menge = Verzeichnisse aller `build.gradle.kts`, vor `exclude`), Muster `project( *(path *= *)?"…"` über alle Build-Dateien. open-iam: 70 Kanten, 12 Pfade, alle über **Stufe 3**, jeweils genau ein Verzeichnis. d-migrate: 339 Kanten, 44 Pfade, alle über Stufe 2; die 10 `kover`-Ziele unter `test/` lösen nur auf, weil die Modul-Menge **vor** `exclude` gebildet wird. belief-agent: 63 Kanten, 16 Pfade, alle über Stufe 2. Unaufgelöst oder mehrdeutig: 0. Kein letzter Pfadteil kommt in einem der drei Bäume doppelt vor. Stufe 3 trifft auch das richtige Verzeichnis: `settings.gradle.kts` von open-iam setzt `projectDir = file("$directory/$name")`, der letzte Pfadteil ist also der Modulname. Geltungsbereich: Projektpfade als einfache Zeichenkette, in Dateien unter `build/` liegen keine. |
| F-2 (HIGH, „genau eine Datei") | **teilweise** — verschoben nach N-3 | Die falsche Zählung ist gestrichen, und kein Konsument endet mehr in Exit 2. Die neue Konsequenz trägt aber wieder eine falsche Zahl (N-3) und nennt nicht, was der erste Lauf sonst ausgibt (N-4, N-9). |
| F-3 (HIGH, ADR-0035 ohne `Supersedes`) | **behoben** | Die Grenz-Diagnose in SPEC-CLI-001 ist wortgleich mit dem Stand vor dem Slice (Diff `337b525^..HEAD`). Der Build-Hinweis ist ein eigener Block. ADR-0035 Entscheidung 2 gilt der Grenz-Diagnose der Import-Symbole. Ihr Grund — ein fehlendes Ziel ist von externem Code nicht unterscheidbar — trifft auf eine Projektkante nicht zu: `project(":x")` bezeichnet immer ein Modul desselben Builds. Die Begründung trägt. |
| F-4 (MEDIUM, `exclude` → Exit 2) | **behoben** | Lastenheft-Negative, SPEC-CONF-001 und ADR Punkt 1 lassen eine ausgenommene Datei aus. Nachgemessen: d-migrate (17 Dateien unter `test/`) und open-iam (`build-logic`, `tools/`) enden nicht in Exit 2. |
| F-5 (MEDIUM, `composition_root` ADR ↔ SPEC) | **behoben** | Nach ADR Punkt 6 und SPEC-EXTRACT-001 Schritt 5 liefert eine Datei unter `composition_root` keine Fundstelle; die Ausnahme in der ADR ist entfallen. |
| F-6 (MEDIUM, Rahmen der Grenz-Diagnose) | **behoben** | Die Grenz-Diagnose ist unverändert. Der Build-Hinweis hat eigene Kopfzeile und eigene Abhilfe-Zeile (SPEC-CLI-001). |
| F-7 (MEDIUM, Abdeckung/Auflösung) | **behoben**, ein Rest als N-10 | Festgelegt ist: Die Abdeckung zählt gelesene Build-Dateien. Eine Datei, die zugleich ein `languages`-Glob trifft, steht einmal. Die Auflösungs-Diagnose zählt nur Import-Symbole. |
| F-8 (MEDIUM, `$name`, Escapes) | **behoben** | Jedes `$` ist eine Vorlage, und `\` ist in P/G/A ausgeschlossen. Der Lexer kennt Dollar-präfixierte Zeichenketten (`dollarPrefixedString`), die der Vertrag als „nicht einfach" ausnimmt. |
| F-9 (MEDIUM, `buildscript`, `project()`) | **behoben** | `buildscript` ist ausgenommen, `project()` ist Eigenbezug. Die neuen Formen (benannte Koordinate, `kotlin(m, v)`, `project(path, configuration)`) entsprechen den Signaturen der Kotlin-DSL. |
| F-10 (MEDIUM, kein Trigger) | **behoben**, aber siehe N-2 | Ein Abschnitt *Re-Evaluierungs-Trigger* mit drei beobachtbaren Bedingungen ist da, ebenso eine *Geschichte*. Deren erste Zeile ist falsch (N-2). |
| F-11 (LOW, Formen-Liste, §5) | **behoben** | Das Lastenheft nennt Kurzform und benannte Form. §5 spricht von „die Gradle-Konventionen", die Historie-Zeile 0.32.0 ist nachgezogen. |
| F-12 (LOW, Randfälle Vorrang-Folge) | **behoben** | Die Hülle wird zuerst gelöst (`platform(libs.x)` → Versionskatalog). Ein verschachteltes `dependencies` ist ein eigener Block. Byte-gleiche Hinweiszeilen erscheinen einmal. Zum Lastenheft-Wortlaut siehe N-8. |
| F-13 (LOW, Kante auf vorhandenes schichtloses Modul still) | **offen** | Das Delta berührt den Punkt nicht; die Commit-Message nennt F-13 nicht. Beim ersten Lauf in d-migrate betrifft das gemessen 10 `kover`-Kanten auf `test/`-Module. |
| F-14 (LOW, „wie ein Import" mit Ausnahme) | **behoben** | Eine schichtlose Build-Datei wird beurteilt wie eine schichtlose Quelldatei (`wrong-direction` mit `(ohne Schicht)`, `tech-leak`) und erscheint im Abdeckungs-Hinweis. Das deckt sich mit `Evaluate`/`ruleFor` und `UncoveredFiles`. |
| F-15 (INFO, Meldung in slice-247) | **behoben** | slice-247 §1 nennt die Meldung der Import-Regel mit dem Symbol `project("…")`. |
| F-16 (INFO, Teilstring-Muster) | unverändert, ohne Aktion | Die Wirkung steht in ADR §Konsequenzen. |
| F-17 (INFO, `commonMain.dependencies`) | **behoben** | ADR §Kontext und §Fitness Function nennen die Form. |
| F-18 (INFO, Änderung an `Accepted`) | führt zu N-1 und N-2 | Das Delta hat ADR-0046 direkt geändert. |

## Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | HIGH | ADR-0046 stand in `337b525` auf `Accepted` und ist in `08f0ea9` inhaltlich überschrieben: Kontext, Entscheidung 1–8, Alternativen und Konsequenzen sind neu gefasst. Weder `AGENTS.md` §3.5 noch das Regelwerk kennen eine Ausnahme „vor dem ersten Push"; der Abschnitt *Nachzug ist keine Überschreibung* nennt nur Referenz- und Template-Feld-Nachzug. Ein Verdikt des Architect, das die Ausnahme trägt, liegt in der Range nicht als Artefakt vor. Die CI-Range `origin/main..HEAD` ist nur grün, weil die Datei an der Basis noch nicht existiert. | `AGENTS.md` §3.5; `v6.13.0` · `regelwerk/modul-04-adrs.md` §Hard Rule für Accepted-ADRs | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:3` | ja — `make doc-immutable RANGE=337b525..HEAD` → `core-drift-vcs` | Accepted-ADR vor dem Push inhaltlich überschrieben |
| N-2 | HIGH | Die Geschichte führt `337b525` als „Proposed (Entwurf …)" und das `Accepted` als spätere, eigene Zeile nach der Überarbeitung. In `337b525` steht im Kopf aber bereits `- **Status:** Accepted`. Die Zeile gibt dem Commit, auf den sie verweist, einen Status, den er nicht hatte. | nachweislich falsche Tatsachenbehauptung; `AGENTS.md` §3.5 | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:232-234` | ja — `git show 337b525:docs/plan/adr/0046-build-kanten-gradle-kotlin.md` Z. 3 | Historie gibt einem Commit einen Status, den er nicht trug |
| N-3 | HIGH | Die Konsequenz „bei d-migrate 38 `wrong-direction` aus `kover(project(…))`" zählt Fundstellen als Befunde. 10 der 38 `kover`-Kanten zeigen auf Module unter `test/`, die in keiner Schicht liegen. `directionRule` meldet nur bei `tl != ""`, und eine schichtlose Quelle löst weder Impurity- noch Lateral-Regel aus. Es entstehen also 28 Befunde. | nachweislich falsche Tatsachenbehauptung; Mess-Regel 2 (zweiter Zähler) | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:190-193` | ja — d-migrate `build.gradle.kts` Z. 289-326 gegen die `layers` der `.a-check.yml`; `rules.go` `directionRule` | Zahl der Fundstellen als Zahl der Befunde gezählt |
| N-4 | MEDIUM | SPEC-EXTRACT-001 Schritt 5 sagt, was ein `subprojects { … }`-Block der Wurzel als Abhängigkeit einträgt, „steht in keiner gelesenen Anweisung und bleibt unsichtbar". ADR §Konsequenzen schreibt jetzt sinngleich „erscheint in keiner gelesenen Anweisung"; in `337b525` hieß es noch „in keiner Build-Datei des Moduls". Schritt 2 liest aber jeden `dependencies`-Block auf jeder Tiefe außer `buildscript`, und das Delta beurteilt die schichtlose Wurzel jetzt. Ein `subprojects { dependencies { … } }` gehört damit der Wurzel. Gemessen: d-migrate trägt dort 5 Anweisungen der Form `"testImplementation"(…)`/`"testRuntimeOnly"(…)`. Sie erscheinen beim ersten Lauf als 5 Zeilen *nicht erkannte Form* an `build.gradle.kts`, und `ignore_configurations` erreicht sie nicht, weil die Konfiguration kein Bezeichner ist. In Accessor-Form würden ihre Koordinaten gegen die Wurzel beurteilt. | SPEC-EXTRACT-001 Schritt 2 ↔ Schritt 5; ADR-0046 Punkt 2 ↔ §Konsequenzen | `spec/spezifikation.md:384-387`; `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:204-207` | ja — d-migrate `build.gradle.kts` Z. 132-286 (`subprojects`), Z. 172-183 | Zusage weiter als ihre Ausnahmen |
| N-5 | MEDIUM | AC-FA-EXTRACT-002 hält den AC-Form-Sensor nicht: `make doc-structure` meldet `section-marker-missing`, weil keiner der fünf Boundary-Punkte die Marke `Boundary:` trägt. Alle stehen in Klammerform, etwa `Boundary (ohne Block):`. Der Sensor hängt im `verify`-Aggregat. Der Befund kommt schon auf `337b525`; der erste Review hat die AC-Form als „ohne Befund" geführt, ohne den Sensor laufen zu lassen. | `AGENTS.md` §5 Regel 9 (AC-Form); `DC-FA-STRUCT-001` | `spec/lastenheft.md:501`, `:548-566` | ja — `make doc-structure` | Form-Sensor nicht gelaufen, Negativbefund ohne Lauf |
| N-6 | LOW | Die Ausgabe-Reihenfolge ist nicht eindeutig. Build-Hinweis und Auflösungs-Diagnose stehen beide „**nach** der Grenz-Diagnose", die Port-Scope-Diagnose „nach der Auflösungs-Diagnose"; im Code folgen `writeLimitNotice`, `writeResolutionNotice`, `writePortScopeNotice` direkt aufeinander. Wo der Build-Hinweis steht, legt der Vertrag nicht fest. Dazu sortiert die ADR „nach (Pfad, Zeile)" und die Spezifikation „nach (Pfad, Zeile, Form)". Zwei Anweisungen auf einer Zeile machen die ADR-Ordnung nicht total. | SPEC-CLI-001; ADR-0046 Punkt 6; SPEC-DET-001 | `spec/spezifikation.md:659-669`, `:686`; `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:138-141`; `internal/cli/cli.go:124-127` | ja — Wortvergleich gegen `Run` | Ausgabe-Reihenfolge zwischen Straten nicht eindeutig |
| N-7 | LOW | Der Kommentar im Schema-Beispiel von SPEC-CONF-001 sagt `modules` „nur, wo der Projektpfad nicht :a:b -> a/b folgt". Das ist die Regel vor dem Delta. Nach der dreistufigen Auflösung braucht open-iam keinen Eintrag, obwohl es der Konvention nicht folgt. Die ADR hat ihr Beispiel nachgezogen („wo die Auflösung (Punkt 4) nicht trägt"), die Spezifikation nicht. | `AGENTS.md` §3.7; SPEC-CONF-001 ↔ ADR-0046 Punkt 1 | `spec/spezifikation.md:75` | ja — Wortvergleich | Teilersetzung lässt alten Wortlaut stehen |
| N-8 | LOW | Das Lastenheft bildet Stufe 2/3 über „die genannten Build-Dateien", unmittelbar nach „Eine von `exclude` ausgenommene Datei wird übersprungen". Dass die Modul-Menge **vor** `exclude` gebildet wird, sagen nur ADR und Spezifikation; davon hängen bei d-migrate 10 Kanten ab. Außerdem zählt das Lastenheft „ein verschachtelter Block" ohne Ausnahme zu den nicht erkannten Formen, während die Spezifikation ein verschachteltes `dependencies` als eigenen Block ohne Fundstelle führt. | AC-FA-EXTRACT-002 ↔ SPEC-EXTRACT-001 Schritt 2/4 | `spec/lastenheft.md:522-526`, `:533-535` | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| N-9 | LOW | ADR §Kontext und §Konsequenzen beschreiben den ersten Lauf unvollständig. Gemessen kommt im Abdeckungs-Hinweis hinzu: open-iam 3 Build-Dateien (Wurzel, `blf-bom`, `open-iam-bom` — alle ohne `dependencies`-Block, gelistet als „ungeprüft"), d-migrate 1, belief-agent 1. Der Build-Hinweis bekommt bei d-migrate 7 Zeilen (5 aus N-4, 2 × `constraints`), bei open-iam 1 (`libs.postgresql`). Die Liste der schichtlosen Build-Dateien von open-iam in §Kontext lässt `build-logic` aus. „In beiden Mehrmodul-Bäumen" bezieht sich auf zwei Bäume, gemessen sind drei. | Mess-Regel 1 (Geltungsbereich) | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:43-53`, `:188-207` | ja — `layers`/`composition_root`/`exclude` der drei `.a-check.yml` gegen die Build-Dateien; Geltungsbereich des Build-Hinweises: Näherung über die normalisierten Anweisungen, verschachtelte Blöcke von Hand | Messaussage über mehrere Konsumenten an einem Teil gemessen |
| N-10 | LOW | Offen bleibt, ob eine Build-Datei in einer Schicht in der Auflösungs-Diagnose als „Datei(en)" zählt. `LayerResolutions` zählt jede Datei mit Schicht in `st.Files`; der Vertrag sagt nur, Build-**Kanten** zählten nicht. | SPEC-CLI-001 (Auflösungs-Diagnose) | `spec/spezifikation.md:666-672`; `internal/hexagon/core/rules.go:549-567` | ja — Code-Lesen | Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben |
| N-11 | LOW | Die Geschichte verlinkt den Review-Report als Adresse. `make archive-wave` löscht Slice-Review-Reports beim Archivieren und zieht Verweise darauf ausdrücklich **nicht** nach (`tools/archive-wave/main.go`, „werden NICHT nachgezogen"). ADR-0046 ist die einzige ADR mit einem solchen Link, und er trägt keinen Vermerk, dass er verfällt. | `v6.13.0` · `regelwerk/modul-04-adrs.md` §Nachzug ist keine Überschreibung; `AGENTS.md` §5 Regel 13 | `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:233` | ja — `grep -l 'reviews/20' docs/plan/adr/*.md`; `tools/archive-wave/main.go:210` | Verweis auf vergängliches Artefakt ohne Verfalls-Vermerk |
| N-12 | INFO | Die Kennung ADR-0046 ist in der ungepushten Range zweimal vergeben. `a601795` legte ADR-0046 *Befund als Datensatz* mit `Accepted` an, `d847dc6` nahm sie zurück. Die Commit-Messages beider Commits nennen `ADR-0046` und zeigen damit heute auf eine andere Entscheidung. Gegenstand des Delta ist das nicht; das Verdikt liegt bei Implementer und Architect. | `AGENTS.md` §5 Regel 1; §3.5 | Commits `a601795`, `d847dc6` | ja — `git show a601795 --stat` | — |
| N-13 | INFO | slice-247 bündelt in einem DoD-Punkt Extraktion, Regeln und Ausgabe: Formen, dreistufige Modulauflösung, Build-Hinweis, Abdeckung. Damit berührt er Konfigurations- und Extraktions-Adapter, Kern und CLI. Die Größen- und Schichtregel prüft der Planner von slice-247 beim `open → next`. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/open/slice-247-build-kanten.md` §2 | nein — Urteil des Planners | — |

### Adversarische Verifikation der HIGH-Findings

- **N-1:** Gegenlesart geprüft: Vor dem Push habe sich niemand auf die ADR verlassen können, die
  Immutabilität schütze nur Gelesenes. Aber gerade der erste Review hat sich auf den Wortlaut von
  `337b525` verlassen, mit Zeilennummern. Weder `AGENTS.md` §3.5 noch das Regelwerk knüpfen die Regel
  an den Push; sie gilt ab `Accepted`. F-18 hat das Verdikt ausdrücklich an Implementer **und**
  Architect gegeben, und in Commit, ADR und Slice-Plan steht kein Architect-Artefakt. Der Sensor
  ist über die Delta-Range rot, über die Push-Range grün. Das ist eine benennbare Grenze des
  Sensors, keine Zulassung. Widerspricht der Implementer, läuft der Konflikt-Pfad über den
  Architect (`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz).
  Eine Herabstufung allein auf Widerspruch ist nicht vorgesehen.
- **N-2:** Gegenlesart geprüft: „Proposed" könne den *logischen* Stand eines Entwurfs meinen. Die
  Zeile nennt aber als Verweis einen Commit, und der Kopf dieses Commits trägt `Accepted`. Eine
  Geschichte, die den Status eines genannten Commits anders angibt als der Commit selbst, ist an
  einem Repo-Artefakt widerlegt.
- **N-3:** Gegenlesart geprüft: Die `test/`-Ziele könnten über einen Glob doch eine Schicht haben.
  Die `layers` von d-migrate nennen `hexagon/core`, `hexagon/application`, `hexagon/profiling`, fünf
  `hexagon/ports*` und `adapters/driven`/`adapters/driving` — `test/` in keinem davon. Die Wurzel
  hat keine Schicht, also `srcRole == ""`: `impurityFinding` greift nicht; `lateralRule` greift nur
  über `tech` (`java.sql`/`javax.sql` treffen `project(":test:…")` nicht); `directionRule` meldet
  nur bei `tl != ""`. `edgeAllowed("", tl)` ist für die 28 übrigen falsch. Zweiter Zähler:
  `grep -c 'kover(project(":test:'` liefert 10, `kover(project(` insgesamt 38.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.4 — Spec-Straten referenzieren abwärts | geprüft, ohne Befund: Die `+`-Zeilen des Delta unter `spec/` nennen keine ADR, keinen Slice, keine Welle und keinen Hash |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.6 | geprüft, ohne Befund: kein Code, keine Lint-/Gate-Konfiguration, kein Move, keine Schwelle gesenkt |
| `AGENTS.md` §3.7 im Delta | geprüft, ein Befund (N-7). Die übrigen YAML-Kommentare im ADR-Beispiel sind Zusagen. |
| Vorrang-Folge der Build-Fundstellen ADR ↔ SPEC | geprüft, ohne Befund: Beide nennen dieselben fünf Formen in derselben Reihenfolge. Rang 4 und 5 sind disjunkt, weil 5 eine erkannte Projektkante voraussetzt. |
| `composition_root` ADR ↔ SPEC-EXTRACT-001 ↔ SPEC-RULE-001 | geprüft, ohne Befund: keine Fundstelle; die Schicht-Regeln sind ausgenommen; `tech-leak` bleibt bei `composition_root: forbid` aktiv, wie in `compositionRootFindings` |
| Schichtlose Build-Datei gegen den Code | geprüft, ohne Befund: `wrong-direction` mit `(ohne Schicht)` über `layerLabel`, `tech-leak` über `lateralRule`, Abdeckung über `UncoveredFiles` — der Vertrag beschreibt, was der Code für eine schichtlose Quelldatei schon tut |
| Zerlegbarkeit der realen Build-Dateien (Exit-2-Risiko des breiten Globs) | geprüft, ohne Befund: 121 von 121 Dateien der drei Konsumenten zerlegt der Dialekt `kotlin` des veröffentlichten Bildes ohne Exit 2. Geltungsbereich: der Lexer von `shapes`; das Lesen der `dependencies`-Blöcke gibt es noch nicht. |
| Begründung „Build-Hinweis liest die Modul-Menge, ohne ADR-0035 abzulösen" | geprüft, ohne Befund (siehe F-3) |
| Gekürzte Liste und Kappung | geprüft, ohne Befund: „ab zehn gekürzt mit `  … und <n> weitere`" entspricht `noticeLimit` und dem Format der vorhandenen Hinweise |
| CHANGELOG `[Unreleased]` | geprüft, ohne Befund: Der Eintrag ist nachgezogen (drei Stufen, schichtlose Wurzel, eigener Build-Hinweis) und widerspricht dem Vertrag nicht |
| ADR-Index | geprüft, ohne Befund: Titel und Status unverändert; die Zeile bleibt gültig |
| `make doc-check` | gelaufen, Exit 0 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 2 |
| LOW | 6 |
| INFO | 2 |

Status der 18 Findings des ersten Reviews: 14 behoben (F-1, F-3 bis F-12, F-14, F-15, F-17), 1
teilweise (F-2), 1 offen (F-13), 1 ohne Aktion (F-16, INFO), 1 führt zu N-1/N-2 (F-18).

**Finding-Klassen dieses Laufs:** Accepted-ADR vor dem Push inhaltlich überschrieben · Historie gibt
einem Commit einen Status, den er nicht trug · Zahl der Fundstellen als Zahl der Befunde gezählt ·
Zusage weiter als ihre Ausnahmen · Form-Sensor nicht gelaufen, Negativbefund ohne Lauf ·
Ausgabe-Reihenfolge zwischen Straten nicht eindeutig · Teilersetzung lässt alten Wortlaut stehen ·
Formen-Liste zwischen Straten nicht deckungsgleich · Messaussage über mehrere Konsumenten an einem
Teil gemessen · Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben · Verweis auf
vergängliches Artefakt ohne Verfalls-Vermerk

Drei Klassen tragen dieselbe Bezeichnung wie im ersten Review. *Messaussage über mehrere
Konsumenten an einem Teil gemessen* (N-9; dort F-1/F-2) und *Anforderung legt Ausgabe fest, ohne
den Ausgabecode gelesen zu haben* (N-10; dort F-6/F-7) treffen dabei offene Register-Einträge:
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` und
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`. Beide Reviews gehören zu **einem**
Vorgang (slice-246) und zählen dort einmal. *Zusage weiter als ihre Ausnahmen* (N-4) trägt den
Namen der Klasse von F-14. N-3 gehört zur Mess-Regel 2 (*„was zählt dein Zähler als eins?"*).
Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja — drei HIGH. N-1 und N-2 betreffen die Form, in der das Delta ADR-0046
geändert hat: eine `Accepted`-ADR ist überschrieben, und die Geschichte stellt den Status von
`337b525` falsch dar. N-3 ist eine falsche Zahl in der Konsequenz, die F-2 ersetzt. Inhaltlich ist
das Delta ein deutlicher Fortschritt: Die Modulauflösung deckt alle 472 Projektkanten der drei
Konsumenten ohne einen `modules`-Eintrag. Keiner der drei Konsumenten endet beim ersten Lauf in
Exit 2, die Grenz-Diagnose ist unberührt, und eine schichtlose Build-Datei verhält sich wie eine
schichtlose Quelldatei. Offen bleiben die `subprojects`-Lücke (N-4) und die AC-Form, die der Sensor
nicht anerkennt (N-5).

**Übergabe:** Findings an den Implementer von slice-246. Für N-1 und N-2 braucht es ein Verdikt des
Architect als Artefakt (Konflikt-Pfad, falls bestritten). Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
