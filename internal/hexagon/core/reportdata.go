package core

// This file holds the data of one report (AC-FA-CLI-005, ADR-0055 points 5–8):
// everything a rendering needs, so that no output code reads the scan again.

// The report forms of --format.
const (
	FormatText  = "text"
	FormatJSON  = "json"
	FormatJUnit = "junit"
)

// Report is what the reporting adapter renders. Notices are the complete list of
// what the text form shows on stderr; the text form itself ignores Scanned and
// Notices, its notices are written by the composition root.
type Report struct {
	Format   string
	IDs      bool // the configuration carries a rule id: every finding line ends in the suffix
	Findings []Finding // all, a covered one names its exception
	Scanned  Scanned
	Notices  []Notice

	Exceptions *ExceptionReport // nil without the block
}

// Scanned is the checked amount (SPEC-CLI-001). Imports counts like the
// resolution diagnosis: files in a layer, outside composition_root.
type Scanned struct {
	Files                     int
	Layers                    int
	Imports                   int
	ResolvedImports           int
	BuildFiles                int
	BuildDependencies         int
	ResolvedBuildDependencies int
}

// The kinds of a Notice; each fills the fields SPEC-CLI-001 lists for it.
const (
	NoticeCoverage           = "coverage"
	NoticeHeuristicLimit     = "heuristic-limit"
	NoticeTextModel          = "text-model"
	NoticeStrings            = "strings"
	NoticeBuild              = "build"
	NoticeResolution         = "resolution"
	NoticePortScopeAck       = "port-scope-ack"
	NoticePortScope          = "port-scope"
	NoticePortScopeAckUnused = "port-scope-ack-unused"
)

// Notice is one entry of the notices list.
type Notice struct {
	Kind    string
	File    string
	Line    int
	Form    string
	Layer   string
	Files   int
	Symbols int
	Reason  string
	Globs   []string
	Causes  []string
	Glob    string
	Scope   string
	Cause   string
	Layers  []string
}

// ScannedOf counts the checked amount. stats are the LayerResolutions of files.
// A build dependency arrives with its target resolved (BuildImports), so it is
// counted by that target and not by the resolution diagnosis.
func ScannedOf(m Model, files, buildFiles []FileImports, stats []LayerResolution) Scanned {
	s := Scanned{Files: len(files), Layers: len(m.Layers), BuildFiles: len(buildFiles)}
	for _, st := range stats {
		s.Imports += st.Symbols
		s.ResolvedImports += st.Resolved
	}
	idx := newFileIndex(nil)
	for _, f := range buildFiles {
		if f.Layer == "" || matchesAny(f.Path, m.CompositionRoot) {
			continue
		}
		for _, imp := range f.Imports {
			s.BuildDependencies++
			if l, _, err := importTarget(m, f, imp, idx); err == nil && l != "" {
				s.ResolvedBuildDependencies++
			}
		}
	}
	return s
}
