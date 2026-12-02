# Review-Report: slice-249 (`constructs` nimmt Zeichenketten aus, Umsetzung) — 2026-12-02

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0053 (Accepted, beide Tabellen), gegen den
Vertrag in der Spezifikation (SPEC-CONF-001 `constructs`, SPEC-EXTRACT-001 *Konstrukt-Treffer*,
SPEC-CLI-001 *Hinweis zu `strings: ignore`*) und gegen die Hard Rules. Die DoD prüft der Verifier.

**Gegenstand:** Commit `0422332` (slice-249, AC-FA-RULE-011, ADR-0053). Plan: slice-249
(`in-progress/`). Auslöser: GitHub-Issue #23 (nur gelesen).

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-02

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `0422332` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-249; Spec-Reviews zu slice-234 (`2026-12-02-slice-234-constructs-strings-ignore-anforderung`,
  `…-anforderung-delta`), darin die Hinweise F-17, F-18 und N-8 an diese Umsetzung
- AC-FA-RULE-011; SPEC-CONF-001, SPEC-EXTRACT-001, SPEC-CLI-001 (Stand 0.49.0); ADR-0053, ADR-0027,
  ADR-0034, ADR-0041
- `AGENTS.md` §3; `.claude/commands/slice.md` Schritt 7 (Erwähnungen eines Schlüssels, `seit slice-241`);
  `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz
- Code: der gesamte Diff, dazu der ganze Lexer in `kotlin_shape.go`, `prepSource`/`stripComments`/
  `fileImports` (`extract.go`), `Evaluate`/`compositionRootFindings`/`NewConstruct`/`sortNotes` (core),
  `Run` mit der Reihenfolge der Hinweise (`cli.go`)
- Mutations-Katalog des Implementers (`mutate249.py`, `report.txt` im Scratch des Implementer-Laufs,
  nur gelesen); Overlays seiner Gegenprobe (`gp249/`, nur gelesen)
- Konsumenten (nur gelesen, `--network none`, `--user`, Konfiguration als Overlay): d-migrate,
  open-iam, ci-runners, d-check

**Gelaufene Sensoren und Proben:**

- `make lint`: Exit 0 · `make test`: Exit 0 · `make suppression-check`: Exit 0 ·
  `make arch-check IMAGE=a-check-rv249`: Exit 0 · mit diesem Report im Baum `make doc-check` und
  `make doc-structure`: je Exit 0, „847 Datei(en) geprüft, 0 Befund(e)". Ausgabe je in eine Datei,
  Exit-Code getrennt geprüft.
- **Eigene Bilder:** `a-check-rv249:dev` aus `0422332` (`make build IMAGE=a-check-rv249`),
  `a-check-rv249:parent` aus `0422332^` (`git archive` in den Scratch, `docker build`). Das Bild
  `a-check:old` des Implementers wurde nicht benutzt; sein Stand ist am Bild nicht ablesbar.
- **Byte-Gleichheit ohne Schalter**, Eltern gegen HEAD, stdout, stderr und Exit-Code: open-iam,
  ci-runners, d-migrate, a-check selbst (je mit eigener Konfiguration) und ein eigener Probe-Baum ohne
  `strings` — alle fünf identisch. **Geltungsbereich:** Unter den drei Konsumenten-Konfigurationen
  nutzt nur open-iam einen weiteren Lexer-Nutzer (`shapes`). Darum zusätzlich ein Overlay für
  d-migrate mit `qualified_names: [kotlin]`, `implements`, `build_edges` (`**/build.gradle.kts`),
  `.kts` in `languages` und **ohne** den Test-Ausschluss (Tests tragen die meisten Vorlagen): 2825
  Befunde, 25 Zeilen stderr, Eltern und HEAD byte-gleich. Damit sind alle drei anderen Nutzer des
  Lexers an realem Code gemessen.
- **Wirkung des Schalters an d-migrate** (Overlay: ein Eintrag `\bjava\.sql\.`, Zone
  `adapters/driven/persistence-jdbc`, Tests eingeschlossen): ohne Schalter 616 `construct-leak`, mit
  590. Zweiter Zähler: `comm` über (Pfad, Zeile) — 26 Zeilen entfallen, **0** kommen hinzu; jede der
  26 Quellzeilen einzeln gelesen, jede trägt den Treffer nur in einer Zeichenkette (darunter
  `ValueSerializer.kt:76` aus der Beispieltabelle). Kein Hinweis-Eintrag.
- **Zerlegbarkeit je Datei** (Overlay: Muster `^package\b`, eine Zone, die es nicht gibt,
  `composition_root: forbid`, `strings: ignore` — jede Datei mit `package`-Zeile wird ein Befund und
  stünde bei Fehlschlag im Hinweis): d-migrate 1312, open-iam 54, ci-runners 412, d-check 70 Befunde,
  **kein** Hinweis-Eintrag. 1312 und 54 stimmen mit den Scan-Zahlen der ADR, 70 mit der Go-Zahl für
  d-check.
- **Gegenprobe des Implementers mit Schalter** (open-iam, ci-runners) mit dem eigenen Bild
  wiederholt: Ausgabe byte-gleich zu seiner, je 0 Befunde (zum Wert siehe L-4).
- **Eigener Probe-Baum** (Kotlin, Kotlin mit CRLF, Kotlin mit ungültigem UTF-8 nach `$`, Kotlin mit
  offener Zeichenkette, Go, Go mit CRLF, Go mit `"\q"`, zwölf Java-Dateien, je eine Java-Datei in der
  Zone und unter `composition_root`; zwei `ignore`-Einträge): Ergebnisse unter Negativbefunde.
- **Randwerte des Schlüssels:** `strings: true`/`Ignore` → Exit 2 mit
  `strings "…" ungültig (match|ignore)`; `strings: [ignore]` → Exit 2 (YAML); `strings: ~` und
  `strings: ""` → wie `match` (I-2).
- Keine Mutation gefahren (Auftrag); fehlende Mutationen sind beschrieben (M-1).

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | MEDIUM | Vier Bedingungen der Hinweis-Ausgabe haben keinen Fall, der sie rot macht: die Kappung bei `noticeLimit`, die Restzahl `… und <n> weitere`, dass `<n>` vor der Kappung zählt, und der Ort zwischen dem Hinweis des Textmodells und dem Build-Hinweis. Der einzige Test, der `writeStringsNotice` erreicht (`TestStrings_Issue23`), erzeugt **eine** Fundstelle und prüft mit `Contains`, nicht die Position. Mutationen, die die Suite nach dem Lesen grün ließe (nicht gefahren): `i == noticeLimit` → `i == noticeLimit+1`; Restzahl `len(notes)-noticeLimit` → `len(notes)`; Kopfzeile `len(notes)` → `min(len(notes), noticeLimit)`; Aufruf in `Run` hinter `writeBuildNotice`. Das Verhalten selbst stimmt — Probe mit 15 Fundstellen: Kopfzeile `15`, zehn Zeilen, `… und 5 weitere`; Reihenfolge nach dem Code. Der Katalog des Implementers deckt den Hinweis nur mit dem Löschen des Aufrufs (L01). Entdopplung und Sortierung deckt `TestStringsNotes` (N04). | ADR-0053 Punkt 6 und §Fitness Function („je Bedingung eine Mutation"); `.claude/commands/slice.md` Schritt „Vor der ersten Änderung" (`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`) | `internal/cli/cli.go:135`, `:361-374`; `internal/cli/cli_strings_test.go:42-47` | ja — die vier Mutationen gegen `make test` | Bedingung des Codes ohne Fall in der Testtabelle |
| L-1 | LOW | Das Handbuch leitet die Liste mit „Drei Eigenschaften sind wichtig" ein; der Diff fügt einen Punkt ein („Zeichenketten zählen — außer mit `strings: ignore` …"), die Liste hat jetzt **vier** (Scan-weit · Kommentare · Zeichenketten · Unabhängig von `forbidden_constructs`). | `docs/user/` (Rang 6) gegen den eigenen Text | `docs/user/benutzerhandbuch.md:680-681`, `:683-713` | ja — Punkte zählen | Teilersetzung lässt alten Wortlaut stehen |
| L-2 | LOW | Der Absatz zu den Exit-2-Fällen von `constructs` nennt „ein unbekannter `match`-/`composition_root`-Wert" — ein unbekannter `strings`-Wert fehlt, obwohl er Exit 2 ist (Probe `strings: Ignore`, SPEC-CONF-001). Die Regel, jede Erwähnung eines geänderten Schlüssel-Satzes zu suchen, hätte die Stelle gefunden (`grep -n composition_root docs/user/benutzerhandbuch.md`). `--print-config` nennt `strings` ebenfalls nicht (I-1). | SPEC-CONF-001 (`constructs`, „ein anderer Wert → Exit 2"); `.claude/commands/slice.md` Schritt 7 (`seit slice-241`) | `docs/user/benutzerhandbuch.md:724-726` | ja — `grep` und Probe | Erwähnung des Schlüssels nicht nachgezogen |
| L-3 | LOW | Zwei Funktions-Kommentare im Lexer beschreiben nicht mehr, was da ist. `dollarRun`: „if it is at least n long and followed by `{`, the last n open a template" — der Rumpf behandelt jetzt zuerst die einfache Vorlage `$name` (und blendet im Maskier-Modus die `$` aus); die Backtick-Vorlage fehlte schon vorher. `step`: „With emit=false it only advances — the mode a template expression is scanned in" — `maskKotlin` fährt jetzt die **ganze** Datei mit `step(false)`. Beide Sätze sind wahr, aber enger als der Code; keiner fällt unter die HIGH-Klassen von §3.7. | `AGENTS.md` §3.7 (Zusage beschreibt, was da ist) | `internal/adapter/driven/extract/kotlin_shape.go:67-69`, `:279-280`; `internal/adapter/driven/extract/strings_mask.go:91` | nein — Urteil über Text | Teilersetzung lässt alten Wortlaut stehen |
| L-4 | LOW | Die Commit-Message sagt „der Lexer liefert seinen anderen drei Nutzern dasselbe" und belegt mit „Gegenprobe: ohne Schalter byte-gleich an open-iam, ci-runners, d-migrate". Von den drei Konfigurationen nutzt nur open-iam einen weiteren Nutzer (`shapes`); `build_edges`, `qualified_names` und `implements` sind in keiner konfiguriert, ci-runners hat kein Kotlin. Die Messung deckt die Behauptung nur zu einem Drittel und nennt das nicht. Ebenso die Gegenprobe „mit Schalter" aus der Übergabe: open-iam und ci-runners haben auch **ohne** Schalter 0 Befunde — sie konnte nicht rot werden und zeigt nur, dass der Schalter nichts hinzufügt. **Die Behauptung selbst stimmt:** eigene Messung mit allen drei Nutzern an d-migrate samt Tests byte-gleich, Wirkung des Schalters 616 → 590, alle 26 entfallenen Zeilen Zeichenketten (Proben oben). Betrifft den Beleg in der Closure-Notiz, nicht den Code. | `AGENTS.md` §5 Regel 15 (Mess-Regeln: Geltungsbereich einer Messung; eine Probe belegt erst, wenn sie rot war) | Commit-Message `0422332` | ja — `grep -E '^(shapes\|build_edges\|qualified_names\|implements):'` in den drei `.a-check.yml` | Geltungsbereich einer Messung nicht benannt |
| I-1 | INFO | `--print-config` zeigt im kommentierten `constructs`-Beispiel `match`, `adapter`, `composition_root`, aber nicht `strings`. Der Vertrag verlangt es nicht; die Vorlage ist kein Scan. | SPEC-CONF-001 | `internal/cli/cli.go:465-470` | ja — `--print-config` | — |
| I-2 | INFO | `strings: ~` und `strings: ""` gelten als `match` (kein Exit 2), wie bei `match:` und `composition_root:` im selben Eintrag. SPEC-CONF-001 nennt `match` als Default bei fehlendem Schlüssel; ein ausdrücklich leerer Wert ist dort nicht entschieden. Die Richtung ist fail-sicher (es wird mehr gemeldet, nicht weniger). | SPEC-CONF-001 | `internal/hexagon/core/rules.go` (`ParseStrings`) | ja — Probe | — |
| I-3 | INFO | Der Kotlin-Bezeichner der einfachen Vorlage folgt `unicode.IsLetter`/`unicode.IsDigit` (L*, Nd). Die Kotlin-Grammatik nennt zusätzlich `Nl` (Buchstaben-Ziffern wie `Ⅷ`); der Lexer des Compilers nutzt Javas `isLetter`/`isDigit`, die `Nl` ebenfalls nicht führen. Gegen den Compiler deckungsgleich; die ADR-Formel „Unicode wie in Kotlin" deckt beide Lesarten. Keine Aktion. | ADR-0053 Punkt 3 | `internal/adapter/driven/extract/strings_mask.go` (`identLen`) | nein — Lesart der Grammatik | — |

### Adversarische Verifikation

Kein HIGH-Finding. Geprüfte HIGH-Kandidaten:

- **Verschluckt das Ausblenden Code (still grün)?** Ausgeblendet wird nur in `lexString` (Öffnung samt
  `$`-Präfix), `stringStep` (Schluss, Escape, Text, `$`-Läufe) und `lexChar` (ganzes Literal nach dem
  Schluss). Code innerhalb einer Zeichenkette erreicht keinen dieser Zweige: der Vorlagen-Ausdruck
  läuft über `templateExpr` → `step(false)` (Code-Runen bleiben, nur geschachtelte Literale gehen
  wieder durch `lexString`/`lexChar`), der Bezeichner der einfachen Vorlage wird übersprungen, die
  Backtick-Vorlage über `lexBacktick` ohne Ausblenden. Danach sieht `stripComments` in Kotlin und Go
  außerhalb von Kommentaren und Backtick-Bezeichnern kein `"`, `'` mehr; es kann darum keinen
  Phantom-Kommentar mehr öffnen, und was es als Literal liest, kopiert es (es entfernt nur Kommentare).
  Gemessen: eigener Probe-Baum (14 Kotlin-Zeilen, unten) und d-migrate (0 neue, 26 entfallene Zeilen,
  alle Zeichenketten).
- **Verschiebt das Überspringen nach `$` das Ende einer Zeichenkette?** `identLen` verbraucht nur
  Runen mit `unicode.IsLetter`, `IsDigit` oder `_`; keine davon ist `"`, `\`, `$`, `\r`, `\n`.
  Ungültiges UTF-8 liefert `RuneError` (Kategorie So) und bricht ab; eine gültig dekodierte
  Mehrbyte-Rune enthält kein ASCII-Byte. Vorher lief derselbe Text Byte für Byte durch den
  `default`-Zweig von `stringStep`, der nur `l.i` erhöht. Ende, Zeilenzähler und Token-Text
  (`src[start:l.i]`) sind darum gleich. Gemessen: Byte-Gleichheit an vier Bäumen und an d-migrate mit
  allen drei Nutzern; Probe `"$\xff java.sql.X"` ausgeblendet, Folgezeile mit Treffer.
- **`Accepted`-ADR berührt?** `git show --stat 0422332` nennt weder `docs/plan/adr/` noch `spec/`.
- **Kommentar trägt keine Kommentar-Klasse (§3.7)?** Alle neuen Kommentare sind Zusage, Kopplung oder
  Abgrenzung im Indikativ; keiner beschreibt eine verworfene Alternative oder einen abwesenden Text,
  keiner bricht ab. Die zwei veralteten Funktions-Kommentare sind wahr, aber unvollständig (L-3).
- **„Drei Eigenschaften" als falsche Tatsachenbehauptung?** Gegenlesart geprüft: Die Zahl ist mit dem
  Einfügen falsch geworden, ohne dass eine Aussage über das Verhalten falsch ist; nach der
  Präzedenz des Bestands (*Teilersetzung lässt alten Wortlaut stehen*, slice-247) LOW (L-1).

Widerspricht der Implementer M-1, genügt Annahme oder Begründung; den Konflikt-Pfad über den
Architect (`v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Konflikt-Pfad als Rollen-Sequenz)
braucht es erst ab HIGH. Eine Herabstufung allein auf Widerspruch hin ist nicht vorgesehen.

### Abgleich des Mutations-Katalogs (Frage 3)

Die 30 Einträge treffen je eine Code-Bedingung; die Logs nennen die roten Tests (Mess-Regel „rot, und
woran"). M09 und M22 waren in Runde 1 grün bzw. ein Build-Fehler und sind in Runde 2 mit neuen
Fällen rot. Ohne Eintrag im Katalog, aber nach dem Lesen von einem vorhandenen Fall gedeckt:
`prepSource` auf der ausgeblendeten Quelle weggelassen (Zeile „comment" der Tabelle würde melden),
`r == '_'` in `identLen` entfernt (`"$_"` → `_`), die Roh-Erkennung (`HasPrefix` auf den Backtick) immer falsch (wirkt wie M16).
Äquivalent und darum ohne Fall: das Merken der Maske je Datei (`built`), das Behalten von `\r` in
`blankBytes` (die Treffer-Zeilen trennt nur `\n`). Ohne Fall: die vier Bedingungen aus M-1.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Beispieltabelle von ADR-0053, Zeile für Zeile | geprüft, ohne Befund: alle 23 Zeilen haben einen Fall — 21 in `TestStringsIgnore_Table` (22 Fälle; die Zeile „offene Zeichenkette" je für Kotlin und Go), „ohne `strings`" in `TestStringsIgnore_WithoutSwitch`, „zwei `ignore`-Einträge, eine Hinweiszeile" in `TestStringsNotes` (Einträge 0 und 1 auf `b.java:3`); die Erwartungen stimmen mit der Spalte *Ergebnis* |
| Umschreibungs-Tabelle von ADR-0053 | geprüft, ohne Befund: alle sechs Zeilen (zehn Zeichenketten) in `TestMaskKotlin_Rewrite`, dazu Vorlage mit Zeichenkette, `'x'`, BOM, Shebang, `"a\"b"` |
| Kotlin-Randfälle im eigenen Probe-Baum (Frage 2) | geprüft, ohne Befund: `"""a""""` gefolgt von Code → Befund (Rohstring-Schluss mit vier `"`); `'\''` gefolgt von Code → Befund; `"x" // "java.sql…` → kein Befund; `"$äjava.sql.Q"` → kein Befund; `"${"${java.sql.Inner::class}"}"` → Befund; `"${ "java.sql.InStr" }"` → keiner; `$$"$${…}"` → Befund, `$$"${…}"` → keiner; `` "$`java.sql.Bt`" `` → Befund (Backtick-Vorlage ist Code). Dieselbe Datei mit CRLF: dieselben Zeilen |
| Go-Randfälle im eigenen Probe-Baum | geprüft, ohne Befund: Import-Pfad, interpretiert, roh über zwei Zeilen (auch mit CRLF), `"\"…"` → kein Befund; `'"'` gefolgt von Code → Befund; `"\q"` → beide Treffer der Datei mit `Datei für Zeichenketten nicht lesbar`. `File.Offset` ist von `//line` unberührt, der BOM am Anfang wird vom Scanner übersprungen (N-8 des Delta-Reviews) |
| Hinweis gegen SPEC-CLI-001 / ADR-0053 Punkt 5–6 | geprüft, ohne Befund außer M-1: Kopfzeile und Abhilfe wortgleich mit Spezifikation, Handbuch und Test; Formtexte wortgleich; zwei Einträge auf derselben Java-Zeile → zwei Befunde, eine Hinweiszeile (`<n>` = 15 bei 3 + 12 Zeilen); Java-Datei in der Zone und unter `composition_root` (allow) → kein Eintrag; `constructLeaks` ist die eine Entscheidung für Befund und Hinweis |
| Ohne Schalter byte-gleich (ADR-0053 Punkt 7) | geprüft, ohne Befund: fünf Bäume plus d-migrate mit allen Lexer-Nutzern, Eltern gegen HEAD (Proben oben); `Form` bleibt ohne Schalter leer (M21, `TestStringsIgnore_WithoutSwitch`) |
| Konfiguration, fail-closed | geprüft, ohne Befund außer I-2: `ParseStrings` in der geschlossenen Menge, Exit 2 mit Pfad; `TestConstructsFailClosed` um `strings: skip` ergänzt |
| Hinweise F-17, F-18, N-8 der Spec-Reviews | geprüft: F-17 umgesetzt (BOM-Präfix in `maskKotlin`, `ConstructHit.Form`, geteiltes `constructLeaks`); F-18 umgesetzt (Handbuch 1.55; der CHANGELOG-Eintrag beschreibt jetzt geliefertes Verhalten); N-8 (a) Ende der Roh-Zeichenkette aus der Quelle mit Test, (b)/(c) durch `File.Offset` und den Scanner erfüllt, (d) über den Fehler-Handler |
| `AGENTS.md` §3.1–§3.6 | geprüft, ohne Befund: `make suppression-check` grün, kein `//nolint` im Diff, kein Move, keine Schwelle gesenkt, ADR-0053 unverändert, nichts unter `spec/` |
| `AGENTS.md` §3.7 (Kommentare im Diff) | geprüft, ohne Befund außer L-3; Test-Kommentare gegen ihre Assertionen gelesen (Mess-Regel 4): `TestStringsNotes` trägt jeden genannten Fall (Zone, `composition_root` allow, ohne Form, zwei Einträge); `TestStrings_Issue23` prüft „Kotlin weg" mit exaktem stdout |
| Schichtung / Abhängigkeiten | geprüft, ohne Befund: `go/scanner` und `go/token` sind Standardbibliothek, keine neue Modul-Abhängigkeit; `make arch-check` grün; `ParseStrings` im Kern neben `parseCompositionRoot`, das Lesen im Adapter |
| Doku gegen Verhalten | geprüft, ohne Befund außer L-1, L-2, I-1: das Hinweis-Beispiel im Handbuch entspricht der Ausgabe; die Beispiele `"${java.sql.Connection::class.simpleName}"` (meldet) und `"${f("java.sql.Connection")}"` (meldet nicht) stimmen; CHANGELOG `[Unreleased]` und SPEC-EXTRACT-001 widersprechen dem Code nicht |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 4 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Bedingung des Codes ohne Fall in der Testtabelle · Teilersetzung
lässt alten Wortlaut stehen · Erwähnung des Schlüssels nicht nachgezogen · Geltungsbereich einer
Messung nicht benannt

M-1 trägt die Klasse von `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (dort schon verkörpert).
*Teilersetzung lässt alten Wortlaut stehen* und *Geltungsbereich einer Messung nicht benannt* tragen
dieselben Namen wie in den Reviews zu slice-247 bzw. slice-234. Zuordnung und Zähler entscheidet die
Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** nein, kein HIGH. M-1 ist vor dem Abschluss zu klären (Fälle für Kappung,
Restzahl, Zählung vor der Kappung und Ort des Hinweises — oder eine Begründung, warum nicht).

Inhaltlich setzt der Code den Vertrag in allen geprüften Punkten um. Der Maskier-Modus ändert für die
drei anderen Nutzer des Lexers nichts — am Code begründet und an realem Code gemessen. Eine Form, in
der das Ausblenden Code verschluckt, ist nicht gefunden. An d-migrate entfallen genau die
Zeichenketten-Treffer.

**Übergabe:** Findings an den Implementer von slice-249. Widerspricht er dem MEDIUM, genügt Annahme
oder Begründung. Dieser Report ist Lauf-Beleg, keine Verifikation — die DoD prüft der Verifier
getrennt (Modul 11).
