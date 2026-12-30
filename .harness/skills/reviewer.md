# Reviewer-Skill — a-check

- **Status:** Accepted
- **Gilt für:** Plan-/Design-/Code-Review der Doku- und (ab slice-003)
  Code-Artefakte dieses Repos.
- **Bezug:** [`AGENTS.md`](../../AGENTS.md) §3 (Hard Rules) + §5 (Traceability);
  Regelwerk **v6.13.0** Modul 10 (vendored: [`.harness/baseline/v6.13.0/regelwerk/modul-10-review-harness.md`](../baseline/v6.13.0/regelwerk/modul-10-review-harness.md)). Baseline: [`harness/conventions.md`](../../harness/conventions.md) §Baseline.

Repo-spezifisches „worauf achtest du", damit ein Reviewer-Agent zwischen
Sessions nicht driftet (Regelwerk Modul 10). Diese Datei wird versioniert,
nicht überschrieben (ADR-Hard-Rule, Modul 4).

## Kontext-Eingang (Pflicht)

Bevor der Reviewer den Gegenstand liest:

- der Review-Gegenstand (Diff, ADR-Entwurf, Slice-Plan)
- [`spec/lastenheft.md`](../../spec/lastenheft.md) für referenzierte `AC-*`-IDs
- ADRs aus [`docs/plan/adr/`](../../docs/plan/adr/), deren ID im Gegenstand
  vorkommt — nur aktive (`Proposed`/`Accepted`), nie `Superseded`
- [`AGENTS.md`](../../AGENTS.md) §3 Hard Rules
- frühere Findings am selben Bereich ([`docs/reviews/`](../../docs/reviews/))

## Klassifikation (für dieses Repo)

**HIGH** — blockiert:
- Verstoß gegen eine Hard Rule ([`AGENTS.md`](../../AGENTS.md) §3.1–§3.6)
- Harness-Lüge: behauptetes Gate ohne Make-Target, erfundene ID, stille Setzung
- Spec-Stratum referenziert abwärts (ADR/Slice) — Referenz-Richtung verletzt
- nachweislich falsche Tatsachenbehauptung (gegen ein Repo-Artefakt verifiziert)
- **Kommentar trägt keine der Kommentar-Klassen** — er beschreibt die verworfene
  Alternative („ohne X wäre …"), einen abwesenden Text („früher stand hier …")
  oder bricht mitten im Satz ab, weil eine Teilersetzung den Rest stehen ließ.
  Gilt für Code, Konfiguration, Skripte
  ([`AGENTS.md`](../../AGENTS.md) §3.7). **Kein Gate fängt das** — die Regel ist
  inferentiell und hängt am Review.
  *Im Bestand belegt:* [`BEO-HARNESS/hard-rule-37-ohne-sensor`](../../docs/plan/planning/observations/BEO-HARNESS/hard-rule-37-ohne-sensor/observation.md)
  (slice-108, slice-169).
- **Zustandsfeld trägt Chronik** — eine `Stand`-/`Status`-Zelle (Roadmap,
  Beobachtungs-Register, Meilenstein) erzählt, *wie* der Zustand entstand,
  statt Zustand und Beleg als auflösbaren Anker zu nennen; oder ein Drift-Log
  protokolliert Schließungen und erreichte Meilensteine. **Kein Gate fängt
  das.** Zwei Ausprägungen, beide teuer geworden: ein `state.md`, das nach der
  Behebung den behobenen Zustand weiter behauptet, und eines, dessen
  `Stand:`-Zeile bei 3× keinen der drei Ausgänge trägt.
  *Im Bestand belegt:* [`BEO-HARNESS/chronik-in-gelesenen-dateien`](../../docs/plan/planning/observations/BEO-HARNESS/chronik-in-gelesenen-dateien/observation.md)
  (slice-103, slice-182).
- **Norm nur im Template-Kommentar** — eine Regel steht im `<!-- -->`-Block
  einer vendorten Ziel-Form und nirgends sonst. Sie ist weg, sobald jemand die
  Vorlage kopiert und die Kommentare löscht — und **a-check kopiert sie**
  ([`docs/plan/planning/README.md`](../../docs/plan/planning/README.md) §Beim
  Kopieren der Slice-Ziel-Form; eigene Vorlagen-Dateien führt das Repo nicht).
  *Besetzter Fall:* `v6.13.0` · `templates/docs/reviews/review-report.template.md`
  trägt im vierten Kommentarblock die Norm *„die Klassen-Bezeichnung muss über
  Läufe hinweg stabil sein"* — sie steuert den Steering-Loop-Zähler und steht
  **nur dort**.
  **Zweite Ausprägung, hiesig:** [`.d-check.yml`](../../.d-check.yml) trägt die
  Begründung jeder Regel ausschließlich in Kommentaren. Das ist zulässig — aber
  eine *Zusage* darf dort nicht allein stehen; sie gehört in
  [`AGENTS.md`](../../AGENTS.md) §4 oder eine Sensor-Datei, die der Lauf liest.
  **Kein Gate fängt beides.**

- **Spec-Slice ohne Gegenprobe** — eine Anforderung oder ADR legt eine **Ausgabe** fest
  (Zeilenform, Kopfzeile, Reihenfolge, Zählung, Ort eines Hinweises), ohne dass sie gegen den Code
  gelesen ist, der die Ausgabe heute erzeugt; oder sie legt eine **Lexik/Grammatik** fest (welche
  Symbole, Formen, Literale, Trenner gelten), ohne dass sie gegen **jede** Sprache der Extraktion und
  gegen reale Dateien geprüft ist. Prüfe beides selbst: lies den erzeugenden Code und spiele je
  Sprache einen naheliegenden Fall durch — gemeldet wird, was der Vertrag anders sagt als der Code
  oder was still zu weit bzw. nie trifft. **Kein Gate fängt das** — ob gegengeprüft *wurde*, ist ein
  Urteil; ein Pflichtabschnitt prüfte nur, dass er existiert.
  *Im Bestand belegt:* [`BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`](../../docs/plan/planning/observations/BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest/observation.md)
  und [`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`](../../docs/plan/planning/observations/BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe/observation.md)
  (je 4×, `seit slice-240`).

**MEDIUM** — vor Merge/Acceptance klären:
- unbelegte Tatsachenbehauptung (nicht gegen ein Repo-Artefakt belegbar)
- **Bedingung ohne Mutation** — eine Bedingung des Codes oder des Vertrags, deren Entfernen keinen
  Test rot macht: des Lesers (welche Form trifft), aber ebenso der **Ausgabe** (Kappung, Restzahl,
  Zählung vor oder nach der Entdoppelung, Ort zwischen den Nachbar-Hinweisen) und jede Zeile einer
  Beispieltabelle, deren Ergebnis von ihrer Bedingung nicht abhängt. Prüfe: zähle die Bedingungen
  selbst, halte sie gegen den Mutations-Katalog der Closure-Notiz bzw. die Beispieltabelle, und nenne
  je Lücke die Mutation, die grün bliebe. **Kein Gate fängt das** — welche Bedingungen ein Vertrag hat,
  ist ein Urteil; ein Mutations-Werkzeug wäre eine neue Abhängigkeit und sähe nur Bedingungen, die
  schon Code sind, nicht die, die der Vertrag verlangt und der Code vergaß.
  *Im Bestand belegt:* [`BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`](../../docs/plan/planning/observations/BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung/observation.md)
  (4×, `seit slice-249`).
- `Bezug:`/`Schärft:` unvollständig oder unpassend zur Entscheidung
- fehlende wesentliche Konsequenz/Risiko in einer ADR; fehlender oder vager
  Fitness-Function-Anker

**LOW** — nice-to-fix: Wording, Bezug-Feinheiten, fehlender Querverweis,
Provenance-Platzierung außerhalb der Historie-Zone.

**INFO** — Hinweis ohne erwartete Aktion (Verweis auf zuständige Rolle oder
Folge-Slice).

## Was dieser Skill NICHT macht

- Keine Lösungsvorschläge — Reviewer kategorisiert, Implementer entscheidet.
- Keine Verifikation gegen DoD (Verifier, Modul 11), keine Validation
  (Validator).
- Kein Schreibzugriff auf den Review-Gegenstand.

## Output-Schema

Pro Finding: `kategorie` · `quelle` (AC-/ADR-ID, Hard-Rule, Konvention) ·
`pfad` (Datei:Zeile) · `befund` (1–2 Sätze, beobachtbar, **ohne
Lösungsvorschlag**) · `verifizierbar` (ja/nein — gäbe es einen Gate-/Tool-Lauf,
der es bestätigt?) · `klasse` (die Finding-Klasse in einem Halbsatz).

**`klasse` speist den Steering-Loop-Zähler**, und darum gilt für sie die Norm
aus der Ziel-Form des Reports: **die Bezeichnung muss über Läufe hinweg stabil
sein.** Leiten zwei Läufe dieselbe Klasse unterschiedlich ab, zählt das
Register sie getrennt, und keine erreicht je 3×. Alle bestehenden Reports
führen das Feld; im Skill fehlte es bis slice-185.

**Zitier-Form** (Norm, `v6.13.0` · `templates/docs/reviews/review-report.template.md`):
Der Report friert ein; was er zitiert, bewegt sich weiter. Deshalb **Kennung,
nicht Adresse** — `slice-NNN` statt seines Lifecycle-Pfads, `make <target>`
statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als **Tag + Pfad
in Inline-Code** statt als Link: `` `v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt> ``.
Der vendored Baum trägt genau einen Tag; der nächste Sprung löscht den alten,
und ein Link darauf färbt einen Report rot, den niemand mehr anfassen darf.
Das `pfad`-Feld auf den **geprüften Gegenstand** ist davon nicht betroffen — es
hält den Stand des Laufs fest und darf das.

Zusätzlich: pro geprüftem Bereich eine **Negativbefund-Zeile** („geprüft, ohne
Befund"), eine **Kategorie-Summary** und ein **Verdikt**. **HIGH-Findings
werden vor Übernahme adversarisch gegen das Repo-Artefakt verifiziert**
(Modul 11). Kontext-Trennung: wer ein Artefakt verfasst hat, reviewt es nicht
im selben Kontextfenster (Modul 8). Report-Ablage: ein Report pro Lauf unter
[`docs/reviews/`](../../docs/reviews/), Folgeläufe als neue Datei.

## Mess-Regeln (umgezogen aus `AGENTS.md` §5, slice-186)

Fünf Urteilsregeln über **Belege**: hier steht ihre **Herleitung** und der
gemessene Bestand, an dem sie hängen — die **Zusage** selbst steht in
[`harness/rules/mess-regeln.md`](../../harness/rules/mess-regeln.md) (Zeiger aus
[`AGENTS.md`](../../AGENTS.md) §5), weil sie den *Schreibenden* bindet und der
diese Datei nicht liest ([`harness/README.md`](../../harness/README.md) §Guides:
*„nicht Teil der Implementer-Eingabe"*). Zwei Adressaten, zwei Orte: Wer eine
Messung schreibt, braucht den Satz; wer sie prüft, die Fälle darunter. Alle fünf
sagen selbst „kein Sensor" — sie hängen am Review, und `modul-08` §Welche Rolle
braucht welche Artefaktklasse weist die **Urteilsgrundlage** der Skill-Datei zu.

- **Geltungsbereich einer Messung** (`seit slice-179`, Lese-Schritt der
  welle-15-Closure): Wer eine Messung als **Beleg** schreibt — in einem
  Slice-Plan, einer Closure-Notiz, einem Review-Report —, nennt ihren
  **Geltungsbereich** und sagt, ob er den Gegenstand deckt. Nicht *„22 Befunde,
  keine weitere Klasse"*, sondern *„22 Befunde über Markdown-Links; Prosa sieht
  das Instrument nicht"*.
  **Anlass:** [`BEO-PLAN/review-geltungsbereich-zu-eng`](../../docs/plan/planning/observations/BEO-PLAN/review-geltungsbereich-zu-eng/observation.md)
  bei 3× — dreimal war die Begrenzung begründet und trotzdem zu eng, und
  dreimal fand es jemand anderes als der Messende. **Kein Sensor:** ob ein
  Geltungsbereich weit genug ist, ist ein Urteil über eine Absicht
  ([`AGENTS.md`](../../AGENTS.md) §3.7); ein
  zweites Muster, das nach übersehenen Klassen sucht, kann dieselbe Verengung
  haben wie das erste. Was greift, ist die Frage beim **Schreiben** — sie kostet
  einen Halbsatz und hätte alle drei Fälle gefangen.
  **Tiefe** (`seit slice-251`): Zum Geltungsbereich gehört die Ebene, auf der der Gegenstand
  angesehen wurde, und bei einer Aufzählung die Suche, aus der sie stammt. **Anlass:**
  [`BEO-PLAN/vollstaendigkeits-haken-ohne-erschoepften-gegenstand`](../../docs/plan/planning/observations/BEO-PLAN/vollstaendigkeits-haken-ohne-erschoepften-gegenstand/observation.md)
  bei 3×.
  **Zweite Hälfte** (`seit slice-182`): Ein Größen-*Vergleich* mit einer Ziel-Form
  ist noch kein Befund. Eine Vorlage ist kürzer als jedes ausgefüllte Dokument,
  und ihre Platzhalter und Bedienhinweise — die beim Kopieren verschwinden —
  zählen in ihr mit. Befund ist nachgeschriebener **Baseline-Normtext**; das
  entscheidet die Herkunft eines Satzes, nicht seine Länge.
  **Und die eigene Spec ist nicht die Baseline:** Ein Einstiegspunkt, der eine
  `AC-*`-Zusage zusammenfasst und auf sie verlinkt, zeigt nach **oben** in der
  Source Precedence — das ist seine Aufgabe, nicht sein Fehler. Dieselbe Zusage
  steht dann mehrfach im Repo, und das ist richtig so.
  Gemessen an [`harness/README.md`](../../harness/README.md): Der Abschnitt mit dem
  größten Faktor (**22 ×** gegen die Ziel-Form, wo zwei Platzhalter-Punkte
  stehen) blieb unverändert — er ist die ausgefüllte Ziel-Form und fasst zwei
  `AC-QA-*` zusammen; gekürzt wurden zwei Abschnitte mit kleinerem Faktor, in
  denen das **Regelwerk** nachgeschrieben war — einer davon zweimal in derselben
  Datei.
  **Dritte Hälfte** (`seit slice-183`, an [`AGENTS.md`](../../AGENTS.md) §5
  gemessen): *„Steht die
  Regel im Regelwerk?"* ist ebenfalls die falsche Frage. In einem Repo, das eine
  Baseline **adoptiert** hat, lautet die Antwort fast immer ja — sechs von sechs
  Substanz-Stichproben fanden eine Fundstelle. Trägt nur: *„schreibt dieser
  Absatz ihre **Begründung** nach?"* Eine Regel zu **nennen** und die repo-eigene
  Ausprägung danebenzustellen ist die Aufgabe eines Briefings; erst die
  nachgeschriebene Herleitung ist der Befund. Gemessen traf das auf **drei von
  18** Blöcken in [`AGENTS.md`](../../AGENTS.md) §5 zu — bei einem
  Größen-Faktor von **23,2 ×** gegen die
  Ziel-Form.
- **Wer eine Menge zählt, zählt sie zweimal verschieden** (`seit slice-193`,
  Register-Eintrag bei 3×): Eine Zählung, die einen **Befund** oder einen
  **Umfang** trägt, wird mit einem zweiten, **anders gebauten** Zähler
  wiederholt. Weichen beide ab, ist der Unterschied der Befund.
  **Drei Ausprägungen, alle belegt:** Die Sammelaussage deckt ihre Menge nicht
  (slice-185: *„alle sechs sind Bedienhinweise"* — einer trug eine Norm) · die
  Zahl stammt aus der falschen Quelle (slice-186: *„alle fünf Abschnitte"* — die
  Ziel-Form führt sechs) · **der Zähler liest je Zeile nur den ersten Treffer**
  (slice-193: eine Tabellenzelle mit vier Targets zählte als eines; zwei Targets
  wären ohne Index-Zeile geblieben und hätten den Lauf rot gemacht).
  **Die Prüf-Frage ist nicht „hast du gezählt?", sondern „was zählt dein Zähler
  als eins?"** — die dritte Ausprägung ist die teuerste, weil ihre Zahl
  plausibel aussieht.
  **Kein Sensor:** Ob eine Zählung ihre Menge trifft, ist ein Urteil über ihre
  Konstruktion ([`AGENTS.md`](../../AGENTS.md) §3.7). Was greift, ist der zweite
  Zähler — er kostet einen Aufruf und hätte alle drei Fälle gefangen.
  Auslöser: [`BEO-PLAN/kandidaten-klassifikation-groeber-als-der-kandidat`](../../docs/plan/planning/observations/BEO-PLAN/kandidaten-klassifikation-groeber-als-der-kandidat/observation.md)
  (slice-185, slice-186, slice-193 — 3×).
- **Eine Mutations-Probe belegt erst, wenn sie rot war** (`seit slice-181`,
  Register-Eintrag bei 3×): Wer einen Prüfer mit einer Probe belegt, zeigt
  **beide** Richtungen — und die **rote** ist die, die zählt. Grün beweist
  nichts: Ein Prüfer, der seinen Gegenstand gar nicht erreicht, ist grün, und
  eine Probe, die ihn verfehlt, ebenso.
  **Zwei Ausprägungen, beide belegt:** Die Probe **liefert den Gegenstand mit**
  — sie baut ihren Fall so, dass eine bereits gedeckte Eigenschaft ihn in die
  Prüfmenge bringt, und die neue wird nie erreicht (slice-180: eine Datei mit
  *allen drei* Verweis-Formen). Oder sie **trifft daneben** — die Mutation
  landet außerhalb des Gegenstands (slice-181: Fülltext hinter dem schließenden
  `|` einer Tabellenzelle; slice-169: das Muster mutiert statt der
  Kandidatenmenge).
  **Die Prüf-Frage ist nicht „hast du eine Probe?", sondern „war sie rot, und
  woran?"** — die Meldung nennen, nicht nur den Exit-Code.
  **Kein Sensor:** Ob eine Probe ihren Gegenstand trifft, ist ein Urteil über
  ihren Aufbau ([`AGENTS.md`](../../AGENTS.md) §3.7). Was greift, ist die Frage
  beim Schreiben — sie kostet
  einen Handgriff und hätte alle drei Fälle gefangen.
  Auslöser: [`BEO-GATE/probe-liefert-den-gegenstand-mit`](../../docs/plan/planning/observations/BEO-GATE/probe-liefert-den-gegenstand-mit/observation.md)
  (slice-169, slice-180, slice-181 — 3×).
- **Ein Testkommentar sagt nicht mehr zu, als seine Assertion prüft**
  (`seit slice-215`, Register-Eintrag bei 4×): Für jede Eigenschaft, die ein
  Testkommentar nennt, steht eine Assertion, die sie prüft; eine Mutation, die
  genau diese Eigenschaft bricht, macht den Test rot.
  **Drei Ausprägungen, alle belegt:** Die **Fixture enthält den Fall nicht**
  (slice-210: der Kommentar sagte zu, ein verbotenes Muster in der
  Zeichenkette einer erlaubten Anweisung sei kein eigener Befund — die
  Fixture trug das Muster nur in einer unerlaubten) · die **Assertion ist
  schwächer als die Zusage** (slice-211: Präfix statt Zeilennummer;
  slice-213: `Contains` statt Anzahl; slice-214: Fehler statt Exit-Code) ·
  der **Allquantor reicht weiter als die aufgezählten Fälle** (slice-213:
  „alle fail-closed-Fälle der Spezifikation" — ein Fall fehlte; slice-214:
  dieselbe Zusage und „jede Form, die die Quelle verbietet" — drei Fälle
  fehlten; die Mutationen überlebten jeweils die ganze Suite).
  **Die Prüf-Frage ist nicht „was sagt der Kommentar?", sondern „welche
  Mutation bricht genau diese Eigenschaft — und ist der Test dann rot?"** Sie
  ist die Mess-Regel über Mutations-Proben, auf den Kommentar statt auf den
  Prüfer angewandt.
  **Kein Sensor:** Ob ein Kommentar mehr behauptet als seine Assertion prüft,
  ist ein Urteil über Text ([`AGENTS.md`](../../AGENTS.md) §3.7). Alle vier
  Belege liegen vor dieser Regel; die Prosa-Form gilt darum nicht als
  ausgeschöpft.
  Auslöser: [`BEO-GATE/testbeschreibung-weiter-als-assertion`](../../docs/plan/planning/observations/BEO-GATE/testbeschreibung-weiter-als-assertion/observation.md)
  (slice-210, slice-211, slice-213, slice-214 — 4×).
- **Eine Zusage nennt den Lauf, der sie hält** (`seit slice-219`, Register-Eintrag
  bei 6×): Wer zusagt, dass etwas geprüft, verglichen oder durchgesetzt wird oder
  dass eine Eigenschaft gilt, nennt den Lauf und seine Grenze am selben Satz — als
  Text oder als Zeiger auf die Stelle, die sie trägt; gibt es keinen Lauf, sagt der
  Satz das (*geplant mit …*, *vom Review getragen*), oder er entfällt; in den
  Spec-Straten nennt den Lauf der umsetzende Slice, und keine Eigenschaft kommt in den
  Vertrag, für die keiner geplant ist (der Fall slice-216). Die Regel ist weiter als der Titel des
  Register-Eintrags: zwei der sechs Belege (slice-216, slice-218) sagen keine Prüfung
  zu, sondern eine Eigenschaft. Sie ist Regel 1 *(Geltungsbereich einer Messung)*,
  von der einmaligen Messung auf die stehende Zusage übertragen, und verlangt dazu
  den Lauf.
  **Drei Ausprägungen, alle belegt:** Der Satz **nennt einen weiteren Gegenstand**
  als den, den der Prüfer sieht (slice-186: die Roadmap benenne den Slice —
  geprüft wird nur die Äquivalenz *Slice vorhanden ⟺ Ruhe-Marker fehlt*, nicht der
  Name; slice-217: „keine weitere Plattform" — ein Array-Feld ließ eine dritte durch;
  slice-220: die Ausgabe des Image-Tests müsse der auf `linux/amd64` gleichen —
  verglichen wird ein Scan) · die **Grenze steht woanders, ohne Zeiger am Satz**
  (slice-186: nur im Konfigurations-Kommentar; slice-187: *„analog zur
  ADR-Immutabilität"*, die `paths`-Liste nennt die Datei nicht) · **den Lauf gibt
  es nicht** oder nicht so (slice-216: gleiche Ausgabe beider Plattformen ohne
  Träger, Reproduzierbarkeit durch Gegenmessung widerlegt; slice-217: der Gate-Index
  nannte eine Pipeline-Verwendung vor der Pipeline; slice-218: „jeder Schritt läuft
  über `make` oder die Docker-CLI"). Ein Zeiger wie „Grenzen: siehe Datei" im
  Gate-Index (`AGENTS.md` §4) erfüllt die Regel.
  **Die Prüf-Frage ist nicht „stimmt der Satz?", sondern „welcher Lauf hält ihn —
  und was sieht dieser Lauf nicht?"** Findet sich kein Lauf, ist der Satz eine
  Absicht und sagt es, oder er entfällt.
  **Kein Sensor:** Ob ein Prosa-Satz den Geltungsbereich seines Prüfers trifft, ist
  ein Urteil über zwei Formulierungen ([`AGENTS.md`](../../AGENTS.md) §3.7); ein
  Sensor darauf wäre selbst ein Exemplar der Klasse. Fünf der sechs Fälle fand der
  unabhängige Review, nicht der Schreibende — die Regel verlegt die Frage vor den
  Review.
  Auslöser: [`BEO-GATE/zusage-weiter-als-ihre-durchsetzung`](../../docs/plan/planning/observations/BEO-GATE/zusage-weiter-als-ihre-durchsetzung/observation.md)
  (slice-186, slice-187, slice-216, slice-217, slice-218, slice-220 — 6×).

## Pflege (Steering-Loop)

Bei dreimaligem gleichem Finding: Klassifikation schärfen → Folge-ADR oder
[`AGENTS.md`](../../AGENTS.md)-Eintrag → Fitness Function (Modul 13).
