// Package core is the dependency-free kernel of a-check (ARC-001): the
// architecture model and the rule engine (SPEC-RULE-001). It imports nothing
// outside the standard library — its purity is what `make arch-check`
// (Dogfooding, AC-QA-02) enforces on a-check itself. The driven port interfaces
// (ARC-002) live in the sibling package `port`, which references these domain
// types.
package core

import (
	"regexp"
	"sort"
)

// Import is one extracted import or construct hit with its source line.
type Import struct {
	Symbol string
	Line   int
	// Pre marks a build edge (ADR-0046): its target is resolved by the
	// extraction, not by `resolution`, and Cand holds it — the path
	// `<moduldir>/build.gradle.kts` of a project edge, "" for a coordinate,
	// which points at no layer.
	Pre  bool
	Cand string
}

// ConstructHit is one raw-source-text match of a `constructs` entry: the INDEX
// of the entry in Model.Constructs plus the source line (ADR-0027). It carries
// the index, not the pattern text, so the rule engine decides the zone on the
// entry itself — two entries with the SAME pattern but different zones stay
// distinguishable (a pattern-text lookup would silently pick the first).
type ConstructHit struct {
	Entry int
	Line  int
	Form  string // for an entry with strings: ignore whose file was not masked: why (ADR-0053 point 5); "" otherwise
	Text  string // match: regex — the first match in the matched line, "" when empty or for substring (AC-FA-RULE-011)
}

// Limit is one import line whose SPELLING keeps it from becoming a judged edge,
// with the human-readable form that names the reason (ADR-0031). Form is a fixed
// phrase from a small set, not free text — it is the diagnostic output itself,
// so a drifting wording would drift the CLI contract.
type Limit struct {
	Line int
	Form string
}

// LimitNote is a diagnosed limit with its file — the flattened, scan-wide view
// the CLI prints (ADR-0031).
type LimitNote struct {
	Path string
	Line int
	Form string
}

// FileImports are the imports (and text-pattern hits) extracted from one source
// file, plus the architectural layer the file resolves to.
type FileImports struct {
	Path     string
	Layer    string
	Language string // source-language of this file (drives resolution, ADR-0016)
	Imports  []Import
	// ForbiddenHits are the LAYER-bound `forbidden_constructs` matches feeding
	// port-impurity at role port and forbidden-construct at every other role
	// (AC-FA-RULE-004, AC-FA-RULE-014). Named apart from ConstructHits/Constructs
	// on purpose: those are the ZONE-bound `constructs` block (ADR-0027) — one
	// name for both would blur exactly the distinction this code must keep.
	ForbiddenHits []Import
	// ConstructHits are the scan-wide `constructs` matches feeding construct-leak
	// (AC-FA-RULE-011); empty when no constructs block is configured.
	ConstructHits []ConstructHit
	// Limits are import lines the language backend did NOT extract because their
	// SPELLING falls outside its patterns (ADR-0031) — a relative Python import,
	// a second directive on one line. They are diagnostic only: they never become
	// imports and never reach a rule. The second limit class (extracted but
	// structurally unresolvable) is derived in HeuristicLimits from Imports plus
	// the resolution mode, so the extractor stays free of config knowledge.
	Limits []Limit
	// Declarations are the file's top-level declaration names (Kotlin: fun,
	// val/var, class/object/interface/typealias, ADR-0023). Only a
	// declaration-aware backend fills them (0.18.0: Kotlin); every other backend
	// leaves them nil (no-op). They feed the declaration-aware fixed-root
	// resolution so a top-level symbol whose file ≠ its name (extension function,
	// second class in a file) resolves to the module that really declares it.
	Declarations []string
	// TextNotes are the places the Kotlin text model reads but cannot judge
	// (ADR-0050 point 7): a name split over line breaks, a file the lexer
	// cannot read. Diagnostic only, apart from Limits, whose notice speaks about
	// import lines and stays tree-free.
	TextNotes []Limit
	// Types and Scope are the Kotlin declarations with their supertypes and the
	// file's lookup scope (ADR-0050 points 4–5); filled only with implements.
	Types []TypeDecl
	Scope KotlinScope
}

// ResolutionConfig is how one language's import symbols resolve to layers
// (ADR-0016). Mode "" / "path" leaves the import unchanged (Import = Pfad);
// "fixed-root" strips PackageBase, maps "." to "/" and roots the import;
// "relative" resolves ./-style specifiers against the importing file's
// directory and yields no candidate for bare imports or root escapes
// (ADR-0017 — Roots/PackageBase are rejected for it by the config adapter).
type ResolutionConfig struct {
	Mode         string
	Roots        []string
	PackageBase  string
	Strict       bool     // strict: true — a roots entry without a scanned file below is a finding (AC-FA-RULE-016, ADR-0052)
	TargetByFile bool     // target_by_file: true — the target layer is the layer of the file that carries the candidate (AC-FA-CONF-001, ADR-0054)
	RootsRaw     []string // the roots entries as written, for the root-unmatched message
	RootLines    []int    // the .a-check.yml line of each kept roots entry (parallel to RootsRaw; a null entry is dropped from both)
}

// Layer is a named architectural layer with repo-relative path globs and an
// optional role (domain|app|port|adapter, AC-FA-RULE-006/007) that drives the
// purity rules; a blank role falls back to name inference
// (core/ports/adapters/application), and a layer resolving to no role is only
// edge-checked. Direction (AC-FA-RULE-008, ADR-0036) is an OPTIONAL
// dimension ORTHOGONAL to the role, and its VALUE SET DEPENDS ON THE ROLE:
// inbound|outbound on a port, driving|driven on an adapter — a port does not
// drive, it is used. It governs only port-direction-mismatch, is never inferred
// from the name, and a blank direction opts the layer out.
type Layer struct {
	Name      string
	Globs     []string
	Role      string
	Direction string
	// AckPortScope is the reason with which the layer acknowledges the
	// port-scope notice (AC-FA-CONF-002); empty means not acknowledged. It
	// shapes the notice only — no rule reads it.
	AckPortScope string
}

// Edge is a directed, allowed dependency between layers (from imports to).
type Edge struct {
	From string
	To   string
}

// Tech maps a framework/tech pattern to the path fragment(s) of its owning
// adapter(s) — the symbol is allowed in EVERY listed adapter (AC-FA-RULE-003
// 0.14.0; a scalar config adapter becomes a one-element list). The pattern
// matches an imported symbol as a substring (default) or, when built via
// NewTech with match=="regex", as an unanchored RE2 regexp (ADR-0015). A
// literal Tech (zero match) matches as substring — backward compatible.
// ForbidCompositionRoot switches off ONLY the composition-root exemption of
// tech-leak for this entry (`composition_root: forbid`); the layer-rule
// exemption of the composition root is untouched.
type Tech struct {
	Pattern               string
	Adapters              []string
	ForbidCompositionRoot bool
	ID                    string            // id of the entry's tech-leak findings (AC-FA-CONF-003); empty without one
	match                 func(string) bool // compiled matcher; nil ⇒ substring on Pattern
}

// Construct is a RAW-SOURCE-TEXT pattern that may appear ONLY inside its owning
// zone(s) — the `constructs` block (AC-FA-RULE-011, ADR-0027). It shares the
// scoping mechanic of Tech (zone as path fragment or list, substring default or
// unanchored RE2 via NewConstruct's match=="regex", per-entry composition-root
// exemption) but matches a source LINE instead of an extracted import symbol, so
// it catches constructs that are no import at all (a `dlopen(` call reachable
// through a transitive header). Zones is never empty and Pattern never blank —
// NewConstruct rejects both fail-closed.
type Construct struct {
	Pattern               string
	Zones                 []string
	ForbidCompositionRoot bool
	ID                    string         // id of the entry's construct-leak findings (AC-FA-CONF-003); empty without one
	IgnoreStrings         bool           // strings: ignore — matched against the source with its strings masked (ADR-0053)
	re                    *regexp.Regexp // compiled pattern for match: regex; nil ⇒ substring on Pattern
}

// Model is the resolved architecture model decoded from `.a-check.yml`.
type Model struct {
	Languages       map[string][]string // language -> file globs
	Layers          []Layer
	Edges           []Edge // allowed directed edges
	Allow           []Edge // explicit extra allowed edges
	AdapterSink     string // shared adapter sink (path fragment), optional
	Techs           []Tech
	Constructs      []Construct                 // raw-text zone monopolies (AC-FA-RULE-011)
	CompositionRoot []string                    // globs, exempt from layering (+ tech-/construct-leak per entry, AC-FA-RULE-003/011)
	Forbidden       map[string][]string         // layer name -> forbidden text patterns, at every role (AC-FA-RULE-014)
	AllowedImports  map[string][]AllowEntry     // layer name -> allowed foreign imports (AC-FA-RULE-014, ADR-0049)
	IgnoreSymbols   []string                    // heuristic-boundary allowlist (markers)
	Resolution      map[string]ResolutionConfig // language -> import resolution (ADR-0016)
	Exclude         []string                    // file globs removed from the scan before extraction (ADR-0018)
	Shapes          []Shape                     // per-file statement allowlists (AC-FA-RULE-012, ADR-0041)
	BuildEdges      *BuildEdges                 // edges from build files (AC-FA-EXTRACT-002, ADR-0046); nil without the block
	Cycles          bool                        // cycles: fail — the rule cycle is on (AC-FA-RULE-013, ADR-0048)
	Coverage        bool                        // coverage: fail — the rule layer-unassigned is on, the coverage notice off (AC-FA-RULE-016, ADR-0052)
	QualifiedNames  bool                        // qualified_names: [kotlin] — names without import are edges (AC-FA-EXTRACT-003, ADR-0050)
	Implements      []ImplementsEntry           // where implemented interfaces may come from (AC-FA-RULE-015, ADR-0050)
	RuleIDs         []RuleID                    // ids per finding, first match wins (AC-FA-CONF-003, ADR-0055)
	Exceptions      []Exception                 // time-limited exceptions (AC-FA-CONF-004, ADR-0056)
}

// TechMatches reports whether any tech pattern matches sym — the test a
// qualified name passes besides the package_base prefix (ADR-0050 point 2).
func (m Model) TechMatches(sym string) bool {
	for _, t := range m.Techs {
		if t.matches(sym) {
			return true
		}
	}
	return false
}

// TextModelNotes flattens the Kotlin text-model places of all files — plus the
// extra places the rule implements derives from the type index — into the
// notice order: path, line, form; byte-equal entries once (SPEC-CLI-001).
func TextModelNotes(files []FileImports, extra ...LimitNote) []LimitNote {
	out := append([]LimitNote(nil), extra...)
	for _, f := range files {
		for _, n := range f.TextNotes {
			out = append(out, LimitNote{Path: f.Path, Line: n.Line, Form: n.Form})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Form < out[j].Form
	})
	var uniq []LimitNote
	for i, n := range out {
		if i == 0 || n != out[i-1] {
			uniq = append(uniq, n)
		}
	}
	return uniq
}

// Finding is one rule violation. Its fields, in this order, define the TOTAL
// sort order (SPEC-DET-001): one file line can carry several findings of the
// SAME rule (two constructs or two forbidden_constructs patterns matching one
// line), and the later keys order them independently of the input (AC-QA-01). The rule fills the fields after Msg where it determines
// them and leaves them empty otherwise; no output code derives them
// (ADR-0055 point 1, field table of SPEC-RULE-001).
type Finding struct {
	Path    string
	Line    int
	Rule    string
	Msg     string
	ID      string // id of the entry behind the finding, else of the first matching rule_ids entry
	Source  string // layer of the file at Path
	Target  string // layer the reported dependency points at
	Symbol  string // import symbol, or the full name of an implemented interface
	Pattern string // tech, constructs or forbidden_constructs pattern, or the unused allow entry
	Match   string // text a constructs regex hit, raw and uncut
	// Exception is the id of the exceptions entry that covers the finding, empty for
	// an open one. It sorts right after Msg: open before covered (SPEC-DET-001).
	Exception string
}
