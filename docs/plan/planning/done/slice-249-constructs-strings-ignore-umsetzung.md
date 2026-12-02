# slice-249 — `constructs` nimmt Zeichenketten aus: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #23; [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak); [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) (aus slice-234).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema), [SPEC-CLI-001](../../../../spec/spezifikation.md#spec-cli-001--aufruf-scan-wurzel-und-exit-codes) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-02.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein `constructs`-Eintrag mit `strings: ignore` blendet in Kotlin- (Lexer von `shapes`) und
Go-Dateien (`go/scanner`) Zeichenketten vor dem Abgleich aus, wie
[ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) es festlegt; in anderen Sprachen und
nicht zerlegbaren Dateien steht jeder Treffer, der ein Befund wird, im neuen Hinweis. Ohne den
Schalter bleibt die Ausgabe byte-gleich.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Bestand bleibt bewusst stehen:* slice-234 liefert ihn.
- **`forbidden_constructs` und `shapes`.** *Ein anderer Vorgang*: das Issue fragt nur `constructs`
  an.

## 2. Definition of Done

- [x] Schalter dekodiert (fail-closed), Zeichenketten in Kotlin und Go ausgeblendet, die übrigen Fälle
      im Hinweis; die Beispieltabelle der ADR als Testtabelle (Mutation je Bedingung).
- [x] Spezifikation, Benutzerhandbuch, README, CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/extract/` | update / neu | Ausblenden für Kotlin (Lexer mit Positionen und Vorlagen-Grenzen) und Go; Form am Treffer |
| `internal/adapter/driven/config/config.go` | update | Schalter am `constructs`-Eintrag |
| `internal/hexagon/core/`, `internal/cli/cli.go` | update | Fundstellen mit Form für Befund-Treffer; neuer Hinweis |
| Tests, Doku | update | Beispieltabelle der ADR als Testtabelle; Benutzerhandbuch (heute: Zeichenketten in allen Sprachen Grenze) |

## 4. Trigger

**Start** (`open` → `next`): slice-234 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: der Umbau des Kotlin-Lexers (Positionen, Vorlagen-Grenzen, `$name`) ändert
  eine Ausgabe von `shapes`, `build_edges` oder dem Kotlin-Textmodell — dann zuerst der Lexer als
  eigener Slice.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Eine falsch erkannte Zeichenkette verschluckt Code** — ein Verstoß würde still grün. Die
  Testtabelle trägt die Formen, an denen die Erkennung kippen kann (Kotlin-Vorlagen, Zeichenketten in
  Vorlagen, `$$`, `\$`, Go-Roh-Zeichenketten über Zeilen). — **Ausgang:** *entfallen*, gestrichen mit
  Begründung: beide Tabellen der ADR sind Testtabelle, jede Bedingung trägt eine rote Mutation, und der
  Review fand keine Form, in der Code verschluckt wird (auch nicht mit CRLF, ungültigem UTF-8, offener
  Zeichenkette).
- **Der Lexer von `shapes` hat vier Nutzer;** sein Umbau darf die Ausgabe der anderen drei nicht
  ändern (Gegenprobe byte-gleich). — **Ausgang:** *entfallen*, gestrichen mit Begründung: der Reviewer
  verglich ein Bild aus diesem Stand mit einem aus dem Stand davor — byte-gleich an d-migrate samt Tests
  mit `qualified_names`, `implements` und `build_edges` und an open-iam mit `shapes`; die Tests der
  drei Nutzer blieben unverändert grün.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Der Mutations-Katalog deckte jede Bedingung des Lesers,
aber keine der Ausgabe: Kappung, Restzahl, Zählung vor der Kappung und der Ort des neuen Hinweises
hätten falsch sein können, ohne dass ein Test rot wird (Review M-1). Vierter Beleg für
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` — die Prosa-Regel ist damit ausgeschöpft. Geschärft
in `.claude/commands/slice.md` (Bedingungen der Ausgabe gehören zum Katalog) und als feste
Reviewer-Prüfung MEDIUM *Bedingung ohne Mutation* in `.harness/skills/reviewer.md`; ein mechanischer
Sensor ist nicht möglich, die Begründung steht im Register.

**Geliefert:** `strings: match|ignore` an `constructs` nach
[AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)
und [ADR-0053](../../adr/0053-constructs-zeichenketten-ausblenden.md) — Maskier-Modus im Kotlin-Lexer
(`kotlin_shape.go`), `go/scanner` für Go und die Treffer-Berechnung (`strings_mask.go`),
`StringsNotes`/`ParseStrings` im Kern, der Hinweis in `cli.go`; Benutzerhandbuch 1.55.

**Belege:** `make gates` grün. **Katalog der Mutationen** (je am genannten Test rot): M01 Öffnung
einfach · M02 Öffnung roh · M03 Schluss roh · M04 Schluss einfach · M05 Escape · M07 `$`-Zeichen · M08
einfache Vorlage · M09 Vorlage braucht `n` `$` · M10 Zeichen-Literal · M11 Ziffer nicht zuerst · M12
Unicode-Buchstabe · M13 BOM · M14 Shebang (`TestMaskKotlin_Rewrite`) · M06 Text
(`TestMaskKotlin_Rewrite`, `TestStringsIgnore_Table`) · M15 Go-Zeichen-Literal · M16 Go-Roh-Ende aus der
Quelle (`TestMaskGo_RawCarriageReturn`) · M17 Go-Fehler · M18 Kotlin gewählt · M19 Go gewählt · M20
Form nicht lesbar · M22 Form am Treffer (`TestStringsIgnore_Table`) · M21 nur mit Schalter
(`TestStringsIgnore_WithoutSwitch`) · N01 nur mit Form · N02 nur Befunde · N03 `composition_root` · N04
Entdoppelung (`TestStringsNotes`) · N05 `ignore` · N06 unbekannter Wert (`TestParseStrings`) · K01
Schalter gesetzt (`TestConstructsStrings`) · L01 Hinweis ausgegeben (`TestStrings_Issue23`) · L02
Kappung · L03 Restzahl · L04 Zählung vor der Kappung · L05 Ort (`TestStrings_NoticeCapAndOrder`).
M09 überlebte zuerst (Fall `$$"$x"` ergänzt), M22 kompilierte zuerst nicht (neu gefahren). Gegenprobe:
ohne Schalter byte-gleich an open-iam, ci-runners und d-migrate; der Reviewer maß die Wirkung an
d-migrate mit einem Probe-Eintrag (616 → 590 Befunde, 26 Zeilen entfallen, jede in einer
Zeichenkette, keine kommt hinzu) und die Zerlegbarkeit jeder Datei im Scan (d-migrate 1312, open-iam
54, ci-runners 412, d-check 70). Die eigene Gegenprobe „mit Schalter“ an open-iam und ci-runners
konnte nicht rot werden — beide haben auch ohne ihn 0 Befunde (Review L-4); den Beleg trägt die
Messung des Reviewers.

**Review:** [Report](../../../reviews/2026-12-02-slice-249-constructs-strings-ignore.md) — 0 HIGH,
1 MEDIUM, 4 LOW, 3 INFO; M-1 und L-1 bis L-3 behoben, L-4 hier als Beleg geführt; I-1
(`--print-config` nennt `strings` nicht), I-2 (`strings: ~` gilt als `match`, wie die Nachbar-Schlüssel)
und I-3 (`identLen` wie der Lexer des Kotlin-Compilers) ohne Aktion.

**Was hat funktioniert:** die zwei Tabellen der ADR als Testtabelle — die Umsetzung lief beim ersten
Lauf grün, und die Mutationen fanden nur einen fehlenden Fall.

**Was ging anders als geplant:** nichts am Umfang; der Katalog musste um die Ausgabe wachsen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-249`) und in `.harness/skills/reviewer.md` §Klassifikation (`seit slice-249`).
Auslöser: `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (4×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-249.md` in
`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung` (4×, Stand verkörpert, Sensor-Frage beantwortet).

**Folge-Slices:** keine.

**Risiken aus §6:** beide tragen den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-02).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `ADAPT` (Achsen 2, 3 ✓), `KERN` (Achsen 1, 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-02): `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`
(2×, verkörpert) — der Schalter liegt an einem bestehenden Eintrag; `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`
(2×) — Mutation je Bedingung; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×).

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
