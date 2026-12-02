# Welle welle-19 — Was ein Kotlin-Gradle-Gate zuerst braucht (#15, #21, #16, #20, #19, #14, #23) — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link.

**Welle:** welle-19-gradle-konsument-wuensche
**Abschluss:** 2026-12-02
**Verantwortlich:** Claude (Planner); Abnahme beim Maintainer.

## Was wurde geliefert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — *was gelernt wurde*: geliefert · was
funktionierte · was anders lief. Mit ID-Bezug, wo es einen gibt.

**Sieben Issues eines Kotlin-Gradle-Konsumenten (GitHub #15, #21, #16, #20, #19, #14, #23) sind auf
`main` umgesetzt, in zwölf Slices, hinter Opt-ins — ohne die neuen Schlüssel ist die Ausgabe
byte-gleich.** Lastenheft 0.31.0 → 0.37.0, Spezifikation 0.41.0 → 0.49.0, Benutzerhandbuch 1.55,
acht ADRs (0046–0053, alle `Accepted`). Veröffentlicht ist nichts: die Änderungen stehen in
`CHANGELOG.md` unter `[Unreleased]`.

- **#15, Kanten aus Build-Dateien** — `build_edges` (Dialekt `gradle-kotlin`):
  [AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002),
  [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md),
  [ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md); slice-246, slice-247.
- **#21, Zyklen zwischen Schichten** — `cycles: fail`:
  [AC-FA-RULE-013](../../../../spec/lastenheft.md#ac-fa-rule-013),
  [ADR-0048](../../adr/0048-zyklen-zwischen-schichten.md); slice-239.
- **#16, Listen je Schicht** — `forbidden_constructs` an jeder Rolle, `allowed_imports`:
  [AC-FA-RULE-014](../../../../spec/lastenheft.md#ac-fa-rule-014),
  [ADR-0049](../../adr/0049-listen-je-schicht.md); slice-240, slice-241.
- **#20, voll qualifizierte Namen** — `qualified_names: [kotlin]`:
  [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003),
  [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md); slice-236, slice-237.
- **#19, Schnittstellen-Herkunft** — `implements`:
  [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015),
  [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) und
  [ADR-0051](../../adr/0051-implements-nur-klassen.md); slice-238.
- **#14, Abdeckung als Befund** — `coverage: fail`, `strict` an `roots`:
  [AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016),
  [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md); slice-242, slice-243.
- **#23, Zeichenketten in `constructs`** — `strings: ignore` für Kotlin und Go:
  [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)
  erweitert, [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md); slice-234, slice-249.

**Beim Maintainer, nicht Teil des Closure-Triggers:** Push (Stand `1c555ff`: 124 Commits vor `origin/main`, alle nur lokal), Release,
das Schließen der sieben Issues mit der Version, und eine Rückfrage an den Melder von #14 (siehe
*Was ging anders als geplant?*).

## Was hat funktioniert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3.

- **Spec-Review vor dem Code.** In jedem Slice-Paar fand der unabhängige Review am Vertrag, nicht am
  Code, das Tragende: die Normalisierung der `roots` (ein Vertrag, der eine Schreibweise anders las
  als die Auflösung), eine Begründung, die nur bei mehreren Wurzeln galt, einen Lexer mit vier statt
  drei Nutzern, die Zeichenketten in Vorlagen. Kein Slice hat Code auf einen Vertrag gebaut, der danach
  umgeschrieben werden musste.
- **Nachstellen vor dem Schreiben.** Die im Issue #14 gemeldete Lücke (eine Datei ohne Importe fehle im
  Hinweis) ließ sich mit dem Image aus dem Issue und mit `main` nicht nachstellen — ein Liefer-Punkt
  weniger, bevor Code entstand.
- **Mutation je Bedingung** (Katalog in der Closure-Notiz jedes Slice): sie fand überflüssige
  Bedingungen (`strict` braucht `mode: fixed-root`, eine eigene Alias-Auflösung) und fehlende Fälle
  (`$$"$x"`), und der Review fand die Bedingungen, die der Katalog selbst übersehen hatte.
- **Gegenprobe an echten Konsumenten.** open-iam zeigte, dass `strict` dort 72 von 88 `roots`
  melden würde — vorab eingetragene Wurzeln. Das wurde nicht weggeschönt, sondern als benannte
  Konsequenz in [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) geführt.

## Was ging anders als geplant?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — jede Zeile möglichst mit der Konsequenz,
die daraus schon gezogen wurde (Folge-Slice, Spec-Version).

- **21 Review-Berichte zu zwölf Slices** (slice-236 allein fünf). Die wiederkehrende Klasse: ein
  Vertrag, der mehr zusagt, als sein Beleg trägt — an der Ausgabe, am Konfigurationswert, an der
  Lexik, an der Testtabelle. Fünf Register-Einträge erreichten dabei die Schwelle (unten).
- **#14 verlor zwei von vier Gegenständen:** die „Korrektur“ des Hinweises (nicht nachstellbar) und
  den Modul-Marker (durch `build_edges` mit `coverage: fail` gedeckt, Kosten in
  [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md)). **Die Closure von slice-242 nennt als
  Erklärung, die open-iam-Konfiguration schließe `tools/**` aus; das ist eine Vermutung, kein Beleg**
  — der Beispielbaum des Issues ist nicht der Baum des Melders. Offen bleibt die Rückfrage an ihn.
- **#23 wurde geteilt** (slice-234 Vertrag, slice-249 Umsetzung), weil der Kommentar-Entferner aus
  [ADR-0034](../../adr/0034-stripcomments-string-literale.md) zum Ausblenden nicht taugt, und
  **auf Kotlin und Go zugeschnitten:** nur dort gibt es einen echten Zerleger ohne neue Abhängigkeit.
  Go kam auf die Frage des Maintainers nach Bibliotheken dazu; dabei zeigte sich, dass in Go jeder
  Import-Pfad eine Zeichenkette ist — als Konsequenz benannt.
- **Vier Folge-ADRs lösten Aussagen älterer ADRs ab, aus je anderem Grund:**
  [ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md) (Punkt 3 von [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) — die
  Gegenprobe mit dem fertigen Image zeigte zwei nicht ausnehmbare Befunde),
  [ADR-0051](../../adr/0051-implements-nur-klassen.md) (Punkt 6 von [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) — das Lastenheft rangiert
  und schließt Schnittstellen aus), [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) (Punkt 2
  von [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md)) und [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) (die
  Zeichenketten-Grenze aus [ADR-0027](../../adr/0027-constructs-roh-text-monopol.md)): bei den beiden letzten kam die vertagte Entscheidung, weil ein
  Konsument sie verlangte.
- **Eine halbe Plan-Änderung überlebte bis zu dieser Closure:** slice-231 trug #22 in Bezug, Ziel,
  Entscheidungspunkt und DoD weiter, obwohl der Slice #22 seit dem Schnitt nach #25 an slice-248
  abgegeben hatte — derselbe Fehler, für den slice-242 die Regel verkörperte. Der Lese-Schritt fand ihn
  und zog ihn nach.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — hier stehen nur Beobachtungen, die im Register 3× erreicht
haben.

- **`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`** (4×: slice-234, slice-237, slice-238,
  slice-249) — verkörpert: eine Mutation je Bedingung des Lesers, der Katalog in der Closure-Notiz, die
  Beispieltabelle der ADR und die Bedingungen der **Ausgabe** gehören dazu — liegt in
  `.claude/commands/slice.md` §Vor der ersten Änderung (`seit slice-237`, zuletzt `seit slice-249`). Beim
  vierten Beleg gilt die Prosa-Form als ausgeschöpft: der Reviewer prüft die Klasse fest als MEDIUM
  *Bedingung ohne Mutation* — liegt in `.harness/skills/reviewer.md` §Klassifikation (`seit slice-249`).
  **Kein Sensor möglich**, Begründung im `state.md` des Eintrags (welche Bedingungen ein Vertrag hat,
  ist ein Urteil; ein Mutations-Werkzeug sähe nur, was schon Code ist).
- **`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`** (5×, davon slice-236, slice-240, slice-246 in
  dieser Welle) und **`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`** (4×, davon slice-240,
  slice-246) — beide waren vor der Welle verkörpert; die Belege in der Welle kamen nach der Regel, die
  feste HIGH-Klasse *Spec-Slice ohne Gegenprobe* in `.harness/skills/reviewer.md` §Klassifikation (`seit
  slice-240`) fing sie. Kein weiterer Handgriff.
- **`BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen`** (3×: slice-185, slice-186, slice-242) —
  verkörpert: eine Plan-Änderung zieht jede Stelle nach, die die alte Zusage trägt, auch andere Slices
  und den Welle-Plan, gefunden per `grep` — liegt in `docs/plan/planning/README.md` §Beim Kopieren der
  Slice-Ziel-Form (`seit slice-242`). Der Lese-Schritt dieser Closure fand einen noch offenen Fall
  (slice-231), also trägt die Regel am Handgriff, nicht automatisch.
- **`BEO-USER/readme-hinkt-der-vertragsaenderung-nach`** (3×: slice-223, slice-239, slice-241) —
  verkörpert: die Suche nach jeder Erwähnung eines Schlüssels, dessen Wirkung sich ändert — liegt in
  `.claude/commands/slice.md` §Zum Abschluss, Schritt 7 (`seit slice-239`, geschärft `seit slice-241`).

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht im [Beobachtungs-Register](../observations/README.md). Neu in dieser Welle:
`BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (2×, früh verkörpert in `.claude/commands/slice.md`),
`BEO-SPEC/vertrag-gelesen-nicht-gelaufen` (1×), `BEO-SPEC/adr-weiter-als-lastenheft` (1×),
`BEO-HARNESS/adr-vor-dem-review-akzeptiert` (1×), `BEO-USER/sprachgebundene-aussage-verallgemeinert`
(1×). Offen unter der Schwelle: `BEO-HARNESS/composition-root-ohne-sub-area` (2×, beide Belege aus
der Welle) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×, kein neuer Beleg).

**Lese-Schritt:** von 28 Einträgen ab 3× trägt jeder einen Ausgang (verkörpert, geplant oder
gestrichen); keiner steht offen.

**Bestand in `open/`, Lese-Schritt:** zehn Slices haben diese Closure unverändert überstanden,
gruppiert nach Auslöser:
- *Ideen-Welle* — slice-231 (auf #17/#18 zugeschnitten, siehe oben), slice-232, slice-233, slice-244,
  slice-245: gemeinsame Ursache ist die Einstufung aus #25 („derzeit nicht nötig“); **bestätigt**, der
  Trigger (konkreter Bedarf eines Konsumenten oder Maintainer-Wort) ist nicht gefeuert.
- *Nice to have* — slice-248, slice-235: **bestätigt**; ihr Trigger („welle-19 liegt in `done/`“) feuert
  mit dieser Closure. Die Welle zu eröffnen ist eine Planner-Entscheidung des Maintainers und geschieht
  nicht automatisch.
- *Trigger-gebunden, unverändert* — slice-013 (kein Konsument mit Richtungs-Namen) und slice-045
  (Ziel-seitige Abdeckung: [ADR-0052](../../adr/0052-abdeckung-als-befund-opt-in.md) lässt Punkt 3 von
  [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) stehen): **bestätigt**, ohne neue Nachmessung.
- *Extern* — slice-225 (wartet auf ein Lint-Release mit Go ≥ 1.27.2): **bestätigt**, in dieser Closure
  nicht neu geprüft.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

- Keine neuen. Aus der Welle entstand slice-249 (Umsetzung von #23) und liegt in `done/`; die Zeilen
  *Nice to have* und *Ideen* unter *Nächste Wellen* führen ihre Slices schon.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — Replay-Ersatz nach
[MR-028](../../../../harness/conventions.md#mr-028).

- Alle zwölf Slices der Welle in `done/`; `make ci` Exit 0 und, auf dem Endstand nach dem Move der
  Welle-Datei, `make gates` und `make verify` Exit 0 (lokal, Ausgabe in Dateien, Exit-Codes getrennt
  gelesen). Der `make ci`-Lauf stand auf `1c555ff`; seitdem änderte sich nur Dokumentation.
- Coverage gesamt 96,7 % (Schwelle 90 %). Carveouts: keine.
- **Gegenprobe vorwärts** (Beispielbaum in der Form der Issues, alle sieben Änderungen und alle neuen
  Schlüssel gleichzeitig geschaltet, `a-check` aus diesem Stand): 11 Befunde in acht Regeln, je Issue
  der gewünschte, gesehen am Befund — #15 `core-impurity` an einer `project(…)`-Kante der
  `build.gradle.kts`; #21 `cycle` über `app -> billing -> app`, **allein aus Build-Kanten**, obwohl
  `edges` beide Richtungen erlaubt; #16 `forbidden-construct` und zwei `import-unlisted`; #20
  `core-impurity` an einem ausgeschriebenen Namen ohne Import; #19 `implements`; #14
  `layer-unassigned` an einer Datei ohne Importe und `root-unmatched` am vertippten Root; #23
  `construct-leak` an der Code-Zeile, nicht an Kommentar und Zeichenkette davor. Die Schlüssel schalten
  einander nicht stumm: der ausgeschriebene Name `java.sql.Connection` ohne Import trifft zugleich
  `tech`, `allowed_imports` und `constructs`.
- **Gegenprobe rückwärts** (alle 13 lokalen Konsumenten-Konfigurationen, Image dieses Stands gegen das
  Release `v0.24.0`, derselbe Baum): stdout, stderr und Exit-Code **byte-gleich in allen 13**. 12 enden
  mit Exit 0 und 0 Befunden; b-cad endet in **beiden** Ständen mit Exit 2 (eine `direction: driving`
  an einer Port-Schicht, ungültig seit [ADR-0036](../../adr/0036-port-richtung-inbound-outbound.md)) —
  das ist die Konfiguration des Konsumenten, nicht die Welle. **Grenze des Belegs:** weil zwölf Bäume
  ohnehin 0 Befunde haben, zeigt die Probe „kein neuer Befund und kein neuer Hinweis ohne die neuen
  Schlüssel“, nicht „dieselben Befund-Listen bei Treffern“; die Wirkung mit Treffern messen die
  Slice-Gegenproben (slice-238: d-migrate 16 und belief-agent 19 Befunde mit `implements`; slice-243:
  open-iam 72 `root-unmatched`; slice-249: 26 entfallene Treffer an d-migrate mit einem Probe-Eintrag).
- `make doc-immutable RANGE=v0.24.0..HEAD`: 0 Befunde (die Folge-ADRs lösen ab, keine `Accepted`-ADR
  wurde überschrieben).
- **Trigger-Audit, vier Klassen:** Carveout 0 offen (das Verzeichnis führt nur die README) ·
  bootstrap-aware Gate 0 (keines im Bestand) · ADR 0 fällig (die Re-Evaluierungs-Trigger von
  [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) bis
  [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) sind nicht eingetreten: kein
  Konsument mit Maven/Groovy-Build, keiner mit vorab eingetragenen Wurzeln **und** `strict`, keiner mit
  einer weiteren Sprache für `strings: ignore`) · Hard Rule 0 (keine mit Auflösungs-Trigger).
- **Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016)
  [`MR-019`](../../../../harness/conventions.md#mr-019)
  [`MR-025`](../../../../harness/conventions.md#mr-025)
  [`MR-027`](../../../../harness/conventions.md#mr-027)
  [`MR-028`](../../../../harness/conventions.md#mr-028)
  [`MR-029`](../../../../harness/conventions.md#mr-029)
  [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).
- **Drei Paarungen:** Anker — die Zielorte der Steering-Loop-Einträge
  (`.claude/commands/slice.md`, `.harness/skills/reviewer.md`, `docs/plan/planning/README.md`)
  existieren und tragen `seit slice-<Kennung>` · Folge-Slice — keiner genannt · Register — alle
  genannten Pfade existieren als Verzeichnis mit nicht leerem `evidence/` (`make verify-observations`
  im `verify`-Lauf grün).
