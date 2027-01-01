# Review-Report: slice-259 — 2027-01-01

**Review-Art:** Plan und Code — gegen Slice-Plan, ADRs, Lastenheft, Spezifikation und Hard Rules; unabhängiger Lauf in
frischem Kontext.

**Gegenstand:** Diff `98a79184..36673ad3` — `f3c44403` (Lastenheft, ADR, Spezifikation), `36673ad3` (Code, Tests, Handbuch,
CHANGELOG).

**Skill:** `.harness/skills/reviewer.md` @ Stand `36673ad3` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

**Zitier-Form:** Kennung, nicht Adresse; `pfad`-Felder halten den Stand des Laufs fest.

**Eingangs-Kontext:**

- Slice-Plan slice-259; GitHub-Issue #32, soweit Plan und ADR es wiedergeben
- [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) (`Proposed`), [ADR-0050](../plan/adr/0050-kotlin-namen-und-supertypen.md),
  [ADR-0060](../plan/adr/0060-kotlin-direktiven-aus-dem-lexer.md), [ADR-0023](../plan/adr/0023-deklarations-bewusste-mehr-wurzel-aufloesung.md)
- [AC-FA-EXTRACT-003](../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../spec/lastenheft.md#ac-fa-rule-015),
  [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze),
  [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion)
- `AGENTS.md` §3; Report zu slice-257

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Steht die **Deklaration** in Backticks (``class `Repo` ``) in einem Paket, das sich auf zwei Module verschiedener Schichten verteilt, bleibt der ausgeschriebene Name `dev.example.p.Repo` ohne Befund; ohne Backticks ist er `wrong-direction` (Messung 1). Der Index der Top-Level-Deklarationen liest Backticks nicht. Das Verhalten ist älter als der Slice und trifft Importe ebenso. Aber die Lastenheft-Historie 0.44.0 sagt für „ausgeschriebene Namen, Deklarationen und Supertypen“ dasselbe Ergebnis zu, der Re-Evaluierungs-Trigger der ADR ist damit vor `Accepted` erfüllt, und weder Plan §1 noch ADR nennen die Grenze. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Re-Evaluierungs-Trigger; [AC-FA-EXTRACT-003](../../spec/lastenheft.md#ac-fa-extract-003); [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `internal/adapter/driven/extract/extract.go:361`; `spec/lastenheft.md:1515`; `docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md:65` | ja — Lauf mit Messung 1 | Zusage weiter als ihre Durchsetzung |
| F-2 | MEDIUM | Zwei Testzeilen und eine Zeile der ADR-Tabelle hängen nicht von ihrer Bedingung ab. Gilt eine Zeichenkette als Bezeichner, bleiben „a string is no identifier“ und „a string after the dot is no identifier“ grün: Der Name hieße `"java".sql.ResultSet` und träfe das Muster `java.sql` ebenfalls nicht. Dasselbe gilt für die ADR-Zeile `"java".net.http.HttpClient`. Rot wird bei dieser Mutation nur ein Test der Direktiven (Messung 2). | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Beispieltabelle und §Fitness Function | `internal/adapter/driven/extract/kotlin_names_test.go:74`, `:75`; `docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md:36` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |
| F-3 | LOW | Der CHANGELOG nennt als wegfallenden Befund nur den Namen **hinter** einem Backtick-Bezeichner. Zwei weitere Fälle fallen weg (Messung 3): ``java.net.http.`x`⏎.Foo()`` wechselt von Befund zu Hinweis, ``class A : Clock.`Nope` `` verliert den Befund `implements`. Der Satz „Endete ein Name bisher vor einem Backtick, nennt der Befund jetzt das vollständige Symbol“ stimmt für beide nicht. Das neue Verhalten ist richtig; auch die ADR-Konsequenzen nennen nur den ersten Fall. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Konsequenzen | `CHANGELOG.md:13`; `docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md:53` | ja — Lauf mit Messung 3 | fehlende Konsequenz in der ADR |
| F-4 | LOW | Neuer falscher Befund: ``super.`uses java.net.http.X`()`` meldet `Application importiert super.uses java.net.http.X`, weil das `tech`-Muster auch im Text eines Bezeichners trifft; `v0.29.4` blieb still. Ein Punkt in Backticks ist nur außerhalb der JVM erlaubt (Kotlin/JS, Kotlin/Native); ein Muster ohne Punkt kann auch auf der JVM so treffen. Die ADR belegt nur den allein stehenden Testnamen, und das Risiko in Plan §7 meint genau solche Namen. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) Punkt 2; Slice-Plan §7 | `internal/adapter/driven/extract/kotlin_names.go:260` | ja — Lauf mit Messung 3 | Lexik-Vertrag ohne Sprach-Gegenprobe |
| F-5 | INFO | Ein Stern-Import mit Backticks (``import d.`port`.*``) löst für `implements` richtig auf, hat aber keinen Test: Behält der Stern-Pfad die Backticks, bleibt die Suite grün. Der Code stammt aus slice-257 und liegt außerhalb des Diffs. | Maintainability | `internal/adapter/driven/extract/kotlin_header.go:242` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |

## Belege

„Alt“ ist das veröffentlichte Image `v0.29.4`, „neu“ der Stand `36673ad3`; `⏎` steht für einen Umbruch. Dass eine Quelle gültiges
Kotlin ist, ist aus der Sprachregel gelesen, nicht mit dem Kotlin-Compiler geprüft.

**Messung 1 (F-1).** `mode: fixed-root`, Wurzeln `m1/dev/example` (Schicht `one`) und `m2/dev/example` (Schicht `two`), beide mit
Paket `dev.example.p`; `m1/dev/example/p/Types.kt` deklariert `Repo`. In `app/` steht je eine Datei mit `val r: dev.example.p.Repo?`
und mit `import dev.example.p.Repo`:

| Deklaration | alt | neu |
|---|---|---|
| `class Repo` | 2 × `wrong-direction`, Exit 1 | 2 × `wrong-direction`, Exit 1 |
| ``class `Repo` `` | 0 Befunde, Exit 0 | 0 Befunde, Exit 0 |

Ausgegeben wird im zweiten Fall nur der allgemeine Hinweis, dass kein Symbol der Schicht `app` auf eine Schicht auflöst.

**Messung 2 (F-2, F-5).** 31 Mutationen im Container über die Pakete `extract`, `cli` und `core`. 26 waren rot, darunter jede
geänderte Aufrufstelle von `isIdent`, `identText` und `ident` sowie jeder Schlüsselwort-Vergleich (`where` an drei Stellen,
`companion`, Modifizierer, Deklaration). Grün blieben fünf:

| Mutation | Einordnung |
|---|---|
| Zahl oder Zeichenkette gilt nach dem Punkt als Bezeichner (drei Stellen) | nur ungültiges Kotlin; die Zeile „a string after the dot“ behauptet den Fall trotzdem (F-2) |
| Stern-Pfad behält Backticks | F-5 |
| `companion`-Vergleich ohne Art-Prüfung | gleichwertig, der Textvergleich trägt allein |

Dazu eine Mutation in `segment`, die ein Literal mit `"` als Bezeichner zulässt: rot ist nur `TestKotlinUnreadImports/no_name_before_it`,
keine Zeile der Namenstabelle.

**Messung 3 (F-3, F-4).** `tech`-Muster `java.net.http`, `qualified_names: [kotlin]`; für `implements` ist `d.port.Clock` eine Schnittstelle:

| Quelle | alt | neu |
|---|---|---|
| ``val c = java.net.http.`x`⏎    .Foo()`` | Befund `java.net.http` | Hinweis „über Zeilenumbruch“ |
| ``import d.port.Clock⏎class A : Clock.`Nope` `` | Befund `implements` | nichts |
| ``fun t() { super.`uses java.net.http.X`() }`` | nichts | Befund |

**Bestandsvergleich.** Acht lokale Kotlin-Bäume, alt gegen neu, mit einem `tech`-Muster, das jeden Namen trifft, und `implements` in
derselben Schicht. Fünf Bäume ergeben Namen, die hinzukamen, länger wurden oder an einer früheren Zeile stehen (etwa `System`, `TaskContainer`,
`kotlin.Suppress`, `class.java.package`); im Befund `implements` gibt es keine Abweichung, und kein Testname kam hinzu. Das Muster macht
jede Änderung an Namen sichtbar, sagt aber nichts über die echten Konfigurationen dieser Bäume.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Plan §2, Soll-Spalte aller 12 Zeilen | geprüft, ohne Befund |
| ADR §Kontext, Aussagen über `v0.29.4` | geprüft, ohne Befund |
| Namen: Annotation, Typargument, `::class`, `?.`, Empfänger, Kommentar mit Umbruch, `this@`, Infix, Umlaut | geprüft, ohne Befund |
| Supertypen: anonym, `companion`, `by`, Typargumente, `enum`, `where`, Alias, verschachtelt, lokale Klasse, `package` in Backticks | geprüft, ohne Befund |
| Schlüsselwörter in Backticks | geprüft, ohne Befund |
| Spezifikation, Kotlin-Textmodell Punkte 1 und 2 | geprüft, ohne Befund |
| Lastenheft, Beschreibung und neue Akzeptanzkriterien | geprüft, ohne Befund; zur Historie siehe F-1 |
| Benutzerhandbuch §4 | geprüft, ohne Befund |
| Laufzeit, je 200 000 Segmente, Umbrüche, Supertypen und Deklarationen in Backticks | geprüft, ohne Befund — alt 4,3 s, neu 2,9 s |
| `AGENTS.md` §3.2, §3.4, §3.5, §3.7 | geprüft, ohne Befund — ADR-0061 hebt keine Aussage aus ADR-0050 auf |
| Plan-Abgrenzung §1 | geprüft, ohne Befund — nichts Ausgeschlossenes mitgenommen |
| `make doc-immutable` und `make trace-check` über die Range | geprüft, ohne Befund |

**Nicht geprüft:** Übersetzung der Beispiele mit dem Kotlin-Compiler; das GitHub-Issue im Original; Formatierung; `make gates` und
`make verify`; die DoD (Sache des Verifiers).

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Zusage weiter als ihre Durchsetzung · Testtabelle ohne Mutation je Bedingung · fehlende Konsequenz in
der ADR · Lexik-Vertrag ohne Sprach-Gegenprobe

## Verdikt

**Merge-blockierend:** ja — wegen F-1 und F-2. Der Kern trägt: Jede geprüfte Form aus Plan und ADR ergibt das zugesagte Ergebnis, und jede
geänderte Aufrufstelle im Code war in einer Mutation rot.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Closure-Notiz. Die DoD prüft der
Verifier.

## Nachprüfung

**Gegenstand:** Diff `36673ad3..d66ed02b` — `a79eb370` (Plan), `d66ed02b` (Code, Tests, ADR, Lastenheft, Spezifikation, CHANGELOG).
Nur dieser Diff; Skill, Modell und Datum wie oben. „Alt“ ist weiter `v0.29.4`, „neu“ jetzt `d66ed02b`.

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Messung 1 mit ``class `Repo` ``: alt Exit 0, neu 2 × `wrong-direction` wie ohne Backticks, für den Namen und den Import |
| F-2 | behoben | Gilt eine Zeichenkette als Bezeichner, ist „a string is no first segment“ rot; gilt sie nur nach dem Punkt, ist „a string after the dot is no segment“ rot. Beide neuen ADR-Zeilen stimmen |
| F-3 | behoben | ADR und CHANGELOG nennen beide Fälle; zum Wortlaut siehe N-2 |
| F-4 | behoben | als Grenze in der ADR benannt; ``super.`nutzt ktor`()`` und `super.nutztktor()` treffen beide, der allein stehende Testname nicht |
| F-5 | behoben | Behält der Stern-Pfad die Backticks, ist `TestKotlinTypes_Scope` rot |

### Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Die Erweiterung ändert ein Akzeptanzkriterium von [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion), aber `Bezug` im Plan, `Bezug` in der ADR, der ADR-Index und der CHANGELOG-Eintrag nennen diese Anforderung nicht. Im Plan-Kopf fehlt unter den berührten Spec-Stellen auch die Deklarations-Extraktion. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Bezug | `docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md:6`; `docs/plan/adr/README.md:94`; Slice-Plan, Kopf; `CHANGELOG.md:11` | nein | Bezug unvollständig |
| N-2 | LOW | Drei Aussagen zu den Folgen passen nicht ganz (Messung 4). Ein grüner Lauf kann jetzt auch mit **Exit 2** abbrechen, wenn zwei Wurzeln denselben Namen deklarieren; CHANGELOG und ADR nennen nur neue Befunde. Der Satz „Geht der Name hinter dem Backtick in der nächsten Zeile weiter, steht er im Hinweis statt im Befund“ gilt nicht, wenn der erste Teil den Typ schon trägt. In `` Clock.`Nope` `` geht der Name nicht hinter dem Backtick-Bezeichner weiter, sondern endet mit ihm. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Konsequenzen | `CHANGELOG.md:14`, `:15`; `docs/plan/adr/0061-kotlin-bezeichner-in-backticks.md:56` | ja — Lauf mit Messung 4 | fehlende Konsequenz in der ADR |
| N-3 | LOW | Die ADR verlangt, dass das Handbuch die Regel nennt. Für den Index fehlt sie dort: weder der Absatz zum Split-Package noch die Zeile 1.68 der Historie nennt Deklarationen in Backticks. | [ADR-0061](../plan/adr/0061-kotlin-bezeichner-in-backticks.md) §Konsequenzen, Folgepflicht | `docs/user/benutzerhandbuch.md:1416`, `:1775` | nein | Folgepflicht nicht nachgezogen |
| N-4 | INFO | Eine Bedingung der Muster hat keine rote Mutation: Entfällt bei `fun` der Abschluss `\s*[(<]`, bleibt die Suite grün, obwohl `fun interface I` dann `interface` deklarierte. Die Bedingung stammt aus der Zeit vor dem Slice und ist unverändert. Ebenso alt: `fun interface I` selbst kommt nicht in den Index, mit und ohne Backticks. | Maintainability | `internal/adapter/driven/extract/extract.go:369` | ja — Mutation plus `make test` | Testtabelle ohne Mutation je Bedingung |

### Belege der Nachprüfung

**Verliert der Index eine echte Deklaration? Nein.** Alte und neue Muster liefen zeilenweise über 8974 lokale Kotlin-Dateien
(1 315 091 Zeilen, 18 141 alte Treffer). 785 Zeilen weichen ab, **jede** enthält einen Backtick; keine Zeile ohne Backtick ändert sich. In den 25
angesehenen Abweichungen kommt ein Name hinzu, oder der Empfänger wird durch den echten Namen ersetzt
(``val TaskContainer.`build` ``: `TaskContainer` → `build`). Der Wegfall von `\b` ändert nichts, auch nicht bei `class Größe`.

**Mutationen.** 24, davon 23 rot: Name in Backticks je Muster (`fun`, `val`, `class`, `typealias`), Empfänger (fünf Varianten), Annotation (drei),
Trimmen, Entdoppeln, Spalte 0, dazu F-2 und F-5. Grün blieb nur N-4.

**Messung 4 (N-2).**

| Quelle | alt | neu |
|---|---|---|
| ``class `Repo` `` in Wurzel `m1`, ``fun `Repo`()`` in Wurzel `m2`, Schichten verschieden | Exit 0 | Exit 2, „mehrdeutige Mehr-Wurzel-Auflösung“ (ohne Backticks ebenso) |
| ``val c = java.net.http.`Foo`⏎    .bar()`` | Befund `java.net.http` | Befund `java.net.http.Foo`, kein Hinweis |

**Ohne Befund geprüft:** geänderte Sätze in Lastenheft und Spezifikation, Plan §1 und §2, neue Zeilen der ADR-Tabelle, Code-Kommentare;
die `implements`-Proben des ersten Laufs ergeben weiter dieselbe Zahl an Befunden (24). **Nicht geprüft:** Kotlin-Compiler, `make gates`, `make verify`, DoD.

### Verdikt der Nachprüfung

F-1 bis F-5 sind behoben, am Code bleibt nichts offen. Neu: 0 HIGH, 1 MEDIUM, 2 LOW, 1 INFO. **Merge-blockierend:** ja, allein wegen N-1;
er betrifft nur Text.

## Zweite Nachprüfung

**Gegenstand:** Diff `d66ed02b..bd545312` — `bb79c790` (ADR, ADR-Index, CHANGELOG, Handbuch, Testfall), `bd545312` (Plan). Nur dieser
Diff; Skill, Modell und Datum wie oben. Am Produkt-Code ändert er nichts.

| Befund | Stand | Beleg |
|---|---|---|
| N-1 | behoben | Plan, ADR, ADR-Index und CHANGELOG nennen [AC-FA-EXTRACT-001](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion); der Plan-Kopf nennt die Deklarations-Extraktion |
| N-2 | behoben | Die drei Aussagen stimmen mit Messung 4 und Messung 3 überein: Exit 2 wie ohne Backticks, Befund statt Hinweis bei einem Typ im ersten Teil, `` Clock.`Nope` `` „erst mit ihm vollständig“ |
| N-3 | behoben | Absatz zum Split-Package und Zeile 1.68 nennen die Regel |
| N-4 | behoben | Ohne den Abschluss `\s*[(<]` ist `TestDeclarations_Backticks` rot: `fun interface Clock: got ["interface"], want []` |

### Neues Finding

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| Z-1 | INFO | Der neue Testfall hält fest, dass `fun interface Clock` **nicht** in den Index kommt. Das ist eine gültige Top-Level-Deklaration; die Spezifikation nennt `interface` und `sealed interface` als erfasst und `fun interface` weder als erfasst noch als Grenze. Die Lücke ist älter als der Slice und hat mit Backticks nichts zu tun. | [SPEC-EXTRACT-001](../../spec/spezifikation.md#spec-extract-001--import-extraktion), Deklarations-Extraktion | `internal/adapter/driven/extract/extract_test.go:726`; `spec/spezifikation.md:284` | ja — Lauf mit `fun interface` in einem Split-Package | Lexik-Vertrag ohne Sprach-Gegenprobe |

**Nicht geprüft:** `make gates`, `make verify`, DoD.

### Verdikt der zweiten Nachprüfung

N-1 bis N-4 sind behoben. Neu: 0 HIGH, 0 MEDIUM, 0 LOW, 1 INFO. **Merge-blockierend:** nein. Damit ist kein Finding dieses Reports
mehr offen, das blockiert.
