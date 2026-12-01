# slice-238 — Deklarationsart und Supertypen, Regel `implements`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #19; die Anforderung und ADR aus slice-236.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Deklarationsindex trägt Art und Supertypen; die Regel `implements` meldet am
Beispiel aus #19 „`SystemClock` (persistence) implementiert `Clock` aus app" — auch wenn die
Import-Kante erlaubt ist.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Voll qualifizierte Namen.** *Ein Folge-Slice hat sie geliefert:* slice-237; ein voll
  qualifizierter Supertyp nutzt deren Auflösung.
- **Typauflösung.** Welle §6.

## 2. Definition of Done

- [x] Index: Art und Supertypen je Deklaration (Kotlin) — Testtabelle aus jeder Grammatikform der ADR und jedem Randfall der vier Review-Reports zu slice-236 (Eingabe → Einträge), plus Gegenprobe an d-migrate und open-iam.
- [x] Regel und Schema: `implements`-Einträge dekodiert (fail-closed), Befund mit Klasse,
      Schnittstelle und beiden Schichten; ohne Eintrag keine Änderung (Test, Mutation je Bedingung
      der Auflösung am Befund).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/kotlin_types.go` (neu), `kotlin_names.go`, `extract.go` | neu / update | Art, Supertypen, ein Lexer-Lauf je Datei |
| `internal/hexagon/core/implements.go` (neu), `model.go` | neu / update | Regel `implements`, Typ-Index, Auflösung |
| `internal/adapter/driven/config/config.go` | update | Schema |
| `internal/cli/cli.go` | update | Befunde und Mehrdeutigkeit in die Ausgabe |
| Tests, Doku | update | Fixture aus #19; neue Regel in den vier Katalogen ([SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), Handbuch §3.4, Glossar, READMEs) |

**Plan-Änderung 2026-12-01 (vor dem Code):** die DoD nannte eine Kennung je Eintrag; der Vertrag
([AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015) Out-of-Scope) schließt sie aus — sie
gehört zu einem eigenen Vorgang. Die Tabelle nennt jetzt auch CLI und Kataloge.

## 4. Trigger

**Start** (`open` → `next`): slice-237 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Index (Adapter) und Regel (Kern) sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Supertyp nicht eindeutig zuordenbar:** die Auflösung folgt Kotlins Reihenfolge (die erste Stufe
  gewinnt); mehrdeutig ist nur ein voller Name mit Schnittstellen in verschiedenen Schichten — kein
  Befund, sondern eine Zeile im Hinweis des Kotlin-Textmodells, nie eine geratene Kante. —
  **Ausgang:** *entfallen*, gestrichen mit Begründung: so umgesetzt und belegt
  (`TestImplements_AmbiguityNotice`, Mutation R05); in d-migrate, belief-agent und open-iam 0-mal.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Die Regel „eine Mutation je Bedingung" (seit slice-237)
wurde angewandt und griff trotzdem zweimal zu kurz: Der erste Lauf deckte 19 Bedingungen, der Review
fand drei weitere ohne Mutation (Stern-Reihenfolge, Schicht vor Rolle, Entdopplung) und — weil die
Liste nur im Scratch lag — konnte nicht prüfen, welche Bedingungen gemeint waren; zwei Proben
kompilierten nicht und galten zunächst als „rot". Geschärft in `.claude/commands/slice.md`: die
Mutationen stehen **mit Namen und rotem Test in der Closure-Notiz** (unten), und eine Mutation, die
nicht kompiliert, ist keine Probe. Zweitens folgte der Code dem weiteren Wortlaut von [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md)
Punkt 6 statt dem Out-of-Scope des Lastenhefts (M-1); nach Source Precedence gilt das Lastenheft, und
die Abweichung steht jetzt als [ADR-0051](../../adr/0051-implements-nur-klassen.md) (Accepted mit
diesem Commit) statt nur in einer Commit-Message.

**Geliefert:** Regel `implements` nach [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015),
[ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkte 4–7 und
[ADR-0051](../../adr/0051-implements-nur-klassen.md) — Supertyp-Leser
(`internal/adapter/driven/extract/kotlin_types.go`), Regel und Auflösung
(`internal/hexagon/core/implements.go`), strikte Konfiguration, CLI; Spezifikation 0.46.0,
Benutzerhandbuch 1.53, READMEs; CHANGELOG seit slice-236.

**Belege:** `make gates` grün; Tabelle des Lesers 33 Fälle, Kern- und CLI-Tests. **Katalog der
Mutationen** (je am genannten Test rot): Leser M01 Umbruch erst nach dem ersten Eintrag · M02/M03
Komma vor/nach dem Umbruch · M04 `::class` · M05 Pfeil schließt nicht · M06 Typargumente nach dem
Typnamen · M07 Rumpf nach `where` mit Liste · M08 Umschließung · M09 `Companion` · M10 Ebene über `(`
· M11 Annotation im Eintrag · M12 Rumpf nach `where` ohne Liste · M13 Allman nach `where` · M14
Annotation mit Ziel · M15 unbalancierte Klammer · M16 Semikolon · M17 Umbruch-Ende nach `where` · M18
`where` nach der Liste — alle in `TestKotlinTypes_Table`; Auflösung und Regel R01 umschließende
Deklaration (`TestImplements_Nested`) · R02 Import entscheidet · R03 Stern-Import · R04 ausgeschrieben
(`TestImplements_Resolution`) · R05 Mehrdeutigkeit (`…_AmbiguityNotice`) · R06 Art · R07
`composition_root` · R08 Schichtname vor Rolle (`…_KindsRolesRootAmbiguity`) · R09 nur beurteilte
Dateien · R10 Schnittstelle erweitert · R11 Stern-Reihenfolge · R12 je Schnittstelle einmal
(`…_ContractConditions`) · R13/R14 erster bzw. letzter Eintrag (`…_AnyEntryJudges`). Gegenprobe: ohne
Block byte-gleich an d-migrate, open-iam, belief-agent; mit Block d-migrate 16 Befunde (zuvor 20, die
vier `interface … : …` entfallen nach [ADR-0051](../../adr/0051-implements-nur-klassen.md)), belief-agent 19 (Ports im Anwendungsbaum, echte
Schichtnamen), open-iam 0; keine Mehrdeutigkeit; der Reviewer verglich alte und neue Listen-Grammatik
an 6235 Deklarationen ohne Abweichung.

**Review:** [erster](../../../reviews/2026-12-01-slice-238-implements-regel.md) (3 MEDIUM),
[Delta](../../../reviews/2026-12-01-slice-238-implements-regel-delta.md) (1 MEDIUM),
[zweiter Delta](../../../reviews/2026-12-01-slice-238-implements-regel-delta2.md) (2 MEDIUM an
[ADR-0051](../../adr/0051-implements-nur-klassen.md)) — alle behoben; offen bleibt als benannte Grenze die transitive Herkunft ([ADR-0051](../../adr/0051-implements-nur-klassen.md)
§Konsequenzen) und I-1/I-2 (`by`-Lambda als Rumpf benannt; `--print-config` zeigt den Block nicht).

**Was hat funktioniert:** die Gegenprobe mit echten Schichtnamen — der Exit 2 bei belief-agent war der
Vertrag (keine Schicht mit Rolle `adapter`), kein Fehler.

**Was ging anders als geplant:** drei Review-Runden; eine Folge-ADR; die DoD nannte eine Kennung je
Eintrag, die der Vertrag ausschließt (Plan-Änderung vor dem Code).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-238`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (2×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-238.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (2×) und `BEO-HARNESS/composition-root-ohne-sub-area`
(2×); neu `BEO-SPEC/adr-weiter-als-lastenheft` (1×).

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓; Handbuch und READMEs), `SPEC` (Achsen 1, 2, 3 ✓; Spezifikation 0.46.0 nach dem
Review). **`internal/cli/`** (Verdrahtung der Befunde) hat in der Modus-Deklaration keine Zeile —
`BEO-HARNESS/composition-root-ohne-sub-area`, zweites Auftreten (Review slice-238 L-5).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(2×) — die Umsetzung misst den Lexik-Vertrag aus dem Anforderungs-Slice an Fixtures je Sprache;
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
