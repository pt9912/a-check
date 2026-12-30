# Review-Report: slice-251 — 2026-12-30

**Review-Art:** Harness-Doku und Planung — unabhängiger Lauf in frischem Kontext, kein Selbst-Review.
Geprüft gegen Plan, ADRs, Hard Rules und Konventionen, dazu jede Aussage der neuen Zeile gegen den Bestand.

**Gegenstand:** Commit-Range `2762c8bd..a131d15a` (zwei Commits: `9f010063`, `a131d15a`); Plan `slice-251`.

**Skill:** `.harness/skills/reviewer.md` @ `e0aed944` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-30

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-251` (Stand `a131d15a`), Anlass `BEO-HARNESS/composition-root-ohne-sub-area`
- `v6.13.0` · `regelwerk/grundlagen-bootstrap.md` §Was ist eine Sub-Area?
- `v6.13.0` · `regelwerk/grundlagen-harness-dateien.md` §harness/conventions.md als Konventionsspeicher
- `ARC-002` bis `ARC-007`, `SPEC-CLI-001`, `SPEC-CLI-002`, `SPEC-DIST-001`, `AC-FA-CLI-001` bis `AC-FA-CLI-004`
- `AGENTS.md` §3 und §5, `harness/rules/mess-regeln.md`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Der Begründungssatz ist in beiden Hälften falsch. **Reihenfolge:** Die Port-Scope-Meldung kam mit `3c903a07` in den Code und erst danach mit `14bb25f8` in `SPEC-CLI-001`; dessen Message sagt selbst, sie „stand nur in der ADR und im Code“. **Kennungen:** Die Schalter `--print-config` und `--print-mk` sind unter `AC-FA-DIST-001`/`SPEC-DIST-001` festgelegt, nicht unter `AC-FA-CLI-*`/`SPEC-CLI-*`. `ARC-006` selbst verweist für die zwei Schalter auf `SPEC-DIST-001`. | Skill §Klassifikation (nachweislich falsche Tatsachenbehauptung) | `harness/conventions.md:294` | ja — `git show 14bb25f8^:spec/spezifikation.md` ohne „Port-Scope-Diagnose“; `spec/lastenheft.md:1118` | Sammelaussage deckt ihre Menge nicht |
| F-2 | MEDIUM | Der neue DoD-Punkt nennt als „die offenen Slices, deren Plan `internal/cli/` nennt“ drei Slices. `slice-045` liegt in `open/` und führt `internal/cli` in §6 als zu änderndes Modul; er fehlt, und einen Sub-Area-Abschnitt hat er nicht. `slice-231` nennt `internal/cli/cli.go` ebenfalls, dort nur als Lesegegenstand. | Plan §2, §3; `harness/rules/mess-regeln.md` (Menge zweimal zählen) | `docs/plan/planning/in-progress/slice-251-sub-area-composition-root.md:37`, `docs/plan/planning/open/slice-045-intern-extern-dateimenge.md:214` | ja — `grep -rl internal/cli docs/plan/planning/open` nennt fünf Dateien | Sammelaussage deckt ihre Menge nicht |
| F-3 | LOW | Die Zeile beansprucht „Exit-Codes“ und `SPEC-CLI-*` ohne Grenze zu `ADAPT`. Die Codes `0`/`1` und das Befund-Format aus `SPEC-CLI-001` erzeugt der Report-Adapter (`ARC-005`), den Renderer aus `SPEC-CLI-002` der Graph-Adapter (`ARC-007`); beide liegen unter `internal/adapter/`. Bei der Composition Root liegt nur Exit `2`. Achse 2 verlangt eine Inventur-Linie ohne Mitziehen der Nachbar-Sub-Area. | `v6.13.0` · `regelwerk/grundlagen-bootstrap.md` §Was ist eine Sub-Area?; `ARC-005`, `ARC-006`, `ARC-007` | `harness/conventions.md:294`, `internal/adapter/driven/report/report.go:44`, `spec/architecture.md:75` | nein | Inventur-Linie überlappt die Nachbar-Sub-Area |
| F-4 | LOW | Die Strukturregel „nur hier werden Adapter an Ports verdrahtet“ trifft auf den Code zu, ihre Belege tragen das „nur“ aber nicht. Der Zeiger führt auf `ARC-006` in §2, dort steht „verdrahtet Adapter an den Kern“; der Satz mit „nur“ und „Ports“ steht in §3 der Architektur. `composition_root` in `.a-check.yml` **nimmt aus**, es verbietet die Verdrahtung andernorts nicht; ein Paket außerhalb der drei Schichten, das Adapter importiert, ergäbe nur den Abdeckungs-Hinweis. | `harness/rules/mess-regeln.md` (eine Zusage nennt den Lauf, der sie hält) | `harness/conventions.md:294`, `spec/architecture.md:76`, `spec/architecture.md:95`, `.a-check.yml:20` | nein | Zusage weiter als ihre Durchsetzung |
| F-5 | INFO | Die drei nachgezogenen §8 behalten ihre Sichtung vom 2026-12-01: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` als 2×, heute fünf Belege und *verkörpert*; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` als 1×, heute drei und *verkörpert*. Die Stände sind datiert und waren vor diesem Diff veraltet; die Sichtung ist vor der Umsetzung dieser Slices fällig. | `v6.13.0` · `regelwerk/modul-05-planning-harness.md` §Zwei Schritte vor der Modus-Begründung | `docs/plan/planning/open/slice-232-befund-felder-und-regel-ids.md:88`, `docs/plan/planning/open/slice-233-bericht-json-junit.md:86`, `docs/plan/planning/open/slice-245-ausnahmen.md:84` | ja — Zahl der Dateien in `evidence/` | Datierte Sichtung überholt |

**Adversarische Gegenprobe zu F-1.** Geprüft, ob `SPEC-CLI-001` die Port-Scope-Meldung vor dem Code unter
anderem Namen trug: Im Stand vor `14bb25f8` kommt „Port-Scope-Diagnose“ nicht vor, und `fe01086a` (Spec vor dem
Code) ändert nur die Scope-Ableitung. Geprüft, ob `AC-FA-CLI-*` die zwei Schalter festlegt: `AC-FA-CLI-003` und
`AC-FA-CLI-004` erwähnen sie (Handbuch-URL, unzulässige Kombination), ihre Ausgabe legt `AC-FA-DIST-001` fest.
Der Befund bleibt. Der Modus Greenfield ist davon nicht berührt: Für die übrigen Meldungen steht der Vertrag im
Bestand, und die späte Stelle ist nachgezogen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Achse 1 (eigene `MR` plausibel): „eine Meldung geht auf stderr und lässt den Exit-Code unberührt“ oder „Verdrahtung nur hier“ wären formulierbar; die Achse verlangt *könnte*, nicht *trägt* | geprüft, ohne Befund |
| Achse 2 (Inventur-Linie): Usage, `--version`, Hinweis-Blöcke und Exit 2 sind als Paar Code gegen `SPEC-CLI-001` abgleichbar | geprüft, ohne Befund außer F-3 |
| Achse 3 (Pfad-Familie): `cmd/`, `internal/cli/`; dieselben zwei Globs stehen in `.a-check.yml` | geprüft, ohne Befund |
| Aggregation `cmd/` und `internal/cli/`: `cmd/a-check/main.go` ruft nur `cli.Run` auf und trägt keinen eigenen Trigger — **eine** Sub-Area | geprüft, ohne Befund |
| Zuordnung zu `ADAPT` statt eigener Zeile: Adapter importieren einander nicht, die Composition Root importiert alle vier; `internal/adapter/` enthält nur `driven/`; Achse 1 divergiert | geprüft, ohne Befund |
| Verdrahtung im Code: außerhalb der Tests importiert nur `internal/cli/cli.go` Adapter-Pakete; deren `New()` liefert den Port-Typ | geprüft, ohne Befund außer F-4 |
| Hinweis-Blöcke in `internal/cli/cli.go` (Abdeckung, Grenze, Textmodell, `strings: ignore`, Build, Auflösung, Port-Scope, Kanten-Zyklus): jeder steht heute in `SPEC-CLI-001` oder `SPEC-CLI-002` | geprüft, ohne Befund außer F-1 |
| Kürzel `CLI`: kurz, GROSS, in der Tabelle frei, kein `BEO-CLI/` im Bestand. Das Lastenheft führt `CLI` auch als Bereichskürzel — anderer Namensraum, anderer Umfang (`DIST` trägt zwei Schalter); keine Kollision | geprüft, ohne Befund |
| Text um die Tabelle („Alle Sub-Areas mit Modus stehen auf Greenfield“, Qualifikation, Kürzel-Absatz) | geprüft, bleibt richtig |
| Andere Aufzählungen der Sub-Areas: `AGENTS.md`, `harness/`, `docs/plan/planning/README.md`, Register-README (nennt Verzeichnisse, nicht Kürzel), `.claude/commands/`, `tools/`, `.d-check.yml` | geprüft, keine nachzuziehen |
| Übrige offene Slices: `slice-013` nennt `internal/cli` nicht; `slice-244` ist ein Vertrags-Slice und liest `cli.go` nur | geprüft, ohne Befund außer F-2 |
| Abgrenzung §1: keine archivierten Slices, keine Beobachtung umgehängt, `internal/cli/` unverändert | geprüft, eingehalten |
| Plan-Änderung vor der Umsetzung, Commit-Scope `(planning)`, Kennung je Message | geprüft, ohne Befund |
| Breiterer Pflicht-Blick (`AGENTS.md` §1): Source Precedence und ID-Schema unberührt; kein `MR` nötig, wie bei der Zeile `HARNESS` (`slice-101`) | geprüft, ohne Befund |
| `AGENTS.md` §3.1–§3.7: die Zeile beschreibt den Zustand, keine Chronik; `seit slice-251` ist der Herkunfts-Anker | geprüft, ohne Befund |

## Messungen

| Lauf | Ergebnis |
|---|---|
| `make doc-check`, `make doc-structure`, `make doc-planning`, `make arch-check`, `make verify-observations` (Stand `a131d15a`) | je Exit 0 |
| `make commit-scope-check RANGE=HEAD~2..HEAD`, `make trace-check RANGE=HEAD~2..HEAD` | je Exit 0 |

**Geltungsbereich:** Keiner dieser Läufe prüft den Inhalt der Modus-Tabelle; F-1 bis F-4 sind an Text, Code und
`git`-Historie gelesen. Die Reihenfolge *Spec vor Code* ist für die Port-Scope-Meldung belegt, nicht für jede
Meldung einzeln durchgezählt. **Nicht** gelaufen: `make gates`, `make verify`, `make ci`. **Nicht** geprüft: die
DoD (Sache des Verifiers) und archivierte Slices.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Sammelaussage deckt ihre Menge nicht (2 Funde, ein Vorgang) ·
Inventur-Linie überlappt die Nachbar-Sub-Area · Zusage weiter als ihre Durchsetzung · Datierte Sichtung überholt

## Verdikt

**Merge-blockierend:** ja — wegen F-1 (HIGH) und F-2 (MEDIUM), beide vor der Closure zu klären. Die Entscheidung
selbst trägt: eine eigene Sub-Area, der Schnitt `cmd/` plus `internal/cli/`, das Kürzel `CLI` und der Modus
Greenfield. Offen ist der Wortlaut der Begründung und die Vollständigkeit der Slice-Liste.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure
§7. Der Report ersetzt keine Verifikation — DoD und Spec prüft der Verifier separat.
