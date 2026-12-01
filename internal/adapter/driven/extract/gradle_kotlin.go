package extract

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file is the `gradle-kotlin` dialect of build_edges (AC-FA-EXTRACT-002,
// ADR-0046): it reads the dependencies blocks of a build.gradle.kts on the token
// stream of the shapes lexer, so a project("…") in a comment or a string is never
// an edge. It is a classifier over a few call shapes, not a Gradle evaluator:
// what does not match a shape becomes a note, never a guessed edge.

// excludedBlockHead reports the blocks whose dependencies are not this file's
// own: the build script's classpath, and dependencies injected into OTHER
// projects.
func excludedBlockHead(head string) bool {
	switch head {
	case "buildscript", "subprojects", "allprojects":
		return true
	}
	return false
}

// projectWrapper reports the calls a target may be wrapped in once.
func projectWrapper(name string) bool {
	switch name {
	case "testFixtures", "platform", "enforcedPlatform":
		return true
	}
	return false
}

// BuildEdges reads the build files of the build_edges block (port contract).
// The module set takes every glob match before exclude; only the files exclude
// keeps are read. Files are read in path order (SPEC-DET-001).
func (Adapter) BuildEdges(root string, m core.Model) (core.BuildScan, error) {
	be := m.BuildEdges
	if be == nil {
		return core.BuildScan{}, nil
	}
	ignore := be.IgnoreConfigurations
	modules := map[string]bool{}
	read := map[string]bool{}
	for _, g := range be.Files {
		matches, err := globFiles(root, g)
		if err != nil {
			return core.BuildScan{}, fmt.Errorf("build_edges: %w", err)
		}
		if len(matches) == 0 {
			return core.BuildScan{}, fmt.Errorf("build_edges: files-Glob %q trifft keine Datei", g)
		}
		for _, rel := range matches {
			modules[path.Dir(rel)] = true
			if !core.MatchGlobs(rel, m.Exclude) {
				read[rel] = true
			}
		}
	}
	var scan core.BuildScan
	for _, rel := range sortedSet(read) {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return core.BuildScan{}, fmt.Errorf("build_edges: %s: %w", rel, err)
		}
		edges, notes, err := gradleKotlinEdges(string(data), ignore)
		if err != nil {
			return core.BuildScan{}, fmt.Errorf("build_edges: %s lässt sich nicht zerlegen: %w", rel, err)
		}
		scan.Files = append(scan.Files, core.BuildFile{Path: rel, Edges: edges, Notes: notes})
	}
	scan.Modules = sortedSet(modules)
	return scan, nil
}

func sortedSet(s map[string]bool) []string {
	out := make([]string, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// gradleKotlinEdges reads one build file: the same split check as the shapes
// dialect `kotlin` (an unsplittable file is an error), then every dependencies
// block outside buildscript/subprojects/allprojects, statement by statement.
func gradleKotlinEdges(src string, ignore []string) ([]core.BuildEdge, []core.Limit, error) {
	if _, _, err := normalizeKotlin(src); err != nil {
		return nil, nil, err
	}
	toks, err := lexKotlin(src)
	if err != nil {
		return nil, nil, err
	}
	var edges []core.BuildEdge
	var notes []core.Limit
	for _, b := range dependencyBlocks(toks) {
		s := &splitter{toks: toks[b.open+1 : b.close]}
		for k := range s.toks {
			if err := s.take(k); err != nil {
				return nil, nil, err
			}
		}
		s.finish()
		for i, st := range s.stmtToks {
			e, form, keep := classifyStatement(codeOnly(st), b.sourceSet, ignore)
			line := s.stmts[i].Line
			switch {
			case !keep:
			case form != "":
				notes = append(notes, core.Limit{Line: line, Form: form})
			default:
				e.Line = line
				edges = append(edges, e)
			}
		}
	}
	return edges, notes, nil
}

// depFrame is one open bracket of the block walk: its token index, the
// identifier before a `{`, and whether it opens a read or an excluded block.
type depFrame struct {
	open      int
	head      string
	deps      bool
	excluded  bool
	sourceSet string
}

// depBlock is one dependencies block: the token indices of its braces and the
// source set it belongs to ("" outside a Kotlin-Multiplatform source set).
type depBlock struct {
	open, close int
	sourceSet   string
}

// dependencyBlocks returns every dependencies block that is not inside an
// excluded block, in source order. The brackets balance — normalizeKotlin has
// checked that.
func dependencyBlocks(toks []token) []depBlock {
	var stack []depFrame
	var blocks []depBlock
	for k, t := range toks {
		if t.kind != tkCode {
			continue
		}
		switch t.text {
		case "(", "[", "{":
			fr := depFrame{open: k}
			if n := len(stack); n > 0 {
				fr.excluded = stack[n-1].excluded
			}
			if t.text == "{" {
				fr.head = headIdent(toks, k)
				fr.excluded = fr.excluded || excludedBlockHead(fr.head)
				fr.deps = fr.head == "dependencies" && !fr.excluded
				if fr.deps {
					fr.sourceSet = sourceSetOf(toks, k, stack)
				}
			}
			stack = append(stack, fr)
		case ")", "]", "}":
			fr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if fr.deps {
				blocks = append(blocks, depBlock{open: fr.open, close: k, sourceSet: fr.sourceSet})
			}
		}
	}
	sort.Slice(blocks, func(i, j int) bool { return blocks[i].open < blocks[j].open })
	return blocks
}

// sourceSetOf names the Kotlin-Multiplatform source set of the dependencies
// block opening at k (ADR-0047). Only inside a `sourceSets { … }` block: there
// it is the receiver of `X.dependencies {`, else the block directly enclosing it
// when that block sits directly in `sourceSets` — `X { dependencies { … } }` or
// `val X by getting|creating { … }`. "" otherwise, so `project.dependencies {`
// outside sourceSets keeps the call name. The stack holds the frames enclosing
// k, innermost last.

// insideSourceSets reports whether one of the enclosing frames is a sourceSets
// block.
func insideSourceSets(stack []depFrame) bool {
	for _, f := range stack {
		if f.head == "sourceSets" {
			return true
		}
	}
	return false
}

func sourceSetOf(toks []token, k int, stack []depFrame) string {
	if !insideSourceSets(stack) {
		return ""
	}
	if r := receiverOf(toks, k); r != "" {
		return r
	}
	n := len(stack)
	if n < 2 || stack[n-2].head != "sourceSets" {
		return ""
	}
	parent := stack[n-1]
	if parent.head == "getting" || parent.head == "creating" {
		return byDelegateName(toks, parent.open)
	}
	return parent.head
}

// receiverOf returns X for `X.dependencies {` at k — the identifier before the
// dot in front of the head — or "".
func receiverOf(toks []token, k int) string {
	_, start := identBefore(toks, k)
	j := prevCode(toks, start-1)
	if j < 0 || toks[j].kind != tkCode || toks[j].text != "." {
		return ""
	}
	r, _ := identBefore(toks, j)
	return r
}

// byDelegateName returns X for `val X by getting {` (or `creating`) whose `{` is
// at k, or "".
func byDelegateName(toks []token, k int) string {
	_, i := identBefore(toks, k) // getting | creating
	by, i := identBefore(toks, i)
	name, i := identBefore(toks, i)
	val, _ := identBefore(toks, i)
	if by != "by" || (val != "val" && val != "var") {
		return ""
	}
	return name
}

// prevCode returns the index of the last non-space token at or before j.
func prevCode(toks []token, j int) int {
	for j >= 0 && toks[j].kind == tkSpace {
		j--
	}
	return j
}

// identBefore returns the identifier directly before token k, skipping
// whitespace and comments, and the index of its first token ("" and k when a
// non-word token precedes).
func identBefore(toks []token, k int) (string, int) {
	end := prevCode(toks, k-1)
	j := end
	for j >= 0 && toks[j].kind == tkCode && isWordRune(toks[j].text) {
		j--
	}
	if j == end {
		return "", k
	}
	var b strings.Builder
	for i := j + 1; i <= end; i++ {
		b.WriteString(toks[i].text)
	}
	return b.String(), j + 1
}

// headIdent returns the identifier directly before token k — `dependencies`
// for both `dependencies {` and `commonMain.dependencies {`.
func headIdent(toks []token, k int) string {
	h, _ := identBefore(toks, k)
	return h
}

func isWordRune(s string) bool {
	for _, r := range s {
		return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
	}
	return false
}

// codeOnly drops whitespace tokens; the splitter records none, but the reader
// does not rely on that.
func codeOnly(ts []token) []token {
	out := make([]token, 0, len(ts))
	for _, t := range ts {
		if t.kind != tkSpace {
			out = append(out, t)
		}
	}
	return out
}

// classifyStatement reads one statement of a dependencies block (SPEC-EXTRACT-001,
// Build-Kanten step 3/5). keep=false drops it silently: a nested dependencies
// block (read as a block of its own), an ignored configuration, `project()`. A
// kept statement is an edge (form == "") or a note (form != "").
func classifyStatement(ts []token, sourceSet string, ignore []string) (core.BuildEdge, string, bool) {
	if isNestedDependencies(ts) {
		return core.BuildEdge{}, "", false
	}
	conf, i := word(ts)
	if conf == "" || unicode.IsDigit([]rune(conf)[0]) || !isCode(ts, i, "(") {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	j := matchClose(ts, i)
	if j < 0 || !trailingBlockOnly(ts, j+1) {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	if ignoredConfiguration(effectiveConfiguration(sourceSet, conf), ignore) {
		return core.BuildEdge{}, "", false
	}
	return classifyTarget(unwrap(ts[i+1 : j]))
}

// effectiveConfiguration is the Gradle configuration a statement adds to: the
// call name, prefixed by the source set in Kotlin-Multiplatform
// (`commonTest` + `implementation` → `commonTestImplementation`, ADR-0047).
func effectiveConfiguration(sourceSet, conf string) string {
	if sourceSet == "" {
		return conf
	}
	r := []rune(conf)
	return sourceSet + string(unicode.ToUpper(r[0])) + string(r[1:])
}

// ignoredConfiguration matches the effective configuration against the
// ignore_configurations patterns — path.Match syntax: `*`, `?`, `[…]` and `\`
// as escape (SPEC-CONF-001); the patterns are validated at load time, so a match
// error cannot occur here.
func ignoredConfiguration(conf string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, conf); ok {
			return true
		}
	}
	return false
}

// isNestedDependencies reports a statement that is itself a dependencies block:
// optional receiver words and dots, `dependencies`, then `{`.
func isNestedDependencies(ts []token) bool {
	for k, t := range ts {
		if isCode(ts, k, "{") {
			return headIdent(ts, k) == "dependencies"
		}
		if t.kind != tkCode || (!isWordRune(t.text) && t.text != ".") {
			return false
		}
	}
	return false
}

// trailingBlockOnly accepts nothing after the call, or exactly one `{…}` block.
func trailingBlockOnly(ts []token, k int) bool {
	if k == len(ts) {
		return true
	}
	return isCode(ts, k, "{") && matchClose(ts, k) == len(ts)-1
}

// unwrap removes one testFixtures(…)/platform(…)/enforcedPlatform(…) around args.
func unwrap(args []token) []token {
	w, k := word(args)
	if projectWrapper(w) && isCode(args, k, "(") && matchClose(args, k) == len(args)-1 {
		return args[k+1 : len(args)-1]
	}
	return args
}

// classifyTarget sorts the (unwrapped) arguments into an edge or a note, in the
// precedence of SPEC-EXTRACT-001 step 5: catalog, accessor, then the forms;
// inside a form a `$` makes it a template, anything else not matching is other.
func classifyTarget(args []token) (core.BuildEdge, string, bool) {
	w, k := word(args)
	switch {
	case w == "libs" && isCode(args, k, "."):
		return core.BuildEdge{}, core.BuildFormCatalog, true
	case w == "projects" && isCode(args, k, "."):
		return core.BuildEdge{}, core.BuildFormAccessor, true
	case w == "project" && isCode(args, k, "(") && matchClose(args, k) == len(args)-1:
		return projectTarget(args[k+1 : len(args)-1])
	case w == "kotlin" && isCode(args, k, "(") && matchClose(args, k) == len(args)-1:
		return kotlinTarget(args[k+1 : len(args)-1])
	case len(args) == 1 && args[0].kind == tkLit:
		return coordinateTarget(args[0])
	}
	return namedCoordinate(args)
}

// projectTarget reads project(P), project(P, "conf"), project(path = P) and
// project(path = P, configuration = "conf"); project() is a self-reference.
func projectTarget(inner []token) (core.BuildEdge, string, bool) {
	if len(inner) == 0 {
		return core.BuildEdge{}, "", false
	}
	parts := splitComma(inner)
	if len(parts) > 2 {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	p, ok := positionalOrNamed(parts[0], "path")
	if !ok {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	if len(parts) == 2 {
		if _, ok := positionalOrNamed(parts[1], "configuration"); !ok {
			return core.BuildEdge{}, core.BuildFormOther, true
		}
	}
	val, form := plainValue(p)
	if form != "" {
		return core.BuildEdge{}, form, true
	}
	if !strings.HasPrefix(val, ":") || val == ":" {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	return core.BuildEdge{Project: val}, "", true
}

// positionalOrNamed accepts a single literal, or `name = literal`.
func positionalOrNamed(part []token, name string) (token, bool) {
	if len(part) == 1 && part[0].kind == tkLit {
		return part[0], true
	}
	w, k := word(part)
	if w == name && isCode(part, k, "=") && k+2 == len(part) && part[k+1].kind == tkLit {
		return part[k+1], true
	}
	return token{}, false
}

// coordinateTarget reads "group:artifact[:…]"; only group and artifact must be
// plain — the version may hold a template.
func coordinateTarget(lit token) (core.BuildEdge, string, bool) {
	content, simple := simpleString(lit)
	if !simple {
		return core.BuildEdge{}, literalForm(lit), true
	}
	parts := strings.SplitN(content, ":", 3)
	if len(parts) < 2 {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	return coordinate(parts[0], parts[1])
}

// kotlinTarget reads kotlin("module") and kotlin("module", "version").
func kotlinTarget(inner []token) (core.BuildEdge, string, bool) {
	parts := splitComma(inner)
	if len(parts) == 0 || len(parts) > 2 || len(parts[0]) != 1 || parts[0][0].kind != tkLit {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	val, form := plainValue(parts[0][0])
	if form != "" {
		return core.BuildEdge{}, form, true
	}
	return core.BuildEdge{Coordinate: "org.jetbrains.kotlin:kotlin-" + val}, "", true
}

// namedCoordinate reads group = "g", name = "a" plus further named arguments;
// anything else is not a recognized form.
func namedCoordinate(args []token) (core.BuildEdge, string, bool) {
	named := map[string]token{}
	for _, part := range splitComma(args) {
		w, k := word(part)
		if w == "" || !isCode(part, k, "=") || k+1 >= len(part) {
			return core.BuildEdge{}, core.BuildFormOther, true
		}
		if (w == "group" || w == "name") && (k+2 != len(part) || part[k+1].kind != tkLit) {
			return core.BuildEdge{}, core.BuildFormOther, true // group and name must be literals; others are free
		}
		named[w] = part[k+1]
	}
	g, okG := named["group"]
	n, okN := named["name"]
	if !okG || !okN {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	gv, gs := simpleString(g)
	nv, ns := simpleString(n)
	if !gs {
		return core.BuildEdge{}, literalForm(g), true
	}
	if !ns {
		return core.BuildEdge{}, literalForm(n), true
	}
	return coordinate(gv, nv)
}

// coordinate checks group and artifact: non-empty, no `$`, `\` or whitespace.
func coordinate(group, artifact string) (core.BuildEdge, string, bool) {
	if strings.Contains(group, "$") || strings.Contains(artifact, "$") {
		return core.BuildEdge{}, core.BuildFormTemplate, true
	}
	if !plain(group) || !plain(artifact) {
		return core.BuildEdge{}, core.BuildFormOther, true
	}
	return core.BuildEdge{Coordinate: group + ":" + artifact}, "", true
}

// plainValue returns the content of a plain string literal, or the note form
// when it is none: a template where a `$` is in it, otherwise other.
func plainValue(lit token) (string, string) {
	content, simple := simpleString(lit)
	if !simple {
		return "", literalForm(lit)
	}
	if strings.Contains(content, "$") {
		return "", core.BuildFormTemplate
	}
	if !plain(content) {
		return "", core.BuildFormOther
	}
	return content, ""
}

// literalForm is the note for a literal that is not a plain string: a template
// where its CONTENT holds a `$` — a dollar prefix (`$$"…"`) alone is none —,
// otherwise other.
func literalForm(lit token) string {
	if strings.Contains(strings.Trim(strings.TrimLeft(lit.text, "$"), `"`), "$") {
		return core.BuildFormTemplate
	}
	return core.BuildFormOther
}

// plain is non-empty and free of `\` and whitespace (a `$` is checked apart).
func plain(s string) bool {
	return s != "" && !strings.ContainsAny(s, "\\ \t\r\n\f")
}

// simpleString returns the content of a `"…"` literal without dollar prefix and
// not raw; ok is false for every other literal (raw, `$`-prefixed, char,
// backtick).
func simpleString(t token) (string, bool) {
	if t.kind != tkLit || !strings.HasPrefix(t.text, `"`) || strings.HasPrefix(t.text, `"""`) || len(t.text) < 2 {
		return "", false
	}
	return t.text[1 : len(t.text)-1], true
}

// word reads the identifier of word-rune code tokens at the start of ts and
// returns it with the index after it ("" and 0 when there is none).
func word(ts []token) (string, int) {
	k := 0
	var b strings.Builder
	for k < len(ts) && ts[k].kind == tkCode && isWordRune(ts[k].text) {
		b.WriteString(ts[k].text)
		k++
	}
	return b.String(), k
}

func isCode(ts []token, k int, s string) bool {
	return k < len(ts) && ts[k].kind == tkCode && ts[k].text == s
}

// matchClose returns the index of the bracket closing the one at k, or -1.
func matchClose(ts []token, k int) int {
	depth := 0
	for i := k; i < len(ts); i++ {
		if ts[i].kind != tkCode {
			continue
		}
		switch ts[i].text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitComma splits a token list at its top-level commas.
func splitComma(ts []token) [][]token {
	var parts [][]token
	depth, start := 0, 0
	for i, t := range ts {
		if t.kind != tkCode {
			continue
		}
		switch t.text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case ",":
			if depth == 0 {
				parts = append(parts, ts[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, ts[start:])
}
