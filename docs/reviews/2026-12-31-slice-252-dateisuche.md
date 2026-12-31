# Review-Report: slice-252 — 2026-12-31

**Review-Art:** Code und Doku — unabhängiger Lauf in frischem Kontext, kein Selbst-Review. Geprüft gegen Plan, ADRs und Hard Rules.

**Gegenstand:** Commit `34b9cb48`; Plan `slice-252`.

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:** Plan `slice-252`; [AC-FA-RULE-012](../../spec/lastenheft.md#ac-fa-rule-012),
[AC-FA-EXTRACT-002](../../spec/lastenheft.md#ac-fa-extract-002),
[AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze);
[ADR-0025](../plan/adr/0025-exclude-verzeichnis-prune.md), [ADR-0041](../plan/adr/0041-shapes-sollform-je-datei.md),
[ADR-0046](../plan/adr/0046-build-kanten-gradle-kotlin.md); `AGENTS.md` §3.

**Messungen:** (a) Zufallsvergleich im Toolchain-Image ohne Netz: 4000 gewürfelte Globs (ohne die, die aus der Wurzel zeigen) aus 22 Bausteinen (`**`, `***`, `?`, `//`, `./`, `..`,
`[`, `]`, `+`, `ü`, `\xff`, Zeilenumbruch) gegen einen Baum mit 545 regulären Dateien und zwei Symlinks. Maßstab war der volle Durchlauf
mit `core.MatchGlobs`. 155 Globs trafen, zusammen 32 127 Treffer, keine Abweichung. Der Baum enthielt kein `.git`.
(b) Zwölf Konfigurationen am Baum `app/`, `cache/zu` (700), `.git/hooks/m.kts`, `app/locked.kts` (600), je mit dem publizierten Bild
`v0.29.0` und dem lokalen Bild `a-check:dev`. Das Bild ist drei Minuten vor dem Commit gebaut; seine Gleichheit mit dem Commit ist
nicht gemessen, sein Verhalten entspricht dem gelesenen Code. (c) Eine Mutation (F-6).

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | **Die Spezifikation sagt „`.git` wird nie betreten“; das stimmt nicht.** Gemessen: `shapes` mit `files: [".git/hooks/m.kts"]` liest die Datei und endet mit Exit 0 (`.git/m.kts` dagegen: Exit 2, „trifft keine Datei“). Die Suche startet am festen Verzeichnis des Globs, und verglichen wird nur der Name des jeweils besuchten Verzeichnisses. Das Verhalten ist in `v0.29.0` gleich, der Satz ist neu. HIGH folgt aus der Liste des Skills (widerlegte Tatsachenbehauptung), nicht aus der Wirkung. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), Skill HIGH-Liste | `spec/spezifikation.md:169`; ebenso Kommentar `internal/adapter/driven/extract/shapes.go:222` (`.git is skipped`) | ja — ein Lauf mit `.git/hooks/m.kts` | Doku-Aussage widerspricht dem Code |
| F-2 | HIGH | **Handbuch §6, Schritt 1, ordnet eine Meldung falsch zu.** „Beginnt die Meldung hinter `a-check:` direkt mit `open`, scheitert der Quelltext-Scan: Nehmen Sie den Ordner per `exclude` aus.“ Gemessen: Eine von `shapes` getroffene, unlesbare Datei ergibt `a-check: open /src/app/locked.kts: permission denied`, ohne `shapes[…]`. Wer dem Rat folgt und sie ausnimmt, bekommt wieder Exit 2, jetzt „Widerspruch“. | [AC-FA-RULE-012](../../spec/lastenheft.md#ac-fa-rule-012), Skill HIGH-Liste | `docs/user/benutzerhandbuch.md:1574`; Ursache `shapes.go:146` (Lesefehler ohne Eintrag) | ja — Lauf mit Datei-Modus 600 | Doku-Aussage widerspricht dem Code |
| F-3 | HIGH | **„Betritt nur Verzeichnisse, unter denen der Glob treffen kann“ gilt nicht für `**` hinter festem Text.** Gemessen: `a**/m.kts` bricht an `cache/zu` ab, obwohl dort nichts mit `a` beginnt; `dirCanHoldMatch("cache", "x**/m.kts")` ist `true`. Falsch sind damit „an unreadable directory aborts the run only where a match could be hidden“, „reports whether some path below the directory rel can match“, „from there on every directory can hold a match“ und der CHANGELOG-Satz. Die Spezifikation nennt die Ausnahme im selben Satz („ab dem Segment mit `**` jedes Verzeichnis“), widerspricht aber ihrer ersten Hälfte. Die Abweichung ist ungefährlich: zu viel betreten, nie zu wenig. HIGH folgt aus der Liste des Skills. | `AGENTS.md` §3.7 (Zusage), Skill HIGH-Liste | `shapes.go:217-222`, `:261-264`; `CHANGELOG.md:13`; `spec/spezifikation.md:166-169`; Meldung `tools/image-test.sh:275` | ja — `a**/m.kts` neben unlesbarem Ordner | Doku-Aussage widerspricht dem Code |
| F-4 | MEDIUM | **Handbuch und CHANGELOG machen den Abbruch allein an `**` fest.** Schritt 2 rät „ohne `**` oder mit festem Verzeichnis davor“. Gemessen: `*/*/m.kts` hat kein `**` und bricht mit `shapes[0]: open /src/cache/zu: permission denied` ab; derselbe Slice hält das in Schritt (7) als Exit 2 fest. §4 nennt den Fall auch nicht. Umgekehrt sagt der CHANGELOG „Globs mit `**` brechen dort weiterhin ab“, `app/**/*.kts` tut es nicht. | [ADR-0025](../plan/adr/0025-exclude-verzeichnis-prune.md) (Grenze ehrlich benennen) | `docs/user/benutzerhandbuch.md:1321-1323`, `:1576-1577`; `CHANGELOG.md:14` | ja — `make image-test` Schritt (7) | Grenze unvollständig benannt |
| F-5 | MEDIUM | **Nicht nachgezogene Stelle:** `SPEC-CONF-001`, Punkt `exclude`, sagt weiter ohne Einschränkung, ein ausgeschlossener Teilbaum dürfe „auch unlesbar oder sehr groß sein …, ohne den Scan abzubrechen“. Diese Aussage nennt der Plan (§1.1) am Handbuch einen Widerspruch, und er führt `SPEC-CONF-001` als berührte Stelle; der Commit ändert dort nichts. | Plan `slice-252` §1.1 und Kopf | `spec/spezifikation.md:129` | nein — Urteil über Text | Schwesterstelle nicht nachgezogen |
| F-6 | LOW | **Tote Bedingung.** `i < len(globs)` in `dirCanHoldMatch` ist immer wahr: Bei `i == len(globs)-1` kehrt die Schleife in jedem Fall zurück. Ohne sie bleiben die Tests zu Suche, `shapes` und `build_edges` samt Zufallsvergleich grün. | Skill, Bedingung ohne Mutation | `shapes.go:271` | ja — die Mutation | Bedingung ohne Mutation |
| F-7 | LOW | **Der Testkommentar sagt mehr zu als die Assertion.** `TestDirCanHoldMatch`: „welche Verzeichnisse die files-Suche betritt“. Geprüft ist nur die Funktion; ruft `globFiles` sie nicht auf, bleibt `make gates` grün (vom Implementer gemessen, am Aufbau der Tests nachvollzogen). Die Verdrahtung hält allein `make image-test`, und am Test steht das nicht. Die im Plan §3 genannten Tests in `internal/cli/` fehlen ohne Vermerk. | Skill §Mess-Regeln, Plan `slice-252` §3 | `internal/adapter/driven/extract/shapes_walk_test.go:14` | ja — die Mutation | Testbeschreibung weiter als Assertion |
| F-8 | LOW | Der Kopf von `tools/image-test.sh` zählt die Schritte (1) bis (6) auf; Schritt (7) fehlt dort. | `AGENTS.md` §3.7 | `tools/image-test.sh:5-27` | nein | Schwesterstelle nicht nachgezogen |
| F-9 | INFO | Plan §3 führt „ob eine ADR nötig ist“ als vor dem Code zu klären; der Commit und der Plan halten keine Antwort fest. Inhaltlich trägt „nein“: Ein nicht ausgenommener unlesbarer Ordner bricht weiter ab, weil der Quelltext-Scan vor `shapes` und `build_edges` läuft und nicht nach Sprache auswählt. Eine Lockerung nach `AGENTS.md` §3.6 liegt nicht vor. | Plan `slice-252` §3 | Plan-Datei, §3 | nein | Offene Plan-Frage ohne Antwort |
| F-10 | INFO | Bestand, nicht Teil des Diffs: Ein Glob mit Nicht-ASCII-Zeichen trifft nie, weil `globToRegexp` byteweise übersetzt (aus `ü` werden zwei Zeichen). `files: ["büro/x.kts"]` endet darum mit „trifft keine Datei“. Vorher wie nachher gleich; am Code gelesen und im Zufallsvergleich ohne Abweichung. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `internal/hexagon/core/rules.go:1642` | ja — ein Lauf | Glob-Lexik nur ASCII |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Treffermenge | geprüft, ohne Befund. Alle Bausteine außer `**` überschreiten kein `/`, darum ist der Abgleich je Segment bis zum ersten `**` gleichwertig; dazu Messung (a). `./` entfernt die Konfiguration vorher vollständig, ein inneres `./` oder `//` trifft vorher wie nachher nie |
| Zusammenspiel mit `literalPrefixDir` | geprüft, ohne Befund. Der Start liegt auf dem festen Anteil; weicht die Schreibweise ab (`a//b`), traf der Glob schon vorher nichts |
| Fehlermeldungen | geprüft, ohne stillen Fehler. `nix*.kts` neben unlesbarem Ordner: vorher `permission denied`, jetzt „trifft keine Datei“, beide Exit 2 und jetzt genauer. Widerspruch, fehlendes Verzeichnis und `cache/zu/m.kts` unverändert (gemessen) |
| Symlinks | geprüft, ohne Befund. Die Prüfung des Präfixes ist unverändert, darunter wird weiterhin keinem Symlink gefolgt |
| `exclude` und Modul-Menge | geprüft, ohne Befund; [ADR-0041](../plan/adr/0041-shapes-sollform-je-datei.md) Punkt 8 und [ADR-0046](../plan/adr/0046-build-kanten-gradle-kotlin.md) Punkte 1 und 4 bleiben eingehalten |
| `TestGlobFilesEqualsFullWalk` | geprüft, ohne Befund. Der Maßstab ist unabhängig von der Beschneidung, die Untergrenze der Treffer verhindert einen leeren Vergleich |
| `tools/image-test.sh` Schritt (7) in CI und Release | gelesen, ohne Befund. Der Ordner gehört dem Läufer mit Modus 700, das Bild läuft als `nonroot`; gleich auf `amd64` und `arm64` und mit `IMAGE_REF`. Aufräumen gelingt, weil der Läufer Eigentümer ist. Ein Lauf auf arm64 fand hier nicht statt |
| `harness/README.md`, Historie-Zeilen, Versionsnummern | geprüft, ohne Befund |
| `AGENTS.md` §3.1 bis §3.6 | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 3 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Doku-Aussage widerspricht dem Code · Grenze unvollständig benannt · Schwesterstelle nicht nachgezogen ·
Bedingung ohne Mutation · Testbeschreibung weiter als Assertion · Offene Plan-Frage ohne Antwort · Glob-Lexik nur ASCII

## Verdikt

**Merge-blockierend:** ja — wegen F-1 bis F-5. Alle fünf betreffen Aussagen, keiner das Laufzeitverhalten: Ein verlorener Treffer oder ein
still gewordener Fehler wurde nicht gefunden.

**Übergabe:** Findings an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure §7. Die DoD prüft der Verifier getrennt.

## Nachprüfung — Commit `d534173a`

Gleicher Prüfer, gleiche Regeln. Verdikt und Summary oben gelten für den ersten Stand, dieser Abschnitt für `d534173a`.

**Messungen:** (d) Zufallsvergleich gegen den vollen Durchlauf, 60 Sekunden: Globs entstehen aus echten Pfaden, in denen ein bis drei Stücke durch
Platzhalter ersetzt sind (`*`, `**`, `***`, `?`, `?**`, `*x**`, `**?`, `a**`, `**/`, `/**/`, `*/`, `**/*/`). Der Baum hat 320 Dateien, darunter solche
unter `.git` und unter Verzeichnissen mit `ü`, `[a]`, `\xff` und Zeilenumbruch im Namen. 27 676 Globs, 6 980 treffend (6 169 mit `**`), 76 383 Treffer.
**Ohne Zeilenumbruch im Verzeichnisnamen keine Abweichung, mit ihm 507 Globs, die Treffer verlieren** (N-1).
(e) Vier Konfigurationen mit `v0.29.0` und `a-check:dev` (gebaut drei Minuten vor dem Commit, Gleichheit nicht gemessen).

| Befund | Stand |
|---|---|
| F-1 | behoben. Spezifikation und Kommentar nennen den festen Anfang unter `.git`; `.git/hooks/m.kts` weiter Exit 0 (gemessen) |
| F-2 | behoben. Schritt 1 fragt nach einem Ordner ohne `shapes[…]`/`build_edges`, Schritt 3 nennt die Datei; passt zur Meldung für `app/locked.kts` (gemessen) |
| F-3 | behoben für den gemeldeten Fall: `a**/m.kts` neben `cache/zu` jetzt Exit 0 (gemessen). Die Lösung bringt N-1 mit |
| F-4 | behoben. Handbuch und CHANGELOG binden den Abbruch daran, ob der Glob dort treffen kann, und nennen `*/*/build.gradle.kts` bzw. `**/build.gradle.kts` |
| F-5 | behoben. `SPEC-CONF-001` nennt den Quelltext-Scan und verweist auf Punkt 1; die Historie-Zeile führt die Stelle |
| F-6 | behoben. Die tote Bedingung ist weg, der Index bleibt gültig, weil die Schleife spätestens am letzten Glob-Segment zurückkehrt |
| F-7 | behoben. Der Testkommentar nennt das Prädikat und den Lauf, der die Verdrahtung hält; der Plan begründet den fehlenden CLI-Test |
| F-8 | behoben |
| F-9 | behoben. Die Begründung im Plan trifft zu |
| F-10 | offen, außerhalb des Slice; geht laut Auftrag als eigener Punkt an den Maintainer |

### Neuer Befund

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | HIGH | **Ein Treffer geht still verloren, wenn ein Verzeichnisname einen Zeilenumbruch enthält.** Der Vergleich mit `head + "**"` übersetzt `**` in `.*`, und `.` trifft keinen Zeilenumbruch; `*` und `?` treffen ihn. Kann ein `*` oder `?` hinter dem `**` oder Text mit Zeilenumbruch den Rest des Namens tragen, trifft der ganze Glob, der Vergleich je Segment aber nicht. Gemessen mit `files: ["**/*/m.kts"]` und unerlaubtem `evil()` in `a⏎b/m.kts`: `v0.29.0` meldet `shape-unlisted`, **Exit 1**; der neue Stand **Exit 0** ohne Befund. Der Stand `34b9cb48` betrat ab `**` jedes Verzeichnis und hatte den Fehler nicht. Damit stimmen „Welche Dateien sie findet, ändert sich nicht“ und die Plan-Begründung „Kein Glob trifft eine andere Datei“ nicht ausnahmslos. Solche Namen sind selten; HIGH, weil ein bestehender Befund zu stillem Grün wird und der Plan genau das als Risiko führt (§6). `TestGlobFilesEqualsFullWalk` führt keinen solchen Namen. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze), Plan `slice-252` §6 | `internal/adapter/driven/extract/shapes.go:273-275`; `CHANGELOG.md:14`; Plan §3 | ja — Test mit `a\nb` als Verzeichnis und `**/*/m.kts` | Beschneidung enger als der Glob |

### Aktualisiertes Verdikt

**Merge-blockierend:** ja — allein wegen N-1. F-1 bis F-9 sind erledigt; an den geänderten Sätzen gibt es sonst keinen neuen Befund.
Stand der offenen Befunde: 1 HIGH (N-1), 1 INFO (F-10, außerhalb des Slice).
**Neue Finding-Klasse:** Beschneidung enger als der Glob.

### Zweite Nachprüfung — Commit `c8ac8942`

| Befund | Stand |
|---|---|
| N-1 | behoben. Verglichen wird `head + "*"`, und `*` trifft jeden Rest eines Namens samt Zeilenumbruch; was vor dem ersten `**` steht, muss jeder Treffer im selben Segment tragen. Derselbe Generator wie in (d), 60 Sekunden: 21 705 Globs, 5 503 treffend (4 846 mit `**`), 59 697 Treffer, **keine Abweichung**, auch nicht mit Zeilenumbruch. `**/*/m.kts` mit `evil()` in `a⏎b/m.kts`: `v0.29.0` und `a-check:dev` (gebaut zwei Minuten vor dem Commit) melden beide `shape-unlisted`, Exit 1. `a**/m.kts` neben `cache/zu` bleibt Exit 0. Beide Tests führen jetzt Namen mit Zeilenumbruch und sind grün |

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-2 | INFO | Für `a**/m.kts` gilt das Verzeichnis `a⏎b` als möglich, obwohl der Glob dort nicht treffen kann, weil `**` keinen Zeilenumbruch überspannt. Die Suche betritt in diesem Sonderfall ein Verzeichnis zu viel, nie eines zu wenig; ein Test hält das fest. Keine Aktion erwartet. | [AC-QA-02](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze) | `internal/adapter/driven/extract/shapes.go:262-275` | ja — die Testzeile | Doku-Aussage widerspricht dem Code |

**Verdikt für `c8ac8942`:** **nicht merge-blockierend.** F-1 bis F-9 und N-1 sind behoben. Offen sind nur zwei INFO: F-10 (außerhalb des Slice) und N-2.
