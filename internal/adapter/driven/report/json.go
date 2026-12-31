package report

import (
	"bytes"
	"encoding/json"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// schema names the JSON form. A new field, kind or rule name keeps it; a removed
// or renamed field or a changed meaning raises the number (SPEC-CLI-001).
const schema = "a-check-report/1"

// The struct fields below are the key order of the document; every key but
// exceptions is always present.
type jsonReport struct {
	Schema   string        `json:"schema"`
	ExitCode int           `json:"exit_code"`
	Scanned  jsonScanned   `json:"scanned"`
	Summary  jsonSummary   `json:"summary"`
	Findings []jsonFinding `json:"findings"`
	Notices  []any         `json:"notices"`

	Exceptions *jsonExceptionBlock `json:"exceptions,omitempty"`
}

type jsonScanned struct {
	Files                     int `json:"files"`
	Layers                    int `json:"layers"`
	Imports                   int `json:"imports"`
	ResolvedImports           int `json:"resolved_imports"`
	BuildFiles                int `json:"build_files"`
	BuildDependencies         int `json:"build_dependencies"`
	ResolvedBuildDependencies int `json:"resolved_build_dependencies"`
}

type jsonSummary struct {
	Total int         `json:"total"`
	Rules []ruleCount `json:"rules"`
}

type ruleCount struct {
	Rule  string `json:"rule"`
	Count int    `json:"count"`
}

type jsonFinding struct {
	Rule        string `json:"rule"`
	ID          string `json:"id"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	SourceLayer string `json:"source_layer"`
	TargetLayer string `json:"target_layer"`
	Symbol      string `json:"symbol"`
	Pattern     string `json:"pattern"`
	Match       string `json:"match"`
	Message     string `json:"message"`
}

// The notice shapes, one per group of kinds with the same fields.
type (
	fileNotice struct {
		Kind string `json:"kind"`
		File string `json:"file"`
	}
	formNotice struct {
		Kind string `json:"kind"`
		File string `json:"file"`
		Line int    `json:"line"`
		Form string `json:"form"`
	}
	resolutionNotice struct {
		Kind    string `json:"kind"`
		Layer   string `json:"layer"`
		Files   int    `json:"files"`
		Symbols int    `json:"symbols"`
	}
	ackNotice struct {
		Kind   string   `json:"kind"`
		Layer  string   `json:"layer"`
		Reason string   `json:"reason"`
		Globs  []string `json:"globs"`
		Causes []string `json:"causes"`
	}
	scopeNotice struct {
		Kind   string   `json:"kind"`
		Glob   string   `json:"glob"`
		Scope  string   `json:"scope"`
		Cause  string   `json:"cause"`
		Layers []string `json:"layers"`
	}
	ackUnusedNotice struct {
		Kind   string `json:"kind"`
		Layer  string `json:"layer"`
		Reason string `json:"reason"`
	}
)

func (a Adapter) reportJSON(r core.Report) {
	left := open(r)
	doc := jsonReport{
		Schema:   schema,
		ExitCode: exitCode(left),
		Scanned:  jsonScanned(r.Scanned),
		Summary:  jsonSummary{Total: len(left), Rules: countRules(left)},
		Findings: make([]jsonFinding, 0, len(left)),
		Notices:  jsonNotices(r.Notices),

		Exceptions: exceptionBlock(r),
	}
	for _, f := range left {
		doc.Findings = append(doc.Findings, jsonFindingOf(f))
	}
	writef(a.out, "%s", encode(doc, "  "))
}

func jsonFindingOf(f core.Finding) jsonFinding {
	return jsonFinding{Rule: f.Rule, ID: f.ID, File: f.Path, Line: f.Line,
		SourceLayer: f.Source, TargetLayer: f.Target, Symbol: f.Symbol, Pattern: f.Pattern, Match: f.Match, Message: f.Msg}
}

func jsonNotices(ns []core.Notice) []any {
	out := make([]any, 0, len(ns))
	for _, n := range ns {
		out = append(out, jsonNotice(n))
	}
	return out
}

func jsonNotice(n core.Notice) any {
	switch n.Kind {
	case core.NoticeCoverage:
		return fileNotice{n.Kind, n.File}
	case core.NoticeResolution:
		return resolutionNotice{n.Kind, n.Layer, n.Files, n.Symbols}
	case core.NoticePortScopeAck:
		return ackNotice{n.Kind, n.Layer, n.Reason, n.Globs, n.Causes}
	case core.NoticePortScope:
		return scopeNotice{n.Kind, n.Glob, n.Scope, n.Cause, n.Layers}
	case core.NoticePortScopeAckUnused:
		return ackUnusedNotice{n.Kind, n.Layer, n.Reason}
	}
	return formNotice{n.Kind, n.File, n.Line, n.Form}
}

// encode renders v with a line break at the end; `<`, `>` and `&` stay as they
// are, a byte that is no valid UTF-8 becomes U+FFFD. The types above hold only
// strings, numbers and lists, for which the encoder returns no error.
func encode(v any, indent string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	_ = enc.Encode(v)
	return b.String()
}
