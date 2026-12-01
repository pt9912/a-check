# ADR-0049 — Listen je Schicht: `forbidden_constructs` an jeder Rolle, `allowed_imports` für fremde Ziele (löst Punkt 2 von ADR-0033 ab)

- **Status:** Proposed
- **Datum:** 2026-12-01
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung; „als Option anbieten“)
- **Supersedes:** [ADR-0033](0033-forbidden-constructs-fail-closed.md) — nur Punkt 2 (Rolle nicht `port` ⇒ Exit 2) und der Satz „Die Auswertung wird *nicht* ausgeweitet"; Punkte 1, 3 und 4 gelten weiter
- **Bezug:** [AC-FA-RULE-014](../../../spec/lastenheft.md#ac-fa-rule-014),
  [AC-FA-RULE-004](../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity),
  [AC-FA-RULE-011](../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
  [AC-FA-EXTRACT-002](../../../spec/lastenheft.md#ac-fa-extract-002)
- **Schärft:** [SPEC-CONF-001](../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)
  (`forbidden_constructs`, `allowed_imports`), [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung)
  (Regeln `forbidden-construct`, `import-unlisted`).

## Kontext

GitHub-Issue #16 fragt zwei Listen je Schicht an: eine Blacklist an jeder Rolle (heute bricht
`forbidden_constructs` außerhalb von `port` mit Exit 2 ab, [ADR-0033](0033-forbidden-constructs-fail-closed.md)
Punkt 2) und eine Allowlist der Importe. ADR-0033 nannte die Ausweitung eine Lastenheft-Frage; das
Lastenheft beantwortet sie jetzt mit [AC-FA-RULE-014](../../../spec/lastenheft.md#ac-fa-rule-014).
Der Maintainer hat entschieden, beides als Option anzubieten.

Gelesen gegen den Code: `forbidden_constructs` wird in der Extraktion je Datei als Teilstring auf der
vorbereiteten Quelle gesucht (`constructsFromSource`, nur für die Schicht der Datei) und im Kern nur an
`port` ausgewertet (`Evaluate`: `if roleOf(f.Layer, m) == "port"` → `port-impurity`, Meldung
`verbotenes Konstrukt: <muster>`). Der Konfigurations-Adapter prüft die Rolle in `validateForbidden`
und nennt in der Meldung `constructs` als Gegenstück. Import-Ziele bestimmt `importTarget`; ein Ziel
ohne Schicht ist für a-check repo-extern. `tech`-Muster sind Teilstrings oder unverankerte RE2.

**Gemessen** (2026-12-01): die fremden Import-Präfixe der Kern-Schichten zweier Konsumenten sind
kurz — d-migrate `hexagon/core` (Kotlin) sechs (`java.util`, `java.time`, `java.math`, `java.io`,
`kotlin.random`, `java.security`), a-checks eigener Kern (Go) eine Handvoll Standardpakete
(`strings`, `path`, `sort`, `strconv`, `fmt`, `regexp`). Eine Allowlist ist für den Anwendungsfall also
in wenigen Zeilen haltbar.

## Entscheidung

1. **`forbidden_constructs` an jeder Rolle.** Die Rollen-Prüfung entfällt; die übrigen fail-closed-
   Fälle bleiben (unbekannte Schicht, leeres Muster, leere Liste). An einer Schicht mit effektiver
   Rolle `port` heißt der Befund weiter `port-impurity` — ein bestehender Konsument sieht dieselbe
   Zeile —, an jeder anderen `forbidden-construct`, mit derselben Meldung
   `verbotenes Konstrukt: <muster>`. Ein neuer Name statt der Rollen-Befunde (`core-impurity`,
   `app-impurity`): diese stehen für **Importe**, und eine Schicht ohne Rolle hätte keinen.
2. **`allowed_imports` nur für fremde Ziele.** Ein Block `allowed_imports: {<schicht>: [eintrag…]}`;
   geprüft wird jeder Import einer Datei der Schicht (nicht unter `composition_root`), dessen Ziel auf
   **keine** Schicht auflöst — Import-Symbole, Build-Koordinaten, später voll qualifizierte Namen.
   Kanten in eigene Schichten regelt `edges`; sie hier zu prüfen, hieße jede eigene Schicht zweimal
   zu erlauben.
3. **Segmentgenaue Präfixe.** Ein String-Eintrag trifft, wenn der Import ihm gleicht oder mit ihm
   beginnt und danach `.`, `/` oder `:` folgt; endet der Eintrag selbst auf einem dieser Zeichen,
   genügt der Präfix. Ein Teilstring wie bei `tech` wäre hier die falsche Fehlrichtung: in einer
   Allowlist ist ein zu weiter Treffer ein stilles Grün. Ein Objekt `{pattern, match: regex}` ist RE2
   und muss den **ganzen** Import treffen (umhüllt mit `^(?:…)$`, wie die Regex-Einträge von `shapes`).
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
| **D — neuer Befund außerhalb `port`, Allowlist nur für fremde Ziele, segmentgenaue Präfixe (gewählt)** | bestehende Ausgaben byte-gleich; eine Quelle je Frage; die Fehlrichtung der Allowlist ist eng | zwei neue Regelnamen |

## Konsequenzen

- **Die Fehlermeldung aus ADR-0033 Punkt 2 entfällt** — eine Konfiguration, die bisher Exit 2 war, lädt
  jetzt. Das ist der Zweck; kein bestehender grüner Lauf ändert sich.
- **Eine Allowlist sieht nur, was a-check als Import sieht.** Implizite Importe (Kotlins `kotlin.*`,
  Javas `java.lang.*`) und voll qualifizierte Namen ohne Import (bis #20) bleiben unsichtbar — benannt
  im Out-of-Scope der Anforderung.
- **Unauflösbare interne Importe zählen als fremd.** Ein Import, der wegen der Heuristik-Grenze keiner
  Schicht zugeordnet wird, kann `import-unlisted` melden; die Grenz-Diagnose nennt ihn ohnehin.

## Fitness Function (falls maschinell prüfbar)

`make test` — `forbidden_constructs` an `app`, `domain` und an einer Schicht ohne Rolle
(`forbidden-construct`) und an `port` (`port-impurity`, byte-gleich); `allowed_imports` mit
Präfix-Treffer, segmentgenauem Nicht-Treffer, Regex voll verankert, Import in eine eigene Schicht
(kein Befund), `composition_root` (kein Befund), Build-Koordinate; jeder Exit-2-Fall; je Zusage eine
Mutations-Probe auf den Befund.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht die Allowlist auch über eigene Schichten (dann ist zu entscheiden, wie sie
  neben `edges` steht).
- Ein Konsument braucht implizite Importe in der Allowlist.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-240 |
