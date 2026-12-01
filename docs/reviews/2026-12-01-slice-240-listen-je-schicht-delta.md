# Review-Report: slice-240 (Listen je Schicht) — Delta-Re-Review — 2026-12-01

**Review-Art:** Delta-Re-Review (Modul 10), unabhängiger Lauf in frischem Kontext, kein Selbst-Review
und kein `fork`. Geprüft wird **nur das Fix-Delta** gegen die Findings des ersten Reviews (slice-240,
Report vom selben Tag, Gegenstand `0e524f3`), gegen die Vertragsstellen, die es berührt, gegen die Hard
Rules und gegen den Code, auf dem slice-241 aufsetzt. Die DoD prüft der Verifier.

**Gegenstand:** Commit `eee80e3` (slice-240, AC-FA-RULE-014, ADR-0049): `spec/lastenheft.md`
(AC-FA-RULE-014, Abgrenzung von AC-FA-RULE-011, Historie 0.34.0), ADR-0049 (Proposed),
`spec/spezifikation.md` (SPEC-CONF-001 `allowed_imports`, SPEC-EXTRACT-001, SPEC-RULE-001, Historie
0.44.0), `CHANGELOG.md`. Plan: slice-240 (`in-progress/`), unverändert durch das Delta.

**Skill:** `.harness/skills/reviewer.md` @ `5b349a7` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `eee80e3` fest.

**Eingangs-Kontext:**

- Erster Review zu slice-240 (Findings H-1…H-3, M-1, M-2, L-1…L-4, I-1…I-4)
- `git show eee80e3` (vollständig), Slice-Plan slice-240 §1, Pläne slice-237 und slice-241 (nur
  `grep` auf `allowed_imports`/Allowlist)
- AC-FA-RULE-014, AC-FA-RULE-011, AC-FA-EXTRACT-001 (Symbolformen je Backend), AC-FA-EXTRACT-002,
  AC-FA-CONF-001; SPEC-CONF-001, SPEC-EXTRACT-001, SPEC-RULE-001 (Regeltabelle, Absatz
  *Build-Kanten*)
- ADR-0049 (Volltext), ADR-0046 Punkt 5, ADR-0033 (Punkte 1–4)
- Code: `extract.go` (Regexe aller acht Backends, `lineMatches`, `goImports`,
  `constructsFromSource`, `dedupeSort`, `filterIgnored`, `fileImports`), `rules.go` (`Evaluate`,
  `compositionRootFindings`, `ruleFor`, `importTarget`, `targetLayer`, `resolveImport`,
  `relativeSpecifier`), `build.go` (`buildImport`), `model.go` (`Import.Pre`/`Cand`), `config.go`
  (`validateForbidden`, `forbiddenHint`)

**Gelaufene Sensoren und Proben:**

- `make doc-structure doc-check` auf `eee80e3`, Ausgabe in eine Datei umgeleitet: Exit 0, je
  `799 Datei(en) geprüft, 0 Befund(e)`. Geltungsbereich: Form (AC-Bausteine, Kopffelder, Links,
  Anker), nicht Inhalt und nicht Widerspruchsfreiheit zwischen Vertragsstellen.
- Sprach-Gegenprobe der Treffer-Regel **durch Code-Lesen** gegen die acht Extraktions-Regexe (keine
  Probe-Dateien, Auftrag: keine weiteren Dateien ändern). Geltungsbereich: Symbolform je Backend und
  je Direktiven-Form, die die Regexe greifen; nicht die Auflösung in eine Schicht (sie entscheidet nur,
  *ob* ein Symbol die Liste erreicht).
- Zweiter Zähler für M-2: `constructsFromSource` (Zeilen außen, Muster innen) → `dedupeSort`
  (`seen[imp.Symbol]`, Symbol = Muster) gelesen; Ergebnis deckt sich mit dem neuen Wortlaut.

---

## Status der Findings des ersten Reviews

| ID | Status | Beleg |
|---|---|---|
| H-1 | **behoben** | AC-FA-RULE-014 Punkt 2 („nur Import-Symbole der Quelldateien"), Out-of-Scope (Koordinaten mit Verweis auf AC-FA-EXTRACT-002 und `shapes`), SPEC-RULE-001 Zeile `import-unlisted` („Build-Kanten zählen nicht") und ADR-0049 Punkt 2 sagen jetzt dasselbe wie AC-FA-EXTRACT-002, ADR-0046 Punkt 5 und SPEC-RULE-001 *Build-Kanten*. Das deckt auch Projektkanten auf ein Modul ohne Schicht (ADR-0046: „bleibt still"). Im Code ist die Grenze ohne Zusatzwissen ziehbar: Build-Kanten tragen `Import.Pre`. Die Begründung trägt: Der `shapes`-Dialekt `kotlin` zerlegt die Build-Datei in Anweisungen auf oberster Ebene, ein `dependencies { … }`-Block ist eine davon und lässt sich per `literal`, voll verankerter `regex` oder `mode: exact` schließen — grob (Block statt Eintrag), aber geschlossen (D-I-1 zum Lese-Rest). |
| H-2 | **teilweise** — Rest bleibt **HIGH** | ADR-0049 Punkt 2 und §Konsequenzen sowie das Out-of-Scope von AC-FA-RULE-014 sind jetzt richtig und decken sich. Offen ist die Plan-Hälfte desselben Findings: slice-240 §1 sagt weiter, slice-237 übernehme voll qualifizierte Namen für die Allowlist, und „die Anforderung hier legt das so fest" (H-2-Rest unten). |
| H-3 | **behoben** | Der falsche Satz über die Grenz-Diagnose ist ersetzt („nennt nur einen Teil dieser Fälle"); die drei Beispiele (C++-Include im Pfad-Modus, Rust `crate`, FQN-Wurzel außerhalb `roots`) stimmen mit `resolveImport`/`HeuristicLimits`. Das Lastenheft benennt die Wirkung als „Benannte Wirkung". |
| M-1 | **teilweise** | Die Treffer-Regel ist jetzt „genau, Präfix nur mit Trenner am Ende". Für Go, C++, Kotlin/Java (auch Stern-Import) und Rust ist sie richtig beschrieben. Python und C# fehlen in der Gegenprobe; der Satz über TypeScript ist falsch (D-H-1); zwei Folgen bleiben unbenannt (D-M-1). |
| M-2 | **behoben** | „ein Befund je Muster und Datei an der ersten Zeile mit Treffer" steht in AC-FA-RULE-014, SPEC-EXTRACT-001, SPEC-RULE-001 (`forbidden-construct`) und ADR-0049 §Kontext und §Konsequenzen. Das deckt sich mit `constructsFromSource` → `dedupeSort` (erster Treffer je Muster in Zeilenreihenfolge; zwei Muster auf einer Zeile ergeben zwei Befunde). |
| L-1 | **behoben** | `match` ist im Objekt Pflicht (SPEC-CONF-001, ADR-0049 Punkt 3); das fehlende `match` steht in der Lastenheft-Negative. |
| L-2 | **behoben** | (a) `markers.ignore_symbols` ist in AC-FA-RULE-014 Punkt 2 und ADR-0049 Punkt 2 benannt (`filterIgnored` läuft vor jeder Regel); (b) `composition_root` ist für `forbidden_constructs` in AC-FA-RULE-014 Punkt 1, in der Zeile `forbidden-construct` und in ADR §Konsequenzen benannt, wie in `Evaluate`. |
| L-3 | **behoben** | SPEC-EXTRACT-001 nennt beide Befunde; die Abgrenzung von AC-FA-RULE-011 nennt AC-FA-RULE-014 und beide Befunde. ADR-0049 führt SPEC-EXTRACT-001 unter `Schärft:`. |
| L-4 | **behoben** | Die Messung heißt jetzt „Import-Zeilen der Quelldateien". Weil Koordinaten nicht mehr zur Liste gehören (H-1), deckt sie ihren Gegenstand. |
| I-1 | unverändert | Frage an den Verifier |
| I-2 | unverändert | Die Doku-Kataloge und Code-Kommentare zieht slice-241 nach |
| I-3 | unverändert | Zuordnung zum Register und Zählung entscheidet die Closure |
| I-4 | unverändert | ohne Handlungsbedarf |

**Zur Frage Kotlin-Stern-Import:** `import java.util.*` liefert das Symbol `java.util.` — die Klasse
`[A-Za-z0-9_.]` des Kotlin-Regex endet vor dem `*`; Java (`import java.util.*;`) liefert dasselbe,
`import static java.lang.Math.*;` liefert `java.lang.Math.`. Der Eintrag `java.util.` trifft es, weil
ein Symbol mit sich selbst beginnt. `java.util` trifft es nicht, eine Regex `java\.util\.\*` nie. Die
Aussage in ADR-0049 §Kontext („ein Stern-Import endet als `java.util.`") stimmt.

---

## Findings (neu oder Rest)

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-2-Rest | HIGH | slice-240 §1 schließt voll qualifizierte Namen mit Klasse 1 aus („Ein Folge-Slice übernimmt es: slice-237 … die Allowlist sieht danach dieselben Kanten … — die Anforderung hier legt das so fest"). Die Anforderung legt es nach `eee80e3` ausdrücklich **nicht** fest („über sie entscheidet ihre eigene Anforderung"; ADR-0049: „zugesagt ist es hier nicht"). Der Plan von slice-237 nennt weder `allowed_imports` noch die Allowlist. Damit nimmt die Adresse die Sendung nicht an. | Skill HIGH „nachweislich falsche Tatsachenbehauptung"; `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice (Klasse 1, die Adresse muss annehmen) | `docs/plan/planning/in-progress/slice-240-import-listen-je-schicht-anforderung.md:39-41`; `spec/lastenheft.md:546-548`; `docs/plan/adr/0049-listen-je-schicht.md:58-59` | ja — Wortvergleich; `grep -n "allowed_imports\|Allowlist"` auf den Plan von slice-237 liefert keinen Treffer | Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft |
| D-H-1 | HIGH | ADR-0049 §Kontext: „TypeScript liefert den Specifier, ein Präfix `./` erlaubte jeden relativen Import". Relativ sind nach `relativeSpecifier` vier Formen: `.`, `..`, `./…`, `../…`. Ein Eintrag `./` trifft nur `./…`. Der Eintrag, der unter der neuen Regel tatsächlich jeden relativen Specifier trifft, ist `.`: er endet auf einem Trenner und ist damit ein Präfix (D-M-1). Der Satz steht in einer `Proposed`-ADR und wäre nach `Accepted` immutabel. | Skill HIGH „nachweislich falsche Tatsachenbehauptung"; `AGENTS.md` §3.5 | `docs/plan/adr/0049-listen-je-schicht.md:41`; `internal/hexagon/core/rules.go:1200-1203` (`relativeSpecifier`) | ja — Code-Lesen | Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft |
| D-M-1 | MEDIUM | Die Gegenprobe „je Sprache" in ADR-0049 §Kontext deckt sechs der acht Backends; Python und C# fehlen. Zwei Folgen der Treffer-Regel bleiben unbenannt, beide still zu weit. **(a) Python:** `from a import b` liefert das Symbol `a` (AC-FA-EXTRACT-001, Boundary *Python from*), `import a.b` dagegen `a.b`. Ein genauer Eintrag `a` erlaubt das Untermodul `b` also still in der `from`-Form, und dasselbe Untermodul meldet in der `import`-Form. ADR-0049 Punkt 3 begründet die Regel aber damit, dass „der Eintrag sichtbar entscheidet, ob er ein Unterpaket mit erlaubt"; für Python stimmt das nicht. **(b) TypeScript:** Die Specifier `.` und `..` (Barrel-Importe) enden auf `.`. Als Einträge sind sie darum Präfixe und erlauben jeden Specifier, der mit `.` beginnt, also alle relativen. Wer im Pfad-Modus den Barrel-Import `.` freigibt, gibt still alle relativen Importe frei. | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, verkörpert); Skill MEDIUM „fehlende wesentliche Konsequenz" | `docs/plan/adr/0049-listen-je-schicht.md:36-41`, `:60-63`; `spec/lastenheft.md:510-516`; `spec/spezifikation.md:101`; `internal/adapter/driven/extract/extract.go:81-82`, `:96-99` | ja — Treffer-Regel gegen `pyFrom`/`pyImp` und `relativeSpecifier` gelesen | Lexik-Vertrag ohne Sprach-Gegenprobe |
| D-L-1 | LOW | Die neue Treffer-Regel ist an mehreren Stellen nur halb nachgezogen. ADR-0049 nennt die gewählte Option D weiter „segmentgenaue Präfixe"; diesen Begriff definiert nach dem Delta keine Vertragsstelle mehr. Die Fitness Function führt „Präfix-Treffer, segmentgenauem Nicht-Treffer", nicht aber den Fall, der die Regel erst entscheidet: ein genauer Eintrag trifft kein Unterpaket (`path` gegen `path/filepath`). Lastenheft AC-FA-RULE-014 Punkt 2 und AC-FA-CONF-001 sagen weiter „Schicht → erlaubte Präfixe". In SPEC-CONF-001 steht „trifft den Import-Symbol". | Skill LOW (Wording); Skill MEDIUM-Rand „vager Fitness-Function-Anker" | `docs/plan/adr/0049-listen-je-schicht.md:80`, `:100-101`; `spec/lastenheft.md:508`, `:813`; `spec/spezifikation.md:101` | ja — `grep -n "segmentgenau\|erlaubte Präfixe"` | Doku hinkt der Vertragsänderung nach |
| D-I-1 | INFO | SPEC-RULE-001 *Build-Kanten* sagt „beurteilt wie Importe der Build-Datei — dieselben Regeln in derselben Erst-Treffer-Reihenfolge". Die Ausnahme für `import-unlisted` steht nur in der Tabellenzeile der Regel. Das ist kein Widerspruch, denn `import-unlisted` steht außerhalb der Kette und `cycle` nimmt Build-Kanten ausdrücklich auf. Wer nur den Absatz liest, sieht die Ausnahme aber nicht. | SPEC-RULE-001 | `spec/spezifikation.md:506`, `:612-623` | ja — Wortvergleich | — |
| D-I-2 | INFO | Für slice-241: Sein Plan sagt „`allowed_imports` meldet jeden nicht gelisteten Import". Der Vertrag meint seit dem Delta nur fremde Import-Symbole der Quelldateien, ohne Build-Kanten, `composition_root` und gestrichene Symbole. Die Fitness Function von ADR-0049 nennt „Build-Koordinate" als Testfall, ohne das erwartete Ergebnis (kein Befund). | `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Die neun Übergaben (Plan als Übergabe-Artefakt) | `docs/plan/planning/open/slice-241-import-listen-je-schicht.md:24`; `docs/plan/adr/0049-listen-je-schicht.md:101-102` | ja — Wortvergleich | — |

### Adversarische Verifikation der HIGH-Findings

**H-2-Rest.** *Gegenlesart:* Der Plan ist kein Vertrag und wird bei der Closure ohnehin nachgezogen.
*Dagegen:* Der Plan ist das Übergabe-Artefakt dieses Slice und friert mit der Closure ein. Der Satz
ist heute falsch gegen das Lastenheft. Außerdem verweist sein Klasse-1-Ausschluss auf eine Adresse
(slice-237), deren Plan den Gegenstand nicht führt. Der erste Review hat genau diese Hälfte als Teil
von H-2 benannt. Das Delta hat sie nicht berührt; nach `git show --stat eee80e3` ist keine Datei unter
`docs/plan/planning/` geändert. Befund bestätigt. Herabgestuft wird nicht. Der Rest blockiert die
Closure von slice-240, nicht mehr die Acceptance von ADR-0049.

**D-H-1.** *Gegenlesart:* Mit „relativ" seien umgangssprachlich die `./`-Specifier gemeint. *Dagegen:*
Das Repo definiert den Begriff an einer Stelle, und die nennt vier Formen. Außerdem verfehlt der Satz
den Fall, auf den es ankommt: `./` ist ein sichtbar gewolltes Präfix, `.` dagegen ein naheliegender
genauer Eintrag, der still alle trifft. Der Fehler überzeichnet das Risiko eher, als dass er es
verschweigt, verlegt es aber auf den falschen Eintrag. Befund bestätigt. Die Korrektur betrifft einen
Satz.

### Weitere geprüfte Kandidaten ohne Befund

- **Sprach-Gegenprobe der Symbolformen** (Code-Lesen, je Backend): Go liefert den Importpfad, auch
  aus der Block-Form und mit Alias. C++ liefert den Header-Pfad; `<…>` und `"…"` ergeben dasselbe
  Symbol. Rust liefert nur die erste Bezeichner-Komponente (`std`, `crate`, `super`) und nimmt `::`
  nie auf, ein Eintrag mit `::` trifft also nie. Benannt ist das in AC-FA-RULE-014 und
  SPEC-CONF-001; auch `std::` endet zwar auf `:`, trifft aber nie. Kotlin liefert den Namen samt
  Klasse oder Top-Level-Funktion, beim Stern-Import mit Endpunkt. Java liefert dasselbe und bei
  `import static` zusätzlich das Mitglied (`java.util.Collections.emptyList`); ein Präfix
  `java.util.` deckt das. C# liefert bei `using static` die Klasse und bei Alias das Ziel
  (`using X = A.B;` → `A.B`). TypeScript liefert den Specifier, auch aus `export … from`,
  `import X = require(…)` und der Fortsetzungszeile; `node:` ist ein sinnvoller Präfix mit `:`.
  **Naheliegende Einträge, die nie treffen,** sind laut, nicht still: Sie erzeugen einen Befund statt
  eines stillen Grüns. Beispiele sind `java.util` bei Kotlin/Java, `System.` gegen `using System;`
  und `os.` gegen `import os`. Das ist die Fehlrichtung, die ADR-0049 Punkt 3 wählt, also ohne
  Befund.
- **H-1 gegen den Code:** `buildImport` setzt `Pre: true` für Koordinaten und Projektkanten,
  `importTarget` wertet `Pre` getrennt aus. „Build-Kanten zählen nicht" lässt sich ohne neue
  Modellfelder umsetzen. Ist eine `.kts`-Datei zusätzlich über `languages` eine Quelldatei, zählen
  ihre `import`-Zeilen, ihre Build-Kanten nicht. Das deckt sich mit dem Wortlaut („Import-Symbole
  der Quelldateien").
- **Rückwärtskompatibilität:** Die Zusage „byte-gleich" hält weiter. `port-impurity` behält Zählung
  und Meldung; `validateForbidden` weist die Rolle heute ab, und ein Schlüssel `allowed_imports` ist
  heute Exit 2.
- **Spec-Stratum referenziert abwärts?** Nein: Die `+`-Zeilen unter `spec/` nennen keine ADR,
  keinen Slice, keine Welle und keinen Hash.
- **Accepted-ADR berührt?** Nein: Das Delta ändert nur ADR-0049 (Proposed); ADR-0033 und ADR-0046
  sind unverändert.
- **CHANGELOG:** beschreibt die neue Treffer-Regel richtig. Die Ausnahme der Build-Koordinaten
  nennt er nicht, sie folgt aber aus „Import einer Schicht"; ohne Befund.

---

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.1–§3.3, §3.6 | geprüft, ohne Befund: kein Code, kein Move, keine Schwelle berührt |
| `AGENTS.md` §3.4 | geprüft, ohne Befund: keine Abwärts-Referenz in den Spec-Straten |
| `AGENTS.md` §3.5 | geprüft: nur ADR-0049 (Proposed) geändert; Befund D-H-1 betrifft einen Satz, der nach `Accepted` immutabel würde |
| `AGENTS.md` §3.7 | geprüft, ohne Befund: keine Code-, Konfigurations- oder Skript-Kommentare im Delta |
| AC-Form AC-FA-RULE-014 | geprüft, ohne Befund: Happy, drei Boundary, Negative, Determinismus, Out-of-Scope; `make doc-structure` 0 Befunde; Versions-Stand 0.34.0 und Historie-Zeile nachgezogen |
| Übereinstimmung Lastenheft ↔ ADR ↔ Spezifikation ↔ CHANGELOG | geprüft: Treffer-Regel, Ausnahmen (`composition_root`, `ignore_symbols`, Build-Kanten), Zählung und fail-closed-Menge decken sich. Ausnahme ist die Begriffswahl (D-L-1) |
| M-2-Zählung | mit zweitem Zähler nachgelesen (Iterationsreihenfolge und Entdoppelungsschlüssel), stimmt |
| fail-closed `allowed_imports` | geprüft, ohne Befund: Lastenheft-Negative, ADR Punkt 5 und SPEC-CONF-001 nennen dieselbe Menge, einschließlich des fehlenden `match` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 (H-2-Rest, D-H-1) |
| MEDIUM | 1 (D-M-1) |
| LOW | 1 (D-L-1) |
| INFO | 2 (D-I-1, D-I-2) |

Erster Review: behoben H-1, H-3, M-2, L-1, L-2, L-3, L-4 · teilweise H-2, M-1 · unverändert
(ohne erwartete Aktion in diesem Delta) I-1…I-4.

**Finding-Klassen dieses Laufs:** Behauptung über ein Repo-Artefakt nicht gegen das Artefakt
geprüft (H-2-Rest, D-H-1) · Lexik-Vertrag ohne Sprach-Gegenprobe (D-M-1) · Doku hinkt der
Vertragsänderung nach (D-L-1). D-M-1 trägt dieselbe Klasse wie M-1 des ersten Reviews. Weil beide
derselbe Vorgang sind (slice-240), zählen sie im Register einmal. Zuordnung und Zähler entscheidet
die Slice-Closure (I-3 des ersten Reviews).

## Verdikt

**Acceptance von ADR-0049 weiter blockiert, wegen D-H-1:** ein falscher Satz in §Kontext. Mit
D-M-1 zusammen ist er vor der Acceptance zu klären, weil beide dieselbe Stelle betreffen, die
Gegenprobe je Sprache. **Die Closure von slice-240 ist zusätzlich durch H-2-Rest blockiert,** den
Plan-Satz in §1.

Die Kernentscheidungen des Deltas tragen. H-1 ist widerspruchsfrei entschieden: Build-Koordinaten
bleiben bei `tech`, ADR-0046 Punkt 5 bleibt unberührt, und die Begründung über `shapes` hält. Die
Treffer-Regel „genau, Präfix nur mit Trenner" schließt das stille Grün für Go und C++, das M-1
gefunden hatte. Die Zählung von `forbidden-construct` folgt dem Code.

**Übergabe:** Findings an den Implementer von slice-240. Widerspricht er einem HIGH, läuft der
Konflikt-Pfad als Sequenz mit Übergabe-Artefakten über den Architect (Modul 8). Bei LOW und INFO
genügt Annahme oder Begründung. Dieser Report ist Lauf-Beleg, keine Verifikation; die DoD prüft der
Verifier getrennt (Modul 11).
