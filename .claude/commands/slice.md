---
description: Slice-Workflow für a-check — der 8-Schritt-Pfad aus AGENTS.md §6, plus Abschluss
---

# Slice-Workflow

Workflow-Skelett der Durchsetzungsschicht (slice-051). Es ist der **schwächste** der drei
Bindepunkte: es *ordnet* den Ablauf, es erzwingt ihn nicht — erzwungen wird über den
PreToolUse-Guard (Tool-Call-Gate) und den Stop-Hook (Handoff-Gate). Dieses Dokument behauptet
darum nichts, was kein Sensor deckt.

Argument (optional): der Slice, um den es geht — `/slice slice-052-…` oder eine kurze Beschreibung.

## Vor der ersten Änderung

1. `harness/README.md` lesen.
2. Die **relevante kanonische Quelle** lesen — Source Precedence beachten, nicht „alles im Repo".
3. Betroffene IDs benennen: Slice-ID, `AC-*`, `ADR-*`, betroffene Module, auszuführende Gates.
   IDs werden **referenziert, nicht erfunden**; neue entstehen nur beim Spec-/ADR-Schreiben nach
   dem Schema in `harness/conventions.md`.
4. Kleinste sinnvolle Änderung planen — **Plan vor Code**.

Spec-first, falls ein Vertrag berührt ist: Lastenheft-CR → ADR → Spezifikation → Code → Tests.
Entsteht ein **CR an ein fremdes Werkzeug**, läuft er vor dem Hinausgehen durch den Skill
[`.harness/skills/cr-text-reviewer.md`](../../.harness/skills/cr-text-reviewer.md) — jeder Satz,
der eine Tatsache behauptet, braucht seinen Handgriff (`BEO-022`, 3×).
Eine ADR schärft die Spezifikation, **nie** das Lastenheft. Sie trägt `Proposed`, bis der Commit,
der den unabhängigen Review schließt, sie auf `Accepted` setzt ([`AGENTS.md`](../../AGENTS.md) §3.5).

**Legt die Anforderung eine Ausgabe fest** (Zeilenform, Kopfzeile, Reihenfolge, Deckel, Ort eines
Hinweises), wird sie aus dem Code geschrieben, der die Ausgabe heute erzeugt: die ADR nennt für jede
Form die erzeugende Stelle und was dort schon entschieden ist (Sortierung, Entdoppelung, frühe
Rückkehr, Baumfreiheit) — `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`, 3×, `seit slice-246`.
Eine **Bedingung** der Ausgabe (ein Zusatz, ein Trenner, eine Kappung) steht in der Spezifikation mit der
Größe, an der der Code sie entscheidet — **Datei** oder **Eintrag**, Zeile oder Treffer —, wörtlich aus
dieser Bedingung übernommen, nie als Kurzform aus dem Gedächtnis (`seit slice-248`).
**Wählt der Vertrag unter Elementen der Ausgabe aus** (decken, filtern, zählen), nennt die ADR jede Stelle, an der der Code
vorher **zusammenfasst** — Entdoppelung, erster Treffer je Datei, vorrangige Regel, ein Befund je Gruppe —, und je Stelle eine
Beispielzeile: Was geschieht mit dem Element, das dort hinter dem ausgewählten steht? (`seit slice-244`)
**Legt sie die Bedeutung eines bestehenden Konfigurationswerts fest** (eine Wurzel, ein Glob, ein
Muster), wird sie aus dem Code geschrieben, der den Wert heute auslegt — Normalisierung,
Schreibweisen, die dort gleich sind (`./a/` und `a`), Sonderfälle wie die einzige Wurzel —, und jede
Begründung, die über die Wirkung des Werts spricht, wird an diesem Code gemessen. Zu diesem Code
gehört der **Decoder**: was die YAML-Bibliothek vorher entscheidet — ein Null-Eintrag fällt still
heraus, ein Alias, ein erzwungener Tag (`!!bool "true"`) —, bekommt je einen Testfall
— `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`, 2×, `seit slice-242`, Decoder `seit slice-243`.
**Beschreibt sie eine Lexik oder Grammatik einer fremden Sprache** (Zeichenketten, Vorlagen,
Aufruf-Formen, Blöcke), wird sie vor dem Commit gegen die Spezifikation der Sprache und gegen reale
Dateien **mindestens zweier** Konsumenten gegengeprobt — `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`,
3×, `seit slice-246`. Ein solcher Grammatik-Vertrag trägt eine **Beispieltabelle** (reale
Konsumenten-Zeile → erwartetes Ergebnis, dazu jeder Randfall, den ein Review meldet); **jede Reparatur
spielt die ganze Tabelle erneut durch**, nicht nur den gemeldeten Fall, und der umsetzende Slice macht
sie zur Testtabelle — `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`, `seit slice-236`. Vollständig ist die
Testtabelle erst, wenn das Entfernen **jeder Bedingung des Lesers** einen Fall rot macht (eine
Mutation je Bedingung) — `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`, `seit slice-237`. Das
gilt schon für die **Beispieltabelle** der ADR: jede Zeile ist so gewählt, dass eine falsche Lesart
ihrer Bedingung ihr Ergebnis ändert — eine reale Zeile, die das Muster gar nicht enthält, belegt
nichts (`seit slice-234`). Für eine Auswahl- oder Vorrang-Regel („der zuerst deklarierte“) widersprechen sich in der Zeile
Deklarations- und Sortierordnung, und sie prüft auch die Zahl der Befunde (`seit slice-231`).
Nennt ein Vertragssatz mehrere Stellen, an denen er gilt, bekommt **jede** Stelle ihren Fall; und in jeder Fixture haben die
geprüften Felder verschiedene Werte — im Zyklus aus zwei Schichten ist die zweite auch die letzte (`seit slice-232`).
Soll eine Fixture etwas **verändern** (ein Zyklus wächst, eine zweite Abweichung kommt hinzu), belegt der Test die Veränderung an einer
Ausgabe, die ohne sie anders wäre; sonst ist er grün, ohne den Fall zu enthalten. Gilt eine Zusage für eine Tabelle von Regeln, bekommt **jede** Regel einen Fall, in
dem sie wirkt, nicht nur die abgelehnten (`seit slice-245`).
Hält ein Test zwei Wege gegeneinander (Abkürzung gegen vollen Durchlauf), enthalten seine Eingaben die Zeichen, an denen sich die
Bausteine beider Seiten unterscheiden — `.*` trifft keinen Zeilenumbruch, `[^/]*` schon (`seit slice-252`).
Ruft der Test eine Hilfsfunktion direkt auf, bekommt jede **Aufrufstelle** im Produkt eine eigene Mutation (Argument vertauscht, Aufruf umgangen); sonst ist die
Regel belegt und ihr Anschluss nicht. Hat die Regel einen Rückfall, liefert er in der Testzeile ein **anderes** Ergebnis als die Regel (`seit slice-255`).
Ersetzt ein Slice einen Weg durch einen anderen, läuft der Vergleich alt gegen neu **ungefiltert**: Was er vorher angleicht (Zeilenenden, Leerraum), kann er nicht finden. Jede Abweichung wird erklärt, nicht weggerechnet;
dazu kommen zufällige Texte aus den Zeichen der Lexik, mit `LF` und `CRLF` (`seit slice-256`).
Streicht ein Slice einen Hinweis, weil die neue Regel „alles“ liest, bleibt ein **Auffang-Hinweis** für das, was wie der Gegenstand aussieht und doch nicht gelesen wird; die Grammatik der Sprache wird vorher Regel für Regel nachgelesen,
auch wo sie einen Umbruch erlaubt (`seit slice-257`). Liest ein Slice fremden Text neu oder anders, misst er vor dem Review die **Laufzeit**: alt gegen neu über den Bestand und je Schleife eine ungünstige Eingabe von rund 1 MB (`seit slice-257`).
Sagt ein Slice zu, dass eine Schreibweise **wie eine andere** zählt, sucht er vor dem Plan **jeden Leser** desselben Gegenstands (Importe, Namen, Supertypen, Index der Deklarationen, Auflösung mit einer und mit mehreren Wurzeln) und misst jeden;
dazu kommt ein Umform-Vergleich über den Bestand: dieselbe Datei in beiden Schreibweisen ergibt dasselbe (`seit slice-259`).
Nennt die Doku eine Grenze je Sprache oder je Form, läuft vor dem Commit je genannter Form ein kleiner Baum, einmal für die Auslösung und
einmal für die Folge; „bleibt ungeprüft“ ist eine Aussage über den Lauf, nicht über das Muster (`seit slice-253`).
Gilt ein Satz über Eingabe-Formen für **mehrere** Sprachen („die C-Syntax-Sprachen“, „kompakte Formen“), entsteht er aus einer gemessenen Tabelle
Sprache × Form: auf einer Zeile, umgebrochen, mit Alias, vor und in dem Namen. Was die Tabelle nicht für jede genannte Sprache belegt, steht im Satz je
Sprache — `BEO-USER/sprachgebundene-aussage-verallgemeinert`, 3×, `seit slice-254`.
Schreibt ein Slice ein Ausgabeformat, setzt der Test fremden Text (`&`, `<`, Anführungszeichen, Zeilenumbruch) an **jede** Stelle, an
der das Format ihn ausgibt, nicht nur an die auffälligste (`seit slice-233`). Zu den Bedingungen zählen auch die der **Ausgabe** — Kappung, Restzahl,
Zählung, Ort zwischen den Nachbar-Hinweisen (`seit slice-249`); der Reviewer prüft die Klasse fest
(`.harness/skills/reviewer.md`, MEDIUM *Bedingung ohne Mutation*). Der Katalog wird aus den
**Sätzen des Vertrags** abgeleitet — jeder Satz der AC-Boundary und der Spezifikation trägt eine
Mutation —, nicht aus dem Diff des Codes (`seit slice-248`). Die
Mutationen stehen **mit Namen und rotem Test in der Closure-Notiz**, damit der Review die Deckung
prüfen kann; eine Mutation, die nicht kompiliert, ist keine Probe — `seit slice-238`. Vor dem Spec-Commit laufen `make gates` **und** `make verify`: die AC-Form prüft
nur `verify` (`doc-structure`).

**Ein Vertrag, der an einem Konsumenten belegt ist** — nur einer führt die Form —, trägt in der Beispieltabelle
die Formen, die ein Konsument haben *könnte*, und wird **mit** dem neuen Schlüssel gemessen (Overlay an den
passenden Konfigurationen, dazu ein eingebauter Verstoß in einer Kopie): „ohne Wirkung an den übrigen
Konfigurationen“ ist ohne den Schlüssel eine Tautologie. Die Zahl der passenden Konfigurationen wird gezählt, nicht
angenommen — `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 3×, `seit welle-20`.

## Während der Arbeit

5. Engsten nützlichen Sensor laufen lassen (eine Testdatei, ein Target) — nicht gleich `gates`.

   **Baust du selbst einen Sensor über Markdown?** Dann blende Zitat-Kontexte von Anfang an aus —
   Inline-Code, Code-Blöcke, Argument-Strings. Text, der *über* ein Muster spricht, ist nicht das
   Muster. Dreimal in Folge hat ein neuer Sensor sonst im ersten Lauf sein eigenes Umfeld gemeldet
   ([`SL-004`](../../docs/plan/planning/observations/README.md)). Eine Fixture mit **zitiertem** Muster gehört in
   den Selbsttest: sie trifft das Muster beinahe und prüft es damit wirklich.
6. Repo-weiter Gate-Lauf vor dem Handoff:

   ```sh
   make gates > /tmp/gates.log 2>&1; echo "EXIT=$?"
   ```

   **Ausgabe in eine Datei umleiten, Exit-Code getrennt prüfen.** `make gates | tail` liefert den
   Exit-Code von `tail` — ein rotes Gate verschwindet dabei spurlos. Aus demselben Grund den
   Gate-Lauf **nie** mit `&&` an einen Commit ketten.

   Rot? Zurück zu **Schritt 4** (Plan verfeinern), nicht zu Schritt 1. Ein roter `arch-check` ist
   ein Plan-Defekt, kein Kontext-Defekt.

## Zum Abschluss

7. Doku/Indizes nachziehen, falls ein öffentlicher Vertrag berührt ist (Lastenheft, Spezifikation,
   Benutzerhandbuch, ADR-Index, CHANGELOG). **Eine neue Regel steht in vier Katalogen**, und kein
   Gate vergleicht sie: die Regel-Tabelle in [SPEC-RULE-001](../../spec/spezifikation.md#spec-rule-001--regel-auswertung), die Regel-Tabelle in Handbuch §3.4, der
   Glossar-Eintrag, der auf sie zeigt, und die Regel-Liste beider READMEs samt ihrer Zahl
   (`BEO-USER/readme-hinkt-der-vertragsaenderung-nach`, `seit slice-239`). **Ändert sich die Wirkung
   eines Konfigurations-Schlüssels**, genügen die Kataloge nicht: jede Erwähnung des Schlüssels wird
   gesucht (`grep -rn '<schlüssel>' docs spec internal README*`) und gegen das neue Verhalten gelesen —
   Glossar, Fehlertexte und Code-Kommentare eingeschlossen (`seit slice-241`).
8. Closure-Notiz schreiben — genau eine, ausgefüllt, mit mindestens einem von drei Inhalten.
   **Hat der Slice eine `AC-*`-Anforderung angelegt, steht ihre Kennung hier** (im Plan konnte
   sie nicht stehen — sie existierte noch nicht; `make doc-complete` prüft es).
   **Die Risiko-Ausgänge werden ab hier geprüft, nicht erst nach dem `git mv`:**
   `verify-risiko-ausgaenge` sieht `in-progress/` mit, sobald die Closure-Notiz
   ausgefüllt ist (slice-129). Vorher fiel ein Formfehler erst beim **nächsten**
   Slice auf — und zwang zu einer Inhaltsänderung nach dem `mv`, also zu einem
   Verstoß gegen Hard Rule §3.3.
   **Eine gewollte Wirkung ist kein Risiko, das übrig bliebe:** ihr Ausgang ist *entfallen*, gestrichen mit
   Begründung (Wirkung im CHANGELOG benannt, am Test belegt) — nicht *eingetreten* und nicht „im Slice
   aufgelöst“, die Dreier-Menge kennt beides nicht — `BEO-PLAN/risiko-ausgang-fuer-gewollte-wirkung`, 4×,
   `seit welle-20`.
   (Lernsignal *mit Ursache* · konkretes Folge-Slice · beobachtbare Architektur-Aussage), dann:

   ```sh
   make verify > /tmp/verify.log 2>&1; echo "EXIT=$?"
   ```

   Reihenfolge beachten: erst die DoD-Haken und die Notiz schreiben, **dann** `gates`/`verify`
   laufen lassen — sonst gilt der aufgezeichnete Nachweis für einen älteren Inhaltsstand und der
   Stop-Hook blockiert zu Recht.

9. Lifecycle: **`make slice-mv SLICE=<slice-NNN> TO=<zustand>`**. Das Target macht den `git mv`
   **und** zieht die Verweise **auf** die Datei nach — repo-weit, in beiden vorkommenden Formen.
   Beides gehört in **einen** Commit: der Rename bleibt bei 100 %, die Verweise liegen in
   *anderen* Dateien (Hard Rule §3.3).

   **Von Hand ist es dreimal schiefgegangen** ([`BEO-008`](../../docs/plan/planning/observations/BEO-PLAN/verweis-auf-wandernden-slice/observation.md)):
   `git mv` bewegt die Datei, die Verweise auf sie bleiben stehen. Gefangen hat es jedes Mal
   `doc-check` — **nach** dem Wechsel.

   **Die Gegenrichtung läuft schon in Schritt 6 mit:** Verweise *in* wandernden Dateien prüft seit
   slice-080 das Modul `links` (`links.resolve-from`), also `make doc-check` und damit
   `make gates`. Invariante: *„jeder relative Verweis löst aus **jedem** Lifecycle-Verzeichnis
   auf"*. Ist sie rot, ist die Korrektur ein **eigener** Commit **vor** dem `git mv`.
   Der kritische Fall ist die **präfixlose** Nachbardatei (`roadmap.md`), nicht der Pfad mit
   `../`; richtig ist die zustandsunabhängige Form `../in-progress/roadmap.md`. Diese Prüfung von
   Hand nachzubauen lohnt nicht — ein naives `grep` über die Links meldet auch **zitierte**
   Verweise in Backticks, was die Regel ausdrücklich ausnimmt
   ([`SL-002`](../../docs/plan/planning/observations/README.md)).

10. Berichten: welche Sensoren liefen, mit echter Ausgabe, und welche Risiken offen bleiben.
    **Keine Erfolgsmeldung ohne Gate-Ausgabe.**

    **Der Commit-Betreff nennt, was im Diff steht.** Wandert Substanz eines anderen Slice mit, ist
    das ein eigener Commit mit dessen ID — nicht ein Anhängsel an den gerade offenen. `trace-check`
    fängt das nicht: es prüft, *ob* eine ID genannt ist, nicht ob sie die Arbeit bezeichnet.
    Dreimal ist so die Substanz eines Folge-Slice in einem `docs(planning)`-Commit des Vorgängers
    gelandet ([`SL-003`](../../docs/plan/planning/observations/README.md)); die Arbeit war jedes Mal in Ordnung,
    verloren ging die Auffindbarkeit.

## Hard Rules, die nie gebrochen werden

- Kein Host-Toolchain-Aufruf (`go`, `pip`, `npm`, `cargo`, `apt`, …) — alles über `make`/Docker.
- Keine Inline-Suppression (`//nolint`); Ausnahmen zentral in `.golangci.yml` mit `Why:`.
- Eine `Accepted`-ADR wird nie überschrieben — Korrektur ist eine neue ADR mit `Supersedes`.
- Kein Gate wird ohne ADR gelockert.
- Merge und Push erst auf ausdrückliches Wort des Maintainers.
