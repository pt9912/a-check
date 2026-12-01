# Review-Report: slice-238 (Regel `implements`, Umsetzung) — Delta-Re-Review — 2026-12-01

**Review-Art:** Delta-Re-Review (Modul 10), unabhängiger Lauf in frischem Kontext, kein Selbst-Review
und kein `fork`. Geprüft wird **nur das Fix-Delta** gegen die Findings des ersten Reviews (slice-238,
Report vom selben Tag, Gegenstand `b691ffb`), gegen die Vertragsstellen, die es berührt, und gegen die
Hard Rules. Neue Befunde nur, wenn sie aus dem Delta stammen oder es widerlegen. Die DoD prüft der
Verifier.

**Gegenstand:** Commit `97500aa` (slice-238, AC-FA-RULE-015, ADR-0050): `kotlin_types.go`
(`bodyAfterWhere`, `bodyNoList`), `implements.go` (`judged`, Schnittstellen übersprungen), drei
Testdateien, `spec/spezifikation.md` 0.46.0 (SPEC-EXTRACT-001 Punkt 2, SPEC-RULE-001, SPEC-CONF-001,
Historie), Benutzerhandbuch (§3.4-Zeile, §4-Absatz), Slice-Plan §3 und §8.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `97500aa` fest.

**Eingangs-Kontext:**

- Erster Review zu slice-238 (M-1…M-3, L-1…L-6, I-1, I-2)
- `git show 97500aa` (vollständig); AC-FA-RULE-015 (Beschreibung, Kriterien, Out-of-Scope);
  SPEC-EXTRACT-001 Punkt 2, SPEC-RULE-001 (*Schnittstellen-Herkunft*), SPEC-CONF-001 (`implements`),
  Historie 0.45.0/0.46.0; ADR-0050 Punkte 4–7 (Accepted)
- Code: `implements.go` (ganz), `kotlin_types.go` (ganz), `config.go` (`decodeImplementsEntry`,
  `decodeImplements`), `cli.go` (Hinweis-Verdrahtung)
- Konsumenten (nur gelesen, als `:ro`-Mount in den Container): d-migrate, belief-agent, open-iam
- `AGENTS.md` §3; Mess-Regeln des Reviewer-Skills

**Gelaufene Sensoren und Proben** (alle in `git archive`-Kopien von `b691ffb` und `97500aa` im Scratch
des Laufs, eigene Image-Namen; das Repo ist unberührt, bis auf diesen Report):

- `make test` auf der unveränderten Kopie von `97500aa`: Exit 0. `make build` beider Stände: Exit 0.
- **Konsumenten-Vergleich alt gegen neu.** Je Konsument ein `implements`-Block mit **allen Paaren**
  der Schichtnamen (d-migrate 5×5, belief-agent 21×21, open-iam 21×21), so dass jede Datei mit
  Schicht außerhalb `composition_root` beurteilt wird; Konfiguration als `:ro`-Datei über die
  Konsumenten-Konfiguration gelegt. Ergebnis: belief-agent (73 Befunde) und open-iam (44) stdout und
  stderr gleich; d-migrate 666 → 662, die vier entfallenen sind genau die vier Köpfe
  `sealed interface Invalid : ApprovalGrantValidation`, `sealed interface Invalid : JobStartInputValidation`,
  `interface DialectReadCapabilityProvider : DialectCapabilityProvider`,
  `interface DatabaseDriver : DialectCapabilityProvider` (gegen die Quelle gelesen). Kein Hinweis
  *mehrdeutig* in keinem Lauf. **Geltungsbereich:** Befund- und Hinweiszeilen; eine Änderung eines
  vollen Namens, die keine Auflösung umlenkt, sieht der Vergleich nicht.
- **Formen in den Konsumenten** (`awk` über alle `*.kt` außer `build/`): Klassen-Köpfe mit `where`
  0; Zeile aus nur `{` nach einer Deklarationszeile (Allman) 0; Zeilen, die mit `where` beginnen,
  30 — alle benannte Argumente `where = …` in Aufruflisten, keine nach einem Deklarationskopf.
- **Probe-Test** mit elf Eingaben an `kotlinTypes` (Ergebnisse in N-2, N-3 und den Negativbefunden).
- **Mutationen** (je eine `perl`-Ersetzung in einer eigenen Kopie, ganze Suite über `make test`, die
  rote Meldung gelesen):
  - Stichprobe aus den drei Bedingungen, die M-3 nannte — alle **rot**: Stern-Importe unsortiert
    (`TestImplements_ContractConditions`: „Stern-Importe in Paketname-Reihenfolge … got []“) · Wert
    trifft Name **oder** Rolle („Schichtname vor Rolle: persistence ist nicht gemeint“) ·
    Entdopplung `seen[full]` entfernt („je Deklaration und Schnittstelle ein Befund“, zwei Befunde).
  - Aus M-2 und L-4 — **rot**: `@Ziel:Name`-Zweig entfernt (`…/annotation_with_use-site_target`) ·
    Ende an unbalancierter Klammer entfernt (`…/unbalanced_closing_bracket_ends_the_list`) · `;`-Ende
    entfernt (`…/semicolon_ends_the_list`) · `res.textNotes` nicht an `TextModelNotes`
    (`TestImplements_AmbiguityNotice`).
  - Aus dem Delta — **rot**: `d.Interface`-Sprung entfernt; `judged` ersetzt durch die alte
    Bedingung (Schicht, `composition_root`); Allman-Zweig in `bodyAfterWhere` → `-1`
    (`…/Allman_body_after_where_(L-1)`).
  - **Grün** (überleben die ganze Suite): `judged` prüft nur den **ersten** Eintrag (N-1) ·
    Umbruch-Ende in `bodyAfterWhere` ganz entfernt (M15 des ersten Reviews, M-2).

---

## Stand der Findings des ersten Reviews

| ID | Stand | Beleg |
|---|---|---|
| M-1 | **teilweise** | Code, Spezifikation und Handbuch stimmen jetzt mit AC-FA-RULE-015 (Out-of-Scope *„eine Schnittstelle, die eine andere erweitert“*) überein: `implements.go:165-167` überspringt `d.Interface`; SPEC-RULE-001 *„Beurteilt werden nur Deklarationen der Art Klasse“*; Handbuch §4 nennt `interface TimedClock : Clock` als keinen Befund. Schnittstellen bleiben im Typ-Index (`typeIndex` liest alle `f.Types`, ungefiltert; jeder Auflösungs-Test, der eine Schnittstelle trifft, belegt es). Gemessen: genau die vier Schnittstellen-Befunde in d-migrate entfallen, sonst nichts. **Offen** ist die Artefakt-Seite: ADR-0050 Punkt 6 sagt weiter „Für jede Deklaration aus Punkt 4“ (Punkt 4 umfasst `interface`). Die Entscheidung steht nur in der Commit-Message („nach Source Precedence“); eine Folge-ADR oder ein Verdikt-Artefakt gibt es nicht. Der Rang ist eindeutig (Lastenheft vor ADR), darum LOW. |
| M-2 | **teilweise** | Sechs der sieben genannten Formen haben jetzt einen Tabellenfall, die Mutationen sind rot (oben). Das **Umbruch-Ende der `where`-Bedingungen** (M15) überlebt weiter: Wird der Umbruch-Zweig in `bodyAfterWhere` ganz entfernt, bleibt die Suite grün — kein Fall hat eine `where`-Klausel ohne Rumpf, auf die später ein `{` folgt, das kein Rumpf ist. Der Kommentar der Tabelle („every form … and the edge cases of the slice-236 reviews“) ist unverändert. |
| M-3 | **teilweise** | Die drei Bedingungen aus M-3 tragen jetzt Fälle; alle drei Mutationen rot (Stichprobe oben). Die Commit-Message nennt „28 benannte Mutationen (M01-M16, R01-R12)“, benennt aber nur die Nummernbereiche, nicht die Mutationen; im Repo steht die Liste nirgends. Die Aussage ist darum nicht nachvollziehbar, und N-1 widerlegt „je Bedingung“ für eine Bedingung, die das Delta selbst einführt. |
| L-1 | **teilweise** | Beide genannten Formen sind behoben und getestet (`bodyNoList`, Allman in `bodyAfterWhere`). Keine neue Fehlrichtung: Eine Deklaration ohne Rumpf, deren nächste Zeile mit `{` beginnt, bekommt dieses `{` als Rumpf — das tat `bodyFrom` schon vorher für Köpfe ohne Liste und nach Liste (`c.next` überspringt Umbrüche), und Kotlin liest es ebenso (die Grammatik erlaubt Umbrüche vor dem Klassenrumpf). Gemessen in den drei Konsumenten: 0 Allman-Köpfe, 0 Köpfe mit `where`, 0 Zeilen `where` direkt nach einem Kopf. Eine dritte Form bleibt: N-2. |
| L-2 | **behoben** | SPEC-RULE-001 bindet die Fundstelle jetzt an die beurteilten Deklarationen; `judged` setzt das um. Mutation (`judged` → alte Bedingung) rot. |
| L-3 | **teilweise** | SPEC-EXTRACT-001 nennt `;` und die Klammer unter Ebene 0; SPEC-CONF-001 nennt doppelten Schlüssel, Nicht-String-Wert, leeren String und Nicht-Objekt-Eintrag. Weiter ungenannt: ein Block, der **keine Liste** ist (`implements: app`, `implements:` ohne Wert, ein Objekt) — `decodeImplements` gibt dafür Exit 2 (`config.go:261-263`), der Vertrag nennt nur „eine leere Liste“ und „Fehlt der Block, gibt es die Regel nicht“. Bei `cycles` nennt dieselbe Stelle „auch ein leerer oder `null`“. |
| L-4 | **behoben** | `TestImplements_AmbiguityNotice` prüft die Hinweis-Zeile auf stderr; Mutation (`res.textNotes` nicht übergeben) rot. |
| L-5 | **behoben** | §3 nennt `kotlin_types.go`, `kotlin_names.go`, `extract.go`, `implements.go`, `model.go` — deckt `git show --stat b691ffb 97500aa`; §8 nennt `SPEC` und `USER` und weist `internal/cli/` als Lücke aus (`BEO-HARNESS/composition-root-ohne-sub-area`; das Verzeichnis existiert, Beleg für slice-238 folgt bei der Closure). |
| L-6 | **behoben** | §3.4 „`impl_layer` trifft“; §4 nennt `by Clock { … }` und `by object : X { … }`. Der neue Halbsatz daneben ist N-3. |
| I-1 | **benannt** | SPEC-EXTRACT-001 Punkt 2 *„ein `{` in einem `by`-Ausdruck, das die Liste beendet, gilt dabei als Rumpf“*; Handbuch §4 (siehe N-3). |
| I-2 | unverändert | keine Aktion erwartet. |

## Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | `judged` beurteilt eine Datei, wenn ihre Schicht `impl_layer` **irgendeines** Eintrags trifft; ersetzt man die Schleife durch den ersten Eintrag (`return layerMatches(f.Layer, m.Implements[0].ImplLayer, m)`), bleibt die ganze Suite grün. Die Folge wäre kein Hinweis-Verlust, sondern ein **Befund**-Verlust: Seit dem Delta entscheidet `judged` vor `entryMatches`, ob eine Datei überhaupt beurteilt wird, und kein Test hat einen Eintrag, dessen `impl_layer` erst nach einem nicht treffenden Eintrag kommt (im Fall `twice` trifft schon der erste über die Rolle). Commit-Message („Mutation je Bedingung“) und Testkommentar („each condition of the contract carries a case“) sagen mehr zu. | Reviewer-Skill §Mess-Regeln (Mutations-Probe; Zusage nennt den Lauf; Testkommentar ↔ Assertion); SPEC-RULE-001; slice-238 §2 | `internal/hexagon/core/implements.go:179-189`; `internal/hexagon/core/implements_test.go:145-148` | ja — Mutation grün | Zusage weiter als ihre Durchsetzung |
| N-2 | LOW | Steht `where` auf einer eigenen Zeile **nach einer Supertyp-Liste** (`class A<T> : B` ⏎ `where T : Any {`, ebenso mit Allman-Klammer), endet die Liste am Umbruch, `bodyFrom` sieht `where` statt `{`, und der Rumpf fehlt: Probe ergibt `I` als `p.I` statt `p.A.I`. Ohne Liste wird dieselbe Form erkannt (`skipHead` überspringt den Umbruch, `bodyNoList` greift; Probe `p.A.I`). SPEC-EXTRACT-001 Punkt 2 nennt als Rumpf das erste `{` „nach dem Ende … der `where`-Bedingungen (auch über einen Zeilenumbruch, Allman)“; Kotlin liest die Zeile als `where`-Bedingungen. Gemessen: Klassen-Köpfe mit `where` in den drei Konsumenten 0. | SPEC-EXTRACT-001 Punkt 2; ADR-0050 Punkt 4 | `internal/adapter/driven/extract/kotlin_types.go:275-283` | ja — Probe | Code entscheidet eine Randform anders als der Vertragswortlaut |
| N-3 | LOW | Handbuch §4: „ein `by`-Ausdruck mit `{` … beendet die Liste, und **darin** verschachtelte Deklarationen tragen dann einen kürzeren vollen Namen“. Gemessen ist es umgekehrt: Probe `class A : I by Clock { class InLambda } { class Inner }` ergibt `InLambda` → `p.A.InLambda` (im `by`-Ausdruck, länger) und `Inner` → `p.Inner` (im echten Rumpf, kürzer). Bezieht man „darin“ auf den `by`-Ausdruck — das grammatisch nächste Bezugswort —, sagt der Satz das Falsche. | Benutzerhandbuch §4; SPEC-EXTRACT-001 Punkt 2 | `docs/user/benutzerhandbuch.md:936-937` | ja — Probe | Wortlaut |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Schnittstellen im Typ-Index (M-1) | geprüft, ohne Befund: `typeIndex` filtert weder nach Art noch nach `judged`; übersprungen wird nur das **Beurteilen** einer Schnittstellen-Deklaration; eine Schnittstelle als Ziel wird weiter gefunden (alle Auflösungs-Tests, Konsumenten-Vergleich) |
| `judged` gegen SPEC-RULE-001 0.46.0 | geprüft, ohne Befund außer N-1: Schicht vorhanden, nicht unter `composition_root`, `impl_layer` eines Eintrags trifft (Name vor Rolle über `layerMatches`); Schnittstellen-Deklarationen erzeugen auch keine Fundstelle *mehrdeutig* — beides wie der Vertragstext (*„nur für sie entsteht auch die Fundstelle der Mehrdeutigkeit“*); `f.Layer == ""` ist neben `layerMatches` gleichwertig und trägt kein Finding |
| `bodyNoList`, `bodyAfterWhere` | geprüft, ohne Befund außer N-2: `where` ohne Liste in derselben und auf der nächsten Zeile; Allman nach `where` mit und ohne Liste, auch mit Kommentar dazwischen; mehrzeilige Bedingungen mit Komma am Zeilenende; `where` ohne Rumpf, gefolgt von einer weiteren Deklaration (`p.B.I`, richtig); `;` nach den Bedingungen; lokale Klasse mit Allman-Rumpf in einer Funktion (Rumpf, wie Kotlin). Ein `where`-Bezeichner direkt nach einem Kopf ohne Liste (`class A` ⏎ `where(x) { … }`) wird als Bedingung gelesen — kein gültiges Kotlin, in den Konsumenten 0 |
| Spezifikation 0.46.0 gegen Code | geprüft, ohne Befund außer L-3-Rest: Listen-Ende an `;` und an der Klammer unter Ebene 0 (`listStep`); Rumpf über Umbruch; `by`-`{` als Rumpf; Schnittstellen nicht beurteilt; SPEC-CONF-001-Fälle gegen `decodeImplementsEntry` (Objekt, bekannter und einfacher Schlüssel, Skalar mit Tag `!!str`, nicht leer, beide Pflicht). Historie-Zeile 0.46.0 steht an der Stelle, an der die Tabelle seit 0.20.0 absteigend weiterläuft |
| Handbuch | geprüft, ohne Befund außer N-3: §3.4-Zeile, §4-Satz zur erweiterten Schnittstelle, `by`-Beispiele |
| Tests des Deltas | geprüft, ohne Befund außer N-1 und M-2-Rest: jede neue Tabellenzeile und jede Bedingung in `TestImplements_ContractConditions` hat eine rote Mutation (s. oben); die Fixtures liefern den Gegenstand nicht mit (Stern-Fall: zwei Stern-Importe auf denselben Namen in verschiedenen Schichten; Name-vor-Rolle: Rolle und Name verschiedener Schichten gleich) |
| Hard Rules | geprüft, ohne Befund: keine Inline-Suppression (§3.2); die Spezifikations-Änderung nennt keine ADR, keinen Slice, keinen Commit, keinen Review (§3.4); ADR-0050 nicht berührt (§3.5); kein Gate geändert (§3.6); kein Move (§3.3); die neuen Kommentare (`bodyNoList`, `judged`, Allman, Out-of-Scope-Sprung) beschreiben den Zustand (§3.7) |

## Summary

- **HIGH:** 0 · **MEDIUM:** 1 · **LOW:** 2 · **INFO:** 0 (neu); vom ersten Review behoben: L-2, L-4,
  L-5, L-6; teilweise: M-1 (ADR-Seite), M-2 (M15), M-3 (Benennung, N-1), L-1 (N-2), L-3
  (Nicht-Liste); I-1 benannt.
- **Wiederkehrende Klassen:** *Zusage weiter als ihre Durchsetzung* (N-1, wie M-3 im ersten Review
  und mehrfach im Bestand) · *Code entscheidet eine Randform anders als der Vertragswortlaut* (N-2,
  wie L-1/L-2 im ersten Review) · *Testkommentar sagt mehr zu, als seine Assertion prüft*
  (M-2-Rest, N-1).

## Verdikt

**Nicht freigegeben, bis N-1 entschieden ist.** Das Delta löst M-1 im Verhalten vollständig — vier
Schnittstellen-Befunde in d-migrate entfallen, sonst ändert sich in drei Konsumenten nichts — und
belegt die Bedingungen aus M-3 mit roten Mutationen. N-1 ist dieselbe Klasse wie M-3, an einer
Bedingung, die das Delta selbst einführt und die jetzt über Befunde entscheidet. Der Code entscheidet
sie vertragsgemäß (gelesen); offen ist der Beleg. N-2, N-3, der M-2-Rest, der L-3-Rest und die
ADR-Seite von M-1 sind LOW.
