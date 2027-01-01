# slice-257 — Kotlin: zwei Direktiven je Zeile, Kommentar am Punkt, Zeilenende CR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0002](../../adr/0002-text-heuristische-extraktion.md), [ADR-0031](../../adr/0031-heuristik-grenzen-diagnose.md),
[ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md). Auslöser: GitHub-Issue #31, Fälle 3 bis 5.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Kotlin-Muster, Vorbereitung und voll qualifizierte Namen.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** Drei in Kotlin gültige Schreibweisen ergeben denselben Befund wie die übliche: zwei Direktiven auf einer Zeile, ein Kommentar neben dem Punkt eines ausgeschriebenen Namens, Zeilenenden allein aus CR.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Fälle 1 und 2 aus Issue #31** (Zeichenketten vor den Importen). *Ein anderer Vorgang:* slice-256.
- **Mehrere Direktiven je Zeile in den übrigen Sprachen.** *Bestand bleibt bewusst stehen:* Dort bleibt der Hinweis „zweite Direktive auf derselben Zeile“; die Muster sind je Sprache andere.
- **Zeilenenden allein aus CR in den übrigen Sprachen.** *Ein anderer Vorgang:* slice-258; welche Sprache sie erlaubt, ist je Sprache zu belegen.
- **Byte-Order-Mark in den übrigen Sprachen.** *Ein anderer Vorgang:* Gemessen geht dort der Import der ersten Zeile verloren (C++, C#, Java, Python, Rust, TypeScript); das übernimmt slice-258.
- **Leerraum neben dem Punkt** (`java.net . http`). *Bestand bleibt bewusst stehen:* Die Regel aus [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) bleibt; es geht nur um Kommentare.

## 2. Messung

Veröffentlichtes Image `v0.29.3`, Konfiguration aus dem Issue (`qualified_names: [kotlin]`), je Zeile eine Datei unter `src/core/`; `H` steht für `java.net.http.HttpClient`, `␍` für CR.

| Quelle | heute | Soll |
|---|---|---|
| `import java.util.UUID import H` | still | `H` |
| `package core import H` | still | `H` |
| `import java.util.UUID; import H` | Hinweis, kein Befund | `H`, kein Hinweis |
| `package core; import H` | Hinweis, kein Befund | `H`, kein Hinweis |
| `val c: java.net/* */.http.HttpClient? = null` | still | `H` |
| `val c: java.net./* */http.HttpClient? = null` | still | `H` |
| `val c: H? = null` | `H` | unverändert |
| `package core␍␍import H␍` | still | `H`, Zeile 3 |
| `@file:Suppress("x") import H` | ohne `qualified_names` still, sonst `H` als ausgeschriebener Name | `H` |
| `<BOM>import H` | still | `H` |
| `package core; val c: H? = null` | still | `H` |

Aus dem Review (F-1, F-2), ohne `qualified_names` gemessen; die erste und die dritte waren mit `v0.29.3` ein Hinweis, die zweite ergab `H` mit `qualified_names`:

| Quelle | Soll |
|---|---|
| `package core⏎;import H` | `H` |
| ``import `in`.com.X`` | `in.com.X` |
| `import java.util.⏎* ; import H` | `H` |
| `import java.util.UUID⏎ as U import H` | `H` |
| `@file :A import H` · `@file:⏎A import H` | `H` |
| jedes andere `import` mit Namen | Hinweis |

Die letzten drei Zeilen der ersten Tabelle kamen beim Umsetzen dazu: Sie fallen mit derselben Regel weg. Ebenso zählt eine Import-Zeile in einer mehrzeiligen Zeichenkette in lesbaren Dateien nicht mehr.

**Laufzeit** (Review zu slice-256, F-9): `ktItems` in `kotlin_names.go` hängt einen Bezeichner Zeichen für Zeichen an; 200 000 Zeichen kosten mit `qualified_names` 9,3 s. Der Slice ändert diese Funktion für den Kommentar am Punkt
und macht sie dabei linear.

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [ ] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) und
      [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003): Jede Zeile der Tabelle aus §2 ergibt ihr Soll; die Tabelle ist Teil der Testtabelle, und je Bedingung war eine Mutation rot.
- [ ] Lastenheft, Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regeln; die Grenze „nur die erste Direktive“ gilt überall nur noch für die anderen Sprachen.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §7 trägt einen Ausgang.
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 4. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — die Liste liefert die Pfad-Kandidaten für §9.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | Out-of-Scope von [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) schließt mehrere Importe je Zeile heute für alle Sprachen aus |
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | die drei Regeln, verworfene Alternativen |
| `spec/spezifikation.md` | update | Kotlin-Muster, Vorbereitung, voll qualifizierte Namen, Grenz-Hinweis |
| `internal/adapter/driven/extract/` | update | die drei Regeln samt Tests |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung |

**Reihenfolge:** Lastenheft → ADR → Spezifikation → Code → Tests, nach slice-256, weil beide die Vorbereitung des Kotlin-Texts ändern.

**ADR nötig?** Ja. Die Regeln ändern, welche Importe a-check liest, und können grüne Läufe rot machen.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort, erteilt am 2027-01-01; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Die zweite Direktive lässt sich nicht erkennen, ohne gewöhnlichen Code als Import zu lesen.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Dateien zeigt verlorene Importe.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Falsche Befunde:** Text hinter einem Import, der kein Import ist, wird als zweite Direktive gelesen. — **Ausgang:** wird bei Closure gesetzt.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt)*

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (12×, verkörpert) — trifft zu, darum die Mutation je Bedingung und je Aufrufstelle.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert) — trifft zu, darum der Vergleich über den Bestand.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (4×, verkörpert) — trifft zu: Jeder Satz nennt Kotlin, nicht „alle Backends“.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
