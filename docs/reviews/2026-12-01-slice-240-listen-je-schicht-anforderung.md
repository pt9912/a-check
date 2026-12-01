# Review-Report: slice-240 (Listen je Schicht: Anforderung und Folge-ADR) — 2026-12-01

**Review-Art:** Plan/Vertrag — unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review
und kein `fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0049 (Proposed, Teil dieses Reviews),
gegen die ADR, die er ablöst (ADR-0033), gegen die übrigen Vertragsstellen, die er berührt, gegen die
Hard Rules und gegen den Code, auf dem slice-241 aufsetzt. Die DoD prüft der Verifier.

**Gegenstand:** Commit `0e524f3` (slice-240, AC-FA-RULE-014, ADR-0049): Lastenheft 0.34.0,
ADR-0049 samt Index-Zeile, Spezifikation 0.44.0, CHANGELOG `[Unreleased]`, `releasing.md`.
Plan: slice-240 (`in-progress/`); Umsetzung folgt in slice-241 (`open/`). Auslöser: GitHub-Issue #16,
Priorisierung #25.

**Skill:** `.harness/skills/reviewer.md` @ `5b349a7` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `0e524f3` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-240, Folge-Slice slice-241 (Plan), slice-237 (Plan, FQN); Issue #16 und #20
  (Volltext aus dem Issue-Export des Laufs)
- AC-FA-RULE-014 (neu), AC-FA-RULE-004, AC-FA-RULE-006, AC-FA-RULE-011, AC-FA-EXTRACT-001,
  AC-FA-EXTRACT-002, AC-FA-CONF-001, AC-QA-02; Lastenheft §5
- SPEC-CONF-001 (`forbidden_constructs`, `allowed_imports`), SPEC-RULE-001 (Regeltabelle,
  Erst-Treffer-Absatz, Composition Root, Absatz *Build-Kanten*), SPEC-EXTRACT-001, SPEC-DET-001
- ADR-0049 (neu), ADR-0033 (im Original), ADR-0046 (Punkt 5 und §Konsequenzen), ADR-0047
  (Präzedenz Teil-Ablösung); `AGENTS.md` §3; `.claude/commands/slice.md` §Vor der ersten Änderung
  und Schritt 7
- Code: `rules.go` (`Evaluate`, `compositionRootFindings`, `ruleFor`, `importTarget`, `roleOf`,
  `HeuristicLimits`, `targetLayer`, `resolveImport`, `relativeSpecifier`), `extract.go`
  (`fileImports`, `constructsFromSource`, `constructHits`, `filterIgnored`, `dedupeSort`, die
  Extraktions-Regexe je Sprache), `config.go` (`validateForbidden`, `forbiddenHint`, strikte
  Dekodierung), `build.go` (`BuildImports`, `buildImport`, `EvaluateBuild`), `model.go`
- Doku: Benutzerhandbuch (Fundstellen zu `forbidden_constructs`), README/README.de
- Beobachtungs-Register `BEO-SPEC/` (Stand der Einträge, die §8 des Plans nennt)
- Frühere Reports am selben Bereich: slice-246 (Anforderung Build-Kanten), slice-239 (Zyklen)

**Gelaufene Sensoren und Proben:**

- `make doc-structure doc-check` auf `0e524f3`, Ausgabe in eine Datei umgeleitet: Exit 0, je
  `798 Datei(en) geprüft, 0 Befund(e)`. Geltungsbereich: Form (AC-Bausteine, Kopffelder, Links,
  Anker), nicht Inhalt und nicht Widerspruchsfreiheit zwischen Vertragsstellen.
- **Nachmessung der ADR-Messung, a-check-Kern:** die Importe der Nicht-Test-Dateien unter
  `internal/hexagon/core/` sind genau `fmt`, `path`, `regexp`, `sort`, `strconv`, `strings` — deckt
  sich mit ADR-0049 §Kontext.
- **Nachmessung, d-migrate-Kern** (lokaler Checkout, nur gelesen): fremde Import-Präfixe unter
  `hexagon/core/src/main` sind `java.time`, `java.math`, `java.util` (samt `java.util.concurrent`,
  `java.util.concurrent.atomic`), `java.io`, `kotlin.random`, `java.security` — deckt sich, wenn
  `java.util` die Unterpakete segmentgenau einschließt; `src/testFixtures` ist dort per `exclude`
  ausgenommen. Die Build-Datei des Moduls trägt Koordinaten (`io.kotest:…` unter `testFixturesApi`);
  d-migrate nutzt `build_edges` heute nicht (→ L-4).
- Code-Lesen statt Lauf für M-2 und H-3: Mutationen oder Probe-Dateien wurden **nicht** angelegt
  (Auftrag: keine anderen Dateien ändern). Die Belege stehen als Zeilen im Code.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-1 | HIGH | AC-FA-RULE-014 und ADR-0049 Punkt 2 stellen Build-Koordinaten unter `allowed_imports` (Befund `import-unlisted`). Drei bestehende Vertragsstellen sagen das Gegenteil und bleiben stehen: AC-FA-EXTRACT-002 („ein Symbol `<gruppe>:<artefakt>`, das auf keine Schicht zeigt und **nur** `tech`-Muster treffen kann"), ADR-0046 Punkt 5 (Accepted: „meldet nur über `tech`"; „Eine Kante auf ein vorhandenes Modul ohne Schicht bleibt still") und SPEC-RULE-001 *Build-Kanten* („sie meldet nur, wenn ein `tech`-Muster ihr Symbol `G:A` trifft"). ADR-0049 löst nur Punkt 2 von ADR-0033 ab. Dieselbe Lücke trifft Projektkanten auf ein Modul ohne Schicht: `buildImport` liefert dafür `Cand` ≠ "" und ein Ziel ohne Schicht, die Kante wäre unter `allowed_imports` fremd und meldete mit dem Symbol `project(":…")`. | `AGENTS.md` §3.5; `v6.13.0` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Regeln (kein stiller Widerspruch zu einer ADR); Skill HIGH „stille Setzung" / „nachweislich falsche Tatsachenbehauptung" | `spec/lastenheft.md:509`, `:636-637`; `docs/plan/adr/0049-listen-je-schicht.md:44-46`; `docs/plan/adr/0046-build-kanten-gradle-kotlin.md:134-138`; `spec/spezifikation.md:620-621`; `internal/hexagon/core/build.go:161-170` | ja — Wortvergleich der vier Stellen | Neue Anforderung widerspricht bestehender Vertragsstelle ohne Ablösung |
| H-2 | HIGH | ADR-0049 §Konsequenzen sagt, voll qualifizierte Namen ohne Import (bis #20) seien „benannt im Out-of-Scope der Anforderung". Das Out-of-Scope von AC-FA-RULE-014 nennt implizite Importe, nicht aber voll qualifizierte Namen; das Lastenheft enthält keine Stelle dazu. Zugleich legt ADR-0049 Punkt 2 fest, dass „später voll qualifizierte Namen" unter die Liste fallen, und slice-240 §1 sagt, „die Anforderung hier legt das so fest" — die Anforderung legt es nicht fest. | Skill HIGH „nachweislich falsche Tatsachenbehauptung"; AC-FA-RULE-014 Out-of-Scope | `docs/plan/adr/0049-listen-je-schicht.md:46`, `:73-75`; `spec/lastenheft.md:540-543` | ja — `grep -n "voll qualifiziert" spec/lastenheft.md` liefert keinen Treffer | Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft |
| H-3 | HIGH | ADR-0049 §Konsequenzen: ein Import, der wegen der Heuristik-Grenze keiner Schicht zugeordnet wird, kann `import-unlisted` melden; „die Grenz-Diagnose nennt ihn ohnehin". `HeuristicLimits` nennt nur die Formen der Gegenmuster je Sprache und relative Specifier (`.`, `..`, `./…`, `../…`), die keinen Schicht-Glob treffen. Nicht genannt werden u. a. ein C++-`#include "util.h"` im Pfad-Modus (kein relativer Specifier, für `cpp` kein Gegenmuster), Rusts `use crate::…`/`use super::…` (Symbol `crate`/`super`, nur die Wurzel wird extrahiert) und ein `fixed-root`-FQN, dessen Wurzel in `roots` fehlt. Genau diese Importe meldeten unter `allowed_imports`, ohne dass ein Hinweis ihre Ursache nennt. | Skill HIGH „nachweislich falsche Tatsachenbehauptung"; AC-QA-02 | `docs/plan/adr/0049-listen-je-schicht.md:76-77`; `internal/hexagon/core/rules.go:625-645`, `:1168-1203`; `internal/adapter/driven/extract/extract.go:71-73`, `:417-446` | ja — Code-Lesen (`HeuristicLimits` hat keinen weiteren Zweig) | Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft |
| M-1 | MEDIUM | Die segmentgenaue Präfix-Semantik ist an zwei Konsumenten nur in der **Listenlänge** gemessen, nicht an der Sprache gegengeprobt. Folgen, die weder ADR noch Out-of-Scope nennen: In Go ist `/` keine Enthaltensein-Beziehung — `path` (in der eigenen Messung von ADR-0049) erlaubt still `path/filepath`, `net` erlaubt `net/http`, `os` erlaubt `os/exec`; dasselbe bei C++ (`sys` → `sys/socket.h`). Rust liefert nur die Crate-Wurzel (`use std::net::TcpStream` → `std`): eine Liste kann `std::fmt` nicht von `std::net` trennen, ein Eintrag `std::fmt` trifft nie (`::` ist kein Trenner, das Symbol enthält ihn nicht). Bei TypeScript im Pfad-Modus ist jeder relative Specifier fremd; ein Eintrag `.` (endet auf einem Trenner) erlaubt sie alle. ADR-0049 begründet die Wahl damit, dass ein zu weiter Treffer in einer Allowlist ein stilles Grün sei und „die Fehlrichtung der Allowlist ist eng" — für Go und C++ trifft das nicht zu. | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, verkörpert); Skill MEDIUM „fehlende wesentliche Konsequenz" | `docs/plan/adr/0049-listen-je-schicht.md:30-34`, `:49-53`, `:67`; `spec/lastenheft.md:510-513`; `spec/spezifikation.md:101`; `internal/adapter/driven/extract/extract.go:71-73` | ja — Präfix-Regel gegen die Extraktions-Regexe und die Go-Paketnamen gelesen | Lexik-Vertrag ohne Sprach-Gegenprobe |
| M-2 | MEDIUM | SPEC-RULE-001 sagt für `forbidden-construct` „je Treffer ein Befund". Die erzeugende Stelle entdoppelt: `constructsFromSource` gibt die Treffer durch `dedupeSort`, das je **Muster** nur den ersten Treffer der Datei behält. Dasselbe Muster auf zwei Zeilen ergibt also einen Befund an der ersten Zeile, auch heute bei `port-impurity`. In derselben Tabelle meint „je Treffer" bei `construct-leak` jede Zeile (`constructHits` entdoppelt nicht). ADR-0049 nennt `Evaluate` als Quelle der Meldung, die Entdoppelung nicht. Liest slice-241 „je Treffer" wörtlich, ändert sich die `port-impurity`-Ausgabe, die die Boundary *ohne Listen* byte-gleich zusagt. | `.claude/commands/slice.md` §Vor der ersten Änderung (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`, verkörpert); SPEC-DET-001; AC-FA-RULE-014 Boundary (ohne Listen) | `spec/spezifikation.md:504`; `internal/adapter/driven/extract/extract.go:236-238`, `:491-501`, `:527-545`, `:251-265` | ja — Code-Lesen (`seen[imp.Symbol]` mit Symbol = Muster) | Anforderung legt Ausgabe ohne Ausgabecode fest |
| L-1 | LOW | Ein Objekt-Eintrag in `allowed_imports` ohne `match` ist nicht bestimmt: die Spezifikation beschreibt nur `{pattern, match: regex}` und als fail-closed „`match` außer `regex`". Ob ein fehlendes `match` darunter fällt (Exit 2) oder einen Default hat, entscheidet slice-241; die Präzedenz `shapes.allow` hat einen Default (`literal`). | SPEC-CONF-001 (`allowed_imports`) | `spec/spezifikation.md:101`; `spec/lastenheft.md:513` | ja — Wortlaut | Vertragswortlaut lässt eine Randform offen |
| L-2 | LOW | Zwei Wechselwirkungen mit bestehendem Mechanismus sind nicht benannt. (a) `markers.ignore_symbols` (Teilstring, scan-weit) entfernt ein Symbol vor jeder Regel, auch aus Build-Kanten; ein Eintrag dort erweitert damit jede `allowed_imports`-Liste still. (b) AC-FA-RULE-014 nimmt `composition_root` nur für `allowed_imports` aus; für `forbidden_constructs` schweigt sie. Der Code nimmt Composition-Root-Dateien auch dort aus (`Evaluate` kehrt vor der Auswertung zurück), gedeckt nur durch den allgemeinen Satz zu Schicht-Regeln in SPEC-RULE-001. | AC-FA-RULE-014; SPEC-RULE-001 (Composition Root); AC-QA-02 | `spec/lastenheft.md:500-514`; `internal/hexagon/core/rules.go:20-23`; `internal/adapter/driven/extract/extract.go:232`; `internal/hexagon/core/build.go:149-151` | ja — Code-Lesen | Wechselwirkung mit bestehendem Mechanismus unbenannt |
| L-3 | LOW | Zwei Spec-Stellen behaupten nach dem Commit nur noch die halbe Wirkung: SPEC-EXTRACT-001 („[`forbidden_constructs`] speist die `port-impurity`-Regel") und die Abgrenzung von AC-FA-RULE-011 („`forbidden_constructs` … (Befund `port-impurity`) bleiben unverändert"). Angepasst wurde nur das Out-of-Scope von AC-FA-RULE-011. ADR-0049 nennt SPEC-EXTRACT-001 nicht unter `Schärft:`. | SPEC-EXTRACT-001; AC-FA-RULE-011 | `spec/spezifikation.md:242-246`; `spec/lastenheft.md:328-331`; `docs/plan/adr/0049-listen-je-schicht.md:9-11` | ja — Wortvergleich | Doku hinkt der Vertragsänderung nach |
| L-4 | LOW | Die Messung in ADR-0049 §Kontext („in wenigen Zeilen haltbar") zählt Quelltext-Importe des Kerns. Ihr Gegenstand ist weiter: AC-FA-RULE-014 nimmt Koordinaten aus Build-Dateien hinzu (bei d-migrate etwa `io.kotest:…` in der Build-Datei des Kern-Moduls, sofern `testFixturesApi` nicht ignoriert ist). Dass die Messung diesen Teil nicht deckt, sagt die ADR nicht. | `AGENTS.md` §5 Regel 15 (Mess-Regeln, Geltungsbereich einer Messung) | `docs/plan/adr/0049-listen-je-schicht.md:30-34` | ja — Nachmessung am d-migrate-Checkout | Geltungsbereich einer Messung enger als ihr Gegenstand |
| I-1 | INFO | Plan §2/§3 nennen eine „Änderung an AC-FA-RULE-004" und eine neue Anforderung. Geliefert ist **eine** neue Anforderung AC-FA-RULE-014 (`Erweitert:` AC-FA-RULE-004) für beide Listen; AC-FA-RULE-004 ist unverändert. Inhaltlich gleichwertig; ob der DoD-Punkt damit erfüllt ist, entscheidet der Verifier. | `AGENTS.md` §6 Schritt 4 | `docs/plan/planning/in-progress/slice-240-import-listen-je-schicht-anforderung.md` §2, §3 | ja — `git show --stat` | — |
| I-2 | INFO | Bis slice-241 sagen Handbuch und Code-Kommentare weiter „nur `port`": Handbuch §4 und Glossar („Nur für Schichten mit der Rolle `port`"), `config.go` („The role binding is NOT an oversight to be widened here"), `model.go` („feeding port-impurity"). slice-241 nennt Handbuch §4 und README in der DoD; die übrigen Kataloge (Handbuch §3.4, Glossar, Regel-Liste beider READMEs samt Zahl) erreicht er über `.claude/commands/slice.md` Schritt 7, nicht über seine DoD. | `.claude/commands/slice.md` Schritt 7 (`BEO-USER/readme-hinkt-der-vertragsaenderung-nach`) | `docs/user/benutzerhandbuch.md:591`, `:663-668`, `:1217`; `internal/adapter/driven/config/config.go:287-290`; `internal/hexagon/core/model.go:55-58` | ja — `grep -n forbidden_constructs` | — |
| I-3 | INFO | slice-240 §8 führt `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` mit 2×; das Register trägt drei Belege und den Stand *verkörpert* (`seit slice-246`), ebenso `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`. Ordnet die Closure M-2 und M-1 diesen Einträgen zu, sind beide ein viertes Auftreten einer verkörperten Klasse — die Frage, ob die Prosa-Form ausgeschöpft ist (`v6.13.0` · `regelwerk/modul-06-roadmap.md` §Wellen-Closure-Prozedur, Schritt 3), stellt sich dann. | `v6.13.0` · `regelwerk/modul-06-roadmap.md` §Das Beobachtungs-Register | `docs/plan/planning/observations/BEO-SPEC/` | ja — `ls …/evidence/` | — |
| I-4 | INFO | ADR-0049 löst Punkt 2 und einen Satz von ADR-0033 ab; zum Absatz „Der Fehlertext nennt `constructs` als Gegenstück" sagt sie nichts. Die Spezifikation hat den entsprechenden Satz gestrichen; der Code hängt den Hinweis weiter an die Meldung „unbekannte Schicht". Das widerspricht sich nicht. Den Wortlaut der Meldung trägt slice-241 §6. | ADR-0033; SPEC-CONF-001 | `docs/plan/adr/0049-listen-je-schicht.md:5`; `internal/adapter/driven/config/config.go:279-304` | ja — Code-Lesen | — |

### Adversarische Verifikation der HIGH-Findings

**H-1.** Gegenlesart: AC-FA-RULE-014 sei die jüngere und spezifischere Stelle und gehe vor. Dagegen
steht: Das Lastenheft kennt keine Vorrangregel nach Alter zwischen zwei `AC-*`; „nur `tech`-Muster
treffen kann" ist kategorisch. ADR-0046 ist Accepted und nach `AGENTS.md` §3.5 nur per `Supersedes`
korrigierbar. Die Repo-Praxis kennt die Teil-Ablösung genau für diesen Fall: ADR-0047 löst „den
letzten Satz von Punkt 3 aus ADR-0046" ab. ADR-0049 nennt AC-FA-EXTRACT-002 im `Bezug:`, kannte die
Stelle also. Der Widerspruch ist auch keine Lesart der Spezifikation allein: SPEC-RULE-001 trägt nach
`0e524f3` beide Sätze, „meldet nur, wenn ein `tech`-Muster … trifft" und die Zeile `import-unlisted`
für jedes fremde Ziel. Befund bestätigt.

**H-2.** Gegenlesart: „benannt im Out-of-Scope" beziehe sich nur auf die impliziten Importe. Der
Satz hat ein Subjekt mit zwei Gliedern und einen Gedankenstrich für beide. Auch unter der engen
Lesart bleibt die Lücke: Entscheidung 2 nimmt voll qualifizierte Namen „später" auf, das Lastenheft
nicht, und der Plan behauptet das Gegenteil. Das Lastenheft enthält keine Stelle zu voll
qualifizierten Namen ohne Import (`grep` leer). Befund bestätigt.

**H-3.** Gegenlesart: „Grenz-Diagnose" meine alle Diagnosen auf stderr, auch die Auflösungs-Diagnose.
Die Auflösungs-Diagnose meldet nur, wenn im **gesamten** Scan kein Symbol auflöst (SPEC-CLI-001), also
nicht den einzelnen Import einer sonst auflösenden Schicht. Die Grenz-Diagnose (`HeuristicLimits`) hat
genau zwei Quellen: die Gegenmuster je Sprache (für `cpp` keines, für `rust` nur die zweite Direktive
auf einer Zeile) und relative Specifier ohne Glob-Treffer. `"util.h"` und `crate` fallen in keine.
Befund bestätigt.

### Weitere geprüfte HIGH-Kandidaten ohne Befund

- **Spec-Stratum referenziert abwärts?** Die `+`-Zeilen unter `spec/` nennen keine ADR, keinen
  Slice, keine Welle und keinen Hash. Die Historie-Zeile 0.34.0 nennt GitHub-Issue #16; Präzedenz
  sind die Zeilen 0.31.0–0.33.0.
- **Accepted-ADR überschrieben?** Nein: `0e524f3` berührt ADR-0033 und ADR-0046 nicht. H-1 betrifft
  eine fehlende Ablösung, keine Änderung.
- **Halluzinierte Kennung?** AC-FA-RULE-014 ist angelegt und verankert; `#20` ist das Issue zu voll
  qualifizierten Namen; die im Kontext von ADR-0049 genannten Code-Stellen (`Evaluate`,
  `validateForbidden`, `constructsFromSource`, `importTarget`) existieren und tun, was die ADR sagt.
- **Rückwärtskompatibilität:** Die Zusage „heute gültige Konfiguration byte-gleich" hält durch
  Konstruktion. Ein `forbidden_constructs`-Eintrag an einer Nicht-Port-Schicht ist heute Exit 2
  (`validateForbidden`), ein Schlüssel `allowed_imports` ebenso (`KnownFields(true)`). Andere
  Ausgaben (Graph, Diagnosen) lesen `Forbidden` nicht.

---

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `AGENTS.md` §3.1–§3.3, §3.6 | geprüft, ohne Befund: kein Code, kein Move, keine Schwelle berührt |
| `AGENTS.md` §3.4 | geprüft, ohne Befund: Spec-Straten ohne Abwärts-Referenz (siehe oben); die Architektur ist nicht berührt |
| `AGENTS.md` §3.5 | geprüft: ADR-0049 steht auf `Proposed`, ADR-0033 ist unverändert, die Teil-Ablösung trägt `Supersedes` mit genanntem Umfang; Index-Zeile vorhanden. Befund nur zu ADR-0046 (H-1) |
| `AGENTS.md` §3.7 | geprüft, ohne Befund: der Commit enthält keine Code-, Konfigurations- oder Skript-Kommentare |
| AC-Form (AC-FA-RULE-014) | geprüft, ohne Befund: Happy, drei Boundary-Pfade, Negative, Determinismus, Out-of-Scope, jeweils Given/When/Then; Anker `ac-fa-rule-014`, Versions-Bump 0.34.0, Historie-Zeile; `make doc-structure` 0 Befunde |
| Regelnamen und Meldungen zwischen Lastenheft, ADR, Spezifikation, CHANGELOG | geprüft, ohne Befund: `forbidden-construct`, `import-unlisted`, `port-impurity` an Ports, Meldungen `verbotenes Konstrukt: <muster>` und `Schicht <schicht> erlaubt <symbol> nicht (allowed_imports)` stimmen überall überein; kein Namenskonflikt mit bestehenden Regeln |
| fail-closed-Fälle | geprüft, ohne Befund außer L-1: Lastenheft-Negative, ADR Punkt 5 und SPEC-CONF-001 nennen dieselbe Menge; die Regex-Kompilierung „für sich **und** umhüllt" folgt der Präzedenz `shapes` |
| Erst-Treffer-Kette, Rolle `port`, schichtlose Datei | geprüft, ohne Befund: beide Regeln außerhalb der Kette wie heute die Konstrukt-Treffer an `port`; die Rolle wird wie in `Evaluate` über die Schicht der Datei bestimmt; eine schichtlose Datei kann keinen Listen-Schlüssel tragen |
| Messung zweier Konsumenten | nachgemessen, stimmt für Quelltext-Importe (L-4 zum Geltungsbereich, M-1 zur Semantik) |
| CHANGELOG `[Unreleased]`, `releasing.md` | geprüft, ohne Befund: der Eintrag beschreibt den Vertrag; Präzedenz für den Eintrag im Vertrags-Slice ist slice-246; Lastenheft-Stand 0.34.0 nachgezogen |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 2 |
| LOW | 4 |
| INFO | 4 |

**Finding-Klassen dieses Laufs:** Neue Anforderung widerspricht bestehender Vertragsstelle ohne
Ablösung · Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft · Lexik-Vertrag ohne
Sprach-Gegenprobe · Anforderung legt Ausgabe ohne Ausgabecode fest · Vertragswortlaut lässt eine
Randform offen · Wechselwirkung mit bestehendem Mechanismus unbenannt · Doku hinkt der
Vertragsänderung nach · Geltungsbereich einer Messung enger als ihr Gegenstand

M-1 trägt die Klasse von `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, M-2 die von
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (I-3), L-4 die der Mess-Regel
*Geltungsbereich einer Messung*. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser
Report.

## Verdikt

**Acceptance von ADR-0049 blockiert, wegen H-1 bis H-3.** H-1 braucht eine Entscheidung, keinen
Textnachzug: Entweder zählen Koordinaten (und Projektkanten auf Module ohne Schicht) zur Liste, dann
fehlen die Ablösung in ADR-0046 und der Nachzug in AC-FA-EXTRACT-002 und SPEC-RULE-001. Oder sie
zählen nicht, dann sind AC-FA-RULE-014 und ADR-0049 Punkt 2 falsch. H-2 und H-3 sind falsche Sätze in
einer `Proposed`-ADR. Nach `Accepted` wären sie immutabel und nur per Folge-ADR zu korrigieren. Die
beiden MEDIUM sind vor der Acceptance zu klären, weil slice-241 sonst raten muss: M-1 (Semantik der
Präfixe je Sprache) und M-2 (Entdoppelung von `forbidden-construct`).

Davon abgesehen ist der Vertrag gegen den Code gelesen und trägt. Die Kernentscheidung (eigener
Befundname außerhalb `port`, Liste nur für fremde Ziele, segmentgenaue Präfixe statt Teilstring) ist
begründet, die Alternativen sind verglichen, und die Rückwärtskompatibilität hält durch Konstruktion.

**Übergabe:** Findings an den Implementer von slice-240. Widerspricht er einem HIGH, läuft der
Konflikt-Pfad als Sequenz mit Übergabe-Artefakten über den Architect (Modul 8). Für H-1 ist das
Verdikt ohnehin eine Architect-Entscheidung über ADR-0046. Bei LOW und INFO genügt Annahme oder
Begründung. Dieser Report ist Lauf-Beleg, keine Verifikation; die DoD prüft der Verifier getrennt
(Modul 11).
