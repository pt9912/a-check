# slice-237 — Voll qualifizierte Namen als Kante: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #20; die Anforderung und ADR aus slice-236.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Mit dem Schalter aus slice-236 wird `val repo: dev.example.adapters.persistence.JdbcOrderRepository?`
in Kotlin zu einer Kante wie ein Import — mit Befund
`core-impurity` am Beispiel aus #20; was die Heuristik nicht greift, steht im Hinweis des Kotlin-Textmodells.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Supertypen und `implements`.** *Ein Folge-Slice übernimmt es:* slice-238.
- **Andere Sprachen, auch Java.** *Bestand bleibt bewusst stehen*: der Vertrag ([ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 1) beschränkt sich auf Kotlin.

## 2. Definition of Done

- [ ] Schalter dekodiert (fail-closed); ohne ihn byte-gleich zu heute (Test).
- [ ] Extraktion außerhalb von Kommentaren und Zeichenketten, Kanten-Zeile gleich der des
      Befunds; Hinweis des Kotlin-Textmodells für den Umbruch — belegt durch eine Testtabelle aus jeder
      Form von [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 2–3 und jedem Randfall der
      Review-Reports zu slice-236 (Eingabe → Kanten/Hinweis), Mutationsprobe am Befund und Gegenprobe an
      d-migrate und open-iam (Probe `B5Umbruch.kt`).
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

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
  je Zeile, nicht zwei für dieselbe Kante auf derselben Zeile (Test). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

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
