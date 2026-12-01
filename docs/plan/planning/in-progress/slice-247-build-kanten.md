# slice-247 — Build-Kanten für `gradle-kotlin`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #15; die Anforderung und ADR aus slice-246.

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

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

- [ ] Config und Folge-ADR: `build_edges` dekodiert, fail-closed (jeder Lade- und Scan-Fall aus
      [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema)) — Test je Fehlerfall;
      `ignore_configurations` nach [ADR-0047](../../adr/0047-ignore-configurations-wirksame-konfiguration.md)
      (wirksame Konfiguration, Muster) mit Index-Eintrag — gebündelt, weil beides dieselbe Option
      betrifft; der Slice ist damit über seinen ursprünglichen Plan gewachsen (siehe §7).
- [ ] Extraktion, Regeln und Ausgabe: Formen, Modulauflösung, Build-Hinweis und Abdeckung wie
      spezifiziert; ohne `build_edges` byte-gleich (Test, Mutationsprobe am Befund); Gegenprobe an
      Kopien realer `build.gradle.kts` von d-migrate, belief-agent und open-iam.
- [ ] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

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
  Zusammenfassung zählt sie getrennt erkennbar (Test). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-19.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
