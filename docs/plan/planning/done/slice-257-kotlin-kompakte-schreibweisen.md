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

**Lerneintrag — Form:** geschärfte Regel.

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

- [x] [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) und
      [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003): Jede Zeile der Tabelle aus §2 ergibt ihr Soll; die Tabelle ist Teil der Testtabelle, und je Bedingung war eine Mutation rot.
- [x] Lastenheft, Spezifikation, neue ADR samt Index, Benutzerhandbuch und CHANGELOG `[Unreleased]` nennen die Regeln; die Grenze „nur die erste Direktive“ gilt überall nur noch für die anderen Sprachen.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §7 trägt einen Ausgang.
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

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

- **Falsche Befunde:** Text hinter einem Import, der kein Import ist, wird als zweite Direktive gelesen. — **Ausgang:** *entfallen*, gestrichen mit Begründung: Eine Direktive braucht ihr Schlüsselwort und einen Namen an einer festen Stelle;
  im Vergleich mit dem Parser des Compilers gab es auf dem Bestand keinen falschen Import. Den Sonderfall eines Bezeichners namens `import` nennt die ADR.

## 8. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register · `grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Lerneintrag — Form: geschärfte Regel.** Die erste Fassung strich den Hinweis „zweite Direktive“, weil sie alle Direktiven zu lesen glaubte. Die Grammatik erlaubt Umbrüche, die sie nicht kannte; drei Formen waren damit stiller als vorher.

**Geliefert:** Kotlin-Direktiven kommen aus dem Lexer, ein Kommentar am Punkt unterbricht keinen Namen, CR allein beendet eine Zeile, und jedes ungelesene `import` mit Namen steht im Hinweis.
[ADR-0060](../../adr/0060-kotlin-direktiven-aus-dem-lexer.md), Lastenheft 0.43.0, Spezifikation 0.55.0, Handbuch 1.67, CHANGELOG. Die Wortbildung für Namen ist linear (F-9 aus slice-256).

**Belege:** `make ci`, `make gates` und `make verify` mit Exit 0. Jede Zeile aus §2 ergibt ihr Soll; die 18 Dateien aus Issue #31 ergeben 18 Befunde. 24 lokale Konfigurationen melden wie `v0.29.3`. In gut 27 300 lokalen Kotlin-Dateien fiel
kein Import außerhalb einer Zeichenkette weg, außer `import org . apache …`, der statt `org` jetzt ganz gelesen wird. Gegen den Parser des Kotlin-Compilers 2.4.20 (Review): 24 634 Dateien mit 320 309 Importen, keiner still, kein falscher Hinweis.
Laufzeit des neuen Lesens über den Bestand: rund 0,3 bis 0,5 ms je Datei zusätzlich.

**Mutationen** (92, alle rot), nach dem Test, der sie fängt:

- `TestKotlinDirectives`: Punkt am Ende verloren · fuehrender Leerraum · nur echtes Zeilenende beginnt Zeile · nextOnLine ueber Umbruch · Kommentar mit Umbruch trennt · offene Klammer springt · Umbruch vor Punkt · Umbruch hinter Punkt · kein Rueckfall-Hinweis · Notiz ohne Schalter · ws letzter gewinnt · Leerraum vor Doppelpunkt · Umbruch hinter Doppelpunkt · Annotationszeile endet an nl · Stern nur ohne Umbruch · Stern ohne Leerraum · as ohne Umbruch · Semikolon ohne Umbruch · zweites Semikolon · Backticks im Symbol · Importe doppelt · Operatoren · ohne as · ohne in · ohne is · ohne else · BOM Rueckfall · zweites Semikolon Umbruch.
- `TestKotlinDirectiveItems`: Backticks im Pfad · keine Datei-Annotation · kein Backtick-Name · Stern nicht verbraucht · Alias nicht verbraucht · lokaler Name mit Backtick · Kommentar vor Punkt trennt · Kopf in Kette egal · Kopf bei Typen egal · ws nicht verschmolzen · Kette: Kommentar vor Punkt · Kette: Kommentar hinter Punkt.
- Abbruch oder Zeitgrenze: offene Annotation erneut gesucht · erstes Element · offene Klammer nicht gemeldet · Bezeichner quadratisch · Dateiende hinter `file:` · Dateiende hinter Punkt.
- `TestKotlinTypes_Scope`: nur erste Direktive · package keine Direktive · Stern · kein Alias · Alias im Scope · Stern im Scope.
- `TestKotlinStripInScan`: Leerraum hinter Direktive · kein Semikolon · Kopf leer · Hinweis auch lesbar · immer Rueckfall · Hinweis auch gelesen.
- `TestKotlinUnreadImports`: i nicht weiter · jede Stelle beginnt Zeile · nl egal · jede Annotation · Klammer auf egal · eckige Klammer · Klammer zu egal · Tiefe egal · Annotation ueber Zeilenende · Literal als Name · leeres Symbol · Zeilenende als Leerraum · Doppelpunkt egal · Annotationsname als Direktive · geschlossene Annotation am Dateiende · kein Hinweis Name · Hinweis fuer package · Hinweis ohne Name · Hinweise fallen weg.
- `TestNestedCommentScan`: dot bleibt.
- `TestReadKotlinText_Switches`: Kopf einer zu viel.
- `TestQualifiedNames_ImportAndIgnore`: package als Import · Kopf bei Namen egal · Wort mit Punkt.
- `TestKotlinLoneCR`: CRLF wird LF LF · CR am Ende · CR bleibt · Konstrukte roh.
- `TestQualifiedNames_Table`: Kommentar hinter Punkt trennt · Leerraum trennt nicht · ws nicht im Item · Tabs/Blank als Kommentar.
- `TestKotlinWordToken`: Ziffern keine Wortbytes · ohne Zusammenfassen.

**Review:** [Report](../../../reviews/2027-01-01-slice-257-kotlin-direktiven-aus-dem-lexer.md) — 1 HIGH, 6 MEDIUM, 2 LOW, 2 INFO. F-1 bis F-9 und F-11 behoben; F-10 (`implements` quadratisch bei sehr vielen Deklarationen in einer Zeile) betrifft nur ungültiges Kotlin und bleibt.
Die Nachprüfung fand F-12 (MEDIUM, drei Bedingungen ohne Test) und F-13 bis F-16 (LOW und INFO), behoben oder als Grenze benannt. Die zweite Nachprüfung bestätigte das.

**Was hat funktioniert:** der Vergleich mit dem Parser des Compilers, auf dem Bestand und mit zufälligen gültigen Dateien. Der Bestand allein zeigte keine der Formen aus F-1.

**Was ging anders als geplant:** Statt dreier Muster liest der Lexer die Direktiven. Die erste Fassung brauchte dafür achtmal so lange wie der alte Weg; erst Wörter als ein Token machten sie brauchbar.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-257`), zwei Sätze: Auffang-Hinweis und Laufzeit.
Auslöser: Review F-1 und `BEO-ADAPT/laufzeit-unguenstiger-eingaben-ungeprueft` bei 3×.

**Beobachtungs-Register (`../observations/`):** `evidence/slice-257.md` ergänzt in `BEO-ADAPT/laufzeit-unguenstiger-eingaben-ungeprueft` (3×, jetzt verkörpert), `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
und `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`. Keine neue Beobachtung.

**Folge-Slices:** slice-258 (Byte-Order-Mark und CR in den übrigen Sprachen), liegt in `open/`.

**Risiken aus §7:** gestrichen mit Begründung.

**Drei Paarungen:** Anker — der Zielort trägt `seit slice-257` · Folge-Slice — slice-258 liegt als Datei in `open/` · Register — alle drei Pfade
existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2027-01-01).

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
