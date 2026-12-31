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

**Lerneintrag — Form:** wird bei Closure benannt.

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

- [ ] Globs mit Nicht-ASCII-Zeichen treffen in jedem Block, der sie annimmt; Tests je Block, je Bedingung eine Mutation. Für reine ASCII-Globs
      bleibt die Ausgabe byte-gleich (Vergleich gegen `v0.29.0` an allen lokalen Konfigurationen).
- [ ] Spezifikation und Benutzerhandbuch nennen, was ein Glob-Zeichen trifft, und die Grenze der Normalisierung; CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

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
  so konfiguriert, aber neu sichtbar. — **Ausgang:** wird bei Closure gesetzt.
- **Ungültiges UTF-8 im Glob:** Die zeichenweise Übersetzung darf an einem solchen Wert nicht abstürzen. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓), `CLI` nur mit Tests
(Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31): `KERN`: `BEO-KERN/dirvocab-portfor-auseinander` betrifft das Rollen-Vokabular, kein Treffer.
`SPEC`: `BEO-SPEC/bestandsvertrag-weicht-vom-code-ab` (2×, offen) — kein Treffer, weil die Spezifikation zu Nicht-ASCII-Globs nichts zusagt.
`USER`, `CLI`: keine Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
