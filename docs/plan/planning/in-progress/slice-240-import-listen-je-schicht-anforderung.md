# slice-240 — Import-Listen je Schicht: Anforderung und Folge-ADR

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #16; [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) (`forbidden_constructs`), [AC-FA-RULE-011](../../../../spec/lastenheft.md#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak) (Abgrenzung); [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) (Auswertung nur an `port`).

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema).

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** Der Vertrag steht für zwei Listen je Schicht: (a) `forbidden_constructs` wirkt an
**jeder** Rolle, nicht nur an `port` (Blacklist); (b) `allowed_imports: {<schicht>: [muster…]}`
macht jeden anderen Import der Schicht zum Befund `import-unlisted` (Allowlist, fail-closed).
Beides ist opt-in durch die Konfiguration selbst: ein `forbidden_constructs`-Eintrag außerhalb
`port` bricht heute mit Exit 2 ab, ändert also keine heute gültige Konfiguration
(Maintainer-Entscheid 2026-12-01).

**Zu entscheiden (mit Begründung in der Folge-ADR):** Befundname außerhalb `port` (bleibt es
`port-impurity` an Ports, und welcher Name gilt an anderen Rollen); was Punkt 2 aus
[ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) ersetzt und was bleibt (Punkt 1, 3,
4 gelten weiter); ob `allowed_imports` Importe **in eigene Schichten** mitzählt oder nur
repo-externe; Muster-Form (`substring`/`regex` wie `tech`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Code.** *Schicht-Abgrenzung*: slice-241.
- **Voll qualifizierte Namen in der Allowlist.** *Ein anderer Vorgang:* ob sie einbezogen werden,
  entscheidet die Anforderung zu #20 (slice-236); diese hier sagt es nicht zu (Review H-2).

## 2. Definition of Done

- [x] Lastenheft: Änderung an [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity)
      (jede Rolle) und neue Anforderung `allowed_imports` — je drei Pfade plus Out-of-Scope,
      Versions-Bump, Historie.
- [x] Folge-ADR mit `Supersedes` für Punkt 2 aus [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md),
      Index-Eintrag.
- [x] Spezifikation geschärft und CHANGELOG `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `spec/lastenheft.md` | update | eine geänderte, eine neue AC |
| ADR, Index | neu / update | Folge-ADR |
| `spec/spezifikation.md`, `CHANGELOG.md` | update | Vertrag |

## 4. Trigger

**Start** (`open` → `next`): slice-239 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Blacklist und Allowlist brauchen getrennte ADRs.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Allowlist meldet Rauschen** für Standardtypen (`kotlin.`, `java.lang.`, Go-Standardpakete):
  die Anforderung misst an einem realen Baum, wie lang eine brauchbare Liste wird
  (`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`, 2×: Messung an zwei Sprachen). — **Ausgang:** *entfallen*, gestrichen mit Begründung: gemessen sind die fremden Importe der
  Kern-Schichten zweier Konsumenten in zwei Sprachen mit sechs Präfixen (d-migrate, Kotlin) bzw. einer
  Handvoll genauer Standardpakete (a-check, Go) abgedeckt — eine Liste, die man pflegt.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Zwei Fehlerklassen, die mit slice-246 als Prosa in
`.claude/commands/slice.md` verkörpert wurden, traten hier ein **viertes** Mal auf: die Zählung von
`forbidden_constructs` war ohne den Code (`constructsFromSource`, `dedupeSort`) festgelegt (M-2), und
die Präfix-Semantik war nur an der Länge zweier Listen gemessen, nicht je Sprache der Extraktion
gegengeprüft (M-1, im Delta D-M-1). Die Prosa-Form gilt damit als ausgeschöpft (Regelwerk Modul 6).
**Ein mechanischer Sensor trägt nicht:** ob ein Vertrag gegen den erzeugenden Code und je Sprache
gegengeprüft *wurde*, ist ein Urteil; ein Pflichtabschnitt „Gegenprobe" prüfte nur, dass er
existiert, und erzeugte Pflichterfüllung. Verkörpert ist die Prüfung darum dort, wo beide vierten Fälle
gefangen wurden — im Reviewer-Skill als eigene HIGH-Klasse „Spec-Slice ohne Gegenprobe".

**Geliefert:** [AC-FA-RULE-014](../../../../spec/lastenheft.md#ac-fa-rule-014) (Lastenheft 0.34.0) — statt
der im Plan genannten Änderung an [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity)
eine eigene Anforderung, weil sie zwei Listen und zwei neue Befunde trägt und [AC-FA-RULE-004](../../../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity) die
Port-Disziplin bleibt; [ADR-0049](../../adr/0049-listen-je-schicht.md) (löst Punkt 2 von
[ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) ab); Spezifikation 0.44.0; CHANGELOG.

**Review:** zwei Durchgänge. Der erste
([Report](../../../reviews/2026-12-01-slice-240-listen-je-schicht-anforderung.md)) fand 3 HIGH: Build-
Koordinaten unter der Allowlist widersprachen [ADR-0046](../../adr/0046-build-kanten-gradle-kotlin.md)
Punkt 5 (H-1 — jetzt ausgenommen, `shapes` ist die Positivliste der Build-Datei), eine Zusage zu voll
qualifizierten Namen ohne Anforderung (H-2), eine falsche Behauptung über die Grenz-Diagnose (H-3).
Der Delta-Review ([Report](../../../reviews/2026-12-01-slice-240-listen-je-schicht-delta.md)) bestätigte
H-1, H-3, M-2 und L-1…L-4 und fand eine falsche Aussage zu TypeScript (D-H-1) und zwei stille
Weiten der Extraktion (D-M-1: Python `from a import b` liefert `a`, TypeScript `.` ist Präfix aller
relativen Specifier) — beide jetzt in Spezifikation und ADR benannt. Die Rest-Aussage zu H-2 in §1
ist korrigiert.

**Was hat funktioniert:** der Reviewer prüfte je Sprache gegen die Extraktions-Regexe und fand, was
die Listenlängen-Messung nicht zeigte (`path` erlaubte still `path/filepath`).

**Was ging anders als geplant:** zwei Review-Runden; die Präfix-Semantik wechselte von „segmentgenau"
zu „genau, Präfix nur mit Trenner", weil Go und C++ Unterpakete als eigene Pakete führen.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.harness/skills/reviewer.md §Klassifikation`
(HIGH „Spec-Slice ohne Gegenprobe"). Auslöser: `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(slice-229, slice-230, slice-246, slice-240 — 4×), `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`
(slice-209, slice-210, slice-246, slice-240 — 4×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-240.md` in beiden genannten Einträgen
ergänzt (je 4×); ihr Stand nennt jetzt Prosa-Regel **und** Reviewer-Skill und begründet, warum kein
mechanischer Sensor trägt.

**Folge-Slices:** keine; slice-241 setzt um und muss die vier Regel-Kataloge nachziehen
(`.claude/commands/slice.md` Schritt 7).

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `SPEC` (Achsen 1, 2, 3 ✓) und `ADR` (Achsen 1, 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) und `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×) treffen diesen Slice; ein dritter
Beleg wäre je eine Lücke mit eigenem Folge-Slice. §6 führt die Gegenmaßnahmen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
