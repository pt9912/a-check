# Welle welle-19: Zwölf Wünsche aus einem Kotlin-Gradle-Einsatz (#13–#24)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-19-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** pt9912 (Maintainer, Abnahme); Planner und Implementer: Claude.
**Datum:** 2026-12-01.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Die zwölf GitHub-Issues #13–#24 sind beantwortet: Jedes ist entweder geliefert (Anforderung, ADR,
Code, Doku) oder mit Begründung abgelehnt bzw. auf einen benannten Teil zurückgeschnitten. Alle
zwölf beschreiben denselben Beispielbaum (Kotlin, Gradle-Module `domain`/`ports`/`app`/
`adapters/persistence`, `fixed-root` mit `roots` je Modul) und je eine Änderung daran. Daran
misst sich das Ziel: **Für jedes Issue wird die Änderung am Beispielbaum entweder zum gewünschten
Befund, oder die Ablehnung steht begründet im Slice.**

Die Issues zerfallen in vier Themen, und die Slices folgen dieser Reihenfolge, weil spätere auf
frühere bauen:

| Thema | Issues | Gemeinsamer Gegenstand |
|---|---|---|
| A — Befund als Datensatz | #22, #18, #17 | was ein Befund trägt (Treffer, Quell-/Zielschicht, Regel-ID) und wie er ausgegeben wird (Text, JSON, JUnit) |
| B — Extraktion schärfen | #23, #24, #20, #19 | was die Text-Heuristik sieht: Zeichenketten, Ziel-Globs mit `**`, voll qualifizierte Namen, Supertypen |
| C — neue Prüfungen | #21, #16, #14 | Zyklen, Import-Allow-/Blacklist je Schicht, Abdeckung als Befund |
| D — Ausnahmen und Build-Kanten | #13, #15 | befristete Ausnahmen mit Owner und Ablauf; Projektkanten aus `build.gradle.kts` |

**Leitplanke für die ganze Welle — opt-in statt Verhaltensänderung.** Was eine bestehende
Konfiguration heute grün lässt, lässt sie nach der Welle grün. Neue Prüfungen und Strenge-Stufen
schalten sich nur über einen neuen Schlüssel ein; das gilt ausdrücklich für die drei Issues, die
einer `Accepted`-ADR widersprechen (Maintainer-Entscheid 2026-12-01: „als Option anbieten"):
#14 gegen [ADR-0029](../adr/0029-abdeckungs-diagnose-advisory.md), #16 gegen
[ADR-0033](../adr/0033-forbidden-constructs-fail-closed.md), #24 gegen
[ADR-0013](../adr/0013-layerof-laengster-praefix.md). Jedes davon bekommt eine Folge-ADR mit
`Supersedes`, die nur den betroffenen Punkt ablöst ([`AGENTS.md`](../../../AGENTS.md) §3.5).

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln.

- Die GitHub-Issues #13–#24 liegen vor (eröffnet 2026-12-01 vom Maintainer, alle mit
  reproduzierbarem Ist gegen das publizierte Image `v0.24.0`).
- Der Maintainer hat die Welle im Gespräch vom 2026-12-01 angewiesen: alle zwölf Issues in
  **einer** Welle, ohne Abnahme-Halt zwischen Anforderung und Umsetzung; offene
  Entscheidungen trifft der Implementer mit Begründung im Slice bzw. in der ADR.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Das *Mehr* gegenüber den Slice-DoDs sind zwei Gegenproben, die über alle Slices zugleich laufen
und in keiner einzelnen DoD stehen können:

- Alle Slices aus §4 liegen in `done/`.
- `make ci` Exit 0 auf dem finalen Stand — Ausgabe in eine Datei, Exit-Code getrennt geprüft, nie
  in eine Pipe (Replay-Ersatz laut [MR-028](../../../harness/conventions.md#mr-028)).
- **Gegenprobe vorwärts (Kombination):** ein Beispielbaum in der Form der Issues, mit **allen**
  gelieferten Änderungen gleichzeitig und allen neuen Schlüsseln geschaltet, ergibt je Issue den
  gewünschten Befund — gesehen am Befund, nicht am Exit-Code. Sie prüft, was eine einzelne
  Slice-DoD nicht kann: dass die neuen Schlüssel einander nicht stumm schalten (etwa eine
  Ausnahme #13 über einem Befund aus #16, ein Zyklus #21 über Build-Kanten #15).
- **Gegenprobe rückwärts (Bestand):** jede lokal vorhandene Konsumenten-Konfiguration
  (`.a-check.yml` in den Nachbar-Repos unter `/Development`) liefert mit dem Stand der Welle
  **dieselben Befunde** (Datei, Zeile, Regel) und **denselben Exit-Code** wie `v0.24.0` auf
  demselben Baum. Abweichender Meldungs-Wortlaut ist nur dort zulässig, wo eine Anforderung
  dieser Welle ihn ändert, und dann je Fall benannt.
- Ergebnis-Notiz `done/welle-19-results.md` geschrieben.

**Kein Teil des Closure-Triggers:** das Release und das Schließen der Issues auf GitHub. Beides
ist eine Maintainer-Aktion nach außen ([`docs/user/releasing.md`](../../user/releasing.md)); bis
dahin sammelt `CHANGELOG.md` die Änderungen unter `[Unreleased]`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-231](in-progress/slice-231-befund-datensatz-anforderung.md) | A · Befund als Datensatz: Anforderung und ADR (Treffer, Quell-/Zielschicht, Regel-ID, Berichtsformate) | #22, #18, #17 |
| [slice-232](open/slice-232-befund-felder-und-regel-ids.md) | A · Umsetzung: Befund-Felder, Treffer-Text, `rule_ids` | #22, #18 |
| [slice-233](open/slice-233-bericht-json-junit.md) | A · Umsetzung: `--format text\|json\|junit` | #17 |
| [slice-234](open/slice-234-constructs-strings-ignore.md) | B · `constructs` nimmt Zeichenketten aus (Opt-in) | #23 |
| [slice-235](open/slice-235-ziel-glob-doppelstern-mitte.md) | B · Zielschicht über Globs mit `**` in der Mitte (Opt-in) | #24 |
| [slice-236](open/slice-236-jvm-textmodell-anforderung.md) | B · JVM-Textmodell: Anforderung und ADR (voll qualifizierte Namen, Supertypen) | #20, #19 |
| [slice-237](open/slice-237-voll-qualifizierte-namen.md) | B · Umsetzung: voll qualifizierte Namen als Kante | #20 |
| [slice-238](open/slice-238-implements-regel.md) | B · Umsetzung: Deklarationsart und Supertypen, Regel `implements` | #19 |
| [slice-239](open/slice-239-zyklen-zwischen-schichten.md) | C · Zyklen zwischen Schichten als Regel | #21 |
| [slice-240](open/slice-240-import-listen-je-schicht-anforderung.md) | C · Allow-/Blacklist je Schicht: Anforderung und Folge-ADR | #16 |
| [slice-241](open/slice-241-import-listen-je-schicht.md) | C · Umsetzung: `forbidden_constructs` je Rolle, `allowed_imports` | #16 |
| [slice-242](open/slice-242-abdeckung-als-befund-anforderung.md) | C · Abdeckung als Befund: Anforderung und Folge-ADR | #14 |
| [slice-243](open/slice-243-abdeckung-als-befund.md) | C · Umsetzung: `coverage: fail`, `strict`-Wurzeln, Modul-Marker | #14 |
| [slice-244](open/slice-244-ausnahmen-anforderung.md) | D · Ausnahmen als Vertrag: Anforderung und ADR | #13 |
| [slice-245](open/slice-245-ausnahmen.md) | D · Umsetzung: `exceptions`, gedeckte Befunde, Ablauf, `--today` | #13 |
| [slice-246](open/slice-246-build-kanten-anforderung.md) | D · Build-Kanten: Anforderung und ADR | #15 |
| [slice-247](open/slice-247-build-kanten.md) | D · Umsetzung: `build_edges` für `gradle-kotlin` | #15 |

**Reihenfolge ist Abhängigkeit:** ein Umsetzungs-Slice startet erst, wenn sein
Anforderungs-Slice in `done/` liegt (Spec führt, Code folgt — Sub-Area `SPEC` ist Greenfield).
Thema A geht voran, weil #13, #18 und #21 ausdrücklich den Bericht aus #17 nennen. WIP-Limit 1
([`AGENTS.md`](../../../AGENTS.md) §5): es liegt nie mehr als ein Slice in `in-progress/`.

**Kein Abnahme-Halt, aber kein Selbst-Review:** Jeder Slice bekommt einen unabhängigen Review in
frischem Kontext (Subagent ohne `fork`), der Report liegt unter `docs/reviews/`. Der Maintainer
nimmt am Ende die Welle als Ganzes ab.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: keine Welle. Die Zeile *Ziel-seitige Abdeckung*
  ([slice-045](open/slice-045-intern-extern-dateimenge.md)) unter *Nächste Wellen* bleibt
  trigger-gebunden; slice-235 und slice-243 berühren ihren Gegenstand nur am Rand (Ziel-Glob,
  Quell-Abdeckung) und lösen ihren Trigger nicht aus — das prüfen beide Slices in §1.
- Wird blockiert von: keiner Welle. Keine offene Welle, kein Slice in `in-progress/`.
  [slice-225](open/slice-225-lint-pin-und-go-direktive-1272.md) (wellenlos, wartet auf ein
  Lint-Release) bleibt in `open/` und kreuzt diese Welle nicht.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1.

- **Typauflösung** — „ruft auf", inferierte Typen, implizit importierte `java.lang.*`-Typen.
  #19 nennt das selbst „zur Kenntnis, kein Wunsch"; es liegt außerhalb der Text-Heuristik
  ([ADR-0002](../adr/0002-text-heuristische-extraktion.md)).
- **Build-Werkzeug-Aufrufe und Plugin-Semantik.** #15 liest Projektkanten aus dem Text der
  Build-Datei; was ein Plugin selbst einträgt, bleibt unsichtbar und steht im Hinweis. a-check
  bleibt hermetisch ([AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
- **Andere Build-Dialekte als `gradle-kotlin`** (Groovy-DSL, Maven-POM). Belegt ist ein Konsument
  mit `build.gradle.kts`; ein zweiter Dialekt kommt mit seinem Konsumenten.
- **Voll qualifizierte Namen außerhalb der JVM-Sprachen.** #20 fragt Kotlin und Java an; in C#
  (`global::`), TypeScript und Python hat die Frage eine andere Form.
- **Ein Warn-Level.** a-check kennt Befunde (Exit 1) und Hinweise (stderr, Exit unberührt), keinen
  dritten Schweregrad; wo ein Issue „Warnung" sagt, wird es eines von beiden.
- **Default-Änderungen.** Siehe §1, Leitplanke: keine bestehende grüne Konfiguration wird durch
  diese Welle rot. Eine Ausnahme ist nur eine benannte Änderung des **Meldungs-Wortlauts**
  (Thema A), nie ein neuer Befund.
- **Release und Issue-Schließung** — Maintainer-Aktion nach außen, siehe §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln.

Ergebnis: `welle-19-results.md` — Geschwister im Ruheort `done/`
Zähler: `../observations/` — das Beobachtungs-Register, eine Ebene über dem Ruheort
