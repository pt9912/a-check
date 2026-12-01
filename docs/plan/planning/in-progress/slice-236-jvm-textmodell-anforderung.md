# slice-236 — JVM-Textmodell: Anforderung und ADR (voll qualifizierte Namen, Supertypen)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issues #20, #19; [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015), [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md); [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion); [ADR-0002](../../adr/0002-text-heuristische-extraktion.md) (Text-Heuristik).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Plan-Änderung 2026-12-01 (beim Schreiben des Vertrags):** Java entfällt — der Kotlin-Lexer verschluckte
Java-Code hinter `/* /* */`; begründet in [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 1.

**Ziel:** Der Vertrag steht für zwei Erweiterungen des Textmodells in Kotlin: (a) voll
qualifizierte Namen ohne `import` zählen als Kante, wenn der Schalter gesetzt ist (#20); (b) der
Deklarationsindex kennt Art (`interface`/`class`/`object`/`enum`) und Supertypen, und eine
Regel `implements` meldet „Schicht X implementiert eine Schnittstelle aus Schicht Y" (#19).

**Zu entscheiden (mit Begründung in der ADR):** Schlüsselname und Ort des Schalters
(`extract.qualified_names` je Sprache); welche Tokenfolgen zählen (unter `package_base` oder auf
ein `tech`-Muster); Behandlung von Umbruch, Alias, generischen Argumenten, Annotationen;
Supertyp-Grammatik (Kotlin `: A, B()`) inklusive Kotlin-Delegation
`by`; Form der `implements`-Regel (`iface_layer`, `impl_layer` als Schicht oder Rolle, `id`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Typauflösung** („ruft auf", inferierte Typen, `java.lang.*`). *Bestand bleibt bewusst
  stehen*: Welle §6, Grenze der Text-Heuristik.
- **Code.** *Schicht-Abgrenzung*: slice-237 und slice-238 setzen um.

## 2. Definition of Done

- [ ] Lastenheft: Änderung an [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)
      (voll qualifizierte Namen, opt-in) und neue Regel-Anforderung `implements` — je drei Pfade
      plus Out-of-Scope, Versions-Bump, Historie.
- [ ] ADR „JVM-Textmodell: Namen und Supertypen" mit Index-Eintrag — die Token-Grammatik
      gegengeprobt an der Kotlin-Sprachspezifikation (Bezeichner mit Backticks,
      Unicode-Bezeichner, Paketnamen mit Schlüsselwörtern), nicht aus dem Gedächtnis.
- [ ] Spezifikation geschärft (Extraktion, Regel, Schema) und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | eine geänderte, eine neue AC |
| ADR, Index | neu / update | Textmodell |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

Vor dem Schreiben gelesen: `internal/adapter/driven/extract/kotlin_split.go` (der vorhandene
Deklarationsindex) und der Grenz-Hinweis aus [ADR-0031](../../adr/0031-heuristik-grenzen-diagnose.md).

## 4. Trigger

**Start** (`open` → `next`): slice-241 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die beiden Hälften teilen keinen Mechanismus — dann zwei
  Anforderungs-Slices.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Lexik-Vertrag aus dem Gedächtnis** (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, 2×):
  Gegenmaßnahme siehe DoD. — **Ausgang:** wird bei Closure gesetzt.
- **Rauschen bei voll qualifizierten Namen:** `a.b.C` trifft auch Ausdrücke (`order.items.Size`).
  Der Schalter zählt nur Folgen, die unter `package_base` auflösen oder ein `tech`-Muster
  treffen; die ADR misst das an einem realen Kotlin-Baum. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01, nachgezogen nach dem Review):
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (4×, verkörpert in `.claude/commands/slice.md` und im
Reviewer-Skill) trifft diesen Slice direkt; `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) ebenso.
§6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
