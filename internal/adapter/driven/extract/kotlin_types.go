package extract

import (
	"strings"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file is the supertype reader of the Kotlin text model (AC-FA-RULE-015,
// ADR-0050 point 4): declarations with their kind, full name and supertype
// names, and the file's lookup scope. It reads the same items as the name
// reader, so comments and strings are never code.

// headModifiers may stand between a class name and its primary constructor.
func headModifier(s string) bool {
	switch s {
	case "public", "private", "protected", "internal", "actual", "expect", "constructor":
		return true
	}
	return false
}

// ktCursor walks the items, skipping space.
type ktCursor struct {
	items []ktItem
}

// next returns the index of the next code item at or after i.
func (c ktCursor) next(i int) int { return nextCode(c.items, i) }

func (c ktCursor) is(i int, text string) bool {
	return i < len(c.items) && c.items[i].kind == ikPunct && c.items[i].text == text
}

func (c ktCursor) ident(i int) bool { return i < len(c.items) && c.items[i].kind == ikIdent }

// prevCode returns the index of the code item before i, or -1.
func (c ktCursor) prevCode(i int) int {
	for i--; i >= 0; i-- {
		if c.items[i].kind != ikSpace {
			return i
		}
	}
	return -1
}

// skipAngle skips a balanced <…> starting at the `<` at i; a `>` directly after
// `-` (a function arrow) does not close. It returns the index after the `>`.
func (c ktCursor) skipAngle(i int) int {
	depth := 0
	for ; i < len(c.items); i++ {
		switch {
		case c.is(i, "<"):
			depth++
		case c.closesAngle(i):
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

// closesAngle reports a `>` that closes a type bracket — not the `>` of an
// arrow `->`.
func (c ktCursor) closesAngle(i int) bool { return c.is(i, ">") && (i == 0 || !c.is(i-1, "-")) }

// opens and closes are the level brackets of a supertype list: ( [ {.
func (c ktCursor) opens(i int) bool  { return c.is(i, "(") || c.is(i, "[") || c.is(i, "{") }
func (c ktCursor) closes(i int) bool { return c.is(i, ")") || c.is(i, "]") || c.is(i, "}") }

// endingBreak reports a space item with a line break that has no comma on
// either side — the break that ends a list on level 0.
func (c ktCursor) endingBreak(i int) bool {
	return c.items[i].nl && !c.is(c.prevCode(i), ",") && !c.is(c.next(i), ",")
}

// skipParens skips a balanced (…) starting at the `(` at i.
func (c ktCursor) skipParens(i int) int {
	depth := 0
	for ; i < len(c.items); i++ {
		switch {
		case c.is(i, "("):
			depth++
		case c.is(i, ")"):
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

// skipAnnotation skips `@` Bezeichner (`.` Bezeichner)* (also `@Ziel:Name`) with
// an optional (…), starting at the `@` at i.
func (c ktCursor) skipAnnotation(i int) int {
	j := i + 1
	if !c.ident(j) {
		return j
	}
	_, j = readPart(c.items, j)
	if c.is(j, ":") && c.ident(j+1) {
		_, j = readPart(c.items, j+1)
	}
	if k := c.next(j); c.is(k, "(") {
		return c.skipParens(k)
	}
	return j
}

// skipHead skips type parameters, modifiers, annotations, `constructor` and the
// parameter list after a declaration's name; it returns the next code index.
func (c ktCursor) skipHead(i int) int {
	for {
		i = c.next(i)
		switch {
		case c.is(i, "<"):
			i = c.skipAngle(i)
		case c.is(i, "@"):
			i = c.skipAnnotation(i)
		case c.is(i, "("):
			i = c.skipParens(i)
		case c.ident(i) && headModifier(c.items[i].text):
			i++
		default:
			return i
		}
	}
}

// superList is the result of reading a supertype list.
type superList struct {
	names []string
	end   int  // index of the item that ended the list
	brace bool // the list ended at `{` on level 0 (the body)
	where bool // the list ended at `where`
}

// listState is the walk over a supertype list.
type listState struct {
	level    int
	started  bool // the first entry has begun
	expectTy bool // at the start of an entry
}

// readSupers reads the supertype list starting after the `:` at i (ADR-0050
// point 4): level only over ( [ {, ends at `{`/`where` on level 0 or at a line
// break on level 0 after the first entry with no comma on either side.
func (c ktCursor) readSupers(i int) superList {
	st := listState{expectTy: true}
	var out superList
	for ; i < len(c.items); i++ {
		it := c.items[i]
		if it.kind == ikSpace {
			if st.level == 0 && st.started && c.endingBreak(i) {
				out.end = i
				return out
			}
			continue
		}
		if st.level == 0 && st.expectTy {
			if j, name, ok := c.entryStart(i, &st); ok {
				if name != "" {
					out.names = append(out.names, name)
				}
				i = j - 1
				continue
			}
		}
		if done := c.listStep(i, &st, &out); done {
			return out
		}
	}
	out.end = i
	return out
}

// entryStart reads the start of an entry: annotations, then a type name with its
// type arguments, or the `(` of a function type. ok is false when the item does
// not start an entry.
func (c ktCursor) entryStart(i int, st *listState) (int, string, bool) {
	switch {
	case c.is(i, "@"):
		return c.skipAnnotation(i), "", true
	case c.ident(i) && c.items[i].text != "where":
		p, j := readPart(c.items, i)
		st.started, st.expectTy = true, false
		if k := c.next(j); c.is(k, "<") {
			j = c.skipAngle(k)
		}
		return j, strings.Join(p.segs, "."), true
	case c.is(i, "("):
		st.started, st.expectTy = true, false
		return i, "", false
	}
	return i, "", false
}

// listStep handles one code item inside the list; done reports the end.
func (c ktCursor) listStep(i int, st *listState, out *superList) bool {
	it := c.items[i]
	switch {
	case it.kind == ikIdent && it.text == "where" && st.level == 0:
		out.end, out.where = i, true
		return true
	case c.is(i, "{") && st.level == 0:
		out.end, out.brace = i, true
		return true
	case c.is(i, ";") && st.level == 0:
		out.end = i
		return true
	case c.opens(i):
		st.level++
	case c.closes(i):
		st.level--
		if st.level < 0 {
			out.end = i
			return true
		}
	case c.is(i, ",") && st.level == 0:
		st.expectTy = true
	}
	return false
}

// bodyAfterWhere returns the index of the body `{` after a where clause, or -1:
// the first `{` on level 0 before a line break on level 0 with no comma beside it.
func (c ktCursor) bodyAfterWhere(i int) int {
	level := 0
	for ; i < len(c.items); i++ {
		switch {
		case c.items[i].kind == ikSpace:
			if level == 0 && c.endingBreak(i) {
				return c.bodyFrom(i) // Allman: the body brace on the next line
			}
		case c.is(i, "{") && level == 0:
			return i
		case c.is(i, "(") || c.is(i, "<"):
			level++
		case c.is(i, ")") || c.closesAngle(i):
			level--
		case c.is(i, ";") && level == 0:
			return -1
		}
	}
	return -1
}

// declAt reads a declaration whose keyword is at i. It returns the declaration
// (without full name), the index of its body `{` or -1, and ok.
func (c ktCursor) declAt(i int) (core.TypeDecl, int, bool) {
	kw := c.items[i].text
	if p := c.prevCode(i); p >= 1 && c.is(p, ":") && c.is(p-1, ":") {
		return core.TypeDecl{}, -1, false // X::class
	}
	d := core.TypeDecl{Interface: kw == "interface", Line: c.items[i].line}
	n := c.next(i + 1)
	switch {
	case c.ident(n):
		d.Display = c.items[n].text
		n++
	case kw != "object":
		return core.TypeDecl{}, -1, false
	case c.ident(c.prevCode(i)) && c.items[c.prevCode(i)].text == "companion":
		d.Display = "Companion"
	default:
		d.Display = "object" // anonymous: no full name, encloses nothing
	}
	h := c.skipHead(n)
	if !c.is(h, ":") {
		return d, c.bodyNoList(h), true
	}
	sl := c.readSupers(h + 1)
	d.Supers = sl.names
	switch {
	case sl.brace:
		return d, sl.end, true
	case sl.where:
		return d, c.bodyAfterWhere(sl.end + 1), true
	}
	return d, c.bodyNoList(c.next(sl.end)), true // a where clause may follow on the next line
}

// bodyNoList finds the body of a declaration without a supertype list: after
// a where clause, or directly after the head.
func (c ktCursor) bodyNoList(h int) int {
	if c.ident(h) && c.items[h].text == "where" {
		return c.bodyAfterWhere(h + 1)
	}
	return c.bodyFrom(h)
}

// bodyFrom returns i' when the next code item at or after i is `{`, else -1.
func (c ktCursor) bodyFrom(i int) int {
	if j := c.next(i); c.is(j, "{") {
		return j
	}
	return -1
}

func isDeclKeyword(s string) bool { return s == "class" || s == "object" || s == "interface" }

// enclosing is one open declaration body.
type enclosing struct {
	full  string
	depth int
}

// typeReader collects the declarations of one file.
type typeReader struct {
	c       ktCursor
	pkg     string
	stack   []enclosing
	pending map[int]string // body `{` index -> full name of its declaration
	depth   int
	out     []core.TypeDecl
}

func (r *typeReader) enclosingNames() []string {
	var out []string
	for k := len(r.stack) - 1; k >= 0; k-- {
		out = append(out, r.stack[k].full)
	}
	return out
}

func (r *typeReader) brace(i int) {
	switch {
	case r.c.is(i, "{"):
		r.depth++
		if full, ok := r.pending[i]; ok {
			r.stack = append(r.stack, enclosing{full: full, depth: r.depth})
		}
	case r.c.is(i, "}"):
		r.depth--
		for len(r.stack) > 0 && r.stack[len(r.stack)-1].depth > r.depth {
			r.stack = r.stack[:len(r.stack)-1]
		}
	}
}

func (r *typeReader) decl(i int) {
	d, body, ok := r.c.declAt(i)
	if !ok {
		return
	}
	d.Enclosing = r.enclosingNames()
	if d.Display != "object" {
		parent := r.pkg
		if len(d.Enclosing) > 0 {
			parent = d.Enclosing[0]
		}
		d.FullName = qualifyName(parent, d.Display)
	}
	if d.FullName != "" && body >= 0 {
		r.pending[body] = d.FullName
	}
	r.out = append(r.out, d)
}

func qualifyName(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}

// kotlinTypes reads the declarations and the scope of one lexed file.
func kotlinTypes(items []ktItem) ([]core.TypeDecl, core.KotlinScope) {
	header := headerLines(items)
	sc := kotlinScope(items, header)
	r := &typeReader{c: ktCursor{items: items}, pkg: sc.Package, pending: map[int]string{}}
	for i, it := range items {
		switch {
		case it.kind == ikPunct:
			r.brace(i)
		case it.kind == ikIdent && isDeclKeyword(it.text) && !header[it.line]:
			r.decl(i)
		}
	}
	return r.out, sc
}

// kotlinScope reads the package and the imports from the header lines.
func kotlinScope(items []ktItem, header map[int]bool) core.KotlinScope {
	sc := core.KotlinScope{Explicit: map[string]string{}}
	c := ktCursor{items: items}
	for i, it := range items {
		if it.kind != ikIdent || !header[it.line] || (it.text != "package" && it.text != "import") || c.prevOnLine(i) {
			continue
		}
		j := c.next(i + 1)
		p, k := readPart(items, j)
		path := strings.Join(p.segs, ".")
		switch {
		case it.text == "package":
			sc.Package = path
		case c.is(k, ".") && c.is(k+1, "*"):
			sc.Stars = append(sc.Stars, path)
		default:
			local := p.segs[len(p.segs)-1]
			if a := c.next(k); c.ident(a) && items[a].text == "as" && c.ident(c.next(a+1)) {
				local = items[c.next(a+1)].text
			}
			sc.Explicit[local] = path
		}
	}
	return sc
}

// prevOnLine reports whether a code item stands before i on i's line — then i
// is not the line's keyword.
func (c ktCursor) prevOnLine(i int) bool {
	p := c.prevCode(i)
	return p >= 0 && c.items[p].line == c.items[i].line
}
