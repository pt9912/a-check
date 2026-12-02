# ADR-0053 — `constructs` blendet Zeichenketten auf Wunsch aus, in Kotlin und Go, mit einem echten Zerleger je Sprache (löst in ADR-0027 „String-Literale bleiben die bestehende Grenze" für `strings: ignore` ab)

- **Status:** Accepted
- **Datum:** 2026-12-02
- **Supersedes:** [ADR-0027](0027-constructs-roh-text-monopol.md) — die Aussage „String-Literale bleiben die bestehende Grenze" gilt nicht mehr für einen Eintrag mit `strings: ignore` in einer Kotlin- oder Go-Datei; alles Übrige gilt weiter
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung; 2026-12-02: „für go könnte man es machen")
- **Bezug:** [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0027](0027-constructs-roh-text-monopol.md), [ADR-0034](0034-stripcomments-string-literale.md), [ADR-0041](0041-shapes-sollform-je-datei.md), [ADR-0046](0046-build-kanten-gradle-kotlin.md), [ADR-0050](0050-kotlin-namen-und-supertypen.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schlüssel `strings` am `constructs`-Eintrag), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Absatz „Konstrukt-Treffer"), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (neuer Hinweis).

## Kontext

Ein `constructs`-Muster, das voll qualifizierte Namen einer Bibliothek außerhalb ihrer Zone verbietet,
trifft auch eine Fehlermeldung, die den Namen nennt (GitHub-Issue #23, Kotlin-Gradle-Konsument). Wer
das umgeht, schwächt das Muster. Kommentare nimmt a-check schon aus; Zeichenketten bleiben nach
[ADR-0027](0027-constructs-roh-text-monopol.md) die Grenze.

Die Erkennung, die es heute gibt, ist ein Kommentar-Entferner
([ADR-0034](0034-stripcomments-string-literale.md)): drei Begrenzer (`"`, `'`, Backtick), `\` als
Escape, `"`/`'` enden am Zeilenende. Er kennt keine Kotlin-Rohstrings (`"""`) und Vorlagen (`${…}`),
keine Java-Textblöcke, kein C#-Verbatim, keine Python-Dreifach-Anführung, und ein `'` als
Rust-Lifetime öffnet bei ihm eine Zeichenkette. Für einen Kommentar-Entferner ist das die richtige
Leitplanke — im Zweifel weniger verschlucken. Zum **Ausblenden** taugt er nicht: eine falsch
erkannte Zeichenkette verschluckte Code, und ein Verstoß würde still grün.

Echte Zerleger gibt es für zwei Sprachen:

- **Kotlin:** der Lexer von `shapes` ([ADR-0041](0041-shapes-sollform-je-datei.md)), den auch
  `build_edges` ([ADR-0046](0046-build-kanten-gradle-kotlin.md)) und das Kotlin-Textmodell
  ([ADR-0050](0050-kotlin-namen-und-supertypen.md)) nutzen. Er kennt Rohstrings, `$`-präfixierte
  Zeichenketten, `${…}`-Vorlagen mit geschachtelten Klammern und Zeichenketten, `` $`name` ``,
  Zeichen-Literale und Backtick-Bezeichner; eine offene Zeichenkette ist bei ihm ein Fehler.
  **Gemessen:** er zerlegt jede `.kt`- und `.kts`-Datei von d-migrate (2839, davon 1312 im Scan) und
  open-iam (357, davon 54 im Scan); das Instrument zeigte an einer Datei mit offener Zeichenkette rot.
  Vorlagen sind dort häufig (d-migrate: gut 900 Dateien mit Vorlagen — zwei Zähler des Reviews:
  901 und 905 —, 756 Zeichenketten in Vorlagen-Ausdrücken).
- **Go:** der Scanner der Standardbibliothek (`go/scanner`) — exakt, ohne neue Abhängigkeit (a-check
  hat genau eine, `yaml.v3`), und er meldet Fehler, statt zu raten. **Gemessen** in Docker mit dem
  Toolchain-Image des Repos: er zerlegt jede Go-Datei der Bäume von d-check, pg-change-feed und
  m-trace (182, 358, 236; davon im Scan 70, 358, 125) ohne Fehler; an einer offenen Zeichenkette
  und drei weiteren Fehlerarten meldete er einen Fehler.

Für die übrigen sechs Sprachen gibt es keinen solchen Zerleger: Chroma (reiner Go-Code) ist ein
Hervorheber, der rät und nie „nicht zerlegbar" sagt; tree-sitter braucht cgo und verträgt sich nicht
mit dem statischen distroless-Binary.

## Entscheidung

1. **Schlüssel `strings` am `constructs`-Eintrag**, geschlossene Menge `{match, ignore}`, Default
   `match` (heutiges Verhalten). Ein anderer Wert ist Exit 2.
2. **`ignore` wirkt in Kotlin- und Go-Dateien.** Vor der Vorbereitung aus
   [ADR-0034](0034-stripcomments-string-literale.md) wird für diesen Eintrag jede Zeichenkette und jedes
   Zeichen-Literal **samt Anführungszeichen** Byte für Byte durch Leerzeichen ersetzt; Zeilenumbrüche
   bleiben, die Zeilennummern also auch. Kommentare bleiben stehen; die Vorbereitung entfernt sie
   danach wie bisher. Danach läuft der Abgleich je Zeile unverändert.
3. **Kotlin**, mit dem Lexer von `shapes`: Zeichenketten `"…"`, `"""…"""`, mit `n` führenden `$`;
   Zeichen-Literale `'…'`. **Code bleibt** ein Vorlagen-Ausdruck (`{…}` nach mindestens `n` `$`, samt
   Inhalt bis zur passenden `}`) und eine einfache Vorlage — der Bezeichner nach mindestens `n` `$`
   (ein Buchstabe oder `_`, dann Buchstaben, Ziffern, `_`, Unicode wie in Kotlin); die `$` selbst sind
   Text. Eine Zeichenkette **in** einem Vorlagen-Ausdruck ist wieder eine Zeichenkette und wird
   ausgeblendet, ihre Vorlagen wieder nach derselben Regel. Code ist auch ein Backtick-Bezeichner
   außerhalb einer Zeichenkette und als Vorlage `` $`name` `` (nach mindestens `n` `$`); ein Backtick
   im übrigen Text einer Zeichenkette ist Text.
4. **Go**, mit `go/scanner`: interpretierte (`"…"`) und Roh-Zeichenketten (`` `…` ``), Zeichen-Literale
   `'…'`.
5. **Nicht zerlegbar oder andere Sprache:** Meldet der Zerleger einen Fehler, oder ist die Datei weder
   Kotlin noch Go, gleicht der Eintrag ungekürzt ab. Jeder Treffer trägt dann eine Form — `Datei für
   Zeichenketten nicht lesbar` bzw. `Zeichenketten in <sprache> nicht erkannt` —, und jeder solche
   Treffer, der ein Befund `construct-leak` wird, steht im Hinweis. Der Konsument sieht, wo der Schalter
   nicht gewirkt hat, statt es zu vermuten.
6. **Der Hinweis** entsteht wie seine Nachbarn: der Kern entscheidet, welche Treffer Befund werden
   (die Regel `construct-leak`), und liefert die Fundstellen mit Form; die Ausgabe schreibt eine
   Funktion neben `writeTextModelNotice` und `writeBuildNotice` in `internal/cli/cli.go`, nach dem
   Hinweis des Kotlin-Textmodells und vor dem Build-Hinweis, in deren Form: Kopfzeile
   `Hinweis: <n> Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:`, je Fundstelle
   `  <pfad>:<zeile>: <form>`, sortiert nach (Pfad, Zeile, Form), byte-gleiche Zeilen einmal — zwei
   `ignore`-Einträge mit Treffer auf derselben Zeile ergeben **eine** Zeile, und `<n>` zählt die Zeilen
   nach dieser Entdoppelung —, ab zehn gekürzt mit Restzahl (die gemeinsame Konstante `noticeLimit`),
   eine Abhilfe-Zeile. Exit-Code unberührt — die Treffer sind ohnehin Befunde.
7. **Ohne `strings: ignore` byte-gleich** zum Stand vor dieser Entscheidung, auch die Treffer in
   Zeichenketten.

**Beispieltabelle** (Eintrag `pattern: '\bjava\.sql\.'`, `match: regex`, `strings: ignore`, Datei
außerhalb der Zone) — die Umsetzung macht sie zur Testtabelle:

| Zeile | Ergebnis |
|---|---|
| Kotlin: `val text = "Bitte nicht java.sql.Connection verwenden"` (Issue #23) | kein Befund |
| Kotlin: `emit("W201", table, column, value, "java.sql.Struct is not supported in 0.3.0; using toString()")` (d-migrate, `ValueSerializer.kt:76`) | kein Befund |
| Kotlin: `// java.sql.Connection im Kommentar` | kein Befund (wie heute) |
| Kotlin: `val c: java.sql.Connection? = null` | Befund |
| Kotlin: `val m = "${java.sql.Connection::class.simpleName} fehlt"` | Befund (Vorlagen-Ausdruck ist Code) |
| Kotlin: `val m = "${f("java.sql.Connection")}"` | kein Befund (Zeichenkette in der Vorlage) |
| Kotlin: `val m = "Typ $java.sql.Connection"` | kein Befund (`java` ist die Vorlage, `.sql.Connection` Text) |
| Kotlin: `val u = "pw=${'$'}{java.sql.Connection}"` (Form aus d-migrate, `ConnectionConfigParserTest.kt:24`, um das Muster ergänzt) | kein Befund (`'$'` ist ein Zeichen-Literal in der Vorlage, `{java.sql.Connection}` danach Text; als Vorlage gelesen wäre es Code) |
| Kotlin: `val p = "\${java.sql.Connection}"` (Form aus d-migrate, `ShelloutKeychainBackend.kt:123`) | kein Befund (`\$` ist Text, `{…}` also keine Vorlage) |
| Kotlin: `val s = "'Stop' java.sql.Connection"` | kein Befund (`'` in einer Zeichenkette öffnet kein Zeichen-Literal) |
| Kotlin: `val q = """` / `  java.sql.Connection` / `"""` und danach `val c: java.sql.Connection` | Befund nur an der Zeile nach dem Rohstring, mit ihrer richtigen Nummer |
| Kotlin: `val m = $$"""${java.sql.Connection}"""` | kein Befund (bei `$$` ist `${` Text) |
| Kotlin: `val q = "a\" java.sql.Connection"` | kein Befund (`\"` beendet nicht) |
| Kotlin: `val c = '"'; val d: java.sql.Connection` | Befund (das Zeichen-Literal endet am zweiten `'`) |
| Go: `` msg := `java.sql.Connection` `` | kein Befund |
| Go: `s := "\"java.sql.Connection"` | kein Befund (`\"` beendet nicht; als Ende gelesen wäre der Rest Code) |
| Go: `c := '"'; x := java.sql.Connection` | Befund (das Zeichen-Literal endet am zweiten `'`) |
| Go: `import "java.sql.Connection/x"` | kein Befund (ein Import-Pfad ist in Go eine Zeichenkette, Konsequenzen) |
| Go: `` r := `zeile` `` über zwei Zeilen, danach `x := java.sql.Connection` | Befund an der Code-Zeile, mit ihrer richtigen Nummer |
| Kotlin- oder Go-Datei mit offener Zeichenkette, Treffer davor | Befund und Hinweis `Datei für Zeichenketten nicht lesbar` |
| Java: `String s = "java.sql.Connection";` | Befund und Hinweis `Zeichenketten in java nicht erkannt` |
| derselbe Kotlin-Treffer in einer Zeichenkette ohne `strings` | Befund (wie heute) |
| Java, zwei `ignore`-Einträge treffen dieselbe Zeile | zwei Befunde, **eine** Hinweiszeile, `<n>` = 1 |

**Umschreibung von Randfällen** (Kotlin; was nach dem Ausblenden als Code stehen bleibt — unabhängig
vom Muster, darum ohne Befund-Spalte):

| Zeichenkette | bleibt als Code |
|---|---|
| `"$1"`, `"$"`, `"$ "`, `"$."` | nichts (`$` vor keinem Bezeichner ist Text) |
| `"$_"`, `"$ä"` | `_` bzw. `ä` |
| `$$"$$$x"` | `x` (die letzten zwei `$` sind die Vorlage, das erste `$` Text) |
| `` "$`a b`" `` | `` `a b` `` (Backtick-Vorlage) |
| `` "a `b` c" `` | nichts (Backtick im Text) |
| `""""x"""` | nichts (Rohstring, dessen Inhalt mit `"` beginnt) |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | der Konsument schwächt sein Muster, um Meldungstexte zuzulassen |
| B — den Kommentar-Entferner aus ADR-0034 zum Ausblenden nutzen, alle Sprachen | eine Stelle für alle Sprachen | er kennt Rohstrings, Vorlagen, Textblöcke und Lifetimes nicht; jede Fehlerkennung verschluckt Code — die Fehlerrichtung, die still grün macht |
| C — eine Bibliothek für alle Sprachen (Chroma; tree-sitter) | wirkt überall | Chroma rät und sagt nie „nicht zerlegbar", große neue Abhängigkeit; tree-sitter braucht cgo |
| D — Vorlagen-Zeichenketten ganz stehen lassen | einfacher | in d-migrate 860 Dateien mit Vorlagen; gerade Fehlermeldungen tragen Vorlagen, der Schalter wäre dort wirkungslos |
| **E — Kotlin über den Lexer von `shapes`, Go über `go/scanner`, andere Sprachen offen ausgewiesen (gewählt)** | zwei erprobte, fail-closed Zerleger, keine neue Abhängigkeit; der Hinweis sagt, wo der Schalter nicht wirkt | in sechs Sprachen wirkt der Schalter nicht (Konsequenzen) |

## Konsequenzen

- In Java, Rust, C++, Python, C# und TypeScript wirkt `strings: ignore` nicht; jeder Treffer, der ein
  Befund wird, steht zusätzlich im Hinweis. Ein Repo mit vielen solchen Treffern sieht dort viele
  Zeilen — der Preis dafür, dass der Schalter nichts still lässt.
- **Aufgegeben: Namen, die Code als Zeichenkette benutzt.** Mit `ignore` fällt ein voll qualifizierter
  Name aus dem Monopol, den Code über eine Zeichenkette nutzt (`Class.forName("java.sql.Driver")`,
  Reflection, `ServiceLoader`-Namen). Gemessen kommt das im Produktivcode von d-migrate und open-iam
  nicht vor; wer es fürchtet, lässt den Schalter für diesen Eintrag weg.
- **Go-Importe sind Zeichenketten.** Ein Eintrag mit `strings: ignore` trifft in Go keinen Import-Pfad
  mehr. Gemessen bei ci-runners: das Muster `github[.]com/aws/` trifft 21 Zeilen, alle
  Import-Zeichenketten — mit dem Schalter wären es 0. Ein Muster, das Importe treffen soll, bekommt den
  Schalter nicht (oder gehört nach `tech`); das Handbuch sagt es. In Kotlin sind Importe keine
  Zeichenketten.
- Ein Muster, das Anführungszeichen enthält (`"jdbc:`), trifft mit `ignore` in einer Zeichenkette nichts
  mehr — gewollt: der ganze Literal-Text samt Begrenzern ist ausgenommen.
- Eine einfache Vorlage `$name` bleibt Code; ein Muster, das nur einen Bezeichner trifft, kann darin
  weiter melden.
- Der Lexer von `shapes` hat damit **vier** Nutzer: `shapes`, `build_edges`, das Kotlin-Textmodell und
  diesen Schalter; eine Änderung an ihm trifft alle vier. Er braucht dafür Positionen je Zeichenkette
  und die Grenzen der Vorlagen, die er heute nur überliest, und die einfache Vorlage `$name`, die er
  heute gar nicht unterscheidet.
- Das Benutzerhandbuch nennt Zeichenketten heute in allen Sprachen als Grenze; die Umsetzung zieht es
  nach.

## Fitness Function (falls maschinell prüfbar)

`make test` — die Beispieltabelle als Testtabelle, je Bedingung eine Mutation, die einen Fall rot
macht (Katalog in der Closure-Notiz des umsetzenden Slice); ohne `strings` byte-gleich.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht `strings: ignore` in einer weiteren Sprache — dann ein Zerleger für genau
  diese Sprache, mit Gegenprobe gegen ihre Literal-Regeln und zwei Konsumenten.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Proposed | slice-234 |
| 2026-12-02 | Nach dem Review geschärft (vier Nutzer des Lexers, Zeichenketten in Vorlagen, erzeugende Stelle des Hinweises, reale Tabellenzeilen, Namen als Zeichenkette); Go aufgenommen (Maintainer-Wort) | Review-Report `2026-12-02-slice-234-constructs-strings-ignore-anforderung` |
| 2026-12-02 | Nach dem Delta-Review geschärft (Go-Importe als Konsequenz, unterscheidende Tabellenzeilen, Randfälle der Umschreibung, Kopfzeile zählt Zeilen, Backtick-Abgrenzung, Zahlen der Scan-Menge); Datei umbenannt | Review-Report `2026-12-02-slice-234-constructs-strings-ignore-anforderung-delta` |
| 2026-12-02 | Accepted — mit dem Commit, der den Review schließt | slice-234 (Closure) |
