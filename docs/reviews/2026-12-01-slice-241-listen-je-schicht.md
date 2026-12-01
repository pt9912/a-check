# Review-Report: slice-241 (Listen je Schicht, Umsetzung) — 2026-12-01

**Review-Art:** Unabhängiger Lauf (Modul 10) in frischem Kontext, kein Selbst-Review und kein
`fork`. Geprüft wird der Diff gegen den Plan, gegen ADR-0049 (Accepted), gegen den Vertrag
AC-FA-RULE-014 / SPEC-CONF-001 / SPEC-EXTRACT-001 / SPEC-RULE-001 und gegen die Hard Rules. Die DoD
prüft der Verifier.

**Gegenstand:** Commit-Range `4f42008..ec9b5a4`: `2a07e33` (Code), `ec9b5a4` (Doku). Plan: slice-241
(`in-progress/`). Auslöser: GitHub-Issue #16.

**Skill:** `.harness/skills/reviewer.md` @ `5dfadb9` · <!-- d-check:ignore -->
**Modell:** claude-opus-5-5 · **Datum:** 2026-12-01

> **Zitier-Form.** Dieser Report friert ein. Er zitiert Kennungen, keine Adressen; Baseline-Stellen
> stehen als `v6.13.0` · `regelwerk/<datei>.md` §<Abschnitt>. Die `pfad`-Felder halten den Stand von
> `ec9b5a4` fest.

**Eingangs-Kontext:**

- Slice-Plan slice-241; Reviews zu slice-240 (`2026-12-01-slice-240-listen-je-schicht-anforderung`,
  `2026-12-01-slice-240-listen-je-schicht-delta`)
- AC-FA-RULE-014, AC-FA-RULE-011 (Kommentar-Regel), AC-FA-RULE-004; SPEC-CONF-001
  (`forbidden_constructs`, `allowed_imports`), SPEC-EXTRACT-001, SPEC-RULE-001 (Tabelle, *Build-Kanten*),
  SPEC-CLI-001 (Grenz-Diagnose)
- ADR-0049, ADR-0033 (abgelöster Punkt 2); `AGENTS.md` §3; `.claude/commands/slice.md` Schritt 7
- Code: der ganze Diff, dazu `rules.go` (`Evaluate`, `ruleFor`, `importTarget`, `sortFindings`),
  `build.go` (`BuildImports`, `EvaluateBuild`), `extract.go` (`fileImports`, `filterIgnored`),
  `config.go` (`decodeShapeAllowObject`, `decodeLayerObject` als Vergleich), `cli.go` (Grenz-Diagnose)

**Gelaufene Sensoren und Proben:**

- `make suppression-check`: Exit 0 · `make lint`: Exit 0 · `make doc-immutable RANGE=4f42008..ec9b5a4`:
  Exit 0, 0 Befunde
- **Bilder:** `a-check:dev` aus `ec9b5a4` (`make build`) und `a-check:old` aus `4f42008` (`git archive`
  in den Scratch des Laufs, dort gebaut; kein Worktree). Alle Proben liefen mit `--network none` auf
  Fixtures im Scratch.
- **Byte-Gleichheit:** stdout, stderr und Exit-Code von `old` und `dev` an den 13 lokalen Bäumen mit
  `.a-check.yml` (darunter a-check, d-check, d-migrate, open-iam, b-cad; zwei davon Exit 2): alle 13
  identisch. **Geltungsbereich:** keiner der 13 nutzt `forbidden_constructs`. Den Port-Fall deckt eine
  eigene Fixture: drei Muster an einer Port-Schicht, eines nur im Kommentar und zweimal in der Datei,
  zwei Muster auf derselben Zeile. Beide Bilder liefern dieselben drei Zeilen samt Zusammenfassung
  und Exit 1.
- **Verhaltens-Proben `dev`** (Go, Kotlin, Python, Rust, TypeScript, C++): genau, Präfix mit Trenner,
  RE2 voll verankert, Import in eine eigene Schicht, `composition_root`, `markers.ignore_symbols`,
  `tech-leak` und `import-unlisted` auf demselben Import, Build-Koordinate und Projektkante mit
  `build_edges`, `forbidden_constructs` an `app`, an `domain` und an `port`. Dazu 25 YAML-Formen des
  Blocks `allowed_imports`. Ergebnisse stehen in den Findings und Negativbefunden.
- **Mutation 1** (in `newAllowEntry` die Prüfung entfernt, ob die Regex für sich kompiliert):
  `make test` Exit 0, die ganze Suite grün, `ok …/internal/hexagon/core` → M-3. **Kontroll-Mutation**
  (in `layerListFindings` `imp.Pre ||` entfernt): `make test` Exit 2, rot in `TestLayerLists` mit
  `got … {types/t.kt 4 import-unlisted … org.postgresql:postgresql …}`. Die Tests erreichen die Datei.
  Beide Mutationen sind zurückgesetzt, `git status` ist sauber.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| H-1 | HIGH | Der Glossar-Eintrag `forbidden_constructs` sagt weiter: „(für `port-impurity`). Nur für Schichten mit der Rolle `port`; ein Eintrag, der nie melden könnte (unbekannte Schicht, **andere Rolle**, …), bricht mit Exit-Code 2". Seit `2a07e33` lädt ein Eintrag an `app` und meldet `forbidden-construct`. Probe: `forbidden_constructs: {app: ["sqlite3"]}` ergibt Exit 1 mit Befund, nicht Exit 2. Die Glossar-Zeile direkt darunter (Regel-Liste) hat der Commit nachgezogen, diese nicht. Das Delta-Review zu slice-240 hatte die Stelle als I-2 benannt. | AC-FA-RULE-014; SPEC-CONF-001 (`forbidden_constructs`) | `docs/user/benutzerhandbuch.md:1244` | ja — Probe gegen `a-check:dev` | Teilersetzung lässt alten Wortlaut stehen |
| H-2 | HIGH | Der neue Absatz zu `forbidden_constructs` sagt ohne Einschränkung: „Kommentare zählen nicht". Für Python ist das falsch. Die vorbereitete Quelle wird dort nicht von Kommentaren befreit (AC-FA-RULE-011, SPEC-EXTRACT-001), und `forbidden_constructs` liest dieselbe Quelle. Probe: `app/m.py` mit `# uses sqlite3 later` in Zeile 1 ergibt `app/m.py:1: forbidden-construct: verbotenes Konstrukt: sqlite3`. Dieselbe Zeile in einem Go-Kommentar meldet nichts. Das Handbuch nennt die Ausnahme beim Nachbar-Block `constructs` selbst („Kommentare zählen nicht — außer in Python"). | AC-FA-RULE-011 (Kommentar-Boundary); SPEC-EXTRACT-001 | `docs/user/benutzerhandbuch.md:598` | ja — Probe gegen `a-check:dev` | Behauptung über ein Repo-Artefakt nicht gegen das Artefakt geprüft |
| M-1 | MEDIUM | Drei Code-Kommentare beschreiben `forbidden_constructs` nach dem Stand vor ADR-0049. (a) `ForbiddenHits` sind laut Kommentar Treffer „feeding port-impurity (AC-FA-RULE-004)", aber `layerListFindings` meldet sie an jeder Nicht-Port-Rolle als `forbidden-construct`. (b) Der Paketkommentar der Extraktion spricht von „forbidden-construct hits for port-impurity". (c) Im berührten Doc-Kommentar von `validateForbidden` steht weiter „had four silent exits"; die Funktion prüft nach dem Diff drei Fälle. Die Sätze sind unvollständig, nicht falsch, aber so lesen sie sich wie der alte Vertrag. Auch (a) und (b) hatte das Delta-Review zu slice-240 (I-2) benannt. | ADR-0049 Punkt 1; `AGENTS.md` §3.7 | `internal/hexagon/core/model.go:55-58`; `internal/adapter/driven/extract/extract.go:3`; `internal/adapter/driven/config/config.go:288` | nein — Lese-Urteil | Teilersetzung lässt alten Wortlaut stehen |
| M-2 | MEDIUM | Ein Lauf kann über dieselbe Zeile zwei Aussagen machen, die sich widersprechen. Die Grenz-Diagnose nennt sie unter „Hinweis: … unterliegen einer Heuristik-Grenze und **bleiben unbeurteilt**", und zugleich meldet `import-unlisted` sie. Probe (TypeScript, Modus `path`, `allowed_imports: {ts: ["lodash"]}`): `./x`, `../y` und `.` stehen als Befund `import-unlisted` auf stdout **und** als „unbeurteilt" auf stderr. Der Vertrag (ADR-0049 §Konsequenzen: „Die Grenz-Diagnose nennt nur einen Teil dieser Fälle") benennt die Überschneidung, nicht diesen Widerspruch. Die Kopfzeile und der Handbuch-Text dazu (§2, Grenz-Hinweis) bleiben unverändert. | SPEC-CLI-001 (Grenz-Diagnose); ADR-0049 §Konsequenzen | `internal/cli/cli.go:316`; `internal/hexagon/core/lists.go:107` | ja — Probe gegen `a-check:dev` | Wechselwirkung mit bestehendem Mechanismus unbenannt |
| M-3 | MEDIUM | SPEC-CONF-001 verlangt, dass eine Regex „für sich **und** umhüllt" kompiliert. Ohne die Prüfung „für sich" bleibt die ganze Suite grün (Mutation 1). Der Testfall `a(` scheitert in beiden Formen, `\Qa` nur umhüllt. Die Form, die nur umhüllt kompiliert (etwa `a)(?:b`, umhüllt `^(?:a)(?:b)$`), fehlt. Zudem sagt der Kommentar von `TestAllowedImportsDecode` „jeder fail-closed-Fall ist Exit 2 mit Schicht in der Meldung" zu. Die Assertion prüft nur, dass `Load` einen Fehler liefert, der einen Teiltext enthält. Exit-Code und Schicht-Name prüft sie nicht, und den genannten Fall enthält sie nicht. | `AGENTS.md` §5 Regel 15 (Mess-Regeln); SPEC-CONF-001 (`allowed_imports`); ADR-0049 Fitness Function | `internal/hexagon/core/lists.go:73-75`; `internal/adapter/driven/config/config_test.go:742-767`; `internal/hexagon/core/lists_test.go:81-96` | ja — Mutation 1 grün, Kontroll-Mutation rot | Testkommentar sagt mehr zu, als seine Assertion prüft |
| M-4 | MEDIUM | Der Objekt-Zweig von `decodeAllowSpec` prüft schwächer als der Rest der Konfiguration. (a) Doppelte Schlüssel gelten still, der letzte gewinnt: `{pattern: "x", pattern: "fmt", match: regex}` lädt und erlaubt `fmt` (Exit 0), `{match: substring, pattern: x, match: regex}` lädt als Regex. Eine doppelte Schicht dagegen weist yaml.v3 mit Exit 2 ab, und SPEC-CONF-001 nennt den doppelten Schlüssel bei `acknowledge` ausdrücklich als Exit 2. (b) Die Werte werden nicht auf Art und Tag geprüft: `pattern: ~` lädt als Regex `~`, `pattern: 1.5` lädt, während derselbe Skalar `1.5` als String-Eintrag Exit 2 ist („kein String"). Der Vertrag nennt den „leeren Eintrag" als Exit 2; ob `~` darunter fällt, sagt er nicht. Der Code entscheidet es still. `shapes.allow` hat dieselbe Lücke im Bestand. | SPEC-CONF-001 (`allowed_imports`, fail-closed); AC-FA-RULE-014 Negative | `internal/adapter/driven/config/config.go:743-770` | ja — Probe gegen `a-check:dev` | Hand-Dekoder prüft schwächer als der Struktur-Dekoder |
| L-1 | LOW | Zwei Ablehnungen nennen einen anderen Grund als den Auslöser. Ein Alias als Eintrag (`core: [&e "fmt", *e]`, gültiges YAML) bricht mit „der Eintrag muss ein String oder {pattern, match: regex} sein": `yaml.Node` löst den Alias nicht auf. `{pattern: [fmt], match: regex}` bricht mit „leerer Eintrag unzulässig". Beides endet fail-closed mit Exit 2, aber die Meldung führt den Leser an die falsche Stelle. | SPEC-CONF-001 (`allowed_imports`) | `internal/adapter/driven/config/config.go:748-769` | ja — Probe gegen `a-check:dev` | Fehlermeldung nennt einen anderen Grund als den Auslöser |
| L-2 | LOW | `layerListFindings` verwirft einen Fehler aus `importTarget` still: Bei `err != nil` entsteht kein Befund. Erreichbar ist der Pfad heute nicht, weil `Evaluate` für jeden Import zuerst `ruleFor` ruft und bei Mehrdeutigkeit mit Exit 2 abbricht. Diese Kopplung an die Aufruf-Reihenfolge nennt kein Kommentar. Würde `layerListFindings` vor der Import-Schleife oder ohne sie aufgerufen, wäre ein mehrdeutiger Import still erlaubt. | ADR-0022 (fail-closed Mehrdeutigkeit); `AGENTS.md` §3.7 (Kopplung) | `internal/hexagon/core/lists.go:107`; `internal/hexagon/core/rules.go:25-34` | nein — Lese-Urteil | Wechselwirkung mit bestehendem Mechanismus unbenannt |
| L-3 | LOW | Der Testkommentar trägt eine Chronik-Klammer: „loads and reports forbidden-construct (it was exit 2)". Der Rest des Kommentars ist eine Zusage. Die Klammer beschreibt das Verhalten vor dem Commit, das `git` hält. | `AGENTS.md` §3.7 | `internal/cli/cli_lists_test.go:11` | nein — Lese-Urteil | Kommentar trägt Chronik neben der Zusage |
| I-1 | INFO | `allowed_imports: {}` und `allowed_imports:` (null) laden wie ein fehlender Block: kein Befund, Exit 0. Das entspricht `forbidden_constructs: {}` im Bestand. Der Vertrag sagt nur „Fehlt der Block, entfällt `import-unlisted`"; ob eine leere Map ein fehlender Block ist, lässt er offen. | SPEC-CONF-001 | `internal/adapter/driven/config/config.go:719-722` | ja — Probe | Implementierung legt fest, was der Vertrag offenlässt |
| I-2 | INFO | Die Tabelle in Plan §3 nennt weder `core/lists.go` (neu) noch die `--print-config`-Änderung in `cli/cli.go`. Beides liegt im Ziel von §1. Der Ausschluss in §1 (der Vertrag) ist gehalten, der Diff berührt `spec/` nicht. | `AGENTS.md` §6 Schritt 4 | `docs/plan/planning/in-progress/slice-241-import-listen-je-schicht.md:42-48` | ja — `git diff --stat` | — |
| I-3 | INFO | Der Doc-Kommentar von `Evaluate` spricht von „the nine hexagon rules". Neun liefert `ruleFor`; `construct-leak` gehörte schon vorher dazu, jetzt kommen `forbidden-construct` und `import-unlisted` hinzu. Die Zahl stimmte schon vor diesem Slice nicht. | `AGENTS.md` §3.7 | `internal/hexagon/core/rules.go:11` | nein | — |

### Adversarische Verifikation

- **H-1** gegen `ec9b5a4`: Zeile 1244 trägt den zitierten Wortlaut, `git show ec9b5a4 --
  docs/user/benutzerhandbuch.md` ändert nur die Zeile 1246 (Regel-Liste). Gegenprobe: `config.go`
  `validateForbidden` hat keinen Rollen-Fall mehr, und die Probe lädt einen Eintrag an `app`. Der Satz
  ist falsch, das Finding bleibt HIGH.
- **H-2** gegen `ec9b5a4`: Zeile 598 steht ohne Einschränkung, und §4 trägt zu `forbidden_constructs`
  keinen Python-Hinweis. `fileImports` gibt `constructsFromSource` dieselbe `src` wie den Importen;
  `prepSource` nimmt Python vom Kommentar-Strip aus (AC-FA-RULE-011). Die Probe meldet den
  Kommentar-Treffer. Der Satz ist für eine der acht Sprachen falsch, das Finding bleibt HIGH.
- **Geprüfter HIGH-Kandidat, verworfen:** Ändert sich die Ausgabe an Port-Schichten? Nein. Die Zählung
  liefert die unveränderte Extraktion (`dedupeSort`, ein Treffer je Muster und Datei), die Regel heißt an
  `port` weiter `port-impurity`, und `sortFindings` ordnet total. Die Fixture ist in beiden Bildern
  byte-gleich, ebenso die 13 Bäume (Geltungsbereich oben).
- **Geprüfter HIGH-Kandidat, verworfen:** `import-unlisted` aus Build-Kanten über `EvaluateBuild`? Nein.
  `buildImport` setzt `Pre` an jeder Kante, `layerListFindings` überspringt `Pre`, Build-Dateien haben
  keine `ForbiddenHits`. Probe mit `build_edges` und Koordinate `org.postgresql:postgresql` an einer
  Allowlist-Schicht: 0 Befunde. Die Kontroll-Mutation zeigt, dass der Test den Fall trägt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Regelname je Rolle (ADR-0049 Punkt 1) | geprüft, ohne Befund: `port-impurity` an effektiver Rolle `port` (auch per Namens-Inferenz `ports`), `forbidden-construct` an `app`, `domain` und an einer Schicht ohne Rolle; Meldung `verbotenes Konstrukt: <muster>` |
| Zählung `forbidden_constructs` | geprüft, ohne Befund: ein Befund je Muster und Datei an der ersten Zeile, zwei Muster auf einer Zeile zwei Befunde, Kommentar-Treffer (Go) zählt nicht; Port-Ausgabe byte-gleich zum Bild aus `4f42008` |
| `composition_root` | geprüft, ohne Befund: `Evaluate` überspringt die Datei vor `layerListFindings`, beide Listen sind ausgenommen (Probe: `os.Exit`, `panic(` und ein fremder Import unter `cmd/**` ohne Befund) |
| `import-unlisted`, Ziel-Auswahl | geprüft, ohne Befund: nur Ziele ohne Schicht; Import in die eigene oder eine andere Schicht des Baums ohne Befund (`core/sub`, `domain/Order`); unauflösbare interne Importe (C++ `"util.h"`, Rust `crate`) melden sichtbar, wie ADR-0049 §Konsequenzen sagt. Den Widerspruch zur Grenz-Diagnose erfasst M-2 |
| Präfix-Semantik (ADR-0049 Punkt 3) | geprüft, ohne Befund: `path` erlaubt nicht `path/filepath`; `java.util.` erlaubt nicht `java.utilities.X` und nicht `java.util`; `std::`, `golang.org/x/text/` als Präfix; Regex `enc.*/json` trifft `encoding/json`, nicht `xencoding/json`; `^(?:…)$` hält eine Alternation `a\|b` verankert |
| Symbolform je Sprache | geprüft, ohne Befund: Python `from a import b` → `a` erlaubt, `import a.b` meldet; Rust nur Crate; TypeScript `.` erlaubt `./x`, `../y`, `.`; Kotlin Stern-Import `java.util.` erlaubt; C++ `sys/` erlaubt `sys/types.h` — wie Handbuch und SPEC-CONF-001 |
| `markers.ignore_symbols` | geprüft, ohne Befund: `filterIgnored` streicht das Symbol in der Extraktion, es erreicht die Liste nicht (Probe `golang.org/x/ignored/pkg`) |
| Außerhalb der Erst-Treffer-Kette, Reihenfolge | geprüft, ohne Befund: `net/http` im Kern ergibt `core-impurity` **und** `import-unlisted` auf derselben Zeile in der Totalordnung (Pfad, Zeile, Regel, Meldung) |
| Mehrdeutige Auflösung | geprüft: `Evaluate` bricht in `ruleFor` vor `layerListFindings` ab, Exit 2 bleibt erhalten; die unbenannte Kopplung erfasst L-2 |
| Fail-closed, Vertrags-Fälle | geprüft, ohne Befund außer M-4/L-1: unbekannte Schicht, leere Liste, `core: null`, leerer Eintrag, Objekt ohne `match`, `match: substring`, unbekannter Schlüssel, nicht kompilierbare Regex (für sich und umhüllt), Zahl/`~` als String-Eintrag, Liste statt Map, Skalar statt Liste, doppelte Schicht — jeweils Exit 2. `forbidden_constructs`: unbekannte Schicht, leeres Muster, leere Liste unverändert Exit 2 |
| Rückwärtskompatibilität | geprüft, ohne Befund: 13 Bäume byte-gleich (stdout, stderr, Exit), darunter zwei Exit-2-Bäume mit gleicher Meldung; der Hinweis `forbiddenHint` an „unbekannte Schicht" bleibt wortgleich; es entfällt nur die Rollen-Meldung, die ADR-0049 ablöst |
| `--print-config` | geprüft, ohne Befund: die Vorlage nennt `forbidden_constructs` „an jeder Rolle" und `allowed_imports` auskommentiert mit Präfix-Regel |
| Vier Regel-Kataloge (`.claude/commands/slice.md` Schritt 7) | geprüft, ohne Befund: SPEC-RULE-001-Tabelle (`forbidden-construct`, `import-unlisted`), Handbuch §3.4, Glossar-Regelliste, README und README.de; die Zahl „sieben universelle" stimmt, beide Regeln sind optional. Den stehengebliebenen Glossar-Eintrag zum Block erfasst H-1 |
| „nur `port`" an weiteren Stellen | geprüft: AC-FA-RULE-004 und AC-FA-RULE-006 behaupten keine Port-Bindung des Blocks; SPEC-EXTRACT-001 und SPEC-RULE-001 sind nachgezogen; `config.go` (Rollen-Absatz) ist ersetzt. Offen sind H-1 und M-1 |
| `AGENTS.md` §3.1–§3.6 | geprüft, ohne Befund: `make suppression-check` und `make lint` grün, kein Move, keine Schwelle gesenkt, ADRs unverändert (`make doc-immutable` 0 Befunde), der Diff berührt `spec/` nicht |
| `AGENTS.md` §3.7 (neue Kommentare) | geprüft, ohne Befund außer L-3: Die Kommentare in `lists.go`, `config.go` und den Tests tragen Zusage, Kopplung oder Abgrenzung im Indikativ |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 4 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Teilersetzung lässt alten Wortlaut stehen · Behauptung über ein
Repo-Artefakt nicht gegen das Artefakt geprüft · Wechselwirkung mit bestehendem Mechanismus unbenannt ·
Testkommentar sagt mehr zu, als seine Assertion prüft · Hand-Dekoder prüft schwächer als der
Struktur-Dekoder · Fehlermeldung nennt einen anderen Grund als den Auslöser · Kommentar trägt Chronik
neben der Zusage · Implementierung legt fest, was der Vertrag offenlässt

H-1 und M-1 betreffen Stellen, die das Delta-Review zu slice-240 als I-2 an slice-241 übergeben hatte.
M-3 trägt die Klasse von `BEO-GATE/testbeschreibung-weiter-als-assertion`. Die Regel steht seit
slice-215 im Reviewer-Skill. Zuordnung und Zähler entscheidet die Slice-Closure, nicht dieser Report.

## Verdikt

**Merge-blockierend:** ja, wegen H-1 und H-2. Beide sind falsche Sätze im Benutzerhandbuch über
das Verhalten, das dieser Slice liefert. Die vier MEDIUM sind vor dem Abschluss zu klären: M-1
(Kommentare), M-2 (widersprüchliche Ausgabe), M-3 (Test und Testkommentar) und M-4 (Objekt-Dekoder).

Inhaltlich setzt der Code den Vertrag in allen geprüften Kernpunkten um. Dazu gehören Regelname je
Rolle, Zählung, `composition_root`, Ausschluss der Build-Kanten, Präfix-Semantik, Totalordnung und
`ignore_symbols`. Heute gültige Konfigurationen bleiben byte-gleich.

**Übergabe:** Findings an den Implementer von slice-241. Bei einem HIGH mit Widerspruch läuft der
Konflikt-Pfad als Sequenz über den Architect (`v6.13.0` · `regelwerk/modul-08-agentenrollen.md`
§Konflikt-Pfad als Rollen-Sequenz). Bei MEDIUM und darunter genügt Annahme oder Begründung. Dieser
Report ist Lauf-Beleg, keine Verifikation; die DoD prüft der Verifier getrennt (Modul 11).
