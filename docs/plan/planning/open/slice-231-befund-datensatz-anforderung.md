# slice-231 — Befund als Datensatz: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** geplant — Zeile *Gradle-Konsument: Ideen (#13, #17, #18)* unter *Nächste Wellen* der
[Roadmap](../in-progress/roadmap.md); eine Welle-Datei entsteht erst bei der Eröffnung.

**Bezug:** GitHub-Issues #18, #17; [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes) (Ausgabe, Exit-Codes), [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) (Schema).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Ausgabeformen), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Befund-Felder) — alle drei werden hier geschärft.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht, was ein Befund trägt und wie er ausgegeben wird: je Befund Regel,
Datei, Zeile, Quell- und Zielschicht, Symbol bzw. Muster, eine konfigurierbare Regel-ID (#18), und
ein maschinenlesbarer Bericht in JSON und JUnit XML (#17). Lastenheft, ADR und Spezifikation; Code
folgt in slice-232 und slice-233. Der getroffene Text in der Meldung (#22) liegt in slice-248.

**Zu entscheiden (der Implementer entscheidet mit Begründung in der ADR):**

1. **Klartext ohne neue Konfiguration:** bleibt die Zeile `pfad:zeile: regel: meldung`
   wortgleich, oder bekommt jede Zeile Quell-/Zielschicht? Vorschlag: wortgleich; Regel-ID und
   Schichten erscheinen im Klartext erst, wenn `rule_ids` konfiguriert ist — #18 verlangt selbst „ohne Konfiguration bleibt alles wie
   heute".
2. **Form von `rule_ids`:** Liste `{from, to, id}` über Schicht **oder** Rolle; Vorrang bei
   mehreren Treffern (Schicht vor Rolle, sonst Deklarationsreihenfolge); `id:` an `tech`-,
   `constructs`- und `shapes`-Einträgen.
3. **Bericht:** `--format text|json|junit`, stdout; JSON mit Schema-Version, Befunden, Prüfmenge
   (Dateien, Kanten, Schichten) und Hinweisen als eigene Einträge; JUnit je Regel ein Testfall,
   je Befund ein `failure`. Exit-Code unverändert 0/1/2.
4. **Was „Zielschicht" bei Regeln ohne Zielschicht heißt** (`construct-leak`, `shapes`,
   `tech-leak` auf ein Fremdpaket): leeres Feld, nie ein erfundener Name.
5. **Text aus fremden Quelldateien im Bericht** (aus slice-248): `construct-leak` nennt jetzt den
   getroffenen Text; die Meldung bringt ihn mit `oneLine` auf eine Zeile (nur `\`, LF, CR), ein Tab, ein
   ESC oder ungültiges UTF-8 steht roh darin. Ein JSON- oder JUnit-Bericht muss sie selbst escapen —
   die Form des Treffers (eigenes Feld, Länge) gehört hierher, nicht in die Meldung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-232 (Felder, IDs) und slice-233 (Formate) setzen um.
- **Weitere Formate** (SARIF, Checkstyle). *Ein anderer Vorgang*: belegt ist der Wunsch nach JSON
  und JUnit; ein drittes Format kommt mit seinem Konsumenten.
- **Ein Schreib-Ziel** (`--output datei`). *Bestand bleibt bewusst stehen*: a-check schreibt nie
  ins geprüfte Repo ([AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); stdout
  genügt jeder CI.

## 2. Definition of Done

- [ ] Lastenheft: neue Anforderung für Regel-IDs und Befund-Felder, neue Anforderung für den
      maschinenlesbaren Bericht — je drei Pfade plus Out-of-Scope, Versions-Bump, Historie.
- [ ] ADR „Befund als Datensatz" mit Index-Eintrag — gelesen gegen den **bestehenden
      Ausgabecode** (`internal/cli/cli.go`, `internal/adapter/driven/report/`), nicht nur gegen
      die Issues.
- [ ] Spezifikation geschärft (Felder, JSON-Schema, JUnit-Abbildung, `rule_ids`-Schema) und
      CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | zwei neue AC, eine geänderte |
| `docs/plan/adr/0046-…md`, `docs/plan/adr/README.md` | neu / update | Befund als Datensatz |
| `spec/spezifikation.md` | update | Felder, Formate, Schema |
| `CHANGELOG.md` | update | Vertragsänderung in `[Unreleased]` |

Vor dem Schreiben gelesen: wie `cli.go` heute Befunde sortiert, zählt und zusammenfasst, welche
Hinweise auf stderr stehen, und welche Felder `core.Finding` schon trägt.

## 4. Trigger

**Start** (`next` → `in-progress`): Welle eröffnet, WIP-Limit frei.

**Rückführung 2026-12-01 (`in-progress` → `open`), eingetreten:** GitHub-Issue #25 (Priorisierung
aus Nutzersicht) stuft #17 und #18 als „derzeit nicht nötig“ ein und #22 als *Nice to have*; der
Maintainer hat die Welle danach in drei Wellen geschnitten. Die Priorität ist damit offen. Der
Entwurf (Lastenheft 0.32.0, die ADR „Befund als Datensatz“, Spezifikation 0.42.0) liegt in Commit `a601795` und ist mit
`d847dc6` zurückgenommen; der Review dazu wurde vor seinem Bericht angehalten. **#22 verlässt diesen
Slice** und hat mit slice-248 einen eigenen. Der Slice ist auf #17/#18 zugeschnitten (Closure der
welle-19, 2026-12-02); wird die Ideen-Welle eröffnet, setzt er beim Entwurf aus `a601795` an.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Regel-IDs und Berichtsformate lassen sich nicht in einer ADR
  entscheiden, ohne dass sie einander bedingen — dann in zwei Anforderungs-Slices teilen.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Ausgabe ohne Ausgabecode festgelegt** (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  2×): ein dritter Beleg ist eine Lücke. Gegenmaßnahme: die ADR zitiert für jede Zeilenform die
  Stelle, die sie heute erzeugt. — **Ausgang:** wird bei Closure gesetzt.
- **Vertrag an einem Konsumenten belegt** (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 2×):
  die Felder werden zusätzlich gegen a-checks eigenen Lauf und einen Nicht-Kotlin-Konsumenten
  geprüft. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): drei `SPEC`-Einträge stehen bei 2×
und treffen genau diese Art Slice — `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`.
Ein dritter Beleg aus diesem Slice macht den Eintrag zur Lücke mit eigenem Folge-Slice; §6 führt
die Gegenmaßnahme als Risiko.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
