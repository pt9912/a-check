# ADR-0047 — `ignore_configurations` trifft die wirksame Konfiguration und kennt Platzhalter (löst den letzten Satz von Punkt 3 aus ADR-0046 ab)

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Supersedes:** [ADR-0046](0046-build-kanten-gradle-kotlin.md) — nur Punkt 3, letzter Satz; alle übrigen Punkte gelten weiter
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002),
  [ADR-0046](0046-build-kanten-gradle-kotlin.md) (Punkt 3, letzter Satz: „Eine Anweisung mit einer
  Konfiguration aus `ignore_configurations` entfällt samt ihren Fundstellen.")
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`ignore_configurations`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (Build-Kanten, Schritt 3).

## Kontext

Die Gegenprobe der Umsetzung an Kopien dreier Konsumenten-Bäume mit `build_edges` ergab:

- **d-migrate** (JVM): 58 Befunde — 28 aus der Wurzel, die übrigen **30** sind ausnahmslos
  Testabhängigkeiten (`testImplementation` 14, `testRuntimeOnly` 15, `testFixturesImplementation` 1).
  `ignore_configurations` nach [ADR-0046](0046-build-kanten-gradle-kotlin.md) nimmt sie aus, aber nur
  mit drei einzeln genannten Namen.
- **belief-agent** (Kotlin-Multiplatform): 2 Befunde aus
  `commonTest.dependencies { implementation(project(":adapters:outbound:llm-fake")) }` — eine
  Testabhängigkeit, deren Aufruf im Text `implementation` heißt. Gradle trägt sie in die
  Konfiguration `commonTestImplementation` ein. Nach dem Wortlaut von ADR-0046 vergleicht
  `ignore_configurations` mit dem Aufrufnamen; der Konsument kann sie **nicht** ausnehmen, ohne
  zugleich jede Produktionskante `implementation` auszunehmen. Der Konsument nimmt Testcode im
  Quellen-Scan per `exclude` aus — dieselbe Absicht hätte für Build-Kanten keinen Ausdruck.
- Gemessen kommt die Quellsatz-Form nur als `X.dependencies { … }` vor (23 Stellen in belief-agent);
  verbreitete andere KMP-Schreibweisen sind `X { dependencies { … } }` direkt in `sourceSets` und
  `val X by getting { … }`.

## Entscheidung

1. **Verglichen wird die wirksame Konfiguration.** Steht ein `dependencies`-Block in einem
   Kotlin-Multiplatform-**Quellsatz**, ist die Konfiguration einer Anweisung der Quellsatz-Name mit
   dem großgeschriebenen Aufrufnamen (`commonTest` + `implementation` → `commonTestImplementation`)
   — so benennt Gradle sie. Einen Quellsatz gibt es nur **innerhalb** eines `sourceSets { … }`-Blocks
   (auf jeder Tiefe darunter); `project.dependencies { … }` außerhalb davon behält den Aufrufnamen.
   Der Quellsatz ist dort, in dieser Reihenfolge: der Empfänger in
   `X.dependencies {`; sonst der Block, der den `dependencies`-Block **direkt** umschließt, wenn
   dieser Block direkt in `sourceSets { … }` steht — sein Bezeichner (`X { dependencies { … } }`) oder,
   bei `val X by getting { … }` bzw. `by creating`, der Name `X`. Außerhalb eines Quellsatzes ist die
   wirksame Konfiguration der Aufrufname.
2. **Einträge sind Muster.** Ein Eintrag in `ignore_configurations` ist ein Name oder ein Muster in der
   Syntax von Dateinamen-Globs — `*` (beliebig viele Zeichen), `?` (ein Zeichen), `[…]` (eine
   Zeichenklasse), `\` maskiert das nächste Zeichen —, verglichen mit der **ganzen** wirksamen
   Konfiguration (`test*` deckt `testImplementation`, `testRuntimeOnly`, `testFixturesApi`; `*Test*`
   deckt `commonTestImplementation`, `jvmTestApi`). Ein Muster, das sich nicht übersetzen lässt
   (`test[`), ist beim Laden Exit 2.
3. **Alles andere aus [ADR-0046](0046-build-kanten-gradle-kotlin.md) Punkt 3 gilt weiter**: die
   erkannten Formen, die Hülle, die Vorlage, und dass eine ausgenommene Anweisung **samt** ihren
   Fundstellen entfällt.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun (Aufrufname, exakte Namen) | kein Aufwand | KMP-Testabhängigkeiten sind nicht ausnehmbar; JVM braucht jeden Test-Namen einzeln — gemessen an zwei der drei Konsumenten |
| B — eigener Schlüssel `ignore_source_sets` | trennt zwei Begriffe | ein zweiter Schlüssel für eine Absicht; der Konsument müsste wissen, welcher greift; Gradle selbst kennt nur Konfigurationen |
| **C — wirksame Konfiguration plus Platzhalter (gewählt)** | der Name, den Gradle verwendet und den der Konsument aus `gradle dependencies` kennt; ein Muster `*Test*` deckt JVM und KMP | eine angenommene Gradle-Namensregel (benannt); der Quellsatz-Name wird nur in drei Schreibweisen erkannt |

## Konsequenzen

- **Ein Eintrag `implementation` trifft keine Quellsatz-Kante mehr** — er hat das unter ADR-0046
  getan. Es gibt keinen Bestand, der davon abhängt: `build_edges` ist noch nicht veröffentlicht.
- **Ein Quellsatz in einer nicht erkannten Schreibweise** (`getByName("jvmTest") { dependencies { … } }`)
  bleibt ohne Präfix; seine Anweisungen tragen den Aufrufnamen. Das ist die fail-sichere Richtung:
  die Kante wird beurteilt, nicht still ausgenommen.
- Das Handbuch zeigt `ignore_configurations: ["test*", "*Test*", kover]` als Empfehlung für einen
  Konsumenten, der Testcode wie im Quellen-Scan ausnimmt.

## Fitness Function (falls maschinell prüfbar)

`make test` — die drei Quellsatz-Schreibweisen mit `*Test*` (Testkanten fallen, Hauptkanten
bleiben), ein exakter wirksamer Name, ein Aufrufname, der keine Quellsatz-Kante trifft, ein Muster
mit `*` außerhalb von KMP, und ein ungültiges Muster als Exit 2. Gegenprobe an der Kopie von
belief-agent: mit `*Test*` keine Befunde aus `commonTest`.

## Re-Evaluierungs-Trigger

- Ein Konsument schreibt Quellsätze in einer Form, die Punkt 1 nicht erkennt, und braucht ihre
  Ausnahme.
- Gradle ändert die Namensregel der Quellsatz-Konfigurationen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed — aus der Gegenprobe von slice-247 | slice-247 |
| 2026-12-01 | Im Review geschärft, vor dem Accepted: Quellsatz nur innerhalb `sourceSets`, Muster-Syntax vollständig benannt, `Supersedes`-Feld | Review-Report `2026-12-01-slice-247-build-kanten` |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-247 (Closure) |
