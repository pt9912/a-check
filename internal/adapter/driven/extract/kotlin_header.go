package extract

import (
	"regexp"
	"strings"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file reads the `package` and `import` directives of a Kotlin file from
// the lexer's items (ADR-0060): the imports of the scan, the scope of
// `implements` and the items the name reader leaves out all come from here.

// ktDirective is one directive; it covers items[from:to].
type ktDirective struct {
	pkg   bool
	segs  []string // the name as written, backticks included
	dot   bool     // a `.` follows the last segment: `a.*`, or a name that breaks off
	star  bool
	alias string
	line  int
	from  int
	to    int
}

// symbolHead is what the line pattern of the import extraction captures; the
// symbol ends before the first other character (SPEC-EXTRACT-001 step 3).
var symbolHead = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*`)

// symbol is the import symbol; empty when the name starts with another
// character.
func (d ktDirective) symbol() string {
	s := strings.Join(d.segs, ".")
	if d.dot {
		s += "."
	}
	return symbolHead.FindString(s)
}

// path is the name without its backticks, for the resolution of supertypes.
func (d ktDirective) path() string { return strings.ReplaceAll(strings.Join(d.segs, "."), "`", "") }

// kotlinDirectives reads the directives of a file: at the start of a line,
// behind another directive, and on a line that starts with `@file:`.
func kotlinDirectives(items []ktItem) []ktDirective {
	var out []ktDirective
	open := false // an annotation left a bracket open up to the end of the file
	for i := 0; i < len(items); i++ {
		if !startsLine(items, i) {
			continue
		}
		j := i
		if !open && isFileAnnotation(items, i) {
			j, open = skipFileAnnotations(items, i)
		}
		for {
			d, ok := readDirective(items, j)
			if !ok {
				break
			}
			out = append(out, d)
			j = nextOnLine(items, d.to)
		}
		i = max(i, j-1)
	}
	return out
}

// startsLine reports whether items[i] is the first code item of a line.
func startsLine(items []ktItem, i int) bool {
	if items[i].kind == ikSpace {
		return false
	}
	return i == 0 || items[i-1].kind == ikSpace && (items[i-1].nl || i == 1)
}

// nextOnLine skips a space without a line end; a comment never is one.
func nextOnLine(items []ktItem, i int) int {
	if i < len(items) && items[i].kind == ikSpace && items[i].ws != wsLineEnd {
		return i + 1
	}
	return i
}

func itemIs(items []ktItem, i int, kind ktItemKind, text string) bool {
	return i < len(items) && items[i].kind == kind && items[i].text == text
}

func isFileAnnotation(items []ktItem, i int) bool {
	return itemIs(items, i, ikPunct, "@") && itemIs(items, i+1, ikIdent, "file") && itemIs(items, i+2, ikPunct, ":")
}

// skipFileAnnotations returns the index of the directive behind the annotations
// that start at items[i], or of the end of their line, outside brackets. open
// is true when the file ends inside a bracket; then it returns i.
func skipFileAnnotations(items []ktItem, i int) (next int, open bool) {
	depth := 0
	for j := i + 3; j < len(items); j++ {
		it := items[j]
		switch {
		case it.kind == ikPunct && strings.Contains("([", it.text):
			depth++
		case it.kind == ikPunct && strings.Contains(")]", it.text):
			depth--
		case depth > 0:
		case it.kind == ikSpace && it.ws == wsLineEnd:
			return j, false
		case it.kind == ikIdent:
			if _, ok := readDirective(items, j); ok {
				return j, false
			}
		}
	}
	return i, depth > 0
}

// segment returns the text of an identifier, also one in backticks.
func segment(items []ktItem, i int) (string, bool) {
	if i < len(items) && (items[i].kind == ikIdent || items[i].kind == ikOther && items[i].text[0] == '`') {
		return items[i].text, true
	}
	return "", false
}

// readDirective reads the directive whose keyword is items[i]. Without a name
// behind it on the same line — a call `import(…)` — it is none.
func readDirective(items []ktItem, i int) (ktDirective, bool) {
	if !itemIs(items, i, ikIdent, "package") && !itemIs(items, i, ikIdent, "import") {
		return ktDirective{}, false
	}
	j := nextOnLine(items, i+1)
	seg, ok := segment(items, j)
	if !ok {
		return ktDirective{}, false
	}
	d := ktDirective{pkg: items[i].text == "package", segs: []string{seg}, line: items[i].line, from: i}
	j++
	for {
		dot := nextCode(items, j)
		if !itemIs(items, dot, ikPunct, ".") {
			break
		}
		d.dot, j = true, dot+1
		k := nextOnLine(items, j)
		if itemIs(items, k, ikPunct, "*") {
			d.star, j = true, k+1
			break
		}
		if seg, ok = segment(items, k); !ok {
			break
		}
		d.segs, d.dot, j = append(d.segs, seg), false, k+1
	}
	if as := nextOnLine(items, j); itemIs(items, as, ikIdent, "as") {
		if name, ok := segment(items, nextOnLine(items, as+1)); ok {
			d.alias, j = name, nextOnLine(items, as+1)+1
		}
	}
	for k := nextOnLine(items, j); itemIs(items, k, ikPunct, ";"); k = nextOnLine(items, j) {
		j = k + 1
	}
	d.to = j
	return d, true
}

// headerItems marks the items that belong to a directive.
func headerItems(items []ktItem, ds []ktDirective) []bool {
	out := make([]bool, len(items))
	for _, d := range ds {
		for i := d.from; i < d.to; i++ {
			out[i] = true
		}
	}
	return out
}

// directiveImports are the imports of a lexed file.
func directiveImports(ds []ktDirective) []core.Import {
	var out []core.Import
	for _, d := range ds {
		if sym := d.symbol(); !d.pkg && sym != "" {
			out = append(out, core.Import{Symbol: sym, Line: d.line})
		}
	}
	return dedupeSort(out)
}

// directiveScope is the package and the imports `implements` resolves with.
func directiveScope(ds []ktDirective) core.KotlinScope {
	sc := core.KotlinScope{Explicit: map[string]string{}}
	for _, d := range ds {
		switch {
		case d.pkg:
			sc.Package = d.path()
		case d.star:
			sc.Stars = append(sc.Stars, d.path())
		default:
			local := d.segs[len(d.segs)-1]
			if d.alias != "" {
				local = d.alias
			}
			sc.Explicit[strings.Trim(local, "`")] = d.path()
		}
	}
	return sc
}

// loneCR turns a CR without a following LF into a LF: Kotlin ends a line there.
func loneCR(src string) string {
	if !strings.Contains(src, "\r") {
		return src
	}
	b := []byte(src)
	for i, c := range b {
		if c == '\r' && (i+1 == len(b) || b[i+1] != '\n') {
			b[i] = '\n'
		}
	}
	return string(b)
}
