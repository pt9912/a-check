# slice-250 — `a-check --version`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD unten.

**Bezug:** Maintainer-Wunsch vom 2026-12-30; [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004), [AC-FA-CLI-003](../../../../spec/lastenheft.md#ac-fa-cli-003--usage-ausgabe-und-handbuch-verweis) (Handbuch-URL bleibt tag-frei), [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus); [ADR-0030](../../adr/0030-kein-digest-im-generierten-fragment.md) (der Digest bleibt dem Binary unbekannt), [ADR-0043](../../adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md) (Image-Test je Plattform).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-DIST-001](../../../../spec/spezifikation.md#spec-dist-001--laufzeitform-und-distribution).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-30: umsetzen).

**Autor:** Claude. **Datum:** 2026-12-30.

**Lerneintrag — Form:** neuer Sensor.

---

## 1. Ziel und Abgrenzung

**Ziel:** `docker run --rm <image> --version` gibt `a-check <version>` aus, gleich dem Versions-Label
desselben Image.

**Der Vertrag steht schon:** Lastenheft 0.40.0 und Spezifikation 0.52.0 sind mit diesem Plan
geschrieben, vor dem Code. Der Review dieses Slice prüft Vertrag **und** Umsetzung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Digest, Commit-Hash, Bau-Datum in der Ausgabe.** *Anderer Vorgang*: Out-of-Scope der Anforderung;
  den Digest kann das Binary nicht kennen ([ADR-0030](../../adr/0030-kein-digest-im-generierten-fragment.md)).
- **Versionierte Handbuch-URL.** *Bestand bleibt bewusst stehen*: die Begründung steht in
  [AC-FA-CLI-003](../../../../spec/lastenheft.md#ac-fa-cli-003--usage-ausgabe-und-handbuch-verweis); geändert wird nur der Code-Kommentar, der die alte Begründung trägt.
- **Ein `a-check-version`-Target in `a-check.mk`.** *Anderer Vorgang*: es änderte das ausgelieferte
  Fragment und dessen Parität; niemand hat es verlangt.

## 2. Definition of Done

- [x] [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004) in der CLI: Ausgabe, Alleinstellung und Vorrang von `--help` —
      Tests für Happy, Boundary und Negative, je Bedingung eine Mutation mit rotem Test.
- [x] Bau und Image-Test: ein Versionswert speist Artefakt und Label; `tools/image-test.sh` prüft
      `--version` ohne Mount, nativ und im Container, gegen dieselbe erwartete Version wie das Label;
      `make image-test VERSION=9.9.9` grün, und ohne das Einsetzen im Bau rot (Meldung notiert).
- [x] Benutzerhandbuch (§1, vor dem macOS-Abschnitt, samt Historie) und CHANGELOG
      `[Unreleased]` (Zusatz „Umsetzung steht aus“ entfällt).
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates`, `make image-test` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt
geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go` | update | Schalter `version`, Prüfung auf Alleinstellung **vor** den `--print-*`-Zweigen, Variable für den eingesetzten Wert; Kommentar an `handbuchURL` nachziehen (sagt heute „keine eingebackene Version") |
| `internal/cli/cli_version_test.go` | neu | Happy/Boundary/Negative nach [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004) |
| `Dockerfile` | update | `ARG VERSION` auch in der Stufe `build`, `-X` in den `-ldflags` |
| `tools/image-test.sh` | update | Prüfschritt `--version` gegen `EXPECT_VERSION`; läuft damit in der Release-Pipeline auf beiden Plattformen |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | öffentlicher Vertrag |
| `internal/cli/cli.go` (`runGraph`) | refactor | nachgetragen: `Run` überschritt die Komplexitätsgrenze; Rumpf unverändert herausgelöst |
| `spec/architecture.md`, `harness/README.md`, `docs/user/releasing.md`, `Makefile` | update | nachgetragen aus dem Review (F-4, F-5) |

- **Der Default im Go-Code ist nicht `0.0.0-dev`, sondern ein eigener, erkennbar falscher Wert.**
  `0.0.0-dev` kommt aus dem `ARG`. Ein `-X` auf einen falsch geschriebenen Variablennamen übergeht
  der Linker ohne Fehler; trügen beide Stellen denselben Default, wäre der lokale Image-Test trotzdem
  grün.
- **Alleinstellung:** neben `--version` darf kein weiterer Schalter gesetzt sein und kein
  Positionsargument stehen. Mehrfaches `--version` ist **ein** gesetzter Schalter.
- `Makefile` und `release.yml` reichen `VERSION` schon durch; dort ist keine Änderung geplant.

## 4. Trigger

**Start** (`open` → `next`): Maintainer-Wort zur Priorisierung. (`next` → `in-progress`): `in-progress/`
trägt keinen Slice.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: der Einbau verlangt Änderungen an der Release-Pipeline — dann Bau und CLI
  trennen.
- `in-progress` → `open`: der Review verwirft den Vertrag (Ausgabeform oder Alleinstellung).

## 5. Closure-Trigger

DoD vollständig, `make ci` und `make verify` grün, Closure-Notiz mit Lerneintrag. Danach wellenlos
archivieren (`make archive-wave SLICE=slice-250 APPLY=1`).

## 6. Risiken und offene Punkte

- **Release vor der Umsetzung:** Lastenheft und Spezifikation sagen `--version` zu, das Binary kennt
  es noch nicht; ein Release dazwischen lieferte einen unerfüllten Vertrag. Kein Lauf hält das — der
  CHANGELOG-Eintrag nennt den Stand, und dieser Slice geht vor dem nächsten Release. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: zwischen Vertrag und Umsetzung lag kein Release; der jüngste Tag ist `v0.26.0`.
- **Zwei `ARG VERSION`:** der Default stünde in zwei Stufen. `make version-coherence` meldet
  auseinanderlaufende Werte. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: Review und Verifikation machten je Stufe einen abweichenden Default, `make version-coherence` war
  beide Male rot.
- **Bau-Cache:** jede neue Version baut die Stufe `build` neu; die Stufen für Lint, Test und Coverage
  dürfen davon nicht betroffen sein. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: `ARG VERSION` steht nur in den Stufen `build` und `runtime`; Lint, Test und Coverage bauen auf
  `deps` auf und sehen den Wert nicht.

## 7. Closure-Notiz

**Lerneintrag — Form: neuer Sensor.** `make image-test` prüft in Schritt (1c) die Ausgabe von `--version` gegen die
erwartete Version, nativ und im Container, ohne Mount und mit ungültiger `/src/.a-check.yml`, und lehnt eine leere
Version und ein führendes `v` ab. Nötig war er, weil der Linker einen falsch geschriebenen Variablennamen ohne Fehler
übergeht: Unit-Tests sehen den eingesetzten Wert nie. Der Default im Code (`ohne-version`) weicht deshalb vom
Default des Baus ab.

**Geliefert:** [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004) (Lastenheft 0.40.0, Spezifikation 0.52.0):
`printVersion` und `versionAfterPath` (`cli.go`), ein Versionswert für Artefakt und Label (`Dockerfile`), Handbuch 1.58,
CHANGELOG `Added`.

**Belege:** `make gates` grün; `make image-test VERSION=9.9.9` grün mit `a-check 9.9.9`. **Mutationen, je rot:**
weiterer Schalter erlaubt · Positionsargument erlaubt · `--print-mk` gewinnt · Prüfung hinter dem Pfad entfernt ·
`-version` hinter dem Pfad übergangen (`TestVersionStehtAllein`) · Zeilenumbruch fehlt · Ausgabe auf stderr
(`TestVersionAusgabe`) · Konfiguration im Arbeitsverzeichnis gelesen · Ausgabe hängt an ihr
(`TestVersionLiestKeineKonfiguration`) · Exit-Code von `--help` (`TestVersionHilfeGehtVor`) · Konfiguration in `/src`
gelesen (Image-Test) · Variablenname im `-X` falsch — Meldung: `--version gibt 'a-check ohne-version' aus, erwartet
'a-check 0.0.0-dev'` (Image-Test). **Nicht gemessen:** `linux/arm64`; dort läuft der Image-Test erst in der
Release-Pipeline.

**Review:** [Report](../../../reviews/2026-12-30-slice-250-versions-ausgabe.md) — 0 HIGH, 1 MEDIUM, 5 LOW, 3 INFO; F-1 bis
F-8 eingearbeitet, F-9 (Plan nennt `runGraph` und die Testdatei nicht) in §3 nachgetragen. **Verifikation** (frischer
Kontext): Liefer-Punkte 2 und 3 erfüllt, Punkt 1 bis auf V-1 — `a-check /src --version` startete einen Scan; danach
behoben. Der Fix zu V-1 lief nicht durch einen zweiten Review, ihn tragen die zwei Mutationen oben.

**Was hat funktioniert:** Reviewer und Verifier fanden Verschiedenes — der eine die Prüflücke, der andere den
Vertragsbruch, weil er jede Reihenfolge am Image aufrief.

**Was ging anders als geplant:** Das Boundary-Kriterium nannte das Arbeitsverzeichnis statt der Scan-Wurzel, weil es ohne
Blick auf den lesenden Code geschrieben war; der Test übernahm den Fehler.

**Steering-Loop-Eintrag:** neuer Sensor — Schritt (1c) in `tools/image-test.sh`; keine Regel aus dem Register
verkörpert.

**Beobachtungs-Register (`../observations/`):** `evidence/slice-250.md` in `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(3×, verkörpert), `BEO-GATE/testbeschreibung-weiter-als-assertion` (5×, verkörpert),
`BEO-GATE/zusage-weiter-als-ihre-durchsetzung` (7×, verkörpert) und `BEO-HARNESS/composition-root-ohne-sub-area` (3×,
Ausgang *geplant*: slice-251).

**Folge-Slices:** slice-251 (Sub-Area für die Composition Root) — ist eine Datei in `open/`.

**Risiken aus §6:** alle drei *entfallen*, je mit Begründung.

**Drei Paarungen:** Anker — kein Eintrag mit Zielort-Feld · Folge-Slice — slice-251 existiert · Register — alle vier
Pfade existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-30).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `GATE` (Achsen 1, 2, 3 ✓), `USER`
(Achsen 2, 3 ✓). `internal/cli/` führt die Modus-Deklaration nicht als eigene Sub-Area — bekannt als
`BEO-HARNESS/composition-root-ohne-sub-area`.

**Vorgelagert — offene Beobachtungen sichten** (2026-12-30): `BEO-HARNESS/composition-root-ohne-sub-area` (2×,
offen) — erreicht mit diesem Slice 3×, Folge-Slice slice-251; `BEO-SPEC/vertrag-gelesen-nicht-gelaufen`
(1×, offen) — der Vertrag ist am Code gelesen, nicht gelaufen; der Image-Test holt den Lauf nach.
Verkörpert und hier einschlägig: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`, `BEO-GATE/versionsangabe-neben-digest-ungeprueft`.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
