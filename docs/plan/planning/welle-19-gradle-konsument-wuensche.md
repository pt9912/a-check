# Welle welle-19: Was ein Kotlin-Gradle-Gate zuerst braucht (#15, #21, #16, #20, #19, #14, #23)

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

a-check kann das **einzige** Architektur-Gate eines Gradle/Kotlin-Mehrmodulprojekts sein, ohne
eigenen Prüfcode daneben. Das ist die Stufe *Wichtig* aus GitHub-Issue #25 (Priorisierung aus
Nutzersicht), in deren Reihenfolge:

| # | Issue | Was das Gate danach kann |
|---|---|---|
| 1 | #15 Kanten aus Build-Dateien | eine verbotene Projektabhängigkeit in `build.gradle.kts` bricht das Gate, auch ohne Import |
| 2 | #21 Zyklen zwischen Schichten | ein Zyklus bricht das Gate, auch wenn jede Kante erlaubt ist — über Import- **und** Build-Kanten |
| 3 | #16 Allow-/Blacklist je Schicht | ein Modul reiner Datentypen nutzt nur eine geschlossene Menge fremder Typen |
| 4 | #20 Voll qualifizierte Namen | der Umweg am Import vorbei ergibt dieselbe Kante |
| 5 | #19 „implementiert“ | eine Schnittstelle, die ein Adapter implementiert, gehört in die Port-Schicht |
| 6 | #14 Abdeckung als Befund | eine Datei außerhalb jeder Schicht bleibt nicht still ungeprüft |
| 7 | #23 `constructs` in Zeichenketten | Sperrlisten über `constructs` melden keine Texte |

Alle sieben Issues beschreiben denselben Beispielbaum (Kotlin, Gradle-Module
`domain`/`ports`/`app`/`adapters/persistence`, `fixed-root` mit `roots` je Modul) und je eine
Änderung daran. Daran misst sich das Ziel: **Für jedes Issue wird die Änderung am Beispielbaum zum
gewünschten Befund, oder ein benannter Teil ist begründet zurückgeschnitten.**

**Leitplanke — opt-in statt Verhaltensänderung.** Was eine bestehende Konfiguration heute grün
lässt, lässt sie nach der Welle grün. Neue Prüfungen und Strenge-Stufen schalten sich nur über einen
neuen Schlüssel ein; das gilt ausdrücklich für die zwei Issues, die einer `Accepted`-ADR
widersprechen (Maintainer-Entscheid 2026-12-01: „als Option anbieten“): #14 gegen
[ADR-0029](../adr/0029-abdeckungs-diagnose-advisory.md) und #16 gegen
[ADR-0033](../adr/0033-forbidden-constructs-fail-closed.md). Beide bekommen eine Folge-ADR mit
`Supersedes`, die nur den betroffenen Punkt ablöst ([`AGENTS.md`](../../../AGENTS.md) §3.5).

**Die beiden übrigen Stufen aus #25 sind eigene Wellen** unter *Nächste Wellen* der
[Roadmap](in-progress/roadmap.md): *Nice to have* (#22, #24) folgt dieser Welle, die Ideen
(#13, #17, #18) warten auf einen eigenen Trigger.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln.

- Die GitHub-Issues #13–#24 liegen vor (eröffnet 2026-12-01 vom Maintainer, alle mit
  reproduzierbarem Ist gegen das publizierte Image `v0.24.0`), dazu die Priorisierung #25.
- Der Maintainer hat die Welle im Gespräch vom 2026-12-01 angewiesen und nach #25 in drei Wellen
  geschnitten; ohne Abnahme-Halt zwischen Anforderung und Umsetzung — offene Entscheidungen trifft
  der Implementer mit Begründung im Slice bzw. in der ADR.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Das *Mehr* gegenüber den Slice-DoDs sind zwei Gegenproben, die über alle Slices zugleich laufen
und in keiner einzelnen DoD stehen können:

- Alle Slices aus §4 liegen in `done/`.
- `make ci` Exit 0 auf dem finalen Stand — Ausgabe in eine Datei, Exit-Code getrennt geprüft, nie
  in eine Pipe (Replay-Ersatz laut [MR-028](../../../harness/conventions.md#mr-028)).
- **Gegenprobe vorwärts (Kombination):** ein Beispielbaum in der Form der Issues, mit **allen**
  sieben Änderungen gleichzeitig und allen neuen Schlüsseln geschaltet, ergibt je Issue den
  gewünschten Befund — gesehen am Befund, nicht am Exit-Code. Sie prüft, was eine einzelne
  Slice-DoD nicht kann: dass die neuen Schlüssel einander nicht stumm schalten (etwa ein Zyklus
  über eine Build-Kante, eine Allowlist über einem voll qualifizierten Namen).
- **Gegenprobe rückwärts (Bestand):** jede lokal vorhandene Konsumenten-Konfiguration
  (`.a-check.yml` in den Nachbar-Repos unter `/Development`) liefert mit dem Stand der Welle
  **dieselben Befunde** (Datei, Zeile, Regel) und **denselben Exit-Code** wie `v0.24.0` auf
  demselben Baum. Eine Abweichung bei den Hinweisen auf stderr ist nur dort zulässig, wo eine
  Anforderung dieser Welle ihn ändert, und dann je Fall benannt.
- Ergebnis-Notiz `done/welle-19-results.md` geschrieben.

**Kein Teil des Closure-Triggers:** das Release und das Schließen der Issues auf GitHub. Beides
ist eine Maintainer-Aktion nach außen ([`docs/user/releasing.md`](../../user/releasing.md)); bis
dahin sammelt `CHANGELOG.md` die Änderungen unter `[Unreleased]`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-246](done/slice-246-build-kanten-anforderung.md) | Build-Kanten: Anforderung und ADR | #15 |
| [slice-247](done/slice-247-build-kanten.md) | Umsetzung: `build_edges` für `gradle-kotlin` | #15 |
| [slice-239](done/slice-239-zyklen-zwischen-schichten.md) | Zyklen zwischen Schichten als Regel (Opt-in) | #21 |
| [slice-240](done/slice-240-import-listen-je-schicht-anforderung.md) | Allow-/Blacklist je Schicht: Anforderung und Folge-ADR | #16 |
| [slice-241](done/slice-241-import-listen-je-schicht.md) | Umsetzung: `forbidden_constructs` je Rolle, `allowed_imports` | #16 |
| [slice-236](done/slice-236-jvm-textmodell-anforderung.md) | JVM-Textmodell: Anforderung und ADR (voll qualifizierte Namen, Supertypen) | #20, #19 |
| [slice-237](done/slice-237-voll-qualifizierte-namen.md) | Umsetzung: voll qualifizierte Namen als Kante | #20 |
| [slice-238](done/slice-238-implements-regel.md) | Umsetzung: Deklarationsart und Supertypen, Regel `implements` | #19 |
| [slice-242](done/slice-242-abdeckung-als-befund-anforderung.md) | Abdeckung als Befund: Anforderung und Folge-ADR | #14 |
| [slice-243](done/slice-243-abdeckung-als-befund.md) | Umsetzung: `coverage: fail`, `strict`-Wurzeln (Modul-Marker durch `build_edges` gedeckt) | #14 |
| [slice-234](in-progress/slice-234-constructs-strings-ignore.md) | `constructs` nimmt Zeichenketten aus: Anforderung und ADR | #23 |
| [slice-249](open/slice-249-constructs-strings-ignore-umsetzung.md) | Umsetzung: Zeichenketten in Kotlin und Go ausnehmen | #23 |

**Reihenfolge ist die der Tabelle** — die von #25, mit einer Ausnahme: #20 und #19 teilen den
Anforderungs-Slice slice-236 (beide erweitern das JVM-Textmodell). Ein Umsetzungs-Slice startet
erst, wenn sein Anforderungs-Slice in `done/` liegt (Spec führt, Code folgt — Sub-Area `SPEC` ist
Greenfield). WIP-Limit 1 ([`AGENTS.md`](../../../AGENTS.md) §5): es liegt nie mehr als ein Slice in
`in-progress/`.

**Kein Abnahme-Halt, aber kein Selbst-Review:** Jeder Slice bekommt einen unabhängigen Review in
frischem Kontext (Subagent ohne `fork`), der Report liegt unter `docs/reviews/`. Der Maintainer
nimmt am Ende die Welle als Ganzes ab.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: die Welle *Nice to have* (#22, #24) unter *Nächste Wellen* — ihr Trigger ist der
  Abschluss dieser Welle. Die Zeile *Ziel-seitige Abdeckung*
  ([slice-045](open/slice-045-intern-extern-dateimenge.md)) bleibt trigger-gebunden; slice-243
  berührt ihren Gegenstand nur auf der Quell-Seite und löst ihren Trigger nicht aus.
- Wird blockiert von: keiner Welle. [slice-225](open/slice-225-lint-pin-und-go-direktive-1272.md)
  (wellenlos, wartet auf ein Lint-Release) bleibt in `open/` und kreuzt diese Welle nicht.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1.

- **#22 und #24** (*Nice to have* laut #25). Eine eigene Welle unter *Nächste Wellen*; ihre Slices
  slice-248 und slice-235 liegen in `open/`.
- **#13, #17, #18** (für diesen Anwendungsfall derzeit nicht nötig, #25). Eine eigene Welle unter
  *Nächste Wellen* mit eigenem Trigger. Der Vertrags-Entwurf für #17/#18 liegt in der Historie
  (Commit `a601795`, zurückgenommen mit `d847dc6`).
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
  diese Welle rot.
- **Release und Issue-Schließung** — Maintainer-Aktion nach außen, siehe §3.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln.

Ergebnis: `welle-19-results.md` — Geschwister im Ruheort `done/`
Zähler: `../observations/` — das Beobachtungs-Register, eine Ebene über dem Ruheort
