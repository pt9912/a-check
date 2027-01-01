package extract

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file is the name reader of the Kotlin text model (AC-FA-EXTRACT-003,
// ADR-0050 points 2–3): fully qualified names in code — never in comments or
// strings, because it reads the tokens of the shapes lexer (lexKotlin) — become
// edges of the file like imports.

// Forms of the text-model notice (SPEC-CLI-001). They are the diagnostic output
// itself, so they are fixed phrases.
const (
	formNameLineBreak = "voll qualifizierter Name über Zeilenumbruch"
	formUnlexable     = "Datei für Namen und Supertypen nicht lesbar"
)

type ktItemKind int

const (
	ikIdent ktItemKind = iota // identifier: word characters, not starting with a digit
	ikPunct                   // one code rune that is not a word character
	ikOther                   // a literal, a backtick identifier or a number
	ikSpace                   // whitespace and comments; nl marks a contained line end
)

// ktItem is one unit of the text model: lexer tokens with code runes joined to
// words.
type ktItem struct {
	kind ktItemKind
	text string
	line int
	nl   bool
	ws   wsKind
}

// ktItems joins the lexer's code runes to words. A backtick identifier keeps its
// backticks, so it never equals a keyword; isIdent and identText read it as a
// name (ADR-0061).
func ktItems(toks []token) []ktItem {
	out := make([]ktItem, 0, len(toks))
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.kind == tkSpace:
			out = append(out, ktItem{kind: ikSpace, line: t.line, nl: t.nl, ws: t.ws})
		case t.kind == tkLit:
			out = append(out, ktItem{kind: ikOther, text: t.text, line: t.line})
		case classOf(firstRune(t.text)) == clsWord:
			var word strings.Builder
			for ; i < len(toks) && toks[i].kind == tkCode && classOf(firstRune(toks[i].text)) == clsWord; i++ {
				word.WriteString(toks[i].text)
			}
			i--
			out = append(out, ktItem{kind: ikIdent, text: word.String(), line: t.line})
		default:
			out = append(out, ktItem{kind: ikPunct, text: t.text, line: t.line})
		}
	}
	for i := range out {
		if out[i].kind == ikIdent && unicode.IsDigit(firstRune(out[i].text)) {
			out[i].kind = ikOther
		}
	}
	return out
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func nextCode(items []ktItem, i int) int {
	for i < len(items) && items[i].kind == ikSpace {
		i++
	}
	return i
}

// isIdent reports whether items[i] is an identifier, also one in backticks.
func isIdent(items []ktItem, i int) bool {
	_, ok := segment(items, i)
	return ok
}

// identText is the name of an identifier; its backticks are no part of it.
func identText(it ktItem) string { return strings.Trim(it.text, "`") }

// namePart is one run Bezeichner (`.` Bezeichner)* without whitespace inside.
type namePart struct {
	segs []string
	line int
}

func (p namePart) hasType() bool {
	for _, s := range p.segs {
		if unicode.IsUpper(firstRune(s)) {
			return true
		}
	}
	return false
}

// afterComments skips an item that holds only comments: a comment does not
// break a name (ADR-0060).
func afterComments(items []ktItem, i int) int {
	if i < len(items) && items[i].kind == ikSpace && items[i].ws == wsNone {
		return i + 1
	}
	return i
}

// readPart reads the run starting at the identifier items[i]; it returns the
// part and the index after it.
func readPart(items []ktItem, i int) (namePart, int) {
	p := namePart{segs: []string{identText(items[i])}, line: items[i].line}
	j := i + 1
	for {
		dot := afterComments(items, j)
		k := afterComments(items, dot+1)
		if !isIdent(items, k) || !isDot(items[dot]) {
			return p, j
		}
		p.segs = append(p.segs, identText(items[k]))
		j = k + 1
	}
}

func isDot(it ktItem) bool { return it.kind == ikPunct && it.text == "." }

func isBreak(it ktItem) bool { return it.kind == ikSpace && it.nl }

// continuation returns the index of the identifier that continues the part
// ending at j across a line break bordered by `.` — `a.` / `b` or `a` / `.b` —
// or -1.
func continuation(items []ktItem, j int) int {
	if dot := afterComments(items, j); isIdent(items, dot+2) && isDot(items[dot]) && isBreak(items[dot+1]) {
		return dot + 2
	}
	if j+2 < len(items) && isBreak(items[j]) && isDot(items[j+1]) {
		if k := afterComments(items, j+2); isIdent(items, k) {
			return k
		}
	}
	return -1
}

// readChain reads a connection of parts (ADR-0050 point 3); a part on a
// package or import directive ends it.
func readChain(items []ktItem, i int, header []bool) ([]namePart, int) {
	p, j := readPart(items, i)
	parts := []namePart{p}
	for {
		k := continuation(items, j)
		if k < 0 || header[k] {
			return parts, j
		}
		p, j = readPart(items, k)
		parts = append(parts, p)
	}
}

// symbolOf cuts a name after its first segment that starts upper-case (the
// type); without one it is the whole name.
func symbolOf(segs []string) string {
	for i, s := range segs {
		if unicode.IsUpper(firstRune(s)) {
			return strings.Join(segs[:i+1], ".")
		}
	}
	return strings.Join(segs, ".")
}

// nameReader carries what decides whether a name counts.
type nameReader struct {
	pkgBase string
	m       core.Model
}

func (r nameReader) counts(name string) bool {
	return (r.pkgBase != "" && strings.HasPrefix(name, r.pkgBase+".")) || r.m.TechMatches(name)
}

// qualifiedNames reads the fully qualified names of one Kotlin source: the
// symbols that count, each once at its first line, and the text-model notes.
func (r nameReader) qualifiedNames(src string) ([]core.Import, []core.Limit) {
	toks, err := lexKotlinWords(src)
	if err != nil {
		return nil, []core.Limit{{Line: 1, Form: formUnlexable}}
	}
	items := ktItems(toks)
	return r.names(items, headerItems(items, kotlinDirectives(items)))
}

// kotlinText is what the text model reads from one Kotlin file.
type kotlinText struct {
	lexed   bool
	imports []core.Import
	limits  []core.Limit
	names   []core.Import
	notes   []core.Limit
	types   []core.TypeDecl
	scope   core.KotlinScope
}

// readKotlinText lexes src once: it reads the imports and runs the readers the
// model switches on, names with qualified_names and declarations with
// implements. A file the lexer cannot read has lexed false, and a note when one
// of these readers is on; its imports stay with the line extraction.
func readKotlinText(src string, m core.Model) kotlinText {
	toks, err := lexKotlinWords(src)
	if err != nil {
		var t kotlinText
		if m.QualifiedNames || len(m.Implements) > 0 {
			t.notes = []core.Limit{{Line: 1, Form: formUnlexable}}
		}
		return t
	}
	items := ktItems(toks)
	ds := kotlinDirectives(items)
	header := headerItems(items, ds)
	t := kotlinText{lexed: true, imports: directiveImports(ds), limits: directiveLimits(items, ds, header)}
	if m.QualifiedNames {
		r := nameReader{pkgBase: m.Resolution["kotlin"].PackageBase, m: m}
		t.names, t.notes = r.names(items, header)
	}
	if len(m.Implements) > 0 {
		t.types, t.scope = kotlinTypes(items, ds)
	}
	return t
}

// names reads the names of lexed items outside the directives.
func (r nameReader) names(items []ktItem, header []bool) ([]core.Import, []core.Limit) {
	var names []core.Import
	var notes []core.Limit
	seen := map[string]bool{}
	for i := 0; i < len(items); {
		if !isIdent(items, i) || header[i] {
			i++
			continue
		}
		parts, next := readChain(items, i, header)
		i = next
		first := parts[0]
		switch {
		case len(parts) > 1 && !first.hasType():
			var all []string
			for _, p := range parts {
				all = append(all, p.segs...)
			}
			if r.counts(strings.Join(all, ".")) {
				notes = append(notes, core.Limit{Line: first.line, Form: formNameLineBreak})
			}
		case len(first.segs) >= 2 && r.counts(strings.Join(first.segs, ".")):
			if sym := symbolOf(first.segs); !seen[sym] {
				seen[sym] = true
				names = append(names, core.Import{Symbol: sym, Line: first.line})
			}
		}
	}
	return names, notes
}
