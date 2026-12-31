// Package port holds the hexagon's driven ports (ARC-002): pure abstractions
// the composition root wires to concrete adapters. They speak the domain's
// language — referencing core types (Model, FileImports, Finding) — but import
// no adapter and no tech (port-impurity, AC-FA-RULE-004). The ports layer
// declares a {from: ports, to: core} edge in .a-check.yml so the dogfooding
// check permits exactly these core references.
package port

import "github.com/pt9912/a-check/internal/hexagon/core"

// ConfigPort loads and strictly decodes the configuration (ARC-004).
type ConfigPort interface {
	Load(path string) (core.Model, error)
}

// ExtractionPort yields the imports per source file under root (ARC-003).
type ExtractionPort interface {
	Extract(root string, m core.Model) ([]core.FileImports, error)
	// Validate checks the config's language backends against the registry
	// WITHOUT walking any file — the validation-only entry the no-scan
	// --print-graph path uses (SPEC-CLI-002); Extract runs the same check.
	Validate(m core.Model) error
	// Shapes reads the files named in the shapes block and yields their
	// normalized statements plus the normalized literal allow entries
	// (AC-FA-RULE-012); a glob without a file, an excluded match or an
	// unsplittable file is an error (exit 2).
	Shapes(root string, m core.Model) (core.ShapeScan, error)
	// BuildEdges reads the build files the build_edges block names and yields
	// their edges, notes and the module set (AC-FA-EXTRACT-002); without the
	// block it yields nothing. A glob without a file or an unsplittable file is
	// an error (exit 2); an excluded file is skipped.
	BuildEdges(root string, m core.Model) (core.BuildScan, error)
}

// ReportPort renders a report in its form and yields the finding exit code 0/1
// (ARC-005).
type ReportPort interface {
	Report(r core.Report) int
}

// GraphPort renders the config model as a Mermaid flowchart string, PURE (no
// I/O), for the no-scan --print-graph mode (ARC-007, SPEC-CLI-002).
type GraphPort interface {
	Render(m core.Model) string
}
