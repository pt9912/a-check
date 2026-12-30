# Review-Report: slice-250 — 2026-12-30

**Review-Art:** Code und Vertrag — unabhängiger Lauf in frischem Kontext, kein Selbst-Review.
Geprüft gegen Plan, ADRs, Hard Rules und Konventionen, dazu der Vertragstext selbst.

**Gegenstand:** Commit-Range `20c9e5ef..261804c0`; Plan `slice-250`.

**Skill:** `.harness/skills/reviewer.md` @ `e0aed944` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-30

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-250` (Stand `261804c0`)
- `AC-FA-CLI-004`, `AC-FA-CLI-003` (Lastenheft 0.40.0); `SPEC-CLI-001`, `SPEC-DIST-001` (Spezifikation 0.52.0)
- `ADR-0030`, `ADR-0043`, `ADR-0044`
- `AGENTS.md` §3 (Hard Rules), `.harness/skills/reviewer.md`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Das Boundary-Kriterium und sein Test legen die ungültige `.a-check.yml` ins **Arbeitsverzeichnis**; gelesen wird die Konfiguration aber aus der **Scan-Wurzel** (Default `/src`). Der gemountete Fall mit ungültiger Datei ist damit ungeprüft: Eine Mutation, die vor der Ausgabe `/src/.a-check.yml` lädt und nur bei ungültigem Inhalt mit Exit 2 endet, lässt `make test` grün, und der Image-Test (1c) mountet nichts. | `AC-FA-CLI-004` Boundary; `SPEC-CLI-001` | `spec/lastenheft.md:985`, `internal/cli/cli_version_test.go:36-44` | ja — Mutation gegen `make test` | Bedingung ohne Mutation |
| F-2 | LOW | Der Testkommentar sagt, eine ungültige Konfiguration „aendert nichts“; geprüft werden nur Exit-Code und stderr, nicht stdout. Eine Mutation, die in diesem Fall eine andere Zeile ausgibt, bleibt grün. | `.harness/skills/reviewer.md` §Mess-Regeln (Testkommentar) | `internal/cli/cli_version_test.go:36-44` | ja — Mutation gegen `make test` | Testbeschreibung weiter als Assertion |
| F-3 | LOW | `SPEC-DIST-001` sagt „Schreibweise ohne führendes `v`; ohne Angabe ist er `0.0.0-dev`“ zu, ohne den Lauf oder die Grenze zu nennen. `make image-test VERSION=v9.9.9` ist grün (`a-check v9.9.9`), ebenso `make image-test VERSION=` (Ausgabe `a-check ` ohne Version, leeres Label). Der Release-Weg schneidet das `v` in `.github/workflows/release.yml:70` ab. | `SPEC-DIST-001`; `harness/rules/mess-regeln.md` | `spec/spezifikation.md:1016-1017`, `tools/image-test.sh:99` | ja — die zwei genannten Aufrufe | Zusage weiter als ihre Durchsetzung |
| F-4 | LOW | `ARC-006` zählt die Modi der CLI auf (`--print-config`, `--print-mk`, `--print-graph`); `--version` fehlt, obwohl Lastenheft und Spezifikation in derselben Range nachgezogen sind. | Source Precedence, `ARC-006` | `spec/architecture.md:76` | nein | Aufzählung hinkt der Vertragsänderung hinterher |
| F-5 | LOW | Mehrere Beschreibungen nennen den neuen Gegenstand nicht: Die Gate-Index-Zeile von `make image-test` führt weder `--version` noch `AC-FA-CLI-004`; die Release-Anleitung nennt als Versions-Prüfung nur das Label; die `VERSION`-Kommentare im `Makefile` und in der Stufe `runtime` nennen nur das OCI-Label als Ziel. | `AGENTS.md` §4, §6 Schritt 7 | `harness/README.md:91`, `docs/user/releasing.md:62`, `docs/user/releasing.md:135`, `Makefile:14`, `Dockerfile:78` | nein | Aufzählung hinkt der Vertragsänderung hinterher |
| F-6 | LOW | Die Handbuch-Anleitung zu `--version` steht im Unterabschnitt „macOS: Docker Desktop und Colima“, gilt aber für jede Plattform; außerhalb davon und der Historie nennt das Handbuch den Schalter nicht. | Maintainability | `docs/user/benutzerhandbuch.md:55-65` | nein | Anleitung am plattformgebundenen Ort |
| F-7 | INFO | „Ein Bau ohne Versionsangabe gibt `0.0.0-dev` aus“ gilt für den Image-Bau. Ein Binary, das ohne die Stufe `build` entsteht (Stufe `compile`, direkter Go-Bau), trägt den Code-Default `ohne-version`. `SPEC-DIST-001` und der Code-Kommentar decken das; das Lastenheft nennt die Einschränkung nicht. | `AC-FA-CLI-004` | `spec/lastenheft.md:974-975`, `internal/cli/cli.go:37` | ja — Bau ohne `-X` | Zusage weiter als ihre Durchsetzung |
| F-8 | INFO | „Gesetzt“ meint im Code *auf der Kommandozeile genannt*: `--version --print-mk=false` endet mit Exit 2, `--version=false` allein startet einen Scan. Der Vertrag nennt die Wertform nicht. | `SPEC-CLI-001` | `internal/cli/cli.go:102`, `spec/spezifikation.md:768-769` | ja — die zwei Aufrufe | Eingabeform im Vertrag nicht benannt |
| F-9 | INFO | Der Umbau `runGraph` und die eigene Testdatei stehen nicht in Plan §3 (dort `cli_test.go`); die Commit-Message nennt den Umbau, der Plan ist nicht nachgeführt. Der Rumpf ist wortgleich übernommen. | Plan §3 | `internal/cli/cli.go:64-96`, `internal/cli/cli_version_test.go:1` | ja — Textvergleich | Plan nach Umsetzung nicht nachgeführt |

## Messungen

Alle Läufe auf einer Kopie des Stands `261804c0`, Plattform `linux/amd64`. **Nicht** gemessen:
`linux/arm64`, der Mehr-Plattform-Bau und die Release-Pipeline (nur gelesen).

| Lauf | Ergebnis |
|---|---|
| `make lint`, `make test` | Exit 0, Exit 0 |
| `make image-test VERSION=9.9.9` / ohne `VERSION` | Exit 0 (`a-check 9.9.9`) / Exit 0 (`a-check 0.0.0-dev`) |
| `-X` entfernt, mit und ohne `VERSION`; Variablenname in `-X` falsch geschrieben | rot: `--version gibt 'a-check ohne-version' aus, erwartet …` |
| `ARG VERSION` der Stufe `build` entfernt | rot: `--version gibt 'a-check ' aus, erwartet 'a-check 9.9.9'` |
| Default nur in der Stufe `build` geändert, `make version-coherence` | rot: `VERSION: Makefile sagt '0.0.0-dev', Dockerfile sagt '1.0.0'` |
| `--version` schreibt zusätzlich auf stderr, `make image-test` | rot: `--version schreibt auf stderr` |
| `NFlag`-Hälfte entfernt · `NArg`-Hälfte entfernt · `NArg() > 1` · Exit 1 statt 2 · Prüfung nach den `--print-*`-Zweigen | je rot: `TestVersionStehtAllein` |
| Zeilenumbruch entfernt | rot: `TestVersionAusgabe` |
| Konfiguration aus dem Arbeitsverzeichnis gelesen, Exit 2 bei ungültiger | rot: `TestVersionLiestKeineKonfiguration` |
| Konfiguration aus `/src` gelesen, Exit 2 bei ungültiger | **grün** (F-1) |
| Andere stdout-Zeile bei ungültiger Konfiguration im Arbeitsverzeichnis | **grün** (F-2) |
| Image mit gemounteter ungültiger `/src/.a-check.yml`, `--version` | Exit 0, richtige Zeile — das heutige Verhalten stimmt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Ausgabeform, Exit-Codes, Alleinstellung und Vorrang von `--help` (`SPEC-CLI-001` gegen Code und elf Aufrufe am Image) | geprüft, ohne Befund außer F-8 |
| `AC-FA-CLI-003`: neue Begründung der tag-freien Handbuch-URL, inhaltlich gleich in Lastenheft, Spezifikation und Code-Kommentar; kein lebendes Dokument trägt die alte Begründung | geprüft, ohne Befund |
| Referenz-Richtung: keine ADR-, Slice- oder Commit-Verweise in den geänderten Spec-Stellen; Versions-Bump und Historie-Zeile in beiden Dateien | geprüft, ohne Befund |
| `AC`-Form: drei Pfade, Out-of-Scope, expliziter Anker | geprüft, ohne Befund außer F-1 |
| `Dockerfile`: Linker-Pfad, `ARG` erst nach `COPY`, Stufen `lint`, `test` und `coverage` ohne `VERSION`; Verträglichkeit mit `ADR-0043` | geprüft, ohne Befund |
| `tools/image-test.sh` (1c): Label und Ausgabe gegen dieselbe erwartete Version, nativ und im Container, ohne Mount | geprüft, ohne Befund außer F-3 |
| `--print-graph` nach dem Herauslösen: Rumpf wortgleich, `make image-test` (2b) grün | geprüft, ohne Befund außer F-9 |
| Handbuch-Aussage zu Images bis `v0.26.0`: am veröffentlichten Image `v0.26.0` gemessen, Exit 2 | geprüft, ohne Befund |
| Hard Rules §3.1–§3.7, darunter reine `git mv`-Commits, keine Suppression, Kommentare im Indikativ | geprüft, ohne Befund |
| CHANGELOG `[Unreleased]`, Lastenheft-Stand in der Release-Anleitung | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Bedingung ohne Mutation · Testbeschreibung weiter als Assertion ·
Zusage weiter als ihre Durchsetzung · Aufzählung hinkt der Vertragsänderung hinterher ·
Anleitung am plattformgebundenen Ort · Eingabeform im Vertrag nicht benannt ·
Plan nach Umsetzung nicht nachgeführt

## Verdikt

**Merge-blockierend:** ja — wegen F-1 (MEDIUM), vor der Closure zu klären. Das heutige Verhalten des
Binarys verletzt den Vertrag nicht; offen ist die Formulierung des Kriteriums und sein Beleg.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure
§7. Der Report ersetzt keine Verifikation — DoD und Spec prüft der Verifier separat.
