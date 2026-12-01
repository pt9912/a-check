# slice-247 — Build-Kanten für `gradle-kotlin`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #15; die Anforderung und ADR aus slice-246.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** benannte Spec-Lücke.

---

## 1. Ziel und Abgrenzung

**Ziel:** `domain/build.gradle.kts` mit `implementation(project(":adapters:persistence"))` ergibt
am Beispiel aus #15 einen Befund für genau diese Kante (Datei, Zeile, Meldung der Import-Regel mit
dem Symbol `project(":adapters:persistence")`), wie [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md)
es festlegt: Modulauflösung in drei Stufen, schichtlose Build-Datei wie schichtlose Quelldatei,
eigener Build-Hinweis. Die Kanten sind so abgelegt, dass die Zyklus-Regel aus slice-239 sie ohne
Umbau mitliest.

**Plan-Änderung 2026-12-01 (vor dem Code dazu), aus der Gegenprobe:** An Kopien der drei
Konsumenten-Bäume stehen die Testabhängigkeiten von belief-agent (Kotlin-Multiplatform) als
`commonTest.dependencies { implementation(…) }` — im Text `implementation`, in Gradle die
Konfiguration `commonTestImplementation`. `ignore_configurations` nach dem Wortlaut von
[ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) Punkt 3 erreicht sie nicht. Der Slice
nimmt deshalb eine **Folge-ADR** mit ([ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md), `Supersedes` den letzten Satz von Punkt 3):
`ignore_configurations` trifft die **wirksame** Konfiguration (Quellsatz-Präfix) und kennt
`*`-Platzhalter; Spezifikation und Handbuch folgen. Das ist ein vierter Liefer-Punkt neben den
dreien des DoD — gebündelt mit dem Konfigurations-Punkt, weil beide dieselbe Option betreffen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag** — bis auf die Folge-ADR aus der Plan-Änderung oben. *Der Vorgänger hat ihn
  geliefert:* slice-246.

## 2. Definition of Done

- [x] Config und Folge-ADR: `build_edges` dekodiert, fail-closed (jeder Lade- und Scan-Fall aus
      [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)) — Test je Fehlerfall;
      `ignore_configurations` nach [ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md)
      (wirksame Konfiguration, Muster) mit Index-Eintrag — gebündelt, weil beides dieselbe Option
      betrifft; der Slice ist damit über seinen ursprünglichen Plan gewachsen (siehe §7).
- [x] Extraktion, Regeln und Ausgabe: Formen, Modulauflösung, Build-Hinweis und Abdeckung wie
      spezifiziert; ohne `build_edges` byte-gleich (Test, Mutationsprobe am Befund); Gegenprobe an
      Kopien realer `build.gradle.kts` von d-migrate, belief-agent und open-iam.
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/` | update/neu | Kanten aus der Build-Datei |
| `internal/adapter/driven/config/config.go` | update | Schema |
| `internal/hexagon/core/rules.go` | update | Kanten-Quelle neutral |
| Tests, Doku | update | Fixture aus #15 |

## 4. Trigger

**Start** (`open` → `next`): slice-246 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Extraktion und Regel-Anbindung sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Zwei Kanten-Quellen, eine Zählung:** eine Import-Kante und eine Build-Kante zwischen
  denselben Schichten sind zwei Fundstellen, kein doppelter Befund derselben Zeile; die
  Zusammenfassung zählt sie getrennt erkennbar (Test). — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: eine Build-Kante steht immer an der Build-Datei, eine Import-Kante an einer Quelldatei —
  zwei Fundstellen, nie dieselbe Zeile; die Build-Kanten laufen auf einer eigenen Dateiliste durch
  dieselben Regeln, und die Zusammenfassung zählt je Regel wie bisher.

## 7. Closure-Notiz

**Lerneintrag — Form: benannte Spec-Lücke.** [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md)
Punkt 3 verglich `ignore_configurations` mit dem **Aufrufnamen** — in Kotlin-Multiplatform ist das
`implementation` auch für Testabhängigkeiten (`commonTest.dependencies { … }`), und der Konsument
konnte sie nicht ausnehmen. Zwei Spec-Reviews hatten den Vertrag an denselben drei Konsumenten
gelesen, aber erst die **laufende** Gegenprobe am fertigen Code zeigte die zwei falschen Befunde.
Geschlossen mit der Folge-ADR [ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md)
(wirksame Konfiguration mit Quellsatz, Glob-Muster) und
[SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 3.

**Geliefert:** `build_edges` vollständig — Konfiguration (fail-closed), der Leser `gradle-kotlin` auf
der Lexik von `shapes`, Modulauflösung in drei Stufen, Kanten als vorab aufgelöste Importe durch
dieselben Regeln, eigener Build-Hinweis nach der Grenz-Diagnose, Abdeckung über Quell- und
Build-Dateien; Handbuch 1.49, READMEs, CHANGELOG, `--print-config`. Anforderung:
[AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002).

**Gegenprobe (DoD):** an Kopien von d-migrate, belief-agent und open-iam (nur `.kt`/`.kts` und die
Konfiguration), mit dem lokal gebauten Bild: ohne `build_edges` byte-gleich zu vorher; mit der
Empfehlung des Handbuchs (Wurzel in `composition_root`, `ignore_configurations: ["test*", "*Test*",
kover]`) **0 Befunde** in allen drei, übrig bleiben Hinweise — zwei `constraints`-Blöcke (d-migrate),
ein Versionskatalog und zwei BOM-Module ohne Schicht (open-iam). Ohne die Empfehlung meldet d-migrate
58 Befunde (28 aus der Wurzel, 30 Testabhängigkeiten) — jeder davon eine echte Kante im Text.

**Review:** [Report](../../../reviews/2026-12-01-slice-247-build-kanten.md): 0 HIGH, 3 MEDIUM, 8 LOW,
4 INFO; der Reviewer verglich ein Bild vor und nach der Range an vier Bäumen (byte-gleich ohne
`build_edges`). Behoben: M-1 (Sortierung/Entdopplung des Hinweises ungetestet — jetzt zwei Mutationen
rot), M-2 (`Supersedes`-Feld), M-3 (DoD nennt die Bündelung), L-1, L-2, L-3, L-4, L-6, L-7, I-4.
**Bewusst stehen geblieben:** L-5 — `configure(subprojects) { … }`, `project(":x") { dependencies { … } }`
und `subprojects.forEach { … }` werden nicht als fremde Blöcke erkannt; in keinem der drei Konsumenten
gemessen, und ihre Kanten landen in der Wurzel, die in `composition_root` steht (benannte Grenze, die
ein Konsument mit Beleg wieder öffnet). L-8 — die Folge-ADR wurde **nach** dem Code committet
(`231632f` vor `d940a25`); die Reihenfolge ist in der Historie nicht mehr zu ändern. I-1 (Aufrufe als
Zeichenkette, `getByName`) erscheinen sichtbar im Hinweis; I-3 bleibt (zwei kleine Kopien der
Ignore-Logik, eine je Schicht).

**Was hat funktioniert:** die Gegenprobe an Kopien realer Bäume mit dem fertigen Bild — sie fand die
eine Lücke, die beide Spec-Reviews übersahen, und belegt die Empfehlung im Handbuch mit null Befunden.
Die Mutationen schlugen jedes Mal am Befund an, nicht am Exit-Code.

**Was ging anders als geplant:** der Slice wuchs um eine Folge-ADR (Plan-Änderung vor dem Code,
§1); dreimal schlug der Lint an (globale Maps, ungenutzte Zeilenzahl von `lexKotlin`, De Morgan) —
jeweils durch Umbau gelöst, nicht durch Lockern.

**Steering-Loop-Eintrag:** benannte Spec-Lücke — liegt in
[ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md) (Folge zu
[ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md) Punkt 3), getragen von
[SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion) Schritt 3.

**Beobachtungs-Register (`../observations/`):** `BEO-SPEC/vertrag-gelesen-nicht-gelaufen/` neu
angelegt, Beleg `evidence/slice-247.md` (1×) — ein Vertrag, der an realen Konsumenten-Dateien nur
**gelesen** wird, verfehlt Lücken, die erst der Lauf zeigt.

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
