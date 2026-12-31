# Review-Report: slice-233 — 2026-12-31

**Review-Art:** Code — unabhängiger Lauf in frischem Kontext, kein Selbst-Review. Geprüft gegen Plan,
Vertrag (`ADR-0055`, Lastenheft, Spezifikation, Architektur) und Hard Rules.

**Gegenstand:** Commit `5c2208b0` (Basis `dfef7cbc`); Plan `slice-233`, Welle `welle-21`.

**Skill:** `.harness/skills/reviewer.md` @ `031ef8d5` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein Ausfüll-Hinweis)*. Dieser Report
> friert ein; was er zitiert, bewegt sich weiter. Deshalb: **Kennung, nicht Adresse** — `slice-NNN`
> statt seines Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link. Ein `pfad`-Feld auf den
> **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den Stand des Laufs.

**Eingangs-Kontext:**

- Plan `slice-233`, Report zu `slice-232`
- `AC-FA-CLI-005`; `SPEC-CLI-001`, `SPEC-DET-001`; `ADR-0055` Punkte 5 bis 8, Beispielzeilen 13 bis 16, 23, 26 bis 29; `ARC-005`, `ARC-006`
- `AGENTS.md` §3, `.harness/skills/reviewer.md`
- Code und Tests des Commits, dazu `LayerResolutions`, `BuildImports`, `importTarget`, `PortScopeAcks`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der committete Stand besteht `make verify` **nicht**: `make doc-structure` meldet `section-cell-oversized` für die Zeile `make image-test` (Vertrags-Spalte höchstens 250 Zeichen), die dieser Commit verlängert. Gemessen in einem Klon von `5c2208b0`: `make doc-structure` und `make verify` Exit 2, `make gates` Exit 0. Im Arbeitsbaum lag während des Reviews eine nicht committete Kürzung genau dieser Zelle; mit ihr ist `make verify` grün. | `harness/README.md` §Sensors (`make doc-structure`) | `harness/README.md:91` | ja — `make verify` im Klon | Gate rot auf dem committeten Stand |
| F-2 | MEDIUM | Zwei Escaping-Stellen der JUnit-Form haben keinen Test, der ihren Wegfall bemerkt; jede Mutation lief mit `make test` **grün** und erzeugt im gebauten Bild ein nicht wohlgeformtes Dokument: (a) `file="…"` ohne `xmlAttr` — bei `app/a&b.go` meldet `xmllint` „EntityRef: expecting ';'“; (b) `system-out` ohne `xmlText` — dasselbe bei einer ungedeckten Datei `c&d.go`. Der Test für fremden Text setzt ihn nur in den Treffer, nie in Pfad, Glob, Begründung oder Schichtname. Am unveränderten Stand ist das Verhalten richtig. | `AC-FA-CLI-005` Boundary (fremder Text); Plan `slice-233` §8 („je Stelle eines Vertragssatzes ein Fall“) | `internal/cli/cli_format_test.go` (`TestFormat_ForeignText`); `internal/adapter/driven/report/junit.go:19`, `:23` | ja — die zwei Mutationen | Bedingung ohne Mutation |
| F-3 | MEDIUM | Drei weitere Vertragssätze sind ohne Mutation, `make test` blieb je **grün**: (a) **ungekürzt** gilt nur für `coverage` als geprüft — eine Kappung auf zehn bei `heuristic-limit`, `text-model`, `strings`, `build` und ebenso bei `port-scope` fällt nicht auf; (b) `resolved_build_dependencies` zählt „die, deren Ziel in einer Schicht liegt“ — wird jede Projektkante mit Modulverzeichnis gezählt, bemerkt es niemand, weil kein Testbaum ein Modul außerhalb jeder Schicht hat; (c) „Zeilenumbruch und Wagenrücklauf in einem Attribut stehen als Zeichenreferenz“ — geprüft ist nur der Tab. Am unveränderten Stand ist das Verhalten in allen drei richtig. | `SPEC-CLI-001` (*JSON*, *JUnit*); `ADR-0055` Fitness Function („je Bedingung eine Mutation“) | `internal/cli/cli_format_test.go` (`TestFormat_Clean`, `TestFormat_Scanned`, `TestFormat_ForeignText`); `internal/cli/notices.go:80`, `:94`; `internal/hexagon/core/reportdata.go:83` | ja — die vier Mutationen | Bedingung ohne Mutation |
| F-4 | LOW | Der JUnit-Leser der Tests ist nicht unabhängig: er liest mit `encoding/xml`, derselben Bibliothek, deren `EscapeText` die Ausgabe maskiert. Für JSON ist die Unabhängigkeit hergestellt und begründet, für JUnit weder hergestellt noch benannt. Die Eigenschaft selbst hält: `xmllint` und der Expat-Leser von Python nehmen alle Dokumente dieses Laufs an. | `ADR-0055` Fitness Function („von einem unabhängigen Leser geparst“) | `internal/cli/cli_format_test.go` (`readJUnit`) | nein | Zusage weiter als ihre Durchsetzung |
| F-5 | LOW | Das Handbuch ist an drei Stellen enger oder weiter als das Verhalten: (a) §3.8 nennt als Zeichen für „grün über nichts“ nur `imports` über null mit `resolved_imports` null; ein Scan ohne eine einzige Datei (`files: 0`) und einer mit allen Dateien außerhalb jeder Schicht (`imports: 0`, Hinweise `coverage`) sind ebenso grün über nichts und fallen nicht unter den Satz; (b) §3.8 sagt „neue Felder können jederzeit hinzukommen“, der Vertrag sagt dasselbe auch für eine neue `kind` und einen neuen Regelnamen; (c) §2 sagt ohne Bezug auf die Form, stdout bleibe bei Exit 0 leer und Zusammenfassung und Hinweise stünden auf stderr, ab zehn gekürzt — mit `--format json` gilt keines davon, und §2 verweist nicht auf 3.8. | `SPEC-CLI-001` | `docs/user/benutzerhandbuch.md:611`, `:624-625`, `:116-120`, `:256-259` | ja — die zwei Bäume `files: 0` und `imports: 0` | Doku enger oder weiter als das Verhalten |
| F-6 | LOW | Beide READMEs führen `--format` unter *What can I do today?* / dem deutschen Gegenstück; der Abschnitt sagt zu, was **jetzt** läuft, und verweist auf den gepinnten Digest. Das veröffentlichte `v0.27.0` endet mit `flag provided but not defined: -format` und Exit 2. Das Handbuch nennt die Voraussetzung, die READMEs nicht. | README-Abschnittsregel („what runs now, not what is planned“) | `README.md:67`, `README.de.md:67` | ja — Aufruf mit `v0.27.0` | Doku enger oder weiter als das Verhalten |
| F-7 | LOW | Der Kommentar von `TestFormat_Notices` sagt „every kind with exactly its fields“ zu; der Baum löst sieben der neun Arten aus. `port-scope-ack` und `port-scope-ack-unused` prüft erst der folgende Test. | `harness/rules/mess-regeln.md` | `internal/cli/cli_format_test.go` (`TestFormat_Notices`) | nein | Testkommentar weiter als seine Assertion |
| F-8 | INFO | Ein Schreibfehler auf stdout ändert den Exit-Code nicht: das Binary aus dem Bild mit `--format json` auf einen befundfreien Baum nach `/dev/full` endet mit Exit 0. Das ist das bewusste Verhalten des Klartexts und steht im Kommentar von `writef`; bei einem Dokument heißt es, dass Exit 0 seine Vollständigkeit nicht belegt. Kein Vertragssatz sagt etwas dazu. | `SPEC-CLI-001` | `internal/adapter/driven/report/report.go` (`writef`) | ja — Umleitung nach `/dev/full` | Schreibfehler ohne Wirkung |

## Messungen

Bild `a-check:dev` aus `make build` am Gegenstand gegen `v0.27.0`, `linux/amd64`, ohne Netz.
Mutationen in Kopien, je `make test`.

| Lauf | Ergebnis |
|---|---|
| zwölf Konsumenten-Bäume mit ihrer `.a-check.yml`, Klartext gegen `v0.27.0`, dazu `json` und `junit` je zweimal | stdout, stderr und Exit-Code byte-gleich; neun mit Exit 0, einer mit Exit 1 (36 Befunde), zwei mit Exit 2. Je Form zwei Läufe gleich, stderr leer, Exit-Code gleich, Befundzeilen in Klartext, JSON und JUnit gleich, Hinweiszahl gleich, `system-out` gleich `scanned` plus `notices`. Bei Exit 2 stdout leer und dieselbe Meldung wie im Klartext |
| eingefrorene Bäume `hinweise` und `regeln` | dasselbe; 4 und 24 Befunde |
| Baum mit je zwölf Einträgen `heuristic-limit`, `strings`, `build`, `port-scope` und 13 `coverage`, dazu Modul außerhalb jeder Schicht | Klartext byte-gleich zu `v0.27.0` und gekürzt; JSON trägt alle; `build_dependencies: 3`, `resolved_build_dependencies: 1` |
| fremder Text (`]]>`, `&`, `<`, Anführungszeichen, Tab, LF, CR, ESC, NEL, U+2028, U+FFFE, NUL, ungültiges UTF-8, Surrogat-Bytes, wörtliches `&#xA;`) in Pfad, Glob, Begründung, Schichtname, Treffer | JSON von `jq` und Python gelesen, `match` roh; JUnit von `xmllint` und Expat gelesen; Ersatz durch U+FFFD und Zeichenreferenzen wie im Vertrag |
| 38 Aufrufformen: Schalter vor und hinter dem Pfad, `-format`, `=`, nach `--`, leerer Wert, `JSON`, mehrfach, neben `--print-mk`, `--print-graph` und `--version`, `=false`, `--help` | wie im Vertrag. `a-check /src --format-x`, `---format` und andere Schalter hinter dem Pfad bleiben wie in `v0.27.0` |
| Exit 2 **während** des Scans: `shapes`-Glob und `build_edges`-Glob ohne Datei, unlesbares Verzeichnis | stdout leer, Meldung auf stderr, beide Formen |
| zwei gleichlautende `constructs` | zwei gleiche Testnamen, `failures="2"` — die in `ADR-0055` Punkt 7 benannte Grenze |
| acht Mutationen | rot: Zählung `tests` (Kontrolle), `coverage` ohne Build-Dateien; **grün**: die sechs aus F-2 und F-3 |
| `make gates`, `make image-test`, `make verify`, `make pruefung-entfernt-check` im Arbeitsbaum (mit der Kürzung aus F-1) | je Exit 0 |
| `make doc-check`, `make gates`, `make verify` im Klon des Commits | 0, 0, **2** (F-1) |

**Nicht** gemessen: die Anzeige in GitLab oder einem anderen CI-Leser, auch nicht das leere Dokument bei
Exit 2 im CI-Beispiel des Handbuchs; `linux/arm64`; der Hinweis `text-model` mit mehr als zehn Einträgen;
die Mehrdeutigkeit eines Kotlin-Namens als Exit 2 mit `--format`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Klartext ohne `--format` und mit `--format text`: byte-gleich zu `v0.27.0`; Umbau der Hinweise ohne Änderung an Wortlaut, Kürzung, Bedingung | geprüft, ohne Befund |
| Schalterprüfung: Nutzungsfehler vor jeder anderen Ausgabe, Vorrang von `--help`, letzter Wert gilt | geprüft, ohne Befund |
| JSON: Schlüssel, Reihenfolge, Einzug, leere Listen, `message` ohne Anhängsel, `<`/`>`/`&` unmaskiert, Schema-Kennung | geprüft, ohne Befund |
| JUnit: Kopfzahlen, `Scan` zuerst und bestanden, `classname`, `name` mit Anhängsel, `message` ohne, Inhalt gleich Klartext-Zeile, keine Zeit-Angabe | geprüft, ohne Befund |
| `notices`: Felder je `kind`, Reihenfolge, Ursachen, einzeilige Begründung, Bedingungen (`coverage: fail`, Auflösung nur über den ganzen Scan) | geprüft, ohne Befund |
| `scanned`: Schicht und `composition_root` als Bedingung, ignorierte Symbole, Koordinate, Modul in und außerhalb einer Schicht, Projektkante ohne Modul nur als Hinweis | geprüft, ohne Befund außer F-3 |
| Beispielzeilen 13 bis 16, 23, 26 bis 29: jede hat einen Testfall mit dem Wert der ADR | geprüft, ohne Befund |
| Ort nach `ADR-0055` Punkt 8 und `ARC-005`/`ARC-006`: Dokument im Report-Adapter, Klartext der Hinweise in der Composition Root, nur Standardbibliothek | geprüft, ohne Befund |
| Hard Rules §3.1 bis §3.7: keine Inline-Suppression, Spec und ADR unberührt, kein Gate gelockert, Kommentare im Indikativ | geprüft, ohne Befund |
| Handbuch §3.8: Aufrufe und `jq`-Zeile ausgeführt, Schlüssel-Tabelle gegen die Ausgabe; CHANGELOG | geprüft, ohne Befund außer F-5 |
| Abgrenzung des Plans: keine neuen Befund-Felder, kein weiteres Format, Fragment aus `--print-mk` unverändert | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Gate rot auf dem committeten Stand · Bedingung ohne Mutation · Zusage
weiter als ihre Durchsetzung · Doku enger oder weiter als das Verhalten · Testkommentar weiter als seine
Assertion · Schreibfehler ohne Wirkung

## Verdikt

**Blockierend:** nein im Sinn der HIGH-Liste; F-1 bis F-3 sind vor dem Abschluss zu klären. Am gebauten
Verhalten fand sich keine Abweichung vom Vertrag; F-2 und F-3 betreffen die Tests, nicht die Ausgabe.

**Übergabe:** Findings gehen an den Implementer; die Finding-Klassen zusätzlich in die Slice-Closure
§7. Der Report ersetzt keine Verifikation — DoD und Spec prüft der Verifier separat.
