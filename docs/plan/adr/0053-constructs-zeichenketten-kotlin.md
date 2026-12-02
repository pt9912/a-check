# ADR-0053 — `constructs` blendet Zeichenketten auf Wunsch aus, nur in Kotlin, auf dem Lexer von `shapes` (löst in ADR-0027 „String-Literale bleiben die bestehende Grenze" für `strings: ignore` ab)

- **Status:** Proposed
- **Datum:** 2026-12-02
- **Supersedes:** [ADR-0027](0027-constructs-roh-text-monopol.md) — die Aussage „String-Literale bleiben die bestehende Grenze" gilt nicht mehr für einen Eintrag mit `strings: ignore` in einer Kotlin-Datei; alles Übrige gilt weiter
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0027](0027-constructs-roh-text-monopol.md), [ADR-0034](0034-stripcomments-string-literale.md), [ADR-0041](0041-shapes-sollform-je-datei.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schlüssel `strings` am `constructs`-Eintrag), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Absatz „Konstrukt-Treffer"), [SPEC-CLI-001](../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (neuer Hinweis).

## Kontext

Ein `constructs`-Muster, das voll qualifizierte Namen einer Bibliothek außerhalb ihrer Zone verbietet,
trifft auch eine Fehlermeldung, die den Namen nennt (GitHub-Issue #23, Kotlin-Gradle-Konsument). Wer
das umgeht, schwächt das Muster. Kommentare nimmt a-check schon aus; Zeichenketten bleiben nach
[ADR-0027](0027-constructs-roh-text-monopol.md) die Grenze.

Die Erkennung, die es heute gibt, ist ein Kommentar-Entferner
([ADR-0034](0034-stripcomments-string-literale.md)): drei Begrenzer (`"`, `'`, Backtick), `\` als
Escape, `"`/`'` enden am Zeilenende. Er kennt keine Rohstrings (`"""`), keine Vorlagen (`${…}`),
keine Java-Textblöcke, kein C#-Verbatim, keine Python-Dreifach-Anführung, und ein `'` als
Rust-Lifetime öffnet bei ihm eine Zeichenkette. Für einen Kommentar-Entferner ist das die richtige
Leitplanke — im Zweifel weniger verschlucken. Zum **Ausblenden** taugt er nicht: eine falsch
erkannte Zeichenkette verschluckte Code, und ein Verstoß würde still grün.

Für Kotlin gibt es einen echten Lexer: den von `shapes` ([ADR-0041](0041-shapes-sollform-je-datei.md)),
den auch das Kotlin-Textmodell nutzt. Er kennt Rohstrings, `$`-präfixierte Zeichenketten,
`${…}`-Vorlagen mit geschachtelten Klammern und Zeichenketten, `` $`name` ``, Zeichen-Literale und
Backtick-Bezeichner, und eine offene Zeichenkette am Dateiende ist bei ihm ein Fehler statt eines
stillen Ergebnisses. **Gemessen:** Er zerlegt jede gescannte Kotlin-Datei von d-migrate (2788) und
open-iam (220) — der Hinweis „nicht lesbar" des Kotlin-Textmodells bleibt bei beiden leer. Vorlagen
sind dort häufig: in d-migrate tragen 860 Dateien ein `${` in einer Zeile mit Anführungszeichen.

## Entscheidung

1. **Schlüssel `strings` am `constructs`-Eintrag**, geschlossene Menge `{match, ignore}`, Default
   `match` (heutiges Verhalten). Ein anderer Wert ist Exit 2.
2. **`ignore` wirkt in Kotlin-Dateien.** Vor dem Abgleich dieses Eintrags wird der Text jeder
   Zeichenkette — `"…"`, `"""…"""`, `$"…"`, `$$"""…"""` — **einschließlich ihrer Anführungszeichen**
   und jedes Zeichen-Literal (`'…'`) durch Leerzeichen ersetzt; Zeilenumbrüche bleiben, die
   Zeilennummern also auch. **Code bleibt**: ein Vorlagen-Ausdruck (`${…}` bei einfachem `$`, `$${…}`
   bei `$$`, …) samt Inhalt, eine einfache Vorlage `$name` (das Bezeichner-Zeichen hinter dem `$`),
   ein Backtick-Bezeichner, Kommentare (die die Vorbereitung danach wie bisher entfernt). Danach läuft
   die heutige Vorbereitung ([ADR-0034](0034-stripcomments-string-literale.md)) und der Abgleich
   je Zeile unverändert. Zerlegt wird mit dem Lexer von `shapes`.
3. **Eine Kotlin-Datei, die sich nicht zerlegen lässt**, wird für diesen Eintrag ungekürzt abgeglichen;
   jeder Treffer, der ein Befund wird, steht im Hinweis mit der Form `Datei für Zeichenketten nicht
   lesbar`.
4. **Jede andere Sprache:** der Eintrag gleicht ungekürzt ab; jeder Treffer, der ein Befund wird,
   steht im Hinweis mit der Form `Zeichenketten in <sprache> nicht erkannt`. Der Konsument sieht
   also, wo der Schalter nicht gewirkt hat, statt es zu vermuten.
5. **Ein eigener Hinweis** auf stderr, nach dem Hinweis des Kotlin-Textmodells und vor dem
   Build-Hinweis, in der Form der übrigen Hinweise: Kopfzeile, je Fundstelle `  <pfad>:<zeile>:
   <form>`, sortiert nach (Pfad, Zeile, Form), byte-gleiche Zeilen einmal, ab zehn gekürzt mit
   Restzahl, eine Abhilfe-Zeile. Exit-Code unberührt — die Treffer sind ohnehin Befunde.
6. **Ohne `strings: ignore` byte-gleich**, auch die Treffer in Kotlin-Zeichenketten.

**Beispieltabelle** (Kotlin, Eintrag `pattern: 'java\.sql\.[A-Za-z]+'`, `match: regex`,
`strings: ignore`, Datei außerhalb der Zone) — die Umsetzung macht sie zur Testtabelle:

| Zeile | Ergebnis |
|---|---|
| `val text = "Bitte nicht java.sql.Connection verwenden"` | kein Befund |
| `// java.sql.Connection im Kommentar` | kein Befund (wie heute) |
| `val c: java.sql.Connection? = null` | Befund |
| `val m = "${java.sql.Connection::class.simpleName} fehlt"` | Befund (Vorlagen-Ausdruck ist Code) |
| `val m = "Typ $java.sql.Connection"` | kein Befund (`$java` ist die Vorlage, `.sql.Connection` Text) |
| `val q = """` / `  java.sql.Connection` / `"""` und danach `val c: java.sql.Connection` | Befund nur an der Zeile nach dem Rohstring, mit ihrer richtigen Nummer |
| `val m = $$"""${java.sql.Connection}"""` | kein Befund (bei `$$` ist `${` Text) |
| `val q = "a\" java.sql.Connection"` | kein Befund (`\"` beendet nicht) |
| `` val `java.sql.Connection` = 1 `` | Befund (Backtick-Bezeichner ist Code) |
| `val c = '"'; val d: java.sql.Connection` | Befund (Zeichen-Literal endet am zweiten `'`) |
| Datei mit offener Zeichenkette am Ende, Treffer davor | Befund und Hinweis `Datei für Zeichenketten nicht lesbar` |
| Java: `String s = "java.sql.Connection";` | Befund und Hinweis `Zeichenketten in java nicht erkannt` |
| derselbe Kotlin-Treffer in einer Zeichenkette ohne `strings` | Befund (wie heute) |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | der Konsument schwächt sein Muster, um Meldungstexte zuzulassen |
| B — den Kommentar-Entferner aus ADR-0034 zum Ausblenden nutzen, alle Sprachen | eine Stelle für alle Sprachen | er kennt Rohstrings, Vorlagen, Textblöcke und Lifetimes nicht; jede Fehlerkennung verschluckt Code — die Fehlerrichtung, die still grün macht |
| C — ein Lexer je Sprache | wirkt überall | acht Lexer mit eigener Gegenprobe; für keine Sprache außer Kotlin ist ein Bedarf belegt |
| D — Vorlagen-Zeichenketten ganz stehen lassen | einfacher, kein Unterscheiden von Text und Ausdruck | in d-migrate 860 Dateien mit Vorlagen; gerade Fehlermeldungen tragen Vorlagen, der Schalter wäre dort wirkungslos |
| **E — Kotlin über den Lexer von `shapes`, Text aus, Vorlagen-Ausdrücke bleiben, andere Sprachen offen ausgewiesen (gewählt)** | der Lexer ist erprobt und fail-closed; der Hinweis sagt, wo der Schalter nicht wirkt | in sieben Sprachen wirkt der Schalter nicht (Konsequenzen) |

## Konsequenzen

- In Java, Go, Rust, C++, Python, C# und TypeScript wirkt `strings: ignore` nicht; jeder Treffer, der
  ein Befund wird, steht zusätzlich im Hinweis. Ein Repo mit vielen Java-Treffern sieht dort viele
  Zeilen — das ist der Preis dafür, dass der Schalter nichts still lässt.
- Ein Muster, das Anführungszeichen enthält (`"jdbc:`), trifft mit `ignore` in Kotlin nichts mehr in
  einer Zeichenkette — gewollt: der ganze Literal-Text samt Begrenzern ist ausgenommen.
- Eine einfache Vorlage `$name` bleibt Code; ein Muster, das nur einen Bezeichner trifft, kann darin
  weiter melden.
- Der Lexer von `shapes` wird zum dritten Mal genutzt; eine Änderung an ihm trifft `shapes`, das
  Kotlin-Textmodell und diesen Schalter.

## Fitness Function (falls maschinell prüfbar)

`make test` — die Beispieltabelle als Testtabelle, je Bedingung eine Mutation, die einen Fall rot
macht (Katalog in der Closure-Notiz des umsetzenden Slice); ohne `strings` byte-gleich.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht `strings: ignore` in einer anderen Sprache — dann ein Lexer für genau diese
  Sprache, mit Gegenprobe gegen ihre Literal-Regeln und zwei Konsumenten.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Proposed | slice-234 |
