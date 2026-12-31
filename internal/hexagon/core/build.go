package core

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// BuildDialectGradleKotlin is the one build_edges dialect (AC-FA-EXTRACT-002,
// ADR-0046). The set is closed; a second dialect is one more constant here and
// one more reader in the extraction.
const BuildDialectGradleKotlin = "gradle-kotlin"

// The forms of the build notice (SPEC-EXTRACT-001, Build-Kanten step 5). They are
// the diagnostic output itself, so they live as constants next to the logic, not
// spelled out at the call sites.
const (
	BuildFormCatalog  = "Versionskatalog (libs.…)"
	BuildFormAccessor = "Projekt-Accessor (projects.…)"
	BuildFormTemplate = "Vorlage im Projektpfad oder in der Koordinate"
	BuildFormOther    = "nicht erkannte Form"
	buildFormNoModule = "Projektkante ohne Modulverzeichnis (%s)"
)

// BuildEdges is the decoded build_edges block. Modules maps a Gradle project
// path to its directory, lexically cleaned; IgnoreConfigurations names the
// configurations whose statements the extraction drops with their notes.
type BuildEdges struct {
	Dialect              string
	Files                []string
	Modules              map[string]string
	IgnoreConfigurations []string
}

// BuildEdge is one edge the extraction read from a build file: exactly one of
// Project (a project path like ":a:b") and Coordinate (a "group:artifact"
// symbol) is set.
type BuildEdge struct {
	Line       int
	Project    string
	Coordinate string
}

// BuildFile is one read build file with its edges and the notes for the
// statements it could not read as an edge.
type BuildFile struct {
	Path  string
	Edges []BuildEdge
	Notes []Limit
}

// BuildScan is what the extraction delivers for build_edges: the read files and
// the module set — the directories of every file the globs match BEFORE exclude,
// so an excluded module stays a resolvable target.
type BuildScan struct {
	Files   []BuildFile
	Modules []string
}

// NewBuildEdges validates the build_edges block fail-closed (exit 2,
// SPEC-CONF-001). Modules keys are checked in sorted order, so with several
// errors the same one is always reported first (SPEC-DET-001).
func NewBuildEdges(dialect string, files []string, modules map[string]string, ignore []string) (*BuildEdges, error) {
	switch dialect {
	case "":
		return nil, fmt.Errorf("build_edges: dialect fehlt")
	case BuildDialectGradleKotlin:
	default:
		return nil, fmt.Errorf("build_edges: unbekannter dialect %q (%s)", dialect, BuildDialectGradleKotlin)
	}
	files = trimDotSlash(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("build_edges: files fehlt oder ist leer")
	}
	for _, g := range files {
		if err := insideRoot("build_edges", "files", g); err != nil {
			return nil, err
		}
	}
	mods, err := cleanModules(modules)
	if err != nil {
		return nil, err
	}
	for _, c := range ignore {
		if strings.TrimSpace(c) == "" {
			return nil, fmt.Errorf("build_edges: leerer Eintrag in ignore_configurations unzulässig")
		}
		if _, err := path.Match(c, ""); err != nil {
			return nil, fmt.Errorf("build_edges: ignore_configurations %q ist kein gültiges Muster: %w", c, err)
		}
	}
	return &BuildEdges{Dialect: dialect, Files: files, Modules: mods, IgnoreConfigurations: ignore}, nil
}

// cleanModules checks each project path (starts with `:`, more than `:`) and
// directory (non-empty, inside the scan root) and returns the cleaned map.
func cleanModules(modules map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(modules))
	keys := make([]string, 0, len(modules))
	for k := range modules {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !strings.HasPrefix(k, ":") || k == ":" {
			return nil, fmt.Errorf("build_edges: modules-Schlüssel %q ist kein Projektpfad (beginnt mit :, mehr als :)", k)
		}
		d := modules[k]
		if err := insideRoot("build_edges", "modules-Verzeichnis", d); err != nil {
			return nil, err
		}
		out[k] = path.Clean(strings.TrimPrefix(d, "./"))
	}
	return out, nil
}

// BuildImports turns the scanned build files into FileImports for the rule
// engine and collects the build notes (ADR-0046 points 4–6). Each edge becomes
// an Import with a PRE-resolved target: a project edge points at
// `<moduldir>/build.gradle.kts`, a coordinate at nothing. A project edge without
// a module directory yields a note instead of an import. A file under
// composition_root yields no note — the rules still see its edges, and the
// composition-root exemption decides there. markers.ignore_symbols drops an
// edge exactly as it drops an import. The notes are sorted by (path, line, form)
// with byte-identical lines once.
func BuildImports(m Model, scan BuildScan) ([]FileImports, []LimitNote) {
	if m.BuildEdges == nil {
		return nil, nil
	}
	idx := newModuleIndex(scan.Modules)
	var files []FileImports
	var notes []LimitNote
	for _, bf := range scan.Files {
		cr := matchesAny(bf.Path, m.CompositionRoot)
		fi := FileImports{Path: bf.Path, Layer: LayerOf(bf.Path, m.Layers)}
		if !cr {
			for _, n := range bf.Notes {
				notes = append(notes, LimitNote{Path: bf.Path, Line: n.Line, Form: n.Form})
			}
		}
		for _, e := range bf.Edges {
			imp, ok := buildImport(e, m.BuildEdges.Modules, idx)
			if !ok {
				if !cr {
					notes = append(notes, LimitNote{Path: bf.Path, Line: e.Line, Form: fmt.Sprintf(buildFormNoModule, e.Project)})
				}
				continue
			}
			if !ignoredSymbol(imp.Symbol, m.IgnoreSymbols) {
				fi.Imports = append(fi.Imports, imp)
			}
		}
		files = append(files, fi)
	}
	return files, sortNotes(notes)
}

// buildImport maps one edge to its pre-resolved import; ok is false for a
// project edge without a module directory.
func buildImport(e BuildEdge, modules map[string]string, idx moduleIndex) (Import, bool) {
	if e.Coordinate != "" {
		return Import{Symbol: e.Coordinate, Line: e.Line, Pre: true}, true
	}
	dir, ok := idx.resolve(e.Project, modules)
	if !ok {
		return Import{}, false
	}
	return Import{Symbol: `project("` + e.Project + `")`, Line: e.Line, Pre: true, Cand: path.Join(dir, "build.gradle.kts")}, true
}

// moduleIndex is the module set with a lookup by last path segment.
type moduleIndex struct {
	set    map[string]bool
	byLast map[string][]string
}

func newModuleIndex(dirs []string) moduleIndex {
	idx := moduleIndex{set: map[string]bool{}, byLast: map[string][]string{}}
	for _, d := range dirs {
		idx.set[d] = true
		last := path.Base(d)
		idx.byLast[last] = append(idx.byLast[last], d)
	}
	return idx
}

// resolve finds the module directory of project path p in three stages, the
// first that hits wins (ADR-0046 point 4): the modules entry; the convention
// `:a:b` → `a/b` if that directory is in the module set; the ONE directory of
// the set whose last segment equals the last segment of p. No hit, or an
// ambiguous third stage, is no module.
func (idx moduleIndex) resolve(p string, modules map[string]string) (string, bool) {
	if d, ok := modules[p]; ok {
		return d, true
	}
	conv := strings.ReplaceAll(strings.TrimPrefix(p, ":"), ":", "/")
	if idx.set[conv] {
		return conv, true
	}
	segs := strings.Split(p, ":")
	if c := idx.byLast[segs[len(segs)-1]]; len(c) == 1 {
		return c[0], true
	}
	return "", false
}

// EvaluateBuild runs the rules over the build files (ADR-0046 point 5): the same
// Evaluate as for sources, on a list of its own so the build files never enter
// the source file index of the multi-root resolution. Byte-identical lines are
// reported once: two dependencies on one line can carry one tech-leak message,
// and the finding of the first declared tech entry stays (SPEC-RULE-001), for
// one entry the one with the smaller symbol. ex covers the findings before that:
// two dependencies of one line differ in the symbol, and only one may be covered.
func EvaluateBuild(m Model, files []FileImports, ex *ExceptionRun) ([]Finding, error) {
	fs, err := Evaluate(m, files)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(fs, func(i, j int) bool { return techEntry(m, fs[i]) < techEntry(m, fs[j]) })
	ex.Cover(fs)
	fs = dedupeFindings(fs)
	sortFindings(fs)
	return fs, nil
}

// techEntry returns the index of the first tech entry that matches the symbol of
// f and builds its message; len(m.Techs) for a finding of another rule.
func techEntry(m Model, f Finding) int {
	for i, t := range m.Techs {
		if f.Rule == "tech-leak" && t.matches(f.Symbol) &&
			(f.Msg == t.leakMsg() || t.ForbidCompositionRoot && f.Msg == t.leakMsg()+forbidSuffix) {
			return i
		}
	}
	return len(m.Techs)
}

// ignoredSymbol is the substring test of markers.ignore_symbols, the same the
// extraction applies to import symbols.
func ignoredSymbol(sym string, ignore []string) bool {
	for _, ig := range ignore {
		if ig != "" && strings.Contains(sym, ig) {
			return true
		}
	}
	return false
}

// sortNotes orders notes by (path, line, form) and drops byte-identical ones.
func sortNotes(ns []LimitNote) []LimitNote {
	sort.Slice(ns, func(i, j int) bool {
		if ns[i].Path != ns[j].Path {
			return ns[i].Path < ns[j].Path
		}
		if ns[i].Line != ns[j].Line {
			return ns[i].Line < ns[j].Line
		}
		return ns[i].Form < ns[j].Form
	})
	out := ns[:0]
	for i, n := range ns {
		if i > 0 && n == ns[i-1] {
			continue
		}
		out = append(out, n)
	}
	return out
}
