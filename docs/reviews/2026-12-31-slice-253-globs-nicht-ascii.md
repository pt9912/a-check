# Review-Report: slice-253 — 2026-12-31

**Review-Art:** Code (gegen Plan, ADRs, Hard Rules und die geänderten Doku-Aussagen). Unabhängiger Lauf in frischem Kontext, kein Selbst-Review.

**Gegenstand:** `slice-253`, Commit `6912db06`

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form.** Dieser Report friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt
> Lifecycle-Pfad, `make <target>` statt Link auf die Sensor-Datei, eine Baseline-Stelle als Tag + Pfad in Inline-Code. Das `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen; es hält den Stand des Laufs fest.

**Eingangs-Kontext:**

- Slice-Plan `slice-253`
- [ADR-0013](../plan/adr/0013-layerof-laengster-praefix.md), [ADR-0025](../plan/adr/0025-exclude-verzeichnis-prune.md)
- [AC-FA-CONF-001](../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml),
  [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)
- `AGENTS.md` §3 (Hard Rules), besonders §3.7

**Messungen dieses Laufs.** (a) Alte und neue Fassung von `globToRegexp` im Toolchain-Image: 300 000 zufällige ASCII-Globs, derselbe Regex-Text;
300 000 Globs aus zufälligen Bytes, kein Absturz, jeder ohne `*` und `?` trifft sich selbst. Globs bis elf Bytes. (b) `TestGlobsBeyondASCII` mit
ausgegebenem Bericht des verfehlenden Globs, alle sieben Blöcke gelesen. (c) 26 kleine Bäume in allen acht Sprachen mit `a-check:dev`, die
meisten auch mit `v0.29.0`, für die strittigen Fälle mit einer ASCII-Gegenprobe. `a-check:dev` ist vor den letzten Test- und Doku-Änderungen gebaut; die Gleichheit mit dem
Commit ist nicht gemessen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | **„Die Kante in ein solches Paket bleibt dort ungeprüft“ stimmt nicht.** Der abgeschnittene Name wird weiter aufgelöst, sobald der Teil davor in einer Schicht liegt, und kann einen falschen Befund erzeugen. Gemessen in Java: Schichten `rest` (`src/firma/**`), `akten` (`src/firma/büro/**`), `app`, erlaubte Kante `app` → `akten`, `import firma.büro.Akte;` ergibt `wrong-direction: app -> rest (firma.b)`, Exit 1; derselbe Baum mit `buero` ergibt Exit 0. Liegt das Paket ganz in einer Schicht (`src/de/adapter/**`), wird die Kante sogar richtig geprüft (`Kern importiert de.adapter.b`). Kotlin und Python lösen den abgeschnittenen Namen ebenso auf. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:689` | ja — die beiden Bäume | Doku-Aussage widerspricht dem Code |
| F-2 | HIGH | **Die Aufzählung je Sprache stimmt für Go, TypeScript und C# nicht ganz.** Go: Ein Alias mit Umlaut (`import größe "m/büro/y"`, auch im Block) wird gar nicht gelesen, Exit 0; mit Alias `g` zwei Befunde. Die Einschränkung nennt das Handbuch nur für TypeScript. TypeScript: `import maß = require('../büro/c')` wird nicht gelesen; dort gibt es kein `from`. C#: `using größe = de.x;` wird nicht gelesen, obwohl das Ziel ASCII ist (`using g = de.x;` meldet). Beginnt ein Import-Name mit einem Umlaut (`import über.y`), wird er in keiner der fünf Sprachen gelesen, nicht nur bei C# und `from … import`. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:686-689`; Muster in `internal/adapter/driven/extract/extract.go:68-98` | ja — je ein Baum mit Umlaut- und ASCII-Alias | Doku-Aussage widerspricht dem Code |
| F-3 | MEDIUM | **Die Abhilfe `b*ro/**` nennt ihren Preis nicht.** Als Schicht-Glob hat sie kein wörtliches Präfix und kann kein Import-Ziel mehr sein. Gemessen (Go): Kern importiert `m/büro/y`; Schicht `büro/**` meldet `core-impurity`, Exit 1; Schicht `b*ro/**` ergibt Exit 0, ebenso im Baum mit zerlegtem `ü`. Der Hinweis „0 von 1 Import-Symbolen lösen auf“ erscheint nur, wenn aus der Schicht gar nichts auflöst. §3.4 und §3.7 desselben Handbuchs warnen vor genau solchen Globs. „Ein Glob ordnet Dateien zu“ sagt das nicht und verweist nicht dorthin. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:684`; Gegenstelle `:569-577` | ja — zwei Konfigurationen, ein Baum | Fehlende wesentliche Konsequenz |
| F-4 | MEDIUM | **Der CHANGELOG nennt die Folgen des Updates unvollständig.** `exclude: ["für/**"]` neben einem `shapes`-Glob `*/a.kts`: `v0.29.0` Exit 0, jetzt **Exit 2** („in shapes genannt und durch exclude ausgenommen“); laut Text nimmt `exclude` nur Befunde weg. `build_edges` fehlt ganz: `files: ["für/build.gradle.kts", …]` war Exit 2 und meldet jetzt `wrong-direction`. Schichten nehmen auch Befunde weg: `wrong-direction` aus `(ohne Schicht)` verschwindet. Der Plan führt in §6 nur die Folge für `exclude`-Befunde. | [AC-FA-CONF-001](../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) | `CHANGELOG.md:17-20` | ja — drei Bäume, beide Versionen | Fehlende wesentliche Konsequenz |
| F-5 | LOW | Die neue Grenze der Import-Namen steht nur im Handbuch. `SPEC-EXTRACT-001` Punkt 3 beschreibt die Muster ohne sie und lässt bei TypeScript „Bezeichner“ zu; das Muster nimmt nur ASCII, `$` und `_`. Bestand, aber mit diesem Slice weichen zwei Quellen sichtbar voneinander ab. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `spec/spezifikation.md:180-216` | ja — Text gegen Muster | Bestandsvertrag weicht vom Code ab |
| F-6 | LOW | „Fünf Muster lesen nur ASCII-Namen“ zählt Sprachen, nicht Muster: Kotlin 1, Java 1, C# 1, Python 2, Rust 2, zusammen sieben; dazu die Alias- und Namensteile in Go (2) und TypeScript (2). | Maintainability | Plan §1, zweiter Ausschluss | ja — `extract.go:68-98` | Zahl trifft ihre Menge nicht |
| F-7 | LOW | Die Historie-Zeile 1.63 nennt den Absatz *Globs*, nicht den zweiten neuen Absatz *Grenze bei Importen*. | Maintainability | `docs/user/benutzerhandbuch.md:1749` | nein | Historie-Zeile unvollständig |
| F-8 | INFO | Ungültige Bytes werden nicht unterschieden: Glob `a\xffb` trifft auch die Datei `a\xfeb`. Der Codekommentar sagt das, die Spezifikation („jedes andere Zeichen trifft sich selbst“) lässt es offen. Bei `shapes` und `build_edges` startet die Suche im wörtlichen Anfangsverzeichnis, dort zählen die echten Bytes. Nur mit `!!binary` erreichbar; keine Aktion erwartet. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `internal/hexagon/core/rules.go:1627-1630` | ja — Testzeile | Randfall im Vertrag nicht genannt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| ASCII-Globs, Absturzfreiheit | geprüft, ohne Befund — Messung (a) |
| Weitere Stellen, die Globs oder Pfade byteweise lesen | geprüft, ohne Befund. Gelesen: jede Verwendung von `globToRegexp`/`MatchGlobs`, `globPrefix`, `literalHead`, `literalTail`, `segIndex`, `scopeFor`, `adapterSeg`, `dirExcluded`, `dirCanHoldMatch`, `literalPrefixDir`. Sie schneiden nur an `/`, `*`, `?` und vergleichen sonst ganze Bytefolgen; in gültigem UTF-8 ist das zeichengenau |
| Schicht als Import-Ziel, Slices, Port-Scope mit Umlaut | gemessen, ohne Befund — `lateral-slice` und `port-locality` mit `größe`/`maß` melden richtig |
| `tech.adapter`, `constructs.adapter`, `adapter_sink`, `resolution.roots` | am Code gelesen, ohne Befund — Teilstring bzw. Pfad, keine Globs |
| `--print-graph` | gemessen, ohne Befund — Umlaute stehen unverändert im Knoten |
| `SPEC-CONF-001`, Punkt *Globs* | geprüft, ohne Befund: Zeichen, Zeilenumbruch, `/` hinter `**`, keine Normalisierung stimmen. Die sieben Blöcke sind vollständig (gegen `yamlConfig` gehalten); `ignore_configurations` hat eine eigene Syntax und ist dort genannt |
| Handbuch, Absatz *Globs* bis zur Abhilfe | geprüft, ohne Befund |
| C++, Kotlin, Java, Python, Rust laut Handbuch | gemessen: Name wird ganz (C++) bzw. bis zum Umlaut gelesen, wie beschrieben; Ausnahmen in F-1 und F-2 |
| `glob_test.go` | geprüft, ohne Befund — jede Zeile hängt an der Bedingung, die sie nennt |
| `cli_glob_test.go` | geprüft, ohne Befund — in jeder Fixture ändert nur der genannte Block den Bericht (Messung b); bei `shapes` und `build_edges` ist der Unterschied Exit 2 gegen Befunde |
| Kommentare nach §3.7 | geprüft, ohne Befund |
| [ADR-0013](../plan/adr/0013-layerof-laengster-praefix.md), [ADR-0025](../plan/adr/0025-exclude-verzeichnis-prune.md) | geprüft, ohne Befund — Längenvergleich und Beschneidung unverändert, beide nutzen dieselbe Übersetzung |
| Hard Rules §3.1–§3.6 | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Doku-Aussage widerspricht dem Code · Fehlende wesentliche Konsequenz · Bestandsvertrag weicht vom Code ab ·
Zahl trifft ihre Menge nicht · Historie-Zeile unvollständig · Randfall im Vertrag nicht genannt

## Verdikt

**Merge-blockierend:** ja — wegen F-1 bis F-4. Alle vier betreffen Handbuch und CHANGELOG. Am Code und an den Tests gibt es keinen Befund.

**Übergabe:** Findings an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure §7. Die DoD prüft der Verifier getrennt.

## Nachprüfung — Commit `6df1bdd5`

Gleicher Prüfer, gleiche Regeln. Verdikt und Summary oben gelten für den ersten Stand, dieser Abschnitt für `6df1bdd5`. Der Commit ändert nur Texte.

**Messungen:** 14 kleine Bäume mit `a-check:dev`, je Sprache mindestens einer; je Import-Zeile ist abgelesen, ob und mit welchem Symbol sie gemeldet wird.
Geprüft sind Namen mit Umlaut in der Mitte, am Anfang, als Alias und als importierter Name, dazu mehrzeilige TypeScript-Importe.

| Befund | Stand |
|---|---|
| F-1 | behoben. Das Handbuch nennt Kürzung, Zuordnung und möglichen falschen Befund |
| F-2 | behoben für die gemeldeten Fälle: Go-Alias (einzeln und im Block), `import maß = require(…)`, C#-Alias, Umlaut am Anfang. Zwei Randfälle: N-2, N-4 |
| F-3 | teilweise. Der Preis steht jetzt da, aber die genannte Folge trifft nicht immer zu: N-1 |
| F-4 | behoben. Beide Exit-2-Wechsel stehen im CHANGELOG und stimmen mit den Messungen des ersten Laufs überein |
| F-5 | behoben. `SPEC-EXTRACT-001` nennt die Grenze; der Zeichenvorrat ist für TypeScript zu eng angegeben: N-3 |
| F-6 | behoben |
| F-7 | behoben |
| F-8 | ohne Aktion, wie vorgesehen |

### Neue Befunde

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | HIGH | **„Kanten in diese Schicht bleiben ungeprüft“ stimmt nicht, wenn eine Schicht das Verzeichnis umschließt.** Dann fällt das Ziel an die umschließende Schicht. Gemessen in C++: Schichten `rest` (`src/firma/**`), `akten`, `app`, erlaubte Kante `app` → `akten`. Mit `src/firma/büro/**` Exit 0, mit `src/firma/b*ro/**` `wrong-direction: app -> rest (firma/büro/a.h)`, Exit 1. Der Rückzug aus `SPEC-RULE-001` greift nicht, weil hinter dem Platzhalter kein Verzeichnis folgt. Ohne umschließende Schicht stimmt der Satz, außer mit `target_by_file: true`: Dann ist die Schicht auch als Ziel erreichbar (Python, gemessen). | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:684-685` | ja — ein Baum, zwei Globs | Doku-Aussage widerspricht dem Code |
| N-2 | MEDIUM | **Python `from … import`: „Die ganze Zeile wird nicht gelesen“ gilt nur für einen Umlaut im Modulpfad.** `from x.e import größe` wird gelesen und gemeldet. Der Satz nennt die Bedingung nicht, und die Überschrift spricht von allen Namen der Zeile. Die Spezifikation („Python `from` … passt die Zeile dann nicht“) hat dieselbe Lücke. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:693`; `spec/spezifikation.md:183-184` | ja — eine Zeile | Doku-Aussage widerspricht dem Code |
| N-3 | MEDIUM | **Die Spezifikation schließt `$` aus, das TypeScript-Muster nicht.** „Bezeichner in diesen Mustern bestehen aus ASCII-Buchstaben, Ziffern und `_`“; `import $ from '../x/d'` und `import { $q } from '../x/e'` werden gelesen und gemeldet. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `spec/spezifikation.md:180-181`; `extract.go:96-98` | ja — zwei Zeilen | Doku-Aussage widerspricht dem Code |
| N-4 | LOW | `import static über.C;` in Java liefert das Symbol `static`, nicht keines: Das Muster nimmt das Schlüsselwort als Namen. Handbuch und Spezifikation sagen „wird nicht gelesen“ bzw. „entsteht kein Symbol“. Folgen hat das nur mit einer Schicht oder einem Muster, das auf `static` passt. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:692`; `spec/spezifikation.md:183`; `extract.go:75` | ja — eine Zeile | Doku-Aussage widerspricht dem Code |
| N-5 | LOW | „Meist bleibt die Kante ungeprüft“ ist nicht belegt. Beginnt der Umlaut erst unterhalb der Zielschicht (`src/de/adapter/**`, `import de.adapter.büro.Akte`), wird die Kante richtig geprüft; diesen Fall nennt das Handbuch nicht. | Maintainability | `docs/user/benutzerhandbuch.md:691` | nein — die Häufigkeit ist nicht gemessen | Unbelegte Häufigkeitsangabe |

### Negativbefunde der Nachprüfung

| Bereich | Ergebnis |
|---|---|
| C++, Go, Kotlin, C# | gemessen, ohne Befund — jede Zeile verhält sich wie beschrieben |
| Rust | gemessen, ohne Befund. Gelesen wird wie bisher nur das erste Segment; `use über::a` liefert nichts |
| TypeScript, mehrzeilig | gemessen, ohne Befund — bei Umlaut-Namen auf eigenen Zeilen wird die Schlusszeile `} from '…'` gelesen, für `import` und `export`; „die Zeile“ trifft das |
| CHANGELOG, Plan §1 und Kopf, beide Historien | gelesen, ohne Befund |
| Bestandssätze zu Import-Formen in Handbuch §6 und `SPEC-EXTRACT-001` | gelesen, kein weiterer Widerspruch |

### Aktualisiertes Verdikt

**Merge-blockierend:** ja — wegen N-1 bis N-3. Offen sind 1 HIGH, 2 MEDIUM, 2 LOW und 1 INFO (F-8, ohne Aktion). Alle betreffen Doku-Sätze, der Code ist unverändert.
**Neue Finding-Klasse:** Unbelegte Häufigkeitsangabe.

## Zweite Nachprüfung — Commit `ef589985`

Geprüft sind nur die geänderten Sätze, gegen die Muster und die Messungen der ersten Nachprüfung, dazu zwei neue Bäume mit `a-check:dev`.

| Befund | Stand |
|---|---|
| F-3, N-1 | behoben. Der Satz nennt `target_by_file` und die umschließende Schicht |
| N-2 | behoben in Handbuch und Spezifikation |
| N-3 | behoben |
| N-4 | behoben. Die Spezifikation nennt das Symbol `static`; „liest a-check das Ziel nicht“ im Handbuch stimmt |
| N-5 | behoben, „meist“ ist weg. Der Ersatzsatz bringt N-6 mit |

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-6 | HIGH | **„Liegt `firma` ganz in einer Schicht, stimmt das Ergebnis“ gilt nicht für die Regeln innerhalb einer Schicht.** Die Schicht stimmt dann, das Unterverzeichnis nicht. Gemessen in Java: eine `adapter`-Schicht `src/firma/**`, `src/firma/büro/A.java` importiert `firma.büro.teil.B` aus dem eigenen Adapter. Ergebnis `lateral-adapter: Adapter importiert anderen Adapter firma.b`, Exit 1; derselbe Baum mit `buero` ergibt Exit 0. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `docs/user/benutzerhandbuch.md:692` | ja — die beiden Bäume | Doku-Aussage widerspricht dem Code |

### Aktualisiertes Verdikt

**Merge-blockierend:** ja — allein wegen N-6, einem Satz im Handbuch. Die übrigen geänderten Sätze in Handbuch und Spezifikation sind ohne Befund.
Offen sind 1 HIGH (N-6) und 1 INFO (F-8, ohne Aktion).
