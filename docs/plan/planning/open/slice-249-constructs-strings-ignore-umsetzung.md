# slice-249 — `constructs` nimmt Zeichenketten aus: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #23; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak); die Anforderung und ADR aus slice-234.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** —

**Autor:** Claude. **Datum:** 2026-12-02.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `constructs`-Eintrag mit dem Schalter aus slice-234 meldet keinen Treffer, der ganz in
einem Zeichenketten-Literal liegt; die Erkennung je Sprache folgt der ADR aus slice-234, und was sie
nicht sicher erkennt, steht im Grenz-Hinweis. Ohne den Schalter bleibt die Ausgabe byte-gleich.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Bestand bleibt bewusst stehen:* slice-234 liefert ihn.
- **`forbidden_constructs` und `shapes`.** *Ein anderer Vorgang*: das Issue fragt nur `constructs`
  an.

## 2. Definition of Done

- [ ] Schalter dekodiert (fail-closed), Treffer in Zeichenketten ausgenommen, Grenzfälle im
      Grenz-Hinweis; Testtabelle je Sprache aus der Beispieltabelle der ADR (Mutation je Bedingung).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/` | update / neu | Literal-Bereiche je Sprache nach der ADR |
| `internal/adapter/driven/config/config.go` | update | Schalter am `constructs`-Eintrag |
| `internal/hexagon/core/rules.go` | update | Treffer gegen Literal-Bereiche prüfen |
| Tests, Doku | update | Beispieltabelle der ADR als Testtabelle |

## 4. Trigger

**Start** (`open` → `next`): slice-234 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: eine Sprache braucht einen eigenen Lexer — dann diese Sprache als
  eigener Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Eine falsch erkannte Zeichenkette verschluckt Code** — ein Verstoß würde still grün. Die
  Testtabelle trägt je Sprache die Formen, an denen die Erkennung kippen kann (Rust-Lifetime `'a`,
  Kotlin-Vorlage `${…}`). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `KERN` (Achsen 1, 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-02): `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(2×, verkörpert) — der Schalter liegt an einem bestehenden Eintrag; `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(2×) — Mutation je Bedingung; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
