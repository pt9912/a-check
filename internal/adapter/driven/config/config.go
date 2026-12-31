// Package config is the configuration adapter (ARC-004): it strictly decodes
// `.a-check.yml` into the core model (SPEC-CONF-001). Unknown keys and type
// errors are fail-closed (the caller maps the error to exit code 2).
package config

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/pt9912/a-check/internal/hexagon/core"
	"github.com/pt9912/a-check/internal/hexagon/port"
	"gopkg.in/yaml.v3"
)

type yamlEdge struct {
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Reason string `yaml:"reason"`
}

type yamlTech struct {
	Pattern         string    `yaml:"pattern"`
	Adapter         yaml.Node `yaml:"adapter"`          // scalar OR list (AC-FA-RULE-003 0.14.0)
	Match           string    `yaml:"match"`            // "substring" (default) or "regex" (ADR-0015)
	CompositionRoot string    `yaml:"composition_root"` // "allow" (default) or "forbid" (AC-FA-RULE-003 0.14.0)
	ID              yaml.Node `yaml:"id"`               // rule id (AC-FA-CONF-003); raw, see decodeID
}

// yamlConstruct is one `constructs` entry (AC-FA-RULE-011, ADR-0027): the same
// shape as yamlTech — `adapter` is the ZONE (scalar or list) — but the pattern
// matches raw source text instead of an import symbol.
type yamlConstruct struct {
	Pattern         string    `yaml:"pattern"`
	Adapter         yaml.Node `yaml:"adapter"`          // scalar OR list: the allowed zone(s)
	Match           string    `yaml:"match"`            // "substring" (default) or "regex"
	CompositionRoot string    `yaml:"composition_root"` // "allow" (default) or "forbid"
	Strings         string    `yaml:"strings"`          // "match" (default) or "ignore" (ADR-0053)
	ID              yaml.Node `yaml:"id"`               // rule id (AC-FA-CONF-003); raw, see decodeID
}

// yamlShape is one `shapes` entry (AC-FA-RULE-012, ADR-0041). allow entries are
// raw nodes: each is a string (literal) or an object {pattern, match} — the
// object form is decoded strictly by hand, because KnownFields does not reach
// into yaml.Node.Decode.
type yamlShape struct {
	Files   []string    `yaml:"files"`
	Dialect string      `yaml:"dialect"`
	Mode    string      `yaml:"mode"`
	Allow   []yaml.Node `yaml:"allow"`
	Unused  string      `yaml:"unused"`
	Expect  string      `yaml:"expect"`
	ID      yaml.Node   `yaml:"id"` // rule id (AC-FA-CONF-003); raw, see decodeID
}

// yamlBuildEdges is the build_edges block (AC-FA-EXTRACT-002, ADR-0046). Unknown
// keys fail through KnownFields, which reaches nested structs.
type yamlBuildEdges struct {
	Dialect              string            `yaml:"dialect"`
	Files                []string          `yaml:"files"`
	Modules              map[string]string `yaml:"modules"`
	IgnoreConfigurations []string          `yaml:"ignore_configurations"`
}

type yamlMarkers struct {
	IgnoreSymbols []string `yaml:"ignore_symbols"`
}

// yamlResolution is one language's import-resolution config (ADR-0016).
type yamlResolution struct {
	Mode         string    `yaml:"mode"`
	Roots        yamlRoots `yaml:"roots"`
	PackageBase  string    `yaml:"package_base"`
	Strict       yaml.Node `yaml:"strict"`         // root-unmatched (ADR-0052); roh, damit nur ein unzitiertes true oder false gilt
	TargetByFile yaml.Node `yaml:"target_by_file"` // Zielschicht aus der Datei (ADR-0054); roh wie strict
}

// yamlRoots decodes roots like a []string — same errors, a null entry dropped
// as yaml.v3 drops it — and keeps the line of each kept entry, parallel to the
// values, for the finding root-unmatched (ADR-0052 point 2).
type yamlRoots struct {
	vals  []string
	lines []int
}

func (r *yamlRoots) UnmarshalYAML(n *yaml.Node) error {
	var whole []string
	if err := n.Decode(&whole); err != nil {
		return err
	}
	for _, c := range n.Content {
		if c.ShortTag() == "!!null" { // also an alias to null: ShortTag follows it
			continue
		}
		var s string
		if err := c.Decode(&s); err != nil {
			return err
		}
		r.vals = append(r.vals, s)
		r.lines = append(r.lines, c.Line)
	}
	return nil
}

// yamlLayer is the object form of a layers entry (`{globs, role, direction}`,
// AC-FA-RULE-006/008); the glob-list short form is decoded separately (see
// decodeLayer). direction is optional and orthogonal to role.
type yamlLayer struct {
	Globs     []string `yaml:"globs"`
	Role      string   `yaml:"role"`
	Direction string   `yaml:"direction"`
	// Acknowledge is decoded raw: the strict shape (a mapping with exactly the
	// key port-scope and a string reason) is checked by hand, see decodeAcknowledge.
	Acknowledge yaml.Node `yaml:"acknowledge"`
}

type yamlConfig struct {
	Version         int                       `yaml:"version"`
	Languages       map[string][]string       `yaml:"languages"`
	Layers          yaml.Node                 `yaml:"layers"` // rohe Mapping-Node: erhält die Deklarationsreihenfolge (ADR-0013 Tie-Break, slice-038)
	Edges           []yamlEdge                `yaml:"edges"`
	AdapterSink     string                    `yaml:"adapter_sink"`
	Tech            []yamlTech                `yaml:"tech"`
	Constructs      []yamlConstruct           `yaml:"constructs"` // Roh-Text-Monopol (ADR-0027)
	CompositionRoot []string                  `yaml:"composition_root"`
	Allow           []yamlEdge                `yaml:"allow"`
	Markers         *yamlMarkers              `yaml:"markers"`
	Forbidden       map[string][]string       `yaml:"forbidden_constructs"`
	Resolution      map[string]yamlResolution `yaml:"resolution"`
	Exclude         []string                  `yaml:"exclude"`         // Scan-Scope (ADR-0018)
	Shapes          []yamlShape               `yaml:"shapes"`          // Sollform je Datei (ADR-0041)
	BuildEdges      *yamlBuildEdges           `yaml:"build_edges"`     // Kanten aus Build-Dateien (ADR-0046)
	AllowedImports  map[string][]yaml.Node    `yaml:"allowed_imports"` // erlaubte fremde Importe je Schicht (ADR-0049)
	Cycles          yaml.Node                 `yaml:"cycles"`          // Zyklen zwischen Schichten (ADR-0048); roh, damit leer und null von fehlend unterscheidbar sind
	Coverage        yaml.Node                 `yaml:"coverage"`        // Abdeckung als Befund (ADR-0052); roh wie cycles
	QualifiedNames  yaml.Node                 `yaml:"qualified_names"` // voll qualifizierte Namen als Kanten (ADR-0050); roh wie cycles
	Implements      yaml.Node                 `yaml:"implements"`      // Herkunft implementierter Schnittstellen (ADR-0050); roh, damit eine leere Liste ein Fehler ist
	RuleIDs         yaml.Node                 `yaml:"rule_ids"`        // Kennungen je Befund (ADR-0055); roh, damit leer und null ein Fehler sind
	Exceptions      yaml.Node                 `yaml:"exceptions"`      // befristete Ausnahmen (ADR-0056); roh wie rule_ids
}

// decodeImplementsEntry decodes one implements entry strictly by hand —
// yaml.Node.Decode does not inherit KnownFields: an object with exactly the two
// string keys iface_layer and impl_layer.
func decodeImplementsEntry(c *yaml.Node) (core.ImplementsEntry, error) {
	if c.Kind != yaml.MappingNode {
		return core.ImplementsEntry{}, fmt.Errorf("erwartet ein Objekt {iface_layer, impl_layer}")
	}
	vals := map[string]string{}
	for i := 0; i+1 < len(c.Content); i += 2 {
		k, v := c.Content[i].Value, c.Content[i+1]
		if k != "iface_layer" && k != "impl_layer" {
			return core.ImplementsEntry{}, fmt.Errorf("unbekannter Schlüssel %q", k)
		}
		if _, dup := vals[k]; dup {
			return core.ImplementsEntry{}, fmt.Errorf("doppelter Schlüssel %q", k)
		}
		if v.Kind != yaml.ScalarNode || v.Tag != "!!str" || v.Value == "" {
			return core.ImplementsEntry{}, fmt.Errorf("%s muss ein nicht leerer String sein", k)
		}
		vals[k] = v.Value
	}
	if vals["iface_layer"] == "" || vals["impl_layer"] == "" {
		return core.ImplementsEntry{}, fmt.Errorf("iface_layer und impl_layer sind Pflicht")
	}
	return core.ImplementsEntry{IfaceLayer: vals["iface_layer"], ImplLayer: vals["impl_layer"]}, nil
}

// decodeID reads the optional id of a tech, constructs or shapes entry
// (AC-FA-CONF-003): an absent key is no id, a present one must be valid — the
// raw node tells an empty or null value from an absent key.
func decodeID(n yaml.Node) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	return idValue(&n)
}

func idValue(n *yaml.Node) (string, error) {
	if n.Kind == yaml.AliasNode {
		return "", fmt.Errorf("id: der YAML-Alias *%s zählt nicht als Wert, den String ausschreiben", n.Value)
	}
	if n.Kind != yaml.ScalarNode || n.Tag != "!!str" || !core.ValidID(n.Value) {
		return "", fmt.Errorf("id %q ungültig (String der Form [A-Za-z0-9][A-Za-z0-9._:/-]*)", n.Value)
	}
	return n.Value, nil
}

// decodeRuleIDs reads rule_ids (AC-FA-CONF-003, ADR-0055 point 3): a non-empty
// list of objects; the values are checked against layers and rules in the core.
func decodeRuleIDs(m *core.Model, n yaml.Node, path string) error {
	if n.Kind == 0 {
		return nil
	}
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return fmt.Errorf("%s: rule_ids: erwartet eine nicht leere Liste von {from, to, rule, id}", path)
	}
	var entries []core.RuleID
	for i, c := range n.Content {
		e, err := decodeRuleID(c)
		if err != nil {
			return fmt.Errorf("%s: rule_ids[%d]: %w", path, i, err)
		}
		entries = append(entries, e)
	}
	if err := core.CheckRuleIDs(entries, *m); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.RuleIDs = entries
	return nil
}

// ruleIDValue reads one value of a rule_ids entry: id in its own form, the
// other keys as a non-empty string; an alias is no value.
func ruleIDValue(key string, v *yaml.Node) (string, error) {
	switch {
	case key == "id":
		return idValue(v)
	case v.Kind == yaml.AliasNode:
		return "", fmt.Errorf("%s: der YAML-Alias *%s zählt nicht als Wert, den String ausschreiben", key, v.Value)
	case v.Kind != yaml.ScalarNode || v.Tag != "!!str" || v.Value == "":
		return "", fmt.Errorf("%s muss ein nicht leerer String sein", key)
	}
	return v.Value, nil
}

// decodeRuleID decodes one rule_ids entry strictly by hand, like
// decodeImplementsEntry: yaml.Node.Decode does not inherit KnownFields.
func decodeRuleID(c *yaml.Node) (core.RuleID, error) {
	var e core.RuleID
	if c.Kind != yaml.MappingNode {
		return e, fmt.Errorf("erwartet ein Objekt {from, to, rule, id}")
	}
	fields := map[string]*string{"from": &e.From, "to": &e.To, "rule": &e.Rule, "id": &e.ID}
	for i := 0; i+1 < len(c.Content); i += 2 {
		k, v := c.Content[i].Value, c.Content[i+1]
		dst, known := fields[k]
		switch {
		case !known:
			return e, fmt.Errorf("unbekannter Schlüssel %q", k)
		case *dst != "":
			return e, fmt.Errorf("doppelter Schlüssel %q", k)
		}
		val, err := ruleIDValue(k, v)
		if err != nil {
			return e, err
		}
		*dst = val
	}
	if e.ID == "" {
		return e, fmt.Errorf("id fehlt")
	}
	if e.From == "" && e.To == "" && e.Rule == "" {
		return e, fmt.Errorf("mindestens eines von from, to, rule fehlt")
	}
	return e, nil
}

// Adapter implements port.ConfigPort.
type Adapter struct{}

// New returns a configuration adapter.
func New() port.ConfigPort { return Adapter{} }

// Load reads and strictly decodes the config at path.
func (Adapter) Load(path string) (core.Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return core.Model{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // fail-closed on unknown keys (SPEC-CONF-001)
	var yc yamlConfig
	if err := dec.Decode(&yc); err != nil {
		return core.Model{}, fmt.Errorf("%s: %w", path, err)
	}
	if yc.Version != 1 {
		return core.Model{}, fmt.Errorf("%s: 'version: 1' erforderlich", path)
	}
	if len(yc.Languages) == 0 || yc.Layers.Kind == 0 || len(yc.Edges) == 0 {
		return core.Model{}, fmt.Errorf("%s: Pflichtblöcke 'languages', 'layers', 'edges' erforderlich", path)
	}

	m := core.Model{
		Languages:       yc.Languages,
		AdapterSink:     yc.AdapterSink,
		CompositionRoot: yc.CompositionRoot,
		Forbidden:       yc.Forbidden,
	}
	layers, lerr := decodeLayers(yc.Layers, path)
	if lerr != nil {
		return core.Model{}, lerr
	}
	m.Layers = layers
	for _, e := range yc.Edges {
		m.Edges = append(m.Edges, core.Edge{From: e.From, To: e.To})
	}
	for _, e := range yc.Allow {
		m.Allow = append(m.Allow, core.Edge{From: e.From, To: e.To})
	}
	if berr := decodeOptionalBlocks(&m, yc, path); berr != nil {
		return core.Model{}, berr
	}
	return m, nil
}

// decodeOptionalBlocks decodes and validates everything past the mandatory
// blocks. It lives apart from Load for one reason: Load's branch count sits at
// the lint profile's ceiling (ADR-0005), and each new fail-closed validation adds
// one. Splitting on the mandatory/optional seam keeps the next one from forcing a
// suppression — which the Hard Rules forbid anyway (AGENTS §3.2).
func decodeOptionalBlocks(m *core.Model, yc yamlConfig, path string) error {
	if ferr := validateForbidden(yc.Forbidden, m.Layers, path); ferr != nil {
		return ferr
	}
	techs, terr := decodeTechs(yc.Tech, path)
	if terr != nil {
		return terr
	}
	m.Techs = techs
	constructs, cerr := decodeConstructs(yc.Constructs, path)
	if cerr != nil {
		return cerr
	}
	m.Constructs = constructs
	if eerr := validateExclude(yc.Exclude, path); eerr != nil {
		return eerr
	}
	m.Exclude = yc.Exclude
	if yc.Markers != nil {
		m.IgnoreSymbols = yc.Markers.IgnoreSymbols
	}
	res, rerr := decodeResolution(yc.Resolution, yc.Languages, path)
	if rerr != nil {
		return rerr
	}
	m.Resolution = res
	shapes, serr := decodeShapes(yc.Shapes, path)
	if serr != nil {
		return serr
	}
	m.Shapes = shapes
	if aerr := decodeAllowedImports(m, yc.AllowedImports, path); aerr != nil {
		return aerr
	}
	if serr := decodeSwitches(m, yc, path); serr != nil {
		return serr
	}
	if yc.BuildEdges != nil {
		be := yc.BuildEdges
		b, err := core.NewBuildEdges(be.Dialect, be.Files, be.Modules, be.IgnoreConfigurations)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		m.BuildEdges = b
	}
	return nil
}

// decodeSwitches reads the top-level switches cycles (ADR-0048) and
// qualified_names (ADR-0050), implements, rule_ids and exceptions — apart from decodeOptionalBlocks for the same
// reason that one is apart from Load: the lint profile's branch ceiling.
func decodeSwitches(m *core.Model, yc yamlConfig, path string) error {
	if yc.Cycles.Kind != 0 {
		if yc.Cycles.Kind != yaml.ScalarNode || yc.Cycles.Tag != "!!str" || yc.Cycles.Value != "fail" {
			return fmt.Errorf("%s: cycles: ungültiger Wert %q (fail)", path, yc.Cycles.Value)
		}
		m.Cycles = true
	}
	if yc.Coverage.Kind != 0 {
		if yc.Coverage.Kind != yaml.ScalarNode || yc.Coverage.Tag != "!!str" || yc.Coverage.Value != "fail" {
			return fmt.Errorf("%s: coverage: ungültiger Wert %q (fail)", path, yc.Coverage.Value)
		}
		m.Coverage = true
	}
	qn, err := decodeQualifiedNames(yc.QualifiedNames, yc.Languages, path)
	if err != nil {
		return err
	}
	m.QualifiedNames = qn
	if err := decodeImplements(m, yc.Implements, yc.Languages, path); err != nil {
		return err
	}
	if err := decodeRuleIDs(m, yc.RuleIDs, path); err != nil {
		return err
	}
	return decodeExceptions(m, yc.Exceptions, path)
}

// decodeImplements reads implements (AC-FA-RULE-015, ADR-0050 point 6): a
// non-empty list of entries with exactly iface_layer and impl_layer, each a
// layer name or the effective role of a layer, and Kotlin must be scanned.
func decodeImplements(m *core.Model, n yaml.Node, langs map[string][]string, path string) error {
	if n.Kind == 0 {
		return nil
	}
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return fmt.Errorf("%s: implements: erwartet eine nicht leere Liste von {iface_layer, impl_layer}", path)
	}
	if _, ok := langs["kotlin"]; !ok {
		return fmt.Errorf("%s: implements: kotlin wird nicht gescannt (languages)", path)
	}
	var entries []core.ImplementsEntry
	for i, c := range n.Content {
		e, err := decodeImplementsEntry(c)
		if err != nil {
			return fmt.Errorf("%s: implements[%d]: %w", path, i, err)
		}
		entries = append(entries, e)
	}
	if err := core.NewImplements(entries, *m); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.Implements = entries
	return nil
}

// decodeQualifiedNames reads qualified_names (AC-FA-EXTRACT-003, ADR-0050): a
// non-empty list from the closed set {kotlin}, and Kotlin must be scanned — a
// switch that can never read a file is an error, not a silent no-op. An absent
// key is false.
func decodeQualifiedNames(n yaml.Node, langs map[string][]string, path string) (bool, error) {
	if n.Kind == 0 {
		return false, nil
	}
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return false, fmt.Errorf("%s: qualified_names: erwartet eine nicht leere Liste von Sprachen (kotlin)", path)
	}
	for _, c := range n.Content {
		if c.Kind != yaml.ScalarNode || c.Value != "kotlin" {
			return false, fmt.Errorf("%s: qualified_names: Sprache %q nicht unterstützt (kotlin)", path, c.Value)
		}
	}
	if _, ok := langs["kotlin"]; !ok {
		return false, fmt.Errorf("%s: qualified_names: kotlin wird nicht gescannt (languages)", path)
	}
	return true, nil
}

// decodeShapes builds the shapes list (AC-FA-RULE-012): keys, values and regex
// are checked here and in core.NewShape; dialect membership and the
// parseability of literal entries are the extraction's part (its Validate),
// because only it knows the dialects (ADR-0041 point 9). Entries are checked in
// declaration order, so the first error is always the same one (SPEC-DET-001).
func decodeShapes(entries []yamlShape, path string) ([]core.Shape, error) {
	var out []core.Shape
	for i, s := range entries {
		allow, aerr := decodeShapeAllow(s.Allow, i, path)
		if aerr != nil {
			return nil, aerr
		}
		if s.Expect != "" {
			if err := core.InsideRoot("expect", s.Expect); err != nil {
				return nil, fmt.Errorf("%s: shapes[%d]: %w", path, i, err)
			}
		}
		sh, err := core.NewShape(s.Files, s.Dialect, s.Mode, allow, s.Unused, s.Expect)
		if err != nil {
			return nil, fmt.Errorf("%s: shapes[%d]: %w", path, i, err)
		}
		if sh.ID, err = decodeID(s.ID); err != nil {
			return nil, fmt.Errorf("%s: shapes[%d]: %w", path, i, err)
		}
		out = append(out, sh)
	}
	return out, nil
}

// decodeShapeAllow reads the allow list: a scalar is a literal entry, a mapping
// is {pattern, match} with no other key. The node line is kept for the
// shape-unused location.
func decodeShapeAllow(nodes []yaml.Node, entry int, path string) ([]core.ShapeAllowSpec, error) {
	out := make([]core.ShapeAllowSpec, 0, len(nodes))
	for _, n := range nodes {
		switch n.Kind {
		case yaml.ScalarNode:
			out = append(out, core.ShapeAllowSpec{Pattern: n.Value, Line: n.Line})
		case yaml.MappingNode:
			spec, err := decodeShapeAllowObject(n)
			if err != nil {
				return nil, fmt.Errorf("%s: shapes[%d]: allow: %w", path, entry, err)
			}
			out = append(out, spec)
		default:
			return nil, fmt.Errorf("%s: shapes[%d]: allow-Eintrag muss String oder {pattern, match} sein", path, entry)
		}
	}
	return out, nil
}

func decodeShapeAllowObject(n yaml.Node) (core.ShapeAllowSpec, error) {
	spec := core.ShapeAllowSpec{Line: n.Line}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		if v.Kind != yaml.ScalarNode {
			return spec, fmt.Errorf("%q muss ein String sein", k)
		}
		switch k {
		case "pattern":
			spec.Pattern = v.Value
		case "match":
			spec.Match = v.Value
		default:
			return spec, fmt.Errorf("unbekannter Schlüssel %q", k)
		}
	}
	return spec, nil
}

// forbiddenHint names the sibling block in every message. constructs is the
// COUNTERPART, not a replacement (ADR-0033): it scopes by zone and scan-wide,
// forbidden_constructs by layer. Saying "use constructs instead" would send a
// consumer who wants a per-layer blacklist down a dead end, because expressing
// that with constructs means enumerating every OTHER zone and maintaining that
// list forever.
const forbiddenHint = "; das zonen-gebundene Gegenstueck ist constructs (nicht deckungsgleich: es " +
	"erlaubt ein Muster NUR in seinen Zonen, scan-weit)"

// validateForbidden fails closed on every forbidden_constructs entry that can
// never report (ADR-0033, SPEC-CONF-001): an unknown layer, an empty pattern, an
// empty list — the same false-green class that languages, tech.adapter and
// constructs reject loudly.
//
// Every role is evaluated (AC-FA-RULE-014, ADR-0049): the finding is
// port-impurity at role port and forbidden-construct elsewhere, so the role is
// no load-time condition.
//
// Layer keys are checked in sorted order so a config with two errors always
// reports the same one first (SPEC-DET-001).
func validateForbidden(fc map[string][]string, layers []core.Layer, path string) error {
	names := make([]string, 0, len(fc))
	for n := range fc {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, ok := layerNamed(name, layers); !ok {
			return fmt.Errorf("%s: forbidden_constructs[%q]: unbekannte Schicht — kein Eintrag in layers%s", path, name, forbiddenHint)
		}
		if len(fc[name]) == 0 {
			return fmt.Errorf("%s: forbidden_constructs[%q]: leere Musterliste unzulaessig (sie wuerde nie melden)", path, name)
		}
		for _, p := range fc[name] {
			if p == "" {
				return fmt.Errorf("%s: forbidden_constructs[%q]: leeres Muster unzulaessig (es wuerde nie melden)", path, name)
			}
		}
	}
	return nil
}

// layerNamed finds a decoded layer by name.
func layerNamed(name string, layers []core.Layer) (core.Layer, bool) {
	for _, l := range layers {
		if l.Name == name {
			return l, true
		}
	}
	return core.Layer{}, false
}

// roleLabel spells a layer role for a message. A layer that resolves to NO role
// (neither explicit nor inferable from its name) would render as an empty pair of
// quotes, which reads like a bug rather than the actual situation.
func roleLabel(role string) string {
	if role == "" {
		return "keine (weder role: gesetzt noch aus dem Namen ableitbar)"
	}
	return role
}

// decodeTechs builds the tech list: adapter scalar/list decode plus NewTech
// validation (match, composition_root, empty list — AC-FA-RULE-003 0.14.0).
func decodeTechs(entries []yamlTech, path string) ([]core.Tech, error) {
	var out []core.Tech
	for _, t := range entries {
		adapters, aerr := decodeZoneList(t.Adapter, "tech-Muster", t.Pattern, path)
		if aerr != nil {
			return nil, aerr
		}
		tech, terr := core.NewTech(t.Pattern, adapters, t.Match, t.CompositionRoot)
		if terr != nil {
			return nil, fmt.Errorf("%s: %w", path, terr)
		}
		id, err := decodeID(t.ID)
		if err != nil {
			return nil, fmt.Errorf("%s: tech-Muster %q: %w", path, t.Pattern, err)
		}
		tech.ID = id
		out = append(out, tech)
	}
	return out, nil
}

// decodeConstructs builds the raw-text construct list (AC-FA-RULE-011): same
// zone decode as tech, then core.NewConstruct validates pattern/zone/match/
// composition_root fail-closed (exit 2). A missing block yields nil — no rule.
func decodeConstructs(entries []yamlConstruct, path string) ([]core.Construct, error) {
	var out []core.Construct
	for _, c := range entries {
		zones, zerr := decodeZoneList(c.Adapter, "constructs-Muster", c.Pattern, path)
		if zerr != nil {
			return nil, zerr
		}
		con, cerr := core.NewConstruct(c.Pattern, zones, c.Match, c.CompositionRoot)
		if cerr != nil {
			return nil, fmt.Errorf("%s: %w", path, cerr)
		}
		ignore, serr := core.ParseStrings(c.Pattern, c.Strings)
		if serr != nil {
			return nil, fmt.Errorf("%s: %w", path, serr)
		}
		con.IgnoreStrings = ignore
		id, err := decodeID(c.ID)
		if err != nil {
			return nil, fmt.Errorf("%s: constructs-Muster %q: %w", path, c.Pattern, err)
		}
		con.ID = id
		out = append(out, con)
	}
	return out, nil
}

// decodeZoneList reads a tech/constructs entry's `adapter` as a scalar or a
// string list (AC-FA-RULE-003 0.14.0, AC-FA-RULE-011). A non-empty scalar becomes
// a one-element list — byte-identical to the pre-list behavior. An ABSENT or
// EMPTY adapter (also `null`) fails closed (exit 2): in the pre-0.14.0 code it
// was a silent never-leak dead entry (`strings.Contains(path, "")` is always
// true, so the pattern never reported) — a false-green trap, not a behavior worth
// preserving (Review-R1 B1; same ethos line as the empty resolution root).
// A YAML alias is dereferenced first (yaml.Node fields keep Kind==AliasNode).
// kind names the block in the message ("tech-Muster"/"constructs-Muster"); both
// share the mechanic, so they share the decode.
func decodeZoneList(node yaml.Node, kind, pattern, path string) ([]string, error) {
	if node.Kind == yaml.AliasNode && node.Alias != nil {
		node = *node.Alias
	}
	switch node.Kind {
	case 0:
		return nil, fmt.Errorf("%s: %s %q: adapter fehlt (Pfad oder Pfad-Liste erforderlich)", path, kind, pattern)
	case yaml.ScalarNode:
		var s string
		if err := node.Decode(&s); err != nil {
			return nil, fmt.Errorf("%s: %s %q: adapter: %w", path, kind, pattern, err)
		}
		if s == "" {
			return nil, fmt.Errorf("%s: %s %q: leerer adapter unzulässig (war ein stiller Never-Leak-Eintrag)", path, kind, pattern)
		}
		return []string{s}, nil
	case yaml.SequenceNode:
		var list []string
		if err := node.Decode(&list); err != nil {
			return nil, fmt.Errorf("%s: %s %q: adapter: %w", path, kind, pattern, err)
		}
		if len(list) == 0 {
			return nil, fmt.Errorf("%s: %s %q: leere adapter-Liste unzulässig", path, kind, pattern)
		}
		for _, a := range list {
			if a == "" {
				return nil, fmt.Errorf("%s: %s %q: leerer adapter-Listen-Eintrag unzulässig", path, kind, pattern)
			}
		}
		return list, nil
	default:
		return nil, fmt.Errorf("%s: %s %q: adapter muss Pfad oder Pfad-Liste sein", path, kind, pattern)
	}
}

// validateExclude rejects empty exclude globs (the invalid case of the
// otherwise total glob engine — a silent match-nothing entry, ADR-0018).
func validateExclude(globs []string, path string) error {
	for _, g := range globs {
		if g == "" {
			return fmt.Errorf("%s: exclude: leerer Glob unzulässig", path)
		}
	}
	return nil
}

// decodeResolution maps the resolution block to the core model (ADR-0016),
// validating each entry (see resolutionEntry). A blank block yields nil.
func decodeResolution(res map[string]yamlResolution, langs map[string][]string, path string) (map[string]core.ResolutionConfig, error) {
	if len(res) == 0 {
		return nil, nil
	}
	out := make(map[string]core.ResolutionConfig, len(res))
	for _, lang := range sortedKeys(res) {
		cfg, err := resolutionEntry(lang, res[lang], langs, path)
		if err != nil {
			return nil, err
		}
		out[lang] = cfg
	}
	return out, nil
}

// resolutionEntry validates + normalizes one resolution entry (ADR-0016): the
// key must be a declared language (no silent no-op for typos); path duldet kein
// roots/package_base; fixed-root braucht mindestens eines; relative (ADR-0017)
// duldet ebenfalls kein roots/package_base (fail-closed statt still ignoriert);
// namespace ist reserviert (→ exit 2). A blank mode defaults to path.
func resolutionEntry(lang string, r yamlResolution, langs map[string][]string, path string) (core.ResolutionConfig, error) {
	if _, ok := langs[lang]; !ok {
		return core.ResolutionConfig{}, fmt.Errorf("%s: resolution[%q]: keine unter languages deklarierte Sprache", path, lang)
	}
	mode := r.Mode
	if mode == "" {
		mode = "path"
	}
	if err := validateMode(mode, len(r.Roots.vals) > 0, r.PackageBase != "", lang, path); err != nil {
		return core.ResolutionConfig{}, err
	}
	roots, err := cleanRoots(r.Roots.vals, lang, path)
	if err != nil {
		return core.ResolutionConfig{}, err
	}
	strict, err := decodeStrict(r.Strict, len(roots) > 0, lang, path)
	if err != nil {
		return core.ResolutionConfig{}, err
	}
	byFile, err := decodeTargetByFile(r.TargetByFile, mode, lang, path)
	if err != nil {
		return core.ResolutionConfig{}, err
	}
	return core.ResolutionConfig{Mode: mode, Roots: roots, PackageBase: r.PackageBase,
		Strict: strict, TargetByFile: byFile, RootsRaw: r.Roots.vals, RootLines: r.Roots.lines}, nil
}

// validateMode checks a resolution mode against roots and package_base
// (ADR-0016/ADR-0017): path and relative take neither, fixed-root needs one,
// namespace is reserved.
func validateMode(mode string, hasRoots, hasBase bool, lang, path string) error {
	switch mode {
	case "path":
		if hasRoots || hasBase {
			return fmt.Errorf("%s: resolution[%q]: mode path duldet kein roots/package_base", path, lang)
		}
	case "fixed-root":
		if !hasRoots && !hasBase {
			return fmt.Errorf("%s: resolution[%q]: mode fixed-root braucht roots und/oder package_base", path, lang)
		}
	case "relative":
		if hasRoots || hasBase {
			return fmt.Errorf("%s: resolution[%q]: mode relative duldet kein roots/package_base", path, lang)
		}
	case "namespace":
		return fmt.Errorf("%s: resolution[%q].mode %q ist reserviert (Folge-ADR, noch nicht implementiert)", path, lang, mode)
	default:
		return fmt.Errorf("%s: resolution[%q].mode %q ungültig (path|fixed-root|relative)", path, lang, mode)
	}
	return nil
}

// decodeStrict reads resolution.<lang>.strict (AC-FA-RULE-016, ADR-0052 point
// 4): only an unquoted true or false (any case) counts — empty, null, "true",
// yes or a forced tag like !!bool yes are an error, though yaml.v3 would decode
// some of them into a bool —, and strict: true needs roots, else it could never
// report. Roots imply mode fixed-root: validateMode rejects them for path and
// relative before this runs.
func decodeStrict(n yaml.Node, hasRoots bool, lang, path string) (bool, error) {
	on, err := decodeBoolSwitch(n, "strict", lang, path)
	if err != nil {
		return false, err
	}
	if on && !hasRoots {
		return false, fmt.Errorf("%s: resolution[%q].strict: true braucht mode fixed-root mit roots", path, lang)
	}
	return on, nil
}

// decodeTargetByFile reads resolution.<lang>.target_by_file (AC-FA-CONF-001,
// ADR-0054 point 1): the same strict boolean as strict, and true only with mode
// fixed-root — only there is the candidate a file path of the scan. A missing mode
// is path.
func decodeTargetByFile(n yaml.Node, mode, lang, path string) (bool, error) {
	on, err := decodeBoolSwitch(n, "target_by_file", lang, path)
	if err != nil {
		return false, err
	}
	if on && mode != "fixed-root" {
		return false, fmt.Errorf("%s: resolution[%q].target_by_file: true braucht mode fixed-root", path, lang)
	}
	return on, nil
}

// decodeBoolSwitch reads an optional switch of a resolution entry: absent is
// false; only an unquoted true or false (any case) is a value — empty, null,
// "true", yes, an alias, a list or a forced tag like !!bool yes are an error.
func decodeBoolSwitch(n yaml.Node, key, lang, path string) (bool, error) {
	if n.Kind == 0 {
		return false, nil
	}
	quoted := n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0
	isBool := strings.EqualFold(n.Value, "true") || strings.EqualFold(n.Value, "false")
	if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" || quoted || !isBool {
		return false, fmt.Errorf("%s: resolution[%q].%s: ungültiger Wert %q (true|false)", path, lang, key, n.Value)
	}
	return strings.EqualFold(n.Value, "true"), nil
}

// cleanRoots trims trailing slashes and rejects empty roots (config footgun,
// sonst „src/" → „src//x" bzw. „" → „/x", die still nichts matchen).
func cleanRoots(roots []string, lang, path string) ([]string, error) {
	if len(roots) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(roots))
	for _, r := range roots {
		t := strings.TrimRight(r, "/")
		if t == "" {
			return nil, fmt.Errorf("%s: resolution[%q]: leerer root", path, lang)
		}
		out = append(out, t)
	}
	return out, nil
}

// decodeLayer reads a layers entry: a glob list (`name: [globs]`) or an object
// (`{globs, role, direction}`, AC-FA-RULE-006/008). Returns globs, role and the
// (optional) direction.
// decodeLayers builds the ordered layer list from the raw `layers` mapping node,
// preserving DECLARATION ORDER (ADR-0013 tie-break: "bei Gleichstand die zuerst
// deklarierte"; slice-038). The prior map[string]yaml.Node decode sorted keys
// alphabetically, silently violating that contract. Decoding into a raw yaml.Node
// keeps document order in Content — but forfeits two fail-closed checks the Go-map
// decode gave for free, so both are reconstructed here:
//   - Guard 1 (Kind): a non-mapping `layers:` (sequence/scalar) would misparse in
//     the pairwise loop; require MappingNode (SPEC-CONF-001 strict decode).
//   - Guard 2 (duplicates): yaml.v3 only flags duplicate keys when decoding into a
//     map/struct (uniqueKeys); the Node path bypasses it, so a repeated layer name
//     would yield two silent core.Layer entries — reject it (AC-QA-02 fail-closed).
func decodeLayers(node yaml.Node, path string) ([]core.Layer, error) {
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: 'layers' erwartet eine Mapping (Schicht → Globs/Objekt)", path)
	}
	if len(node.Content) == 0 {
		return nil, fmt.Errorf("%s: Pflichtblock 'layers' ist leer", path)
	}
	var layers []core.Layer
	seen := make(map[string]bool, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		name := node.Content[i].Value
		if seen[name] {
			return nil, fmt.Errorf("%s: Schicht %q mehrfach deklariert", path, name)
		}
		seen[name] = true
		dl, lerr := decodeLayer(*node.Content[i+1], name, path)
		if lerr != nil {
			return nil, lerr
		}
		layers = append(layers, core.Layer{Name: name, Globs: dl.globs, Role: dl.role, Direction: dl.direction, AckPortScope: dl.ack})
	}
	return layers, nil
}

// decodedLayer is what a layers entry yields: its globs, the explicit role, the
// optional direction and the acknowledgement reason (AC-FA-CONF-002; empty = none).
type decodedLayer struct {
	globs                []string
	role, direction, ack string
}

func decodeLayer(node yaml.Node, name, path string) (decodedLayer, error) {
	switch node.Kind {
	case yaml.SequenceNode:
		var globs []string
		if err := node.Decode(&globs); err != nil {
			return decodedLayer{}, fmt.Errorf("%s: Schicht %q: %w", path, name, err)
		}
		return decodedLayer{globs: globs}, nil
	case yaml.MappingNode:
		return decodeLayerObject(node, name, path)
	default:
		return decodedLayer{}, fmt.Errorf("%s: Schicht %q: erwarte Glob-Liste oder {globs, role, direction, acknowledge}", path, name)
	}
}

// decodeLayerObject decodes the strict object form {globs, role, direction,
// acknowledge}. It is strict by hand — KnownFields(true) on the decoder is NOT
// inherited by yaml.Node.Decode, so unknown keys and invalid enums are rejected
// explicitly (SPEC-CONF-001).
func decodeLayerObject(node yaml.Node, name, path string) (decodedLayer, error) {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if k := node.Content[i].Value; !knownLayerKey(k) {
			return decodedLayer{}, fmt.Errorf("%s: Schicht %q: unbekannter Schlüssel %q", path, name, k)
		}
	}
	var yl yamlLayer
	if err := node.Decode(&yl); err != nil {
		return decodedLayer{}, fmt.Errorf("%s: Schicht %q: %w", path, name, err)
	}
	if !validRole(yl.Role) {
		return decodedLayer{}, fmt.Errorf("%s: Schicht %q: ungültige role %q (domain|app|port|adapter)", path, name, yl.Role)
	}
	// Die Richtung wird gegen das Vokabular der EFFEKTIVEN Rolle geprueft:
	// fehlt `role`, gilt die Namens-Inferenz (AC-FA-RULE-006). Sonst kaeme
	// `ports: {globs: [...], direction: driving}` ohne explizite Rolle durch —
	// genau die Schreibweise, die ADR-0036 abschafft.
	effRole := yl.Role
	if effRole == "" {
		effRole = core.InferRole(name)
	}
	if !validDirectionFor(effRole, yl.Direction) {
		return decodedLayer{}, fmt.Errorf("%s: Schicht %q: ungültige direction %q an role %q (%s)",
			path, name, yl.Direction, effRole, dirVocabList(effRole))
	}
	ack, err := decodeAcknowledge(node, yl.Acknowledge, effRole, name, path)
	if err != nil {
		return decodedLayer{}, err
	}
	return decodedLayer{globs: yl.Globs, role: yl.Role, direction: yl.Direction, ack: ack}, nil
}

// ackKeyPortScope is the one notice a layer may acknowledge (AC-FA-CONF-002).
const ackKeyPortScope = "port-scope"

// decodeAcknowledge validates a layer's `acknowledge` value and returns its
// port-scope reason ("" when the key is absent). Every violation is an error —
// exit 2 like any strict-schema violation — naming layer and defect. The value
// is checked on the raw node because only there a duplicate key, a null and a
// non-string value are still visible.
func decodeAcknowledge(layer, val yaml.Node, effRole, name, path string) (string, error) {
	present := false
	for i := 0; i+1 < len(layer.Content); i += 2 {
		if layer.Content[i].Value == "acknowledge" {
			present = true
		}
	}
	if !present {
		return "", nil
	}
	fail := func(format string, a ...any) (string, error) {
		return "", fmt.Errorf("%s: Schicht %q: acknowledge: %s", path, name, fmt.Sprintf(format, a...))
	}
	if effRole != "port" {
		return fail("zulässig nur an einer Schicht mit der Rolle port, diese hat %q", roleLabel(effRole))
	}
	if val.Kind != yaml.MappingNode || len(val.Content) == 0 {
		return fail("erwarte eine nicht leere Map {%s: <Begründung>}", ackKeyPortScope)
	}
	reason := ""
	seenKey := false
	for i := 0; i+1 < len(val.Content); i += 2 {
		k := val.Content[i].Value
		if k != ackKeyPortScope {
			return fail("unbekannter Schlüssel %q (zugelassen: %s)", k, ackKeyPortScope)
		}
		if seenKey {
			return fail("Schlüssel %q mehrfach", k)
		}
		seenKey = true
		v := val.Content[i+1]
		if v.Kind != yaml.ScalarNode || v.Tag != "!!str" {
			return fail("%s: erwarte eine Begründung als String", k)
		}
		if strings.TrimSpace(v.Value) == "" {
			return fail("%s: die Begründung ist leer", k)
		}
		reason = v.Value
	}
	return reason, nil
}

func knownLayerKey(k string) bool {
	return k == "globs" || k == "role" || k == "direction" || k == "acknowledge"
}

// dirVocab nennt die fuer eine Rolle gueltige Richtungs-Menge (AC-FA-RULE-008,
// ADR-0036). DIE EINE TABELLE der Config-Seite: sie speist die Validierung UND
// die Fehlermeldung. Als Funktion statt als Paket-Variable, weil das Lint-Profil
// globale Zustandstraeger verbietet (ADR-0005) — und eine Suppression waere
// nach AGENTS §3.2 ohnehin keine Option.
//
// Ein Port TREIBT nichts, er wird benutzt: seine Richtung sagt, wohin die
// Schnittstelle zeigt (inbound|outbound). Ein Adapter ist nicht EINGEHEND,
// er treibt oder wird getrieben (driving|driven).
func dirVocab(role string) []string {
	switch role {
	case "port":
		return []string{"inbound", "outbound"}
	case "adapter":
		return []string{"driving", "driven"}
	default:
		return nil
	}
}

// validDirectionFor prueft die Richtung gegen das Vokabular IHRER Rolle. Die
// leere Richtung ist immer gueltig (die Dimension ist opt-in). Eine Richtung an
// einer Rolle ohne Vokabular ist ein Fehler: sie waere wirkungslos und sagte
// etwas, das keine Regel liest (ADR-0036).
func validDirectionFor(role, d string) bool {
	if d == "" {
		return true
	}
	for _, v := range dirVocab(role) {
		if d == v {
			return true
		}
	}
	return false
}

// dirVocabList rendert die gueltige Menge fuer die Fehlermeldung. Sie MUSS
// rollen-spezifisch sein — eine feste Menge zu nennen schickte den Leser auf
// die falsche Haelfte (ADR-0036 §Konsequenzen).
func dirVocabList(role string) string {
	v := dirVocab(role)
	if v == nil {
		return "keine — nur an role: port oder role: adapter"
	}
	return strings.Join(v, "|")
}

func validRole(r string) bool {
	return r == "" || r == "domain" || r == "app" || r == "port" || r == "adapter"
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// decodeAllowedImports reads the allowed_imports block (AC-FA-RULE-014): a
// scalar is a string entry, a mapping is {pattern, match: regex} with no other
// key and match mandatory; values and layers are checked in
// core.NewAllowedImports.
func decodeAllowedImports(m *core.Model, raw map[string][]yaml.Node, path string) error {
	if raw == nil {
		return nil
	}
	specs := make(map[string][]core.AllowSpec, len(raw))
	for _, name := range sortedKeys(raw) {
		specs[name] = []core.AllowSpec{}
		for _, n := range raw[name] {
			sp, err := decodeAllowSpec(n)
			if err != nil {
				return fmt.Errorf("%s: allowed_imports[%q]: %w", path, name, err)
			}
			specs[name] = append(specs[name], sp)
		}
	}
	allowed, err := core.NewAllowedImports(specs, m.Layers)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.AllowedImports = allowed
	return nil
}

// decodeAllowSpec decodes one entry: a string, or {pattern, match: regex}.
func decodeAllowSpec(n yaml.Node) (core.AllowSpec, error) {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Tag != "!!str" {
			return core.AllowSpec{}, fmt.Errorf("der Eintrag %q ist kein String", n.Value)
		}
		return core.AllowSpec{Pattern: n.Value}, nil
	case yaml.MappingNode:
		return decodeAllowObject(n)
	case yaml.AliasNode:
		return core.AllowSpec{}, fmt.Errorf("der Eintrag ist ein YAML-Alias — bitte ausschreiben")
	default:
		return core.AllowSpec{}, fmt.Errorf("der Eintrag muss ein String oder {pattern, match: regex} sein")
	}
}

// decodeAllowObject reads {pattern, match: regex}: both keys strings, no other
// and no duplicate key, match mandatory.
func decodeAllowObject(n yaml.Node) (core.AllowSpec, error) {
	vals := map[string]string{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		if _, dup := vals[k]; dup {
			return core.AllowSpec{}, fmt.Errorf("doppelter Schlüssel %q im Eintrag", k)
		}
		if k != "pattern" && k != "match" {
			return core.AllowSpec{}, fmt.Errorf("unbekannter Schlüssel %q im Eintrag (pattern, match)", k)
		}
		if v.Kind != yaml.ScalarNode || v.Tag != "!!str" {
			return core.AllowSpec{}, fmt.Errorf("%s muss ein String sein", k)
		}
		vals[k] = v.Value
	}
	if vals["match"] != "regex" {
		return core.AllowSpec{}, fmt.Errorf("der Eintrag %q: match muss regex sein (ein String-Eintrag braucht kein Objekt)", vals["pattern"])
	}
	return core.AllowSpec{Pattern: vals["pattern"], Regex: true}, nil
}
