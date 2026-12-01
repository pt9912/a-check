# Review-Report: slice-238 (Regel `implements`, Umsetzung) — 2026-12-01

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0050 (Accepted; Punkte 4–7) und gegen die
Hard Rules. Die DoD prüft der Verifier.

**Gegenstand:** Commit `b691ffb` (slice-238, AC-FA-RULE-015, ADR-0050). Plan: slice-238
(`in-progress/`), samt Plan-Änderung vor dem Code (`c8734cc`). Auslöser: GitHub-Issue #19.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `b691ffb` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-238; die fünf Reviews zu slice-236 (`2026-12-01-slice-236-jvm-textmodell-anforderung`,
  `…-delta`, `…-delta2`, `…-delta3`, `…-delta4`) und der Review zu slice-237
  (`2026-12-01-slice-237-voll-qualifizierte-namen`)
- AC-FA-RULE-015; SPEC-CONF-001 (`implements`), SPEC-EXTRACT-001 (*Kotlin-Textmodell*, Punkt 2),
  SPEC-RULE-001 (*Schnittstellen-Herkunft*, Regel-Tabelle), SPEC-CLI-001 (*Hinweis des Kotlin-Textmodells*)
- ADR-0050; `AGENTS.md` §3; Mess-Regeln des Reviewer-Skills
- Code: der ganze Diff, dazu `kotlin_names.go` (`ktItems`, `headerLines`, `readPart`, `nextCode`),
  `extract.go` (`dedupeSort`, Kotlin-Backend), `rules.go` (`EffectiveRole`, `roleOf`, `layerByName`,
  `matchesAny`), `config.go` (`Load`, `decodeOptionalBlocks`)
- Konsumenten (nur gelesen, als `:ro`-Mount in den Container): d-migrate, open-iam, belief-agent

**Gelaufene Sensoren und Proben** (alle in einer `git archive`-Kopie von `b691ffb` im Scratch des
Laufs, `make test`/`make build` mit eigenem Image-Namen; das Repo ist unberührt):

- `make test` auf der unveränderten Kopie: Exit 0. `make build`: Exit 0.
- **Probe-Datei** mit 29 Eingaben an `kotlinTypes` (Ergebnisse in Findings und Negativbefunden).
- **Mutationen** (je eine `perl`-Ersetzung, ganze Suite über `make test`; die Datei danach
  zurückgesetzt). **Rot** (Kontrolle — die Mutationen erreichen die Tests): `Companion` → `object`
  (rot in `TestKotlinTypes_Table/companion`); Stufe (3) ohne Index-Bedingung (rot in
  `TestImplements_Resolution/star` und `…/written_out`). **Grün** (überleben die ganze Suite): M1
  Stern-Importe ohne Sortierung · M2 Entdopplung `seen[full]` entfernt · M3 Wert trifft Name **oder**
  Rolle (statt Name vor Rolle) · M4 `f.Layer == ""` entfernt · M5 `res.textNotes` nicht an
  `TextModelNotes` übergeben · M6 `extra` in `TextModelNotes` verworfen · M7 `;`-Ende entfernt ·
  M8 Ende an unbalancierter schließender Klammer entfernt · M13 `prevOnLine` in `kotlinScope`
  entfernt · M15 Umbruch-Ende in `bodyAfterWhere` entfernt · M26 `where`-Ausschluss am Eintragsanfang
  entfernt · M28 `@Ziel:Name`-Zweig in `skipAnnotation` entfernt · M29 Kopfzeilen-Ausschluss der
  Deklarationen entfernt. M4, M7, M13, M26, M29 sind für die heutigen Eingaben (nahezu) äquivalent und
  tragen kein Finding; die übrigen stehen unten.
- **End-to-End-Probe** (eigener Baum im Scratch, gebautes Image): `interface TimedClock : Clock` im
  Adapter, `class A<T> where T : Any { interface Clock; class B : Clock { } }`, eine mehrdeutige
  Schnittstelle (dieselbe Datei-Deklaration in `app/` und in einer Datei ohne Schicht) und ein
  Implementierer unter `composition_root`. Ergebnisse in M-1, L-1, L-2.
- **Byte-Gleichheit ohne Block:** Image aus `c8734cc` gegen Image aus `b691ffb`, beide im Scratch
  gebaut; stdout, stderr und Exit-Code an d-migrate, belief-agent, open-iam identisch. Geltungsbereich:
  Scan-Ausgabe dieser drei Konfigurationen; open-iam nur mit `--user` des Aufrufers (sonst bricht
  **jede** Version an einem unlesbaren `build/`-Verzeichnis mit Exit 2 ab — Umgebung, nicht Diff).
- **Gegenprobe mit Block:** d-migrate mit `{iface_layer: app, impl_layer: adapter}` → 16 Befunde;
  belief-agent mit je einem Eintrag `{iface_layer: application, impl_layer: <schicht>}` für die 18
  `inbound_*`/`outbound_*`-Schichten (keine trägt die Rolle `adapter`; mit `impl_layer: adapter` ist
  der Block Exit 2, richtig) → 19 Befunde; open-iam → 0. Kein Hinweis *mehrdeutig*. Die Belege im
  Commit-Text stimmen.
  **Zweiter Zähler** für d-migrate: 53 Schnittstellennamen aus `hexagon/application` und
  `hexagon/profiling` (`grep`), dann `grep` auf `: <Name>`/`, <Name>` in `adapters/driven` ohne
  Test- und Build-Pfade: dieselben 16 Stellen, dazu `data object Safe : Result` (`ColumnSwapGuard.kt:31`
  — `Result` ist dort eine verschachtelte Deklaration, Stufe (1) löst richtig auf und meldet nichts)
  und eine Funktions-Rückgabe `): Result`. **Stichproben** gegen die Quelle: `Runtime.kt:180` und
  `:317` (belief-agent), `JdbcQuotaReservationOwnerStore.kt:33` (d-migrate) — Zeile, Klasse,
  Supertyp und voller Name stimmen; kein Parser-Fehlgriff gefunden.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | MEDIUM | Auch die Supertypen einer **Schnittstelle** werden beurteilt. Probe: `interface TimedClock : Clock` in `adapters/persistence/…` ergibt `X.kt:5: implements: TimedClock implementiert dev.example.app.Clock aus app (persistence)`, Exit 1. Das Lastenheft liest Supertypen „zu jeder Klassen-, `object`- und `enum`-Deklaration“ und meldet „an der Zeile der Klasse“. SPEC-EXTRACT-001 Punkt 2 schließt mit „Eine `class`-, `object`- oder `enum class`-Deklaration trägt ihre Typnamen … weiter“, und die Regel-Tabelle in SPEC-RULE-001 nennt „eine Kotlin-Klasse, ein `object` oder `enum`“; ebenso Handbuch §3.4 und §4. ADR-0050 Punkt 6 sagt dagegen „Für jede Deklaration aus Punkt 4“, und Punkt 4 umfasst `interface`. Der Code folgt der ADR: `declAt` setzt `Supers` für jede Art, `declFindings` prüft die Art nicht. Gemessen: d-migrate führt 14 Schnittstellen mit Supertyp-Liste, keine davon in einer Adapter-Schicht über einer App-Schnittstelle; heute 0 Befunde dieser Form in den drei Konsumenten. | AC-FA-RULE-015; SPEC-EXTRACT-001 Punkt 2; SPEC-RULE-001; ADR-0050 Punkt 6 | `internal/adapter/driven/extract/kotlin_types.go:253-284`; `internal/hexagon/core/implements.go:164-193` | ja — End-to-End-Probe | Widerspruch ADR ↔ Spezifikation |
| M-2 | MEDIUM | Der Kommentar der Testtabelle sagt „every form of ADR-0050 point 4 and the edge cases of the slice-236 reviews“ zu. Es fehlen Formen, die ADR-0050 Punkt 4 ausdrücklich nennt oder die die Reviews als Randfall führen: die Annotation `@Ziel:Name` (im Kopf wie im Eintrag — M28 überlebt die Suite; ohne den Zweig liest der Kopf `class A @field:Inject constructor() : Clock` `Inject` als Supertyp), der Rumpf nach `where` **ohne** Liste und nach einem Allman-Umbruch (beide falsch → L-1), die Art nach `expect`, die unbalancierte schließende Klammer (`foo(object : A)`, M8 überlebt) und das Umbruch-Ende der `where`-Bedingungen (M15 überlebt). Dieselbe Klasse wie M-1 des Reviews zu slice-237. | Reviewer-Skill §Mess-Regeln (Testkommentar ↔ Assertion, Allquantor); ADR-0050 Punkt 4 | `internal/adapter/driven/extract/kotlin_types_test.go:33-35`; `internal/adapter/driven/extract/kotlin_types.go:104-106`, `:211-221`, `:234-237` | ja — M8, M15, M28 grün, Kontroll-Mutation rot | Testkommentar sagt mehr zu, als seine Assertion prüft |
| M-3 | MEDIUM | Der Commit-Text sagt „19 Mutationen je Bedingung rot“, ohne die 19 zu nennen. Drei Bedingungen der Auflösung und des Befunds, die der Vertrag festlegt, haben keine: M1 — die Stern-Importe „in Paketname-Reihenfolge“ (ADR-0050 Punkt 5; kein Test hat zwei Stern-Importe mit demselben Namen); M3 — „ein Wert trifft die Schicht dieses Namens, und wenn keine Schicht so heißt, jede Schicht dieser effektiven Rolle“ (Name **vor** Rolle; kein Modell hat eine Schicht, deren Rolle der Name einer anderen ist); M2 — „Je Deklaration und Schnittstelle ein Befund“ (kein Fall mit zwei Einträgen auf denselben vollen Namen). Alle drei überleben die ganze Suite. Der Code entscheidet die drei Fälle vertragsgemäß (gelesen); offen ist der Beleg, nicht das Verhalten. | Reviewer-Skill §Mess-Regeln (Mutations-Probe; Zusage nennt den Lauf); SPEC-RULE-001; SPEC-CONF-001; ADR-0050 Punkt 5–6 | `internal/hexagon/core/implements.go:68-76`, `:116`, `:176-182`; `internal/hexagon/core/implements_test.go:60-61`, `:110-111` | ja — M1, M2, M3 grün | Zusage weiter als ihre Durchsetzung |
| L-1 | LOW | Der Rumpf nach `where` wird in zwei Formen nicht erkannt: ohne Supertyp-Liste (`class A<T> where T : Any {` — `skipHead` endet an `where`, `bodyFrom` findet kein `{`) und mit Allman-Klammer (`… where T : Any` ⏎ `{` — `bodyAfterWhere` gibt am Umbruch −1 zurück). SPEC-EXTRACT-001 Punkt 2 nennt als Rumpf „das erste `{` auf Ebene 0 nach dem Ende … der `where`-Bedingungen“. Folge: verschachtelte Deklarationen bekommen den Namen ohne die äußere (`p.B` statt `p.A.B`), und Stufe (1) fällt aus. End-to-End-Probe: `class A<T> where T : Any { interface Clock; class B : Clock { } }` mit `import dev.example.app.Clock` meldet `B implementiert dev.example.app.Clock aus app (persistence)`, wo Kotlin `A.Clock` auflöst. Gemessen: Klassen-Köpfe mit `where` in den drei Konsumenten 0. | SPEC-EXTRACT-001 Punkt 2 (*umschließt*); ADR-0050 Punkt 4 | `internal/adapter/driven/extract/kotlin_types.go:230-249`, `:271-273` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| L-2 | LOW | Die Fundstelle `Schnittstelle mehrdeutig (…)` entsteht nur für Deklarationen in Dateien **mit** Schicht und **außerhalb** `composition_root` — `ImplementsFindings` überspringt die ganze Datei. SPEC-RULE-001 bindet die Fundstelle an keine dieser Bedingungen; sie stehen dort erst im folgenden Satz, für den Befund. Probe: `class W : Clock` unter `composition_root` mit mehrdeutigem `Clock` erzeugt keine Zeile. M4 (Schicht-Bedingung entfernt) überlebt die Suite. Gemessen: 0 mehrdeutige Schnittstellen in den drei Konsumenten. | SPEC-RULE-001 (*Schnittstellen-Herkunft*); SPEC-CLI-001 | `internal/hexagon/core/implements.go:160-163` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| L-3 | LOW | Die Umsetzung legt Verhalten fest, das kein Stratum nennt: die Liste endet an `;` auf Ebene 0 und an einer schließenden Klammer unter Ebene 0; ein `implements`-Eintrag mit doppeltem Schlüssel oder einem Wert, der kein String ist (`iface_layer: [app]`), ist Exit 2. SPEC-EXTRACT-001 nennt als Listen-Ende nur `{`, `where` und den Umbruch; SPEC-CONF-001 zählt die Exit-2-Fälle abschließend auf (fehlender Schlüssel, kein Treffer, unbekannter Schlüssel, leere Liste, kein Kotlin). Die DoD sagt „Spezifikation … nachgezogen, wo die Umsetzung präzisiert“; der Diff ändert keine Spec-Datei. | SPEC-EXTRACT-001 Punkt 2; SPEC-CONF-001; slice-238 §2 | `internal/adapter/driven/extract/kotlin_types.go:211-221`; `internal/adapter/driven/config/config.go:108-133` | ja — Wortvergleich | Implementierung legt fest, was der Vertrag offenlässt |
| L-4 | LOW | Der Ausgabeweg der Mehrdeutigkeit ist ungetestet: Der Kern-Test prüft nur den Rückgabewert von `ImplementsFindings`. M5 (`res.textNotes` nicht an `TextModelNotes` übergeben) und M6 (`extra` verworfen) überleben die ganze Suite — die Fundstelle erschiene dann nie auf stderr. ADR-0050 nennt in der Fitness Function „Mehrdeutigkeit im Hinweis“. Die End-to-End-Probe zeigt, dass der Weg heute trägt (`X.kt:5: Schnittstelle mehrdeutig (dev.example.app.Clock)` im Hinweis). Zweites Auftreten der Klasse nach L-1 des Reviews zu slice-237. | SPEC-CLI-001 (*Hinweis des Kotlin-Textmodells*); ADR-0050 §Fitness Function | `internal/cli/cli.go:131`, `:178-182`; `internal/hexagon/core/model.go:193-197` | ja — M5, M6 grün | Vertragsausgabe ohne Test |
| L-5 | LOW | Plan-Tabelle §3 nennt für die Regel `model.go`, `rules.go`; der Diff lässt `rules.go` unberührt und legt `internal/hexagon/core/implements.go` neu an. §8 nennt für `internal/cli/` und die READMEs keine Sub-Area. Zweites Auftreten nach L-4 des Reviews zu slice-237. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice; `AGENTS.md` §6 Schritt 4 | slice-238 §3, §8 | ja — Abgleich `git show --stat` | Plan-Tabelle deckt den Diff nicht |
| L-6 | LOW | Wortlaut im Handbuch. §4 nennt als Grenze „ein `by`-Ausdruck mit `{` (`by lazy { … }`)“; als Delegation einer Schnittstelle trifft `by lazy { … }` nur `Lazy<T>` — die Grenze, die ADR-0050 meint, sind `by Clock { … }` und `by object : X { … }`. §3.4 sagt „in einer Schicht, die `impl_layer` nennt“; benannt wird die Schicht vom Wert, nicht umgekehrt. | ADR-0050 §Konsequenzen; SPEC-CONF-001 | `docs/user/benutzerhandbuch.md:365`, `:934-936` | ja — Wortvergleich | Wortlaut |
| I-1 | INFO | Die Umschließung folgt dem Rumpf-Begriff der Spezifikation wörtlich, mit zwei unbenannten Folgen. (a) Endet die Liste am `{` eines `by`-Ausdrucks (`class A : I by Clock { … } { class Inner : X }`, ebenso `by object : J { … }`), gilt dieses `{` als Rumpf: `Inner` im echten Rumpf heißt `p.Inner`, Deklarationen im Lambda tragen `A`. Spätere Top-Level-Deklarationen sind nicht betroffen (Probe: `class Later : Y` → `p.Later`, Stapel nach dem `}` leer). ADR-0050 nennt nur „beendet die Liste“. (b) Eine lokale Klasse in einer Funktion heißt `p.A.L`. Gemessen: die vier `… by x {`-Köpfe in d-migrate (alle unter `src/test`) haben dort ihren echten Rumpf und werden richtig gelesen. | SPEC-EXTRACT-001 Punkt 2; ADR-0050 §Konsequenzen | `internal/adapter/driven/extract/kotlin_types.go:275-283`, `:320-333` | ja — Probe | — |
| I-2 | INFO | `--print-config` zeigt `implements` nicht (wie `qualified_names` und `cycles`, I-3 des Reviews zu slice-237). Kein Vertrag verlangt das. | SPEC-CLI-001 (`--print-config`) | `internal/cli/cli.go:419-480` | ja | — |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Deklaration | geprüft, ohne Befund: `class`/`object`/`interface` als Bezeichner-Item; `X::class` und `Foo :: class` keine Deklaration; `object` ohne Bezeichner nach `companion` → `Companion` (auch mit `@JvmStatic` davor), sonst anonym (auch in `when`-Zweig und als Argument); benanntes `companion object Factory` → `Factory`; `data object`, `value class`, `enum class`, `sealed interface`, `fun interface`, `expect interface`; Kommentar und Zeichenkette nie Code |
| Kopf | geprüft, ohne Befund außer M-2: Typparameter mit `->` (`class H<F : (A) -> B> : Clock` → `Clock`), Annotation mit `(…)`, qualifizierte Annotation, `@field:Inject`, Sichtbarkeit, `constructor`, Parameterliste über Zeilen (ktlint-Bruch nach `:`) |
| Liste | geprüft, ohne Befund außer L-3: Ebene nur über `(`/`[`/`{` (`Base(a > b)`, `Base(a < b)`, `Base(x, y)`); Ende an `{`, `where`, Umbruch ohne Komma nach dem ersten Eintrag; Umbruch nach `:` und nach einer Annotation beendet nichts; Komma am Zeilenende und am Zeilenanfang; Kommentar am Umbruch; Funktionstyp als erster Eintrag beginnt die Liste (L-21); `;`; `foo(object : A, b)` liest `b` — bekannte Grenze (L-12 zu slice-236, gemessen 0) |
| Eintrag | geprüft, ohne Befund: Annotation mit Ziel und Argumenten vor dem Typnamen; Typargumente direkt nach dem Typnamen, auch mit Leerraum vor `<`, verschachtelt, mit `->` und Komma; Konstruktor-Argumente und `by …` zählen nicht; Projektionen `in T`, `*`, `T?`; `suspend () -> Unit` liest `suspend` als Typnamen — wörtlich der Vertrag, löst nie auf |
| Rumpf und Umschließung | geprüft, ohne Befund außer L-1 und I-1: Rumpf am Listen-Ende, ohne Liste, Allman nach Liste und nach Kommentar, nach `where` mit Liste in einer Zeile; Stapel nach `}` auf der richtigen Tiefe; `init { }` und Enum-Einträge mit Rumpf verschieben nichts; anonymes `object` umschließt nichts; innen-nach-außen-Reihenfolge der umschließenden Namen |
| `kotlinScope` | geprüft, ohne Befund: `package`, Import mit und ohne `as` (der Alias verdeckt das letzte Segment), Stern-Import (auch `a.b.C.*`), `import(…)` kein Import |
| Auflösung | geprüft, ohne Befund außer M-3: fünf Stufen in Kotlins Reihenfolge; (2) und (5) entscheiden auch für fremde Typen, (1), (3), (4) nur mit Index-Treffer gleich welcher Art; `Outer.Inner` über das erste Segment; Index aller benannten Deklarationen aller gescannten Kotlin-Dateien (auch ohne Schicht und unter `composition_root`) |
| Mehrdeutigkeit, Schicht, Rolle | geprüft, ohne Befund außer L-2: Schnittstelle, wenn ein Eintrag eine ist; „keine Schicht“ als eigener Wert; Schicht vor Rolle (`layerMatches`); `composition_root` und Dateien ohne Schicht ohne Befund |
| Meldung und Ort | geprüft, ohne Befund: `<name> implementiert <voller Name> aus <iface-schicht> (<impl-schicht>)` an der Zeile des Schlüsselworts; `object`, `Companion` |
| Determinismus | geprüft, ohne Befund: `Explicit` wird nur nachgeschlagen, nie iteriert; Stern-Importe sortiert; Befunde über `SortFindings`, Fundstellen über `TextModelNotes` sortiert und entdoppelt |
| Konfiguration | geprüft, ohne Befund außer L-3: `implements` fehlt → keine Regel; leere Liste, Skalar, unbekannter Schlüssel, fehlender Schlüssel, Wert ohne Treffer, kein Kotlin in `languages` → Exit 2 mit `implements` in der Meldung; Prüfung nach `layers` (Rollen bekannt); belief-agent mit `impl_layer: adapter` → Exit 2, richtig |
| Extraktion und CLI | geprüft, ohne Befund außer L-4: ein Lexer-Lauf je Datei für beide Leser; nicht lesbare Datei → eine Fundstelle auch mit `implements` allein; `dedupeSort` nur bei Namen — das Kotlin-Backend liefert bereits entdoppelt und sortiert, ohne Block byte-gleich (gemessen); Regel außerhalb der Erst-Treffer-Kette, vor `SortFindings` |
| Doku | geprüft, ohne Befund außer M-1 (Handbuch folgt der Spezifikation, nicht dem Code) und L-6: §3.4-Zeile, §4-Absatz, Optionalblock-Liste, Glossar, Historie 1.53; READMEs (de/en) gleichlautend mit AC-Link |
| Hard Rules | geprüft, ohne Befund: keine Inline-Suppression im Diff (§3.2); kein Spec-Stratum, keine ADR berührt (§3.4, §3.5); keine Gate-Änderung (§3.6); kein Move (§3.3); Kommentare beschreiben den Zustand (§3.7) — `headModifier` heißt im Kommentar `headModifiers`, ohne Belang |

## Summary

- **HIGH:** 0 · **MEDIUM:** 3 · **LOW:** 6 · **INFO:** 2
- **Wiederkehrende Klassen:** *Testkommentar sagt mehr zu, als seine Assertion prüft* (M-2, wie
  slice-237 M-1) · *Vertragsausgabe ohne Test* (L-4, wie slice-237 L-1) · *Plan-Tabelle deckt den
  Diff nicht* (L-5, wie slice-237 L-4) · *Code entscheidet eine Randform anders als der
  Vertragswortlaut* (L-1, L-2) · *Widerspruch ADR ↔ Spezifikation* (M-1) · *Zusage weiter als ihre
  Durchsetzung* (M-3).

## Verdikt

**Nicht freigegeben, bis M-1 bis M-3 entschieden sind.** Der Supertyp-Leser trägt an realem Code:
35 Befunde in zwei Konsumenten, gegen einen zweiten Zähler und an Stichproben ohne Parser-Fehlgriff,
ohne Block byte-gleich. M-1 ist eine Abweichung des Codes von Lastenheft und Spezifikation, die aus
einem Widerspruch in ADR-0050 Punkt 6 stammt — welche Seite gilt, entscheidet der Architect (die
ADR ist Accepted; Source Precedence nennt die Spezifikation höher). M-2 und M-3 betreffen Belege, nicht
Verhalten.
