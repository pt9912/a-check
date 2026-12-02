# slice-235 — Zielschicht über Globs mit `**` in der Mitte (Opt-in)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-20 — [Welle-Plan](../welle-20-gradle-konsument-nice-to-have.md).

**Bezug:** GitHub-Issue #24; [ADR-0013](../../adr/0013-layerof-laengster-praefix.md) (Ziel-Auflösung über literale Präfixe), [ADR-0022](../../adr/0022-datei-mengen-bewusste-mehr-wurzel-aufloesung.md) (datei-mengen-bewusste Auflösung); [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) (Zielschicht), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-02: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** wird bei Closure benannt.

---

## 1. Ziel und Abgrenzung

**Ziel:** Mit einem neuen Schalter (`target_by_file` an `resolution.<sprache>`) nimmt a-check als
Zielschicht eines Imports die **Schicht der real gefundenen Datei** — dieselbe Zuordnung, die die Datei als
Quelle bekäme, auch für einen Glob mit `**` in der Mitte (`app/**/internal/**`). Ohne den Schalter bleibt die
Zielauflösung über literale Präfixe ([ADR-0013](../../adr/0013-layerof-laengster-praefix.md)) unverändert
(Maintainer-Entscheid 2026-12-01: Option statt Verhaltensänderung). Vertrag, ADR und Spezifikation zuerst
(Review vor dem Code), dann die Umsetzung im selben Slice.

**Plan-Änderungen vor dem Code** (2026-12-02, gelesen gegen `targetLayer`, `LayerOf` und die beiden ADRs):

- **Das Verfahren:** nicht „den aufgelösten Pfad gegen die Globs halten“ (das wäre ein Wildcard-Matching am
  Kandidaten-String, das [ADR-0028](../../adr/0028-ziel-glob-schattenwurf.md) als Eingriff in den Kern-Resolver
  ausdrücklich offen lässt), sondern die Schicht übernehmen, die der Scan für die gefundene Datei schon
  berechnet. Eine Zuordnung für Quelle und Ziel statt zwei (Risiko aus §6).
- **Die ADR trägt kein `Supersedes`:** [ADR-0013](../../adr/0013-layerof-laengster-praefix.md) nennt die
  Asymmetrie in den Konsequenzen als Feststellung, [ADR-0028](../../adr/0028-ziel-glob-schattenwurf.md) lässt das
  Nachrüsten unentschieden; beide gelten als Default unverändert. Die Folge-ADR ergänzt beide.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Ziel-seitige Abdeckung** ([slice-045](../open/slice-045-intern-extern-dateimenge.md)).
  *Bestand bleibt bewusst stehen*: dort geht es um Ziele **ohne** Schicht im eigenen Baum; hier um
  Ziele, deren Datei gefunden wird, deren Schicht aber über einen Mittel-`**`-Glob läuft. Der
  Trigger von slice-045 wird nicht ausgelöst.
- **Auflösungs-Modi ohne Datei-Index** (`relative` ohne Treffer, reservierter `namespace`).
  *Bestand bleibt bewusst stehen*: ohne gefundene Datei gibt es keinen Pfad, gegen den ein Glob
  halten könnte.

## 2. Definition of Done

- [ ] Folge-ADR [ADR-0054](../../adr/0054-zielschicht-aus-der-gefundenen-datei.md) (ergänzt [ADR-0013](../../adr/0013-layerof-laengster-praefix.md) und
      [ADR-0028](../../adr/0028-ziel-glob-schattenwurf.md), kein `Supersedes`) mit Index-Eintrag und Schema-Änderung an
      [AC-FA-CONF-001](../../../../spec/lastenheft.md#ac-fa-conf-001--konfigurationsdatei-a-checkyml)
      (Schalter, drei Pfade, Versions-Bump) — gelesen gegen `targetLayer`/`layerOfCand`, `LayerOf` und die
      datei-mengen-bewusste Auflösung im Code; die Beispieltabelle mit gemessenen Werten.
- [ ] Code: mit Schalter löst `app/**/internal/**` am Beispiel aus #24 auf und meldet
      `wrong-direction`; ohne Schalter byte-gleich zu heute (Test, Mutationsprobe am Befund).
- [ ] Spezifikation, Benutzerhandbuch (§3.4 Grenze, §4), CHANGELOG `[Unreleased]` — das README bleibt: keine neue
      Regel, kein neuer Befund-Name.
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| ADR, Index, `spec/lastenheft.md` | neu / update | Folge-ADR, Schema |
| `internal/hexagon/core/rules.go`, `model.go` | update | `fileIndex` trägt je Kandidat die **Menge** der Träger-Schichten (Stufe 3 und 2 wie `strength`); `targetLayer` nimmt die eine Schicht, sonst wie bisher; `ResolutionConfig.TargetByFile` |
| `internal/adapter/driven/config/config.go` | update | Schalter (wie `strict`: unzitierter Wahrheitswert, nur `fixed-root`) |
| Tests, Doku | update | Fixture aus #24 |

## 4. Trigger

**Start** (`open` → `next`): slice-248 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `open`: die Zielbestimmung braucht die Schicht der Datei an einer Stelle, die den
  `fileIndex` nicht erreicht, ohne den Port zu ändern — dann ist das ein Umbau mit eigener ADR. Gelesen:
  `targetLayer` bekommt den Index schon (`newFileIndex` aus der Dateiliste), die Rückführung greift
  voraussichtlich nicht.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Der Vertrag ist an einem Konsumenten belegt** (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 2×):
  nur open-iam trägt `**` in der Mitte. Gegenmaßnahme: die Beispieltabelle der ADR trägt neben den Globs
  aus open-iam die Formen, die ein Konsument haben *könnte* (`**` am Anfang, zwei `**`, `**` neben einem
  literalen Segment, `*` statt `**`). „Ohne Wirkung an den übrigen Konfigurationen“ wäre ohne den Schlüssel
  eine Tautologie; gemessen wird **mit** dem Schalter: ein Overlay `target_by_file: true` an allen
  Konfigurationen mit `fixed-root` (4 von 12), die Differenz der Ausgabe ausgewiesen, auch wo sie null ist.
  Wo der Beleg schwach ist, steht es in der Closure-Notiz. — **Ausgang:** wird bei Closure gesetzt.
- **Mehrere Träger je Kandidat** (Überladungen, `Foo.kt` neben `Foo.java`): `fileIndex` führt heute keine
  Zuordnung Kandidat → Datei. Verschiedene Träger-Schichten sind nicht entscheidbar und fallen auf die
  Präfix-Auflösung zurück ([ADR-0054](../../adr/0054-zielschicht-aus-der-gefundenen-datei.md) Punkt 3); die
  Testtabelle trägt die Zeilen 14–17. — **Ausgang:** wird bei Closure gesetzt.
- **Ein neuer Exit 2** mit dem Schalter (dasselbe Symbol real in zwei Schichten, wo der Rückzug eine Seite
  verbarg): gewollt als bestehende Regel auf den wirklichen Schichten, aber für einen Konsumenten eine
  Überraschung. Benannt in ADR, Spezifikation und Handbuch; Zeile 19. — **Ausgang:** wird bei Closure gesetzt.
- **Mehrdeutige Zielschicht:** ein aufgelöster Pfad trifft mehrere Globs. Die Auswahl folgt der
  Regel von [ADR-0013](../../adr/0013-layerof-laengster-praefix.md) für die Quellseite (längster
  literaler Präfix, bei Gleichstand die zuerst deklarierte) — Quelle und Ziel dürfen dann nicht
  auseinanderlaufen (Test). — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Die drei Paarungen trägt die Closure der
welle-20.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `ADR` (1, 2, 3 ✓), `ADAPT`
(2, 3 ✓), `USER` (2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-02): `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`
(2×, **offen**) trifft diesen Slice direkt: #24 ist an einem Konsumenten belegt (open-iam, 10 Globs mit `**`
in der Mitte; die zwölf übrigen lokalen Konfigurationen tragen keinen); ein dritter Beleg wäre eine Lücke
mit eigenem Folge-Slice — §6 führt die Gegenmaßnahme. `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(2×, verkörpert) trifft ebenso: der Slice legt die Bedeutung bestehender Globs fest und liest den Code, der
sie auslegt (`globToRegexp`, `matchesAny`, `LayerOf`, `segIndex`). `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(5×, verkörpert) und `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (4×, verkörpert) berühren die
Glob-Grammatik und die Testtabelle; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (3×, verkörpert) das
Handbuch. Alle drei verkörperten greifen am Handgriff.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
