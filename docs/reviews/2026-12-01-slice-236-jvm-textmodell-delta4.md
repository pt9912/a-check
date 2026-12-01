# Review-Report: slice-236 (vierter Delta-Re-Review) — 2026-12-01

**Review-Art:** vierter, eng begrenzter Delta-Re-Review (Modul 10). Der Lauf ist unabhängig und hat
einen frischen Kontext, er ist kein Selbst-Review. Geprüft wird das Fix-Delta gegen die Findings H-7,
M-13, M-14, L-14, L-15, L-17 und L-18 des dritten Delta-Reviews. Geprüft wird außerdem, ob die
geänderten Regeln neue Fehler einführen. Die Häufigkeiten habe ich an den lokalen Checkouts von
d-migrate (`0d43baf82`), belief-agent (`3eec1e3`) und open-iam (`188f98a`) selbst gemessen, mit der
jeweils eigenen `.a-check.yml` (`package_base` und `tech`-Muster). Ich habe dort nur gelesen, die
Zähl-Skripte liegen im Scratch-Verzeichnis des Laufs.

**Gegenstand:** Commit `d3bbe11` (slice-236, AC-FA-EXTRACT-003, AC-FA-RULE-015, ADR-0050). Das ist das
Fix-Delta auf `9f6f061`.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen. Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `d3bbe11` fest.

**Eingangs-Kontext:**

- Dritter Delta-Review dieses Slice (`2026-12-01-slice-236-jvm-textmodell-delta3.md`)
- ADR-0050 (Stand `d3bbe11`, Proposed), Punkte 3 bis 5, Konsequenzen, Fitness
- AC-FA-EXTRACT-003, AC-FA-RULE-015 samt Historie-Zeile 0.35.0 des Lastenhefts
- SPEC-EXTRACT-001 *Kotlin-Textmodell* Punkte 1 und 2, SPEC-RULE-001 *Schnittstellen-Herkunft*,
  Historie-Zeile 0.45.0 der Spezifikation
- `AGENTS.md` §3
- Kotlin-Namensauflösung: das erste Segment eines qualifizierten Typs wird als **Klassifizierer**
  gesucht (umschließende Deklarationen, explizite Importe, dasselbe Paket, Stern-Importe), erst danach
  als Paket; eine importierte Funktion oder Property ist kein Klassifizierer
- Probe `B5Umbruch.kt` und deren README-Zeile in open-iam (`docs/plan/adr/belege/0014/a-check-abdeckung`)

---

## Stand der Findings des dritten Delta-Reviews

| ID | Stand | Begründung |
|---|---|---|
| H-7 | behoben | Das Lastenheft beendet die Liste jetzt „bis zu einem Zeilenende ohne Komma **nach dem ersten Typnamen**“. Damit beendet der Umbruch nach `:` nichts mehr. Durchgespielt mit `class A(x: X) :` + Umbruch + `B(x), I {`: Die Liste endet an `{`, und die Einträge sind `B` und `I`. Lastenheft, Spezifikation und ADR sagen jetzt dasselbe. Das Kriterium *Boundary (Formen)* nennt den Umbruch nach `:` weiter nicht; das ist die Wahl des Implementers und kein Widerspruch mehr |
| M-13 | behoben | Eine Verbindung darf jetzt auch aus einzelnen Segmenten bestehen. `java` · `.sql` · `.Timestamp` (B5) wird zu `java.sql.Timestamp`. Der erste Teil trägt keinen Typ, also entsteht keine Kante, und die Probe-Konfiguration trifft `tech` `java.sql`, also gibt es eine Zeile im Hinweis. Das deckt die Erwartung der Probe („kein Befund“). Aufrufketten: `repo` · `.find()` bildet eine Verbindung ohne Wirkung. `foo()` · `.bar`, `foo!!` · `.bar` und `x` · `?.y` bilden keine Verbindung, weil `)`, `!!` oder `?` dazwischen steht. `dev.example.Config` · `.builder()` zählt über den ersten Teil wie bisher. Kein Name, der vorher gezählt hat, verliert seine Kante, weil ein Teil mit ≥ 2 Segmenten ohne Typ schon nach der alten Regel ein Bruchstück war. Gemessen (Perl-Tokenisierer ohne Kommentare und Zeichenketten, über alle getrackten `.kt`): d-migrate hat 283 Verbindungen (41 mit Typ im ersten Teil, 242 ohne), belief-agent 18 (alle ohne), open-iam 6 (alle ohne). Davon steht genau **eine** im Hinweis, nämlich B5. Keine Aufrufkette trifft `package_base` oder eines der `tech`-Muster (substring), auch nicht die 30 Muster von open-iam. Zweiter Zähler (Zeilen, die mit `.Bezeichner` beginnen, nach einer Zeile, die mit einem Bezeichner endet, mit Kommentaren): d-migrate 353. Die Größenordnung passt. Rest → L-22 |
| M-14 | behoben, neuer Fehler | Die neue Reihenfolge ist (1) umschließende Deklarationen, (2) Import über `F`, (3) Paket, (4) Stern-Import, (5) der Name, wie er dasteht. `dev.x.app.Clock` ohne passenden Import: (1) bis (4) treffen nicht, (5) entscheidet. `Outer.Inner` mit `import a.b.Outer` ergibt in (2) `a.b.Outer.Inner`. Liegt `Outer` im selben Paket, trifft (3) `p.Outer.Inner`. Ist `Outer` umschließend, trifft (1). `import a.b.Gate as G` + `G.Decision` ergibt in (2) `a.b.Gate.Decision`. `Map.Entry` geht über (5), der Typ ist fremd. Das entspricht Kotlin. Stufe (2) unterscheidet aber nicht, ob ein Import einen Klassifizierer bringt → L-19 |
| L-14 | behoben | „468 = 267 Code + 201 Kommentar mit `grep`“ und „463 mit `perl`“ stimmen mit den beiden Delta-Reviews überein. 452 ist als nicht reproduziert ausgewiesen, „rund 260 im Code“ liegt zwischen 262 und 267 |
| L-15 | teilweise | Der Rumpf ist jetzt bestimmt: „das `{…}`, das ihre Supertyp-Liste beendet oder, ohne Liste, als nächstes Code-Token auf Kopf folgt“. `class Marker` + Umbruch + `fun f() { class L : P }` ist geklärt, `Marker` hat keinen Rumpf. Offen bleibt der Allman-Stil **mit** Liste: `class A : B` + Umbruch + `{`. Die Liste endet am Umbruch und nicht an `{`, und das „ohne Liste“ gilt nicht, also hat `A` keinen Rumpf. Gemessen: 0/0/0. Dieselbe Wortwahl schließt einen weiteren Fall aus → L-20 |
| L-17 | behoben | (a) Die Mehrdeutigkeit gilt nur noch, wenn der Name eine Schnittstelle ist („Ist er eine Schnittstelle und haben …“). (b) „Ein voller Name … ist eine Schnittstelle, wenn einer seiner Einträge eine ist.“ (c) steht als benannte Grenze in den ADR-Konsequenzen und ist gemessen. Kleinen Rest → I-1 |
| L-18 | behoben | ADR und Spezifikation sagen beide „nachdem der erste Typname gelesen ist (eine Annotation beginnt keinen Eintrag)“. Die neue Fassung führt aber einen neuen Fall ein → L-21 |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| L-19 | LOW | In Stufe (2) entscheidet **jeder** Import, dessen lokaler Name `F` gleicht, auch der Import einer Funktion oder Property. Kotlin sucht `F` dagegen nur unter den Klassifizierern, und die ADR sagt selbst: „Kotlin löst das erste Segment zuerst als Typ auf.“ Bei `import foo.dev` (eine Funktion) + `class X : dev.x.Y` entscheidet a-check mit `foo.dev.x.Y`. Der Typ gilt als fremd, und der Befund fehlt still. Kotlin löst `dev.x.Y` als Paketpfad auf. Der Fehler entsteht in diesem Commit, weil vorher der ausgeschriebene Name als Erstes entschied. Gemessen: Importe, deren lokaler Name eine Paketwurzel ist (`dev`/`io`/`org`/`com`/`java`/`javax`/`kotlin`/`kotlinx`/`net`/`jakarta`/`android`/`de`): 0/0/0. Ausgeschriebene Supertypen mit kleinem `F` gibt es 10/0/2, und keiner davon hat einen Import mit diesem lokalen Namen. | SPEC-RULE-001 *Schnittstellen-Herkunft* Stufe (2); ADR-0050 §5; AC-FA-RULE-015 („Kotlins Reihenfolge“) | `spec/spezifikation.md:656-659`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:93-97` | ja — Testfall `import foo.dev` (Funktion) + Schnittstelle `dev.x.Y` im Index | Auflösungs-Regel deckt eine Sprachform nicht |
| L-20 | LOW | Laut der neuen Rumpf-Definition ist der Rumpf nur das `{`, das die Liste **beendet**, oder bei einer Deklaration ohne Liste das nächste Code-Token. Endet die Liste an `where` (`class A<T> : B where T : Any { class C : P }`), trifft keiner der beiden Fälle zu. `A` hat dann keinen Rumpf, `C` bekommt den vollen Namen `p.C` statt `p.A.C`, und Stufe (1) sucht in `C` nicht unter `A`. Gemessen: Klassenköpfe mit `where` je 0 (eine Fundstelle in d-migrate liegt in KDoc). | SPEC-EXTRACT-001 Punkt 2; ADR-0050 §4 | `spec/spezifikation.md:385-388`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:87-89` | ja — Durchspielen des Beispiels | Auflösungs-Regel deckt eine Sprachform nicht |
| L-21 | LOW | Das neue Listen-Ende („nachdem der erste Typname gelesen ist“) greift nie, wenn der erste Eintrag ein Funktionstyp ist, denn „ein Eintrag, der mit `(` beginnt, hat keinen Typnamen“. `interface H : (Req) -> Res` oder `abstract class A : (Int) -> Unit` haben ohne Rumpf kein Ende am Umbruch. Die Liste läuft dann in die nächste Deklaration bis zu deren `{`. Kommata auf Ebene 0 im nächsten Kopf (`class B : C, D {`) werden so zu Einträgen von `A`, und `B`s `{…}` wird zum Rumpf von `A`. Das kann einen falschen Befund ergeben. Nach der alten Fassung („nachdem ein Eintrag begonnen hat“) endete diese Liste. Gemessen mit zwei Zählern (Perl mit balancierten Klammern, `grep` je Zeile): Supertyp-Listen, die mit einem Funktionstyp beginnen, gibt es je 0. | SPEC-EXTRACT-001 Punkt 2; ADR-0050 §4; AC-FA-RULE-015 | `spec/spezifikation.md:374-377`, `:381-382`; `docs/plan/adr/0050-kotlin-namen-und-supertypen.md:77-80`; `spec/lastenheft.md:568` | ja — Durchspielen von `abstract class A : (Int) -> Unit` + Umbruch + `class B : C, D {` | Lexik-Vertrag ohne Gegenprobe an der Sprache |
| L-22 | LOW | Das Out-of-Scope von AC-FA-EXTRACT-003 sagt ohne Bedingung: „Namen über einen Zeilenumbruch, deren erster Teil keinen Typ trägt (sie stehen im Hinweis des Kotlin-Textmodells)“. Die Beschreibung zählt jetzt auch Ketten aus einem einzelnen Segment dazu („auch nach einem einzelnen Segment wie `java`“). Damit ist jede Aufrufkette `repo` · `.find()` ein solcher Name. Im Hinweis stehen laut Beschreibung und Spezifikation aber nur die Namen, die `package_base` oder ein `tech`-Muster träfen. Gemessen: Von 307 Verbindungen in den drei Konsumenten steht eine im Hinweis. | AC-FA-EXTRACT-003 (Out-of-Scope ↔ Beschreibung) | `spec/lastenheft.md:808-809` | ja — Wortvergleich | Zusage weiter als ihre Definition |
| L-23 | LOW | Im Satz „als nächstes Code-Token auf Kopf folgt“ fehlt der Artikel. Die ADR schreibt „auf den Kopf“. | SPEC-EXTRACT-001 Punkt 2 | `spec/spezifikation.md:387` | ja — Wortvergleich | Wortlaut |
| I-1 | INFO | Steht ein voller Name als Schnittstelle in Schicht A und als Klasse in Schicht B im Index, meldet die Spezifikation ihn als mehrdeutig. Das Lastenheft spricht nur von „Schnittstellen in verschiedenen Schichten“. Die Spezifikation zeigt hier mehr an, als das Lastenheft nennt, und widerspricht ihm nicht. Volle Namen mit gemischter Art: 0 (dritter Delta-Review). | AC-FA-RULE-015 ↔ SPEC-RULE-001 | `spec/spezifikation.md:660-664`; `spec/lastenheft.md:574-576` | ja — Wortvergleich | — |

Keine HIGH-Findings; die adversarische Verifikation entfällt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Auflösung mit dem ersten Segment | geprüft, ohne Befund außer L-19: `dev.x.app.Clock` ausgeschrieben, `Outer.Inner` über Import, Paket und umschließende Deklaration, Alias mit und ohne Rest, `import java.time.Clock` gegen einen Stern-Import, `Map.Entry` fremd. Umschließend vor Import vor Paket vor Stern-Import entspricht Kotlins Reihenfolge |
| Verbindung gegen Aufrufketten | geprüft, ohne Befund außer L-22: keine Aufrufkette wird still oder laut falsch behandelt. `?.`, `!!.` und `)` brechen die Verbindung. Gemessene Fehl-Hinweise: 0 in drei Konsumenten. Ein Kommentar zwischen den Teilen ist im Wortlaut nicht geregelt („nur durch Zeilenumbrüche“); gemessen 1-mal in d-migrate, ohne Wirkung |
| Typ im ersten Teil | geprüft, ohne Befund: `dev.example.Config` · `.builder()` und `java.sql.ResultSet` · `.TYPE_FORWARD_ONLY` zählen über den ersten Teil; „er“ bezieht sich auf den ersten Teil, das Symbol ist dasselbe |
| Probe B5 | geprüft, ohne Befund: weder Kante noch Befund, eine Zeile im Hinweis an Zeile 3 (Tokenisierer-Nachbildung) |
| Lastenheft ↔ Spezifikation ↔ ADR | geprüft, ohne Befund außer L-21, L-22 und I-1: Listen-Ende, fünf Stufen samt Entscheid durch (2) und (5), Verbindung, Typ im ersten Teil, Mehrdeutigkeit nur für Schnittstellen |
| Historie ↔ Rumpf | geprüft, ohne Befund: Lastenheft 0.35.0 (Verbindung „nur mit Typ im ersten Teil“, Reihenfolge „zuletzt ausgeschrieben“) und Spezifikation 0.45.0 (Ende „nach dem ersten Typnamen“, „Import über das erste Segment“) decken sich mit dem Rumpf; die Köpfe stehen weiter auf 0.35.0 und 0.45.0 |
| ADR-Fitness | geprüft, ohne Befund: Verbindung aus einzelnen Segmenten, Aufrufkette ohne Hinweis und `Outer.Inner` über das erste Segment sind genannt; L-19 bis L-21 sind dort nicht genannt |
| `AGENTS.md` §3.4 im Delta | geprüft, ohne Befund: die `+`-Zeilen unter `spec/` nennen keine ADR, keinen Slice, keine Welle, keinen Hash, kein `ktlint`, keinen Konsumenten und keine Probe (`grep`) |
| `AGENTS.md` §3.1/§3.2/§3.3/§3.5/§3.6/§3.7 | geprüft, ohne Befund: kein Code, kein Move; ADR-0050 ist `Proposed`, die Geschichte-Zeile nennt den dritten Delta-Review |
| Commit-Traceability | geprüft, ohne Befund: die Message nennt slice-236, beide `AC-*` und ADR-0050 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 5 |
| INFO | 1 |

Stand des dritten Delta-Reviews: Behoben sind H-7, M-13, L-14, L-17 und L-18. M-14 ist behoben, die
Fassung führt aber einen neuen Fehler ein (L-19). L-15 ist teilweise behoben (Allman mit Liste).
Neu sind L-19 bis L-23 und I-1.

**Finding-Klassen dieses Laufs:** Auflösungs-Regel deckt eine Sprachform nicht (L-19, L-20) ·
Lexik-Vertrag ohne Gegenprobe an der Sprache (L-21) · Zusage weiter als ihre Definition (L-22) ·
Wortlaut (L-23)

L-19 und L-21 entstehen wie M-14 im Fix selbst. Die neue Regel wurde gegen den Fall geprüft, den der
vorige Review nannte, aber nicht gegen die Formen, die die alte Regel schon richtig behandelte. Bei
L-19 ist das der ausgeschriebene Name neben einem gleichnamigen Funktions-Import, bei L-21 ein
Funktionstyp als erster Eintrag. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser
Report.

## Verdikt

**Merge-blockierend:** nein. Die offenen Findings sind fünf LOW und ein INFO. Jeder Rest ist in den drei
Konsumenten mit 0 gemessen, die Probe B5 ausgenommen, und die ist jetzt gedeckt.

Tragfähig ist das Delta: Lastenheft und Spezifikation widersprechen sich beim Listen-Ende nicht mehr.
Die Probe des Anfragenden steht im Hinweis. Keine gemessene Aufrufkette erzeugt einen Fehl-Hinweis. Die
Auflösung über das erste Segment folgt Kotlins Reihenfolge für Klassifizierer.

**Übergabe:** Findings an den Implementer von slice-236. Dieser Report ist Lauf-Beleg, keine
Verifikation; DoD- und Spec-Konformität prüft der Verifier getrennt (Modul 11).
