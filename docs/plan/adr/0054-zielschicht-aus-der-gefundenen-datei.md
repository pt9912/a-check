# ADR-0054 — Die Zielschicht eines Imports ist, auf Wunsch, die Schicht der real gefundenen Datei: `target_by_file` an `resolution.<sprache>`

- **Status:** Accepted
- **Datum:** 2026-12-02
- **Supersedes:** — (ergänzt [ADR-0013](0013-layerof-laengster-praefix.md) und [ADR-0028](0028-ziel-glob-schattenwurf.md) um einen Opt-in-Weg; beide Entscheidungen gelten als Default unverändert, siehe Kontext)
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung; 2026-12-01: „als Option anbieten“)
- **Bezug:** [AC-FA-CONF-001](../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0013](0013-layerof-laengster-praefix.md), [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md), [ADR-0026](0026-hexslice-vertical-slice-regeln.md), [ADR-0028](0028-ziel-glob-schattenwurf.md)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schlüssel `target_by_file`), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Zielschicht).

## Kontext

Eine Schicht, die als Paket innerhalb eines Moduls in wechselnder Tiefe liegt, braucht einen Glob mit `**` in
der Mitte (`app/**/internal/**`). Als **Quelle** einer Kante funktioniert er: `LayerOf` hält den Dateipfad
gegen den vollen Glob. Als **Ziel** eines Imports nicht: `targetLayer` sucht den literalen Präfix eines Globs als
Segment-Folge im aufgelösten Kandidaten (`segIndex`) und kann einen Glob mit Wildcard in der Mitte nie treffen
(GitHub-Issue #24). Beides ist bekannt und benannt:

- [ADR-0013](0013-layerof-laengster-praefix.md) nennt es in den Konsequenzen als **verbleibende Asymmetrie** — eine
  Feststellung, keine Entscheidung.
- [ADR-0028](0028-ziel-glob-schattenwurf.md) entscheidet nur, dass ein solcher Kandidat **nicht** auf die umschließende
  Schicht zurückfällt (er gilt als extern), und lässt das **Nachrüsten ausdrücklich offen**: es greife in den
  Kern-Resolver ein, dessen Modul-Präfix-Toleranz [ADR-0026](0026-hexslice-vertical-slice-regeln.md) bereits als
  riskant verworfen hat, und brauche „ein eigenes Verfahren mit eigener Regressions-Absicherung“.

Beide Dokumente enthalten damit keine Aussage, die ein Opt-in überschriebe; deshalb steht oben kein `Supersedes`.

**Gemessen:** Von den 12 lokalen Konsumenten-Konfigurationen (Stand 2026-12-02) trägt
**eine** — open-iam, 10 Globs — ein `**` in der Mitte eines Schicht-Globs, und nur 3 nutzen `mode: fixed-root`, also den
einzigen Modus, in dem der Schalter einschaltbar ist. open-iam vermerkt die Grenze in seiner `.a-check.yml` und fängt
die Kante mit einem `constructs`-Muster (`\.adapter\.driv(ing|en)\.`) ab. Der Bedarf ist an **einem** Konsumenten
belegt (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`); die Gegenmaßnahme steht unter Konsequenzen.

**Ein Bestandswiderspruch, den diese Entscheidung nicht schließt:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) und
[ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md) führen eine gleichnamige Kotlin-Datei, die das Symbol
**nicht** deklariert, nur als Paketverzeichnis-Evidenz (fail-open, extern); `strength` führt sie als Datei-Evidenz
(Stufe 2, fail-closed: Exit 2 bei Zwiespalt). Dieser Vertrag hält sich an den **Code** — Punkt 2 nennt ihn —, weil der
Code das heute geltende Verhalten ist; welche der beiden Seiten gilt, ist eine eigene Entscheidung und steht im
Register (`BEO-SPEC/bestandsvertrag-weicht-vom-code-ab`).

## Entscheidung

Der Kandidat wird **nicht** als String gegen die Globs gehalten — das wäre das riskante Nachrüsten des Resolvers.
Stattdessen nimmt die Zielauflösung, wo eine Datei den Kandidaten trägt, **die Schicht dieser Datei**. Der Scan
berechnet sie für jede Quelldatei ohnehin (`FileImports.Layer`, `LayerOf`: voller Glob, längster literaler Kopf, bei
Gleichstand die zuerst deklarierte Schicht). Quelle und Ziel laufen dadurch nicht auseinander — es gibt keine zweite
Zuordnung.

1. **Schlüssel `target_by_file`** an einem `resolution.<sprache>`-Eintrag: ein unzitierter Wahrheitswert `true` oder
   `false` (auch `True`, `TRUE`; `false` ≡ fehlend). `true` ist nur bei `mode: fixed-root` zulässig — nur dort ist der
   Kandidat ein Dateipfad im Scan; ein fehlender `mode` ist `path` und damit Exit 2. `roots` sind nicht nötig (`fixed-root`
   mit nur `package_base` genügt). Jeder andere Wert — leer, `null`, zitiert, `yes`, ein Alias, ein erzwungener Tag, eine
   Liste — ist Exit 2, wie bei `strict` ([ADR-0052](0052-abdeckung-als-befund-opt-in.md) Punkt 4).
2. **Träger eines Kandidaten.** Zu einem Kandidaten gehören die **Träger-Dateien** der stärksten Stufe, die `strength`
   findet: auf **Stufe 3** alle gescannten Dateien seines Verzeichnisses, die das Symbol als Top-Level-Deklaration tragen
   (deklarations-bewusstes Backend, Kotlin); sonst auf **Stufe 2** alle gescannten Dateien, deren Pfad ohne Endung der
   Kandidat ist (`Foo.kt`, `Foo.java`; auch eine gleichnamige Datei, die das Symbol nicht deklariert — der Code, siehe
   Kontext). Auf Stufe 1 (nur das Verzeichnis) und ohne Treffer gibt es **keinen** Träger.
3. **Wirkung.** Die **Träger-Schichten** sind die Schichten der Träger-Dateien (`FileImports.Layer`; `""` ist „in keiner
   Schicht“). Genau **eine** Schicht ⇒ sie ist die Zielschicht des Kandidaten; ist sie `""`, ist das Ziel **extern** — der
   Treffer eines literalen Präfixes mitten im Kandidaten und der Rückzug aus
   [ADR-0028](0028-ziel-glob-schattenwurf.md) entfallen. **Mehrere verschiedene** Träger-Schichten (Überladungen in zwei
   Dateien, `Foo.kt` neben `Foo.java`, auch eine Schicht neben `""`) ⇒ **nicht entscheidbar**: der Kandidat wird wie ohne
   Schalter über literale Präfixe aufgelöst; die Träger-Menge erzeugt keinen Exit 2 und keinen Hinweis. **Ohne Träger** —
   ein Paket-Import (`a.b.*`), ein Phantom, ein externes Symbol, eine von `exclude` ausgenommene Datei — bleibt die
   Auflösung über literale Präfixe unverändert, samt Rückzug.
4. **Mehrdeutigkeit zwischen Kandidaten.** `filterReal` und die Regel in `targetLayer` (Exit 2, wenn zwei Kandidaten auf
   der stärksten Stufe in verschiedene Schichten fallen; fail-open auf der schwachen Stufe) bleiben — aber ihre
   **Eingabe** ändert sich: die Schicht je Kandidat kommt aus der Datei. Das kann einen Scan mit **Exit 2** beenden, der
   bisher grün war (derselbe Symbolname real in zwei Schichten, etwa `expect`/`actual` über zwei Module verschiedener
   Schichten, wo der Rückzug die eine Seite verbarg), und es kann einen Exit 2 **entfallen** lassen. Das ist die
   bestehende Regel — ein Symbol liegt real in höchstens einer Schicht —, angewandt auf die wirklichen Schichten.
   Kandidaten **derselben** Schicht: ein von einer Datei getragener Kandidat wird einem über Präfix aufgelösten
   vorgezogen, unter gleichen der früheste.
5. **Ein Einstieg für die Zielschicht.** Jede Regel, die eine Zielschicht liest (`wrong-direction`, `lateral-adapter`,
   `lateral-slice`, `port-locality`, `port-direction-mismatch`, `cycle`, `import-unlisted`, die Auflösungs-Diagnose), geht
   dafür durch `targetLayer`. **Nicht** geändert: der Kandidatenpfad, den die lateralen Regeln und `port-locality`
   zusätzlich über wörtliche Präfixe lesen; die Grenz-Diagnose (`layerOfCand`, nur Konfiguration); `implements`, das die
   Schicht der deklarierenden Datei ohnehin liest; Build-Kanten ([ADR-0046](0046-build-kanten-gradle-kotlin.md) Punkt 5).
6. **Ohne den Schlüssel ist die Auflösung unverändert.** Es gibt keinen Hinweis; der Schalter erzeugt Befunde, die
   bisher fehlten, und ändert keine Meldung.

**Beispieltabelle.** Kotlin, `fixed-root`, `package_base: dev.example`, wenn nichts anderes steht; Schichten in der
genannten Reihenfolge deklariert. Die Spalte *ohne Schalter* ist am Image **gemessen**, die Spalte *mit Schalter* ist
der Vertrag — die Umsetzung macht die Tabelle zur Testtabelle und bestätigt sie.

| # | Fall | ohne Schalter | mit Schalter |
|---|---|---|---|
| 1 | **Issue #24.** `app-internal: ["app/**/internal/**"]` vor `app: ["app/**"]`; `Peek.kt` in `persistence` importiert `dev.example.app.internal.Secret` (Datei `app/src/main/kotlin/dev/example/app/internal/Secret.kt`), die Kante `persistence → app-internal` ist nicht erlaubt | extern (Rückzug): kein Befund | `wrong-direction: persistence -> app-internal` |
| 2 | Import von `dev.example.app.api.Public` (Datei in `app`) | `app` | `app` |
| 3 | Phantom: `dev.example.app.api.Ghost`, keine Datei im Scan | `app` (Präfix) | `app` — kein Träger, wie ohne Schalter |
| 4 | Die Datei liegt unter einem Pfad, den `exclude` ausnimmt | wie Phantom | wie Phantom |
| 5 | Paket-Import `dev.example.app.internal.*` (nur das Verzeichnis) | extern (Rückzug) | extern — kein Träger |
| 6 | Glob `internal/core/**`, Datei `svc/internal/core/Order.kt` (der Glob ist an der Scan-Wurzel verankert, `segIndex` findet ihn mitten im Kandidaten; die Datei liegt in **keiner** Schicht) | `core` | **extern** |
| 7 | `**` am Anfang als **einziger** Treffer (`**/internal/**`), Datei `x/y/internal/Secret.kt` | extern | die Schicht des Globs |
| 8 | `**` am Anfang **neben** `app/**`, Datei `app/…/internal/Secret.kt` | `app` (leerer Kopf, kein Rückzug) | `app` — der längere literale Kopf gewinnt, wie für die Quelle |
| 9 | Ein einzelnes `*` in der Mitte (`app/src/*/kotlin/dev/example/app/internal/**`) | extern (Rückzug) | die Schicht des Globs |
| 10 | Zwei `**` (`app/**/internal/**/impl/**`), Datei unter `app/…/internal/x/impl/` | extern | die Schicht des Globs |
| 11 | Zwei Globs gleicher literaler Kopflänge (`app/**/internal/**` und `app/**`), `app` zuerst deklariert | extern (der Rückzug zieht die Zuordnung zurück: Kopf und Rest des Globs stehen im Kandidaten) | `app` — bei Gleichstand die Reihenfolge, wie für die Quelle |
| 12 | Java, Glob `app/**/internal/**`, `Secret.java` (Stufe 2, Datei ohne Endung) | extern (Hinweis „0 von 1 Import-Symbolen lösen auf“) | die Schicht des Globs |
| 13 | Kotlin: `Helpers.kt` deklariert `fun secret()`, Import `….secret` | Präfix-Auflösung | Schicht von `Helpers.kt` (Stufe 3) |
| 14 | Kotlin: `Foo.kt` ohne Deklaration `Foo`, Import `….Foo` | Präfix-Auflösung | Schicht von `Foo.kt` (Stufe 2, wie `strength`) |
| 15 | `Foo.kt` in `app` neben `Foo.java` in `app-internal`, derselbe Kandidat | Präfix-Auflösung | **nicht entscheidbar**: Präfix-Auflösung, wie ohne Schalter |
| 16 | `fun secret()` als Überladung in zwei Dateien desselben Verzeichnisses, beide in `app-internal` | Präfix-Auflösung | `app-internal` |
| 17 | dieselbe Überladung, die Dateien in `app` und `app-internal` | Präfix-Auflösung | **nicht entscheidbar**: Präfix-Auflösung |
| 18 | Zwei Roots, derselbe FQN real in **einer** Schicht | die Schicht | die Schicht, früheste Kandidatin |
| 19 | Zwei Roots, derselbe FQN real in **zwei** Schichten (`expect` unter `common/` in `com`, `actual` unter `jvm/…/internal/` in `ain` — `ain: jvm/**/internal/**` vor `jvm: jvm/**`) | **Exit 0**, kein Befund (der Rückzug verbirgt eine Seite) | **Exit 2** — die bestehende Mehrdeutigkeits-Regel auf den wirklichen Schichten |
| 20 | `persistence` mit `allowed_imports: ["kotlin."]` und `cycles: fail`; `Peek.kt` importiert `app.internal.Secret`, `Secret.kt` importiert `persistence.Peek`, beide Kanten erlaubt | `import-unlisted` an `Peek.kt` (Ziel fremd), **kein** `cycle` | **kein** `import-unlisted` (das Ziel hat eine Schicht), `cycle: app-internal -> persistence -> app-internal` |
| 21 | `target_by_file: true` bei `mode: path`, `mode: relative` oder ohne `mode` | — | Exit 2 |
| 22 | `target_by_file: true` bei `fixed-root` nur mit `package_base`, ohne `roots` | — | gültig |
| 23 | `target_by_file: "true"`, `yes`, `~`, leer, ein Alias | — | Exit 2 |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | die Grenze bleibt; open-iam fängt die Kante mit einem `constructs`-Muster, das nur Pakete der zweiten Rolle kennt |
| B — den Kandidaten als String gegen die vollen Globs halten (`globToRegexp`) | wörtlich der Wunsch aus #24 | greift in den Kern-Resolver ein, den [ADR-0026](0026-hexslice-vertical-slice-regeln.md) und [ADR-0028](0028-ziel-glob-schattenwurf.md) als riskant verwerfen; der Kandidat ist ein Pfad **ohne Endung**, der Glob kann auf der Endung enden (`*.kt`); eine zweite Zuordnung neben `LayerOf` |
| C — die Zuordnung zum Default machen | keine Konfiguration | Konsumenten mit `**` in der Mitte sehen plötzlich beurteilte Kanten; Maintainer-Entscheid 2026-12-01: Option statt Verhaltensänderung |
| D — eine zweite Zuordnung für Ziele, die Datei-Pfade mit Endungs-Varianten gegen Globs hält | trägt auch Ziele ohne Datei | zwei Wahrheiten über „welche Schicht ist diese Datei“; Quelle und Ziel liefen bei einer Glob-Änderung auseinander |
| **E — Schicht der gefundenen Datei, opt-in (gewählt)** | eine Zuordnung für Quelle und Ziel; kein Eingriff in `layerOfCand`; die datei-mengen-bewusste Evidenz ist erprobt | trägt nur Ziele, die als Datei gefunden werden; ändert mit Schalter auch Fälle ohne `**` in der Mitte (Konsequenzen) |

## Konsequenzen

- **Mit dem Schalter entscheidet für ein von einer Datei getragenes Ziel allein die Zuordnung, die auch eine Quelldatei
  bekäme** — nicht nur dort, wo ein Glob `**` in der Mitte trägt. Drei Fälle ändern sich zusätzlich, auch ohne `**` in der
  Mitte: eine reale Datei in **keiner** Schicht ist extern, wo bisher ein Treffer irgendwo im Pfad eine Schicht fand
  (Zeile 6); bei mehreren passenden Schichten gewinnt der längere **literale Kopf des Globs** — wie für die Quelle —, und die
  Deklarationsreihenfolge entscheidet erst bei Gleichstand (Zeile 11: ohne Schalter zieht der Rückzug die Zuordnung zurück,
  das Ziel ist extern), nicht der längste Präfix, der irgendwo im Kandidaten steht; und ein Scan kann mit **Exit 2** enden, der bisher grün war (Zeile 19), oder einen Exit 2 verlieren.
- **Die Modul-Präfix-Toleranz entfällt** für Ziele, die als Datei gefunden werden: ein Glob `internal/core/**` trifft
  `svc/internal/core/…` als Ziel nicht mehr, so wenig wie als Quelle. Das ist der Preis dafür, dass es keine zweite Zuordnung
  gibt; wer die Toleranz braucht, schaltet den Schalter nicht ein.
- **Die Reihenfolge der Deklaration zählt bei Gleichstand** ([ADR-0013](0013-layerof-laengster-praefix.md)):
  `app-internal` muss vor `app` stehen, wenn beide Globs denselben literalen Kopf haben.
- **Neue Befunde bei Konsumenten, die den Schalter einschalten:** Importe in eine Schicht, die nur ein `**`-Glob
  beschreibt, werden beurteilt. Das ist der Zweck; es ist auch der Grund für den Opt-in.
- **Grenzen:** nur Ziele, die als Datei im Scan liegen — keine verschachtelte Klasse, kein `object`-Member, nichts aus
  `exclude`, kein Paket-Import. Nur `mode: fixed-root`; ein Go-Konsument im `path`-Modus (ci-runners) liegt außerhalb der
  Reichweite.
- **Der Vertrag ist an einem Konsumenten belegt.** Die Beispieltabelle trägt deshalb auch die Formen, die ein Konsument
  haben könnte, aber keiner der lokalen hat (Zeilen 7–12). „Ohne Wirkung an den übrigen Konfigurationen“ wäre ohne den
  Schlüssel eine Tautologie; die ehrliche Messung ist die **mit** dem Schalter: ein Overlay `target_by_file: true` an
  allen Konfigurationen mit `fixed-root` (3 von 12), die Differenz der Ausgabe ausgewiesen — auch dort, wo sie null ist.
- **Kein neuer Hinweis:** wer den Schalter einschaltet und kein Ziel in eine Schicht nur über `**` erreicht, sieht keinen
  Unterschied. Das ist ehrlich, aber still; die Messung zeigt, ob das in der Praxis trägt.

## Fitness Function

`make test` — die Beispieltabelle als Testtabelle, je Bedingung eine Mutation, die mindestens einen Fall rot macht
(Katalog in der Closure-Notiz des umsetzenden Slice, **abgeleitet aus den Sätzen dieser Entscheidung**); ohne den
Schlüssel unverändert an allen lokalen Konfigurationen (der geänderte Wortlaut von `construct-leak` bei Regex-Einträgen
ist davon unabhängig); `make arch-check` bleibt bei 0 Befunden; die Messung mit Overlay an den
`fixed-root`-Konfigurationen in der Closure-Notiz.

## Re-Evaluierungs-Trigger

- Ein zweiter Konsument mit `**` in der Mitte eines Schicht-Globs belegt oder widerlegt den Entwurf — dann prüfen, ob
  die Beispieltabelle seine Formen trägt.
- Ein Konsument will den Schalter als Default, oder will Ziele **ohne** Datei beurteilt sehen (verschachtelte Klassen) —
  dann ein eigenes Verfahren, nicht diesen Schalter erweitern.
- Der Bestandswiderspruch aus dem Kontext wird entschieden — dann Punkt 2 an die gewählte Seite angleichen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Proposed | slice-235 |
| 2026-12-02 | Accepted (Commit, der den Review der Umsetzung schließt) | slice-235 |
| 2026-12-02 | Nach dem Review geschärft (Träger-Menge je Kandidat statt „die Datei“, nicht entscheidbar bei verschiedenen Träger-Schichten, Exit 2 als Folge der neuen Eingabe, Reihenfolge-Aussage, ein Einstieg nur für die Schicht, Eingabe-Vertrag, Bestandswiderspruch benannt, 23 statt 14 Tabellenzeilen, ADR-0022 gestrichen) | Review-Report `2026-12-02-slice-235-ziel-glob-doppelstern-mitte-anforderung` |
