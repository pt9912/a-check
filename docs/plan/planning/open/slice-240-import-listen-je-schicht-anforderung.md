# slice-240 — Import-Listen je Schicht: Anforderung und Folge-ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #16; [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) (`forbidden_constructs`), [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) (Abgrenzung); [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) (Auswertung nur an `port`).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für zwei Listen je Schicht: (a) `forbidden_constructs` wirkt an
**jeder** Rolle, nicht nur an `port` (Blacklist); (b) `allowed_imports: {<schicht>: [muster…]}`
macht jeden anderen Import der Schicht zum Befund `import-unlisted` (Allowlist, fail-closed).
Beides ist opt-in durch die Konfiguration selbst: ein `forbidden_constructs`-Eintrag außerhalb
`port` bricht heute mit Exit 2 ab, ändert also keine heute gültige Konfiguration
(Maintainer-Entscheid 2026-12-01).

**Zu entscheiden (mit Begründung in der Folge-ADR):** Befundname außerhalb `port` (bleibt es
`port-impurity` an Ports, und welcher Name gilt an anderen Rollen); was Punkt 2 aus
[ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) ersetzt und was bleibt (Punkt 1, 3,
4 gelten weiter); ob `allowed_imports` Importe **in eigene Schichten** mitzählt oder nur
repo-externe; Muster-Form (`substring`/`regex` wie `tech`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-241.
- **Voll qualifizierte Namen in der Allowlist.** *Ein Folge-Slice übernimmt es:* slice-237 macht
  sie zu Kanten; die Allowlist sieht danach dieselben Kanten wie jede andere Regel, ohne eigenen
  Mechanismus — die Anforderung hier legt das so fest.

## 2. Definition of Done

- [ ] Lastenheft: Änderung an [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity)
      (jede Rolle) und neue Anforderung `allowed_imports` — je drei Pfade plus Out-of-Scope,
      Versions-Bump, Historie.
- [ ] Folge-ADR mit `Supersedes` für Punkt 2 aus [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md),
      Index-Eintrag.
- [ ] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | eine geänderte, eine neue AC |
| ADR, Index | neu / update | Folge-ADR |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

## 4. Trigger

**Start** (`open` → `next`): slice-239 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Blacklist und Allowlist brauchen getrennte ADRs.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Allowlist meldet Rauschen** für Standardtypen (`kotlin.`, `java.lang.`, Go-Standardpakete):
  die Anforderung misst an einem realen Baum, wie lang eine brauchbare Liste wird
  (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 2×: Messung an zwei Sprachen). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
