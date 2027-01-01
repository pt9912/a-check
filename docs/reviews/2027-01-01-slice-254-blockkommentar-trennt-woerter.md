# Review-Report: slice-254 — 2027-01-01

**Review-Art:** Code — geprüft gegen Slice-Plan, ADRs, Spezifikation und Hard Rules; unabhängiger Lauf in frischem Kontext.

**Gegenstand:** `5e824d36..9e95d95f` auf `main`, vor allem `d4e435d9` (ADR, Spezifikation) und `9e95d95f` (Code, Tests, Handbuch, CHANGELOG).

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

> **Zitier-Form.** Dieser Report friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** —
> `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den **geprüften Gegenstand** ist davon nicht betroffen — es
> zitiert den Stand des Laufs (`v6.13.0` · `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als Einstiegspunkt).

**Eingangs-Kontext:**

- Plan von `slice-254`; GitHub-Issue #29
- `ADR-0057` (Proposed), `ADR-0034`, `ADR-0002`
- `AC-FA-EXTRACT-001`, `AC-QA-02`, `SPEC-EXTRACT-001`
- `AGENTS.md` §3 (Hard Rules)

**Messung und Geltungsbereich:** 75 Zeilen in sieben C-Syntax-Sprachen, je eine Datei unter einer Schicht mit Rolle `domain` und `tech`-Muster
auf das importierte Symbol. Alt ist das in `a-check.mk` gepinnte Image `v0.29.1` (Digest `3db82928…`), neu `a-check:dev`, frisch gebaut aus
`9e95d95f`. Die Messung deckt die Import-Erkennung am gebauten Programm; dazu ein Baum mit fünf `constructs`-Mustern in C++, Kotlin und Python.
`forbidden_constructs`, Deklarationen und Grenz-Hinweise sind nur über die Tests und am Code geprüft. Ob die Quellen in den Sprachen
übersetzen, ist an den Sprachdefinitionen beurteilt, nicht mit Compilern gemessen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Gos Punkt-Import mit Blockkommentar bleibt still ungelesen: `import ./* */"evil"`, `import/* */. "evil"` und `./* */"evil"` im Block ergeben alt wie neu keinen Befund und keinen Hinweis; `import . "evil"` wird gelesen. Das Handbuch sagt dagegen für alle C-Syntax-Sprachen „stört sonst nicht“. Weder ADR noch Spezifikation nennen die Grenze. | `ADR-0057`, `SPEC-EXTRACT-001`, `AC-QA-02` | `docs/user/benutzerhandbuch.md:1626`, `docs/plan/adr/0057-blockkommentar-trennt-woerter.md` §Konsequenzen, `spec/spezifikation.md:234` | ja — Testfall in `make test` | Lexik-Vertrag ohne Sprach-Gegenprobe |
| F-2 | MEDIUM | Der neue Spec-Satz „Kompakte Formen ohne Whitespace nach `import`/`export` werden nicht gegriffen“ gilt nicht allgemein: TypeScript `import"evil"` und `import'evil'` werden gelesen (alt und neu gemessen). Die neue Handbuch-Zeile trägt dieselbe Verallgemeinerung. | `SPEC-EXTRACT-001` | `spec/spezifikation.md:236`, `docs/user/benutzerhandbuch.md:1623` | ja — Testfall in `make test` | Sprachgebundene Aussage verallgemeinert |
| F-3 | MEDIUM | Die ADR verlangt, dass Spezifikation, Handbuch und CHANGELOG Regel **und** Grenze nennen. Im Handbuch fehlt die Grenze der verschachtelten Kommentare; Kotlin `import/* /* */ */java.sql.Connection` ist still und widerspricht ebenfalls dem „stört sonst nicht“. Der CHANGELOG-Eintrag nennt keine der Import-Grenzen. | `ADR-0057` §Konsequenzen, Folgepflicht | `docs/user/benutzerhandbuch.md:1626`, `CHANGELOG.md:11` | nein — Urteil über Text | Grenze in Folgedokument nicht genannt |
| F-4 | LOW | Der Vertrag lässt rechts nur Wortzeichen und `"` zu. Eine Mutation, die rechts auch den Backtick zulässt, übersteht die ganze Suite; dasselbe gilt links für `)`. Geprüft sind rechts `'`, `.`, `(`, `{`, `×`, links `"`, `.` und Leerraum. | `ADR-0057` §Entscheidung | `internal/adapter/driven/extract/comment_gap_test.go:14` | ja — Mutation in `make test` | Bedingung ohne Mutation |
| F-5 | LOW | ADR und CHANGELOG nennen als falsche Symbole nur die `static…`-Formen. Gemessen ergab `v0.29.1` auch `java.sql.Connectionas` (Kotlin `…Connection/* */as C`) und `evilas` (Rust `use evil/* */as z;`). Beide sind jetzt richtig, aber weder genannt noch getestet. | `ADR-0057` §Kontext | `docs/plan/adr/0057-blockkommentar-trennt-woerter.md` §Kontext, `CHANGELOG.md:13` | ja — Testfall in `make test` | Aufzählung unvollständig |
| F-6 | INFO | Vorbestand, nicht durch diesen Slice: Lastenheft und Spezifikation sagen, TypeScript-Ziele mit `//` fielen dem Kommentar-Strip zu. Gemessen liest schon `v0.29.1` `import a from "https://evil/x"` als `https://evil/x`; das folgt aus `ADR-0034`. | `AC-FA-EXTRACT-001`, `SPEC-EXTRACT-001` | `spec/spezifikation.md:223`, `spec/lastenheft.md:741` | ja — Testfall in `make test` | Bestandsvertrag weicht vom Code ab |
| F-7 | INFO | Vorbestand ohne Bezug zu Kommentaren: Rust `pub use evil::x;` und `use ::evil::x;` sowie Go `import ("evil")` auf einer Zeile und Pfade in Backticks bleiben ohne Befund und Hinweis. Eine Textsuche in Lastenheft, Spezifikation und Handbuch fand dazu keine genannte Grenze. | `AC-QA-02` | `internal/adapter/driven/extract/extract.go:70` | ja — Testfall in `make test` | Import-Form still ungelesen |

**Einstufung F-2:** Der Skill führt nachweislich falsche Tatsachenbehauptungen unter HIGH. Hier MEDIUM, weil der Satz eine Grenze zu weit
angibt und nichts verdeckt; eine gelesene Zeile wird als ungelesen beschrieben, nicht umgekehrt.

**Gegenprüfung F-1:** Die Ursache steht im Code: `goSingle` und `goQuoted` verlangen `\s+` auf beiden Seiten des optionalen Alias `[\w.]+`. Der Punkt ist kein
Wortzeichen, also setzt `separatesWords` links und rechts von ihm kein Leerzeichen. Die Go-Spezifikation erlaubt den Punkt an dieser Stelle und behandelt
den Kommentar als Leerzeichen. Die Form `import/* */. "evil"` lässt sich als „kompakte Form nach `import`“ lesen, `import ./* */"evil"` und die
Block-Form nicht.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Vorher erkannt, jetzt nicht mehr (Importe) | geprüft, ohne Befund — keine der 75 Zeilen verliert ihren Befund |
| Tabelle aus §2 des Plans und Beispiele aus Issue #29 | geprüft, ohne Befund — alt und neu wie angegeben gemessen |
| C++ | geprüft, ohne Befund — vier Formen, alt und neu gleich; der Plan hatte C++ nur am Code gelesen |
| `constructs` am gebauten Programm | geprüft, ohne Befund — `foobar` in `foo/* */bar` und `extern"C"` in `extern/* */"C"` treffen nicht mehr (beides nur durch Zusammenwachsen), `dlopen(` in `dlopen/* */(` trifft weiter, `strings: ignore` folgt derselben Regel, Python unverändert, Zeilennummern gleich |
| `stripComments`, `separatesWords`, `skipBlock` | geprüft, ohne Befund — auch offener Kommentar am Dateiende und ungültiges UTF-8 (letzteres nur gelesen) |
| Mutationen | geprüft, Lücke siehe F-4 — 18 Mutationen in einer Kopie des Repos über `make test`: 16 rot an benannten Fällen von `TestBlockCommentGap`, 2 grün |
| Testkommentare | geprüft, ohne Befund |
| Kommentare im Code (`AGENTS.md` §3.7) | geprüft, ohne Befund — kein Kommentar beschreibt noch das alte Verhalten |
| Doku mit altem Verhalten (`spec/`, `docs/user/`, `README.md`, `harness/`) | geprüft per Textsuche nach Kommentar-/Strip-Stellen; nur F-6 |
| ADR-Form, Index, `Schärft:`, Status `Proposed` | geprüft, ohne Befund — `ADR-0034` bleibt unberührt |
| Sprachbelege der ADR | geprüft aus Kenntnis der Sprachdefinitionen, nicht neu abgerufen; ohne Befund |
| Referenz-Richtung, Suppression, Commit-Schnitt | geprüft, ohne Befund |
| Vorkommens-Zählung in §2 des Plans (27 978 Dateien) | **nicht** nachgemessen |
| `make gates` | Exit 0 auf `9e95d95f` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 2 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Lexik-Vertrag ohne Sprach-Gegenprobe · Sprachgebundene Aussage verallgemeinert · Grenze in Folgedokument nicht
genannt · Bedingung ohne Mutation · Aufzählung unvollständig · Bestandsvertrag weicht vom Code ab · Import-Form still ungelesen

## Verdikt

**Merge-blockierend:** ja — F-1, F-2 und F-3. Die Regel selbst und ihr Code halten, was Issue #29 verlangt, und verlieren keinen gemessenen
Import. Offen ist, was Vertrag und Handbuch über die Grenzen sagen. `ADR-0057` bleibt bis zur Klärung `Proposed`.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure. F-6 und F-7 sind Vorbestand und brauchen in
diesem Slice keine Aktion. Dieser Report ersetzt keine Verifikation gegen die DoD.

## Nachprüfung — Commits `1d2b9994` und `7390dd4a`

Gleicher Prüfer, gleiche Regeln. Verdikt und Summary oben gelten für den ersten Stand, dieser Abschnitt für `7390dd4a`. Die Commits ändern Texte und
Tests, nicht den Programmcode.

**Messungen:** 38 Zeilen in sechs C-Syntax-Sprachen (ohne C++), alt `v0.29.1`, neu `a-check:dev`, frisch gebaut aus `7390dd4a`. Geprüft ist je genannter Grenze
die Form selbst und mindestens eine Nachbarform: mit Leerraum, im Block, mehrzeilig, hinter dem Namen. Die Aussagen in §4 (`constructs`) sind unverändert und schon im
ersten Lauf gemessen. `make gates` endet auf `7390dd4a` mit Exit 0.

| Befund | Stand |
|---|---|
| F-1 | behoben. Spezifikation, Handbuch, ADR, CHANGELOG und Plan §1 nennen den Punkt-Import als Grenze, „stört sonst nicht“ ist weg; beide Formen sind Testfälle |
| F-2 | teilweise. `import"evil"` fällt in TypeScript nicht mehr unter die Grenze und ist getestet; der Ersatzsatz ist für mehrzeilige Importe wieder zu weit: N-1 |
| F-3 | behoben. Das Handbuch nennt verschachtelte Kommentare, der CHANGELOG die Grenzen mit Kommentar. Randfall: N-2 |
| F-4 | behoben. Beide Mutationen sind jetzt rot: `backtick_on_the_right` und `paren_on_the_left` |
| F-5 | behoben. Kotlin `evil.Bas` und Rust `evilas` sind nachgemessen, genannt und getestet |
| F-6, F-7 | ohne Aktion, wie vorgesehen; Benennung in der Closure |

**Trägt die Entscheidung zum Go-Punkt-Import?** Ja. Nach dem Entfernen des Kommentars steht dort `import ."evil"`, und diese Form liest a-check auch ohne
Kommentar nicht (gemessen). Die Grenze liegt also wie bei `import{a}` im Import-Muster, das Plan §1 ausschließt. Über die Kommentar-Regel wäre
`import/* */. "x"` nicht zu lösen, ohne `java.sql/* */.X` zu brechen. Der Fall bleibt ohne Hinweis im Lauf; `AC-QA-02` ist durch die ausgewiesene Grenze erfüllt.

### Neue Befunde

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | „TypeScript: `import` oder `export` direkt vor `{`“ bleibt nicht immer ohne Import. Mehrzeilig wird das Ziel über die Schlusszeile gelesen: `import{⏎a⏎} from "evil"`, `import/* */{⏎a⏎} from "evil"` und `export{⏎a⏎} from "evil"` ergeben alle einen Befund, alt wie neu. Handbuch und ADR sagen dasselbe wie die Spezifikation. | `SPEC-EXTRACT-001` | `spec/spezifikation.md:238`, `docs/user/benutzerhandbuch.md:1623`, `docs/plan/adr/0057-blockkommentar-trennt-woerter.md` §Konsequenzen | ja — Testfall in `make test` | Sprachgebundene Aussage verallgemeinert |
| N-2 | LOW | Die Grenze der verschachtelten Kommentare nennt nur den Platz vor dem Namen. Mitten im Namen entsteht ein gekürztes Symbol: Kotlin `import evil./* /* */ */B` ergibt `evil.`. Ein `tech`-Muster auf den vollen Namen träfe dann nicht. | `SPEC-EXTRACT-001`, `AC-QA-02` | `spec/spezifikation.md:241`, `docs/user/benutzerhandbuch.md:1626` | ja — Testfall in `make test` | Grenze unvollständig genannt |
| N-3 | LOW | „Enthält der Kommentar einen Zeilenumbruch, liest a-check nur, was auf derselben Zeile steht“ trifft nicht jede Form: Im Go-Block wird `x/*⏎*/"evil"` auf der Folgezeile gelesen, in TypeScript `import {a/*⏎*/} from "evil"` ebenso. Der Satz stand schon im ersten Stand und fiel dort nicht auf. | `SPEC-EXTRACT-001` | `docs/user/benutzerhandbuch.md:1630` | ja — Testfall in `make test` | Sprachgebundene Aussage verallgemeinert |
| N-4 | LOW | Der neu gefasste Handbuch-Absatz nennt den Geltungsbereich „C-Syntax-Sprachen“ nicht mehr und lässt den Fall Wort und `"` weg, den Go `import/* */"x"` braucht. §4 nennt beides. | `ADR-0057` §Entscheidung | `docs/user/benutzerhandbuch.md:1629` | nein — Urteil über Text | Sprachgebundene Aussage verallgemeinert |

### Negativbefunde der Nachprüfung

| Bereich | Ergebnis |
|---|---|
| TypeScript, einzeilig | gemessen, ohne Befund — `{` und `*` nach `import` und `export`, mit und ohne Kommentar, bleiben ungelesen |
| Go | gemessen, ohne Befund — mit Leerraum neben dem Kommentar wird der Punkt-Import gelesen, wie der Text sagt. `import x"evil"` bleibt ungelesen und ist nicht genannt; Vorbestand wie F-7 |
| Kotlin, Rust: verschachtelt vor dem Namen | gemessen, ohne Befund; hinter dem Namen wird richtig gelesen |
| ADR-Beispielzeile `f()/* */b`, CHANGELOG, Historien, Plan §1 | geprüft, ohne Befund |
| Bestandssatz in `SPEC-EXTRACT-001` Schritt 3 zu kompakten Formen | unverändert und weiter zu weit (`import"evil"` wird gelesen); Vorbestand, gleiche Stelle wie F-6 |

### Aktualisiertes Verdikt

**Merge-blockierend:** ja — allein wegen N-1, einem Satz in drei Dokumenten. Offen sind 1 MEDIUM, 3 LOW und 2 INFO (F-6, F-7, ohne Aktion). Der Programmcode ist ohne
offenen Befund. **Neue Finding-Klasse:** Grenze unvollständig genannt.

## Zweite Nachprüfung — Commit `09381319`

Geprüft ist nur dieser Diff; er ändert ausschließlich Texte. Gemessen sind 28 Zeilen in sieben C-Syntax-Sprachen mit `v0.29.1` und mit `a-check:dev`, frisch gebaut
aus `09381319`. `make gates` endet mit Exit 0.

| Befund | Stand |
|---|---|
| F-2, N-1 | behoben in Spezifikation, Handbuch, ADR und CHANGELOG. `import{a} from …` auf einer Zeile bleibt ungelesen, `import{⏎a⏎} from …` und `import{a⏎} from …` werden gelesen |
| N-2 | behoben. Kotlin `import evil./* /* */ */B` ergibt `evil.`, wie beschrieben. Randfall: N-5 |
| N-3 | behoben. „Als getrennte Zeilen“ stimmt in Go, TypeScript, Kotlin, Java, C# und C++ |
| N-4 | behoben |
| Nachbarsatz Schritt 3 (TypeScript) | behoben, stimmt mit der Messung überein. Der Satz davor zu URL-Importen bleibt F-6 |
| Nachbarsatz Go `import x"…"` | behoben. Ungelesen einzeln und im Block; mit Kommentar vor dem Pfad gelesen |

### Neue Befunde

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-5 | LOW | Die Liste der Grenzen beginnt mit „jeweils ohne Import“, der Punkt zu Kotlin und Rust nennt aber ein gekürztes Ziel. Steht hinter dem inneren Kommentar noch Text, entsteht daraus sogar ein fremdes Symbol: `import/* /* */ evil */a.B` ergibt `evil`, in Rust ebenso. | `SPEC-EXTRACT-001` | `spec/spezifikation.md:237`, `spec/spezifikation.md:241` | ja — Testfall in `make test` | Grenze unvollständig genannt |
| N-6 | INFO | Umgebrochen vor `as` bleibt auch die `*`-Form ungelesen: `import/* */*⏎as n from "evil"`. Die Texte nennen nur den Fall mit `from` auf derselben Zeile. Ein solcher Umbruch ist ungewöhnlich. | `SPEC-EXTRACT-001` | `spec/spezifikation.md:238` | ja — Testfall in `make test` | Grenze unvollständig genannt |

### Aktualisiertes Verdikt

**Merge-blockierend:** nein. Kein HIGH oder MEDIUM ist offen. Offen sind 1 LOW (N-5) und 3 INFO (N-6, F-6, F-7); über N-5 entscheidet der Implementer, F-6 und F-7
werden in der Closure benannt. Aus Sicht des Reviews steht `Accepted` für `ADR-0057` nichts entgegen.
