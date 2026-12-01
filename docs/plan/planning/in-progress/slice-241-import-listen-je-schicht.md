# slice-241 — Import-Listen je Schicht: Umsetzung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv` (`make slice-mv`).

**Welle:** welle-19 — [Welle-Plan](../welle-19-gradle-konsument-wuensche.md).

**Bezug:** GitHub-Issue #16; die Anforderung und Folge-ADR aus slice-240.

**Berührte Spec-Stellen:** [SPEC-RULE-001](../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung), [SPEC-CONF-001](../../../../spec/spezifikation.md#spec-conf-001--konfigurationsschema) — nachgezogen, wo die Umsetzung präzisiert.

**Verantwortlich:** Claude — gesetzt beim Übergang nach `next/` (Maintainer-Wort 2026-12-01: Welle durchlaufen).

**Autor:** Claude. **Datum:** 2026-12-01.

**Lerneintrag — Form:** geschärfte Regel.

---

## 1. Ziel und Abgrenzung

**Ziel:** `forbidden_constructs: {app: ["java.sql."]}` lädt und meldet am Beispiel aus #16;
`allowed_imports` meldet jedes nicht gelistete Import-Symbol einer Quelldatei auf ein fremdes Ziel als
`import-unlisted` (Build-Kanten zählen nicht).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- **Der Vertrag.** *Ein Folge-Slice hat ihn geliefert:* slice-240.

## 2. Definition of Done

- [x] Config: Validierung nach der Folge-ADR (fail-closed bleibt für unbekannte Schicht, leere
      Muster, leere Liste), `allowed_imports` dekodiert (Test je Fehlerfall).
- [x] Kern: Blacklist je Rolle, Allowlist je Schicht; heute gültige Konfigurationen byte-gleich
      (Test, Mutationsprobe am Befund).
- [x] Spezifikation, Benutzerhandbuch (§4 „bekannte Lücke" auflösen), README, CHANGELOG
      `[Unreleased]`.
- [x] Unabhängiger Review, Report unter [`docs/reviews/`](../../../reviews/README.md) — frischer Kontext, kein Selbst-Review.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register fortgeschrieben (oder „keine Beobachtung" notiert).
- [x] Jedes Risiko aus §6 trägt einen Ausgang.

`make gates` und `make verify` grün — Ausgabe in eine Datei, Exit-Code getrennt geprüft.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `internal/adapter/driven/config/config.go` | update | Validierung, Schema |
| `internal/hexagon/core/rules.go`, `model.go` | update | Auswertung |
| Tests, Doku | update | Fixture aus #16 |

## 4. Trigger

**Start** (`open` → `next`): slice-240 liegt in `done/`.

**Rückführungen — vorab benannt:**

- `in-progress` → `next`: Blacklist und Allowlist sprengen eine Review-Sitzung.

## 5. Closure-Trigger

DoD vollständig, Gates grün, Closure-Notiz mit Lerneintrag.

## 6. Risiken und offene Punkte

- **Fehlertext von [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md)** nennt
  `constructs` als Gegenstück und „ausgewertet wird nur port" — er muss mit der Folge-ADR
  wechseln, sonst widerspricht die Meldung dem Verhalten (Test auf den Wortlaut). — **Ausgang:** *entfallen*, gestrichen mit Begründung: der Fehlertext aus [ADR-0033](../../adr/0033-forbidden-constructs-fail-closed.md) Punkt 2 entfällt
  mit der Rollen-Prüfung; die verbleibenden Meldungen (unbekannte Schicht, leeres Muster, leere Liste)
  sind wortgleich zu vorher, ein Test hält sie, und der Review verglich die Ausgabe an 13
  Konsumenten-Bäumen byte-gleich.

## 7. Closure-Notiz

**Lerneintrag — Form: geschärfte Regel.** Der Glossar-Eintrag zu `forbidden_constructs` behauptete nach
der Umsetzung weiter „nur `port`" (Review H-1) — obwohl die Regel „eine neue Regel steht in vier
Katalogen" seit slice-239 verkörpert ist und der Delta-Review zu slice-240 genau diese Stelle übergeben
hatte. Die vier Kataloge sind Regel-Listen; eine geänderte **Wirkung eines Schlüssels** steht auch
dort, wo der Schlüssel erklärt wird. Geschärft in `.claude/commands/slice.md` Schritt 7: jede Erwähnung
des Schlüssels wird gesucht und gegen das neue Verhalten gelesen.

**Geliefert:** `forbidden_constructs` an jeder Rolle (Befund `forbidden-construct` außerhalb `port`,
an `port` weiter `port-impurity`), `allowed_imports` mit genauen Einträgen, Präfix nur mit Trenner und
voll verankerter Regex (Befund `import-unlisted`, nur Quell-Importe auf Ziele ohne Schicht);
Handbuch 1.51, READMEs, `--print-config`. Anforderung:
[AC-FA-RULE-014](../../../../spec/lastenheft.md#ac-fa-rule-014).

**Review:** [Report](../../../reviews/2026-12-01-slice-241-listen-je-schicht.md): 2 HIGH, 4 MEDIUM, 3 LOW,
3 INFO; Byte-Gleichheit an 13 Konsumenten-Bäumen und einer Port-Fixture belegt. Behoben: H-1
(Glossar), H-2 (in Python zählt auch ein `#`-Kommentar — der Absatz sagte „Kommentare zählen nicht"),
M-1 (drei Kommentare), M-2 (eine von der Grenz-Diagnose als unbeurteilt genannte Zeile kann
`import-unlisted` melden — jetzt in Spezifikation und Handbuch benannt, wie es
[ADR-0049](../../adr/0049-listen-je-schicht.md) zusagt), M-3 (Regex „für sich" jetzt getestet, Mutation
rot), M-4 und L-1 (doppelter Schlüssel, Nicht-String, Alias im Objekt-Eintrag sind Exit 2), L-2
(Kommentar zur Kopplung an `ruleFor`), L-3, I-3. **Bewusst stehen geblieben:** dieselbe Lücke wie M-4
im Objekt-Eintrag von `shapes.allow` (Bestand, nicht Gegenstand dieses Slice); I-1 (`allowed_imports: {}`
lädt wie ein fehlender Block, wie `forbidden_constructs`); I-2 (die Plan-Tabelle nannte `lists.go` und
`--print-config` nicht — ein anderer Ort, kein größerer Umfang).

**Was hat funktioniert:** der Reviewer verglich zwei Bilder an 13 realen Bäumen und eine eigene
Port-Fixture — die Byte-Gleichheit ist gemessen, nicht angenommen.

**Was ging anders als geplant:** einmal schlug `gocognit` an (das Lesen des Objekt-Eintrags) — durch
Auslagern gelöst; einmal war eine Mutations-Probe ungültig (sie brach den Compile statt einen Test) und
wurde übersetzbar wiederholt.

**Steering-Loop-Eintrag:** geschärfte Regel — liegt in `.claude/commands/slice.md §Zum Abschluss`
(Schritt 7). Auslöser: `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (slice-223, slice-239,
slice-241 — 3×).

**Beobachtungs-Register (`../observations/`):** `evidence/slice-241.md` in
`BEO-USER/readme-hinkt-der-vertragsaenderung-nach/` ergänzt (3×, verkörpert, geschärft);
`BEO-USER/sprachgebundene-aussage-verallgemeinert/` neu angelegt (1×) für H-2.

**Folge-Slices:** keine.

**Risiken aus §6:** das eine Risiko trägt den Ausgang *entfallen* (gestrichen mit Begründung).

**Drei Paarungen:** trägt die Closure der welle-19 (das Repo führt eine offene Welle).

**Trigger-Audit der aktiven MR:** [`MR-016`](../../../../harness/conventions.md#mr-016) [`MR-019`](../../../../harness/conventions.md#mr-019) [`MR-025`](../../../../harness/conventions.md#mr-025) [`MR-027`](../../../../harness/conventions.md#mr-027) [`MR-028`](../../../../harness/conventions.md#mr-028) [`MR-029`](../../../../harness/conventions.md#mr-029) [`MR-030`](../../../../harness/conventions.md#mr-030) — 0 offen (geprüft 2026-12-01).

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** `KERN` (Achsen 1, 2, 3 ✓), `ADAPT` (Achsen 2, 3 ✓),
`USER` (Achsen 2, 3 ✓).

**Vorgelagert — offene Beobachtungen sichten** (2026-12-01): `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`
(2×) — trifft, wenn die Umsetzung eine Ausgabe anders entscheiden muss, als die Anforderung sie
festlegt; `BEO-USER/readme-hinkt-der-vertragsaenderung-nach` (1×) — READMEs mit dem Handbuch
nachziehen.

**Modus-Begründungsblock:** alle berührten Sub-Areas GF.
