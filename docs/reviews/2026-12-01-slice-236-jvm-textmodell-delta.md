# Review-Report: slice-236 (Delta-Re-Review) — 2026-12-01

**Review-Art:** Delta-Re-Review (Modul 10). Unabhängiger Lauf in frischem Kontext, kein
Selbst-Review. Geprüft wird das Fix-Delta gegen die Findings H-1 bis H-5, M-1 bis M-6, L-1 bis L-8
und I-1 bis I-3 des ersten Reviews dieses Slice. Geprüft wird auch, ob das Delta neue Fehler
einführt: zwischen Lastenheft, ADR und Spezifikation, gegenüber dem Code, auf dem die Umsetzung
aufsetzt, gegenüber der Kotlin-Sprache und gegenüber den Hard Rules. Die Messaussagen habe ich an den
lokalen Checkouts von d-migrate und open-iam selbst nachgemessen (nur gelesen, Zähl-Skripte im
Scratch-Verzeichnis des Laufs).

**Gegenstand:** Commit `b29ff2c` (slice-236, AC-FA-EXTRACT-003, AC-FA-RULE-015, ADR-0050). Das ist das
Fix-Delta auf `598767c`.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `b29ff2c` fest.

**Eingangs-Kontext:**

- erster Review dieses Slice (`2026-12-01-slice-236-jvm-textmodell-anforderung.md`)
- Slice-Plan slice-236 (`in-progress/`), Folge-Slices slice-237 und slice-238 (`open/`), dazu
  slice-248 (wegen des Begriffs *Regel-Kennungen*)
- ADR-0050 (Stand `b29ff2c`, Proposed), ADR-0035, ADR-0046
- AC-FA-EXTRACT-003, AC-FA-RULE-015; SPEC-CONF-001, SPEC-EXTRACT-001 (Lexik, Normalisierung und
  Zerlegung des `shapes`-Dialekts `kotlin`, Absatz *Kotlin-Textmodell*), SPEC-RULE-001
  (*Schnittstellen-Herkunft*), SPEC-CLI-001 (Grenz-Diagnose, Hinweis des Kotlin-Textmodells,
  Build-Hinweis, Auflösungs-Diagnose)
- Code: `internal/adapter/driven/extract/kotlin_shape.go` (`lexKotlin`: ein Code-Token je Rune,
  Leerraum- und Kommentar-Token mit Zeilenumbruch-Merker), `internal/cli/cli.go` (Reihenfolge der
  Hinweise)
- `AGENTS.md` §3
- Kotlin-Sprachreferenz: *Imports* (Alias, weiche Schlüsselwörter) und Kotlin-Spezifikation
  *Linked scopes* (Rang: explizite Importe, dann dasselbe Paket, dann Stern-Importe)
- Konsumenten (nur gelesen): d-migrate (`0d43baf82`), open-iam

---

## Stand der Findings des ersten Reviews

| ID | Stand | Begründung |
|---|---|---|
| H-1 | teilweise | Die Richtung stimmt jetzt: rund 200 Kommentar-Zeilen gegen rund 250 Code-Zeilen. Die Beispiele `options: dev.dmigrate.driver.data.ImportOptions = …` (`StreamingImporter.kt:50`) und `List<dev.dmigrate.…>` (`MigrationDdlResult.kt:77`) gibt es. Die Gesamtzahl 452 reproduziert kein Zähler, und sie stammt nicht aus dem Review, dem die ADR sie zuschreibt → M-7 |
| H-2 | behoben | Das Lastenheft nennt keine Welle mehr. Eine Rest-Spur bleibt in „Regel-Kennungen“ → L-13 |
| H-3 | teilweise | Typargumente mit Komma sind gelöst, ebenso `->` in der Liste. Die Regel trifft jetzt Vergleichsoperatoren in Klammern und Lambdas, mit Scheineinträgen in realen Dateien → H-6. Der Kopf ist offen → L-9 |
| H-4 | behoben | Für Namen gilt jetzt die Zeile, nicht die Anweisung. Rest: `import` ist ein weiches Schlüsselwort → L-10. Das Ende der Supertyp-Liste hängt weiter an der *Anweisung* des `shapes`-Dialekts → M-9 |
| H-5 | behoben | Es gibt einen eigenen Hinweis-Block. Die Reihenfolge Grenz-Diagnose → Kotlin-Hinweis → Build-Hinweis → Auflösungs-Diagnose passt zu `cli.go:130-132`, wenn der Block zwischen `writeLimitNotice` und `writeBuildNotice` steht. ADR-0035 bleibt unberührt |
| M-1 | behoben, neuer Fehler | Der lokale Name eines Imports ist richtig: Mit Alias zählt der Alias, ohne Alias das letzte Segment. Dabei hat das Delta die Stufen 2 und 3 vertauscht → M-8 |
| M-2 | teilweise | (a) Verschachtelte Schnittstellen sind über den ausgeschriebenen Namen, das Paket und einen Import jetzt auflösbar (`Outer.Inner`, `import p.Outer.Inner`). (b) Mehrdeutigkeit über Schichten ist geregelt. Die lexikalische Umgebung fehlt, und das ist die häufigste Form; `companion object` ist offen → M-10 |
| M-3 | teilweise | Für `package_base` stimmen AC und Spezifikation jetzt überein. Das Lastenheft sagt mehr zu als die Spezifikation: Ein Bruchstück, das über `tech` träfe, steht in keinem Hinweis → M-11 |
| M-4 | behoben | §1 trägt eine Plan-Änderung. slice-237 und slice-238 nennen Java nicht mehr. Begriffe sind liegen geblieben → L-11 |
| M-5 | behoben | Der `Bezug:` nennt ADR-0035 statt ADR-0031 |
| M-6 | behoben | Exit 2 ohne Kotlin in `languages` und für einen `implements`-Wert, der nie treffen kann. Die Wirkung ohne `package_base` steht in SPEC-CONF-001 und im Negative-Kriterium |
| L-1 | behoben | `::` davor schließt aus, und *Bezeichner* ist definiert |
| L-2 | behoben | Out-of-Scope und Beschreibung nennen Vorlagen |
| L-3 | behoben | Out-of-Scope nennt die SAM-Umwandlung |
| L-4 | teilweise | Das AC-Beispiel ist jetzt gültiges Kotlin. „direkt gefolgt von `:`“, das Listen-Ende zwischen den Straten und unbalancierte Klammern sind offen → L-12, M-9 |
| L-5 | teilweise | Die Meldung nennt den vollen Namen, ein anonymes `object` heißt `object`. Ein `companion object : X` fällt unter *anonym* → M-10 |
| L-6 | behoben | Der Präzedenz-Satz ist entfallen |
| L-7 | behoben | AC-FA-RULE-015 steht hinter AC-FA-RULE-014, AC-FA-EXTRACT-003 hinter AC-FA-EXTRACT-002 |
| L-8 | behoben | Ein Name mit Typ-Segment vor einem Umbruch zählt (AC-Boundary und Spezifikation) |
| I-1 | unverändert | INFO, keine Aktion erwartet |
| I-2 | aufgenommen | ADR §Konsequenzen benennt den wörtlichen Vergleich von Symbol und Import |
| I-3 | behoben | §8 des Plans führt den Zähler mit 4× und *verkörpert* |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-6 | HIGH | Die neue Klammer-Regel zählt `<` als öffnend und `>` (außer nach `-`) als schließend, und zwar auf jeder Tiefe. Damit zählen auch Vergleiche in Konstruktor-Argumenten, Delegations-Ausdrücken und Lambdas der Supertyp-Liste. `Base(a > b), Clock` verliert `Clock` (Tiefe −1 beim Komma), `Base(a < b), Clock` ebenso (Tiefe 1). Der Vertrag entscheidet außerdem nicht, ob das Listen-Ende `{` das erste `{` ist oder das erste auf oberster Ebene. `{` steht zugleich unter den öffnenden Klammern. **Erste Lesart:** `Base({ … }), Clock` verliert `Clock`. **Zweite Lesart:** Die Lambdas von Kotest (`class X : FunSpec({ … })`) liegen ganz in der Liste. Gemessen erzeugen dann 3 Spezifikationen in den Tests von d-migrate Scheineinträge, z. B. `DomainColumnSeedTest.kt:22` mit `(it as Long) >= 0`. Dort entstehen 23 Einträge statt `FunSpec`, mit Typnamen wie `version`, `tables`, `SeedLocale.EN`. Ein Scheineintrag, der auf eine Schnittstelle in `iface_layer` auflöst, wäre ein falscher Befund `implements`. Gemessen ist das heute nicht: Keiner der Scheinnamen ist eine Schnittstelle. | SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkt 2; ADR-0050 §4; Reviewer-Skill HIGH „Spec-Slice ohne Gegenprobe“ | `spec/spezifikation.md:366-369`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:69-73` | ja — Simulation der Regel über alle `*.kt` (siehe Adversarische Verifikation) | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| M-7 | MEDIUM | Laut ADR §Kontext stehen voll qualifizierte Namen „nachgezählt im Review“ auf 452 Zeilen in `src/main` von d-migrate. Der Review nennt diese Zahl nicht: Zähler 1 kam auf 467 Zeilen, Zähler 2 auf 262 Code- und 206 Kommentar-Zeilen. Zwei eigene Zähler ergeben 468 Zeilen (`grep -a`, ohne `import`/`package`) und 463 Zeilen (Perl, ohne Zeichenketten: 262 Code, 201 Kommentar). Die Größenordnung stimmt. Die Zahl hat aber keinen belegten Ursprung, und die ADR nennt Geltungsbereich und Zähler nicht. | ADR-0050 §Kontext; Mess-Regeln 1 und 2 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:37-40` | ja — zwei Zähler über `src/main` | unbelegte Messzahl mit falscher Herkunftsangabe |
| M-8 | MEDIUM | Das Delta hat die Auflösungsstufen umgestellt. Spezifikation und ADR prüfen jetzt (2) Paket der Datei + Name **vor** (3) dem Import. Das Lastenheft legt die umgekehrte Reihenfolge fest: „ausgeschriebenen Namen, den lokalen Namen eines Imports …, dieselbe Paket-Deklaration oder einen Stern-Import — in dieser Reihenfolge“. Kotlin folgt dem Lastenheft, denn ein expliziter Import verdeckt eine gleichnamige Deklaration des eigenen Pakets. Bei `import q.Clock` und einer Schnittstelle `p.Clock` im eigenen Paket `p` löst `class X : Clock` nach der Spezifikation auf `p.Clock` auf. Liegt `p.Clock` in einer anderen Schicht, ist der Befund falsch. In `598767c` stand der Import noch auf Stufe 2. | AC-FA-RULE-015 ↔ SPEC-RULE-001 *Schnittstellen-Herkunft* ↔ ADR-0050 §5; Kotlin *Linked scopes* | `spec/lastenheft.md:569-571`; `spec/spezifikation.md:638-641`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:77-80` | ja — Wortvergleich; `git show b29ff2c -- spec/spezifikation.md` | Widerspruch Lastenheft ↔ Spezifikation/ADR |
| M-9 | MEDIUM | Die Supertyp-Liste endet „bis zum Ende der Anweisung“, und *Anweisung* ist die Zerlegung des `shapes`-Dialekts. Dort liegt nach einer Zeile, die auf ein Operatorzeichen endet, keine Grenze (Schritt 3(c)). `>` ist dort ein Operatorzeichen. Endet eine Deklaration auf ein Typargument, wie in `data class Ok<T>(val value: T) : ImportStep<T>`, läuft ihre Liste in die nächste Zeile weiter. Trägt die nächste Deklaration ein Komma auf oberster Ebene (`class B : Y, Z`), wird `Z` ein Supertyp der ersten. Das ist derselbe Mechanismus wie H-4, verlagert vom Namen auf die Liste. Das Lastenheft beendet die Liste „bis zum Rumpf oder `where`“. Gemessen in `src/main` von d-migrate: 2 Zeilen mit der Vorbedingung (`DataImportHelpers.kt:15-16`), keine mit Scheineintrag. | SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkt 2 ↔ Zerlegung Schritt 3(c); AC-FA-RULE-015 | `spec/spezifikation.md:366-367`, `:317-320`; `spec/lastenheft.md:568-569` | ja — Zerlegung von `class A : B<T>` + `class C : Y, Z` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| M-10 | MEDIUM | Keine Stufe löst über die umschließenden Deklarationen auf. Gerade so schreibt Kotlin verschachtelte Schnittstellen am häufigsten: `object CheckPreflightGate { sealed interface Decision { data object Proceed : Decision … } }` (d-migrate `CheckPreflightGate.kt:28-36`). Stufe 2 sucht `dev.dmigrate.driver.Decision`, der Index führt `….CheckPreflightGate.Decision`. Gemessen: Alle 53 verschachtelten Schnittstellen in `src/main` von d-migrate werden in ihrer Datei über den einfachen Namen implementiert, und keine löst auf. Folgenlos ist das heute nur, weil Datei und Schicht dieselben sind. Gibt es im Paket zusätzlich eine gleichnamige Top-Level-Schnittstelle, wählt Stufe 2 diese statt der umschließenden. Kotlin wählt die umschließende. Die Spezifikation lässt Deklarationen „ihre umschließenden Deklarationen“ weitertragen, nutzt sie aber in keiner Stufe. Ein `companion object {` ohne Namen ist nach der Deklarations-Regel keine Deklaration, denn auf `object` folgt weder ein Bezeichner noch `:`. Eine Schnittstelle darin erhält den vollen Namen ohne `Companion`. Ein `companion object : X` gilt als anonym und heißt in der Meldung `object`. Offen ist auch, ob eine Datei ohne Schicht neben einer mit Schicht „verschiedene Schichten“ sind. Keine dieser Grenzen steht im Out-of-Scope. | SPEC-RULE-001 *Schnittstellen-Herkunft*; SPEC-EXTRACT-001 Punkt 2; AC-FA-RULE-015 („auch verschachtelt“) | `spec/spezifikation.md:363-374`, `:638-649`; `spec/lastenheft.md:567-569` | ja — Testfall je Form in slice-238 | Auflösungs-Regel deckt eine Sprachform nicht |
| M-11 | MEDIUM | Das Lastenheft sagt zu, jeder Name ohne Typ-Segment, der an einem Umbruch abbricht, „zählt nicht und steht in einem eigenen Hinweis“. Das Out-of-Scope wiederholt das: „Namen über einen Zeilenumbruch (sie stehen im Hinweis …)“. Die Spezifikation führt eine Fundstelle nur, wenn die Verbindung mit `<package_base>.` beginnt. Ein Bruchstück, das über `tech` träfe (`fun read(rs: java.sql.` + Umbruch + `ResultSet)`), ist damit weder Kante noch Hinweis. Der Verstoß verschwindet still, und das ist die nicht fail-sichere Richtung gegen AC-QA-02. Umgekehrt stünde nach dem Wortlaut des Lastenhefts auch jede Kette `order.items` + `.size` im Hinweis. | AC-FA-EXTRACT-003 ↔ SPEC-EXTRACT-001 Punkt 1; AC-QA-02 | `spec/lastenheft.md:771-773`, `:804-805`; `spec/spezifikation.md:355-358` | ja — Wortvergleich | Zusage weiter als ihre Definition |
| L-9 | LOW | Die Ausnahme „`>` nach `-` schließt nicht“ steht nur bei der Trennung der Liste. Beim Überspringen der Typparameter im Kopf (`class H<F : (A) -> B> : Clock`) fehlt sie, ebenso die Angabe, ob `<`/`>` beim Überspringen der Parameterliste `(…)` zählen. Ein Eintrag, der mit einer Annotation beginnt (`: @Ann Clock`), hat keine „führende Folge Bezeichner“ und damit keinen Typnamen. Gemessen in d-migrate und open-iam: 0 Typparameter mit `->`, 0 annotierte Supertypen, 0 einzeilige Köpfe mit Vergleich im Default-Wert (mehrzeilige Köpfe nicht gezählt). | SPEC-EXTRACT-001 Punkt 2 | `spec/spezifikation.md:365-370` | ja | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| L-10 | LOW | `import` ist in Kotlin ein weiches Schlüsselwort und kann eine Funktion benennen. Eine Zeile, die mit dem Aufruf `import(…)` beginnt, liest die Regel gar nicht. Ein voll qualifizierter Name darin fällt still heraus, ohne Hinweis. Gemessen in d-migrate: `MssqlBulkImportIntegrationTest.kt:121`, `:139`, `:152`, heute ohne voll qualifizierten Namen. | SPEC-EXTRACT-001 Punkt 1 | `spec/spezifikation.md:352-353` | ja | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| L-11 | LOW | Die Folge-Pläne sprechen weiter vom „Grenz-Hinweis“, und das ist der andere Block. slice-237 DoD nennt „Grenz-Hinweis für Umbruch/Alias“, eine Alias-Form gibt es im Vertrag nicht. slice-238 §6 sagt für „mehrere Kandidaten über Importe und Stern-Importe“ einen Eintrag im Hinweis zu. Laut Vertrag gewinnt dort die erste Stufe bzw. der erste Stern-Import, und einen Hinweis gibt es nur bei Mehrdeutigkeit über Schichten. | slice-237, slice-238; `AGENTS.md` §6 Schritt 4 | `docs/plan/planning/open/slice-237-voll-qualifizierte-namen.md:25`, `:36`; `docs/plan/planning/open/slice-238-implements-regel.md:68-69` | ja — Wortvergleich | Plan-Abweichung ohne Plan-Änderung |
| L-12 | LOW | „`object` direkt gefolgt von `:`“ steht im Token-Vokabular desselben Absatzes. Bei den Namen heißt „direkt“ dort ausdrücklich „ohne Leerraum-Token dazwischen“. So gelesen trifft die Regel die gewöhnliche Form `object : X` nie, die laut erstem Review 20-mal in `src/main` von d-migrate steht. Was bei unbalancierten Klammern in der Liste gilt, sagt der Vertrag weiter nicht. Seit `<` als Klammer zählt, ist das der Normalfall (H-6). | SPEC-EXTRACT-001 Punkt 2; ADR-0050 §4 | `spec/spezifikation.md:363-365`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:66-68` | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| L-13 | LOW | Das Out-of-Scope von AC-FA-RULE-015 begründet „eine Kennung je Eintrag“ mit „sie gehört zu den Regel-Kennungen“. Den Begriff führt kein Spec-Stratum. Nur die Planungsschicht kennt ihn (slice-248 §1: „Regel-Kennungen (#18, #17)“). Der Verweis aus H-2 ist damit stumm geworden, aber nicht verschwunden. | `AGENTS.md` §3.4 | `spec/lastenheft.md:605-606` | ja — `grep -n Regel-Kennung spec/` | Out-of-Scope-Grund ohne Gegenstand im Spec-Stratum |
| I-4 | INFO | Eine Top-Level-Eigenschaft ohne großgeschriebenes Segment mit Aufrufkette in der nächsten Zeile (`dev.example.a.defaultConfig` + `.copy()`) ist nach der Regel ein Bruchstück. Sie ist keine Kante und steht im Hinweis. Das ist sichtbar und so gewollt. Hinweis für die Tests von slice-237. | SPEC-EXTRACT-001 Punkt 1 | `spec/spezifikation.md:355-358` | ja | — |

### Adversarische Verifikation der HIGH-Findings

- **H-6:** Gegenlesart geprüft: Vielleicht zählt die Regel `<`/`>` nur außerhalb von `(…)` und `{…}`.
  Das steht aber nirgends. Der Satz nennt alle sieben Zeichen gleichrangig („`(`, `[`, `{` und `<`
  öffnen, `)`, `]`, `}` und `>` schließen“), und der Lexer gibt jedes `<`, `>`, `-` als eigenes
  Code-Token aus (`kotlin_shape.go`, Zweig `default` von `step`). `>=` ist darum ein schließendes `>`
  und `>>` sind zwei. Zweite Gegenlesart: Das Ende „bis `{`“ meint das erste `{`. Dann entfallen die
  Kotest-Fälle, aber `Base({ … }), Clock` verliert `Clock`, und `Base(a > b), Clock` bleibt in beiden
  Lesarten falsch. Gemessen mit einem Perl-Simulator (Kommentare und Zeichenketten entfernt, Kopf
  übersprungen, Trennung nach der Spezifikation gegen eine Referenz-Trennung, die `<`/`>` nur
  außerhalb von `(`/`[`/`{` zählt): `src/main` von d-migrate 1054 Deklarationen mit Supertyp-Liste,
  0 Abweichungen; ganzer Baum von d-migrate 3 Abweichungen, alle Kotest-Lambdas in Tests
  (`DomainColumnSeedTest.kt`, `OperationMapperReplaceOrderTest.kt`,
  `MssqlMigrateRoundTripIntegrationTest.kt`); open-iam 89 Deklarationen, 0 Abweichungen.
  Geltungsbereich: Der Simulator sieht Text, keine Token, und schätzt das Anweisungsende über
  Zeilenenden. Die drei Fälle habe ich am Quelltext nachgelesen. Der Mechanismus ist belegt. Ein
  falscher Befund ist heute nicht belegt, denn keiner der Scheinnamen löst auf eine Schnittstelle
  auf. Die Schwere folgt der Kalibrierung des ersten Reviews (H-3, H-4: Mechanismus mit falschem
  Befund oder stillem Verlust, ohne heutigen Fall). Hier ist die Vorbedingung zusätzlich in realen
  Dateien belegt.

Widerspricht der Implementer einem HIGH, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz). Ein Finding
wird nicht herabgestuft, nur weil widersprochen wird.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.4 im Delta | geprüft, ohne Befund: Die hinzugefügten Zeilen in `spec/` nennen keine ADR, keinen Slice, keine Welle und keinen Hash (`grep` über die `+`-Zeilen). Rest-Spur: L-13 |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.5/§3.6/§3.7 | geprüft, ohne Befund: kein Code, keine Gate-Konfiguration, kein Move. ADR-0050 ist `Proposed` und darf überarbeitet werden, die Geschichte-Zeile nennt den Review. Keine `Accepted`-ADR berührt, keine Schwelle gesenkt |
| Lexik der Supertyp-Trennung gegen Kotlin-Typformen | geprüft, ohne Befund: `Map<String, List<Int>>` (`>>` sind zwei Token, beide schließen), `in`/`out`-Varianz, `*`-Projektion, `UseCase<Command, Port>` (AC-Beispiel), Funktionstyp `(A) -> B` als Eintrag ohne Typnamen, `Handler<(A) -> B, C>` (`->` schließt nicht), Delegation `Clock by d`. Ein `suspend () -> Unit` liefert den Typnamen `suspend`. Er steht nie im Index und bleibt folgenlos. Ausnahmen: H-6, L-9 |
| Zeilenregel für `package`/`import` | geprüft, ohne Befund: `importer.run()` (anderer Bezeichner), `@file:JvmName(…)` vor `package` (eigene Zeile, `@` ist erstes Token), mehrere Importe mit `;` auf einer Zeile (die ganze Zeile entfällt), mehrzeiliges `import a` + `.b.C` (Folgezeile ergibt einen Namen ohne Präfix, folgenlos), `import a.b.*` vor `class A { … }` (Rumpf wird gelesen). Ausnahme: L-10 |
| Bruchstück-Regel | geprüft, ohne Befund für `package_base`: `dev.example.adapters.` + `persistence.X` (Fundstelle, keine Kante), `….Config` + `.builder()` (Kante), Safe-Call `?.` und `!!.` nach einem vollständigen Namen (keine Bruchstück-Form, das Symbol zählt). Ausnahme: M-11, I-4 |
| Alias (M-1) | geprüft, ohne Befund: `import a.b.Clock as AppClock` → `AppClock` löst auf `a.b.Clock` auf, `Clock` nicht. Zwei Importe mit demselben lokalen Namen sind in Kotlin ein Übersetzungsfehler, die Stufe bleibt eindeutig. Stufen-Reihenfolge: M-8 |
| Verschachtelt über Import und Paket (M-2a) | geprüft, ohne Befund: `import p.Outer.Listener` + `: Listener` → `p.Outer.Listener`; `import p.Outer` + `: Outer.Listener` → `p.Outer.Listener`; `: Outer.Listener` im Paket `p` → Stufe 2; `object Foo { interface L }` → `p.Foo.L`. Rest: M-10 |
| Determinismus der Auflösung | geprüft, ohne Befund: erste Stufe gewinnt, Stern-Importe nach Paketname, mehrdeutig nur über Schichten, Hinweis sortiert nach (Pfad, Zeile, Form) und byte-gleiche Zeilen einmal |
| Hinweis-Block (H-5) gegen den Ausgabecode | geprüft, ohne Befund: Die Kopfzeile nennt *Stellen des Kotlin-Textmodells*, nicht *Import-Zeilen*. Die Position nach der Grenz-Diagnose und vor dem Build-Hinweis passt zu `cli.go:130-132`, und die Grenz-Diagnose bleibt baumfrei (ADR-0035) |
| Exit-2-Fälle (M-6) zwischen den Straten | geprüft, ohne Befund: Lastenheft (Negative beider ACs), SPEC-CONF-001 und ADR §2/§6 nennen dieselben Fälle |
| Gliederung, Links, Struktur | `make doc-check` Exit 0, 0 Befunde (809 Dateien); `make doc-structure` Exit 0, 0 Befunde |
| Commit-Traceability | geprüft, ohne Befund: Die Message nennt slice-236, beide `AC-*` und ADR-0050 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 5 |
| LOW | 5 |
| INFO | 1 |

Stand des ersten Reviews: 13 behoben (H-2, H-4, H-5, M-1, M-4, M-5, M-6, L-1, L-2, L-3, L-6, L-7,
L-8), dazu I-2 aufgenommen und I-3 behoben. Teilweise: H-1, H-3, M-2, M-3, L-4, L-5. I-1 unverändert.

**Finding-Klassen dieses Laufs:** Lexik-Vertrag ohne Gegenprobe an der Sprache (H-6, M-9, L-9,
L-10) · unbelegte Messzahl mit falscher Herkunftsangabe · Widerspruch Lastenheft ↔
Spezifikation/ADR · Auflösungs-Regel deckt eine Sprachform nicht · Zusage weiter als ihre
Definition · Plan-Abweichung ohne Plan-Änderung · Formen-Liste zwischen Straten nicht
deckungsgleich · Out-of-Scope-Grund ohne Gegenstand im Spec-Stratum

`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` ist schon verkörpert und tritt im selben Slice erneut
auf, diesmal im Fix selbst. Die Regel `<…>` wurde gegen Typformen geprüft (Negativbefunde), nicht
gegen die Ausdrücke, die in derselben Liste stehen dürfen. Zuordnung und Zähler entscheidet die
Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja, wegen eines HIGH und fünf MEDIUM.

- H-6: Die Klammer-Regel für `<…>` trifft Vergleichsoperatoren. In realen Dateien entstehen
  Scheineinträge, und das Listen-Ende `{` ist nicht eindeutig.
- M-8: Das Delta hat die Stufen-Reihenfolge gegen Lastenheft und Kotlin umgestellt.
- M-9, M-10, M-11: Das Listen-Ende über die *Anweisung*, die fehlende lexikalische Umgebung und das
  Bruchstück über `tech`.
- M-7: Die Messzahl der ADR ist ohne Ursprung.

Tragfähig ist der Kern des Deltas. Die Zeilenregel löst H-4 für Namen, der eigene Hinweis-Block löst
H-5, und der lokale Name eines Imports ist richtig. Die Exit-2-Fälle sind zwischen den Straten
deckungsgleich, das Lastenheft ist frei von Wellen. Die Klammer-Regel ist gegen Typformen
gegengeprüft, gegen Ausdrücke nicht.

**Übergabe:** Findings an den Implementer von slice-236. Dieser Report ist Lauf-Beleg, keine
Verifikation; DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
