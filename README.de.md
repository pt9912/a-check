# a-check

[English](README.md) · **Deutsch**

[![CI](https://github.com/pt9912/a-check/actions/workflows/ci.yml/badge.svg)](https://github.com/pt9912/a-check/actions/workflows/ci.yml)

Sprachübergreifender Hexagon-Architektur-Checker — deterministisch,
seiteneffektfrei, text-heuristisch, ausgeliefert als Container-Image.

**Rolle:** Rang 7 der Source Precedence — verweist auf die kanonischen
Quellen, dupliziert sie nicht (siehe [`harness/README.md`](harness/README.md#source-precedence)).

## Was ist a-check?

**a-check** erzwingt die hexagonale Schicht-Architektur eines Repositories
**sprachübergreifend**, gesteuert über eine Konfigurationsdatei. Sieben
universelle Regeln und optionale weitere, je eine Anforderung im [Lastenheft](spec/lastenheft.md):

- `core-impurity` — der Kern (Domäne, innerste Schicht) importiert weder Port, Adapter noch Framework/Tech
  ([AC-FA-RULE-001](spec/lastenheft.md#ac-fa-rule-001--kern-reinheit-regel-core-impurity))
- `lateral-adapter` — ein Adapter importiert keinen anderen Adapter (außer der gemeinsamen Senke)
  ([AC-FA-RULE-002](spec/lastenheft.md#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter))
- `tech-leak` — ein Framework/Tech erscheint nur in seinem Adapter
  ([AC-FA-RULE-003](spec/lastenheft.md#ac-fa-rule-003--tech-kapselung-regel-tech-leak))
- `port-impurity` — ein Port importiert keinen Adapter und kein Framework/Tech (Domänentypen des Kerns darf er referenzieren)
  ([AC-FA-RULE-004](spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity))
- `wrong-direction` — Schicht-Kanten sind einbahnig
  ([AC-FA-RULE-005](spec/lastenheft.md#ac-fa-rule-005--schicht-richtung-regel-wrong-direction))
- `app-impurity` — die Application-Schicht importiert keinen Adapter und kein Framework/Tech (Domäne und Ports darf sie nutzen)
  ([AC-FA-RULE-007](spec/lastenheft.md#ac-fa-rule-007--rolle-app-und-strenge-domain))
- `port-direction-mismatch` — ein Adapter spricht nur Ports **seiner** Richtung (optionale Dimension `driving`/`driven`, orthogonal zur Rolle)
  ([AC-FA-RULE-008](spec/lastenheft.md#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch))
- optional `forbidden-construct` / `import-unlisted` — Blacklist von Text-Mustern und Allowlist fremder Importe je Schicht
  ([AC-FA-RULE-014](spec/lastenheft.md#ac-fa-rule-014))
- optional `cycle` — kein Zyklus zwischen Schichten über die Kanten, die der Code wirklich hat, auch wenn jede Kante erlaubt ist
  ([AC-FA-RULE-013](spec/lastenheft.md#ac-fa-rule-013))
- optional `implements` — eine Kotlin-Klasse implementiert keine Schnittstelle aus einer Schicht, die dafür nicht vorgesehen ist (Schnittstelle in `app` statt im Port)
  ([AC-FA-RULE-015](spec/lastenheft.md#ac-fa-rule-015))
- optional `layer-unassigned` / `root-unmatched` — keine Datei außerhalb jeder Schicht und keine `roots`-Wurzel ohne Quelltext darunter (`coverage: fail`, `strict: true`)
  ([AC-FA-RULE-016](spec/lastenheft.md#ac-fa-rule-016))

Die Imports werden **text-heuristisch** je Sprache (C++/Go/Rust/Kotlin/Java/Python/C#/TypeScript)
extrahiert ([AC-FA-EXTRACT-001](spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)).
Optional werden auch Projektabhängigkeiten in `build.gradle.kts` zu Kanten und durchlaufen
dieselben Regeln ([AC-FA-EXTRACT-002](spec/lastenheft.md#ac-fa-extract-002)), ebenso in Kotlin
ausgeschriebene Namen ohne `import` ([AC-FA-EXTRACT-003](spec/lastenheft.md#ac-fa-extract-003)).
Jeder Befund nennt Datei, Zeile, Regel und Grund; Exit-Codes: `0` sauber,
`1` Befunde, `2` Nutzungs-/Konfigurationsfehler
([AC-FA-CLI-001](spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes)).
Mit `rule_ids` tragen Befunde zusätzlich die Regel-Kennungen Ihres Projekts samt Quell- und Zielschicht
([AC-FA-CONF-003](spec/lastenheft.md#ac-fa-conf-003)). Mit `exceptions` nehmen Sie einen Verstoß bis zu einem Ablaufdatum hin;
er bleibt im Bericht sichtbar ([AC-FA-CONF-004](spec/lastenheft.md#ac-fa-conf-004)).

## Was kann ich heute tun?

Regeln dieser Sektion: ehrlicher Ist-Stand — was **jetzt** läuft, nicht was geplant ist. Keine
Erfolgsmeldung ohne lauffähigen Beleg (Baseline-Regelwerk `modul-09-implementierung.md`).

- **Die Schichtung eines beliebigen Repositories prüfen** in acht Sprachen (C++/Go/Rust/Kotlin/
  Java/Python/C#/TypeScript) aus einer einzigen `.a-check.yml` — `docker run …
  ghcr.io/pt9912/a-check` gegen den gepinnten Digest in [`version.md`](version.md#aktuell).
- **In einer Zeile an ein `make`-Target hängen:** `--print-mk` gibt das fertige
  [`a-check.mk`](a-check.mk)-Fragment aus; die committete und die ausgegebene Fassung sind
  byte-gleich, und ein Gate belegt das.
- **Hermetisch laufen lassen:** Der Scan braucht kein Netz (`--network none`), liest nur und
  schreibt nie in das geprüfte Repository.
- **Den Graphen sehen** statt einer Liste — `--print-graph` zeichnet die Schicht-Kanten.
- **Die CI füttern** — `--format json` oder `--format junit` schreibt den Bericht als ein Dokument
  (seit `v0.28.0`).
- **Zwei echte Konsumenten** fahren ihn heute: `b-cad` (C++) und `belief-agent` (Kotlin/KMP).

Was noch **nicht** da ist, steht dort, wo es hingehört: offene Anforderungen im
[`spec/lastenheft.md`](spec/lastenheft.md), offene Beobachtungen im
[Beobachtungs-Register](docs/plan/planning/observations/README.md).

## Warum a-check?

Vier funktional überlappende `arch-check.sh`-Varianten sind in den
Schwester-Repositories gewachsen — C++ über `#include`-Heuristik (`b-cad`),
Go über `go list` (`d-check`), Rust über `use`-Heuristik (`grid-guide`),
Kotlin über Gradle-Modulgrenzen (`d-migrate`): vier Sprachen, vier
Mechanismen, dieselben sieben Regeln. a-check ersetzt sie durch **ein** Tool:

- **Konfiguration statt Fork:** repo-spezifische Schicht-/Tech-Regeln leben
  deklarativ in `.a-check.yml`
  ([AC-FA-CONF-001](spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)),
  nicht in kopierten Skripten.
- **Ein Distributionsweg:** digest-gepinntes Container-Image plus
  mitgeliefertes `a-check.mk` statt n gepflegter Kopien
  ([AC-FA-DIST-001](spec/lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk)).
  Das Image gibt es für **`linux/amd64` und `linux/arm64`** unter **einem** Digest; auf macOS mit
  Apple Silicon laufen Docker Desktop und Colima das arm64-Bild nativ
  ([Handbuch, macOS](docs/user/benutzerhandbuch.md#macos-docker-desktop-und-colima)).

Es ist das **Architektur-Gegenstück zu `d-check`** (Doku-Referenzen):
dieselbe Gründungslogik (eine Familie driftender Skripte durch ein Werkzeug
ersetzen), eine Abstraktionsebene höher.

## Kerngedanke

**Architektur ist ein Import-Graph mit prüfbaren Invarianten.** Ob der Kern
rein bleibt, ein Adapter lateral importiert oder eine Schicht-Kante gegen
die Richtung läuft, ist maschinell entscheidbar — a-check macht diese
Invarianten zum Gate statt zur Review-Meinung.

Dabei gilt **berichten, nie reparieren**: a-check ist ein reines Lese-Tool.
Die **Heuristik-Grenze** (text-basiert, kein vollständiger Parser je Sprache)
wird ausgewiesen, nicht verschwiegen; eine Allowlist/Marker-Ausnahme ist
konfigurierbar
([AC-QA-02](spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).

## Was macht es vertrauenswürdig?

- **Determinismus:** identische Eingabe ⇒ byte-identische, stabil sortierte
  Ausgabe ([AC-QA-01](spec/lastenheft.md#ac-qa-01--determinismus)).
- **Hermetisch & netzlos:** schreibt nie ins geprüfte Repo, läuft mit
  `--network none` auf distroless/static
  ([AC-QA-02](spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
- **Keine stillen Defaults:** jede ungültige `.a-check.yml` bricht mit Exit 2
  ab (strict decode,
  [AC-FA-CONF-001](spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)).
- **Reproduzierbar:** Image und `a-check.mk` referenzieren einen
  `@sha256:`-Digest ([AC-QA-03](spec/lastenheft.md#ac-qa-03--reproduzierbarkeit)).
- **Dogfooding:** a-check prüft seine eigene Hexagon-Architektur bei jedem
  `make arch-check` — mit der [Selbstkonfiguration](.a-check.yml), 0 Befunde.

## Nutzung

Gegen das veröffentlichte Image (digest-gepinnt, netzlos, read-only):

```bash
docker run --rm --network none -v "$PWD:/src:ro" \
  ghcr.io/pt9912/a-check@sha256:88814462d6e8f8c5ba86aba13228fc62b42697625ae439be518df75383854383 /src
```

Konsumenten binden a-check als `make a-check`-Gate ein — **ohne
Skript-Kopie**: das mitgelieferte [`a-check.mk`](a-check.mk) (von
`a-check --print-mk` erzeugt) wird `include`-t, dazu ein `.a-check.yml`.
`A_CHECK_IMAGE` ist auf den `@sha256:`-Digest des Releases gepinnt
([AC-FA-DIST-001](spec/lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk),
[AC-QA-03](spec/lastenheft.md#ac-qa-03--reproduzierbarkeit)); die Pin-Hebung ist
ein bewusster Commit. Den Release-Prozess beschreibt [`docs/user/releasing.md`](docs/user/releasing.md).

Lokal (Dogfooding, ohne Pull):

```bash
make build        # static/distroless Image bauen
make arch-check   # a-check prüft sich selbst (netzlos, read-only)
```

## Konfiguration (`.a-check.yml`)

In der Repo-Wurzel; strikt dekodiert (unbekannter Schlüssel ⇒ Exit 2):

```yaml
version: 1
languages:
  go: ["**/*.go"]
layers:
  core:     ["internal/core/**"]
  ports:    ["internal/ports/**"]
  adapters: ["internal/adapters/**"]
edges:
  - {from: adapters, to: ports}
  - {from: ports,    to: core}     # Ports dürfen Domänentypen referenzieren
  # - {from: adapters, to: core}   # falls Adapter Domänentypen direkt referenzieren
tech:
  - {pattern: "net/http", adapter: adapters/http}                 # Substring (Default)
  # - {pattern: "Q[A-Za-z]", adapter: adapters/ui, match: regex}  # RE2-Regex (z. B. Qt)
```

Das vollständige Schema steht in der
[Spezifikation §SPEC-CONF-001](spec/spezifikation.md#spec-conf-001--konfigurationsschema);
ein lebendes Beispiel ist die [Selbstkonfiguration dieses Repos](.a-check.yml).
`a-check --print-config` gibt ein kommentiertes Gerüst aus.

## Einstieg

| Dokument | Inhalt |
|---|---|
| [`docs/user/benutzerhandbuch.md`](docs/user/benutzerhandbuch.md) | **Benutzerhandbuch** — Installation, Nutzung, `.a-check.yml`, Fehlerbehebung |
| [`docs/user/releasing.md`](docs/user/releasing.md) | Release-Prozess — Tagging, GHCR, Digest-Pin |
| [`spec/lastenheft.md`](spec/lastenheft.md) | Anforderungen (`AC-FA-*`, `AC-QA-*`), Akzeptanzkriterien |
| [`spec/spezifikation.md`](spec/spezifikation.md) | Algorithmen, `.a-check.yml`-Schema, Exit-Codes (`SPEC-*`) |
| [`spec/architecture.md`](spec/architecture.md) | Hexagon-Komponenten und Rollen (`ARC-*`) |
| [`docs/plan/adr/README.md`](docs/plan/adr/README.md) | Architekturentscheidungen (ADR-Index) |
| [`harness/README.md`](harness/README.md) | Harness-Einstieg: Source Precedence, Guides, Sensors |
| [`AGENTS.md`](AGENTS.md) | Briefing für AI-Coding-Agenten, Hard Rules |
| [`CHANGELOG.md`](CHANGELOG.md) | Änderungshistorie |

## Entwicklung

Der Host braucht nur `git`, GNU `make`, `bash` und Docker
([`AGENTS.md`](AGENTS.md) §3.1).

```bash
make help     # verfügbare Targets
make gates    # alle inneren Gates (lint/test/coverage-gate/arch-check/doc-check/gate-consistency/guard-selftest)
make ci       # gates + image-test (CI-äquivalent); make trace-check prüft Commit-IDs
```

## Lizenz

Dieses Projekt steht unter der [MIT-Lizenz](LICENSE).
