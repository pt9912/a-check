# Review-Report: slice-236 (zweiter Delta-Re-Review) — 2026-12-01

**Review-Art:** zweiter Delta-Re-Review (Modul 10). Der Lauf ist unabhängig und hat einen frischen
Kontext, er ist kein Selbst-Review. Geprüft wird das Fix-Delta gegen die Findings H-6, M-7 bis M-11,
L-9 bis L-13 und I-4 des Delta-Reviews dieses Slice. Geprüft wird außerdem, ob die Neufassung neue
Fehler einführt: zwischen Lastenheft, ADR und Spezifikation, gegenüber dem Lexer, auf dem die
Umsetzung aufsetzt, gegenüber der Kotlin-Sprache und gegenüber den Hard Rules. Die Häufigkeiten habe
ich an den lokalen Checkouts von d-migrate, belief-agent und open-iam selbst gemessen. Ich habe dort
nur gelesen, die Zähl-Skripte liegen im Scratch-Verzeichnis des Laufs.

**Gegenstand:** Commit `f6aac09` (slice-236, AC-FA-EXTRACT-003, AC-FA-RULE-015, ADR-0050). Das ist das
Fix-Delta auf `b29ff2c`.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `f6aac09` fest.

**Eingangs-Kontext:**

- Delta-Review dieses Slice (`2026-12-01-slice-236-jvm-textmodell-delta.md`), erster Review
  (`2026-12-01-slice-236-jvm-textmodell-anforderung.md`)
- ADR-0050 (Stand `f6aac09`, Proposed)
- AC-FA-EXTRACT-003, AC-FA-RULE-015 samt Historie-Zeile 0.35.0 des Lastenhefts
- SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkte 1 und 2, SPEC-RULE-001 *Schnittstellen-Herkunft*,
  Historie-Zeile 0.45.0 der Spezifikation
- slice-237, slice-238 (`open/`), Kopf von slice-236
- Code: `internal/adapter/driven/extract/kotlin_shape.go`. `lexKotlin` gibt je Rune ein Code-Token
  aus, Zeichenketten, Zeichen-Literale und Backtick-Bezeichner als je ein Literal-Token. Leerraum und
  Kommentare werden zu einem Token mit Zeilenumbruch-Merker. `>>`, `->`, `>=`, `?`, `*` und `@` sind
  damit Folgen einzelner Code-Token.
- `AGENTS.md` §3
- Kotlin-Spezifikation *Linked scopes*: umschließende Klassifizierer vor der Datei, in der Datei
  explizite Importe, dann dasselbe Paket, dann Stern-Importe
- Konsumenten (nur gelesen): d-migrate (`0d43baf82`), belief-agent, open-iam

---

## Stand der Findings des Delta-Reviews

| ID | Stand | Begründung |
|---|---|---|
| H-6 | behoben | Nur `(`/`[`/`{` zählen die Ebene. `Base(a > b), Clock` und `Base(a < b), Clock` ergeben `Base`, `Clock`. Kotest `FunSpec({ … (it as Long) >= 0 … })` liegt auf Ebene ≥ 1, und das Listen-Ende `{` gilt jetzt ausdrücklich „auf Ebene 0“. Typargumente nach dem Typnamen sind balanciert: `Map<String, List<Int>>` (`>>` sind zwei Token, beide schließen), `Comparable<in T>`, `Foo<*>`, `Foo<Bar?>`, `Handler<(A) -> B>` (das `(` darin hebt die Ebene und senkt sie wieder, `->` schließt nicht). `by Foo(a < b)` steht in `(…)`. Rest an seltenen Formen → L-16 |
| M-7 | teilweise | Die falsche Herkunftsangabe („nachgezählt im Review“) ist weg. Die ADR nennt jetzt „rund 460“ und drei Zähler. Ohne Beschreibung bleibt der eigene Zähler mit 452. Die Begründung für die Abweichung trägt der Report nicht → L-14 |
| M-8 | behoben | Alle drei Straten prüfen den Import jetzt vor dem Paket, so auch Kotlin. Der Rest liegt in der Semantik von „Stufe trifft“ → M-12 |
| M-9 | behoben, neuer Fehler | Das Listen-Ende hängt nicht mehr an der Anweisung. `data class Ok<T>(…) : ImportStep<T>` mit `class B : Y, Z` in der nächsten Zeile endet am Zeilenumbruch, denn davor steht `>` und danach `class`. Dieselbe Regel beendet die Liste aber auch direkt nach `:` → H-7 |
| M-10 | behoben bis auf Rest | Stufe (2) löst über die umschließenden Deklarationen auf. `CheckPreflightGate { sealed interface Decision { data object Proceed : Decision } }` führt über die äußere auf `….CheckPreflightGate.Decision`. Das unbenannte `companion object` heißt `Companion`, und eine Datei ohne Schicht ist geregelt. Offen: Was „umschließt“, ist nicht definiert, und „als eigene“ lässt zwei Lesarten zu → L-15 |
| M-11 | teilweise | Der `tech`-Zweig ist ergänzt. Die Spezifikation koppelt den Hinweis aber an den „folgenden **Namen**“, und ein Name hat laut Definition mindestens zwei Segmente. Das Beispiel aus M-11 erfasst sie damit nicht → M-13 |
| L-9 | behoben | Im Kopf schließt `->` nicht (`class H<F : (A) -> B>`). Die Parameterliste ist nur über `(`/`)` balanciert, und ein Eintrag darf mit Annotationen beginnen. Rest: qualifizierte Annotationen → L-16 |
| L-10 | behoben | Eine `import`-Zeile braucht einen folgenden Bezeichner, ein Aufruf `import(…)` ist keine solche Zeile. `package` ist ein hartes Schlüsselwort und braucht die Ausnahme nicht |
| L-11 | behoben | slice-237 und slice-238 nennen den Hinweis des Kotlin-Textmodells, die Alias-Form ist entfallen. slice-238 §6 deckt sich mit der Mehrdeutigkeits-Regel |
| L-12 | behoben | Es heißt jetzt „`object`, auf das kein Bezeichner folgt“, damit trifft `object : X` mit Leerraum. Unbalancierte Klammern: Seit `<` nicht mehr zählt, bleibt nur der Randfall eines Arguments `foo(object : A, b)` ohne Rumpf, gemessen 0 |
| L-13 | behoben | „zu einem eigenen Vorgang“; `grep Regel-Kennung spec/` ohne Treffer |
| I-4 | unverändert | INFO, keine Aktion erwartet |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-7 | HIGH | Die Liste endet „an einem Zeilenumbruch auf Ebene 0, wenn das letzte Code-Token davor kein `,` und das erste danach kein `,` ist“. Das gilt auch für den Umbruch direkt nach `:`, denn davor steht `:`. Die Form `class X(…) :` + Umbruch + `Base(…), Port {` gibt damit **keinen** Supertyp her. ktlint bricht lange Köpfe genau so um. Gemessen mit zwei Zählern (`grep`, Perl über den ganzen Dateitext): d-migrate 44 Köpfe, davon 31 in `src/main`; belief-agent 0, open-iam 0. Fünf davon verlieren eine gescannte Schnittstelle: `YamlWrittenScalars.kt:95`, `:100`, `:105`, `:110`, `:115` (`BooleanNode(value), WrittenScalar {`). `WrittenScalar` ist `internal interface` in `SchemaNodeParserSupport.kt:21`, wird importiert und wäre über Stufe (3) auflösbar. Ein Befund `implements` verschwindet damit still, die nicht fail-sichere Richtung gegen AC-QA-02. Das Lastenheft trägt dieselbe Regel („bis zu einem Zeilenende ohne Komma“). Sein Kriterium *Boundary (Formen)* verlangt „über mehrere Zeilen verteilt“ drei Supertypen, ohne zu sagen, wo umbrochen wird. Bei einem Umbruch nach `:` erfüllt die Spezifikation das Kriterium nicht. | SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkt 2; ADR-0050 §4; AC-FA-RULE-015; Reviewer-Skill HIGH „Spec-Slice ohne Gegenprobe“ | `spec/spezifikation.md:371-372`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:74-76`; `spec/lastenheft.md:568`, `:588-591` | ja — Durchspielen von `class A(x: X) :` + Umbruch + `B(x), I {`; Zählung über `*.kt` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| H-8 | HIGH | Die Historie-Zeile 0.45.0 der Spezifikation gehört zur aktuellen Version (Kopf: 0.45.0). Sie beschreibt die Supertyp-Listen „mit `<…>` als Klammer“ und die Regel `implements` „mit vierstufiger Auflösung“. Der Rumpf derselben Version sagt das Gegenteil: Die Ebene zählen nur `(`, `[`, `{`, und die Auflösung hat fünf Stufen. Die Historie-Zeile 0.35.0 des Lastenhefts nennt die Auflösung „über ausgeschriebenen Namen, Import, Paket oder Stern-Import“ ohne die umschließenden Deklarationen. Sie sagt außerdem ohne Bedingung, dass das Bruchstück „in einem eigenen Hinweis“ steht. Das Delta hat den Rumpf geändert und beide Zeilen stehen lassen. | `AGENTS.md` §3.4 (Spec-Straten als kanonische Quelle); Reviewer-Skill HIGH „nachweislich falsche Tatsachenbehauptung“ | `spec/spezifikation.md:989`; `spec/lastenheft.md:1250` | ja — Wortvergleich Historie ↔ Rumpf | Historie-Zeile hinter dem Delta zurück |
| M-12 | MEDIUM | „Eine Stufe trifft, wenn der volle Name im Index steht“, und der Index führt nur gescannte **Schnittstellen**. Findet eine höhere Stufe einen fremden Typ oder eine gescannte Klasse, verdeckt das die tieferen Stufen also nicht. Die Auflösung fällt weiter. Kotlin bricht dagegen am ersten Gültigkeitsbereich ab, der den Namen überhaupt führt. Beispiel: `import java.time.Clock` mit `import dev.x.domain.*`, wobei `dev.x.domain.Clock` ein Port ist. `class SystemClock : Clock` ist in Kotlin `java.time.Clock`. Laut Vertrag verfehlt Stufe (3) den Index, Stufe (5) trifft `dev.x.domain.Clock`, und das ergibt einen falschen Befund `implements`. Dasselbe gilt für eine Klasse gleichen Namens in einer umschließenden Deklaration. Alle drei Straten nennen das „Kotlins Reihenfolge“, und keines nennt die Abweichung im Out-of-Scope. Gemessen: 0 Dateien in d-migrate, belief-agent und open-iam haben einen expliziten Import eines nicht indizierten Namens, für den es eine gleichnamige Schnittstelle im Paket oder hinter einem Stern-Import gibt und der als Supertyp vorkommt. | SPEC-RULE-001 *Schnittstellen-Herkunft*; ADR-0050 §5; AC-FA-RULE-015; Kotlin *Linked scopes* | `spec/spezifikation.md:645-650`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:85-91`; `spec/lastenheft.md:569-572` | ja — Testfall je Stufe mit einem nicht indizierten Treffer darüber | Auflösungs-Regel deckt eine Sprachform nicht |
| M-13 | MEDIUM | Die Spezifikation macht das Bruchstück zur Fundstelle, wenn „die Verbindung mit dem folgenden **Namen**“ `package_base` oder `tech` trifft. *Name* ist im selben Punkt definiert als Bezeichner (`.` Bezeichner)**+**, also mindestens zwei Segmente. Der Rest nach einem Umbruch ist meist ein einzelner Bezeichner: `fun read(rs: java.sql.` + Umbruch + `ResultSet)` (das Beispiel aus M-11), `dev.example.adapters.persistence.` + `JdbcOrderRepository`, `java.sql` + Umbruch + `.ResultSet`. Liest man die Definition wörtlich, gibt es keinen folgenden Namen und keine Verbindung. Das Bruchstück zählt dann nicht und steht in keinem Hinweis, der Verstoß verschwindet still. Das Lastenheft sagt dagegen „Verbindung mit dem Rest“. Sein Out-of-Scope verspricht weiter für **alle** „Namen über einen Zeilenumbruch (sie stehen im Hinweis …)“, die Beschreibung nur unter Bedingung. | AC-FA-EXTRACT-003 ↔ SPEC-EXTRACT-001 Punkt 1; AC-QA-02 | `spec/spezifikation.md:356-360`; `spec/lastenheft.md:772-774`, `:805-806` | ja — Wortvergleich; Durchspielen von `java.sql.` + `ResultSet` | Zusage weiter als ihre Definition |
| L-14 | LOW | Die ADR führt die Spanne 452/463/468 darauf zurück, dass die Zähler „sich in der Behandlung von Zeilenanfängen unterscheiden“. Der Delta-Review beschreibt seine zwei Zähler anders: `grep -a` ohne `import`/`package` gegen Perl ohne Zeichenketten. Der Unterschied zwischen 463 und 468 liegt also bei den Zeichenketten. Der Zähler „dieses Laufs“ (452) bleibt ohne Werkzeug und ohne Geltungsbereich. | ADR-0050 §Kontext; Mess-Regeln 1 und 2 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:37-39` | ja — Abgleich mit dem Delta-Review | unbelegte Messzahl mit falscher Herkunftsangabe |
| L-15 | LOW | Stufe (2) und der volle Name im Index hängen an den „umschließenden Deklarationen“. Was eine Deklaration umschließt, also wo ihr Rumpf beginnt, sagt kein Stratum. Das Lastenheft nennt „bis zum Rumpf“, die Spezifikation nur das Listen-Ende. Bei einer Liste, die an einem Zeilenumbruch endet, oder bei einer Deklaration ohne Liste ist offen, ob das nächste `{` ihr Rumpf ist. Bei `class Marker` gefolgt von `fun f() { … }` ist es das nicht. Für ein anonymes `object` als umschließende Deklaration fehlt ein voller Name. „Eine Datei ohne Schicht zählt als eigene“ lässt zwei Lesarten zu: jede Datei ohne Schicht als eigene Schicht, oder „ohne Schicht“ als ein gemeinsamer Wert. Je nach Lesart entsteht bei zwei Dateien ohne Schicht ein Hinweis oder keiner. | SPEC-EXTRACT-001 Punkt 2; SPEC-RULE-001 | `spec/spezifikation.md:376-381`, `:651-652`; `spec/lastenheft.md:568` | ja — Wortvergleich | Auflösungs-Regel deckt eine Sprachform nicht |
| L-16 | LOW | Seltene Formen, an denen die neue Grammatik falsch trennt oder abbricht. Gemessen erscheint keine davon in den drei Konsumenten. (a) Ein Komma in `<…>`, das nicht direkt auf den Typnamen des Eintrags folgt, trennt auf Ebene 0 und erzeugt einen Schein-Eintrag. Beispiele: Funktionstyp-Eintrag `(A) -> Map<K, V>` (Eintrag `V>`), `suspend (A) -> Map<K, V>`, generischer Aufruf oder Cast in `by create<A, B>()`. (b) Ein `{` auf Ebene 0 im `by`-Ausdruck beendet die Liste, und spätere Einträge fallen weg. Beispiele: SAM-Konstruktor `by Clock { 0L }`, `by object : Clock { … }`. Ebenso endet die Liste an einem Umbruch vor `.call()` im `by`-Ausdruck. (c) Qualifizierte Annotationen `@a.b.Inject` sind weder im Kopf noch im Eintrag `@Name` und beenden den Kopf ohne Liste. (d) „folgt direkt `<`“ sagt nicht, ob ein Leerraum-Token dazwischen erlaubt ist (`B <T, U>`). Ebenso offen ist, ob die Ende-Regel an einem Umbruch auch innerhalb übergangener Typargumente greift (`B<` + Umbruch + `C,` …). Gemessen in d-migrate, belief-agent und open-iam: 0 Funktionstyp-Supertypen, 0 `by` mit Lambda, 0 generische Aufrufe mit Komma in `by`, 0 qualifizierte Annotationen im Kopf, 0 Typargumente über Zeilen in Supertyp-Listen. | SPEC-EXTRACT-001 Punkt 2; ADR-0050 §4 („Ein Vergleich … berührt die Liste nicht“ stimmt; die Aussage zu Kommata deckt diese Formen nicht) | `spec/spezifikation.md:367-376`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:69-80` | ja — Durchspielen je Form | Lexik-Vertrag ohne Gegenprobe an der Sprache |

### Adversarische Verifikation der HIGH-Findings

- **H-7:** Gegenlesart geprüft: Vielleicht greift die Ende-Regel erst nach dem ersten Eintrag. Das
  steht in keinem Stratum. Die Spezifikation sagt „die Liste endet … an einem Zeilenumbruch auf
  Ebene 0, wenn das letzte Code-Token davor kein `,` … ist“. Die Liste beginnt mit dem `:`. Der
  Umbruch danach liegt in ihr auf Ebene 0, und das letzte Code-Token davor ist `:`. Die ADR („vor dem
  kein `,` steht“) und das Lastenheft („bis zu einem Zeilenende ohne Komma“) sagen dasselbe. Zweite
  Gegenlesart: Das `:` gehört nicht zur Liste, also gibt es „davor“ kein Code-Token der Liste. Dann
  ist die Bedingung „kein `,`“ leer erfüllt, und die Liste endet ebenfalls. Der Lexer liefert den
  Umbruch als Leerraum-Token mit Merker (`space`/`consumeSpace` in `kotlin_shape.go`). Ein
  Zeilenkommentar hinter `:` ändert daran nichts, denn sein Token verschmilzt mit dem Umbruch. Die
  fünf Fälle in `YamlWrittenScalars.kt` habe ich am Quelltext nachgelesen. Die Datei importiert
  `dev.dmigrate.format.WrittenScalar` (Zeile 15), die Schnittstelle steht in
  `SchemaNodeParserSupport.kt:21`. Belegt ist damit ein stiller Verlust in einer realen Datei.
  Heute liegen beide Dateien im selben Modul. Ob daraus ein fehlender *Befund* wird, hängt an der
  Schicht-Konfiguration. Der Mechanismus und die Vorbedingung sind belegt.
- **H-8:** Gegenlesart geprüft: Eine Historie-Zeile beschreibe den Stand bei ihrer Entstehung. Die
  Version ist aber unverändert 0.45.0 (Kopf der Spezifikation), und die Zeile ist die einzige für den
  Inhalt dieser Version. Kein Zeilen-Eintrag sagt, dass 0.45.0 inzwischen anders lautet.
  `git show b29ff2c` zeigt, dass Zeile und Rumpf dort übereinstimmten (`<…>` als Klammer, vier
  Stufen). `f6aac09` ändert nur den Rumpf. Beim Lastenheft ist die Lage gleich: Kopf 0.35.0, Zeile
  0.35.0.

Widerspricht der Implementer einem HIGH, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz). Ein Finding
wird nicht herabgestuft, nur weil widersprochen wird.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Supertyp-Liste gegen Kotlin-Typformen und Ausdrücke | geprüft, ohne Befund: `Base(a > b), Clock`; `Base(a < b), Clock`; `Base({ … }), Clock`; `FunSpec({ … >= … })`; `Map<String, List<Int>>` als Typargument; `Comparable<in T>`; `Foo<*>`; `Foo<Bar?>`; `Handler<(A) -> B>`; `Clock by d`; `by Foo(a < b)`; `Base<A, B>(x)`; `enum class E : I { A, B }`; `data object X : Y` ohne Rumpf, danach `data object Z : Y`; führendes Komma (`B` + Umbruch + `, C {`); Kommentar am Zeilenende nach `,`; `where` in der nächsten Zeile; `: @Ann Clock`; Allman-`{` in der nächsten Zeile. Ausnahmen: H-7, L-16 |
| Kopf | geprüft, ohne Befund: `class A<T : (Int) -> Unit>`; `class A<T : Comparable<T>>`; Default-Werte mit `:`, `<`, Lambdas und Zeichenketten in der Parameterliste (nur `(`/`)` balanciert, Literale sind ein Token); `class A @Inject constructor(…)`; `class A private constructor(…)`; `class A<T> where T : X {` (keine Liste); Klasse ohne Rumpf gefolgt von `@Serializable(with = X::class) data class …` oder `private fun …` (der Kopf endet am Schlüsselwort, kein `:`). Ausnahme: L-16 (c) |
| `object`-Formen | geprüft, ohne Befund: `object : X`, `companion object : X` (heißt `Companion`), `companion object Factory : X`, `data object X : Y`, `X::class` |
| Auflösungs-Reihenfolge | geprüft, ohne Befund für die Reihenfolge: umschließende Deklarationen vor Importen, explizite Importe vor dem Paket, das Paket vor Stern-Importen. Das ist Kotlins Rangfolge. Verschachtelt über Stufe (2): `Proceed : Decision` → `….CheckPreflightGate.Decision`. Volle Namen `Outer.Inner` über Stufe (1), (3) und (4). Die eigene Klasse ist nicht umschließend (Kotlin sieht ihre geschachtelten Klassifizierer im eigenen Kopf nicht). Ausnahmen: M-12, L-15 |
| Lastenheft ↔ ADR ↔ Spezifikation | geprüft, ohne Befund: Reihenfolge der fünf Stufen, `Companion` in der Meldung, Bruchstück auch über `tech`, weiches `import`, Listen-Ende `{`/`where`/Zeilenende. Ausnahmen: M-13 (Rest/Name), H-8 (Historie) |
| `AGENTS.md` §3.4 im Delta | geprüft, ohne Befund: Die `+`-Zeilen unter `spec/` nennen keine ADR, keinen Slice, keine Welle und keinen Hash (`grep`) |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.5/§3.6/§3.7 | geprüft, ohne Befund: kein Code, keine Gate-Konfiguration, kein Move. ADR-0050 ist `Proposed`, die Geschichte-Zeile nennt den Delta-Review. Keine `Accepted`-ADR berührt, keine Schwelle gesenkt |
| Folge-Pläne und Slice-Kopf | geprüft, ohne Befund: slice-237 und slice-238 sprechen vom Hinweis des Kotlin-Textmodells. Der Kopf von slice-236 verlinkt beide `AC-*` und ADR-0050 |
| Gliederung, Links, Struktur | `make doc-check` Exit 0, 0 Befunde (810 Dateien); `make doc-structure` Exit 0, 0 Befunde |
| Commit-Traceability | geprüft, ohne Befund: Die Message nennt slice-236, beide `AC-*` und ADR-0050 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 0 |

Stand des Delta-Reviews: behoben sind H-6, M-8, L-9, L-10, L-11, L-12 und L-13. M-9 ist behoben, die
Fassung führt aber einen neuen Fehler ein (H-7). M-10 ist bis auf einen Rest behoben (L-15).
Teilweise behoben sind M-7 (L-14) und M-11 (M-13). I-4 ist unverändert.

**Finding-Klassen dieses Laufs:** Lexik-Vertrag ohne Gegenprobe an der Sprache (H-7, L-16) ·
Historie-Zeile hinter dem Delta zurück · Auflösungs-Regel deckt eine Sprachform nicht (M-12, L-15) ·
Zusage weiter als ihre Definition · unbelegte Messzahl mit falscher Herkunftsangabe

`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` tritt im selben Slice ein drittes Mal auf, wieder im
Fix selbst. Die Ende-Regel am Zeilenumbruch wurde gegen das Ende einer Deklaration geprüft
(M-9). Nicht geprüft wurde sie gegen den Umbruch am Anfang der Liste, und das ist die Standardform von
ktlint. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja, wegen zweier HIGH und zweier MEDIUM.

- H-7: Ein Umbruch direkt nach `:` beendet die Liste ohne Eintrag. Gemessen sind 31 Köpfe in
  `src/main` von d-migrate, fünf davon mit einer gescannten Schnittstelle, die still verloren geht.
- H-8: Die Historie-Zeilen der laufenden Versionen beschreiben den Stand vor dem Delta
  (`<…>` als Klammer, vier Stufen).
- M-12: „Stufe trifft“ heißt *im Index*. Fremde Typen und Klassen verdecken darum nicht, anders als in
  Kotlin.
- M-13: Der „folgende Name“ ist nach der eigenen Definition zu eng für den Fall, den M-11 beheben
  sollte.

Tragfähig ist der Kern des Deltas. Die Ebene über `(`/`[`/`{` mit Typargumenten nur nach dem Typnamen
löst H-6 in allen durchgespielten Ausdrucks- und Typformen. Die Auflösungs-Reihenfolge entspricht
jetzt Kotlin, und die drei Straten sind in ihr deckungsgleich. Die Folge-Pläne sind nachgezogen.

**Übergabe:** Findings an den Implementer von slice-236. Dieser Report ist Lauf-Beleg, keine
Verifikation; DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
