# slice-250 — `a-check --version`: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** ohne Welle — es gibt keine Closure-Bedingung, die mehr beobachtet als die DoD unten.

**Bezug:** Maintainer-Wunsch vom 2026-12-30; [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004), [AC-FA-CLI-003](../../../../spec/lastenheft.md#ac-fa-cli-003--usage-ausgabe-und-handbuch-verweis) (Handbuch-URL bleibt tag-frei), [AC-QA-01](../../../../spec/lastenheft.md#ac-qa-01--determinismus); [ADR-0030](../../adr/0030-kein-digest-im-generierten-fragment.md) (der Digest bleibt dem Binary unbekannt), [ADR-0043](../../adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md) (Image-Test je Plattform).

**Berührte Spec-Stellen:** [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes), [SPEC-DIST-001](../../../../spec/spezifikation.md#spec-dist-001--laufzeitform-und-distribution).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-30: umsetzen).

**Autor:** Claude. **Datum:** 2026-12-30.

**Lerneintrag — Form:** wird bei Closure benannt.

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

- [ ] [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004) in der CLI: Ausgabe, Alleinstellung und Vorrang von `--help` —
      Tests für Happy, Boundary und Negative, je Bedingung eine Mutation mit rotem Test.
- [ ] Bau und Image-Test: ein Versionswert speist Artefakt und Label; `tools/image-test.sh` prüft
      `--version` ohne Mount, nativ und im Container, gegen dieselbe erwartete Version wie das Label;
      `make image-test VERSION=9.9.9` grün, und ohne das Einsetzen im Bau rot (Meldung notiert).
- [ ] Benutzerhandbuch (§2, *Welches Bild gezogen wurde*, samt Historie) und CHANGELOG
      `[Unreleased]` (Zusatz „Umsetzung steht aus“ entfällt).
- [ ] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [ ] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates`, `make image-test` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt
geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/cli/cli.go` | update | Schalter `version`, Prüfung auf Alleinstellung **vor** den `--print-*`-Zweigen, Variable für den eingesetzten Wert; Kommentar an `handbuchURL` nachziehen (sagt heute „keine eingebackene Version") |
| `internal/cli/cli_test.go` | update | Happy/Boundary/Negative nach [AC-FA-CLI-004](../../../../spec/lastenheft.md#ac-fa-cli-004) |
| `Dockerfile` | update | `ARG VERSION` auch in der Stufe `build`, `-X` in den `-ldflags` |
| `tools/image-test.sh` | update | Prüfschritt `--version` gegen `EXPECT_VERSION`; läuft damit in der Release-Pipeline auf beiden Plattformen |
| `docs/user/benutzerhandbuch.md`, `CHANGELOG.md` | update | öffentlicher Vertrag |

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
  CHANGELOG-Eintrag nennt den Stand, und dieser Slice geht vor dem nächsten Release. — **Ausgang:** wird bei Closure gesetzt.
- **Zwei `ARG VERSION`:** der Default stünde in zwei Stufen. `make version-coherence` meldet
  auseinanderlaufende Werte. — **Ausgang:** wird bei Closure gesetzt.
- **Bau-Cache:** jede neue Version baut die Stufe `build` neu; die Stufen für Lint, Test und Coverage
  dürfen davon nicht betroffen sein. — **Ausgang:** wird bei Closure gesetzt.

## 7. Closure-Notiz

*Wird vor dem `git mv` nach `done/` geschrieben. Ohne offene Welle trägt diese Closure die drei
Paarungen (Anker · Folge-Slice · Register) selbst.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓), `GATE` (Achsen 1, 2, 3 ✓), `USER`
(Achsen 2, 3 ✓). `internal/cli/` führt die Modus-Deklaration nicht als eigene Sub-Area — bekannt als
`BEO-HARNESS/composition-root-ohne-sub-area`.

**Vorgelagert — offene Beobachtungen sichten** (2026-12-30): `BEO-SPEC/vertrag-gelesen-nicht-gelaufen`
(1×, offen) — der Vertrag ist am Code gelesen, nicht gelaufen; der Image-Test holt den Lauf nach.
Verkörpert und hier einschlägig: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`, `BEO-GATE/versionsangabe-neben-digest-ungeprueft`.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
