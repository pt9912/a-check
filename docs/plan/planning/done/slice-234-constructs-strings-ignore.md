# slice-234 — `constructs` nimmt Zeichenketten aus (Opt-in): Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #23; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak); [ADR-0034](../../adr/0034-stripcomments-string-literale.md) (Kommentar-Strip überspringt Zeichenketten). Neu: [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) (Proposed).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Quell-Vorbereitung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht: ein `constructs`-Eintrag mit `strings: ignore` blendet in Kotlin- und
Go-Dateien Zeichenketten vor dem Abgleich aus; ohne den Schalter bleibt das Verhalten wie heute. Wo
der Schalter nicht wirkt (andere Sprachen, nicht zerlegbare Dateien), steht der Treffer, der ein Befund
wird, in einem eigenen Hinweis. Die ADR legt die Zerlegung je Sprache fest, mit Beispieltabelle.

**Plan-Änderungen vor dem Code** (2026-12-02):

- **Anforderung und Umsetzung getrennt.** Die Rückführung aus §4 (`in-progress` → `next`) wurde
  nicht gefahren; ihr Anlass trat ein, und statt den Slice zurückzugeben, trägt er nur noch Vertrag
  und ADR, die Umsetzung slice-249. Anlass: die heutige Erkennung (`copyLiteral`) kennt ein
  Anführungszeichen, `\`-Escape und den Backtick — keine Rohstrings (`"""`), keine Vorlagen
  (`${…}`), keine Textblöcke, kein C#-Verbatim, keine Python-Dreifach-Anführung, und ein `'` als
  Rust-Lifetime öffnet dort eine Zeichenkette.
- **Zuschnitt auf Kotlin und Go** (Begründung in
  [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md)): nur für sie gibt es einen echten,
  fail-closed Zerleger ohne neue Abhängigkeit — den Lexer von `shapes` und `go/scanner` (Go:
  Maintainer-Wort 2026-12-02). Gemessen zerlegt der Kotlin-Lexer jede `.kt`/`.kts`-Datei von
  d-migrate (2839) und open-iam (357), `go/scanner` jede Go-Datei von d-check (182), pg-change-feed
  (358) und m-trace (236). Die übrigen sechs Sprachen weist der Hinweis offen aus.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ein Default-Wechsel** (Zeichenketten immer ausnehmen). *Bestand bleibt bewusst stehen*: ein
  Muster, das heute in einem String trifft, wäre danach still grün (Welle §1, Leitplanke).
- **Code.** *Ein Folge-Slice übernimmt es:* slice-249.
- **`forbidden_constructs` und `shapes`.** *Ein anderer Vorgang*: das Issue fragt nur
  `constructs` an; `shapes` hat eigene Zeichenketten-Regeln
  ([AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012)).

## 2. Definition of Done

- [x] Anforderung (Änderung an [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
      drei Pfade, Versions-Bump) und ADR zur Zeichenketten-Erkennung in Kotlin und Go mit
      Beispieltabelle — gegengeprobt an den Literal-Regeln beider Sprachen (Kotlin: Rohstrings,
      `$`-Präfix, `${…}`- und `$name`-Vorlagen, Zeichen-Literale, Backtick-Bezeichner; Go:
      interpretierte und Roh-Zeichenketten, Zeichen-Literale) und an je zwei Konsumenten; die übrigen
      Sprachen offen ausgewiesen.
- [x] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md`, ADR, Index | update / neu | Vertrag |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Zerlegung für Kotlin und Go, Hinweis |

## 4. Trigger

**Start** (`open` → `next`): slice-243 liegt in `done/` — letzter Slice der Welle (#25: #23 zuletzt unter *Wichtig*).

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die Literal-Erkennung braucht je Sprache mehr als eine Zeile
  Sonderfall — dann Anforderung und Umsetzung trennen.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Fehlrichtung der Lexik:** eine falsch erkannte Zeichenkette verschluckt Code, ein Verstoß
  wird still grün. Die ADR richtet sich an der Leitplanke von [ADR-0034](../../adr/0034-stripcomments-string-literale.md)
  aus (im Zweifel melden), und jede Sprache, in der der Schalter wirkt, bekommt eine Gegenprobe gegen
  ihre Literal-Regeln (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, 5×, verkörpert). — **Ausgang:**
  *entfallen*, gestrichen mit Begründung: für den Vertrag gegengeprobt — zwei Reviews fanden keine Form,
  in der Code verschluckt würde, und keine falsche Tabellenzeile; die Kotlin- und Go-Lexik ist an der
  Sprachspezifikation und an je zwei Konsumenten gemessen. Das Risiko der Umsetzung führt slice-249 §6
  als eigenes.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Der Delta-Review fand drei Zeilen der Beispieltabelle, die
reale Konsumenten-Zeilen zitierten, deren Ergebnis aber nicht von der Bedingung abhing, die sie belegen
sollten — keine Mutation hätte die daraus gemachte Testtabelle rot gemacht (N-2). Dritter Beleg für
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`, eine Stufe früher als bisher. Geschärft in
`.claude/commands/slice.md`: schon jede Zeile der Beispieltabelle ist so gewählt, dass eine falsche
Lesart ihr Ergebnis ändert.

**Geliefert:** [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)
erweitert (Lastenheft 0.37.0), [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md)
(Accepted mit diesem Commit, löst in [ADR-0027](../../adr/0027-constructs-roh-text-monopol.md) die
Zeichenketten-Grenze für `strings: ignore` ab), Spezifikation 0.49.0, CHANGELOG; slice-249 und der
Welle-Plan auf Kotlin und Go nachgezogen.

**Belege:** `make gates` grün. Gegenprobe Kotlin: der Lexer zerlegt jede `.kt`/`.kts`-Datei von
d-migrate (2839) und open-iam (357), das Instrument rot an einer offenen Zeichenkette. Gegenprobe Go
in Docker mit dem Toolchain-Image: `go/scanner` zerlegt jede Go-Datei von d-check, pg-change-feed und
m-trace (im Scan 70, 358, 125), rot an vier Fehlerarten. Wirkung an den Konsumenten: open-iam (9
`constructs`-Einträge) unverändert 0 Befunde; ci-runners verlöre mit dem Schalter seine 21
Import-Treffer — als Konsequenz benannt.

**Review:** [erster](../../../reviews/2026-12-02-slice-234-constructs-strings-ignore-anforderung.md)
(1 HIGH, 6 MEDIUM, 7 LOW), [Delta](../../../reviews/2026-12-02-slice-234-constructs-strings-ignore-anforderung-delta.md)
(3 MEDIUM, 4 LOW) — alle behoben; F-17/F-18 und N-8 (Hinweise an die Umsetzung: Positionen im Lexer,
Wagenrücklauf in Go-Roh-Zeichenketten, `//line`, Handbuch) übernimmt slice-249.

**Was hat funktioniert:** die Messung vor dem Vertrag — sie zeigte, dass der Kommentar-Entferner nicht
trägt, und dass Vorlagen so häufig sind, dass der Schalter ohne ihre Unterscheidung wirkungslos wäre.

**Was ging anders als geplant:** Anforderung und Umsetzung getrennt (slice-249); Zuschnitt auf Kotlin,
dann Go dazu (Maintainer-Frage nach Bibliotheken); [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) vor `Accepted` umbenannt.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-234`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (3×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-234.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (3×, Stand verkörpert).

**Folge-Slices:** slice-249 (Umsetzung, schon in der Welle).

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (1, 2, 3 ✓), `ADAPT`
(2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-02): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(5×, verkörpert in `.claude/commands/slice.md`) trifft diesen Slice direkt — er schreibt einen
Lexik-Vertrag; die verkörperte Regel verlangt Gegenprobe an der Sprache und zwei Konsumenten. `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) und
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) ebenso berührt; §6 führt die
Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
