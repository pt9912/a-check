# Review-Report: slice-238 (Regel `implements`, Umsetzung) — zweiter Delta-Re-Review — 2026-12-01

**Review-Art:** Zweiter Delta-Re-Review (Modul 10). Unabhängiger Lauf in frischem Kontext, kein
Selbst-Review und kein `fork`. Geprüft wird **nur** das Fix-Delta `2691d17` gegen die Findings des
ersten Delta-Reviews (slice-238, Report `…-delta` vom selben Tag, Gegenstand `97500aa`), gegen die
Vertragsstellen, die es berührt, und gegen die Hard Rules. Neue Befunde nur, wenn sie aus diesem Commit
stammen oder ihn widerlegen. Die DoD prüft der Verifier.

**Gegenstand:** Commit `2691d17` (slice-238, AC-FA-RULE-015, ADR-0050, ADR-0051): neue Folge-ADR
ADR-0051 (Proposed) samt Zeile im ADR-Index; `kotlin_types.go` (`declAt`, Listenende ohne `{`/`where`
→ `bodyNoList(c.next(sl.end))`); zwei Tabellenfälle in `kotlin_types_test.go`;
`TestImplements_AnyEntryJudges`; SPEC-CONF-001 (`implements`, Nicht-Liste); Handbuch §4 (`by`-Satz).

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `<pfad>` §<Abschnitt>. Die `pfad`-Felder halten den Stand von `2691d17` fest.

**Eingangs-Kontext:**

- Delta-Review zu slice-238 (N-1…N-3; Reste M-1, M-2/M15, M-3, L-3); erster Review (M-1-Wortlaut)
- `git show 2691d17` (vollständig); AC-FA-RULE-015 (Beschreibung, Out-of-Scope); SPEC-RULE-001
  (*Schnittstellen-Herkunft*), SPEC-CONF-001 (`implements`), Hinweis des Kotlin-Textmodells;
  ADR-0050 (ganz, Accepted); Vorbild-Form ADR-0047, ADR-0049
- Ziel-Form `v6.13.0` · `templates/docs/plan/adr/NNNN-titel.template.md`
- Code: `kotlin_types.go` (`readSupers`, `listStep`, `bodyAfterWhere`, `declAt`, `bodyNoList`,
  `bodyFrom`, `endingBreak`), `implements.go` (`ImplementsFindings`, `judged`), `config.go`
  (`decodeImplements`), `implements_test.go`
- Konsumenten (nur gelesen): d-migrate, belief-agent, open-iam
- `AGENTS.md` §3; Mess-Regeln des Reviewer-Skills

**Gelaufene Sensoren und Proben** (alle in `git archive`-Kopien von `97500aa` und `2691d17` im Scratch
des Laufs, eigene Image-Namen; das Repo ist unberührt bis auf diesen Report):

- `make test`-Äquivalent (Stage `test`) auf der unveränderten Kopie von `2691d17`: Exit 0; Stage
  `runtime`-Build: Exit 0. `make doc-check` im Repo: Exit 0, 0 Befunde.
- **Deklarations-Vergleich alt gegen neu über die Konsumenten.** In einer Kopie von `2691d17` schaltet
  ein Test-Schalter das Listenende zwischen der alten Form (`bodyFrom(sl.end)`) und der neuen; ein Test
  liest alle `*.kt` der drei Konsumenten (ohne `build/`, als Kopie in `testdata` des Scratch) und
  vergleicht je Datei Zeile, Name, vollen Namen, Supertypen und umschließende Deklarationen.
  Ergebnis: **3102 Dateien, alle lexbar, 6235 Deklarationen, 0 Abweichungen.** **Geltungsbereich:**
  das Ergebnis von `kotlinTypes` je Datei, also alles, was der Typ-Index und die Regel aus dem Leser
  bekommen; die Gegenprobe deckt damit jede Befund- und Hinweis-Änderung, die aus dieser Code-Zeile
  stammen kann.
- **Zeilen, die mit `where` beginnen** (`awk` über dieselben Dateien, Bezeichner `where` als erstes
  Token): d-migrate 34 (30 benannte Argumente `where = …`, deren Vorzeile auf `,` oder `(` endet oder
  ein Kommentar in einer Argumentliste ist; 4 Zeilen YAML in Zeichenketten), belief-agent 0, open-iam
  0; in `*.kts` aller drei 0. Keine folgt einem Deklarationskopf.
- **Mutationen** (je eine `perl`-Ersetzung in einer eigenen Kopie, ganze Suite, die rote Meldung
  gelesen):
  - `judged` prüft nur den ersten Eintrag (R13 laut Commit): **rot** —
    `TestImplements_AnyEntryJudges`: „zweiter Eintrag trifft: ein Befund erwartet, got []“.
  - `judged` überschreibt das Ergebnis je Eintrag (`ok = layerMatches(…)`, der letzte gewinnt):
    **grün** (siehe N-1).
  - Umbruch-Zweig in `bodyAfterWhere` ganz entfernt (M17 laut Commit): **rot** —
    `TestKotlinTypes_Table/where_without_body,_then_a_function_body`.
  - Umbruch-Zweig nur noch für ein `{` auf der nächsten Zeile (Allman bleibt, das Umbruch-**Ende**
    fällt weg — genau M15): **rot**, derselbe Fall. Die Allman-Fälle bleiben grün, die Mutation trifft
    also das Ende, nicht die Klammer.
  - `declAt` zurück auf `bodyFrom(sl.end)` (M18 laut Commit): **rot** —
    `TestKotlinTypes_Table/where_on_its_own_line_after_the_list_(N-2)`.
- **Probe-Test** an `kotlinTypes` mit acht Eingaben (Ergebnisse in den Negativbefunden und I-1) und
  ein Probe-Test an `ImplementsFindings` (Ergebnis in N2-2).

---

## Stand der Findings des Delta-Reviews

| ID | Stand | Beleg |
|---|---|---|
| N-1 | **teilweise** | `TestImplements_AnyEntryJudges` (Einträge `{app, domain}`, dann `appToAdapter()`; die Datei liegt in `persistence`) fängt „nur der erste Eintrag“ — Mutation rot. Die Mutation „der letzte Eintrag gewinnt“ (`ok = layerMatches(…)` in der Schleife, ein naheliegender Schleifenfehler) überlebt die ganze Suite: In jedem Test mit zwei Einträgen trifft der **letzte** (`AnyEntryJudges`; `twice` in `TestImplements_ContractConditions` trifft mit beiden). Der Testkommentar sagt „when ANY entry's impl_layer names its layer“; geprüft ist „nicht nur der erste“. Die Folge der überlebenden Mutation wäre wie in N-1 ein Befund-Verlust. Rest: LOW. |
| N-2 | **behoben** | `declAt` liest nach einer am Umbruch beendeten Liste ein `where` auf der nächsten Zeile als Bedingung (`bodyNoList(c.next(sl.end))`). Probe: `class A<T> : B` ⏎ `where T : Any {` → `p.A.I`; mit mehrzeiliger Bedingung (`T : Any,` ⏎ `T : C {`) und mit Allman nach der Bedingung ebenso; `where` ohne Rumpf, gefolgt von Leerzeile und `class C { class D }` → `p.C.D` (richtig). Mutation M18 rot. |
| N-3 | **behoben** | Handbuch §4: „beendet die Liste und gilt als Rumpf — Deklarationen darin bekommen den Namen der Klasse als Präfix, Deklarationen im echten Rumpf dagegen nicht“ — deckt die Probe des Delta-Reviews (`InLambda` → `p.A.InLambda`, `Inner` → `p.Inner`); der `{`-Zweig in `declAt` ist von diesem Commit unberührt. |
| M-1 (Rest) | **behoben** | ADR-0051 hält die Eingrenzung als Artefakt fest; ADR-0050 ist nicht berührt (§3.5). Befunde an der ADR selbst: N2-1, N2-2, N2-3, N2-4. |
| M-2 (M15) | **behoben** | Das Umbruch-Ende nach `where` hat jetzt einen Fall, der es allein trifft (Mutation „nur Allman, kein Ende“ rot, s. oben). |
| M-3 (Rest) | **offen** | Die Commit-Message nennt wieder Kennungen (R13, M17, M18), diesmal mit je einem Halbsatz zum Gegenstand; die Liste der früheren 28 steht weiter nirgends im Repo. Neu ist, dass eine ADR zwei dieser Kennungen als Fitness Function zitiert — N2-1. |
| L-3 (Rest) | **behoben** | SPEC-CONF-001: „ein Wert von `implements`, der keine nicht leere Liste ist“ → Exit 2. Gelesen gegen `decodeImplements`: Nicht-Sequenz oder leere Sequenz → Fehler (Skalar, Objekt, `null`); fehlender Schlüssel (`Kind == 0`) → keine Regel. Deckt den Vertragstext. |

## Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N2-1 | MEDIUM | Die Fitness Function nennt „Mutation R10 und R09“. Diese Kennungen lösen im Repo nirgends auf (`git grep` über `2691d17`: einziger Treffer ist die ADR selbst); sie stehen nur als Nummernbereich in der Commit-Message von `97500aa`. Die ADR wird mit dem schließenden Commit `Accepted` und damit unveränderlich — der Anker wäre dann dauerhaft nicht nachvollziehbar. | Reviewer-Skill (MEDIUM: vager Fitness-Function-Anker); §Mess-Regeln (Zusage nennt den Lauf) | `docs/plan/adr/0051-implements-nur-klassen.md:46-47` | ja — `git grep` | Fitness-Function-Anker ohne auflösbares Ziel |
| N2-2 | MEDIUM | Die Konsequenzen nennen nur den Wegfall der vier d-migrate-Befunde; die gewählte Option trägt als Contra „—“. Nicht genannt ist, was die Entscheidung aufgibt: Eine Klasse, die eine Schnittstelle aus `iface_layer` nur **über eine Zwischen-Schnittstelle** implementiert, bleibt jetzt ohne Befund und ohne Hinweis. Probe: `interface Clock` in `app`, `interface PPort : Clock` und `class X : PPort` in `persistence`, Eintrag `{app, adapter}` → `findings=[] notes=[]`; vor dem Ausschluss meldete die Zwischen-Schnittstelle (erster Review, M-1-Probe `interface TimedClock : Clock`). Der Kontext zitiert dazu den Out-of-Scope-Halbsatz „gemeldet wird die Implementierung durch eine Klasse“ — der gilt nur für direkte Supertypen. | Reviewer-Skill (MEDIUM: fehlende wesentliche Konsequenz einer ADR); AC-FA-RULE-015 Out-of-Scope | `docs/plan/adr/0051-implements-nur-klassen.md:37,39-42` | ja — Probe | ADR verschweigt den Preis der gewählten Option |
| N2-3 | LOW | `Supersedes:` und Titel grenzen die Ablösung auf „nur Punkt 6, die Wendung …; alle übrigen Punkte gelten weiter“ ein. Entscheidung 2 bindet aber zusätzlich die Fundstelle der Mehrdeutigkeit an die beurteilten Deklarationen — das schränkt ADR-0050 Punkt 5 („ist sie mehrdeutig: nicht beurteilt, und der Hinweis nennt sie“) bzw. Punkt 7 ein, die laut Feld unverändert weitergelten. Inhaltlich deckt sich Entscheidung 2 mit SPEC-RULE-001 0.46.0 und mit `judged`; zu eng ist die Angabe des Geltungsbereichs. | `AGENTS.md` §3.5 (Korrektur per `Supersedes`); ADR-0050 Punkt 5/7 | `docs/plan/adr/0051-implements-nur-klassen.md:1,5,29-30` | nein — Urteil | Geltungsangabe enger als der Inhalt |
| N2-4 | LOW | Form gegen die Ziel-Form und den Bestand: (a) zwei Optionen, keine davon „nichts tun“ — die Ziel-Form verlangt in „Regeln dieser Sektion“ mindestens drei, „nichts tun“ eingeschlossen; ADR-0044, -0046 bis -0050 tragen drei oder vier; (b) die Index-Zeile nennt unter *Bezug* nur AC-FA-RULE-015, während die Zeilen der Teil-Ablösungen ADR-0047 und ADR-0049 die abgelöste ADR mitnennen und das eigene `Bezug:`-Feld von ADR-0051 ADR-0050 führt. | `v6.13.0` · `templates/docs/plan/adr/NNNN-titel.template.md` §Verglichene Alternativen; ADR-Index | `docs/plan/adr/0051-implements-nur-klassen.md:34-37`; `docs/plan/adr/README.md:84` | ja — Lesen | Form-Abweichung von Ziel-Form und Bestand |
| I-1 | INFO | Die neue Zeile führt eine Fehlrichtung ein, die es vorher nur ohne Liste gab: Endet die Liste am Umbruch und beginnt die nächste Zeile mit dem Bezeichner `where`, wird er als Bedingung gelesen und das erste `{` danach als Rumpf. Probe: `fun f() {` ⏎ `class L : Runnable by r` ⏎ `where(x) { class Q }` → `Q` = `p.L.Q`. Für `class` ist das kein gültiges Kotlin (die Grammatik liest `where` nach Umbrüchen als Bedingungen); gültig wäre es nur nach einem benannten `object` mit Liste, gefolgt von einer Anweisung `where …` — das geht nur, wo Anweisungen neben Deklarationen stehen (Skript); ein anonymes `object : X by r` ⏎ `where { … }` trifft es nicht (kein voller Name, Probe `p.Q`). Ein benanntes Argument `where = …` kann ohne Komma nicht folgen und erreicht den Zweig nicht. Gemessen: 0 Abweichungen in 6235 Deklarationen (oben). Keine Aktion erwartet. | SPEC-EXTRACT-001 Punkt 2 | `internal/adapter/driven/extract/kotlin_types.go:283` | ja — Probe | Randform, gemessen ohne Vorkommen |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `bodyNoList(c.next(sl.end))` an allen Listen-Enden | geprüft, ohne Befund außer I-1: Ende an `;` (`c.next` liefert das `;` selbst → `-1`, wie vorher); Ende an einer Klammer unter Ebene 0 (→ `-1`); Ende am Dateiende (`c.ident`/`c.is` prüfen die Grenze); Ende am Umbruch mit `{` auf der nächsten Zeile → Rumpf, **wie vorher** (`bodyFrom` übersprang Umbrüche schon) — keine neue Fehlrichtung für `{`; Ende am Umbruch mit `where = 1` als Zuweisung → `bodyAfterWhere` endet am nächsten Umbruch, `run { class Q }` danach bleibt `p.Q` |
| ADR-0051 Kontext gegen die Artefakte | geprüft, ohne Befund: ADR-0050 Punkt 4 zählt `interface` zu den Deklarationen, Punkt 6 sagt „für jede Deklaration aus Punkt 4“; das Out-of-Scope-Zitat ist wörtlich AC-FA-RULE-015; „der Review fand es (Befund M-1)“ stimmt mit dem ersten Review; „genau vier Befunde …, alle `interface … : …`“ und „belief-agent und open-iam unverändert“ stimmen mit der Messung des Delta-Reviews (d-migrate 666 → 662, vier Schnittstellen-Köpfe; Geltungsbereich dort: Befund- und Hinweiszeilen mit allen Schicht-Paaren) |
| ADR-0051 Entscheidung gegen Lastenheft, Spezifikation 0.46.0, ADR-0050, Code | geprüft, ohne Befund außer N2-3: Art Klasse = `class`, `object` (auch `companion`, anonym), `enum class` — deckt AC-FA-RULE-015 („Klassen-, `object`- und `enum`-Deklaration“) und SPEC-RULE-001 („`class`, `object`, `enum class`“); Schnittstellen bleiben im Typ-Index (`typeIndex` ungefiltert); Fundstelle der Mehrdeutigkeit nur in beurteilten Dateien und nicht an Schnittstellen (`judged`, dann `d.Interface`-Sprung vor `declFindings`) |
| ADR-0051 Kopf und Schärft | geprüft, ohne Befund: Status `Proposed` (§3.5 — `Accepted` erst mit dem schließenden Commit); `Schärft:` SPEC-RULE-001 *Schnittstellen-Herkunft* — dort stehen beide Entscheidungs-Punkte; `Bezug:` AC-FA-RULE-015 und ADR-0050; Geschichte mit `Proposed` und Slice; Autor-Zeile wie ADR-0047/-0049; Fitness-Fälle „Schnittstelle erweitert Schnittstelle“ und „Mehrdeutigkeit nur, wo die Regel beurteilt“ stehen in `TestImplements_ContractConditions` |
| ADR-Index | geprüft, ohne Befund außer N2-4 (b): Zeile vorhanden, Status `Proposed`, Titel gleich dem ADR-Titel; ADR-0050 bleibt `Accepted` wie ADR-0046 und ADR-0033 nach ihren Teil-Ablösungen |
| Spezifikation (SPEC-CONF-001) und Handbuch | geprüft, ohne Befund: kein Verweis auf ADR, Slice, Commit oder Review in der geänderten Zeile (§3.4); Handbuch-Satz s. N-3 |
| Tests des Commits | geprüft, ohne Befund außer N-1-Rest: jeder neue Fall hat eine rote Mutation (R13, M17 und die engere Form „nur das Ende“, M18); die Fälle liefern den Gegenstand nicht mit — der N-2-Fall hat Liste **und** `where` auf eigener Zeile, der M15-Fall hat `where` ohne Rumpf und danach ein fremdes `{` |
| Hard Rules | geprüft, ohne Befund: keine Inline-Suppression (§3.2); kein Move (§3.3); Spezifikation nennt keine ADR (§3.4); ADR-0050 unberührt, ADR-0051 `Proposed` (§3.5); kein Gate geändert (§3.6); der neue Code-Kommentar „a where clause may follow on the next line“ nennt den Zustand (§3.7) |

## Summary

- **HIGH:** 0 · **MEDIUM:** 2 · **LOW:** 2 · **INFO:** 1 (neu); aus dem Delta-Review behoben: N-2,
  N-3, M-1-Rest, M-2/M15, L-3-Rest; teilweise: N-1 (Rest LOW); offen: M-3-Rest (in N2-1 fortgesetzt).
- **Wiederkehrende Klassen:** *Testkommentar sagt mehr zu, als seine Assertion prüft* (N-1-Rest, wie
  N-1 und M-2 zuvor) · *Zusage nennt den Lauf* — hier als Fitness-Function-Anker ohne auflösbares Ziel
  (N2-1, Fortsetzung von M-3) · *ADR verschweigt den Preis der gewählten Option* (N2-2, erstmals in
  diesem Slice).

## Verdikt

**Nicht freigegeben, bis N2-1 und N2-2 entschieden sind.** Der Code-Teil ist sauber: N-2 und M15 sind
behoben und mit Mutationen belegt, die genau ihren Gegenstand treffen; die neue Listenende-Zeile ändert
in 6235 Deklarationen der drei Konsumenten nichts. Beide MEDIUM liegen an ADR-0051, die mit dem
schließenden Commit unveränderlich wird: Ihr Fitness-Anker löst nicht auf, und ihre Konsequenzen
verschweigen, dass eine Implementierung über eine Zwischen-Schnittstelle jetzt ganz unsichtbar ist.
N-1-Rest, N2-3 und N2-4 sind LOW, I-1 erwartet keine Aktion.
