package cli

import (
	"io"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// noticeData holds the notices of one run as data. The text form writes them
// capped and with their remedy lines (writeText), the machine-readable forms get
// them complete (list); whether a run shows a notice at all is decided here, for
// all forms alike (ADR-0055 point 5).
type noticeData struct {
	uncovered     []string // empty with coverage: fail: there the files are findings (ADR-0052 point 1)
	limits        []core.LimitNote
	textModel     []core.LimitNote
	strings       []core.LimitNote
	build         []core.LimitNote
	blind         []core.LayerResolution
	scopes        []core.InertPortScope
	acked, unused []core.AckedLayer // unused: acknowledgements without an occasion
	open          []core.InertPortScope
}

func collectNotices(m core.Model, res scanResult, stats []core.LayerResolution) noticeData {
	d := noticeData{
		limits:    core.HeuristicLimits(m, res.files),
		textModel: core.TextModelNotes(res.files, res.textNotes...),
		strings:   core.StringsNotes(m, res.files),
		build:     res.buildNotes,
		blind:     blindLayers(stats),
		scopes:    core.InertPortScopes(m),
	}
	if !m.Coverage {
		d.uncovered = core.UncoveredFiles(m, append(append([]core.FileImports{}, res.files...), res.buildFiles...))
	}
	d.acked, d.unused, d.open = core.PortScopeAcks(m, d.scopes)
	return d
}

// blindLayers returns the layers with symbols when NO symbol of the whole scan
// resolves to a layer, else nothing. A package without imports is normal and
// left out.
func blindLayers(stats []core.LayerResolution) []core.LayerResolution {
	var out []core.LayerResolution
	for _, s := range stats {
		if s.Resolved > 0 {
			return nil
		}
		if s.Symbols > 0 {
			out = append(out, s)
		}
	}
	return out
}

func (d noticeData) writeText(errw io.Writer) {
	writeCoverageNotice(errw, d.uncovered)
	writeLimitNotice(errw, d.limits)
	writeTextModelNotice(errw, d.textModel)
	writeStringsNotice(errw, d.strings)
	writeBuildNotice(errw, d.build)
	writeResolutionNotice(errw, d.blind)
	writePortScopeNotice(errw, d)
}

// list returns the notices in the order of the text form, uncapped.
func (d noticeData) list() []core.Notice {
	var out []core.Notice
	for _, p := range d.uncovered {
		out = append(out, core.Notice{Kind: core.NoticeCoverage, File: p})
	}
	for _, g := range []struct {
		kind  string
		notes []core.LimitNote
	}{
		{core.NoticeHeuristicLimit, d.limits}, {core.NoticeTextModel, d.textModel},
		{core.NoticeStrings, d.strings}, {core.NoticeBuild, d.build},
	} {
		for _, n := range g.notes {
			out = append(out, core.Notice{Kind: g.kind, File: n.Path, Line: n.Line, Form: n.Form})
		}
	}
	for _, s := range d.blind {
		out = append(out, core.Notice{Kind: core.NoticeResolution, Layer: s.Layer, Files: s.Files, Symbols: s.Symbols})
	}
	for _, a := range d.acked {
		globs := make([]string, len(a.Scopes))
		for i, s := range a.Scopes {
			globs[i] = s.Glob
		}
		out = append(out, core.Notice{Kind: core.NoticePortScopeAck, Layer: a.Layer, Reason: oneLine(a.Reason), Globs: globs, Causes: a.Causes})
	}
	for _, s := range d.open {
		out = append(out, core.Notice{Kind: core.NoticePortScope, Glob: s.Glob, Scope: s.Scope, Cause: s.Cause, Layers: s.Layers})
	}
	for _, a := range d.unused {
		out = append(out, core.Notice{Kind: core.NoticePortScopeAckUnused, Layer: a.Layer, Reason: oneLine(a.Reason)})
	}
	return out
}
