# Review-Report: slice-236 — 2026-12-01

**Review-Art:** Plan — unabhängiger Lauf (frischer Kontext, kein Selbst-Review). Geprüft wird der
Vertrag (Lastenheft, ADR, Spezifikation) gegen den Slice-Plan, die berührten ADRs, die Hard Rules,
gegen den Code, auf dem die Umsetzung aufsetzt, und gegen die Kotlin-Grammatik. Die Messaussagen der
ADR sind an den lokalen Checkouts der drei Konsumenten nachgemessen (nur gelesen).

**Gegenstand:** Commit `598767c` (slice-236, AC-FA-EXTRACT-003, AC-FA-RULE-015, ADR-0050).

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `598767c` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-236 (in `in-progress/`), Folge-Slices slice-237 und slice-238 (Pläne in `open/`),
  Welle-Plan welle-19
- GitHub-Issues #20 und #19 (Volltext aus dem Issue-Export des Laufs)
- ADR-0050 (neu, Proposed), ADR-0002, ADR-0023, ADR-0034, ADR-0035, ADR-0041 sowie ADR-0031
  (Superseded, nur wegen des Bezugs gelesen)
- AC-FA-EXTRACT-003, AC-FA-RULE-015 (neu), AC-FA-EXTRACT-001, AC-FA-RULE-006, AC-FA-CONF-001
- SPEC-CONF-001, SPEC-EXTRACT-001 (inkl. Lexik/Normalisierung/Zerlegung des `shapes`-Dialekts
  `kotlin`), SPEC-RULE-001, SPEC-CLI-001 (Stand 0.45.0)
- Code: `internal/adapter/driven/extract/{kotlin_shape.go,kotlin_split.go,extract.go}`,
  `internal/hexagon/core/rules.go` (`Evaluate`, `targetLayer`, `filterReal`, `strength`,
  `resolveImport`, `HeuristicLimits`, `Tech.matches`), `internal/cli/cli.go` (`writeLimitNotice`),
  `internal/adapter/driven/config/config.go` (`resolution`-Prüfung)
- `AGENTS.md` §3
- Register: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (4×, verkörpert),
  `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (4×, verkörpert),
  `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×, offen)
- Konsumenten (lokale Checkouts, nur gelesen): d-migrate, belief-agent, open-iam — je `.a-check.yml`
  und alle `*.kt`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-1 | HIGH | Die ADR stellt als Messergebnis fest, voll qualifizierte Namen mit dem eigenen Präfix stünden bei d-migrate „fast nur in KDoc-Referenzen“. Gemessen ist das Gegenteil. In `src/main` stehen sie auf 262 Code-Zeilen und auf 206 Kommentar-Zeilen (191 davon KDoc-Referenzen `[dev.dmigrate.…]`). Über den ganzen Baum sind es rund 1700 Code-Zeilen gegen rund 250 Kommentar-Zeilen. Auf dieser Aussage ruhen das Rauschen-Risiko aus §6 des Plans („die ADR misst das an einem realen Kotlin-Baum“) und der Maßstab des Re-Evaluierungs-Triggers („mehr als vereinzelte Fehlkanten“). | ADR-0050 §Kontext; Mess-Regel 1 und 2 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:33-36` | ja — zwei Zähler über alle `*.kt` des d-migrate-Checkouts (siehe Adversarische Verifikation) | Messaussage über einen Konsumenten widerlegt |
| H-2 | HIGH | Das Out-of-Scope von AC-FA-RULE-015 verweist auf eine Welle der Planungsschicht: „sie gehört zu den Regel-Kennungen der Ideen-Welle“. Das Lastenheft ist ein Spec-Stratum und darf keine Wellen referenzieren. | `AGENTS.md` §3.4 | `spec/lastenheft.md:648-649` | ja — `grep -n Welle spec/lastenheft.md` | Spec-Stratum referenziert die Planungsschicht |
| H-3 | HIGH | Die Supertyp-Liste wird „durch Kommata auf oberster Klammer-Ebene“ getrennt. Klammern im Sinn von SPEC-EXTRACT-001 sind nur `(`, `[` und `{`; `<…>` ist dort Operatorzeichen. Bei `class A : UseCase<Command, Clock>` entsteht damit ein zweiter Eintrag `Clock>`, Typname `Clock`. Ist `Clock` eine Schnittstelle in `iface_layer`, meldet die Regel einen falschen Befund `implements` für ein bloßes Typargument. Rechnet die Umsetzung `<…>` doch als Klammer, bleibt die Zählung bei `->` in Typargumenten (`Handler<(A) -> B, C>`, auch in Typparametern des Kopfs) offen. Der Vertrag entscheidet beides nicht. Das AC-Beispiel `Other<T>` hat nur ein Typargument und berührt den Fall nicht. Gemessen: In den drei Konsumenten steht kein Supertyp mit mehreren Typargumenten. | SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkt 2; ADR-0050 §4; `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` | `spec/spezifikation.md:362-368`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:61-65`; `spec/lastenheft.md:634-637` | ja — Vertragstext gegen die Klammer-Definition in SPEC-EXTRACT-001 Schritt 3 | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| H-4 | HIGH | Namen „der Anweisungen, die mit `import` beginnen“, zählen nicht. Eine *Anweisung* gibt es für Kotlin nur als Zerlegung des `shapes`-Dialekts. Dort liegt nach einer Zeile, die auf ein Operatorzeichen endet, keine Grenze, und `*` ist ein Operatorzeichen. Endet der Import-Block auf `import a.b.*`, gehört die erste folgende Top-Level-Deklaration samt ganzem Klassenrumpf zur Import-Anweisung. Ihre Namen fallen still heraus, ohne Grenz-Hinweis. Gemessen: 19 Dateien in d-migrate (z. B. `SchemaValidator.kt`, `SqliteDdlGenerator.kt`) und 2 in open-iam haben diese Form. Heute steht in den betroffenen Rümpfen von d-migrate kein voll qualifizierter Name. | SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkt 1 ↔ Zerlegung Schritt 3(c); `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` | `spec/spezifikation.md:352-353`, `:317-320`; `internal/adapter/driven/extract/kotlin_split.go:83-104` | ja — Zerlegung einer Datei mit `import x.*` vor `class A { … }` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| H-5 | HIGH | Die beiden neuen Formen gehen in eine Diagnose, deren Vertrag und Ausgabe nicht zu ihnen passen. Laut SPEC-CLI-001 umfasst sie „Import-Zeilen, deren Schreibweise … nicht zu einer beurteilbaren Kante führt“. Klasse 1 heißt dort „die Zeile greift kein Backend-Muster“. Die Kopfzeile im Code lautet `Hinweis: N Import-Zeile(n) unterliegen einer Heuristik-Grenze und bleiben unbeurteilt`. `Datei für Namen und Supertypen nicht lesbar` steht an Zeile 1 und ist keine Import-Zeile. Die Importe der Datei werden laut Vertrag weiter extrahiert und beurteilt. Mit nur `implements` betrifft die Form gar keine Kante. Die Ausgabe zählte die Zeile trotzdem als unbeurteilte Import-Zeile. Auch die Abhilfe-Zeile („Schreibweise ändern, resolution-Modus anpassen …“) trifft die Form nicht. | SPEC-CLI-001 *Grenz-Diagnose*; `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` | `spec/spezifikation.md:715-737`, `:346-347`; `internal/cli/cli.go:312-325` | ja — Vertragstext gegen `writeLimitNotice` | Anforderung legt Ausgabe fest, ohne den Ausgabecode gelesen zu haben |
| M-1 | MEDIUM | Stufe 2 der Supertyp-Auflösung lautet: „ein Import der Datei, dessen letztes Segment **oder** dessen `as`-Alias dem Namen gleicht“. ADR §5 sagt dagegen „der Alias ist der lokale Name“, und das ist die Kotlin-Semantik: `import a.b.Clock as AppClock` führt den einfachen Namen `Clock` nicht ein. Nach der Spezifikation löst `class X : Clock` in dieser Datei trotzdem auf `a.b.Clock` auf. Das gilt auch, wenn `Clock` die gleichnamige Schnittstelle des eigenen Pakets meint. Die Folge ist ein falscher Befund. | ADR-0050 §5 ↔ SPEC-RULE-001 *Schnittstellen-Herkunft* | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:68-69`; `spec/spezifikation.md:635-636` | ja — Wortvergleich; Kotlin-Sprachreferenz *Imports* | Widerspruch ADR ↔ Spezifikation |
| M-2 | MEDIUM | Verschachtelte Schnittstellen sind im Vertrag ungeklärt. (a) Ein Typname mit Punkt gilt in Stufe 1 als voll qualifiziert. `class X : Outer.Listener` löst darum nie auf, ebenso wenig `import p.Outer.Listener` (Stufe 2 liefert `p.Outer.Listener`). Der Index führt eine verschachtelte Schnittstelle als „Paket der Datei, Name“, also als `p.Listener`. (b) Steht derselbe Schlüssel in mehreren Dateien, ist offen, welche Datei die Schicht bestimmt; die Determinismus-Regel gibt es nur für Stern-Importe. Gemessen in d-migrate: 56 verschachtelte Schnittstellen und 7 Schlüssel in mehreren Dateien, z. B. `dev.dmigrate.cli.commands.Outcome` in 6 Dateien. Alle gemessenen Mehrfach-Schlüssel liegen je in einem Modul, eine Fehlzuordnung ist dort heute nicht beobachtet. | SPEC-EXTRACT-001 Punkt 2; SPEC-RULE-001 *Schnittstellen-Herkunft*; SPEC-DET-001 | `spec/spezifikation.md:368-370`, `:633-638` | ja — Testfall je Form in slice-238 | Auflösungs-Regel deckt eine Sprachform nicht |
| M-3 | MEDIUM | Laut AC-FA-EXTRACT-003 Boundary (`tech`, Umbruch) gibt es bei `dev.example.adapters.` am Zeilenende „kein[en] Befund, aber eine Zeile im Grenz-Hinweis“. Nach der Spezifikation ist das Bruchstück vor dem `.` selbst ein Name mit `package_base`-Präfix („ein Name, auf den `.` und ein Zeilenumbruch folgen“). Es zählt also als Kante, und ob daraus ein Befund wird, entscheidet die Auflösung. Mit der Konfiguration aus #20 (mehrere `roots`) gilt: Das AC-Beispiel `dev.example.adapters.` fällt auf die schwache Stufe und gilt als extern, kein Befund. Ein Segment mehr, `dev.example.adapters.persistence.` + `JdbcOrderRepository`, löst über das reale Paketverzeichnis eindeutig in die Adapter-Schicht auf. Daraus wird `core-impurity` an der Bruchstück-Zeile. | AC-FA-EXTRACT-003 ↔ SPEC-EXTRACT-001 Punkt 1 | `spec/lastenheft.md:586-589`; `spec/spezifikation.md:358-361`; `internal/hexagon/core/rules.go:957-985`, `:1023-1086` | ja — Nachvollzug von `resolveImport`/`filterReal`/`layerOfCand` | Zusage weiter als ihre Definition |
| M-4 | MEDIUM | Der Vertrag nimmt Java für beide Anforderungen aus. Der Slice-Plan nennt in §1 „Kotlin und Java“ als Ziel und eine Java-Supertyp-Grammatik als Entscheidungsgegenstand; er ist nicht nachgezogen. Die Folge-Slices planen Java weiter: slice-237 „das Gegenstück in Java“, slice-238 DoD „Art und Supertypen je Deklaration (Kotlin, Java)“ und „(+ Java)“. Eine Abgrenzung, die der Lauf ändert, gehört vor die Arbeit in den Plan (`AGENTS.md` §6 Schritt 4). | slice-236 §1; `AGENTS.md` §6 | `docs/plan/planning/in-progress/slice-236-jvm-textmodell-anforderung.md` §1; `docs/plan/planning/open/slice-237-voll-qualifizierte-namen.md:24`; `docs/plan/planning/open/slice-238-implements-regel.md:35`, `:50`; `spec/lastenheft.md:597-599` | ja — Wortvergleich | Plan-Abweichung ohne Plan-Änderung |
| M-5 | MEDIUM | `Bezug:` nennt für die Grenz-Diagnose ADR-0031. Die ist `Superseded by ADR-0035`. Die aktive Entscheidung (ADR-0035: tree-frei, aus Symbol und Konfiguration entscheidbar) fehlt im Bezug, obwohl Entscheidung 3 der ADR sich genau auf sie stützt („Klasse 1 — baumfrei“). | Reviewer-Skill §Kontext-Eingang (nur aktive ADRs); ADR-0035 | `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:11`, `:57-60` | ja — Status-Feld von ADR-0031 | `Bezug:` zeigt auf eine abgelöste ADR |
| M-6 | MEDIUM | Mehrere gültige Konfigurationen bleiben wirkungslos, ohne dass der Vertrag das sagt. `qualified_names: [kotlin]` ohne Kotlin in `languages` tut nichts. Ohne `package_base` (Modus `path`, oder `fixed-root` nur mit `roots`) zählen nur `tech`-Treffer, denn `package_base` ist nur bei `fixed-root` zulässig (`config.go`). Ein `implements`-Wert, der eine gültige Rolle ist, die aber keine Schicht trägt, meldet nie etwas. Das Lastenheft setzt `package_base` stillschweigend voraus („der Kotlin-Auflösung“); SPEC-CONF-001 nennt als Fehlerfälle nur Typ, Menge und leere Liste. | SPEC-CONF-001; `AGENTS.md` §4 („gültig und wirkungslos“) | `spec/spezifikation.md:107-108`; `spec/lastenheft.md:565-569`; `internal/adapter/driven/config/config.go:451-473` | ja — Konfiguration je Fall | Konfiguration gültig und wirkungslos ohne Vertragsaussage |
| L-1 | LOW | Die Spezifikation erkennt eine Deklaration so: „ein Code-Token `class` …, dem ein Bezeichner folgt“. Ein solches Token gibt es im Lexer nicht, er gibt eine Rune je Code-Token aus. Ausgeschlossen ist außerdem weder das Klassen-Literal `X::class` noch die Wortgrenze. `val actual = this::class` am Zeilenende vor `if (…)` (d-migrate, `DatabaseDriverRegistryTest.kt:98`) ergibt eine „Deklaration“ namens `if`. Gemessen: 5 Zeilen enden auf `::class`, alle folgenlos, weil kein `:` folgt. | SPEC-EXTRACT-001 Punkt 2 | `spec/spezifikation.md:362-364`; `internal/adapter/driven/extract/kotlin_shape.go:81-88` | ja | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| L-2 | LOW | Code in String-Vorlagen (`"${dev.example.a.Repo.NAME}"`) bleibt unsichtbar, weil die Vorlage im Literal-Token steckt. Die Fitness Function sieht das so vor („kein Treffer in … Vorlage“). Weder das Out-of-Scope von AC-FA-EXTRACT-003 noch der Grenz-Hinweis nennt die Grenze. | AC-FA-EXTRACT-003 Out-of-Scope; AC-QA-02 | `spec/lastenheft.md:597-602`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:102-104` | ja | Grenze nicht benannt |
| L-3 | LOW | Das Out-of-Scope von AC-FA-RULE-015 nennt nicht die SAM-Umwandlung einer `fun interface` (`val c = Clock { now() }`). Sie implementiert die Schnittstelle ohne Supertyp-Liste. | AC-FA-RULE-015 Out-of-Scope | `spec/lastenheft.md:645-649` | ja | Grenze nicht benannt |
| L-4 | LOW | Das AC-Beispiel `class A @Inject constructor(c: C) : Base(c), Clock by d, Other<T> where T : Any` ist kein gültiges Kotlin, denn `A` deklariert kein `<T>`. Das Lastenheft beendet die Liste „bis zum Rumpf oder `where`“, die Spezifikation zusätzlich „am Ende der Anweisung“. „`object` direkt gefolgt von `:`“ lässt offen, ob Leerraum dazwischen stehen darf (`object : X` hat ihn). Offen bleibt auch, was bei unbalancierten Klammern gilt: Sie lassen sich lexen, nur nicht zerlegen. | AC-FA-RULE-015; SPEC-EXTRACT-001 Punkt 2 | `spec/lastenheft.md:616`, `:634-635`; `spec/spezifikation.md:346`, `:363-366` | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| L-5 | LOW | Die Meldung `<name> implementiert <schnittstelle> aus …` lässt offen, ob `<schnittstelle>` einfach oder voll qualifiziert steht. Ein `companion object` ohne Namen heißt wie ein anonymes `object`. Die Spalten anderer Regeln legen ihre Meldung vollständig fest. | SPEC-RULE-001 *Schnittstellen-Herkunft* | `spec/spezifikation.md:640-643` | ja | Ausgabeform nicht vollständig festgelegt |
| L-6 | LOW | „Schicht vor Rolle, wie bei den Rollen-Regeln“: Keine bestehende Regel nimmt einen Wert an, der Schicht oder Rolle sein kann. Die Rollen-Regeln leiten die Rolle aus der Schicht ab. Der Vergleich hat keinen Gegenstand. | AC-FA-RULE-015 | `spec/lastenheft.md:613-615` | ja — `grep` nach dem Muster in den Spec-Straten | Behaupteter Präzedenzfall ohne Fundstelle |
| L-7 | LOW | AC-FA-EXTRACT-003 und AC-FA-RULE-015 stehen zwischen AC-FA-RULE-014 und AC-FA-EXTRACT-001: die Verfeinerung vor der verfeinerten Anforderung, eine RULE zwischen zwei EXTRACT. | Lastenheft-Gliederung | `spec/lastenheft.md:556`, `:604`, `:651` | ja | Gliederung |
| L-8 | LOW | Die zweite Hälfte der Umbruch-Fundstelle („eine Zeile, die mit `.` beginnt, wenn die vorige Zeile mit einem Namen endet“) trifft auch eine gewöhnliche Aufrufkette auf einem vollständig erfassten Namen (`dev.example.a.Config.DEFAULT` + `.copy(…)`). Die Zeile stünde dann im Grenz-Hinweis, obwohl das Symbol als Kante gezählt ist. Gemessen: d-migrate ohne Fall. | SPEC-EXTRACT-001 Punkt 1 | `spec/spezifikation.md:358-361` | ja | Grenz-Form trifft weiter als die Grenze |
| I-1 | INFO | `tech` vergleicht Teilstrings (`Tech.matches`). Auf Namen angewandt heißt das: Jede Punktfolge im Code, die das Muster enthält, wird zur Kante, auch ohne `package_base`-Präfix (`scenario.ktorClient` trifft `io.ktor`). Gemessen an den `tech`-Mustern der drei Konsumenten: 0 solche Treffer. | SPEC-EXTRACT-001 Punkt 1 | `internal/hexagon/core/rules.go:1374-1381` | ja | — |
| I-2 | INFO | Die Kürzung auf das erste großgeschriebene Segment macht die Dedup gegen Importe und `ignore_symbols` asymmetrisch. `import p.Outer.Inner` und `p.Outer.Inner` im Code ergeben zwei Kanten: Der Import löst eine Ebene zu tief auf und bleibt extern, der Name löst auf. Ein `ignore_symbols`-Eintrag `Repo.Companion` trifft den Namen `…Repo.Companion.of` (Symbol `…Repo`) nicht. Bei einer Eigenschaftskette auf einer Top-Level-`val` (`p.a.cfg.timeout`) kürzt die Regel nicht, das Symbol ist bei mehreren `roots` ein Phantom. Hinweis für die Tests von slice-237. | SPEC-EXTRACT-001 Punkt 1 | `internal/adapter/driven/extract/extract.go:503-523`; `internal/hexagon/core/rules.go:957-985` | ja | — |
| I-3 | INFO | Laut §8 des Plans stehen `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` je bei 2×. Das Register führt den ersten mit 4 Belegen und Stand *verkörpert* (HIGH-Klasse im Reviewer-Skill), der zweite steht bei 2×. Zuordnung und Zähler entscheidet die Closure. | slice-236 §8 | `docs/plan/planning/in-progress/slice-236-jvm-textmodell-anforderung.md` §8 | ja — `ls …/evidence/` | — |

### Adversarische Verifikation der HIGH-Findings

- **H-1:** Gegenlesart geprüft: Vielleicht meint der Satz nur Referenzen, die ein zeilenweiser Regex
  fände. Er sagt aber „stehen … fast nur in KDoc-Referenzen“ und belegt das als Messung. Zähler 1
  (`grep`, Zeilen ohne `import`/`package`, Kommentar-Zeilen am Zeilenanfang `*`, `//`, `/*`): `src/main`
  467 Zeilen mit `dev.dmigrate.`, davon 200 Kommentar-Zeilen und 261 Code-Zeilen ohne Zeichenkette.
  Zähler 2 (`perl`, Block-Kommentar-Zustand, Zeichenketten und `//`-Rest entfernt): `src/main` 262
  Code-Zeilen und 206 Kommentar-Zeilen; ganzer Baum 1713 Code-Zeilen und 257 Kommentar-Zeilen. Beide
  Zähler stimmen überein. KDoc-Referenzen `[dev.dmigrate.…]`: 221, davon 191 in `src/main`.
  Beispiele aus Code: `hexagon/profiling/…/port/ProfilingDataPort.kt:19` (`pool:
  dev.dmigrate.driver.connection.ConnectionPool`), `hexagon/application/…/SchemaReverseRunner.kt:73-95`.
  Geltungsbereich: Die Zähler sehen Text, keine Token. Zeichenketten über mehrere Zeilen und
  Zeilen mit Code *und* Kommentar zählen sie ungenau; die Größenordnung kehrt das nicht um.
  Belief-agent: 3 Code- und 11 Kommentar-Zeilen. Open-iam: 8 Code- und 0 Kommentar-Zeilen. Dort
  träfe die Aussage für einen von zwei Konsumenten zu; die ADR nennt aber d-migrate.
- **H-2:** Gegenlesart geprüft: „Ideen-Welle“ könnte eine Sachbezeichnung sein. Die Roadmap führt
  aber unter *Nächste Wellen* eine Welle „Gradle-Konsument: Ideen (#13, #17, #18)“, und das Drift-Log
  nennt sie „Ideen-Welle“. Der Satz verweist auf die Planungsschicht.
- **H-3:** Gegenlesart geprüft: Vielleicht sind mit „Klammer“ auch `<…>` gemeint, weil der Kopf
  „Typparameter `<…>`“ überspringt. Das überspringen findet aber vor dem `:` statt, und die Trennung
  der Liste nennt `<…>` nicht. SPEC-EXTRACT-001 Schritt 3 definiert den Klammer-Stapel als
  `(`, `[`, `{`, und der Lexer stuft `<`/`>` als Operatorzeichen ein (`classOf`). Auch mit der Gegenlesart
  bleibt `->` in Typargumenten ungeklärt. Dass in den drei Konsumenten kein Fall steht, ist
  gemessen und oben genannt. Der Fehler zeigt in die nicht fail-sichere Richtung: ein Befund, der
  falsch ist.
- **H-4:** Gegenlesart geprüft: „Anweisung“ könnte hier „Zeile“ meinen. Der Absatz verweist aber für
  die Lexik auf den Dialekt `kotlin` „(oben)“, und *Anweisung* ist in SPEC-EXTRACT-001 nur dort
  definiert, als Ergebnis der Zerlegung. Bedingung (c) und die Einstufung von `*` als
  Operatorzeichen stehen wörtlich in Schritt 2/3. Gezählt mit `awk` (letzter `import` vor der ersten
  Nicht-Leerzeile endet auf `*`): d-migrate 19, open-iam 2, belief-agent 0. In den 19 Dateien von
  d-migrate steht heute kein voll qualifizierter Name außerhalb von `import`/`package`/Kommentar.
  Gemeldet ist der Mechanismus, kein heute verlorener Befund.
- **H-5:** Gegenlesart geprüft: Vielleicht legt SPEC-CLI-001 den Kopf-Wortlaut gar nicht fest, und
  nur die Fundstellen-Zeilen zählen. Die Abgrenzung des Absatzes („Import-Zeilen, deren
  Schreibweise …“) und die Definition von Klasse 1 („die Zeile greift kein Backend-Muster“) stehen
  aber im Vertrag. Für `Datei … nicht lesbar` sind beide falsch: Die Importe dieser Datei greifen ihr
  Muster und werden beurteilt. Der Kopf im Code (`writeLimitNotice`) sagt für jede Zeile „bleiben
  unbeurteilt“. Die Umbruch-Form passt zum Vertrag (der Name wird nicht extrahiert), ist aber
  keine Import-Zeile.

Widerspricht der Implementer einem HIGH, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz). Ein Finding
wird nicht herabgestuft, nur weil widersprochen wird.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.4 in der Spezifikation | geprüft, ohne Befund: Die neuen Absätze und die Historie-Zeile 0.45.0 nennen keine ADR, keinen Slice, keine Welle und keinen Hash (Lastenheft: H-2) |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.5/§3.6/§3.7 | geprüft, ohne Befund: Der Commit enthält keinen Code, keine Lint- oder Gate-Konfiguration und keinen Move. ADR-0050 ist `Proposed`, keine `Accepted`-ADR wird geändert, keine Schwelle gesenkt. Die YAML-Kommentare im Schema-Beispiel sind Zusagen |
| Teil-Ablösung einer `Accepted`-ADR | geprüft, ohne Befund: ADR-0023 (Deklarationsindex), ADR-0034 (Strip lässt Zeichenketten stehen), ADR-0035 (tree-frei) und ADR-0041 (Lexer) bleiben unverändert. Die neuen Grenz-Formen sind aus Schreibweise und Konfiguration entscheidbar |
| AC-Form AC-FA-EXTRACT-003, AC-FA-RULE-015 | geprüft, ohne Befund: Happy, mehrere Boundary, Negative, Determinismus und Out-of-Scope stehen da, im Given/When/Then-Stil. `make doc-structure` lief: Exit 0, 0 Befunde |
| Links und Anker | `make doc-check` lief: Exit 0, 0 Befunde (808 Dateien) |
| Rückwärtskompatibilität | geprüft, ohne Befund: Ohne beide Schlüssel ändert der Vertrag nichts, eine zweite Lex-Runde gibt es nur mit Schlüssel. Ein älteres a-check lehnt die neuen Schlüssel mit `KnownFields(true)` und Exit 2 ab |
| Auflösung eines Namens-Symbols | geprüft, ohne Befund für Typen, verschachtelte Typen, `Companion`-Member und Enum-Konstanten (Kürzung auf den Typ), ebenso für Top-Level-Funktionen und -Konstanten. Das ganze Symbol trifft bei mehreren `roots` die Stufe *deklariert* des Deklarationsindex und bei einer Wurzel den Glob des Modulverzeichnisses. Grenzfälle: I-2 |
| Stufen-Reihenfolge der Supertyp-Auflösung | geprüft, ohne Befund: ausgeschrieben → expliziter Import → eigenes Paket → Stern-Import, das entspricht der Kotlin-Namensauflösung. Mehrdeutige Stern-Importe sind in Kotlin ein Übersetzungsfehler, die Wahl „erste nach Paketname“ ist darum folgenlos (Alias: M-1, verschachtelt: M-2) |
| Kopf-Grammatik der Supertypen gegen reale Formen | geprüft, ohne Befund: `class X(…) : Port {`, `data object Y : Decision`, `internal object Z : ClassProvider<T> {`, Delegation `: P by Impl` (3× in d-migrate), Konstruktor-Parameter mit `Map<String, …>` und Default-Werten (die Kommata stehen in `(…)`), `enum class E(val x: …) {`, anonymes `object : X` (20× in d-migrate `src/main`) — erfasst. Ausnahmen: H-3, L-1, L-4 |
| Zeichenketten, KDoc, Kommentare | geprüft, ohne Befund: Der Lexer liefert Kommentare als Leerraum-Token und Zeichenketten, Roh-Zeichenketten, Zeichen-Literale und Backtick-Bezeichner als ein Literal-Token. Darin wird nie ein Name gesehen (Vorlagen: L-2) |
| Index, Versions-Bumps, CHANGELOG, `docs/user/releasing.md` | geprüft, ohne Befund: ADR-Index-Zeile vorhanden. Lastenheft 0.35.0 und Spezifikation 0.45.0 je mit Historie-Zeile, CHANGELOG `[Unreleased]` mit Eintrag, `releasing.md` nennt 0.35.0 |
| Commit-Traceability | geprüft, ohne Befund: Die Message nennt slice-236, beide `AC-*` und ADR-0050 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 5 |
| MEDIUM | 6 |
| LOW | 8 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Messaussage über einen Konsumenten widerlegt · Spec-Stratum
referenziert die Planungsschicht · Lexik-Vertrag ohne Gegenprobe an der Sprache · Anforderung legt
Ausgabe fest, ohne den Ausgabecode gelesen zu haben · Widerspruch ADR ↔ Spezifikation ·
Auflösungs-Regel deckt eine Sprachform nicht · Zusage weiter als ihre Definition · Plan-Abweichung
ohne Plan-Änderung · `Bezug:` zeigt auf eine abgelöste ADR · Konfiguration gültig und wirkungslos
ohne Vertragsaussage · Grenze nicht benannt · Formen-Liste zwischen Straten nicht deckungsgleich ·
Ausgabeform nicht vollständig festgelegt · Behaupteter Präzedenzfall ohne Fundstelle · Gliederung ·
Grenz-Form trifft weiter als die Grenze

Zwei Klassen gehören zu Register-Einträgen, die schon verkörpert sind (HIGH-Klasse „Spec-Slice ohne
Gegenprobe“): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (H-3, H-4, L-1; ein Vorgang) und
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (H-5). Beide sind nach ihrer Verkörperung
erneut aufgetreten. H-1 berührt `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`: Gemessen wurde an
einem Konsumenten, und dort ist die Aussage falsch. Zuordnung und Zähler entscheidet die
Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja — fünf HIGH und sechs MEDIUM.

- H-1: eine widerlegte Messaussage der ADR.
- H-2: Lastenheft referenziert eine Welle.
- H-3, H-4: zwei Lexik-Lücken gegen Kotlin, eine davon mit falschen Befunden.
- H-5: neue Grenz-Formen in einer Ausgabe, deren Vertrag und Kopfzeile nicht zu ihnen passen.

Tragfähig ist der Kern: Kotlin-Namen und Supertypen auf dem vorhandenen Lexer lesen, Kommentare und
Zeichenketten sind dabei nie Code, die Kanten laufen durch dieselben Regeln. Die realen
Supertyp-Formen der Konsumenten deckt er ab. Für Typen und Companion-Member trägt die Symbol-Regel
an der vorhandenen Auflösung. Nicht trägt die Begründung der Rauschen-Frage aus der Messung (H-1).
Ebenso wenig die Stellen, an denen der Vertrag den Begriff *Anweisung* oder *Klammer-Ebene* aus
dem `shapes`-Dialekt übernimmt, ohne zu prüfen, was diese Begriffe dort bedeuten (H-3, H-4).

**Übergabe:** Findings an den Implementer von slice-236. Dieser Report ist Lauf-Beleg, keine
Verifikation; DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
