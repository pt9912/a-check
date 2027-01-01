# Changelog

Alle nennenswerten Änderungen an diesem Projekt werden in dieser Datei
dokumentiert. Das Format folgt [Keep a Changelog](https://keepachangelog.com/de/1.1.0/),
die Versionierung folgt [SemVer](https://semver.org/lang/de/).

## [Unreleased]

## [0.29.5] - 2027-01-01

### Fixed

- **Kotlin-Namen mit Backticks zählen wie ohne** ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-EXTRACT-003](spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](spec/lastenheft.md#ac-fa-rule-015),
  [ADR-0061](docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md), slice-259, #32): ``java.net.`http`.HttpClient`` blieb mit `qualified_names` ohne Befund und ohne Hinweis, ebenso mit `implements` ein Supertyp oder eine Klasse in Backticks.
  Auch bei mehreren Wurzeln findet a-check jetzt die Datei zu einer Deklaration in Backticks (``class `Repo` ``), für ausgeschriebene Namen und für Importe.
  Nach dem Update können Befunde hinzukommen; liegt eine Deklaration gleichen Namens in zwei Wurzeln verschiedener Schichten, endet der Lauf mit Exit 2, wie ohne Backticks. Endete ein Name bisher vor einem Backtick, nennt der Befund jetzt das vollständige Symbol. Wegfallen kann ein Befund, dessen Name hinter einem Backtick-Bezeichner begann (`` `x`.dev.example.a.Repo``) oder erst mit ihm vollständig ist (``class A : Clock.`Nope` ``).
  Geht ein Name ohne Typ im ersten Teil hinter dem Backtick in der nächsten Zeile weiter, steht er im Hinweis statt im Befund.

## [0.29.4] - 2027-01-01

### Fixed

- **Zeichenketten in Kotlin verstecken keine Importe mehr** ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [ADR-0059](docs/plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md), slice-256, #31): Ein `/*` oder ein einzelner Backtick in einer mehrzeiligen Zeichenkette oder in einer Vorlage konnte den Import dahinter
  ohne Hinweis verschwinden lassen. a-check bestimmt Kotlin-Kommentare jetzt mit demselben Lexer wie `shapes` und `qualified_names`. Nach dem Update können Befunde hinzukommen und wegfallen, auch bei
  `constructs` und `forbidden_constructs`: `// …` und `/* … */` in einer mehrzeiligen Zeichenkette zählen jetzt als Text, ein Kommentar in einer Vorlage nicht mehr. Kann a-check eine Datei nicht zerlegen, gilt die alte Regel.
- **Kompakte Kotlin-Schreibweisen ergeben denselben Befund wie die übliche** ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), [AC-FA-EXTRACT-003](spec/lastenheft.md#ac-fa-extract-003),
  [ADR-0060](docs/plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md), slice-257, #31): Bisher ohne Hinweis ungelesen blieben ein Import hinter einer anderen Direktive ohne `;`, hinter `@file:…` auf derselben Zeile oder in der ersten Zeile hinter einem Byte-Order-Mark,
  ein ausgeschriebener Name mit Kommentar am Punkt oder hinter einer Direktive auf derselben Zeile und alle Importe einer Datei, deren Zeilen nur mit CR enden. Mehrere Direktiven mit `;` waren nur ein Hinweis, jetzt zählt jede.
  Bleibt in einer lesbaren Kotlin-Datei ein `import` ungelesen, nennt es jetzt der Hinweis. Backticks gehören nicht mehr zum Symbol: ``import a.`in`.B`` ergibt `a.in.B` statt `a.`, ``import `in`.B`` wird überhaupt erst gelesen.
  Nach dem Update können Befunde hinzukommen und durch das vollständige Symbol auch wegfallen. Umgekehrt zählt eine Zeile `import a.B` in einer mehrzeiligen Kotlin-Zeichenkette nicht mehr als Import. Kann a-check eine Datei nicht zerlegen, gilt die alte Regel.
- **Sehr lange Bezeichner bremsen `qualified_names` und `implements` nicht mehr** (slice-257).
- **Lange Folgen von `$` bremsen den Scan nicht mehr**, und Kotlin-Vorlagen, die tiefer als 200 Ebenen verschachtelt sind, machen die Datei unlesbar, statt das Programm abbrechen zu können (slice-256).
- **Ein `$` vor einem einzelnen Backtick in einer Kotlin-Zeichenkette** macht die Datei nicht mehr unlesbar. Das gilt auch für `shapes`, `qualified_names`, `implements`, `build_edges` und `strings: ignore` (slice-256).

## [0.29.3] - 2027-01-01

### Fixed

- **Verschachtelte Blockkommentare in Kotlin und Rust werden richtig gelesen** ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [ADR-0058](docs/plan/adr/0058-verschachtelte-blockkommentare.md), slice-255, #30): Ein Blockkommentar endete am ersten `*/`. `/* /* */ */ import a.B` blieb dadurch ohne Befund und ohne Hinweis,
  und ein auskommentierter Import hinter dem inneren `*/` wurde gemeldet. Jetzt braucht jedes innere `/*` sein eigenes `*/`. Nach dem Update können Befunde hinzukommen und
  wegfallen, auch bei `constructs` und `forbidden_constructs`. Grenze: Ein `/*` in einer Zeichenkette, deren Ende a-check nicht erkennt (etwa eine mehrzeilige Roh-Zeichenkette oder eine Zeichenkette in einer Kotlin-Vorlage), gilt weiter als Kommentaranfang. Folgt später ein
  überzähliges `*/` (etwa `// siehe **/x`), übersieht a-check dort in Kotlin und Rust **mehr** als `v0.29.2`, ohne Hinweis; im geprüften Bestand kam das nicht vor.

## [0.29.2] - 2027-01-01

### Fixed

- **Importe mit einem Blockkommentar direkt hinter dem Schlüsselwort werden gelesen** ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [ADR-0057](docs/plan/adr/0057-blockkommentar-trennt-woerter.md), slice-254, #29): `import/* */java.sql.Connection` blieb bisher ohne Befund und ohne Hinweis, ebenso die
  entsprechenden Formen in Go, Rust, C# und TypeScript. `import static/* */…` (Java) und `using static/* */…` (C#) ergaben ein falsches Symbol, ebenso ein Kommentar vor `as` in Kotlin und Rust. Ein Kommentar
  ohne Zeilenumbruch zwischen zwei Wörtern oder zwischen Wort und `"` zählt jetzt als Leerzeichen. Nach dem Update können Befunde hinzukommen. Ein `constructs`- oder `forbidden_constructs`-Muster, das
  nur durch das Zusammenwachsen traf (`foobar` in `foo/* */bar`), trifft dort nicht mehr. Weiter ungelesen bleiben
  TypeScript `import/* */{a} from …` auf einer Zeile und Gos Punkt-Import mit Kommentar am Punkt; verschachtelte Kommentare vor oder in dem Namen (Kotlin, Rust) stören weiter.

## [0.29.1] - 2026-12-31

### Fixed

- **`shapes` und `build_edges` brechen nicht mehr an unbeteiligten unlesbaren Ordnern ab** ([ADR-0025](docs/plan/adr/0025-exclude-verzeichnis-prune.md),
  slice-252): Ein `files`-Glob wie `settings.gradle.kts` durchsuchte den ganzen Baum und endete mit Exit 2, sobald der
  Container-Nutzer irgendwo einen Ordner nicht lesen durfte. Die Suche betritt jetzt nur Verzeichnisse, unter denen der Glob
  treffen kann. Welche Dateien sie findet, ändert sich nicht. Kann ein Glob in einem unlesbaren Ordner treffen (etwa
  `**/build.gradle.kts`), bleibt es bei Exit 2, auch bei `exclude`;
  das Handbuch nennt die Grenze und die Abhilfe.
- **Globs mit Umlauten und anderen Nicht-ASCII-Zeichen treffen** ([AC-FA-CONF-001](spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml),
  slice-253): Ein Glob wie `für/**` traf nie, in keinem Block. Wer solche Globs schon eingetragen hat, sieht nach dem
  Update ihre Wirkung zum ersten Mal: Befunde können hinzukommen oder wegfallen. `shapes` und `build_edges` brachen mit
  einem solchen `files`-Glob bisher ab (Exit 2) und prüfen jetzt. Umgekehrt kann ein nun wirksames `exclude` einen
  Widerspruch zu `shapes` aufdecken und den Lauf mit Exit 2 beenden.

## [0.29.0] - 2026-12-31

### Added

- **Befristete Ausnahmen:** `exceptions` nimmt einen Befund bis zu einem Ablaufdatum hin, mit
  Kennung, Owner, Begründung und Genehmigung; er bleibt sichtbar und zählt nicht für den Exit-Code. Abgelaufene und ungenutzte
  Ausnahmen sind Befunde, `--today` legt den Stichtag fest. Ohne den Block ist die Ausgabe byte-gleich. Lastenheft 0.42.0 (AC-FA-CONF-004), Spezifikation 0.54.1. (#13)

## [0.28.0] - 2026-12-31

### Added

- **Eigene Regel-Kennungen und Schichten je Befund:** `rule_ids` und ein `id` an `tech`-,
  `constructs`- und `shapes`-Einträgen; mit mindestens einer Kennung endet jede Befundzeile auf
  `[id=… quelle=… ziel=…]`, ohne bleibt die Ausgabe byte-gleich. Lastenheft 0.41.0
  (AC-FA-CONF-003), Spezifikation 0.53.0. (#18)
- **Bericht als JSON und JUnit XML:** `--format json` und `--format junit` schreiben ein Dokument auf
  stdout, mit Prüfmenge, Befunden und allen Hinweisen ungekürzt; stderr bleibt leer, die Exit-Codes
  bleiben. Ohne den Schalter ist die Ausgabe byte-gleich. Lastenheft 0.41.0 (AC-FA-CLI-005),
  Spezifikation 0.53.0. (#17)

### Changed

- **Bau aus den Quellen braucht Go 1.27.2:** die `go`-Direktive in `go.mod` steht auf `1.27.2`
  statt `1.26`. Wer das veröffentlichte Image nutzt, ist nicht betroffen.

### Harness (nicht anwender-sichtbar)

- **Beispieltabellen mit Vorrang-Regeln:** der Slice-Workflow verlangt eine Zeile, in der Deklarations- und
  Sortierordnung sich widersprechen (slice-231), und je Stelle, die ein Vertragssatz nennt, einen Fall mit
  unterscheidbaren Werten (slice-232); für ein Ausgabeformat steht fremder Text an jeder Ausgabestelle (slice-233).
- **Sub-Area `CLI`:** `cmd/` und `internal/cli/` stehen in der Modus-Deklaration von
  `harness/conventions.md`; Mess-Regel 1 verlangt zusätzlich die Tiefe einer Messung (slice-251).

## [0.27.0] - 2026-12-30

### Added

- **`a-check --version` nennt die Version des Werkzeugs:** gibt `a-check <version>` auf stdout
  aus, Exit-Code 0, ohne Konfiguration und ohne gemountetes Repo; der Wert ist der des Image-Labels
  `org.opencontainers.image.version`, ein Bau ohne Versionsangabe nennt `0.0.0-dev`. Mit einem weiteren
  Schalter oder einem Pfad Exit-Code 2. Lastenheft 0.40.0 (AC-FA-CLI-004), Spezifikation 0.52.0.

### Security

- **Go-Toolchain 1.27.5:** das Binary im Image wird mit Go 1.27.5 gebaut (Basis-Image per
  Index-Digest gepinnt). Damit entfallen fünf behebbare HIGH-Befunde der Standardbibliothek, die der
  nächtliche CVE-Scan am publizierten `v0.26.0` auf beiden Plattformen meldete: `CVE-2026-97044`,
  `CVE-2026-97048`, `CVE-2026-97049`, `CVE-2026-97050` und `CVE-2026-97053`.

## [0.26.0] - 2026-12-02

### Added

- **Zielschicht über Globs mit `**` in der Mitte (Opt-in):** mit `target_by_file: true` an
  `resolution.<sprache>` (nur `mode: fixed-root`) ist die Zielschicht eines Imports die Schicht der **real
  gefundenen Datei** — dieselbe Zuordnung, die die Datei als Quelle bekäme. Ein Import in `app/**/internal/**`
  wird damit beurteilt (`wrong-direction` …), wo er bisher als extern galt. Ohne den Schlüssel unverändert. Mit dem
  Schalter ändert sich auch: eine reale Datei in keiner Schicht ist extern (statt eines Präfix-Treffers mitten im
  Pfad), und bei Gleichstand entscheidet die Deklarationsreihenfolge der Schichten; liegt dasselbe Symbol real in zwei Schichten, endet der Scan mit Exit-Code 2, auch wo er ohne Schalter grün war. Lastenheft 0.39.0
  (AC-FA-CONF-001), Spezifikation 0.51.0. (#24)

### Changed

- **`construct-leak` nennt den getroffenen Text:** bei einem `constructs`-Eintrag mit `match: regex` endet
  die Meldung jetzt auf `, Treffer: <text>` — etwa `Konstrukt java\.sql\.[A-Za-z]+ außerhalb persistence,
  Treffer: java.sql.ResultSet`. Der erste Treffer der Zeile; mit `strings: ignore` aus der Zeile ohne
  Zeichenketten. **Der Wortlaut ändert sich für jeden Konsumenten mit Regex-`constructs`, ohne Schalter**;
  Befund, Zeile, Regel und Exit-Code bleiben, `match: substring` ist byte-gleich. Lastenheft 0.38.0
  (AC-FA-RULE-011), Spezifikation 0.50.0. (#22)

## [0.25.0] - 2026-12-02

### Added

- **`constructs` nimmt Zeichenketten aus (Kotlin, Go):** ein `constructs`-Eintrag mit `strings: ignore`
  meldet in Kotlin- und Go-Dateien keinen Treffer mehr, der in einer Zeichenkette steht — etwa eine
  Fehlermeldung, die `java.sql.Connection` nennt. Kotlin-Vorlagen-Ausdrücke (`${…}`, `$name`) bleiben
  Code und melden weiter, eine Zeichenkette in ihnen nicht. In anderen Sprachen und in einer Datei, die
  sich nicht zerlegen lässt, wirkt der Schalter nicht: ein Treffer, der ein Befund wird, bleibt es und
  steht mit dem Grund in einem eigenen Hinweis. In Go ist auch ein Import-Pfad eine Zeichenkette: ein
  Muster, das Importe treffen soll, bekommt den Schalter nicht.
  Ohne den Schlüssel ändert sich nichts. Lastenheft 0.37.0 (AC-FA-RULE-011), Spezifikation 0.49.0. (#23)
- **Abdeckung als Befund:** mit `coverage: fail` ist jede Datei, die bisher nur im
  Abdeckungs-Hinweis stand — eine gescannte Datei oder eine von `build_edges` gelesene Build-Datei in
  keiner Schicht, nicht unter `composition_root`, nicht in `exclude` —, ein Befund `layer-unassigned`
  an Zeile 1, auch ohne Importe; der Hinweis entfällt dann. Mit `strict: true` in
  `resolution.<sprache>` (nur `mode: fixed-root` mit `roots`) ist ein `roots`-Eintrag, unter dem keine
  gescannte Datei der Sprache liegt, ein Befund `root-unmatched` an seiner Zeile in `.a-check.yml` —
  ein vertippter Root bleibt nicht mehr still. Für Module genügt `build_edges`: eine
  `build.gradle.kts` in keiner Schicht ist mit `coverage: fail` ein Befund; die Wurzel-Build-Datei
  gehört dann nach `composition_root`. Ohne die Schlüssel ändert sich nichts. Lastenheft 0.36.0
  (AC-FA-RULE-016), Spezifikation 0.48.0. (#14)
- **Kotlin: voll qualifizierte Namen und Schnittstellen-Herkunft:** mit `qualified_names: [kotlin]`
  wird ein ausgeschriebener Name wie `dev.example.adapters.persistence.JdbcOrderRepository` ohne
  `import` zur Kante wie ein Import — außerhalb von Kommentaren und Zeichenketten, wenn er mit dem
  `package_base` beginnt oder ein `tech`-Muster trifft. Mit `implements: [{iface_layer: app,
  impl_layer: adapter}]` meldet a-check eine Klasse, die eine Schnittstelle aus der falschen Schicht
  implementiert (`implements`), auch wenn der Import erlaubt ist. Beides nur für Kotlin. Lastenheft
  0.35.0 (AC-FA-EXTRACT-003, AC-FA-RULE-015), Spezifikation 0.45.0. (#20, #19)
- **Listen je Schicht:** `forbidden_constructs` gilt jetzt an jeder Schicht — außerhalb von Ports
  heißt der Befund `forbidden-construct`, an Ports bleibt es `port-impurity`. Neu ist
  `allowed_imports: {<schicht>: [präfix…]}`: jeder Import einer Schicht auf ein fremdes Ziel (keine
  eigene Schicht), den kein Eintrag trifft, ist ein Befund `import-unlisted` — etwa für ein Modul reiner
  Datentypen. Ein Eintrag trifft genau; endet er auf `.`, `/` oder `:`, trifft er alles darunter
  (`java.util.`), Regex-Einträge den ganzen Import. Lastenheft 0.34.0 (AC-FA-RULE-014), Spezifikation 0.44.0. (#16)
- **Zyklen zwischen Schichten:** mit `cycles: fail` meldet a-check jede Gruppe von Schichten, die
  einander über die Kanten des Codes gegenseitig erreichen, als einen Befund `cycle` — auch wenn
  jede einzelne Kante erlaubt ist. Die Meldung nennt einen kürzesten Zyklus mit je einer Fundstelle
  (`Zyklus app -> billing -> app (…)`); Build-Kanten zählen mit. `--print-graph` nennt auf stderr
  einen Zyklus, den schon die konfigurierten Kanten bilden. Ohne den Schlüssel ändert sich nichts.
  Lastenheft 0.33.0 (AC-FA-RULE-013), Spezifikation 0.43.0. (#21)
- **Kanten aus Build-Dateien:** ein optionaler Block `build_edges` (Dialekt `gradle-kotlin`) liest in
  jedem `dependencies { … }` einer `build.gradle.kts` die Projektkanten (`project(":a:b")`, auch in
  `testFixtures`/`platform`/`enforcedPlatform`) und Koordinaten (`"gruppe:artefakt:version"`,
  `group = …, name = …`, `kotlin("…")`). Eine Projektkante wird beurteilt wie ein Import der
  Build-Datei auf das Modulverzeichnis — dieselben Regeln, `edges`, `tech` und `composition_root`;
  eine Koordinate meldet nur über `tech`. Das Modulverzeichnis kommt aus `modules`, der Konvention
  `:a:b` → `a/b` oder dem eindeutigen Verzeichnisnamen unter den Build-Dateien (abweichendes
  `projectDir` braucht meist keinen Eintrag). Jede Kante ist ein eigener Befund mit Zeile; eine
  Build-Datei ohne Schicht wird beurteilt wie eine schichtlose Quelldatei — die Wurzel-Build-Datei
  gehört in `composition_root`. Versionskatalog, Projekt-Accessor, Vorlagen und unbekannte Formen
  stehen in einem eigenen Build-Hinweis, dessen Abhilfe-Zeile sagt, dass a-check nicht sieht, was ein
  Plugin einträgt; `ignore_configurations` nimmt Konfigurationen aus — Namen oder Muster wie `test*`, `*Test*`,
  verglichen mit der wirksamen Gradle-Konfiguration (in Kotlin-Multiplatform mit Quellsatz,
  `commonTestImplementation`). Ohne den Block
  ändert sich nichts; ein älteres a-check lehnt ihn ab — den Pin vor der Konfiguration heben.
  Lastenheft 0.32.0 (AC-FA-EXTRACT-002), Spezifikation 0.42.0. (#15)

## [0.24.0] - 2026-11-06

### Added

- **Port-Scope-Hinweis je Schicht quittieren:** eine Port-Schicht kann den Hinweis „Port-Glob(s)
  erreichen den App-Baum nicht" mit `acknowledge: {port-scope: "<Begründung>"}` am Schicht-Objekt
  quittieren — gedacht für app-weite Ports, bei denen er der Dauerzustand ist. Die Meldung wird
  **kürzer, nicht stumm**: eine Zeile je quittierter Schicht mit Schichtname, Begründung, Zahl der
  Port-Globs und Ursache. Eine überflüssige Quittierung meldet eine eigene Zeile. Befunde und
  Exit-Code ändern sich nicht; ein Konfigurationsfehler (leere Begründung, Schicht ohne Port-Rolle,
  anderer Schlüssel) ist Exit 2. Ein älteres a-check lehnt den Schlüssel ab — den Pin vor der
  Konfiguration heben. Lastenheft 0.31.0 (AC-FA-CONF-002), Spezifikation 0.41.0.

### Changed

- **Basis-Images aktualisiert:** die Laufzeit-Basis (`distroless/static-debian12`) und das
  Lint-Image (`golangci-lint`) sind auf neuere, digest-gepinnte Stände gehoben (Dependabot,
  [ADR-0044](docs/plan/adr/0044-dependabot-docker-woertliche-tags.md)). Verhalten von a-check
  unverändert.

## [0.23.4] - 2026-11-05

### Fixed

- **Port-Scope-Hinweis nennt die Ursache:** der Hinweis „Port-Glob(s) erreichen den App-Baum nicht"
  empfahl auch dann „der Schicht ihre `direction` geben", wenn die `direction` schon gesetzt und
  passend war — etwa bei einem einzigen App-Glob für ein ganzes Modul, dessen Scope unterhalb des
  App-Präfixes liegt. Jeder Glob trägt jetzt seine Ursache (`direction` oder „App-Glob ist groeber als
  der Scope"), und die Abhilfe folgt ihr. Verhalten der Regel und Exit-Code ändern sich nicht.

## [0.23.3] - 2026-10-22

### Security

- **Go-Toolchain 1.27.3:** das Binary im Image wird mit Go 1.27.3 gebaut (Basis-Image per
  Index-Digest gepinnt). Damit entfällt der behebbare HIGH-Befund der Standardbibliothek, den der
  nächtliche CVE-Scan am publizierten `v0.23.2` auf beiden Plattformen meldete: `CVE-2026-111943`
  (`crypto/x509`, Man-in-the-middle).

## [0.23.2] - 2026-10-10

### Security

- **Go-Toolchain 1.27.2:** das Binary im Image wird mit Go 1.27.2 gebaut (Basis-Image per
  Index-Digest gepinnt). Damit entfallen drei behebbare HIGH-Befunde der Standardbibliothek, die der
  nächtliche CVE-Scan am publizierten `v0.23.1` auf beiden Plattformen meldete: `CVE-2026-78667`
  (`net/http`, DoS), `CVE-2026-78669` und `CVE-2026-97031` (`crypto/tls`, DoS).

## [0.23.1] - 2026-10-08

### Changed

- **`make image-scan` prüft jede Plattform:** der CVE-Scan des publizierten Images läuft je
  Referenz für `linux/amd64` **und** `linux/arm64` und weist die gescannte Architektur nach — Trivy
  fällt bei `--platform` sonst still auf die vorhandene Plattform zurück. Bisher war das
  arm64-Bild ungescannt.

### Added

- **README (de/en): Plattformen und macOS** — der Distributions-Punkt nennt `linux/amd64` und
  `linux/arm64` unter einem Digest und verweist auf den macOS-Abschnitt des Handbuchs.
- **Benutzerhandbuch: a-check auf macOS** mit Docker Desktop und Colima — welche Plattform
  gezogen wird und wie man es prüft, welche Verzeichnisse die Linux-VM sieht (ein Repo außerhalb:
  unter Docker Desktop ein Mount-Fehler, unter Colima ein leerer Baum) und was das Projekt geprüft
  hat: das arm64-Bild in jedem Release auf einem Linux-arm64-Rechner, auf macOS nur eine einmalige
  Probe unter Colima.

## [0.23.0] - 2026-10-07

### Added

- **Multi-Arch-Image:** das Release-Image gibt es für `linux/amd64` **und** `linux/arm64`
  (macOS mit Apple Silicon ohne Emulation), unter **einem** Pin — dem Digest des Image-Index.
  Gebaut wird einmal per Cross-Compile; die Release-Pipeline testet genau diesen Digest auf je
  einem nativen Runner beider Plattformen, vergleicht die Scan-Ausgabe beider und setzt den
  Bild-Tag erst danach. Lokal: `make image-multiarch` (baut und prüft den Index als OCI-Archiv),
  `make image-test IMAGE_REF=… VERSION=…` (Image-Test gegen ein Tag oder einen Digest, prüft auch
  das Versions-Label; ohne `VERSION` bricht der Aufruf ab).

### Changed

- **Docker-Hub-Spiegel:** der Index wird unverändert kopiert statt neu hochgeladen; die
  Gleichheits-Prüfung vergleicht den Index-Digest statt des Config-Digests, und der GHCR-Digest
  löst damit auch auf Docker Hub auf. **Für Konsumenten:** der Pin ab diesem Release ist ein
  Index-Digest; ältere Pins bleiben gültig.
  Lastenheft 0.30.0
  ([AC-FA-DIST-001](spec/lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk),
  [AC-FA-DIST-002](spec/lastenheft.md#ac-fa-dist-002)), Spezifikation 0.39.0,
  [ADR-0043](docs/plan/adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md).

## [0.22.0] - 2026-10-07

### Added

- **`shapes`-Dialekt `gomod`** für `go.mod` — ein `require ( … )`-Block ist eine Anweisung, eine
  zusätzliche Abhängigkeit oder `replace`-Direktive ist ein Befund; Zeilenumbrüche sind Grammatik,
  Kommentare (`// indirect`) zählen nicht; `/* */`, `;`, verklebtes `=>` und ähnliche Formen sind
  Exit 2.
- **`shapes`-Dialekt `json`** für `package.json` und andere JSON-Dateien — eine Anweisung ist ein
  Mitglied des Wurzel-Objekts; eine zusätzliche Abhängigkeit in `dependencies` oder ein neues
  `scripts`-Mitglied ist ein Befund; die Datei muss gültiges JSON nach RFC 8259 sein —
  Kommentare, JSON5-Schreibweisen und jede andere Abweichung sind Exit 2, ebenso eine Wurzel ohne
  Objekt. Einträge stehen als Mitglied ohne äußere Klammern. Beide Dialekte: Lastenheft 0.29.0
  ([AC-FA-RULE-012](spec/lastenheft.md#ac-fa-rule-012)), Spezifikation 0.36.0–0.38.0,
  [ADR-0042](docs/plan/adr/0042-shapes-benannte-dialekte-gomod-json.md) (`Accepted`). Benannte
  Dialekte mit aus der Grammatik abgeleiteter Lexik statt konfigurierbarer Zeichen; Einheit bei
  `go.mod` die Direktive bzw. der Block, bei JSON das Mitglied des Wurzel-Objekts.

### Changed

- **Die Meldung jedes `shape-*`-Befunds wird einzeilig und umkehrbar** (Backslash, Zeilenende, Wagenrücklauf maskiert) — festgelegt mit
  [ADR-0042](docs/plan/adr/0042-shapes-benannte-dialekte-gomod-json.md); betrifft bei `kotlin`
  Befunde mit Backslash oder mehrzeiligen Roh-Zeichenketten. Dazu nennt `shape-unused` die Art
  des Eintrags als Präfix (`literal: …` / `regex: …`) statt des Zusatzes ` (regex)` aus `0.21.0`.

## [0.21.0] - 2026-10-06

### Added

- **Sollform je Datei (`shapes`)** — neuer Optionalblock und Befund `shape-unlisted`
  ([AC-FA-RULE-012](spec/lastenheft.md#ac-fa-rule-012), Lastenheft 0.28.0, Spezifikation 0.33.0,
  [ADR-0041](docs/plan/adr/0041-shapes-sollform-je-datei.md)). In einer benannten Datei (Leitfall
  `build.gradle.kts` eines Fachkern-Moduls) steht nur, was ausdrücklich erlaubt ist; jede andere
  Anweisung ist ein Befund — gleich in welcher Schreibweise, weil Kommentare, Leerraum und
  Zeilenumbrüche vor dem Vergleich wegnormalisiert werden und ein Block als Ganzes verglichen wird.
  Dialekt `kotlin`; `allow`-Einträge literal oder als voll verankerte RE2. Zwei Modi:
  `allow-statements` (Befund `shape-unlisted`; mit `unused: fail` zusätzlich `shape-unused` für
  jeden Eintrag ohne Treffer) und `exact` gegen eine Sollform-Datei (`expect`; Befund
  `shape-differs` mit der ersten Abweichung). Exit 2 statt stillem Grün: fehlende Datei oder
  Sollform-Datei, Widerspruch zu `exclude`, nicht zerlegbare Datei, ein Symlink im Pfad eines
  `files`-Globs oder der Sollform-Datei (a-check folgt keinem Symlink aus der Scan-Wurzel) oder eine
  Sollform-Datei, die zugleich die geprüfte Datei ist. `--print-config` zeigt den Block, das
  Benutzerhandbuch §4 erklärt ihn.

### Changed

- **Die vendored Baseline steht auf `v6.13.0`** (Kurs-Welle 153 · 2026-09-28; slice-199). Delta
  über 24 Wellen (`v6.6.0` → `v6.13.0`, 42 Dateien, +691/−325), Vendoring netzlos aus dem Tag mit
  byte-gleicher Gegenprobe auf dem Vorgänger-Stand. Drei aktive Adaptionen trugen ihren
  `Ersetzt-Baseline-Regel`-Zeiger in Abschnitte, die im Sprung **nicht wortgleich** blieben —
  die Nachfolge-Einträge
  [MR-025](harness/conventions/MR-025-referenzmatrix-grandfathering-v6130.md),
  [MR-026](harness/conventions/done/MR-026-welle-closure-ohne-replay-v6130.md) und
  [MR-027](harness/conventions/MR-027-verfeinerungs-form-v6130.md) tragen die gemessene Abweichung;
  die Adaptionen sind inhaltlich unverändert.
- **Spec-Straten gegen die Ziel-Form `v6.13.0` abgeglichen** (slice-189): der
  Architektur-Historie-Abschnitt (§8, Versions-Tabelle) ist gestrichen — `v6.13.0` ·
  `regelwerk/modul-03-spec.md` §Ziel-Form: Architektur-Sicht, „keine Historie"; die
  Änderungsgeschichte liegt in `git`; der Frische-Marker steht am Kopf. Die
  fehlende Randbedingungen-Reihe im Lastenheft (`LH-RB-NN`, Welle 144) ist als Change Request
  benannt und wartet auf die Maintainer-Entscheidung.

## [0.20.0] - 2026-09-19

### Changed — BREAKING

- **Ein Richtungssegment im Port-Glob schaltet `port-locality` nicht mehr ab** (`AC-FA-RULE-010`,
  Spezifikation 0.32.0, [ADR-0040](docs/plan/adr/0040-portscope-richtungssegment.md); slice-194).
  Der Port-Scope entsteht aus dem längsten `port`-Glob-Präfix „minus seinem letzten Segment". Endete
  der Glob auf dem **Richtungssegment** (`…/ports/outbound/**`), war der Port-Ordner-Marker das
  Richtungssegment selbst: Der Scope fiel auf `…/ports`, lag damit außerhalb des App-Baums — und die
  Regel **schwieg**: kein Befund, Exit 0, bei einem echten slice-übergreifenden Import. Genau die
  Konfiguration also, die `direction` an einer Port-Schicht deklariert und damit
  `port-direction-mismatch` scharf macht, schaltete die **andere** kategorische Regel still. Die
  Ableitung zieht das Richtungssegment jetzt zusätzlich ab — nur wenn die Schicht ihre `direction`
  trägt, der Port im App-Baum liegt und der Schnitt den Scope in ihn bringt statt über ihn hinaus.
  **Verhaltensänderung:** Eine solche Konfiguration kann danach Befunde erzeugen, die sie vorher
  verschwieg.

### Added

- **Weiterer advisory Hinweis: Port-Globs, die den App-Baum nicht erreichen** (`SPEC-CLI-001`,
  Spezifikation 0.32.0, [ADR-0040](docs/plan/adr/0040-portscope-richtungssegment.md); slice-194).
  Meldet auf stderr einen `port`-Glob, dessen Verzeichnis **im** App-Baum liegt, dessen abgeleiteter
  Scope ihn aber **nicht** erreicht — die Konfigurations-Form, in der `port-locality` still bleibt.
  Geschwister-Ports (klassisches Hexagonal) liegen mit ihrem Verzeichnis außerhalb des App-Baums und
  werden **nicht** gemeldet; der Exit-Code bleibt unberührt.

### Fixed

- **Das Benutzerhandbuch nennt die Adapter-Rolle in ihrem eigenen Vokabular** (slice-195). Die
  Beispielstruktur in §3.7 zeigte `internal/adapters/{inbound,outbound}/…`, während §4 und die
  Regel-Tabelle seit [ADR-0036](docs/plan/adr/0036-port-richtung-inbound-outbound.md)
  `driving`/`driven` als **Adapter**-Vokabular führen und `inbound`/`outbound` den **Ports**
  vorbehalten. Das Dokument führte damit zwei Vokabulare für dieselbe Rolle — die eine Stelle, die
  gemessen wurde; die beiden anderen Dokumente unter `docs/user/` führen das Vokabular nicht.

### Harness (nicht anwender-sichtbar)

Zwischen diesem und dem letzten Release liegen **58** Slices. Am Image und an den Regeln ändert
davon **einer** etwas für den Anwender (oben); dieser Abschnitt sagt, was sonst am Harness steht —
als **Zustand**, den man im Repo nachsehen kann, mit den Slice-Kennungen als Herkunft. Die Listen
sind vollständig; ein Bereich wie „135–140" wäre gröber als sein Gegenstand.

- **Die vendored Baseline steht auf `v6.6.0`** (slice-135, 136, 137, 140, 142, 161, 162, 163, 164,
  167, 172, 174, 175, 179, 192). Der Sprung `v5.12.0` → `v6.6.0` lief in Etappen — Delta-Analyse,
  Vendoring, Adaptions-Durchgang —; die Integrität prüft `make regelwerk-check` gegen die
  `SHA256SUMS`, und es liegt **genau ein** Stand im Baum (den `v5.12.0` ließ slice-140 fallen, das `v6.0.0` slice-172; die
  `.claude/rules/`-Symlinks zog slice-142 nach).
- **Beim Heben gehört ein Voll-Abgleich dazu** (slice-185, 186, 187): vier Delta-Analysen hatten
  einen Satz übersehen, den erst der Abschnitt-für-Abschnitt-Vergleich der Ziel-Formen findet.
- **Das Beobachtungs-Register liegt auf Verzeichnisform** (slice-138, 139): je Beobachtung ein
  Verzeichnis `BEO-<KUERZEL>/<slug>/` mit `observation.md`, `state.md` und `evidence/`. Der Zähler
  des Steering Loops ist **abgeleitet**, nicht gespeichert — es gibt kein Feld, das falsch stehen
  kann.
- **Zeitdokumente werden archiviert** (slice-143, 144, 145, 146, 147, 148, 152, 153, 156, 157,
  158): das Werkzeug `tools/archive-wave/` kam aus dem Schwester-Repo; Slices und Review-Reports
  wandern in ein Archiv und bleiben als **Stub** stehen, die Verweise auf sie werden nachgezogen.
  Seit slice-157 ist das ein Schritt der Closure; `make archive-wave-test` (slice-145) fährt die
  Testsuite des Werkzeugs.
- **Neue Gate-Targets**: `make doc-reviews` (Review-Report-Deckung, slice-160),
  `make dcheck-phrase-selftest` (Kalibrierung phrasen-basierter Prüfer, slice-168 und 169),
  `make symlink-check` (slice-173) und `make doc-mentions` (die Gegenrichtung des Link-Checks,
  d-check `v0.75.0`, slice-184). Dazu **geschärfte Konfigurationen**: Baseline-Pins über das
  `versions`-Muster (slice-173), Zellengrenzen der Tabellen (slice-181), die Zeiger-Disziplin der
  Harness-Dateien (slice-182, 183), die Aktivierungs-Regel der `.d-check.yml` (slice-188) und der
  Gate-Index „einmal" (slice-193). Die **Targets** stehen alle im Gate-Index
  `harness/README.md` §Sensors; die geschärften Konfigurationen stehen in `.d-check.yml` und
  `Makefile`.
- **Form-Nachzüge und Entscheidungen** (slice-141, 149, 150, 151, 154, 155, 159, 165, 166, 170,
  171, 176, 177, 178): Roadmap-Form, Spezifikations-Gliederung, ADR- und Carveout-Readme, die
  Zitier-Form einfrierender Artefakte, die Slice-Form, die Reviewer-Rolle in `AGENTS.md` §6, der
  Review-DoD-Punkt als Opt-in, die ADR-Vorlagen-Referenz; dazu drei aufgelöste Adaptions-Einträge
  (slice-141, 170) und zwei korrigierte Repo-Aussagen (slice-171).
- **Werkzeug** (slice-180): `slice-mv` zieht die dritte Verweis-Form.

## [0.19.0] - 2026-08-31

### Added

- **Das Release-Image liegt zusätzlich auf Docker Hub** (`AC-FA-DIST-002`, Lastenheft 0.26.0,
  [ADR-0039](docs/plan/adr/0039-spiegel-gleichheit-ist-der-config-digest.md); slice-127). Zugesagt
  ist **dasselbe Bild**, nicht ein zweiter Bau: der Spiegel-Schritt läuft **nach** dem GHCR-Push und
  vergleicht den **Config**-Digest beider Registries. Der Manifest-Digest sieht aus wie *die*
  Identität eines Image, ist aber registry-lokal (Blob-Kompression) und auf beiden Seiten
  verschieden — auch bei identischem Inhalt; ein von GHCR kopierter Manifest-Digest löst auf Docker
  Hub **nicht** auf, und wer ihn als Pin weitergibt, merkt es erst beim Konsumenten. Der Schritt ist
  **fail-closed**: schlägt der Spiegel fehl, ist das Release fehlgeschlagen, und die Fehlermeldung
  nennt den bereits veröffentlichten GHCR-Digest — der Teilstand ist gültig, und wer aufräumt, muss
  wissen, was schon draußen ist. Das Pin-Regime bleibt unangetastet: vier Stellen, ein Digest. Wer
  vom Spiegel zieht, nimmt den Digest **seiner** Registry.

### Fixed

- **Der Release startet die Hub-Darstellung wieder selbst** (slice-130). Der Job `hub-description`
  in [`release.yml`](.github/workflows/release.yml) ruft einen lokalen Workflow, der
  `contents: read` verlangt, führte aber kein eigenes `permissions:` und erbte den Workflow-Kopf
  `permissions: {}`. Ein aufgerufener Workflow bekommt nur, was der aufrufende **Job** selbst
  deklariert; GitHub bricht diesen Fall **vor dem ersten Job** ab — ohne Log, ohne Job, ohne Hinweis
  auf die schuldige Zeile. Beim Release v0.18.0 musste die Hub-Darstellung darum von Hand über
  `workflow_dispatch` gestartet werden. Die Ursache stand seit slice-127 im Repo und fiel keinem
  Gate auf, weil keines dorthin sah.

- **Der Config-Digest-Vergleich des Spiegels greift** (slice-127). `docker manifest inspect` gibt
  mehrzeiliges, eingerücktes JSON aus; ein einzeiliges `sed`-Muster traf darauf nicht und lieferte
  leer — und ein Vergleich zweier leerer Werte meldet fälschlich Gleichheit. Der Riegel dahinter
  fängt das (fail-closed), der Spiegel wäre aber blockiert statt geprüft gewesen. Ebenfalls
  korrigiert: die Hub-Referenz im CVE-Sensor.

### Harness (nicht anwender-sichtbar)

- **`make doc-workflows`** prüft die Deklarations-Form der `uses:`-Referenzen unter
  `.github/workflows/` und hängt im `gates`-Aggregat (slice-130). Geprüft wird die **Form**, nicht
  die **Gültigkeit**: dass ein Tag-Kommentar dasteht, nicht welcher — das wäre Netz. Der Sensor fand
  im ersten Lauf den oben behobenen Release-Bruch.

- **`make version-coherence`** hält **doppelt deklarierte** Versions-Angaben gegeneinander
  (slice-131): derselbe `uses:`-SHA trägt überall denselben Tag-Kommentar, und eine Versions-Variable,
  die `Makefile` **und** `Dockerfile` führen, hat an beiden Orten denselben Wert. Geprüft wird
  **Divergenz, nicht Unwahrheit** — zwei übereinstimmend falsche Angaben bleiben grün.

- **`verify-risiko-ausgaenge` prüft `in-progress/` mit**, sobald die Closure-Notiz dort ausgefüllt
  ist (slice-129). Der Auslöser ist der **Zustand** der Notiz, nicht das Verzeichnis: der alte
  Sensor sah nur `done/` und zwang damit zu einer Inhaltsänderung **nach** dem `git mv` — also zu
  genau dem Commit, den AGENTS.md §3.3 verbietet.

- **Dependabot als Hebungs-Kanal** für beide Ökosysteme dieses Repos
  ([ADR-0038](docs/plan/adr/0038-dependabot-als-hebungskanal.md); slice-128). Der Commit-Präfix
  nennt die ADR und ist damit gate-**konform**, statt per `commits.exempt-pattern` von der
  Traceability-Pflicht ausgenommen zu werden.

- **CR 5 an d-check** (ein SHA, ein Tag-Kommentar) steht übergabefertig im Slice; der Versand liegt
  beim Maintainer (slice-132).

- **Die Regelwerk-Abschnitte unter `.claude/rules/` sind Symlinks** auf die vendored Baseline
  (`MR-006`) statt einer zweiten Kopie, die dagegen driften könnte.

- **`make doc-check` hält eine Doku-Aussage gegen den Kopf des Dokuments, über das sie redet**
  (Modul `versions`; slice-133). Konkreter Anlass: `releasing.md` nannte das Lastenheft bei
  `0.17.0`, während es bei `0.26.0` stand — neun Minor-Stände, die kein Gate sah, *weil*
  `gate-consistency` nur a-checks eigene Release-Achse gegen den CHANGELOG hält und die
  Lastenheft-Achse ausdrücklich eine zweite ist. **Grenze, gemessen:** einen `sha256:`-Digest kann
  das Modul nicht tragen — der Erwartungswert kommt versions-förmig aus dem `current-from`-Span;
  die Digest-Gleichheit der harten Pins bleibt bei `tools/gate-consistency.sh`.

- **Die Commit-Range der CI fällt bei unerreichbarer Basis auf den Default-Branch**
  (`make ci-range-selftest`, `tools/ci-commit-range.sh`; slice-134). Die Weiche fing bisher nur den
  *neuen Branch* (all-zeros); ein **Force-Push** liefert einen gültig aussehenden SHA, den der
  Runner-Klon nicht kennt — `actions/checkout` holt verwaiste Objekte nicht, auch nicht mit
  `fetch-depth: 0`. Dependabot rebast bei jedem Lauf, und die Range-Prüfungen brachen darum mit
  *„Range-Basis nicht auflösbar"* ab. Die Logik liegt jetzt in einem Skript statt inline im
  Workflow — **nicht** der Lesbarkeit wegen, sondern weil ein `run:`-Block weder Selbsttest noch
  Gate hat.

## [0.18.0] - 2026-08-30

### Changed — BREAKING

- **Die Richtungs-Dimension trägt je Rolle ihr eigenes Vokabular** (`AC-FA-RULE-008` neu gefasst,
  Lastenheft 0.25.0, [ADR-0036](docs/plan/adr/0036-port-richtung-inbound-outbound.md) supersedes
  ADR-0012; slice-121). An `role: port` gilt `direction: inbound|outbound`, an `role: adapter`
  `driving|driven`. Ein Port *treibt* nichts, er wird benutzt; ein Adapter ist nicht *eingehend*,
  er treibt oder wird getrieben. Bisher galt `driving`/`driven` für **beide**, obwohl die
  Beschreibung die Äquivalenz („`driving` = primär/inbound") selbst nannte und nur die eine Hälfte
  als Wert zuließ. `port-direction-mismatch` prüft dadurch eine **Paarung** (`driving`↔`inbound`,
  `driven`↔`outbound`) statt einer String-Gleichheit; die Regel-Aussage ist unverändert.
  **Migration:** eine Zeile je Port-Schicht. Die falsche Vokabel an einer Rolle ist **Exit 2** mit
  einer Meldung, die Schicht, Wert und die für **diese** Rolle gültige Menge nennt — kein still
  akzeptiertes Alias, weil a-check kein Warn-Level kennt und die alte Schreibweise sonst unbemerkt
  bliebe. **Ebenfalls neu abgewiesen:** eine Richtung an einer Schicht **ohne** Port-/Adapter-Rolle
  (auch aus der Namens-Inferenz); sie lud bis 0.24.0 stillschweigend, war aber wirkungslos.

### Added

- **`a-check --help` gibt eine vollständige Usage-Ausgabe** (`AC-FA-CLI-003`, Lastenheft 0.24.0;
  slice-117): Kurzbeschreibung, Aufruf-Syntax mit Pfad-Parameter, Options-Liste,
  Konfigurations-Hinweis auf `.a-check.yml` und die **URL des Benutzerhandbuchs**. Dieselbe URL
  trägt der Kopfkommentar des per `--print-mk` erzeugten Fragments — es reist in ein **fremdes**
  Repo, und sein Kopf ist der einzige Ort, an dem ein Zeiger auf die Dokumentation dauerhaft
  mitfährt. **Zugesichert ist die Anwesenheit der Bestandteile, nicht ihr Wortlaut.** Die URL zeigt
  **tag-frei** auf den Hauptzweig: das Binary trägt keine eingebackene Version und könnte einen
  versionierten Link nur mit dem Stand des Vorgänger-Release füllen — dieselbe Mechanik, die
  [ADR-0030](docs/plan/adr/0030-kein-digest-im-generierten-fragment.md) für den Image-Digest
  entschied. Vorher gab `--help` nur Go's Default aus: `Usage of a-check:` plus drei Flags.

- **CVE-Scan gegen das publizierte Image** (`make image-scan`,
  [ADR-0037](docs/plan/adr/0037-cve-scan-gegen-das-publizierte-image.md); slice-124). Trivy
  digest-gepinnt gegen `ghcr.io/pt9912/a-check:latest`, mit netzlos prüfbarer Auswertung
  (`--selftest`) und einem zeitgesteuerten Workflow. **a-checks erstes Netz-Gate** — und darum
  ausdrücklich **nicht** im `gates`-Aggregat: der Scan braucht Netz für die Vuln-Datenbank, und
  das ist hier der **Zweck**, nicht ein Zugeständnis; `gates` bleibt hermetisch. Über rot
  entscheiden **nur behebbare** CRITICAL/HIGH — ein Nachtlauf, der an unbehebbaren
  Basis-Image-CVEs rot wird, ist in zwei Wochen ein weggeklicktes Abzeichen. Der Erstlauf fand
  **neun** behebbare HIGH im publizierten Image, während `make gates` über denselben Baum grün war.

### Fixed

- **Neun bekannte HIGH-Schwachstellen der Go-`stdlib` behoben** (slice-125). Die Toolchain steht
  auf `1.27.0` (Tag **und** Basis-Image-Digest gemeinsam gehoben); das neu gebaute Image trägt
  `stdlib v1.27.0` und **null** behebbare CRITICAL/HIGH — gegenüber `v1.26.4` mit neun. Gemessen
  mit demselben Trivy-Pin, gegen das exportierte Image (der Scanner liest sonst aus der Registry
  und kann lokale Bilder nicht sehen).

### Changed

- **Lint-Pin auf `v2.13.2`** (slice-126), Version und Digest gemeinsam gehoben; `make lint` läuft
  über den unveränderten Bestand grün.

- **doc-check-Tooling (`d-check.mk`): Pin des Schwester-Tools von `v0.51.1` auf `v0.69.0`**
  (slice-115, slice-080, slice-120). Das Fragment ist bei jedem Schritt **neu erzeugt**, nicht
  umgepinnt: die Einzelmodul-Targets führen eine geschlossene Verbots-Liste gegen eine **offene**
  Modul-Menge, und jedes stromaufwärts hinzugekommene Modul liefe sonst still in fünf Targets mit,
  die per Vertrag genau eines fahren. Dev-Tooling, netzlos, read-only.

### Harness (nicht anwender-sichtbar)

Diese Einträge berühren keinen Vertrag des Werkzeugs, ändern aber, woran seine Entwicklung
gemessen wird — sie stehen hier, damit ein Leser der Historie sie nicht im `git log` suchen muss.

- **Die vier Eigenbau-Sensoren aus slice-080 sind vollständig durch `d-check`-Module abgelöst**
  (slice-080, slice-120): `verify-slice-form`, `verify-slice-links`, `verify-ac-form` und die
  strukturelle Hälfte von `verify-closure-notes` — zusammen **653 Zeilen** Shell, jede mit
  Paritäts-Mutations-Beleg in beide Richtungen vor dem Entfernen. Was lokal blieb, heißt jetzt
  nach dem, was es tut (`verify-risiko-ausgaenge`).
- **`make slice-mv`** (slice-118): der Lifecycle-Wechsel zieht die Verweise **auf** die bewegte
  Datei selbst nach — repo-weit, in beiden vorkommenden Formen.
- **`doc-planning` und `doc-complete` prüfen wieder etwas** (slice-122, slice-123): das erste lief
  ohne Konfigurationsblock und meldete grün, das zweite war advisory und lief nie. Beide hängen
  jetzt in einem Aggregat.
- **Skill `cr-text-reviewer`** (slice-119): Belegbarkeit eines CR-Textes, bevor er ein fremdes
  Repo erreicht.

## [0.17.0] - 2026-08-09

### Changed

- **BREAKING: `--print-mk` gibt einen Platzhalter statt eines Digests aus (`ADR-0030`,
  `SPEC-DIST-001` 0.27.0, slice-083).** Das erzeugte Fragment trug bisher einen konkreten
  `A_CHECK_IMAGE`-Digest — zwangsläufig den des **Vorgänger**-Release, weil das Binary den Digest
  des Image, in dem es läuft, nicht kennen kann (er entsteht erst beim Push). Der Wert sah
  autoritativ aus und war falsch; **bei einem Konsumenten hat das einen realen Fehlpin verursacht.**
  Jetzt steht dort `ghcr.io/pt9912/a-check@sha256:SETZE-HIER-DEN-RELEASE-DIGEST-EIN` — bewusst
  **kein gültiger Image-Verweis**, sodass eine unveränderte Übernahme sichtbar abbricht, statt still
  ein fremdes Release zu ziehen. **Migration:** nach `--print-mk` den Digest des Release eintragen,
  aus dem das Fragment stammt (Release-Notes oder
  `docker image inspect --format '{{index .RepoDigests 0}}' <image>:<tag>`). Die **committete**
  `a-check.mk` dieses Repos trägt weiterhin den echten Digest; die Fragment-Paritäts-Prüfung in
  `tools/image-test.sh` vergleicht seit diesem Release alles **außer** der Pin-Zeile.
- **`--print-mk` ruft die Container-Runtime über `$(DOCKER)` (slice-082).** Das Fragment setzte
  wörtlich `docker` ein; ein Repo mit einer `DOCKER`-Indirektion (podman, nerdctl, ein Wrapper)
  fuhr damit die Hälfte seiner Targets anders als die andere. Jetzt steht `DOCKER ?= docker` im
  Kopf und alle Rezepte rufen `$(DOCKER)`. **Reihenfolge beachten:** `?=` greift nur, wenn `DOCKER`
  noch nicht belegt ist — eine eigene Runtime gehört **vor** das `include` oder wird hart mit `=`
  gesetzt.
- **BREAKING: `forbidden_constructs` bricht fail-closed statt still zu wirken (`ADR-0033`,
  `SPEC-CONF-001` 0.30.0, slice-086).** Der Block wurde bisher **ungeprüft** durchgereicht und hatte
  **vier** stille Ausgänge, die alle mit Exit 0 endeten: (a) die genannte Schicht existiert **nicht**
  in `layers` (Tippfehler), (b) ihre effektive Rolle ist **nicht `port`**, (c) ein **leeres Muster**,
  (d) eine **leere Musterliste**. Alle vier sind jetzt **Exit 2** mit einer Meldung, die den Grund
  nennt; Schicht-Schlüssel werden sortiert geprüft, damit bei mehreren Fehlern stets derselbe zuerst
  erscheint. Das schließt dieselbe falsch-grüne Klasse, die `languages`, `tech.adapter` und
  `constructs` längst laut abweisen. **Auslöser:** ein realer Einsatz mit sechs Schichten und einem
  Include-Muster → **0 Befunde** bei vorhandenem Verstoß. **Migration:** Einträge auf
  Nicht-`port`-Schichten wirkten nie — sie sind zu entfernen; `constructs` ist das **Gegenstück**
  (zonen-gebunden, scan-weit), **kein** Ersatz für eine Schicht-Blacklist. Gemessen: von sieben
  lokalen Konsumenten-Konfigurationen nutzt **keine** den Block. Die Bindung an `role: port` bleibt —
  sie löst `AC-FA-RULE-004` („Port-Disziplin") ein; eine Ausweitung wäre eine Lastenheft-Änderung
  und bleibt einem eigenen Slice vorbehalten.

### Documentation

- **Heuristik-Grenzen im Benutzerhandbuch, wo Konsumenten lesen (slice-084).** §6 („a-check findet
  nichts, obwohl Verstöße erwartet werden") führt jetzt die Import-Formen auf, die die
  text-heuristische Extraktion **nicht** greift: mehrere Direktiven auf einer Zeile (`import a, b`,
  `using A; using B;` — nur die erste zählt), relative Python-Importe, kompaktes TypeScript ohne
  Whitespace, import-ähnliche Zeilen in Strings/Docstrings. Die vollständige Liste stand bisher nur
  im Lastenheft; hier stehen die, die beim Konfigurieren auffallen. Zwei davon meldet a-check seit
  diesem Release zusätzlich zur Laufzeit (Grenz-Diagnose).

### Added

- **Auflösungs-Diagnose für die blinde Konfiguration (`ADR-0032`, `SPEC-CLI-001` 0.29.0,
  slice-085):** löst im **gesamten Scan** kein einziges extrahiertes Symbol auf eine Schicht auf,
  obwohl Symbole extrahiert wurden, nennt a-check je Schicht mit Symbolen eine Zeile —
  `Schicht <name>: N Datei(en), 0 von M Import-Symbolen lösen auf eine Schicht auf`. Das deckt die
  gefährlichste Konfiguration ab, die das Werkzeug zulässt: **alle Dateien in Schichten, alle
  Symbole extrahiert, und trotzdem wird keine Kante beurteilt**, weil jedes Ziel über den
  fail-open-Pfad als repo-extern gilt. Gemessener Auslöser: ein Mono-Scan mit sprach-präfixierten
  Globs (`go/internal/ui/**`) meldete 0 Befunde, obwohl ein Verstoß eingebaut war — Go-Importe
  tragen den Modulpfad, in dem das Präfix nicht vorkommt. **Die Auslösung ist repo-weit, nicht je
  Schicht:** eine einzelne Schicht ohne auflösende Symbole ist legitim (ein abhängigkeitsfreier
  Kern importiert nur die Standardbibliothek) und von kaputter Auflösung nicht zu unterscheiden.
  Daraus folgt ausdrücklich, dass der **Teil**ausfall — eine von mehreren Schichten falsch
  aufgelöst — **still bleibt**. Schichten ohne Symbole werden nicht genannt, `composition_root`
  zählt nicht; **Exit-Code unberührt**, Meldung auch bei null Befunden, stabil nach Schichtnamen
  sortiert.

- **Grenz-Diagnose für nicht beurteilbare Import-Zeilen (`ADR-0031`, `SPEC-CLI-001` 0.28.0,
  slice-081):** ein Scan weist jetzt auf stderr — nach der Abdeckungs-Diagnose — die Import-Zeilen
  als `pfad:zeile: form` aus, deren **Schreibweise** per Konstruktion zu keiner prüfbaren Kante
  führt. Zwei Klassen: (1) **nicht extrahiert** — relativer Python-Import (`from . import x`) und
  zweite Direktive auf derselben Zeile (`import a, b`, `using A; using B;`); (2) **extrahiert,
  aber strukturell unauflösbar** — ein `./`/`../`-Pfad unter einem `resolution`-Modus, der nicht
  `relative` ist (unter `relative` bleibt dieselbe Zeile still). Bisher stand diese bewusste
  Grenze (`AC-QA-02`) nur in der Doku; am geprüften Baum sagte a-check nichts, und ein Konsument
  musste je Sprach-Skelett von Hand einen Verstoß einbauen, um seine blinden Stellen zu finden.
  **Der Exit-Code bleibt unberührt** (advisory), und die Meldung erscheint **gerade auch bei null
  Befunden** — dort trennt sie „sauber" von „nicht angesehen". Ein Symbol, das nur im konkreten
  Baum kein Ziel findet, wird **nicht** gemeldet: das ist von repo-externem Code nicht
  unterscheidbar. Stabil nach (Pfad, Zeile) sortiert, ab zehn Zeilen gekürzt **mit ausgewiesener
  Restzahl**; ein Baum ohne solche Zeilen erzeugt **keine** Ausgabe. Die Befundmenge selbst bleibt
  unverändert — die Diagnose fasst die Regel-Auswertung nicht an.

## [0.16.0] - 2026-07-25

### Added

- **Abdeckungs-Diagnose für schichtlose Dateien (`ADR-0029`, `SPEC-CLI-001` 0.26.0, slice-043):** ein
  Scan nennt jetzt auf stderr — nach der Zusammenfassung — die gescannten Dateien, die in **keinem**
  `layers`-Glob liegen und damit **keiner Schicht-Regel** unterliegen. Bisher war diese bewusste
  fail-open-Grenze (`AC-QA-02`) unsichtbar: ein grünes Gate über einem teilweise ungeprüften Baum
  sah aus wie eines über einem geprüften. **Der Exit-Code bleibt unberührt** (advisory);
  vollständige Abdeckung erzeugt **keine** Ausgabe — die Meldung ist Signal, nicht Rauschen
  (verifiziert: sechs von sieben lokalen Konsumenten-Konfigurationen bleiben diagnose-frei).
  `composition_root`-Dateien zählen nicht, `exclude`-Dateien sind nie im Scan; gezählt wird nur die
  **Quell**-Seite (ein Import-**Ziel** ohne Schicht ist von repo-externem Code nicht unterscheidbar).
  Pfade stabil sortiert, ab zehn Dateien gekürzt **mit ausgewiesener Restzahl**. Eine Opt-in-Strenge
  (`strict_coverage` ⇒ Exit 1) ist ausdrücklich **vertagt**. Abhilfe beim Konsumenten: Schicht in
  `layers` deklarieren oder Datei in `exclude` aufnehmen.

- **Roh-Text-Konstrukt-Monopol `constructs` / Regel `construct-leak` (`AC-FA-RULE-011`, `ADR-0027`,
  `SPEC-CONF-001`/`SPEC-RULE-001`/`SPEC-EXTRACT-001` 0.24.0, slice-042):** ein neuer optionaler
  `constructs`-Block hebt die bewährte `tech`-Scoping-Mechanik — Zone als Pfad **oder** Pfad-Liste,
  `match: substring|regex` (RE2), `composition_root: allow|forbid` — von **extrahierten
  Import-Symbolen** auf **Roh-Quelltext**: das Muster darf nur in seiner Zone vorkommen, jedes
  Vorkommen außerhalb ist ein Befund `construct-leak` (Exit 1). Damit sind Invarianten gatebar, die an
  einem Konstrukt **ohne Import-Zeile** hängen — der Auslöser ist das `dlopen`/`dlsym`/`dlclose`-
  **Aufruf**-Monopol eines C++-Konsumenten, das bisher als `grep`-Skript im Konsumenten-Repo lebte.
  Die Prüfung ist **scan-weit** (auch Dateien in keinem `layers`-Glob; `exclude` greift davor) und
  läuft auf der **kommentar-bereinigten** Quelle — ein Treffer nur im Kommentar meldet nicht, eine
  ausgewiesene Divergenz zur `grep`-Referenz. Fail-closed beim Laden (leeres/fehlendes
  `pattern`/`adapter`, unbekanntes `match`/`composition_root`, ungültige Regex → Exit 2); **opt-in**:
  ohne Block ändert sich nichts. Verifiziert per Paritätsprobe gegen die `grep`-Referenz und per
  Fitness-Probe am realen Konsumenten-Baum (injizierter Aufruf gefangen, Zone grün); die vier lokalen
  Bestandskonsumenten bleiben bei 0 Befunden.

### Fixed

- **Kein leerer Quell-Schicht-Name mehr im `wrong-direction`-Befund (slice-043):** importierte eine
  gescannte Datei **ohne** Schicht eine deklarierte Schicht, rendete die Meldung ein Loch
  (`wrong-direction:  -> ui`). Sie weist die Quelle jetzt als `(ohne Schicht)` aus — das
  quell-seitige Symptom derselben Abdeckungs-Lücke, die die neue Diagnose meldet.

- **Kein Fehlbefund mehr bei unauflösbarem Ziel-Glob (`ADR-0028`, `SPEC-RULE-001` 0.25.0, slice-044):**
  ein Layer-Glob mit **Wildcard in der Mitte** (`…/application/**/ports/**`) kann als Import-**Ziel**
  nicht auflösen; der Kandidat fiel bisher auf das nächst-passende, **umschließende** Glob zurück.
  Folge war ein **Falsch-Positiv** — ein Adapter, der über eine **deklarierte** `adapter → ports`-Kante
  einen verschachtelten Port importiert, wurde als `wrong-direction: adapter -> application` gemeldet.
  Besonders teuer, weil die naheliegende Reparatur (die falsche Kante deklarieren) danach **echte**
  Verstöße dauerhaft verdeckt hätte. Jetzt wird die Zuordnung **zurückgezogen**: das Ziel gilt als
  **extern** (kein Befund), nie als die umschließende Schicht. Der Rückzug ist eng gefasst — literaler
  **Kopf** *und* **Tail-Marker** des anderen Globs müssen im Kandidaten vorkommen und der Kopf
  mindestens so spezifisch sein wie der gewählte Präfix; ohne Tail-Marker bleibt alles wie bisher.
  Die Datei→Schicht-Zuordnung (Quell-Seite) ist unberührt: Port-Dateien unter solchen Globs bleiben
  voll geprüft. **Inert für den Bestand** — b-cad, d-check, d-migrate, m-trace, belief-agent und das
  HexSlice-Beispiel bleiben unverändert bei 0 Befunden (keiner nutzt Innen-Wildcards).

### Changed

- **Befund-Sortierung ist jetzt eine Totalordnung (`AC-QA-01`, `SPEC-DET-001`, slice-042):** neben
  Pfad, Zeile und Regelname entscheidet zuletzt die **Meldung**. Eine Datei-Zeile kann mehrere Befunde
  **derselben** Regel tragen (zwei `constructs`- oder zwei `forbidden_constructs`-Muster); ohne den
  letzten Schlüssel hing deren Reihenfolge an der internen Eingabe-Ordnung. Die Lücke bestand latent
  bereits vor `constructs`.

- **`--print-graph`-Legende lesbarer (slice-041):** der Legenden-Knoten listet die kategorischen Regeln
  und Stil-Hinweise jetzt **je eine pro Zeile** (statt einer langen, mitten im Wort umbrechenden Zeile)
  und wickelt den Text in ein `<div style='text-align:left'>` für **linksbündige** Ausrichtung, wo der
  Renderer inline-Styles zulässt (sonst harmlos zentriert). Reine Präsentation — gleiche Inhalte,
  deterministisch, kein Vertrags-/Spec-Bump.

## [0.15.0] - 2026-07-24

### Added

- **HexSlice Vertical-Slice-Regeln `lateral-slice` + `port-locality` (`AC-FA-RULE-009`/`AC-FA-RULE-010`,
  `ADR-0026`, `SPEC-RULE-001` 0.22.0, slice-039):** zwei neue kategorische Regeln gaten die
  **Vertical-Slice-Achse** von HexSlice über das bestehende Rollenmodell. `lateral-slice` meldet, wenn
  eine `app`-Datei eine **fremde Use-Case-Slice derselben `app`-Schicht** importiert (Slices = per-Glob-
  Untereinheiten *einer* Schicht; getrennte `app`-Layer bleiben edge-regiert). `port-locality` meldet,
  wenn eine `app`-Datei einen **im Application-Baum geschachtelten** Port außerhalb dessen pfad-
  abgeleiteten Scope-Verzeichnisses importiert (use-case-lokal ⊂ business-area ⊂ app-weit; nur
  `app`-Importeure, Adapter-Implementierung nicht erfasst). Beide sind **opt-in** über saubere
  Präfix-Globs und lassen klassisch-hexagonale Configs (Geschwister-Ports, Sub-Layer mit Kante)
  unberührt — verifiziert gegen b-cad/d-check/d-migrate (0 Befunde). Benutzerhandbuch §3.7 zeigt die
  Einrichtung als Arbeitsanleitung.
- **`--print-graph`-Legende nennt alle fünf kategorischen Regeln (`AC-FA-CLI-002`, `SPEC-CLI-002` 0.23.0,
  slice-040):** die Mermaid-Legende führt zusätzlich `lateral-slice` und `port-locality` (reine
  Legenden-Notiz, keine gezeichnete Kante).

### Fixed

- **Layer-Tie-Break folgt der Deklarationsreihenfolge (`ADR-0013`-Konformität, slice-038):** bei
  Literal-Präfix-**Gleichstand** zweier `layers`-Globs entschied faktisch die alphabetische Reihenfolge
  statt der dokumentierten „zuerst deklarierten" Schicht — `layers` wurde als Map dekodiert und
  alphabetisch sortiert. Der Decode erhält jetzt die **Dokumentreihenfolge** (`decodeLayers` über eine
  rohe `yaml.Node`); zwei fail-closed-Prüfungen, die der Map-Decode gratis lieferte (Duplikat-Schlüssel,
  Nicht-Mapping-`layers`), sind explizit rekonstruiert. Kein neuer Vertrag/ADR/Lastenheft-Bump.

## [0.14.0] - 2026-07-23

### Fixed

- **`exclude` beschneidet den Verzeichnis-Walk (`ADR-0025`, `SPEC-EXTRACT-001` 0.21.0, slice-035):**
  `exclude` filterte bisher nur einzelne Dateien — der Scan-Walk stieg trotzdem in jeden Ordner ab.
  Ein ausgeschlossener, aber **unlesbarer** Teilbaum (z. B. ein Trivy-Cache unter `.security/**`)
  brach den Scan mit Exit 2 ab, obwohl `.security/**` in `exclude` stand. Jetzt wird ein Verzeichnis,
  dessen ganzer Teilbaum von einem rekursiven Muster (`**` oder `<präfix>/**`) gedeckt ist, **gar nicht
  erst betreten** (Prune vor dem Lesen des Ordnerinhalts) — der Abbruch entfällt, große Fremdcode-
  Teilbäume (`**/node_modules/**`, `**/dist/**`) werden übersprungen statt durchlaufen. Der Prune ist
  **beweisbar output-äquivalent** zum Datei-Ausschluss: nur teilbaum-deckende Muster prunen (ein
  Teil-Muster wie `src/*` prunt **nicht**, sonst gingen nicht ausgeschlossene Dateien still verloren);
  ein **nicht** ausgeschlossener unlesbarer Ordner bricht weiterhin fail-closed ab. Realisiert die
  Verzeichnis-Absicht von `ADR-0018`; kein Lastenheft-Bump (Schärfung des Wie).

## [0.13.0] - 2026-07-09

### Added

- **`--print-graph`: Architektur-Graph als Mermaid (`AC-FA-CLI-002` 0.19.0, `ADR-0024`,
  `SPEC-CLI-002`, slice-032):** `a-check --print-graph [pfad]` rendert die in `.a-check.yml`
  **deklarierte** Architektur als Mermaid-`flowchart` auf stdout — ein Knoten je Schicht (nach
  effektiver Rolle gefärbt), eine Kante je `edges`-Eintrag, eine gestrichelte Kante je `allow`-Eintrag,
  `composition_root`/`adapter_sink` als isolierte Notizknoten, implizite Regeln als Legende.
  **Read-only, kein Scan, deterministisch** (byte-identische Ausgabe; stabile interne Knoten-IDs +
  Escaping-Vertrag, sodass Mermaid-heikle Layer-Namen die Syntax nicht brechen; unbekannte
  `edges`/`allow`-Endpunkte werden als Dangling-Knoten sichtbar). Ladezeitiger Config-Fehler (inkl.
  unbekannter Sprache), unbekanntes Flag oder ein Restargument nach dem Pfad → Exit 2. Umsetzung: neuer
  `graph`-Präsentationsadapter (`ARC-007`) hinter dem driven Port `GraphPort`; `ExtractionPort` um einen
  validation-only `Validate`-Einstieg (kein Datei-Walk) erweitert; `core.EffectiveRole` als von
  Regel-Engine und Renderer geteilter Rollen-Resolver.
- **`a-check-graph`-`make`-Target im `a-check.mk`-Fragment (`AC-FA-DIST-001` 0.20.0, slice-033):**
  `--print-mk` liefert neben `a-check` (Scan-Gate) jetzt ein `a-check-graph`-Target, das
  `--print-graph` über dasselbe digest-gepinnte `A_CHECK_IMAGE` + netzlosen read-only-Mount ausführt
  (`make a-check-graph > architektur.mmd`) — Convenience für Konsumenten, die bereits `include a-check.mk`
  fahren; kein zweiter Digest.

## [0.12.0] - 2026-07-06

### Fixed

- **Split-Package-Auflösung (`AC-FA-CONF-001`/`AC-FA-EXTRACT-001` 0.17.0→0.18.0, slice-031,
  ADR-0023):** bei `mode: fixed-root` mit ≥ 2 `roots` löst ein importiertes **Top-Level-Symbol**,
  dessen Datei ≠ Symbolname ist (Kotlin-Extension-Funktion, zweite Klasse je Datei), jetzt über die
  **reale Top-Level-Deklaration** auf sein Modul auf — statt an einem **Split-Package** (dasselbe
  Paket real über zwei Schicht-Module) mit **Exit 2** den ganzen Scan abzubrechen. Evidenz-Rangfolge
  *deklariert > nur-Paketverzeichnis > keine*: genau ein deklarierender Root ⇒ eindeutig; real
  **deklariert** in ≥ 2 verschiedenen Schichten ⇒ Exit 2 (fail-closed); kein Deklarations-Treffer ⇒
  extern (fail-open, ebenso ein Wildcard-/Paket-Import über eine Schicht-Grenze); ein **eindeutiges**
  Paket-Verzeichnis löst rückwärtskompatibel. Das **Kotlin**-Backend liefert dafür zusätzlich die
  Top-Level-Deklarationen (übrige Backends no-op). ADR-0023 Supersedes ADR-0022. Anlass:
  d-migrate-Pilot — der `asJdbc`-Exit-2 real reproduziert und getilgt; schärft AC-QA-02.

## [0.11.0] - 2026-07-05

### Fixed

- **KMP-/Multi-Modul-Auflösung (`AC-FA-CONF-001` 0.16.0→0.17.0, slice-027, ADR-0022):** `mode:
  fixed-root` mit ≥ 2 `roots` löst den internen FQN jetzt **datei-mengen-bewusst** gegen die real
  gescannten Dateien auf (endungs-agnostisch, package==directory) statt je Root einen Phantom-
  Kandidaten am Wurzel-Präfix zu bilden. Damit **lädt und löst** die legitime disjunkte KMP-Multi-
  Modul-Config (geteiltes `package_base`, disjunkte Sub-Namespaces) korrekt — die verbotene
  `domain → application`-Kante wird gemeldet (vorher: still falsch-grün **oder** Reject des
  Ladezeit-Guards). Der statische Guard aus 0.16.0 entfällt (ADR-0022 Supersedes ADR-0020); echte
  Mehrdeutigkeit (gleicher FQN real in ≥ 2 Roots, **verschiedene** Schichten) bricht nach dem Scan
  mit Exit 2, same-layer `expect`/`actual` löst sauber. Anlass: belief-agent-KMP-Bericht; schärft
  AC-QA-02. `--print-config` dokumentiert die Multi-Modul-Resolution.

### Added

- **Release-Register `version.md` + Pin-Konsistenz-Gate (slice-018):** neues `version.md`
  (Repo-Wurzel, `#aktuell`-Anker) als *eine* Wahrheit für die aktuelle Release-Koordinate
  (Version, Datum, voller `@sha256:`-Digest). `make gate-consistency` prüft jetzt zusätzlich die
  Pin-Konsistenz: der Digest ist in `a-check.mk`, `internal/cli/cli.go`, dem README-`docker run`-
  Beispiel und `version.md#aktuell` identisch, die Version stimmt mit dem aktuellsten CHANGELOG-
  Release, und `d-check.mk` trägt eine wohlgeformte Tag/Digest-Deklaration. Jede harte Pin-Datei
  muss genau **einen** Digest tragen (fail-closed gegen einen Decoy-Zweitdigest). Ein Selbsttest
  beweist die Fitness-Function offline für alle Dimensionen — ein gedrifteter Digest/eine falsche
  Version macht `make gates` rot. README-/Handbuch-/
  `releasing.md`-Prosa verlinkt auf `version.md#aktuell` statt literaler Nummern (Opt 1). Schließt
  die stille Pin-Drift, die den stale README-`v0.2.0`-Pin am 2026-07-01 nur per Zufalls-Audit
  auffallen ließ; schärft AC-QA-03 (Reproduzierbarkeit). Netzlose Grenze (AC-QA-02): die
  Tag→Digest-Auflösung wird beim Re-Pin (online) verifiziert. d-checks tag-basierte Module
  `versions`/`pins` passen nicht auf a-checks Digest-Pins (verworfen: Opt 2).

### Changed

- **Traceability-Gate (`make trace-check`):** von `tools/trace-check.sh` (98 Zeilen bash)
  auf das d-check-Modul `commits` umgestellt (ADR-0021, slice-030) — eine Skript-Kopie
  weniger; Verhalten verifiziert gleich (ID-Pflicht, Merge-/Revert-Ausnahme, fail-closed bei
  unauflösbarer Range). Der commit-msg-Hook läuft jetzt über das digest-gepinnte Image.
  Dev-Tooling; die Traceability-**Regel** (AGENTS §5) unverändert.
- **doc-check-Tooling (`d-check.mk`):** Pin des Schwester-Tools `d-check` von **v0.35.0**
  auf **v0.37.1** gehoben (`@sha256:3bbdb19b…`, via `DCHECK_DIGEST`); `d-check.mk` verbatim
  aus `v0.37.1 --print-mk` regeneriert (alle 10 `doc-*`-Targets, in AGENTS §4 als advisory
  gelistet). Dev-Tooling, netzlos, read-only; a-checks aktive `.d-check.yml`-Module
  unverändert (slice-019).

## [0.10.0] - 2026-07-04

Lastenheft/Spezifikation 0.15.0 → 0.16.0 (slice-026; ADR-0020, belief-agent-KMP-Evidenz)
— fail-closed-Guard gegen mehrdeutige Mehr-Wurzel-Auflösung; bringt den Guard ins Image.

### Added

- **`AC-FA-CONF-001` (0.15.0→0.16.0):** fail-closed-Guard gegen **mehrdeutige
  Mehr-Wurzel-Auflösung** — `mode: fixed-root` mit ≥ 2 `roots`, von denen zwei Roots je
  eine andere Schicht **erzwingen** (die Schicht, in die ein Root allein am Wurzel-Präfix
  auflöst — längster passender Glob-Präfix, exakt wie die Import-Auflösung), bricht mit
  Exit 2 statt still falsch-grün. Anlass: belief-agent-Bericht — KMP (`commonMain`/`jvmMain`
  teilen `package_base`) bei flachen Source-Set-Globs fing die illegale `core → adapter`-
  Kante nicht (Phantom-Kandidaten Root × Paketpfad; die Zuordnung entschied der längste
  Präfix statt das Symbol). Meldung nennt Roots + Schichten + Rezept (paket-spezifische
  Globs tiefer als die Roots). Verschachtelte Schichten, unter denen beide Roots dieselbe
  Schicht erzwingen, laden unverändert; die **asymmetrische** Phantom-Form (nur ein Root
  erzwingt eine Schicht) bleibt dokumentierte Grenze (`AC-QA-02`). Stufe 2
  (datei-mengen-bewusste Auflösung) gated als slice-027.

### Changed

- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.10.0**-Digest
  `@sha256:0932cb1d…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.9.0] - 2026-07-04

Lastenheft/Spezifikation 0.14.0 → 0.15.0 (slice-024; ADR-0019, b-cad-Pilot-Evidenz)
— dieses Release bringt die Root-Sub-Einheit ins Image und entsperrt den
b-cad-Pilot-Schnitt (M3).

### Changed

- **`AC-FA-RULE-002` (0.14.0→0.15.0):** `lateral-adapter`-Sub-Einheiten präzisiert —
  **Blatt-Klassifikation**: ein datei-förmiges Blatt (`.`) direkt im Layer-**Root**
  gehört zur Root-Sub-Einheit (Sub-Einheiten sind **Verzeichnisse**, keine
  Dateinamen), ein verzeichnis-förmiges Blatt (Go-Paket-Pfad) **ist** die
  Sub-Einheit; Root↔Root same-layer meldet nicht mehr, Root↔Unterverzeichnis,
  Cross-Paket und Cross-Layer unverändert kategorisch. Bewusste Gate-Lockerung per
  ADR-0019: die b-cad-Vollrichtungs-Config erzeugte 40 Falsch-Positive der Klasse
  `x.cpp → x.h` bei 0 echten Verstößen; pro-Adapter-Layer (Voraussetzung der
  `direction`-Modellierung) sind damit falsch-positiv-frei. Endungslose
  Datei-Specifier (TS `./b`) bleiben dokumentierte Grenze (`AC-QA-02`).
- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.9.0**-Digest
  `@sha256:0378211f…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.8.0] - 2026-07-03

Spezifikation 0.13.0 → 0.14.0 (folgt dem Lastenheft-CR 0.14.0, **CR d-check-Pilot**,
slice-023; ADR-0018): die drei Deltas, auf die d-check seine `arch-check`-Ablösung
als Vorbedingung gestellt hat — dieses Release entsperrt den dortigen Umbau.

### Added

- **`AC-FA-RULE-003`/`AC-FA-CONF-001` (0.13.0→0.14.0):** `tech.adapter` auch als
  Pfad-**Liste** — das Symbol ist in **jedem** gelisteten Adapter erlaubt (leere
  Liste/leerer Eintrag → Exit 2; der nicht-leere Skalar bleibt byte-identisch); die
  `tech-leak`-Meldung nennt alle gelisteten Adapter in Deklarationsreihenfolge.
  **Fail-closed-Härtung:** ein leerer oder **fehlender** `tech.adapter` bricht jetzt
  mit Exit 2 — vor 0.14.0 war er ein **stiller Never-Leak-Eintrag** (das Muster
  meldete nie; `AC-QA-02`-Ethos wie beim leeren `resolution`-Root).
- **`AC-FA-RULE-003`/`AC-FA-CONF-001` (0.14.0):** `composition_root: allow|forbid`
  je `tech`-Eintrag (Default `allow` = bisheriges Verhalten): `forbid` schaltet nur
  die `tech-leak`-Ausnahme der Composition Root für diesen Eintrag ab — die
  Schicht-Regel-Ausnahme des Verdrahtungspunkts bleibt; anderer Wert → Exit 2.
- **`AC-FA-CONF-001` (0.14.0):** optionaler **`exclude`**-Block (ADR-0018) —
  Top-Level-Datei-Globs relativ zur Scan-Wurzel; Treffer fallen **vor** der
  Extraktion vollständig vom Scan (auch `forbidden_constructs`); leerer Glob →
  Exit 2; ohne Block byte-identisch. Evidenz: d-check (`**/*_test.go`) + m-trace
  (`node_modules/` je Workspace, `dist/`, `*.d.ts`-Suffix-Falle).

### Changed

- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.8.0**-Digest
  `@sha256:a1c9c4d6…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.7.0] - 2026-07-03

Lastenheft/Spezifikation 0.12.0 → 0.13.0: **TypeScript-Backend** plus der bislang
reservierte **`relative`-Auflösungs-Modus** (ADR-0017, erweitert ADR-0016); slice-022.
Bringt beides ins veröffentlichte Image.

### Added

- **`AC-FA-EXTRACT-001` (Lastenheft/Spezifikation 0.12.0→0.13.0):** achtes Sprach-Backend
  **TypeScript** (`languages`-Schlüssel `typescript`) — ES-Module-Formen → Modul-Specifier
  in `'…'`/`"…"` (Semikolon optional/ASI): `import … from` (inkl. `import type`),
  Seiteneffekt-Import, Re-Exports `export … from`, `import X = require(…)` sowie die
  Fortsetzungszeile `} from '…'` mehrzeilig (Prettier-)umbrochener Imports; der Mittelteil
  ist auf Import-Clause-Zeichen beschränkt — Ausdrucks-Zeilen (`knex.from('users')`,
  dynamisches `import()`/`require()`) matchen nie (`AC-QA-02`-Grenze).
- **`AC-FA-CONF-001` (0.12.0→0.13.0):** `resolution.mode: relative` (ADR-0017) — Specifier
  `.`/`..`/`./…`/`../…` lösen lexikalisch gegen das Verzeichnis der importierenden Datei auf
  (Quellpfad-Threading bis `targetLayer`); Bare-Imports und Wurzel-Escapes liefern eine
  **leere** Kandidatenmenge (kein Geister-Match); `roots`/`package_base` bei `relative` →
  Exit 2; nur noch `namespace` reserviert.

### Changed

- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.7.0**-Digest
  `@sha256:41eb368e…` gehoben (AC-QA-03, ADR-0004/ADR-0007).
- **`lateral-adapter`** prüft Sub-Einheit und `adapter_sink` auf dem gemäß `resolution`
  **normalisierten Ziel-Kandidaten** statt am Roh-Symbol (Review-Fix slice-022; `path`-Modus
  verhaltens-identisch — unter `resolution`-Modi `adapter_sink` als Pfad-Fragment schreiben).

## [0.6.0] - 2026-07-02

Sprach-Backend seit `v0.5.0`; Lastenheft/Spezifikation 0.11.0 → 0.12.0.
Bringt das **C#-Backend** (`using`-Direktiven) ins veröffentlichte Image; die
Schicht-Auflösung nutzt den bestehenden `resolution`-Block (`fixed-root`-Rezept).

### Added

- **`AC-FA-EXTRACT-001` (Lastenheft/Spezifikation 0.11.0→0.12.0):** siebtes Sprach-Backend
  **C#** (`languages`-Schlüssel `csharp`) — `using`-**Direktiven** → gepunkteter Namespace
  (`global`/`static` übersprungen, Alias-Form liefert ihr **Ziel**); das Pflicht-`;` direkt nach
  dem Namen schließt `using`-**Statements** (`using var …`, `using (…)`) kategorisch aus.
  Schicht-Auflösung über den `fixed-root`-Modus unter der .NET-Konvention Namespace==Verzeichnis
  (`AC-QA-02`-Grenze; frei deklarierte Namespaces bleiben unaufgelöst — der reservierte
  `namespace`-Modus/Index bleibt Exit 2, eigener Folge-Slice). slice-021.

### Changed

- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.6.0**-Digest
  `@sha256:b349a150…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.5.0] - 2026-07-02

Sprach-Backend + Import-Auflösung seit `v0.4.0`; Lastenheft/Spezifikation 0.8.0 → 0.11.0.
Bringt das **Python-Backend** und den sprach-parametrischen **`resolution`-Block**
(fixed-root/dotted, Mono-Repo-tauglich) ins veröffentlichte Image; unbekannte
`languages`-Schlüssel brechen jetzt mit Exit 2 statt still falsch-grün.

### Added

- **`AC-FA-EXTRACT-001` (Lastenheft/Spezifikation 0.10.0→0.11.0):** sechstes Sprach-Backend
  **Python** — `import a.b.c` (inkl. Alias) und `from a.b import c` → gepunkteter Modulpfad;
  Schicht-Auflösung über den bereits gelieferten `fixed-root`-Modus (Rezept `package_base` =
  Top-Package + `roots`, dokumentiert im Benutzerhandbuch §4). Relative Importe (`from .`) werden
  nicht extrahiert — Signal des reservierten `relative`-Modus, dokumentierte Grenze (`AC-QA-02`).
  Python wird **nicht** C-Kommentar-gestrippt (`prepSource`, Review-Befund: eine `/*`-Bytefolge in
  einem Python-String-Literal wie `"**/*.py"` hätte sonst echte Folge-Imports verschluckt —
  falsch-grün). Benutzerhandbuch-Currency: `resolution`-Block (slice-015) dort nachdokumentiert;
  „unbekannte Sprache wird ignoriert" auf das Exit-2-Verhalten (0.9.0) richtiggestellt. slice-020.
- **`AC-FA-CONF-001` (Lastenheft/Spezifikation 0.9.0→0.10.0):** optionaler `resolution`-Block — Map
  **Sprache → `{mode, roots, package_base}`** (`mode ∈ {path, fixed-root}`; `relative`/`namespace`
  reserviert → Exit 2). Löst gepunktete (JVM/Python) und `src`-gewurzelte (C++) Importe **pro Sprache**
  auf ihre Schicht auf (Mono-Repo-tauglich) — Sprach-Threading via `FileImports.Language`; `.`→`/` an
  `package_base` gebunden (Pfad-Sprachen behalten `.`-Endungen); Grenze Paket==Verzeichnis. Default
  (ohne Block) unverändert, rückwärtskompatibel. Prerequisit fürs Python-Backend. ADR-0016 (erweitert
  ADR-0014); slice-015.
- **`AC-FA-CONF-001` (Lastenheft/Spezifikation 0.8.0→0.9.0):** ein `languages`-Schlüssel außerhalb der
  unterstützten Backends (`cpp`/`go`/`rust`/`kotlin`/`java`) bricht mit **Exit 2** ab statt still nichts
  zu extrahieren (falsch-grün); Backend-Registry als Single Source. slice-017.

### Changed

- **doc-check-Pin** (Schwester-Tool `d-check`) von v0.24.0 auf **v0.35.0** digest-gepinnt (`@sha256:9d7b23ac…`);
  Gate-Tooling, netzlos, a-checks aktive Module unverändert.
- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.5.0**-Digest
  `@sha256:81951e61…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.4.0] - 2026-07-01

Regel-Engine-Schärfung + Sprach-Backend seit `v0.3.0`; Lastenheft/Spezifikation 0.6.0 → 0.8.0.
Bringt `match: regex` (b-cad-Regel E) und das Java-Backend ins veröffentlichte Image.

### Added

- **`AC-FA-RULE-003`/`AC-FA-CONF-001` (Lastenheft/Spezifikation 0.7.0→0.8.0):** `tech`-Muster
  optional als **RE2-Regex** — `match: substring|regex` je Eintrag (Default `substring`,
  rückwärtskompatibel/byte-identisch ohne `match`). Macht ein nur als Muster fassbares Framework
  wie Qt (`Q[A-Za-z]`) ausdrückbar (schließt die letzte Lücke zum b-cad-`arch-check.sh`-Ersatz,
  Regel E). Mehrfach-Treffer lösen in **Deklarationsreihenfolge** (Erst-Treffer) — die Spec-Aussage
  „längster Präfix" galt für `tech` nie und ist richtiggestellt. Unbekanntes `match`/nicht
  kompilierbare Regex → Exit 2. ADR-0015; welle-05/-06 (b-cad-Pilot); slice-016.
- **`AC-FA-EXTRACT-001` (Lastenheft 0.6.0→0.7.0):** fünftes Sprach-Backend **Java**
  (`languages`-Schlüssel `java`; `import …;` inkl. `import static …;` — das `static`
  übersprungen, `;` ignoriert, Wildcard heuristisch). Text-heuristisch wie die übrigen
  Backends, innerhalb ADR-0002 (kein neuer ADR); getrieben vom Konsumenten-Bedarf
  (belief-agent). welle-06; slice-014.

### Changed

- **doc-check-Pin** (Schwester-Tool `d-check`) von **v0.24.0** auf **v0.35.0**
  (`@sha256:9d7b23ac…`) gehoben — Gate-Tooling, netzlos; a-checks aktive Module unverändert.
- **Selbst-Pin** (`--print-mk`/`a-check.mk`/`cli.go`-`aCheckImage`) auf den **v0.4.0**-Digest
  `@sha256:b0d6e33c…` gehoben (AC-QA-03, ADR-0004/ADR-0007).

## [0.3.0] - 2026-06-23

Dritte Welle: `welle-10b/b2b` — Driving/Driven-Port-Richtung + `LayerOf`-Angleichung an
`targetLayer`. Lastenheft/Spezifikation 0.5.0 → 0.6.0; **sieben** Regeln.

### Added

- **`AC-FA-RULE-008` (Lastenheft 0.5.0→0.6.0):** Driving/Driven-Port-Richtung —
  optionale Schicht-`direction` (`driving`/`driven`), **orthogonal** zur Rolle; neue
  Regel `port-direction-mismatch` (ein Adapter spricht nur Ports **seiner** Richtung),
  **kategorisch** (über `edges`/`allow` nicht aufhebbar). Ohne `direction` keine Prüfung
  (rückwärtskompatibel). `layers`-Objektform um `direction` (und das in 0.5.0 fehlende
  `app`) erweitert. ADR-0012; slice-012.

### Changed

- **`LayerOf` (ADR-0013):** die Schicht-Zuordnung einer Datei nimmt den spezifischsten/
  längsten **literalen** Glob-Präfix (`litPrefixLen`, Angleichung an `targetLayer`) statt
  des Erst-Treffers — Verhaltensänderung nur bei verschachtelten Schicht-Globs. slice-012.
- `--print-mk`/`a-check.mk` und der `aCheckImage`-Default sind auf den
  v0.2.0-Release **digest-gepinnt** (`ghcr.io/pt9912/a-check@sha256:4132a7af…`) —
  Pin-Hebung nach dem Release (AC-QA-03, ADR-0004/ADR-0007).

## [0.2.0] - 2026-06-22

Zweite Welle: das Regel-Modell dispatcht über Layer-**Rollen** statt -Namen und ist
auf vier Schichten (`domain`/`app`/`port`/`adapter`) ausgebaut; Ports dürfen
Domänentypen referenzieren. Lastenheft 0.1.0 → 0.5.0.

### Added

- **`AC-FA-RULE-006` (Lastenheft 0.2.0→0.4.0):** Schicht-**Rollen** — die
  Reinheits-Regeln dispatchen über eine Layer-Rolle (`domain`/`port`/`adapter`, aus
  `role:` oder Namens-Inferenz) statt über die Namen `core`/`ports`/`adapters`; fremd
  benannte Schichten sind voll prüfbar. `layers`-Eintrag als Glob-Liste **oder**
  `{globs, role}`; `lateral-adapter` cross-layer + kategorisch. ADR-0009; b1 (ADR-0010)
  macht `adapterSeg`/`targetLayer` vollständig namensunabhängig (längster,
  segment-bewusster Präfix). welle-10a/b1.
- **`AC-FA-RULE-007` (Lastenheft 0.4.0→0.5.0):** neue Schicht-Rolle `app`
  (Application-/Use-Case-Schicht) — darf `domain`+`port` referenzieren, aber keinen
  Adapter/Tech: neuer Befund `app-impurity`. Zugleich `domain` verschärft (Import auf
  `app`/`port`/`adapter`/Tech ⇒ `core-impurity`, kategorisch — „Domäne kennt keine
  Ports"); `role`-Schema um `app`. ADR-0011. **Breaking für geprüfte Repos:** eine
  `role: domain`-Schicht, die einen `port`/`app`-Layer importiert, wird jetzt rot
  (vorher per deklarierter Kante grün) — Migration: Port-/Use-Case-Nutzung in eine
  `role: app`-Schicht heben. a-checks Eigen-Dogfooding bleibt unverändert grün;
  Multi-Linsen-Review.
- Benutzerhandbuch 1.6: die Schicht-`role` dokumentiert (Objektform `{globs, role}`,
  Rollen, Namens-Inferenz, Vorrang, Vier-Schichten-`app`-Modell).

### Changed

- **`AC-FA-RULE-004` (Lastenheft 0.1.0→0.2.0):** Ports dürfen jetzt Domänen-/
  Kern-Typen referenzieren (`ports → core` per deklarierter Kante); `port-impurity`
  feuert nur noch bei Adapter-/Tech-Import, nicht mehr bei Kern-Import. Motiviert
  durch die Vier-Repo-Evidenz (b-cad/d-migrate-Ports referenzieren die Domäne);
  ADR-0008 (Accepted). a-check selbst auf eine echte `ports`-Schicht umgebaut
  (`internal/hexagon/{core,port}`, `internal/adapter/driven/*`), Dogfooding grün
  (AC-QA-02); Multi-Linsen-Review (`docs/reviews/2026-06-22-…`).
- `--print-mk`/`a-check.mk` und der `aCheckImage`-Default sind auf den
  v0.1.0-Release **digest-gepinnt**
  (`ghcr.io/pt9912/a-check@sha256:13459f44…`) statt auf die Tag-Form — Pin-Hebung
  nach dem ersten Release (AC-QA-03, ADR-0004/ADR-0007).

## [0.1.0] - 2026-06-21

Erstes Release: a-check als sprach-agnostischer Hexagonal-Architektur-Checker
(text-heuristisch, netzlos, distroless/static) inkl. Harness, Quality-Gates,
Durchsetzungsschicht und CI-/Release-Pipeline. Distribution als digest-gepinntes
GHCR-Image + `--print-mk`/`a-check.mk`.

### Added

- Bootstrap — Harness-Gerüst (AGENTS.md, harness/-Trias, Lastenheft 0.1.0)
  und das Doku-Gate `make doc-check` via Schwester-Tool d-check
  (digest-gepinnt, netzlos, read-only).
- slice-001 — Fundament-ADRs ADR-0001..0004 (Go als Implementierungssprache;
  text-heuristische Extraktion; Config-Modell `.a-check.yml`; Distribution
  inkl. `--print-mk`/`a-check.mk`); Status Accepted.
- slice-002 — Technik-Stratum `spec/spezifikation.md`
  (SPEC-CONF/EXTRACT/RULE/CLI/DET/DIST-001) und Sicht-Stratum
  `spec/architecture.md` (ARC-001..006); Spec-Strata in `harness/conventions.md`
  (MR-004) deklariert.
- slice-003 — Go-Implementierung (Hexagon: `internal/core`/`adapters`/`cli`,
  `cmd/a-check`): fünf Regeln AC-FA-RULE-001..005, text-heuristische
  Extraktion C++/Go/Rust/Kotlin (AC-FA-EXTRACT-001), strict-decode
  `.a-check.yml` (AC-FA-CONF-001), CLI/Exit-Codes (AC-FA-CLI-001),
  `--print-config`/`--print-mk` (AC-FA-DIST-001), Determinismus (AC-QA-01).
  Multi-Stage-Dockerfile (static/distroless, digest-gepinnte Bases, AC-QA-02/03).
- slice-003 — Quality-Gates `make lint`/`test`/`coverage-gate`/`arch-check`/`gates`
  (Dockerfile-Stages, Muster d-check/u-boot); `a-check.mk` via `--print-mk`.
  Lint-Profil golangci-lint v2 (ADR-0005); Coverage-Gate 90 % (ADR-0006, Ist 92,6 %).
  Dogfooding: a-check prüft seine eigene Hexagon-Architektur (AC-QA-02), 0 Befunde.
- slice-004 — Durchsetzungsschicht: Meta-Gates `make gate-consistency`
  (dokumentierte Targets ↔ Makefile + `.d-check.yml`-Module; Schutz gegen
  Harness-Lügen, schützt die doc-check-Beweisaussage AC-QA-02) und
  `make record-gates` (inhaltsbasierter Working-Tree-Hash-Nachweis) plus
  `.claude`-Stop-Hook als Handoff-Gate (fail-closed, loop-guarded, bootstrap-aware).
- slice-005 — Durchsetzungsschicht vollständig: PreToolUse-Command-Guard
  (`.claude/hooks/pretooluse-command-guard.sh`) lehnt Host-Toolchain/-Paketmanager
  (go/golangci-lint/pip/npm/cargo/apt/brew/…) vor der Ausführung fail-closed ab
  (Tool-Call-Gate, AGENTS §3.1); Selbsttest `make guard-selftest` (in `make gates`).
- slice-006 — CI: PR-/Push-Workflow `.github/workflows/ci.yml` (SHA-gepinnt,
  `permissions: {}`, Tags ausgenommen) fährt `make ci` (= `gates` + `make image-test`:
  AC-FA-DIST-001 `--print-mk`/`--print-config`/unbekanntes Flag + nativ==Container-
  Determinismus, AC-QA-02) und `make trace-check` (AC-/ADR-/MR-/slice-ID je Commit,
  AGENTS §5). Dockerfile-OCI-Labels (`org.opencontainers.image.*`) + `VERSION`-Build-Arg.
- slice-007 — Release-Pipeline `.github/workflows/release.yml` (auf `v*`-Tags,
  SHA-gepinnt): SemVer-Validate → `make ci VERSION=` → GHCR-Login → Tag (`:latest`
  nur stabil, ADR-0007) → OCI-Label-Verify → Push → GitHub-Release mit Digest-Pin.
  `:latest`-Tag-Politik in ADR-0007 (Accepted); `releasing.md` auf die reale
  Pipeline aktualisiert.
- slice-008 — lokaler `commit-msg`-Hook (`.githooks/commit-msg` + `make hooks`):
  ruft `trace-check` vor dem Commit (AGENTS §5), opt-in pro Klon; dieselbe
  Wahrheit wie CI/`make trace-check`.
