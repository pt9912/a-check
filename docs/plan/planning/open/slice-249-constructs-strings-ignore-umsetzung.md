# slice-249 — `constructs` nimmt Zeichenketten aus: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #23; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak); [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) (aus slice-234).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-02.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `constructs`-Eintrag mit `strings: ignore` blendet in Kotlin- (Lexer von `shapes`) und
Go-Dateien (`go/scanner`) Zeichenketten vor dem Abgleich aus, wie
[ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) es festlegt; in anderen Sprachen und
nicht zerlegbaren Dateien steht jeder Treffer, der ein Befund wird, im neuen Hinweis. Ohne den
Schalter bleibt die Ausgabe byte-gleich.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Bestand bleibt bewusst stehen:* slice-234 liefert ihn.
- **`forbidden_constructs` und `shapes`.** *Ein anderer Vorgang*: das Issue fragt nur `constructs`
  an.

## 2. Definition of Done

- [ ] Schalter dekodiert (fail-closed), Zeichenketten in Kotlin und Go ausgeblendet, die übrigen Fälle
      im Hinweis; die Beispieltabelle der ADR als Testtabelle (Mutation je Bedingung).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/` | update / neu | Ausblenden für Kotlin (Lexer mit Positionen und Vorlagen-Grenzen) und Go; Form am Treffer |
| `internal/adapter/driven/config/config.go` | update | Schalter am `constructs`-Eintrag |
| `internal/hexagon/core/`, `internal/cli/cli.go` | update | Fundstellen mit Form für Befund-Treffer; neuer Hinweis |
| Tests, Doku | update | Beispieltabelle der ADR als Testtabelle; Benutzerhandbuch (heute: Zeichenketten in allen Sprachen Grenze) |

## 4. Trigger

**Start** (`open` → `next`): slice-234 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: der Umbau des Kotlin-Lexers (Positionen, Vorlagen-Grenzen, `$name`) ändert
  eine Ausgabe von `shapes`, `build_edges` oder dem Kotlin-Textmodell — dann zuerst der Lexer als
  eigener Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Eine falsch erkannte Zeichenkette verschluckt Code** — ein Verstoß würde still grün. Die
  Testtabelle trägt die Formen, an denen die Erkennung kippen kann (Kotlin-Vorlagen, Zeichenketten in
  Vorlagen, `$$`, `\$`, Go-Roh-Zeichenketten über Zeilen). — **Ausgang:** wird bei Closure gesetzt.
- **Der Lexer von `shapes` hat vier Nutzer;** sein Umbau darf die Ausgabe der anderen drei nicht
  ändern (Gegenprobe byte-gleich). — **Ausgang:** wird bei Closure gesetzt.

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
