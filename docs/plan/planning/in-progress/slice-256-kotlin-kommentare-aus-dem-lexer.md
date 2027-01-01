# slice-256 — Kotlin-Kommentare mit dem Lexer bestimmen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`), siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD dieses Slice
(Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle braucht).

**Bezug:** [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0002](../../adr/0002-text-heuristische-extraktion.md), [ADR-0034](../../adr/0034-stripcomments-string-literale.md),
[ADR-0058](../../adr/0058-verschachtelte-blockkommentare.md). Auslöser: GitHub-Issue #31, Fälle 1 und 2.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), Schritt 4.

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2027-01-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice.

**Ziel:** In Kotlin entscheidet der vorhandene Lexer, was Kommentar und was Zeichenkette ist. Ein `/*` oder ein Backtick in einer Zeichenkette versteckt keinen Import mehr.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Fälle 3 bis 5 aus Issue #31** (zwei Direktiven ohne Semikolon, Kommentar am Punkt in `qualified_names`, Zeilenenden allein aus CR). *Folge-Slice:* slice-257; drei eigene Regeln, die mit Kommentaren in
  Zeichenketten nichts zu tun haben.
- **Rust, C++, C#, Java, TypeScript.** *Ein anderer Vorgang:* Für sie gibt es keinen Lexer im Werkzeug; die Grenze zu Roh-Zeichenketten bleibt dort und bleibt beschrieben.
- **Importähnliche Zeilen in mehrzeiligen Zeichenketten.** *Bestand bleibt bewusst stehen:* Der Inhalt einer Zeichenkette bleibt im Text, wie bisher; nur die Kommentargrenzen ändern sich.
- **Muster für Importe und Deklarationen.** *Schicht-Abgrenzung:* Der Slice ändert die Vorbereitung des Texts, nicht, was darin gesucht wird.

## 2. Messung

Veröffentlichtes Image `v0.29.3`, Konfiguration aus dem Issue, je Zeile eine Datei unter `src/core/`; `⏎` steht für einen Zeilenumbruch, `H` für `java.net.http.HttpClient`.

| Quelle | heute | Soll |
|---|---|---|
| `` """⏎`⏎""" `` im Datei-Annotationsargument, danach `import/* */H` | still | `H` |
| ebenso, danach `import /* */ H` | still | `H` |
| ebenso, danach `/* */ import H` | still | `H` |
| ebenso, danach `import H` | `H` | unverändert |
| `"""⏎/*⏎"""`, `/* Lizenz */`, `import H`, `// siehe **/x` | still | `H` |
| `"${"/*"}"`, sonst wie oben | still | `H` |
| `"""a "/*" b"""`, sonst wie oben | still | `H` |
| `"""⏎/*⏎"""`, danach `import/* */H`, sonst nichts | still | `H` |

**Ursache:** `stripComments` in `internal/adapter/driven/extract/extract.go` kennt nur die Begrenzer `"`, `'` und `` ` ``. Eine mehrzeilige `"""`-Zeichenkette endet für ihn an der ersten Zeile; ihr
weiterer Inhalt gilt als Code.

**Der Lexer** (`ktLexer` in `kotlin_shape.go`) kennt Roh-Zeichenketten, Vorlagen und verschachtelte Kommentare. Gemessen:

- Er liest alle 27 328 lokalen Kotlin-Dateien ohne Fehler.
- 200 KB aus `$` kosten ihn 14 s: `dollarPrefixedString` sucht an jedem `$` bis ans Ende der Folge. Das trifft schon heute `shapes`, `qualified_names`, `implements` und `strings: ignore`.
- Vorlagen in Vorlagen (`"${"${…`) steigt er rekursiv ab, ohne Grenze.

**Regel:** Liest der Lexer die Datei, sind genau seine Kommentare Kommentar. Liest er sie nicht, gilt die bisherige Regel aus [ADR-0058](../../adr/0058-verschachtelte-blockkommentare.md).

## 3. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — höchstens drei Liefer-Punkte; die Closure-Pflichten darunter zählen nicht mit.

- [ ] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion): Jede Zeile der Tabelle aus §2
      ergibt ihr Soll; die Tabelle ist Teil der Testtabelle, und je Bedingung der Regel war eine Mutation rot. Zeilennummern bleiben gleich.
      Der Lexer ist für jede Eingabe linear und steigt nur bis zu einer festen Tiefe ab; darüber gilt die Datei als nicht lesbar, und der Lauf bricht nicht ab.
- [ ] Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regel; die alte Grenze für Kotlin ist überall gestrichen.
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
| `docs/plan/adr/` (neue ADR, `Proposed`) und ADR-Index | neu / update | Regel und Rückfall, verworfene Alternativen |
| `spec/spezifikation.md` | update | Schritt 4: womit Kotlin-Kommentare bestimmt werden; Tiefengrenze des Lexers |
| `internal/adapter/driven/extract/` (`extract.go`, `kotlin_shape.go`) | update | Kommentare aus dem Lexer, lineare `$`-Folge, Tiefengrenze |
| `internal/adapter/driven/extract/` (Testdatei) | neu | Testtabelle aus §2, Laufzeit, Tiefe |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Wirkung und verbleibende Grenze |

**Reihenfolge:** ADR → Spezifikation → Code → Tests. Danach ein Vergleich alt gegen neu über alle lokalen Kotlin-Dateien und über die lokalen Konfigurationen.

**ADR nötig?** Ja. [ADR-0058](../../adr/0058-verschachtelte-blockkommentare.md) hat genau diese Lösung als Alternative C verworfen und einen Re-Evaluierungs-Trigger gesetzt; Issue #31 löst ihn aus. Das Lastenheft
bleibt unberührt.

## 5. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Maintainer-Wort, erteilt am 2027-01-01; `Verantwortlich:` ist gesetzt, und `in-progress/` führt keinen anderen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next` (zu groß): Der Lexer braucht für gültiges Kotlin neue Grammatik, nicht nur Laufzeit und Tiefe.
- `in-progress` → `open` (blockiert): Der Vergleich über die lokalen Dateien zeigt verlorene Importe.

## 6. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln.

Die Testtabelle ist grün, `make gates` und `make verify` enden mit Exit 0, der Review-Report liegt vor, und die Closure-Notiz trägt einen Lerneintrag.

## 7. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst.

- **Der Lexer hält gültiges Kotlin für unlesbar:** Dann gilt still die alte Regel mit ihrer Grenze. — **Ausgang:** wird bei Closure gesetzt.
- **Der Scan wird langsamer,** weil der Lexer jede Kotlin-Datei liest. — **Ausgang:** wird bei Closure gesetzt.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

*(beim Abschluss ausfüllen — wird vor dem `git mv` nach `done/` gefüllt)*

## 9. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung.

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2027-01-01):

- `ADAPT`: `BEO-ADAPT/phantom-kommentar-reicht-weiter` (1×, offen) — trifft zu, für Kotlin ist sie der Gegenstand; für Rust bleibt sie.
  `BEO-ADAPT/laufzeit-unguenstiger-eingaben-ungeprueft` (1×, offen) — trifft zu, darum die Messung der `$`-Folge in §2 und der Satz dazu in der DoD.
  `BEO-ADAPT/rekursiver-pruefer-ohne-tiefengrenze` (1×, offen) — trifft zu, darum die Tiefengrenze.
  `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (12×, verkörpert) — trifft zu, darum die Mutation je Bedingung und je Aufrufstelle.
- `SPEC`: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert) — trifft zu, darum der Vergleich über den Bestand.
- `USER`: `BEO-USER/sprachgebundene-aussage-verallgemeinert` (4×, verkörpert) — trifft zu: Die Grenze wird für Kotlin gestrichen und für die übrigen Sprachen einzeln genannt.
- `ADR`: keine Einträge im Register, kein Treffer.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
