# slice-225 — Lint-Pin auf ein golangci-lint mit Go ≥ 1.27.2, dann `go 1.27.2` im `go.mod`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — die Closure-Bedingung wäre die eigene DoD.

**Bezug:** [ADR-0005](../../adr/0005-lint-profil.md) (Lint-Profil),
[ADR-0044](../../adr/0044-dependabot-docker-woertliche-tags.md) (der Kanal; Dependabot hebt die Basis-Images),
[AC-QA-03](../../../../spec/lastenheft.md#ac-qa-03--reproduzierbarkeit) (digest-gepinnte Basis).

**Berührte Spec-Stellen:** — · Der Slice berührt kein Spec-Stratum.

**Verantwortlich:** Claude — Maintainer-Wort 2026-12-30: umsetzen.

**Autor:** Claude. **Datum:** 2026-10-10.

**Lerneintrag — Form:** neuer Sensor.

---

## 1. Ziel und Abgrenzung

**Ziel:** Die `go`-Direktive in `go.mod` und `tools/archive-wave/go.mod` steht auf `1.27.2`
(Maintainer: „Go ≥ 1.27.2"), und `make lint` bleibt dabei hermetisch und grün. Voraussetzung ist
ein golangci-lint-Image, dessen **Programm** mit Go ≥ 1.27.2 gebaut ist: slice-224 hat gemessen,
dass `go 1.27.2` unter dem gepinnten `v2.13.2` (Programm und Image mit Go 1.27.0) eine Toolchain
aus dem Netz nachlädt und die Typprüfung bricht (`export data version 5 is greater than maximum
supported version 4`). Auch `v2.14.0`, Stand 2026-10-10 das neueste Tag, bringt nur Image-Go
1.27.1 und ein mit 1.27.0 gebautes Programm.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Die Build-Toolchain.** *Bestand bleibt bewusst stehen*: `golang:1.27.2` ist seit slice-224
  gepinnt; die CVE-Frage ist damit beantwortet, hier geht es nur um Lint und Mindestversion.
- **Ein Release.** *Ein anderer Vorgang*: Lint-Pin und `go`-Direktive ändern das ausgelieferte
  Image nicht; ein Release folgt mit der nächsten Produktänderung.
- **Neue Linter oder Profil-Änderungen**, die ein neues golangci-lint mitbringt. *Ein anderer
  Vorgang*: meldet das neue Release neue Befunde, werden sie behoben, nicht das Profil gelockert —
  eine Lockerung wäre eine ADR ([AGENTS.md](../../../../AGENTS.md) §3.6).

## 2. Definition of Done

- [x] Die `FROM`-Zeile der `lint`-Stage im `Dockerfile` auf das neue Tag samt Digest gehoben (der
      Dependabot-PR dafür, sobald das Release erscheint, oder von Hand); gemessen: Programm **und**
      Image-Go ≥ 1.27.2. Die Version steht nur dort — kein Makefile, keine `ARG`.
- [x] `go 1.27.2` in `go.mod` und `tools/archive-wave/go.mod`; `make lint` lädt keine Toolchain
      nach (Lint-Lauf ohne `toolchain`-Download in der Ausgabe).
- [x] CHANGELOG `[Unreleased]`, falls die Mindestversion für Konsumenten sichtbar ist (Bau aus
      Quellen).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make ci`, `make archive-wave-test`, `make gates` und `make verify` grün. Ein unabhängiger Review
ist nicht vorgesehen ([MR-019](../../../../harness/conventions.md#mr-019): Opt-in) — eine
Versions-Hebung mit Messung vorher und nachher.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `Dockerfile` | update | Lint-Pin (Tag + Digest in der `FROM`-Zeile); nachgetragen: `GOTOOLCHAIN=local` in der Lint-Stufe, die Durchsetzung zu „lädt keine Toolchain nach" |
| `go.mod`, `tools/archive-wave/go.mod` | update | `go 1.27.2` |
| `CHANGELOG.md` | update | nur falls für Konsumenten sichtbar |

## 4. Trigger

**Start** (`open` → `next`): ein golangci-lint-Release ist auf Docker Hub, dessen Programm mit
Go ≥ 1.27.2 gebaut ist — der Wächter ist der Dependabot-PR für das Lint-Image (`build(docker)`) — prüfbar mit `golangci-lint version` im Image („built with go1.27.2" oder
höher). Stand 2026-10-10 nicht erfüllt (`v2.14.0`: built with go1.27.0).

**Rückführungen:** `in-progress` → `open` (blockiert): das neue golangci-lint meldet Befunde, die
nicht in einer Sitzung zu beheben sind.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Das neue golangci-lint meldet neue Befunde:** ein Minor-Sprung bringt oft neue Prüfungen in
  aktivierten Linter mit. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: `make lint` meldet mit v2.16.0 0 Befunde; das Lint-Profil ist unverändert.
- **Der Trigger hat einen Wächter, aber der PR sagt nichts über die Go-Version des Programms:**
  Dependabot meldet ein neues Tag, nicht womit golangci-lint gebaut ist; die Messung im Image
  bleibt Handarbeit. — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: die Handmessung ist nicht mehr nötig — mit `GOTOOLCHAIN=local` bricht `make lint` ab, wenn das Go im
  Image älter ist als die Direktive, und das läuft in der CI jedes Dependabot-PR.

## 7. Closure-Notiz

**Lerneintrag — Form: neuer Sensor.** Die Lint-Stufe im `Dockerfile` setzt `GOTOOLCHAIN=local`: Ist das Go im
Lint-Image älter als die `go`-Direktive, bricht `make lint` mit „go.mod requires go >= …" ab, statt eine Toolchain aus
dem Netz zu laden. Bis dahin war „lädt nichts nach" eine Handmessung.

**Geliefert:** Lint-Image v2.16.0 (Dependabot-PR #26), `go 1.27.2` in `go.mod` und `tools/archive-wave/go.mod`,
`GOTOOLCHAIN=local` in der Lint-Stufe, CHANGELOG `Changed` (Bau aus den Quellen braucht Go 1.27.2 statt 1.26).

**Belege:** `make gates`, `make image-test` und `make archive-wave-test` grün. Gemessen je Lint-Image mit `go 1.27.2`:

| Lint-Image | Programm gebaut mit | Go im Image | `make lint` |
|---|---|---|---|
| v2.16.0 | 1.27.4 | 1.27.5 | grün, 0 Befunde, nichts nachgeladen |
| v2.15.0 | 1.27.0 | 1.27.2 | grün, 0 Befunde |
| v2.13.2 | 1.27.0 | 1.27.0 | rot: lädt eine Toolchain nach, die Typprüfung bricht |
| v2.13.2 mit `GOTOOLCHAIN=local` | 1.27.0 | 1.27.0 | rot: „go.mod requires go >= 1.27.2 (running go 1.27.0; GOTOOLCHAIN=local)" |

**Review:** keiner, wie in §2 geplant. `GOTOOLCHAIN=local` stand nicht im Plan und ist in §3 nachgetragen; es verschärft
ein Gate und lockert keines.

**Was hat funktioniert:** die Gegenprobe mit den älteren Images — sie zeigte, welche Go-Version den Ausschlag gibt.

**Was ging anders als geplant:** Die Startbedingung verlangte ein mit Go ≥ 1.27.2 gebautes **Programm**. Ausschlaggebend
ist das Go im **Image**. v2.15.0 erfüllte das und war seit dem 2026-11-05 gepinnt; der Slice wartete acht Wochen auf eine
Bedingung, die er nicht brauchte.

**Steering-Loop-Eintrag:** neuer Sensor — Lint-Stufe im `Dockerfile`; keine Regel aus dem Register verkörpert.

**Beobachtungs-Register (`../observations/`):** neu `BEO-PLAN/start-trigger-enger-als-die-ursache` (1×, offen);
`evidence/slice-225.md` in `BEO-GATE/guard-trifft-erwaehnung-statt-aufruf` (2×, offen).

**Folge-Slices:** keine.

**Risiken aus §6:** beide *entfallen*, je mit Begründung.

**Drei Paarungen:** Anker — kein Eintrag mit Zielort-Feld · Folge-Slice — keiner genannt · Register — beide Pfade
existieren mit nicht leerem `evidence/` (`make verify-observations`).

**Trigger-Audit, vier Klassen:** Carveout 0 offen · bootstrap-aware Gate 0 · ADR 0 fällig · Hard Rule 0.

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-30).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `GATE` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-10-10):
`BEO-GATE/versionsangabe-neben-digest-ungeprueft` (verkörpert) — Tag und Digest zusammen heben,
`make version-coherence` hält die `FROM`-Zeile lesbar (Regel 3, [`ADR-0044`](../../adr/0044-dependabot-docker-woertliche-tags.md));
`BEO-GATE/hebungskanal-haengt-an-repo-externen-schaltern` (1×) — berührt das zweite Risiko.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
