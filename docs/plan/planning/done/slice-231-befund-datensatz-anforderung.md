# slice-231 — Befund als Datensatz: Anforderung und ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-21 — [Welle-Plan](../welle-21-befund-datensatz-und-bericht.md).

**Bezug:** GitHub-Issues #18, #17; [AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003) und [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005) (hier neu), [AC-FA-CLI-001](../../../../spec/lastenheft.md#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes) (Ausgabe, Exit-Codes), [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) (Schema).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) (Ausgabeformen), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) (Schema), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Befund-Felder) — alle drei werden hier geschärft.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-31: slice-231 umsetzen).

**Autor:** Claude. **Datum:** 2026-12-01, auf den Stand von `v0.27.0` gebracht 2026-12-31.

**Lerneintrag — Form:** geschärfte Regel.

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
6. **`--format` hinter dem Pfad:** `a-check /src --format json` übergeht den Schalter heute still
   und druckte Klartext (gemessen an `v0.27.0` mit einem beliebigen Schalter).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-232 (Felder, IDs) und slice-233 (Formate) setzen um.
- **Weitere Formate** (SARIF, Checkstyle). *Ein anderer Vorgang*: belegt ist der Wunsch nach JSON
  und JUnit; ein drittes Format kommt mit seinem Konsumenten.
- **Ein Schreib-Ziel** (`--output datei`). *Bestand bleibt bewusst stehen*: a-check schreibt nie
  ins geprüfte Repo ([AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); stdout
  genügt jeder CI.

## 2. Definition of Done

- [x] Lastenheft: neue Anforderung für Regel-IDs und Befund-Felder, neue Anforderung für den
      maschinenlesbaren Bericht — je drei Pfade plus Out-of-Scope, Versions-Bump, Historie.
- [x] ADR „Befund als Datensatz" mit Index-Eintrag — gelesen gegen den **bestehenden
      Ausgabecode** (`internal/cli/cli.go`, `internal/adapter/driven/report/`), nicht nur gegen
      die Issues.
- [x] Spezifikation geschärft (Felder, JSON-Schema, JUnit-Abbildung, `rule_ids`-Schema) und
      CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | zwei neue AC, eine geänderte |
| `docs/plan/adr/0055-…md`, `docs/plan/adr/README.md` | neu / update | Befund als Datensatz |
| `spec/spezifikation.md` | update | Felder, Formate, Schema |
| `CHANGELOG.md` | update | Vertragsänderung in `[Unreleased]` |
| `spec/architecture.md`, `docs/user/releasing.md` | update | nachgetragen: Berichtsform in den Rollen (Review F-6), Stand des Lastenhefts |
| `.claude/commands/slice.md` | update | nachgetragen: Lerneintrag |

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
welle-19, 2026-12-02).

**Zweiter Start 2026-12-31:** welle-21 ist eröffnet. Der Entwurf aus `a601795` ist Ausgangspunkt, nicht
Vorlage: seither sind sechs Regeln (`cycle`, `forbidden-construct`, `import-unlisted`, `implements`,
`layer-unassigned`, `root-unmatched`), die Build-Kanten und drei Hinweise dazugekommen, und die
Kennung, die er für den Bericht vorsah, ist an die Versions-Ausgabe vergeben.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Regel-IDs und Berichtsformate lassen sich nicht in einer ADR
  entscheiden, ohne dass sie einander bedingen — dann in zwei Anforderungs-Slices teilen.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Ausgabe ohne Ausgabecode festgelegt** (`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
  5×, verkörpert). Gegenmaßnahme: die ADR zitiert für jede Zeilenform die
  Stelle, die sie heute erzeugt. — **Ausgang:** *entfallen*, gestrichen mit Begründung: das Risiko trat im
  Entwurf an zwei Stellen ein (Review F-1, F-3), beide sind vor `Accepted` behoben und nachgeprüft.
- **Vertrag an einem Konsumenten belegt** (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 3×, verkörpert):
  die Felder werden zusätzlich gegen a-checks eigenen Lauf und einen Nicht-Kotlin-Konsumenten
  geprüft. — **Ausgang:** *entfallen*, gestrichen mit Begründung: die Lücke ist an einer Kopie von `odata-recorder`
  (Go) gemessen, der Vorrang Schicht vor Rolle an `d-check` und `pg-change-feed` belegt; a-checks eigener Lauf trägt
  nichts bei, er hat keinen Befund. Die Messung **mit** den neuen Schlüsseln steht im Closure-Trigger der welle-21.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Eine Beispieltabelle trägt für jede Vorrang-Regel eine Zeile, in der
Deklarations- und Sortierordnung sich widersprechen, und prüft dort auch die Zahl der Befunde. Anlass ist die Zeile zum
Vorrang des zuerst deklarierten `shapes`-Eintrags: Sie widersprach erst dem Vertrag (Review F-1) und belegte ihn nach der
Reparatur noch nicht (N-1).

**Geliefert:** [AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003) und
[AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005) (Lastenheft 0.41.0),
[ADR-0055](../../adr/0055-befund-als-datensatz.md) `Accepted` mit 29 Beispielzeilen, Spezifikation 0.53.0,
Architektur 0.7.0. Kein Code.

**Belege:** `make gates` und `make verify` grün auf dem Stand der Closure. Gemessen an `v0.27.0`: `--format json` hinter
dem Pfad scannt heute still weiter; `core-impurity`, `lateral-adapter` und `tech-leak` nennen an einem Go-Konsumenten
keine Schicht.

**Review:** [Report](../../../reviews/2026-12-31-slice-231-befund-datensatz-anforderung.md) — 1 HIGH, 4 MEDIUM, 5 LOW,
3 INFO; Nachprüfung der Korrekturen: 1 MEDIUM, 1 INFO. F-1 bis F-10, F-12, N-1 und N-2 behoben. F-11 bleibt (die `id` eines
`tech`-Eintrags gilt nur für `tech-leak`, benanntes Out-of-Scope), F-13 auch (CHANGELOG-Rubrik ohne Vorbild, bis slice-233
umsetzt). Die Korrekturen zu N-1 und N-2, je ein Satz, und der Regel-Zusatz liefen nicht durch einen weiteren Review.

**Was hat funktioniert:** die Feld-Tabelle je Regel vor dem Text aus dem Kern zu lesen; der Review fand an ihren 19 Regeln
keinen Fehler.

**Was ging anders als geplant:** JUnit trägt einen Testfall je Befund statt je Regel — je Regel zeigte der Bericht Regeln als
bestanden, die nicht eingeschaltet sind. Der Vorrang in `rule_ids` ist die Deklarationsreihenfolge.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten Änderung
(`seit slice-231`). Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (7×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-231.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (7×) und
`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (6×), beide *verkörpert*.

**Folge-Slices:** slice-232, slice-233 (beide geplant, welle-21).

**Risiken aus §6:** beide *entfallen*, mit Begründung.

**Drei Paarungen:** trägt die Closure der welle-21.

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-31).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31, erneuert): drei verkörperte `SPEC`-Einträge
treffen genau diese Art Slice und greifen am Handgriff (`.claude/commands/slice.md` §Vor der ersten
Änderung) — `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (5×),
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (3×), `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(3×, `rule_ids` samt Decoder). Offen: `BEO-SPEC/adr-weiter-als-lastenheft` (1×) — ADR und Anforderung
werden Satz für Satz gegeneinander gelesen. `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` trifft
nicht: der Slice liest keine fremde Sprache.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
