# slice-236 — JVM-Textmodell: Anforderung und ADR (voll qualifizierte Namen, Supertypen)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issues #20, #19; [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003), [AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015), [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md); [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion); [ADR-0002](../../adr/0002-text-heuristische-extraktion.md) (Text-Heuristik).

**Berührte Spec-Stellen:** [SPEC-EXTRACT-001](../../../../spec/spezifikation.md#spec-extract-001--import-extraktion), [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Plan-Änderung 2026-12-01 (beim Schreiben des Vertrags):** Java entfällt — der Kotlin-Lexer verschluckte
Java-Code hinter `/* /* */`; begründet in [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) Punkt 1.

**Ziel:** Der Vertrag steht für zwei Erweiterungen des Textmodells in Kotlin: (a) voll
qualifizierte Namen ohne `import` zählen als Kante, wenn der Schalter gesetzt ist (#20); (b) der
Deklarationsindex kennt Art (`interface`/`class`/`object`/`enum`) und Supertypen, und eine
Regel `implements` meldet „Schicht X implementiert eine Schnittstelle aus Schicht Y" (#19).

**Zu entscheiden (mit Begründung in der ADR):** Schlüsselname und Ort des Schalters
(`extract.qualified_names` je Sprache); welche Tokenfolgen zählen (unter `package_base` oder auf
ein `tech`-Muster); Behandlung von Umbruch, Alias, generischen Argumenten, Annotationen;
Supertyp-Grammatik (Kotlin `: A, B()`) inklusive Kotlin-Delegation
`by`; Form der `implements`-Regel (`iface_layer`, `impl_layer` als Schicht oder Rolle, `id`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Typauflösung** („ruft auf", inferierte Typen, `java.lang.*`). *Bestand bleibt bewusst
  stehen*: Welle §6, Grenze der Text-Heuristik.
- **Code.** *Schicht-Abgrenzung*: slice-237 und slice-238 setzen um.

## 2. Definition of Done

- [x] Lastenheft: Änderung an [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)
      (voll qualifizierte Namen, opt-in) und neue Regel-Anforderung `implements` — je drei Pfade
      plus Out-of-Scope, Versions-Bump, Historie.
- [x] ADR „JVM-Textmodell: Namen und Supertypen" mit Index-Eintrag — die Token-Grammatik
      gegengeprobt an der Kotlin-Sprachspezifikation (Bezeichner mit Backticks,
      Unicode-Bezeichner, Paketnamen mit Schlüsselwörtern), nicht aus dem Gedächtnis.
- [x] Spezifikation geschärft (Extraktion, Regel, Schema) und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | eine geänderte, eine neue AC |
| ADR, Index | neu / update | Textmodell |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

Vor dem Schreiben gelesen: `internal/adapter/driven/extract/kotlin_split.go` (der vorhandene
Deklarationsindex) und der Grenz-Hinweis aus [ADR-0031](../../adr/0031-heuristik-grenzen-diagnose.md).

## 4. Trigger

**Start** (`open` → `next`): slice-241 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: die beiden Hälften teilen keinen Mechanismus — dann zwei
  Anforderungs-Slices.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Lexik-Vertrag aus dem Gedächtnis** (`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, 2×):
  Gegenmaßnahme siehe DoD. — **Ausgang:** *eingetreten*, Folge-Slice slice-237 und slice-238 (Testtabelle) — vom Reviewer-Skill gefangen (H-1, H-3,
  H-4 des ersten Reviews) und behoben; die Folge-Reparaturen sind die neue Beobachtung
  `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`, die Testtabelle tragen slice-237 und slice-238.
- **Rauschen bei voll qualifizierten Namen:** `a.b.C` trifft auch Ausdrücke (`order.items.Size`).
  Der Schalter zählt nur Folgen, die unter `package_base` auflösen oder ein `tech`-Muster
  treffen; die ADR misst das an einem realen Kotlin-Baum. — **Ausgang:** *entfallen*, gestrichen mit Begründung: Ausdrücke wie `order.items.size` zählen nach dem Vertrag nie (nur `package_base`-Präfix oder `tech`-Treffer), und ein `tech`-Teilstring traf in d-migrate, belief-agent und open-iam 0 fremde Punktfolgen (Review I-1). Ob die rund 260 echten Kanten in d-migrate Befunde werden, ist kein Rauschen, sondern die Frage der Gegenprobe von slice-237.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Die Supertyp-Grammatik brauchte vier Review-Runden, und drei
davon fanden einen Fehler, den die **Reparatur** der vorigen Runde eingebaut hatte: `<…>` als Klammer
traf Vergleiche in Konstruktor-Argumenten (H-3 → H-6), das Listen-Ende am Zeilenumbruch verlor die
ktlint-Köpfe mit Umbruch nach `:` (M-9 → H-7, 44 Köpfe in d-migrate), das Ende „nach dem ersten
Typnamen" ließ einen Funktionstyp in die nächste Deklaration laufen (→ L-21). Jede Reparatur war
gegen den gemeldeten Fall geschrieben, keine gegen die Formen, die vorher richtig liefen. Geschärft
ist darum die Lexik-Regel in `.claude/commands/slice.md`: ein Grammatik-Vertrag trägt eine
**Beispieltabelle**, jede Reparatur spielt sie ganz durch, und der umsetzende Slice macht sie zur
Testtabelle (DoD von slice-237 und slice-238 nachgezogen). Kein mechanischer Sensor: ob eine Tabelle
*durchgespielt* wurde, ist ein Urteil, wie bei der Gegenprobe selbst.

**Geliefert:** [AC-FA-EXTRACT-003](../../../../spec/lastenheft.md#ac-fa-extract-003) und
[AC-FA-RULE-015](../../../../spec/lastenheft.md#ac-fa-rule-015) (Lastenheft 0.35.0) — statt der im Plan
genannten Änderung an [AC-FA-EXTRACT-001](../../../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)
eine eigene Anforderung, weil der Schalter eine dritte Kanten-Quelle mit eigener Lexik und eigenem
Hinweis ist; [ADR-0050](../../adr/0050-kotlin-namen-und-supertypen.md) (Accepted mit diesem Commit);
Spezifikation 0.45.0; CHANGELOG. **Plan-Änderung:** Java entfällt (§1), begründet in der ADR.

**Review:** fünf Durchgänge, je ein Report unter `docs/reviews/2026-12-01-slice-236-jvm-textmodell-*`
([erster](../../../reviews/2026-12-01-slice-236-jvm-textmodell-anforderung.md) 5 HIGH,
[delta](../../../reviews/2026-12-01-slice-236-jvm-textmodell-delta.md) 1 HIGH,
[delta2](../../../reviews/2026-12-01-slice-236-jvm-textmodell-delta2.md) 2 HIGH,
[delta3](../../../reviews/2026-12-01-slice-236-jvm-textmodell-delta3.md) 1 HIGH,
[delta4](../../../reviews/2026-12-01-slice-236-jvm-textmodell-delta4.md) nur LOW). Die LOW-Befunde des
letzten Durchgangs sind behoben (L-20 Rumpf nach `where`, L-21 Funktionstyp beginnt einen Eintrag,
L-22 Out-of-Scope bedingt, L-23) oder als Grenze in der ADR benannt (L-19 Import einer Funktion, Rest
L-15 Allman mit Liste — je 0-mal gemessen).

**Was hat funktioniert:** die HIGH-Klasse „Spec-Slice ohne Gegenprobe" des Reviewer-Skills fing die
ungeprüfte Lexik im ersten Durchgang; die Reviewer maßen jeden Fund an drei Konsumenten, und ab dem
vierten Durchgang blieben nur Formen, die dort 0-mal vorkommen.

**Was ging anders als geplant:** fünf Review-Runden statt einer; Java entfiel; die Auflösung wechselte
zweimal die Reihenfolge, bis sie Kotlins folgte (erstes Segment zuerst, ausgeschriebener Name zuletzt).

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md` §Vor der ersten
Änderung (`seit slice-236`). Auslöser: `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz` (1×, neu) und
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, verkörpert).

**Beobachtungs-Register (`../observations/`):** neu `BEO-SPEC/grammatik-reparatur-ohne-beispielsatz`
(1×); `evidence/slice-236.md` in `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (5×, Stand
unverändert verkörpert — der fünfte Beleg zeigt die Verkörperung als Fänger wirksam, nicht als
Verhinderer).

**Folge-Slices:** keine neuen; slice-237 und slice-238 setzen um und tragen die Testtabelle.

**Risiken aus §6:** zwei Risiken — *eingetreten* (Lexik, gefangen und behoben; Folge-Slices tragen die
Testtabelle) und *entfallen* (Rauschen, gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01, nachgezogen nach dem Review):
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe` (4×, verkörpert in `.claude/commands/slice.md` und im
Reviewer-Skill) trifft diesen Slice direkt; `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) ebenso.
§6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
