# Review-Report: slice-248 — 2026-12-02

**Review-Art:** Code + Vertrag (kombinierter Slice, Modul 10 §Drei Review-Arten) — geprüft gegen den
Slice-Plan, `AC-FA-RULE-011` (Lastenheft 0.38.0), `SPEC-RULE-001`/`SPEC-EXTRACT-001`
(Spezifikation 0.50.0), die Hard Rules `AGENTS.md` §3.1–§3.7 und die vorab benannten Klassen
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` und
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`. Nicht geprüft: DoD-Haken, Closure-Notiz
(Sache des Verifiers).

**Gegenstand:** Commit `bb105a1f` („feat(rules): slice-248 construct-leak nennt den getroffenen Text
(AC-FA-RULE-011)"), GitHub-Issue #22; Slice-Plan `slice-248`, Welle `welle-20`.

**Skill:** `.harness/skills/reviewer.md` @ Stand `bb105a1f` · **Modell:** claude-sonnet-5-5 ·
**Datum:** 2026-12-02

**Eingangs-Kontext:**

- `git show bb105a1f` (Code, Tests, Lastenheft, Spezifikation, Benutzerhandbuch, CHANGELOG)
- Slice-Plan `slice-248` (`in-progress/`), Welle-Plan `welle-20`
- Issue #22 (gelesen, nicht beschrieben)
- Mutations-Katalog des Implementers (`mut248/report.txt`, `mutate248.py`; nicht selbst gefahren)
- `a-check:dev` (Image-Stand 08:35:11, jünger als alle Quelldateien des Commits) gegen das Release
  v0.25.0 (`ghcr.io/pt9912/a-check@sha256:c7a81ebad61c6a9d134bc215288660a44334f22f908a2877867ade701231d776`);
  Probe-Bäume und Ausgaben unter `scratchpad/rv248/`

**Geltungsbereich der Messungen:** Probe-Bäume A–C (synthetisch, Kotlin/Java, 11 Regex-Einträge,
CRLF, ungültiges UTF-8, Mehrbyte, 5000 Zeichen) für den Ausgabe-Vertrag; zwölf Konsumenten-Bäume
(die `.a-check.yml` der Konsumenten-Repos) für die Gegenprobe — **davon liefert keiner einen echten
`construct-leak`-Befund** (alle drei mit Regex-`constructs`: open-iam und ci-runners 0 Befunde,
b-cad bricht an seiner eigenen Konfiguration mit Exit 2 ab, in beiden Images gleich). Die Gegenprobe
mit Befund läuft deshalb auf **Kopien** von open-iam und ci-runners mit eingefügten Verstößen
(Originale unverändert). Sie belegt die Wirkung auf deren `constructs`-Muster, nicht auf reale
Befunde.

---

## Findings

### F-1 — SPEC-RULE-001: Bedingung des Zusatzes ` (composition_root: forbid)` und Zonen-Trenner stehen nicht, wie der Code sie erzeugt

- `kategorie`: MEDIUM
- `quelle`: `AC-FA-RULE-011`; `SPEC-RULE-001` Zeile `construct-leak`; Klasse
  `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (Prüfpunkt 1 des Auftrags)
- `pfad`: `spec/spezifikation.md` (Tabellenzeile `construct-leak`, „Meldung `Konstrukt <muster>
  außerhalb <zonen>`, bei `composition_root: forbid` mit dem Zusatz …");
  `internal/hexagon/core/rules.go` `constructFindings` (`if inCompositionRoot`)
- `befund`: Der Zusatz steht nur, wenn die **Datei in der Composition Root** liegt
  (`inCompositionRoot`), nicht schon, wenn der **Eintrag** `composition_root: forbid` trägt. Gemessen
  an einer Kopie von ci-runners (Eintrag mit `forbid`): `src/bootstrap/leak248.go` trägt den Zusatz,
  `src/hexagon/x/leak248.go` mit demselben Eintrag nicht (ebenso Probe `E.kt`). Die Spezifikation
  sagt „bei `composition_root: forbid`" — gelesen als Eintrags-Eigenschaft ist das falsch. Zudem
  nennt sie `<zonen>` ohne den Trenner: mehrere Zonen stehen mit `|` verbunden
  (`persistence|plugin`, gemessen), `zoneLabel()`.
- `verifizierbar`: ja — Probe-Baum (Eintrag mit `forbid`, ein Treffer in der Composition Root, einer
  außerhalb) bzw. Lesen von `constructFindings`/`zoneLabel`.
- `klasse`: Ausgabe-Vertrag ungenauer als der erzeugende Code

### F-2 — Bedingungen ohne Mutation: fünf Mutationen bleiben grün

- `kategorie`: MEDIUM
- `quelle`: Reviewer-Skill MEDIUM *Bedingung ohne Mutation*;
  `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`; Prüfpunkt 4 des Auftrags
- `pfad`: `internal/hexagon/core/construct_text_test.go`;
  `internal/adapter/driven/extract/strings_mask_test.go` (`TestConstructHits_Text`);
  `internal/cli/cli_construct_text_test.go`
- `befund`: Die elf Mutationen A–K des Katalogs sind rot (aus dem Report des Implementers
  übernommen, nicht nachgefahren). Fünf Bedingungen von Code und Vertrag haben **keine** Mutation,
  die einen Test rot macht — je Lücke die Mutation, die grün bliebe:
  1. **Leftmost-first statt Leftmost-longest** (Spezifikation: „die Wahl der RE2-Auswertung wie
     `regexp.FindString`"): `re.Longest()` in `compileRegexp`. Jeder Test-Fall nutzt
     `java\.sql\.[A-Za-z]+`, bei dem beide Semantiken gleich enden. Gemessen: Muster `a|ab` auf
     `ab…` nennt `a`; kein Test trennt das von `ab`.
  2. **Zusatz nach Datei statt nach Eintrag** (siehe F-1): `if inCompositionRoot` →
     `if c.ForbidCompositionRoot` in `constructFindings`. Der Eintrag mit `forbid` wird in
     `TestConstructFindings_Text` nur in der Composition-Root-Datei getroffen; ein Treffer
     desselben Eintrags außerhalb (Meldung ohne Zusatz) fehlt in allen Tests.
  3. **Zwei Regex-Einträge treffen dieselbe Zeile, je eigener Treffer** (Lastenheft *Boundary
     (Treffer-Text)*, zweiter Halbsatz): Text aus dem falschen Eintrag, etwa ein Zeilen-Cache, der
     den Text des ersten Eintrags an den zweiten reicht. `TestConstructHits_Text` ruft
     `constructHits` mit **je einem** Regex-Eintrag auf; die Mehr-Eintrag-Tests
     (`TestConstructTwoEntriesSameLineDeterministic`, `strings_notes_test.go`) tragen keinen Text;
     der CLI-Test hat einen Eintrag. Das Verhalten stimmt (Probe A, `Zeile 2`: `Conn[a-z]+` →
     `Connection`, `java\.sql\.…` → `java.sql.Connection`), ist aber ungeprüft.
  4. **Byte- statt Rune-Index / Mehrbyte** (Prüfpunkt 3): `Find` auf `[]rune` umgestellt. Kein
     Fall hat vor dem Treffer ein Mehrbyte-Zeichen; Probe `ä+ö` ist korrekt, aber nur gemessen.
  5. **Treffer-Text aus der Zeile ohne Kommentare**: das Lastenheft nennt für den Text nur die
     Zeichenketten-Ausblendung; ein Treffer hinter einem Block-Kommentar derselben Zeile
     (`/* java.sql.A */ java.sql.B`) wird in keinem Test mit Text geprüft (Mutation: Text aus der
     Roh-Zeile bei Treffer-Entscheidung aus der bereinigten). `TestConstructHits_Text` hat nur ein
     Zeilenende-Kommentar *nach* dem Treffer.
- `verifizierbar`: ja — je Mutation ein `make test`-Lauf (nicht gefahren, Auftrag).
- `klasse`: Bedingung des Vertrags ohne Mutation

### F-3 — Benutzerdoku und Lastenheft nennen die Zeilen-Bereinigung und das Escaping des Treffer-Texts nicht

- `kategorie`: LOW
- `quelle`: `AC-FA-RULE-011`; Benutzerhandbuch §3.4/§4; Prüfpunkt 1 und 3
- `pfad`: `spec/lastenheft.md` (AC-FA-RULE-011 Beschreibung); `docs/user/benutzerhandbuch.md` §4
  `constructs`
- `befund`: Der Treffer stammt aus der **bereinigten** Zeile, nicht aus dem Quelltext: gemessen
  `val r = /* sql.inline */ sql.real` → `Treffer: val r =  sql.real` (Kommentar entfernt, zwei
  Leerzeichen), und mit `strings: ignore` `call("x y")` → `Treffer: call(     )`. Das Lastenheft
  nennt nur die Ausblendung der Zeichenketten; die Kommentar-Bereinigung steht allein in
  `SPEC-EXTRACT-001`. Ein Leser, der den Treffer im Quelltext sucht, findet ihn nicht als Teilstring.
  Das Handbuch nennt weder die Escape-Regel (`\` → `\\`, CR → `\r`; bei CRLF-Dateien endet ein
  Muster wie `W.*` auf `\r`, gemessen) noch, dass ein leerer Treffer entfällt, noch dass der Text
  nicht gekürzt wird (Probe: 5000 Zeichen, vollständig ausgegeben; im Lastenheft als Out-of-Scope
  benannt).
- `verifizierbar`: ja — Probe-Baum B/Probe 2.
- `klasse`: Ausgabe-Vertrag ungenauer als der erzeugende Code

### F-4 — Testkommentare beschreiben den früheren Wortlaut

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §3.7 (Kommentar beschreibt, was da ist)
- `pfad`: `internal/hexagon/core/construct_text_test.go:5-6` („`ok` is the old `Matches` answer"),
  `:35-36` („an entry without text keeps the old wording byte for byte")
- `befund`: „old" benennt den Zustand vor dem Slice statt die geltende Zusage; die Zusage ist
  *Meldung ohne Zusatz = `Konstrukt <muster> außerhalb <zonen>`* und *`ok` = Treffer ja/nein*. Die
  Assertionen prüfen die Zusage; die Einstufung bleibt LOW, weil beide Kommentare eine Zusage tragen
  und „old" nur das Adjektiv ist. Das Lastenheft führt dieselbe Redeweise („byte-gleich zu der vor
  dieser Anforderung") als eingeführte Form für Verträge.
- `verifizierbar`: nein (inferentiell, §3.7).
- `klasse`: Testkommentar nennt den früheren Zustand statt der Zusage

### F-5 — `Construct.Matches` hat keinen Produktions-Aufrufer mehr

- `kategorie`: LOW
- `quelle`: Maintainability; Plan §3 (Änderung an `extract`)
- `pfad`: `internal/hexagon/core/rules.go` (`func (c Construct) Matches`); Aufrufer nur in
  `rules_test.go`, `config_test.go`, `construct_text_test.go`
- `befund`: Der Adapter ruft `Find`; `Matches` (exportiert, einzeilig über `Find`) wird nur noch von
  Tests benutzt. `unused` des Linters meldet exportierte Methoden nicht (`make lint` grün,
  `make suppression-check` grün). Der Kommentar von `Find` begründet den Export mit dem Zeilen-Scan
  des Adapters und gilt damit für `Matches` nicht mehr.
- `verifizierbar`: ja — `grep -rn '\.Matches(' internal`.
- `klasse`: Toter Produktions-Code nach Umbau

### F-6 — Doku-Ergänzung in §2 liegt außerhalb des Plans

- `kategorie`: LOW
- `quelle`: `AGENTS.md` §6 Schritt 4 (Plan-Ausgabe nennt Out-of-Scope; Ausweitung ist
  Plan-Änderung)
- `pfad`: `docs/user/benutzerhandbuch.md` §2 (neuer Absatz „Weitere Hinweise, je bei ihrem Schlüssel
  in Abschnitt 4")
- `befund`: Der Absatz über drei andere Hinweise (Kotlin-Textmodell, `strings: ignore`, Build)
  hat mit `construct-leak` nichts zu tun; weder §1 noch §3 des Slice-Plans nennen ihn (der
  Plan nennt „Tests, Doku"), nur die Commit-Message. Die Aussagen sind geprüft und stimmen: vier
  Hinweise stehen darüber in §2, `noticeLimit = 10`, alle drei Funktionen schreiben auf `errw`
  nach der Zusammenfassung. Zudem nennt Plan §3 `extract.go`, geändert wurde `strings_mask.go`.
- `verifizierbar`: nein.
- `klasse`: Plan-Ausweitung nur in der Commit-Message benannt

### F-7 — Treffer-Text wird nur teilweise zu einer sicheren Zeile gemacht

- `kategorie`: INFO
- `quelle`: `SPEC-RULE-001` (Ausgabe-Regel der `shape-*`-Befunde), Prüfpunkt 3
- `pfad`: `internal/hexagon/core/shapes.go` `oneLine`; `internal/hexagon/core/rules.go`
- `befund`: `oneLine` ersetzt `\`, LF, CR. TAB, ESC, NUL, U+2028 und ungültiges UTF-8 stehen roh in
  der Meldung (gemessen: TAB als `^I`, `\xff\xfe` unverändert). Die Spezifikation sagt nur „auf eine
  Zeile gebracht wie bei `shape-unused`" und trägt damit dieselbe Grenze wie die `shape-*`-Meldungen;
  neu ist, dass nun auch Text aus fremden Quelldateien in `construct-leak`-Zeilen steht. Hinweis an
  den Architect für die Befund-Felder-Slices (`slice-231`/`slice-232`), kein Handlungsbedarf hier.
- `verifizierbar`: ja — Probe-Baum A.
- `klasse`: Fremder Text in Meldungszeile ohne vollständiges Escaping

### F-8 — Treffer wiederholt das Muster bei literalem Regex

- `kategorie`: INFO
- `quelle`: Prüfpunkt 5
- `pfad`: Konsumenten-Konfiguration ci-runners (`github[.]com/aws/`), open-iam (`\bjava\.sql\.`)
- `befund`: Bei einem Regex ohne Metazeichen gleicht der Treffer dem Muster bis auf Escaping
  (`github[.]com/aws/` → `Treffer: github.com/aws/`; `\bjava\.sql\.` → `Treffer: java.sql.`). Der
  Nutzen des Issues (die konkrete Klasse) stellt sich nur bei Mustern mit Zeichenklassen ein;
  bei den vorhandenen Konsumenten-Mustern mit festem Namenskern kommt wenig Information hinzu.
- `verifizierbar`: ja.
- `klasse`: Ausgabe-Zusatz ohne Informationsgewinn bei literalem Muster

---

## Negativbefunde

- geprüft, ohne Befund: **Eingabe-Vertrag/Decoder.** Bedeutung von `match` unverändert;
  `compileMatch` bleibt für `tech` (`NewTech`) und liefert nil/`re.MatchString`/Fehler wie zuvor;
  Fehlertexte (`ungültige Regex`, `ungültiges match`) stammen unverändert aus `compileRegexp`;
  `lists.go` (`ListEntry.Matches`) und `shapes.go` (eigene Regex-Pfade) berühren die Änderung
  nicht; Mutation K des Katalogs ist rot.
- geprüft, ohne Befund: **Ausgabe-Reihenfolge** `Konstrukt … außerhalb <zonen>` → ` (composition_root:
  forbid)` → `, Treffer: <text>` gleich im Code, in `TestConstructFindings_Text` und in den
  Proben (`cmd/main.kt`, ci-runners-Kopie). Der Pfad `compositionRootFindings` →
  `constructFindings(…, true)` trägt den Text.
- geprüft, ohne Befund: **RE2-Semantik und Rand.** Leftmost-first (`a|ab` → `a`), Mehrbyte
  (`ä+ö` → `äö`), `(?i)`, leerer Treffer (`x*`: kein Zusatz, Befund bleibt), CRLF (`\r`),
  `\`-Escape (`\\`), 5000 Zeichen, ungültiges UTF-8 (Byte-Schnitt am Treffer, kein Panic).
- geprüft, ohne Befund: **`strings: ignore`.** Treffer stammt aus der maskierten Zeile
  (`java.sql.ResultSet` statt `java.sql.Connection`); `Form` und `Text` stehen nebeneinander im
  Treffer; Hinweis auf stderr unverändert.
- geprüft, ohne Befund: **Gegenprobe an Konsumenten.** Zwölf Bäume, `a-check:dev` gegen v0.25.0:
  Ausgabe und stderr byte-gleich (alle ohne `construct-leak`-Befund; b-cad Exit 2 in beiden). Auf
  Kopien von open-iam (5 Befunde) und ci-runners (2) mit eingefügten Verstößen unterscheidet sich
  die Ausgabe **nur** um das Suffix `, Treffer: …`; nach `sed 's/, Treffer: .*//'` byte-gleich,
  Exit-Code und stderr gleich. **Schwach:** kein bestehender Konsument hat heute einen
  `construct-leak`-Befund, der Wortlaut-Wechsel ist an realen Befunden nicht belegt.
- geprüft, ohne Befund: **Weitere Erzeuger/Zitate der Meldung.** `grep` nach `Konstrukt ` über
  Code, Tests, Spezifikation, Handbuch, READMEs, `packaging/`, `harness/`, `.a-check.yml`: nur
  `rules.go` erzeugt die Meldung; zitiert wird sie in Handbuch §4, CHANGELOG, den Tests und alten
  Zeitdokumenten (eingefroren). Das Repo-eigene `.a-check.yml` führt kein `constructs`.
  `--print-config`-Vorlage und der Graph-Renderer nennen den Wortlaut nicht.
- geprüft, ohne Befund: **Hard Rules.** §3.1 (nur `make`/`docker`; `make lint` und
  `make suppression-check` selbst gefahren, grün), §3.2 (kein `//nolint`), §3.3 (ein Commit, kein
  Move), §3.4 (kein ADR-/Slice-/Wellen-Bezug in `spec/`; die Zeile „GitHub-Issue #22" folgt der
  Form früherer CR-Zeilen), §3.5/§3.6 (keine ADR, kein Gate gelockert).
- geprüft, ohne Befund: **Doku/Form.** Lastenheft 0.38.0 mit Historienzeile, Spezifikation 0.50.0
  mit Historienzeile (gleiche Stelle wie die Vorgänger), Handbuch 1.56 mit Historienzeile,
  `releasing.md` nennt 0.38.0, CHANGELOG `[Unreleased]` `Changed` nennt Wortlaut-Wechsel ohne
  Schalter und den Issue-Verweis; AC-Form: Happy, Boundary (zwei), Negative des Bestands,
  Out-of-Scope um zwei Punkte erweitert, Given/When/Then durchgehend.
- geprüft, ohne Befund: **Kommentare im Produktions-Code** (`model.go`, `rules.go`,
  `strings_mask.go`) tragen Zusage, Kopplung (`oneLine` wie die Shape-Meldungen) oder Abgrenzung;
  keine Chronik außer F-4 im Test.
- nicht geprüft: Closure-Notiz, DoD-Haken, Risiko-Ausgang aus §6 (Verifier); kein
  `make gates`/`make verify`-Lauf (Implementer-Beleg), keine eigenen Mutationen (Auftrag).

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 4 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Ausgabe-Vertrag ungenauer als der erzeugende Code ·
Bedingung des Vertrags ohne Mutation · Testkommentar nennt den früheren Zustand statt der Zusage ·
Toter Produktions-Code nach Umbau · Plan-Ausweitung nur in der Commit-Message benannt · Fremder Text
in Meldungszeile ohne vollständiges Escaping · Ausgabe-Zusatz ohne Informationsgewinn bei literalem
Muster

## Verdikt

**Merge-blockierend:** nein. Der Code erzeugt, was der Auftrag will, und ändert für die geprüften
Konsumenten-Konfigurationen nichts als das Suffix. Zwei MEDIUM-Findings sind **vor Acceptance zu
klären**: F-1 (die Spezifikation sagt die Bedingung des `forbid`-Zusatzes so, dass sie bei einer
Lesart dem Code widerspricht; bei der wörtlichen Lesart als Eintrags-Eigenschaft wäre es ein
HIGH der Klasse *Spec-Slice ohne Gegenprobe*) und F-2 (fünf Mutationen bleiben grün). F-1 ist der
Klasse `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` zuzurechnen — ein weiterer
Beleg für ihren Zähler.

**Übergabe:** Findings an den Implementer; Verdikt-Bedarf beim Architect nur, falls F-1 als
Vertrags-Frage (Eintrag oder Datei) bestritten wird. Dieser Report ist Lauf-Beleg, keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat (Modul 11).
