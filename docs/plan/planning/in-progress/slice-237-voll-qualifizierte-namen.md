# slice-237 — Voll qualifizierte Namen als Kante: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #20; die Anforderung und ADR aus slice-236.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Mit dem Schalter aus slice-236 wird `val repo: dev.example.adapters.persistence.JdbcOrderRepository?`
in Kotlin zu einer Kante wie ein Import — mit Befund
`core-impurity` am Beispiel aus #20; was die Heuristik nicht greift, steht im Hinweis des Kotlin-Textmodells.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Supertypen und `implements`.** *Ein Folge-Slice übernimmt es:* slice-238.
- **Andere Sprachen, auch Java.** *Bestand bleibt bewusst stehen*: der Vertrag ([ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 1) beschränkt sich auf Kotlin.

## 2. Definition of Done

- [x] Schalter dekodiert (fail-closed); ohne ihn byte-gleich zu heute (Test).
- [x] Extraktion außerhalb von Kommentaren und Zeichenketten, Kanten-Zeile gleich der des
      Befunds; Hinweis des Kotlin-Textmodells für den Umbruch — belegt durch eine Testtabelle aus jeder
      Form von [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 2–3 und jedem Randfall der
      Review-Reports zu slice-236 (Eingabe → Kanten/Hinweis), Mutationsprobe am Befund und Gegenprobe an
      d-migrate und open-iam (Probe `B5Umbruch.kt`).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/kotlin_names.go` | neu | Namens-Leser auf dem Lexer von `shapes` |
| `internal/adapter/driven/extract/extract.go` | update | Namen neben den Importen, Import zuerst |
| `internal/adapter/driven/config/config.go` | update | Schalter (fail-closed) |
| `internal/hexagon/core/model.go` | update | Schalter, Fundstellen je Datei, `tech`-Abfrage |
| `internal/cli/cli.go` | update | Hinweis des Kotlin-Textmodells |
| Tests, Benutzerhandbuch, READMEs | update | Testtabelle, Fixture aus #20 |

*Nachgezogen nach dem Review (L-4): die Tabelle nannte beim Anlegen nur Extraktion und Konfiguration.*

## 4. Trigger

**Start** (`open` → `next`): slice-236 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Rauschen auf einem realen Kotlin-Baum über dem, was die ADR erwartet
  — dann zurück an die Anforderung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Doppelte Kante:** ein Name ist importiert **und** voll qualifiziert geschrieben — ein Befund
  je Zeile, nicht zwei für dieselbe Kante auf derselben Zeile (Test). — **Ausgang:** *entfallen*, gestrichen mit Begründung: der Import steht vor den Namen, und `dedupeSort` behält das erste Vorkommen — `TestQualifiedNames_ImportWins` zeigt einen Befund an der Import-Zeile, und die Mutation „Namen zuerst" wird dort rot.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Die Testtabelle — die Regel aus slice-236, hier zum ersten
Mal angewandt — trug den Kommentar „jede Form und jeder Randfall", und der Review fand zwei
Bedingungen des Lesers, deren Entfernen **keinen** Test rot machte (`isBreak` ohne Zeilenumbruch, die
Ziffer-Regel), dazu sieben fehlende Formen. Eine Tabelle, die aus dem Vertrag geschrieben ist, deckt
die Formen, an die der Schreiber gedacht hat; ob sie jede **Bedingung des Codes** trägt, zeigt erst
eine Mutation je Bedingung. Geschärft ist die Regel in `.claude/commands/slice.md`: die Testtabelle
eines Grammatik-Vertrags gilt erst als vollständig, wenn das Entfernen jeder Bedingung des Lesers
einen Fall rot macht. Kein Sensor: welche Zeile eine „Bedingung" ist, ist ein Urteil, und ein
Mutations-Werkzeug wäre ein eigener Vorgang.

**Geliefert:** `qualified_names: [kotlin]` nach [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003)
und [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkte 1–3 und 7 —
`internal/adapter/driven/extract/kotlin_names.go`, Einbindung in `fileImports`, Konfiguration
fail-closed, Hinweis des Kotlin-Textmodells; Benutzerhandbuch 1.52, READMEs. Der CHANGELOG-Eintrag
steht seit slice-236 in `[Unreleased]`.

**Belege:** `make gates` grün (Coverage 96,2 %); Testtabelle mit 37 Fällen; fünf Mutationsproben je
am benannten Test rot (Import-Vorrang, Typ-Bedingung, `isBreak` ohne Umbruch, Ziffer-Regel,
Hinweis-Reihenfolge). Gegenprobe: d-migrate, open-iam und belief-agent mit Schalter 0 Befunde (die
rund 260 Namen in d-migrate liegen auf erlaubten Kanten), ein eingebauter Verstoß in d-migrate wird
`core-impurity`; die Proben des Anfragenden in open-iam: B1 Befund, B5 Hinweis, B2–B4 und B6 still.
Der Reviewer maß dazu an vier Bäumen: ohne Schalter byte-gleich zum Elternstand.

**Review:** [Report](../../../reviews/2026-12-01-slice-237-voll-qualifizierte-namen.md) — kein HIGH;
M-1 (Tabelle unvollständig, zwei Mutationen überlebten) und L-1…L-4 behoben; I-1/I-2 sind Bestand
und Vertrag (je 0-mal gemessen); I-3 (`--print-config` zeigt den Schalter nicht, wie `cycles`) bleibt
ohne Vertrag.

**Was hat funktioniert:** die Testtabelle aus den fünf Review-Reports von slice-236 — die Umsetzung
lief beim ersten Testlauf grün, weil der Vertrag die Randfälle schon trug.

**Was ging anders als geplant:** zwei Testerwartungen waren falsch, nicht der Code (Summenzeile
immer auf stderr; ein `tech`-Name in der Domäne ist `core-impurity` wie sein Import); die
Rückführungs-Bedingung (Rauschen) trat nicht ein.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-237`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (1×, neu).

**Beobachtungs-Register (`../observations/`):** neu `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(1×) und `BEO-HARNESS/composition-root-ohne-sub-area` (1×, §8).

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓). **`internal/cli/`** (Composition Root, hier der neue Hinweis) steht in der
Modus-Deklaration von `harness/conventions.md` in **keiner** Zeile — auch die Vorgänger mit
CLI-Änderungen (slice-239, slice-241) ordneten es keiner Sub-Area zu. Benannt als Beobachtung
`BEO-HARNESS/composition-root-ohne-sub-area` (Review slice-237 L-4), nicht still einer Zeile zugeschlagen.

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(2×) — die Umsetzung misst den Lexik-Vertrag aus dem Anforderungs-Slice an Fixtures je Sprache;
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
