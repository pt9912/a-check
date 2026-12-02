# Review-Report: slice-234 (Delta) — 2026-12-02

**Review-Art:** Plan — unabhängiger Delta-Lauf (frischer Kontext, kein Selbst-Review, nicht der
Kontext des ersten Reports). Geprüft wird, ob der Delta-Commit jedes Finding des ersten Reports
behebt, und die neu aufgenommene Go-Hälfte des Vertrags: gegen die Go-Sprachspezifikation, gegen
`go/scanner` (eigene Proben im Toolchain-Image), gegen das Mess-Instrument der ADR und gegen die
lokalen Go-Konsumenten. Die Kotlin-Hälfte ist erneut gegen `lexKotlin` und gegen reale Zeilen in
d-migrate gelesen.

**Gegenstand:** Commit `ba8a17c` gegenüber `8bfcf94` (slice-234, AC-FA-RULE-011, ADR-0053) — nicht
gepusht. Erster Report: `2026-12-02-slice-234-constructs-strings-ignore-anforderung` (1 HIGH,
6 MEDIUM, 7 LOW, 4 INFO). Mitgelesen: Nehmer slice-249 (`open/`), Welle-Plan welle-19.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form.** Dieser Report friert ein; er zitiert Kennungen, nicht Adressen. Baseline-Stellen
> als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `ba8a17c` fest.

**Eingangs-Kontext:**

- Diff `8bfcf94..ba8a17c` (9 Dateien); erster Report (im selben Commit eingecheckt)
- Slice-Plan slice-234 (`in-progress/`), slice-249 (`open/`), welle-19; GitHub-Issue #23 (gelesen)
- ADR-0053 (Proposed), ADR-0027, ADR-0034, ADR-0041, ADR-0046, ADR-0050
- AC-FA-RULE-011, AC-FA-CONF-001, AC-QA-02; SPEC-CONF-001, SPEC-EXTRACT-001 (*Konstrukt-Treffer*),
  SPEC-CLI-001 (*Hinweis zu `strings: ignore`*), Lastenheft 0.37.0, Spezifikation 0.49.0
- Code: `lexKotlin`, `step`, `literal`, `stringStep`, `dollarRun`, `templateExpr`, `lexChar`
  (`internal/adapter/driven/extract/kotlin_shape.go`); `constructHits`, `prepSource`,
  `stripComments`, `copyLiteral` (`extract.go`); `writeTextModelNotice`, `noticeLimit`
  (`internal/cli/cli.go`); `TextModelNotes` (`internal/hexagon/core/model.go`); `go.mod`
- `.claude/commands/slice.md` §Vor der ersten Änderung (Ausgabe-, Lexik- und Beispieltabellen-Regel);
  `AGENTS.md` §3; `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Lifecycle als State Machine
- Register: `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`,
  `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`, `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
- Go-Sprachspezifikation (String literals: interpretiert und roh, Wagenrücklauf wird aus dem Wert
  roher Zeichenketten verworfen; Rune literals; Escapes; Kommentare ohne Schachtelung; BOM nur am
  Dateianfang zulässig); `go/scanner` im Image `a-check:compile` (`go1.27.3`)
- Kotlin-Lexik: Vorlage `$` + Bezeichner (Buchstabe oder `_`, dann Buchstaben, Ziffern, `_`;
  Unicode-Klassen Buchstabe/Ziffer), `` $`name` ``, Mehr-Dollar-Präfix
- Konsumenten (lokal, nur gelesen): d-check `751ebdf5`, pg-change-feed `9aeecbf6`, m-trace `bbed415`,
  ci-runners `23bbeb1d`, d-migrate `0d43baf82`, open-iam `650f605`

---

## Stand der Findings des ersten Reports

| ID | Kat. | Stand | Beleg |
|---|---|---|---|
| F-1 | HIGH | **behoben** | ADR-0053 §Kontext nennt `shapes`, `build_edges`, Textmodell (`:27-29`), §Konsequenzen „**vier** Nutzer … eine Änderung an ihm trifft alle vier" (`:127-130`); `Bezug:` trägt ADR-0046 und ADR-0050 (`:7`), der Index ebenso |
| F-2 | MEDIUM | **behoben** | Lastenheft (`:357-358`), Spezifikation (`:279-280`), ADR Punkt 3 (`:59-60`), CHANGELOG und AC „Boundary (Vorlage)" sagen übereinstimmend: Zeichenkette im Vorlagen-Ausdruck wird ausgeblendet, ihre Vorlagen nach derselben Regel. Umsetzbar gegen den Lexer: `templateExpr` ruft `step(false)`, das jede geschachtelte Zeichenkette über `literal(false, lexString)` und jedes Zeichen-Literal über `lexChar` vollständig konsumiert — die Grenzen sind bekannt, nur verworfen (`emit=false`); das trägt F-17 weiter |
| F-3 | MEDIUM | **behoben** | ADR Punkt 6 nennt die Stelle (`writeTextModelNotice`/`writeBuildNotice`, `internal/cli/cli.go`), Sortierung, Entdoppelung, `noticeLimit` (existiert, `cli.go:293`) und was `<n>` zählt; Spezifikation `:818-819` ebenso. Rest: N-6 |
| F-4 | MEDIUM | **teilweise** | drei reale Zeilen aufgenommen, `ValueSerializer.kt:76` wörtlich und mit trennender Wirkung; zwei der drei prüfen ihre genannte Eigenschaft nicht (N-2), Randfälle des Reviews fehlen (N-3) |
| F-5 | MEDIUM | **behoben** | „deckungsgleich, bis auf `strings`, das `tech` nicht kennt" (Spezifikation `:106`); „keine eigene — außer für einen Eintrag mit `strings: ignore`" (Spezifikation `:260`, Lastenheft `:345`), dazu „Für diesen Eintrag ist die Vorbereitung damit eine eigene" |
| F-6 | MEDIUM | **behoben** | slice-249 §1–§6 und welle-19 auf Kotlin und Go nachgezogen; kein „je Sprache", kein „Grenz-Hinweis", keine Rust-Lifetime, `rules.go`-Zeile ersetzt; die Rückführung betrifft jetzt den Lexer-Umbau |
| F-7 | MEDIUM | **behoben für Kotlin** | ADR §Konsequenzen „Aufgegeben: Namen, die Code als Zeichenkette benutzt" (`:119-122`). Für Go fehlt die gleichartige, dort größere Konsequenz: N-1 |
| F-8 | LOW | **behoben für Kotlin** | „2839, davon 1312 im Scan" / „357, davon 54 im Scan" (`:32-33`); 1312 mit `git ls-files` und den `exclude` von d-migrate nachgezählt. Für Go wiederholt: N-4 |
| F-9 | LOW | **behoben** | Lastenheft, CHANGELOG, ADR Punkt 5: „jeder Treffer, der ein Befund wird" |
| F-10 | LOW | **behoben** | Bezeichner definiert (Buchstabe oder `_`, dann Buchstaben, Ziffern, `_`, Unicode), „nach mindestens `n` `$`", die `$` selbst Text. Gegen die Kotlin-Lexik richtig: `"$1"`, `"$ "`, `"$"` am Ende und `"$."` sind Text (kein Bezeichner-Anfang); `"$_"` und `"$ä"` sind Vorlagen; in `$$"$$$x"` ist `x` die Vorlage, alle `$` Text. Rest: N-7; die Testfälle stehen nicht in der Tabelle (N-3) |
| F-11 | LOW | **behoben** | Zeile `` val `java.sql.Connection` = 1 `` entfernt |
| F-12 | LOW | **behoben** | slice-234 §1, §2, §3, §6, §8 tragen den Zuschnitt; §8 nennt `lexik-vertrag-ohne-sprach-gegenprobe` mit 5× und *verkörpert* |
| F-13 | LOW | **behoben (benannt)** | §1 sagt jetzt ausdrücklich, dass die Rückführung nicht gefahren wurde und der Slice stattdessen nur Vertrag und ADR trägt; der Zug bleibt außerhalb der State Machine, ist aber nicht mehr verdeckt |
| F-14 | LOW | **behoben** | „byte-gleich zu der vor dieser Anforderung" (Lastenheft `:374`) |
| F-15, F-16 | INFO | — | Gegenproben des ersten Laufs; die Kotlin-Tabelle ist hier erneut ganz durchgespielt (Negativbefunde) |
| F-17 | INFO | **offen, an slice-249** | ADR §Konsequenzen nennt jetzt Positionen, Vorlagen-Grenzen und `$name` als nötige Lexer-Erweiterung; BOM-Verschiebung und `ConstructHit`-Feld bleiben Hinweis an die Umsetzung |
| F-18 | INFO | **unverändert** | Benutzerhandbuch zieht slice-249 nach (DoD dort) |

## Findings dieses Laufs

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | In Go ist **jeder Import-Pfad eine Zeichenkette**; ein Eintrag mit `strings: ignore` trifft in Go keinen Import mehr. ADR-0053 nennt als Kosten nur Muster mit Anführungszeichen und Namen, die Code per Reflection als Zeichenkette nutzt (`:119-124`) — nicht, dass ein Import-Muster in Go mit dem Schalter still nie trifft. Die drei gemessenen Go-Konsumenten (d-check, pg-change-feed, m-trace) haben **keinen** `constructs`-Block; der einzige lokale Go-Konsument mit einem (ci-runners, `pattern: "github[.]com/aws/"`, `composition_root: forbid`) trifft 21 Zeilen in `.go`-Dateien, **alle** Import-Spezifikationen in Zeichenketten — mit `strings: ignore` wären es null. Die Wirkung des Schalters auf einen realen Go-Eintrag ist nicht gemessen. | ADR-0053 §Konsequenzen, §Kontext (Go); `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:36-40`, `:116-126` | ja — `git grep -E 'github[.]com/aws/' -- '*.go'` in ci-runners: 21 Zeilen, keine außerhalb einer Import-Zeichenkette | Fehlende wesentliche Konsequenz einer ADR |
| N-2 | MEDIUM | Zwei der drei realen Tabellenzeilen prüfen die Eigenschaft nicht, die ihre Klammer nennt. `ConnectionConfigParserTest.kt:24` steht in d-migrate **in einem Rohstring** (`"""…""".trimIndent()`, YAML-Inhalt; die `"` sind dort Text) und ist gekürzt wiedergegeben (`pg-prod` → `pg`, URL → `jdbc:…`); die Folgezeile `val c: java.sql.Connection` ist erfunden. Die reale Zeile enthält kein `java.sql.` — „Befund nur in der zweiten Zeile" gilt gleich, ob `'$'` als Zeichen-Literal und `{PG_PASS}` als Text erkannt werden oder nicht. Ebenso `ShelloutKeychainBackend.kt:123`: kein Treffer in der Zeile, eine Fehldeutung von `\$` als Vorlage änderte das Ergebnis nicht. Die Go-Zeile `s := "java.sql.\"Connection\""` trifft vor dem Escape und hängt von seiner Behandlung nicht ab. Die Fitness Function verlangt „je Bedingung eine Mutation, die einen Fall rot macht" — für `${'$'}{…}`, `\$` und Go-`\"` macht keine Zeile rot. | `.claude/commands/slice.md` §Vor der ersten Änderung (Beispieltabelle, Mutation je Bedingung); ADR-0053 §Fitness Function | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:91-92`, `:98`, `:136-137` | ja — Mutation „`{…}` nach `${'$'}` als Code" bzw. „`\$` als Vorlage" gegen die Tabelle; Zeilen in d-migrate `0d43baf82` gelesen | Beispielzeile prüft die genannte Eigenschaft nicht |
| N-3 | MEDIUM | Die Beispieltabelle trägt die Randfälle des ersten Reviews nicht, obwohl die Regel sie verlangt („dazu jeder Randfall, den ein Review meldet"): aus F-10 `"$1"`, `"$ä"`, `$$"$$$x"`; aus F-3 zwei `ignore`-Einträge mit Treffer auf derselben Zeile (eine Hinweis-Zeile, `<n>` = 1); aus F-15 `""""` am Roh-Schluss, `` "$`…`" ``, Kommentar mit `"` hinter einer Zeichenkette. Für Go fehlt jede Zeile mit einem Zeichen-Literal (`'"'`, `` '`' ``) — die Anforderung blendet sie aus, keine Zeile belegt es. Damit hat die Bezeichner-Regel aus F-10 und die Entdoppelung aus F-3 keinen Testfall, den slice-249 aus der Tabelle übernähme. | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`, `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`) | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:79-102` | ja — Wortvergleich Tabelle gegen erster Report F-3, F-10, F-15 | Randfall des Reviews nicht in die Beispieltabelle übernommen |
| N-4 | LOW | „`go/scanner` zerlegt jede Go-Datei von d-check (182), pg-change-feed (358) und m-trace (236)": Das Instrument läuft den Dateibaum ab (ohne `.git`, `vendor`), nicht die `languages`/`exclude` der Konsumenten. 182 und 358 sind alle getrackten Go-Dateien (gescannt: 70 bzw. 358); m-trace hat **235** getrackte Go-Dateien, die 236. ist `node_modules/.pnpm/flatted@3.4.2/…/flatted.go` (ungetrackt, fremd, von m-traces `exclude` und `languages`-Glob ausgenommen; gescannt: 125). Die Aussage hält, weil die Menge die gescannte umfasst; ihr Geltungsbereich steht nicht da — dieselbe Klasse wie F-8, die derselbe Commit für Kotlin behob. | Mess-Regel 1 (Geltungsbereich einer Messung) | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:38-39`; `docs/plan/planning/in-progress/slice-234-constructs-strings-ignore.md:40-41` | ja — `git ls-files '*.go'` gegen `find` und gegen die Scan-Menge, siehe Negativbefunde | Geltungsbereich einer Messung nicht benannt |
| N-5 | LOW | „d-migrate: 860 Dateien mit `${` in einer Zeichenkette, 1488 Zeichenketten in Vorlagen" (und Alternative D: „860 Dateien mit Vorlagen") lässt sich mit zwei anders gebauten Zählern nicht nachbilden: Lexer-Zähler (Kopie von `lexKotlin`, Zähler in `templateExpr` und für Literale unter `emit=false`) über alle 2839 Dateien: **901** Dateien mit Vorlagen-Ausdruck, **615** Literale mit geschachtelter Zeichenkette, **756** geschachtelte Zeichenketten; Text-Zähler (`${` im Literal-Token): **905** Dateien, 4481 Literale; über die Scan-Menge (1312): 508 Dateien, 321 / 418. Die 1488 stammen aus dem ersten Report und hießen dort „Literale mit `${…}` und geschachtelter Zeichenkette" — die ADR benennt sie um. Die Richtung (Vorlagen sind häufig) trägt; die Zahlen frieren mit der ADR ein. | Mess-Regel 2 (zweimal verschieden zählen); Mess-Regel 1 | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:34-35`, `:111` | ja — beide Zähler im Image `a-check:compile`, ohne Netz | Zahl mit zweitem Zähler nicht reproduziert |
| N-6 | LOW | Die Kopfzeile sagt „`<n>` Treffer mit strings: ignore", `<n>` zählt aber die entdoppelten Zeilen: zwei `ignore`-Einträge auf derselben Zeile sind zwei Treffer und zwei Befunde, die Kopfzeile sagt „1 Treffer". Der Satz dahinter legt die Zählung fest; das Wort in der Ausgabe nennt eine andere Einheit. | SPEC-CLI-001; ADR-0053 Punkt 6 | `spec/spezifikation.md:817-819`; `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:72-74` | ja — Wortvergleich | Kopfzeile benennt eine andere Einheit als ihre Zählung |
| N-7 | LOW | Mit der Bezeichner-Definition aus F-10 (Anfang Buchstabe oder `_`) ist `` $`name` `` innerhalb einer Zeichenkette keine einfache Vorlage mehr; Kotlin und `dollarRun` behandeln es als Vorlage. Der Satz „Ein Backtick-Bezeichner ist Code" steht unqualifiziert und lässt sich auch auf Backticks im Text einer Zeichenkette lesen (`"a `b` c"` — in Kotlin Text). Welche Lesart gilt, entscheidet der Vertrag nicht; die weite meldet mehr (sichere Richtung). | SPEC-EXTRACT-001 *Konstrukt-Treffer*; ADR-0053 Punkt 3 | `spec/spezifikation.md:276-280`; `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md:56-60`; `internal/adapter/driven/extract/kotlin_shape.go:270-274` | ja — Testfall `` "$`x`" `` und `"a `java.sql.X` b"` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| N-8 | INFO | Hinweise an slice-249 zur Go-Hälfte, gemessen mit eigenen Proben: (a) `go/scanner` liefert für eine **Roh-Zeichenkette mit `\r`** ein `lit` ohne die Wagenrückläufe (Go-Spezifikation) — Token-Offset plus `len(lit)` blendet bei CRLF zu kurz aus; der Rest samt schließendem Backtick bliebe stehen, und `stripComments` öffnete an ihm ein Literal bis zum Dateiende (Fehlrichtung: mehr Befunde, kein verschluckter Code). Das Ende ist aus der Quelle zu bestimmen; interpretierte Zeichenketten und Zeichen-Literale sind byte-gleich. (b) `//line`-Direktiven verschieben `FileSet.Position`; `File.Offset` ist unberührt. (c) BOM am Dateianfang überspringt der Scanner, die Offsets bleiben absolut. (d) Fehler und damit „nicht lesbar" sind auch unbekannte Escapes (`"\q"`), `'ab'`, ungültiges UTF-8, NUL und ein BOM mitten in der Datei — alles kein übersetzbares Go; die Liste der Spezifikation ist beispielhaft und deckt das mit „Meldet der Zerleger … einen Fehler". In den drei Konsumenten: 0 Roh-Zeichenketten mit `\r`, 0 `//line`. | ADR-0053 Punkt 4, 5 | Proben im Scratch-Verzeichnis (15 Dateien) | ja | — |
| N-9 | INFO | **Gegenprobe Go, Ergebnis:** eigenes Instrument (Dateiliste aus `git ls-files`, Scan-Menge nach `languages`/`exclude` der Konsumenten; Ausblenden simuliert mit Quell-Ende für Roh-Zeichenketten): d-check 182 (Scan 70), pg-change-feed 358 (358), m-trace 235 (125) — je **0** nicht zerlegbar, Länge und Zeilenzahl jeder Datei nach dem Ausblenden unverändert, `lit` = Quelltext für jedes Literal. Die Zeichenketten-Zahlen des Implementer-Instruments für d-check (17758 / 789 / 174) und pg-change-feed (26051 / 1305 / 104) reproduziert. Rot gesehen an `string literal not terminated`, `raw string literal not terminated`, `comment not terminated`, `illegal character U+0040 '@'`. Jede Go-Aussage der Spezifikation und jede Go-Zeile der Tabelle stimmt mit der Sprachspezifikation; eine Form, in der Code verschluckt würde, gibt es mit dem exakten Scanner und „Fehler ⇒ ungekürzt" nicht — nach dem Ausblenden trägt Go außerhalb von Kommentaren kein `"`, `'` oder Backtick mehr, `stripComments` arbeitet darauf exakt. | `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` | Image `a-check:compile`, `--network none`, Konsumenten nur lesend gemountet | ja | — |
| N-10 | INFO | Der Dateiname der ADR (`0053-constructs-zeichenketten-ausblenden.md`) nennt nur Kotlin; Titel und Index sagen „Kotlin und Go". Der Name friert mit `Accepted` ein. | ADR-Index | `docs/plan/adr/0053-constructs-zeichenketten-ausblenden.md` | ja | — |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Kotlin-Tabelle, ganz durchgespielt gegen den Vertrag und `lexKotlin` | geprüft, ohne Befund bis auf N-2: jede der 13 Kotlin-Zeilen liefert das genannte Ergebnis (`"Typ $java.sql.Connection"` → nur `java` bleibt; `$$"""${…}"""` → Text; `'"'` endet am zweiten `'`; Rohstring über drei Zeilen mit richtiger Folgezeile; `${f("…")}` → ausgeblendet) |
| Reale Zeilen in d-migrate `0d43baf82` | geprüft: `ValueSerializer.kt:76` wörtlich, `ShelloutKeychainBackend.kt:123` wörtlich, `ConnectionConfigParserTest.kt:24` gekürzt und ohne den Rohstring-Kontext (N-2); letztere liegt unter `src/test/` und damit außerhalb des Scans von d-migrate |
| Go-Lexik gegen Go-Spezifikation und `go/scanner` | geprüft, ohne Befund bis auf N-8 (Umsetzungshinweis): interpretierte und rohe Zeichenketten, Rune-Literale, keine Vorlagen, Kommentare ohne Schachtelung, Fehler ⇒ ungekürzt |
| Mess-Instrument der ADR (`goscan/main.go`) | geprüft: zählt richtig, was es abläuft, Fehler über den Handler, Gegenversuch rot gesehen (`rot.txt`); abgelaufen wird der Dateibaum statt der Scan-Menge (N-4) |
| Go-Konsumenten und `constructs` | geprüft: lokale `.a-check.yml` mit `go` in `languages`: a-check, ci-runners, d-check, m-trace, odata-recorder (×3), pg-change-feed, pgwire-recorder — `constructs` nur in ci-runners (N-1) |
| Konsistenz Lastenheft ↔ Spezifikation ↔ ADR ↔ CHANGELOG ↔ Slice-Pläne | geprüft, ohne Befund bis auf N-6, N-7: `grep` nach „nur Kotlin", „Kotlin-Dateien" ohne Go, „Grenz-Hinweis", „je Sprache", „zum dritten Mal", „deckungsgleich", „keine eigene" über die Vertrags-Artefakte — kein Rest einer alten Zusage; die Abhilfe-Zeile, die Formen `Datei für Zeichenketten nicht lesbar` / `Zeichenketten in <sprache> nicht erkannt` und „Treffer, der ein Befund wird" stehen in allen Straten gleich |
| `AGENTS.md` §3.4 — Spec-Straten referenzieren abwärts | geprüft, ohne Befund: neue Texte in Lastenheft und Spezifikation nennen keine ADR, keinen Slice, keinen Hash; `go/scanner` erscheint nur in der Spezifikation, nicht im Lastenheft |
| ADR-Form, Status, Index, Abhängigkeiten | geprüft, ohne Befund bis auf N-10: `Proposed` (§3.5), `Supersedes` auf Kotlin und Go erweitert, `Schärft:` nur Spezifikation, Index-Zeile und Bezüge nachgezogen; `go.mod` trägt genau `gopkg.in/yaml.v3` — „ohne neue Abhängigkeit" stimmt |
| AC-Form AC-FA-RULE-011 | geprüft, ohne Befund: neue Kriterien „Happy (Go)" und „Boundary (nicht erkannt)" mit Go, Out-of-Scope um Go ergänzt |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.6/§3.7 im Diff | geprüft, ohne Befund: kein Code, kein Move, keine Schwelle gesenkt, keine Kommentare, keine Zustandsfelder |
| `make doc-check`, `make doc-structure` | selbst gelaufen mit diesem Report im Baum, Ausgabe in Datei: je Exit 0, „845 Datei(en) geprüft, 0 Befund(e)" |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 3 |

Erster Report: von den 14 Findings HIGH bis LOW sind 11 behoben (F-1–F-3, F-5, F-6, F-9–F-14), F-7 und F-8 für Kotlin behoben und für
Go wiederholt (N-1, N-4), F-4 teilweise (N-2, N-3), F-17/F-18 als Hinweise an slice-249 offen.

**Finding-Klassen dieses Laufs:** Fehlende wesentliche Konsequenz einer ADR · Beispielzeile prüft die
genannte Eigenschaft nicht · Randfall des Reviews nicht in die Beispieltabelle übernommen ·
Geltungsbereich einer Messung nicht benannt · Zahl mit zweitem Zähler nicht reproduziert · Kopfzeile
benennt eine andere Einheit als ihre Zählung · Lexik-Vertrag ohne Gegenprobe an der Sprache

N-1 berührt `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (die gemessenen Konsumenten nutzen das
Merkmal nicht), N-2 und N-3 `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz` und
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`, N-4 dieselbe Klasse wie F-8 im selben Slice.
Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** nein — kein HIGH. Vor der Annahme der ADR zu klären: N-1 (in Go blendet der
Schalter jeden Import-Pfad aus; der einzige Go-Konsument mit `constructs` nutzt genau diese Form),
N-2 und N-3 (die Tabelle, die slice-249 zur Testtabelle macht, deckt drei benannte Bedingungen
nicht und trägt die Randfälle des Reviews nicht). Der Kern trägt: Die Go-Lexik ist gegen die
Sprachspezifikation und `go/scanner` richtig, die drei gemessenen Go-Konsumenten sind vollständig
zerlegbar (nachgemessen), die Kotlin-Tabelle liefert in jeder Zeile das genannte Ergebnis, und
F-1 sowie die übrigen Kotlin-Funde sind sauber behoben.

**Übergabe:** Findings an den Implementer von slice-234. Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
