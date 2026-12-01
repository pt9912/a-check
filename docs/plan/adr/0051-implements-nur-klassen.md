# ADR-0051 — `implements` beurteilt nur Deklarationen der Art Klasse (löst in Punkt 6 von ADR-0050 „jede Deklaration aus Punkt 4" ab)

- **Status:** Accepted
- **Datum:** 2026-12-01
- **Supersedes:** [ADR-0050](0050-kotlin-namen-und-supertypen.md) — in Punkt 6 die Wendung „für jede Deklaration aus Punkt 4", dazu für Punkt 5 und 7 der Ort der Fundstelle `Schnittstelle mehrdeutig` (nur an beurteilten Deklarationen); alle übrigen Punkte gelten weiter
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
| A — nichts tun: Code folgt dem Wortlaut von ADR-0050 Punkt 6 | kein Aufwand | widerspricht dem Out-of-Scope des Lastenhefts, das vor der ADR rangiert; meldet Schnittstellen als „implementiert" |
| B — Lastenheft ändern, Schnittstellen melden | eine Regel für jede Vererbung; meldet wenigstens die Zwischen-Schnittstelle | eine Schnittstelle, die einen Port erweitert, ist keine Implementierung; der Konsument aus #19 fragt nach Klassen |
| **C — ADR auf das Lastenheft eingrenzen (gewählt)** | Rangfolge gewahrt; die vier Fälle in d-migrate sind keine Implementierung | eine Klasse, die eine `iface_layer`-Schnittstelle nur über eine Zwischen-Schnittstelle erreicht, bleibt ohne Befund und Hinweis (Konsequenzen) |

## Konsequenzen

- Gegenüber dem ersten Umsetzungs-Stand fallen in d-migrate vier Befunde weg; belief-agent und
  open-iam unverändert.
- **Aufgegeben: transitive Herkunft.** Supertypen werden nicht über Zwischen-Schnittstellen verfolgt.
  `interface PPort : Clock` (in einer Adapter-Schicht) und `class X : PPort` ergeben weder Befund noch
  Hinweis, auch wenn `Clock` aus `iface_layer` stammt; vorher meldete wenigstens `PPort`. Die Grenze
  steht in Spezifikation und Handbuch; eine transitive Auflösung wäre eine Erweiterung des Lastenhefts.

## Fitness Function (falls maschinell prüfbar)

`make test` — `TestImplements_ContractConditions` (Schnittstelle erweitert Schnittstelle: kein Befund;
Mehrdeutigkeit nur, wo die Regel beurteilt) und `TestImplements_AnyEntryJudges` (ein beliebiger
Eintrag macht die Datei beurteilt); beide Bedingungen sind durch eine Mutation am benannten Test
belegt (Closure-Notiz des umsetzenden Slice).

## Re-Evaluierungs-Trigger

- Ein Konsument braucht die Herkunft auch für Schnittstellen-Vererbung — dann zuerst das Lastenheft.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-01 | Proposed | slice-238 (Review M-1) |
| 2026-12-01 | Nach dem zweiten Delta-Review geschärft (Fitness über Testnamen, transitive Herkunft als Konsequenz, Supersedes nennt Punkt 5/7, Alternative nichts tun) | Review-Report `2026-12-01-slice-238-implements-regel-delta2` |
| 2026-12-01 | Accepted — mit dem Commit, der den Review schließt | slice-238 (Closure) |
