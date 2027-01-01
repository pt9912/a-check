# Review-Report: slice-255 — 2027-01-01

**Review-Art:** Code — geprüft gegen Slice-Plan, ADRs, Spezifikation und Hard Rules; unabhängiger Lauf in frischem Kontext.

**Gegenstand:** `dbb73cfe..ed76dc39` auf `main`, vor allem `1208b86d` (ADR, Spezifikation) und `ed76dc39` (Code, Tests, Handbuch, CHANGELOG).

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

> **Zitier-Form.** Dieser Report friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** —
> `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den **geprüften Gegenstand** ist davon nicht betroffen — es
> zitiert den Stand des Laufs (`v6.13.0` · `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als Einstiegspunkt).

**Eingangs-Kontext:**

- Plan von `slice-255`; GitHub-Issue #30
- `ADR-0058` (Proposed), `ADR-0057`, `ADR-0034`, `ADR-0002`
- `AC-FA-EXTRACT-001`, `AC-FA-RULE-011`, `AC-QA-02`, `SPEC-EXTRACT-001`
- `AGENTS.md` §3 (Hard Rules); Report zu `slice-254`

**Messung und Geltungsbereich:** Alt ist das Image `v0.29.2` (Digest `e19f17e4…`), neu `a-check:dev`, frisch gebaut aus `ed76dc39`.

- **Kleine Bäume am gebauten Programm:** 63 Dateien in sieben C-Syntax-Sprachen mit `tech`, `constructs` (auch `strings: ignore`) und `forbidden_constructs`.
- **Bestand:** 28 837 lokale Kotlin- und Rust-Dateien, der Kommentar-Strip mit und ohne Verschachtelung verglichen. Das deckt den vorbereiteten Text und die
  Importe daraus, nicht die Befunde unter echten Konfigurationen.
- **Mutationen:** 26, nur im Container; 24 gegen die Tests des Extraktions-Pakets, die zwei an den Aufrufstellen zusätzlich gegen alle Go-Tests.
- **Nicht gemessen:** Ob die Quellen übersetzen, ist an den Sprachdefinitionen beurteilt. Kotlin-Beispiele mit einem `import` hinter Code sind kein gültiges Kotlin; die
  Aussagen dazu sind deshalb mit `constructs` und in Rust gegengeprüft.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Die neue Grenze ist zu eng beschrieben. Alle Texte nennen nur ein `/*` in einer **mehrzeiligen Roh-Zeichenkette** und ausgleichende `*/` **in Zeichenketten**. Gemessen verschluckt a-check auch in anderen Fällen still mehr als `v0.29.2`: (a) einzeilige Roh-Zeichenkette mit `"` darin, (b) gewöhnliche mehrzeilige Rust-Zeichenkette, (c) Zeichenkette in einer Kotlin-Vorlage, (d) ausgleichendes `*/` in einem **Zeilenkommentar**. Kein Befund, kein Hinweis. Der Satz der ADR, die Leitplanke halte „in diesem einen Fall nicht“, ist damit falsch. | `ADR-0058`, `SPEC-EXTRACT-001`, `AC-QA-02` | `docs/plan/adr/0058-verschachtelte-blockkommentare.md` §Konsequenzen, `spec/spezifikation.md:236`, `docs/user/benutzerhandbuch.md:1626`, `CHANGELOG.md:14` | ja — Testfall in `make test` | Lexik-Vertrag ohne Sprach-Gegenprobe |
| F-2 | MEDIUM | Die Verdrahtung ist ungetestet. Liest `fileImports` die Datei ohne Verschachtelung, bleibt die **ganze** Go-Testsuite grün, obwohl das Programm Issue #30 dann wieder zeigt. Ebenso grün bleibt dieselbe Änderung in `maskedLines` (`strings: ignore`). Die neuen Tests rufen nur `prepSource` auf. | `AC-FA-EXTRACT-001`, `AC-FA-RULE-011` | `internal/adapter/driven/extract/extract.go:229`, `internal/adapter/driven/extract/strings_mask.go:79` | ja — Mutation in `make test` | Bedingung ohne Mutation |
| F-3 | MEDIUM | Punkt 4 der Entscheidung (Anführungszeichen und `//` ohne Bedeutung im Kommentar) hält kein Test. Vier Mutationen, die `"`, `'`, Backtick oder `//` beim Zählen doch beachten, bleiben grün. Die Zeilen `/* " */x` und `/* // */x` ergeben über den Rückfall auch dann `x`; ihr Ergebnis hängt nicht an der genannten Bedingung. `/* don't /* a */ */import evil.X` hängt daran und fehlt. | `ADR-0058` §Entscheidung 4 | `docs/plan/adr/0058-verschachtelte-blockkommentare.md` Beispieltabelle, `internal/adapter/driven/extract/nested_comment_test.go:28` | ja — Mutation in `make test` | Bedingung ohne Mutation |
| F-4 | MEDIUM | Die Laufzeit wächst quadratisch mit der Zahl nie geschlossener Kommentare: Jeder sucht erst bis zum Dateiende. Eine Datei aus `/* /* */`-Zeilen braucht im Strip bei 256 KB 4,3 s (vorher 1,4 ms) und bei 1 MB 82 s (vorher 5 ms). Die ADR nennt diese Folge nicht. Im Bestand liegt das Maximum je Datei bei 12 ms. | `ADR-0058` §Konsequenzen | `internal/adapter/driven/extract/extract.go:657` | ja — Messung im Container | Konsequenz in ADR nicht genannt |
| F-5 | MEDIUM | Die Spezifikation widerspricht sich: Schritt 4 sagt neu, dass mehr ungelesen bleiben kann, und hält wenige Absätze später die Leitplanke „der Scanner verschluckt im Zweifel **weniger**“ ohne Einschränkung fest. Die ADR durchbricht eine Festlegung der akzeptierten `ADR-0034`, führt sie aber nur unter `Bezug`, nicht im Feld `Ergänzt`. | `ADR-0034`, `SPEC-EXTRACT-001` | `spec/spezifikation.md:253`, `docs/plan/adr/0058-verschachtelte-blockkommentare.md` Kopf | nein — Urteil über Text | Abweichung von Accepted-ADR nicht am Ort nachgezogen |
| F-6 | MEDIUM | Der CHANGELOG sagt zur Grenze nur, ein `/*` in einer Roh-Zeichenkette gelte „weiter“ als Kommentaranfang. Dass der Lauf dabei mehr übersehen kann als `v0.29.2`, fehlt; gerade das ist neu. Die ADR verlangt dort Regel **und** Grenze. | `ADR-0058` §Konsequenzen, Folgepflicht | `CHANGELOG.md:14` | nein — Urteil über Text | Grenze in Folgedokument nicht genannt |
| F-7 | LOW | Der Re-Evaluierungs-Trigger nennt nur einen verlorenen **Import**. In Kotlin stehen Importe vor jedem Code; dort trifft die Grenze `constructs`, `forbidden_constructs` und Deklarationen. Für Kotlin tritt der Trigger so praktisch nie ein. | `ADR-0058` §Re-Evaluierungs-Trigger | `docs/plan/adr/0058-verschachtelte-blockkommentare.md` §Re-Evaluierungs-Trigger | nein — Urteil über Text | Trigger deckt den Schaden nicht |
| F-8 | LOW | Alternative C wird als „Lexer je Sprache“ verworfen. Für Kotlin gibt es ihn im Repo schon, und er kennt Roh-Zeichenketten; mit `strings: ignore` findet a-check das Konstrukt hinter dem Phantom-Kommentar, ohne den Schalter nicht. Die Abwägung nennt das nicht. Offen wäre ein Lexer nur für Rust. | `ADR-0058` §Verglichene Alternativen, `ADR-0041` | `docs/plan/adr/0058-verschachtelte-blockkommentare.md` §Verglichene Alternativen | nein — Urteil über Text | Alternative unvollständig abgewogen |
| F-9 | LOW | Die neue Handbuch-Zeile nennt für `/*` in Roh-Zeichenketten nur Kotlin und Rust. Java-Textblöcke, C#-`"""` und C++-`R"(…)"` öffnen denselben Phantom-Kommentar bis zum nächsten `*/` (gemessen, alt wie neu). Das Handbuch nennt diese Sprachen nirgends. | `SPEC-EXTRACT-001` | `docs/user/benutzerhandbuch.md:1626` | ja — Testfall in `make test` | Grenze unvollständig genannt |
| F-10 | INFO | Vorbestand, Ursache von F-1 (b): Spezifikation, `ADR-0034` und der Kommentar an `copyLiteral` sagen, `"`-Zeichenketten seien in keiner unterstützten Sprache mehrzeilig. In Rust sind sie es. | `SPEC-EXTRACT-001`, `ADR-0034` | `spec/spezifikation.md:251`, `internal/adapter/driven/extract/extract.go:606` | ja — Testfall in `make test` | Bestandsvertrag weicht von der Sprache ab |
| F-11 | INFO | Vorbestand: Öffnet ein Kommentar auf einer Rust-Zeile mit ungeradem Apostroph (`&'a str`), gilt er als Zeichenkette. Ein Import in seinen Folgezeilen wird gemeldet, alt wie neu. Die Spezifikation nennt das für Import-Muster folgenlos; der Satz der ADR, die Regel lese „jeden gültigen Kommentar richtig“, stimmt dafür nicht. | `SPEC-EXTRACT-001`, `ADR-0058` | `spec/spezifikation.md:256`, `docs/plan/adr/0058-verschachtelte-blockkommentare.md` §Verglichene Alternativen | ja — Testfall in `make test` | Bestandsvertrag weicht vom Code ab |

**Messung zu F-1.** Jede Datei enthält dahinter `/** doc */`, einen Verstoß und zuletzt ein einzelnes `*/`:

| Form | Anfang | einzelnes `*/` | `v0.29.2` | neu |
|---|---|---|---|---|
| dokumentiert, Kotlin und Rust | `"""⏎/api/*⏎"""`, `r#"⏎/api/*⏎"#` | `"**/*.kt"`, `"*/5 * * * *"` | Befund | still |
| (a) Kotlin, eine Zeile | `"""<a href="/api/*">"""` | `"**/*.kt"` | Befund | still |
| (a) Rust, eine Zeile | `r#"<a href="/api/*">"#` | `"**/*.rs"` | Befund | still |
| (b) Rust, gewöhnlich | `"⏎/api/*⏎"` | `"**/*.rs"` | Befund | still |
| (c) Kotlin, Vorlage | `"${f("/api/*")}"` | `"**/*.kt"` | Befund | still |
| (d) Kotlin und Rust | wie dokumentiert | `// siehe **/*.x` | Befund | still |

Auch ohne ausgleichendes `*/` öffnen (a) und (b) einen Phantom-Kommentar bis zum nächsten `*/`; das war schon vorher so und ist ebenso ungenannt.

**Einstufung F-1:** HIGH, weil der Slice die stillen Fälle neu erzeugt und die Texte den Auslöser falsch eingrenzen. Der Skill führt diese Klasse unter HIGH; im Report zu
`slice-254` war der gleichartige Befund ebenso eingestuft. Im Bestand kommt der Fall nicht vor.

**Ist es vertretbar, die Grenze zu dokumentieren statt zu schließen?** Ja, wenn F-1 und F-5 behoben sind:

- **Nutzen:** In neun Dateien des Bestands (sieben verschiedene) ändert sich der vorbereitete Text. Alles, was zusätzlich verschwindet, ist auch nach dem eigenen Kotlin-Lexer
  Kommentar: 0 Zeilen echter Code verloren. Die Importe sind in allen 28 837 Dateien gleich.
- **Kosten:** Es braucht ein `/*` in einer nicht erkannten Zeichenkette **und** ein überzähliges `*/` weiter unten. Im Bestand trifft das keine Datei.
- **Leitplanke:** `ADR-0034` verbietet mehr Verschlucken als zuvor, und `AC-QA-02` verlangt, dass Grenzen dokumentiert sind. Eine Folge-ADR darf die Ausnahme machen; sie muss sie
  dann richtig und am Ort der Leitplanke nennen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Beispiele aus Issue #30 und Tabelle aus §2 des Plans | geprüft, ohne Befund — alt und neu wie angegeben, Zeilennummern stimmen |
| Java, Go, C#, C++, TypeScript | geprüft, ohne Befund — 20 Dateien, alt und neu gleich |
| `constructs`, `forbidden_constructs`, `strings: ignore`, Hinweis „zweite Direktive“ | am Programm geprüft — Treffer im äußeren Kommentar entfallen, dahinter bleiben sie; Lücken nur F-1 und F-2 |
| Kotlin-Deklarationen | im Bestand an den geänderten Dateien geprüft, ohne Befund |
| Gleichlauf mit `skipBlockComment` in `kotlin_shape.go` | geprüft, ohne Befund — gleiche Zählung; nie geschlossen ist dort ein Fehler, hier der Rückfall, wie in der ADR beschrieben |
| Umgebrochene Formen | geprüft, ohne Befund — mit Umbruch im Kommentar gilt weiter, dass Teile davor und danach getrennte Zeilen sind |
| Mutationen an Zählung, Rückfall, Sprachauswahl, Zeilenumbrüchen | 20 von 26 rot an benannten Fällen; die sechs grünen stehen in F-2 und F-3 |
| Sätze mit der alten Grenze (`spec/`, `docs/user/`, `README.md`, `harness/`, Code) | geprüft per Textsuche, ohne Befund — übrig nur in Historien und in der unveränderlichen `ADR-0057`, die `ADR-0058` ausdrücklich ergänzt |
| Kommentare im Code (`AGENTS.md` §3.7) | geprüft, ohne Befund |
| ADR-Form, Index, `Schärft:`, Status `Proposed`, Referenz-Richtung, Suppression, Commit-Schnitt | geprüft, ohne Befund außer F-5 |
| Sprachbelege (Kotlin und Rust verschachteln, die übrigen nicht) | geprüft aus Kenntnis der Sprachdefinitionen, nicht neu abgerufen; ohne Befund |
| `make gates` | Exit 0 auf `ed76dc39` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 5 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Lexik-Vertrag ohne Sprach-Gegenprobe · Bedingung ohne Mutation · Konsequenz in ADR nicht genannt · Abweichung von Accepted-ADR nicht am Ort
nachgezogen · Grenze in Folgedokument nicht genannt · Trigger deckt den Schaden nicht · Alternative unvollständig abgewogen · Grenze unvollständig genannt · Bestandsvertrag
weicht von der Sprache ab · Bestandsvertrag weicht vom Code ab

## Verdikt

**Merge-blockierend:** ja — F-1 bis F-6. Die Zählregel und der Rückfall sind richtig umgesetzt und lösen Issue #30; im Bestand geht kein Code verloren. Offen sind die zu eng
beschriebene Grenze, zwei Testlücken und die nicht genannte Laufzeit. `ADR-0058` bleibt bis zur Klärung `Proposed`.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure. F-10 und F-11 sind Vorbestand und brauchen in diesem Slice keine eigene
Aktion. Dieser Report ersetzt keine Verifikation gegen die DoD.

## Nachprüfung — Commit `fc434cd4`

Gleicher Prüfer, gleiche Regeln. Verdikt und Summary oben gelten für `ed76dc39`, dieser Abschnitt für `fc434cd4`. Neu ist `a-check:dev`, frisch gebaut aus `fc434cd4`;
`make gates` endet dort mit Exit 0.

| Befund | Stand |
|---|---|
| F-1 | behoben. Alle vier Formen stehen in Spezifikation, ADR, Handbuch und CHANGELOG und sind nachgemessen; Ränder: N-2, N-3 |
| F-2 | behoben. Beide Mutationen sind jetzt rot an `TestNestedCommentScan` |
| F-3 | behoben. Alle vier Mutationen sind rot, je an ihrer eigenen Zeile |
| F-4 | teilweise. Die gemeldete Form ist linear (512 KB in 37 ms), andere sind es nicht: N-1 |
| F-5 | behoben. Die Spezifikation schränkt die Leitplanke an Ort und Stelle ein, die ADR führt `ADR-0034` unter `Ergänzt` |
| F-6 | behoben |
| F-7 | behoben |
| F-8 | behoben. Die genannten Gründe stimmen mit dem Code überein |
| F-9 | behoben. C++, C#, Java, Kotlin und Rust sind gemessen; Rand: N-2 |
| F-10 | behoben in Spezifikation und Code-Kommentar |
| F-11 | ohne Aktion, wie vorgesehen; Benennung in der Closure |

**Liefert `nestedEnds` dasselbe wie vorher?** Ja. Verglichen ist der ganze Strip gegen die vorige Fassung an 7 391 483 Eingaben ohne Abweichung: 5 Millionen zufällige bis 60 Zeichen
aus fünf Zeichenvorräten (mit Anführungszeichen, Backslash und Umbruch) und **alle** Folgen aus `/`, `*`, `x` bis Länge 13. Darin sind versetzte Anfänge wie `*/*` enthalten. Der Code
stützt das: Gemerkt wird nur, was die Suche selbst als Anfang gelesen hat; ein versetzter Anfang wird neu gesucht.

### Neue Befunde

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Die Laufzeit ist weiter quadratisch, wenn Anfänge versetzt liegen: In `*/*` liest die Suche `*/` und merkt sich den Anfang dahinter nicht, der Strip setzt aber dort an. Die Folge `*/* /* /* /* */ ` wiederholt braucht bei 128 KB 3,6 s, bei 256 KB 18 s und bei 512 KB 107 s, mit `v0.29.2`-Regel 4 ms. Bei 128 KB ist das etwa siebenmal langsamer als die Fassung vor der Korrektur. Auch 22 von 3 000 zufälligen Wiederholfolgen sind auffällig langsam. Der ADR-Satz, viele nicht geschlossene Kommentare kosteten „nicht je Kommentar einen Durchgang“, und der Kommentar an `nestedEnds` gelten so nicht. | `ADR-0058` §Konsequenzen | `internal/adapter/driven/extract/extract.go:674`, `docs/plan/adr/0058-verschachtelte-blockkommentare.md:69` | ja — Testfall in `make test` | Zusage weiter als ihre Durchsetzung |
| N-2 | LOW | Zwei Formen fehlen in den Aufzählungen. (a) Endet eine Roh-Zeichenkette auf `\` (Rust `r"a\"`, C# `@"a\"`), öffnet ein `/*` in der **nächsten gewöhnlichen** Zeichenkette derselben Zeile den Phantom-Kommentar; in Rust geht mit überzähligem `*/` ein Befund verloren, den `v0.29.2` zeigt. (b) TypeScript: Backtick in einer Vorlage (`` `${f(`/api/*`)}` ``), alt wie neu. | `SPEC-EXTRACT-001`, `ADR-0058` | `spec/spezifikation.md:258`, `docs/plan/adr/0058-verschachtelte-blockkommentare.md` §Konsequenzen, `docs/user/benutzerhandbuch.md:1626` | ja — Testfall in `make test` | Grenze unvollständig genannt |
| N-3 | LOW | Handbuch und CHANGELOG sagen, ein `/*` in einer Roh-Zeichenkette gelte als Kommentaranfang. Einzeilig ohne `"` darin stimmt das nicht: Hinter `"""/api/*"""` und `r#"/api/*"#` wird richtig gelesen. Die ADR grenzt das richtig ein. | `SPEC-EXTRACT-001` | `docs/user/benutzerhandbuch.md:1626`, `CHANGELOG.md:14` | ja — Testfall in `make test` | Sprachgebundene Aussage verallgemeinert |

**Einstufung:** N-1 ist MEDIUM wie F-4; eine gültige Kotlin- oder Rust-Datei dieser Form ist nicht bekannt, aber die Zusage steht im Text. N-2 ist LOW statt HIGH wie F-1: Die Spezifikation
nennt die Roh-Form bereits als nicht erkannt, und der Verlust braucht drei Umstände zugleich.

### Messung der Grenzen

21 Formen in sieben Sprachen, je dreimal: Verstoß direkt dahinter, hinter `/** d */`, und zusätzlich mit `// siehe **/x` am Ende.

| Form | direkt dahinter | hinter `/** d */` | mit überzähligem `*/` |
|---|---|---|---|
| Kotlin: mehrzeilig roh, einzeilig mit `"`, Vorlage in `"…"` und in `"""…"""` | still, alt wie neu | Befund | `v0.29.2` Befund, **neu still** |
| Rust: mehrzeilig roh, einzeilig mit `"`, gewöhnlich mehrzeilig, `r"a\"` | still, alt wie neu | Befund | `v0.29.2` Befund, **neu still** |
| Java-Textblock; C# `"""`, `@"…"`, Vorlage, `@"a\"`; C++ `R"(…)"` mehrzeilig und einzeilig mit `"`; TypeScript Backtick in Vorlage | still, alt wie neu | Befund | Befund |
| Kotlin und Rust einzeilig roh ohne `"`; Go und TypeScript mehrzeiliger Backtick; TypeScript `"…"` in Vorlage | Befund | Befund | Befund |

### Negativbefunde der Nachprüfung

| Bereich | Ergebnis |
|---|---|
| 63 Dateien des ersten Laufs | Ausgabe Zeichen für Zeichen gleich |
| 14 Mutationen | 13 rot. Grün bleibt nur, geschlossene Enden nicht zu merken; das ändert kein Ergebnis, nur die Laufzeit, und ist kein Befund |
| Bestandszahl in der ADR (28 338 Dateien) | nicht nachgezählt; der erste Lauf hatte mit weiteren Ordnern 28 837 und ebenfalls neun geänderte |
| Neue Kommentare im Code (`AGENTS.md` §3.7) | geprüft, ohne Befund außer N-1 |

### Aktualisiertes Verdikt

**Merge-blockierend:** ja — allein wegen N-1. Offen sind 1 MEDIUM, 2 LOW und 1 INFO (F-11, ohne Aktion). Die Ergebnisse des Programms sind richtig und unverändert.
**Neue Finding-Klasse:** Zusage weiter als ihre Durchsetzung.

## Zweite Nachprüfung — Commit `7aa9a866`

Geprüft ist nur der Diff `fc434cd4..7aa9a866`, gemessen mit `a-check:dev`, frisch gebaut aus `7aa9a866`. `make gates` endet dort mit Exit 0.

| Befund | Stand |
|---|---|
| F-4, N-1 | behoben. Die versetzte Folge aus N-1 braucht bei 128 KB 1,7 ms statt 4,2 s |
| N-2 | behoben. Beide Formen sind genannt und nachgemessen, auch Kotlin `"""a\"""` und C# `"""a\"""`; C++ `R"(a\)"` ist zu Recht nicht dabei |
| N-3 | behoben in Handbuch und CHANGELOG |
| F-11 | ohne Aktion, wie vorgesehen |

**Gleichheit:** dieselben 7 391 483 Eingaben wie oben, keine Abweichung von der naiven Zählung.

**Aufwand:** linear für jede Eingabe. `nestedEnds` besucht jede Stelle einmal mit festem Aufwand, und der Rückfall sucht nur über Text, den der Strip danach überspringt. Gemessen an der
Folge aus N-1: 1 MB 9 ms, 4 MB 40 ms, 16 MB 119 ms, 64 MB 0,5 s. Die langsamste von 5 000 zufälligen Wiederholfolgen zu je 100 KB braucht 7 ms.

**Speicher:** linear, zusätzlich rund das Achtfache der Dateigröße je Kotlin- oder Rust-Datei (64 MB Quelle: 551 MB angefordert), auch ohne Kommentar in der Datei. Bei üblichen Quelldateien
ohne Belang; kein Befund.

**Mutationen:** 15, davon 12 rot. Die drei grünen ändern kein Ergebnis: Der Startindex `len(s)-2` überspringt ein Zeichen, das allein kein Zeichenpaar bildet, und die zwei am Wächter `inner > 0` lesen
in diesem Zweig immer 0. Die neue Testzeile mit dem offenen inneren Kommentar macht ihre Mutation rot.

**Bestand der kleinen Bäume:** die Befunde für 126 Dateien der ersten beiden Läufe sind gleich.

### Neuer Befund

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-4 | LOW | Das Handbuch nennt für TypeScript „eine Zeichenkette innerhalb einer Vorlage“. Das trifft nur die mit Backticks: Hinter `` `${f("/api/*")}` `` wird richtig gelesen, hinter `` `${f(`/api/*`)}` `` nicht. Die Spezifikation nennt die Form richtig. | `SPEC-EXTRACT-001` | `docs/user/benutzerhandbuch.md:1626` | ja — Testfall in `make test` | Sprachgebundene Aussage verallgemeinert |

### Endgültiges Verdikt

**Merge-blockierend:** nein. Offen sind 1 LOW (N-4) und 1 INFO (F-11, ohne Aktion). Der Review steht der Annahme von `ADR-0058` nicht entgegen.
