# Review-Report: slice-235 (Vertrag, vor dem Code) — 2026-12-02

**Review-Art:** unabhängiger Lauf, Vertrag + ADR-Entwurf (Modul 10 §Drei Review-Arten) — geprüft gegen den
Slice-Plan `slice-235`, `AC-FA-CONF-001` (Lastenheft 0.39.0), `SPEC-CONF-001`/`SPEC-RULE-001`
(Spezifikation 0.51.0), `ADR-0054` (Proposed), die Hard Rules `AGENTS.md` §3.1–§3.7 und die vorab benannten
Klassen `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest`,
`BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`, `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code`,
`BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` und `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`.
Nicht geprüft: DoD-Haken, Closure-Notiz (Sache des Verifiers). Es gibt noch keinen Code; die Spalte „mit
Schalter“ der Beispieltabelle ist eine **Vorhersage** und wird hier als solche gelesen.

**Gegenstand:** Commit `c5c91574` („docs(spec): slice-235 target_by_file - AC-FA-CONF-001, ADR-0054
(Proposed)“), GitHub-Issue #24; Slice-Plan `slice-235`, Welle `welle-20`.

**Skill:** `.harness/skills/reviewer.md` @ Stand `e0aed944` · **Modell:** claude-sonnet-5-5 ·
**Datum:** 2026-12-02

**Eingangs-Kontext:**

- `git show c5c91574` (ADR-0054, Lastenheft, Spezifikation, Benutzerhandbuch, CHANGELOG, Slice-Plan)
- Slice-Plan `slice-235` (`in-progress/`), Welle-Plan `welle-20` (vom Commit **nicht** berührt), ADR-0013,
  ADR-0022, ADR-0023, ADR-0026, ADR-0028, ADR-0046, ADR-0052
- Issue #24 (gelesen, nicht beschrieben)
- Code: `internal/hexagon/core/rules.go` (`importTarget`, `targetLayer`, `layerOfCand`,
  `shadowedByWildcardGlob`, `filterReal`, `fileIndex`/`newFileIndex`/`strength`, `LayerOf`,
  `matchSpecificity`, `litPrefixLen`, `literalHead`, `LayerResolutions`, `anyCandHitsGlob`,
  `HeuristicLimits`, `lateral`, `lateralSlice`, `portLocality`, `portScope`, `adapterSeg`),
  `internal/hexagon/core/{cycles,lists,implements,build}.go`,
  `internal/adapter/driven/extract/extract.go` (`FileImports.Layer`, `declarations`),
  `internal/adapter/driven/config/config.go` (`yamlResolution`, `resolutionEntry`, `validateMode`,
  `decodeStrict`) und deren Tests zu `strict`
- `a-check:dev` (Image, Code-Stand vor dem Commit; der Commit ändert keinen Code) gegen Probe-Bäume unter
  `scratchpad/rv235/` (`t1` … `t7`) und die Probe-Bäume des Implementers unter `scratchpad/p235/`

**Geltungsbereich der Messungen:** synthetische Kotlin-Bäume (fixed-root, 2–3 Roots) für die
Beispieltabelle; für die Konsumenten-Gegenprobe die **17** `.a-check.yml` in den Nachbar-Repos
(Tiefe ≤ 5; davon **12** unter der Ebene der Nachbar-Repos), gelesen, nicht verändert. Gefahren (auf **Kopien** ohne
`.git`/`build`, Originale unberührt): open-iam, d-migrate, KI/belief-agent — alle drei die einzigen Kotlin-
fixed-root-Konsumenten; grid-gym (Python, fixed-root) wurde nur gelesen. Die Wirkung des Schalters selbst
ist **nicht** messbar (kein Code) und steht nur als Ableitung aus `LayerOf`/`strength`.

---

## Findings

### F-1 — „Trägt“ ist für Kotlin dreifach lesbar: ADR-0054, SPEC-RULE-001 und SPEC-CONF-001 sagen nicht dasselbe wie `strength`

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Entscheidung 2; `SPEC-RULE-001` Absatz *Zielschicht aus der gefundenen Datei*;
  `SPEC-CONF-001` Mehr-Wurzel-Auflösung; `ADR-0023` Entscheidung 2; Klasse
  `BEO-SPEC/anforderung-legt-ausgabe-ohne-ausgabecode-fest` (Prüfpunkt 1 des Auftrags)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:44-49`;
  `spec/spezifikation.md:632` (Absatz) gegen `:113` (SPEC-CONF-001);
  `internal/hexagon/core/rules.go:997-1022` (`strength`)
- `befund`: ADR und Spezifikation sagen, „trägt“ sei **dieselbe Evidenz** wie in der datei-mengen-bewussten
  Auflösung, und nennen: Top-Level-Deklaration (Kotlin), *sonst* eine Datei dieses Namens ohne Endung.
  `strength` liefert Stufe 3 (deklariert) und Stufe 2 (Datei ohne Endung, **auch** eine gleichnamige
  Kotlin-Datei, die das Symbol nicht deklariert). `SPEC-CONF-001` und `ADR-0023` führen dieselbe Kotlin-Datei
  dagegen **nur** als Paketverzeichnis-Evidenz („zählt nur hier“, Ausgang: extern). Gemessen (`t3`, drei
  Roots, `a/src/x/Foo.kt` und `b/src/x/Foo.kt` ohne `Foo`-Deklaration, Import aus dritter Schicht): Exit 2
  „mehrdeutige Mehr-Wurzel-Auflösung“ — der Code behandelt sie als Datei-Evidenz, nicht als „extern“. Drei
  Lesarten für „trägt“ bei einer gleichnamigen, nicht deklarierenden Kotlin-Datei: (a) trägt (ADR-0054
  Wortlaut, `strength` Stufe 2), (b) trägt nicht (der Verweis auf `SPEC-CONF-001`), (c) die Rangfolge
  `deklariert > Datei > Verzeichnis`, wie sie der Code hat. Die Beispieltabelle hat keine Zeile, die (a)
  von (b) trennt (siehe F-3). Die ADR-Formulierung ist mit `strength` vereinbar, aber nicht mit dem
  Dokument, auf das sie als Definition verweist.
- `verifizierbar`: ja — `t3` (Exit 2 statt extern) und Lesen von `strength`/`SPEC-CONF-001`.
- `klasse`: Evidenz-Begriff des Vertrags weicht vom erzeugenden Code und vom zitierten Vertrag ab

### F-2 — „Mehrdeutigkeit unverändert“ gilt für die Regel, nicht für ihre Eingaben: neue und verschwindende Exit-2-Fälle, und mehrere Träger je Kandidat sind ungeregelt

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Entscheidung 4, Konsequenzen („Zwei Fälle ändern sich zusätzlich“); `AC-FA-CONF-001`
  Boundary; Prüfpunkt 2 des Auftrags (`expect`/`actual`, mehrere Deklarationen, gleichnamige Dateien)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:52-54,93-99`;
  `internal/hexagon/core/rules.go:1100-1122` (`targetLayer`, Fall `l != best`),
  `:947-977` (`fileIndex` führt `dirs`, `stripped`, `decls` — keine Zuordnung Kandidat → Datei)
- `befund`: **(a) Neuer Exit 2.** `targetLayer` bricht ab, sobald zwei Kandidaten auf der stärksten Stufe in
  *verschiedene* Schichten fallen; ein Kandidat mit `l == ""` (Rückzug oder keine Schicht) trägt nichts bei.
  Mit dem Schalter kommt die Schicht je Kandidat aus der Datei, der Rückzug entfällt — ein Kandidat, der
  bisher still herausfiel, zählt dann mit. Probe `t2` (`expect class Secret` unter `common/`, `actual class
  Secret` unter `jvm/…/internal/`, Schichten `ain: jvm/**/internal/**` vor `com: common/**`/`jvm: jvm/**`):
  **ohne Schalter gemessen 0 Befunde, Exit 0** (der `jvm`-Kandidat wird zurückgezogen, `com` bleibt); nach
  dem Vertrag (Datei `jvm/…/Secret.kt` → `ain` bei Gleichstand 3:3 und früherer Deklaration, Datei
  `common/…` → `com`) **Exit 2** — Vorhersage, aus `LayerOf` abgeleitet. Umgekehrt verschwindet ein Exit 2,
  wo zwei Kandidaten bisher verschiedene Präfix-Schichten, als Dateien aber dieselbe Schicht tragen. Die
  Konsequenzen nennen zwei Änderungen („keine Schicht ⇒ extern“, „Reihenfolge“); eine dritte (Abbruch des
  Scans) steht nirgends, die Tabelle hat keine Zeile dafür (Zeile 8 ist der triviale Fall).
  **(b) Mehrere Träger eines Kandidaten.** Der Vertrag kennt „die Datei“. Es gibt aber Kandidaten mit
  mehreren Trägern: dieselbe Top-Level-Funktion als Überladung in zwei Dateien desselben Verzeichnisses
  (`decls` ist je Verzeichnis, nicht je Datei), `Foo.kt` neben `Foo.java` (`stripped` führt beide unter
  `…/Foo`), ein Schicht-Glob, der auf den Dateinamen zielt (`app/**/*Api.kt`). Liegen die Träger in
  verschiedenen Schichten, sagt der Vertrag weder Exit 2 noch „früheste“ noch „stärkste“ — und `fileIndex`
  hält die Zuordnung Kandidat → Datei heute nicht. `slice-235` §3 beschreibt die Änderung als „`fileIndex`
  trägt die Schicht je Datei“; gebraucht wird eine Träger-*Menge* je Kandidat.
- `verifizierbar`: ja — (a) `t2` ohne Schalter; mit Schalter erst nach dem Code. (b) Lesen von
  `newFileIndex`.
- `klasse`: Zusage „unverändert“ gilt für die Auswahlregel, nicht für ihre Eingaben; Träger-Menge je
  Kandidat ungeregelt

### F-3 — Beispieltabelle: Bedingungen ohne Mutation und keine Sprach-Gegenprobe außerhalb von Kotlin

- `kategorie`: MEDIUM
- `quelle`: Reviewer-Skill MEDIUM *Bedingung ohne Mutation* und HIGH-Klasse *Spec-Slice ohne Gegenprobe*
  (Sprach-Hälfte); `BEO-ADAPT/testtabelle-ohne-mutation-je-bedingung`;
  `BEO-SPEC/lexik-vertrag-ohne-sprach-gegenprobe`; `.claude/commands/slice.md` („schon für die Beispieltabelle
  der ADR: jede Zeile … so gewählt, dass eine falsche Lesart ihrer Bedingung ihr Ergebnis ändert“)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:62-81` (Tabelle) gegen die Sätze
  `:40-61`
- `befund`: Aus den Sätzen der Entscheidung abgeleitet, je Lücke die Mutation, die über **alle 14 Zeilen**
  grün bliebe:
  1. *„Ohne tragende Datei unverändert samt Rückzug“*: Mutation „Kandidat ohne tragende Datei ⇒ immer
     extern“. Die Zeilen 3, 4, 7 haben als alten Wert **extern** (Rückzug) — sie trennen „unverändert“ nicht
     von „immer extern“. Gemessen (`t5`): ein Phantom in einem vorhandenen, nicht zurückgezogenen Verzeichnis
     (`dev.example.app.api.Ghost`) löst **ohne Schalter auf `app`** auf und meldet `wrong-direction`; eine
     solche Zeile fehlt.
  2. *„… sonst eine Datei dieses Namens ohne Endung“*: Mutation „nur Top-Level-Deklarationen tragen“. Jede
     Datei der Tabelle deklariert den Namen, den sie trägt (Stufe 3). Der Zweig der **nicht deklarations-
     bewussten Backends** (Java, TypeScript, Python — dort ist Stufe 2 die einzige) und die gleichnamige,
     nicht deklarierende Kotlin-Datei (F-1) haben keine Zeile. Die Tabelle ist Kotlin-only, der Vertrag
     gilt je `resolution.<sprache>`; im einzigen Konsumenten ist `resolution.java` neben `resolution.kotlin`
     deklariert (open-iam, `mode: fixed-root`).
  3. *„Bei zwei Kandidaten derselben Schicht gewinnt der früheste“* (Zeile 9): Mutation „der späteste“ —
     das Ergebnis ist dieselbe Schicht und dieselbe Meldung (die Meldung nennt das Symbol, nicht den
     Kandidaten); der Satz ist nur über `cand`-abhängige Regeln (F-9) beobachtbar, die keine Zeile hat.
  4. *„Ein Einstieg“ (Entscheidung 5)*: sechs Verbraucher genannt, die Tabelle hat Zeilen nur für
     `wrong-direction`. Mutation „`CycleFindings` oder `layerListFindings` nimmt die alte Zielauflösung“ —
     keine Zeile für `cycle`, `import-unlisted`, `lateral-*`, `port-*`, die Auflösungs-Diagnose.
  5. *„`true` nur bei `mode: fixed-root`“* (Zeile 14): Mutation „`mode` fehlt (≡ `path`) wird geduldet“ —
     nur `path` und `relative` stehen als Fälle. Ebenso keine Zeile mit 0 oder 1 `roots`, obwohl
     `SPEC-CONF-001` „`roots` sind dafür nicht nötig“ sagt und `filterReal` dort gar nicht filtert
     (`len(res.Roots) < 2`).
  6. Zeile 13 („wie bisher“) und Zeile 4 („wie ohne Datei“) tragen keinen Wert in der Spalte „ohne
     Schalter“; eine Zeile ohne Wert belegt nichts. (Gemessen, `t7`: Zeile 13 ohne Schalter **extern**.)
- `verifizierbar`: ja — Mutation je Punkt gegen die künftige Testtabelle; Punkt 1 ist heute schon durch
  `t5` belegt.
- `klasse`: Bedingung des Vertrags ohne Zeile, die ihre Mutation rot macht

### F-4 — Der Konsequenz-Satz zur Deklarationsreihenfolge ist falsch; „früheste“ ist nicht die Regel des Codes

- `kategorie`: MEDIUM
- `quelle`: `ADR-0054` Konsequenzen; `ADR-0013` Entscheidung (längster literaler Kopf, bei Gleichstand die
  zuerst deklarierte); `harness/rules/mess-regeln.md` *Zusage nennt den Lauf*; Prüfpunkt 1 („frühester
  Kandidat bei gleicher Schicht“)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:97-99` („bei mehreren passenden
  Schichten entscheidet die Deklarationsreihenfolge der **Quelle**, nicht der längste Präfix im Kandidaten“);
  `docs/user/benutzerhandbuch.md:1209-1213` („bei mehreren passenden Schichten entscheidet die
  Deklarationsreihenfolge“); `spec/spezifikation.md:632` („mehrere Kandidaten derselben Schicht: der früheste“);
  `internal/hexagon/core/rules.go:878-902,1117`
- `befund`: `LayerOf` wählt zuerst den **längsten literalen Kopf** (`matchSpecificity` → `litPrefixLen`);
  die Reihenfolge entscheidet nur bei Gleichstand (`n > bestLen`, strikt). Die ADR widerspricht damit ihrer
  eigenen Zeile 11 („der längere literale Kopf gewinnt, wie für die Quelle“) und dem Handbuch-Satz davor.
  Wo die Reihenfolge tatsächlich anders entscheidet als der Präfix im Kandidaten, ist enger: nur bei
  gleich langem literalem Kopf eines Wildcard-Globs und eines literalen Globs (`app/**/internal/**` gegen
  `app/**`, beide Kopf 3); das alte Verfahren kannte den Wildcard-Glob nicht. Bei open-iam gemessen
  irrelevant (kein Gleichstand). Zu „früheste“: `targetLayer` ersetzt bei derselben Schicht den Kandidaten,
  sobald ein **späterer** einen längeren Präfix hat (`case n > bestLen`); „früheste“ gilt nur bei gleicher
  Länge. Welche Länge die Datei-Variante für `n` liefert, sagt der Vertrag nicht.
- `verifizierbar`: ja — Lesen von `LayerOf`/`targetLayer`; ADR-Zeile 11 gegen Konsequenzen.
- `klasse`: Konsequenz-Satz sagt die Entscheidungsregel falsch; Auswahlregel des Vertrags weicht vom Code ab

### F-5 — `welle-20` ist nicht nachgezogen: „Folge-ADR mit `Supersedes`“ und „speist … `implements`“

- `kategorie`: MEDIUM
- `quelle`: Klasse `BEO-PLAN/zielsatz-nach-plan-aenderung-nicht-nachgezogen` (3×, verkörpert);
  `AGENTS.md` §6 Schritt 4 (Plan-Änderung vor den Code); Prüfpunkt 5 (Konsistenz Slice-Plan ↔ Welle)
- `pfad`: `docs/plan/planning/welle-20-gradle-konsument-nice-to-have.md:36-38` (Leitplanke: „… bekommt eine
  Folge-ADR mit `Supersedes`“) und `:98-101` (§3: „… speist `cycle`, `import-unlisted` und `implements`“)
- `befund`: Die Plan-Änderung des Slice (kein `Supersedes`, Verfahren „Schicht der Datei“) steht in `slice-235`
  §1, aber der Zielsatz der Welle sagt weiter das Gegenteil. Zweitens: `implements` liest die Zielschicht
  **nicht** aus `importTarget`/`targetLayer` — `typeIndex` bildet voll qualifizierte Namen auf `f.Layer` der
  **deklarierenden Datei** ab (`implements.go:85-99`), ist also schon datei-basiert und vom Schalter
  unberührt. Die Begründung des Welle-Triggers („beide berühren Dinge, die einander lesen“) trägt für
  `implements` nicht; für `cycle` und `import-unlisted` trägt sie (`cycles.go:56`, `lists.go:109`).
- `verifizierbar`: ja — `grep -n "importTarget\|targetLayer" internal/hexagon/core/implements.go` (kein
  Treffer) und der Wortlaut der Welle.
- `klasse`: Zielsatz nach Plan-Änderung nicht nachgezogen (4. Beleg); falsche Behauptung über den Verbraucher

### F-6 — Konsumenten-Gegenprobe: der Beleg ist dünner als zugesagt, und „ohne Wirkung“ ist ohne den Schlüssel tautologisch

- `kategorie`: MEDIUM
- `quelle`: `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt` (2×; ein dritter Beleg = Lücke);
  `ADR-0054` Kontext und Konsequenzen; `slice-235` §6; Prüfpunkt 4 des Auftrags
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:27-30,106-112`;
  `docs/plan/planning/in-progress/slice-235-ziel-glob-doppelstern-mitte.md` §6;
  `docs/plan/planning/welle-20-gradle-konsument-nice-to-have.md` §3
- `befund`: Verifiziert: **nur open-iam** trägt `**` in der Mitte eines Schicht-Globs, und zwar **zehn**
  (`*-driving`-Schichten, `…/**/adapter/driving/**`); die Grenze und das `constructs`-Muster
  `\.adapter\.driv(ing|en)\.` stehen so in seiner `.a-check.yml`. Daran gemessen:
  - **Wirkung dort: keine zu erwarten.** `a-check:dev` auf einer Kopie: `gesamt: 0 Befund(e)`, kein
    Hinweis „Dateien in keiner Schicht“. Importe in `….adapter.driving.`/`….adapter.driven.`-Pakete stehen
    nur in `referenzanwendung/` (`composition_root`, als Quelle von den Schicht-Regeln ausgenommen) sowie
    in `tools/` und `docs/` (`exclude`); 59 Kotlin-, **0** Java-Dateien im Scan. Mit dem Schalter würden
    also dieselben 0 Befunde stehen; die Wirkung ist nur an eingefügten Verstößen auf einer Kopie zu
    zeigen. Die Deklarationsreihenfolge entscheidet dort nirgends (die zehn Wildcard-Köpfe sind länger als
    ihr umschließender Glob); Importe in diese Pakete würden durch den Datei-Weg erstmals **beurteilt**
    (`kern`/`iam-app` → `blf-*-driving` ist in keiner Kante deklariert ⇒ `wrong-direction`, Adapter →
    Adapter anderer Schicht ⇒ `lateral-adapter`), wenn ein Import sie träfe.
  - **Reichweite des Schalters.** Von 17 `.a-check.yml` in den Nachbar-Repos nutzen **4** `mode: fixed-root`
    (open-iam, d-migrate, KI/belief-agent, grid/grid-gym); in den 13 übrigen ist der Schalter nicht
    einschaltbar (Exit 2). d-migrate (literale Globs, 0 Befunde, kein Hinweis) und belief-agent (literal,
    0 Befunde, kein Hinweis) sind für den Schalter inert, auch bei „Datei in keiner Schicht“ (kein solcher
    Fall im Scan).
  - **Zusage ohne Lauf:** „die Gegenprobe rückwärts zeigt an den zwölf übrigen Konfigurationen, dass der
    Schalter ohne Wirkung bleibt“ — ohne den Schlüssel in der Konfiguration ist das eine Tautologie
    (der Code liest ihn nicht); mit zeitweise eingeschaltetem Schlüssel ist es höchstens an den drei
    anderen fixed-root-Konfigurationen möglich. Welcher der beiden Läufe gemeint ist und wo er endet,
    steht weder in der ADR noch im Welle-Trigger.
  - Der zweite lokale Konsument mit Mittel-Wildcard, `ci-runners` (`src/adapters/driven/*/**`, Go,
    `path`-Modus), ist durch das Design **außerhalb der Reichweite** (nur `fixed-root`); der
    Re-Evaluierungs-Trigger der ADR („ein zweiter Konsument mit `**` in der Mitte“) kennt diesen Fall nicht.
- `verifizierbar`: ja — `grep` über `.a-check.yml` je Nachbar-Repo (eine Ebene unter dem Entwicklungsverzeichnis) und die genannten Läufe auf Kopien.
- `klasse`: Vertrag an einem Konsumenten belegt, dessen Bestand die Wirkung nicht zeigt; Zusage nennt den
  Lauf und seine Grenze nicht

### F-7 — Lastenheft: die Schlüssel-Aufzählung von `resolution` nennt `target_by_file` nicht

- `kategorie`: LOW
- `quelle`: `.claude/commands/slice.md` Schritt 7 (jede Erwähnung eines Konfigurations-Schlüssels suchen
  und gegen das neue Verhalten lesen); Prüfpunkt 5
- `pfad`: `spec/lastenheft.md:1008-1010` („Map Sprache → `{mode, roots, package_base, strict}`“) gegen
  `spec/spezifikation.md:113` (`{mode, roots, package_base, strict, target_by_file}`)
- `befund`: Die Spezifikation führt den Schlüssel in der Aufzählung, das Lastenheft nicht — im selben
  Absatz, der ihn eine Zeile später beschreibt (Z. 1019). `grep -rn "package_base, strict"` findet beide.
- `verifizierbar`: ja — `grep`.
- `klasse`: Aufzählung neben der Quelle nicht nachgezogen

### F-8 — Eingabe-Vertrag: Alias, Schreibweise des Wahrheitswerts und fehlender `mode` stehen nirgends

- `kategorie`: LOW
- `quelle`: `BEO-SPEC/eingabe-vertrag-ohne-auslegenden-code` (2×, `seit slice-242`, Decoder `seit
  slice-243`); `.claude/commands/slice.md` („Null-Eintrag, Alias, erzwungener Tag … je einen Testfall“)
- `pfad`: `spec/lastenheft.md:1073` (Negative); `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:40-43`;
  `internal/adapter/driven/config/config.go:637-657` (`decodeStrict`), `config_test.go:804-855`
- `befund`: Als Vorbild liest der Vertrag „wie bei `strict`“. `decodeStrict` entscheidet aber mehr, als
  die Texte nennen: ein **Alias** auf einen Wahrheitswert (`Kind != ScalarNode`) ist Exit 2, `True`/`TRUE`
  gelten (`EqualFold`), und für `strict` ist `true` ohne `roots` ein Fehler — für `target_by_file` ist es
  ausdrücklich keiner. AC (Lastenheft) nennt „leer, `null`, `"true"`, `yes`“; ADR zusätzlich „erzwungener
  Tag“; weder Alias noch Liste (`[true]`) noch die Schreibweise. `true` bei **fehlendem** `mode` (≡ `path`,
  ohne `roots`/`package_base`) fällt unter „anderer `mode` als `fixed-root`“ nur, wenn man den Default als
  Mode liest; `false` bei jedem `mode` ist erlaubt („≡ fehlend“), aber ohne Fall. Die Strict-Tests decken
  Alias nicht; der Plan nennt für den neuen Schlüssel keine Testfall-Liste.
- `verifizierbar`: ja — Lesen von `decodeStrict` und den Strict-Tests; nach dem Code je ein Fall.
- `klasse`: Decoder-Entscheidung ohne Eintrag im Eingabe-Vertrag

### F-9 — „Ein Einstieg“ gilt für die Schicht, nicht für den Kandidatenpfad, und die Diagnose hat zwei Zugänge

- `kategorie`: LOW
- `quelle`: `ADR-0054` Entscheidung 5; `SPEC-RULE-001` neuer Absatz („Jede Regel liest dieselbe Zielschicht“);
  Prüfpunkt 1 („`importTarget`, `LayerResolutions`, lateral-slice/port-locality, `cycle`, `import-unlisted`,
  `implements`“)
- `pfad`: `internal/hexagon/core/rules.go:171-191,296-317,827-851,1465-1492` (`lateral`, `lateralSlice`,
  `portLocality`, `adapterSeg`), `:603-629` (`LayerResolutions`), `:661-708` (`HeuristicLimits`,
  `anyCandHitsGlob`)
- `befund`: Einzeln gelesen: `importTarget` (→ `ruleFor`, `CycleFindings`, `layerListFindings`) und
  `LayerResolutions` rufen `targetLayer` — der Schalter wirkt dort einheitlich; `imp.Pre` (Build-Kanten)
  kehrt vor `targetLayer` zurück und `EvaluateBuild` bekommt einen eigenen Index — „nicht betroffen“ stimmt;
  `implements` ist schon datei-basiert (F-5). **Nicht** einheitlich: `lateral-adapter` (`adapterSeg`,
  `adapter_sink`), `lateral-slice` (`sliceOf`) und `port-locality` (`portScope`) lesen neben `tl` den
  **Kandidatenpfad** `cand` und bestimmen daran Sub-Einheit, Slice und Port-Scope über wörtliche Präfixe
  (`segIndex`) — eine zweite Zuordnung innerhalb der Regel, die für Mittel-Wildcard-Globs weiter nichts
  trifft. Welcher Kandidatenpfad im Datei-Weg als `cand` zurückkommt, steht nicht im Vertrag. Zweitens ruft
  `HeuristicLimits` über `anyCandHitsGlob` direkt `layerOfCand` auf (baumfrei, ADR-0035) und ist kein
  Verbraucher von `targetLayer`; die Aussage „die Auflösungs-Diagnose“ trifft nur `LayerResolutions`.
- `verifizierbar`: ja — Lesen der genannten Funktionen.
- `klasse`: „ein Einstieg“ gilt für die Schicht, nicht für die pfad-abhängigen Hälften der Regeln

### F-10 — Messbeleg: eine Probe der Tabelle misst ein Phantom; „13 lokale Konfigurationen“ ist nicht reproduzierbar

- `kategorie`: LOW
- `quelle`: Mess-Regeln *Geltungsbereich einer Messung* und *Wer eine Menge zählt, zählt sie zweimal
  verschieden*; Prüfpunkt 2 („prüfe sie nach“)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:27,77`;
  `scratchpad/p235/onlystar` (Probe des Implementers)
- `befund`: Nachgeprüft: Zeilen 1, 2, 3, 5 (`modprefix`), 7, 11 (`startglob`), 12 (`infix`) und 13 stimmen in
  der Spalte „ohne Schalter“. **Zeile 10** (`**/internal/**` als einziger Treffer) steht als „extern
  (gemessen)“, die Probe `onlystar` hat aber `roots: [x, app]` und den Import
  `dev.example.x.y.internal.Secret` — der Kandidat ist `x/x/y/internal/Secret`, **keine** reale Datei; der
  Lauf misst ein Phantom (`0 von 1 lösen auf`). Neu gebaut (`t6`: Root `x/y`, Import
  `dev.example.internal.Secret`, Datei `x/y/internal/Secret.kt`): ohne Schalter ebenfalls extern — der Wert
  stimmt, der Beleg trug ihn nicht. Mit der ursprünglichen Probe wäre die Vorhersage „die Schicht des Globs“
  falsch (keine tragende Datei). Zweitens: „Von 13 lokalen Konsumenten-Konfigurationen“ — unter
  `.a-check.yml` je Nachbar-Repo (eine Ebene unter dem Entwicklungsverzeichnis) liegen **12** (davon drei Arbeitsbäume derselben Anwendung,
  `odata-recorder`, `-wt-eingabe`, `-wt-speicher`); mit Tiefe ≤ 5 sind es 17. Die Zahl 13 führt weder die
  eine noch die andere Zählung. Die Aussage „10 Globs“ ist richtig.
- `verifizierbar`: ja — Zählen der `.a-check.yml` je Nachbar-Repo; `scratchpad/rv235/t6`.
- `klasse`: Messbeleg trifft seinen Gegenstand nicht; Zählung ohne Zweitzähler

### F-11 — ADR-0054 führt eine `Superseded`-ADR als Bezug und als Definition

- `kategorie`: LOW
- `quelle`: Reviewer-Skill (Kontext-Eingang: nur aktive ADRs); `ADR-0022` Status *Superseded by ADR-0023*
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:7,46`; `docs/plan/adr/README.md`
  (Index-Zeile); `slice-235` Kopf (`Bezug:`)
- `befund`: Die Evidenz-Definition („dieselbe Evidenz wie in der datei-mengen-bewussten Auflösung“) zitiert
  `ADR-0022` und `ADR-0023`; die geltende ist `ADR-0023`. Der Bezug auf eine ersetzte ADR führt den Leser
  zu einer Fassung, die der Code nicht mehr hält (Stufenzahl, Deklarations-Stufe).
- `verifizierbar`: ja — Status im Kopf von `ADR-0022`.
- `klasse`: Bezug auf ersetzte ADR

### F-12 — Die Fitness Function sagt „byte-gleich zu v0.25.0“ ohne die Ausnahme der Welle

- `kategorie`: LOW
- `quelle`: Mess-Regel *Zusage nennt den Lauf und seine Grenze*; `welle-20` §3 Gegenprobe rückwärts
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:115-117`;
  `docs/plan/planning/welle-20-gradle-konsument-nice-to-have.md` §3
- `befund`: `slice-248` ändert den Wortlaut von `construct-leak` bei Regex-`constructs` **ohne** Schalter; ein
  Lauf „ohne den Schlüssel byte-gleich zu `v0.25.0`“ ist dort per Konstruktion verschieden. Die Welle trägt
  die Ausnahme in §3, die ADR nicht; die Fitness-Aussage ist ohne sie falsch, sobald ein Konsument einen
  solchen Befund hat (heute keiner, nach Messung des Vorgänger-Reviews).
- `verifizierbar`: ja — Lesen beider Stellen.
- `klasse`: Zusage weiter als der Lauf, der sie hält

### F-13 — `slice-235` §6 verspricht Formen, die die Tabelle nicht hat

- `kategorie`: LOW
- `quelle`: `slice-235` §6 (Gegenmaßnahme `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`)
- `pfad`: `docs/plan/planning/in-progress/slice-235-ziel-glob-doppelstern-mitte.md` §6 gegen
  `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:62-81`
- `befund`: §6 nennt als Formen, die ein Konsument haben *könnte*: `**` am Anfang, **zwei `**`**, `**` neben
  einem literalen Segment, `*` statt `**`. Die Tabelle trägt drei davon; eine Zeile mit zwei `**` in der
  Mitte (`a/**/x/**/y`) fehlt. Gleiches für ein einzelnes `*` als letzten Präfix-Abschnitt
  (`…/*/**`, die Form von `ci-runners`) und einen Glob, der auf den Dateinamen zielt.
- `verifizierbar`: ja — Abgleich §6 gegen Tabelle.
- `klasse`: zugesagte Formen der Gegenmaßnahme fehlen in der Tabelle

### F-14 — Bestand: `SPEC-CONF-001`/`ADR-0023` beschreiben die Stufe der gleichnamigen Kotlin-Datei anders, als der Code sie führt

- `kategorie`: INFO
- `quelle`: `ADR-0023` Entscheidung 2; `SPEC-CONF-001`; `strength` (`rules.go:997`); Messung `t3`
- `pfad`: `spec/spezifikation.md:113`; `internal/hexagon/core/rules.go:997-1022`
- `befund`: Die Abweichung aus F-1 liegt im Bestand, nicht in diesem Diff: eine gleichnamige, nicht
  deklarierende Kotlin-Datei ist im Code Stufe 2 (fail-closed bei Zwiespalt, Exit 2), in Spezifikation und
  `ADR-0023` Stufe „nur-Paketverzeichnis“ (fail-open, extern). `ADR-0054` baut darauf auf; wer sie schließt,
  ist eine Rollen-Frage des Architect (Bestand ändern oder den Vertrag an den Code angleichen).
- `verifizierbar`: ja — `t3`.
- `klasse`: Bestandsvertrag und erzeugender Code weichen ab (Verweis auf zuständige Rolle)

### F-15 — Die Modul-Präfix-Toleranz entfällt mit dem Schalter in der Wirkung, wie bei der verworfenen Alternative B

- `kategorie`: INFO
- `quelle`: `ADR-0026` Verworfene Alternativen („bräche die Modul-Präfix-Toleranz“); `ADR-0054`
  Verglichene Alternativen (B, E)
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:88,91`
- `befund`: Das Contra von B („greift in den Kern-Resolver ein, den ADR-0026 und ADR-0028 als riskant
  verwerfen“) ist ein Contra des **Eingriffsortes**; die beobachtbare Folge von E (Zeile 5: eine reale Datei
  in keiner Schicht ist extern, obwohl ein Präfix mitten im Kandidaten passt) ist dieselbe Aufgabe der
  Toleranz, die ADR-0026 als Risiko nennt — hier als Opt-in, mit benannter Konsequenz. Kein Widerspruch zu
  einer Entscheidung, aber die Begründung „kein Eingriff“ trägt nur für den Code-Ort.
- `verifizierbar`: nein (Auslegung).
- `klasse`: Begründung trägt für den Eingriffsort, nicht für die Wirkung

### F-16 — Der Schalter ist an `mode: fixed-root` gebunden; die `path`-Konsumenten mit Mittel-Wildcard sind ausgeschlossen

- `kategorie`: INFO
- `quelle`: `ADR-0054` Entscheidung 1, Grenzen
- `pfad`: `docs/plan/adr/0054-zielschicht-aus-der-gefundenen-datei.md:104-105`
- `befund`: Ein Ziel ohne Datei im Scan (Go-Paketimport, Verzeichnis-Ziel, C++-`#include` mit Endung — die
  Index-Suche strippt die Endung des Kandidaten nicht) kann der Schalter nicht beurteilen; er bleibt dort
  stumm (`strength` ≤ 1). Das ist ehrlich benannt („Kein neuer Hinweis“); für den Nutzer, der den Schalter in
  einer Go-/C++-Konfiguration vermutet, gibt es den Exit 2 nur bei `path`/`relative`, nicht bei
  `fixed-root` ohne tragende Dateien.
- `verifizierbar`: ja — Lesen von `strength`.
- `klasse`: benannte Grenze; Verweis auf Folge-Entscheidung

---

## Negativbefunde

- **„Kein `Supersedes`“ (Prüfpunkt 3):** geprüft, **trägt**. `ADR-0028` entscheidet den Rückzug für die
  Default-Auflösung und sagt im selben Absatz „Bewusst nicht entschieden: die Auflösung *nachzurüsten* … bleibt
  möglich … braucht ein eigenes Verfahren mit eigener Regressions-Absicherung“ — ein Opt-in-Weg überschreibt
  das nicht, er füllt die offene Stelle. `ADR-0013` nennt die Asymmetrie „Verbleibende Asymmetrie“ in den
  Konsequenzen, keine Entscheidung; seine Entscheidung (längster literaler Kopf, bei Gleichstand die zuerst
  deklarierte) wird vom Datei-Weg *wörtlich übernommen*. Beide ADRs sind im Commit unberührt (`git show
  --stat`), die Accepted-Immutabilität (`AGENTS.md` §3.5) ist gewahrt; die neue ADR trägt `Proposed`. Die
  Spezifikation sagt den Rückzug bisher unbedingt und hebt ihn jetzt für den Datei-Weg auf — eine
  Fortschreibung des Rangs 2, keine ADR-Überschreibung. Einzige Folge: `welle-20` sagt es noch anders (F-5).
- **Spec-Straten abwärts (`AGENTS.md` §3.4):** geprüft, ohne Befund — die Zeilen, die `c5c91574` in
  `spec/lastenheft.md` und `spec/spezifikation.md` hinzufügt, enthalten weder `ADR-`, `slice-` noch `welle-`
  (Mustersuche über den Diff); die Bezüge laufen nach oben (Lastenheft ← Spezifikation).
- **AC-Form (Happy/Boundary/Negative/Out-of-Scope):** geprüft, ohne Befund — Happy, zwei Boundary und
  Negative stehen, Out-of-Scope nennt Default und Ziele ohne Datei; `make doc-structure` Exit 0
  (`d-check: 834 Datei(en) geprüft, 0 Befund(e)`). Ob die Sätze im Given/When/Then-Stil stehen, ist Review-Sache:
  ja.
- **ADR-Form:** Kontext, Entscheidung, verglichene Alternativen (A–E), Konsequenzen, Fitness Function,
  Re-Evaluierungs-Trigger, Geschichte stehen; `Schärft:` nennt `SPEC-CONF-001`/`SPEC-RULE-001` passend;
  `make gate-consistency` Exit 0 (ADR-Index vollständig), `make doc-targets` Exit 0, `make doc-check`
  Exit 0 (`834 Datei(en), 0 Befund(e)`). `make verify-risiko-ausgaenge` Exit 2 ist der erwartete Stand eines
  `in-progress`-Slice ohne Closure-Notiz (Risiko ohne Ausgang) und kein Befund dieses Diffs.
- **Beispieltabelle, Spalte „ohne Schalter“, nachgemessen:** Zeilen 1 (`t1`), 2, 3, 5 (`modprefix`: `core`,
  Datei `svc/internal/core/Order.kt` in keiner Schicht), 7 (`t7`), 11 (`startglob`), 12 (`infix`), 13 (`t7`:
  extern) stimmen; Zeile 10 siehe F-10.
- **Beispieltabelle, Spalte „mit Schalter“, abgeleitet aus `LayerOf`/`matchSpecificity`/`litPrefixLen`:**
  Zeile 1 (`Secret.kt` → `ain`; als Quelle gemessen: `ain -> per`, Gleichstand 3:3, erste Deklaration),
  Zeile 5 (Datei in keiner Schicht), 6, 10, 11 (leerer Kopf 0 < 3 ⇒ `app`), 12 (`*`-Glob: Kopf 7 > 3) kämen
  so heraus; Zeile 4 ist strukturell wahr (`exclude` entfernt die Datei **vor** der Extraktion, sie steht nicht
  in `files` und nicht im Index). Keine Zeile ist falsch; die offenen Fälle stehen in F-2 und F-3.
- **Fälle des Prüfpunkts 2 ohne eigenes Finding:** Datei in `composition_root` — als Ziel zählt ihre
  `LayerOf`-Schicht wie jede andere, als Quelle bleibt sie ausgenommen; kein Unterschied zum Präfix-Weg.
  `.kts`-Dateien — nur gescannt, wenn `languages` sie führt (dann mit Deklarationen wie `.kt`); Dateien außerhalb
  von `languages` stehen nicht im Index und sind „ohne tragende Datei“ (die Aufzählung in Handbuch und
  Lastenheft nennt `exclude`, nicht `languages` — gleiche Wirkung, nicht erschöpfend). Kotlin-Datei mit mehreren
  Top-Level-Deklarationen — eine Datei, eine Schicht, ohne Befund. Ein Kandidat, der Datei **und** Verzeichnis
  ist — `strength` wertet für ein Symbol ohne Schrägstrich die Datei zuerst, ein Verzeichnis nur über den
  `a.b.*`-Zweig; ohne Befund. Ein Kandidat mit mehreren Roots, real in einem — `filterReal` behält nur die
  stärkste Stufe, unverändert. Verschachtelte Klasse/`object`-Member — Stufe 0/1, bleibt wie bisher (benannt).
- **Hard Rules `AGENTS.md` §3.1, §3.2, §3.3, §3.6:** geprüft, ohne Befund (nur Dokumente, kein Host-Toolchain-
  Aufruf, keine Suppression, kein Move, keine Gate-Lockerung).
- **§3.7 (Kommentar beschreibt, was da ist):** geprüft, ohne Befund in den neuen Dokumentabsätzen; der
  Abschnitt „Plan-Änderungen vor dem Code“ in `slice-235` §1 ist die vorgeschriebene Plan-Änderung (§6
  Schritt 4), keine Chronik eines Zustandsfeldes.
- **Handbuch ↔ Lastenheft ↔ Spezifikation ↔ CHANGELOG (außer F-4, F-7):** geprüft — Handbuch-Zusage „Ein älteres
  a-check lehnt den Schlüssel ab“ gemessen (`t4`: `field target_by_file not found in type
  config.yamlResolution`, Exit 2); CHANGELOG-Eintrag (`Added`, `[Unreleased]`) nennt Lastenheft/Spezifikations-
  Versionen richtig; `docs/user/releasing.md` zieht Lastenheft 0.39.0 nach.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 6 |
| LOW | 7 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Evidenz-Begriff des Vertrags weicht vom erzeugenden Code und vom zitierten
Vertrag ab · Zusage „unverändert“ gilt für die Auswahlregel, nicht für ihre Eingaben; Träger-Menge je
Kandidat ungeregelt · Bedingung des Vertrags ohne Zeile, die ihre Mutation rot macht · Konsequenz-Satz sagt
die Entscheidungsregel falsch; Auswahlregel weicht vom Code ab · Zielsatz nach Plan-Änderung nicht nachgezogen
· Vertrag an einem Konsumenten belegt, dessen Bestand die Wirkung nicht zeigt · Aufzählung neben der Quelle
nicht nachgezogen · Decoder-Entscheidung ohne Eintrag im Eingabe-Vertrag · „ein Einstieg“ gilt für die Schicht,
nicht für die pfad-abhängigen Hälften · Messbeleg trifft seinen Gegenstand nicht · Bezug auf ersetzte ADR ·
Zusage weiter als der Lauf, der sie hält · zugesagte Formen der Gegenmaßnahme fehlen in der Tabelle

## Verdikt

**Merge-blockierend:** nein — es ist Vertrag ohne Code, `Proposed` ist der richtige Status, und die
Entscheidung selbst (Schicht der Datei statt Wildcard-Matching am Kandidaten, Opt-in, kein `Supersedes`) trägt
die Prüfung gegen `LayerOf`, `targetLayer` und die beiden ADRs. **Vor `Accepted` und vor dem Code zu klären**
sind F-1 bis F-6: der Evidenz-Begriff (F-1) und die Träger-Menge samt neuem Exit 2 (F-2) legen fest, was der
Code überhaupt tut; die Tabelle (F-3) muss die Mutationen aus F-3 Punkt 1–5 töten können, bevor sie zur
Testtabelle wird; F-4 ist ein falscher Satz in ADR **und** Handbuch; F-5 ist eine liegen gebliebene
Plan-Aussage; F-6 benennt, dass der Konsumenten-Beleg am einzigen Konsumenten keine Wirkung zeigt — die
Closure-Notiz muss es so ausweisen, sonst ist es der dritte Beleg der Klasse `BEO-SPEC/vertrag-auf-einen-konsumenten-belegt`.
F-1 liegt an der Grenze zu HIGH (Klasse *Spec-Slice ohne Gegenprobe*, Sprach-Hälfte): er bleibt MEDIUM, weil
der ADR-Wortlaut mit dem Code vereinbar ist und die widersprechende Stelle im Bestand liegt (F-14).

**Übergabe:** Findings an den Implementer; **Verdikt-Bedarf beim Architect** für F-1/F-14 (welche Stufe „trägt“;
Bestand oder Vertrag angleichen) — ein Rollen-Widerspruch besteht bisher nicht, der Konflikt-Pfad ist nicht
ausgelöst. Dieser Report ist Lauf-Beleg, keine Verifikation — DoD-/Spec-Konformität prüft der Verifier
separat (Modul 11).
