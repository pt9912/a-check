#!/usr/bin/env bash
# image-test.sh — AC-FA-DIST-001 + AC-QA-02-Akzeptanz gegen das Runtime-Image:
# das lokal gebaute oder das hinter IMAGE_REF (slice-006; Bild-Referenz seit
# slice-217). Stack-Vorbild d-check tools/image-test.sh.
#
#   (1) Happy:    `--print-mk` → includebares Fragment (A_CHECK_IMAGE +
#                 a-check/a-check-graph-Targets); nativ == Container == die
#                 committete `a-check.mk` byte-identisch (Fragment-Parität, slice-034).
#   (1c) `--version` ohne Mount → `a-check <EXPECT_VERSION>`, nativ == Container
#                 (AC-FA-CLI-004), ebenso mit ungültiger /src/.a-check.yml; ohne
#                 EXPECT_VERSION gegen das Label.
#   (2) Boundary: `--print-config` → dekodierbares .a-check.yml-Gerüst,
#                 read-only-Mount, Exit 0 (schreibt nichts).
#   (2b) Boundary:`--print-graph` → dekodierbares Mermaid-flowchart aus einer
#                 read-only Config, Exit 0; nativ == Container (AC-FA-CLI-002).
#   (3) Negative: `--print-mk --bogus` → Exit 2 (unbekanntes Flag).
#   (4) Scan:     Verstoß-Fixture → Befund + Exit 1; stdout/stderr/Exit
#                 nativ == Container byte-identisch (AC-QA-01/AC-QA-02).
#   (5) Formate:  dieselbe Fixture mit `--format json` und `--format junit` →
#                 ein Dokument auf stdout, stderr leer, Exit 1, nativ ==
#                 Container; hinter dem Pfad Exit 2 (AC-FA-CLI-005). Mit python3
#                 auf dem Host liest Expat das XML und json das JSON; fehlt es,
#                 steht eine WARNUNG.
#   (6) Ausnahme: `--today` am letzten Tag → gedeckt, Exit 0, am Tag danach Exit 1;
#                 nativ == Container, auch ohne den Schalter (AC-FA-CONF-004).
#   (7) Unlesbarer Ordner neben der Dateisuche von `shapes`/`build_edges` →
#                 Exit 2 nur, wo ein `files`-Glob dort treffen könnte (ADR-0025).
#
# „Nativ" in einem Docker-only-Repo: das statische Binary wird aus dem Image
# extrahiert (docker cp) und direkt ausgeführt — kein Host-Go (AGENTS §3.1).
# Geprüft wird die Plattform des Hosts: das extrahierte Binary muss ein ELF für
# die Host-Architektur sein (x86_64 oder aarch64), sonst bricht der Test vor dem
# Nativ-Lauf mit einer Meldung ab.
#
# Bild: IMAGE_REF (Tag oder Digest, auch ein Mehr-Plattform-Index — Docker zieht
# die Host-Plattform), sonst das lokal gebaute ${IMAGE}:dev (ADR-0043).
set -euo pipefail

IMG="${IMAGE_REF:-${IMAGE:-a-check}:dev}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"   # Repo-Wurzel (cwd-unabhängig)
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

fail() { echo "image-test: FAIL — $1" >&2; exit 1; }

# Binary aus dem Runtime-Image extrahieren (identisches Artefakt).
cid="$(docker create "$IMG")"
docker cp -q "$cid":/a-check "$WORK/a-check"
docker rm "$cid" >/dev/null
chmod +x "$WORK/a-check"

# Plattform: ELF e_machine des Binarys gegen die Host-Architektur.
machine="$(od -An -tu2 -j18 -N2 "$WORK/a-check" | tr -d ' ')"
case "$(uname -m)" in
  x86_64)        want=62 ;;
  aarch64|arm64) want=183 ;;
  *) fail "Host-Architektur $(uname -m) wird nicht getestet (linux/amd64, linux/arm64)" ;;
esac
[ "$machine" = "$want" ] || fail "Binary aus $IMG hat ELF e_machine $machine, Host $(uname -m) erwartet $want"
echo "image-test: Bild $IMG — Binary passt zur Host-Plattform $(uname -m)"

# Versions-Label des gezogenen Bilds (Host-Plattform) gegen EXPECT_VERSION — leer
# heißt: nicht geprüft. `make image-test` setzt es immer auf VERSION.
if [ -n "${EXPECT_VERSION:-}" ]; then
  lbl="$(docker image inspect --format '{{ index .Config.Labels "org.opencontainers.image.version" }}' "$IMG")"
  [ "$lbl" = "$EXPECT_VERSION" ] || fail "Versions-Label von $IMG ist '$lbl', erwartet '$EXPECT_VERSION'"
  echo "image-test: Versions-Label $lbl"
fi

# --- (1) Happy: --print-mk nativ vs. Container ------------------------------
mk_n=0; "$WORK/a-check" --print-mk >"$WORK/mk.n.out" 2>"$WORK/mk.n.err" || mk_n=$?
mk_c=0; docker run --rm --network none "$IMG" --print-mk >"$WORK/mk.c.out" 2>"$WORK/mk.c.err" || mk_c=$?
[ "$mk_n" -eq 0 ] || fail "--print-mk nativ: Exit $mk_n, want 0"
[ "$mk_c" -eq 0 ] || fail "--print-mk Container: Exit $mk_c, want 0"
cmp -s "$WORK/mk.n.out" "$WORK/mk.c.out" || fail "--print-mk stdout nativ vs. Container nicht byte-identisch (AC-QA-02)"
# Fragment-Paritaet (slice-034) — seit slice-083 OHNE die A_CHECK_IMAGE-Zeile:
# das ERZEUGTE Fragment traegt dort einen Platzhalter, die COMMITTETE
# a-check.mk den echten Release-Digest (ADR-0030). Das Binary kann den Digest
# seines eigenen Image nicht kennen; ein eingebackener Wert naehme immer den des
# Vorgaenger-Release. Alles ausserhalb dieser einen Zeile muss byte-identisch
# bleiben — sonst driftet das gelieferte Fragment vom committeten.
norm_mk() { grep -v '^A_CHECK_IMAGE ?=' "$1"; }
cmp -s <(norm_mk "$WORK/mk.c.out") <(norm_mk "$ROOT/a-check.mk") || fail "committete a-check.mk != --print-mk-Output ausserhalb der Pin-Zeile (Fragment-Paritaet slice-034/slice-083)"
grep -qE '^A_CHECK_IMAGE \?= ghcr\.io/pt9912/a-check@sha256:[0-9a-f]{64}$' "$ROOT/a-check.mk" || fail "committete a-check.mk traegt keinen vollen Release-Digest (AC-QA-03)"
grep -q 'SETZE-HIER-DEN-RELEASE-DIGEST-EIN' "$WORK/mk.c.out" || fail "--print-mk gibt keinen Platzhalter aus, sondern einen konkreten Wert (ADR-0030)"
grep -qE '@sha256:[0-9a-f]{64}' "$WORK/mk.c.out" && fail "--print-mk gibt einen konkreten Digest aus — er waere der des Vorgaenger-Release (ADR-0030)"
grep -q 'A_CHECK_IMAGE' "$WORK/mk.c.out" || fail "--print-mk: A_CHECK_IMAGE fehlt"
grep -qE '^a-check:' "$WORK/mk.c.out" || fail "--print-mk: a-check-Target fehlt"
grep -qE '^a-check-graph:' "$WORK/mk.c.out" || fail "--print-mk: a-check-graph-Target fehlt (AC-FA-DIST-001 0.20.0)"
grep -qF -- '--print-graph /src' "$WORK/mk.c.out" || fail "--print-mk: a-check-graph-Recipe ruft nicht --print-graph auf"
echo "image-test: (1) Happy — --print-mk nativ == Container == committete a-check.mk (Fragment-Parität), A_CHECK_IMAGE + a-check/a-check-graph-Targets vorhanden"

# --- (1b) AC-FA-CLI-003: Handbuch-URL in BEIDEN Ausgaben --------------------
# Die Zusage ist "eine Stelle im Code, zwei Ausgaben". Sie faellt nicht auf,
# wenn nur eine der beiden geprueft wird — darum hier beide gegen DIESELBE
# Zeichenkette. Geprueft wird die ANWESENHEIT, nicht der Wortlaut drumherum.
HB_URL="https://github.com/pt9912/a-check/blob/main/docs/user/benutzerhandbuch.md"
grep -qF -- "$HB_URL" "$WORK/mk.c.out" || fail "--print-mk: Kopfkommentar ohne Handbuch-URL (AC-FA-CLI-003)"
hlp=0; docker run --rm --network none "$IMG" --help >"$WORK/help.out" 2>"$WORK/help.err" || hlp=$?
[ "$hlp" -eq 0 ] || fail "--help: Exit $hlp, want 0 (AC-FA-CLI-003)"
grep -qF -- "$HB_URL" "$WORK/help.err" || fail "--help: Usage ohne Handbuch-URL (AC-FA-CLI-003)"
for marke in 'Aufruf:' '[pfad]' '.a-check.yml'; do
  grep -qF -- "$marke" "$WORK/help.err" || fail "--help: Bestandteil '$marke' fehlt (AC-FA-CLI-003)"
done
[ ! -s "$WORK/help.out" ] || fail "--help schreibt auf stdout statt stderr (SPEC-CLI-001)"
echo "image-test: (1b) AC-FA-CLI-003 — Handbuch-URL in --print-mk UND --help, Usage-Bestandteile vollstaendig, stdout leer"

# --- (1c) AC-FA-CLI-004: --version ohne Mount, gleich der erwarteten Version -
want_v="${EXPECT_VERSION:-$(docker image inspect --format '{{ index .Config.Labels "org.opencontainers.image.version" }}' "$IMG")}"
[[ "$want_v" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]] || fail "erwartete Version '$want_v' beginnt nicht mit X.Y.Z (ohne führendes v, SPEC-DIST-001)"
v_n=0; "$WORK/a-check" --version >"$WORK/v.n.out" 2>"$WORK/v.n.err" || v_n=$?
v_c=0; docker run --rm --network none "$IMG" --version >"$WORK/v.c.out" 2>"$WORK/v.c.err" || v_c=$?
[ "$v_n" -eq 0 ] || fail "--version nativ: Exit $v_n, want 0"
[ "$v_c" -eq 0 ] || fail "--version Container: Exit $v_c, want 0"
cmp -s <(printf 'a-check %s\n' "$want_v") "$WORK/v.c.out" || fail "--version gibt '$(cat "$WORK/v.c.out")' aus, erwartet 'a-check $want_v' (AC-FA-CLI-004)"
cmp -s "$WORK/v.n.out" "$WORK/v.c.out" || fail "--version stdout nativ vs. Container nicht byte-identisch (AC-QA-01)"
[ ! -s "$WORK/v.n.err" ] && [ ! -s "$WORK/v.c.err" ] || fail "--version schreibt auf stderr (SPEC-CLI-001)"
mkdir -p "$WORK/bad"; printf 'kein: schema\n' >"$WORK/bad/.a-check.yml"
v_b=0; docker run --rm --network none -v "$WORK/bad":/src:ro "$IMG" --version >"$WORK/v.b.out" 2>"$WORK/v.b.err" || v_b=$?
[ "$v_b" -eq 0 ] && [ ! -s "$WORK/v.b.err" ] && cmp -s "$WORK/v.b.out" "$WORK/v.c.out" || fail "--version mit ungültiger /src/.a-check.yml: Exit $v_b, Ausgabe '$(cat "$WORK/v.b.out" "$WORK/v.b.err")' — want wie ohne Mount (AC-FA-CLI-004)"
echo "image-test: (1c) AC-FA-CLI-004 — --version ohne Mount: $(cat "$WORK/v.c.out"), nativ == Container, gleich bei ungültiger /src/.a-check.yml"

# --- (2) Boundary: --print-config, read-only-Mount → Exit 0 -----------------
mkdir -p "$WORK/ro"
pc_n=0; "$WORK/a-check" --print-config >"$WORK/pc.n.out" 2>/dev/null || pc_n=$?
pc_c=0; docker run --rm --network none -v "$WORK/ro":/src:ro "$IMG" --print-config >"$WORK/pc.c.out" 2>"$WORK/pc.c.err" || pc_c=$?
[ "$pc_n" -eq 0 ] || fail "--print-config nativ: Exit $pc_n, want 0"
[ "$pc_c" -eq 0 ] || fail "--print-config Container (ro): Exit $pc_c, want 0 (stderr: $(cat "$WORK/pc.c.err"))"
cmp -s "$WORK/pc.n.out" "$WORK/pc.c.out" || fail "--print-config stdout nativ vs. Container nicht byte-identisch"
grep -q 'version: 1' "$WORK/pc.c.out" || fail "--print-config: .a-check.yml-Gerüst unerwartet"
echo "image-test: (2) Boundary — --print-config read-only, Exit 0, dekodierbares Gerüst"

# --- (2b) Boundary: --print-graph, read-only-Mount → Exit 0 (AC-FA-CLI-002) -
cat >"$WORK/ro/.a-check.yml" <<'YML'
version: 1
languages:
  go: ["**/*.go"]
layers:
  core: ["internal/core/**"]
  ports: ["internal/ports/**"]
  adapters: ["internal/adapters/**"]
edges:
  - {from: adapters, to: ports}
  - {from: ports, to: core}
allow:
  - {from: ports, to: ports, reason: "Re-Export"}
YML
pg_n=0; "$WORK/a-check" --print-graph "$WORK/ro" >"$WORK/pg.n.out" 2>/dev/null || pg_n=$?
pg_c=0; docker run --rm --network none -v "$WORK/ro":/src:ro "$IMG" --print-graph /src >"$WORK/pg.c.out" 2>"$WORK/pg.c.err" || pg_c=$?
[ "$pg_n" -eq 0 ] || fail "--print-graph nativ: Exit $pg_n, want 0"
[ "$pg_c" -eq 0 ] || fail "--print-graph Container (ro): Exit $pg_c, want 0 (stderr: $(cat "$WORK/pg.c.err"))"
cmp -s "$WORK/pg.n.out" "$WORK/pg.c.out" || fail "--print-graph stdout nativ vs. Container nicht byte-identisch (AC-QA-01)"
grep -q 'flowchart TB' "$WORK/pg.c.out" || fail "--print-graph: Mermaid-flowchart-Kopf fehlt"
grep -qF -- '-.->|allow|' "$WORK/pg.c.out" || fail "--print-graph: gestrichelte allow-Kante fehlt"
echo "image-test: (2b) Boundary — --print-graph read-only, Exit 0, dekodierbares Mermaid"

# --- (3) Negative: unbekanntes Flag → Exit 2 -------------------------------
neg=0; docker run --rm --network none "$IMG" --print-mk --bogus >/dev/null 2>"$WORK/neg.err" || neg=$?
[ "$neg" -eq 2 ] || fail "unbekanntes Flag: Exit $neg, want 2"
echo "image-test: (3) Negative — unbekanntes Flag, Exit 2"

# --- (4) Scan: Verstoß-Fixture, nativ == Container, Exit 1 ------------------
mkdir -p "$WORK/fix/internal/core" "$WORK/fix/internal/adapters/svc"
cat >"$WORK/fix/.a-check.yml" <<'YML'
version: 1
languages:
  go: ["**/*.go"]
layers:
  core: ["internal/core/**"]
  adapters: ["internal/adapters/**"]
edges:
  - {from: adapters, to: core}
composition_root: ["cmd/**"]
YML
cat >"$WORK/fix/internal/core/x.go" <<'GO'
package core

import _ "fix/internal/adapters/svc"
GO
printf 'package svc\n' >"$WORK/fix/internal/adapters/svc/svc.go"

sc_n=0; "$WORK/a-check" "$WORK/fix" >"$WORK/sc.n.out" 2>"$WORK/sc.n.err" || sc_n=$?
sc_c=0; docker run --rm --network none -v "$WORK/fix":/src:ro "$IMG" /src >"$WORK/sc.c.out" 2>"$WORK/sc.c.err" || sc_c=$?
[ "$sc_n" -eq 1 ] || fail "Scan nativ: Exit $sc_n, want 1 (stderr: $(cat "$WORK/sc.n.err"))"
[ "$sc_c" -eq 1 ] || fail "Scan Container: Exit $sc_c, want 1"
cmp -s "$WORK/sc.n.out" "$WORK/sc.c.out" || fail "Scan stdout nativ vs. Container nicht byte-identisch (AC-QA-02)"
cmp -s "$WORK/sc.n.err" "$WORK/sc.c.err" || fail "Scan stderr nativ vs. Container nicht byte-identisch"
grep -q 'core-impurity' "$WORK/sc.c.out" || fail "Scan: erwarteter core-impurity-Befund fehlt"
echo "image-test: (4) Scan — Verstoß erkannt, nativ == Container, Exit 1"

# SCAN_OUT_DIR: stdout, stderr und Exit-Code des Container-Scans dorthin — für den
# Vergleich der Plattformen in der Release-Pipeline (SPEC-DIST-001).
if [ -n "${SCAN_OUT_DIR:-}" ]; then
  mkdir -p "$SCAN_OUT_DIR"
  cp "$WORK/sc.c.out" "$SCAN_OUT_DIR/scan.stdout"
  cp "$WORK/sc.c.err" "$SCAN_OUT_DIR/scan.stderr"
  echo "$sc_c" >"$SCAN_OUT_DIR/scan.exit"
fi

# --- (5) AC-FA-CLI-005: --format json|junit, nativ == Container, Exit 1 -----
for form in json junit; do
  fo_n=0; "$WORK/a-check" --format "$form" "$WORK/fix" >"$WORK/fo.n.out" 2>"$WORK/fo.n.err" || fo_n=$?
  fo_c=0; docker run --rm --network none -v "$WORK/fix":/src:ro "$IMG" --format "$form" /src >"$WORK/fo.c.out" 2>"$WORK/fo.c.err" || fo_c=$?
  [ "$fo_n" -eq 1 ] && [ "$fo_c" -eq 1 ] || fail "--format $form: Exit nativ $fo_n, Container $fo_c, want 1"
  cmp -s "$WORK/fo.n.out" "$WORK/fo.c.out" || fail "--format $form: stdout nativ vs. Container nicht byte-identisch (AC-QA-01)"
  [ ! -s "$WORK/fo.n.err" ] && [ ! -s "$WORK/fo.c.err" ] || fail "--format $form schreibt auf stderr (SPEC-CLI-001)"
  case "$form" in
    json)  grep -qF '"schema": "a-check-report/1"' "$WORK/fo.c.out" && grep -qF '"rule": "core-impurity"' "$WORK/fo.c.out" || fail "--format json: Schema-Kennung oder Befund fehlt" ;;
    junit) grep -qF '<testsuites name="a-check" tests="2" failures="1">' "$WORK/fo.c.out" && grep -qF '<failure type="core-impurity"' "$WORK/fo.c.out" || fail "--format junit: Kopf oder Befund fehlt" ;;
  esac
done
# Unabhängiger Leser (ADR-0055): fremder Text im Pfad eines Befunds und eines Hinweises.
if command -v python3 >/dev/null; then
  cp -r "$WORK/fix" "$WORK/fremd"
  cp "$WORK/fix/internal/core/x.go" "$WORK/fremd/internal/core/a&<b>\".go"
  printf 'package p\n' >"$WORK/fremd/c&d<e.go"
  for form in json junit; do
    "$WORK/a-check" --format "$form" "$WORK/fremd" >"$WORK/fremd.$form" || [ $? -eq 1 ] || fail "--format $form mit fremdem Text: kein Exit 1"
  done
  python3 -I -c '
import json, sys, xml.etree.ElementTree as E
j = json.load(open(sys.argv[1], encoding="utf-8")); s = E.parse(sys.argv[2]).getroot()
cases = s.findall("testsuite/testcase"); files = [f["file"] for f in j["findings"]]
lines = [json.loads(l) for l in cases[0].find("system-out").text.splitlines()]
assert files == [c.get("file") for c in cases[1:]] and "internal/core/a&<b>\".go" in files, files
assert lines == [{"scanned": j["scanned"]}] + j["notices"] and {"kind": "coverage", "file": "c&d<e.go"} in lines, lines
' "$WORK/fremd.json" "$WORK/fremd.junit" || fail "--format: ein unabhängiger Leser liest JSON und JUnit nicht gleich (ADR-0055)"
  echo "image-test: (5) unabhängiger Leser — JSON und JUnit gültig, dieselben Befunde und Hinweise"
else
  echo "image-test: WARNUNG — python3 fehlt, JSON und JUnit nicht unabhängig gelesen" >&2
fi
fo_p=0; docker run --rm --network none -v "$WORK/fix":/src:ro "$IMG" /src --format json >"$WORK/fo.p.out" 2>/dev/null || fo_p=$?
[ "$fo_p" -eq 2 ] && [ ! -s "$WORK/fo.p.out" ] || fail "--format hinter dem Pfad: Exit $fo_p, want 2 und leeres stdout"
echo "image-test: (5) AC-FA-CLI-005 — --format json|junit nativ == Container, stderr leer, Exit 1; hinter dem Pfad Exit 2"

# --- (6) AC-FA-CONF-004: exceptions mit --today, nativ == Container ---------
cp -r "$WORK/fix" "$WORK/exc"
cat >>"$WORK/exc/.a-check.yml" <<'YML'
exceptions:
  - {id: EX-1, rule: core-impurity, scope: "**", owner: o, reason: r, approved_by: a, expires: 2027-01-31}
YML
for want in "2027-01-31 0" "2027-02-01 1"; do
  day="${want% *}"; ex_n=0; ex_c=0
  "$WORK/a-check" --today "$day" "$WORK/exc" >"$WORK/ex.n.out" 2>"$WORK/ex.n.err" || ex_n=$?
  docker run --rm --network none -v "$WORK/exc":/src:ro "$IMG" --today "$day" /src >"$WORK/ex.c.out" 2>"$WORK/ex.c.err" || ex_c=$?
  [ "$ex_n" -eq "${want#* }" ] && [ "$ex_c" -eq "$ex_n" ] || fail "--today $day: Exit nativ $ex_n, Container $ex_c, want ${want#* }"
  cmp -s "$WORK/ex.n.out" "$WORK/ex.c.out" && cmp -s "$WORK/ex.n.err" "$WORK/ex.c.err" || fail "--today $day: Ausgabe nativ vs. Container nicht byte-identisch (AC-QA-01)"
done
docker run --rm --network none -v "$WORK/exc":/src:ro "$IMG" /src >"$WORK/ex.c" 2>&1 || true
grep -qE "^ausnahmen: 1 deklariert, [0-9]+ Befund\(e\) gedeckt, Stichtag [0-9]{4}-[0-9]{2}-[0-9]{2}$" "$WORK/ex.c" || fail "ohne --today: Stichtag aus der Uhr fehlt (AC-FA-CONF-004)"
echo "image-test: (6) AC-FA-CONF-004 — Ausnahme gedeckt bis zum letzten Tag, nativ == Container; Stichtag auch ohne --today"

# --- (7) ADR-0025: unlesbarer Ordner neben der files-Suche (SPEC-EXTRACT-001) -
# Das Image läuft als nonroot; der Ordner mit Modus 700 gehört dem Host-Nutzer.
mkdir -p "$WORK/zu/app" "$WORK/zu/cache/zu"
printf 'package app\n' >"$WORK/zu/app/a.go"
for d in . app; do printf 'plugins { }\n' >"$WORK/zu/$d/build.gradle.kts"; done
chmod 700 "$WORK/zu/cache/zu"
zu_scan() { # <Block> <Glob> <Exit> <exclude>: Exit-Code und, bei 2, die Meldung
  {
    printf 'version: 1\nlanguages:\n  go: ["**/*.go"]\nlayers:\n  app: ["app/**"]\n  core: ["core/**"]\nedges:\n  - {from: app, to: core}\ncomposition_root: ["build.gradle.kts"]\nexclude: [%s]\n' "$4"
    case "$1" in
      shapes)      printf 'shapes:\n  - {files: ["%s"], dialect: kotlin, mode: allow-statements, allow: ["plugins { }"]}\n' "$2" ;;
      build_edges) printf 'build_edges:\n  dialect: gradle-kotlin\n  files: ["%s"]\n' "$2" ;;
    esac
  } >"$WORK/zu/.a-check.yml"
  zu_c=0; docker run --rm --network none -v "$WORK/zu":/src:ro "$IMG" /src >/dev/null 2>"$WORK/zu.err" || zu_c=$?
  [ "$zu_c" -eq "$3" ] || fail "unlesbarer Ordner, $1 $2: Exit $zu_c, want $3 (stderr: $(cat "$WORK/zu.err"))"
  [ "$3" -ne 2 ] || grep -q 'cache/zu: permission denied' "$WORK/zu.err" || fail "unlesbarer Ordner, $1 $2: Meldung nennt den Ordner nicht"
}
zu_scan keiner - 2 ''
zu_scan keiner - 0 '"cache/**"'
for b in shapes build_edges; do
  for g in 'build.gradle.kts' 'b*.kts' 'a**/build.gradle.kts' 'app/build.gradle.kts' 'app/**/*.kts' '*/build.gradle.kts'; do zu_scan "$b" "$g" 0 '"cache/**"'; done
  for g in '**/build.gradle.kts' '*/*/build.gradle.kts'; do zu_scan "$b" "$g" 2 '"cache/**"'; done
done
echo "image-test: (7) unlesbarer Ordner — Exit 2 nur, wo ein files-Glob dort treffen könnte"

echo "image-test: OK — AC-FA-DIST-001 + AC-FA-CLI-002 + AC-FA-CLI-005 + AC-FA-CONF-004 + AC-QA-02-Akzeptanz erfüllt"
