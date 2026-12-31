# Harness

## Purpose

Dieser Harness verbindet Spezifikationen, ADRs, Planning-Dokumente und
Gates dieses Repos. Er ist **kein Ersatz** für `spec/` oder `docs/`,
sondern ein **Einstiegspunkt** für Menschen und AI-Code-Agenten.

Wenn diese Datei einer kanonischen Quelle widerspricht, **gewinnt die
kanonische Quelle**, und diese Datei wird angepasst.

Strukturregeln (Verzeichniskonvention, ID-Schemata, Modus-Deklarationen
pro Sub-Area, Zusatzklassen für Sensors-Bindung) sowie Adaptionen ggü.
der adoptierten Baseline leben in [`conventions.md`](conventions.md).
Diese Datei dupliziert sie nicht.

## Source precedence

| Rang | Datei | Charakter |
|---|---|---|
| 1 | [`spec/lastenheft.md`](../spec/lastenheft.md) | vertraglich abnahmebindend |
| 2 | [`spec/spezifikation.md`](../spec/spezifikation.md) | technisch verbindlich, fortschreibbar |
| 3 | [`spec/architecture.md`](../spec/architecture.md) | Komponenten/Sequenzen, meilensteinfrei |
| 4 | [`docs/plan/adr/`](../docs/plan/adr/) | Architekturentscheidungen |
| 5 | [`docs/plan/planning/in-progress/roadmap.md`](../docs/plan/planning/in-progress/roadmap.md) | aktuelle Welle |
| 6 | [`docs/user/`](../docs/user/) | Benutzer-/Betriebs-Doku ([Benutzerhandbuch](../docs/user/benutzerhandbuch.md)) |
| 7 | [`README.md`](../README.md) | Projekt-Überblick |
| 8 | [`AGENTS.md`](../AGENTS.md) | Agent-Briefing |
| 9 | diese Datei | Harness-Einstieg |

Neun Ränge inkl. `docs/user`-Stratum (Benutzerhandbuch).

## Guides (Feedforward-Quellen)

| Quelle | Inhalt |
|---|---|
| [`spec/lastenheft.md`](../spec/lastenheft.md) | Anforderungen (`AC-FA-*`, `AC-QA-*`), Akzeptanzkriterien |
| [`spec/spezifikation.md`](../spec/spezifikation.md) | `.a-check.yml`-Schema, Extraktions-Algorithmus, Regel-Semantik, Defaults, Exit-Codes (`SPEC-*`) |
| [`spec/architecture.md`](../spec/architecture.md) | Hexagon-Komponenten/Rollen, Zugriffs-Constraints, Scan-Sequenz (`ARC-*`) |
| [`docs/plan/adr/`](../docs/plan/adr/) | Architekturentscheidungen |
| [`docs/plan/planning/`](../docs/plan/planning/) | Slice-Pläne und Roadmap |
| [`AGENTS.md`](../AGENTS.md) | Hard Rules, Source Precedence, Workflow |
| [`conventions.md`](conventions.md) | repo-lokale Strukturregeln, Adaptions-Block (`MR-*`), Modus-Deklarationen |
| [`.harness/skills/reviewer.md`](../.harness/skills/reviewer.md) | Reviewer-Skill: HIGH-Liste, Kategorien-Regeln, Negativbefund-Pflicht, Output-Schema, §Mess-Regeln (Modul 10) — nächste Rolle nach Schritt 8 des Minimal Agent Workflow, nicht Teil der Implementer-Eingabe |
| [`.harness/baseline/v6.13.0/regelwerk/`](../.harness/baseline/v6.13.0/regelwerk/README.md) | adoptiertes Betriebsregelwerk der Baseline, **committet vendored** (netzlos): 17 Module + acht Grundlagen-Abschnitte, eine Datei je Abschnitt — einmal pro Session den zur Aufgabe gehörenden Abschnitt lesen, nie das ganze Bundle. Ziel-Formen daneben unter [`templates/`](../.harness/baseline/v6.13.0/templates/README.md), Integrität via `SHA256SUMS`. Derivativ (didaktik-freier Extrakt) — Stand und Begründung: [`conventions.md` §Baseline](conventions.md#baseline) / [`MR-006`](conventions.md#mr-006--baseline-committet-vendored-statt-per-url-referenziert) |

## Sensors (Feedback-Gates)

Jedes hier gelistete Target existiert im Makefile — `make doc-targets` erzwingt
das mechanisch — **diese** Tabelle ist die Autoritäts-Doku, und es gibt nur sie
([`AGENTS.md`](../AGENTS.md) §4 trägt die Regel und den Zeiger). Die Code-Gates sind
Dockerfile-Stages (Muster d-check/u-boot, digest-gepinnte Bases); die Meta-/
Harness-Gates laufen als Host-Bash. Die Durchsetzungsschicht deckt Tool-Call-,
Handoff- und Meta-Gate ab; die PR-/Push-CI
([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)) zieht auf jede Integration
`make ci` **plus die Range-Schritte über die Commit-Range** (welche, sagt der Workflow; `make
preflight` fährt dieselben) und schließt die
Stop-Hook-„frischer-Klon"-Restlücke.

<!--
Drei Spalten — KEIN Lauf-Status (Form des Baseline-Templates
`.harness/baseline/v6.13.0/templates/harness/README.template.md` §Sensors —
vendored und damit netzlos nachschlagbar; Stand siehe conventions.md
§Baseline). Die Bindung-Spalte trägt STRUKTURELLE Referenzen (AC-/ADR-/CO-/
Slice-ID, Schwelle, Image-Hash) — nicht, ob ein Gate gerade grün ist.
Lauf-Wahrheit pro Commit liegt in der CI, nicht in diesem Rang-9-Dokument.
-->

| Target | Vertrag | Bindung |
|---|---|---|
| [`make doc-check`](../harness/sensors/doc-check.md) | Links, Anker, Kennungs-Linkpflicht und Referenzmatrix der Repo-Doku lösen auf; dazu die Lifecycle-Invariante wandernder Slices und die Versions-Kohärenz. Grenzen und Ausnahmen: siehe Datei | Harness-Prozess (Doku-Hygiene; Dogfooding des Stacks); Bootstrap-Gate; [`SL-002`](../docs/plan/planning/observations/README.md) seit slice-080 |
| `make lint` | golangci-lint mit Projekt-Profil; Inline-Suppressions verboten | [`ADR-0005`](../docs/plan/adr/0005-lint-profil.md) (Lint-Profil); slice-003 |
| `make test` | Akzeptanzkriterien der bezogenen `AC-FA-*` als Tests; Determinismus-Test | [`AC-QA-01`](../spec/lastenheft.md#ac-qa-01--determinismus) (AC-Bindung); slice-003 |
| `make coverage-gate` | Gesamt-Coverage ≥ Schwelle über `./internal/...` (`-coverpkg`, `tools/coverage-gate.sh`) | Kalibrierungs-Bindung **90 %** seit 2026-06-21 ([`ADR-0006`](../docs/plan/adr/0006-coverage-gate.md); Senkung nur per ADR, [`AGENTS.md` §3.6](../AGENTS.md#36-gates-dürfen-nicht-ohne-adr-gelockert-werden)); slice-003 |
| `make arch-check` | Eigen-Architektur via `a-check` selbst (Dogfooding) | [`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) (AC-Bindung); slice-003 |
| [`make gate-consistency`](../harness/sensors/gate-consistency.md) | Meta-Gate, drei Prüfungen: `.d-check.yml`-Module, Pin-Konsistenz, ADR-Index-Vollständigkeit. Grenzen und Bindungen: siehe Sensor-Datei | Harness-Prozess ([`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) für die Modul-Integrität); slice-004, Pin-Konsistenz slice-018, ADR-Index slice-087 |
| `make doc-targets` | Deklarations-Konsistenz Gate-Index ↔ Build-Targets (`d-check`-Modul `targets`): jedes hier dokumentierte Target existiert real, und jede reale Gate-Regel steht hier | [`DC-FA-TGT-001`](../.d-check.yml); slice-074 (konfiguriert), slice-079 (im `gates`-Aggregat, löst `gate-consistency` (1)+(2) ab) |
| [`make doc-structure`](../harness/sensors/doc-structure.md) | Struktur-Invarianten innerhalb der Dokumente (`d-check`-Modul `structure`): Größen-Regel des DoD, Closure-Struktur, Lerneintrag-Form, Kopffelder, AC-Form, Zellengrenzen der Gate-Tabellen — konfiguriert in [`.d-check.yml`](../.d-check.yml) | `DC-FA-STRUCT-001`; slice-115 (Pin), slice-080 (konfiguriert, löst drei Eigenbau-Sensoren ab), slice-120 (`verify-ac-form` als vierter; Pin `v0.69.0` wegen `exempt-expect-count`) |
| `make doc-complete` | Vollständigkeits-Gate (`d-check --trace --require-complete`): eine Anforderung ohne referenzierenden Slice ⇒ Exit 1 | `DC-FA-CLI-011`; slice-123 (ins `verify`-Aggregat — davor advisory und nie gelaufen) |
| `make record-gates` | inhaltsbasierter Working-Tree-Hash-Nachweis für den `.claude`-Stop-Hook (Handoff-Gate) | Harness-Prozess (Durchsetzungsschicht); slice-004 |
| [`make dcheck-phrase-selftest`](../harness/sensors/dcheck-phrase-selftest.md) | Kalibrierung phrasen-basierter `d-check`-Konfigurationen in **beiden** Hälften: zwölf Werkzeug-Kontrollen gegen Fixtures (vier Muster) und eine Korpus-Kontrolle gegen den `done/`-Bestand | Harness-Prozess; Antwort auf [`BEO-GATE/pruefer-ohne-gegenstand-oder-aufruf`](../docs/plan/planning/observations/BEO-GATE/pruefer-ohne-gegenstand-oder-aufruf/observation.md) bei 3×; Werkzeug-Hälfte seit slice-168, Korpus-Hälfte seit slice-169 |
| [`make symlink-check`](../harness/sensors/symlink-check.md) | Jeder getrackte Symlink löst auf, und ein Baseline-Ziel trägt den adoptierten Stand | Harness-Prozess; Antwort auf [`BEO-GATE/symlink-ziel-nach-baseline-bump-ungeprueft`](../docs/plan/planning/observations/BEO-GATE/symlink-ziel-nach-baseline-bump-ungeprueft/observation.md) bei 3×; slice-173 |
| `make guard-selftest` | Selbsttest des PreToolUse-Command-Guard (`.claude/hooks/`): Host-Toolchain fail-closed geblockt, `make`/`git`/`docker` durchgelassen | Harness-Prozess (Tool-Call-Gate; [`AGENTS.md` §3.1](../AGENTS.md#31-dockermake-only)); slice-005 |
| [`make ci-range-selftest`](../harness/sensors/ci-range-selftest.md) | Selbsttest der Commit-Range-Weiche der CI (`tools/ci-commit-range.sh`): vier Fälle, darunter der **Force-Push** — eine im Runner-Klon unerreichbare Basis fällt auf den Default-Branch statt abzubrechen | CI-Schicht; slice-134 |
| [`make image-scan`](../harness/sensors/image-scan.md) | CVE-Scan gegen das **publizierte** Image, **je Plattform** mit Nachweis der gescannten Architektur; über rot entscheiden nur **behebbare** CRITICAL/HIGH. Grenzen: siehe Datei | [`ADR-0037`](../docs/plan/adr/0037-cve-scan-gegen-das-publizierte-image.md), [`ADR-0043`](../docs/plan/adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md); **nicht** in `gates` (nicht hermetisch); slice-124, slice-221 |
| [`make doc-planning`](../harness/sensors/doc-planning.md) | Äquivalenz Roadmap ↔ `in-progress/` (`d-check`-Modul `planning`): liegt dort ein Slice, fehlt der Ruhe-Marker; ist das Verzeichnis leer, steht er. **Kein Name** wird geprüft — Grenze in der Sensor-Datei | `DC-FA-PLAN-001`; slice-122 (konfiguriert und ins Aggregat — davor ohne Gegenstand, [`BEO-014`](../docs/plan/planning/observations/BEO-GATE/ruhe-marker-ungewaechtert/observation.md)) |
| [`make doc-workflows`](../harness/sensors/doc-workflows.md) | Deklarations-Form der `uses:`-Referenzen unter `.github/workflows`: voller SHA plus Tag-Kommentar beim Fremden, existierendes Ziel und gedeckte Rechte beim Lokalen. Prüft die **Form**, nicht die Gültigkeit | `DC-FA-WF-001`; slice-130 (konfiguriert und ins Aggregat; fand den latenten Release-Bruch in `release.yml`) |
| [`make version-coherence`](../harness/sensors/version-coherence.md) | Kohärenz doppelt deklarierter Versions-Angaben: ein `uses:`-SHA ⇒ ein Tag-Kommentar; eine Variable in `Makefile` **und** `Dockerfile` ⇒ ein Wert; eine `FROM`-Zeile mit Digest ⇒ ein wörtlicher Tag. Prüft **Divergenz und Form**, nicht Wahrheit | slice-131 (Antwort auf [`BEO-026`](../docs/plan/planning/observations/BEO-GATE/versionsangabe-neben-digest-ungeprueft/observation.md) bei 3×), Regel (3) slice-227 ([`ADR-0044`](../docs/plan/adr/0044-dependabot-docker-woertliche-tags.md)) |
| `make suppression-check` | keine `//nolint`-Direktive in den Go-Quellen — `nolintlint` prüft nur Wohlgeformtheit, nicht Existenz | [`ADR-0005`](../docs/plan/adr/0005-lint-profil.md) ([`AGENTS.md` §3.2](../AGENTS.md#32-suppression-verbot)); slice-049 |
| `make gates` | aggregiert die inneren Gates und schließt mit `record-gates`. **Welche genau, sagt das [`Makefile`](../Makefile)** — eine Liste hier wäre eine zweite Quelle | — (Aggregat) |
| `make image-test` | Distributions-Akzeptanz (`--version`, die drei `--print-*`, `--format`, `--today`, falsches Flag) + Fragment-Parität mit [`a-check.mk`](../a-check.mk) + nativ==Container-Scan; Bild: gebaut oder `IMAGE_REF=` mit `VERSION=` (ohne Bau, Host-Plattform) | [`AC-FA-DIST-001`](../spec/lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk)/[`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze); slice-006, Fragment-Parität slice-034, `IMAGE_REF` slice-217, `--version` slice-250, `--format` slice-233, `exceptions` slice-245, unlesbarer Ordner slice-252 |
| `make image-multiarch` | baut das Release-Bild für `linux/amd64` und `linux/arm64` als **einen** Image-Index (OCI-Archiv in `.build/`) und prüft das **Archiv**: Plattformen, Config, ELF, Versions-Label. Kein Lauf auf arm64; **nicht** in `gates`/`ci` | [`ADR-0043`](../docs/plan/adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md); slice-217 |
| `make ci` | CI-äquivalent: `gates` + `image-test` (Engine des Workflows `.github/workflows/ci.yml`) | — (Aggregat) |
| [`make preflight`](../Makefile) | **Lokaler Pre-Flight**: `ci` **plus** die Range-Schritte des `ci`-Workflows über `origin/main..HEAD`. **Grenze:** nur der lokale `git`-Stand; eine **leere** Range wird als WARNUNG gemeldet, weil sie nichts prüft | [`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze); slice-198 |
| `make trace-check` | Traceability via Modul `commits`: jede Commit-Message nennt `AC-*`/`ADR-*`/`MR-*`/`slice-NNN` (`MSGFILE=` Hook, `RANGE=` CI) | [`ADR-0021`](../docs/plan/adr/0021-commits-modul-trace-check.md); Harness-Prozess ([`AGENTS.md` §5](../AGENTS.md#5-dokumentations-regeln)); slice-006, Modul seit slice-030 |
| [`make verify-observations`](../harness/sensors/verify-observations.md) | Deckung des Beobachtungs-Registers: jeder in `done/` zitierte Pfad hat ein Verzeichnis, jedes Verzeichnis ein nicht leeres `evidence/`. Der Zähler wird abgeleitet, nicht geführt | Harness-Prozess (Regelwerk `modul-06` §Das Beobachtungs-Register); slice-102, Verzeichnisform slice-139 |
| [`make verify-review-haken`](../harness/sensors/verify-review-haken.md) | Der abgehakte DoD-Punkt „Unabhängiger Review" in einem `in-progress/`-Slice braucht einen Report mit der Slice-Kennung unter `docs/reviews/`. Grenzen: siehe Datei | Harness-Prozess ([`AGENTS.md` §5](../AGENTS.md)); Antwort auf [`BEO-GATE/attestierung-vor-dem-vorgang`](../docs/plan/planning/observations/BEO-GATE/attestierung-vor-dem-vorgang/observation.md) bei 5×; slice-204 |
| [`make verify-trigger-audit`](../harness/sensors/verify-trigger-audit.md) | Die Closure-Notiz ab slice-208 trägt die Zeile „Trigger-Audit der aktiven MR:" — den Beleg, dass die Closure die aktiven MR-Einträge gesichtet hat. Grenzen: siehe Datei | Harness-Prozess ([`AGENTS.md` §5](../AGENTS.md)); Antwort auf [`BEO-HARNESS/mr-aufloesungs-trigger-ohne-waechter`](../docs/plan/planning/observations/BEO-HARNESS/mr-aufloesungs-trigger-ohne-waechter/observation.md) bei 3×; slice-208 |
| [`make doc-mentions`](../harness/sensors/doc-mentions.md) | Jede Datei unter `harness/sensors/` ist **hier** genannt — die **Gegenrichtung** des Link-Checks | `DC-FA-MENT-001`; slice-184 (Modul seit `d-check v0.75.0`); im `gates`-Aggregat |
| [`make doc-reviews`](../harness/sensors/doc-reviews.md) | Review-Report-Deckung: eine `done/`-Slice-DoD-Zeile mit der Phrase „unabhängiger Review" braucht einen Report gleicher Kennung; **Opt-in pro Slice über die Phrase selbst** | `DC-FA-RVW-001`; slice-160 |
| [`make verify-risiko-ausgaenge`](../harness/sensors/verify-risiko-ausgaenge.md) | Jedes in §6 notierte Risiko trägt genau einen Ausgang aus der geschlossenen Dreier-Menge; geprüft in `done/` und in abschlussbereiten `in-progress/`-Slices | Harness-Prozess ([`AGENTS.md`](../AGENTS.md) §5); slice-102, slice-129 |
| `make doc-commits` | Commit-Message-Traceability über eine Range (`d-check`-Modul `commits`; `RANGE=`) — dieselbe Prüfung wie `trace-check`, aber als eigenes Target aufrufbar | `DC-FA-COMMITS-001`; slice-030 |
| `make doc-tracked` | Getrackt-Status auflösbarer Referenz-Ziele (`d-check`-Modul `tracked`): ein Verweis zeigt auf eine Datei, die `git` führt | `DC-FA-TRK-001` |
| [`make pruefung-entfernt-check`](../harness/sensors/pruefung-entfernt-check.md) | Ein Commit, der unter `tools/` oder `.github/workflows/` eine Fehlerpunkt-Zeile entfernt und nicht wortgleich wieder einfügt, trägt `Entfernte-Pruefungen: <Grund>`; Hook, `preflight`, CI-Range. Grenzen: siehe Datei | Harness-Prozess ([`AGENTS.md`](../AGENTS.md) §5 Regel 18); Antwort auf [`BEO-GATE/umbau-verliert-pruefung-still`](../docs/plan/planning/observations/BEO-GATE/umbau-verliert-pruefung-still/observation.md) bei 3×; slice-222 |
| `make commit-scope-check` | Commit-Scope `(planning)` berührt ausschließlich `docs/plan/planning/`; jeder Commit wird an der damals geltenden Fassung gemessen | Harness-Prozess ([`AGENTS.md`](../AGENTS.md) §5); slice-062 |
| `make archive-wave-test` | Testsuite von `tools/archive-wave/` — eigenes `go.mod`, **nicht** Teil von `make test`, das nur das Hauptmodul deckt | Harness-Prozess; slice-145 |
| `make verify` | **Verifikations-Schicht**, getrennt von `gates`: DoD- und Closure-Fragen statt Code-Fragen. **Welche genau, sagt das [`Makefile`](../Makefile)** | — (Aggregat) |
| `make doc-immutable` | ADR-Immutabilität über die Commit-Range (`d-check`-Modul `vcs`; `RANGE=`/`STAGED=1`) | [`AGENTS.md` §3.5](../AGENTS.md#35-adrs-sind-nach-accepted-immutable); slice-029, CI-durchgesetzt. |

### Nicht-Gates

**Werkzeuge — genannt, weil der Lauf sie braucht, aber kein Gate**
(`modul-13` §Vorhanden ≠ behauptet). Die Bindung-Spalte trägt `kein Gate` in
der Zeile selbst.

| Target | Was es tut | Bindung |
|---|---|---|
| [`make archive-wave`](../harness/sensors/archive-wave.md) | **bewegt** — Zeitdokumente einer Welle oder eines wellenlosen Slice ins Archiv, Volltext wird Stub | `kein Gate`; Pflichtschritt der Slice-Closure seit slice-157 ([`AGENTS.md`](../AGENTS.md) §6) |
| `make slice-mv` | **bewegt** — Lifecycle-Wechsel eines Slice per `git mv` samt der Verweise auf ihn | `kein Gate`; Antwort auf [`BEO-PLAN/verweis-auf-wandernden-slice`](../docs/plan/planning/observations/BEO-PLAN/verweis-auf-wandernden-slice/observation.md) bei 3×; slice-118 |
| [`make regelwerk-check`](../harness/sensors/regelwerk-check.md) | **misst** — Integrität der vendored Baseline gegen `SHA256SUMS`, fail-closed; die Freshness-Hälfte bleibt als Netz-Operation ungeprüft | `kein Gate`; Wartung, [`MR-006`](conventions.md#mr-006--baseline-committet-vendored-statt-per-url-referenziert) |
| `make doc-repair` | **sagt**, was ein schreibender Lauf täte — Reparatur-Patch als unified diff auf stdout | `kein Gate`; `DC-FA-CLI-008` |
| `make doc-trace` · `make doc-doctor` · `make doc-usage` · `make doc-help` | **sagen** — Traceability-Matrix, Diagnose mit Fix-Kandidaten, Aufruf-Hilfe, Target-Liste | `kein Gate`; advisory, verfügbar aber nicht als Gate behauptet |

**Nicht hier, obwohl sie in keinem Aggregat hängen:** `make doc-tracked`,
`make doc-commits`, `make commit-scope-check`, `make pruefung-entfernt-check`, `make archive-wave-test`,
`make preflight`, `make image-scan` und `make image-multiarch` stehen in der
Tabelle **oben** — sie **urteilen** über einen Zustand (Getrackt-Status, Commit-Traceability,
Commit-Scope, Testlage, CVE-Lage, Plattform-Bilder)
und sind damit Gates, nur nicht aggregierte. Das Kriterium ist **urteilen** gegen
*bewegen · messen · sagen*, nicht die Aggregat-Zugehörigkeit.

**Aktueller Lauf-Status:** CI-Badge im [`README.md`](../README.md) bzw. lokal
`make help` / `make gates`.
**Rote Gates:** Begründung im verlinkten `CO-<NNN>` (siehe Bindung-Spalte).

## Traceability rules

- PRs/Commits **müssen** mindestens eine `AC-*`- oder `ADR-*`-ID nennen
  (`MR-*`/`slice-NNN` gelten ebenso) — erzwungen durch `make trace-check`
  (lokal `HEAD`, CI über den Commit-Range, slice-006). Optional pro Klon:
  `make hooks` installiert den lokalen `commit-msg`-Hook (`.githooks`,
  slice-008), der dieselbe Prüfung schon vor dem Commit feuert.
- Neue oder geänderte Anforderungen brauchen einen Beleg: Test, Gate, Demo oder ADR.
- Neue ADRs müssen im [ADR-Index](../docs/plan/adr/README.md) ergänzt werden.
- Änderungen an Planning-Dokumenten folgen den Lifecycle-Regeln
  (`open → next → in-progress → done`; reine `git mv`-Commits, siehe
  [`AGENTS.md` §3.3](../AGENTS.md#33-git-mv--inhaltsänderung--zwei-commits)).

## Safety and scope boundaries

- `a-check` ist ein **Lese-Tool**: Es schreibt nie in das geprüfte
  Repository — es liest *fremde* Quellbäume (C++/Go/Rust/Kotlin/Java/Python/C#/TypeScript) und
  meldet Architektur-Verstöße (Kernvertrag
  [`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
- **Ehrliche Heuristik-Grenze:** die Extraktion ist text-/regex-basiert,
  kein vollständiger Parser je Sprache; die Grenze wird ausgewiesen, nicht
  als Vollständigkeit ausgegeben
  ([`AC-QA-02`](../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
- Determinismus ist Kernvertrag
  ([`AC-QA-01`](../spec/lastenheft.md#ac-qa-01--determinismus)):
  identische Eingabe ⇒ identische Ausgabe, stabil sortiert.
- Hermetik: der Scan läuft ohne Netz (`--network none`), distroless
  Runtime; Images sind digest-gepinnt
  ([`AC-QA-03`](../spec/lastenheft.md#ac-qa-03--reproduzierbarkeit)).
- Dieses Repo ist kein produktiver Service; das Produkt ist ein
  CLI-Tool/Container-Image plus mitgelieferte `a-check.mk`.

## Rollen und ihre Übergabe-Artefakte

Sechs Rollen, neun Übergaben und die Regel *ohne Artefakt kein Rollenwechsel*:
`modul-08` §Die neun Übergaben. **Sieben** der neun sind in a-check verkörpert — unter eigenen
Namen, und diese Zuordnung steht nur hier:

| Übergabe | Artefakt in a-check |
|---|---|
| Planner → Architect | Slice-Plan mit `AC-*`-Bezug (§Deckt / §Betroffene Module) |
| Architect → Planner | ADR unter [`docs/plan/adr/`](../docs/plan/adr/README.md) mit `Schärft:`-Feld |
| Planner → Implementation | die Slice-Datei in `in-progress/` — der `git mv` **ist** die Übergabe |
| Implementation → Reviewer | Commit-Range plus Slice-Plan-Verweis |
| Reviewer → Implementation | Review-Report unter [`docs/reviews/`](../docs/reviews/README.md), Findings HIGH/MEDIUM/LOW/INFO mit Kopf-Metadaten |
| Implementation → Verifier | abgehakte DoD-Punkte plus Sensor-Belege (Gate-Ausgabe mit Exit-Code) |
| Verifier → Planner | `make verify` (Exit-Code) plus Closure-Notiz mit zwei beobachtbaren Kriterien |
| Verifier → Validator | **unverkörpert**, deklariert als [MR-016](conventions/MR-016-validator-unbesetzt.md) |
| Validator → Planner | **unverkörpert**, deklariert als [MR-016](conventions/MR-016-validator-unbesetzt.md) |

**Die beiden Validator-Kanten sind unbesetzt, und das ist benannt statt erfunden:**
[`MR-016`](conventions/MR-016-validator-unbesetzt.md) trägt Begründung und Auflösungs-Trigger.

## Minimal agent workflow

1. Diese Datei lesen.
2. Relevante kanonische Quelle lesen.
3. Betroffene IDs identifizieren.
4. Kleinste Änderung planen — die Plan-Ausgabe nennt Out-of-Scope (siehe [`AGENTS.md`](../AGENTS.md) §6).
5. Engsten nützlichen Sensor laufen lassen (sobald Gates existieren).
6. Repo-weiten Gate-Lauf vor Handoff (`make gates`, sobald slice-003 ihn anlegt).
7. Doku/Indizes aktualisieren, falls ein öffentlicher Vertrag berührt.
8. Ausgeführte Sensors und verbleibende Risiken berichten.

## Leseordnung

Für den neuen Menschen — **geordnet**, nicht vollständig. Eine Leseordnung, die alles nennt, ist
keine (Baseline-Regelwerk `grundlagen-harness-dateien.md` §harness/README.md als Einstiegspunkt).

1. [`README.md`](../README.md) — was `a-check` ist und wofür, in fünf Minuten.
2. [`AGENTS.md` §3 Harte Regeln](../AGENTS.md#3-harte-regeln) — was hier **nie** getan wird.
   Wer nur einen Abschnitt liest, liest diesen.
3. [`spec/lastenheft.md`](../spec/lastenheft.md) — was vertraglich zugesagt ist; alles Weitere
   präzisiert das nur.
4. Bei Bedarf: [`conventions.md`](conventions.md) — ID-Schemata, Adaptionen ggü. der Baseline,
   Modus je Sub-Area. Nachschlagewerk, keine Vorab-Lektüre.

Für **Agenten** gilt stattdessen der Pfad oben unter §Minimal agent workflow; er beginnt bei
dieser Datei, nicht beim Projekt-Überblick.
