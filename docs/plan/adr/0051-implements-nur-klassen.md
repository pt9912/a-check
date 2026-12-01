# ADR-0051 — `implements` beurteilt nur Deklarationen der Art Klasse (löst in Punkt 6 von ADR-0050 „jede Deklaration aus Punkt 4" ab)

- **Status:** Proposed
- **Datum:** 2026-12-01
- **Supersedes:** [ADR-0050](0050-kotlin-namen-und-supertypen.md) — nur Punkt 6, die Wendung „für jede Deklaration aus Punkt 4"; alle übrigen Punkte gelten weiter
- **Autor:** Claude im Auftrag von pt9912 (Maintainer-Wort 2026-12-01: Welle ohne Abnahme-Halt, Entscheidungen mit Begründung)
- **Bezug:** [AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015), [ADR-0050](0050-kotlin-namen-und-supertypen.md)
- **Schärft:** [SPEC-RULE-001](../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Absatz „Schnittstellen-Herkunft").

## Kontext

[ADR-0050](0050-kotlin-namen-und-supertypen.md) Punkt 6 lässt die Regel `implements` für „jede
Deklaration aus Punkt 4" gelten; Punkt 4 zählt dazu auch `interface`. Das Lastenheft
([AC-FA-RULE-015](../../../spec/lastenheft.md#ac-fa-rule-015)) liest Supertypen nur für Klassen,
`object`s und `enum`s und schließt im Out-of-Scope ausdrücklich aus: „eine Schnittstelle, die eine
andere erweitert (`interface A : B`) — gemeldet wird die Implementierung durch eine Klasse". Die erste
Umsetzung folgte dem weiteren Wortlaut der ADR; der Review fand es (Befund M-1). Gemessen an
d-migrate mit allen Schicht-Paaren: genau vier Befunde dieser Form, alle `interface … : …`.

Rang-Frage, keine Abwägung: das Lastenheft rangiert vor der ADR (Source Precedence), und eine ADR darf
das Lastenheft nicht schärfen. Die ADR ist `Accepted` und wird nicht überschrieben.

## Entscheidung

1. In Punkt 6 von [ADR-0050](0050-kotlin-namen-und-supertypen.md) gilt statt „für jede Deklaration aus
   Punkt 4": **für jede Deklaration der Art Klasse aus Punkt 4** (`class`, `object` — auch `companion`
   und anonym —, `enum class`). Eine Schnittstelle bleibt im Typ-Index (als Ziel), wird aber selbst
   nicht beurteilt.
2. Die Fundstelle der Mehrdeutigkeit entsteht nur an Deklarationen, die die Regel beurteilt — in einer
   Datei mit Schicht außerhalb `composition_root`, deren Schicht `impl_layer` eines Eintrags trifft.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Lastenheft ändern, Schnittstellen melden | eine Regel für jede Vererbung | eine Schnittstelle, die einen Port erweitert, ist keine Implementierung; der Konsument aus #19 fragt nach Klassen |
| **B — ADR auf das Lastenheft eingrenzen (gewählt)** | Rangfolge gewahrt; die vier Fälle in d-migrate sind keine Implementierung | — |

## Konsequenzen

- Gegenüber dem ersten Umsetzungs-Stand fallen in d-migrate vier Befunde weg; belief-agent und
  open-iam unverändert.

## Fitness Function (falls maschinell prüfbar)

`make test` — `TestImplements_ContractConditions` (Schnittstelle erweitert Schnittstelle: kein Befund;
Mehrdeutigkeit nur, wo die Regel beurteilt); Mutation R10 und R09.

## Re-Evaluierungs-Trigger

- Ein Konsument braucht die Herkunft auch für Schnittstellen-Vererbung — dann zuerst das Lastenheft.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-238 (Review M-1) |
