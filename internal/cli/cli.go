// Package cli is the composition root and CLI logic (ARC-006): it parses flags,
// wires the adapters to the core rule engine and owns the usage/config exit
// code 2 (SPEC-CLI-001, SPEC-DIST-001). It lives under internal/ so its
// contract is black-box testable (package cli_test); cmd/a-check is the thin
// os.Exit entrypoint.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pt9912/a-check/internal/adapter/driven/config"
	"github.com/pt9912/a-check/internal/adapter/driven/extract"
	"github.com/pt9912/a-check/internal/adapter/driven/graph"
	"github.com/pt9912/a-check/internal/adapter/driven/report"
	"github.com/pt9912/a-check/internal/hexagon/core"
)

// handbuchURL ist die EINE Stelle, an der die Handbuch-Adresse steht; die
// Usage-Ausgabe und der Kopfkommentar des --print-mk-Fragments teilen sie
// (SPEC-CLI-001). Sie ist bewusst TAG-FREI, auch neben version: ein Bau ohne
// Release-Version hat keinen Stand zum Verlinken, und das Fragment ueberdauert
// im fremden Repo die Version, die es erzeugt hat. Der Preis steht in
// AC-FA-CLI-003: wer ein altes Release faehrt, landet auf dem aktuellen
// Handbuch und liest dort den Software-Versions-Stempel.
const handbuchURL = "https://github.com/pt9912/a-check/blob/main/docs/user/benutzerhandbuch.md"

// version ist die Ausgabe von --version (AC-FA-CLI-004). Den Wert setzt der Bau
// ueber den Linker ein (Dockerfile, Stufe build); der Name ist dort Teil des
// -X-Pfads, und der Linker uebergeht einen unbekannten Namen ohne Fehler. Der
// Default hier weicht deshalb vom Default des Baus (0.0.0-dev) ab: ein Binary
// ohne eingesetzten Wert faellt im Image-Test auf.
var version = "ohne-version"

// usage schreibt die Usage-Ausgabe (AC-FA-CLI-003). Zugesichert ist die
// ANWESENHEIT der vier Bestandteile, nicht ihr Wortlaut — die Tests binden sich
// an die Marken und die URL, nicht an die Formulierung dazwischen.
func usage(fs *flag.FlagSet, errw io.Writer) {
	_, _ = fmt.Fprint(errw, `a-check — prueft einen Quellbaum gegen die in .a-check.yml
deklarierte Hexagon-Architektur (netzlos, read-only).

Aufruf:
  a-check [optionen] [pfad]

  [pfad]   Scan-Wurzel (Default: /src im Container).

Optionen:
`)
	fs.PrintDefaults()
	_, _ = fmt.Fprintf(errw, `
Konfiguration (.a-check.yml in der Scan-Wurzel):
  a-check --print-config             kommentiertes Start-Geruest ausgeben
  a-check --print-mk                 includebares a-check.mk ausgeben

Benutzerhandbuch (aufgabenorientiert, deutsch):
  %s
`, handbuchURL)
}

// runGraph ist der no-scan-Modus --print-graph (SPEC-CLI-002).
func runGraph(fs *flag.FlagSet, out, errw io.Writer) int {
	// no-scan mode (SPEC-CLI-002): at most one positional argument (the
	// path). Go's flag stops parsing after the first positional, so a stray
	// `--print-graph <pfad> --bogus` would silently become a second
	// positional — reject it as a usage error (exit 2) instead.
	if fs.NArg() > 1 {
		_, _ = fmt.Fprintln(errw, "a-check: --print-graph nimmt höchstens einen Pfad-Parameter")
		return 2
	}
	root := "/src"
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}
	m, err := config.New().Load(filepath.Join(root, ".a-check.yml"))
	if err != nil {
		_, _ = fmt.Fprintf(errw, "a-check: %v\n", err)
		return 2
	}
	// load-time/config-validation parity to a scan, WITHOUT a file walk:
	// an unknown language fails here exactly as it would in a scan.
	if err := extract.New().Validate(m); err != nil {
		_, _ = fmt.Fprintf(errw, "a-check: %v\n", err)
		return 2
	}
	_, _ = fmt.Fprint(out, graph.New().Render(m))
	// configured edges that form a cycle (AC-FA-RULE-013, ADR-0048): a notice on
	// stderr, independent of cycles — it is about the config, not the code
	for _, c := range core.EdgeCycles(m) {
		_, _ = fmt.Fprintf(errw, "Hinweis: die konfigurierten Kanten bilden einen Zyklus: %s -> %s\n", strings.Join(c.Path, " -> "), c.Path[0])
	}
	return 0
}

// versionAfterPath meldet ein --version hinter dem ersten Positionsargument
// (`a-check /src --version`). Der Flag-Parser wertet dort keinen Schalter mehr aus;
// printVersion lehnt den Aufruf wegen des Positionsarguments ab (SPEC-CLI-001).
func versionAfterPath(fs *flag.FlagSet) bool {
	return fs.NArg() > 1 && (slices.Contains(fs.Args()[1:], "--version") || slices.Contains(fs.Args()[1:], "-version"))
}

// printVersion gibt die Version aus. --version steht allein (SPEC-CLI-001): NFlag
// zaehlt die gesetzten Schalter, ein Schalter nach dem ersten Positionsargument
// zaehlt als NArg.
func printVersion(fs *flag.FlagSet, out, errw io.Writer) int {
	if fs.NFlag() > 1 || fs.NArg() > 0 {
		_, _ = fmt.Fprintln(errw, "a-check: --version steht allein, ohne weiteren Schalter und ohne Pfad")
		return 2
	}
	_, _ = fmt.Fprintf(out, "a-check %s\n", version)
	return 0
}

// Run parses args, runs the architecture check and returns the process exit
// code: 0 (no open finding), 1 (open findings), 2 (usage/config error).
func Run(args []string, out, errw io.Writer) int { return RunAt(args, time.Now, out, errw) }

// RunAt is Run with the system clock as a value. now is called only for a scan
// whose configuration carries exceptions and without --today (ADR-0056 point 3).
func RunAt(args []string, now func() time.Time, out, errw io.Writer) int {
	fs := flag.NewFlagSet("a-check", flag.ContinueOnError)
	fs.SetOutput(errw)
	fs.Usage = func() { usage(fs, errw) }
	printConfig := fs.Bool("print-config", false, "kommentiertes .a-check.yml-Gerüst ausgeben (read-only)")
	printMk := fs.Bool("print-mk", false, "includebares a-check.mk ausgeben (read-only)")
	printGraph := fs.Bool("print-graph", false, "Architektur-Graph (Mermaid) aus .a-check.yml ausgeben (read-only, kein Scan)")
	showVersion := fs.Bool("version", false, "Version ausgeben (steht allein, kein Scan)")
	format := fs.String("format", core.FormatText, "`Form` des Berichts: text, json oder junit (vor dem Pfad; nicht neben --version oder --print-*)")
	today := fs.String("today", "", "`Stichtag` JJJJ-MM-TT für exceptions (Default: heute in UTC; vor dem Pfad; nicht neben --version oder --print-*)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2 // unbekanntes Flag o. Ä. (SPEC-CLI-001)
	}
	if *showVersion || versionAfterPath(fs) {
		return printVersion(fs, out, errw)
	}
	printMode := *printConfig || *printMk || *printGraph
	if err := errors.Join(checkFormat(fs, *format, printMode), checkToday(fs, *today, printMode)); err != nil {
		_, _ = fmt.Fprintf(errw, "a-check: %v\n", err)
		return 2
	}
	if *printConfig {
		_, _ = fmt.Fprint(out, sampleConfig)
		return 0
	}
	if *printMk {
		_, _ = fmt.Fprint(out, mkFragment)
		return 0
	}
	if *printGraph {
		return runGraph(fs, out, errw)
	}
	day := func() string { return *today }
	if *today == "" {
		day = func() string { return now().UTC().Format(config.DayLayout) }
	}
	return runScan(fs, *format, day, out, errw)
}

// checkFormat rejects the usage errors of --format (SPEC-CLI-001) before any
// output: a --format behind the path, which the flag parser does not evaluate;
// --format next to a print mode, with any value; an unknown value.
func checkFormat(fs *flag.FlagSet, value string, printMode bool) error {
	if _, err := scanFlag(fs, "format", printMode); err != nil {
		return err
	}
	if !slices.Contains([]string{core.FormatText, core.FormatJSON, core.FormatJUnit}, value) {
		return fmt.Errorf("--format %q ungültig (text, json oder junit)", value)
	}
	return nil
}

// checkToday rejects the usage errors of --today, the same as those of --format;
// its value is checked with and without exceptions.
func checkToday(fs *flag.FlagSet, value string, printMode bool) error {
	given, err := scanFlag(fs, "today", printMode)
	if err != nil {
		return err
	}
	if given && !config.ValidDay(value) {
		return fmt.Errorf("--today %q ist kein Kalendertag der Form JJJJ-MM-TT", value)
	}
	return nil
}

// scanFlag reports whether the flag name is given; it is an error behind the
// path, which the flag parser does not evaluate, and next to a print mode.
func scanFlag(fs *flag.FlagSet, name string, printMode bool) (bool, error) {
	if fs.NArg() > 1 {
		for _, a := range fs.Args()[1:] {
			if n, _, _ := strings.Cut(a, "="); n == "--"+name || n == "-"+name {
				return false, fmt.Errorf("--%s steht vor dem Pfad", name)
			}
		}
	}
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == name })
	if given && printMode {
		return false, fmt.Errorf("--%s gilt nur für den Scan, nicht neben --print-config, --print-mk oder --print-graph", name)
	}
	return given, nil
}

// runScan is the default mode: load the config, scan, report in the given form.
// today yields the reference day; it is asked only for exceptions.
func runScan(fs *flag.FlagSet, format string, today func() string, out, errw io.Writer) int {
	root := "/src"
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}
	m, err := config.New().Load(filepath.Join(root, ".a-check.yml"))
	if err != nil {
		_, _ = fmt.Fprintf(errw, "a-check: %v\n", err)
		return 2
	}
	day := ""
	if len(m.Exceptions) > 0 {
		day = today()
	}
	ex := core.NewExceptionRun(m.Exceptions, day)
	res, err := scan(root, m, ex)
	if err != nil {
		_, _ = fmt.Fprintf(errw, "a-check: %v\n", err)
		return 2
	}
	stats := core.LayerResolutions(m, res.files)
	notices := collectNotices(m, res, stats)
	code := report.New(out, errw).Report(core.Report{
		Format: format, IDs: m.HasIDs(), Findings: res.findings,
		Scanned: core.ScannedOf(m, res.files, res.buildFiles, stats), Notices: notices.list(),
		Exceptions: ex.Report(res.findings),
	})
	if format == core.FormatText {
		notices.writeText(errw)
	}
	return code
}

// scanResult is what one scan yields for the report and the notices.
type scanResult struct {
	files      []core.FileImports // scanned sources
	buildFiles []core.FileImports // read build files with their edges (ADR-0046)
	buildNotes []core.LimitNote   // the build notice
	textNotes  []core.LimitNote   // text-model places the rule implements derives (ADR-0050 point 7)
	findings   []core.Finding
}

// scan extracts, reads the shapes and build files and evaluates the rule
// families. Every error is exit 2 (config, unreadable tree, resolution
// ambiguity, a shapes or build_edges glob without a file, an unsplittable file).
// shapes judges named files, not imports (AC-FA-RULE-012); build edges run the
// import rules on their own file list (ADR-0046 point 5). All findings join and
// get the one total order (SPEC-DET-001). ex covers findings after every rule ran
// and before the ids are assigned (ADR-0056 point 1).
func scan(root string, m core.Model, ex *core.ExceptionRun) (scanResult, error) {
	ext := extract.New()
	files, err := ext.Extract(root, m)
	if err != nil {
		return scanResult{}, err
	}
	shapes, err := ext.Shapes(root, m)
	if err != nil {
		return scanResult{}, err
	}
	build, err := ext.BuildEdges(root, m)
	if err != nil {
		return scanResult{}, err
	}
	findings, err := core.Evaluate(m, files)
	if err != nil {
		return scanResult{}, err
	}
	buildFiles, buildNotes := core.BuildImports(m, build)
	buildFindings, err := core.EvaluateBuild(m, buildFiles, ex)
	if err != nil {
		return scanResult{}, err
	}
	findings = append(findings, buildFindings...)
	findings = append(findings, core.CycleFindings(m, files, buildFiles)...)
	implFindings, textNotes := core.ImplementsFindings(m, files)
	findings = append(findings, implFindings...)
	findings = append(findings, core.EvaluateShapes(m, shapes, ".a-check.yml")...)
	findings = append(findings, core.CoverageFindings(m, append(append([]core.FileImports{}, files...), buildFiles...))...)
	findings = append(findings, core.RootFindings(m, files, ".a-check.yml")...)
	ex.Cover(findings)
	findings = append(findings, ex.Findings(".a-check.yml")...)
	core.AssignIDs(m, findings) // after the evaluation and its dedupe (ADR-0055 point 3)
	core.SortFindings(findings)
	return scanResult{files: files, buildFiles: buildFiles, buildNotes: buildNotes, textNotes: textNotes, findings: findings}, nil
}

// writePortScopeNotice reports the port globs that leave port-locality silent
// although the port directory lies INSIDE the application tree — locality would
// be meaningful for them, and the scope derivation did not reach it (ADR-0040).
// Advisory on stderr, after the resolution notice, exit code untouched, capped
// like its elders (ADR-0029, ADR-0035, ADR-0032).
//
// The criterion is the defect, not its cause: whether the port directory lies
// inside the app tree while the scope does not. The cause only picks the remedy,
// and it is one of two (core.InertDirection, core.InertCoarseApp) — a typo or a
// differently named direction level classify as InertDirection, because from
// here they look the same. Classic sibling ports have their directory OUTSIDE
// the app tree and stay unreported — the documented inertness of AC-FA-RULE-010
// is not a gap.
func writePortScopeNotice(errw io.Writer, d noticeData) {
	if len(d.scopes) > 0 {
		_, _ = fmt.Fprintf(errw, "Hinweis: %d Port-Glob(s) erreichen den App-Baum nicht — port-locality bleibt dafür ungeprueft:\n", len(d.scopes))
		// An acknowledged layer shrinks to ONE line (AC-FA-CONF-002, ADR-0045):
		// shorter, not silent — layer, reason, count and cause stay on stderr.
		for _, a := range d.acked {
			causes := make([]string, len(a.Causes))
			for i, c := range a.Causes {
				causes[i] = causeLabel(c)
			}
			_, _ = fmt.Fprintf(errw, "  Schicht %s: quittiert — %s (%d Port-Glob(s), Ursache: %s)\n",
				a.Layer, oneLine(a.Reason), len(a.Scopes), strings.Join(causes, ", "))
		}
		// The cap and the remainder count only the globs of unacknowledged layers,
		// and a remedy line stays while one of THOSE globs carries its cause.
		var direction, coarse bool
		for i, s := range d.open {
			direction = direction || s.Cause == core.InertDirection
			coarse = coarse || s.Cause == core.InertCoarseApp
			if i >= noticeLimit {
				continue
			}
			_, _ = fmt.Fprintf(errw, "  %s -> Scope %s (Ursache: %s)\n", s.Glob, s.Scope, causeLabel(s.Cause))
		}
		if len(d.open) > noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(d.open)-noticeLimit)
		}
		if direction {
			_, _ = fmt.Fprintln(errw, "  Abhilfe bei Ursache direction: Port-Glob auf den Port-Ordner schneiden (…/ports/**) oder der Schicht ihre direction geben — sie muss dem letzten Segment des Globs entsprechen.")
		}
		if coarse {
			_, _ = fmt.Fprintln(errw, "  Bei Ursache App-Glob: port-locality kann dort nicht entscheiden, eine direction ändert das nicht. Wirksam ist ein App-Glob auf oder unterhalb des Scopes (je Slice einer, Ports je Slice).")
		}
	}
	// A stale acknowledgement is told even when nothing else is reported: the
	// notice it silenced may have gone, and the line is the reminder.
	for _, r := range d.unused {
		_, _ = fmt.Fprintf(errw, "Hinweis: Schicht %s: Quittierung ohne Anlass — die Schicht löst die Port-Scope-Meldung nicht aus (Begründung: %s)\n", r.Layer, oneLine(r.Reason))
	}
}

// oneLine collapses a reason to one line: a YAML block scalar must not break the
// line-per-layer form of the notice.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// causeLabel spells the remedy class of an inert port scope for the notice.
func causeLabel(cause string) string {
	if cause == core.InertCoarseApp {
		return "App-Glob ist groeber als der Scope"
	}
	return "direction"
}

// writeResolutionNotice reports the fully-green-fully-blind configuration:
// every file in a layer, every symbol extracted, and still not one edge judged
// because every target falls through the fail-open path as repo-external
// (ADR-0032, SPEC-CLI-001). Advisory on stderr, after the limit notice, exit
// code untouched.
//
// The trigger is REPO-WIDE, not per layer, and that is the whole decision. The
// per-layer rule was built first and measured against this repo: it fired on
// internal/hexagon/core — the layer that ARC-001 requires to be dependency-free
// and that therefore imports nothing but the standard library. A single layer
// resolving to nothing is legitimate and indistinguishable from broken
// resolution; a whole SCAN in which no edge ever forms is not. The price, named
// in ADR-0032: a PARTIAL failure (one of several layers misresolved) stays
// silent.
func writeResolutionNotice(errw io.Writer, blind []core.LayerResolution) {
	if len(blind) == 0 {
		return
	}
	for _, s := range blind {
		_, _ = fmt.Fprintf(errw, "Hinweis: Schicht %s: %d Datei(en), 0 von %d Import-Symbolen lösen auf eine Schicht auf\n", s.Layer, s.Files, s.Symbols)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: layers-Globs gegen die echten Import-Pfade prüfen oder resolution konfigurieren.")
}

// noticeLimit caps the listed entries of the advisory diagnoses. The cap is NOT
// silent: each notice names how many entries it left out (ADR-0029, ADR-0031).
// One constant for both on purpose — two cap semantics side by side would be a
// trap for whoever reads one notice and infers the other.
const noticeLimit = 10

// writeCoverageNotice reports scanned files that lie in no layer — advisory, on
// stderr, AFTER the summary and WITHOUT touching the exit code (ADR-0029,
// SPEC-CLI-001). Full coverage prints nothing, so the notice stays signal rather
// than noise. Formatting lives in the composition root because it is CLI
// presentation, not a domain decision; core owns which files qualify.
func writeCoverageNotice(errw io.Writer, uncovered []string) {
	if len(uncovered) == 0 {
		return
	}
	_, _ = fmt.Fprintf(errw, "Hinweis: %d gescannte Datei(en) liegen in keiner Schicht und bleiben ungeprüft:\n", len(uncovered))
	for i, p := range uncovered {
		if i == noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(uncovered)-noticeLimit)
			break
		}
		_, _ = fmt.Fprintf(errw, "  %s\n", p)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: Schicht in layers deklarieren oder Datei in exclude aufnehmen.")
}

// writeLimitNotice reports import lines whose SPELLING keeps them from becoming
// a judged edge — advisory, on stderr, AFTER the coverage notice and WITHOUT
// touching the exit code (ADR-0031, SPEC-CLI-001). It is most valuable on a run
// that ends with zero findings: there it is the only thing separating "clean" from
// "not looked at". A tree without such lines prints nothing, so the notice stays
// signal rather than noise.
func writeLimitNotice(errw io.Writer, limits []core.LimitNote) {
	if len(limits) == 0 {
		return
	}
	_, _ = fmt.Fprintf(errw, "Hinweis: %d Import-Zeile(n) unterliegen einer Heuristik-Grenze und bleiben unbeurteilt:\n", len(limits))
	for i, l := range limits {
		if i == noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(limits)-noticeLimit)
			break
		}
		_, _ = fmt.Fprintf(errw, "  %s:%d: %s\n", l.Path, l.Line, l.Form)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: Schreibweise ändern, resolution-Modus anpassen oder die Grenze bewusst hinnehmen.")
}

// writeTextModelNotice reports the places the Kotlin text model read but could
// not judge — advisory, on stderr, after the limit notice and before the build
// notice, exit code untouched (ADR-0050 point 7, SPEC-CLI-001). Apart from the
// limit notice, whose head speaks about import lines.
func writeTextModelNotice(errw io.Writer, notes []core.LimitNote) {
	if len(notes) == 0 {
		return
	}
	_, _ = fmt.Fprintf(errw, "Hinweis: %d Stelle(n) des Kotlin-Textmodells bleiben unbeurteilt:\n", len(notes))
	for i, n := range notes {
		if i == noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(notes)-noticeLimit)
			break
		}
		_, _ = fmt.Fprintf(errw, "  %s:%d: %s\n", n.Path, n.Line, n.Form)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: Namen auf einer Zeile schreiben, Schnittstellen eindeutig benennen oder die Grenze bewusst hinnehmen.")
}

// writeStringsNotice reports the construct-leak findings of entries with
// strings: ignore whose file was not masked — another language than Kotlin and
// Go, or a file its lexer rejects — advisory, on stderr, after the text-model
// notice and before the build notice, exit code untouched (ADR-0053 points 5–6,
// SPEC-CLI-001). n counts the places after the dedupe, before the cap.
func writeStringsNotice(errw io.Writer, notes []core.LimitNote) {
	if len(notes) == 0 {
		return
	}
	_, _ = fmt.Fprintf(errw, "Hinweis: %d Zeile(n) mit Treffern von strings: ignore stehen in Dateien, deren Zeichenketten a-check nicht ausblendet:\n", len(notes))
	for i, n := range notes {
		if i == noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(notes)-noticeLimit)
			break
		}
		_, _ = fmt.Fprintf(errw, "  %s:%d: %s\n", n.Path, n.Line, n.Form)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: strings: ignore blendet nur Zeichenketten in zerlegbaren Kotlin- und Go-Dateien aus.")
}

// writeBuildNotice reports the build-file statements that were read but could
// not be judged as an edge — advisory, on stderr, after the limit notice and
// before the resolution notice, exit code untouched (ADR-0046 point 6,
// SPEC-CLI-001). It is apart from the limit notice: that one speaks about import
// lines and stays tree-free; this one reads the module set. Its remedy line
// carries the plugin boundary of #15 — shown when the notice is, not every run.
func writeBuildNotice(errw io.Writer, notes []core.LimitNote) {
	if len(notes) == 0 {
		return
	}
	_, _ = fmt.Fprintf(errw, "Hinweis: %d Build-Abhängigkeit(en) bleiben unbeurteilt:\n", len(notes))
	for i, n := range notes {
		if i == noticeLimit {
			_, _ = fmt.Fprintf(errw, "  … und %d weitere\n", len(notes)-noticeLimit)
			break
		}
		_, _ = fmt.Fprintf(errw, "  %s:%d: %s\n", n.Path, n.Line, n.Form)
	}
	_, _ = fmt.Fprintln(errw, "  Abhilfe: modules ergänzen, Form ändern oder die Grenze bewusst hinnehmen — was ein Plugin oder ein Konventions-Plugin als Abhängigkeit einträgt, sieht a-check nicht.")
}

// mkImagePlaceholder steht im ERZEUGTEN Fragment anstelle eines Digests
// (ADR-0030): das Binary kann den Digest des Image, in dem es laeuft, nicht
// kennen — der Digest entsteht erst beim Push, das Binary ist vorher gebaut.
// Ein eingebackener Wert nennt darum immer den VORGAENGER und sieht dabei
// autoritativ aus; genau so entstand am 2026-08-09 ein realer Fehlpin beim
// Konsumenten. Der Platzhalter ist bewusst kein gueltiger Image-Verweis: eine
// unveraenderte Uebernahme bricht sichtbar ab, statt still ein fremdes Release
// zu ziehen (AC-QA-03).
const mkImagePlaceholder = "ghcr.io/pt9912/a-check@sha256:SETZE-HIER-DEN-RELEASE-DIGEST-EIN"

const mkFragment = `# a-check.mk — Architektur-Gate via a-check, zum ` + "`include`" + ` in das
# Makefile des konsumierenden Repos. Erzeugt von ` + "`a-check --print-mk`" + `.
#
# Benutzerhandbuch (aufgabenorientiert, deutsch):
#   https://github.com/pt9912/a-check/blob/main/docs/user/benutzerhandbuch.md
#
# PFLICHT VOR DEM ERSTEN LAUF: A_CHECK_IMAGE auf den Release-Digest setzen.
# Der Platzhalter unten ist KEIN gueltiger Verweis — ` + "`make a-check`" + ` bricht
# damit ab. Das ist Absicht: a-check kann den Digest seines eigenen Image nicht
# kennen (er entsteht erst beim Push), und ein eingebackener Wert naehme immer
# den des VORGAENGER-Release — gueltig aussehend und falsch (ADR-0030).
#
# Den Digest des Release, aus dem dieses Fragment stammt, liefert:
#   - die Release-Notes auf GitHub, oder
#   - ` + "`docker image inspect --format '{{index .RepoDigests 0}}' <image>:<tag>`" + `
#     auf dem Host, der das Image gezogen hat.
# Die Pin-Hebung ist ein bewusster Commit (AC-QA-03).
A_CHECK_IMAGE ?= ` + mkImagePlaceholder + `

# Container-Runtime ueber eine Indirektion, damit ein Repo mit podman/nerdctl
# oder einem docker-Wrapper nicht die Haelfte seiner Targets anders faehrt als
# die andere (slice-082).
#
# REIHENFOLGE ZAEHLT: ` + "`?=`" + ` setzt nur, wenn DOCKER noch nicht belegt ist.
# Wer eine eigene Runtime nutzt, definiert sie VOR dem ` + "`include`" + ` — oder
# hart (` + "`DOCKER = podman`" + `). Ein ` + "`DOCKER ?= podman`" + ` NACH dem
# include greift nicht mehr, weil dieses Fragment die Variable dann schon
# gesetzt hat.
DOCKER ?= docker

.PHONY: a-check a-check-graph
a-check: ## Architektur: Hexagon-Regeln via a-check (netzlos, read-only).
	$(DOCKER) run --rm --network none -v "$(CURDIR)":/src:ro $(A_CHECK_IMAGE) /src

a-check-graph: ## Architektur-Graph (Mermaid) aus .a-check.yml auf stdout (read-only, kein Scan).
	$(DOCKER) run --rm --network none -v "$(CURDIR)":/src:ro $(A_CHECK_IMAGE) --print-graph /src
`

const sampleConfig = `# .a-check.yml — Architektur-Regeln für a-check (Gerüst, ` + "`a-check --print-config`" + `).
version: 1
languages:
  go: ["**/*.go"]
layers:
  core:     ["internal/core/**"]
  ports:    ["internal/ports/**"]
  adapters: ["internal/adapters/**"]
edges:
  - {from: adapters, to: ports}
  - {from: ports,    to: core}
  # - {from: adapters, to: core}   # falls Adapter Domänentypen direkt referenzieren
adapter_sink: driver-common
tech:
  - {pattern: "gopkg.in/yaml", adapter: "adapters/config"}
  # - {pattern: "Q[A-Za-z]", adapter: "adapters/ui", match: regex}  # RE2 statt Substring (Default: substring)
composition_root: ["cmd/**", "internal/cli/**"]
forbidden_constructs:             # Schicht -> verbotene Text-Muster, an jeder Rolle
  ports: ["impl "]
# allowed_imports:                # optional: erlaubte fremde Importe je Schicht (AC-FA-RULE-014) —
#   core: ["strings", "fmt"]      #   genau; mit . / oder : am Ende alles darunter ("java.util.")
# constructs:                     # optional: Roh-Text-Monopol (AC-FA-RULE-011/ADR-0027) —
#   - pattern: 'dlopen\s*\('      #   Muster nur in der Zone erlaubt, jedes Vorkommen
#     match: regex                #   ausserhalb ist ein Befund construct-leak. Greift auch
#     adapter: adapters/plugin    #   in Dateien ohne Schicht; Kommentare zaehlen nicht.
#     composition_root: forbid    #   Default allow (Composition Root ausgenommen).
# rule_ids:                       # optional: eigene Kennung je Befund (AC-FA-CONF-003/ADR-0055); der erste
#   - {from: adapter, to: adapter, id: R-03}  # passende Eintrag gilt. from/to: Schicht, sonst Rolle;
#   - {rule: port-impurity, id: R-11}         # id geht auch an tech-, constructs- und shapes-Eintraegen.
# exceptions:                     # optional: Befund befristet hinnehmen (AC-FA-CONF-004/ADR-0056) — er bleibt
#   - id: EX-1                    #   sichtbar und zaehlt nicht; abgelaufen oder ohne Treffer ist ein Befund.
#     rule: app-impurity
#     scope: "app/legacy/Leak.kt" #   Datei-Glob, so eng wie moeglich; optional dazu symbol oder pattern
#     owner: team-orders
#     reason: "Umbau auf den Port laeuft"
#     approved_by: architektur
#     expires: 2027-01-31         #   letzter Tag, an dem sie gilt (Stichtag: --today, sonst heute in UTC)
#     # ref: "#4711"              #   optional: Vorgang, der sie aufloest
# shapes:                         # optional: Sollform je Datei (AC-FA-RULE-012/ADR-0041) — in der
#   - files: ["domain/build.gradle.kts"]  # Datei steht nur, was allow nennt; jede andere Anweisung
#     dialect: kotlin             #   ist ein Befund shape-unlisted. Kommentare, Leerraum und
#     mode: allow-statements      #   Umbrueche zaehlen nicht; ein Block ist EINE Anweisung.
#     allow:
#       - 'plugins { kotlin("jvm") }'
#       - {pattern: 'version="[^"$\\]*"', match: regex}  # Zeichenketten-Inhalt als Klasse, nie .*
#     # unused: fail              #   optional: ein allow-Eintrag ohne Treffer ist ein Befund
#   - files: ["app/build.gradle.kts"]   # Alternative: die Datei muss einer Sollform-Datei
#     dialect: kotlin             #   gleichen (nach Normalisierung); die erste Abweichung
#     mode: exact                 #   ist ein Befund shape-differs.
#     expect: sollform/app.build.gradle.kts
#   - files: ["go.mod"]           # Dialekt gomod: Anweisung = Direktive, ein require-Block ist
#     dialect: gomod              #   EINE Anweisung (Zeilen darin durch ; getrennt); Zeilen-
#     mode: allow-statements      #   umbrueche zaehlen, Kommentare nicht.
#     allow:
#       - 'module example.com/svc'
#       - |
#         require (
#           github.com/a/b v1.2.3
#         )
#   - files: ["package.json"]     # Dialekt json: Anweisung = Mitglied des Wurzel-Objekts;
#     dialect: json               #   Eintraege als Mitglied ohne aeussere Klammern.
#     mode: allow-statements
#     allow:
#       - '"name": "web"'
#       - '"dependencies": { "react": "^18.2.0" }'
markers:
  ignore_symbols: []
# build_edges:                    # optional: Kanten aus build.gradle.kts (AC-FA-EXTRACT-002/ADR-0046) —
#   dialect: gradle-kotlin        #   project(":a:b") und "gruppe:artefakt:version" in dependencies { }
#   files: ["**/build.gradle.kts"] #  werden beurteilt wie Importe der Build-Datei. Modulverzeichnis:
#   ignore_configurations: ["test*", "*Test*", kover]  # modules zuerst, sonst :a:b -> a/b oder
#                                 #   der eindeutige Verzeichnisname unter den Build-Dateien.
#   # modules: {":app": "application"}  # Wurzel-build.gradle.kts gehoert in composition_root.
# resolution:                     # optional: Import-Symbol -> Schicht je Sprache (ADR-0016/ADR-0023)
#   kotlin:                       # Multi-Modul (KMP/Gradle): mehrere Module, geteiltes package_base;
#     mode: fixed-root            #   der interne FQN wird gegen die REALEN Dateien unter roots aufgeloest
#     package_base: dev.example   #   (nicht am Wurzel-Praefix). Split-Package (dasselbe Paket ueber zwei
#     roots:                      #   Schicht-Module): ein Top-Level-Symbol (Datei != Name, Kotlin) loest
#       - hexagon/domain/src/commonMain/kotlin/dev/example       #   ueber die reale DEKLARATION auf.
#       - hexagon/application/src/commonMain/kotlin/dev/example  #   FQN real in >=2 Schichten -> Exit 2.
`
