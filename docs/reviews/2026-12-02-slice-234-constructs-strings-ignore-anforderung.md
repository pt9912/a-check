# Review-Report: slice-234 — 2026-12-02

**Review-Art:** Plan — unabhängiger Lauf (frischer Kontext, kein Selbst-Review). Geprüft wird der
Vertrag (Lastenheft, ADR, Spezifikation, CHANGELOG) gegen den Slice-Plan mit seinen zwei
Plan-Änderungen (Trennung Anforderung/Umsetzung, Zuschnitt auf Kotlin), gegen ADR-0027, ADR-0034,
ADR-0041, die Hard Rules und gegen den Code, der Zeichenketten heute lext (`lexKotlin` und
Geschwister), Konstrukt-Treffer erzeugt und Hinweise schreibt. Der Lexik-Vertrag ist gegen die
Kotlin-Sprachregeln, gegen eine Simulation des Vertrags auf den Primitiven des Lexers und gegen die
lokalen Checkouts von d-migrate und open-iam (nur gelesen) gegengeprobt.

**Gegenstand:** Commit `8bfcf94` (slice-234, AC-FA-RULE-011, ADR-0053) — nicht gepusht,
`origin/main` steht bei `3b297b3`. Mitgelesen: die Plan-Änderungen aus `70fbabe` und der Nehmer
slice-249 (`open/`).

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form.** Dieser Report friert ein; er zitiert Kennungen, nicht Adressen. Baseline-Stellen
> als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `8bfcf94` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-234 (in `in-progress/`, §1 mit zwei Plan-Änderungen), Nehmer slice-249 (Plan,
  `open/`), Welle-Plan welle-19
- GitHub-Issue #23 (Volltext über `gh api`, nur gelesen)
- ADR-0053 (neu, Proposed), ADR-0027 (Accepted, Satz „String-Literale bleiben die bestehende
  Grenze" teilweise abgelöst), ADR-0034, ADR-0041, ADR-0046, ADR-0050 (Mitnutzer des Lexers)
- AC-FA-RULE-011, AC-FA-CONF-001, AC-QA-02
- SPEC-CONF-001, SPEC-EXTRACT-001 (*Konstrukt-Treffer*), SPEC-RULE-001 (`construct-leak`),
  SPEC-CLI-001 (Hinweise), Stand 0.49.0
- Code: `lexKotlin`, `step`, `literal`, `lexString`, `stringBody`, `stringStep`, `rawClose`,
  `dollarRun`, `templateExpr`, `lexChar`, `lexBacktick`, `dollarPrefixedString`
  (`internal/adapter/driven/extract/kotlin_shape.go`); `fileImports`, `constructHits`,
  `prepSource`, `stripComments`, `copyLiteral` (`internal/adapter/driven/extract/extract.go`);
  `readKotlinText`, `formUnlexable` (`kotlin_names.go`); `gradleKotlinEdges` (`gradle_kotlin.go`);
  `ConstructHit`, `TextModelNotes` (`internal/hexagon/core/model.go`); `constructFindings`,
  `compositionRootFindings`, `HeuristicLimits` (`internal/hexagon/core/rules.go`); `Run`, `scan`,
  `writeLimitNotice`, `writeTextModelNotice`, `writeBuildNotice` (`internal/cli/cli.go`)
- `AGENTS.md` §3; `.claude/commands/slice.md` §Vor der ersten Änderung; `v6.13.0` ·
  `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice und §Lifecycle als State Machine;
  `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz
- Register: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`,
  `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`,
  `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`
- Kotlin-Sprachregeln: Zeichenketten-Literale, Roh-Zeichenketten (Schluss bei mindestens drei `"`,
  überzählige gehören zum Inhalt), Vorlagen `$name` (nur Bezeichner, kein Punkt) und `${…}`,
  Mehr-Dollar-Interpolation `$$"…"` (ab Kotlin 2.1 experimentell, 2.2 stabil: Vorlage erst ab
  `n` `$`), Escapes `\t \b \n \r \' \" \\ \$ \uXXXX`, Zeichen-Literale, Backtick-Bezeichner
  (auf der JVM ohne `.`, `;`, `[`, `]`, `/`, `<`, `>`, `:`, `\`)
- Konsumenten (lokale Checkouts, nur gelesen): d-migrate (`0d43baf82`), open-iam (`f1ad754`)

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | ADR-0053 sagt, der Lexer von `shapes` werde „zum dritten Mal genutzt; eine Änderung an ihm trifft `shapes`, das Kotlin-Textmodell und diesen Schalter", und nennt im Kontext nur das Textmodell als Mitnutzer. `lexKotlin` wird heute schon dreimal genutzt — `shapes` (`kotlin_split.go:37`), Kotlin-Textmodell (`kotlin_names.go:184`, `:203`) **und** `build_edges` (`gradle_kotlin.go:99`, ADR-0046 „auf der Lexik von `shapes`"); der Schalter ist der vierte. `build_edges` fehlt in der Liste der Betroffenen und ADR-0046 im `Bezug:`. | ADR-0053 §Kontext, §Konsequenzen; ADR-0046 | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:25-26`, `:95-96`, `:7`; `internal/adapter/driven/extract/gradle_kotlin.go:99` | ja — `grep lexKotlin` über `internal/` | Nutzer einer geteilten Komponente unvollständig gezählt |
| F-2 | MEDIUM | Lastenheft („der Text **jeder** Zeichenkette samt Anführungszeichen … ausgeblendet") und CHANGELOG („meldet … keinen Treffer mehr, der im Text einer Zeichenkette steht") sagen mehr zu als Spezifikation und ADR („**Code bleibt** ein Vorlagen-Ausdruck … **samt Inhalt**"). Eine Zeichenkette **in** einem Vorlagen-Ausdruck — `"${fmt("java.sql.Connection fehlt")}"` — bleibt nach der Spezifikation Code und meldet, nach dem Lastenheft nicht. Die Form ist an beiden Konsumenten häufig: 1488 Literale mit `${…}` und geschachtelter Zeichenkette in d-migrate, 59 in open-iam (`"${rootProject.properties["slf4jVersion"]}"`, `"principal '${principal.principalId.value}'"`); die Beispieltabelle enthält sie nicht. Die Fehlrichtung der Spezifikation ist die sichere (ein Befund mehr). | AC-FA-RULE-011 Beschreibung; SPEC-EXTRACT-001 *Konstrukt-Treffer*; ADR-0053 Punkt 2 | `spec/lastenheft.md:353-358`; `CHANGELOG.md:11-14`; `spec/spezifikation.md:274-278`; `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:40-45` | ja — Testfall `"${f("…")}"` in slice-249; Zählung über die Token von `lexKotlin` | Formen-Liste zwischen Straten nicht deckungsgleich |
| F-3 | MEDIUM | ADR-0053 Punkt 5 legt eine Ausgabe fest („in der Form der übrigen Hinweise") und nennt die erzeugende Stelle nicht — `.claude/commands/slice.md` verlangt seit slice-246, dass die ADR für jede Form die erzeugende Stelle und das dort Entschiedene nennt. Gelesen gegen `writeTextModelNotice`/`TextModelNotes` stimmen Kopfzeilen-Form, Einrückung, Sortierung, Entdoppelung, Kappung und Reihenfolge in `Run`; offen bleibt, was `<n>` in „`<n>` Treffer mit strings: ignore" zählt: Die Zeile `<pfad>:<zeile>: <form>` trägt den Eintrag nicht, zwei `ignore`-Einträge auf derselben Java-Zeile sind zwei Treffer und zwei Befunde, aber **eine** Zeile; beim Vorbild zählt `<n>` die entdoppelten Stellen. | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`); SPEC-CLI-001 | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:51-54`; `spec/spezifikation.md:806-814`; `internal/cli/cli.go:340-354`; `internal/hexagon/core/model.go:200-223` | ja — Testfall mit zwei `ignore`-Einträgen auf einer Zeile in slice-249 | Ausgabe-Vertrag nennt die erzeugende Stelle nicht |
| F-4 | MEDIUM | Die Beispieltabelle trägt keine reale Konsumenten-Zeile (alle Zeilen sind synthetisch; nur die erste stammt aus dem Issue). `.claude/commands/slice.md` verlangt „reale Konsumenten-Zeile → erwartetes Ergebnis" (seit slice-236). Reale, häufige Formen fehlen: Vorlage mit geschachtelter Zeichenkette (F-2); das Idiom `${'$'}` (9 Roh-Zeichenketten in d-migrate, 1 in open-iam), darunter `"/tmp/phase-c-absent-${'$'}{System.nanoTime()}.yaml"` (d-migrate, Test) — dort ist `{System.nanoTime()}` **Text**, und der Eintrag `System\s*[.(]` aus open-iam verschwände zu Recht; `\$`-Escapes (174 / 2 Literale); ein echter Meldungstext wie `emit("W201", …, "java.sql.Struct is not supported …")` (d-migrate, Produktivcode). Dagegen trägt die Tabelle `$$"""…"""`, das an keinem der beiden Konsumenten vorkommt (0 / 0). | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`) | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:57-74` | ja — Zählung über die Token von `lexKotlin` an beiden Checkouts | Beispieltabelle ohne reale Konsumenten-Zeile |
| F-5 | MEDIUM | Neben der Änderung stehen Zusagen, die sie widerlegt: SPEC-CONF-001 „Schlüssel, Defaults und fail-closed-Fälle sind mit `tech` **deckungsgleich**" — `tech` hat kein `strings`, und ein falscher `strings`-Wert ist ein fail-closed-Fall, den `tech` nicht kennt; SPEC-EXTRACT-001 „**dieselbe** Vorbereitung wie für Importe und `forbidden_constructs` (Schritt 4), keine eigene" und Lastenheft „auf **derselben Quell-Vorbereitung** wie `forbidden_constructs` — keine eigene" — ein `ignore`-Eintrag in Kotlin bekommt eine eigene (Umschreiben vor Schritt 4); die Ausnahme steht erst Sätze später, nicht am Satz. | SPEC-CONF-001; SPEC-EXTRACT-001; AC-FA-RULE-011 | `spec/spezifikation.md:106` (Satz „deckungsgleich"), `:258-260`; `spec/lastenheft.md:345` | ja — Wortvergleich | Alte Zusage neben der Änderung stehen geblieben |
| F-6 | MEDIUM | Der Zuschnitt auf Kotlin ist im Nehmer nicht nachgezogen: slice-249 nennt in §1 „die Erkennung je Sprache folgt der ADR" und den „Grenz-Hinweis" (die Grenz-Diagnose ist ein anderer Hinweis), in §2 „Testtabelle je Sprache", in §3 `rules.go` „Treffer gegen Literal-Bereiche prüfen" (der Vertrag schreibt die Quelle in der Extraktion um), in §4 die Rückführung „eine Sprache braucht einen eigenen Lexer — dann diese Sprache als eigener Slice" (widerspricht dem Out-of-Scope von AC-FA-RULE-011) und in §6 die Rust-Lifetime; welle-19 nennt die Umsetzung „Zeichenketten je Sprache ausnehmen". Die Adresse nimmt die Sendung so nicht an. | `AGENTS.md` §6 Schritt 4; `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice (Adresse nimmt an) | `docs/plan/planning/open/slice-249-constructs-strings-ignore-umsetzung.md:24-25`, `:36`, `:51`, `:60`, `:70`; `docs/plan/planning/welle-19-gradle-konsument-wuensche.md:107` | ja — Wortvergleich | Plan-Änderung nicht in den Nehmer-Slice übertragen |
| F-7 | MEDIUM | ADR-0053 nennt als Kosten nur Muster mit Anführungszeichen. Nicht genannt: `constructs` existiert für Bezüge, die keine Import-Zeile sind (ADR-0027 §Kontext); ein voll qualifizierter Name, den Code **als Zeichenkette** benutzt — `Class.forName("java.sql.DriverManager")`, ein ServiceLoader- oder JNDI-Name, ein Klassenname als Datenwert —, fällt mit `ignore` aus dem Monopol. Gemessen an beiden Konsumenten: kein `Class.forName`/`loadClass` im Produktivcode; d-migrate trägt `javaClass = "java.sql.Array"` als Datenwert (`CsvChunkWriter.kt:106`). Die Lücke ist dort theoretisch, im Vertrag aber nicht benannt. | ADR-0053 §Konsequenzen; ADR-0027 §Kontext | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:86-96` | nein — Urteil über eine fehlende Konsequenz | Fehlende wesentliche Konsequenz einer ADR |
| F-8 | LOW | „Er zerlegt jede **gescannte** Kotlin-Datei von d-migrate (2788) und open-iam (220)": Die Zahlen sind alle getrackten `.kt`-Dateien **einschließlich Tests** (`git ls-files '*.kt'`: 2788 / 220); gescannt unter der Konfiguration der Konsumenten werden 1312 bzw. 54 (Abdeckungs-Hinweis eines Overlays mit schichtloser Konfiguration und den `exclude` der Konsumenten, gegengezählt mit `find`). Dass die Messung `qualified_names` per Overlay braucht (keiner der beiden schaltet es), steht nicht da. Die Aussage hält, weil die gemessene Menge die gescannte umfasst; `.kts` ist nicht gezählt (aber ebenfalls zerlegbar, F-15). | Mess-Regel 1 (Geltungsbereich einer Messung) | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:29-31`; `docs/plan/planning/in-progress/slice-234-constructs-strings-ignore.md:28` | ja — zwei Zähler, siehe F-15 | Geltungsbereich einer Messung nicht benannt |
| F-9 | LOW | Lastenheft und CHANGELOG: „wirkt der Schalter nicht: **jeder Treffer** bleibt ein Befund, und ein eigener Hinweis nennt ihn"; die Spezifikation nennt nur Treffer, **die** ein Befund `construct-leak` werden. Ein Treffer in der Zone (oder in `composition_root` bei `allow`) ist kein Befund und steht nach der Spezifikation nicht im Hinweis. | AC-FA-RULE-011; SPEC-CLI-001 | `spec/lastenheft.md:357-358`; `CHANGELOG.md:14-15`; `spec/spezifikation.md:807-809` | ja — Wortvergleich | Formen-Liste zwischen Straten nicht deckungsgleich |
| F-10 | LOW | Die einfache Vorlage ist unscharf: ADR-0053 „das Bezeichner-Zeichen hinter dem `$`" (Einzahl), Spezifikation „der Bezeichner dahinter"; was ein Bezeichner ist (Kotlin: Buchstabe oder `_` am Anfang, Unicode-Buchstaben; `"$1"` ist keine Vorlage) und welche `$` eines überzähligen Laufs Code bleiben (`$$${x}` in `$$"…"`), steht nicht da. Der Lexer erkennt `$name` heute gar nicht (`dollarRun` behandelt nur `{` und Backtick) — die Umsetzung schreibt die Regel neu. Fehlrichtung: ein zu kurz erkannter Bezeichner blendet den Rest einer Bezeichner-Referenz aus. | ADR-0053 Punkt 2; SPEC-EXTRACT-001 | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:41`; `spec/spezifikation.md:275`; `internal/adapter/driven/extract/kotlin_shape.go:264-279` | ja — Testfälle `"$1"`, `"$ä"`, `$$"$$$x"` in slice-249 | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| F-11 | LOW | Die Tabellenzeile `` val `java.sql.Connection` = 1 `` ist auf der JVM kein gültiges Kotlin (`.` ist in Namen verboten); lexikalisch trägt sie, als Testzeile also verwendbar, als Beleg für eine reale Form nicht. | ADR-0053 Beispieltabelle | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:70` | nein — Kotlin-Compiler nicht im Repo | Beispielzeile in der Sprache nicht gültig |
| F-12 | LOW | slice-234 trägt nach den Plan-Änderungen Reste des alten Umfangs: §1 Ziel („Treffer, der **ganz** in einem Zeichenketten-Literal liegt", „Grenz-Hinweis", „Erkennung je Sprache"), §2 „Spezifikation geschärft (Beispieltabelle je Sprache)" (die Tabelle steht in der ADR, die Spezifikation trägt keine), §3 „Erkennung je Sprache", §6 „jede Sprache bekommt eine Gegenprobe". Der Zuschnitt-Absatz zitiert die DoD-Zeile „jeder unterstützten Sprache", die derselbe Commit umschrieb. §8 führt `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` als „2×, ein dritter Beleg wäre eine Lücke" — das Register hat fünf Belege und steht auf *verkörpert*. | `AGENTS.md` §6 Schritt 4; `AGENTS.md` §3.7 | `docs/plan/planning/in-progress/slice-234-constructs-strings-ignore.md:23-28`, `:53`, `:66`, `:85`, `:99-100` | ja — Wortvergleich; `ls` über `evidence/` | Plan-Änderung nicht in den Nehmer-Slice übertragen |
| F-13 | LOW | §1 sagt „die Rückführung aus §4 trat ein"; §4 benennt für diesen Fall `in-progress → next`. Gefahren wurde der Übergang nicht — der Slice blieb in `in-progress/` und wurde dort neu zugeschnitten. Die Änderung ist sichtbar (eigener Commit, Nehmer angelegt), die State Machine kennt diesen Zug aber nicht. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Lifecycle als State Machine | `docs/plan/planning/in-progress/slice-234-constructs-strings-ignore.md:30-35`, `:74-75` | ja — `git log --follow` | Rückführung benannt, Übergang nicht gefahren |
| F-14 | LOW | AC „Boundary (ohne Schalter)": „then ist die Ausgabe byte-gleich" — ohne Vergleichsgröße (gemeint: wie vor der Änderung / wie mit `strings: match`). | AC-FA-RULE-011 | `spec/lastenheft.md:371` | ja — Wortvergleich | Akzeptanzkriterium ohne Vergleichsgröße |
| F-15 | INFO | **Gegenprobe der Lexik, Ergebnis:** Jede Zeile der Beispieltabelle stimmt mit den Kotlin-Regeln und mit dem Vertrag überein — `"Typ $java.sql.Connection"` (Vorlage nur `$java`), `$$"""${java.sql.Connection}"""` (bei `$$` ist `${` Text), `"a\" …"`, `'"'`, Roh-Zeichenkette über drei Zeilen mit richtiger Folgezeile. Geprüft mit einer Simulation des Vertrags auf den Primitiven des Lexers (`consumeSpace`, `skipBlockComment`, `lexChar`, `lexBacktick`, `rawClose`, `templateExpr`; eigener Code nur für die Unterscheidung Text/Vorlage) plus elf zusätzliche Zeilen (`"${'$'}java.sql.X"`, `"$$java.sql.X"`, `$$"$$$java.sql"`, `'\''`, `""""` am Roh-Schluss, `"${…}"`, `` "$`…`" ``, Kommentar mit `"` hinter einer Zeichenkette): kein Fall, in dem Code ausgeblendet wird. Fail-closed bleibt umsetzbar: Die Grenzen der Literale entscheidet der vorhandene Lexer (offen am Dateiende ⇒ Fehler ⇒ ungekürzt); neu ist nur die Unterscheidung Text/Vorlage **innerhalb** eines Literals, deren Fehlrichtung auf einen Bezeichner begrenzt ist (F-10). Geltungsbereich: gültiges Kotlin; die Simulation ist meine, nicht die von slice-249. | `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` | Simulation in einer Kopie von `8bfcf94` im Scratch-Verzeichnis, Lauf im Image `a-check:compile` (ohne Netz) | ja | — |
| F-16 | INFO | **Gegenprobe an zwei Konsumenten:** Zerlegbarkeit mit zwei Zählern — `a-check:dev` mit Overlay `qualified_names: [kotlin]` ohne `exclude` (Instrument vorher an einer Datei mit offener Zeichenkette rot gesehen: „Datei für Namen und Supertypen nicht lesbar") und `lexKotlin` direkt: d-migrate 2839 Dateien (2788 `.kt` + 51 `.kts`), open-iam 357 (220 + 137), je **0** nicht zerlegbar. Simulation des Vertrags über alle Dateien: Länge und Zeilenzahl unverändert, für die neun `constructs`-Einträge von open-iam und vier Zusatzmuster **kein** neu entstehender Treffer. Verschwindende Treffer im Scan-Bereich: d-migrate sechs Zeilen `java.sql.` in Meldungstexten (`ValueSerializer.kt:76`, `CsvChunkWriter.kt:106-107`, `CanonicalValueCodec.kt:108`), drei PowerShell-Texte mit `System.`/`Runtime.`; **open-iam keine** — seine 0 Befunde ändern sich nicht. Verschwinden würden dort die Proben B3/B4 unter `docs/plan/adr/belege/0014/…` (per `exclude` nicht gescannt), die der Konsument selbst als „Fehlbefund" einstuft. Die zwei `.java`-Dateien von open-iam liegen unter `tools/` (ausgenommen) — kein Java-Hinweis. Formen: Roh-Zeichenketten 2348 / 48, davon mit `$` 637 / 25; `$name` gefolgt von `.` 161 / 75 (`"$path.typeId"` — die Form der Tabellenzeile ist real); `$$`-Präfix 0 / 0. | `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` | lokale Checkouts d-migrate, open-iam (nur gelesen, open-iam mit `--user`) | ja | — |
| F-17 | INFO | Hinweis an den Implementer von slice-249: Die Token von `lexKotlin` tragen keine Byte-Offsets, `tkSpace` verliert den Kommentartext, Vorlagen werden mit `emit=false` überlesen, `$name` wird nicht erkannt, und ein BOM wird vor dem Lexen abgeschnitten (Offsets um drei verschoben). Das Umschreiben braucht Offsets — eine Erweiterung des geteilten Lexers trifft alle vier Nutzer (F-1). `ConstructHit` braucht ein Feld für die Form; der Hinweis muss die Zonen- und `composition_root`-Entscheidung von `constructFindings` teilen. | ADR-0053 Punkt 2, 5 | `internal/adapter/driven/extract/kotlin_shape.go:27-32`, `:45-56`, `:94-115`, `:264-279`; `internal/hexagon/core/model.go:28-31`; `internal/hexagon/core/rules.go:62-81` | ja | — |
| F-18 | INFO | Das Benutzerhandbuch sagt „Zeichenketten-Literale bleiben in allen Sprachen die bekannte Heuristik-Grenze"; das wird mit slice-249 falsch, dessen DoD das Handbuch trägt. Der CHANGELOG-Eintrag in `[Unreleased]` beschreibt Verhalten, das erst slice-249 liefert (Präzedenz der Vertrags-Slices slice-240, slice-242). | `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` | `docs/user/benutzerhandbuch.md:692`; `CHANGELOG.md:11-16` | ja | — |

### Adversarische Verifikation der HIGH-Findings

- **F-1:** Gegenlesart geprüft — `build_edges` könnte als Teil von `shapes` gezählt sein, weil es
  dessen Normalisierung (`normalizeKotlin`) mitbenutzt. Dagegen: `gradleKotlinEdges` ruft
  `lexKotlin` selbst (`gradle_kotlin.go:99`) und arbeitet auf dessen Token (`dependencyBlocks`);
  ADR-0046 ist eine eigene Regel-Familie (Kanten aus Build-Dateien) mit eigenem Titel „auf der
  Lexik von `shapes`", genau wie ADR-0050 „auf dem Lexer von `shapes`" — die ADR-0053 aber getrennt
  zählt. Die Zahl „zum dritten Mal" und die Aufzählung der Betroffenen sind damit an einem
  Repo-Artefakt nachweislich falsch, und die Aussage steuert, was bei einer Änderung am Lexer neu
  zu prüfen ist (F-17: die Umsetzung braucht eine solche Änderung). Zweite Gegenlesart — die
  Konsequenz meine nur Nutzer, die Zeichenketten *auswerten*: `build_edges` liest
  Projektpfade und Koordinaten aus Zeichenketten-Token (`project(":x")`), wertet sie also aus.

Widerspricht der Implementer F-1, läuft der Konflikt-Pfad über den Architect
(`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz); eine
Herabstufung allein auf Widerspruch hin ist nicht vorgesehen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Lexik-Vertrag gegen Kotlin und gegen `lexKotlin` | geprüft, ohne Befund bis auf F-2, F-10: Begrenzer, Roh-Schluss (`rawClose`: ≥ 3, überzählige als Inhalt), `\`-Escape nur außerhalb roher Literale, Zeilenende beendet ein einfaches Literal mit Fehler, Mehr-Dollar-Schwelle „mindestens `n`" (`dollarRun`), `$`-Präfix nur direkt vor `"` (`dollarPrefixedString`), geschachtelte Block-Kommentare, `'\''` und `'"'` (`lexChar`); keine Zeile der Beispieltabelle falsch (F-15) |
| Fehlrichtung „verschluckt Code" | geprüft, ohne Befund: im Vertrag wird nur ausgeblendet, was der Lexer als Literal begrenzt; eine nicht zerlegbare Datei gleicht ungekürzt ab. Das Ausblenden erzeugt keine Kommentar-Öffner für die nachfolgende Vorbereitung (Leerzeichen statt Text), simuliert über beide Konsumenten ohne neuen oder verlorenen Code-Treffer (F-16) |
| Zuschnitt auf Kotlin, Ehrlichkeit für andere Sprachen | geprüft, ohne Befund: die sieben übrigen Backends (Java, Go, Rust, C++, Python, C#, TypeScript) sind vollständig genannt; die Begründung (einziger erprobter, fail-closed Lexer; Bedarf nur Kotlin) trägt — `copyLiteral` kennt nachweislich keine Roh-Formen und öffnet an einer Rust-Lifetime. Python (ohne C-Vorbereitung) fällt korrekt unter „ungekürzt, mit Form". Laut ist der Hinweis nicht: nur Befund-Treffer, gekappt bei zehn |
| Hinweis-Reihenfolge SPEC-CLI-001 gegen `Run` | geprüft, ohne Befund: Abdeckung → Grenze → Kotlin-Textmodell → **neu** → Build → Auflösung → Port-Scope; jeder „nach … vor …"-Satz der neuen und der Build-Zeile stimmt, der Satz des Textmodells („vor dem Build-Hinweis") bleibt transitiv wahr |
| „Form am Treffer, Hinweis nur für Befund-Treffer" gegen `constructHits`/`constructFindings` | geprüft, ohne Befund bis auf F-3: Treffer entstehen je (Eintrag, Zeile) auf der vorbereiteten Quelle, scan-weit; Zone und `composition_root: forbid` entscheidet der Kern — die Form lässt sich am Treffer tragen und dort filtern |
| `AGENTS.md` §3.4 — Spec-Straten referenzieren abwärts | geprüft, ohne Befund: neue Texte in Lastenheft und Spezifikation nennen keine ADR, keinen Slice, keinen Hash; Issue #23 nur in der Lastenheft-Historie (Präzedenz 0.36.0 mit #14) |
| ADR-Form, Supersedes, Index, Status | geprüft, ohne Befund bis auf F-1: alle Abschnitte der Ziel-Form; `Supersedes` nennt den abgelösten Satz von ADR-0027 und dass der Rest gilt; Index-Zeile mit Teil-Ablösung wie ADR-0052; `Proposed` gemäß `AGENTS.md` §3.5; `Schärft:` nur Spezifikation |
| AC-Form AC-FA-RULE-011 (`harness/rules/ac-form.md`) | geprüft, ohne Befund bis auf F-14: Happy, vier Boundary, Negative, Determinismus, Out-of-Scope mit Begründung; `make doc-structure` selbst gelaufen, Exit 0 |
| Versionen und Historie | geprüft, ohne Befund: Lastenheft 0.37.0, Spezifikation 0.49.0, `releasing.md` gezogen; Historie-Zeile 0.49.0 über 0.48.0 im absteigenden Block |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.6/§3.7 im Diff | geprüft, ohne Befund: kein Code, kein Move, keine Schwelle gesenkt (Opt-in, Default `match`), keine Kommentare, keine Zustandsfelder |
| `make doc-check`, `make doc-structure` | selbst gelaufen auf `8bfcf94`, Ausgabe in Datei: je Exit 0, „843 Datei(en) geprüft, 0 Befund(e)" vor dem Anlegen dieses Reports, mit ihm „844 … 0 Befund(e)" |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 6 |
| LOW | 7 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Nutzer einer geteilten Komponente unvollständig gezählt ·
Formen-Liste zwischen Straten nicht deckungsgleich · Ausgabe-Vertrag nennt die erzeugende Stelle
nicht · Beispieltabelle ohne reale Konsumenten-Zeile · Alte Zusage neben der Änderung stehen
geblieben · Plan-Änderung nicht in den Nehmer-Slice übertragen · Fehlende wesentliche Konsequenz
einer ADR · Geltungsbereich einer Messung nicht benannt · Lexik-Vertrag ohne Gegenprobe an der
Sprache · Beispielzeile in der Sprache nicht gültig · Rückführung benannt, Übergang nicht gefahren ·
Akzeptanzkriterium ohne Vergleichsgröße

F-3 berührt `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`, F-4
`BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`, F-2 und F-10
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`. F-16 ist die Gegenprobe zu
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`: an zwei Konsumenten gemessen, beide zerlegbar.
Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja — ein HIGH (F-1, nachweislich falsche Zählung der Lexer-Nutzer in den
Konsequenzen der ADR). Der Kern trägt: Der Lexik-Vertrag ist für gültiges Kotlin richtig, jede Zeile
der Beispieltabelle stimmt, die Fail-closed-Eigenschaft bleibt umsetzbar, und beide Konsumenten
sind vollständig zerlegbar. Der Zuschnitt auf Kotlin ist begründet und ehrlich ausgewiesen. Offen
sind die Behandlung von Zeichenketten in Vorlagen (F-2), die Zählweise des Hinweises (F-3), reale
Zeilen in der Beispieltabelle (F-4), die stehengebliebenen Zusagen (F-5) und der Nachzug in
slice-249 (F-6).

**Übergabe:** Findings an den Implementer von slice-234. Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
