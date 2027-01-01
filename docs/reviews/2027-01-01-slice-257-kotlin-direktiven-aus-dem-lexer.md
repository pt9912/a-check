# Review-Report: slice-257 — 2027-01-01

**Review-Art:** Plan und Code — gegen Slice-Plan, ADRs, Spezifikation und Hard Rules; unabhängiger Lauf in
frischem Kontext.

**Gegenstand:** Diff `bef03918..909590b4` — `3252bee9` (Plan), `4823ede8` (ADR, Lastenheft, Spezifikation), `909590b4`
(Code, Tests, Handbuch, CHANGELOG).

**Skill:** `.harness/skills/reviewer.md` @ Stand `909590b4` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

**Zitier-Form:** Kennung, nicht Adresse; `pfad`-Felder halten den Stand des Laufs fest.

**Eingangs-Kontext:**

- Slice-Plan slice-257, als Folge-Slice slice-258; GitHub-Issue #31, Fälle 3 bis 5
- [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) (`Proposed`),
  [ADR-0031](../plan/adr/0031-heuristik-grenzen-diagnose.md), [ADR-0050](../plan/adr/0050-kotlin-namen-und-supertypen.md),
  [ADR-0059](../plan/adr/0059-kotlin-kommentare-aus-dem-lexer.md)
- [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
  [AC-FA-EXTRACT-003](../../spec/lastenheft.md#ac-fa-extract-003),
  [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze),
  [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion)
- `AGENTS.md` §3; Report zu slice-256

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Gültige Importe gehen in lesbaren Dateien still verloren. Für drei Formen meldete `v0.29.3` noch „zweite Direktive“: `;` am Zeilenanfang, Alias auf der Folgezeile, `*` auf der Folgezeile, jeweils mit einem `import` dahinter (Messung 1). ADR, Handbuch und Code-Kommentar begründen den Wegfall des Hinweises damit, dass jede Direktive gelesen werde; das ist falsch. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) Punkte 1, 2 und 7; [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `internal/adapter/driven/extract/kotlin_header.go:45`, `:127`; `extract.go:239`; `docs/user/benutzerhandbuch.md:1621`, `:1636` | ja — Go-Test je Form, Vergleich mit dem Kotlin-Parser | Zusage weiter als ihre Durchsetzung |
| F-2 | MEDIUM | Ein Import, dessen erstes Segment in Backticks steht, ergibt mit `qualified_names` keinen Befund mehr: ``import `in`.com.google.protobuf.Msg`` war in `v0.29.3` Exit 1, jetzt Exit 0 ohne Hinweis (Messung 2). Die Form kommt in echtem Code vor. ADR und CHANGELOG nennen den Wegfall nicht. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) Punkte 3 und 4, §Konsequenzen | `internal/adapter/driven/extract/kotlin_header.go:32`, `:167`; `CHANGELOG.md:15` | ja — Lauf mit Messung 2 | fehlende Konsequenz in der ADR |
| F-3 | MEDIUM | Der Re-Evaluierungs-Trigger („ein gültiger Kotlin-Import bleibt ohne Befund und ohne Hinweis“) ist vor `Accepted` erfüllt: durch F-1, durch Backticks (``import java.net.`http`.HttpClient``) und durch Namen außerhalb von ASCII, die die Spezifikation selbst als Grenze führt. Für Backticks nennt das Handbuch keine Grenze. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) §Re-Evaluierungs-Trigger | `docs/plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md:81`, `docs/user/benutzerhandbuch.md:688` | ja — Messungen 1 und 2 | Lexik-Vertrag ohne Sprach-Gegenprobe |
| F-4 | MEDIUM | Grenzen an denselben Punkt ein Kommentar und ein Umbruch, bleibt der Name ohne Befund und ohne Hinweis: `java.net/* */.⏎http.HttpClient`. Ohne Kommentar steht die Stelle im Hinweis. Spezifikation und Lastenheft sagen den Hinweis zu und erklären den Kommentar für wirkungslos. Das Verhalten ist so alt wie `v0.29.3`, die Zusage zum Kommentar ist neu. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Kotlin-Textmodell Punkt 1; [AC-FA-EXTRACT-003](../../spec/lastenheft.md#ac-fa-extract-003) | `internal/adapter/driven/extract/kotlin_names.go:131` | ja — Go-Test | Zusage weiter als ihre Durchsetzung |
| F-5 | MEDIUM | Fünf Bedingungen ohne rote Mutation in der ganzen Suite (Messung 4). Die ADR sagt je Bedingung eine Mutation zu. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) §Fitness Function | `internal/adapter/driven/extract/kotlin_header.go:90`, `:106`, `:145`, `:159`, `:185` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |
| F-6 | MEDIUM | Die ADR führt `Ergänzt`, hebt aber Aussagen akzeptierter ADRs auf: in ADR-0050 Punkt 2 „ohne Leerraum- oder Kommentar-Token dazwischen“ und „die Zeile, nicht die Anweisung“, in ADR-0059 den Import zwischen `/*` und `*/` in einer Zeichenkette. Für Teil-Aufhebungen nutzen ADR-0047, ADR-0049, ADR-0051 und ADR-0053 `Supersedes` mit benanntem Punkt. | `AGENTS.md` §3.5 | `docs/plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md:9` | nein | Bezug unvollständig |
| F-7 | MEDIUM | Plan §2 führt `@file:Suppress("x") import H` mit `v0.29.3` und `qualified_names: [kotlin]` als „still“. Gemessen meldet `v0.29.3` dort einen Befund, weil `H` als ausgeschriebener Name zählt; still ist die Zeile nur ohne `qualified_names`. Die ADR sagt „jeweils ohne Befund“, ohne die Konfiguration zu nennen. | `harness/rules/mess-regeln.md`, Geltungsbereich einer Messung | Slice-Plan §2, Zeile 55; `docs/plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md:14` | ja — Lauf am Image | Geltungsbereich einer Messung |
| F-8 | LOW | „Jede `import`-Direktive liefert ein Symbol“ stimmt nicht, wenn der Name mit einem Backtick oder außerhalb von ASCII beginnt. Im Lastenheft zählt in Kotlin „jedes“ `import` einer Zeile; die nicht zerlegbare Datei ist an dieser Stelle nicht ausgenommen. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 3; [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) Out-of-Scope | `spec/spezifikation.md:192`, `spec/lastenheft.md:743` | ja — Lauf | Zusage weiter als ihre Durchsetzung |
| F-9 | LOW | Die Felder von `kotlinText` sind nicht nach `gofmt` ausgerichtet; vor dem Slice war die Datei formatiert. Kein Gate prüft das. | Maintainability | `internal/adapter/driven/extract/kotlin_names.go:189` | ja — `gofmt -l` im Container | Formatierung ungeprüft |
| F-10 | INFO | `implements` braucht für viele Deklarationen in einer Zeile quadratisch viel Zeit (`class A : a.b, ` wiederholt, 128 KB: rund 8 s). Das ist ungültiges Kotlin und in `v0.29.3` gleich. | Maintainability | `internal/adapter/driven/extract/kotlin_types.go` | ja — Zeitmessung | Laufzeit ungünstiger Eingaben ungeprüft |
| F-11 | INFO | `@file:import class K` ergibt das Symbol `class`. In einer nicht lesbaren Datei mit Byte-Order-Mark bleibt der Import der ersten Zeile ohne `qualified_names` und `implements` still, wie in `v0.29.3`. Beides ist selten. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) Punkte 1 und 7 | `internal/adapter/driven/extract/kotlin_header.go:96` | ja — Lauf | Lexik-Vertrag ohne Sprach-Gegenprobe |

## Belege

`v0.29.3` ist das veröffentlichte Image, „neu“ der Stand `909590b4`; `H` steht für `java.net.http.HttpClient`, `⏎` für einen
Umbruch. Konfiguration wie im Issue. Jede Datei der Messungen 1 und 2 übersetzt der Kotlin-Compiler 2.4.21 ohne Fehler.

**Messung 1 (F-1), ohne `qualified_names`.** Alle Läufe enden mit Exit 0:

| Quelle | `v0.29.3` | neu |
|---|---|---|
| `package core⏎;import H` | Hinweis „zweite Direktive“ | **nichts** |
| `import java.util.UUID⏎    as U; import H` | Hinweis „zweite Direktive“ | **nichts** |
| `import java.util.⏎* ; import H` | Hinweis „zweite Direktive“ | **nichts** |
| `import java.util.UUID⏎    as U import H` | nichts | nichts |
| `@file :Suppress("x") import H` | nichts | nichts |
| `@file:⏎Suppress("x") import H` | nichts | nichts |

Mit `qualified_names` ergeben alle sechs alt und neu einen Befund, weil `H` dann als ausgeschriebener Name zählt.

**Messung 2 (F-2, F-3), mit `qualified_names`.** ``import `in`.com.google.protobuf.Msg`` mit `tech`-Muster `com.google.protobuf`:
alt Exit 1 (`A.kt:1: app-impurity`), neu Exit 0 ohne Hinweis. Importe dieser Form stehen in den Kotlin-Tests des Projekts
protobuf. ``import java.net.`http`.HttpClient`` mit `tech`-Muster `java.net.http`: alt und neu Exit 0 ohne Hinweis.

**Messung 3, Vergleich mit dem Parser des Kotlin-Compilers 2.4.20.** Verglichen sind Symbol und Zeile aller Importe:

| Menge | Importe | nicht lesbar | abweichende Dateien |
|---|---|---|---|
| 24 634 fehlerfreie Dateien `*.kt` unter dem lokalen Entwicklungsordner | 320 309 | 0 | 0 |
| 29 999 zufällige, syntaktisch gültige Dateiköpfe (zwei Läufe) | 23 515 | 0 | 442 |
| 34 251 weitere aus einem zweiten Baukasten | 26 195 | 0 | 122, ohne die Dateien mit `@file` oder mit `;` am Zeilenanfang |

Durchgesehen sind je Lauf höchstens die 70 kürzesten Abweichungen; es sind die Formen aus F-1 und F-11 und `import` als gewöhnlicher
Name in Code (`val x =⏎import as C`), den auch das alte Zeilenmuster als Import las. Geltungsbereich: Syntax, nicht Typprüfung; keine
`*.kts`-Dateien.

**Messung 4 (F-5).** In der ganzen Testsuite blieben grün:

| Mutation | Fall, den kein Test hält |
|---|---|
| `for k := nextOnLine(items, j)` → `for k := j` | `import a.B ; import H`, Leerraum vor dem `;` |
| `return dedupeSort(out)` → `return out` | derselbe Import zweimal, Reihenfolge der Importe |
| `it.ws == wsLineEnd` → `it.nl` in `skipFileAnnotations` | `@file:A/*⏎*/ import H`, ein Kommentar ist kein Umbruch |
| Stern an `k` → Stern an `j` | `import a. * import H` |
| Prüfung auf `:` in `isFileAnnotation` entfernt | `@file` ohne `:` |

Ebenfalls grün, aber nicht gezählt: `as` auch über einen Umbruch zu lesen. Diese Mutation entspricht der Kotlin-Grammatik und gehört zu F-1.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Issue #31, Fälle 3 bis 5, am Image | geprüft, ohne Befund: alt Exit 0, neu Exit 1 mit richtiger Zeile |
| Byte-Order-Mark, Shebang, CR allein, Import in `"""…"""` | geprüft, ohne Befund |
| Kopf-Token gegen die alte Kopfzeilen-Regel, 24 634 Dateien | geprüft: kein Bezeichner zählt neu als Name; 98 zählen nicht mehr, die 14 durchgesehenen stehen in Importen mit Backtick vorn (F-2) |
| Ausgeschriebene Namen gegen den Parser, 17 631 zufällige Dateien | nur ein Teil der Abweichungen durchgesehen, darin kein Befund; die Vergleichs-Referenz bildet Verbindungen über Umbrüche nicht ab |
| `shapes` und `build_edges` mit CR allein | geprüft, ohne Befund: gleiche Anweisungen, Kanten und Zeilen wie mit LF |
| `constructs` mit und ohne `strings: ignore`, Deklarationen bei CR | geprüft, ohne Befund (Mutationen rot) |
| Java, C#, Python, TypeScript, Go, Rust, C++ | geprüft, ohne Befund: je eine Datei, bei Java zusätzlich eine mit CR; Ausgabe alt und neu byte-gleich |
| Laufzeit: 34 Wiederholfolgen, 400 KB und 1,6 MB mit `qualified_names`, 400 KB mit `implements` | geprüft: linear, je unter 0,5 s; Ausnahme F-10 |
| 41 eigene Mutationen | geprüft; grün blieben außer F-5 nur gleichwertige und solche an ungültigem Kotlin |
| Neue falsche Befunde in gültigem Kotlin | geprüft, nur F-11 |
| Spec-Richtung, ADR-Status `Proposed`, ADR-Index, CHANGELOG-Eintrag, Suppressions, `make lint` | geprüft, ohne Befund |
| Abgrenzung aus §1 des Plans, Annahme durch slice-258 | geprüft, ohne Befund |

Nicht geprüft: `make gates`, `make verify`, die DoD, die Messwerte in slice-258, die Laufzeit auf dem Bestand.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 6 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zusage weiter als ihre Durchsetzung · fehlende Konsequenz in der ADR ·
Lexik-Vertrag ohne Sprach-Gegenprobe · Testtabelle ohne Mutation je Bedingung · Bezug unvollständig ·
Geltungsbereich einer Messung · Formatierung ungeprüft · Laufzeit ungünstiger Eingaben ungeprüft

## Verdikt

**Merge-blockierend:** ja — F-1 (HIGH) sowie F-2 bis F-7 (MEDIUM). Die Formen aus F-1 kommen im lokalen Bestand nicht vor;
blockierend ist, dass ein vorhandener Hinweis entfällt und die Begründung dafür nicht stimmt.

**Übergabe:** an den Implementer. Der Report ersetzt keine Verifikation gegen die DoD.

## Nachprüfung

**Gegenstand:** Diff `909590b4..a0c9cf73` (`66dc7a46` Plan, `a0c9cf73` Fix), gleicher Reviewer, 2027-01-01. Geprüft ist nur dieser Diff.

| Befund | Stand |
|---|---|
| F-1 | behoben — `import` hinter `;`, Alias oder `*` auf der Folgezeile sowie `@file :X` und `@file:⏎X` ergeben am Image mit und ohne `qualified_names` Exit 1 |
| F-2 | behoben — ``import `in`.com.google.protobuf.Msg`` ergibt mit und ohne `qualified_names` Exit 1; der CHANGELOG nennt die Backticks |
| F-3 | behoben — Backticks zählen nicht zum Symbol, ein Name ohne Symbol steht im Hinweis, der Trigger ist neu gefasst; Rest in F-16 |
| F-4 | behoben — beide Formen stehen mit `qualified_names` im Hinweis „über Zeilenumbruch“ |
| F-5 | behoben — alle fünf Mutationen sind rot; zu anderen Bedingungen F-12 |
| F-6 | behoben — `Supersedes` nennt beide ADRs mit der abgelösten Aussage; zum neuen Bezug F-13 |
| F-7 | behoben — Plan und ADR nennen die Konfiguration |
| F-8 | behoben; zum neuen Satz F-15 |
| F-9 | behoben — `gofmt -l` nennt keine der `kotlin_*.go`; Nebenwirkung in F-14 |
| F-10 | unverändert, wie vereinbart |
| F-11 | behoben — `@file:import class K` ergibt einen Hinweis statt eines Symbols; der Import hinter einem Byte-Order-Mark zählt auch in einer nicht lesbaren Datei |

**Neue Befunde:**

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-12 | MEDIUM | Drei Bedingungen ohne rote Mutation in der ganzen Suite. (a) Schleife über `;` in `readDirective`, `k = nextCode(items, j)` → `nextOnLine`: Aus `import a.B;⏎;import H` wird ein Hinweis statt `H`. (b) `name < len(items)` in `skipFileAnnotations` entfernt: Die Datei `@file:` bricht das Programm ab (`index out of range`). (c) `k < len(items)` in `continuation` entfernt: `val x = a⏎./* */` am Dateiende bricht es ab. Der gelieferte Code verhält sich in allen drei Fällen richtig. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) §Fitness Function | `internal/adapter/driven/extract/kotlin_header.go`, `internal/adapter/driven/extract/kotlin_names.go:136` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |
| F-13 | LOW | `Ergänzt` zeigt auf ADR-0031; diese ist `Superseded by ADR-0035`. Die geltende Entscheidung zur Grenz-Diagnose bleibt ungenannt. | [ADR-0035](../plan/adr/0035-grenz-diagnose-gegen-globs.md) | `docs/plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md`, Feld `Ergänzt` | ja — Status-Zeile von ADR-0031 | Bezug unvollständig |
| F-14 | LOW | Die Formatierung hat einen Kommentar verfälscht: Aus dem Zeichen-Literal `'\''` wurde `'\”`. Das ist kein Literal. | `AGENTS.md` §3.7 | `internal/adapter/driven/extract/kotlin_shape.go:434` | ja — Diff | Kommentar durch Formatierer verfälscht |
| F-15 | LOW | Spezifikation und Lastenheft sagen den Hinweis für jedes `import` mit folgendem Namen zu, das keine Direktive ist. Der Code nimmt `as`, `in`, `is` und `else` aus; das steht nur in der ADR. Die Aufzählung nicht extrahierter Formen im Handbuch, Hinweis zu Heuristik-Grenzen, kennt die beiden neuen Formen nicht. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 3; [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) Negative (Kotlin, Zeichenkette) | `spec/spezifikation.md`, `spec/lastenheft.md`, `docs/user/benutzerhandbuch.md:166` | ja — `val a = import as X` ergibt keinen Hinweis | Zusage weiter als ihre Durchsetzung |
| F-16 | INFO | Zwei Reste, beide nur mit einem Bezeichner namens `import`. Heißt eine weitere Datei-Annotation so, geht der Import dahinter still verloren: `@file:A @file:import import H` ergibt das Symbol `import`. Damit ist der Re-Evaluierungs-Trigger wörtlich erfüllt. Und `mapOf(import to 1)` ist gültiges Kotlin und ergibt den Hinweis; der Exit-Code bleibt 0. Im Bestand kommt beides nicht vor. | [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) Punkt 8, §Re-Evaluierungs-Trigger | `internal/adapter/driven/extract/kotlin_header.go` | ja — Go-Test, Lauf am Image | Lexik-Vertrag ohne Sprach-Gegenprobe |

**Vergleich mit dem Parser des Kotlin-Compilers.** „Still“ heißt: weder das Symbol in der Datei noch ein Hinweis auf der Zeile.

| Menge | Importe | still | Hinweise auf einer Zeile ohne Import |
|---|---|---|---|
| 24 634 fehlerfreie Dateien aus dem lokalen Bestand | 320 309 | 0 | 0 |
| 144 290 zufällige, syntaktisch gültige Dateien (fünf Läufe, zwei davon neu erzeugt) | 111 770 | 11 | 2 415 |

Alle 11 stillen Fälle haben die Form aus F-16. Von den 2 415 Hinweisen sind rund 60 durchgesehen; es war stets `import` als gewöhnlicher Name.

**Geprüft, ohne Befund:** 28 Mutationen an den geänderten Bedingungen, grün nur die drei aus F-12; Ausgabe für Java, C#, Python, TypeScript, Go,
Rust und C++ mit denselben Zeilen wie `v0.29.3` (je eine Datei); 34 Wiederholfolgen mit 1,6 MB und `qualified_names` je unter 0,5 s;
`make test` und `make build` Exit 0.

Nicht geprüft: `make gates`, `make lint` und `make verify` auf diesem Stand, die DoD, `*.kts`-Dateien.

**Summary der Nachprüfung:** HIGH 0, MEDIUM 1, LOW 3, INFO 1. Klassen: Testtabelle ohne Mutation je Bedingung · Bezug unvollständig ·
Kommentar durch Formatierer verfälscht · Zusage weiter als ihre Durchsetzung · Lexik-Vertrag ohne Sprach-Gegenprobe

**Verdikt der Nachprüfung:** F-1 bis F-9 und F-11 sind behoben. Merge-blockierend bleibt F-12 (MEDIUM): Es fehlen Tests, ein falsches
Verhalten liegt nicht vor.

## Zweite Nachprüfung

**Gegenstand:** Commit `fb0f9106` (Diff `a0c9cf73..fb0f9106`), gleicher Reviewer, 2027-01-01. Geprüft ist nur dieser Diff.

| Befund | Stand |
|---|---|
| F-12 | behoben — alle drei Mutationen sind rot, (a) am neuen Fall „second semicolon behind a line end“, (b) an „nothing behind file annotation“, (c) in `TestKotlinDirectiveItems` |
| F-13 | behoben — `Ergänzt` zeigt auf [ADR-0035](../plan/adr/0035-grenz-diagnose-gegen-globs.md) (`Accepted`) |
| F-14 | behoben — der Kommentar nennt das Literal in Worten; `gofmt` lässt die Datei unverändert |
| F-15 | behoben — Lastenheft und Spezifikation nennen die Ausnahme, das Handbuch beide Formen |
| F-16 | behoben — [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md) nennt die Grenze und nimmt sie im Trigger aus |

**Neue Befunde:** keine.

**Geprüft, ohne Befund:** Die neuen Sätze gegen den Code: `import` vor `as`, `in`, `is` und `else` in einem Ausdruck ergibt weder Symbol noch
Hinweis; `@file:A @file:import import H` ergibt `import`; `mapOf(import to 1)`, `x import a.B` und `import ü.B` ergeben den genannten Hinweis;
`import _a.B` ergibt ein Symbol. „Im Bestand kommt beides nicht vor“ deckt der Parser-Vergleich der ersten Nachprüfung; er lief auf `a0c9cf73`,
danach änderte sich am Code nur ein Kommentar. `make test` und `make build` Exit 0.

Nicht geprüft: `make gates`, `make lint` und `make verify` auf diesem Stand, die DoD.

**Summary der zweiten Nachprüfung:** HIGH 0, MEDIUM 0, LOW 0, INFO 0.

**Verdikt der zweiten Nachprüfung:** nicht merge-blockierend. F-10 (INFO) bleibt wie vereinbart bestehen.
