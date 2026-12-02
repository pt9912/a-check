# ADR-0054 — Die Zielschicht eines Imports ist, auf Wunsch, die Schicht der real gefundenen Datei: `target_by_file` an `resolution.<sprache>`

- **Status:** Proposed
- **Datum:** 2026-12-02
- **Supersedes:** — (ergänzt [ADR-0013](0013-layerof-laengster-praefix.md) und [ADR-0028](0028-ziel-glob-schattenwurf.md) um einen Opt-in-Weg; beide Entscheidungen gelten als Default unverändert, siehe Kontext)
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung; 2026-12-01: „als Option anbieten“)
- **Bezug:** [AC-FA-CONF-001](../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml), [AC-QA-02](../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), [ADR-0013](0013-layerof-laengster-praefix.md), [ADR-0022](0022-datei-mengen-bewusste-mehr-wurzel-aufloesung.md), [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md), [ADR-0026](0026-hexslice-vertical-slice-regeln.md), [ADR-0028](0028-ziel-glob-schattenwurf.md)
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

**Gemessen:** Von 13 lokalen Konsumenten-Konfigurationen trägt **eine** — open-iam, 10 Globs — ein `**` in der
Mitte eines Schicht-Globs. Der Konsument vermerkt die Grenze in seiner `.a-check.yml` und fängt die Kante mit einem
`constructs`-Muster (`\.adapter\.driv(ing|en)\.`) ab. Der Bedarf ist an **einem** Konsumenten belegt
(`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`); die Gegenmaßnahme steht unter Konsequenzen.

## Entscheidung

Der Kandidat wird **nicht** als String gegen die Globs gehalten — das wäre das riskante Nachrüsten des Resolvers.
Stattdessen nimmt die Zielauflösung, wo eine Datei den Kandidaten trägt, **die Schicht dieser Datei**. Der Scan
berechnet sie für jede Quelldatei ohnehin (`FileImports.Layer`, `LayerOf`: voller Glob, längster literaler Kopf, bei
Gleichstand die zuerst deklarierte Schicht). Quelle und Ziel laufen dadurch nicht auseinander — es gibt keine zweite
Zuordnung.

1. **Schlüssel `target_by_file`** an einem `resolution.<sprache>`-Eintrag: ein unzitierter Wahrheitswert `true` oder
   `false` (`false` ≡ fehlend). `true` ist nur bei `mode: fixed-root` zulässig — nur dort ist der Kandidat ein
   Dateipfad im Scan —, sonst Exit 2. Jeder andere Wert (leer, `null`, zitiert, `yes`, ein erzwungener Tag) ist
   Exit 2, wie bei `strict` ([ADR-0052](0052-abdeckung-als-befund-opt-in.md) Punkt 4).
2. **Wirkung.** Für jeden Kandidaten der Zielauflösung gilt, wenn **eine gescannte Datei ihn trägt**, deren Schicht
   als Zielschicht. „Trägt“ heißt dieselbe Evidenz wie in der datei-mengen-bewussten Auflösung
   ([ADR-0022](0022-datei-mengen-bewusste-mehr-wurzel-aufloesung.md), [ADR-0023](0023-deklarations-bewusste-mehr-wurzel-aufloesung.md)):
   eine Datei, die das Symbol als Top-Level-Deklaration trägt (Kotlin), sonst eine Datei dieses Namens ohne Endung.
   Liegt die Datei in **keiner** Schicht, ist das Ziel **extern** — auch wenn ein umschließender literaler Präfix
   gepasst hätte; der Rückzug aus [ADR-0028](0028-ziel-glob-schattenwurf.md) entfällt dort, die Datei entscheidet.
3. **Ohne tragende Datei** — ein Paket-Import (`a.b.*`, nur das Verzeichnis), ein Phantom, ein externes Symbol, eine
   von `exclude` ausgenommene Datei — bleibt die bisherige Auflösung über literale Präfixe unverändert, samt Rückzug.
4. **Mehrdeutigkeit unverändert.** Die Filterung der Kandidaten (`filterReal`) und der Exit 2 bei einem Symbol, das auf
   der stärksten Stufe in zwei Schichten real liegt, ändern sich nicht. Bei zwei Kandidaten **derselben** Schicht
   gewinnt der früheste.
5. **Ein Einstieg.** Jede Regel, die eine Zielschicht liest (`wrong-direction`, die lateralen und die Port-Regeln,
   `cycle`, `import-unlisted`, die Auflösungs-Diagnose), geht durch dieselbe Funktion und sieht dieselbe Schicht.
   Build-Kanten sind nicht betroffen: ihr Kandidat wird schon über `LayerOf` zugeordnet
   ([ADR-0046](0046-build-kanten-gradle-kotlin.md) Punkt 5).
6. **Ohne den Schlüssel ist die Ausgabe byte-gleich.** Es gibt keinen Hinweis; der Schalter erzeugt Befunde, die
   bisher fehlten, und ändert keine Meldung.

**Beispieltabelle** (Kotlin, `fixed-root` mit `package_base: dev.example`; Schichten in dieser Reihenfolge deklariert:
`app-internal: ["app/**/internal/**"]`, dann `app: ["app/**"]`, dazu `persistence`; die Kante `persistence → app-internal`
ist nicht erlaubt, `persistence → app` ist erlaubt) — die Umsetzung macht sie zur Testtabelle:

| Fall | Ziel | ohne Schalter | mit Schalter |
|---|---|---|---|
| Issue #24: `Peek.kt` in `persistence` importiert `dev.example.app.internal.Secret`, Datei `app/src/main/kotlin/dev/example/app/internal/Secret.kt` | `app-internal` | kein Befund (extern, Rückzug; gemessen) | `wrong-direction: persistence -> app-internal` |
| Import von `dev.example.app.api.Public` (Datei `app/…/api/Public.kt`) | `app` | `app` (Präfix) | `app` (Datei) — gleich |
| Import eines Typs ohne Datei im Scan (`dev.example.app.internal.Ghost`) | — | extern | extern (kein Treffer, Rückzug wie bisher) |
| Datei von `exclude` ausgenommen | — | wie ohne Datei | wie ohne Datei |
| Datei in **keiner** Schicht, aber ein literaler Präfix steht mitten im Kandidaten: Glob `internal/core/**`, Datei `svc/internal/core/Order.kt` (der Glob ist an der Scan-Wurzel verankert, `segIndex` findet ihn überall) | `core` (gemessen) | `core` | **extern** |
| Datei trifft zwei Globs gleicher literaler Kopflänge (`app/**/internal/**` und `app/**`), `app` zuerst deklariert | `app` | `app` | `app` (Reihenfolge entscheidet, wie für die Quelle) |
| Paket-Import `dev.example.app.internal.*` (nur das Verzeichnis) | — | extern (Rückzug) | extern (kein Datei-Treffer) |
| Zwei Roots, derselbe FQN real in zwei Schichten (deklarierte Stufe) | — | Exit 2 | Exit 2 |
| Zwei Roots, derselbe FQN real in **einer** Schicht | die Schicht | die Schicht | die Schicht, früheste Kandidatin |
| Glob mit `**` am Anfang als **einziger** Treffer (`**/internal/**`), Datei `x/y/internal/Secret.kt` | die Schicht des Globs | extern (gemessen) | die Schicht |
| Glob mit `**` am Anfang **neben** `app/**`, Datei `app/…/internal/Secret.kt` | `app` | `app` (gemessen: leerer Kopf, kein Rückzug) | `app` — der längere literale Kopf gewinnt, wie für die Quelle |
| Glob mit einem einzelnen `*` in der Mitte (`app/src/*/kotlin/dev/example/app/internal/**`) | die Schicht des Globs | extern (gemessen, Rückzug) | die Schicht |
| Kotlin: Top-Level-Funktion in einer Datei anderen Namens (`Helpers.kt` deklariert `fun secret()`) | Schicht der deklarierenden Datei | wie bisher | Schicht der deklarierenden Datei |
| `target_by_file: true` bei `mode: path` oder `relative` | — | — | Exit 2 |

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun | kein Aufwand | die Grenze bleibt; open-iam fängt die Kante mit einem `constructs`-Muster, das nur Pakete der zweiten Rolle kennt |
| B — den Kandidaten als String gegen die vollen Globs halten (`globToRegexp`) | wörtlich der Wunsch aus #24 | greift in den Kern-Resolver ein, den [ADR-0026](0026-hexslice-vertical-slice-regeln.md) und [ADR-0028](0028-ziel-glob-schattenwurf.md) als riskant verwerfen; der Kandidat ist ein Pfad **ohne Endung**, der Glob kann auf der Endung enden (`*.kt`); eine zweite Zuordnung neben `LayerOf` |
| C — die Zuordnung zum Default machen | keine Konfiguration | Konsumenten mit `**` in der Mitte sehen plötzlich beurteilte Kanten; Maintainer-Entscheid 2026-12-01: Option statt Verhaltensänderung |
| D — eine zweite Zuordnung für Ziele, die Datei-Pfade mit Endungs-Varianten gegen Globs hält | trägt auch Ziele ohne Datei | zwei Wahrheiten über „welche Schicht ist diese Datei“; Quelle und Ziel liefen bei einer Glob-Änderung auseinander |
| **E — Schicht der gefundenen Datei, opt-in (gewählt)** | eine Zuordnung für Quelle und Ziel; kein Eingriff in `layerOfCand`; die datei-mengen-bewusste Evidenz ist erprobt | trägt nur Ziele, die als Datei gefunden werden; ändert mit Schalter auch Fälle ohne `**` in der Mitte (Konsequenzen) |

## Konsequenzen

- **Mit dem Schalter entscheidet für ein reales Ziel allein die Zuordnung, die auch eine Quelldatei bekäme** — nicht
  nur dort, wo ein Glob `**` in der Mitte trägt. Zwei Fälle ändern sich zusätzlich: eine reale Datei in **keiner**
  Schicht ist extern, wo bisher ein modul-präfix-toleranter Treffer (`segIndex` an beliebiger Stelle) eine Schicht
  fand; und bei mehreren passenden Schichten entscheidet die Deklarationsreihenfolge der **Quelle**, nicht der längste
  Präfix im Kandidaten. Beides steht in der Beispieltabelle und im Handbuch.
- **Die Reihenfolge der Deklaration zählt** ([ADR-0013](0013-layerof-laengster-praefix.md): bei Gleichstand die zuerst
  deklarierte): `app-internal` muss vor `app` stehen, damit die Datei dort landet — für die Quelle schon heute so.
- **Neue Befunde bei Konsumenten, die den Schalter einschalten:** Importe in eine Schicht, die nur ein `**`-Glob
  beschreibt, werden beurteilt. Das ist der Zweck; es ist auch der Grund für den Opt-in.
- **Grenzen:** nur Ziele, die als Datei im Scan liegen — keine verschachtelte Klasse, kein `object`-Member, nichts aus
  `exclude`, kein Paket-Import. Nur `mode: fixed-root`.
- **Der Vertrag ist an einem Konsumenten belegt.** Die Beispieltabelle trägt deshalb auch die Formen, die ein
  Konsument haben könnte, aber keiner der lokalen hat (`**` am Anfang, `*` statt `**`, Gleichstand zweier Globs); die
  Gegenprobe rückwärts der Welle zeigt an den zwölf übrigen Konfigurationen, dass der Schalter ohne Wirkung bleibt, und
  die Wirkung an open-iam wird gemessen und in der Closure-Notiz des umsetzenden Slice ausgewiesen.
- **Kein neuer Hinweis:** wer den Schalter einschaltet und kein Ziel in eine Schicht nur über `**` erreicht, sieht keinen
  Unterschied. Das ist ehrlich, aber still; die Messung an open-iam zeigt, ob das in der Praxis trägt.

## Fitness Function

`make test` — die Beispieltabelle als Testtabelle, je Bedingung eine Mutation, die mindestens einen Fall rot macht
(Katalog in der Closure-Notiz des umsetzenden Slice, **abgeleitet aus den Sätzen dieser Entscheidung**); ohne den
Schlüssel byte-gleich zu `v0.25.0` an allen lokalen Konfigurationen; `make arch-check` bleibt bei 0 Befunden.

## Re-Evaluierungs-Trigger

- Ein zweiter Konsument mit `**` in der Mitte eines Schicht-Globs belegt oder widerlegt den Entwurf — dann prüfen, ob
  die Beispieltabelle seine Formen trägt.
- Ein Konsument will den Schalter als Default, oder will Ziele **ohne** Datei beurteilt sehen (verschachtelte Klassen) —
  dann ein eigenes Verfahren, nicht diesen Schalter erweitern.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-02 | Proposed | slice-235 |
