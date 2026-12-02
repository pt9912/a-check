# slice-234 — `constructs` nimmt Zeichenketten aus (Opt-in): Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #23; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak); [ADR-0034](../../adr/0034-stripcomments-string-literale.md) (Kommentar-Strip überspringt Zeichenketten). Neu: [ADR-0053](../../adr/0053-constructs-zeichenketten-kotlin.md) (Proposed).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) (Quell-Vorbereitung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht: ein `constructs`-Eintrag mit `strings: ignore` meldet keinen Treffer,
der ganz in einem Zeichenketten-Literal liegt; ohne den Schalter bleibt das Verhalten wie heute. Was
die Heuristik nicht sicher als Zeichenkette erkennt, steht im Grenz-Hinweis. Die ADR legt die
Erkennung je Sprache fest, mit Beispieltabelle.

**Zuschnitt auf Kotlin** (2026-12-02, Entscheidung mit Begründung in [ADR-0053](../../adr/0053-constructs-zeichenketten-kotlin.md)): der Schalter wirkt nur in Kotlin, dem einzigen Bedarf (#23, open-iam); jede andere Sprache bräuchte einen eigenen Lexer und wird im Hinweis offen ausgewiesen. Die DoD-Zeile „gegengeprobt an den Literal-Regeln jeder unterstützten Sprache“ gilt damit für Kotlin — gemessen: der Lexer zerlegt jede gescannte Kotlin-Datei von d-migrate (2788) und open-iam (220).

**Plan-Änderung** (2026-12-02, die Rückführung aus §4 trat ein): Die heutige Erkennung
(`copyLiteral`) kennt ein Anführungszeichen, `\`-Escape und den Backtick — keine Rohstrings
(`"""`), keine Vorlagen (`${…}`), keine Textblöcke, kein C#-Verbatim, keine Python-Dreifach-Anführung
(Python wird gar nicht vorbereitet), und ein `'` als Rust-Lifetime öffnet dort eine Zeichenkette.
Das ist je Sprache mehr als ein Sonderfall; Anforderung und Umsetzung sind deshalb getrennt — die
Umsetzung trägt slice-249.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ein Default-Wechsel** (Zeichenketten immer ausnehmen). *Bestand bleibt bewusst stehen*: ein
  Muster, das heute in einem String trifft, wäre danach still grün (Welle §1, Leitplanke).
- **Code.** *Ein Folge-Slice übernimmt es:* slice-249.
- **`forbidden_constructs` und `shapes`.** *Ein anderer Vorgang*: das Issue fragt nur
  `constructs` an; `shapes` hat eigene Zeichenketten-Regeln
  ([AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012)).

## 2. Definition of Done

- [ ] Anforderung (Änderung an [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak),
      drei Pfade, Versions-Bump) und ADR zur Zeichenketten-Erkennung in Kotlin mit Beispieltabelle —
      gegengeprobt an den Literal-Regeln von Kotlin (Rohstrings, `$`-Präfix, `${…}`- und `$name`-Vorlagen,
      Zeichen-Literale, Backtick-Bezeichner) und an zwei Konsumenten; die übrigen Sprachen offen
      ausgewiesen.
- [ ] Spezifikation geschärft (Beispieltabelle je Sprache) und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md`, ADR, Index | update / neu | Vertrag |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Erkennung je Sprache, Beispieltabelle |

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
  aus (im Zweifel melden), und jede Sprache bekommt eine Gegenprobe gegen ihre Literal-Regeln
  (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, 2×). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (1, 2, 3 ✓), `ADAPT`
(2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(2×) trifft diesen Slice direkt — er schreibt einen Lexik-Vertrag; ein dritter Beleg wäre eine
Lücke mit eigenem Folge-Slice. `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) und
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) ebenso berührt; §6 führt die
Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
