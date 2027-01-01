# Benutzerhandbuch: a-check

**Handbuch-Version:** 1.68 · **Software-Version:** [aktuelles Release](../../version.md#aktuell) · **Stand:** 2027-01-01 ·
**Autor:** pt9912 (Maintainer)

---

## 1. Einleitung

### Zweck der Software

**a-check** prüft, ob ein Repository seine **hexagonale Schicht-Architektur**
einhält — sprachübergreifend (C++, Go, Rust, Kotlin, Java, Python, C#, TypeScript), gesteuert über eine
Konfigurationsdatei. a-check liest Ihren Quellcode, meldet Architektur-Verstöße
mit Datei und Zeile und liefert einen Exit-Code, mit dem Sie es als Gate in CI
oder `make` einsetzen. a-check **repariert nichts** und **schreibt nie** in Ihr
Repository.

### Zielgruppe

Repo-Maintainer und CI-Integratoren, die ein einheitliches Architektur-Gate
über mehrere Sprachen wollen. Vorausgesetzt werden Grundkenntnisse in Git,
Docker und `make`; a-check-Interna müssen Sie nicht kennen.

### Voraussetzungen

- **Docker.** a-check läuft ausschließlich als Container — Sie brauchen kein
  lokales Go und keine Sprach-Toolchain.
- Optional **GNU make**, wenn Sie a-check als `make`-Gate einbinden.
- Ein Repository mit erkennbaren Schichten (z. B. `core`, `ports`, `adapters`).

> **Hinweis zum Image.** Das veröffentlichte GHCR-Image ist **digest-gepinnt**
> (`a-check.mk` / `a-check --print-mk`); Konsumenten pinnen den `@sha256:`-Digest
> statt beweglicher Tags. Es gibt das Image für **`linux/amd64` und `linux/arm64`**
> (Docker Desktop auf macOS mit Apple Silicon zieht `linux/arm64`); der Pin ist der
> Digest des **Image-Index** und gilt für beide. Für lokale Entwicklung gegen einen ungetaggten Stand bauen
> Sie es mit `make build` ([README](../../README.md)) — Tag **`a-check:dev`**. In allen
> Beispielen steht `<a-check-image>` stellvertretend für beides (das digest-gepinnte
> GHCR-Image oder lokal `a-check:dev`).

**Welche a-check-Version in einem Image läuft**, sagt das Werkzeug selbst — ohne Konfiguration und ohne
gemountetes Repository:

```bash
docker run --rm <a-check-image> --version   # a-check X.Y.Z
```

`--version` steht allein: mit einem weiteren Schalter oder einem Pfad endet der Aufruf mit Exit-Code 2.
Ein selbst gebautes Image ohne Versionsangabe meldet `0.0.0-dev`. Images bis einschließlich `v0.26.0`
kennen den Schalter nicht (Exit-Code 2); dort nennt das Label
`org.opencontainers.image.version` die Version (`docker image inspect`).

### macOS: Docker Desktop und Colima

a-check ist ein **Linux**-Container; ein natives macOS-Programm gibt es nicht. Docker Desktop und
Colima starten dafür eine Linux-VM. Auf Apple Silicon läuft sie standardmäßig als `arm64`, und
`docker run` zieht aus dem Image-Index das Bild **`linux/arm64`** — ohne Emulation (siehe
*Hinweis zum Image* oben). Ausnahme: eine Colima-VM, die mit `--arch x86_64` angelegt wurde
(unten).

**Welches Bild gezogen wurde**, zeigt nach dem ersten Lauf:

```bash
docker image inspect --format '{{.Architecture}}' <a-check-image>   # Apple Silicon: arm64
```

**Was geprüft ist:** Jedes Release durchläuft, bevor das Bild seinen Versions-Tag auf GHCR erhält,
den Image-Test auf einem nativen **Linux**-arm64-Rechner; ein Scan einer festen Test-Fixture muss
dort dieselbe Ausgabe (stdout, stderr, Exit-Code) liefern wie auf `linux/amd64`. Auf macOS testet
die Release-Pipeline nicht. Der Maintainer hat `v0.23.0` einmal unter Colima auf macOS mit
Apple Silicon ausgeführt — laut seiner Mitteilung erfolgreich, und `docker image inspect` zeigte
`arm64`. Die Angaben zu Docker Desktop und Colima unten stützen sich auf deren Dokumentation bzw.
Quelltext (Stand 2026-10-07).

**Docker Desktop.** Die VM sieht standardmäßig `/Users`, `/Volumes`, `/private`, `/tmp` und
`/var/folders` (*Settings → Resources → File sharing*). Ein Repository unter einem dieser Pfade
funktioniert ohne Einstellung. Liegt es außerhalb, scheitert der Mount mit einem Fehler
(„Mounts denied"); geben Sie den Pfad dann unter *File sharing* frei.

**Colima.** Die Architektur der VM ist standardmäßig die des Hosts (`arch: host`), auf Apple
Silicon also `aarch64`; `colima status` zeigt sie. Sie lässt sich **nach dem Anlegen der VM nicht
mehr ändern** — wer Colima einmal mit `--arch x86_64` gestartet hat, bekommt das
`linux/amd64`-Bild unter Emulation, bis die VM neu angelegt ist (`colima delete`, dann
`colima start`). Gemountet ist standardmäßig **nur `$HOME`**.

> **Stolperstein unter Colima: Repository außerhalb von `$HOME`.** a-check bekommt den Baum per
> `-v "$PWD:/src:ro"`. Liegt `$PWD` außerhalb der Mounts — etwa unter `/opt` oder auf einem
> externen Laufwerk unter `/Volumes` —, legt Docker die fehlende Quelle in der VM als **leeres**
> Verzeichnis an, und a-check sieht einen leeren Baum. Abhilfe: den Pfad als Mount eintragen —
> unter `mounts:` in der Colima-Konfiguration (in der Regel `~/.colima/default/colima.yaml`) oder mit
> `colima start --mount <pfad>`. Beides wirkt erst beim **Start** der VM: eine laufende VM erst mit
> `colima stop` anhalten. Eine eigene Mount-Liste **ersetzt** den Standard-Mount von `$HOME` —
> nehmen Sie `$HOME` mit auf, wenn Sie ihn weiter brauchen. a-check liest nur; ein
> schreibgeschützter Mount genügt.

Das mitgelieferte `a-check.mk` läuft unter beiden unverändert: es ruft `$(DOCKER)` auf (Standard
`docker`), und die Docker-CLI spricht mit der VM der jeweils aktiven Laufzeit.

## 2. Erste Schritte

### Schnelltest

1. Wechseln Sie in Ihr Repository.
2. Erzeugen Sie ein Konfigurations-Gerüst:
   ```bash
   docker run --rm <a-check-image> --print-config > .a-check.yml
   ```
3. Passen Sie `.a-check.yml` an Ihre Schichten an (Abschnitt 4).
4. Führen Sie a-check aus:
   ```bash
   docker run --rm --network none -v "$PWD:/src:ro" <a-check-image> /src
   ```

### Das Ergebnis verstehen

Dieser Abschnitt beschreibt die Klartext-Ausgabe. Mit `--format json` oder `--format junit` stehen Befunde und
Hinweise ungekürzt in **einem** Dokument auf stdout (Abschnitt 3.8).

- **Exit-Code 0** — keine Verstöße. Die Standardausgabe (stdout) bleibt leer;
  auf der Fehlerausgabe (stderr) steht die Zusammenfassung `gesamt: 0 Befund(e)`.
- **Exit-Code 1** — mindestens ein Befund. Jeder Befund steht auf stdout als
  `pfad:zeile: regel: meldung`; die Zusammenfassung (Anzahl je Regel und
  Gesamtzahl) steht auf stderr. Trägt die Konfiguration eigene Kennungen
  (`rule_ids`, Abschnitt 4), endet jede Befundzeile zusätzlich auf
  `[id=… quelle=… ziel=…]`.
- **Mit befristeten Ausnahmen** (`exceptions`, Abschnitt 4) stehen auch gedeckte Befunde auf stdout. Sie zählen nicht: „Verstoß“ und
  „Befund“ in den Punkten oben meinen dann nur die offenen. Maßgeblich ist der Exit-Code, nicht eine leere Ausgabe.
- **Exit-Code 2** — Nutzungs- oder Konfigurationsfehler (z. B. fehlende oder
  ungültige `.a-check.yml`, unbekannte Option).

**Zusätzlich möglich: ein Abdeckungs-Hinweis.** Liegen gescannte Dateien in **keiner** Ihrer
`layers`-Schichten, nennt a-check sie nach der Zusammenfassung auf stderr:

```text
Hinweis: 2 gescannte Datei(en) liegen in keiner Schicht und bleiben ungeprüft:
  apps/api/internal/storage/migrate.go
  apps/api/scripts/coverage-overview/main.go
  Abhilfe: Schicht in layers deklarieren oder Datei in exclude aufnehmen.
```

Das ist **kein Befund**: der Exit-Code ändert sich dadurch nicht. Der Hinweis sagt Ihnen, worüber
a-check **nichts aussagt** — für diese Dateien greift keine Schicht-Regel, und Importe **auf** sie
bleiben unbeurteilt. Sie entscheiden, was richtig ist: gehört das Verzeichnis zur Architektur,
deklarieren Sie es in `layers`; gehört es nicht dazu (Werkzeuge, Generate), nehmen Sie es in
`exclude` auf. Ist Ihr Baum vollständig gedeckt, erscheint der Hinweis **nicht**.
Nicht mitgezählt werden `composition_root`-Dateien (die sind bestimmungsgemäß schichtlos) und
`exclude`-Dateien (die werden nie gescannt). Ab zehn Dateien wird die Liste gekürzt und die
Restzahl genannt. Soll jede solche Datei das Gate rot machen, schalten Sie `coverage: fail` ein
(Abschnitt 4): dann ist jede ein Befund `layer-unassigned`, und der Hinweis entfällt.

**Und ein Grenz-Hinweis.** a-check extrahiert Importe text-heuristisch; einige gültige
Schreibweisen führt es deshalb zu keiner prüfbaren Kante. Trifft es solche Zeilen, nennt es sie
mit Datei, Zeile und Grund:

```text
Hinweis: 2 Import-Zeile(n) unterliegen einer Heuristik-Grenze und bleiben unbeurteilt:
  app/core/service.py:3: relativer Import — von diesem Backend nicht extrahiert
  src/core/service.h:1: relativer Pfad, den der Auflösungs-Modus "path" nicht auflöst
  Abhilfe: Schreibweise ändern, resolution-Modus anpassen oder die Grenze bewusst hinnehmen.
```

Auch das ist **kein Befund** — der Exit-Code bleibt unberührt. Der Hinweis erscheint **gerade
auch bei null Befunden**, denn dort ist er am wichtigsten: er trennt „sauber" von „nicht
angesehen". Gemeldet werden nur Zeilen, deren **Schreibweise allein** schon verrät, dass sie zu
keiner Kante führen — entweder weil das Backend sie nicht extrahiert (relativer Python-Import,
zweite Direktive auf derselben Zeile, in Kotlin ein `import` hinter anderem Code oder mit einem Namen, der nicht mit
einem ASCII-Buchstaben oder `_` beginnt) oder weil ein `./`/`../`-Pfad unter Ihrem
`resolution`-Modus kein Ziel treffen kann. Steht der Modus dieser Sprache auf `relative`, ist ein
relativer Pfad der Normalfall und wird **nicht** gemeldet. Ein Baum ohne solche Zeilen erzeugt
**keine** Ausgabe; ab zehn Zeilen wird gekürzt und die Restzahl genannt. Welche Formen dahinter
stehen, führt Abschnitt 6 („a-check findet nichts, obwohl Verstöße erwartet werden") aus.

**Und, im Ernstfall, ein Auflösungs-Hinweis.** Löst in Ihrem **ganzen** Scan kein einziges
Import-Symbol auf eine Schicht auf, obwohl Symbole extrahiert wurden, sagt a-check das deutlich:

```text
Hinweis: Schicht service: 12 Datei(en), 0 von 47 Import-Symbolen lösen auf eine Schicht auf
Hinweis: Schicht ui: 8 Datei(en), 0 von 31 Import-Symbolen lösen auf eine Schicht auf
  Abhilfe: layers-Globs gegen die echten Import-Pfade prüfen oder resolution konfigurieren.
```

**Wenn Sie diesen Hinweis sehen, prüft a-check bei Ihnen praktisch nichts.** Alle Dateien liegen in
Schichten, alle Importe werden gelesen — und trotzdem entsteht keine einzige Kante, weil jedes Ziel
als repo-extern gilt. Ein grünes Gate bedeutet dann nicht „sauber", sondern „nichts angesehen".

Der häufigste Grund: Ihre `layers`-Globs tragen ein Präfix, das in den echten Import-Pfaden nicht
vorkommt. Ein Mono-Repo mit `go/internal/ui/**` als Glob und `example.com/mod/internal/ui` als
Go-Import ist genau dieser Fall — das Segment `go/` steht im Pfad, aber nicht im Modulnamen.
Abhilfe: die Globs an die echten Importpfade angleichen oder die Zuordnung über `resolution`
konfigurieren (Abschnitt 4).

Der Hinweis erscheint **nur** bei diesem Totalausfall. Löst auch nur **eine** Schicht auf, bleibt
er aus — denn eine einzelne Schicht ohne auflösende Importe ist völlig normal: ein
abhängigkeitsfreier Domänenkern importiert nur die Standardbibliothek. Das bedeutet umgekehrt: ist
nur **ein Teil** Ihrer Schichten falsch konfiguriert, sagt a-check nichts. Prüfen Sie Ihre Globs
nach jeder Umstrukturierung, statt sich auf diesen Hinweis zu verlassen.

**Und ein Port-Scope-Hinweis.** Liegt ein Port-Glob **innerhalb** Ihrer Application-Schicht, sein
daraus abgeleiteter Scope erreicht sie aber nicht, nennt a-check Glob und Scope:

```text
Hinweis: 1 Port-Glob(s) erreichen den App-Baum nicht — port-locality bleibt dafür ungeprueft:
  internal/hexagon/application/order/createorder/ports/outbound/** -> Scope internal/hexagon/application/order/createorder/ports (Ursache: direction)
  Abhilfe bei Ursache direction: Port-Glob auf den Port-Ordner schneiden (…/ports/**) oder der Schicht ihre direction geben — sie muss dem letzten Segment des Globs entsprechen.
```

Der Hinweis nennt je Glob die **Ursache**, und die entscheidet über die Abhilfe:

- **Ursache `direction`** — das letzte Segment des Globs ist eine Richtung (`inbound`/`outbound`), und
  die `direction` der Port-Schicht fehlt oder passt nicht dazu. Die Abhilfe in der Meldung wirkt.
- **Ursache `App-Glob ist groeber als der Scope`** — der Scope liegt **unterhalb** des App-Präfixes,
  etwa bei einem einzigen Glob für ein ganzes Gradle-Modul (`src/hexagon/application/**`) mit den Ports
  darunter, oder das letzte Segment des Port-Globs ist gar keine Richtung. Ein `direction`-Schnitt
  erreicht den App-Baum dann nicht: **Eine gesetzte, passende `direction` beseitigt den Hinweis hier
  nicht.** Wirksam ist ein App-Glob **auf oder unterhalb** des Scopes, je Slice einer — das setzt Ports
  je Slice voraus. Bei einem groben App-Glob und app-weiten Ports (`…/application/port/**`) gibt es
  keinen engeren Scope, den `port-locality` prüfen könnte; der Hinweis ist dort zu erwarten. Liegt der
  Port-Ordner dagegen direkt unter dem App-Glob, entspricht der Scope dem App-Präfix: kein Hinweis,
  aber auch kein Befund.

Auch das ist **kein Befund** — der Exit-Code bleibt unberührt. Der Hinweis trennt „geprüft" von
„nicht geprüft": Für diesen Port kann `port-locality` gar nicht greifen, und kein Import darauf wird
beurteilt. **Geschwister-Ports bleiben ungemeldet** (klassisches Hexagonal, `hexagon/ports/**` neben
`hexagon/services/**`) — dort ist die Inertheit zugesagt, kein Defekt. Ab zehn Globs wird gekürzt
und die Restzahl genannt; ein Baum ohne solche Globs erzeugt keine Ausgabe.

**Den Hinweis je Schicht quittieren.** Bei app-weiten Ports ist der Hinweis der Dauerzustand — es gibt
keinen engeren Scope. Eine Port-Schicht kann ihn dann mit Begründung quittieren:

```yaml
layers:
  ports:
    globs: ["src/app/ports/**"]
    role: port
    acknowledge:
      port-scope: "app-weite Ports: ein Scope unterhalb des App-Präfixes existiert nicht"
```

Die Meldung wird dadurch **kürzer, nicht stumm**: Statt der Zeile je Glob steht eine Zeile je
quittierter Schicht mit Schichtname, Begründung, Zahl der Port-Globs und Ursache; die Abhilfe-Zeile
einer Ursache steht weiter, solange ein nicht quittierter Glob sie trägt.

```text
  Schicht ports: quittiert — app-weite Ports: ein Scope unterhalb des App-Präfixes existiert nicht (1 Port-Glob(s), Ursache: App-Glob ist groeber als der Scope)
```

- Die Quittierung gilt **je Schicht** und braucht eine nicht leere Begründung. Zugelassen ist heute
  genau der Schlüssel `port-scope`, und nur an einer Schicht, deren Rolle `port` ist (explizit oder
  aus dem Namen abgeleitet). Alles andere — leere Begründung, andere Rolle, anderer Schlüssel — ist
  ein Konfigurationsfehler mit Exit-Code 2.
- Löst die Schicht den Hinweis **gar nicht** aus (etwa weil ein Umbau den Scope behoben hat), meldet
  a-check eine eigene Zeile `Hinweis: Schicht …: Quittierung ohne Anlass …` — auch wenn sonst nichts
  gemeldet wird. Räumen Sie die Quittierung dann auf. Das ist kein Fehler, der Exit-Code bleibt.
- Befunde, Exit-Code und `port-locality` ändern sich durch die Quittierung nicht. Sie deckt auch
  **alle später hinzukommenden** Port-Globs derselben Schicht; die Zeile nennt dafür die Zahl, ein
  Anstieg fällt dort auf, löst aber nichts aus.
- **Versions-Kopplung:** Ein `a-check`, der den Schlüssel nicht kennt, lehnt die Konfiguration wie
  jeden unbekannten Schlüssel mit Exit-Code 2 ab; eine Übergangsform gibt es nicht. Wer das Image
  pinnt, hebt den Pin **zuerst** auf das Release, das den Schlüssel kennt, und nimmt ihn danach in
  die Konfiguration auf.

**Weitere Hinweise, je bei ihrem Schlüssel in Abschnitt 4:** der Hinweis des **Kotlin-Textmodells**
(`qualified_names`, `implements`), der Hinweis zu **`strings: ignore`** (`constructs`) und der
**Build-Hinweis** (`build_edges`). Alle sind wie die vier oben advisory: stderr, nach der
Zusammenfassung, der Exit-Code bleibt unberührt, ab zehn Zeilen gekürzt mit Restzahl.

## 3. Aufgaben

### 3.1 a-check lokal ausführen

**Voraussetzung:** Docker läuft; im Repository liegt eine `.a-check.yml`.

**Vorgehen:**
1. Wechseln Sie in das zu prüfende Repository.
2. Führen Sie aus:
   ```bash
   docker run --rm --network none -v "$PWD:/src:ro" <a-check-image> /src
   ```

**Ergebnis:** a-check listet alle Verstöße und beendet sich mit 0 (sauber)
oder 1 (Befunde).

**Hinweise:** Der Mount `:ro` (read-only) und `--network none` (netzlos) sind
Absicht — a-check braucht keinen Schreibzugriff und keine Netzverbindung.

### 3.2 Eine `.a-check.yml` erstellen

**Voraussetzung:** Sie kennen die Verzeichnisstruktur Ihrer Schichten.

**Vorgehen:**
1. Erzeugen Sie das kommentierte Gerüst:
   ```bash
   docker run --rm <a-check-image> --print-config > .a-check.yml
   ```
2. Tragen Sie unter `languages` Ihre Sprache(n) und Datei-Globs ein.
3. Beschreiben Sie unter `layers` Ihre Schichten mit Pfad-Mustern — optional je Schicht mit einer **Rolle** (`domain`/`app`/`port`/`adapter`, Abschnitt 4).
4. Legen Sie unter `edges` die erlaubten Schicht-Kanten fest.

**Ergebnis:** Eine gültige `.a-check.yml` in der Repo-Wurzel. Details zu jedem
Schlüssel: Abschnitt 4.

**Hinweise:** Ein unbekannter Schlüssel oder Tippfehler führt zu Exit-Code 2 —
a-check prüft nie mit geratenen Standardwerten.

### 3.3 a-check als `make`- oder CI-Gate einbinden

**Voraussetzung:** Ihr Repository nutzt `make` oder eine CI-Pipeline.

**Vorgehen:**
1. Erzeugen Sie das einbindbare Makefile-Fragment:
   ```bash
   docker run --rm <a-check-image> --print-mk > a-check.mk
   ```
2. **Tragen Sie den Release-Digest ein.** Das erzeugte Fragment enthält an dieser Stelle
   einen **Platzhalter**, keinen Digest:
   ```makefile
   A_CHECK_IMAGE ?= ghcr.io/pt9912/a-check@sha256:SETZE-HIER-DEN-RELEASE-DIGEST-EIN
   ```
   Ersetzen Sie ihn durch den Digest des Release, aus dem das Fragment stammt — den Digest
   des **Image-Index**, nicht den eines einzelnen Plattform-Bilds. Zwei Quellen:
   ```bash
   # a) aus der Registry:
   docker buildx imagetools inspect --format '{{.Manifest.Digest}}' <image>:<tag>
   # b) die Release-Notes auf GitHub
   ```
3. Binden Sie es in Ihr `Makefile` ein:
   ```makefile
   include a-check.mk
   ```
4. Rufen Sie das Gate auf:
   ```bash
   make a-check
   ```

**Ergebnis:** `make a-check` prüft das Repository netzlos und read-only und
schlägt bei Befunden fehl (Exit-Code 1).

**Warum Schritt 2 nicht entfallen kann.** a-check kann den Digest des Image, in dem es läuft,
nicht kennen — der entsteht erst beim Push, das Binary ist vorher gebaut. Ein eingebackener Wert
nennte darum immer den **Vorgänger** und sähe dabei autoritativ aus. Der Platzhalter ist bewusst
**kein gültiger Image-Verweis**: eine unveränderte Übernahme bricht sichtbar ab, statt still ein
fremdes Release zu ziehen.

**Eine andere Container-Runtime (podman, nerdctl, ein `docker`-Wrapper).** Das Fragment ruft die
Runtime über `$(DOCKER)` und setzt am Anfang:
```makefile
DOCKER ?= docker
```
**Die Reihenfolge zählt:** `?=` setzt nur, wenn `DOCKER` noch nicht belegt ist. Definieren Sie Ihre
Runtime deshalb **vor** dem `include` — oder hart mit `=`:
```makefile
DOCKER = podman          # vor dem include, oder hart mit =
include a-check.mk
```
Ein `DOCKER ?= podman` **nach** dem `include` greift nicht mehr, weil das Fragment die Variable
dann bereits gesetzt hat.

**Für lokale Entwicklung** gegen einen ungetaggten Stand bauen Sie zuerst `make build` und
überschreiben das Image beim Aufruf:
```bash
make a-check A_CHECK_IMAGE=a-check:dev
```
Heben Sie den `@sha256:`-Digest-Pin bewusst per Commit an, damit CI-Läufe
reproduzierbar bleiben. Vergleiche
das mitgelieferte [`a-check.mk`](../../a-check.mk) dieses Repos — es trägt den echten Digest, weil
es committet ist; das **erzeugte** Fragment trägt den Platzhalter. Den
Release-Prozess (Tagging, Digest-Pin, GHCR) beschreibt [`releasing.md`](releasing.md).

### 3.4 Befunde lesen und beheben

Jeder Befund nennt die Regel. Die Regeln und ihre Behebung:

| Regel | Bedeutung | Behebung |
|---|---|---|
| `core-impurity` | Der Kern (`role: domain`) importiert einen Port, eine `app`- oder Adapter-Schicht oder ein Framework/Tech — die Domäne ist die innerste Schicht. | Domäne rein halten; Port-/Use-Case-Orchestrierung in eine `app`-Schicht, Tech nur im Adapter. |
| `app-impurity` | Die Application-Schicht (`role: app`) importiert einen Adapter oder ein Framework/Tech (Domäne + Ports darf sie nutzen). | Tech/Adapter hinter einen Port legen; die App spricht nur Domäne + Ports. |
| `lateral-adapter` | Ein Adapter importiert einen anderen Adapter. | Gemeinsame Logik in die konfigurierte Senke (`adapter_sink`) ziehen oder über einen Port führen. |
| `lateral-slice` | Eine `app`-Datei importiert eine **fremde Use-Case-Slice derselben `app`-Schicht** (ein anderes Glob *derselben* Schicht). **Kategorisch** (Kante hebt nicht auf). Nur aktiv bei **per-Slice-Globs**; ein einziges Glob lässt die Regel inert. **Getrennte `app`-Layer** (z. B. `services`/`services_geo`) sind edge-regiert, nicht betroffen. | Fachliche Verträge zwischen Slices über **Ports** führen, nicht über direkten Slice-Code (geteilter app-Code ist heute nicht vorgesehen). |
| `tech-leak` | Ein Framework/Tech (Muster als Substring oder Regex, `match`) erscheint außerhalb seines Adapters. | Den Tech-Zugriff in den zugeordneten Adapter kapseln. |
| `port-impurity` | Ein Port importiert einen Adapter oder ein Framework/Tech, oder enthält ein per `forbidden_constructs` (Abschnitt 4) verbotenes Konstrukt. Domänentypen des Kerns darf ein Port referenzieren. | Den Port von Adapter-/Tech-Importen befreien (Kern-Referenzen sind erlaubt). |
| `port-direction-mismatch` | Ein Adapter importiert einen Port der *nicht passenden* Seite (beide Richtungen deklariert). Das Vokabular hängt an der Rolle: Ports sind `inbound`/`outbound`, Adapter `driving`/`driven`. Zusammen gehören `driving`↔`inbound` und `driven`↔`outbound` — ein treibender Adapter spricht nur eingehende Ports. **Kategorisch** (Kante hebt nicht auf). | Den Import über die passende Seite führen (z. B. über die `app`-Schicht), oder die Schicht-`direction` korrigieren. Ohne `direction` greift die Regel nicht. |
| `port-locality` | Eine `app`-Datei importiert einen **im App-Baum geschachtelten** Port **außerhalb dessen Scope-Verzeichnis** — use-case-lokal (`…/createorder/ports`) ⊂ business-area (`…/order/ports`) ⊂ app-weit (`…/ports`). **Kategorisch.** Nur `app`-Importeure. Bei **klassischem Hexagonal** (Ports als Geschwister der App, `…/ports` neben `…/services`) ist die Regel **inert**. | Den Port auf die passende Ebene heben („so gemeinsam wie nötig") oder den fremden slice-lokalen Port nicht importieren. |
| `construct-leak` | Ein per `constructs` (Abschnitt 4) deklariertes **Roh-Text-Muster** steht außerhalb seiner erlaubten Zone — z. B. ein `dlopen(`-**Aufruf** außerhalb des Plugin-Adapters. Gilt **scan-weit**, auch in Dateien ohne Schicht; Treffer in Kommentaren zählen nicht. Bei `match: regex` nennt die Meldung den **getroffenen Text** (`…, Treffer: java.sql.ResultSet`). | Das Konstrukt in seine Zone verlagern (oder hinter einen Port führen). Ist die Stelle legitim, die Zone im `constructs`-Eintrag erweitern (`adapter` nimmt auch eine Liste). |
| `shape-unlisted` | Eine per `shapes` (Abschnitt 4) geprüfte Datei enthält eine Anweisung, die keinem `allow`-Eintrag entspricht — etwa eine zusätzliche Abhängigkeit in der Build-Datei des Fachkern-Moduls, gleich in welcher Schreibweise. Geprüft wird nach der Normalisierung des Dialekts — bei `kotlin` zählen Kommentare, Leerraum und Umbrüche nicht, bei `gomod` trennt ein Zeilenumbruch Anweisungen —; ein Block ist eine Anweisung. | Die Anweisung entfernen. Ist sie legitim, den `allow`-Eintrag ergänzen — bei einem Block den ganzen Block in seiner neuen Form. |
| `shape-differs` | Eine per `shapes` mit `mode: exact` geprüfte Datei weicht von ihrer Sollform-Datei ab; gemeldet wird die **erste** abweichende, zusätzliche oder fehlende Anweisung. | Die Datei an die Sollform angleichen — oder, wenn die Änderung gewollt ist, die Sollform-Datei mitziehen. |
| `shape-unused` | Ein `allow`-Eintrag eines `shapes`-Eintrags mit `unused: fail` trifft in keiner Datei; der Befund zeigt auf seine Zeile in der `.a-check.yml`. | Den Eintrag streichen — er erlaubt etwas, das nicht mehr vorkommt. |
| `forbidden-construct` | Eine Datei einer Schicht **ohne** die Rolle `port` enthält ein per `forbidden_constructs` (Abschnitt 4) verbotenes Muster. | Das Konstrukt aus der Schicht entfernen oder hinter einen Port führen. |
| `import-unlisted` | Eine Schicht mit `allowed_imports` (Abschnitt 4) importiert etwas Fremdes, das keiner ihrer Einträge erlaubt. | Den Import entfernen — oder, wenn er legitim ist, den Eintrag ergänzen. |
| `wrong-direction` | Ein Import läuft entgegen einer erlaubten Schicht-Kante. | Die Kante in `edges` aufnehmen (falls legitim) oder den Import umdrehen. |
| `cycle` | Nur mit `cycles: fail` (Abschnitt 4): eine Gruppe von Schichten erreicht einander über die Kanten des Codes gegenseitig — auch wenn jede Kante erlaubt ist. Die Meldung nennt einen kürzesten Zyklus mit je einer Fundstelle. | Eine Richtung auflösen: die Rückkante über einen Port oder eine gemeinsame tiefere Schicht führen; danach die nicht mehr gebrauchte Kante aus `edges` streichen. |
| `layer-unassigned` | Nur mit `coverage: fail` (Abschnitt 4): eine gescannte Datei oder eine von `build_edges` gelesene Build-Datei liegt in keiner Schicht — auch ohne Importe. Gemeldet an Zeile 1. | Die Datei einer Schicht zuordnen, in `exclude` aufnehmen oder — wenn sie nur verdrahtet, wie die Wurzel-`build.gradle.kts` — in `composition_root`. |
| `root-unmatched` | Nur mit `strict: true` in `resolution.<sprache>` (Abschnitt 4): unter einem `roots`-Eintrag liegt keine gescannte Datei dieser Sprache. Gemeldet an der Zeile des Eintrags in `.a-check.yml`. | Den Eintrag korrigieren (Tippfehler, verschobenes Modul) oder streichen; eine Wurzel für ein Modul ohne Quelltext erst mit dem ersten Quelltext eintragen. |
| `exception-expired` | Nur mit `exceptions` (Abschnitt 4): eine Ausnahme ist abgelaufen. Gemeldet an der Zeile des Eintrags in `.a-check.yml`; die Befunde, die sie deckte, zählen wieder. | Den Verstoß beheben und den Eintrag löschen — oder die Ausnahme neu genehmigen lassen und `expires` anpassen. |
| `exception-unused` | Nur mit `exceptions` (Abschnitt 4): eine gültige Ausnahme trifft keinen Befund. | Den Eintrag löschen; ist der Verstoß noch da, `rule`, `scope`, `symbol` und `pattern` mit dem Befund vergleichen. |
| `implements` | Nur mit `implements` (Abschnitt 4): eine Kotlin-Klasse, ein `object` oder `enum` in einer Schicht, die `impl_layer` trifft, implementiert eine Schnittstelle aus einer Schicht, die `iface_layer` trifft — auch wenn der Import erlaubt ist. Die Meldung nennt Klasse, Schnittstelle und beide Schichten. | Die Schnittstelle in die Port-Schicht verschieben (sie ist ein Port) oder die Implementierung in die Schicht, der die Schnittstelle gehört. |

> **Vertical-Slice-Regeln (`lateral-slice`/`port-locality`) — Config-Disziplin.** Beide leiten
> Slice- und Port-Scope aus den `layers`-Globs ab und setzen voraus, dass die betroffenen
> `app`-/`port`-Globs als Import-**Ziel** auflösen: sie brauchen ein **sauberes literales Präfix**,
> also per-Slice-/per-Port-Ordner-Verzeichnis-Globs (`…/createorder/**`, `…/ports/**`). Ein Glob mit
> Wildcard **in der Mitte** (`…/**/ports/**`) oder Datei-Endung (`…/*.go`) trägt kein solches Präfix
> und lässt beide Regeln (wie schon die bestehende Ziel-Auflösung) für dieses Ziel wirkungslos — eine
> ausgewiesene Heuristik-Grenze, kein stiller Fehlbefund.
>
> **Was ein solches Glob konkret bedeutet.** Deklarieren Sie Ports über ein tiefen-agnostisches
> `…/application/**/ports/**`, dann gilt: die Port-**Dateien** werden korrekt als `port`
> klassifiziert (`port-impurity` und `forbidden_constructs` greifen dort), **Importe auf diese
> Ports** bleiben aber **unbeurteilt** — a-check kann das Ziel keiner Schicht zuordnen und
> behandelt es als repo-extern. Es entsteht **kein** Befund; die Kante ist schlicht ungegatet.
> Wollen Sie auch die Kanten prüfen, geben Sie den Port-Globs einen sauberen literalen Präfix
> (per Business-Area bzw. per Use-Case aufgezählt: `…/application/orders/**/ports/**` oder
> `…/application/orders/createorder/ports/**`). Frühere Fassungen meldeten hier stattdessen
> `wrong-direction` gegen die *umschließende* Schicht — ein Fehlbefund, der zur falschen
> Reparatur verleitete (eine Kante deklarieren, die dann echte Verstöße verdeckt).
>
> **Mit `target_by_file: true`** (Abschnitt 4, nur bei `mode: fixed-root`) löst auch ein Glob mit
> Wildcard in der Mitte als Ziel auf: a-check nimmt dann die Schicht der **real gefundenen Datei** —
> dieselbe, die sie als Quelle bekäme. Das gilt für Ziele, die als Datei im Scan liegen; ein Paket-Import
> oder eine verschachtelte Klasse bleibt, wie sie war.

### 3.5 Heuristik-Ausnahmen konfigurieren

a-check erkennt Importe **text-heuristisch**, nicht über einen vollständigen
Parser. Selten wird ein harmloses Symbol fälschlich erkannt (z. B. ein
framework-fremdes `Queue.h`). In diesem Fall tragen Sie es in die Allowlist ein:

```yaml
markers:
  ignore_symbols: ["Queue.h"]
```

`ignore_symbols` wirkt auf erkannte **Importe** (z. B. falsch-positive
`core-impurity`/`tech-leak`); ein per `forbidden_constructs` oder `constructs`
erkanntes Text-Muster wird davon nicht erfasst — dort ist das Muster selbst die
Stellschraube (präzisere Regex bzw. weitere Zone).

### 3.6 Die deklarierte Architektur visualisieren (`--print-graph`)

**Voraussetzung:** Eine gültige `.a-check.yml` (Abschnitt 3.2).

**Vorgehen:**
1. Geben Sie den Architektur-Graphen als Mermaid-Flowchart aus:
   ```bash
   docker run --rm --network none -v "$(pwd)":/src:ro <a-check-image> --print-graph /src > architektur.mmd
   ```
2. Betten Sie die Ausgabe in einen `mermaid`-Codeblock eines Markdown-Dokuments
   ein oder rendern Sie sie mit einem Mermaid-Werkzeug.

**Ergebnis:** Ein Mermaid-`flowchart` der **deklarierten** Architektur: ein Knoten
je Schicht (nach effektiver Rolle eingefärbt), eine Kante je `edges`-Eintrag, eine
gestrichelte Kante je `allow`-Eintrag; `composition_root` und `adapter_sink`
erscheinen als isolierte Notizknoten. Bilden die konfigurierten Kanten einen Zyklus, steht
zusätzlich auf stderr ein Hinweis mit diesem Zyklus — stdout bleibt der Graph. Beispiel-Ausgabe
(Auszug, a-checks eigene
`.a-check.yml`):

```mermaid
flowchart TB
    L0["adapters<br/>internal/adapter/driven/**"]:::adapter
    L1["core<br/>internal/hexagon/core/**"]:::domain
    L2["ports<br/>internal/hexagon/port/**"]:::port
    C0["composition_root<br/>cmd/**<br/>internal/cli/**"]:::exempt
    S0["adapter_sink<br/>driver-common"]:::exempt
    L0 --> L1
    L0 --> L2
    L2 --> L1
    classDef domain fill:#fff4d6,stroke:#d4a017,color:#000
    classDef port fill:#e0f0e0,stroke:#3a8a3a,color:#000
    classDef adapter fill:#e0ecff,stroke:#2a6ad4,color:#000
    classDef exempt fill:#f0f0f0,stroke:#999999,stroke-dasharray:4 3,color:#000
```

**Hinweise:** Der Modus ist **read-only** und **scannt keine Quellen** — er liest
nur `.a-check.yml` und ist deterministisch (byte-identische Ausgabe bei gleicher
Config). Der Graph zeigt die **deklarierte Absicht**, keinen Beweis über den realen
Code: die kategorischen Regeln (`core-impurity`, `lateral-adapter`, `lateral-slice`,
`port-direction-mismatch`, `port-locality`) und das Roh-Text-Monopol (`construct-leak`)
erscheinen als Legende, nicht als gezeichnete Kante. Ein
`edges`/`allow`-Endpunkt, der auf keine Schicht zeigt, wird als eigener
Dangling-Knoten sichtbar (statt still ignoriert). Ein ladezeitiger Config-Fehler
(inkl. unbekannter Sprache), ein unbekanntes Flag oder ein zusätzliches Argument
nach dem Pfad führt zu Exit-Code 2.

**Als `make`-Target:** Wer `a-check.mk` bereits einbindet (Abschnitt 3.3), erhält
mit `--print-mk` neben `a-check` auch ein **`a-check-graph`**-Target — `make
a-check-graph > architektur.mmd` erzeugt denselben Graphen über dasselbe
digest-gepinnte Image, ohne die `docker run`-Details zu wiederholen.

### 3.7 Eine Vertical-Slice-Architektur (HexSlice) absichern

**Ziel:** Sie haben ein Projekt, dessen Application-Schicht in **Use-Case-Slices** organisiert ist
(je Slice ein Ordner mit Command/Handler/Validator und einem eigenen `ports/`-Ordner), und wollen zwei
Dinge erzwingen: (1) eine Slice greift **nicht** in eine andere hinein, (2) ein slice-lokaler Port wird
**nur** in seiner Slice benutzt. a-check prüft das mit den Regeln `lateral-slice` und `port-locality`.

**Beispielstruktur:**

```text
internal/hexagon/
  domain/order/…                         # Domäne
  application/order/
    createorder/{command,handler,…}.go   # Slice A
    createorder/ports/id_generator.go    #   ihr lokaler Port
    cancelorder/{command,handler,…}.go   # Slice B
    cancelorder/ports/notifier.go        #   ihr lokaler Port
    ports/order_repository.go            # von der Business-Area geteilter Port
internal/adapters/{driving,driven}/…   # Adapter
```

**Schritt 1 — jede Slice als eigenes `app`-Glob, jeder Port-Ordner als eigenes `port`-Glob.** Das ist
die entscheidende Regel: a-check leitet Slice- und Port-Grenzen aus den Glob-**Präfixen** ab. Ein Glob
muss deshalb ein **sauberes, literales Verzeichnispräfix** haben — also `…/createorder/**`, **nicht**
`…/createorder/*.go` und **nicht** ein zusammenfassendes `application/**/ports/**`.

```yaml
version: 1
languages: {go: ["**/*.go"]}
layers:
  domain: {globs: ["internal/hexagon/domain/**"], role: domain}
  ports:
    globs:
      - "internal/hexagon/application/order/createorder/ports/**"   # use-case-lokal
      - "internal/hexagon/application/order/cancelorder/ports/**"   # use-case-lokal
      - "internal/hexagon/application/order/ports/**"               # business-area-geteilt
    role: port
  app:
    globs:
      - "internal/hexagon/application/order/createorder/**"          # Slice A
      - "internal/hexagon/application/order/cancelorder/**"          # Slice B
    role: app
  adapters: {globs: ["internal/adapters/**"], role: adapter}
edges:
  - {from: app, to: domain}
  - {from: app, to: ports}
  - {from: ports, to: domain}
  - {from: adapters, to: app}
  - {from: adapters, to: domain}
composition_root: ["cmd/**"]
exclude: ["**/*_test.go"]
```

**Schritt 2 — `make a-check` laufen lassen.** Sauberer Code meldet nichts. Verstöße erscheinen so:

```text
…/createorder/handler.go:9: lateral-slice: app-Slice importiert fremde Slice …/cancelorder
…/createorder/handler.go:10: port-locality: app außerhalb Port-Scope …/cancelorder: …/cancelorder/ports
```

**So beheben Sie sie:**

* **`lateral-slice`** — Slice A braucht etwas aus Slice B: ziehen Sie den gemeinsamen Vertrag in einen
  **geteilten Port** (Business-Area- oder app-weite Ebene) und sprechen Sie ihn über diesen Port an,
  statt die fremde Slice direkt zu importieren.
* **`port-locality`** — Slice A nutzt den **lokalen** Port von Slice B: entweder gehört der Vertrag eine
  Ebene höher (dann in `…/order/ports/**` verschieben — „so gemeinsam wie nötig"), oder der Import ist
  falsch und sollte über einen Port der eigenen Slice laufen.

**Drei Fallstricke:**

* **Ein Richtungssegment im Port-Glob ist keine Lokalitäts-Grenze.** Trennen Sie Ihre Ports nach
  `inbound`/`outbound` — was Abschnitt 4 für `port-direction-mismatch` verlangt —, dann endet das
  Port-Glob naturgemäß auf dem Richtungssegment (`…/ports/outbound/**`). a-check zieht dieses
  Segment **zusätzlich** zum Port-Ordner ab, wenn die Schicht ihre `direction` trägt und der Port
  im Application-Baum liegt: **`port-locality` bleibt damit wirksam**, und eine `direction` an der
  Port-Schicht kostet Sie die zweite Regel nicht mehr. Trägt die Schicht **keine** Richtung, ändert
  sich an der Ableitung nichts — dann **meldet** der Lauf den betroffenen Port-Glob als Hinweis
  (`<glob> -> Scope <verzeichnis>`), statt still zu bleiben. Der Hinweis ist **advisory**: Er lässt
  den Exit-Code unberührt.

* **Saubere Präfix-Globs sind Pflicht — sonst verlieren Sie mehr als die zwei Regeln.** Ein `*.go`-
  oder `application/**/ports/**`-Glob hat kein literales Verzeichnispräfix; a-check kann das
  Import-**Ziel** dann keiner Schicht zuordnen und behandelt es als **repo-extern**. Die Folge geht
  über `lateral-slice`/`port-locality` hinaus: für solche Ziele greift auch die **Kanten**-Prüfung
  (`wrong-direction`) nicht — ein Import dorthin wird schlicht **nicht beurteilt**, weder positiv
  noch negativ. Nur die **Datei→Schicht**-Zuordnung bleibt intakt: die Port-*Dateien* unter einem
  solchen Glob werden weiterhin als `port` geprüft (`port-impurity`, `forbidden_constructs`). Nutzen
  Sie durchweg `…/**`-Verzeichnisglobs mit literalem Präfix, dann ist die Achse vollständig gegatet
  (Abschnitt 3.4, Kasten).
* **Klassisches Hexagonal ist nicht betroffen.** Liegen Ihre Ports als *Geschwister* der App
  (`hexagon/ports/**` neben `hexagon/services/**`) statt geschachtelt in den Slices, gibt es keine
  Slice-Lokalität — `port-locality` bleibt inert, und getrennte `app`-Schichten mit `edges` lösen kein
  `lateral-slice` aus. Die beiden Regeln sind **opt-in** über die geschachtelte HexSlice-Struktur.

### 3.8 Den Bericht maschinell auswerten (`--format`)

**Voraussetzung:** a-check ab `v0.28.0`. Ältere Versionen kennen den Schalter nicht (Exit-Code 2).

**Vorgehen:** Setzen Sie `--format json` oder `--format junit` **vor** den Pfad und leiten Sie stdout in eine
Datei um:

```bash
docker run --rm --network none -v "$(pwd)":/src:ro <a-check-image> --format json /src > a-check.json
docker run --rm --network none -v "$(pwd)":/src:ro <a-check-image> --format junit /src > a-check.xml
```

**Ergebnis:** Ein vollständiges Dokument in der Datei, auch ohne Befund. stderr bleibt leer, die
Exit-Codes sind dieselben wie sonst: `0` ohne Befund, `1` mit Befund. Bei Exit-Code 2 (Konfiguration oder
Aufruf fehlerhaft) steht die Meldung auf stderr und die Datei ist leer.

**In der CI**, hier GitLab: Der Bericht erscheint in der Testansicht, und der Job schlägt bei Befunden fehl.

```yaml
architektur:
  script:
    - docker run --rm --network none -v "$PWD":/src:ro <a-check-image> --format junit /src > a-check.xml
  artifacts:
    when: always          # auch nach einem fehlgeschlagenen Job
    reports:
      junit: a-check.xml
```

`make a-check` aus dem Fragment (Abschnitt 3.3) schreibt weiter den Klartext; für einen Bericht rufen Sie das
Image wie oben direkt auf.

**JSON.** Alle Schlüssel außer `exceptions` sind immer vorhanden, leere Werte stehen als `""` oder `[]`:

| Schlüssel | Inhalt |
|---|---|
| `schema` | `a-check-report/1`. Die Zahl steigt, wenn ein Feld entfällt, umbenannt wird oder seine Bedeutung ändert; neue Felder, neue `kind`-Werte und neue Regelnamen können jederzeit hinzukommen |
| `exit_code` | `0` oder `1` |
| `scanned` | was geprüft wurde: `files`, `layers`, `imports`, `resolved_imports` (davon auf eine Schicht aufgelöst), `build_files`, `build_dependencies`, `resolved_build_dependencies` |
| `summary` | `total` und je Regel mit Befund die Anzahl |
| `findings` | je Befund `rule`, `id`, `file`, `line`, `source_layer`, `target_layer`, `symbol`, `pattern`, `match`, `message` |
| `notices` | alle Hinweise des Laufs, **ungekürzt**, je mit `kind` und den Angaben des Hinweises, ohne Abhilfe-Text |
| `exceptions` | nur mit `exceptions` in der Konfiguration (Abschnitt 4): `today` (Stichtag), `entries` (jede Ausnahme mit allen Feldern, `status` `active`, `expired` oder `unused` und der Zahl `covered`) und `covered` (die gedeckten Befunde, je mit `exception`). `findings`, `summary` und `exit_code` nennen nur offene Befunde |

`id` ist Ihre eigene Kennung (Abschnitt 4, `rule_ids`). Beispiel: je Befund Kennung, Schichten und Fundstelle:

```bash
jq -r '.findings[] | [.id, .source_layer, .target_layer, "\(.file):\(.line)"] | @tsv' a-check.json
```

**Ein grüner Bericht über nichts** ist an `scanned` erkennbar:

- `files` gleich null: Kein Glob unter `languages` trifft eine Datei.
- `imports` gleich null: In den Schichten steht kein Import. Nennt `notices` zugleich viele Dateien als
  `coverage`, treffen die `layers`-Globs den Quellbaum nicht.
- `imports` über null und `resolved_imports` gleich null: Kein Import führt auf eine Schicht; der Hinweis
  `resolution` nennt die Schichten.

**JUnit XML.** Eine `testsuite` namens `a-check`. Der erste Testfall `Scan` ist immer bestanden und trägt in
`system-out` die Prüfmenge und die Hinweise, je Zeile ein JSON-Objekt. Danach folgt je Befund ein
fehlgeschlagener Testfall mit der Regel in `classname` (`a-check.wrong-direction`) und der Fundstelle in
`name` und `file`. Ein durch eine Ausnahme gedeckter Befund ist ein übersprungener Testfall (`skipped`); die Ausnahmen selbst
stehen in der letzten Zeile von `system-out`. Wie Ihre CI `skipped` anzeigt, haben wir nicht geprüft.

**Regeln für den Schalter.** `--format text` ist der Default und entspricht dem Aufruf ohne Schalter.
Mit Exit-Code 2 enden ein anderer Wert, `--format` hinter dem Pfad und `--format` neben `--version` oder
einem der `--print-…`-Schalter.

## 4. Konfiguration (`.a-check.yml`)

Die Datei liegt in der Repo-Wurzel und wird **streng** dekodiert. Beispiel:

```yaml
version: 1
languages:
  go: ["**/*.go"]                 # Sprache -> Datei-Globs
layers:
  core:     ["internal/core/**"]  # Schicht -> Pfad-Muster
  ports:    ["internal/ports/**"]
  adapters: ["internal/adapters/**"]
edges:
  - {from: adapters, to: ports}   # erlaubte gerichtete Kante
  - {from: ports,    to: core}    # Ports dürfen Domänentypen referenzieren
  # - {from: adapters, to: core}  # falls Adapter Domänentypen direkt referenzieren
adapter_sink: driver-common       # gemeinsame Adapter-Senke (optional)
tech:
  - {pattern: "net/http", adapter: http}   # Tech -> Adapter (optional)
  # - {pattern: "Q[A-Za-z]", adapter: adapters/ui, match: regex}  # RE2 statt Substring
composition_root: ["cmd/**"]      # verdrahtet alles, von den Schicht-Regeln ausgenommen (optional)
allow:                            # explizit erlaubte Sonderkanten/Re-Exports (optional)
  - {from: ports, to: ports}
forbidden_constructs:             # Schicht -> verbotene Text-Muster (Port-Disziplin, optional)
  ports: ["impl "]                # NUR Schichten mit Rolle `port`; sonst Exit 2 (siehe unten)
constructs:                       # Roh-Text-Monopol: Muster nur in dieser Zone (optional)
  - {pattern: 'dlopen\s*\(', match: regex, adapter: adapters/plugin}
markers:
  ignore_symbols: []              # Heuristik-Ausnahmen (optional)
```

**Globs** vergleichen den ganzen Pfad ab der Scan-Wurzel: `**` überspannt Verzeichnisse, `*` und `?` bleiben
innerhalb eines Namens, jedes andere Zeichen trifft sich selbst — auch Umlaute (`büro/**`). Trifft ein Glob mit Umlaut
trotzdem nicht, ist der Name im Dateisystem meist zerlegt gespeichert (`u` und ein eigenes Zeichen für die Punkte, etwa
aus macOS); a-check gleicht das nicht an. Abhilfe: das Verzeichnis mit zusammengesetztem Zeichen umbenennen. `b*ro/**`
ordnet zwar die Dateien zu, wird als Schicht aber ohne `target_by_file` nicht als Import-Ziel erkannt: Kanten **in** sie bleiben
ungeprüft oder fallen an eine Schicht, die das Verzeichnis umschließt.

**Grenze: Namen in Import-Zeilen liest a-check nur in ASCII.** Was in Anführungszeichen steht (Go, C++, TypeScript), wird
ganz gelesen. Für Namen ohne Anführungszeichen gilt:

- **Kotlin, Java, Rust und Python `import …`:** Der Name endet vor dem ersten anderen Zeichen, `import firma.büro.Akte` wird zu
  `firma.b`. a-check ordnet den gekürzten Namen zu. Die Kante kann dadurch ungeprüft bleiben, oder es
  entsteht ein **falscher Befund**. Beginnt der Name mit einem solchen
  Zeichen, liest a-check das Ziel nicht.
- **C#:** Steht ein solches Zeichen im Namensraum oder im Alias, wird die Zeile nicht gelesen.
- **Python `from … import`:** Steht es im Modulpfad hinter `from`, wird die Zeile nicht gelesen; die Namen hinter `import` stören nicht.
- **Go und TypeScript:** Die Zeile wird nicht gelesen, wenn links vom Ziel ein solcher Name steht (Go-Alias, importierter Name,
  `import maß = require(…)`).

**Pflichtblöcke:** `version`, `languages`, `layers`, `edges`.
**Gültige `languages`-Schlüssel:** genau `go`, `cpp`, `rust`, `kotlin`, `java`, `python`,
`csharp`, `typescript` — exakt so zu schreiben (z. B. `cpp`, **nicht** `c++`; `csharp`,
**nicht** `c#`; `typescript`, **nicht** `ts`);
ein anderer Schlüssel bricht mit Exit-Code 2 ab (kein stilles Ignorieren). Jeder Schlüssel
bildet auf eine Liste von Datei-Globs ab, z. B. `cpp: ["**/*.h", "**/*.cpp"]`,
`rust: ["**/*.rs"]`, `kotlin: ["**/*.kt"]`, `java: ["**/*.java"]`, `python: ["**/*.py"]`,
`csharp: ["**/*.cs"]`, `typescript: ["**/*.ts", "**/*.tsx", "**/*.mts", "**/*.cts"]`.
**Optionalblöcke:** `adapter_sink`, `tech`, `composition_root`, `allow`,
`forbidden_constructs`, `allowed_imports`, `constructs`, `shapes`, `build_edges`, `cycles`, `coverage`, `qualified_names`, `implements`, `rule_ids`, `exceptions`, `markers`, `resolution`, `exclude`. Fehlt ein Optionalblock, entfällt die
zugehörige Prüfung (kein stiller Standardwert) — fehlt z. B. `adapter_sink`,
darf **kein** Adapter einen anderen importieren (strengere Auslegung). Das
vollständige Schema steht in der [Spezifikation](../../spec/spezifikation.md).

**Verbotene Konstrukte je Schicht (`forbidden_constructs`).** Der Block bindet Text-Muster an eine
**Schicht**, an jeder Rolle. An einer Port-Schicht heißt der Befund `port-impurity` (die
Port-Disziplin aus [`AC-FA-RULE-004`](../../spec/lastenheft.md#ac-fa-rule-004--port-disziplin-regel-port-impurity)),
an jeder anderen `forbidden-construct`
([`AC-FA-RULE-014`](../../spec/lastenheft.md#ac-fa-rule-014)). Gemeldet wird je Muster und Datei
**einmal**, an der ersten Zeile mit Treffer; in den C-Syntax-Sprachen zählen Kommentare nicht, in
Python auch ein `#`-Kommentar (ausgewiesene Grenze, wie bei `constructs`); Dateien unter
`composition_root` sind ausgenommen.

```yaml
forbidden_constructs:
  app: ["java.sql."]        # die Anwendungsschicht spricht kein JDBC — auch nicht voll qualifiziert
```

Ein Eintrag, der **nie melden könnte**, bricht beim Laden mit **Exit-Code 2** statt still zu wirken:
eine Schicht, die nicht in `layers` steht (Tippfehler), ein leeres Muster, eine leere Musterliste.
Ein a-check vor [`AC-FA-RULE-014`](../../spec/lastenheft.md#ac-fa-rule-014) lehnte einen Eintrag an einer Nicht-Port-Schicht ebenfalls mit
Exit 2 ab — den Pin vor der Konfiguration heben. Das Gegenstück mit Zonen statt Schichten ist
`constructs` (siehe unten).

**Erlaubte fremde Importe je Schicht (`allowed_imports`).** Für eine Schicht, die nur eine
geschlossene Menge fremder Typen nutzen soll — etwa ein Modul reiner Datentypen —, listet
`allowed_imports` die erlaubten Importe; jeder andere Import der Schicht auf ein **fremdes** Ziel ist
ein Befund `import-unlisted`:

```yaml
allowed_imports:
  types: ["java.util.", "java.time.", "java.math.BigDecimal"]
  core:  ["strings", "fmt", "sort", {pattern: 'golang\.org/x/text/.*', match: regex}]
```

- Ein Eintrag trifft **genau** — `strings` erlaubt nicht `stringsx`, `path` nicht `path/filepath`
  (in Go ein anderes Paket). Endet er auf `.`, `/` oder `:`, trifft er **alles darunter**:
  `java.util.` erlaubt `java.util.UUID` und `java.util.concurrent.Executor`.
- Ein Objekt `{pattern, match: regex}` muss den **ganzen** Import treffen.
- Verglichen wird das Symbol, wie a-check es je Sprache liest: in Rust nur die Crate (`std`, nicht
  `std::fmt`), in Python bei `from a import b` nur `a`, in TypeScript der Specifier — dort erlaubt der
  Eintrag `.` jeden relativen Import (nur das Barrel: `{pattern: '\.', match: regex}`).
- Fremd heißt: das Ziel liegt in keiner Schicht. Importe in eigene Schichten regelt `edges`;
  Koordinaten aus Build-Dateien regelt `tech` — eine geschlossene Liste der Build-Abhängigkeiten
  leistet `shapes`. Ein interner Import, den a-check keiner Schicht zuordnen kann, gilt als fremd und
  meldet sichtbar; die Abhilfe ist die Auflösung (`resolution`) oder ein Eintrag. Das gilt auch für
  eine Zeile, die die Grenz-Diagnose als „unbeurteilt“ nennt (etwa ein relativer TypeScript-Import
  ohne `mode: relative`): unbeurteilt bleibt sie für die Kanten-Regeln, die Allowlist sieht sie.

Unbekannte Schicht, leere Liste, leerer Eintrag, ein Objekt ohne `match: regex` und eine nicht
kompilierbare Regex sind Exit 2.

**Tech-Muster (`match`, Adapter-Liste, `composition_root`).** Ein `tech`-Eintrag ist
`{pattern, adapter}` mit optionalem `match: substring|regex` (Standard `substring`).
`substring` prüft, ob das importierte Symbol den Text enthält; `match: regex`
interpretiert `pattern` als **RE2-Regex** (unverankert) — nötig, wenn ein Framework
nur als Muster fassbar ist, etwa Qt-Header `Q[A-Za-z]`. `adapter` ist ein Pfad
**oder eine Pfad-Liste** — das Symbol ist dann in **jedem** gelisteten Adapter
erlaubt (z. B. `{pattern: yaml, adapter: [adapters/config, adapters/report]}`;
eine leere Liste, ein leerer Listen-Eintrag oder ein leerer/fehlender
`adapter` bricht mit Exit-Code 2). Der Adapter-Abgleich ist ein
**Teilstring**-Vergleich auf dem Dateipfad (nicht segmentgrenzen-bewusst —
`adapters/config` matcht auch `adapters/configurator`; präzise Fragmente wählen). Standardmäßig ist die Composition Root
von der Tech-Kapselung ausgenommen; mit `composition_root: forbid` am Eintrag
meldet `tech-leak` auch dort (die Schicht-Regel-Ausnahme des Verdrahtungspunkts
bleibt bestehen). Ein unbekannter `match`-Wert, eine ungültige Regex oder ein
`composition_root`-Wert außerhalb `allow`/`forbid` bricht mit
Exit-Code 2 ab. Treffen mehrere Muster dasselbe Symbol, greift das **zuerst notierte**.

**Roh-Text-Monopol (`constructs`).** `tech` beurteilt **Import-Symbole**. Manche
Architektur-Invarianten hängen aber an einem Konstrukt, das gar keine Import-Zeile ist —
klassisch das dynamische Laden: `dlopen`/`dlsym`/`dlclose` dürfen nur im Plugin-Adapter
**aufgerufen** werden, und der Aufruf kommt über einen transitiven Header oder einen lokalen
Prototyp auch ohne eigenen `#include` aus. Dafür gibt es `constructs`: eine Top-Level-Liste
von Einträgen `{pattern, adapter}` mit **derselben** Mechanik wie `tech` —
`match: substring|regex` (Standard `substring`, `regex` = RE2), `adapter` als Pfad **oder**
Pfad-Liste (die erlaubte **Zone**), `composition_root: allow|forbid` (Standard `allow`), dazu
`strings: match|ignore` (Standard `match`, siehe unten):

```yaml
constructs:
  - pattern: '\bdl(m?open|sym|close)\s*\('   # RE2: der AUFRUF, nicht der Include
    match: regex
    adapter: src/adapters/plugin             # einzige erlaubte Zone
    composition_root: forbid                 # auch die Verdrahtung darf nicht laden
```

Jedes Vorkommen **außerhalb** aller Zonen ist ein Befund `construct-leak` (Exit-Code 1). Bei einem
Eintrag mit `match: regex` nennt die Meldung neben dem Muster den **getroffenen Text** — den ersten
Treffer der Zeile, mit `strings: ignore` aus der Zeile ohne Zeichenketten:

```text
domain/src/main/kotlin/dev/example/domain/Row.kt:4: construct-leak: Konstrukt java\.sql\.[A-Za-z]+ außerhalb persistence, Treffer: java.sql.ResultSet
```

Bei `match: substring` bleibt die Meldung wie sie war (der Treffer wäre das Muster selbst); ein leerer
Treffer bekommt keinen Zusatz, ein langer wird nicht gekürzt. Der Treffer stammt aus der Zeile, gegen die
a-check abgleicht — Kommentare sind dort entfernt, mit `strings: ignore` sind Zeichenketten durch
Leerzeichen ersetzt —, steht also nicht immer wörtlich so in der Quelle. Ein Backslash erscheint als
`\\`, ein Wagenrücklauf (CRLF-Dateien) als `\r`. Vier Eigenschaften sind wichtig:

- **Scan-weit.** Die Prüfung gilt für **jede** gescannte Datei — auch für Dateien, die in
  **keinem** `layers`-Glob liegen (ein `main.cpp` außerhalb der Schichten, ein Werkzeug-Ordner).
  Ein Monopol ist eine Aussage über den ganzen Baum. `exclude` greift wie immer davor.
- **Kommentare zählen nicht — außer in Python.** Gematcht wird dieselbe Quelle wie bei den
  Importen. In den C-Syntax-Sprachen (C++, Go, Rust, Kotlin, Java, C#, TypeScript) sind `//` und
  `/* */` entfernt: ein `dlopen(` im Kommentar meldet **nicht** — eine bewusste Abweichung von
  einem `grep`-Skript, das dieselbe Regel trägt (dort ist der Kommentar ein Falsch-Positiv).
  Steht ein Blockkommentar ohne Zeilenumbruch zwischen zwei Wörtern oder zwischen Wort und `"`, bleibt dort ein Leerzeichen: `foo/* */bar` wird als `foo bar` abgeglichen,
  `foo/* */(` als `foo(`.
  **Python** wird bewusst nicht gestrippt; dort meldet auch ein Treffer im `#`-Kommentar. Grund:
  ein `#` in einer Zeichenkette würde beim Strippen den Zeilenrest verschlucken und könnte einen
  **echten** Treffer verbergen — ein stiller Fehlbefund wiegt schwerer als ein sichtbarer
  Falsch-Positiv.
- **Zeichenketten zählen — außer mit `strings: ignore` in Kotlin und Go.** Ohne den Schalter meldet
  auch ein Treffer in einer Zeichenkette, etwa eine Fehlermeldung, die `java.sql.Connection` nennt.
  Mit `strings: ignore` am Eintrag blendet a-check in **Kotlin**- und **Go**-Dateien jede Zeichenkette
  und jedes Zeichen-Literal samt Anführungszeichen aus, bevor es abgleicht; die Zeilennummern bleiben.
  In Kotlin bleiben Vorlagen-Ausdrücke Code (`"${java.sql.Connection::class.simpleName}"` meldet,
  `"${f("java.sql.Connection")}"` nicht — die Zeichenkette in der Vorlage ist wieder eine). **Achtung
  Go:** dort ist auch jeder Import-Pfad eine Zeichenkette — ein Muster, das Importe treffen soll,
  bekommt den Schalter nicht. In allen anderen Sprachen, und in einer Datei, die sich nicht zerlegen
  lässt (offene Zeichenkette), wirkt der Schalter nicht: der Treffer bleibt ein Befund, und ein eigener
  Hinweis nennt ihn mit dem Grund:

  ```text
  Hinweis: 1 Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:
    domain/src/main/java/dev/example/domain/Text.java:3: Zeichenketten in java nicht erkannt
    Abhilfe: strings: ignore blendet nur Zeichenketten in zerlegbaren Kotlin- und Go-Dateien aus.
  ```

  Bedenken Sie: ein Name, den Code als Zeichenkette benutzt (`Class.forName("java.sql.Driver")`), fällt
  mit dem Schalter ebenfalls heraus.
- **Unabhängig von `forbidden_constructs`.** Der ältere Block bindet Muster an eine **Schicht**
  und meldet als `port-impurity`; `constructs` bindet an eine **Zone**, gilt scan-weit und meldet
  als `construct-leak`. Beide Blöcke existieren nebeneinander.

  **Sie sind komplementär, nicht austauschbar.** `forbidden_constructs` ist eine **Blacklist**
  („dieses Muster ist in Schicht X verboten"), `constructs` ein **Monopol** („dieses Muster ist
  **nur** in Zone Y erlaubt, überall sonst ein Befund"). Wer eine Blacklist braucht, kann sie mit
  `constructs` nur nachbauen, indem er **alle übrigen Zonen** aufzählt — und die Liste bei jeder
  neuen Schicht nachzieht. Für eine Schicht-Blacklist außerhalb der Rolle `port` gibt es derzeit
  kein Werkzeug; das ist eine bekannte Lücke, keine Umgehung, die Sie übersehen haben.

Ein leeres/fehlendes `pattern`, ein leerer/fehlender `adapter` (auch als leere Liste oder leerer
Listen-Eintrag), ein unbekannter `match`-/`composition_root`-/`strings`-Wert oder eine ungültige Regex
brechen mit **Exit-Code 2** ab. Ohne `constructs`-Block entfällt die Regel vollständig.

**Sollform je Datei (`shapes`).** `constructs` und `tech` sind **Verbotslisten**: gemeldet wird,
was Sie vorher als Muster aufgeschrieben haben. Für eine Build-Datei reicht das nicht — Gradle
kennt viele gleichwertige Schreibweisen, eine Abhängigkeit oder ein Plugin einzutragen
(`plugins` mit Zeilenumbruch vor `{`, `compileClasspath += files(…)`, `add("…", run { … })`, …),
und jede Schreibweise, die Ihre Liste nicht kennt, geht still durch. `shapes` dreht die
Beweislast um: **In der Datei steht nur, was ausdrücklich erlaubt ist; alles andere ist ein
Befund.**

```yaml
shapes:
  - files: ["domain/build.gradle.kts"]       # Globs relativ zur Scan-Wurzel; jeder muss treffen
    dialect: kotlin                          # *.kt / *.kts
    mode: allow-statements
    allow:
      - 'plugins { kotlin("jvm") }'          # literal — wird wie die Datei normalisiert
      - 'kotlin { jvmToolchain(25) }'
      - |
        dependencies {
          testImplementation(kotlin("test"))
        }
      - {pattern: 'version="[^"$\\]*"', match: regex}   # RE2, gegen die GANZE Anweisung
```

So prüft a-check die Datei:

- **Normalisiert.** Kommentare fallen weg, Zeichenketten bleiben unverändert, Leerraum und
  Zeilenumbrüche spielen keine Rolle — `plugins\n{` ist dasselbe wie `plugins {`. **Eine**
  Ausnahme: Ein Zeilenende nach einem Operator (`!!`, `++`, `>`, `=` …) setzt die Anweisung fort;
  `x!!` und `y()` auf zwei Zeilen werden zu **einer** Anweisung. Das macht die Prüfung strenger
  (ein Fehlalarm), nie durchlässiger. Ihre
  `allow`-Einträge dürfen darum lesbar und mehrzeilig sein; sie werden genauso normalisiert.
- **Je Anweisung auf oberster Ebene.** Ein Block zählt **mit seinem ganzen Inhalt** als eine
  Anweisung. Wer einen Block erlaubt, muss ihn vollständig nennen — eine weitere Zeile im
  `dependencies`-Block ist eine andere Anweisung und damit ein Befund `shape-unlisted`.
  Reihenfolge und Wiederholung erlaubter Anweisungen sind egal.
- **Unabhängig von Schichten.** Die Datei braucht weder einen `languages`- noch einen
  `layers`-Eintrag, und auch die Composition Root ist nicht ausgenommen.

Ein Befund nennt Datei, Zeile und die normalisierte Anweisung:

```text
domain/build.gradle.kts:14: shape-unlisted: compileClasspath+=files("evil.jar")
```

**Nie benutzte Einträge melden (`unused: fail`).** Eine Positivliste veraltet still: Ein Eintrag,
der nichts mehr trifft, erlaubt weiter etwas, das niemand mehr braucht. Mit `unused: fail` im
Eintrag meldet a-check jeden `allow`-Eintrag, der in **keiner** Datei des Eintrags trifft, als
Befund `shape-unused` — verortet an seiner Zeile in der `.a-check.yml`:

```text
.a-check.yml:14: shape-unused: literal: apply(plugin = "nie-benutzt")
```

Ohne `unused: fail` bleibt ein solcher Eintrag still; ein Warn-Level gibt es nicht.

**`go.mod` prüfen (`dialect: gomod`).** Für Go-Module gilt dieselbe Positivliste mit eigener,
aus der Go-Modulreferenz abgeleiteter Lexik: Eine **Anweisung** ist eine Direktive; ein Block
`require ( … )` ist **eine** Anweisung, seine Zeilen darin durch `;` getrennt. Kommentare
(`// indirect`), Einrückung und Leerraum **innerhalb** einer Zeile zählen nicht — ein
**Zeilenumbruch** dagegen schon: In `go.mod` trennt er Anweisungen.

```yaml
shapes:
  - files: ["go.mod"]
    dialect: gomod
    mode: allow-statements
    allow:
      - 'module example.com/svc'
      - {pattern: 'go 1\.[0-9]+(\.[0-9]+)?', match: regex}
      - |
        require (
          github.com/a/b v1.2.3
          golang.org/x/c v0.1.0
        )
```

Eine weitere `require`-Zeile ändert den Block und meldet `shape-unlisted`, ebenso eine neue
`replace`-Direktive. Exit-Code 2 statt eines stillen Grüns, wenn die Datei etwas enthält, das die
Referenz verbietet oder das sich nicht eindeutig lesen lässt: `/* */`, ein `;` außerhalb einer
Zeichenkette, ein Zeilenende in einer Zeichenkette, ein an Zeichen geklebtes `=>`, eine Klammer
innerhalb eines Tokens, ein offener oder geschachtelter Block — die vollständige Liste steht in der
[Spezifikation](../../spec/spezifikation.md#spec-extract-001--import-extraktion). Einen erlaubten
Block schreiben Sie in der `allow`-Liste **mehrzeilig** wie in der Datei: Die einzeilige
Befund-Meldung (`require (a v1;b v2)`) ist keine gültige `go.mod`-Zeile und lässt sich nicht als
Eintrag übernehmen.

**`package.json` und andere JSON-Dateien prüfen (`dialect: json`).** Die Lexik folgt RFC 8259:
JSON kennt keine Kommentare, Leerraum außerhalb von Zeichenketten zählt nicht. Eine **Anweisung**
ist ein **Mitglied des Wurzel-Objekts** — Schlüssel und ganzer Wert. Einen Eintrag schreiben Sie
als Mitglied, ohne die äußeren Klammern; a-check schließt ihn zum Zerlegen selbst in `{ }` ein:

```yaml
shapes:
  - files: ["package.json"]
    dialect: json
    mode: allow-statements
    allow:
      - '"name": "web"'
      - '"private": true'
      - '"dependencies": { "react": "^18.2.0" }'
      - {pattern: '"version":"[^"$\\]*"', match: regex}
```

Eine weitere Abhängigkeit ändert das Mitglied `dependencies` und meldet `shape-unlisted`, ebenso
ein neues Mitglied wie `"scripts": { "postinstall": … }`. Die Datei muss **gültiges JSON** nach
RFC 8259 sein; Exit-Code 2 bei jeder Abweichung — etwa Kommentare (`//`, `/* */`, `#`),
JSON5-Schreibweisen (einfache Anführungszeichen, abschließendes Komma, `+1`, `.5`), ein fehlendes
Komma, ein ungültiges Literal (`tru`), eine ungültige Escape-Folge (`"\x"`), ein unmaskiertes
Steuerzeichen oder ungültiges UTF-8. Ebenso Exit 2, wenn die Wurzel kein Objekt ist, und wenn ein
`allow`-Eintrag selbst schon in `{ }` steht oder in `{ }` gesetzt kein gültiges JSON ergibt.
Die Meldung eines Befunds lässt sich nach dem Entmaskieren (`\\` → `\`) als Eintrag übernehmen.

**Befundzeilen sind einzeilig.** Jede `shape-*`-Meldung steht auf **einer** Zeile: ein Backslash
erscheint als `\\`, ein Zeilenende als `\n`, ein Wagenrücklauf als `\r` — eindeutig, zwei
verschiedene Anweisungen ergeben nie dieselbe Meldung. Verglichen wird immer der Originaltext.
`shape-unused` nennt die Art des Eintrags als Präfix (`literal: …` bzw. `regex: …`).

**Die ganze Datei festschreiben (`mode: exact`).** Statt einer Liste kann eine Datei auch einer
**Sollform-Datei** gleichen müssen — Anweisung für Anweisung, in derselben Reihenfolge, nach
derselben Normalisierung:

```yaml
shapes:
  - files: ["app/build.gradle.kts"]
    dialect: kotlin
    mode: exact
    expect: sollform/app.build.gradle.kts   # relativ zur Scan-Wurzel
```

Gemeldet wird die **erste** Abweichung als `shape-differs` — eine Anweisung anders
(`… (erwartet: …)`), zusätzlich (`… (nicht in der Sollform)`) oder fehlend (`fehlt: …`). `exact`
ist strenger als eine Liste, aber auch spröder: Jede inhaltliche Änderung braucht eine neue
Sollform-Datei. Eine fehlende Sollform-Datei ist Exit-Code 2.

**Regex-Einträge sehen Text, keine Bestandteile.** Ein Regex trifft die **ganze** normalisierte
Anweisung (er ist automatisch verankert). Schreiben Sie variablen Zeichenketten-Inhalt als
Klasse, die keinen Begrenzer durchquert — `"[^"$\\]*"` —, **nie** als `".*"`: ein `.*` überspannt
auch Code, `version=".*"` träfe `version="1"+run{dependencies.add(…)}+""`. Diese Grenze ist
benannt, nicht abgefangen.

**Exit-Code 2** statt eines stillen Grüns, wenn: ein `files`-Glob keine Datei trifft oder sein
Verzeichnis-Präfix einen Symlink enthält (a-check folgt keinem Symlink aus der Scan-Wurzel; eine
vom Glob getroffene **Symlink-Datei** wird nicht geprüft, sondern übergangen — ist sie der einzige
Treffer, meldet a-check „trifft keine Datei“); eine
getroffene Datei zugleich in `exclude` steht (Widerspruch); ein Glob aus der Scan-Wurzel
hinauszeigt; der `dialect` unbekannt ist; ein `allow`-Eintrag sich nicht zerlegen lässt oder
mehr als eine Anweisung ergibt; eine Regex nicht kompiliert; Schlüssel und Modus nicht
zusammenpassen (`allow`/`unused` bei `exact`, `expect` fehlt bei `exact` oder steht bei
`allow-statements`, ein `unused`-Wert außer `fail`); die Sollform-Datei fehlt, aus der Scan-Wurzel
hinauszeigt, keine reguläre Datei ist, einen Symlink irgendwo im Pfad hat (er wird nicht
verfolgt) oder dieselbe Datei ist wie eine geprüfte (auch über einen Hardlink); oder eine geprüfte Datei bzw. die Sollform-Datei sich nicht zerlegen lässt (offener Block, offene Zeichenkette). a-check prüft **Text nach Normalisierung**,
nicht die Gradle-Semantik: Was ein erlaubtes Plugin selbst einträgt, sieht es nicht — dafür
braucht es eine Prüfung im Build.

**Zyklen zwischen Schichten (`cycles: fail`).** `edges` beurteilt jede Kante einzeln. Erlaubt die
Konfiguration beide Richtungen zwischen zwei Schichten — oder öffnet eine `allow`-Sonderkante die
Rückrichtung —, ist ein Zyklus zwischen ihnen mit keiner einzelnen Kante falsch. `cycles: fail`
prüft deshalb den Graphen der Kanten, die im Code **tatsächlich** vorkommen (Importe und, mit
`build_edges`, Build-Kanten), und meldet jede Gruppe von Schichten, die einander gegenseitig
erreichen, als **einen** Befund:

```text
app/…/Pricing.kt:3: cycle: Zyklus app -> billing -> app (app -> billing: app/…/Pricing.kt:3; billing -> app: billing/…/Invoice.kt:3)
```

Genannt wird ein kürzester Zyklus ab der nach Name (Byte-Reihenfolge) ersten Schicht, je Kante mit einer
Fundstelle; hat die Gruppe mehr Schichten, folgt `; Gruppe: …`. Kanten innerhalb einer Schicht,
aus Dateien ohne Schicht und aus `composition_root` zählen nicht. Unabhängig vom Schalter nennt
`--print-graph` auf stderr einen Zyklus, den schon die **konfigurierten** Kanten bilden — der
Hinweis ändert keinen Exit-Code.

**Voll qualifizierte Namen in Kotlin (`qualified_names: [kotlin]`).** Kotlin erlaubt jeden Typ ohne
`import`, wenn man ihn ausschreibt — `val repo: dev.example.adapters.persistence.JdbcOrderRepository?`
in der Domäne geht an jeder Import-Regel vorbei. Mit dem Schalter liest a-check solche Namen als
Kanten, die dieselben Regeln durchlaufen wie ein Import:

```yaml
qualified_names: [kotlin]
```

Ein Name zählt, wenn er mit dem `package_base` aus `resolution.kotlin` beginnt oder ein
`tech`-Muster trifft (`java.sql.ResultSet`); `order.items.size` bleibt außen vor. Gelesen wird nur
Code — nie Kommentare, KDoc-Referenzen `[dev.example.…]` oder Zeichenketten, auch nicht die
`package`- und `import`-Direktiven. Ein Kommentar am Punkt (`java.sql/* */.ResultSet`) stört nicht, Leerraum schon. Backticks ändern nichts: ``java.net.`http`.HttpClient`` ist derselbe Name wie ohne. Die Kante reicht bis zum Typ (`dev.example.a.Repo.Companion.of()`
→ `dev.example.a.Repo`), steht je Datei einmal an der ersten Zeile, und ist der Typ importiert,
zählt nur der Import. Ohne `package_base` greift der Schalter nur über `tech`; scannt `languages`
kein Kotlin, ist er ein Konfigurationsfehler (Exit-Code 2). Java ist ausgenommen.

Ist ein Name über Zeilen verteilt (`dev.example.adapters.` am Zeilenende, oder Zeilen, die mit `.`
weitergehen), zählt er nur, wenn schon der erste Teil den Typ trägt (`dev.example.Config` /
`.builder()`). Sonst zählt er nicht; beginnt er zusammengesetzt mit dem `package_base` oder trifft
er ein `tech`-Muster, steht er in einem eigenen Hinweis, der den Exit-Code nicht ändert — eine
gewöhnliche Aufrufkette (`repo` / `.find()`) erscheint dort nicht:

```text
Hinweis: 1 Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:
  domain/…/Fqn.kt:5: voll qualifizierter Name über Zeilenumbruch
  Abhilfe: Namen auf einer Zeile schreiben, Schnittstellen eindeutig benennen oder die Grenze bewusst hinnehmen.
```

Dort steht auch eine Datei, die sich nicht lesen lässt (`Datei für Namen und Supertypen nicht
lesbar` — eine offene Zeichenkette oder ein offener Kommentar); ihre Importe werden weiter geprüft.
Typen, die Kotlin implizit kennt (`kotlin.*`, `java.lang.*`) oder die nur inferiert sind, sieht
a-check nicht. Umgekehrt liest a-check eine Folge nach `?.`, `!!.` oder `)` als Namen
(`x?.dev.example.a.Repo` wird eine Kante) — eine Form, die als Mitglieds-Zugriff selten vorkommt. Wer
ein Image pinnt, hebt den Pin vor dem Schlüssel.

**Woher implementierte Schnittstellen kommen (`implements`).** Im Hexagon ist eine Schnittstelle,
die ein Adapter implementiert, ein Port. Liegt sie in der Anwendungsschicht, ist der Import trotzdem
erlaubt — a-check sieht ohne diese Regel nur den Import, nicht, dass die Klasse ihn implementiert:

```yaml
implements:
  - {iface_layer: app, impl_layer: adapter}
```

Ein Wert nennt eine Schicht über ihren Namen, sonst jede Schicht dieser Rolle. Gelesen werden in
Kotlin-Dateien die Supertypen jeder Klasse, jedes `object` (auch `companion object` und anonym) und
jeder `enum class` — mehrzeilig, mit Konstruktor-Argumenten, `by`-Delegation und Typargumenten; ein
Typargument ist kein Supertyp, und Backticks gehören nicht zum Namen. Ein Supertyp wird wie in Kotlin aufgelöst: umschließende
Deklarationen, ein Import (auch mit `as`), dasselbe Paket, ein Stern-Import, zuletzt der
ausgeschriebene Name. Ein Supertyp, der nicht auf eine gescannte Schnittstelle führt (`Exception`,
eine Klasse), wird nicht beurteilt:

```text
adapters/persistence/…/SystemClock.kt:5: implements: SystemClock implementiert dev.example.app.Clock aus app (persistence)
```

Steht dieselbe Schnittstelle in Dateien verschiedener Schichten (`expect`/`actual`), meldet der
Hinweis des Kotlin-Textmodells `Schnittstelle mehrdeutig (…)` statt eines Befunds. Eine
Schnittstelle, die eine andere erweitert (`interface TimedClock : Clock`), ist kein Befund, und
a-check folgt Supertypen nicht über eine solche Zwischen-Schnittstelle: `class X : TimedClock` meldet
nichts, auch wenn `Clock` aus `iface_layer` stammt. Grenzen:
ein `by`-Ausdruck mit `{` (`by Clock { … }`, `by object : X { … }`) beendet die Liste und gilt als
Rumpf — Deklarationen darin bekommen den Namen der Klasse als Präfix, Deklarationen im echten Rumpf
dagegen nicht; ein gleichnamiger Typ außerhalb
der gescannten Kotlin-Dateien verdeckt nichts. Java ist ausgenommen; ohne Kotlin in `languages` ist der
Block ein Konfigurationsfehler (Exit-Code 2).

**Eigene Kennungen je Befund (`rule_ids`, `id`).** Führt Ihr Projekt seine Architektur-Regeln unter
eigenen Nummern, ordnet a-check sie den Befunden zu
([`AC-FA-CONF-003`](../../spec/lastenheft.md#ac-fa-conf-003)):

```yaml
rule_ids:                                    # der erste passende Eintrag gilt
  - {from: app, to: adapter, id: R-01}       # from/to: Schichtname, sonst Rolle
  - {rule: port-impurity, id: R-11}          # rule: Regelname aus Abschnitt 3.4
tech:
  - {pattern: "java.sql", adapter: adapters/persistence, id: R-05}
```

Ein Eintrag braucht `id` und mindestens eines von `from`, `to` und `rule`; alle genannten Angaben
müssen passen. Die Reihenfolge entscheidet, darum stehen genaue Einträge vor allgemeinen. Ein `id` an
einem `tech`-, `constructs`- oder `shapes`-Eintrag gilt für dessen Befunde (`tech-leak`,
`construct-leak`, `shape-*`) und geht `rule_ids` vor. Importiert der Kern, die Anwendung oder ein Port
das `tech`-Muster, heißt der Befund `core-`, `app-` oder `port-impurity` und bekommt seine Kennung nur
aus `rule_ids`.

Sobald die Konfiguration **mindestens eine** Kennung enthält, endet **jede** Befundzeile auf Kennung,
Quellschicht und Zielschicht; `-` heißt „keine“:

```text
app/src/…/PlaceOrder.kt:5: app-impurity: Application importiert dev.example.persistence.Repo [id=R-01 quelle=app ziel=persistence]
web/src/…/OrderPage.kt:3: tech-leak: Tech java.sql außerhalb adapters/persistence [id=R-05 quelle=web ziel=-]
```

Wertet ein Skript die Befundzeilen aus, passen Sie es vor der ersten Kennung an. Ohne Kennung bleibt
die Ausgabe, wie sie war. Zusammenfassung, Hinweise und Exit-Code ändern sich in keinem Fall.

- **Ein Schichtname geht einer Rolle gleichen Namens vor.** Heißt eine Schicht `app` und trägt eine
  zweite Schicht `rules` die Rolle `app`, trifft `from: app` nur die Schicht `app`. Für beide schreiben
  Sie zwei Einträge.
- **`ziel` ist leer**, wenn der Befund keine Zielschicht hat — bei einem fremden Import, einem
  Text-Muster oder einer `shapes`-Anweisung. **`quelle` ist leer**, wenn die Datei in keiner Schicht
  liegt oder der Befund auf die `.a-check.yml` zeigt.
- **Exit-Code 2** gibt es bei einem unbekannten Regel-, Schicht- oder Rollennamen, bei einer Kennung,
  die kein String der richtigen Form ist — zuerst ein Buchstabe (A–Z, a–z) oder eine Ziffer, danach auch
  `. _ : / -`; `id: 7` braucht Anführungszeichen, ein YAML-Alias (`*name`) zählt nicht als Wert —, und
  bei `from` oder `to` an einer Regel, die diese Schicht nie nennt (`construct-leak` mit `to`). Eine
  Regel, die nicht eingeschaltet ist, und ein Eintrag, den ein früherer verdeckt, sind kein Fehler.

Wer ein Image pinnt, hebt den Pin vor dem ersten `rule_ids` oder `id`: Ältere Versionen brechen an den
unbekannten Schlüsseln mit Exit-Code 2 ab.

**Befristete Ausnahmen (`exceptions`).** Nimmt Ihr Team einen Verstoß bewusst und auf Zeit hin, tragen Sie ihn als Ausnahme ein
([`AC-FA-CONF-004`](../../spec/lastenheft.md#ac-fa-conf-004)). Der Befund bleibt sichtbar, macht das Gate aber bis zum Ablauf nicht rot:

```yaml
exceptions:
  - id: EX-1                                  # eindeutig, Form wie bei rule_ids
    rule: app-impurity                        # Regelname aus Abschnitt 3.4
    scope: "app/src/main/kotlin/dev/example/app/Leak.kt"
    symbol: dev.example.persistence.Repo      # optional, siehe unten
    owner: team-orders
    reason: "Umbau auf den Port läuft"
    approved_by: architektur
    expires: 2027-01-31                       # letzter Tag, an dem sie gilt
    ref: "#4711"                              # optional: der Vorgang, der sie auflöst
```

```text
app/src/…/Leak.kt:3: app-impurity: Application importiert dev.example.persistence.Repo [gedeckt durch EX-1 bis 2027-01-31]
gesamt: 0 Befund(e)
ausnahmen: 1 deklariert, 1 Befund(e) gedeckt, Stichtag 2026-12-31
```

**Schneiden Sie die Ausnahme eng:** eine Datei als `scope`, dazu `symbol` oder `pattern`. Beide vergleichen genau, nicht als Teil; den
Wert nennt `--format json` im Feld gleichen Namens. Ein weiter `scope` wie `app/**` deckt auch **jeden künftigen** Verstoß derselben
Regel darunter; dass die Zahl der gedeckten Befunde steigt, ist dann der einzige Hinweis.

| Angabe | Zulässig bei |
|---|---|
| `symbol` | allen Regeln mit Import oder Schnittstelle: `core-`, `app-`, `port-impurity`, `lateral-*`, `port-direction-mismatch`, `port-locality`, `wrong-direction`, `tech-leak`, `import-unlisted`, `implements` |
| `pattern` | `tech-leak`, `port-impurity`, `construct-leak`, `forbidden-construct` |
| keine von beiden | `cycle`, `shape-unlisted`, `shape-differs`, `layer-unassigned` |

**Wo eine Ausnahme mehr deckt als einen Verstoß.** Gedeckt wird immer der ganze Befund. Kommt dort ein Verstoß hinzu, bleibt das Gate grün,
und auch die Zahl der gedeckten Befunde steigt nicht:

- `cycle` meldet je Gruppe zyklischer Schichten einen Befund; eine weitere Schicht im Zyklus ist mitgedeckt.
- `shape-differs` meldet die erste Abweichung einer Datei; jede weitere ist mitgedeckt.
- `forbidden_constructs` meldet je Muster und Datei den ersten Treffer; weitere Treffer sind mitgedeckt.
- Mehrere Treffer desselben `constructs`-Musters auf **einer** Zeile sind ein Befund; ein weiterer Treffer dort ist mitgedeckt.
- `tech-leak` in einer Build-Datei: Mehrere fremde Koordinaten auf **einer** Zeile, die dasselbe `tech`-Muster treffen, sind ohne `symbol`
  ein gedeckter Befund. Mit `symbol` deckt die Ausnahme nur die genannte Koordinate, die übrigen bleiben offen.
- Verletzt ein Import zwei Regeln über Schichten, Rollen und `tech`, meldet a-check nur die vorrangige (etwa `lateral-adapter` vor
  `tech-leak`); die andere ist mitgedeckt. Zusätzlich gemeldet werden `import-unlisted` und `cycle`; sie bleiben offen.

**Abgelaufen, ungenutzt, unvollständig:**

- Nach dem Ablauf zählen die Befunde wieder, und die Ausnahme ist selbst ein Befund (`exception-expired`). Ein Gate kann so über Nacht
  rot werden, ohne dass jemand etwas geändert hat; das ist beabsichtigt.
- Trifft eine Ausnahme keinen Befund mehr, ist sie ein Befund (`exception-unused`): Löschen Sie den Eintrag, sonst deckte er den nächsten
  Verstoß an dieser Stelle.
- Fehlt ein Pflichtfeld (alle außer `symbol`, `pattern` und `ref`) oder ist ein Wert ungültig, endet a-check mit Exit-Code 2.
- `shape-unused`, `root-unmatched` und die beiden Regeln dieses Absatzes lassen sich nicht ausnehmen: Sie zeigen auf die Konfiguration
  selbst.

**Der Stichtag** ist das heutige Datum in UTC. Mit `--today JJJJ-MM-TT` **vor** dem Pfad legen Sie ihn fest, etwa um einen früheren Lauf zu
wiederholen oder um zu sehen, was nächsten Monat abläuft. Ohne `exceptions` wird der Wert nur geprüft und wirkt nicht. Mit Exit-Code 2 enden ein
Wert, der kein Kalendertag ist, sowie `--today` hinter dem Pfad und neben `--version` oder `--print-*`.

Ob der Vorgang hinter `ref` noch offen ist und ob `approved_by` genehmigen durfte, prüft a-check nicht; beides steht im JSON-Bericht für
eine eigene Prüfung. Im Unterschied zu `allow`, `markers.ignore_symbols` und `exclude`, die eine Regel dauerhaft ändern, bleibt eine Ausnahme
befristet und sichtbar. **Voraussetzung:** a-check ab `v0.29.0`.
Ältere Versionen kennen `exceptions` und `--today` nicht (Exit-Code 2): Heben Sie erst den Pin.

**Abdeckung als Befund (`coverage: fail`, `strict`).** Der Abdeckungs-Hinweis (Abschnitt 2) nennt
Dateien in keiner Schicht, ändert aber den Exit-Code nicht. Soll das Gate zusagen, dass jeder Code
in einer Schicht liegt, machen zwei Schalter Lücken zu Befunden:

```yaml
coverage: fail                       # jede Datei des Abdeckungs-Hinweises wird ein Befund
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.example
    strict: true                     # ein roots-Eintrag ohne Datei darunter wird ein Befund
    roots:
      - domain/src/main/kotlin/dev/example
      - ports/src/main/kotlin/dev/example
      - domian/src/main/kotlin/dev/example   # Tippfehler
```

Mit `coverage: fail` ist jede Datei, die der Hinweis nennen würde, ein Befund `layer-unassigned` an
Zeile 1 — auch eine Datei ohne Importe —, und der Hinweis entfällt. Es gelten dieselben Ausnahmen:
`composition_root` und `exclude` zählen nicht. Mit `build_edges` zählen die gelesenen Build-Dateien
mit; so wird auch ein Gradle-Modul, dessen `build.gradle.kts` in keiner Schicht liegt, ein Befund.
Die Wurzel-`build.gradle.kts` verdrahtet nur und gehört dann nach `composition_root`. Grenze: ein
Verzeichnis ohne Datei der `languages`-Globs und ohne Build-Datei, die `build_edges` liest, sieht
a-check nicht, weder als Hinweis noch als Befund.

```text
tools/gen/src/main/kotlin/dev/example/tools/Gen.kt:1: layer-unassigned: Datei liegt in keiner Schicht
```

`strict: true` (nur bei `mode: fixed-root` mit `roots`; `true` oder `false`, unzitiert) macht jeden
`roots`-Eintrag, unter dem keine gescannte Datei dieser Sprache liegt, zu einem Befund
`root-unmatched` an seiner Zeile in `.a-check.yml`. Verglichen wird wie in der Auflösung:
`./domain/src/` und `domain/src` sind dieselbe Wurzel. Das gilt auch für eine einzige Wurzel, und
auch für eine Wurzel, die Sie für ein Modul ohne Quelltext vorab eintragen — wer `strict` nutzt,
trägt eine Wurzel mit dem ersten Quelltext ein. Für das Beispiel oben, als ganze Datei gelesen:

```text
.a-check.yml:10: root-unmatched: resolution.kotlin: unter dem roots-Eintrag domian/src/main/kotlin/dev/example liegt keine gescannte Datei
```

Ohne die beiden Schlüssel ändert sich nichts; ein älteres a-check lehnt sie ab — den Pin vor der
Konfiguration heben.

**Kanten aus Build-Dateien (`build_edges`).** In einem Gradle-Mehrmodulprojekt steht eine
verbotene Kante oft zuerst in der Build-Datei — `implementation(project(":adapters:persistence"))`
im Domänenmodul —, lange bevor ein Import folgt, oder nie. `build_edges` macht solche Zeilen zu
Kanten, die dieselben Regeln durchlaufen wie ein Import:

```yaml
build_edges:
  dialect: gradle-kotlin               # heute der einzige Dialekt (build.gradle.kts)
  files: ["**/build.gradle.kts"]
  ignore_configurations: [kover]       # optional: Konfigurationen, deren Kanten nicht zählen
  # modules: {":app": "application"}   # optional, siehe unten
composition_root: ["build.gradle.kts"] # die Wurzel verdrahtet nur — sie gehört hierher
```

a-check liest jeden `dependencies { … }`-Block, auch verschachtelt (`kotlin { sourceSets {
commonMain.dependencies { … } } }`), aber nicht in `buildscript`, `subprojects` oder
`allprojects`. Kommentare und Zeichenketten sind nie eine Kante. Eine **Projektkante**
(`project(":a:b")`, auch in `testFixtures`/`platform`/`enforcedPlatform` gehüllt) wird beurteilt
wie ein Import der Build-Datei auf das Modulverzeichnis: Quellschicht ist die Schicht der
Build-Datei, Zielschicht die des Moduls, und es gelten `edges`, die Rollen-Regeln und
`composition_root` wie gewohnt. Eine **Koordinate** (`"org.postgresql:postgresql:42.7.4"`,
`group = …, name = …`, `kotlin("test")`) zeigt auf keine Schicht und meldet nur über `tech` —
ein Muster `{pattern: "org.postgresql:", adapter: persistence}` hält den Treiber im Adapter, als
Import wie als Build-Abhängigkeit:

```text
domain/build.gradle.kts:4: core-impurity: Kern importiert project(":adapters:persistence")
```

**Wo das Modul liegt.** Ein Eintrag unter `modules` gilt zuerst. Ohne ihn sucht a-check für
`:a:b` das Verzeichnis `a/b`; liegt es dort nicht (ein abweichendes `projectDir` in
`settings.gradle.kts`), nimmt es das **eine** Verzeichnis unter den Build-Dateien aus `files`, das `b`
heißt. Gibt es keines oder mehrere, bleibt die Kante unbeurteilt und steht im Build-Hinweis — dann
hilft ein `modules`-Eintrag. Die Schichten müssen die Build-Datei im Modulverzeichnis erfassen
(`domain/**`, nicht nur `domain/src/**`); sonst bleibt die Kante still, und nur der
Abdeckungs-Hinweis zeigt die Build-Datei. Von `exclude`
ausgenommene Build-Dateien werden nicht gelesen, ihre Module bleiben aber als Ziel auffindbar.

**Beim ersten Lauf** meldet eine Build-Datei, die in **keiner** Schicht liegt, wie eine
schichtlose Quelldatei: sie erscheint im Abdeckungs-Hinweis, und ihre Kanten werden als
`wrong-direction` aus `(ohne Schicht)` gemeldet. Die Wurzel-`build.gradle.kts` gehört deshalb in
`composition_root`. Testabhängigkeiten zählen mit; wer Testcode wie im Quellen-Scan ausnimmt,
schreibt `ignore_configurations: ["test*", "*Test*", kover]`. Verglichen wird die Konfiguration,
die Gradle wirklich füllt: in Kotlin-Multiplatform trägt sie den Quellsatz —
`commonTest.dependencies { implementation(…) }` füllt `commonTestImplementation`, das `*Test*`
trifft, ein bloßes `implementation` aber nicht. Die Einträge folgen der Syntax von
Dateinamen-Globs (`*`, `?`, `[…]`).

**Was a-check nicht sieht**, steht im Build-Hinweis — Versionskatalog (`libs.…`),
Projekt-Accessoren (`projects.…`), Vorlagen (`$…`) im Projektpfad, jede andere Form im Block und
Projektkanten ohne Modulverzeichnis:

```text
Hinweis: 1 Build-Abhängigkeit(en) bleiben unbeurteilt:
  domain/build.gradle.kts:7: Versionskatalog (libs.…)
  Abhilfe: modules ergänzen, Form ändern oder die Grenze bewusst hinnehmen — was ein Plugin oder ein Konventions-Plugin als Abhängigkeit einträgt, sieht a-check nicht.
```

Die letzte Zeile ist die eigentliche Grenze: a-check wertet Gradle nicht aus. Was ein Plugin, ein
Konventions-Plugin (`buildSrc`, `build-logic`) oder ein `subprojects { … }`-Block der Wurzel als
Abhängigkeit einträgt, steht in keiner gelesenen Zeile. `build_edges` ergänzt `shapes`, ersetzt es
nicht: Wer im Fachkern **gar keine** fremde Anweisung will, hält die Datei zusätzlich mit `shapes`
gegen eine Positivliste. Ein `files`-Glob ohne Treffer und eine nicht zerlegbare Build-Datei sind
Exit 2. **Pin zuerst heben:** ein a-check vor dem Release mit `build_edges` lehnt den Block als
unbekannten Schlüssel ab.

**Dateien vom Scan ausnehmen (`exclude`).** Die `layers`-/`languages`-Globs kennen
bewusst keine Negation — `exclude` ist das explizite Gegenstück: eine Top-Level-Liste
von Datei-Globs (relativ zur Scan-Wurzel), deren Treffer **vor** der Extraktion
vollständig vom Scan ausgenommen werden (sie liefern weder Import- noch
`forbidden_constructs`-Befunde):

```yaml
exclude:
  - "**/*_test.go"        # Go-Tests (z. B. wenn das abgelöste Gate nur Nicht-Test-Imports prüfte)
  - "**/*.test.ts"        # TS-Tests
  - "**/node_modules/**"  # Fremdcode je Workspace (pnpm/npm)
  - "**/dist/**"          # generierter Output
  - "**/*.d.ts"           # Typ-Generat (Achtung: "**/*.ts" matcht auch .d.ts)
```

`exclude` beschneidet den **Verzeichnis-Walk**, nicht nur die Datei-Liste: ein
Verzeichnis, dessen **ganzer Teilbaum** von einem rekursiven Muster gedeckt ist
(`**/node_modules/**`, `.security/**`, `dist/**`), wird gar nicht erst betreten. Damit
darf ein ausgeschlossener Teilbaum auch **unlesbar oder sehr groß** sein, ohne den Scan
abzubrechen — der Prune greift vor dem Lesen des Ordnerinhalts. Nur solche `…/**`-Muster
prunen; ein Teil-Muster wie `src/*` schließt nur die direkten Dateien aus und lässt
`src/app/…` bewusst im Scan (kein stiller Verlust ganzer Teilbäume). Ein **nicht**
ausgeschlossener unlesbarer Ordner bricht dagegen weiterhin mit Exit-Code 2 ab (kein
stilles Überspringen, das eine Coverage-Lücke verstecken würde).

Das gilt für den Quelltext-Scan. Die `files`-Globs von `shapes` und `build_edges` suchen
**ohne** Rücksicht auf `exclude`, aber nur in Verzeichnissen, in denen der Glob treffen kann:
`settings.gradle.kts` sieht nur in der Wurzel nach, `app/*/build.gradle.kts` nur in `app` und
den Verzeichnissen direkt darunter. Könnte der Glob in einem unlesbaren Ordner treffen, bricht
a-check mit Exit-Code 2 ab, auch wenn `exclude` ihn nennt: `**/build.gradle.kts` trifft in jedem
Ordner, `*/*/build.gradle.kts` in jedem der zweiten Ebene. Abhilfe steht
in [Abschnitt 6](#fehler-a-check-bricht-mit-permission-denied-ab).

Ein leerer Glob bricht mit Exit-Code 2 ab; ohne `exclude`-Block wird jede
`languages`-Glob-Datei gescannt (bisheriges Verhalten). Wer zu breit ausschließt,
schwächt sein eigenes Gate — die Config ist die deklarierte Wahrheit.

**Gepunktete Importe auflösen (`resolution`): Python, C#, JVM.** Python-Importe
(`import myapp.adapters.db`, `from myapp.adapters import db` → Modulpfad
`myapp.adapters`) und C#-`using`-Direktiven (`using MyApp.Adapters.Db;`) sind
gepunktete Pfade; damit sie auf Ihre verzeichnisbasierten `layers`-Globs auflösen,
deklarieren Sie den optionalen `resolution`-Block. Rezept: `package_base` = Ihr
Top-Package/-Namespace, `roots` = sein Verzeichnispfad:

```yaml
# src-Layout: src/myapp/{domain,ports,adapters}/…, Importe `myapp.…`
resolution:
  python: {mode: fixed-root, roots: ["src/myapp"], package_base: "myapp"}
  # C# (.NET-Konvention Namespace == Verzeichnis):
  # csharp: {mode: fixed-root, roots: ["src/MyApp"], package_base: "MyApp"}
# flaches Layout (myapp/ direkt an der Repo-Wurzel):
#   python: {mode: fixed-root, roots: ["myapp"], package_base: "myapp"}
```

Dasselbe Schema trägt JVM-Pakete (`package_base: com.example`) und fremdgewurzelte
C++-Includes (`roots: ["src"]`, ohne `package_base`). Hinweis: die
`lateral-adapter`-Prüfung (Sub-Einheit, `adapter_sink`) arbeitet auf dem
**aufgelösten Pfad-Kandidaten** — unter einem `resolution`-Modus schreiben Sie
`adapter_sink` daher als Pfad-Fragment mit Slashes (z. B.
`adapters/driver-common`), nicht als gepunkteten Namen. Voraussetzung ist, dass der
Paket-/Namespace-Baum den Verzeichnis-Baum spiegelt — für C# ist das die verbreitete
.NET-Konvention, aber **nicht** erzwungen: frei deklarierte Namespaces
(Namespace ≠ Ordner) bleiben unaufgelöst (keine schicht-basierte Regel; die
`tech`-Muster greifen unabhängig davon). Der Auflösungs-Modus `namespace`
(Namespace→Datei-Index) ist dafür reserviert und noch nicht implementiert (Exit 2). **Relative** Python-Importe
(`from . import x`, `from ..pkg import y`) werden weiterhin **nicht** extrahiert —
eine dokumentierte Heuristik-Grenze der Python-Extraktion; Architektur-Kanten
prüfen Sie dort über absolute Importe.

**Multi-Modul (KMP/Gradle): mehrere `roots`.** Teilen sich mehrere Module **ein**
`package_base`, aber jedes Modul trägt **disjunkte** Paket-Sub-Namespaces (Kotlin-
Multiplatform/Gradle: `hexagon/domain/…/dev/app/domain/**`,
`hexagon/application/…/dev/app/application/**`), geben Sie **mehrere `roots`** an — je
Modul einen, bis zum geteilten `package_base`:

```yaml
layers:                                     # flache Modul-Globs genügen
  domain:      {globs: ["hexagon/domain/**"], role: domain}
  application: {globs: ["hexagon/application/**"], role: app}
edges:
  - {from: application, to: domain}
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.app
    roots:
      - hexagon/domain/src/commonMain/kotlin/dev/app
      - hexagon/application/src/commonMain/kotlin/dev/app
```

`a-check` löst den Import dann **datei-mengen-bewusst** auf: der interne FQN wird gegen
die real gescannten Dateien geprüft und trifft — bei disjunkten Sub-Namespaces — genau
**ein** Modul; die Schicht kommt vom realen Ziel, nicht vom Wurzel-Präfix. **Paket-tiefe
Globs sind nicht nötig** (die frühere „paket-spezifische Globs"-Empfehlung entfällt). Löst
dasselbe voll qualifizierte Symbol real unter **≥ 2** Roots in **verschiedene** Schichten
auf (echte Mehrdeutigkeit — dieselbe Klasse in zwei Modulen zweier Schichten), bricht
`a-check` **nach dem Scan** mit Exit-Code 2 ab (ein FQN muss in höchstens eine Schicht
auflösen); dieselbe Klasse in **derselben** Schicht (`expect`/`actual`) löst sauber. Grenze:
liegt das Paket-Verzeichnis unter **keiner** Root real (fehlkonfigurierte/nicht gescannte
Source-Set), bleibt der Import extern — die ehrliche Heuristik-Grenze.

**Split-Package über Modulgrenzen (deklarations-bewusst).** Liegt **dasselbe** Paket real über
zwei Module verschiedener Schichten (z. B. ein Port-Modul und sein getriebenes Adapter-Modul
teilen `dev.app.driver.connection` — JVM-Alltag) und importieren Sie ein **Top-Level-Symbol**,
dessen Datei **≠** Symbolname ist (Kotlin-Extension-Funktion, zweite Klasse je Datei), löst
`a-check` es über die **reale Deklaration** auf: es prüft, welches Modul das Symbol als
Top-Level-Deklaration trägt (ein Name in Backticks zählt wie ohne), und nimmt dessen Schicht — die echte Deklaration sticht einen bloßen
Dateinamen-Treffer. Genau **ein** deklarierendes Modul ⇒ eindeutig; **≥ 2** deklarierende Module
verschiedener Schichten ⇒ Exit-Code 2 (echte Mehrdeutigkeit). Findet sich **keine** Deklaration
und liegt das Paket-Verzeichnis unter ≥ 2 Modulen verschiedener Schichten, bleibt der Import
**extern** (fail-open, kein Geister-Befund) — die ehrliche Heuristik-Grenze; ein **eindeutiges**
Paket-Verzeichnis (genau ein Modul) löst unverändert. Diese Deklarations-Auflösung ist derzeit
**Kotlin**-spezifisch (übrige Sprachen: `Paket == Verzeichnis`) und braucht **keine** zusätzliche
Konfiguration — dieselbe Multi-`roots`-Config genügt.

**Zielschicht aus der gefundenen Datei (`target_by_file`).** Eine Schicht, die als Paket innerhalb eines
Moduls in wechselnder Tiefe liegt (`app/**/internal/**`), löst als Import-**Ziel** nicht auf — ein Import
hinein gilt als extern (Abschnitt 3.4, Config-Disziplin). Mit `target_by_file: true` an der Sprache nimmt
a-check für ein Ziel, das **als Datei im Scan liegt**, die Schicht dieser Datei:

```yaml
layers:
  app-internal: {globs: ["app/**/internal/**"], role: domain}   # VOR app deklarieren
  app:          {globs: ["app/**"], role: app}
resolution:
  kotlin:
    mode: fixed-root
    package_base: dev.example
    roots: ["app/src/main/kotlin/dev/example", "adapters/persistence/src/main/kotlin/dev/example"]
    target_by_file: true
```

Die Schicht der Datei ist dieselbe Zuordnung wie für eine Quelldatei: voller Glob, der spezifischste
literale Kopf gewinnt, bei Gleichstand die **zuerst deklarierte** Schicht — darum steht `app-internal` vor
`app`. Vier Dinge ändern sich mit dem Schalter, auch wo kein `**` in der Mitte steht: eine reale Datei in
**keiner** Schicht ist extern (statt eines Präfix-Treffers irgendwo im Pfad — die Modul-Präfix-Toleranz
entfällt für ein solches Ziel, wie für Quellen); bei mehreren passenden Schichten gewinnt der längere
literale Kopf des Globs und erst bei Gleichstand die Deklarationsreihenfolge; Importe in eine Schicht, die nur
ein solcher Glob beschreibt, werden **beurteilt** — es können Befunde auftauchen, die vorher fehlten; und
liegt dasselbe Symbol real in **zwei** Schichten (`expect`/`actual` über zwei Module verschiedener
Schichten), endet der Scan mit Exit-Code 2, auch wo er ohne Schalter grün war. Liegen die Dateien eines
Kandidaten (`Foo.kt` neben `Foo.java`, Überladungen) in verschiedenen Schichten, bleibt es bei der Auflösung
wie ohne Schalter. Ohne eine tragende Datei (Paket-Import `a.b.*`, ein Phantom, eine von `exclude`
ausgenommene Datei) bleibt die Auflösung ebenfalls wie ohne Schalter. Die lateralen Regeln und `port-locality` lesen zusätzlich den Kandidatenpfad über wörtliche Präfixe und bleiben für eine Schicht, die nur ein Mittel-`**`-Glob beschreibt, blind. Der Wert ist `true` oder `false`, unzitiert; bei einem anderen `mode` als `fixed-root`
ist `true` ein Konfigurationsfehler (Exit-Code 2). Ein älteres a-check lehnt den Schlüssel ab — den Pin
vor der Konfiguration heben.

**Datei-relative Importe auflösen (`mode: relative`): TypeScript.**
TypeScript-Module referenzieren einander relativ zur importierenden Datei
(`./db`, `../core/model`). Deklarieren Sie dafür `mode: relative` — ohne
`roots`/`package_base` (beides bricht dort mit Exit-Code 2):

```yaml
# TypeScript-Hexagon: src/{core,ports,adapters}/…, relative Importe
languages:
  typescript: ["**/*.ts", "**/*.tsx", "**/*.mts", "**/*.cts"]
layers:                         # layers-Globs verzeichnisbasiert halten!
  core:     ["src/core/**"]
  ports:    ["src/ports/**"]
  adapters: ["src/adapters/**"]
edges:
  - {from: adapters, to: ports}
  - {from: ports,    to: core}
resolution:
  typescript: {mode: relative}
```

Aufgelöst werden nur Specifier, die `.`/`..` sind oder mit `./`/`../` beginnen —
lexikalisch gegen das Verzeichnis der importierenden Datei, endungs-agnostisch
(`./db`, `./db.js` und `./db/index` treffen dieselbe Schicht). **Wichtig:**
Halten Sie die `layers`-Globs **verzeichnisbasiert** (`src/core/**`, **nicht**
`src/core/**/*.ts`) — ein Glob mit Datei-Endung macht die Symbol-Auflösung
still blind und kippt die Endungs-Agnostik. Bare-Imports (`react`, `fs`,
`@scope/pkg`) und Specifier, die über die Scan-Wurzel hinausführen, bleiben
bewusst unaufgelöst (kein Befund; `tech`-Muster greifen am Roh-Symbol —
Bare-Imports sind für `tech`-Zuordnungen ideal sichtbar). tsconfig-Aliasse
(`paths`/`baseUrl`) werden nicht aufgelöst. Hinweis: `.cts`-Dateien
importieren typischerweise per `require()`-**Ausdruck** und fallen damit unter
die dokumentierte Ausdrucks-Grenze (dynamisches `import()`/`require()` wird
nicht extrahiert).

Zwei weitere dokumentierte Grenzen der Heuristik: (1) Die **Subpaket-Form**
`from myapp import adapters` liefert nur den Modulpfad `myapp` und löst damit auf
keine Schicht auf — schreiben Sie kanten-relevante Importe als
`from myapp.adapters import db` bzw. `import myapp.adapters.db`. (2) Ein **fremdes
Top-Level-Modul, das zufällig wie ein Schicht-Verzeichnis heißt** (z. B. ein
Third-Party-Paket `adapters`), kann unter dem Rezept fälschlich auf diese Schicht
auflösen. `markers.ignore_symbols` ist ein **Substring**-Filter — `"adapters"`
würde auch jeden legitimen `myapp.adapters`-Import verschlucken (falsch-grün);
eine Ausnahme braucht ein Fragment, das **nur** im Fremdsymbol vorkommt (z. B.
ein Submodul wie `"adapters.vendorx"`). Gibt es keins, bleibt die Kollision eine
dokumentierte Grenze der Paket==Verzeichnis-Voraussetzung.

**Schicht-Rollen (`role`).** Ein `layers`-Eintrag ist **entweder** eine Glob-Liste
(`name: [globs]`) **oder** ein Objekt `{globs: [...], role: <rolle>, direction: <richtung>}`
(`direction` optional, siehe unten). Die Rolle steuert, welche Reinheits-Regel auf die
Schicht greift — **unabhängig vom Namen**:

- `domain` — innerste Schicht; importiert nur sich selbst (keinen Port, keine `app`-/Adapter-Schicht, kein Tech) → sonst `core-impurity`.
- `app` — Application-/Use-Case-Schicht; darf `domain` **und** `port` nutzen, aber keinen Adapter/Tech → sonst `app-impurity`.
- `port` — Abstraktionen; dürfen `domain` referenzieren, aber keinen Adapter/Tech → sonst `port-impurity`.
- `adapter` — Technik-Anbindung; importiert keinen fremden Adapter (außer der `adapter_sink`) → sonst `lateral-adapter`.

Fehlt `role`, wird sie aus konventionellen Namen abgeleitet (`core`→`domain`,
`ports`→`port`, `adapters`→`adapter`, `application`/`app`→`app`); eine explizite `role:`
hat **Vorrang**. Eine Schicht ohne Rolle (weder deklariert noch ableitbar) wird nur
kanten-geprüft. So lässt sich ein feineres Vier-Schichten-Hexagon
(`domain ← app ← port ← adapter`) mit **beliebigen** Schicht-Namen modellieren:

```yaml
layers:
  domain:   ["src/domain/**"]                                  # Rolle per Inferenz (domain)
  usecase:  {globs: ["src/app/**"], role: app}                 # fremder Name -> explizite Rolle
  ports:    ["src/ports/**"]
  geometry: {globs: ["src/adapters/geometry/**"], role: adapter}
edges:
  - {from: usecase, to: domain}   # app darf die Domäne orchestrieren
  - {from: usecase, to: ports}    # ... und über Ports nach außen sprechen
  - {from: ports,   to: domain}   # Ports sprechen die Sprache der Domäne
```

**Richtung (`direction`).** Eine `port`- oder `adapter`-Schicht trägt **optional** eine
Richtung — **orthogonal** zur Rolle, mit **rollen-abhängigem** Wertebereich:
an `role: port` gilt `direction: inbound` oder `outbound`, an `role: adapter`
`driving` oder `driven`. Ein Port *treibt* nichts, er wird benutzt; ein Adapter ist nicht
*eingehend*, er treibt oder wird getrieben. `inbound` = eingehende Schnittstelle (Use-Case,
von außen aufgerufen), `outbound` = ausgehende (vom Kern/App definiert, nach außen
implementiert). **Die falsche Vokabel an einer Rolle ist ein Konfigurationsfehler** (Exit 2);
die Meldung nennt die für diese Rolle gültige Menge. Importiert
ein `driving`-Adapter einen `outbound`-Port (oder umgekehrt, beide Seiten deklariert), ist das
`port-direction-mismatch` (kategorisch — `edges`/`allow` heben nicht auf). Tragen die
Schichten **keine** `direction`, ändert sich nichts — die Dimension ist rein additiv und
braucht getrennte Adapter-Schichten (`driving`/`driven`) **und** Port-Schichten (`inbound`/`outbound`), um zu greifen.
**Eine Port-Schicht, die ihre Richtung trägt, verliert dadurch nicht `port-locality`:** Das
Richtungssegment im Glob (`…/ports/outbound/**`) wird zusätzlich zum Port-Ordner abgezogen, sodass
der Port-Scope derselbe bleibt wie ohne Richtung. Wo das nicht gelingt — etwa wenn die Schicht
**keine** `direction` deklariert, das Glob aber auf einem Richtungssegment endet —, nennt der Lauf
den betroffenen Glob als **Hinweis** (siehe Abschnitt 3.7, dritter Fallstrick).

## 5. Berechtigungen und Sicherheit

a-check kennt keine Benutzerrollen — es ist ein Kommandozeilen-Werkzeug. Statt
Rechten gelten Garantien:

- **Read-only:** a-check schreibt nie in das geprüfte Repository (Mount mit `:ro`).
- **Netzlos:** mit `--network none` öffnet a-check keine Netzverbindungen.
- **Hermetisch:** Das Image ist distroless/static und digest-gepinnt — gleicher
  Lauf, gleiches Ergebnis.

Geben Sie keine Zugangsdaten oder Tokens an a-check — es benötigt keine.

## 6. Fehlerbehebung

### Fehler: Docker findet das Image nicht (`Unable to find image` / `pull access denied`)

**Ursache:** Entweder ist das lokale Dev-Image `a-check:dev` noch nicht gebaut, oder
es wird ein nicht existierender Tag referenziert — das veröffentlichte GHCR-Image wird
per `@sha256:`-Digest konsumiert (nicht über einen `:0.1.0`-artigen Tag).

**Lösung:** Für lokale Entwicklung das Image mit `make build` bauen und `a-check:dev`
verwenden — in `docker run`-Aufrufen als `<a-check-image>`, im Gate über
`make a-check A_CHECK_IMAGE=a-check:dev`. Für das veröffentlichte Image den
digest-gepinnten Verweis aus `a-check.mk` bzw. `a-check --print-mk` nutzen.

### Fehler: a-check bricht mit Exit-Code 2 ab

**Ursache:** Die `.a-check.yml` fehlt, ist ungültig oder enthält einen
unbekannten Schlüssel; oder es wurde eine unbekannte Option übergeben.

**Lösung:**
1. Prüfen Sie, ob `.a-check.yml` in der Scan-Wurzel liegt.
2. Lesen Sie die Fehlermeldung auf der Fehlerausgabe (sie nennt die Zeile).
3. Vergleichen Sie mit dem Gerüst aus `--print-config`.

<a id="fehler-a-check-bricht-mit-permission-denied-ab"></a>

### Fehler: a-check bricht mit `permission denied` ab

**Ursache:** Das Image läuft als eigener, unprivilegierter Benutzer. Ein Ordner im Baum, den
nur Sie lesen dürfen (etwa ein Build-Cache mit Modus 700), ist für ihn gesperrt.

**Lösung:**
1. Nennt die Meldung einen Ordner ohne `shapes[…]` oder `build_edges` davor, scheitert der
   Quelltext-Scan: Nehmen Sie den Ordner per `exclude` aus, zum Beispiel `".cache-gradle/**"`.
2. Steht `shapes[…]` oder `build_edges` vor dem Ordner, hilft `exclude` nicht: Schreiben Sie den
   `files`-Glob so, dass er dort nicht treffen kann, etwa mit festem Verzeichnis am Anfang
   (`app/**/build.gradle.kts`).
3. Nennt sie eine Datei, die a-check prüfen soll, oder geht beides nicht, starten Sie den Container mit Ihrem Benutzer:
   `docker run --rm --network none -u "$(id -u):$(id -g)" -v "$PWD:/src:ro" <a-check-image> /src`.

### Fehler: a-check findet nichts, obwohl Verstöße erwartet werden

**Ursache:** Die `layers`- oder `languages`-Globs passen nicht auf Ihre Pfade —
oder ein zu breiter `exclude`-Glob nimmt die betroffenen Dateien vom Scan aus.

**Lösung:**
1. Prüfen Sie, ob die Globs (z. B. `internal/core/**`) Ihre echten Verzeichnisse treffen.
2. Prüfen Sie, ob die Datei-Endung unter `languages` erfasst ist.
3. Prüfen Sie Ihre `exclude`-Globs: ein zu breites Muster (z. B. `src/**` statt
   `**/*_test.go`) schließt still auch produktiven Code aus — wer zu breit
   ausschließt, schwächt sein eigenes Gate (Abschnitt 4).
4. Prüfen Sie die **Schreibweise der Import-Zeile**. a-check extrahiert
   text-heuristisch und zeilenverankert; einige gültige Formen greift es
   deshalb nicht:

   | Form | Beispiel | Verhalten |
   |---|---|---|
   | **Mehrere Direktiven auf einer Zeile** | `import a, b` · `using A; using B;` | nur die **erste** wird gegriffen (`a` bzw. `A`). **Kotlin:** jede wird gegriffen, außer a-check kann die Datei nicht zerlegen; ein `import`, das a-check dort nicht liest, steht im Hinweis |
   | **Relative Python-Importe** | `from . import x` · `from ..pkg import y` | nicht extrahiert |
   | TypeScript: `import`/`export` direkt vor `{` oder `*`, `from` auf derselben Zeile | `import{A}from'./b'` · `import/* */{A} from './b'` | nicht gegriffen |
   | Go: kein Leerzeichen und kein Kommentar vor dem Pfad | `import"x"` · `import a"x"` | nicht gegriffen |
   | Go: Kommentar statt Leerzeichen am Punkt-Import | `import ./* */"x"` · `import/* */. "x"` | nicht gegriffen |
   | `/*` in einer Zeichenkette, deren Ende a-check nicht erkennt, etwa in C++, C# und Rust eine Roh-Zeichenkette über mehrere Zeilen oder mit `"` darin, in Java ein Textblock, in Rust jede mehrzeilige, in C# und Rust die Zeichenkette hinter einer Roh-Zeichenkette mit `\` am Ende, in C# eine Zeichenkette innerhalb einer Vorlage, in TypeScript eine Vorlage innerhalb einer Vorlage | Rust `r#"⏎/api/*⏎"#` · C# `$"{f("/api/*")}"` | gilt als Kommentaranfang: Was bis zum nächsten `*/` folgt, wird nicht gelesen. In Rust reicht er weiter, wenn später ein überzähliges `*/` steht, auch in `// siehe **/x`. **Kotlin** ist nur betroffen, wenn a-check die Datei nicht zerlegen kann, etwa wegen einer offenen Zeichenkette |
   | Import-ähnliche Zeilen in einzeiligen Strings | `s = "import x"` | nicht gegriffen |
   | Import-Zeile in einer mehrzeiligen Zeichenkette (auch Python-Docstring) | `"""⏎import a.B⏎"""` | zählt als Import, in Python, Go und TypeScript auch zwischen `/*` und `*/`. **Kotlin:** zählt nur, wenn a-check die Datei nicht zerlegen kann |

   **Blockkommentar in der Import-Zeile (C-Syntax-Sprachen):** Er zählt zwischen zwei Wörtern und zwischen Wort und `"` als Leerzeichen, neben einem Punkt
   fällt er weg. a-check liest `import/* */java.sql.Connection` wie `import java.sql.Connection` und `java.sql./* */Connection` wie
   `java.sql.Connection`. Enthält der Kommentar einen Zeilenumbruch, liest a-check die Teile davor und danach als getrennte Zeilen, außer in Kotlin.
   In Kotlin und Rust darf er verschachtelt sein: `import/* /* */ */a.B` liefert `a.B`.

   Die Mehrfach-Form betrifft **alle Backends außer C++ und Kotlin** — in C++ ist eine
   Präprozessor-Direktive ohnehin auf ihre Zeile beschränkt, in Kotlin liest a-check jede Direktive einer Zeile. In Python ist
   `import a, b` idiomatisch und damit der praktisch häufigste Fall: schreiben
   Sie die Importe einzeilig, wenn eine Architektur-Kante daran hängt.

   Das ist eine **ausgewiesene Heuristik-Grenze** ([`AC-QA-02`](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)),
   kein Fehler. Die vollständige Liste aller Grenzen führt der Out-of-Scope-Absatz
   von [`AC-FA-EXTRACT-001`](../../spec/lastenheft.md#ac-fa-extract-001--sprach-backends-für-die-import-extraktion)
   im Lastenheft; hier stehen die, die beim Konfigurieren auffallen.

   **Die ersten beiden Formen müssen Sie nicht suchen:** a-check meldet sie beim Scan selbst, mit
   Datei und Zeile (Grenz-Hinweis, Abschnitt 2). Prüfen Sie zuerst dort — steht Ihre Datei in dem
   Hinweis, ist die Schreibweise die Ursache. Die übrigen Formen der Tabelle bleiben still; für sie
   ist diese Liste die Quelle.

### Fehler: ein `tech-leak`/`core-impurity`-Befund ist falsch-positiv

**Ursache:** Ein gleichnamiges, aber framework-fremdes Symbol (Heuristik-Grenze).

**Lösung:** Tragen Sie das Symbol in `markers.ignore_symbols` ein (Abschnitt 3.5).

## 7. FAQ

**Brauche ich Go installiert?** Nein. a-check läuft als Container; Docker genügt.

**Verändert a-check meinen Code?** Nein. a-check ist read-only und meldet nur.

**Warum hat a-check eine Heuristik-Grenze?** Es liest Importe text-basiert (kein
vollständiger Parser je Sprache) — das hält den Lauf hermetisch und schnell. Die
Grenze ist dokumentiert; Ausnahmen sind konfigurierbar.

**Kann ich mehrere Sprachen in einem Repo prüfen?** Ja — tragen Sie mehrere
Einträge unter `languages` ein.

**Wie nehme ich Test-Dateien, `node_modules/` oder generierten Code vom Scan
aus?** Über den `exclude`-Block (Datei-Globs, wirken vor der Extraktion) —
siehe „Dateien vom Scan ausnehmen" in Abschnitt 4.

## 8. Glossar

- **Kern (core):** die reine Domänenlogik ohne I/O, Framework oder Ports (innerste Schicht — kennt nur sich selbst).
- **Port:** eine Schnittstelle/Abstraktion, über die der Kern mit der Außenwelt spricht.
- **Adapter:** die konkrete Anbindung an Technik (Datenbank, HTTP, UI …).
- **Composition Root:** der Ort, der konkrete Adapter an den Kern verdrahtet (z. B. `main`); von den Schicht-Regeln ausgenommen (die `tech-leak`-Ausnahme ist je `tech`-Eintrag per `composition_root: forbid` abschaltbar).
- **`exclude`:** Datei-Globs, deren Treffer vor der Extraktion vollständig vom Scan ausgenommen werden (Tests, `node_modules/`, generierter Code).
- **Schicht:** eine über Pfad-Muster (`layers`) definierte Datei-Gruppe (z. B. `core`, `ports`, `adapters`).
- **Rolle (`role`):** die Funktion einer Schicht (`domain`/`app`/`port`/`adapter`), die bestimmt, welche Reinheits-Regel greift — explizit per `role:` oder aus dem Schicht-Namen abgeleitet (Abschnitt 4).
- **Kante (`edges`):** eine erlaubte gerichtete Abhängigkeit zwischen zwei Schichten (`from` → `to`).
- **`adapter_sink`:** eine gemeinsame Senke, die alle Adapter importieren dürfen (Ausnahme von `lateral-adapter`).
- **Sub-Einheit:** ein Unterverzeichnis innerhalb einer Adapter-Schicht — `lateral-adapter` trennt Sub-Einheiten, nie Dateinamen; Dateien direkt im Schicht-Root bilden eine gemeinsame Root-Einheit (eigene `.cpp`/`.h`-Paare melden nicht). Endungslose Importe (z. B. TypeScript `./b` oder Go-Paket-Pfade) gelten als eigene Einheit.
- **`forbidden_constructs`:** je Schicht konfigurierte verbotene Text-Muster, an jeder Rolle — an einer Port-Schicht als `port-impurity`, an jeder anderen als `forbidden-construct` gemeldet. Ein Eintrag, der nie melden könnte (unbekannte Schicht, leeres Muster, leere Liste), bricht mit Exit-Code 2 ab (Abschnitt 4).
- **Befund:** eine gemeldete Regelverletzung (Datei, Zeile, Regel, Meldung).
- **`core-impurity` / `app-impurity` / `lateral-adapter` / `lateral-slice` / `tech-leak` / `port-impurity` / `port-direction-mismatch` / `port-locality` / `construct-leak` / `shape-unlisted` / `shape-differs` / `shape-unused` / `forbidden-construct` / `import-unlisted` / `wrong-direction` / `cycle` / `implements` / `layer-unassigned` / `root-unmatched` / `exception-expired` / `exception-unused`:** die geprüften Regeln — welche genau, sagt die Tabelle in Abschnitt 3.4.
- **Zone (`constructs`):** das Pfad-Fragment (oder die Liste), in dem ein Roh-Text-Muster allein vorkommen darf; alles außerhalb ist `construct-leak`. Anders als eine **Schicht** ist eine Zone nicht an `layers` gebunden — sie gilt scan-weit.
- **Sollform (`shapes`):** die ausdrücklich erlaubte Anweisungsfolge einer benannten Datei — als Liste erlaubter Anweisungen (`mode: allow-statements`; was nach Normalisierung nicht darauf steht, ist `shape-unlisted`) oder als Sollform-Datei, der die Datei gleichen muss (`mode: exact`; die erste Abweichung ist `shape-differs`).
- **Use-Case-Slice:** eine über ein eigenes `app`-Glob abgegrenzte Vertical Slice; `lateral-slice` isoliert sie gegeneinander (Verträge laufen über Ports). **Port-Scope:** das Verzeichnis, das den Port-Ordner besitzt (use-case-lokal ⊂ business-area ⊂ app-weit); `port-locality` erzwingt ihn.
- **Heuristik-Grenze:** a-check erkennt Importe per Textmuster, nicht per Parser; seltene Fehltreffer sind konfigurierbar ausnehmbar.
- **Digest-Pin:** ein `@sha256:`-Verweis auf eine exakte Image-Version für reproduzierbare Läufe.

## 9. Support und Kontakt

Quellcode, Issues und Releases: das Projekt-Repository `pt9912/a-check`.
Verbindlich für das Verhalten sind das [Lastenheft](../../spec/lastenheft.md)
und die [Spezifikation](../../spec/spezifikation.md); ein Überblick steht in der
[README](../../README.md).

## 10. Änderungshistorie

| Handbuch-Version | Stand | Änderung |
|---|---|---|
| 1.0 | 2026-06-21 | Erstfassung zur Software-Version 0.1.0. |
| 1.1 | 2026-06-21 | Review-Einarbeitung: Vorab-Image-Pfad fürs make-Gate (`A_CHECK_IMAGE=a-check:dev`), Config-Schlüssel `allow`/`forbidden_constructs`, Exit-0-stderr-Klarstellung, Image-Fehlerfall, Glossar, Autor. |
| 1.2 | 2026-06-21 | Quer-Verweis aus §3.3 auf den neuen Release-Leitfaden [`releasing.md`](releasing.md). |
| 1.3 | 2026-06-21 | §4: die vier gültigen `languages`-Schlüssel (`go`/`cpp`/`rust`/`kotlin`) explizit gelistet; Software-Version 0.1.0 veröffentlicht. |
| 1.4 | 2026-06-22 | §3.4/§4 an Lastenheft 0.2.0 angeglichen: `port-impurity` — Ports dürfen Domänentypen des Kerns referenzieren (verboten bleiben Adapter/Tech); `ports`-Schicht + `ports → core`-Kante im Beispiel. |
| 1.5 | 2026-06-22 | §3.4/Glossar an Lastenheft 0.5.0 angeglichen: neue Regel `app-impurity` (Rolle `app`); `core-impurity` verschärft — die Domäne kennt keine Ports (`domain↛port` kategorisch); sechs Regeln. |
| 1.6 | 2026-06-22 | §3.2/§4/Glossar: die Schicht-`role` dokumentiert (`domain`/`app`/`port`/`adapter`, Objektform `{globs, role}`, Namens-Inferenz, Vorrang, Vier-Schichten-`app`-Modell) — Nachtrag zur Rollen-/`app`-Einführung (Lastenheft 0.3.0–0.5.0). |
| 1.7 | 2026-06-22 | Software-Version **0.2.0** (GHCR-Release `v0.2.0` veröffentlicht, digest-gepinnt `@sha256:4132a7af…`). |
| 1.8 | 2026-06-23 | §3.4/§4/Glossar an Lastenheft 0.6.0 angeglichen: neue Regel `port-direction-mismatch` + Config-Schlüssel `direction` (optionale Schicht-Richtung `driving`/`driven`, orthogonal zur Rolle; ein Adapter spricht nur Ports seiner Richtung, kategorisch); sieben Regeln. |
| 1.9 | 2026-06-23 | Software-Version **0.3.0** (GHCR-Release `v0.3.0` veröffentlicht, digest-gepinnt `@sha256:93be49a6…`). |
| 1.10 | 2026-06-23 | §1/§4 an Lastenheft 0.7.0: fünftes Sprach-Backend **Java** (`languages`-Schlüssel `java`, `import`/`import static`); Sprach-Aufzählung + `languages`-Enum/Beispiel ergänzt. |
| 1.11 | 2026-07-01 | §3.4/§4 an Lastenheft 0.8.0: `tech`-Muster optional als **RE2-Regex** (`match: substring\|regex`, Standard `substring`) — nötig für nur als Muster fassbare Frameworks (Qt `Q[A-Za-z]`); Mehrfach-Treffer nach Deklarationsreihenfolge (erstes Muster gewinnt); Exit 2 bei ungültigem `match`/leerer bzw. ungültiger Regex. |
| 1.12 | 2026-07-01 | Software-Version **0.4.0** (GHCR-Release `v0.4.0` veröffentlicht, digest-gepinnt `@sha256:b0d6e33c…`) — `match: regex` + Java-Backend jetzt im veröffentlichten Image; die v0.3.0-Verfügbarkeitsnotiz zu `match` entfällt. |
| 1.13 | 2026-07-02 | §1/§4 an Lastenheft 0.11.0: sechstes Sprach-Backend **Python** (`languages`-Schlüssel `python`; `import` + `from … import` → Modulpfad, relative Importe dokumentierte Grenze) inkl. `resolution`-Rezept (`fixed-root` + `package_base`, Lastenheft 0.10.0 — der Block war hier noch undokumentiert); §4-Currency: ein unbekannter `languages`-Schlüssel bricht seit Lastenheft 0.9.0 mit Exit 2 (statt „wird ignoriert"). |
| 1.14 | 2026-07-02 | Software-Version **0.5.0** (GHCR-Release `v0.5.0` veröffentlicht, digest-gepinnt `@sha256:81951e61…`) — Python-Backend, `resolution`-Block und die Exit-2-Härtung für unbekannte Sprachen jetzt im veröffentlichten Image. |
| 1.15 | 2026-07-02 | §1/§4 an Lastenheft 0.12.0: siebtes Sprach-Backend **C#** (`languages`-Schlüssel `csharp`; `using`-Direktiven inkl. `global`/`static`/Alias-Ziel, `using`-Statements nie gewertet); `resolution`-Absatz um das C#-Rezept + Namespace==Verzeichnis-Grenze (reservierter `namespace`-Modus) erweitert. Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). |
| 1.16 | 2026-07-02 | Software-Version **0.6.0** (GHCR-Release `v0.6.0` veröffentlicht, digest-gepinnt `@sha256:b349a150…`) — C#-Backend jetzt im veröffentlichten Image; die 1.15-Verfügbarkeitsnotiz entfällt. |
| 1.17 | 2026-07-03 | §1/§4 an Lastenheft 0.13.0: achtes Sprach-Backend **TypeScript** (`languages`-Schlüssel `typescript`; ES-Module-Importe/Re-Exports inkl. `import type` und mehrzeilig umbrochener Imports, Specifier in `'…'`/`"…"`) + neuer Auflösungs-Modus **`mode: relative`** (datei-relativ; Rezept + Warnung „`layers`-Globs verzeichnisbasiert halten"; Bare-Imports/tsconfig-Aliasse bleiben unaufgelöst). Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). |
| 1.18 | 2026-07-03 | Software-Version **0.7.0** (GHCR-Release `v0.7.0` veröffentlicht, digest-gepinnt `@sha256:41eb368e…`) — TypeScript-Backend + `relative`-Modus jetzt im veröffentlichten Image; die 1.17-Verfügbarkeitsnotiz entfällt. |
| 1.19 | 2026-07-03 | §4 an Lastenheft 0.14.0 (CR d-check-Pilot): `tech.adapter` auch als Pfad-**Liste** (Symbol in jedem gelisteten Adapter erlaubt) + `composition_root: allow\|forbid` je `tech`-Eintrag + neuer Abschnitt „Dateien vom Scan ausnehmen (`exclude`)" (Top-Level-Datei-Globs vor der Extraktion; `.d.ts`-Hinweis). Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). |
| 1.20 | 2026-07-03 | Software-Version **0.8.0** (GHCR-Release `v0.8.0` veröffentlicht, digest-gepinnt `@sha256:a1c9c4d6…`) — d-check-Pilot-Deltas (`tech.adapter`-Liste, `composition_root: allow\|forbid`, `exclude`) jetzt im veröffentlichten Image; die 1.19-Verfügbarkeitsnotiz entfällt. |
| 1.21 | 2026-07-03 | 0.14.0-Nachzug außerhalb §4: Fehlerbehebung „findet nichts" um die `exclude`-Falle (zu breite Globs) ergänzt; FAQ-Eintrag „Tests/`node_modules`/Generat ausnehmen"; Glossar um `exclude` + `composition_root: forbid`-Hinweis. |
| 1.22 | 2026-07-03 | An Lastenheft 0.15.0: Glossar-Eintrag **Sub-Einheit** — `lateral-adapter` trennt Unterverzeichnisse, nie Dateinamen; Dateien direkt im Schicht-Root bilden eine gemeinsame Root-Einheit (eigene `.cpp`/`.h`-Paare in flachen Adaptern melden nicht mehr). Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). |
| 1.23 | 2026-07-04 | Software-Version **0.9.0** (GHCR-Release `v0.9.0` veröffentlicht, digest-gepinnt `@sha256:0378211f…`) — adapterSeg-Root-Sub-Einheit mit Blatt-Klassifikation (`lateral-adapter`) jetzt im veröffentlichten Image; die 1.22-Verfügbarkeitsnotiz entfällt. |
| 1.24 | 2026-07-04 | Software-Version **0.10.0** (GHCR-Release `v0.10.0` veröffentlicht, digest-gepinnt `@sha256:0932cb1d…`) — fail-closed-Guard gegen mehrdeutige Mehr-Wurzel-Auflösung (`mode: fixed-root`, ≥ 2 `roots`, die zwei Schichten erzwingen → Exit 2) jetzt im veröffentlichten Image; KMP-Rezept: paket-spezifische Globs tiefer als die Roots. |
| 1.25 | 2026-07-05 | Software-Version-Kopf verweist jetzt auf das [Release-Register](../../version.md#aktuell) statt einer literalen Nummer (slice-018, Opt 1) — die eine driftende Live-Stelle im Handbuch entfällt; die historischen „Software-Version X.Y.Z"-Zeilen bleiben als Release-Ledger. |
| 1.26 | 2026-07-05 | §4 an Lastenheft 0.17.0: `resolution`-Absatz um das **Multi-Modul (KMP/Gradle)**-Rezept erweitert — mehrere `roots` mit geteiltem `package_base` lösen den FQN **datei-mengen-bewusst** gegen die realen Dateien auf (disjunkte Sub-Namespaces → genau ein Modul; **flache** Modul-Globs genügen, keine paket-tiefen mehr nötig); gleicher FQN real in ≥ 2 Roots **verschiedener** Schichten → Exit 2 nach dem Scan, `expect`/`actual` same-layer sauber. Löst den Ladezeit-Guard aus 1.24/Software-Version 0.10.0 ab (slice-027). |
| 1.27 | 2026-07-06 | §4 an Lastenheft 0.18.0: `resolution`-Absatz um das **Split-Package über Modulgrenzen (deklarations-bewusst)**-Rezept erweitert — teilt sich **ein** Paket über zwei Schicht-Module und wird ein Top-Level-Symbol importiert, dessen Datei ≠ Symbolname ist (Kotlin-Extension-Funktion, zweite Klasse), löst `a-check` über die **reale Deklaration** auf (genau ein deklarierendes Modul → eindeutig; ≥ 2 verschiedene Schichten → Exit 2; kein Treffer, Paketverzeichnis in ≥ 2 Schichten → extern/fail-open; eindeutiges Paketverzeichnis → löst unverändert). Kotlin-spezifisch, keine Zusatz-Config (slice-031). |
| 1.28 | 2026-07-09 | Neuer Abschnitt 3.6 „Die deklarierte Architektur visualisieren (`--print-graph`)": `a-check --print-graph [pfad]` rendert die deklarierte Architektur aus `.a-check.yml` als **Mermaid-Flowchart** (read-only, kein Scan, deterministisch) — ein Knoten je Schicht nach effektiver Rolle, Kante je `edges`, gestrichelte Kante je `allow`, `composition_root`/`adapter_sink` als Notizknoten, implizite Regeln als Legende; mit Beispiel-Ausgabe. Ladezeitiger Config-Fehler (inkl. unbekannter Sprache)/unbekanntes Flag/Restargument → Exit 2. Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). (Lastenheft 0.19.0, slice-032) |
| 1.29 | 2026-07-09 | §3.6 um die `make`-Variante ergänzt: das `--print-mk`-Fragment `a-check.mk` liefert neben `a-check` jetzt ein **`a-check-graph`**-Target (`make a-check-graph > architektur.mmd`), das `--print-graph` über dasselbe digest-gepinnte Image fährt (Lastenheft/Spez 0.20.0, slice-033). Noch nicht im veröffentlichten Image (folgt mit dem nächsten Release). |
| 1.31 | 2026-07-24 | Lastenheft 0.21.0: zwei neue Regeln der **Vertical-Slice-Achse** — `lateral-slice` (`app`-Datei importiert eine fremde Use-Case-Slice **derselben `app`-Schicht**; getrennte `app`-Layer sind edge-regiert) und `port-locality` (`app`-Datei importiert einen **im App-Baum geschachtelten** Port außerhalb dessen Scope: use-case-lokal ⊂ business-area ⊂ app-weit; Geschwister-Ports/klassisch inert); beide kategorisch, nur `app`-Importeure, opt-in über die geschachtelte Struktur. Neue **Aufgabe §3.7** „Vertical-Slice-Architektur (HexSlice) absichern" (Arbeitsanleitung mit Beispiel-Config + Behebung), §3.4-Regeltabelle (neun Regeln) + Config-Disziplin-Kasten (saubere Präfix-Globs; `**/…/**`/`*.go` lösen nicht auf), Glossar. Noch nicht im veröffentlichten Image (slice-039, [ADR-0026](../plan/adr/0026-hexslice-vertical-slice-regeln.md)). |
| 1.32 | 2026-07-24 | §3.6: die `--print-graph`-Legende nennt jetzt **alle fünf** kategorischen Regeln (`lateral-slice`/`port-locality` ergänzt). Spez 0.23.0, slice-040. Noch nicht im veröffentlichten Image. |
| 1.33 | 2026-07-25 | Lastenheft 0.22.0: neuer Optionalblock **`constructs`** und Regel **`construct-leak`** — ein Roh-Text-Muster darf nur in seiner **Zone** vorkommen (dieselbe Mechanik wie `tech`: `adapter` als Pfad/Liste, `match: substring\|regex`, `composition_root: allow\|forbid`), jedes Vorkommen außerhalb ist ein Befund. Damit sind Konstrukte gatebar, die **keine Import-Zeile** sind (typisch: das `dlopen`-Aufruf-Monopol im Plugin-Adapter). §4 um den Abschnitt „Roh-Text-Monopol (`constructs`)" + Beispiel-Config erweitert, §3.4-Regeltabelle um `construct-leak`, §3.5 (Allowlist wirkt nicht auf Text-Muster), §3.6-Legende. Scan-weit (auch Dateien ohne Schicht), Kommentar-Treffer zählen nicht (ausgewiesene Abweichung von einer `grep`-Regel). **Ausgeliefert mit [v0.16.0](../../version.md#aktuell)** (slice-042, [ADR-0027](../plan/adr/0027-constructs-roh-text-monopol.md)). |
| 1.34 | 2026-07-25 | §3.4-Kasten „Config-Disziplin" **und** §3.7-Fallstrick „Saubere Präfix-Globs" präzisiert. Ein Glob mit Wildcard **in der Mitte** (`…/application/**/ports/**`) hat kein literales Verzeichnispräfix; sein Import-**Ziel** gilt darum als repo-extern und wird **gar nicht beurteilt** — betroffen sind nicht nur `lateral-slice`/`port-locality`, sondern auch die **Kanten**-Prüfung (`wrong-direction`). Intakt bleibt die Datei→Schicht-Zuordnung: die Port-*Dateien* werden weiter als `port` geprüft (`port-impurity`, `forbidden_constructs`). Bisher meldete a-check hier stattdessen einen `wrong-direction`-**Fehlbefund** gegen die umschließende Schicht, dessen naheliegende Reparatur echte Verstöße verdeckt hätte. Wer die Kanten mitgaten will, gibt den Port-Globs einen sauberen literalen Präfix. Spez 0.25.0, [ADR-0028](../plan/adr/0028-ziel-glob-schattenwurf.md), slice-044. **Ausgeliefert mit [v0.16.0](../../version.md#aktuell).** |
| 1.35 | 2026-07-25 | §2 „Das Ergebnis verstehen" um den **Abdeckungs-Hinweis** ergänzt: liegen gescannte Dateien in keiner `layers`-Schicht, nennt a-check sie nach der Zusammenfassung auf stderr — **kein Befund, kein Exit-Code-Wechsel**, sondern die Aussage, worüber a-check nichts aussagt (Abhilfe: `layers` oder `exclude`). `composition_root`- und `exclude`-Dateien zählen nicht; ab zehn Dateien gekürzt mit genannter Restzahl; vollständig gedeckte Bäume erzeugen keinen Hinweis. Ebenfalls sichtbar: eine schichtlose Quelldatei heißt im `wrong-direction`-Befund jetzt `(ohne Schicht)` statt gar nichts. Spez 0.26.0, [ADR-0029](../plan/adr/0029-abdeckungs-diagnose-advisory.md), slice-043. **Ausgeliefert mit [v0.16.0](../../version.md#aktuell).** |
| 1.36 | 2026-08-30 | `a-check --help` trägt jetzt eine vollständige Usage-Ausgabe (Kurzbeschreibung, Aufruf-Syntax, Konfigurations-Hinweis) und **verweist auf dieses Handbuch**; dieselbe URL steht im Kopfkommentar des per `--print-mk` erzeugten Fragments, das in ein fremdes Repo reist ([AC-FA-CLI-003](../../spec/lastenheft.md#ac-fa-cli-003--usage-ausgabe-und-handbuch-verweis)). Die URL ist **tag-frei** — sie kann nicht veralten, zeigt aber auch nie auf den Stand eines gepinnten Image; wer die passende Fassung braucht, liest den Software-Versions-Stempel im Kopf dieses Dokuments. |
| 1.36 | 2026-08-09 | §6 „a-check findet nichts, obwohl Verstöße erwartet werden" um eine **Tabelle der nicht extrahierten Import-Formen** ergänzt (Mehrfach-Direktiven auf einer Zeile, relative Python-Importe, kompaktes TypeScript ohne Whitespace, import-ähnliche Zeilen in Strings/Docstrings) — sie fallen beim Konfigurieren auf, standen aber nur im Lastenheft. Ausgewiesene Heuristik-Grenze ([`AC-QA-02`](../../spec/lastenheft.md#ac-qa-02--hermetik-und-ehrliche-heuristik-grenze)), kein Fehler (slice-084). |
| 1.37 | 2026-08-09 | §2 um den **Grenz-Hinweis** ergänzt: a-check nennt jetzt mit Datei, Zeile und Grund die Import-Zeilen, deren **Schreibweise** zu keiner prüfbaren Kante führt — nicht extrahierte Formen (relativer Python-Import, zweite Direktive auf derselben Zeile) und `./`/`../`-Pfade unter einem `resolution`-Modus, der sie nicht auflöst. **Kein Befund, kein Exit-Code-Wechsel**; erscheint gerade auch bei null Befunden, weil er dort „sauber" von „nicht angesehen" trennt. §6 verweist für die zwei gemeldeten Formen darauf. Spez 0.28.0, [ADR-0031](../plan/adr/0031-heuristik-grenzen-diagnose.md), slice-081. |
| 1.38 | 2026-08-09 | §2 um den **Auflösungs-Hinweis** ergänzt: löst im **ganzen** Scan kein Import-Symbol auf eine Schicht auf, obwohl Symbole extrahiert wurden, nennt a-check je Schicht Datei- und Symbolzahl — die gefährlichste Konfiguration, weil alles grün aussieht und nichts geprüft wird (typisch: `layers`-Globs mit einem Präfix, das in den echten Importpfaden fehlt). Auslösung **repo-weit, nicht je Schicht**: eine einzelne Schicht ohne auflösende Importe ist normal (abhängigkeitsfreier Kern) — daraus folgt ausdrücklich, dass ein **Teil**ausfall still bleibt. Spez 0.29.0, [ADR-0032](../plan/adr/0032-aufloesungs-diagnose-repoweit.md), slice-085. |
| 1.39 | 2026-08-09 | §4: neuer Absatz **„Verbotene Konstrukte je Schicht (`forbidden_constructs`)"** — der Block gilt nur für Schichten mit der Rolle `port`, und ein Eintrag, der nie melden könnte (unbekannte Schicht, andere Rolle, leeres Muster, leere Musterliste), bricht jetzt mit **Exit-Code 2** statt still zu wirken; bis `v0.16.0` waren alle vier Fälle stumm. Ergänzt um die Abgrenzung zu `constructs` (Blacklist je Schicht ↔ Monopol je Zone — komplementär, nicht austauschbar) und den Glossar-Eintrag. §3.3 zugleich korrigiert: das **erzeugte** `--print-mk`-Fragment trägt einen **Platzhalter** statt eines Digests (neuer Pflicht-Schritt 2 mit beiden Bezugsquellen) und ruft die Runtime über `$(DOCKER)` — inklusive der Reihenfolge-Regel, dass `DOCKER` **vor** dem `include` gesetzt sein muss. Spez 0.30.0, [ADR-0033](../plan/adr/0033-forbidden-constructs-fail-closed.md)/[ADR-0030](../plan/adr/0030-kein-digest-im-generierten-fragment.md), slice-086/083/082/088. |
| 1.37 | 2026-08-30 | §4 und die Regel-Tabelle an Lastenheft 0.25.0 angeglichen: der Wertebereich von `direction` ist **rollen-abhängig** — `inbound`/`outbound` an `role: port`, `driving`/`driven` an `role: adapter` ([ADR-0036](../plan/adr/0036-port-richtung-inbound-outbound.md)). Ein Port *treibt* nichts, er wird benutzt. `port-direction-mismatch` prüft dadurch eine **Paarung** (`driving`↔`inbound`, `driven`↔`outbound`). **Breaking:** die falsche Vokabel an einer Rolle ist Exit 2 mit nennender Meldung; ebenso eine Richtung an einer Schicht ohne Port-/Adapter-Rolle, die bis 0.24.0 stillschweigend lud. |
| 1.40 | 2026-09-19 | §3.7 und §4: **ein Richtungssegment im Port-Glob schaltet `port-locality` nicht mehr ab.** Trennt eine Port-Schicht ihre Richtung (`inbound`/`outbound` — was §4 für `port-direction-mismatch` verlangt), endet ihr Glob naturgemäß auf dem Richtungssegment. Die Scope-Ableitung zog es als „Port-Ordner-Marker" ab, der Scope fiel auf `…/ports`, und die Regel **schwieg**: kein Befund, Exit 0, bei einem echten slice-übergreifenden Import. Die Ableitung zieht das Segment jetzt zusätzlich ab, sofern die Schicht ihre `direction` trägt und der Port im Application-Baum liegt; die Restfälle meldet der Lauf als **advisory Hinweis**. Dritter Fallstrick in §3.7. Spez 0.32.0, [ADR-0040](../plan/adr/0040-portscope-richtungssegment.md), slice-194. |
| 1.41 | 2026-09-19 | §3.7: die Beispielstruktur nennt die Adapter-Rolle in **ihrem** Vokabular — `internal/adapters/{driving,driven}/…` statt `{inbound,outbound}`. `inbound`/`outbound` sind seit [ADR-0036](../plan/adr/0036-port-richtung-inbound-outbound.md) das **Port**-Vokabular; das Dokument führte für dieselbe Rolle zwei. Eine Stelle, mit zwei verschieden gebauten Zählern gemessen; die beiden anderen Dokumente unter `docs/user/` führen das Vokabular nicht. slice-195. |
| 1.42 | 2026-10-06 | Lastenheft 0.28.0: neuer Optionalblock **`shapes`** und Befund **`shape-unlisted`** — in einer benannten Datei (Leitfall `build.gradle.kts` des Fachkern-Moduls) steht nur, was ausdrücklich erlaubt ist; alles andere ist ein Befund, gleich in welcher Schreibweise. Dialekt `kotlin`, Modus `allow-statements`. §4 um den Abschnitt „Sollform je Datei (`shapes`)" mit Beispiel, Normalisierungs-Regeln, der Regex-Grenze (Zeichenketten-Inhalt als Klasse, nie `.*`) und den Exit-2-Fällen; §3.4-Regeltabelle und Glossar. [ADR-0041](../plan/adr/0041-shapes-sollform-je-datei.md), slice-210. |
| 1.43 | 2026-10-06 | §4 „Sollform je Datei“ um **`unused: fail`** (Befund `shape-unused`, verortet an der Zeile des Eintrags in der `.a-check.yml`; ohne Opt-in still, kein Warn-Level) und **`mode: exact`** (Datei gleich einer Sollform-Datei nach Normalisierung; erste Abweichung als `shape-differs`, fehlende Sollform-Datei Exit 2) ergänzt; §3.4-Regeltabelle und Glossar. [ADR-0041](../plan/adr/0041-shapes-sollform-je-datei.md), slice-211. |
| 1.44 | 2026-10-07 | §4 „Sollform je Datei“: neuer Dialekt **`gomod`** (`go.mod`; Anweisung = Direktive, ein `require ( … )`-Block ist eine Anweisung; Zeilenumbrüche sind Grammatik; Exit 2 bei `/* */`, `;`, verklebtem `=>` u. a.) mit Beispiel; **Befundzeilen einzeilig und eindeutig** (`\\`, `\n`, `\r`); `shape-unused` mit Art-Präfix. Lastenheft 0.29.0, [ADR-0042](../plan/adr/0042-shapes-benannte-dialekte-gomod-json.md), slice-213. |
| 1.45 | 2026-10-07 | §4 „Sollform je Datei“: neuer Dialekt **`json`** (`package.json` u. a.; Anweisung = Mitglied des Wurzel-Objekts, Einträge als Mitglied ohne äußere Klammern; die Datei muss gültiges JSON nach RFC 8259 sein, jede Abweichung ist Exit 2; ebenso eine Nicht-Objekt-Wurzel) mit Beispiel. Lastenheft 0.29.0, [ADR-0042](../plan/adr/0042-shapes-benannte-dialekte-gomod-json.md), slice-214. |
| 1.46 | 2026-10-07 | §1 „Hinweis zum Image“: das Image gibt es für `linux/amd64` und `linux/arm64`, der Pin ist der Digest des Image-Index; §2 Schritt 2 nennt `imagetools inspect` als Quelle des Index-Digests. Lastenheft 0.30.0, [ADR-0043](../plan/adr/0043-multi-arch-ein-bau-getestet-dann-getaggt.md), slice-218. |
| 1.47 | 2026-10-07 | §1 neuer Abschnitt „macOS: Docker Desktop und Colima“: gezogene Plattform (`linux/arm64` auf Apple Silicon) und wie man sie prüft, was das Projekt geprüft hat und was nicht, freigegebene Verzeichnisse beider Laufzeiten (Docker Desktop: Mount-Fehler; Colima: leeres `/src`, Mount wirkt erst beim Start und ersetzt `$HOME`), Colima-Architektur nach dem Anlegen fest. slice-220. |
| 1.48 | 2026-11-06 | §2: **Port-Scope-Hinweis je Schicht quittieren** — `acknowledge: {port-scope: <Begründung>}` am Schicht-Objekt macht den Hinweis kürzer statt stumm (eine Zeile je Schicht), eine überflüssige Quittierung wird gemeldet, Konfigurationsfehler sind Exit 2, ein älteres a-check lehnt den Schlüssel ab. Lastenheft 0.31.0 ([AC-FA-CONF-002](../../spec/lastenheft.md#ac-fa-conf-002--port-scope-meldung-je-schicht-quittieren)), Spez 0.41.0, slice-230. |
| 1.49 | 2026-12-01 | §4 neuer Absatz **„Kanten aus Build-Dateien (`build_edges`)“**: Projektkanten und Koordinaten aus `dependencies { … }` einer `build.gradle.kts` werden beurteilt wie Importe der Build-Datei; Modulverzeichnis aus `modules`, sonst `:a:b` → `a/b` oder der eindeutige Verzeichnisname; die Wurzel gehört in `composition_root`, Testabhängigkeiten zählen (`ignore_configurations`); der Build-Hinweis nennt, was nicht gelesen werden kann, und die Plugin-Grenze; Pin vor der Konfiguration heben. Optionalblock-Liste um `build_edges` ergänzt. |
| 1.50 | 2026-12-01 | §4 neuer Absatz **„Zyklen zwischen Schichten (`cycles: fail`)“**: ein Befund `cycle` je Gruppe gegenseitig erreichbarer Schichten über die beobachteten Kanten (Importe, Build-Kanten), kanonischer Zyklus mit Fundstellen; `--print-graph` nennt Zyklen der konfigurierten Kanten auf stderr. Optionalblock-Liste um `cycles` ergänzt. |
| 1.51 | 2026-12-01 | §4 **„Verbotene Konstrukte je Schicht“** neu gefasst: `forbidden_constructs` wirkt an jeder Rolle (außerhalb `port` Befund `forbidden-construct`); neuer Absatz **„Erlaubte fremde Importe je Schicht (`allowed_imports`)“** mit genauen Einträgen, Präfix nur mit Trenner, Regex, Symbolform je Sprache. §3.4-Tabelle und Glossar um `forbidden-construct` und `import-unlisted` ergänzt. |
| 1.52 | 2026-12-01 | §4 neuer Absatz **„Voll qualifizierte Namen in Kotlin (`qualified_names: [kotlin]`)“**: ausgeschriebene Namen ohne `import` werden Kanten wie Importe, wenn sie mit `package_base` beginnen oder ein `tech`-Muster treffen; nur Code, Symbol bis zum Typ, einmal je Datei, Import geht vor; über Zeilen verteilte Namen und nicht lesbare Dateien im neuen Hinweis des Kotlin-Textmodells. Optionalblock-Liste um `qualified_names` ergänzt. |
| 1.53 | 2026-12-01 | §3.4 Regel **`implements`**; §4 neuer Absatz **„Woher implementierte Schnittstellen kommen (`implements`)“**: Supertypen von Kotlin-Klassen, `object`s und `enum`s, Auflösung in Kotlins Reihenfolge, Befund für eine Schnittstelle aus `iface_layer` in `impl_layer`, Mehrdeutigkeit im Hinweis des Kotlin-Textmodells; Glossar und Optionalblock-Liste ergänzt. |
| 1.54 | 2026-12-02 | §4 neuer Absatz **„Abdeckung als Befund (`coverage: fail`, `strict`)“**: mit `coverage: fail` ist jede Datei des Abdeckungs-Hinweises ein Befund `layer-unassigned` (auch ohne Importe, Build-Dateien aus `build_edges` eingeschlossen), der Hinweis entfällt; mit `strict: true` an `resolution.<sprache>` ist ein `roots`-Eintrag ohne Datei darunter ein Befund `root-unmatched`. §2 verweist vom Hinweis auf den Schalter; §3.4-Tabelle, Glossar und Optionalblock-Liste ergänzt. |
| 1.55 | 2026-12-02 | §4 `constructs`: neuer Schalter **`strings: match|ignore`** — mit `ignore` blendet a-check in Kotlin- und Go-Dateien Zeichenketten und Zeichen-Literale vor dem Abgleich aus (Kotlin-Vorlagen-Ausdrücke bleiben Code, Zeichenketten in ihnen nicht); Go-Import-Pfade sind Zeichenketten; andere Sprachen und nicht zerlegbare Dateien stehen im neuen Hinweis. Die Aussage „Zeichenketten bleiben in allen Sprachen die Grenze“ ist entsprechend eingegrenzt. |
| 1.56 | 2026-12-02 | §4 `constructs`: bei `match: regex` nennt `construct-leak` den **getroffenen Text** (`…, Treffer: <text>`; mit `strings: ignore` aus der Zeile ohne Zeichenketten; `match: substring` unverändert); §3.4-Zeile ergänzt. §2 verweist auf die drei Hinweise, die bisher nur bei ihrem Schlüssel standen (Kotlin-Textmodell, `strings: ignore`, Build). |
| 1.57 | 2026-12-02 | §4 neuer Absatz **„Zielschicht aus der gefundenen Datei (`target_by_file`)“**: ein Import in einen Schicht-Glob mit `**` in der Mitte wird beurteilt, wenn das Ziel als Datei im Scan liegt; was sich mit dem Schalter sonst ändert (Datei in keiner Schicht, Deklarationsreihenfolge); §3.4-Kasten verweist darauf. |
| 1.58 | 2026-12-30 | §1: **`a-check --version`** nennt die Version des Werkzeugs, ohne Konfiguration und ohne gemountetes Repository; für ältere Images der Weg über das Label. |
| 1.59 | 2026-12-31 | §4 neuer Absatz **„Eigene Kennungen je Befund (`rule_ids`, `id`)“**: projekteigene Regel-Nummern über Quellschicht, Zielschicht und Regel oder direkt an `tech`-, `constructs`- und `shapes`-Einträgen; mit mindestens einer Kennung endet jede Befundzeile auf `[id=… quelle=… ziel=…]`, ohne bleibt sie unverändert. §2 nennt das Anhängsel. |
| 1.60 | 2026-12-31 | Neuer Abschnitt 3.8 **„Den Bericht maschinell auswerten (`--format`)“**: der Bericht als JSON oder JUnit XML mit Prüfmenge, Befunden und ungekürzten Hinweisen, samt CI-Beispiel; ohne den Schalter bleibt die Ausgabe unverändert. |
| 1.61 | 2026-12-31 | §4 neuer Absatz **„Befristete Ausnahmen (`exceptions`)“**: einen Befund bis zu einem Ablaufdatum hinnehmen, sichtbar und mit Owner, Begründung und Genehmigung; enge Form zuerst, Fälle, in denen eine Ausnahme mehr deckt, Stichtag mit `--today`. §2 und §3.8 nennen gedeckte Befunde. |
| 1.62 | 2026-12-31 | §4 `exclude`: Die Zusage zu unlesbaren Ordnern gilt für den Quelltext-Scan; `shapes` und `build_edges` suchen nur, wo ihr Glob treffen kann. §6 neuer Fall **`permission denied`**. |
| 1.63 | 2026-12-31 | §4 neuer Absatz **Globs**: was `**`, `*`, `?` und jedes andere Zeichen trifft, auch Umlaute; Grenze bei zerlegt gespeicherten Namen. Neuer Absatz zur Grenze der Import-Namen außerhalb von ASCII, je Sprache. |
| 1.64 | 2027-01-01 | §6 Tabelle der nicht gegriffenen Import-Formen: neue Zeilen für Go, Kotlin und Rust, neuer Absatz zu **Blockkommentaren in der Import-Zeile**. §4 `constructs`: was ein entfernter Kommentar zwischen zwei Wörtern hinterlässt. |
| 1.65 | 2027-01-01 | §6: Verschachtelte Blockkommentare in **Kotlin** und **Rust** werden richtig gelesen, die Grenze dazu entfällt; neue Zeile zu `/*` in Roh- und mehrzeiligen Zeichenketten und in Vorlagen. |
| 1.66 | 2027-01-01 | §6: In **Kotlin** versteckt ein `/*` oder ein Backtick in einer Zeichenkette keinen Import mehr; die Grenze nennt Kotlin nur noch für Dateien, die a-check nicht zerlegen kann. |
| 1.67 | 2027-01-01 | §4 `qualified_names`: Ein Kommentar am Punkt stört nicht, und nur die Direktive ist ausgenommen, nicht ihre Zeile. §6: In **Kotlin** zählt jede Direktive einer Zeile, und eine Import-Zeile in einer mehrzeiligen Zeichenkette zählt nicht mehr. |
| 1.68 | 2027-01-01 | §4 `qualified_names`, `implements` und Top-Level-Symbole über mehrere Wurzeln: In **Kotlin** zählt ein Bezeichner in Backticks wie derselbe ohne. |
