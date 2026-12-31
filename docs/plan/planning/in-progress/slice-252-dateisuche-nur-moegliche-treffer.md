# slice-252 — Dateisuche von `shapes` und `build_edges` nur dort, wo ein Treffer liegen kann

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — ein einzelner Slice, dessen DoD den Abschluss schon belegt.

**Bezug:** [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012), [AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002),
[AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0025](../../adr/0025-exclude-verzeichnis-prune.md), [ADR-0041](../../adr/0041-shapes-sollform-je-datei.md),
[ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion),
[SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude (Implementer), im Auftrag des Maintainers pt9912.

**Autor:** Claude. **Datum:** 2026-12-31.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `files`-Glob von `shapes` oder `build_edges` betritt nur Verzeichnisse, unter denen er treffen kann. `settings.gradle.kts`
an der Wurzel liest dann nicht mehr den ganzen Baum, und ein unlesbarer Ordner daneben bricht den Lauf nicht ab.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **`**`-Globs an unlesbaren, per `exclude` ausgenommenen Ordnern.** *Bestand bleibt bewusst stehen:* Bei `shapes` ist ein Treffer unter `exclude` ein
  Widerspruch (Exit 2), bei `build_edges` zählt er zur Modulmenge. Beides setzt voraus, dass a-check dort nachsieht. Überspringen
  änderte zwei Verträge, und keine der gemessenen Konfigurationen braucht es. Die Doku nennt die Grenze (DoD-Punkt 2).
- **Unlesbare Ordner allgemein überspringen.** *Bestand bleibt bewusst stehen:* [ADR-0025](../../adr/0025-exclude-verzeichnis-prune.md) hat das
  verworfen, weil es Lücken still versteckt.
- **Die Regel des Quelltext-Scans.** *Ein anderer Vorgang:* Er beschneidet nach `exclude` und hält seine Zusage (§1.1).

## 1.1 Messung

Veröffentlichtes Image `v0.29.0`, Baum mit `app/`, `m.kts` und einem für den Container-Nutzer unlesbaren Ordner `cache/zu`; überall außer in
Zeile 1 steht `exclude: ["cache/**"]`:

| # | Konfiguration | heute | nach diesem Slice |
|---|---|---|---|
| 1 | nur Quelltext-Scan, ohne `exclude` | Exit 2, `permission denied` | unverändert |
| 2 | nur Quelltext-Scan | Exit 0 | unverändert |
| 3 | `shapes`, `files: ["m.kts"]` | **Exit 2**, `shapes[0]: … permission denied` | Exit 0 |
| 4 | `shapes`, `files: ["m*.kts"]` und `["*/m.kts"]` | **Exit 2** | Exit 0 |
| 5 | `shapes`, `files: ["app/m.kts"]` und `["app/**/*.kts"]` | Exit 0 | unverändert |
| 6 | `shapes`, `files: ["**/*.kts"]` | Exit 2 | unverändert, siehe §1 |
| 7 | `build_edges`, `files: ["build.gradle.kts"]` | **Exit 2**, `build_edges: … permission denied` | Exit 0 |
| 8 | `build_edges`, `files: ["**/build.gradle.kts"]` | Exit 2 | unverändert, siehe §1 |
| 9 | wie 3, Ordner lesbar | Exit 0 | unverändert |
| 10 | `shapes`, `files: ["**/m.kts"]`, lesbarer Treffer unter `cache/` | Exit 2, „Widerspruch“ | unverändert |

**Ursache:** `globFiles` in `internal/adapter/driven/extract/shapes.go` startet am festen Verzeichnis-Anteil des Globs. Für einen Glob ohne
festes Verzeichnis ist das die Wurzel, und von dort läuft die Suche durch den ganzen Baum, auch wenn nur eine Datei treffen kann.

**Widerspruch zur Doku:** Das Benutzerhandbuch (§4, `exclude`) sagt ohne Einschränkung, ein ausgeschlossener Teilbaum dürfe unlesbar
sein. Das stimmt nur für den Quelltext-Scan.

**Betroffen:** Acht der 29 lokal vorhandenen Konfigurationen führen `shapes`, keine `build_edges`; alle acht stammen vom selben Konsumenten
und brechen mit dem Standard-Nutzer des Images an `shapes[0]` ab. Sie nennen nur Globs ohne `**`, darunter eine Datei an der Wurzel. Der unlesbare Ordner
(zweimal ein Gradle-Cache, sechsmal ein Harness-Arbeitsordner) ist jeweils schon per `exclude` ausgenommen. `exclude` hilft hier also
nicht; der Ausweg ist heute `docker run -u "$(id -u):$(id -g)"`.

**Laufzeit** (ein Lauf je Fall, darum nur ein Hinweis): am Baum dieses Konsumenten mit 95 000 Einträgen 9,8 s mit und 7,0 s ohne `shapes`.

## 2. Definition of Done

- [ ] `shapes` und `build_edges` betreten nur Verzeichnisse, unter denen der Glob treffen kann: die Tabelle aus §1.1 als Test, je
      Bedingung eine Mutation; Treffermenge, Reihenfolge und Meldungen sonst unverändert (Vergleich gegen `v0.29.0` an allen lokalen Konfigurationen).
- [ ] Spezifikation und Benutzerhandbuch: Die Zusage zu unlesbaren Ordnern nennt, für welche Suche sie gilt, dazu die Grenze bei `**` und
      den Weg über `docker run -u`; CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/shapes.go` (`globFiles`) | update | ein Verzeichnis nur betreten, wenn seine Segmente zum Anfang des Globs passen; bei `**` zählt der Text davor |
| Tests in `internal/adapter/driven/extract/`; `tools/image-test.sh` Schritt (7) statt eines CLI-Tests, weil die Unit-Tests als root laufen | neu | [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012), [AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002) |
| `spec/spezifikation.md`, `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | Zusage auf die richtige Suche begrenzen |

**ADR nötig?** Nein: Kein Glob trifft eine andere Datei, und ein nicht ausgenommener unlesbarer Ordner bricht weiter ab, weil der Quelltext-Scan zuerst läuft.

## 4. Trigger

**Start** (`open` → `next`): Maintainer-Wort.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Der Glob-Abgleich je Segment weicht von der heutigen Übersetzung in einen regulären Ausdruck ab und
  verlangt eine eigene Glob-Bibliothek im Kern.
- `in-progress` → `open`: Ein Konsument braucht den `**`-Fall; dann gehört die Entscheidung über beide Verträge zuerst in eine ADR.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Ein Treffer geht verloren:** Schneidet der Abgleich ein Verzeichnis zu viel ab, prüft `shapes` eine Datei still nicht mehr. Die
  Glob-Übersetzung kennt Sonderfälle: `**` steht auch mitten im Segment, und `**/m.kts` trifft auch `am.kts`. Gegenmittel: Test gegen den
  vollen Durchlauf als Vergleich. — **Ausgang:** wird bei Closure gesetzt.
- **Ein Fehler wird still:** Ein unlesbarer Ordner, in dem der Glob treffen könnte, muss Exit 2 bleiben (Tabelle, Zeilen 6 und 8). —
  **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `SPEC` (Achsen 1, 2, 3 ✓), `USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-31): `BEO-SPEC/bestandsvertrag-weicht-vom-code-ab` (1×, offen) — trifft: Das Handbuch
sagt mehr zu, als der Code hält. `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` ist verkörpert; ihr Handgriff steht in
`.claude/commands/slice.md`.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
