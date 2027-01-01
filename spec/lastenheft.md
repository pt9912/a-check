# Lastenheft — a-check

**Version:** 0.44.0

**Status:** Draft

**Autor:** pt9912, **Datum:** 2026-06-20.

---

## 1. Zweck und Geltungsbereich

`a-check` ist ein Kommandozeilen-Tool, das die **hexagonale
Schicht-Architektur** eines Repositories durchsetzt — Kern-Reinheit,
Adapter-Kapselung, Port-Disziplin und die Import-/Schicht-Richtung —
**sprachübergreifend**, gesteuert über eine Konfigurationsdatei. Es
konsolidiert die handgepflegten `arch-check.sh`-Skripte der
Schwester-Repositories, die heute dieselben Hexagon-Regeln je Repo neu
erfinden: C++ über `#include`-Heuristik (`b-cad`), Go über `go list`
(`d-check`), Rust über `use`-Heuristik (`grid-guide`), Kotlin über
Gradle-Modulgrenzen (`d-migrate`) — vier Sprachen, vier Mechanismen,
dieselben sieben Regeln.

Das Tool wird als Docker-Image über GHCR verteilt, per `.a-check.yml`
pro Repo konfiguriert und über ein bereitgestelltes `a-check.mk` als
`make a-check`-Gate eingebunden — ein Image, ein Update-Pfad,
repo-spezifische Schicht-/Tech-Regeln per Config statt per Skript-Kopie.
Es ist das **Architektur-Gegenstück zu `d-check`** (Doku-Referenzen):
dieselbe Gründungslogik (eine Familie driftender Skripte durch ein
Werkzeug ersetzen), eine Abstraktionsebene höher.

**Out of Scope (Produkt):** siehe [§5 Globale Out-of-Scope-Punkte](#5-globale-out-of-scope-punkte).

## 2. Stakeholder

| Stakeholder | Rolle | Erwartung |
|---|---|---|
| Repo-Maintainer (pt9912) | Auftraggeber | Ein gepflegtes Architektur-Gate statt N driftender `arch-check.sh`-Kopien; Regeländerung wirkt überall |
| Hexagon-Repos (`b-cad` C++, `d-check` Go, `grid-guide` Rust, `d-migrate` Kotlin) | Konsument | Ein Docker-Step + `.a-check.yml`, der ihre bestehenden Regeln deterministisch erzwingt |
| CI-Pipelines | Konsument | `make a-check` mit stabilem Exit-Code; netzloser, hermetischer Lauf |
| AI-Agenten (Harness-Sensorik) | Konsument | Maschinenlesbarer Architektur-Sensor als Gate, analog `d-check` |

## 3. Funktionale Anforderungen

Regeln dieser Sektion: ID-Schema `AC-FA-<BEREICH>-<NNN>` mit Bereichssegment, weil dieses Repo
den Zählraum je Bereich führt (Baseline-Regelwerk `grundlagen-source-precedence.md` §Vergabe und
§ID-Schema als Klammer). Jede Anforderung trägt drei Pfade — Happy · Boundary · Negative — plus
Out-of-Scope (`modul-03-spec.md` §Ziel-Form: Akzeptanzkriterium); `make verify` prüft das für neue
Kennungen. Eine Anforderung, deren Bedarf ersatzlos entfällt, wird **nicht gelöscht**, sondern
trägt den Vermerk *zurückgezogen* im Titel; die Nummer bleibt vergeben.

> **Schema-Konvention.** Funktionale Anforderungen verwenden Bereichskürzel:
> `AC-FA-<BEREICH>-<NNN>`. Bereiche: `RULE` (Hexagon-Regeln), `EXTRACT`
> (Import-Extraktion je Sprache), `CLI` (Aufruf/Ausgabe), `CONF`
> (Konfiguration), `DIST` (Distribution).

### AC-FA-RULE-001 — Kern-Reinheit (Regel `core-impurity`)

**Beschreibung:** Der Kern (innerste Schicht, z. B. `hexagon/core`) importiert
weder einen Adapter, einen Port oder eine Application-Schicht noch ein in der
Config als „Framework/Tech" deklariertes Symbol — die Domäne kennt nur sich
selbst. Verstoß ⇒ Befund mit Datei, Zeile und verletzter Regel.
[AC-FA-RULE-007](#ac-fa-rule-007--rolle-app-und-strenge-domain) verschärft dies
**kategorisch**: auch eine deklarierte Kante auf einen Port oder eine `app`-Schicht
hebt den Befund nicht auf.

**Akzeptanzkriterien:**

- **Happy:** Given ein Kern-Modul, das nur erlaubte Imports nutzt, when `a-check` läuft, then kein Befund für dieses Modul.
- **Boundary:** Given ein Kern-Modul, das nur andere Kern-/Domänen-Module (gleiche Rolle) und reine Standardbibliothek nutzt, when `a-check` läuft, then kein Befund.
- **Negative:** Given ein Kern-Modul, das einen Adapter, einen Port, eine `app`-Schicht oder ein Tech-Symbol importiert, when `a-check` läuft, then ein Befund (Grund `core-impurity`) und Exit-Code 1.

**Out-of-Scope:** transitive Import-Analyse über Modulgrenzen hinweg in 0.1.0 (nur direkte Imports).

### AC-FA-RULE-002 — Keine lateralen Adapter-Kanten (Regel `lateral-adapter`)

**Beschreibung:** Ein Adapter importiert keinen anderen Adapter, außer einer
in der Config benannten gemeinsamen Senke (z. B. `driver-common`). Erfasst die
in `d-migrate` real existierende, heute nur per Review erzwungene Regel.
Innerhalb einer Schicht werden Adapter-Sub-Einheiten relativ zum
Schicht-Glob-Präfix unterschieden; enthält der Pfad-Rest nach dem Präfix
**kein weiteres Verzeichnis**, entscheidet die **Blatt-Klassifikation**: ein
**datei-förmiges** Blatt (letztes Segment enthält `.`) gehört zur
**Root-Sub-Einheit `''`** — Sub-Einheiten sind, wie Schichten, Verzeichnisse,
keine Dateinamen —, ein **verzeichnis-förmiges** Blatt (ohne `.`, z. B. ein
Go-Paket-Pfad) **ist** die Sub-Einheit. Importe zwischen Root-Dateien
derselben Schicht sind damit keine lateralen Kanten; Root ↔ Unterverzeichnis
und verschiedene Unterverzeichnisse bleiben lateral,
Cross-Layer-Adapter-Importe bleiben kategorisch.

**Akzeptanzkriterien:**

- **Happy:** Given ein Adapter ohne Fremd-Adapter-Import, when `a-check` läuft, then kein Befund.
- **Boundary:** Given ein Adapter, der die konfigurierte gemeinsame Senke importiert, when `a-check` läuft, then kein Befund.
- **Negative:** Given Adapter A importiert Adapter B (nicht die Senke), when `a-check` läuft, then ein Befund (`lateral-adapter`) und Exit-Code 1.
- **Happy (Root-Sub-Einheit):** Given zwei Dateien direkt im Root desselben Adapter-Layers (`x.cpp` importiert `x.h`), when `a-check` läuft, then **kein** `lateral-adapter`.
- **Boundary (Root ↔ Unterverzeichnis):** Given eine Root-Datei, die eine Datei eines Unterverzeichnisses derselben Schicht importiert (oder umgekehrt), when `a-check` läuft, then ein Befund (`lateral-adapter`) — verschiedene Sub-Einheiten.
- **Negative (Bestand):** Given Importe zwischen zwei Unterverzeichnissen derselben Schicht oder zwischen zwei Adapter-Layern, when `a-check` läuft, then `lateral-adapter` wie bisher (kategorisch; `adapter_sink`-Ausnahme unverändert).
- **Boundary (Verzeichnis-Blatt/Go-Paket):** Given ein externes Go-Testpaket, das sein **eigenes** Paket importiert (Kandidaten-Blatt = eigenes Sub-Einheiten-Verzeichnis), when `a-check` läuft, then kein Befund; Given ein Import eines **fremden** Paket-Verzeichnisses derselben Schicht, then `lateral-adapter` (die Blatt-Klassifikation blendet die Cross-Paket-Erkennung nicht).

**Out-of-Scope:** Zyklen-Erkennung über drei oder mehr Adapter (eigenes Re-Eval); datei-granulare Sub-Einheiten als Opt-in (Re-Eval); endungslose Datei-Specifier (z. B. TypeScript `./b` ohne Endung) sind textuell nicht von Verzeichnis-Blättern unterscheidbar und gelten als Sub-Einheit — dokumentierte Heuristik-Grenze (`AC-QA-02`).

### AC-FA-RULE-003 — Tech-Kapselung (Regel `tech-leak`)

**Beschreibung:** Ein in der Config einem **oder mehreren** Adapter(n)
zugeordnetes Framework/Tech (z. B. `*.hxx` → Geometrie-Adapter, `sqlite3*` →
Persistenz-Adapter, `Qt` → UI-Adapter, `net/http` → http-Adapter, `yaml` →
Config- **und** Report-Adapter) erscheint **nur** in seinem/seinen Adapter(n)
— `adapter` als nicht-leerer Pfad oder Pfad-**Liste** (leere Liste, leerer
Listen-Eintrag sowie leerer/fehlender Skalar → Exit 2; der leere Adapter war
vormals ein stiller Never-Leak-Eintrag), das Symbol ist in **jedem** gelisteten
Adapter erlaubt — und in der Composition Root, sofern der Eintrag deren Ausnahme
nicht per **`composition_root: forbid`** abschaltet (Default `allow` =
bisheriges Verhalten; das Verbot betrifft nur die `tech`-Ausnahme — die
Schicht-Regel-Ausnahme der Composition Root bleibt unberührt). Das Muster matcht
das importierte Symbol als **Substring** (Default) **oder** — via `match: regex`
— als **RE2-Regex** (unverankerter Suchlauf); so wird ein nur als Muster
fassbares Tech wie Qt (`Q[A-Za-z]`) ausdrückbar. Treffen mehrere Muster dasselbe
Symbol, greift der **in Deklarationsreihenfolge erste** (deterministisch; kein
„längster Präfix" für `tech`).

**Akzeptanzkriterien:**

- **Happy:** Given ein Tech-Symbol nur in seinem zugeordneten Adapter, when `a-check` läuft, then kein Befund.
- **Boundary:** Given dasselbe Symbol in der konfigurierten Composition Root und **kein** `composition_root: forbid` am Eintrag, when `a-check` läuft, then kein Befund (deklarierte Ausnahme, Default).
- **Negative:** Given das Symbol außerhalb seines Adapters, when `a-check` läuft, then ein Befund (`tech-leak`) und Exit-Code 1.
- **Regex:** Given ein `match: regex`-Muster, das ein Symbol trifft, das außerhalb seines Adapters liegt, when `a-check` läuft, then ein Befund (`tech-leak`) und Exit-Code 1; liegt es nur im Adapter/der Composition Root, kein Befund.
- **Präzedenz:** Given mehrere `tech`-Muster (substring und/oder regex), die dasselbe Symbol treffen, when `a-check` läuft, then greift der in Deklarationsreihenfolge erste Treffer (deterministisch).
- **Mehr-Adapter:** Given ein `tech`-Eintrag mit Adapter-**Liste** und das Symbol in einem der gelisteten Adapter, when `a-check` läuft, then kein Befund; liegt es außerhalb **aller** gelisteten Adapter, then ein Befund (`tech-leak`) und Exit-Code 1.
- **Composition-Root-Verbot:** Given ein `tech`-Eintrag mit `composition_root: forbid` und das Symbol in der Composition Root, when `a-check` läuft, then ein Befund (`tech-leak`) und Exit-Code 1; die Ausnahme der **Schicht**-Regeln für die Composition Root bleibt unberührt.
- **Rückwärtskompat:** Given ein `tech`-Eintrag **ohne** `match`, **ohne** `composition_root`-Feld und mit **nicht-leerem** Skalar-`adapter`, when `a-check` läuft, then Substring- und Erlaubnis-Semantik wie bisher (byte-identische Ausgabe).
- **Negative (leerer Adapter):** Given ein `tech`-Eintrag mit leerem oder fehlendem `adapter` (Skalar wie Liste), when `a-check` lädt, then Exit-Code 2 — statt des vormals stillen Never-Leak-Eintrags (das Muster meldete nie, falsch-grün).

**Out-of-Scope:** semantische Unterscheidung gleichnamiger, aber framework-fremder Symbole (Heuristik-Grenze, siehe `AC-QA-02`).

### AC-FA-RULE-004 — Port-Disziplin (Regel `port-impurity`)

**Beschreibung:** Ports drücken die **Sprache des Kerns** aus und **dürfen
Domänen-/Kern-Typen referenzieren** (über eine deklarierte
`{from: ports, to: core}`-Kante) — das ist erwünscht, nicht nur geduldet, weil
ein Port die Domäne in seiner Signatur spricht. Sie importieren aber **keinen
Adapter** und **kein als Framework/Tech deklariertes Symbol**
(Persistence, Messaging, Vendor-Bibliotheken …) und tragen — sprachabhängig konfigurierbar — keine
implementierungs-/dialekt-spezifischen Konstrukte (z. B. Rust `impl`). *Prüf-Test:*
Ließe sich der Adapter komplett austauschen, ohne Port **und** Domäne zu ändern?
Wenn nein, leakt der Port Infrastruktur. Eine `ports → core`-Kante **ohne**
Deklaration bleibt eine Richtungsverletzung
([AC-FA-RULE-005](#ac-fa-rule-005--schicht-richtung-regel-wrong-direction)); das
Kern-/Adapter-Verbot der Domäne selbst regelt
[AC-FA-RULE-001](#ac-fa-rule-001--kern-reinheit-regel-core-impurity).

**Akzeptanzkriterien:**

- **Happy:** Given ein Port, der nur Domänen-/Kern-Typen referenziert (deklarierte `{from: ports, to: core}`-Kante), when `a-check` läuft, then kein Befund.
- **Boundary:** Given ein Port mit konfigurativ erlaubtem `ports → ports`-Re-Export, when `a-check` läuft, then kein Befund.
- **Negative:** Given ein Port, der einen **Adapter** oder ein **Tech-/Framework-Symbol** importiert oder ein verbotenes Konstrukt enthält, when `a-check` läuft, then ein Befund (`port-impurity`) und Exit-Code 1.

**Out-of-Scope:** Typ-Inferenz über das deklarierte Pattern hinaus.

### AC-FA-RULE-005 — Schicht-Richtung (Regel `wrong-direction`)

**Beschreibung:** Die in der Config deklarierten Schicht-Kanten
(`core ← ports ← adapters`, ggf. weitere) sind einbahnig; eine Kante entgegen
der Richtung ist ein Befund.

**Akzeptanzkriterien:**

- **Happy:** Given Imports nur entlang der erlaubten Richtung, when `a-check` läuft, then kein Befund.
- **Boundary:** Given eine in der Config explizit erlaubte Sonderkante, when `a-check` läuft, then kein Befund.
- **Negative:** Given eine Kante gegen die deklarierte Richtung, when `a-check` läuft, then ein Befund (`wrong-direction`) und Exit-Code 1.

**Out-of-Scope:** automatische Ableitung der Schichten ohne Config.

### AC-FA-RULE-006 — Schicht-Rollen (generische Regel-Anwendung)

**Generalisiert:** [AC-FA-RULE-001](#ac-fa-rule-001--kern-reinheit-regel-core-impurity) / [AC-FA-RULE-002](#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter) / [AC-FA-RULE-004](#ac-fa-rule-004--port-disziplin-regel-port-impurity) (namens- → rollen-basiert).

**Beschreibung:** Die Reinheits-Regeln `core-impurity`, `port-impurity` (import-
**und** konstrukt-basiert) und `lateral-adapter` werden über die **Rolle** einer
Schicht angewandt, nicht über ihren Namen. Eine Schicht trägt optional eine Rolle
∈ {`domain`, `port`, `adapter`} (in [AC-FA-RULE-007](#ac-fa-rule-007--rolle-app-und-strenge-domain) um `app` erweitert); fehlt sie, wird sie aus konventionellen Namen
abgeleitet (`core`→`domain`, `ports`→`port`, `adapters`→`adapter`). Eine explizite
`role:` hat **Vorrang** vor der Inferenz; ein konventionell benannter Layer bekommt
zwangsläufig eine Rolle (Rückwärtskompatibilität). Eine Schicht ohne Rolle (weder
deklariert noch ableitbar) unterliegt nur den kanten-basierten Regeln
(`wrong-direction`/`tech-leak`). Rollen-Mapping: `domain`→`core-impurity`,
`port`→`port-impurity`, `adapter`→`lateral-adapter`. `lateral-adapter` feuert für
Importe zwischen **verschiedenen** `role: adapter`-Schichten (Layer-Identität,
namensunabhängig) und ist **kategorisch** — nur `adapter_sink` hebt auf, nicht
`allow`/`edges`. Innerhalb einer Schicht werden Adapter-Sub-Einheiten relativ zum
Glob-Präfix der Schicht unterschieden (ebenfalls namensunabhängig). Befund-**Namen**
bleiben unverändert.

**Akzeptanzkriterien:**

- **Happy:** Given zwei verschiedene Schichten mit `role: adapter`, when die eine die andere importiert (auch bei deklarierter `allow`-Kante), then ein Befund (`lateral-adapter`) — namensunabhängig und kategorisch.
- **Boundary:** Given eine Config mit klassischen Namen `core`/`ports`/`adapters` **ohne** `role`, when `a-check` läuft, then identisches Verhalten wie 0.2.0 (inkl. konstrukt-basierter `port-impurity` und Intra-`adapters`-Unterscheidung).
- **Negative:** Given (a) ein `role: domain`-Layer importiert einen `role: adapter`-Layer **oder** (b) ein `role: port`-Layer mit fremdem Namen (mit deklarierten `forbidden_constructs`) enthält ein verbotenes Konstrukt, when `a-check` läuft, then ein Befund (a) `core-impurity` bzw. (b) `port-impurity` und Exit-Code 1.

**Out-of-Scope:** `driving`/`driven`-Port-Subtypen; die Rolle `app` ist in [AC-FA-RULE-007](#ac-fa-rule-007--rolle-app-und-strenge-domain) ergänzt.

### AC-FA-RULE-007 — Rolle `app` und strenge `domain`

**Erweitert:** [AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) (Rollen-Menge um `app`). **Schärft:** [AC-FA-RULE-001](#ac-fa-rule-001--kern-reinheit-regel-core-impurity) (`core-impurity`).

**Beschreibung:** Das Rollen-Modell aus [AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) wird um die Rolle `app` (Application-/Use-Case-Schicht) erweitert; die Rolle `domain` wird verschärft. Rollen-Menge: {`domain`, `app`, `port`, `adapter`}. Die Namens-Inferenz ergänzt `application`→`app` und `app`→`app`; eine explizite `role:` behält Vorrang.

- **Rolle `app`:** darf `domain` **und** `port` importieren (Use-Cases orchestrieren über Ports), aber **keine** Adapter-/Tech-Typen — Verstoß ⇒ Befund `app-impurity` (neu). Die Schicht-**Richtung** (`app → domain`, `app → port`) bleibt kanten-geregelt (`wrong-direction`); die **Reinheit** ist **kategorisch**.
- **Rolle `domain` (verschärft):** die innerste Schicht ist die strengste — ein Import auf eine `app`-, `port`- oder `adapter`-Schicht **oder** ein `tech`-Muster ist `core-impurity`, **kategorisch** (auch bei deklarierter Kante). Rollenlose Ziel-Schichten bleiben kanten-geregelt. Bisher war `domain → port` nur kanten-geregelt; jetzt gilt die harte Invariante „Domäne kennt keine Ports".

Rollen-Mapping (Ergänzung): `app`→`app-impurity`. Befund-**Namen** der übrigen Regeln bleiben unverändert.

**Akzeptanzkriterien:**

- **Happy:** Given eine `role: app`-Schicht mit deklarierten Kanten `app → domain` und `app → port`, when sie eine `domain`- und eine `port`-Schicht importiert, then kein Befund.
- **Negative (app):** Given eine `role: app`-Schicht, when sie eine `adapter`-Schicht **oder** ein `tech`-Muster importiert (auch bei deklarierter Kante), then ein Befund (`app-impurity`) und Exit-Code 1.
- **Negative (domain):** Given eine `role: domain`-Schicht, when sie eine `port`- (oder `app`-/`adapter`-)Schicht importiert (auch bei deklarierter Kante), then ein Befund (`core-impurity`) und Exit-Code 1.
- **Boundary:** Given eine Config ohne `role:` und ohne Layer `application`/`app` (klassisch `core`/`ports`/`adapters`), when `a-check` läuft, then identisches Verhalten wie 0.4.0.

**Out-of-Scope:** feinere `app`-interne Struktur; die `driving`/`driven`-**Richtung** als orthogonales Attribut (kein Port-Subtyp) liefert [AC-FA-RULE-008](#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch).

### AC-FA-RULE-008 — Richtungs-Dimension (Regel `port-direction-mismatch`)

<a id="ac-fa-rule-008"></a><a id="ac-fa-rule-008--driving-driven-port-richtung-regel-port-direction-mismatch"></a>

**Verfeinert:** [AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) um eine **orthogonale** Richtungs-Dimension (`direction`).

**Beschreibung:** Eine `port`- oder `adapter`-Schicht trägt optional eine Richtung
`direction`. **Das Vokabular richtet sich nach der Rolle**, weil die beiden Seiten
verschiedene Dinge benennen:

- an `role: port` gilt `direction` ∈ {`inbound`, `outbound`} — die Richtung, in der die
  Schnittstelle steht: `inbound` = eingehend (Use-Case-Schnittstelle, von außen aufgerufen),
  `outbound` = ausgehend (vom Kern/App definiert, nach außen implementiert);
- an `role: adapter` gilt `direction` ∈ {`driving`, `driven`} — die Rolle im Betrieb:
  `driving` = treibend (ruft die Anwendung), `driven` = getrieben (wird von ihr gerufen).

Ein Port *treibt* nichts; er wird benutzt. Ein Adapter ist nicht *eingehend*; er treibt oder
wird getrieben. Die falsche Vokabel an einer Rolle ist ein **Konfigurationsfehler**
([AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml), Exit-Code 2) und keine
akzeptierte Schreibvariante.

**Eine Richtung an einer Schicht ohne Port-/Adapter-Rolle ist ebenfalls ein Fehler** —
auch die effektive Rolle aus der Namens-Inferenz zählt. Welches der beiden Vokabulare
dort gälte, ist unbeantwortbar, und eine Richtung, die **keine** Regel liest, ist eine
Zusage ins Leere. Bis 0.24.0 lud sie stillschweigend.

Die Richtung ist **orthogonal** zur Rolle: die Reinheits-Regeln
(`core-impurity`/`app-impurity`/`port-impurity`/`lateral-adapter`) bleiben rollen-basiert
unverändert. Regel `port-direction-mismatch`: ein `role: adapter` mit Richtung X, der eine
`role: port`-Schicht mit Richtung Y importiert, ist ein Befund, wenn X und Y **nicht das Paar
bilden** — `driving` gehört zu `inbound`, `driven` zu `outbound`; beide müssen gesetzt sein.
Ein treibender Adapter spricht nur eingehende Ports, ein getriebener nur ausgehende. Der Befund
ist **kategorisch** — `edges`/`allow` heben ihn nicht auf, wie bei `lateral-adapter`; nur
`composition_root` befreit. Schichten **ohne** `direction` unterliegen der Regel **nicht**. Die
`app`-Schicht ist richtungs-agnostisch (nutzt `outbound`-Ports, implementiert `inbound`-Ports)
und wird nicht erfasst. Befund-**Namen** der übrigen Regeln bleiben unverändert.

**Akzeptanzkriterien:**

- **Happy:** Given ein `role: adapter`, `direction: driving`, when er eine `role: port`, `direction: inbound`-Schicht importiert, then kein Befund — das ist das Paar.
- **Boundary:** Given Schichten **ohne** `direction`, when `a-check` läuft, then identisches Verhalten wie ohne die Dimension; die Regel ist opt-in und inert.
- **Negative:** Given ein `role: adapter`, `direction: driving`, when er eine `role: port`, `direction: outbound`-Schicht importiert, then ein Befund (`port-direction-mismatch`) und Exit-Code 1 — auch mit deklarierter `allow`-Kante, denn die Richtung ist kategorisch.
- **Negative (Vokabel):** Given `role: port` mit `direction: driving` **oder** `role: adapter` mit `direction: inbound`, when `a-check` läuft, then Exit-Code 2 mit einer Meldung, die Schicht, den ungültigen Wert **und** die für diese Rolle gültige Menge nennt.

**Out-of-Scope:** Auto-Inferenz der Richtung aus Namen/Pfad; Richtungs-Regeln zwischen Ports untereinander.

### AC-FA-RULE-009 — Slice-Isolation (Regel `lateral-slice`)

**Verfeinert:** [AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung) um die
**Isolation von Use-Case-Slices** innerhalb der `app`-Rolle (Vertical-Slice-Architektur).

**Beschreibung:** Innerhalb der `app`-Rolle bildet jede über ein **eigenes Schicht-Glob** deklarierte
Use-Case-Slice eine Isolationseinheit. Eine `app`-Datei, die eine **andere** Slice **derselben
`app`-Schicht** importiert (ein `app`-Ziel, das über ein *anderes* `app`-Glob **derselben Schicht**
auflöst), ist ein Befund `lateral-slice`. **Kategorisch innerhalb der Schicht** — `edges`/`allow` heben
nicht auf (wie [`lateral-adapter`](#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter)
für Adapter); nur `composition_root` befreit. **Getrennte `app`-Schichten** (verschiedene Layer, z. B.
`services` und `services_geo`) sind dagegen **edge-regiert** — ein Import zwischen ihnen ist `wrong-direction`
oder per Kante erlaubt, **nicht** `lateral-slice` (klassisch-hexagonale Sub-Services bleiben legitim).
Use-Case-Slices teilen fachliche Verträge über **Ports**, nicht über direkten Slice-zu-Slice-Code. Trägt die `app`-Rolle **nur ein** Glob (keine per-Slice-Trennung),
unterliegt sie der Regel **nicht** — Slice-Isolation ist opt-in über per-Slice-Globs
(rückwärtskompatibel). Damit ein `app`-Ziel überhaupt als Slice auflöst, muss sein Glob als
**Import-Ziel auflösbar** sein (literales Präfix); die Grenze der Ziel-Auflösung ist
[AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze).

**Akzeptanzkriterien:**

- **Happy:** Given zwei Slices mit je eigenem `app`-Glob und **keinen** gegenseitigen Importen, when `a-check` läuft, then kein Befund.
- **Boundary:** Given eine `app`-Rolle mit **einem einzigen** Glob (keine per-Slice-Trennung), when `a-check` läuft, then **kein** `lateral-slice` (identisch zum Vor-Verhalten).
- **Negative:** Given eine `app`-Datei in Slice A, die ein Symbol aus Slice B importiert, when `a-check` läuft, then ein Befund (`lateral-slice`) und Exit-Code 1.
- **Negative (kategorisch):** Given denselben Cross-Slice-Import **und eine deklarierte `allow`-Kante**, when `a-check` läuft, then **dennoch** ein Befund (`lateral-slice`) — nicht über `edges`/`allow` aufhebbar.

**Out-of-Scope:** geteilter `app`-Code zwischen Slices (analog `adapter_sink` ein künftiges `app_sink`); Slice-Isolation für andere Rollen als `app` (Adapter deckt `lateral-adapter`); automatische Slice-Erkennung ohne per-Slice-Glob.

### AC-FA-RULE-010 — Port-Lokalität (Regel `port-locality`)

**Verfeinert:** [AC-FA-RULE-004](#ac-fa-rule-004--port-disziplin-regel-port-impurity) um die
**Lokalitäts-/Sichtbarkeits-Ebene** eines Ports (HexSlice „so lokal wie möglich, so gemeinsam wie nötig").

**Beschreibung:** Ein Port hat ein **Scope-Verzeichnis**, das sich aus seiner Lage ergibt — der
Verzeichnis-Teilbaum, der seinen Port-Ordner besitzt: **use-case-lokal ⊂ business-area ⊂ app-weit**.
Eine `app`-Datei, die einen Port importiert, dessen Scope-Verzeichnis sie **nicht enthält** (die
importierende Datei liegt **außerhalb** des Port-Scope), ist ein Befund `port-locality`. Die Regel
greift **nur für im Application-Baum geschachtelte Ports** — der Port-Scope muss Vorfahr einer
`app`-Slice sein (HexSlice: `ports/` liegt *innerhalb* der Slice/Business-Area). Liegt der Port als
**Geschwister** der `app`-Schicht (klassisches Hexagonal, `hexagon/ports/**` neben `hexagon/services/**`),
gibt es keine per-Slice-Lokalität und die Regel bleibt **inert**. **Kategorisch** — `edges`/`allow` heben
nicht auf; nur `composition_root` befreit. Erfasst werden **nur `app`-Importeure**;
ein Adapter, der einen Port **implementiert** (Implementierungs-Beziehung, richtungs-/edge-regiert,
[AC-FA-RULE-008](#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch)), ist
**nicht** erfasst. Der Scope ist **pfad-abgeleitet** (keine Deklaration); die Ableitung setzt einen als
Import-Ziel auflösbaren Port-Glob voraus (literales Präfix,
[AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).

**Akzeptanzkriterien:**

- **Happy:** Given eine `app`-Datei, die ihren **eigenen** slice-lokalen Port und einen **business-area**-Port importiert, in deren Scope sie liegt, when `a-check` läuft, then kein Befund.
- **Boundary:** Given einen **app-weiten** Port (Scope = die App-Wurzel), when eine beliebige `app`-Datei ihn importiert, then kein Befund.
- **Negative:** Given eine `app`-Datei in Slice A, die den **slice-lokalen** Port einer **fremden** Slice B importiert, when `a-check` läuft, then ein Befund (`port-locality`) und Exit-Code 1.

**Out-of-Scope:** Port-Lokalität für **Adapter**-Importeure (Implementierungs-Beziehung); eine erzwungene explizite Scope-Deklaration in der Config (der Scope ist pfad-abgeleitet); Lokalität über Business-Area-Grenzen als eigene Ebene.

### AC-FA-RULE-011 — Konstrukt-Monopol (Regel `construct-leak`)

**Verallgemeinert:** die Scoping-Mechanik von
[AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak) (`tech`) von **extrahierten
Import-Symbolen** auf **Roh-Quelltext**. **Abgrenzung:** die schichtgebundenen
`forbidden_constructs` aus [AC-FA-RULE-004](#ac-fa-rule-004--port-disziplin-regel-port-impurity) und
[AC-FA-RULE-014](#ac-fa-rule-014) (Befund `port-impurity` bzw. `forbidden-construct`) sind ein anderer
Geltungsbereich (Schicht statt Zone) mit anderem Befund.

**Beschreibung:** Ein optionaler `constructs`-Block deklariert Roh-Text-Muster, die **nur** in
der/den ihnen zugeordneten **Zone(n)** vorkommen dürfen; jedes Vorkommen außerhalb ist ein Befund
`construct-leak` (Datei, Zeile, Muster, erlaubte Zone[n]) und Exit-Code 1. Bei einem Eintrag mit
`match: regex` nennt die Meldung zusätzlich den **getroffenen Text** — den ersten Treffer der Regex in der
Zeile, der Zeile, gegen die abgeglichen wurde (ohne Kommentare, mit `strings: ignore` auch ohne die ausgeblendeten
Zeichenketten); ein leerer Treffer entfällt. Bei `match: substring` ist er das Muster selbst und steht
nicht noch einmal da. Damit werden
Konstrukte prüfbar, die **keine Import-Zeile** sind und die die Import-Extraktion darum
grundsätzlich nicht sieht — etwa ein Funktionsaufruf (`dlopen(`), der über einen transitiven
Header oder einen lokalen Prototyp ohne eigenen Include auskommt. Die Zone wird wie bei
[AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak) deklariert: `adapter` als
nicht-leerer Pfad **oder** Pfad-**Liste** (das Muster ist in **jeder** gelisteten Zone erlaubt),
`match: substring` (Default) **oder** `regex` (RE2), `composition_root: allow` (Default) oder
`forbid` je Eintrag. Die Prüfung ist **scan-weit**: sie gilt für **jede** gescannte Datei — auch
für Dateien, die in **keinem** `layers`-Glob liegen —, während `exclude` wie bisher **vor** dem
Scan greift; die Composition Root ist ausgenommen, sofern der Eintrag nicht `composition_root:
forbid` deklariert. Gematcht wird auf **derselben Quell-Vorbereitung** wie `forbidden_constructs` — keine eigene, außer mit `strings: ignore` (unten):
in den **C-Syntax-Sprachen** ist sie kommentar-bereinigt, ein Treffer allein in einem Kommentar
ist dort **kein** Befund (eine bewusste, ausgewiesene Divergenz zu einer `grep`-Referenz, die
Kommentare mitsieht). **Python** wird bewusst nicht C-gestrippt
([AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)); dort meldet
auch ein Treffer im `#`-Kommentar — ausgewiesene Grenze
([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)), weil ein `#`-Strip ein `#` im
String-Literal mitverschlucken und einen echten Treffer **verbergen** würde (False-Green wiegt
schwerer als Falsch-Rot). Text-Heuristik, kein Parser: Treffer in String-Literalen bleiben die
dokumentierte Grenze ([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)) — außer mit
dem optionalen Schalter **`strings: ignore`** je Eintrag (Default `match`): dann wird in
**Kotlin**- und **Go**-Dateien jede Zeichenkette und jedes Zeichen-Literal samt Anführungszeichen vor
dem Abgleich ausgeblendet (Zeilen bleiben erhalten); in Kotlin bleiben Vorlagen-Ausdrücke (`${…}`,
`$name`) Code, eine Zeichenkette in ihnen ist wieder eine Zeichenkette; in Go ist auch ein Import-Pfad
eine Zeichenkette. Für diesen Eintrag ist die
Quell-Vorbereitung damit eine eigene. In jeder anderen Sprache und in einer Kotlin- oder Go-Datei,
die sich nicht in Zeichenketten zerlegen lässt, wirkt der Schalter nicht: jeder Treffer, der ein
Befund wird, bleibt es, und ein eigener Hinweis nennt ihn mit dem Grund.

**Akzeptanzkriterien:**

- **Happy:** Given ein `constructs`-Eintrag (Muster `dlopen`, Zone `adapters/plugin`), when eine Datei in `adapters/io` das Muster enthält, then ein Befund (`construct-leak`) mit Datei, Zeile, Muster und erlaubter Zone und Exit-Code 1; eine Datei **in** der Zone bleibt befundfrei.
- **Boundary (schichtlose Datei):** Given eine Datei, die einem `languages`-Glob, aber **keinem** `layers`-Glob entspricht, when sie das Muster außerhalb der Zone enthält, then ein Befund — die Roh-Text-Prüfung ist scan-weit, nicht layer-gebunden.
- **Boundary (Composition Root):** Given das Muster in der deklarierten Composition Root, when der Eintrag `composition_root: forbid` trägt, then ein Befund; mit dem Default `allow` **kein** Befund.
- **Boundary (Kommentar):** Given ein Treffer, der ausschließlich in einem Kommentar einer **C-Syntax-Sprache** (`//`, `/* */`) steht, when `a-check` läuft, then **kein** Befund (deklarierte Divergenz zur `grep`-Referenz); Given denselben Treffer in einem **Python-`#`-Kommentar**, then ein Befund — Python wird nicht C-gestrippt, die Grenze wird ausgewiesen ([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)).
- **Negative:** Given ein Eintrag mit leerem/fehlendem `pattern` oder `adapter`, unbekanntem `match`-/`composition_root`-Wert oder einer als Regex nicht kompilierbaren `pattern`, when `a-check` lädt, then Exit-Code 2 (fail-closed, Muster der 0.14.0-Härtung von [AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak)).
- **Happy (Treffer-Text):** Given `constructs: [{pattern: 'java\.sql\.[A-Za-z]+', match: regex, adapter: persistence}]` und in `domain/…/Row.kt` die Zeile `fun read(rs: java.sql.ResultSet)`, when `a-check` läuft, then ein Befund `construct-leak` an dieser Zeile, dessen Meldung neben dem Muster den Text `java.sql.ResultSet` nennt, und Exit-Code 1.
- **Boundary (Treffer-Text):** Given eine Zeile mit zwei Treffern des Musters (`java.sql.Connection` und `java.sql.ResultSet`), when `a-check` läuft, then nennt der **eine** Befund den ersten, am weitesten links; given zwei Einträge, die dieselbe Zeile treffen, then zwei Befunde mit je ihrem eigenen Treffer. Given `match: substring` (Standard) oder einen Regex-Eintrag, dessen Treffer leer ist, then ist die Meldung byte-gleich zu der vor dieser Anforderung.
- **Happy (`strings: ignore`):** Given ein Eintrag (`pattern: 'java\.sql\.[A-Za-z]+'`, `match: regex`, Zone `persistence`, `strings: ignore`) und in `domain/…/Hinweis.kt` die Zeilen `// java.sql.Connection im Kommentar` und `val text = "Bitte nicht java.sql.Connection verwenden"`, when `a-check` läuft, then kein Befund; given zusätzlich `val c: java.sql.Connection? = null`, then genau ein Befund an dieser Zeile.
- **Boundary (Vorlage):** Given `strings: ignore` und `"${java.sql.Connection::class.simpleName} fehlt"`, when `a-check` läuft, then ein Befund — der Vorlagen-Ausdruck ist Code; given `"${f("java.sql.Connection")}"`, then kein Befund — die Zeichenkette in der Vorlage ist wieder eine; given ein mehrzeiliger Rohstring (`"""…"""`) mit dem Muster, then kein Befund, und Befunde nach ihm tragen ihre richtige Zeile.
- **Happy (Go):** Given `strings: ignore` und in einer Go-Datei `` msg := `java.sql.Connection` `` sowie `s := "java.sql.Connection"`, when `a-check` läuft, then kein Befund.
- **Boundary (nicht erkannt):** Given `strings: ignore` und das Muster in einer Zeichenkette einer **Java**-Datei oder einer Kotlin- oder Go-Datei mit einer offenen Zeichenkette, when `a-check` läuft, then ein Befund und eine Zeile im Hinweis, die Datei, Zeile und Grund nennt; der Exit-Code ist 1 wie ohne Schalter.
- **Boundary (ohne Schalter):** Given eine Konfiguration ohne `strings`, when `a-check` läuft, then ist die Ausgabe byte-gleich zu der vor dieser Anforderung.
- **Negative (`strings`):** Given ein `constructs`-Eintrag mit `strings` außerhalb `{match, ignore}`, when `a-check` lädt, then Exit-Code 2.
- **Boundary (Treffer-Text mit `strings: ignore`):** Given `strings: ignore` und `val m = "java.sql.Connection"; val c: java.sql.ResultSet`, when `a-check` läuft, then nennt der Befund `java.sql.ResultSet` — der Treffer stammt aus der Zeile ohne die Zeichenkette.
- **Determinismus:** Given zwei `constructs`-Muster, die **dieselbe Zeile** derselben Datei treffen und beide außerhalb ihrer Zone liegen, when `a-check` läuft, then zwei Befunde in stabiler, byte-identisch reproduzierbarer Reihenfolge ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** den Treffer als eigenes Feld eines Berichts (dafür [AC-FA-CLI-005](#ac-fa-cli-005)); eine Kürzung langer Treffer; kein Parser — String-Literale bleiben Text-Heuristik ([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)), außer dem Schalter `strings: ignore` für Kotlin und Go; das Ausblenden von Zeichenketten in einer anderen Sprache (jede braucht eine eigene Zerlegung: Textblöcke, Verbatim, Rohstrings mit Begrenzern, Lifetimes); `strings` an `forbidden_constructs` oder `shapes`; keine RE2-fremden Features (Lookaround/Backreferences); keine Auto-Inferenz von Zonen; ein **Verbot je Schicht** (Muster in bestimmten Schichten verboten, anderswo egal) und eine fail-closed **Import-Allowlist** je Schicht — beide regelt [AC-FA-RULE-014](#ac-fa-rule-014); eine eigene **Graph-Kante** für `constructs` ([AC-FA-CLI-002](#ac-fa-cli-002--architektur-graph-ausgabe) zeigt Nicht-Kanten-Semantik als Legende, nicht als Verbindung).

### AC-FA-RULE-012 — Sollform je Datei (Regel `shapes`)

<a id="ac-fa-rule-012"></a>

**Umkehrung** der Beweislast von
[AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak): dort ist eine
aufgeschriebene Form **nur in einer Zone erlaubt**, alles andere ungeprüft; hier ist in einer
benannten Datei **nur die aufgeschriebene Liste erlaubt**, und alles Unbekannte ist ein Befund
(fail-safe). Anlass sind Build-Manifeste (Leitfall: `build.gradle.kts` eines Fachkern-Moduls),
deren Werkzeug viele gleichwertige Schreibweisen kennt, eine Abhängigkeit oder ein Plugin
einzutragen — eine Verbotsliste solcher Formen wird nie vollständig.

**Beschreibung:** Ein optionaler `shapes`-Block deklariert je Eintrag eine Datei-Menge
(`files`, Globs relativ zur Scan-Wurzel), einen **Dialekt** (`dialect`) und einen **Modus**
(`mode`). Jede Datei der Menge wird je Dialekt **normalisiert** — Kommentare entfernt,
Zeichenketten unverändert, Leerraum außerhalb von Zeichenketten gefaltet, auch über
Zeilenumbrüche hinweg — und in **Anweisungen auf oberster Ebene** zerlegt; ein Block zählt mit
seinem gesamten Inhalt als **eine** Anweisung und wird als Ganzes verglichen. Zwei Modi:

- `mode: allow-statements` — jede Anweisung muss einem Eintrag der Liste `allow` entsprechen
  (literal nach derselben Normalisierung, oder `match: regex` über die **ganze** Anweisung);
  Reihenfolge und Wiederholung sind gleichgültig. Jede andere Anweisung ist ein Befund
  `shape-unlisted`. Mit `unused: fail` ist zusätzlich jeder `allow`-Eintrag, der in **keiner**
  Datei des Eintrags trifft, ein Befund `shape-unused`.
- `mode: exact` — die normalisierte Datei muss Anweisung für Anweisung gleich der
  normalisierten **Sollform-Datei** `expect` sein; die **erste** Abweichung (anders, zusätzlich
  oder fehlend) ist ein Befund `shape-differs`.

Jeder Befund nennt Datei, die Zeile, an der die Anweisung im Original beginnt, die Befundklasse
und eine Meldung mit der normalisierten Anweisung (`shape-differs` nennt dazu die erwartete
Sollform-Anweisung; `shape-unused` nennt stattdessen die Konfigurationsdatei und den Eintrag dort); ≥ 1 Befund ⇒ Exit-Code 1. Die Regel ist **unabhängig** von
`layers` und `languages`: sie greift auch für Dateien, die keiner Schicht und keiner Sprache
angehören. Unterstützt sind drei **benannte** Dialekte mit fest im Werkzeug verankerter, aus der
jeweiligen Grammatik abgeleiteter Lexik: **`kotlin`** (`*.kt`, `*.kts`; Anweisung auf oberster
Ebene), **`gomod`** (`go.mod`; Anweisung = Direktive, ein Block `verb ( … )` mit seinen Zeilen ist
eine Anweisung) und **`json`** (z. B. `package.json`; Anweisung = **Mitglied des Wurzel-Objekts**
mit Schlüssel und ganzem Wert). Die **Meldung** jedes Befunds ist einzeilig und umkehrbar
geschrieben (Backslash, Zeilenende und Wagenrücklauf maskiert); verglichen wird unverändert. **Fail-closed (Exit 2):**
ein `files`-Glob, der keine Datei trifft; eine Datei, die zugleich von `exclude` ausgenommen ist
(Widerspruch in der Konfiguration); ein unbekannter `dialect` oder `mode`; ein leeres `files`
oder ein leeres `allow` bei `allow-statements`; `allow` bei `exact` oder `expect` bei
`allow-statements`; eine fehlende `expect`-Datei; ein `allow`-Eintrag, dessen Regex nicht
kompiliert; und **jede Datei, die sich nicht zerlegen lässt** (offene Klammer, Zeichenkette oder
Kommentar; schließende Klammer ohne Gegenstück) — eine solche Datei wird nie still grün.

**Akzeptanzkriterien:**

- **Happy:** Given ein `shapes`-Eintrag `{files: [mod/build.gradle.kts], dialect: kotlin, mode: allow-statements}` mit den erlaubten Anweisungen `plugins{kotlin("jvm")}`, `kotlin{jvmToolchain(25)}` und `dependencies{testImplementation(kotlin("test"))}`, when die Datei genau diese drei Anweisungen enthält — mit zusätzlichem Leerraum, Zeilenumbrüchen und Kommentaren an beliebiger Stelle —, then kein Befund und Exit-Code 0.
- **Boundary:** *(versteckte Anweisung)* Given dieselbe Konfiguration, when die Datei zusätzlich **eine** der folgenden Formen enthält — eine weitere Anweisung auf oberster Ebene; eine weitere Anweisung **in** einem erlaubten Block; `plugins` mit Zeilenumbruch vor `{` und einem weiteren Plugin; `compileClasspath += files(…)`; `add("x", run { … })`; eine Anweisung, die in einem Kommentar zu beginnen scheint und im Code fortgesetzt wird —, then je Form ein Befund `shape-unlisted` mit Datei und Zeile und Exit-Code 1.
- **Boundary (Kommentar und Zeichenkette):** Given ein Muster, das eine Abhängigkeit einträgt, steht **nur** in einem Kommentar oder **nur** innerhalb einer Zeichenkette einer erlaubten Anweisung, when `a-check` läuft, then kein Befund für das Muster selbst — der Kommentar fällt bei der Normalisierung weg, die Zeichenkette ist Teil der erlaubten Anweisung.
- **Boundary (`exact`):** Given `mode: exact` mit einer Sollform-Datei, when die geprüfte Datei sich nur in Leerraum, Zeilenumbrüchen und Kommentaren unterscheidet, then kein Befund; when eine Anweisung anders, zusätzlich oder fehlend ist, then genau ein Befund `shape-differs` mit der **ersten** Abweichung und Exit-Code 1.
- **Boundary (`unused`):** Given `unused: fail` und ein `allow`-Eintrag, der in keiner Datei des Eintrags trifft, when `a-check` läuft, then ein Befund `shape-unused`; ohne `unused: fail` kein Befund für denselben Eintrag.
- **Boundary (`gomod`):** Given `dialect: gomod` und eine Liste, die `module`, `go` und einen `require`-Block mit genau den vorhandenen Abhängigkeiten erlaubt, when ein `go.mod` sich nur in Leerraum **innerhalb** von Zeilen, Zeilen-Kommentaren (`// indirect`) und Einrückung unterscheidet, then kein Befund (Zeilenumbrüche trennen in `go.mod` Anweisungen und zählen darum nicht als bloße Formatierung); when der `require`-Block eine **zusätzliche** Zeile oder die Datei eine zusätzliche `replace`-Direktive enthält, then je ein Befund `shape-unlisted`.
- **Boundary (`json`):** Given `dialect: json` und eine Liste, die die Mitglieder eines `package.json` (`"name"`, `"dependencies"`, …) erlaubt, when sich nur Leerraum und Einrückung unterscheiden, then kein Befund; when `dependencies` einen **zusätzlichen** Eintrag oder das Wurzel-Objekt ein zusätzliches Mitglied (`"scripts"` mit `postinstall`) enthält, then je ein Befund `shape-unlisted`; when die Wurzel kein Objekt ist, then Exit-Code 2.
- **Negative:** Given eine fehlende Datei (Glob ohne Treffer), ein unbekannter Schlüssel im Eintrag, ein unbekannter `dialect`, eine Datei mit offenem Block oder offener Zeichenkette, eine fehlende `expect`-Datei **oder** eine Datei, die `shapes` nennt und `exclude` ausnimmt, when `a-check` lädt bzw. läuft, then Exit-Code 2 — nie ein stilles Grün.
- **Determinismus:** Given mehrere Befunde in einer oder mehreren Dateien, when `a-check` zweimal auf demselben Stand läuft, then byte-identische Ausgabe in der Form `pfad:zeile: <klasse>: <meldung>` ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** Auflösung von Abhängigkeitsgraphen und Aufruf eines Build-Werkzeugs — was ein
erlaubtes Plugin selbst einträgt, bleibt außerhalb und gehört in eine Prüfung im Build
([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); die **Semantik** des Dialekts —
geprüft wird Text nach Normalisierung, nicht, was das Werkzeug daraus macht (bei `gomod` etwa
keine Versions-Auflösung, kein `go.sum`, bei `json` kein Lockfile, keine Paketmanager-Logik); eine
vom Konsumenten **konfigurierbare** Lexik (Kommentar-, Zeichenketten-, Trennzeichen) und weitere
Formate als die drei benannten — XML (`pom.xml`) und TOML (`Cargo.toml`, `pyproject.toml`) eingeschlossen;
eine Zerlegung von JSON unterhalb der Wurzel-Mitglieder; ein Ausschluss von Literal-Klassen aus dem
Vergleich (etwa Versions-Literale) — den Zweck deckt ein `allow`-Eintrag mit `match: regex`, dessen Zeichenketten-Inhalt als Klasse ohne Begrenzer geschrieben ist (ein `.*` überspannt auch Code — ausgewiesene Grenze); ein
vollständiger Diff aller Abweichungen bei `exact` (gemeldet wird die erste); ein Warn-Level für
`shape-unused` (a-check kennt keines); eine Graph-Kante für `shapes`
([AC-FA-CLI-002](#ac-fa-cli-002--architektur-graph-ausgabe)); die fail-closed Import-Allowlist je
Schicht (eigener, weiterhin gated Faden aus
[AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)).

### AC-FA-RULE-013 — Zyklen zwischen Schichten (Regel `cycle`)

<a id="ac-fa-rule-013"></a>

**Ergänzt:** [AC-FA-RULE-005](#ac-fa-rule-005--schicht-richtung-regel-wrong-direction). Die
Schicht-Richtung prüft jede Kante einzeln gegen `edges`; erlaubt die Konfiguration beide Richtungen
zwischen zwei Schichten — aus Versehen oder weil eine `allow`-Sonderkante die Rückrichtung öffnet —,
ist ein Zyklus zwischen ihnen mit keiner einzelnen Kante falsch und bleibt unbemerkt.

**Beschreibung:** Mit dem optionalen Schlüssel `cycles: fail` prüft a-check den Graphen der
**beobachteten** Schicht-Kanten auf Zyklen: jede Kante von der Schicht einer gescannten Datei zur
Schicht ihres Ziels — aus Importen und, mit `build_edges`
([AC-FA-EXTRACT-002](#ac-fa-extract-002)), aus Build-Dateien —, gleich ob sie erlaubt ist oder einen
anderen Befund trägt. Nicht dazu zählen Kanten innerhalb einer Schicht, Kanten aus Dateien ohne
Schicht und aus `composition_root`. Jede Gruppe von Schichten, die einander gegenseitig erreichen
(stark zusammenhängende Komponente mit mindestens zwei Schichten), ist **ein** Befund `cycle`: die
Meldung nennt einen Zyklus durch die Gruppe (`app -> billing -> app`), je Kante des Zyklus eine
Fundstelle (Datei und Zeile), und — wenn die Gruppe mehr Schichten hat als der genannte Zyklus — alle
Schichten der Gruppe. Verortet ist der Befund an der Fundstelle der ersten Kante. Ohne den Schlüssel
gibt es die Regel nicht. Unabhängig davon nennt `--print-graph` auf stderr einen Zyklus, den schon
die **konfigurierten** Kanten (`edges` und `allow`) bilden; der Exit-Code bleibt 0.

**Akzeptanzkriterien:**

- **Happy:** Given Schichten `app` und `billing` (beide Rolle `app`), die Kanten `app → billing` und
  `billing → app` erlaubt, `cycles: fail`, und `app/…/Pricing.kt` importiert `billing.Invoice`,
  `billing/…/Invoice.kt` importiert `app.PlaceOrder`, when `a-check` läuft, then genau ein Befund
  `cycle`, der `app -> billing -> app` mit beiden Fundstellen nennt, und Exit-Code 1.
- **Boundary:** *(azyklisch, ohne Schalter)* Given dieselben Schichten, aber nur `app → billing`
  importiert, when `a-check` läuft, then kein Befund `cycle`; given der zyklische Baum ohne
  `cycles: fail`, then ist die Ausgabe byte-gleich zu einer Version ohne diese Anforderung.
- **Boundary (Gruppe, Build-Kanten):** Given drei Schichten `a → b → c → a`, when `a-check` läuft,
  then **ein** Befund für die Gruppe, nicht drei; given eine der Kanten nur als Projektkante in einer
  `build.gradle.kts` mit `build_edges`, then zählt sie mit.
- **Boundary (`--print-graph`):** Given `edges` mit `app → billing` und `billing → app`, when
  `a-check --print-graph` läuft, then steht auf stderr ein Hinweis mit dem Zyklus, stdout ist der
  unveränderte Graph, Exit-Code 0.
- **Negative:** Given `cycles` mit einem anderen Wert als `fail`, when `a-check` lädt, then Exit-Code
  **2**.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)) — der genannte Zyklus und seine Fundstellen
  hängen nicht von der Reihenfolge der Dateien ab.

**Out-of-Scope:** Zyklen zwischen Paketen oder Dateien innerhalb einer Schicht (eine andere
Granularität); ein Befund je Kante oder je elementarem Zyklus (eine Gruppe kann viele haben — gemeldet
wird die Gruppe); Zyklen über Kanten, die a-check nicht beurteilt (repo-externe Ziele, Heuristik-Grenze,
[AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); eine Darstellung beobachteter Kanten in
`--print-graph` (er zeigt die Konfiguration, nicht den Code).

### AC-FA-RULE-014 — Listen je Schicht (Regeln `forbidden-construct`, `import-unlisted`)

<a id="ac-fa-rule-014"></a>

**Erweitert:** [AC-FA-RULE-004](#ac-fa-rule-004--port-disziplin-regel-port-impurity) um verbotene
Konstrukte an **jeder** Schicht, nicht nur an Ports, und ergänzt eine **Allowlist** der Importe je
Schicht. Anlass: ein Modul reiner Datentypen soll nur eine geschlossene Menge fremder Typen nutzen
(Standardtypen, keine Infrastruktur), und eine einzelne Schicht soll ein Muster verbieten können, ohne
dass `constructs` ([AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)) alle
übrigen Zonen aufzählen muss.

**Beschreibung:** Zwei optionale Listen je Schicht.

1. **`forbidden_constructs`** (Schicht → verbotene Text-Muster) wirkt an jeder Schicht. An einer
   Schicht mit effektiver Rolle `port` heißt der Befund wie bisher `port-impurity`; an jeder anderen
   Schicht `forbidden-construct`. Gematcht wird wie bisher (Teilstring auf der vorbereiteten Quelle),
   gemeldet wie bisher **ein** Befund je Muster und Datei, an der ersten Zeile mit Treffer; eine Datei
   unter `composition_root` ist ausgenommen. Fail-closed bleiben: unbekannte Schicht, leeres Muster,
   leere Liste (Exit 2).
2. **`allowed_imports`** (Schicht → erlaubte Einträge) macht jeden Import einer Datei dieser Schicht,
   dessen Ziel auf **keine** Schicht auflöst und den **kein** Eintrag trifft, zum Befund
   `import-unlisted`. Importe in eine Schicht des eigenen Baums regelt weiter die Schicht-Richtung —
   die Liste betrifft nur Import-Symbole der Quelldateien, die a-check als fremd sieht. Ein
   String-Eintrag trifft den Import **genau**; endet er auf `.`, `/` oder `:`, trifft er jeden Import,
   der mit ihm beginnt (`java.util.` trifft `java.util.UUID` und `java.util.concurrent.Executor`,
   `java.util` nur genau `java.util`). Ein Eintrag `{pattern: <RE2>, match: regex}` muss den ganzen
   Import treffen. Verglichen wird das Symbol, wie a-check es je Sprache extrahiert (Go- und
   C++-Pfad, Kotlin/Java-Name samt Klasse, bei Rust nur die Crate). Eine Datei unter
   `composition_root` ist ausgenommen; ein von `markers.ignore_symbols` gestrichenes Symbol erreicht
   die Liste nicht.

**Akzeptanzkriterien:**

- **Happy:** Given `forbidden_constructs: {app: ["java.sql."]}` an einer Schicht mit Rolle `app` und
  eine Datei dort mit `java.sql.Connection`, when `a-check` läuft, then ein Befund
  `forbidden-construct` und Exit-Code 1. Given `allowed_imports: {domain: ["java.util.", "java.time."]}`
  und in der Domäne ein Import `java.math.BigDecimal`, then ein Befund `import-unlisted`; ein Import
  `java.util.UUID` bleibt befundfrei.
- **Boundary:** *(eigene Schichten, Ports)* Given dieselbe Allowlist und ein Import der Domäne auf eine
  andere Schicht des Baums, when `a-check` läuft, then **kein** `import-unlisted` (die Richtung
  regelt [AC-FA-RULE-005](#ac-fa-rule-005--schicht-richtung-regel-wrong-direction)); given
  `forbidden_constructs` an einer Port-Schicht, then heißt der Befund weiter `port-impurity`.
- **Boundary (genau, Präfix, Regex):** Given die Einträge `path` und `java.util.` (Go bzw. Kotlin),
  when die Schicht `path/filepath` bzw. `java.utilities.X` importiert, then je ein Befund — ein Eintrag
  ohne Trenner am Ende trifft nur sich selbst; given `{pattern: 'kotlinx\.serialization\..*', match:
  regex}`, then trifft er `kotlinx.serialization.Serializable` und nicht `kotlinx.coroutines.Job`.
- **Boundary (ohne Listen):** Given eine heute gültige Konfiguration, when `a-check` läuft, then ist
  die Ausgabe byte-gleich — ein `forbidden_constructs`-Eintrag an einer Nicht-Port-Schicht war bisher
  Exit 2, kann also in keiner gültigen Konfiguration stehen.
- **Negative:** Given `allowed_imports` an einer unbekannten Schicht, mit leerer Liste, einem leeren
  Eintrag, einem Objekt-Eintrag ohne oder mit anderem `match` als `regex`, einem unbekannten Schlüssel
  im Objekt oder einer nicht kompilierbaren Regex, when `a-check` lädt,
  then Exit-Code **2**; dasselbe für `forbidden_constructs` an einer unbekannten Schicht, mit leerem
  Muster oder leerer Liste.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** eine Allowlist über Importe in eigene Schichten (das ist `edges`); Koordinaten aus
Build-Dateien ([AC-FA-EXTRACT-002](#ac-fa-extract-002) meldet sie nur über `tech`; eine geschlossene
Liste der Build-Abhängigkeiten eines Moduls leistet `shapes`, [AC-FA-RULE-012](#ac-fa-rule-012));
voll qualifizierte Namen ohne Import-Zeile (über sie entscheidet ihre eigene Anforderung); implizite
Importe einer Sprache (Kotlins `kotlin.*`, Javas `java.lang.*`) — sie stehen in keiner Import-Zeile;
ein Regex-`match` für `forbidden_constructs` (die Liste bleibt Teilstring); ein Umbenennen von
`port-impurity`. **Benannte Wirkung:** ein interner Import, den a-check wegen der Heuristik-Grenze
keiner Schicht zuordnen kann, gilt hier als fremd und meldet sichtbar `import-unlisted` — er wird
nicht still erlaubt.

### AC-FA-RULE-015 — Schnittstellen-Herkunft (Regel `implements`)

<a id="ac-fa-rule-015"></a>

**Ergänzt:** [AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung). Im
Hexagon ist eine Schnittstelle, die ein Adapter implementiert, ein Port und gehört in die
Port-Schicht. Liegt sie in der Anwendungsschicht, ist das ein Verstoß, auch wenn der Import selbst
erlaubt ist — a-check sieht heute nur den Import, nicht die Art der Nutzung.

**Beschreibung:** Ein optionaler Block `implements` listet Einträge
`{iface_layer: <schicht|rolle>, impl_layer: <schicht|rolle>}`: ein Wert trifft die Schicht dieses
Namens, und wenn keine Schicht so heißt, jede Schicht dieser effektiven Rolle. In **Kotlin**-Dateien liest a-check zu jeder Klassen-, `object`- und `enum`-Deklaration —
auch verschachtelt und als anonymes `object : X { … }` — ihre **Supertypen** (die Liste nach `:` bis zum Rumpf, bis `where` oder bis zu einem Zeilenende ohne Komma nach dem ersten Eintrag; Typargumente und Konstruktor-Argumente sind keine Supertypen) und zu jeder Deklaration die
**Art** (`interface`, auch `fun interface` und `sealed interface`, auch verschachtelt). Ein Supertyp
wird in Kotlins Reihenfolge aufgelöst: umschließende Deklarationen, der lokale Name eines Imports
(der Alias, wenn es einen gibt) für das erste Segment, dasselbe Paket, ein Stern-Import, zuletzt der
ausgeschriebene Name — ein passender Import und ein ausgeschriebener Name entscheiden auch dann, wenn
sie auf einen fremden Typ zeigen; ein
Supertyp, der so auf keine gescannte Schnittstelle führt, ist fremd und wird nicht beurteilt, und
einer, der auf Schnittstellen in verschiedenen Schichten führt, steht im Hinweis des
Kotlin-Textmodells. Ist er eine Schnittstelle, deren Datei in einer
Schicht liegt, die `iface_layer` trifft, und liegt die Klasse in einer Schicht, die `impl_layer`
trifft, ist das ein Befund `implements` an der Zeile der Klasse, der Klasse, Schnittstelle und beide
Schichten nennt. Ohne den Block gibt es die Regel nicht.

**Akzeptanzkriterien:**

- **Happy:** Given `implements: [{iface_layer: app, impl_layer: adapter}]`, `interface Clock` in
  `app/…/Clock.kt` und in `adapters/persistence/…/SystemClock.kt` `class SystemClock : Clock` mit
  Import `dev.example.app.Clock` und erlaubter Kante `persistence → app`, when `a-check` läuft,
  then ein Befund `implements` an der Zeile von `SystemClock` und Exit-Code 1.
- **Boundary:** *(Port, Klasse, fremd)* Given dieselbe Schnittstelle in der Port-Schicht, when
  `a-check` läuft, then kein Befund; given `abstract class Clock` statt `interface`, then kein Befund;
  given `class X : Exception()` ohne gescannte Deklaration, then kein Befund und kein Hinweis.
- **Boundary (Formen):** Given `class A<T> @Inject constructor(c: C) : Base(c), Clock by d,
  UseCase<Command, Port> where T : Any {`, über mehrere Zeilen verteilt, when `a-check` läuft, then
  sind `Base`, `Clock` und `UseCase` die Supertypen — ein Typargument ist keiner; given
  `class A : dev.example.app.Clock` ohne Import, then wird er über den ausgeschriebenen Namen
  aufgelöst; given ``class `A` : dev.example.`app`.Clock``, then dasselbe Ergebnis wie ohne Backticks.
- **Boundary (ohne Block):** Given eine Konfiguration ohne `implements`, when `a-check` läuft, then
  ist die Ausgabe byte-gleich.
- **Negative:** Given ein Eintrag ohne `iface_layer` oder `impl_layer`, mit einem Wert, der weder
  der Name einer Schicht noch die effektive Rolle einer Schicht ist, oder einem unbekannten Schlüssel,
  oder `implements`, ohne dass `languages` Kotlin scannt, when `a-check` lädt, then Exit-Code **2**.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** Java (aus demselben Grund wie bei
[AC-FA-EXTRACT-003](#ac-fa-extract-003)); „ruft auf", inferierte Typen und jede andere Typauflösung;
eine Schnittstelle, die eine andere erweitert (`interface A : B`) — gemeldet wird die Implementierung
durch eine Klasse; die SAM-Umwandlung einer `fun interface` (`Clock { … }` ist ein Ausdruck, keine
Deklaration mit Supertyp); Supertyp-Auflösung über Typ-Aliase; eine Kennung je Eintrag (sie gehört
zu einem eigenen Vorgang).

### AC-FA-RULE-016 — Abdeckung als Befund (Regeln `layer-unassigned`, `root-unmatched`)

<a id="ac-fa-rule-016"></a>

**Ergänzt:** [AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze). Eine gescannte Datei in
keiner Schicht steht im Abdeckungs-Hinweis, ändert aber den Exit-Code nicht; ein `roots`-Eintrag,
unter dem keine Datei liegt, ist vertippt, veraltet oder für ein Modul ohne Quelltext vorgemerkt —
bei mehreren Wurzeln bleibt ein Import, der nur über ihn auflösen würde, still extern. Ein Gate, das „jeder
Code liegt in einer Schicht" zusagen will, braucht beides als Befund — als Opt-in, damit kein
bestehendes grünes Gate rot wird.

**Beschreibung:** Ein optionaler Schlüssel **`coverage: fail`** macht jede Datei, die der
Abdeckungs-Hinweis nennen würde — eine gescannte Datei oder eine gelesene Build-Datei
([AC-FA-EXTRACT-002](#ac-fa-extract-002)) in keiner Schicht, nicht unter `composition_root`, nicht
von `exclude` ausgenommen, mit oder ohne Importe —, zu **einem** Befund `layer-unassigned` an ihrer
ersten Zeile; der Abdeckungs-Hinweis entfällt dann, weil er dieselben Dateien nennen würde. Ein
optionaler Schlüssel **`strict: true`** in `resolution.<sprache>` macht jeden `roots`-Eintrag, unter
dem — lexikalisch normalisiert wie in der Auflösung (`./a/` ist `a`) — keine gescannte Datei dieser
Sprache liegt, zu einem Befund `root-unmatched` an der Zeile des Eintrags in `.a-check.yml`, auch
wenn es die einzige Wurzel ist. Ohne die Schlüssel bleibt alles, wie es ist.

**Akzeptanzkriterien:**

- **Happy:** Given `coverage: fail` und `tools/gen/src/main/kotlin/dev/example/tools/Gen.kt` ohne
  Importe in keiner Schicht, when `a-check` läuft, then ein Befund `layer-unassigned` an Zeile 1
  dieser Datei, kein Abdeckungs-Hinweis und Exit-Code 1.
- **Happy (`strict`):** Given `resolution.kotlin: {mode: fixed-root, package_base: dev.example,
  roots: [domain/src/main/kotlin/dev/example, domian/src/main/kotlin/dev/example], strict: true}`
  und kein Verzeichnis `domian/`, when `a-check` läuft, then ein Befund `root-unmatched` an der
  Zeile des zweiten Eintrags in `.a-check.yml` und Exit-Code 1.
- **Boundary:** Given `coverage: fail` und eine schichtlose Datei unter `composition_root` oder in
  `exclude`, when `a-check` läuft, then kein Befund; given eine Wurzel-`build.gradle.kts` in keiner
  Schicht, die `build_edges` liest, then ein Befund `layer-unassigned` an ihr; given eine Datei, die
  als Quelle und als Build-Datei gelesen wird, then genau ein Befund.
- **Boundary (`strict`):** Given ein `roots`-Eintrag, unter dem nur Dateien einer anderen Sprache
  oder nur von `exclude` ausgenommene Dateien liegen, when `a-check` läuft, then ein Befund
  `root-unmatched`; given ein Eintrag, unter dem eine gescannte Datei der Sprache liegt, auch unter
  `composition_root` oder geschrieben als `./<pfad>/`, then keiner.
- **Boundary (ohne Schlüssel):** Given eine Konfiguration ohne `coverage` und ohne `strict`, when
  `a-check` läuft, then ist die Ausgabe byte-gleich.
- **Negative:** Given `coverage` mit einem anderen Wert als `fail` (auch leer oder `null`), `strict`
  mit einem anderen Wert als unzitiertem `true` oder `false` (auch leer, `null`, `"true"` oder `yes`), oder `strict: true` bei einem `mode` außer
  `fixed-root` oder ohne `roots`, when `a-check` lädt, then Exit-Code **2**.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** die Ziel-Seite (ein Import, dessen Ziel auf keine Schicht auflöst) — sie ist von
repo-externem Code nicht trennbar; ein eigener Schlüssel für Modul-Marker (`modules: {marker: …}`)
— ein Modul, dessen Build-Datei `build_edges` liest und das in keiner Schicht liegt, ist mit
`coverage: fail` schon ein Befund `layer-unassigned`; ein `roots`-Eintrag, durch den kein Import
auflöst — ein Modul, das niemand importiert (die äußerste Schicht), ist kein Fehler.

### AC-FA-EXTRACT-001 — Sprach-Backends für die Import-Extraktion

**Beschreibung:** Pro Sprache liefert ein Backend die Menge „welche
Symbole/Module importiert diese Datei" — text-heuristisch über konfigurierbare
Muster: C++ (`#include`), Go (`import`), Rust (`use`/`extern crate`), Kotlin
(`import`), Java (`import`, inkl. `import static`), Python (`import` und
`from … import`), C# (`using`-Direktiven, Schlüssel `csharp`), TypeScript
(ES-Module-Importe/Re-Exports, Schlüssel `typescript`). Beide
Python-Formen liefern den gepunkteten Modulpfad; ein Alias (`as x`) und die
hinter `from … import` stehenden Namen werden nicht als Symbol gewertet.
C#-`using`-Direktiven liefern den gepunkteten Namespace: `static`/`global`
werden übersprungen, bei der Alias-Form (`using X = Ziel;`) wird das Ziel
(rechte Seite) gewertet; das `;` direkt nach dem Namen ist Pflicht im Muster —
`using`-**Statements** (`using var x = …;`, `using (…)`) sind keine Direktiven
und werden nie gewertet. TypeScript liefert den **Modul-Specifier**: den
String in einfachen **oder** doppelten Anführungszeichen (beide gleichwertig;
Backticks nie — Template-Literal-Grenze) hinter `from` bzw. im Import; das
Semikolon ist optional (ASI) und **nicht** Teil des Musters. Gegriffen werden
`import … from '…'` (inkl. `import type` und Inline-`type`-Modifier), der
Seiteneffekt-Import `import '…'`, Re-Exports `export … from '…'` (inkl.
`export * from`, `export * as ns from`, `export type … from`), die
Interop-Form `import X = require('…')` sowie die Fortsetzungszeile
`} from '…'` eines mehrzeilig umbrochenen Imports/Re-Exports. Der Mittelteil
zwischen `import`/`export` und `from` ist auf Import-Clause-Zeichen
beschränkt (Bezeichner, `{ } * ,`, `type`/`as`, Whitespace — kein `=`, `(`,
`.`, keine Quotes), damit Ausdrucks-Zeilen (`export const q =
knex.from('users')`) nie matchen; die links von `from` stehenden
Namen/Aliasse werden nie als Symbol geliefert. **Zusätzlich** liefert ein
**deklarations-bewusstes** Backend die Menge der **Top-Level-Deklarationen** einer Datei —
Namen von `fun` (inkl. Extension-Funktionen `fun R.name`), `val`/`var`/`const val`, `class`
(inkl. `data`/`sealed`/`enum`/`annotation class`), `object`, `interface`, `sealed interface`
und `typealias`, text-heuristisch — zur Schicht-Auflösung von Symbolen in **Split-Packages**,
deren Datei ≠ Symbolname ist ([AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml)).
In 0.18.0 ist **Kotlin** das einzige deklarations-bewusste Backend; alle übrigen liefern ein
**leeres** Deklarations-Set (No-op, kein Verhaltenswechsel). Das Backend wird über die
Config (Sprache + Datei-Globs) gewählt.

**Akzeptanzkriterien:**

- **Happy:** Given eine Go-Datei mit zwei Imports, when das Go-Backend läuft, then liefert es genau diese zwei Importpfade.
- **Boundary:** Given eine Rust-Alias-Form (`use tauri as t;`), when das Rust-Backend läuft, then wird `tauri` erkannt.
- **Negative:** Given eine in einem Kommentar/String stehende Import-ähnliche Zeile, when das Backend läuft, then wird sie nicht als Import gewertet (oder als bewusste, dokumentierte Heuristik-Grenze gemeldet — `AC-QA-02`).
- **Happy (Java):** Given `import com.foo.Bar;`, when das Java-Backend läuft, then liefert es das Symbol `com.foo.Bar` (das `;` wird ignoriert).
- **Boundary (Java static):** Given `import static com.foo.Bar.baz;`, when das Java-Backend läuft, then liefert es `com.foo.Bar.baz` — das `static`-Schlüsselwort wird übersprungen, nicht als Symbol gewertet.
- **Happy (Python import):** Given `import myapp.adapters.db`, when das Python-Backend läuft, then liefert es das Symbol `myapp.adapters.db`.
- **Boundary (Python from):** Given `from myapp.adapters import db`, when das Python-Backend läuft, then liefert es `myapp.adapters` — den Modulpfad nach `from`; die importierten Namen werden nicht expandiert.
- **Boundary (Python Alias):** Given `import myapp.adapters as ad`, when das Python-Backend läuft, then liefert es `myapp.adapters` (das `as ad` wird nicht gewertet).
- **Happy (C#):** Given `using MyApp.Adapters.Db;`, when das C#-Backend läuft, then liefert es das Symbol `MyApp.Adapters.Db`.
- **Boundary (C# static/global):** Given `using static System.Math;` bzw. `global using MyApp.Core;`, when das C#-Backend läuft, then liefert es `System.Math` bzw. `MyApp.Core` — die Schlüsselwörter werden übersprungen, nicht als Symbol gewertet.
- **Boundary (C# Alias):** Given `using Db = MyApp.Adapters.Db;`, when das C#-Backend läuft, then liefert es `MyApp.Adapters.Db` (das Ziel; der Alias-Name wird nie geliefert).
- **Negative (C# using-Statement):** Given `using var f = File.Open(p);` oder `using (var f = File.Open(p))`, when das C#-Backend läuft, then wird **kein** Symbol geliefert (Ressourcen-Statement, keine Direktive).
- **Happy (TS):** Given `import { Db } from '../adapters/db';` sowie `import { Repo } from "../adapters/db.js"` (Double-Quotes, semikolonfrei, `.js`-Specifier auf `.ts`-Datei — NodeNext-Schreibweise), when das TypeScript-Backend läuft, then liefert es `../adapters/db` bzw. `../adapters/db.js`.
- **Boundary (TS type/Seiteneffekt):** Given `import type { Repo } from './ports/repo';` und `import './polyfill';`, when das TypeScript-Backend läuft, then liefert es `./ports/repo` bzw. `./polyfill`.
- **Boundary (TS Re-Export/require/mehrzeilig):** Given `export * from './core/model';`, `import fs = require('fs');` und ein mehrzeilig umbrochener Import, dessen Schlusszeile `} from '../adapters/db';` lautet, when das TypeScript-Backend läuft, then liefert es `./core/model`, `fs` bzw. `../adapters/db`.
- **Negative (TS Ausdruck):** Given `const m = await import('./lazy');`, `const x = require('pg');`, `export const q = knex.from('users');` oder eine zeilen-anführende Ausdrucks-Zeile `import('./x').then(m => m.run());`, when das TypeScript-Backend läuft, then wird **kein** Symbol geliefert (dokumentierte Heuristik-Grenze, `AC-QA-02`).
- **Happy (Kotlin-Deklarationen):** Given eine Kotlin-Datei mit `fun Pool.asJdbc()`, `class Foo` und `typealias Bar = X`, when das Kotlin-Backend läuft, then liefert es die Top-Level-Deklarationen `asJdbc`, `Foo`, `Bar` — unabhängig vom Dateinamen und ebenso, wenn die Namen in Backticks stehen.
- **Boundary (Deklaration in Kommentar):** Given eine `fun`-/`class`-ähnliche Zeile in einem Kommentar **oder** eine eingerückte (Member-)Deklaration, when das Kotlin-Backend läuft, then wird sie **nicht** als Top-Level-Deklaration gewertet (Kommentar-Strip + Spalte-0-Verankerung); eine Deklarations-ähnliche Zeile in einem **mehrzeiligen String-Literal** bleibt die ausgewiesene Heuristik-Grenze (`AC-QA-02`, wie bei der Import-Extraktion der übrigen Sprachen).
- **Boundary (Kotlin, mehrere Direktiven je Zeile):** Given `import java.util.UUID import java.net.http.HttpClient`, `package core import java.net.http.HttpClient` oder `@file:Suppress("x") import java.net.http.HttpClient`, when das Kotlin-Backend läuft, then liefert es `java.net.http.HttpClient` wie aus einer eigenen Zeile, ohne Hinweis; given Zeilenenden allein aus CR, then dieselben Importe mit denselben Zeilennummern wie mit LF.
- **Negative (Kotlin, Zeichenkette):** Given eine Zeile `import a.B` in einer mehrzeiligen Kotlin-Zeichenkette, when das Kotlin-Backend läuft, then liefert es kein Symbol. Ein `import` mit Namen im Code, das keine Direktive ist oder kein Symbol ergibt, steht im Hinweis (außer vor `as`, `in`, `is` und `else`, wo `import` selbst ein Bezeichner ist). Lässt sich die Datei nicht zerlegen, gilt für sie die Heuristik-Grenze der übrigen Sprachen.
- **Negative (kein Deklarations-Backend):** Given eine Go-/C#-/TypeScript-/…-Datei, when ihr Backend läuft, then ist das Deklarations-Set **leer** (No-op) — die Schicht-Auflösung bleibt bei package==directory.

**Out-of-Scope:** vollständiges AST-Parsing; Toolchain-gestützte Backends (`go list`, `javac`/`jdeps`, Bytecode) sind ein opt-in-Re-Eval, nicht 0.1.0; Java-Wildcard-Imports (`import com.foo.*;`) werden heuristisch gegriffen (Symbol `com.foo.` mit Trailing-Dot), nicht expandiert; mehrere `import`-Statements auf **einer** Zeile werden nur einmal gegriffen (dokumentierte Heuristik-Grenze, `AC-QA-02`) — außer in **Kotlin**, dort zählt jedes, solange sich die Datei zerlegen lässt; relative Python-Importe (`from .`/`from ..`) werden nicht extrahiert — eine dokumentierte Grenze der Python-Extraktion (`AC-QA-02`), unabhängig vom gültigen `relative`-Auflösungs-Modus ([AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml)), den Specifier-Sprachen wie TypeScript nutzen; Python-Mehrfach-Import in **einem** Statement (`import a, b`) wird nur als Erst-Treffer (`a`) gegriffen; die Subpaket-Form `from <paket> import <subpaket>` wird nur als `<paket>` gewertet und löst ggf. auf keine Schicht auf (dokumentierte Heuristik-Grenze, `AC-QA-02`); `__init__`-Re-Export-Semantik; import-ähnliche Zeilen in Docstrings (bestehende String-Grenze, `AC-QA-02`); C#-Typ-Aliasse auf generische Typen (`using L = List<int>;` — kein Namespace-Import, nicht gegriffen), `extern alias` und `global::`-qualifizierte Aliasse; C#-Namespace-**Deklarationen** (`namespace X;`/`namespace X { }`) werden nicht als Import gewertet; dynamisches TypeScript-`import()`/`require()` im Ausdruck (zeilenverankerte Heuristik, `AC-QA-02`); import-ähnliche Zeichenfolgen in Template-Literalen (Backticks) und JSX-Textzeilen von `.tsx`-Dateien (bestehende String-Grenze, `AC-QA-02`); Triple-Slash-Direktiven (`/// <reference path="…" />` — fallen dem Kommentar-Strip zu); JavaScript (`.js`/`.mjs`/`.cjs`) als eigener `languages`-Schlüssel; tsconfig-`paths`/`baseUrl`-Aliasse (nicht Teil des `relative`-Modus, [AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml)); Node-Modul-Auflösung (Endungen/index-Dateien — keine Datei-Existenz-Probe; der Glob-Präfix-Match der Auflösung ist endungs-agnostisch, solange die `layers`-Globs verzeichnisbasiert sind, [AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml)); TypeScript-Specifier, die `//` enthalten (URL-/Protokoll-Importe wie `https://…`) — sie fallen dem Kommentar-Strip zu (String-/Strip-Grenze, `AC-QA-02`; URL-ESM/Deno nicht unterstützt); kompakt geschriebene Formen ohne Whitespace nach `import`/`export` (`import{A}from'./b'`) werden nicht gegriffen (Formatter-Konvention; das Pflicht-Whitespace schützt den Keyword-Präfix-Ausschluss); als Fortsetzungszeile mehrzeiliger Imports wird nur die `} from '…'`-Form gegriffen — ein nacktes `from '…'` auf eigener Zeile nicht (von Formatern nicht erzeugt; `AC-QA-02`); die Extraktion von **Top-Level-Deklarationen** ist in 0.18.0 auf **Kotlin** begrenzt (übrige Backends: leeres Set); verschachtelte/Member-Deklarationen sowie Deklarationen in nicht gescanntem/generiertem Code werden nicht indiziert (`AC-QA-02`).

### AC-FA-EXTRACT-002 — Kanten aus Build-Dateien (`build_edges`)

<a id="ac-fa-extract-002"></a>

**Verfeinert:** [AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) um
eine zweite Kanten-Quelle neben den Importen. Anlass: In einem Gradle-Mehrmodulprojekt ist eine
verbotene Kante oft zuerst eine Zeile in `build.gradle.kts`
(`implementation(project(":adapters:persistence"))` im Domänenmodul); der Import folgt später oder
nie (Reflexion, Dienstsuche, Laufzeit-Klassenpfad). `shapes`
([AC-FA-RULE-012](#ac-fa-rule-012)) trifft die Zeile nur als Ganzes und ohne Schichtbegriff.

**Beschreibung:** Ein optionaler Block `build_edges` nennt einen **Dialekt** (geschlossene Menge;
heute `gradle-kotlin`), die **Build-Dateien** als Globs relativ zur Scan-Wurzel, optional eine
Zuordnung **Gradle-Projektpfad → Verzeichnis** (`modules`) und optional Konfigurationen, deren Kanten
nicht zählen (`ignore_configurations`). Eine von `exclude` ausgenommene Datei wird nicht gelesen,
zählt aber als Ort eines Moduls.
a-check zerlegt jede gelesene Datei text-heuristisch — Kommentare und Zeichenketten erkennt es
vollständig, eine Gradle-Auswertung findet nicht statt — und liest in jedem `dependencies { … }`-Block
(auf jeder Tiefe, nicht in `buildscript`, `subprojects` oder `allprojects`) jeden Aufruf `<konfiguration>(<ziel>)`. Zwei
Zielformen sind **Kanten**, auch einmal eingehüllt in `testFixtures(…)`, `platform(…)` oder
`enforcedPlatform(…)`: eine **Projektkante** `project("<pfad>")` (auch mit `path =` und mit
Konfigurations-Argument) und eine **Koordinate** — `"<gruppe>:<artefakt>[:<version>]"`, die benannte
Form `group = …, name = …` und die Kurzform `kotlin("<modul>")` für
`org.jetbrains.kotlin:kotlin-<modul>`. Das **Modulverzeichnis** einer Projektkante ist der
`modules`-Eintrag, sonst `a/b` für `:a:b`, wenn dort eine der genannten Build-Dateien liegt (auch eine
von `exclude` ausgenommene), sonst das eine Verzeichnis dieser Dateien, dessen letzter Pfadteil dem letzten Teil des Projektpfads
gleicht. Eine Projektkante wird beurteilt wie ein Import aus der Build-Datei auf das
Modulverzeichnis: **Quellschicht** ist die Schicht der Build-Datei, **Zielschicht** die Schicht des
Modulverzeichnisses, und es gelten dieselben Kanten- und Rollenregeln in derselben Reihenfolge wie
für einen Import — `composition_root` eingeschlossen, und eine Build-Datei in keiner Schicht wird
beurteilt wie eine schichtlose Quelldatei und erscheint im Abdeckungs-Hinweis. Eine Koordinate ist
ein Symbol `<gruppe>:<artefakt>`, das auf keine Schicht zeigt und nur `tech`-Muster treffen kann
([AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak)). Jede Kante wird einzeln
gemeldet, mit Datei und Zeile der Build-Datei. Was im Block steht, aber keine der Formen ist
(Versionskatalog `libs.…`, Typesafe-Accessor `projects.…`, eine Vorlage `$…` im Pfad oder in Gruppe
bzw. Artefakt, `files(…)`, ein verschachtelter Block außer einem weiteren `dependencies`-Block), und eine Projektkante ohne auffindbares
Modulverzeichnis weist ein **eigener Build-Hinweis** aus — advisory wie die übrigen Hinweise
([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); seine Abhilfe-Zeile nennt die Grenze,
dass a-check nicht sieht, was ein **Plugin** selbst als Abhängigkeit einträgt.

**Akzeptanzkriterien:**

- **Happy:** Given `build_edges: {dialect: gradle-kotlin, files: ["**/build.gradle.kts"]}`, Schichten
  `domain` (`domain/**`, Rolle `domain`) und `persistence` (`adapters/persistence/**`, Rolle
  `adapter`) und in `domain/build.gradle.kts` die Zeile `implementation(project(":adapters:persistence"))`,
  when `a-check` läuft — ohne dass eine Quelldatei den Adapter importiert —, then ein Befund
  `core-impurity` an `domain/build.gradle.kts` mit dieser Zeile, der die Projektkante nennt, und
  Exit-Code 1.
- **Boundary:** *(erlaubte Kante, Hülle, Koordinate)* Given `implementation(project(":domain"))` in
  `adapters/persistence/build.gradle.kts` und eine erlaubte Kante `persistence → domain`, when
  `a-check` läuft, then kein Befund; given `testImplementation(testFixtures(project(":adapters:persistence")))`
  im Domänenmodul, then derselbe Befund wie im Happy-Pfad, sofern `testImplementation` nicht in
  `ignore_configurations` steht; given `implementation("org.postgresql:postgresql:42.7.4")` im
  Domänenmodul und ein `tech`-Eintrag `{pattern: "org.postgresql:", adapter: persistence}`, then ein
  Befund wie für einen Import des Fremdpakets.
- **Boundary (Modulverzeichnis):** Given ein Modul `:blf-api`, dessen Build-Datei unter
  `blf/ports/blf-api/` liegt (abweichendes `projectDir`), when eine andere Build-Datei
  `api(project(":blf-api"))` schreibt, then löst die Kante ohne `modules`-Eintrag auf dieses
  Verzeichnis auf; given zwei Modulverzeichnisse mit demselben letzten Pfadteil und keinen
  `modules`-Eintrag, then kein Befund für diese Kante, aber eine Zeile im Build-Hinweis.
- **Boundary (Grenze und schichtlose Datei):** Given `implementation(libs.postgresql)` oder
  `implementation(projects.adapters.persistence)` in einer Build-Datei, when `a-check` läuft, then
  **kein** Befund, aber eine Zeile im Build-Hinweis mit Datei, Zeile und Form; Exit-Code unberührt.
  Given die Wurzel-`build.gradle.kts` in keiner Schicht mit `kover(project(":domain"))`, then ein
  Befund wie für eine schichtlose Quelldatei mit diesem Import — und keiner, wenn die Wurzel in
  `composition_root` steht.
- **Boundary (ohne Block):** Given eine Konfiguration ohne `build_edges`, when `a-check` läuft, then
  ist die Ausgabe byte-gleich zu einer Version ohne diese Anforderung.
- **Negative:** Given `build_edges` mit unbekanntem `dialect`, ohne oder mit leerem `files`, einem
  Glob, der aus der Scan-Wurzel hinauszeigt, einem `modules`-Schlüssel, der nicht mit `:` beginnt,
  einem `modules`-Verzeichnis, das leer ist oder aus der Scan-Wurzel hinauszeigt, einem leeren
  Eintrag in `ignore_configurations` oder einem unbekannten Schlüssel, when `a-check` lädt, then
  Exit-Code **2**; given ein `files`-Glob, der keine Datei trifft, oder eine Build-Datei, die sich
  nicht zerlegen lässt, when `a-check` scannt, then Exit-Code **2**.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** weitere Dialekte (Groovy-DSL `build.gradle`, Maven-POM) — sie kommen mit ihrem
Konsumenten; das Lesen von `settings.gradle.kts` (abweichende `projectDir` deckt die Auflösung über die
Datei-Menge oder `modules`), von Versionskatalogen und von `buildSrc`/Konventions-Plugins; jede
Gradle-Auswertung (Konfigurations-Vererbung, transitive Abhängigkeiten, `subprojects { … }`-Injektion);
eine Zeile über die Plugin-Grenze in **jedem** Lauf — sie steht in der Abhilfe-Zeile des
Build-Hinweises, wenn er erscheint, und in der Dokumentation; ein Ersatz für `shapes` — beide lassen
sich auf dieselbe Datei anwenden.

### AC-FA-EXTRACT-003 — Voll qualifizierte Namen ohne Import (Kotlin)

<a id="ac-fa-extract-003"></a>

**Verfeinert:** [AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) für
Kotlin um eine dritte Kanten-Quelle neben Importen und Build-Kanten. Anlass: In Kotlin lässt sich
jeder Typ ohne `import` voll qualifiziert verwenden — in Typangaben, Supertypen, Ausdrücken —, und
ein Verstoß, der den Namen ausschreibt, bleibt heute unsichtbar, auch für `tech`.

**Beschreibung:** Mit `qualified_names: [kotlin]` liest a-check in Kotlin-Dateien zusätzlich jeden
**voll qualifizierten Namen** — eine Folge `a.b.C` aus Bezeichnern und Punkten ohne Leerraum
dazwischen (ein Kommentar am Punkt unterbricht sie nicht; ein Bezeichner in Backticks zählt wie derselbe ohne), außerhalb von Kommentaren und
Zeichenketten, außerhalb der `package`- und `import`-Direktiven. Ein Name zählt als Kante wie ein Import, wenn er mit dem `package_base` der
Kotlin-Auflösung beginnt (`resolution.kotlin`) oder ein `tech`-Muster trifft; jeder andere
(`order.items.size`) ist keine Kante. Das Symbol endet beim ersten Segment, das mit einem
Großbuchstaben beginnt (der Typ — `dev.example.a.Repo.Companion.of` → `dev.example.a.Repo`), sonst
ist es der ganze Name. Je Datei zählt jedes Symbol **einmal**, an der ersten Zeile; importiert die
Datei dasselbe Symbol, zählt nur der Import. Ist ein Name über Zeilenumbrüche verteilt
(`dev.example.adapters.` am Zeilenende, oder Zeilen, die mit `.` weitergehen — auch nach einem
einzelnen Segment wie `java`), zählt er nur, wenn sein erster Teil schon den Typ trägt; sonst zählt
**kein** Teil, und träfe der zusammengesetzte Name `package_base` oder ein `tech`-Muster, steht er in
einem eigenen Hinweis; das Textmodell kennt in Zeichenketten-Vorlagen
(`"${…}"`) keinen Code.

**Akzeptanzkriterien:**

- **Happy:** Given `qualified_names: [kotlin]`, eine Domäne und ein Adapter, und in `domain/…/Fqn.kt`
  die Zeile `val repo: dev.example.adapters.persistence.JdbcOrderRepository? = null` ohne Import,
  when `a-check` läuft, then ein Befund `core-impurity` an dieser Zeile, der das Symbol nennt, und
  Exit-Code 1.
- **Boundary:** *(Kommentar, Zeichenkette, fremde Namen, Import)* Given derselbe Name nur in einem
  Kommentar, einer KDoc-Referenz `[dev.example.…]` oder einer Zeichenkette, when `a-check` läuft,
  then kein Befund; given `order.items.size`, then keine Kante; given die Datei importiert das Symbol
  und schreibt es zusätzlich aus, then **ein** Befund (der des Imports).
- **Boundary (Kommentar am Punkt):** Given `java.net/* */.http.HttpClient` oder
  `java.net./* */http.HttpClient` und ein `tech`-Muster `java.net.http`, when `a-check` läuft, then
  derselbe Befund wie ohne Kommentar; given `package core; val c: java.net.http.HttpClient? = null`,
  then zählt der Name hinter der Direktive.
- **Boundary (`tech`, Umbruch):** Given `fun read(rs: java.sql.ResultSet)` in der Domäne und ein
  `tech`-Muster `java.sql`, when `a-check` läuft, then ein Befund wie für einen Import von
  `java.sql.ResultSet`; given `dev.example.adapters.` am Zeilenende und `persistence.X` in der
  nächsten Zeile, then kein Befund — auch nicht für einen Teil —, aber eine Zeile im Hinweis des
  Kotlin-Textmodells; given `dev.example.Config` am Zeilenende und `.builder()` in der nächsten, then
  zählt `dev.example.Config` wie jeder andere Name.
- **Boundary (Backticks):** Given ``val c: java.net.`http`.HttpClient? = null`` und ein `tech`-Muster
  `java.net.http`, when `a-check` läuft, then derselbe Befund wie für
  `java.net.http.HttpClient` ohne Backticks.
- **Boundary (ohne Schalter):** Given eine Konfiguration ohne `qualified_names`, when `a-check`
  läuft, then ist die Ausgabe byte-gleich zu einer Version ohne diese Anforderung.
- **Negative:** Given `qualified_names` mit einer anderen Sprache als `kotlin`, einer leeren Liste,
  einem Wert, der keine Liste ist, oder `kotlin`, ohne dass `languages` Kotlin scannt, when `a-check`
  lädt, then Exit-Code **2**. Ohne `package_base` ist der Schlüssel gültig und trifft nur über
  `tech`.
- **Determinismus:** Given derselbe Baum, when `a-check` zweimal läuft, then ist die Ausgabe
  byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** Java — Java-Kommentare sind nicht verschachtelt und Java kennt Textblöcke mit
eigener Maskierung; der Kotlin-Lexer würde dort Code verschlucken, und ein eigener Java-Lexer kommt
mit einem Java-Konsumenten; Typauflösung (inferierte Typen, implizit importierte `kotlin.*`/`java.lang.*`,
Aufrufe ohne Typnamen); Namen über einen
Zeilenumbruch, deren erster Teil keinen Typ trägt (sie zählen nicht; im Hinweis des
Kotlin-Textmodells stehen sie, wenn sie zusammengesetzt `package_base` oder ein `tech`-Muster träfen); Code in Zeichenketten-Vorlagen
(`"${a.b.C}"`); Typ-Aliase (`typealias X = a.b.C` zählt mit seinem
Namen, die Verwendung von `X` nicht).

### AC-FA-CLI-001 — Aufruf, Scan-Wurzel und Exit-Codes

**Beschreibung:** `a-check [pfad]` prüft das Repo unter `pfad` (Default `/src`
im Container) gegen die `.a-check.yml`. Exit-Codes: `0` kein offener Befund, `1`
mindestens ein offener Befund — offen ist jeder, den keine Ausnahme deckt
([AC-FA-CONF-004](#ac-fa-conf-004)) —, `2` Nutzungs-/Konfigurationsfehler. Befunde auf stdout,
Zusammenfassung auf stderr (analog `d-check`) — so in der Default-Form `text`; die maschinenlesbaren
Formen regelt [AC-FA-CLI-005](#ac-fa-cli-005).

**Akzeptanzkriterien:**

- **Happy:** Given ein konformes Repo, when `a-check` läuft, then Exit-Code 0.
- **Boundary:** Given ein read-only gemountetes Repo, when `a-check` läuft, then vollständige Prüfung ohne Schreibzugriff.
- **Negative:** Given eine fehlende/ungültige `.a-check.yml`, when `a-check` läuft, then Exit-Code 2 (mit Zeilenangabe, wo die Fehlerquelle eine Zeile hat).

**Out-of-Scope:** Auto-Fix/Reparatur von Architekturverstößen (es gibt keinen deterministisch ableitbaren Fix).

### AC-FA-CLI-002 — Architektur-Graph-Ausgabe

**Beschreibung:** `a-check --print-graph [pfad]` gibt die in `pfad/.a-check.yml`
(Default `/src`) **deklarierte** Architektur als **Mermaid-Flowchart** auf stdout
aus: ein Knoten je Schicht, eine Kante je deklarierter `edges`-Kante, eine
abgesetzte Sonderkante je `allow`-Kante, Farbcodierung nach der **effektiven**
Schicht-Rolle (explizites `role:` oder Namens-Inferenz wie
[AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)). Der
Modus liest **nur** die Konfiguration und **scannt keine Quellen** — er ist
read-only (schreibt nie ins geprüfte Repo, `AC-QA-02`) und deterministisch
(byte-identische Ausgabe bei identischer Config, `AC-QA-01`). Der Graph zeigt die
deklarierte **Absicht**, nicht den realen Code: die kategorischen Rollen-/
Richtungs-Constraints (`core-impurity`, `lateral-adapter`,
`port-direction-mismatch`) sind keine Kanten und erscheinen als **Legende**, nicht
als gezeichnete Verbindung (ehrliche Ausgabe ohne Semantik-Behauptung, `AC-QA-02`).
Dies ist eine eigenständige **Inspektions**-Ausgabe, **keine** Erweiterung der
Distributions-`--print-*`-Familie aus
[AC-FA-DIST-001](#ac-fa-dist-001--distribution-image---print-mk-a-checkmk).
Exit-Codes wie beim Scan-Aufruf
([AC-FA-CLI-001](#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes)): `0` bei
erfolgreicher Ausgabe; `2` bei Nutzungs-/Konfigurationsfehler — ein ladezeitiger
Config-Fehler (**inkl. eines unbekannten `languages`-Schlüssels**, identisch zum
Scan), ein unbekanntes Flag **oder** ein zusätzliches Argument/Flag nach dem
optionalen `pfad`. Scanzeitige, datei-mengenabhängige Auflösungs-Fehler treten im
no-scan-Modus nicht auf (`AC-QA-02`).

**Akzeptanzkriterien:**

- **Happy:** Given eine gültige `.a-check.yml` mit `layers`, `edges` und einer `allow`-Kante, when `a-check --print-graph <pfad>` läuft, then eine Mermaid-`flowchart`-Ausgabe mit einem Knoten je Schicht, einer Kante je `edge`, einer abgesetzten `allow`-Kante und rollen-basierter Farbe auf stdout, Exit-Code 0 — und es wird **nichts** ins Repo geschrieben (read-only).
- **Boundary:** Given eine minimale Config **ohne** optionale Blöcke (kein `tech`/`adapter_sink`/`composition_root`/`direction`) **oder** Schicht-Namen mit Mermaid-heiklen Zeichen (Punkte/Slashes/Quotes/`]`/`|`/Backtick/`<`/`>`/`&`), when `a-check --print-graph` läuft, then ein **gültiges** Flowchart ohne Syntax-Ausbruch und ohne leere Sonderknoten; zwei Läufe gegen dieselbe Config sind byte-identisch (`AC-QA-01`).
- **Negative:** Given eine ungültige `.a-check.yml` (unbekannter Schlüssel **oder** unbekannte Sprache `languages: {ruby: …}`), ein unbekanntes Flag **oder** ein zusätzliches Argument nach dem Pfad (`--print-graph <pfad> --bogus`), when es läuft, then Exit-Code 2 (kein halbes Diagramm).

**Out-of-Scope:** Nicht-Mermaid-Formate (DOT/Graphviz) und ein Findings-/Verstoß-Graph (der reale Import-Graph mit markierten Befunden) — eigene Folge-Slices; die visuelle Darstellung von `tech` (Muster/Badge) — Folge-Inkrement; scanzeitige, datei-mengenabhängige Auflösungs-Mehrdeutigkeiten (Mehr-Wurzel) — sie brauchen einen realen Scan und sind kein Vertrag des no-scan-Modus; Auto-Layout-Tuning (Mermaid ordnet selbst; sehr große Configs können unübersichtlich werden — dokumentierte Grenze).

### AC-FA-CLI-003 — Usage-Ausgabe und Handbuch-Verweis

**Beschreibung:** `a-check --help` gibt eine **Usage-Ausgabe** aus, die vier
Bestandteile trägt: eine Kurzbeschreibung dessen, was das Werkzeug tut; die
**Aufruf-Syntax** samt optionalem Pfad-Parameter; einen Hinweis auf die
Konfigurationsdatei `.a-check.yml`; und die **URL des Benutzerhandbuchs**.
Dieselbe URL trägt der **Kopfkommentar** des per `--print-mk` erzeugten
Fragments ([AC-FA-DIST-001](#ac-fa-dist-001--distribution-image---print-mk-a-checkmk)):
das Fragment reist in ein **fremdes** Repo, und sein Kopf ist der einzige Ort,
an dem ein Zeiger auf die Dokumentation dauerhaft mitfährt.

**Zugesichert ist die Anwesenheit der Bestandteile, nicht ihr Wortlaut.** Ein
Test darf prüfen, *dass* Aufruf-Zeile, Konfigurations-Hinweis und URL erscheinen;
er darf sich nicht an ihre Formulierung binden.

**Die URL zeigt auf den Hauptzweig, ohne Versionsangabe.** Das Binary kennt zwar
seine Version ([AC-FA-CLI-004](#ac-fa-cli-004)), aber ein Bau ohne Release-Version
hat keinen Stand, auf den ein versionierter Link zeigen könnte, und das erzeugte
Fragment bleibt im fremden Repo liegen, während dort das Image gehoben wird — sein
Link nennte dann einen überholten Stand. Die tag-freie URL kann nicht veralten,
zeigt aber auch nie auf den Stand, den ein gepinntes Image
fährt; wer die passende Fassung braucht, liest den Software-Versions-Stempel im
Kopf des Handbuchs.

**Akzeptanzkriterien:**

- **Happy:** Given das Image, when `a-check --help` läuft, then eine Usage-Ausgabe mit Kurzbeschreibung, Aufruf-Syntax, Konfigurations-Hinweis und Handbuch-URL, Exit-Code 0 — und es wird **nichts** ins Repo geschrieben (read-only).
- **Boundary:** Given `a-check --print-mk`, when es läuft, then trägt der Kopfkommentar des Fragments dieselbe Handbuch-URL wie die Usage-Ausgabe; zwei Läufe sind byte-identisch (`AC-QA-01`).
- **Negative:** Given ein unbekanntes Flag (`a-check --bogus`), when es läuft, then Exit-Code 2 und die Usage-Ausgabe auf stderr — der Nutzungsfehler bleibt ein Fehler, er wird nicht durch den Hilfetext zu Exit-Code 0.

**Out-of-Scope:** Eine versionierte oder digest-gebundene Handbuch-URL (Begründung oben); lokalisierte Usage-Ausgaben (die Ausgabe ist deutsch wie das Handbuch); die Versions-Ausgabe (eigene Anforderung, [AC-FA-CLI-004](#ac-fa-cli-004)); eine Ausgabe der Konfigurations-Fundstelle — eigenes Folge-Inkrement; die Erreichbarkeit der URL (das Werkzeug ist hermetisch, `AC-QA-02`, und prüft sie nie).

### AC-FA-CLI-004 — Versions-Ausgabe (`--version`)

<a id="ac-fa-cli-004"></a>

**Beschreibung:** `a-check --version` gibt die Version des Werkzeugs als **eine** Zeile
`a-check <version>` auf stdout aus und endet mit Exit-Code 0. `<version>` ist die Version, mit der
das Binary gebaut wurde, in derselben Schreibweise wie das Versions-Label des Image
(`org.opencontainers.image.version`): ohne führendes `v`, etwa `0.26.0`. Ein Image-Bau ohne
Versionsangabe gibt `0.0.0-dev` aus — erkennbar kein Release.

Der Modus liest **weder** Konfiguration **noch** Quellen und schreibt nichts; er läuft darum auch
ohne gemountetes Repo. `--version` steht **allein**: ein weiterer gesetzter Modus-Schalter
(`--print-config`, `--print-mk`, `--print-graph`) oder ein Positionsargument ist ein Nutzungsfehler
(Exit-Code 2), damit keine der beiden Bitten still entfällt.

**Akzeptanzkriterien:**

- **Happy:** Given ein Image, das mit der Version `X.Y.Z` gebaut wurde, when `a-check --version` ohne gemountetes Repo läuft, then genau die Zeile `a-check X.Y.Z` auf stdout, nichts auf stderr, Exit-Code 0 — und `X.Y.Z` ist der Wert des Versions-Labels desselben Image.
- **Boundary:** Given ein Image-Bau ohne Versionsangabe, when `a-check --version` läuft, then `a-check 0.0.0-dev`, Exit-Code 0; Given eine Scan-Wurzel (`/src`) mit fehlender oder ungültiger `.a-check.yml`, when `a-check --version` läuft, then dieselbe Ausgabe und Exit-Code 0; zwei Läufe sind byte-identisch (`AC-QA-01`).
- **Negative:** Given `a-check --version --print-mk`, `a-check --version /src`, `a-check /src --version` oder `a-check --version --bogus`, when es läuft, then Exit-Code 2, eine Meldung auf stderr und **nichts** auf stdout.

**Out-of-Scope:** der Image-Digest (das Binary kann ihn nicht kennen, er entsteht erst beim Push); Commit-Hash, Bau-Datum und Go-Version (kein Bedarf gemeldet; ein Bau-Datum machte zwei Bauten desselben Stands verschieden); eine Prüfung auf neuere Versionen (das Werkzeug ist netzlos, `AC-QA-02`); die Version in der Scan-, Usage- oder `--print-*`-Ausgabe; eine Kurzform `-V`; ein maschinenlesbares Format.

### AC-FA-CLI-005 — Maschinenlesbarer Bericht (`--format`)

<a id="ac-fa-cli-005"></a>

**Verfeinert:** [AC-FA-CLI-001](#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes) um die Wahl der
Berichtsform. Anlass: a-check läuft als Gate in der CI, und dort werden Befunde als Testbericht, in
einem Dashboard oder als Artefakt ausgewertet; der Wortlaut des Klartexts ist dafür kein Vertrag.

**Beschreibung:** `a-check --format text|json|junit [pfad]` wählt die Form des Berichts, Default `text`.
`json` und `junit` schreiben **ein** Dokument auf stdout, stderr bleibt leer; der Exit-Code ist in jeder
Form derselbe. Das JSON-Dokument trägt

- je Befund die Felder Regel, Kennung, Datei, Zeile, Quellschicht, Zielschicht
  ([AC-FA-CONF-003](#ac-fa-conf-003)), Symbol, Muster, Treffer und Meldung — immer alle, leer, wo die Regel
  den Wert nicht bestimmt;
- die **Prüfmenge**: gescannte Dateien, deklarierte Schichten, Importe der Schicht-Dateien und wie viele
  davon auf eine Schicht auflösen, dasselbe für die Abhängigkeiten der Build-Dateien;
- die **Hinweise**, die der Klartext auf stderr zeigt, als eigene Einträge und **ungekürzt**;
- mit `exceptions` in der Konfiguration die Ausnahmen, den Stichtag und die gedeckten Befunde, getrennt von den offenen
  ([AC-FA-CONF-004](#ac-fa-conf-004));
- eine Schema-Kennung: hinzukommende Felder lassen sie stehen, ein entferntes, umbenanntes oder
  umgedeutetes Feld ändert sie.

Das JUnit-Dokument trägt je offenem Befund einen fehlgeschlagenen und je gedecktem einen übersprungenen Testfall,
deren Name Fundstelle und Meldung nennt, und immer einen bestandenen Testfall `Scan` mit Prüfmenge und Hinweisen — auch ein befundfreier
Lauf ist damit ein nicht leerer Testbericht.

**Akzeptanzkriterien:**

- **Happy:** Given ein Baum mit genau einem Befund `app-impurity`, when `a-check --format json` läuft, then steht auf stdout ein gültiges JSON-Dokument mit diesem Befund samt Quell- und Zielschicht und Symbol, der Prüfmenge und den Hinweisen, stderr ist leer, Exit-Code 1; when `--format junit`, then ein wohlgeformtes XML-Dokument mit genau einem `failure`.
- **Boundary:** *(ohne Befund)* Given ein befundfreier Baum mit zwölf Dateien ohne Schicht, when `--format json`, then eine leere Befundliste und alle **zwölf** Dateien als Hinweise, Exit-Code 0; when `--format junit`, then ein bestandener Testfall und kein `failure`.
- **Boundary (gleiche Fundstelle):** Given zwei Befunde derselben Regel auf derselben Zeile mit verschiedenen Meldungen, when `--format junit`, then zwei Testfälle mit verschiedenen Namen.
- **Boundary (fremder Text):** Given ein Treffer, der ein Steuerzeichen, ein Anführungszeichen oder ein `<` enthält, when `--format json` oder `junit`, then bleibt das Dokument gültig bzw. wohlgeformt.
- **Boundary (Default):** Given kein `--format` oder `--format text`, when `a-check` läuft, then die Klartext-Ausgabe aus [AC-FA-CLI-001](#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes).
- **Boundary (Determinismus):** Given derselbe Baum, when `--format json` oder `junit` zweimal läuft, then byte-identische Ausgabe ([AC-QA-01](#ac-qa-01--determinismus)).
- **Negative:** Given `--format xml`, `--format` neben `--version` oder einem `--print-*`-Schalter **oder** `a-check /src --format json` (Schalter hinter dem Pfad), when es läuft, then Exit-Code **2**, eine Meldung auf stderr und **nichts** auf stdout; given eine ungültige Konfiguration bei `--format json`, then dasselbe.

**Out-of-Scope:** weitere Formate (SARIF, Checkstyle); eine Ausgabe in eine Datei (stdout genügt, und
a-check schreibt nie, [AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)); ein JSON-Schema als
eigenes Artefakt; Laufzeit, Zeitstempel und Werkzeug-Version im Bericht; ein Format für Fehler mit
Exit-Code 2 und für die `--print-*`-Ausgaben; andere Schalter hinter dem Pfad; ein Schalter im Fragment
aus `--print-mk`.

### AC-FA-CONF-001 — Konfigurationsdatei `.a-check.yml`

**Beschreibung:** `.a-check.yml` deklariert: die Sprache(n) + Datei-Globs je
Schicht, die Schichten (`core`/`ports`/`adapters`/…) mit Pfad-Mustern, die
erlaubten Kanten, die Tech→Adapter-Zuordnungen und die gemeinsame Adapter-Senke. Ein `layers`-Eintrag
ist **entweder** eine Glob-Liste (`name: [globs]`, Rolle per Namens-Inferenz)
**oder** ein Objekt `{globs: [...], role: domain|app|port|adapter, direction: …}`. Die
Richtung ist optional und ihr Wertebereich **rollen-abhängig**: an `role: port`
`inbound|outbound`, an `role: adapter` `driving|driven`; jede andere Kombination ist ein
Konfigurationsfehler (Exit-Code 2); ein `port`-Objekt darf zusätzlich die Port-Scope-Meldung je Schicht
quittieren ([AC-FA-CONF-002](#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren))
([AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung), [AC-FA-RULE-008](#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch)).
Ein `tech`-Eintrag ist `{pattern, adapter}` — `adapter` als Pfad **oder**
Pfad-**Liste** (Symbol in jedem gelisteten Adapter erlaubt; leere Liste
unzulässig) — mit optionalem `match: substring|regex` (Default `substring`;
`regex` = RE2) und optionalem `composition_root: allow|forbid` (Default `allow`,
[AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak)).
Ein optionaler **`exclude`**-Block (Datei-Globs relativ zur Scan-Wurzel) nimmt
matchende Dateien **vor** der Extraktion vollständig vom Scan aus (z. B.
Test-Dateien wie `**/*_test.go` oder generierter Code — die Glob-Engine der
`layers` kennt bewusst keine Negation, `exclude` ist das explizite Gegenstück);
fehlt er, wird jede `languages`-Glob-Datei gescannt (bisheriges Verhalten).
Ein optionaler **`constructs`**-Block deklariert Roh-Text-Muster mit ihrer erlaubten Zone
(`{pattern, adapter}` — `adapter` als Pfad oder Pfad-Liste — mit optionalem
`match: substring|regex`, `composition_root: allow|forbid` und `strings: match|ignore`, dieselbe
Scoping-Mechanik wie `tech`, [AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)); fehlt er,
entfällt die Regel `construct-leak`.
Ein optionaler **`shapes`**-Block deklariert je Eintrag eine Datei-Menge mit ihrer **Sollform**
(`{files, dialect, mode}` mit `allow` und optionalem `unused: fail` bei `mode: allow-statements`
bzw. `expect` bei `mode: exact`, [AC-FA-RULE-012](#ac-fa-rule-012)); fehlt er, entfallen die
Befunde `shape-unlisted`, `shape-differs` und `shape-unused`.
Ein optionaler Schlüssel **`qualified_names`** (Sprachliste, heute `kotlin`) macht voll qualifizierte
Namen zu Kanten ([AC-FA-EXTRACT-003](#ac-fa-extract-003)); ein optionaler **`implements`**-Block prüft,
woher implementierte Schnittstellen kommen ([AC-FA-RULE-015](#ac-fa-rule-015)).
Ein optionaler **`allowed_imports`**-Block (Schicht → erlaubte Einträge) und `forbidden_constructs`
an jeder Schicht regelt [AC-FA-RULE-014](#ac-fa-rule-014).
Ein optionaler Schlüssel **`cycles: fail`** schaltet die Zyklus-Regel ein
([AC-FA-RULE-013](#ac-fa-rule-013)).
Ein optionaler Schlüssel **`coverage: fail`** und `strict: true` in `resolution.<sprache>` machen
Abdeckungs-Lücken zu Befunden ([AC-FA-RULE-016](#ac-fa-rule-016)).
Ein optionaler **`rule_ids`**-Block und ein optionales `id` an `tech`-, `constructs`- und
`shapes`-Einträgen ordnen Befunden eigene Kennungen zu ([AC-FA-CONF-003](#ac-fa-conf-003)).
Ein optionaler **`exceptions`**-Block nimmt Befunde befristet hin ([AC-FA-CONF-004](#ac-fa-conf-004)).
Ein optionaler **`build_edges`**-Block liest Projektkanten und Koordinaten aus Build-Dateien als
zweite Kanten-Quelle ([AC-FA-EXTRACT-002](#ac-fa-extract-002)); fehlt er, gibt es nur Import-Kanten.
Ein optionaler `resolution`-Block deklariert **je Sprache**, wie Import-Symbole auf Schichten
aufgelöst werden — Map Sprache → `{mode, roots, package_base, strict, target_by_file}`, `mode ∈ {path (Default),
fixed-root, relative}` (`namespace` reserviert); fehlt er (oder eine Sprache darin), gilt
Import-als-Pfad. `relative` löst Specifier, die `.` oder `..` sind oder mit `./` bzw. `../`
beginnen, lexikalisch gegen das **Verzeichnis der importierenden Datei** auf; alle anderen
Specifier (Bare-Imports) und Specifier mit führendem `..` **nach** der Normalisierung
(Wurzel-Escape) liefern eine **leere** Kandidatenmenge — das Roh-Symbol wird nicht als
Pfad-Kandidat weitergereicht (kein Geister-Match, ausgewiesene Grenze `AC-QA-02`);
`mode: relative` nimmt weder `roots` noch `package_base`. Die Endungs-Agnostik der Auflösung
gilt, solange der Layer-Glob-Präfix oberhalb der Dateiebene endet (verzeichnisbasierte Globs);
bei datei-tiefen Globs kippt eine Specifier-Endung den Match (dokumentierte Grenze).
Ein optionaler Schlüssel **`target_by_file: true`** je Sprache (nur mit `mode: fixed-root`) macht die Schicht der
**real gefundenen Datei** zur Zielschicht eines Imports — dieselbe Zuordnung, die die Datei als Quelle bekäme,
auch für einen Schicht-Glob mit `**` in der Mitte (`app/**/internal/**`), der als Ziel sonst nicht auflöst. Ohne
ihn bleibt die Zielauflösung über literale Präfixe unverändert.
Striktes Decoding, fail-closed (Exit 2 bei unbekanntem Schlüssel, ungültiger `role`/`direction`,
unbekanntem `match`-Wert, einer als Regex nicht kompilierbaren `pattern`, einem `languages`-Schlüssel
außerhalb der unterstützten Backends aus [AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion),
einem reservierten/unbekannten `resolution.mode` oder `roots`/`package_base` bei `mode: relative`,
einer **leeren** `tech.adapter`-Liste oder einem leeren/fehlenden `tech.adapter`, einem `composition_root`-Wert außerhalb
`{allow, forbid}`, einem ungültigen `exclude`-Glob oder einem `constructs`-Eintrag mit
leerem/fehlendem `pattern`/`adapter`, unbekanntem `match`/`composition_root` bzw. nicht
kompilierbarer Regex oder einem `shapes`-Eintrag, der einen der fail-closed-Fälle aus
[AC-FA-RULE-012](#ac-fa-rule-012) trifft).
Bei `mode: fixed-root` mit **≥ 2** `roots` (geteiltes `package_base`, Paket-Namespaces über
mehrere Module — Gradle-Multi-Modul, auch **Split-Packages**, bei denen dasselbe Paket real
über mehrere Modul-Roots verteilt ist) wird der interne FQN **datei-mengen-bewusst** aufgelöst.
Für ein **deklarations-bewusstes** Backend (0.18.0 nur **Kotlin**, [AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion))
belegt die stärkste Evidenz die Schicht: ein Root, in dessen Paket-Verzeichnis eine gescannte
Datei das importierte Symbol als **Top-Level-Deklaration** trägt (unabhängig vom Dateinamen),
sticht einen Root, in dem nur das Paket-Verzeichnis existiert — eine bloß gleichnamige, das
Symbol **nicht** deklarierende Datei zählt nicht als Deklaration. Für die übrigen (nicht
deklarations-bewussten) Backends gilt unverändert der Datei-Namens-Match (endungs-agnostisch,
package==directory-Grenze `AC-QA-02`). Die Schicht wird am Pfad des **auflösenden** Roots
bestimmt, nicht am Wurzel-Präfix. **Fail-closed (Exit 2):** löst derselbe FQN real unter ≥ 2
Roots in **verschiedene** Schichten auf (echte Mehrdeutigkeit — bei deklarations-bewussten
Backends: real **deklariert** in ≥ 2 Roots), bricht `a-check` **nach dem Scan** ab; gleiche
Schicht (z. B. `expect`/`actual`) löst sauber. Die Stufe *nur-Paketverzeichnis* (kein Deklarations-Treffer bzw. ein **Wildcard-/Paket-Import**
`a.b.*`, nur das Paket-Verzeichnis existiert) **löst** rückwärtskompatibel, solange sie **eindeutig** ist (genau ein Root oder alle dieselbe
Schicht); liegen Paket-Verzeichnisse ohne Deklaration unter ≥ 2 Roots in **verschiedenen** Schichten,
bleibt der FQN **extern** (fail-open, kein Geister-Match — anders als *deklariert in ≥ 2
verschiedenen Schichten*, das Exit 2 auslöst). Ganz ohne reale Evidenz bleibt der FQN extern. Dokumentierte Grenzen (`AC-QA-02`): ein
intern gemeintes Symbol, das in keiner gescannten Datei als Top-Level-Deklaration auftaucht
(verschachtelte Klasse, `object`-Member, nicht gescannter/generierter Code, Star-Import),
bleibt still extern; datei-tiefe Globs sind eine heuristische Grenze.

**Akzeptanzkriterien:**

- **Happy:** Given eine gültige `.a-check.yml`, when `a-check` läuft, then werden die deklarierten Regeln angewandt.
- **Boundary:** Given eine Config ohne optionale Tech-Zuordnungen, when `a-check` läuft, then laufen nur die Schicht-/Lateral-Regeln (kein `tech-leak`).
- **Negative:** Given ein Tippfehler im Schlüssel, when `a-check` läuft, then Exit-Code 2 (kein stiller Default).
- **Negative (`match`):** Given ein `tech.match` mit einem anderen Wert als `substring`/`regex` **oder** ein `match: regex` mit leerer bzw. nicht kompilierbarer `pattern`, when `a-check` lädt, then Exit-Code 2.
- **Negative (Sprache):** Given ein `languages`-Schlüssel außerhalb der von [AC-FA-EXTRACT-001](#ac-fa-extract-001--sprach-backends-für-die-import-extraktion) definierten unterstützten Backends, when `a-check` lädt, then Exit-Code 2 — **statt** stiller Nicht-Extraktion (falsch-grün).
- **Happy (Auflösung):** Given ein `resolution` mit `{mode: fixed-root, roots, package_base}` für eine Sprache und ein gepunktetes Symbol dieser Sprache, when `a-check` läuft, then löst das Symbol wurzel-relativ auf seine Schicht auf (statt unaufgelöst zu bleiben) — sofern der Paket-Baum den Verzeichnis-Baum spiegelt (`AC-QA-02`-Grenze).
- **Happy (`relative`):** Given `resolution: {typescript: {mode: relative}}` und in `src/core/service.ts` der Import `../adapters/db`, when `a-check` läuft, then löst das Symbol auf `src/adapters/db` auf (Schicht der `adapters`-Globs) — eine Domänen-Datei mit diesem Import wird `core-impurity`. Grenzfall inklusive: `../../x` aus `src/core/` normalisiert auf `x` (exakt Wurzelebene, aufgelöst).
- **Boundary (`relative` Escape/Bare-Import):** Given `../../../x` aus `src/core/` (führendes `..` nach der Normalisierung) oder `import * as core from '@actions/core'` bei einem Layer-Glob `core/**`, when `a-check` läuft, then bleibt das Symbol unaufgelöst — leere Kandidatenmenge, kein Ziel-Layer, kein Geister-Befund; `tech`-Muster greifen unabhängig am Roh-Symbol (ausgewiesene Grenze, `AC-QA-02`).
- **Negative (`resolution`):** Given ein `resolution.mode` außerhalb `{path, fixed-root, relative}` (inkl. des reservierten `namespace`) **oder** `{mode: relative, roots: […]}` bzw. `{mode: relative, package_base: …}`, when `a-check` lädt, then Exit-Code 2.
- **Happy (`exclude`):** Given `exclude: ["**/*_test.go"]` und ein Tech-/Schicht-Verstoß **nur** in einer Test-Datei, when `a-check` läuft, then kein Befund (die Datei wird nicht gescannt).
- **Boundary (`exclude`):** Given eine Config **ohne** `exclude`, when `a-check` läuft, then byte-identische Ausgabe wie bisher.
- **Negative (neue Schlüssel):** Given eine **leere** `tech.adapter`-Liste, ein leerer/fehlender `tech.adapter`, ein `composition_root` mit einem Wert außerhalb `{allow, forbid}` **oder** ein ungültiger `exclude`-Glob, when `a-check` lädt, then Exit-Code 2.
- **Negative (`constructs`):** Given einen `constructs`-Eintrag mit leerem/fehlendem `pattern` oder `adapter`, unbekanntem `match`-/`composition_root`-Wert **oder** einer als Regex nicht kompilierbaren `pattern`, when `a-check` lädt, then Exit-Code 2 ([AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)).
- **Negative (`shapes`):** Given einen `shapes`-Eintrag mit leerem `files`, unbekanntem `dialect`/`mode`, leerem `allow` bei `mode: allow-statements`, `allow` bei `mode: exact` **oder** einer als Regex nicht kompilierbaren `allow`-Angabe, when `a-check` lädt, then Exit-Code 2 ([AC-FA-RULE-012](#ac-fa-rule-012)).
- **Happy (`target_by_file`):** Given `layers` mit `app-internal: {globs: ["app/**/internal/**"], role: domain}` vor `app: ["app/**"]`, `resolution.kotlin: {mode: fixed-root, package_base: dev.example, roots: […], target_by_file: true}`, die Datei `app/src/main/kotlin/dev/example/app/internal/Secret.kt` und in `adapters/persistence/…/Peek.kt` den Import `dev.example.app.internal.Secret` bei nicht erlaubter Kante `persistence → app-internal`, when `a-check` läuft, then ein Befund `wrong-direction: persistence -> app-internal` und Exit-Code 1.
- **Boundary (ohne Schalter):** Given dieselbe Konfiguration ohne `target_by_file`, when `a-check` läuft, then `gesamt: 0 Befund(e)` und eine Ausgabe, die byte-gleich ist zu der vor dieser Anforderung.
- **Boundary (keine tragende Datei):** Given `target_by_file: true` und einen Import, den keine gescannte Datei trägt (ein Phantom, ein Paket-Import `a.b.*`, eine von `exclude` ausgenommene Datei), when `a-check` läuft, then bleibt seine Zielauflösung wie ohne den Schalter; given eine reale Datei in **keiner** Schicht, then ist das Ziel extern; given mehrere tragende Dateien in **verschiedenen** Schichten (`Foo.kt` neben `Foo.java`), then bleibt die Auflösung wie ohne den Schalter.
- **Boundary (Mehrdeutigkeit):** Given `target_by_file: true` und dasselbe Symbol real in **zwei** Schichten (`expect`/`actual` über zwei Module verschiedener Schichten), when `a-check` läuft, then Exit-Code **2** wie bei jeder echten Mehrdeutigkeit — auch dort, wo ohne den Schalter ein Rückzug eine Seite verborgen hätte.
- **Negative (`target_by_file`):** Given `target_by_file` mit einem anderen Wert als unzitiertem `true` oder `false` (auch leer, `null`, `"true"`, `yes`) oder `true` bei einem anderen `mode` als `fixed-root`, when `a-check` lädt, then Exit-Code **2**.
- **Happy (Multi-Modul disjunkt):** Given `mode: fixed-root` mit ≥ 2 `roots` + geteiltem `package_base` und disjunkten Paket-Sub-Namespaces je Modul (KMP: `mod-a/…/domain`, `mod-b/…/application` mit flachen Modul-Globs), when eine `domain`-Datei `com.ex.application.B` importiert, then löst der FQN datei-mengen-bewusst auf das reale Modul (Schicht `application`) auf und die verbotene Kante wird gemeldet (Exit 1) — **statt** stiller Fehlklassifikation (vor der datei-mengen-bewussten Auflösung: 0 Befunde, `AC-QA-02`).
- **Happy (Split-Package / Top-Level-Symbol):** Given `mode: fixed-root` mit ≥ 2 `roots`, ein **Split-Package** über zwei Schicht-Roots (`ports`, `adapters`) und ein Kotlin-Top-Level-Symbol, dessen Datei **≠** Symbolname ist (Extension-Fun `asJdbc` bzw. Zweitklasse), **genau in einem** Root deklariert, when eine Datei es importiert, then löst der FQN über die reale Top-Level-Deklaration auf die Schicht dieses Roots auf — **kein Exit 2** (vor der deklarations-bewussten Auflösung: Exit 2). Trägt Root A eine gleichnamige Datei, die das Symbol **nicht** deklariert, und Root B die echte Deklaration, then löst er auf **Root B**.
- **Boundary (Mehr-Wurzel, gleiche Schicht):** Given denselben FQN real unter ≥ 2 Roots, die **dieselbe** Schicht treffen (`expect`/`actual`), when `a-check` läuft, then löst er sauber auf — kein Exit 2.
- **Boundary (Split-Package ohne Deklaration):** Given ein Symbol, dessen Paket-Verzeichnis unter ≥ 2 Roots existiert, das aber in **keiner** gescannten Datei als Top-Level-Deklaration auftaucht, when `a-check` läuft, then bleibt es **extern** — kein Exit 2, kein Befund (fail-open, `AC-QA-02`).
- **Negative (Mehr-Wurzel, echte Mehrdeutigkeit):** Given denselben FQN real **auflösend** unter ≥ 2 Roots in **verschiedenen** Schichten (bei deklarations-bewussten Backends: real **deklariert** in ≥ 2 Roots), when `a-check` läuft, then Exit-Code 2 **nach dem Scan** (fail-closed, ein FQN muss in höchstens eine Schicht auflösen) — stderr nennt die Mehrdeutigkeit, kein Befund auf stdout.

**Out-of-Scope:** `target_by_file` als Default und für Ziele ohne gescannte Datei (verschachtelte Klassen, `object`-Member, Paket-Imports); Vererbung/Includes zwischen Config-Dateien; per-Root `package_base`; der
reservierte Namespace-Index-Modus; die deklarations-bewusste Auflösung ist auf **Kotlin**
begrenzt (übrige Backends: package==directory, kein Deklarations-Index); die Auflösung
verschachtelter-Klassen-Importe, `object`-Member und datei-tiefer Globs bleiben heuristische
Grenzen (`AC-QA-02`).

### AC-FA-DIST-001 — Distribution: Image, `--print-mk`, `a-check.mk`

**Beschreibung:** `a-check` wird als GHCR-Image (distroless/static,
digest-gepinnt) verteilt — für die Plattformen **`linux/amd64` und `linux/arm64`**. Der
veröffentlichte Digest ist der des **Image-Index**: **ein** Pin, der auf beiden Plattformen
auflöst; Docker Desktop auf macOS mit Apple Silicon zieht daraus `linux/arm64`. Veröffentlicht
wird das Bild, das **getestet** wurde — auf jeder Plattform dasselbe, nicht ein zweiter Bau.
`a-check --print-config` gibt ein kommentiertes
`.a-check.yml`-Gerüst aus; `a-check --print-mk` gibt ein `a-check.mk` mit dem
**aktuell digest-gepinnten** Image, einem `a-check`-Scan-Target **und** einem
`a-check-graph`-Target aus. Konsumenten `include a-check.mk` und liefern
`.a-check.yml` — keine Skript-Kopie. Das `a-check-graph`-Target ruft
`--print-graph` auf ([AC-FA-CLI-002](#ac-fa-cli-002--architektur-graph-ausgabe):
Architektur-Graph als Mermaid nach stdout, read-only, kein Scan) und teilt dieselbe
digest-gepinnte `A_CHECK_IMAGE`-Variable — kein zweiter Digest, keine Skript-Kopie.

**Akzeptanzkriterien:**

- **Happy:** Given das Image, when `a-check --print-mk` läuft, then ein `include`-bares Makefile-Fragment mit digest-gepinntem `A_CHECK_IMAGE` und einem `a-check`-Scan-Target auf stdout.
- **Happy (Graph-Target):** Given das erzeugte `a-check.mk` in einem Konsumenten-`Makefile` eingebunden, when `make a-check-graph` läuft, then ein Mermaid-`flowchart` auf stdout (read-only, kein Scan), Exit-Code 0 — dasselbe `A_CHECK_IMAGE` wie das `a-check`-Scan-Target, kein Schreibzugriff auf den Baum.
- **Boundary:** Given `a-check --print-config`, when es läuft, then ein dekodierbares `.a-check.yml`-Gerüst, **schreibt nichts** (read-only).
- **Negative:** Given `--print-mk` mit einem zusätzlichen unbekannten Flag, when aufgerufen, then Exit-Code 2.
- **Boundary (Plattformen):** Given der veröffentlichte Index-Digest, when ihn ein Host mit `linux/amd64` und einer mit `linux/arm64` ziehen und denselben Scan ausführen, then läuft auf beiden dasselbe Release mit byte-identischer Ausgabe und gleichem Exit-Code; der Index nennt genau diese zwei Plattformen.
- **Negative (Plattform-Test):** Given der Image-Test schlägt auf einer der zwei Plattformen fehl, when die Release-Pipeline läuft, then erhält das Bild **keinen** Versions-Tag `vX.Y.Z` in der Registry, und das Release ist fehlgeschlagen — ein auf einer Plattform ungetestetes Bild trägt keine Version.

**Out-of-Scope:** Nicht-Docker-Distribution (Binary-Releases, auch native macOS- oder
Windows-Binaries); weitere Plattformen (`linux/arm/v7`, `s390x`, `ppc64le`); Signaturen und
Herkunfts-Attestierungen am Bild; ein Datei-schreibendes oder Browser-öffnendes Graph-Target (`a-check-graph` schreibt nur nach stdout, Umleiten ist Nutzer-Sache); weitere Ausgabeformate (`--graph-format` DOT/Graphviz) — eigener Folge-Slice.

### AC-FA-DIST-002 — Docker-Hub-Spiegel

<a id="ac-fa-dist-002"></a>

**Beschreibung:** Das Release-Image wird zusätzlich nach `docker.io/pt9912/a-check`
gespiegelt. **Zusage ist dasselbe Bild, nicht ein zweiter Bau:** gespiegelt wird
der Inhalt, der bereits auf GHCR liegt — der **Image-Index unverändert kopiert**, mit allen
Plattformen aus [AC-FA-DIST-001](#ac-fa-dist-001--distribution-image---print-mk-a-checkmk).
Die Gleichheits-Größe ist der **Index-Digest**: Ein unverändert kopierter Index trägt auf beiden
Registries denselben Digest, und dieser Digest deckt jede Plattform mit ab. Ein Neu-Push aus dem
lokalen Bildspeicher hält das nicht — er schreibt die Bilder neu und kann Plattformen verlieren.
Die Pipeline prüft die Gleichheit **nach** dem Spiegeln und **fail-closed**: schlägt sie fehl,
ist das Release fehlgeschlagen.

**Der Spiegel steht nach dem GHCR-Push**, damit die Quelle nie hinter dem
Spiegel zurückliegt.

**Die Pin-Stellen dieses Repos bleiben GHCR-gebunden**
([AC-QA-03](#ac-qa-03--reproduzierbarkeit)): `a-check.mk`, beide READMEs und
`version.md#aktuell` nennen den GHCR-Digest. Weil der Spiegel den Index unverändert kopiert
und die Pipeline die Gleichheit des Index-Digests prüft, löst **derselbe** Digest auch auf dem
Spiegel auf. Die Hub-Seite sagt das.

**Die Darstellung ist nicht Teil der Zusage.** Kurztext und Overview-Seite
werden gesetzt, aber ein Fehlschlag macht kein Release rot: das Bild ist die
Zusage, der Beschreibungstext ist Präsentation.

**Akzeptanzkriterien:**

- **Happy:** Given ein stabiles Release, when die Pipeline läuft, then liegt derselbe Image-Index auf beiden Registries: der **Index-Digest** ist identisch und nennt beide Plattformen — geprüft nach dem Spiegeln, Exit 0.
- **Boundary:** Given ein Prerelease, when die Pipeline läuft, then wird gespiegelt, aber **kein** `:latest` gesetzt — wie auf GHCR ([AC-FA-DIST-001](#ac-fa-dist-001--distribution-image---print-mk-a-checkmk)).
- **Negative:** Given ein Spiegeln, das fehlschlägt oder dessen Index-Digest abweicht, when die Pipeline läuft, then **Exit ≠ 0** und das Release gilt als fehlgeschlagen; die Meldung nennt den bereits veröffentlichten GHCR-Digest, damit der gültige Teilstand sichtbar bleibt.
- **Negative (Darstellung):** Given der Metadaten-Upload wird abgelehnt (Token-Scope zu eng), when die Pipeline läuft, then bleibt das Release **grün**, und der Fehlschlag wird als Warnung mit wahrscheinlicher Ursache gemeldet — nicht verschwiegen.

**Out-of-Scope:** Eine Docker-Hub-Kategorie per Automatik (die Upload-Action hat dafür keinen Input; sie bleibt eine Entscheidung im Web-UI und steht als Text im `packaging/`-README); ein Spiegel auf weitere Registries.

### AC-FA-CONF-002 — Port-Scope-Meldung je Schicht quittieren

<a id="ac-fa-conf-002"></a>

**Verfeinert:** [AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml) um einen
Schlüssel am Schicht-Objekt und [AC-FA-RULE-010](#ac-fa-rule-010--port-lokalität-regel-port-locality)
um den Umgang mit der Port-Scope-Diagnose. Anlass ist ein Konsument, dessen app-weite Ports die
Meldung dauerhaft und erwartbar auslösen: eine Meldung, die jeder Lauf wiederholt und die niemand
mehr liest, verdeckt die eine neue, die zählt.

**Beschreibung:** Ein `layers`-Eintrag in Objekt-Form, dessen **effektive Rolle** `port` ist
(explizit oder per Namens-Inferenz,
[AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)), darf die
**Port-Scope-Diagnose** ([AC-FA-RULE-010](#ac-fa-rule-010--port-lokalität-regel-port-locality),
advisory auf stderr) für **diese Schicht** quittieren. Der Schlüssel `acknowledge` ist eine Map
**Meldung → Begründung**; zugelassen ist genau ein Schlüssel, `port-scope`, und sein Wert ist eine
Begründung als String, die nach Entfernen von Leerraum **nicht leer** ist. Die Form ist als Map
angelegt, damit sich weitere Meldungen später am selben Schlüssel quittieren lassen; **zugesagt** ist
das nicht — heute meldet ein einziger Konsument das Rauschen einer einzigen Meldung.

Eine Schicht **löst die Meldung aus**, wenn mindestens einer ihrer Port-Globs in der Diagnose
steht. Die Quittierung macht die Meldung **kürzer, nicht stumm**: an die Stelle der Zeilen je
Port-Glob dieser Schicht tritt **eine** Zeile, die die **Schicht**, die **Begründung**, die Zahl
ihrer auslösenden Port-Globs und deren **Ursache(n)** nennt; gezählt und benannt werden nur die
auslösenden Globs. Die Abhilfe-Zeile einer Ursache steht, solange **mindestens ein nicht
quittierter** Port-Glob diese Ursache trägt. Die Kopfzeile zählt **alle** auslösenden Port-Globs,
auch die quittierten — die Zahl bleibt die des Defekts. Löst eine Schicht die Meldung gar nicht aus,
obwohl sie `acknowledge` trägt, ist das eine **überflüssige Quittierung**: sie wird als eigene Zeile
gemeldet (Schicht und Begründung genannt), auch wenn sonst keine Meldung entsteht, damit sie nicht
unbemerkt veraltet. Die Quittierung betrifft **nur** die Meldung — `port-locality` prüft weiter
genau so viel wie vorher, und der Exit-Code ändert sich durch sie nie.

**Akzeptanzkriterien:**

- **Happy:** Given eine Port-Schicht, deren Port-Globs die Port-Scope-Meldung auslösen, und
  `acknowledge: {port-scope: "app-weite Ports, bewusst"}` an dieser Schicht, when `a-check` läuft,
  then steht auf stderr **eine** Zeile für diese Schicht mit Schichtname, Begründung, Zahl der
  Port-Globs und Ursache, **keine** Zeile je Port-Glob und keine Abhilfe-Zeile für sie; Exit-Code und
  Befunde sind **gleich** denen ohne die Quittierung.
- **Boundary:** *(je Schicht)* Given zwei Port-Schichten, die die Meldung auslösen, und eine
  Quittierung nur an der ersten, when `a-check` läuft, then ist die erste Schicht in einer Zeile
  quittiert und die zweite mit ihren Zeilen je Port-Glob und der Abhilfe gemeldet (die Quittierung
  gilt je Schicht, nicht für die Meldung insgesamt); löst nur **ein Teil** der Port-Globs einer
  quittierten Schicht aus, then nennt ihre Zeile nur diese.
- **Boundary (überflüssig):** Given eine Quittierung an einer Schicht, die die Meldung **nicht**
  auslöst — auch dann, wenn sonst **keine** Meldung entsteht —, when `a-check` läuft, then meldet
  `a-check` eine Zeile „Quittierung ohne Anlass“ mit Schichtname und Begründung, Exit-Code
  unverändert; teilen zwei Schichten denselben Port-Glob, then wird er **jeder** Schicht zugerechnet,
  die ihn trägt, und keine der beiden gilt deshalb als überflüssig.
- **Negative:** Given `acknowledge` an einer Schicht, deren effektive Rolle **nicht** `port` ist, an
  einer Schicht in der Listen-Form (ohne Objekt), mit einem anderen Schlüssel als `port-scope`, mit
  einer Begründung, die fehlt, `null` oder kein String ist oder nur aus Leerraum besteht, oder mit
  einem `acknowledge`, das keine Map, eine leere Map oder ein doppelter Schlüssel ist, when
  `a-check` läuft, then Exit-Code **2** mit einer Meldung, die Schicht und Fehler nennt — wie jeder
  Verstoß des strikten Schemas.
- **Determinismus:** Given dieselbe Konfiguration und derselbe Quellbaum, when `a-check` zweimal
  läuft, then ist die Ausgabe byte-identisch ([AC-QA-01](#ac-qa-01--determinismus)).

**Out-of-Scope:** das Quittieren der übrigen Diagnosen (Abdeckung, Grenze, Auflösung) — ohne zweiten
Beleg wäre ein verallgemeinerter Entwurf geraten; ein **stummes** Quittieren und ein Schalter für alle
Hinweise (ein Schweigen verdeckte, was die Meldung sichtbar macht); eine Quittierung je Port-Glob
oder je Befund (die Schicht ist die Einheit, in der ein Konsument das Rauschen kennt); eine Änderung
von `port-locality` und der Scope-Ableitung; eine Übergangsform für ältere Versionen — ein `a-check`,
der den Schlüssel nicht kennt, lehnt ihn wie jeden unbekannten Schlüssel ab
([AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml)); **gedeckt** ist die Quittierung
nicht gegen einen später **hinzukommenden** Port-Glob derselben Schicht — sie gilt für alle Globs der
Schicht, und die Zeile nennt nur ihre Zahl.

### AC-FA-CONF-003 — Regel-Kennungen und Schichten je Befund

<a id="ac-fa-conf-003"></a>

**Verfeinert:** [AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml) um den Block
`rule_ids` und das Feld `id` an Einträgen von `tech`, `constructs` und `shapes`, und
[AC-FA-CLI-001](#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes) um ein Anhängsel der Befundzeile.
Anlass: Ein Projekt führt eigene Architekturregeln mit eigenen Kennungen und will jeden Befund einer
davon zuordnen. Ein fester Regelname wie `wrong-direction` steht für mehrere davon, je nachdem, zwischen
welchen Schichten die Kante liegt, und nicht jede Meldung nennt beide Schichten.

**Beschreibung:** Jeder Befund trägt eine **Quellschicht** (die Schicht der Datei, in der er steht) und
eine **Zielschicht** (die Schicht, auf die die beanstandete Abhängigkeit zeigt). Was die Regel nicht
bestimmt, bleibt **leer**: eine Datei ohne Schicht, ein Ziel außerhalb des Repos, eine Regel ohne Ziel
(etwa `construct-leak`), ein Befund an der Konfigurationsdatei. Ein erfundener Name steht dort nie.

`rule_ids` ist eine Liste von Einträgen `{from, to, rule, id}` mit Pflichtfeld `id` und mindestens einem
der drei anderen. `from` und `to` nennen eine Schicht oder, wenn keine Schicht so heißt, eine Rolle
([AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)), `rule` einen Regelnamen.
Ein Befund erhält die `id` des **ersten** Eintrags, dessen genannte Felder alle passen; eine leere
Schicht passt auf nichts. Ein `id` an einem `tech`-, `constructs`- oder `shapes`-Eintrag gilt für die
Befunde `tech-leak`, `construct-leak` bzw. `shape-*` dieses Eintrags und geht `rule_ids` vor.

Führt die Konfiguration **mindestens eine** Kennung, trägt **jede** Befundzeile hinter der Meldung
Kennung, Quell- und Zielschicht in derselben Form; ohne Kennung bleibt die Ausgabe unverändert. Die
Zuordnung ändert weder, was ein Befund ist, noch ihre Zahl oder den Exit-Code.

**Akzeptanzkriterien:**

- **Happy:** Given `rule_ids: [{from: app, to: adapter, id: R-01}]` und eine `app`-Datei, die aus der Adapter-Schicht `persistence` importiert, when `a-check` läuft, then trägt der Befund `app-impurity` die Kennung `R-01`, die Quellschicht `app` und die Zielschicht `persistence`; jede andere Befundzeile desselben Laufs trägt das Anhängsel ebenfalls, mit `-` für leere Werte.
- **Boundary:** *(Vorrang)* Given zwei passende `rule_ids`-Einträge, when der Befund entsteht, then gilt der zuerst deklarierte; given zusätzlich ein `tech`-Eintrag mit `id: T-01`, when er einen `tech-leak` erzeugt, then trägt dieser `T-01`.
- **Boundary (Schicht vor Rolle):** Given die Schichten `app` und `rules`, beide mit Rolle `app`, und `{from: app, id: A}`, when ein Befund aus `rules` entsteht, then bleibt seine Kennung leer; hieße keine Schicht `app`, träfe der Eintrag beide.
- **Boundary (ohne Kennung):** Given eine Konfiguration ohne `rule_ids` und ohne `id`, when `a-check` läuft, then sind stdout, stderr und Exit-Code byte-gleich zu vorher.
- **Negative:** Given einen Eintrag ohne `id` oder nur mit `id`, eine `id`, die kein nicht leerer String der Form `[A-Za-z0-9][A-Za-z0-9._:/-]*` ist, ein `from`/`to`, das weder Schicht noch Rolle ist, einen unbekannten Regelnamen oder Schlüssel, ein `rule` mit einem `from`/`to`, das diese Regel nie füllt, **oder** ein leeres `rule_ids`, when `a-check` lädt, then Exit-Code **2** mit einer Meldung, die Eintrag und Fehler nennt.

**Out-of-Scope:** Kennungen für Hinweise (sie sind keine Befunde); eine Kennung **statt** des
Regelnamens; `id` an Einträgen anderer Blöcke (`rule` mit `from` deckt sie); die Kennung eines
`tech`-Eintrags an einer Reinheits-Regel, die sein Muster auslöst; eine Meldung über Befunde ohne
Kennung, über verdeckte `rule_ids`-Einträge oder über Einträge zu nicht eingeschalteten Regeln.

### AC-FA-CONF-004 — Befristete Ausnahmen (`exceptions`)

<a id="ac-fa-conf-004"></a>

**Verfeinert:** [AC-FA-CONF-001](#ac-fa-conf-001--konfigurationsdatei-a-checkyml) um den Block
`exceptions` und [AC-FA-CLI-001](#ac-fa-cli-001--aufruf-scan-wurzel-und-exit-codes) um den Schalter
`--today` und die Zählung für den Exit-Code. Anlass: Ein Team nimmt einen Verstoß bewusst und auf Zeit hin.
`allow`, `markers.ignore_symbols` und `exclude` können das nur ohne Ablauf, Owner und Begründung, und der Verstoß
verschwindet aus der Ausgabe.

**Beschreibung:** `exceptions` ist eine Liste von Einträgen mit den Pflichtfeldern `id`, `rule` (ein Regelname),
`scope` (ein Datei-Glob), `owner`, `reason`, `approved_by` und `expires` (`JJJJ-MM-TT`, der letzte Tag, an dem sie
gilt) und den optionalen Feldern `symbol`, `pattern` und `ref`. Eine Ausnahme **trifft** einen Befund, wenn Regelname und
Datei passen und, wo `symbol` oder `pattern` steht, Symbol bzw. Muster des Befunds genau diesem Wert gleichen.

- **Gedeckt:** Trifft eine gültige Ausnahme einen Befund, bleibt er in jeder Berichtsform sichtbar, nennt die
  Ausnahme und zählt nicht für den Exit-Code. Treffen mehrere, gilt die zuerst deklarierte gültige.
- **Abgelaufen:** Eine Ausnahme, deren `expires` vor dem **Stichtag** liegt, deckt nichts mehr und ist selbst ein
  Befund (`exception-expired`).
- **Ungenutzt:** Eine gültige Ausnahme, die keinen Befund trifft, ist ein Befund (`exception-unused`).
- **Stichtag** ist der Wert von `--today JJJJ-MM-TT`, ohne den Schalter das heutige Datum in UTC. Führt die
  Konfiguration `exceptions`, nennt jede Berichtsform den Stichtag.

Ohne `exceptions` ist die Ausgabe unverändert und hängt von keinem Datum ab.

**Akzeptanzkriterien:**

- **Happy:** Given eine vollständige Ausnahme `{id: EX-1, rule: app-impurity, scope: "app/**", expires: 2027-01-31, …}` und genau ein Befund `app-impurity` unter `app/`, when `a-check --today 2027-01-31` läuft, then steht der Befund als „gedeckt durch EX-1“ in der Ausgabe und der Exit-Code ist 0; when `--format json` oder `junit`, then trägt der Bericht den Befund, die Ausnahme mit allen Feldern und den Stichtag.
- **Boundary:** *(abgelaufen)* Given dieselbe Ausnahme, when `a-check --today 2027-02-01` läuft, then sind der Befund `app-impurity` und ein Befund `exception-expired` offen, Exit-Code 1.
- **Boundary (ungenutzt):** Given eine gültige Ausnahme, deren Verstoß behoben ist, when `a-check` läuft, then ein Befund `exception-unused` und Exit-Code 1; ist sie zugleich abgelaufen, then nur `exception-expired`.
- **Boundary (Symbol):** Given zwei Befunde derselben Regel unter `scope` mit verschiedenen Symbolen und eine Ausnahme mit dem `symbol` des einen, when `a-check` läuft, then ist nur dieser gedeckt, der andere bleibt offen, Exit-Code 1.
- **Boundary (Muster):** Given zwei `construct-leak` verschiedener Muster in einer Datei und eine Ausnahme mit dem `pattern` des einen, when `a-check` läuft, then bleibt der andere offen, Exit-Code 1.
- **Boundary (eine Zeile, zwei Verstöße):** Given zwei Verstöße, die ohne Ausnahme zu **einer** Befundzeile zusammenfallen, und eine Ausnahme, die nur einen trifft, when `a-check` läuft, then steht der andere als offener Befund in der Ausgabe, Exit-Code 1.
- **Boundary (ohne `exceptions`):** Given eine Konfiguration ohne den Block, when `a-check` mit und ohne `--today` läuft, then sind stdout, stderr und Exit-Code in jeder Berichtsform byte-gleich zu vorher.
- **Negative:** Given ein fehlendes, leeres oder doppeltes Pflichtfeld, ein leeres optionales, ein unbekannter Schlüssel, zwei Einträge mit derselben `id`, ein `expires`, das kein Kalendertag der Form `JJJJ-MM-TT` ist, ein unbekannter Regelname, eine Regel als `rule`, deren Befunde an der Konfigurationsdatei stehen (`shape-unused`, `root-unmatched`, `exception-expired`, `exception-unused`), ein `symbol` oder `pattern` an einer Regel, deren Befunde nie eines tragen, ein `scope` außerhalb der Scan-Wurzel **oder** ein leeres `exceptions`, when `a-check` lädt, then Exit-Code **2** mit einer Meldung, die Eintrag und Fehler nennt; given ein `--today`, das kein Kalendertag ist, neben `--version` oder einem `--print-*`-Schalter oder **hinter** dem Pfad steht, then Exit-Code **2** und nichts auf stdout.

**Out-of-Scope:** Ausnahmen für Hinweise (sie ändern keinen Exit-Code; die Port-Scope-Meldung hat ihre
Quittierung, [AC-FA-CONF-002](#ac-fa-conf-002)); verbotene Kombinationen von Regel und Schicht; eine Höchstdauer oder
eine Höchstzahl gedeckter Befunde; eine Ausnahme, die feiner ist als der Befund — fasst eine Regel mehrere Verstöße in
einem Befund zusammen (`cycle`, `shape-differs`, `forbidden-construct`) oder verdeckt sie eine nachrangige, deckt die Ausnahme sie
mit —; die Prüfung, ob `owner`, `approved_by` oder `ref` zu einer echten Person oder einem
offenen Vorgang gehören; eine Vorwarnung vor dem Ablauf; das Ansprechen über die Kennungen aus
[AC-FA-CONF-003](#ac-fa-conf-003); ein Schalter im Fragment aus `--print-mk`.

## 4. Nichtfunktionale Anforderungen

### AC-QA-01 — Determinismus

Identische Eingabe (Repo-Stand + `.a-check.yml` + Image-Digest) ⇒
byte-identische Ausgabe und identischer Exit-Code. Befunde sind stabil sortiert.
Führt die Konfiguration `exceptions` ([AC-FA-CONF-004](#ac-fa-conf-004)), gehört der **Stichtag** zur
Eingabe; `--today` legt ihn fest.

### AC-QA-02 — Hermetik und ehrliche Heuristik-Grenze

Der Scan ist **text-basiert** (keine Sprach-Toolchain), läuft **netzlos**
(`--network none`) im distroless/static-Image und schreibt nie ins geprüfte
Repo. Die Heuristik-Grenzen (z. B. ein framework-fremdes `Queue.h` unter einem
`Q[A-Za-z]`-Muster) werden **dokumentiert** statt verschwiegen; eine
Allowlist/Marker-Ausnahme ist konfigurierbar.

### AC-QA-03 — Reproduzierbarkeit

Das **Image** wird per `@sha256:`-Digest referenziert; die Pin-Hebung ist ein
bewusster Commit (analog der Pin-Politik der Konsumenten-Repos). Die im Repo
**committete** `a-check.mk` trägt den Digest des aktuellen Release
([`version.md#aktuell`](../version.md#aktuell)).

Das von `--print-mk` **erzeugte** Fragment trägt dagegen **keinen konkreten
Digest**, sondern einen **Platzhalter** mit Bezugsquelle. Grund: ein Binary kann
den Digest des Image, in dem es läuft, strukturell nicht kennen — der Digest
entsteht erst beim Push, das Binary ist vorher gebaut. Ein
eingebackener Digest nennt darum **immer den Vorgänger** und sieht dabei
autoritativ aus. Der Platzhalter erzwingt stattdessen genau den bewussten
Commit, den dieser Abschnitt ohnehin verlangt.

- **Happy:** Given ein Release-Image, when `--print-mk` läuft, then enthält die Ausgabe keinen `@sha256:`-Wert eines anderen Release, sondern einen als solchen erkennbaren Platzhalter samt Bezugsquelle.
- **Boundary:** Given die committete `a-check.mk`, when sie gelesen wird, then trägt sie den vollen Digest des aktuellen Release — sie ist das gepinnte Artefakt, das erzeugte Fragment die Vorlage dafür.
- **Negative:** Given ein Konsument übernimmt das Fragment unverändert, when `make a-check` läuft, then bricht der Aufruf sichtbar am Platzhalter ab, statt still ein fremdes Release zu ziehen.
- **Out-of-Scope:** einen korrekten Eigen-Digest zur Laufzeit ermitteln (netzlos nicht möglich; der Host kennt ihn über `docker inspect`, das Binary nicht); die Pin-Hebung beim Konsumenten automatisieren.

## 5. Globale Out-of-Scope-Punkte

Nicht-Anforderungen, die für das Gesamtsystem gelten — im Unterschied zu den Out-of-Scope-Punkten
je Anforderung in §3/§4, die nur den jeweiligen AC begrenzen.

- `a-check` ersetzt keine sprach-eigene, compile-time durchgesetzte Modulgrenze (z. B. Gradle-Module
  in `d-migrate`), sondern ergänzt sie um die feingranularen Fitness-Functions, die der Compiler
  nicht abdeckt (laterale Adapter-Kanten, Port-Disziplin) — siehe §1.
- `a-check` ist eine **Heuristik**, kein vollständiger Sprach-Parser
  ([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). Sie arbeitet auf vier Ebenen:
  extrahierte **Importe** (Schicht-, Kanten- und Tech-Regeln), **Roh-Text** gescannter Quellen
  ([AC-FA-RULE-011](#ac-fa-rule-011--konstrukt-monopol-regel-construct-leak)), die
  **normalisierte Anweisungsfolge** ausdrücklich benannter Dateien
  ([AC-FA-RULE-012](#ac-fa-rule-012)) und **Abhängigkeits-Aufrufe** im Text benannter Build-Dateien
  ([AC-FA-EXTRACT-002](#ac-fa-extract-002)). Auf keiner der vier Ebenen wertet sie die **Semantik**
  der geprüften Sprache oder eines Build-Werkzeugs aus. Die Gradle-Konventionen, die sie für
  Build-Dateien annimmt — wo ein Projektpfad liegt und wofür die Kurzform `kotlin("…")` steht —, sind
  in [AC-FA-EXTRACT-002](#ac-fa-extract-002) benannt; der Ort eines Moduls ist per Konfiguration
  überschreibbar.
- Kein Auto-Fix/keine Reparatur von Architekturverstößen — es gibt keinen deterministisch
  ableitbaren Fix (siehe [AC-FA-CLI-002](#ac-fa-cli-002--architektur-graph-ausgabe)).

## 6. Glossar

Begriffe, die in diesem Lastenheft feststehend verwendet werden — Definitionen aus §3/§4
übernommen, nicht neu festgelegt.

| Begriff | Bedeutung im Lastenheft |
|---|---|
| **Schicht-Rolle** | Eine von `domain`/`port`/`adapter`/`app`, die eine Schicht trägt (explizit via `role:` oder aus dem Namen abgeleitet) und bestimmt, welche Reinheits-Regel auf sie angewandt wird ([AC-FA-RULE-006](#ac-fa-rule-006--schicht-rollen-generische-regel-anwendung)). |
| **Sub-Einheit** | Ein Verzeichnis (nie ein Dateiname) innerhalb einer Adapter-Schicht, relativ zu deren Glob-Präfix unterschieden; trennt, welche Importe innerhalb derselben Schicht als lateral gelten ([AC-FA-RULE-002](#ac-fa-rule-002--keine-lateralen-adapter-kanten-regel-lateral-adapter)). |
| **Composition Root** | Der konfigurierte Ort, an dem Verdrahtung (DI) stattfinden darf und der von der `tech`-Kapselung standardmäßig ausgenommen ist (`composition_root: allow` \| `forbid`, siehe [AC-FA-RULE-003](#ac-fa-rule-003--tech-kapselung-regel-tech-leak)). |
| **driving / driven** | Die Betriebsrichtung eines `adapter` (`driving` = treibt die Anwendung an, `driven` = wird von ihr angesteuert) — orthogonal zur Rolle, nicht zu verwechseln mit `inbound`/`outbound` an einem `port` ([AC-FA-RULE-008](#ac-fa-rule-008--richtungs-dimension-regel-port-direction-mismatch)). |
| **Heuristik-Grenze** | Eine dokumentierte, bewusste Lücke der text-basierten Extraktion (kein Sprach-Parser) — wird ausgewiesen statt verschwiegen ([AC-QA-02](#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)). |
| **Sollform** | Die ausdrücklich erlaubte Anweisungsfolge einer benannten Datei — als Liste erlaubter Anweisungen oder als Sollform-Datei; geprüft wird nach Normalisierung, alles Unbekannte ist ein Befund ([AC-FA-RULE-012](#ac-fa-rule-012)). |
| **Ausnahme** | Ein Eintrag in `exceptions`: ein Verstoß, den ein Team bis zu einem Ablaufdatum hinnimmt. Der Befund bleibt sichtbar und zählt nicht für den Exit-Code ([AC-FA-CONF-004](#ac-fa-conf-004)). Nicht zu verwechseln mit `allow`, das eine Kante dauerhaft erlaubt. |
| **Stichtag** | Der Tag, gegen den `expires` einer Ausnahme geprüft wird: der Wert von `--today`, sonst das heutige Datum in UTC ([AC-FA-CONF-004](#ac-fa-conf-004)). |

## 7. Historie

Regeln dieser Sektion: Ab Status `Accepted` ist **jede** Änderung an diesem Dokument eine
Vertragsänderung — auch das **Hinzufügen** einer Anforderung. Sie entsteht nur aus einem Change
Request, nie aus einer ADR oder einem Slice. Fußabdruck je angenommenem CR: Versions-Bump oben plus
eine Zeile hier (Baseline-Regelwerk `grundlagen-source-precedence.md` §Spec-Stratifizierung).

| Version | Datum | Änderung |
|---|---|---|
| 0.1.0 | 2026-06-20 | Erstfassung (Bootstrap): Zweck/Inventur, fünf universelle Hexagon-Regeln (`AC-FA-RULE-001…005`), Sprach-Extraktion, CLI, Config, Distribution (`--print-mk`/`a-check.mk`); NFAs Determinismus/Hermetik/Reproduzierbarkeit. |
| 0.2.0 | 2026-06-22 | `AC-FA-RULE-004` neu gefasst: Ports **dürfen** Domänen-/Kern-Typen referenzieren (Sprache des Kerns; `ports → core` per deklarierter Kante), `port-impurity` trennt scharf gegen Adapter-/Tech-Importe. Motiviert durch die Vier-Repo-Evidenz (b-cad/d-migrate-Ports referenzieren die Domäne). |
| 0.3.0 | 2026-06-22 | Neu `AC-FA-RULE-006` (Schicht-Rollen): die Reinheits-Regeln dispatchen über eine Layer-Rolle (`domain`/`port`/`adapter`, aus `role:` oder Namens-Inferenz) — generalisiert `AC-FA-RULE-001`/`AC-FA-RULE-002`/`AC-FA-RULE-004` namens-unabhängig (welle-10a). `AC-FA-CONF-001`-Schema: `layers`-Eintrag als Glob-Liste **oder** `{globs, role}`. |
| 0.4.0 | 2026-06-22 | `AC-FA-RULE-006`: `lateral-adapter` jetzt **vollständig** namensunabhängig — Adapter-Sub-Einheiten werden relativ zum Schicht-Glob-Präfix unterschieden (statt am Literal `adapters`); `adapterSeg`-Generalisierung aus dem Out-of-Scope eingelöst (welle-10b). |
| 0.5.0 | 2026-06-22 | Neu `AC-FA-RULE-007` (Rolle `app` + strenge `domain`): `app` darf `domain`+`port`, aber keinen Adapter/Tech (neuer Befund `app-impurity`); `domain` verschärft — Import auf `app`/`port`/`adapter`/Tech ist `core-impurity`, kategorisch („Domäne kennt keine Ports"). Erweitert `AC-FA-RULE-006`, schärft `AC-FA-RULE-001` (welle-10b). |
| 0.6.0 | 2026-06-23 | Neu `AC-FA-RULE-008` (Driving/Driven-Port-Richtung): optionale `direction` ∈ {`driving`, `driven`} auf `port`-/`adapter`-Schichten, **orthogonal** zur Rolle; neuer Befund `port-direction-mismatch` (ein Adapter spricht nur Ports seiner Richtung). Ohne `direction` keine Prüfung (rückwärtskompatibel). `AC-FA-CONF-001`-Schema: Objekt-Form um `direction` (und das in 0.5.0 fehlende `app`) ergänzt. Verfeinert `AC-FA-RULE-006` (welle-10b/b2b). |
| 0.7.0 | 2026-06-23 | `AC-FA-EXTRACT-001` um **Java** erweitert (`import`, inkl. `import static` — das `static`-Schlüsselwort übersprungen, `;` ignoriert) — fünftes Sprach-Backend neben C++/Go/Rust/Kotlin, text-heuristisch (welle-06, slice-014). |
| 0.8.0 | 2026-07-01 | `AC-FA-RULE-003`/`AC-FA-CONF-001`: `tech`-Muster optional als **RE2-Regex** (`match: substring\|regex`, Default `substring`) statt nur Substring — macht ein nur als Muster fassbares Tech wie Qt (`Q[A-Za-z]`) ausdrückbar; Mehrfach-Treffer lösen in Deklarationsreihenfolge (Erst-Treffer, kein „längster Präfix" für `tech`). Unbekanntes `match`/nicht kompilierbare Regex → Exit 2. Rückwärtskompatibel (ohne `match` byte-identisch). welle-05/-06, b-cad-Pilot (Regel E); slice-016. |
| 0.9.0 | 2026-07-01 | `AC-FA-CONF-001`: ein `languages`-Schlüssel außerhalb der unterstützten Backends (`cpp`/`go`/`rust`/`kotlin`/`java`, `AC-FA-EXTRACT-001`) bricht mit **Exit 2** ab — schließt die stille Nicht-Extraktion (falsch-grün) für nicht unterstützte Sprachen. slice-017. |
| 0.10.0 | 2026-07-01 | `AC-FA-CONF-001`: optionaler `resolution`-Block — Map **Sprache → `{mode, roots, package_base}`** (`mode ∈ {path, fixed-root}`, `relative`/`namespace` reserviert → Exit 2), löst gepunktete/wurzel-fremde Importe **pro Sprache** auf ihre Schicht auf (Mono-Repo-tauglich); Default (ohne Block) = Import-als-Pfad, rückwärtskompatibel. Grenze: Paket==Verzeichnis (`AC-QA-02`). welle-06 (Polyglot-Bestand); slice-015. |
| 0.11.0 | 2026-07-02 | `AC-FA-EXTRACT-001` um **Python** erweitert (`import` und `from … import` → gepunkteter Modulpfad; Alias und importierte Namen nicht gewertet; relative Importe nicht extrahiert — Signal des reservierten `relative`-Modus, dokumentierte Grenze `AC-QA-02`) — sechstes Sprach-Backend, text-heuristisch (welle-06, slice-020). |
| 0.12.0 | 2026-07-02 | `AC-FA-EXTRACT-001` um **C#** erweitert (Schlüssel `csharp`; `using`-Direktiven → gepunkteter Namespace, `static`/`global` übersprungen, Alias-**Ziel** gewertet, Pflicht-`;` schließt `using`-Statements aus) — siebtes Sprach-Backend. Schicht-Auflösung über den `fixed-root`-Modus unter Namespace==Verzeichnis (`AC-QA-02`-Grenze); der reservierte `namespace`-Modus bleibt Exit 2 (welle-06, slice-021). |
| 0.13.0 | 2026-07-03 | `AC-FA-EXTRACT-001` um **TypeScript** erweitert (Schlüssel `typescript`; ES-Module-Formen → Modul-Specifier in `'…'`/`"…"`, Semikolon optional: `import … from` inkl. `type`, Seiteneffekt-Import, Re-Exports `export … from`, `import X = require(…)`, Fortsetzungszeile `} from '…'` mehrzeiliger Imports; Mittelteil auf Import-Clause-Zeichen beschränkt — Ausdrucks-`import()`/`require()` nie gegriffen) — achtes Sprach-Backend (welle-06, slice-022). |
| 0.13.0 | 2026-07-03 | `AC-FA-CONF-001`: `resolution.mode` um **`relative`** erweitert — Specifier `.`/`..`/`./…`/`../…` lexikalisch gegen das Verzeichnis der importierenden Datei; Bare-Imports und Wurzel-Escape (führendes `..` nach Normalisierung) → **leere** Kandidatenmenge (kein Geister-Match, `AC-QA-02`); `roots`/`package_base` bei `relative` unzulässig → Exit 2; nur `namespace` bleibt reserviert (welle-06, slice-022). |
| 0.14.0 | 2026-07-03 | **CR d-check-Pilot (1/3)** — `AC-FA-RULE-003`/`AC-FA-CONF-001`: `tech.adapter` auch als Pfad-**Liste** (Symbol in jedem gelisteten Adapter erlaubt; leere Liste/leerer Eintrag → Exit 2); nicht-leerer Skalar bleibt gültig (rückwärtskompatibel), leerer/fehlender `adapter` → Exit 2 (fail-closed statt vormals stillem Never-Leak-Eintrag, Umsetzungs-Review). Anlass: d-check erlaubt `yaml` in **zwei** Adaptern (Config **und** Report) — mit Ein-Pattern-ein-Adapter nicht ausdrückbar (Erst-Treffer-Präzedenz). welle-11, slice-023. |
| 0.14.0 | 2026-07-03 | **CR d-check-Pilot (2/3)** — `AC-FA-RULE-003`/`AC-FA-CONF-001`: die Composition-Root-Ausnahme der `tech`-Kapselung wird **pro Eintrag steuerbar** (`composition_root: allow\|forbid`, Default `allow` = bisheriges Verhalten); `forbid` betrifft nur `tech-leak`, die Schicht-Regel-Ausnahme der Composition Root bleibt. Anlass: d-check verbietet `net/http`/`yaml` auch in CLI/`cmd` — die Total-Ausnahme kostete dort die Deckung. welle-11, slice-023. |
| 0.14.0 | 2026-07-03 | **CR d-check-Pilot (3/3)** — `AC-FA-CONF-001`: optionaler **`exclude`**-Block (Datei-Globs) nimmt Dateien vor der Extraktion vom Scan aus (explizites Gegenstück zur negations-freien Glob-Engine); ohne Block byte-identisch. Anlass: der Scanner erfasst `*_test.go`, d-checks abgelöstes `go list`-Gate prüfte nur Nicht-Test-Imports — ohne Ausschluss ist der saubere Baum dort rot. welle-11, slice-023. |
| 0.15.0 | 2026-07-03 | `AC-FA-RULE-002`: Sub-Einheiten-Grenzfall präzisiert — Blatt-Klassifikation: ein **datei-förmiges** Blatt (`.`) direkt im Layer-Root gehört zur **Root-Sub-Einheit `''`** (Sub-Einheiten sind Verzeichnisse, keine Dateinamen), ein **verzeichnis-förmiges** Blatt (Go-Paket-Pfad) **ist** die Sub-Einheit; Root↔Root same-layer ist kein `lateral-adapter` mehr, Root↔Unterverzeichnis/Cross-Layer/Cross-Paket unverändert. Bewusste Gate-Lockerung per ADR; Anlass: b-cad-Pilot — die Richtungs-Modellierung (pro-Adapter-Layer) erzeugte 40 Falsch-Positive der Klasse `x.cpp → x.h` bei 0 echten Verstößen (welle-05/M3-Pilot, slice-024). |
| 0.16.0 | 2026-07-04 | `AC-FA-CONF-001`: **fail-closed-Guard gegen mehrdeutige Mehr-Wurzel-Auflösung** — `mode: fixed-root` mit ≥ 2 `roots`, von denen zwei Roots je eine andere Schicht erzwingen (die Schicht, in die ein Root allein am Wurzel-Präfix auflöst — längster passender Glob-Präfix, wie die Import-Auflösung), bricht mit Exit 2 statt still falsch-grün (Phantom-Kandidaten über Schicht-Grenzen; die Zuordnung entschiede der längste Präfix statt das Symbol). Anlass: belief-agent-Bericht — KMP (`commonMain`/`jvmMain` teilen `package_base`) bei flachen Source-Set-Globs fing die illegale `core → adapter`-Kante nicht; Rezept: paket-spezifische Globs. Stufe 1 des Fixes (fail-closed); die datei-mengen-bewusste Auflösung folgt gated (slice-027). welle-05-Härtung, slice-026. |
| 0.17.0 | 2026-07-05 | `AC-FA-CONF-001`: **datei-mengen-bewusste Mehr-Wurzel-Auflösung** (Stufe 2) — `mode: fixed-root` mit ≥ 2 `roots` löst den internen FQN gegen die **real gescannten Dateien** auf (endungs-agnostisch, package==directory), statt je Root einen Phantom-Kandidaten am Wurzel-Präfix zu bilden; die disjunkte Multi-Modul-Config (KMP: geteiltes `package_base`, disjunkte Sub-Namespaces) **lädt und löst korrekt** (die verbotene `domain → application`-Kante wird gemeldet), der Ladezeit-Guard aus 0.16.0 entfällt. Echte Mehrdeutigkeit (gleicher FQN real in ≥ 2 Roots, **verschiedene** Schichten) bricht **nach dem Scan** mit Exit 2 (distinct-layer; `expect`/`actual` same-layer löst sauber). Ersetzt Stufe 1 (Supersede-ADR). Anlass: belief-agent-KMP — jede resolution-Variante war Reject oder still falsch-grün. welle-05-Härtung, slice-027. |
| 0.18.0 | 2026-07-06 | `AC-FA-CONF-001`/`AC-FA-EXTRACT-001`: **deklarations-bewusste Auflösung für Split-Packages** (Stufe 3) — bei `mode: fixed-root` mit ≥ 2 `roots` löst ein importiertes Top-Level-Symbol, dessen Datei ≠ Symbolname ist (Kotlin-Extension-Fun, Zweitklasse), über die **reale Top-Level-Deklaration** statt nur über das Paket-Verzeichnis auf: genau ein deklarierender Root ⇒ eindeutig, ≥ 2 deklarierende Roots verschiedener Schichten ⇒ Exit 2, kein Deklarations-Treffer ⇒ **extern** (fail-open). Für deklarations-bewusste Backends sticht die echte Deklaration den bloßen Datei-Namens-Match. `AC-FA-EXTRACT-001`: **Kotlin** liefert zusätzlich Top-Level-Deklarationen; übrige Backends no-op (leeres Set), Verhalten unverändert. Ersetzt Stufe 2 (Supersede-ADR). Anlass: d-migrate-Pilot — die einzige korrekte Vollrichtungs-Config endete an einem Split-Package-Top-Level-Symbol (`asJdbc`) in Exit 2. welle-05-Härtung, slice-031. |
| 0.19.0 | 2026-07-09 | Neu `AC-FA-CLI-002` (Architektur-Graph-Ausgabe): `a-check --print-graph [pfad]` gibt die deklarierte Architektur aus `.a-check.yml` als **Mermaid-Flowchart** auf stdout aus — ein Knoten je Schicht, eine Kante je `edge`, abgesetzte `allow`-Kante, Farbe nach effektiver Rolle; read-only, deterministisch, **kein Scan**. Ladezeitiger Config-Fehler (inkl. unbekannter Sprache), unbekanntes Flag oder Restargument nach dem Pfad → Exit 2; scanzeitige Resolution-Fehler out-of-scope. Eigenständige Inspektions-CLI, **kein** `--print-*`-Ausbau von `AC-FA-DIST-001`. slice-032. |
| 0.20.0 | 2026-07-09 | `AC-FA-DIST-001` erweitert: das `--print-mk`-Fragment `a-check.mk` liefert zusätzlich ein **`a-check-graph`**-Target, das `--print-graph` (`AC-FA-CLI-002`) mit demselben digest-gepinnten `A_CHECK_IMAGE` und netzlosem read-only-Mount aufruft — Mermaid nach stdout, kein Scan, Exit 0; neue AK „Happy (Graph-Target)". Convenience für Konsumenten, die bereits `include a-check.mk` fahren. slice-033. |
| 0.21.0 | 2026-07-24 | Neu **`AC-FA-RULE-009`** (`lateral-slice`: eine `app`-Datei importiert eine fremde Use-Case-Slice — verschiedene `app`-Globs — → kategorischer Befund; opt-in über per-Slice-Globs, ein einziges `app`-Glob inert) und **`AC-FA-RULE-010`** (`port-locality`: eine `app`-Datei importiert einen Port außerhalb dessen pfad-abgeleiteten Scope-Verzeichnisses — use-case-lokal ⊂ business-area ⊂ app-weit — → kategorischer Befund; nur `app`-Importeure, Adapter-Implementierung nicht erfasst). Beide gaten die **Vertical-Slice-Achse** von HexSlice (Doc `hexslice-architecture`); Voraussetzung ist ein als Import-Ziel auflösbarer `app`-/`port`-Glob (literales Präfix, `AC-QA-02`-Grenze). Evidenz: realer HexSlice-Go-Konsument. slice-039. |
| 0.23.0 | 2026-08-09 | **`AC-QA-03` neu gefasst:** das von `--print-mk` **erzeugte** Fragment trägt **keinen konkreten Digest** mehr, sondern einen Platzhalter mit Bezugsquelle ([ADR-0030](../docs/plan/adr/0030-kein-digest-im-generierten-fragment.md)); die im Repo **committete** `a-check.mk` trägt weiterhin den echten Digest. Grund: ein Binary kann den Digest des Image, in dem es läuft, strukturell nicht kennen — er entsteht erst beim Push, das Binary ist vorher gebaut. Der eingebackene Wert nannte darum **immer den Vorgänger** und sah dabei autoritativ aus. Gemessen: `v0.16.0` gab `v0.15.0` aus. **Realer Schaden:** ein Konsument pinnte über den dokumentierten Bump-Weg `v0.15.0` statt `v0.16.0` und vermisste den `constructs`-Block, ohne die Ursache zu sehen. Drei AK ergänzt (Happy/Boundary/Negative). slice-083 (`CR-5`). |
| 0.22.0 | 2026-07-25 | Neu **`AC-FA-RULE-011`** (`construct-leak`: ein optionaler `constructs`-Block hebt die `tech`-Scoping-Mechanik — Zone als Pfad/Pfad-Liste, `match: substring\|regex`, `composition_root: allow\|forbid` — von extrahierten Import-Symbolen auf **Roh-Quelltext**; jedes Vorkommen außerhalb der Zone ist ein Befund, Exit 1). Prüfung **scan-weit** (auch Dateien in keinem `layers`-Glob; `exclude` greift davor), auf derselben Quell-Vorbereitung wie `forbidden_constructs` — in den C-Syntax-Sprachen kommentar-bereinigt (Treffer nur im Kommentar meldet nicht, ausgewiesene Divergenz zur `grep`-Referenz), in Python nicht (`#`-Kommentare bleiben stehen, ausgewiesene Grenze). `AC-FA-CONF-001` um den Block + fail-closed-Decoding erweitert. Damit werden Konstrukte prüfbar, die keine Import-Zeile sind (Aufruf-Monopol `dlopen`); die schichtgebundenen `forbidden_constructs`/`AC-FA-RULE-004` bleiben unberührt. Evidenz: b-cad-P-Rest (Regel P1), Fixture-vermessen. slice-042 (Kandidat 1 aus slice-025). |
| 0.24.0 | 2026-08-30 | Neu **`AC-FA-CLI-003`** (Usage-Ausgabe und Handbuch-Verweis): `--help` trägt Kurzbeschreibung, Aufruf-Syntax, Konfigurations-Hinweis und die **URL des Benutzerhandbuchs**; dieselbe URL steht im Kopfkommentar des per `--print-mk` erzeugten Fragments, das in ein **fremdes** Repo reist. **Zugesichert ist die Anwesenheit der Bestandteile, nicht ihr Wortlaut** — ein Test bindet sich nicht an die Formulierung. Die URL zeigt **tag-frei** auf den Hauptzweig: das Binary kennt seinen Release-Kontext zur Laufzeit nicht, ein zur Build-Zeit eingesetzter versionierter Link nennte immer den Vorgänger — dieselbe Mechanik, die `AC-QA-03` in 0.23.0 für den Image-Digest entschieden hat. Der Preis ist benannt: wer ein altes Release fährt, landet auf dem aktuellen Handbuch und liest dort den Software-Versions-Stempel. slice-117. |
| 0.25.0 | 2026-08-30 | **`AC-FA-RULE-008` neu gefasst:** die Richtungs-Dimension trägt je Rolle **ihr eigenes Vokabular** — an `role: port` `inbound`/`outbound`, an `role: adapter` `driving`/`driven`. Ein Port *treibt* nichts, er wird benutzt; ein Adapter ist nicht *eingehend*, er treibt oder wird getrieben. Bisher galt `driving`/`driven` für **beide**, obwohl die Beschreibung die Äquivalenz („`driving` = primär/inbound") selbst nannte und nur die eine Hälfte als Wert zuließ. `port-direction-mismatch` prüft dadurch eine **Paarung** (`driving`↔`inbound`, `driven`↔`outbound`) statt einer String-Gleichheit; die Regel-Aussage ist unverändert. **Breaking:** die falsche Vokabel an einer Rolle ist Exit-Code 2 mit nennender Meldung — kein still akzeptiertes Alias, weil a-check kein Warn-Level kennt und die alte Schreibweise sonst unbemerkt bliebe. `AC-FA-CONF-001` im Schema nachgezogen. slice-121. |
| 0.26.0 | 2026-08-30 | Neu **`AC-FA-DIST-002`** (Docker-Hub-Spiegel): das Release-Image wird zusätzlich nach `docker.io/pt9912/a-check` gespiegelt — **dasselbe Bild, nicht ein zweiter Bau**. Gleichheits-Größe ist der **Config-Digest** (der Manifest-Digest ist registry-lokal, er hängt an der Blob-Kompression); die Pipeline prüft ihn **nach** dem Push und **fail-closed**. Die Pin-Stellen dieses Repos bleiben **GHCR-gebunden** — wer vom Spiegel zieht, nimmt den Digest der Registry, aus der er zieht. Die **Darstellung** (Kurztext, Overview-Seite) ist ausdrücklich **nicht** Teil der Zusage: ein Fehlschlag dort macht kein Release rot, wird aber gemeldet. slice-127. |
| 0.27.0 | 2026-09-05 | Gegen die v6.0.0-Baseline-Ziel-Form nachgezogen: neu **§5 Globale Out-of-Scope-Punkte** (das bisher in §1 stehende produktweite „Out of Scope" dorthin verschoben, §1 zeigt jetzt per Verweis) und **§6 Glossar** (fünf im Dokument bereits feststehend verwendete Begriffe: Schicht-Rolle, Sub-Einheit, Composition Root, driving/driven, Heuristik-Grenze). Kein neuer Fakt — beide Abschnitte konsolidieren bereits an anderer Stelle belegte Aussagen an der von der Ziel-Form vorgesehenen Stelle; Status bleibt `Draft`, daher keine Change-Request-Pflicht (§7). |
| 0.28.0 | 2026-10-06 | **CR „Positivliste von Anweisungen je Datei (Sollform)"** — neu **`AC-FA-RULE-012`** (`shapes`): in einer benannten Datei steht nur, was ausdrücklich erlaubt ist; alles Unbekannte ist ein Befund (fail-safe statt Verbotsliste). Die Datei wird je Dialekt normalisiert (Kommentare weg, Zeichenketten unverändert, Leerraum gefaltet) und in Anweisungen auf oberster Ebene zerlegt; ein Block ist eine Anweisung und wird als Ganzes verglichen. Zwei Modi: `allow-statements` (Befund `shape-unlisted`, mit `unused: fail` zusätzlich `shape-unused`) und `exact` gegen eine Sollform-Datei (Befund `shape-differs`, erste Abweichung). Dialekt `kotlin`; unabhängig von `layers`/`languages`; fehlende Datei, Widerspruch zu `exclude` und nicht zerlegbare Datei sind Exit 2. `AC-FA-CONF-001` um den Block und seine fail-closed-Fälle erweitert. **§5 präzisiert:** die Heuristik arbeitet auf drei Ebenen — Importe, Roh-Text, normalisierte Anweisungsfolge benannter Dateien —, keine wertet Sprach- oder Build-Semantik aus. Anlass: ein Adopter will das Fachkern-Modul gegen Fremdabhängigkeiten und Plugins sichern; Gradle kennt zu viele gleichwertige Schreibweisen für eine Verbotsliste in `constructs`. |
| 0.29.0 | 2026-10-07 | `AC-FA-RULE-012` um zwei **benannte** Dialekte erweitert: **`gomod`** (Anweisung = Direktive; ein Block `verb ( … )` ist eine Anweisung, seine Zeilen darin getrennt) und **`json`** (Anweisung = Mitglied des Wurzel-Objekts; Wurzel kein Objekt ⇒ Exit 2). Die Lexik ist fest im Werkzeug und aus der Grammatik der Formate abgeleitet, **nicht** vom Konsumenten konfigurierbar — das Out-of-Scope nennt die konfigurierbare Lexik jetzt ausdrücklich, statt „generischer Dialekt“. Die Meldung jedes `shape-*`-Befunds ist einzeilig und umkehrbar (Backslash, Zeilenende, Wagenrücklauf maskiert). Zwei neue Akzeptanzkriterien (Boundary `gomod`, Boundary `json`). Anlass: Maintainer-Anweisung; gemessen an den `go.mod`- und `package.json`-Dateien realer a-check-Konsumenten. |
| 0.30.0 | 2026-10-07 | **Multi-Arch-Image:** `AC-FA-DIST-001` verteilt das Bild für **`linux/amd64` und `linux/arm64`**; der veröffentlichte Digest ist der des **Image-Index** (ein Pin, beide Plattformen), und veröffentlicht wird das auf jeder Plattform getestete Bild. Zwei neue Akzeptanzkriterien (Boundary Plattformen, Negative Plattform-Test); Out-of-Scope um weitere Plattformen, native Binaries und Attestierungen geschärft. `AC-FA-DIST-002`: der Spiegel kopiert den Index unverändert, die Gleichheits-Größe ist der **Index-Digest** statt des Config-Digests — er deckt alle Plattformen, und der GHCR-Digest löst damit auch auf dem Spiegel auf. Anlass: Maintainer-Anweisung (macOS mit Apple Silicon); gemessen an lokalen Builds und zwei lokalen Registries. |
| 0.31.0 | 2026-11-05 | **CR „Port-Scope-Meldung je Schicht quittieren“** (GitHub-Issue #7) — neu **`AC-FA-CONF-002`**: ein `port`-Schicht-Objekt trägt optional `acknowledge: {port-scope: <Begründung>}`; die Meldung bleibt sichtbar, wird aber je quittierter Schicht **eine** Zeile mit Schichtname, Begründung, Zahl der Port-Globs und Ursache; eine **überflüssige** Quittierung wird gemeldet; Exit-Code und `port-locality` bleiben unverändert. Leere Begründung, fremder Schlüssel, fehlendes `role: port` und die Listen-Form sind Exit 2; ein älterer `a-check` lehnt den neuen Schlüssel ebenso ab (kein Warn-Level, keine Übergangsform). Nur die Port-Scope-Meldung; weitere Diagnosen ausdrücklich nicht zugesagt. `AC-FA-CONF-001` verweist auf den Schlüssel. |
| 0.32.0 | 2026-12-01 | **CR „Kanten aus Build-Dateien“** (GitHub-Issue #15) — neu **`AC-FA-EXTRACT-002`**: ein optionaler `build_edges`-Block (Dialekt `gradle-kotlin`) liest in jedem `dependencies { … }` (nicht in `buildscript`) Projektkanten `project("…")` und Koordinaten (`"gruppe:artefakt[:version]"`, benannte Form, `kotlin("…")`), auch eingehüllt in `testFixtures`/`platform`/`enforcedPlatform`. Das Modulverzeichnis kommt aus `modules`, der Konvention `:a:b` → `a/b` oder dem eindeutigen letzten Pfadteil unter den Build-Dateien; eine Projektkante wird beurteilt wie ein Import der Build-Datei auf das Modulverzeichnis, auch für eine Build-Datei ohne Schicht; eine Koordinate nur gegen `tech`. `exclude` überspringt Build-Dateien. Nicht erkannte Formen und Kanten ohne Modulverzeichnis stehen in einem eigenen Build-Hinweis, dessen Abhilfe-Zeile die Plugin-Grenze nennt. `AC-FA-CONF-001` verweist auf den Block; **§5**: vier statt drei Ebenen, die angenommenen Gradle-Konventionen benannt. |
| 0.33.0 | 2026-12-01 | **CR „Zyklen zwischen Schichten“** (GitHub-Issue #21) — neu **`AC-FA-RULE-013`**: mit `cycles: fail` ist jede Gruppe von Schichten, die einander über **beobachtete** Kanten (Importe, Build-Kanten) gegenseitig erreichen, **ein** Befund `cycle` — auch wenn jede Kante erlaubt ist; die Meldung nennt einen Zyklus mit je einer Fundstelle, bei größerer Gruppe alle Schichten. Kanten in einer Schicht, aus schichtlosen Dateien und aus `composition_root` zählen nicht. `--print-graph` nennt auf stderr einen Zyklus der konfigurierten Kanten. Ohne Schlüssel unverändert. `AC-FA-CONF-001` verweist auf den Schlüssel. |
| 0.34.0 | 2026-12-01 | **CR „Listen je Schicht“** (GitHub-Issue #16) — neu **`AC-FA-RULE-014`**: `forbidden_constructs` wirkt an jeder Schicht (außerhalb `port` Befund `forbidden-construct`, an Ports weiter `port-impurity`); neuer Block `allowed_imports` (Schicht → genaue Einträge, Präfix nur mit Trenner am Ende, oder volle RE2): jedes Import-Symbol einer Quelldatei auf ein Ziel ohne Schicht, den kein Eintrag trifft, ist `import-unlisted`; Importe in eigene Schichten regelt weiter die Richtung, Build-Koordinaten bleiben bei `tech`, `composition_root` ist ausgenommen. Fail-closed für beide Listen. `AC-FA-RULE-011` Out-of-Scope verweist auf die neue Anforderung, `AC-FA-CONF-001` auf den Block. |
| 0.35.0 | 2026-12-01 | **CR „JVM-Textmodell (Kotlin)“** (GitHub-Issues #20, #19) — neu **`AC-FA-EXTRACT-003`**: mit `qualified_names: [kotlin]` sind voll qualifizierte Namen außerhalb von Kommentaren, Zeichenketten und der `package`-/`import`-Zeilen Kanten, wenn sie mit `package_base` beginnen oder ein `tech`-Muster treffen; Symbol bis zum ersten großgeschriebenen Segment, je Datei einmal, ein Import geht vor; ein über Zeilenumbrüche verteilter Name zählt nur mit Typ im ersten Teil, sonst steht er im Hinweis, wenn er zusammengesetzt träfe. Neu **`AC-FA-RULE-015`** (`implements`): Klassen, `object`s und `enum`s in Kotlin, deren Supertyp eine Schnittstelle aus einer Schicht `iface_layer` ist, in einer Schicht `impl_layer`, sind ein Befund; Supertypen in Kotlins Reihenfolge aufgelöst (umschließende Deklarationen, Import, Paket, Stern-Import, zuletzt ausgeschrieben), fremde nicht beurteilt. Java für beide ausdrücklich ausgeschlossen. `AC-FA-CONF-001` verweist auf beide Schlüssel. |
| 0.36.0 | 2026-12-02 | **CR „Abdeckung als Befund“** (GitHub-Issue #14) — neu **`AC-FA-RULE-016`**: mit `coverage: fail` ist jede Datei, die der Abdeckungs-Hinweis nennen würde (gescannte Datei oder gelesene Build-Datei in keiner Schicht, nicht `composition_root`, nicht `exclude`, mit oder ohne Importe), ein Befund `layer-unassigned`, und der Hinweis entfällt; mit `strict: true` in `resolution.<sprache>` ist ein `roots`-Eintrag ohne gescannte Datei dieser Sprache darunter ein Befund `root-unmatched` an seiner Zeile in `.a-check.yml`. Ein eigener Schlüssel für Modul-Marker entfällt: `build_edges` mit `coverage: fail` deckt ihn. Ohne die Schlüssel unverändert. `AC-FA-CONF-001` verweist auf beide Schlüssel. |
| 0.37.0 | 2026-12-02 | **CR „`constructs` nimmt Zeichenketten aus“** (GitHub-Issue #23) — **`AC-FA-RULE-011`** erweitert: ein `constructs`-Eintrag trägt optional `strings: match|ignore` (Default `match`); mit `ignore` werden in Kotlin- und Go-Dateien Zeichenketten und Zeichen-Literale samt Anführungszeichen vor dem Abgleich ausgeblendet; Kotlin-Vorlagen-Ausdrücke bleiben Code, Zeichenketten in ihnen werden wieder ausgeblendet. In anderen Sprachen und in einer nicht zerlegbaren Kotlin- oder Go-Datei bleibt jeder Treffer, der ein Befund wird, ein Befund und steht mit dem Grund in einem eigenen Hinweis. Ohne den Schlüssel unverändert. Out-of-Scope: andere Sprachen, `forbidden_constructs`, `shapes`. `AC-FA-CONF-001` nennt den Schlüssel. |
| 0.38.0 | 2026-12-02 | **CR „`construct-leak` nennt den getroffenen Text“** (GitHub-Issue #22) — **`AC-FA-RULE-011`** erweitert: bei einem `constructs`-Eintrag mit `match: regex` nennt die Meldung zusätzlich den ersten Treffer der Regex in der Zeile (mit `strings: ignore` aus der Zeile ohne Zeichenketten); ein leerer Treffer entfällt, `match: substring` bleibt byte-gleich. Out-of-Scope: der Treffer als Feld eines Berichts, eine Kürzung langer Treffer. |
| 0.39.0 | 2026-12-02 | **CR „Importziel bei Schicht-Globs mit `**` in der Mitte“** (GitHub-Issue #24) — **`AC-FA-CONF-001`** erweitert: ein optionaler Schlüssel `target_by_file: true` je Sprache (nur `mode: fixed-root`) macht die Schicht der real gefundenen Datei zur Zielschicht eines Imports, auch für einen Schicht-Glob mit `**` in der Mitte; ohne den Schlüssel byte-gleich. Eine reale Datei in keiner Schicht ist mit dem Schalter extern. Fail-closed: anderer Wert oder anderer `mode` ist Exit 2. Out-of-Scope: Default, Ziele ohne gescannte Datei. |
| 0.40.0 | 2026-12-30 | **CR „Versions-Ausgabe“** — neu **`AC-FA-CLI-004`**: `a-check --version` gibt `a-check <version>` auf stdout aus (Exit-Code 0, ohne Konfiguration und ohne Quellen), gleich dem Versions-Label des Image, ohne Versionsangabe beim Bau `0.0.0-dev`; ein weiterer Modus-Schalter oder ein Positionsargument ist Exit-Code 2. **`AC-FA-CLI-003`**: das `--version`-Flag verlässt die Out-of-Scope-Liste; die Handbuch-URL bleibt tag-frei, ihre Begründung stützt sich nicht mehr darauf, dass das Binary seine Version nicht kennt. |
| 0.41.0 | 2026-12-31 | **CR „Befund als Datensatz“** (GitHub-Issues #18, #17) — neu **`AC-FA-CONF-003`**: jeder Befund trägt Quell- und Zielschicht (leer, wo die Regel sie nicht bestimmt); `rule_ids` ordnet Befunden eigene Kennungen zu (erster passender Eintrag, Schichtname vor Rolle), ein `id` an `tech`/`constructs`/`shapes` geht vor; mit mindestens einer Kennung trägt jede Befundzeile ein Anhängsel, ohne bleibt die Ausgabe byte-gleich. Neu **`AC-FA-CLI-005`**: `--format text\|json\|junit` — ein Dokument auf stdout mit Befund-Feldern, Prüfmenge und ungekürzten Hinweisen, stderr leer, Exit-Code unverändert; `--format` neben `--version`/`--print-*` oder hinter dem Pfad ist Exit 2. `AC-FA-CLI-001`, `AC-FA-CONF-001` und `AC-FA-RULE-011` verweisen darauf. |
| 0.42.0 | 2026-12-31 | **CR „Befristete Ausnahmen“** (GitHub-Issue #13) — neu **`AC-FA-CONF-004`**: `exceptions` nimmt Befunde bis zu einem Ablaufdatum hin, mit Kennung, Owner, Begründung und Genehmigung als Pflichtfeldern; ein gedeckter Befund bleibt sichtbar und zählt nicht für den Exit-Code, eine abgelaufene und eine ungenutzte Ausnahme sind Befunde (`exception-expired`, `exception-unused`), eine unvollständige ist Exit 2; `--today` legt den Stichtag fest. **`AC-QA-01`**: mit `exceptions` gehört der Stichtag zur Eingabe. `AC-FA-CLI-001`, `AC-FA-CLI-005` und `AC-FA-CONF-001` verweisen darauf. Ohne den Block unverändert. |
| 0.43.0 | 2027-01-01 | **CR „Kompakte Kotlin-Schreibweisen“** (GitHub-Issue #31) — **`AC-FA-EXTRACT-001`**: In Kotlin zählt jede Direktive einer Zeile, auch hinter `package` und `@file:…`; CR allein beendet eine Zeile; eine Import-Zeile in einer mehrzeiligen Zeichenkette zählt nicht. Das Out-of-Scope „mehrere Importe je Zeile“ gilt für die übrigen Sprachen. **`AC-FA-EXTRACT-003`**: Ein Kommentar am Punkt unterbricht einen Namen nicht, und nur die Direktive ist ausgenommen, nicht ihre ganze Zeile. |
| 0.44.0 | 2027-01-01 | **CR „Kotlin-Bezeichner in Backticks“** (GitHub-Issue #32) — **`AC-FA-EXTRACT-001`** (Top-Level-Deklarationen), **`AC-FA-EXTRACT-003`** und **`AC-FA-RULE-015`**: Ein Bezeichner in Backticks zählt wie derselbe ohne, in ausgeschriebenen Namen, Deklarationen und Supertypen; der Fall steht nicht mehr unter Out-of-Scope. |
