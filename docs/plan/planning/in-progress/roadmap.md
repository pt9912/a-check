# Roadmap

**Format-Regel:** Die Roadmap ist eine Reihenfolge von **Wellen**, keine Reihenfolge von Terminen
(Baseline-Regelwerk `modul-06-roadmap.md`). Termine werden — falls überhaupt — als Konsequenz der
Wellen-Schätzung gezeigt, nicht als Treiber. Was ein einzelner Slice geliefert und gelernt hat,
steht in **seiner** Closure-Notiz unter `done/`, nicht hier.

> **Hinweis zur Slice-Buchführung.** Die abgeschlossenen Slices liegen als
> Planning-Harness-Dateien unter `done/` (retroaktiv nachgezogen, Regelwerk
> Modul 5) mit Closure-Notiz + Lerneintrag; ab `slice-004` entstehen sie
> regulär über den Lifecycle (`open → next → in-progress → done`).

---

## Offene Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Roadmap-Struktur — der Abschnitt
ist **derivativ**: Der Zustand sind die flachen Welle-Dateien; woran gearbeitet wird, sagt das
`Welle:`-Feld der Slices in `in-progress/`. Ziel, Trigger und Closure-Kriterien stehen in der
Welle-Datei, nicht hier.

Nichts in Arbeit.

**Woran gerade gearbeitet wird, sagt `ls docs/plan/planning/in-progress/` — nicht diese
Datei.** Wellenlose Arbeit erscheint in der Roadmap nicht; ihr Zustand ist die
Verzeichnis-Position (Baseline-Regelwerk `modul-06-roadmap.md` §Wann Arbeit eine Welle
braucht). Der Ruhe-Marker steht genau dann, wenn das Verzeichnis leer ist, und nennt dabei
keinen Namen: Ein Name wäre eine zweite Quelle für denselben Zustand und altert
(`seit slice-186`).

## Nächste Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Roadmap-Struktur, Bullet
*Nächste Wellen* — die geordnete Vorschau: je Zeile Welle, Trigger als beobachtbare Bedingung,
wichtigste Slices und geschätzter Aufwand (S/M/L, kein Termin).

| Welle | Trigger (beobachtbar) | Wichtigste Slices | Aufwand |
|---|---|---|---|
| driving/driven-Vertiefung (Teil A) | ein Konsument mit Richtungs-**Namen**, die die Grammatik treffen, **plus** geklärte Verhaltens-Neutralität | [slice-013](../open/slice-013-driving-driven-vertiefung.md) | M |
| Namespace-Auflösung (C#) | ein C#-Konsument, dessen Namespace ≠ Verzeichnis ist | Folge-ADR + Backend-Slice | M |
| Ziel-seitige Abdeckung | eine der drei Bedingungen aus [slice-045 §0](../open/slice-045-intern-extern-dateimenge.md) tritt ein | [slice-045](../open/slice-045-intern-extern-dateimenge.md) | M |

_(Kein fixer Termin — Wellen feuern auf Trigger. Abgeschlossene Wellen stehen ausschließlich im
Closure-Log.)_

## Meilensteine

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Welle ≠ Meilenstein ≠ Release.

| Meilenstein | Welle(n) | Trigger | Status |
|---|---|---|---|
| M1: Spec-Fundament steht | welle-01/02 | Lastenheft + Spezifikation + Architektur + Fundament-ADRs committet | **erreicht** (2026-06-21) |
| M2: Dogfooding | welle-03 | `arch-check` gegen [AC-QA-02](../../../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) grün — a-check prüft die eigene Architektur | **erreicht** (2026-06-21) |
| M3: erstes GHCR-Release + Pilot-Einbindung | welle-05 | erstes veröffentlichtes Image plus ein realer externer Konsument | **erreicht** (2026-07-05) — v0.1.0…v0.11.0 released; **zwei reale Konsumenten**: b-cad (C++, `.a-check.yml` + `a-check.mk`@v0.9.0 + `arch-check.sh` auf 75-Zeilen-P-Rest, 2026-07-04) und belief-agent (Kotlin/KMP, v0.11.0 adoptiert + Erfolg gemeldet 2026-07-05) |

## Abhängigkeitsgraph

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Roadmap-Struktur — die
Abhängigkeit steht als beobachtbare Bedingung in der `Trigger`-Spalte **und** als gerichtete Kante
hier; eine Welle, die ohne fertige Vorgängerin nicht starten kann, ist eine Phantom-Welle.

```mermaid
flowchart LR
    W0[welle-00-bootstrap]
    W1[welle-01-fundament]
    W2[welle-02-spec]
    W3[welle-03-implementierung]
    W4[welle-04-durchsetzungsschicht]
    W5[welle-05-release]
    W10[welle-10-regel-engine-generalisierung]

    W0 --> W1 --> W2 --> W3 --> W4 --> W5 --> W10
```

## Abgeschlossene Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Roadmap-Struktur.

| Welle | Abschluss | Closure-Beleg |
|---|---|---|
| welle-00-bootstrap | 2026-06-20 | Harness-Trias + Lastenheft 0.1.0 + Doku-Gate `make doc-check` ([CHANGELOG](../../../../CHANGELOG.md)) |
| welle-01-fundament | 2026-06-21 | [slice-001](../done/welle-01/slice-001-fundament-adrs.md) §7 — Fundament-ADRs [ADR-0001](../../adr/0001-go-impl-sprache.md)…[ADR-0004](../../adr/0004-distribution-image-mk.md) `Accepted` |
| welle-02-spec | 2026-06-21 | [slice-002](../done/welle-02/slice-002-architektur-spezifikation.md) §7 — Technik-/Sicht-Stratum (`SPEC-*`/`ARC-*`) |
| welle-03-implementierung | 2026-06-21 | [slice-003](../done/welle-03/slice-003-implementierung-gates.md) §7 — Go-Implementierung + Gates; [ADR-0005](../../adr/0005-lint-profil.md)/[ADR-0006](../../adr/0006-coverage-gate.md) `Accepted` |
| welle-04-durchsetzungsschicht | 2026-06-21 | [slice-004](../done/welle-04/slice-004-durchsetzungsschicht.md) §4 — Meta-Gates `gate-consistency`/`record-gates` + `.claude`-Stop-Hook |
| welle-07-command-guard | 2026-06-21 | [slice-005](../done/welle-07/slice-005-command-guard.md) §4 — PreToolUse-Command-Guard (Tool-Call-Gate); Durchsetzungsschicht vollständig |
| welle-08-ci | 2026-06-21 | [slice-006](../done/welle-08/slice-006-ci-pipeline.md) §4 — PR-/Push-CI (`ci.yml`): `make ci` (+ `image-test`) + `make trace-check`; Dockerfile-OCI-Labels |
| welle-09-commit-hook | 2026-06-21 | [slice-008](../done/welle-09/slice-008-commit-msg-hook.md) §4 — lokaler `commit-msg`-Hook (`.githooks` + `make hooks`) |
| welle-10-regel-engine-generalisierung | 2026-06-23 | [slice-012](../done/welle-10/slice-012-driving-driven-layerof.md) §7 — Rollen-Dispatch + 4-Schichten-Modell + `driving`/`driven`-Richtung + `LayerOf` längster-literaler-Präfix; [ADR-0009](../../adr/0009-rollen-basierter-regel-dispatch.md)…[ADR-0013](../../adr/0013-layerof-laengster-praefix.md) `Accepted`. Carry-forward: [slice-013](../open/slice-013-driving-driven-vertiefung.md) |
| welle-06-sprach-backends | 2026-07-03 | [slice-022](../done/welle-06/slice-022-typescript-backend.md) §8 — vier Backends geliefert: Java ([slice-014](../done/welle-06/slice-014-java-backend.md)), Python ([slice-020](../done/welle-06/slice-020-python-backend.md)), C# ([slice-021](../done/welle-06/slice-021-csharp-backend.md)), TypeScript ([slice-022](../done/welle-06/slice-022-typescript-backend.md)); Auflösung `fixed-root` ([ADR-0016](../../adr/0016-resolution-sprach-parametrisch.md)) + `relative` ([ADR-0017](../../adr/0017-relative-resolution-modus.md)); `namespace` bleibt reserviert (Folge-Slice bei realem Pilot) |
| welle-11-dcheck-pilot-deltas | 2026-07-03 | [slice-023](../done/wellenlos/slice-023-dcheck-pilot-deltas.md) §4 — `tech.adapter`-Liste + `composition_root: allow\|forbid` + `exclude` ([ADR-0018](../../adr/0018-exclude-scan-scope.md) `Accepted`, Lastenheft/Spez 0.14.0), veröffentlicht in `v0.8.0` — d-check-Umstellung entsperrt |
| welle-12-regelwerk-migration | 2026-08-09 | [`done/welle-12-results.md`](../done/welle-12-results.md) — **erster realer Durchlauf der Fünf-Schritt-Prozedur**. Migration `v1.3.0` → `v3.5.2` in sechs Etappen ([slice-046](../done/welle-12/slice-046-regelwerk-v352-migration-analyse.md)…[slice-067](../done/welle-12/slice-067-roadmap-form.md)) plus der Nachlauf des ersten unabhängigen Reviews ([slice-068](../done/welle-12/slice-068-phony-vollstaendig.md)…[slice-078](../done/welle-12/slice-078-rollen-uebergaben.md)). Verifikation: `make ci` Exit 0, alle 33 Slices in `done/`, jedes belegte False-Green mit Gegenprobe. Carveout-Bestand null |
| welle-13-konsumenten-befunde | 2026-08-09 | [`done/welle-13-results.md`](../done/welle-13-results.md) — **erster Durchlauf mit Welle-Plan-Datei** (sie wanderte per `git mv` nach `done/`, womit Schritt 3 erstmals vollständig belegt ist). Sechs Change Requests aus einem realen Fremdrepo-Einsatz, sechs Slices ([slice-081](../done/welle-13/slice-081-heuristik-diagnose.md)…[slice-086](../done/welle-13/slice-086-forbidden-constructs-fail-closed.md)), vier ADRs ([ADR-0030](../../adr/0030-kein-digest-im-generierten-fragment.md)…[ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md)). Ergebnis: drei Laufzeit-Diagnosen auf einer Achse — Datei ohne Schicht, Zeile ohne Kante, Ziel ohne Schicht. Verifikation: `make ci` Exit 0, Carveout-Bestand null, alle sieben lokalen Konsumenten-Konfigurationen laden unverändert |
| welle-15-regelwerk-v650-migration | 2026-09-07 | [`done/welle-15-results.md`](../done/welle-15-results.md) — Regelwerk-Migration `v6.2.0`→`v6.5.0`, drei Releases übersprungen. Sechs Slices ([slice-174](../done/welle-15/slice-174-regelwerk-v650-delta-analyse.md)…[slice-179](../done/welle-15/slice-179-etappe-b-adaptions-durchgang-v650.md)), fünf Etappen. **Keine neue Adaption** — alle sieben aktiven bleiben. Verifikation: `make ci` Exit 0, Carveout-Bestand null, ein vendorter Stand. Zwei Register-Einträge erreichten die Schwelle: `review-geltungsbereich-zu-eng` **verkörpert** in [`AGENTS.md`](../../../../AGENTS.md) §5, `verweis-auf-wandernden-slice` mit benannter Lücke → [slice-180](../done/wellenlos/slice-180-slice-mv-dritte-verweis-form.md) |
| welle-14-regelwerk-v610-migration | 2026-09-06 | [`done/welle-14-results.md`](../done/welle-14-results.md) — Regelwerk-Migration `v6.0.0`→`v6.2.0`, während der Laufzeit auf `v6.2.0` retargeted. Sieben Slices ([slice-161](../done/slice-161-regelwerk-v610-delta-analyse.md)…[slice-167](../done/slice-167-etappe-a-vendoring-v620.md)), drei neue Adaptionen ([MR-018](../../../../harness/conventions.md#mr-018)/[MR-019](../../../../harness/conventions.md#mr-019)/[MR-020](../../../../harness/conventions.md#mr-020)). **Erster Durchlauf mit unabhängigem Review je Slice** statt Selbst-Review. Verifikation: `make ci` Exit 0, Carveout-Bestand null. `BEO-GATE/pruefer-ohne-gegenstand-oder-aufruf` erreichte 3× — Folge-Slice [slice-168](../done/wellenlos/slice-168-pruefer-kalibrierungs-selbsttest.md) |
| welle-16-shapes-sollform | 2026-10-06 | [`done/welle-16-results.md`](../done/welle-16-results.md) — Change Request „Sollform je Datei“: [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012) mit [ADR-0041](../../adr/0041-shapes-sollform-je-datei.md), drei Slices ([slice-209](../done/welle-16/slice-209-shapes-spec-first.md)…[slice-211](../done/welle-16/slice-211-shapes-exact-und-unused.md)), ausgeliefert mit `v0.21.0`. Verifikation: `make ci` Exit 0, Gegenprobe am Leitfall gegen das publizierte Image (grün → rot mit gesehenem Befund), Carveout-Bestand null; [MR-024](../../../../harness/conventions.md#mr-024) mit dem Release aufgelöst |
| welle-17-shapes-generischer-dialekt | 2026-10-07 | [`done/welle-17-results.md`](../done/welle-17-results.md) — benannte `shapes`-Dialekte `gomod` und `json` für [AC-FA-RULE-012](../../../../spec/lastenheft.md#ac-fa-rule-012) mit [ADR-0042](../../adr/0042-shapes-benannte-dialekte-gomod-json.md), drei Slices (slice-212…slice-214), ausgeliefert mit `v0.22.0`. Verifikation: `make ci` Exit 0, Gegenprobe an Kopien realer `go.mod` und `package.json` gegen das publizierte Image (grün → rot mit gesehenem Befund), Carveout-Bestand null |
| welle-18-multi-arch-image | 2026-10-07 | [`done/welle-18-results.md`](../done/welle-18-results.md) — Multi-Arch-Image `linux/amd64` + `linux/arm64` für [AC-FA-DIST-001](../../../../spec/lastenheft.md#ac-fa-dist-001--distribution-image---print-mk-a-checkmk)/[AC-FA-DIST-002](../../../../spec/lastenheft.md#ac-fa-dist-002) mit [ADR-0043](../../adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md), drei Slices (slice-216…slice-218), ausgeliefert mit `v0.23.0`. Verifikation: `make ci` Exit 0, Release-Pipeline mit nativem arm64-Test grün, derselbe Index-Digest auf GHCR und Docker Hub, Carveout-Bestand null |
| welle-19-gradle-konsument-wuensche | 2026-12-02 | [`done/welle-19-results.md`](../done/welle-19-results.md) — sieben Issues eines Kotlin-Gradle-Konsumenten (#15, #21, #16, #20, #19, #14, #23) hinter Opt-ins: [AC-FA-EXTRACT-002](../../../../spec/lastenheft.md#ac-fa-extract-002), [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) erweitert, [AC-FA-RULE-013](../../../../spec/lastenheft.md#ac-fa-rule-013)…[AC-FA-RULE-016](../../../../spec/lastenheft.md#ac-fa-rule-016) mit [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md)…[ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md), zwölf Slices (slice-234…slice-249), Lastenheft 0.37.0, noch nicht veröffentlicht. Verifikation: `make ci` Exit 0, Gegenprobe vorwärts 11 Befunde in acht Regeln, Gegenprobe rückwärts 13 Konsumenten byte-gleich zu `v0.24.0`, Carveout-Bestand null |
| welle-20-gradle-konsument-nice-to-have | 2026-12-02 | [`done/welle-20-results.md`](../done/welle-20-results.md) — die Stufe *Nice to have* aus #25 (#22, #24): [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) nennt den getroffenen Text, [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml) um `target_by_file` erweitert ([ADR-0054](../../adr/0054-zielschicht-aus-der-gefundenen-datei.md) `Accepted`); Rückwärts-Gegenprobe gegen `v0.25.0` byte-gleich an zehn Konfigurationen |
| welle-21-befund-datensatz-und-bericht | 2026-12-31 | [`done/welle-21-results.md`](../done/welle-21-results.md) — #18 und #17: [AC-FA-CONF-003](../../../../spec/lastenheft.md#ac-fa-conf-003) (`rule_ids`, `id`) und [AC-FA-CLI-005](../../../../spec/lastenheft.md#ac-fa-cli-005) (`--format json`/`junit`) mit [ADR-0055](../../adr/0055-befund-als-datensatz.md) `Accepted`, noch nicht veröffentlicht; Rückwärts-Gegenprobe gegen `v0.27.0` byte-gleich an 27 lokalen Bäumen |
| welle-22-ausnahmen | 2026-12-31 | [`done/welle-22-results.md`](../done/welle-22-results.md) — #13: [AC-FA-CONF-004](../../../../spec/lastenheft.md#ac-fa-conf-004) (`exceptions`, `--today`) mit [ADR-0056](../../adr/0056-befristete-ausnahmen.md) `Accepted`, noch nicht veröffentlicht; Rückwärts-Gegenprobe gegen `v0.28.0` byte-gleich an 35 lokalen Konfigurationen |

## Historische Trigger-Verschiebungen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` §Roadmap-Struktur, Bullet
*Historische Trigger-Verschiebungen* — das Drift-Log: **nur** Umplanungen (Trigger verschoben,
präzisiert, ersetzt; Slice oder Welle umgehängt), keine Schließungen und keine erreichten
Meilensteine — sonst führt die Tabelle ein zweites Closure-Log, und zwei Logs driften.

Das **Drift-Log** (Regelwerk Modul 6, fünfter Pflicht-Abschnitt; nachgetragen in slice-053, Fund
B-12). Neben dem Closure-Log oben macht es die Vergangenheit der Roadmap auditierbar: dort steht,
*was* geschlossen wurde, hier *was sich unterwegs verschoben hat*. Eine Roadmap ohne diese Tabelle
sieht im Rückblick aus, als wäre sie immer so geplant gewesen.

Aufgenommen sind nur Verschiebungen, die im Repo **belegt** sind (Slice-Dokument, ADR oder
Roadmap-Text). Ältere Umplanungen ohne Beleg werden nicht rekonstruiert — ein erfundenes Drift-Log
wäre schlimmer als keines.

| Datum | Änderung | Grund | Beleg |
|---|---|---|---|
| 2026-12-31 | Ideen-Welle (#13, #17, #18) geteilt: #17/#18 ([slice-231](../done/welle-21/slice-231-befund-datensatz-anforderung.md), [slice-232](../done/welle-21/slice-232-befund-felder-und-regel-ids.md), [slice-233](../done/welle-21/slice-233-bericht-json-junit.md)) als `welle-21-befund-datensatz-und-bericht` eröffnet, #13 bleibt unter *Nächste Wellen* | Maintainer-Wort zu slice-231; Ausnahmen ändern, ob etwas ein Befund ist, der Bericht nur, was er trägt | [welle-21-Plan](../done/welle-21/welle-21-befund-datensatz-und-bericht.md) |
| 2026-12-02 | `welle-19-gradle-konsument-wuensche` wächst um [slice-249](../done/welle-19/slice-249-constructs-strings-ignore-umsetzung.md): [slice-234](../done/welle-19/slice-234-constructs-strings-ignore.md) trägt nur noch Anforderung und ADR für #23, slice-249 die Umsetzung | die in slice-234 §4 vorab benannte Rückführung trat ein — die Zeichenketten-Erkennung braucht je Sprache mehr als einen Sonderfall (Rohstrings, Vorlagen, Textblöcke, Verbatim, Rust-Lifetimes) | [slice-234 §1](../done/welle-19/slice-234-constructs-strings-ignore.md) |
| 2026-12-01 | `welle-19-gradle-konsument-wuensche` von **zwölf** auf **sieben** Issues geschnitten; #22/#24 in eine Welle *Nice to have*, #13/#17/#18 in eine Ideen-Welle unter *Nächste Wellen*; [slice-231](../done/welle-21/slice-231-befund-datensatz-anforderung.md) `in-progress` → `open`, sein Spec-Entwurf zurückgenommen | GitHub-Issue #25 (Priorisierung aus Nutzersicht) stellt die Reihenfolge um und #13/#17/#18 zurück; Maintainer-Wort „neue Wellen schneiden“, „drei Wellen“ | [welle-19-Plan](../done/welle-19/welle-19-gradle-konsument-wuensche.md) §1/§6, Commit `d847dc6` |
| 2026-10-07 | Welle „Generischer `shapes`-Dialekt“ eröffnet; die zweite Trigger-Hälfte „ein zweiter Konsument mit Nicht-Kotlin-Manifest“ ist durch die **Maintainer-Anweisung** ersetzt | Maintainer-Wort; ein zweiter Konsument ist nicht belegt — als Risiko im Spec-Slice geführt, der Vertrag wird an realen Manifesten bestehender Konsumenten gemessen | [welle-17-Plan](../done/welle-17/welle-17-shapes-generischer-dialekt.md) §2 |
| 2026-07-05 | [ADR-0020](../../adr/0020-mehr-wurzel-phantom-guard.md) → `Superseded` durch [ADR-0022](../../adr/0022-datei-mengen-bewusste-mehr-wurzel-aufloesung.md) | der Phantom-Guard unterdrückte das Symptom, ohne die Ursache zu treffen — die Auflösung war wurzel-, nicht datei-mengen-bewusst | [slice-026 §8](../done/wellenlos/slice-026-kmp-mehr-root-phantom.md), [slice-027 §9](../done/wellenlos/slice-027-kmp-multimodul-resolution.md) |
| 2026-07-25 | [slice-013](../open/slice-013-driving-driven-vertiefung.md) Teil B (Port→Port) **verworfen**, Teil A (Auto-Inferenz) **vertagt** | Messung: null reale Fundstellen im Bestand; die Evidenz für Teil B beruhte auf einem Mess-Fehler (Pfad-Präfix statt Kante) | [slice-013 §0](../open/slice-013-driving-driven-vertiefung.md) |
| 2026-07-25 | Kandidat **2b** (Präfix-Allowlist) **erodiert** — bleibt gated, ohne Folge-Slice | b-cads P2 zerfällt in Kanten + Abdeckungs-Diagnose + Compiler; keiner der drei braucht die Beweislast-Umkehr | [slice-045 §5.1](../open/slice-045-intern-extern-dateimenge.md) |
| 2026-07-25 | `strict_coverage` aus [slice-043](../done/wellenlos/slice-043-schicht-abdeckung-sichtbar.md) **vertagt** | die advisory Diagnose reicht für den belegten Bedarf; die harte Variante braucht erst einen Trigger | [ADR-0029](../../adr/0029-abdeckungs-diagnose-advisory.md) |
| 2026-07-25 | [slice-045](../open/slice-045-intern-extern-dateimenge.md) **entschieden: jetzt nicht bauen** | null reale Fundstellen, erodierte Nachfrage, und a-check könnte den `fixed-root`-only-Mechanismus im eigenen `path`-Modus nicht dogfooden | [slice-045 §0](../open/slice-045-intern-extern-dateimenge.md) |
| 2026-07-25 | Regelwerk-Migration: Etappen wachsen von **vier** auf **sechs** (A · B · C · D · **E** · **F**), Reihenfolge **E vor D** | die vollständige Baseline-Lektüre brachte elf zusätzliche Funde; die Mechanik-Funde schaffen die Sensoren, an denen die Form-Funde hängen | [slice-048 §5](../done/welle-12/slice-048-modul-delta-lesen.md) |
| 2026-07-25 | `nolintlint` als geplante Umsetzung von B-11 **verworfen**, Ersatz `make suppression-check` | Negativ-Probe: der Linter prüft Wohlgeformtheit, nicht Existenz — ein wohlgeformtes `//nolint` ließ `make lint` grün | [slice-049 §1.1](../done/welle-12/slice-049-mechanik-sensoren.md) |
| 2026-08-09 | `welle-13-konsumenten-befunde` **geschlossen**; *Aktuelle Welle* bleibt **leer**, statt die erste Zeile aus *Nächste Wellen* nachrücken zu lassen | Schritt 5 der Closure-Prozedur sieht das Nachrücken vor, aber alle drei gelisteten Wellen sind trigger-gebunden und **kein** Trigger ist gefeuert. Eine Welle ohne eingetretene Beginn-Bedingung zu eröffnen, höhlt die Trigger-Disziplin aus, die dieselbe Roadmap einfordert | [`welle-13-results.md`](../done/welle-13-results.md), Abschnitt *Aktuelle Welle* |
| 2026-08-09 | `welle-13-konsumenten-befunde` wächst von **vier** auf **sechs** Slices | der Konsument reichte die Befunde als sechs formale Change Requests nach; `CR-2` (Schicht ohne auflösende Importe) und `CR-4` (`forbidden_constructs` still wirkungslos) waren in der ersten Meldung nicht enthalten. `CR-2` ist der schwerste: eine Konfiguration, die **vollständig grün und vollständig blind** ist | [`welle-13-konsumenten-befunde.md`](../done/welle-13/welle-13-konsumenten-befunde.md) §4, [slice-085](../done/welle-13/slice-085-schicht-ohne-aufloesung.md), [slice-086](../done/welle-13/slice-086-forbidden-constructs-fail-closed.md) |
| 2026-08-09 | `welle-12-regelwerk-migration` **erneut geschlossen** — diesmal nach der Fünf-Schritt-Prozedur, mit [`done/welle-12-results.md`](../done/welle-12-results.md) | der zurückgezogene Abschluss (Zeile darunter) war nach Modul-6-Ausgang **(a)** erfolgt; nach Abarbeitung aller Review-Findings ist das Closure-Kriterium erstmals **erfüllt statt behauptet**. `F-7` — der übersprungene erste Prozedur-Lauf — löst sich damit durch den Durchlauf selbst | [`welle-12-results.md`](../done/welle-12-results.md), `make ci` Exit 0 |
| 2026-08-09 | `welle-12-regelwerk-migration`: **Closure zurückgezogen**, Welle zurück nach *Aktuelle Welle*. Zugleich verlässt die Zeile „unabhängiges Review der Migration" *Nächste Wellen* — ihr Trigger ist gefeuert | Der erste Review außerhalb der Claude-Modellfamilie widerlegte das Closure-Kriterium „alle Slices in `done/`": [slice-046](../done/welle-12/slice-046-regelwerk-v352-migration-analyse.md) liegt weiterhin in `open/`. Dazu 11 HIGH — darunter fünf Sensoren, die falsch-grün melden, und die Selbst-Ausnahme von der eigenen Closure-Prozedur. Damit gilt Modul-6-Ausgang **(b)** statt des bisherigen **(a)** („der Audit fällt durch") | [Review-Report 2026-08-09](../../../reviews/archiv/2026-08-09-welle-12-unabhaengig.md) |
