# Review-Report: slice-237 (voll qualifizierte Kotlin-Namen, Umsetzung) — 2026-12-01

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0050 (Accepted; Punkte 1–3 und 7) und gegen
die Hard Rules. Die DoD prüft der Verifier.

**Gegenstand:** Commit `9c00d1a` (slice-237, AC-FA-EXTRACT-003, ADR-0050). Plan: slice-237
(`in-progress/`). Auslöser: GitHub-Issue #20.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `9c00d1a` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-237; die fünf Reviews zu slice-236 (`2026-12-01-slice-236-jvm-textmodell-anforderung`,
  `…-delta`, `…-delta2`, `…-delta3`, `…-delta4`)
- AC-FA-EXTRACT-003; SPEC-CONF-001 (`qualified_names`), SPEC-EXTRACT-001 (*Kotlin-Textmodell*, Punkt 1),
  SPEC-CLI-001 (*Hinweis des Kotlin-Textmodells*, Ort zwischen Grenz-Diagnose und Build-Hinweis)
- ADR-0050; `AGENTS.md` §3; Mess-Regeln des Reviewer-Skills
- Code: der ganze Diff, dazu `kotlin_shape.go` (`lexKotlin`, `classOf`), `extract.go` (`dedupeSort`,
  `filterIgnored`, Kotlin-Import-Muster), `rules.go` (`Tech.matches`, `HeuristicLimits`), `cli.go`
  (`Run`, `writeLimitNotice`, `--print-config`-Gerüst)
- Konsumenten (nur gelesen, `git archive` der getrackten Dateien in den Scratch des Laufs): d-migrate,
  open-iam (samt Probe `b-constructs` unter `docs/plan/adr/belege/0014/…`), belief-agent

**Gelaufene Sensoren und Proben:**

- `make test`: Exit 0 · `make suppression-check`: Exit 0 („keine Inline-Suppression … Selbsttest gefeuert“).
- **Probe-Datei** mit 30 Eingaben an `nameReader.qualifiedNames` (`package_base` `dev.example`, `tech`
  `java.sql`), in einer Kopie des Baums unter Scratch, `make`-äquivalenter `docker build --target test`.
  Ergebnisse in den Findings und Negativbefunden. Die Kopie ist danach verworfen; das Repo ist unberührt.
- **Mutation 1** — `writeTextModelNotice` hinter `writeBuildNotice` getauscht: ganze Suite grün → L-1.
- **Mutation 2** — `isBreak` ohne `nl` (jeder Leerraum, auch ein Kommentar ohne Umbruch, verbindet):
  ganze Suite grün → M-1.
- **Mutation 3** — Ziffer-Regel in `ktItems` entfernt (ein Bezeichner darf mit Ziffer beginnen):
  ganze Suite grün → M-1.
- **Kontroll-Mutation** — `!seen[sym]` durch `true` ersetzt: rot in
  `TestQualifiedNames_Table/once_per_file,_first_line`. Die Mutationen erreichen die Tests also.
- **Byte-Gleichheit ohne Schalter:** Bild aus dem Elternstand von `9c00d1a` gegen das Bild aus
  `9c00d1a`, beide in Scratch gebaut. Verglichen wurden stdout, stderr und Exit-Code an vier Bäumen
  (d-migrate, open-iam, belief-agent, a-check selbst): alle vier identisch. Geltungsbereich: Scan-Ausgabe
  dieser vier Konfigurationen; `--print-config` und `--print-graph` sind unberührt (kein Codepfad im
  Diff). Dazu der Code: `lexKotlin` läuft nur unter `lang == "kotlin" && m.QualifiedNames`; ohne Schalter
  ist `Imports` derselbe Ausdruck wie vorher und `TextNotes` leer.
- **Gegenprobe mit Schalter** (`qualified_names: [kotlin]` an die Kopien angehängt): d-migrate,
  open-iam, belief-agent je `gesamt: 0 Befund(e)`, Exit 0, kein Hinweis. Eingebauter Verstoß in der
  d-migrate-Kopie (`private val reviewProbe: dev.dmigrate.server.adapter.audit.logging.AuditEventJson? = null`
  in `hexagon/core/…/CancellationToken.kt`): Exit 1, `CancellationToken.kt:34: core-impurity: Kern
  importiert dev.dmigrate.server.adapter.audit.logging.AuditEventJson`. open-iam-Probe `b-constructs`
  mit Schalter: `B1Fqn.kt:3: app-impurity: Application importiert java.sql.Timestamp`, Hinweis
  `B5Umbruch.kt:3: voll qualifizierter Name über Zeilenumbruch`, B7/B8 je **ein** `app-impurity` (Import).
  Die Belege im Commit-Text stimmen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | MEDIUM | Der Kommentar der Testtabelle sagt „every form of ADR-0050 points 2–3 and the edge cases of the slice-236 reviews“ zu. Es fehlen Formen, die der Vertrag ausdrücklich regelt: ein Kommentar ohne Umbruch zwischen zwei Teilen (`dev.example./*c*/a.Repo` — „ohne Leerraum- oder Kommentar-Token dazwischen“), Leerraum ohne Umbruch vor einem `.`, und die Formen, die der vierte Delta-Review zu slice-236 als Nicht-Verbindung festhält (`foo()` · `.bar`, `foo!!` · `.bar`, `x` · `?.y`). Ebenso fehlen die als „Hinweis für die Tests von slice-237“ übergebenen Fälle (INFO I-2 des Anforderungs-Reviews: `import p.Outer.Inner` neben ausgeschriebenem `p.Outer.Inner` ergibt zwei Kanten; `ignore_symbols` gegen das gekürzte Symbol). Der Fall `number` (`val d = 1.5`) prüft die Ziffer-Regel nicht, denn `1.5` zählt ohnehin nie. Mutation 2 und Mutation 3 überleben die ganze Suite. Der Code selbst entscheidet die Probe-Fälle vertragsgemäß (Negativbefunde). | Reviewer-Skill §Mess-Regeln (Testkommentar ↔ Assertion, Allquantor); ADR-0050 §2–3; Review-Reports zu slice-236 | `internal/adapter/driven/extract/kotlin_names_test.go:19-71`; `internal/adapter/driven/extract/kotlin_names.go:61-65`, `:130` | ja — Mutation 2 und 3 grün, Kontroll-Mutation rot | Testkommentar sagt mehr zu, als seine Assertion prüft |
| L-1 | LOW | SPEC-CLI-001 legt für den Hinweis des Kotlin-Textmodells den Ort (nach der Grenz-Diagnose, vor dem Build-Hinweis), die Sortierung über (Pfad, Zeile, Form), die Entdopplung byte-gleicher Zeilen und den Deckel ab zehn fest. Der Code setzt alles um. Getestet ist nur der Text des Blocks mit `strings.Contains`; Mutation 1 (Ort getauscht) überlebt die Suite, Deckel und Sortierung über mehrere Dateien haben keinen Fall. Für Namen allein ist die Entdopplung heute nicht erreichbar (je Zeile endet höchstens eine Verbindung), mit den Fundstellen von slice-238 wird sie es. | SPEC-CLI-001 (*Hinweis des Kotlin-Textmodells*) | `internal/cli/cli.go:131`; `internal/hexagon/core/model.go:190-213`; `internal/cli/cli_qualified_test.go:51-63` | ja — Mutation 1 grün | Vertragsausgabe ohne Test |
| L-2 | LOW | Das Benutzerhandbuch sagt über einen verteilten Namen ohne Typ im ersten Teil: „Sonst steht er in einem eigenen Hinweis“. Spezifikation und Lastenheft-Out-of-Scope nennen die Bedingung: nur wenn die Verbindung mit `package_base` beginnt oder ein `tech`-Muster trifft. Probe: `repo` · `.find()` und `order.items` · `.size` erzeugen keine Zeile (so auch die Testtabelle). Der vierte Delta-Review zu slice-236 hatte dieselbe Lücke im Lastenheft als L-22 gemeldet; dort ist sie behoben, im Handbuch nicht übernommen. | AC-FA-EXTRACT-003 (Out-of-Scope); SPEC-EXTRACT-001 Punkt 1 | `docs/user/benutzerhandbuch.md:892-894` | ja — Wortvergleich, Probe | Zusage weiter als ihre Definition |
| L-3 | LOW | Eine Member-Kette nach `?.`, `!!.`, `)` oder `]` wird als Name gelesen: `x?.dev.example.a.Repo`, `x!!.dev.example.a.Repo`, `foo().dev.example.a.Repo` und `foo()` · `.dev.example.a.Repo` liefern je die Kante `dev.example.a.Repo`, `this.dev.example.a.Repo` dagegen keine (das `this` gehört zum Namen, das Präfix trifft nicht). Das folgt wörtlich der Definition „maximale Folge Bezeichner (`.` Bezeichner)+“ — der Code weicht nicht ab, aber weder Spezifikation noch ADR-0050 nennen diese Lesart als Grenze. Gemessen mit zwei Zählern (Zeilen-`grep` auf `[)?!\]]\.(dev\|java\|…)\.` und auf zeilenanführendes `?.`/`!!.`/`.`; `grep -oP` mit Lookbehind auf ein Nicht-Bezeichner-Zeichen vor `.<wurzel>.`, über alle getrackten `.kt`, Kommentare eingeschlossen): d-migrate 0, open-iam 0, belief-agent 0. | SPEC-EXTRACT-001 Punkt 1; ADR-0050 §2; AC-QA-02 | `internal/adapter/driven/extract/kotlin_names.go:193-216` | ja — Probe | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| L-4 | LOW | Die Plan-Tabelle §3 nennt `extract.go`, `config.go`, Tests und Doku. Der Diff legt `kotlin_names.go` neu an und ändert `core/model.go` (Kern: `TechMatches`, `TextModelNotes`, Feld `TextNotes`) und `cli/cli.go` (neuer Hinweis-Block). Der Hinweis-Block ist durch ADR-0050 Punkt 7 und die DoD gedeckt; die Tabelle bildet den Diff aber nicht ab, und §8 nennt für `internal/cli/` keine Sub-Area. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice; `AGENTS.md` §6 Schritt 4 | slice-237 §3, §8 | ja — Abgleich `git show --stat` | Plan-Tabelle deckt den Diff nicht |
| I-1 | INFO | Eine Zeile, die mit `import`/`package` beginnt, wird ganz übergangen — auch Code nach `;` (`import a.B; val x = dev.example.b.Repo` liefert keine Kante). Das ist der Vertrag („die Zeile, nicht die Anweisung“). Ebenso wird `@file:JvmName("X") package dev.example.x` auf **einer** Zeile nicht als Kopfzeile erkannt und liefert die Kante `dev.example.x`. Gemessen: beide Formen in den drei Konsumenten je 0. | SPEC-EXTRACT-001 Punkt 1 | `internal/adapter/driven/extract/kotlin_names.go:76-92` | ja — Probe | — |
| I-2 | INFO | Das Kotlin-Import-Muster ist ASCII (`[A-Za-z_][A-Za-z0-9_.]*`), der Namen-Leser nimmt Unicode-Bezeichner (`dev.example.ä.Ölrepo` → Symbol bis `Ölrepo`). Bei einem nicht-ASCII-Paket greift „Import geht vor“ deshalb nicht: Import (`dev.example.`) und Name sind verschiedene Symbole. Bestand des Import-Musters, nicht dieses Diffs. Gemessen: nicht-ASCII in `import`/`package`-Zeilen der drei Konsumenten 0. | SPEC-EXTRACT-001 Punkt 1 („nicht, wenn die Import-Extraktion dasselbe Symbol … liefert“) | `internal/adapter/driven/extract/extract.go:74` | ja — Probe | — |
| I-3 | INFO | `--print-config` zeigt `qualified_names` nicht (so wenig wie `cycles`). Kein Vertrag verlangt Vollständigkeit des Gerüsts; Hinweis für slice-238, das `implements` einführt. | SPEC-CLI-001 (`--print-config`) | `internal/cli/cli.go:435-480` | ja | — |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Token → Items, Bezeichner | geprüft, ohne Befund: Code-Runen der Klasse Wort werden zu Bezeichnern verbunden (Unicode-Buchstaben, Ziffern, `_`); Ziffer am Anfang → kein Bezeichner; Backtick-Bezeichner ist Literal und bricht den Namen; Zeichenliteral `'x'` stört nichts (Probe) |
| Kopfzeilen | geprüft, ohne Befund außer I-1: erstes Code-Token `package`/`import` mit Bezeichner auf derselben Zeile; Kommentar davor (`/* c */ package …`) bleibt Kopfzeile; `import(…)` ist keine; Deklaration nach Stern-Import wird gelesen |
| Teile und Verbindung | geprüft, ohne Befund außer L-3: `.` am Zeilenende und am Zeilenanfang, Kommentar am Umbruch (`a. // c` ⏎ `b`), Leerzeile am Umbruch, Verbindung über mehrere Zeilen und aus Einzelsegmenten (`dev` · `.example` · `.a` · `.Repo()` → ein Hinweis, Zeile 1), `?.`/`!!`/`)` am Umbruch beenden die Verbindung, Kommentar ohne Umbruch trennt zwei Namen; Typ im ersten Teil zählt, der Rest der Verbindung nicht; Aufrufkette auf fremdem Namen ohne Hinweis |
| Symbolschnitt und Zählbedingung | geprüft, ohne Befund: Schnitt nach dem ersten großgeschriebenen Segment (auch `Ö`), sonst ganzer Name; `package_base` nur mit Trenner (`dev.exampleX` zählt nicht), `package_base` allein ist kein Name; `tech` über `TechMatches` (Teilstring bzw. Regex wie bei Importen); `Repo::class`, `Repo<T>()`, `Repo` ⏎ `?.foo` zählen `Repo` |
| Zeile der Fundstelle | geprüft, ohne Befund: Zeile des ersten Segments; nach mehrzeiligem Block-Kommentar, mit CRLF und mit BOM korrekt (Probe); im CLI gleich der Befund-Zeile (`TestQualifiedNames_Issue20`, eingebauter Verstoß in d-migrate) |
| Einbindung in `fileImports` | geprüft, ohne Befund: Importe vor Namen in `dedupeSort` (erste Fundstelle gewinnt, Import bleibt — `TestQualifiedNames_ImportWins`, laut Commit mutationsgeprüft); danach `filterIgnored`, also gelten `ignore_symbols` für Namen wie für Importe; das Kotlin-Backend liefert schon entdoppelt, die zweite `dedupeSort` ändert ohne Namen nichts; der Lexer liest die Rohquelle, nicht `prepSource` |
| Rückwärtskompatibilität | geprüft, ohne Befund: ohne Schalter kein `lexKotlin`-Aufruf, auch nicht für nicht lexbare Dateien; Byte-Gleichheit an vier Bäumen gemessen (siehe Proben); `HeuristicLimits` sieht Namen, meldet aber nur relative Schreibweisen, die ein Name nie hat |
| Konfiguration, Exit 2 | geprüft, ohne Befund: fehlend → aus; leere Liste, Skalar, Objekt, `null`/leerer Wert (ScalarNode), andere Sprache, verschachtelte Liste, Kotlin nicht in `languages` → Fehler mit Schlüsselname; ohne `package_base` gültig, nur `tech` (`TestQualifiedNames_NoPackageBase`) |
| Hinweis-Block | geprüft, ohne Befund außer L-1: Kopfzeile, Fundstellen-Zeile, Abhilfe-Zeile und Deckel-Form wortgleich mit SPEC-CLI-001; Ort nach `writeLimitNotice`, vor `writeBuildNotice`; ohne Fundstelle keine Ausgabe; Exit-Code unberührt; nicht lexbare Datei an Zeile 1, ihre Importe bleiben |
| Doku | geprüft, ohne Befund außer L-2: Handbuch §4 (Beispiel, `tech`, Kommentar/KDoc/Zeichenkette, Symbol bis zum Typ, einmal je Datei, Import geht vor, Exit 2 ohne Kotlin, Hinweis-Beispiel), Optionalblock-Liste, Historie 1.52; README/README.de nennen die Fähigkeit ohne Überzusage; CHANGELOG `[Unreleased]` trägt den Eintrag seit slice-236 |
| `AGENTS.md` §3.1–§3.6 | geprüft, ohne Befund: `make suppression-check` grün, kein `//nolint`, kein Move, keine Schwelle gesenkt, ADR-0050 unverändert, keine Spec-Datei im Diff |
| `AGENTS.md` §3.7 (Kommentare im Diff) | geprüft, ohne Befund: die neuen Kommentare tragen Zusage, Kopplung (`dedupeSort` behält die erste Fundstelle; Verzweigungs-Decke des Lint-Profils) oder Abgrenzung (Hinweis getrennt von der Grenz-Diagnose) im Indikativ; keiner beschreibt eine verworfene Alternative oder abwesenden Text. Den Allquantor des Tabellen-Kommentars erfasst M-1 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 4 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Testkommentar sagt mehr zu, als seine Assertion prüft · Vertragsausgabe
ohne Test · Zusage weiter als ihre Definition · Lexik-Vertrag ohne Gegenprobe an der Sprache ·
Plan-Tabelle deckt den Diff nicht

M-1 trägt die Klasse von `BEO-GATE/testbeschreibung-weiter-als-assertion`. *Zusage weiter als ihre
Definition* und *Lexik-Vertrag ohne Gegenprobe an der Sprache* tragen dieselben Namen wie L-22 bzw. L-21
im vierten Delta-Review zu slice-236. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser
Report.

## Verdikt

**Merge-blockierend:** nein, kein HIGH. M-1 ist vor dem Abschluss zu klären: Die Testtabelle hält ihre
eigene Zusage nicht, und zwei Mutationen an Vertragsregeln überleben die Suite.

Inhaltlich setzt der Code den Vertrag in allen 30 durchgespielten Fällen wortgetreu um; L-3 ist eine
Lesart des Vertrags selbst, keine Abweichung des Codes. Ohne Schalter ist die Ausgabe an vier Bäumen
byte-gleich, und die Belege des Commit-Texts (drei Konsumenten 0 Befunde, eingebauter Verstoß gemeldet,
Probe B1 Befund, B5 Hinweis) sind nachgemessen.

**Übergabe:** Findings an den Implementer von slice-237. Widerspricht er dem MEDIUM, genügt Annahme oder
Begründung; den Konflikt-Pfad über den Architect braucht es erst ab HIGH. Dieser Report ist Lauf-Beleg,
keine Verifikation — die DoD prüft der Verifier getrennt (Modul 11).
