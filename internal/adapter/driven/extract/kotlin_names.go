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
}

// ktItems joins the lexer's code runes to words. A backtick identifier stays a
// literal: it breaks a name (SPEC-EXTRACT-001).
func ktItems(toks []token) []ktItem {
	var out []ktItem
	for _, t := range toks {
		switch {
		case t.kind == tkSpace:
			out = append(out, ktItem{kind: ikSpace, line: t.line, nl: t.nl})
		case t.kind == tkLit:
			out = append(out, ktItem{kind: ikOther, text: t.text, line: t.line})
		case classOf(firstRune(t.text)) == clsWord:
			if n := len(out); n > 0 && out[n-1].kind == ikIdent {
				out[n-1].text += t.text
				continue
			}
			out = append(out, ktItem{kind: ikIdent, text: t.text, line: t.line})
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

// headerLines are the lines whose first code item is `package` or `import`
// followed by an identifier — a call `import(…)` is no such line.
func headerLines(items []ktItem) map[int]bool {
	out := map[int]bool{}
	seen := map[int]bool{}
	for i, it := range items {
		if it.kind == ikSpace || seen[it.line] {
			continue
		}
		seen[it.line] = true
		if it.kind != ikIdent || (it.text != "package" && it.text != "import") {
			continue
		}
		if j := nextCode(items, i+1); j < len(items) && items[j].kind == ikIdent && items[j].line == it.line {
			out[it.line] = true
		}
	}
	return out
}

func nextCode(items []ktItem, i int) int {
	for i < len(items) && items[i].kind == ikSpace {
		i++
	}
	return i
}

// namePart is one run Bezeichner (`.` Bezeichner)* without space inside.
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

// readPart reads the run starting at the identifier items[i]; it returns the
// part and the index after it.
func readPart(items []ktItem, i int) (namePart, int) {
	p := namePart{segs: []string{items[i].text}, line: items[i].line}
	j := i + 1
	for j+1 < len(items) && isDot(items[j]) && items[j+1].kind == ikIdent {
		p.segs = append(p.segs, items[j+1].text)
		j += 2
	}
	return p, j
}

func isDot(it ktItem) bool { return it.kind == ikPunct && it.text == "." }

func isBreak(it ktItem) bool { return it.kind == ikSpace && it.nl }

// continuation returns the index of the identifier that continues the part
// ending at j across a line break bordered by `.` — `a.` / `b` or `a` / `.b` —
// or -1.
func continuation(items []ktItem, j int) int {
	if j+2 < len(items) && isDot(items[j]) && isBreak(items[j+1]) && items[j+2].kind == ikIdent {
		return j + 2
	}
	if j+2 < len(items) && isBreak(items[j]) && isDot(items[j+1]) && items[j+2].kind == ikIdent {
		return j + 2
	}
	return -1
}

// readChain reads a connection of parts (ADR-0050 point 3); a part on a
// package or import line ends it.
func readChain(items []ktItem, i int, header map[int]bool) ([]namePart, int) {
	p, j := readPart(items, i)
	parts := []namePart{p}
	for {
		k := continuation(items, j)
		if k < 0 || header[items[k].line] {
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
	toks, err := lexKotlin(src)
	if err != nil {
		return nil, []core.Limit{{Line: 1, Form: formUnlexable}}
	}
	return r.names(ktItems(toks))
}

// kotlinText is what the text model reads from one Kotlin file.
type kotlinText struct {
	names []core.Import
	notes []core.Limit
	types []core.TypeDecl
	scope core.KotlinScope
}

// readKotlinText lexes src once and runs the readers the model switches on:
// names with qualified_names, declarations with implements. A file the lexer
// cannot read is one note; its imports stay with the line extraction.
func readKotlinText(src string, m core.Model) kotlinText {
	toks, err := lexKotlin(src)
	if err != nil {
		return kotlinText{notes: []core.Limit{{Line: 1, Form: formUnlexable}}}
	}
	items := ktItems(toks)
	var t kotlinText
	if m.QualifiedNames {
		r := nameReader{pkgBase: m.Resolution["kotlin"].PackageBase, m: m}
		t.names, t.notes = r.names(items)
	}
	if len(m.Implements) > 0 {
		t.types, t.scope = kotlinTypes(items)
	}
	return t
}

// names reads the names of lexed items.
func (r nameReader) names(items []ktItem) ([]core.Import, []core.Limit) {
	header := headerLines(items)
	var names []core.Import
	var notes []core.Limit
	seen := map[string]bool{}
	for i := 0; i < len(items); {
		if items[i].kind != ikIdent || header[items[i].line] {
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
