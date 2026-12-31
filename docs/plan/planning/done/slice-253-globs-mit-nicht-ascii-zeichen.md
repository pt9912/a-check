# slice-253 — Globs mit Umlauten und anderen Nicht-ASCII-Zeichen treffen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — ein einzelner Slice, dessen DoD den Abschluss schon belegt.

**Bezug:** [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0013](../../adr/0013-layerof-laengster-praefix.md), [ADR-0025](../../adr/0025-exclude-verzeichnis-prune.md).

**Berührte Spec-Stellen:** [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema),
[SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion).

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2026-12-31.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein wörtlich geschriebenes Zeichen in einem Glob trifft dasselbe Zeichen im Pfad, auch wenn es nicht ASCII ist. `für/**` erfasst
dann `für/a/a.go`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Unicode-Normalisierung** (`ü` als ein Zeichen gegen `u` mit Kombinationszeichen, wie es macOS teils speichert). *Bestand bleibt
  bewusst stehen:* Ein Glob vergleicht Zeichen; eine Angleichung wäre eine neue Regel. Die Spezifikation nennt die Grenze.
- **Welche Namen die Sprach-Backends als Import lesen.** *Ein anderer Vorgang:* Das entscheiden die Import-Muster je Sprache, nicht die
  Glob-Übersetzung. Sie lesen Namen nur in ASCII; Spezifikation
  und Handbuch nennen die Grenze.
- **`ignore_configurations`.** *Bestand bleibt bewusst stehen:* Es nutzt eine andere Glob-Funktion, die Zeichen richtig vergleicht.

## 1.1 Messung

Image `v0.29.0`, Go-Baum mit `für/a/a.go` (Import aus `core/`) und `core/c.go` (Import aus `für/a`):

| Konfiguration | heute | richtig |
|---|---|---|
| Schicht `für/**` | `für/a/a.go` „liegt in keiner Schicht“, dazu `wrong-direction` aus `(ohne Schicht)` | Schicht erkannt |
| Schicht `f*r/**` oder `f?r/**` | erkannt | unverändert |
| `exclude: ["für/**"]` | ohne Wirkung (am Code gelesen) | ausgenommen |
| `shapes`, `files: ["für/ü.kts"]` | Exit 2, „trifft keine Datei“ | geprüft |

**Ursache:** `globToRegexp` in `internal/hexagon/core/rules.go` liest den Glob byteweise. `ü` besteht aus zwei Bytes und wird zu zwei falschen
Zeichen. Alle Blöcke mit Globs nutzen diese Funktion. Keine der 29 lokalen Konfigurationen schreibt einen solchen Glob.

## 2. Definition of Done

- [x] Globs mit Nicht-ASCII-Zeichen treffen in jedem Block, der sie annimmt; Tests je Block, je Bedingung eine Mutation. Für reine ASCII-Globs
      bleibt die Ausgabe byte-gleich (Vergleich gegen `v0.29.0` an allen lokalen Konfigurationen).
- [x] Spezifikation und Benutzerhandbuch nennen, was ein Glob-Zeichen trifft, und die Grenze der Normalisierung; CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/hexagon/core/rules.go` (`globToRegexp`) | update | Glob zeichenweise übersetzen |
| Tests in `internal/hexagon/core/` und `internal/cli/` | neu | [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml): Übersetzung und Wirkung je Block |
| `spec/spezifikation.md`, `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Glob-Zeichen und Grenze |

**ADR nötig?** Nein: Es ist eine Fehlerbehebung, die Glob-Regeln bleiben gleich.

## 4. Trigger

**Start** (`open` → `next`): Maintainer-Wort, erteilt am 2026-12-31.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Eine zweite Stelle liest Globs byteweise und verlangt einen größeren Umbau.
- `in-progress` → `open`: Die Wirkung hängt an der Import-Erkennung einer Sprache; dann ist diese zuerst zu klären.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Ein bisher wirkungsloser `exclude`-Glob greift nun** und nimmt Dateien aus der Prüfung; ein Befund dort verschwindet. Das ist
  so konfiguriert, aber neu sichtbar. — **Ausgang:** *entfallen*, gestrichen mit Begründung: Keine lokale Konfiguration führt einen solchen Glob, und der
  CHANGELOG nennt die Folgen, auch den möglichen Exit 2 durch einen Widerspruch zu `shapes`.
- **Ungültiges UTF-8 im Glob:** Die zeichenweise Übersetzung darf an einem solchen Wert nicht abstürzen. — **Ausgang:** *entfallen*, gestrichen mit Begründung: `TestGlobCharacters` trägt den Fall, und der Review übersetzte 300 000 Globs aus
  Zufallsbytes ohne Absturz.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Nennt die Doku eine Grenze je Sprache oder je Form, läuft vor dem Commit je genannter Form
ein kleiner Baum: einmal für die Auslösung und einmal für die **Folge**. Aus dem Muster gelesen war „die Kante bleibt ungeprüft“;
gelaufen ergab sich ein falscher Befund.

**Geliefert:** `globToRegexp` übersetzt zeichenweise; Spezifikation 0.54.3 (Punkt *Globs*, ASCII-Grenze der Import-Namen), Handbuch 1.63, CHANGELOG.

**Belege:** `make gates`, `make image-test` und `make verify` grün. 29 lokale Konfigurationen byte-gleich mit `v0.29.0`. Der Baum aus §1.1
meldet mit Schicht `für/**` jetzt `core-impurity` an `core/c.go`. `TestGlobsBeyondASCII` hält die Wirkung in allen sieben Glob-Blöcken.

**Mutationen** (alle rot in `TestGlobCharacters`): byteweise lesen · kein Vorschub · Vorschub zu weit · ohne Maskierung · rohes Byte statt U+FFFD ·
`*` über `/` · `?` über `/` · `?` nur ASCII-Buchstaben · `**` über Zeilenumbruch.

**Review:** [Report](../../../reviews/2026-12-31-slice-253-globs-nicht-ascii.md) — 2 HIGH, 2 MEDIUM, 3 LOW, 1 INFO, keiner an Code oder Tests. F-1 bis F-7
behoben; die Nachprüfung fand in den neuen Sätzen fünf weitere (N-1 HIGH, N-2 und N-3 MEDIUM, N-4 und N-5 LOW), behoben und erneut geprüft.
Die zweite Nachprüfung widerlegte einen weiteren Halbsatz (N-6 HIGH); er ist ersatzlos gestrichen und wurde danach nicht noch einmal geprüft.
F-8 (ungültige Bytes werden nicht unterschieden) bleibt ohne Änderung.

**Was hat funktioniert:** der Test, der denselben Baum mit ASCII- und mit Umlaut-Namen vergleicht und zuerst belegt, dass der Glob wirkt.

**Was ging anders als geplant:** Der Code brauchte eine Stelle, die Beschreibung der Grenze daneben vier Fassungen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-253`).
Auslöser: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (2×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-253.md` in `BEO-USER/sprachgebundene-aussage-verallgemeinert` (2×, offen).

**Folge-Slices:** keine. *Benannt, ohne Slice:* Kotlin, Java, Python, C# und Rust lesen Import-Namen nur in ASCII; ein gekürzter Name kann einen falschen
Befund ergeben (Review F-1). Ob daraus ein Slice wird, entscheidet der Maintainer.

**Risiken aus §6:** beide *entfallen*, mit Begründung.

**Drei Paarungen:** Anker — der Zielort trägt `seit slice-253` · Folge-Slice — keiner genannt · Register — der Pfad
existiert mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓), `CLI` nur mit Tests
(Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31): `KERN`: `BEO-KERN/dirvocab-portfor-auseinander` betrifft das Rollen-Vokabular, kein Treffer.
`SPEC`: `BEO-SPEC/bestandsvertrag-weicht-vom-code-ab` (2×, offen) — kein Treffer, weil die Spezifikation zu Nicht-ASCII-Globs nichts zusagt.
`USER`, `CLI`: keine Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
