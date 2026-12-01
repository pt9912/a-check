# ADR-0049 — Listen je Schicht: `forbidden_constructs` an jeder Rolle, `allowed_imports` für fremde Ziele (löst Punkt 2 von ADR-0033 ab)

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung; „als Option anbieten“)
- **Supersedes:** [ADR-0033](0033-forbidden-constructs-fail-closed.md) — nur Punkt 2 (Rolle nicht `port` ⇒ Exit 2) und der Satz „Die Auswertung wird *nicht* ausgeweitet"; Punkte 1, 3 und 4 gelten weiter
- **Bezug:** [AC-FA-RULE-014](../../../spec/lastenheft.md#ac-fa-rule-014),
  [AC-FA-RULE-004](../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity),
  [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
  [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`forbidden_constructs`, `allowed_imports`), [SPEC-EXTRACT-001](../../../spec/spezifikation.md#spec-extract-001--import-extraktion)
  (wofür die Konstrukt-Treffer gelesen werden), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Regeln `forbidden-construct`, `import-unlisted`).

## Kontext

GitHub-Issue #16 fragt zwei Listen je Schicht an: eine Blacklist an jeder Rolle (heute bricht
`forbidden_constructs` außerhalb von `port` mit Exit 2 ab, [ADR-0033](0033-forbidden-constructs-fail-closed.md)
Punkt 2) und eine Allowlist der Importe. ADR-0033 nannte die Ausweitung eine Lastenheft-Frage; das
Lastenheft beantwortet sie jetzt mit [AC-FA-RULE-014](../../../spec/lastenheft.md#ac-fa-rule-014).
Der Maintainer hat entschieden, beides als Option anzubieten.

Gelesen gegen den Code: `forbidden_constructs` wird in der Extraktion je Datei als Teilstring auf der
vorbereiteten Quelle gesucht (`constructsFromSource`, nur für die Schicht der Datei; je Muster und Datei
**ein** Treffer an der ersten Zeile — `dedupeSort` entdoppelt nach Muster) und im Kern nur an
`port` ausgewertet (`Evaluate`: `if roleOf(f.Layer, m) == "port"` → `port-impurity`, Meldung
`verbotenes Konstrukt: <muster>`). Der Konfigurations-Adapter prüft die Rolle in `validateForbidden`
und nennt in der Meldung `constructs` als Gegenstück. Import-Ziele bestimmt `importTarget`; ein Ziel
ohne Schicht ist für a-check repo-extern. `tech`-Muster sind Teilstrings oder unverankerte RE2.

**Gemessen** (2026-12-01, Import-Zeilen der Quelldateien): die fremden Importe der Kern-Schichten zweier
Konsumenten fallen unter wenige Einträge — d-migrate `hexagon/core` (Kotlin) unter sechs Präfixe
(`java.util.`, `java.time.`, `java.math.`, `java.io.`, `kotlin.random.`, `java.security.`), a-checks
eigener Kern (Go) unter eine Handvoll genauer Standardpakete (`strings`, `path`, `sort`, `strconv`,
`fmt`, `regexp`). **Je Sprache gegengeprobt** gegen die Form, in der die Extraktion das Symbol liefert:
Go und C++ liefern Pfade, in denen ein Unterpaket ein **anderes** Paket ist (`path` ≠ `path/filepath`,
`net` ≠ `net/http`) — ein Präfix-Vergleich mit `/` als Trenner erlaubte dort still zu viel; Kotlin und
Java liefern den Namen samt Klasse (`java.util.UUID`, ein Stern-Import endet als `java.util.`), hier
braucht es das Präfix; Rust liefert nur die Crate-Wurzel (`std`), ein Eintrag `std::fmt` träfe nie;
TypeScript liefert den Specifier: relativ sind `.`, `..`, `./…` und `../…`, und weil der Eintrag `.` auf
einen Trenner endet, ist er ein Präfix und erlaubt **jeden** relativen Import (nur das Barrel `.` erlaubt
`{pattern: '\.', match: regex}`); Python liefert bei `from a import b` nur `a` — ein genauer Eintrag `a`
erlaubt damit auch das Untermodul `b`, während `import a.b` meldet. Beides ist eine Eigenschaft der
Extraktion, nicht der Liste, und steht im Handbuch.

## Entscheidung

1. **`forbidden_constructs` an jeder Rolle.** Die Rollen-Prüfung entfällt; die übrigen fail-closed-
   Fälle bleiben (unbekannte Schicht, leeres Muster, leere Liste). An einer Schicht mit effektiver
   Rolle `port` heißt der Befund weiter `port-impurity` — ein bestehender Konsument sieht dieselbe
   Zeile —, an jeder anderen `forbidden-construct`, mit derselben Meldung
   `verbotenes Konstrukt: <muster>`. Ein neuer Name statt der Rollen-Befunde (`core-impurity`,
   `app-impurity`): diese stehen für **Importe**, und eine Schicht ohne Rolle hätte keinen.
2. **`allowed_imports` nur für fremde Import-Symbole der Quelldateien.** Ein Block
   `allowed_imports: {<schicht>: [eintrag…]}`; geprüft wird jedes Import-Symbol einer Quelldatei der
   Schicht (nicht unter `composition_root`, nicht von `markers.ignore_symbols` gestrichen), dessen Ziel
   auf **keine** Schicht auflöst. Kanten in eigene Schichten regelt `edges`; sie hier zu prüfen, hieße
   jede eigene Schicht zweimal zu erlauben. **Build-Koordinaten** gehören nicht dazu:
   [ADR-0046](0046-build-kanten-gradle-kotlin.md) Punkt 5 lässt sie nur über `tech` melden, und eine
   geschlossene Liste der Build-Abhängigkeiten leistet `shapes` — eine zweite Positivliste für dieselbe
   Datei wäre eine zweite Quelle. Ob voll qualifizierte Namen ohne Import einbezogen werden, entscheidet
   deren eigene Anforderung; zugesagt ist es hier nicht.
3. **Genau, oder Präfix mit Trenner.** Ein String-Eintrag trifft den Import **genau**; endet er auf
   `.`, `/` oder `:`, trifft er jeden Import, der mit ihm beginnt. So entscheidet der Eintrag sichtbar,
   ob er ein Unterpaket mit erlaubt — in Go und C++ ist `path/filepath` ein anderes Paket als `path`,
   in Kotlin ist `java.util.UUID` ein Mitglied von `java.util.` (Messung oben). Ein Teilstring wie bei
   `tech` oder ein Präfix ohne Trenner wäre die falsche Fehlrichtung: in einer Allowlist ist ein zu
   weiter Treffer ein stilles Grün. Ein Objekt `{pattern, match: regex}` (`match` Pflicht) ist RE2 und
   muss den **ganzen** Import treffen (umhüllt mit `^(?:…)$`, wie die Regex-Einträge von `shapes`).
4. **Ein Befund je nicht erlaubtem Import**, `import-unlisted`, Meldung
   `Schicht <schicht> erlaubt <symbol> nicht (allowed_imports)`. Die Regel steht außerhalb der
   Erst-Treffer-Kette: ein Import, der zugleich `tech-leak` ist, meldet beides — zwei Aussagen.
5. **Fail-closed** für `allowed_imports`: unbekannte Schicht, leere Liste, leerer Eintrag, unbekannter
   Schlüssel oder `match`-Wert, nicht kompilierbare Regex — Exit 2. Schicht-Schlüssel sortiert geprüft.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun (ADR-0033 bleibt) | kein Aufwand | die Lücke, die das Handbuch selbst benennt; `constructs` müsste alle übrigen Zonen aufzählen |
| B — Rollen-Befunde für `forbidden_constructs` (`core-impurity` an `domain` …) | kein neuer Regelname | vermischt Konstrukt- mit Import-Befunden; eine Schicht ohne Rolle hätte keinen Namen |
| C — Allowlist über **alle** Importe einer Schicht | eine Liste für alles | jede eigene Schicht muss zusätzlich zu `edges` erlaubt werden; zwei Quellen für dieselbe Kante |
| **D — neuer Befund außerhalb `port`, Allowlist nur für fremde Ziele, genaue Einträge mit Präfix nur bei Trenner am Ende (gewählt)** | bestehende Ausgaben byte-gleich; eine Quelle je Frage; die Fehlrichtung der Allowlist ist eng | zwei neue Regelnamen |

## Konsequenzen

- **Die Fehlermeldung aus ADR-0033 Punkt 2 entfällt** — eine Konfiguration, die bisher Exit 2 war, lädt
  jetzt. Das ist der Zweck; kein bestehender grüner Lauf ändert sich.
- **Eine Allowlist sieht nur, was a-check als Import sieht.** Implizite Importe (Kotlins `kotlin.*`,
  Javas `java.lang.*`) und voll qualifizierte Namen ohne Import bleiben unsichtbar — benannt im
  Out-of-Scope der Anforderung.
- **Unauflösbare interne Importe zählen als fremd.** Ein Import, der wegen der Heuristik-Grenze keiner
  Schicht zugeordnet wird (C++ `#include "util.h"` im Pfad-Modus, Rust `use crate::…`, ein FQN, dessen
  Wurzel in `roots` fehlt), meldet `import-unlisted` — sichtbar, nicht still erlaubt. Die Grenz-Diagnose
  nennt nur einen Teil dieser Fälle; die Abhilfe ist die Auflösung oder ein Eintrag.
- **`forbidden_constructs` behält seine Zählung**: ein Befund je Muster und Datei an der ersten Zeile,
  auch an Ports — die Ausgabe bestehender Konfigurationen bleibt byte-gleich. Eine Datei unter
  `composition_root` ist ausgenommen, wie heute für `port-impurity`.

## Fitness Function (falls maschinell prüfbar)

`make test` — `forbidden_constructs` an `app`, `domain` und an einer Schicht ohne Rolle
(`forbidden-construct`) und an `port` (`port-impurity`, byte-gleich); `allowed_imports` mit
genauem Treffer, genauem Nicht-Treffer eines Unterpakets (`path` gegen `path/filepath`), Präfix-Treffer
mit Trenner (`java.util.` gegen `java.util.UUID`), Regex voll verankert, Import in eine eigene Schicht
(kein Befund), `composition_root` (kein Befund), Build-Koordinate (kein Befund — sie bleibt bei `tech`); jeder Exit-2-Fall; je Zusage eine
Mutations-Probe auf den Befund.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht die Allowlist auch über eigene Schichten (dann ist zu entscheiden, wie sie
  neben `edges` steht).
- Ein Konsument braucht implizite Importe in der Allowlist.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-240 |
| 2026-12-01 | Nach zwei Reviews geschärft (Build-Koordinaten ausgenommen, genaue Einträge, Zählung wie heute, Grenzen der Extraktion benannt) | Review-Reports `2026-12-01-slice-240-listen-je-schicht-anforderung`, `…-delta` |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-240 (Closure) |
