package extract

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file is the `kotlin` dialect of the shapes rule (AC-FA-RULE-012,
// ADR-0041): a lexer that knows strings completely — a bracket inside a string
// would otherwise shift the split — plus the normalization and the statement
// split of SPEC-EXTRACT-001. It must know where every literal ends, because a
// literal it ends too late or too early can swallow code as comment — the one
// failure direction that is not fail-safe (ADR-0041 §Konsequenzen). The comment
// strip of Kotlin takes its comments from here too (ADR-0059); stripComments
// reads the other languages and a Kotlin file this lexer rejects.

type tokKind int

const (
	tkCode  tokKind = iota // one code rune; with ktLexer.words a run of ASCII word characters
	tkLit                  // a whole string / char literal or backtick identifier, verbatim
	tkSpace                // whitespace and comments; nl marks a contained line end
)

type token struct {
	kind tokKind
	text string
	line int
	nl   bool
	ws   wsKind // of a tkSpace: what it holds besides comments
}

// wsKind is the whitespace of a tkSpace outside its comments (ADR-0060).
type wsKind int

const (
	wsNone    wsKind = iota // only comments
	wsBlank                 // whitespace without a line end
	wsLineEnd               // a line end outside a comment
)

// ktLexer turns a Kotlin source into tokens. It never drops code: everything
// that is not whitespace or a comment ends up in a token.
type ktLexer struct {
	src  string
	i    int
	line int
	toks []token
	mask []byte // set only by maskKotlin: a copy of src in which blank erases string text (ADR-0053)

	comments []span // every comment, in source order, also those inside a template
	words    bool   // join ASCII word characters to one token, for lexKotlinWords
	plainTo  int    // no string starts at a `$` before this index (dollarPrefixedString)
	depth    int    // open templates around l.i
}

// span is the byte range src[from:to].
type span struct{ from, to int }

// maxTemplateDepth bounds the recursion over templates in templates
// (SPEC-EXTRACT-001): deeper, the file counts as unreadable instead of
// exhausting the stack.
const maxTemplateDepth = 200

// blank erases src[from:to] in the mask, keeping line ends; without a mask it
// does nothing, so the lexer's other users see no change.
func (l *ktLexer) blank(from, to int) {
	if l.mask != nil {
		blankBytes(l.mask, from, to)
	}
}

// lexKotlin lexes src. A literal, comment or template still open at EOF is an
// error — the file cannot be split, and it never turns silently green.
func lexKotlin(src string) ([]token, error) {
	l := &ktLexer{src: strings.TrimPrefix(src, "\uFEFF"), line: 1}
	if err := l.run(true); err != nil {
		return nil, err
	}
	return l.toks, nil
}

// lexKotlinWords is lexKotlin for ktItems, which joins code runes to words
// anyway: the same items from far fewer tokens, because it runs on every Kotlin
// file of a scan (ADR-0060).
func lexKotlinWords(src string) ([]token, error) {
	l := &ktLexer{src: strings.TrimPrefix(src, "\uFEFF"), line: 1, words: true}
	l.toks = make([]token, 0, len(l.src)/4)
	if err := l.run(true); err != nil {
		return nil, err
	}
	return l.toks, nil
}

func isWordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// run steps through the whole source. A shebang line is skipped; it is no
// comment.
func (l *ktLexer) run(emit bool) error {
	if strings.HasPrefix(l.src, "#!") {
		l.skipLineComment()
	}
	for l.i < len(l.src) {
		if err := l.step(emit); err != nil {
			return err
		}
	}
	return nil
}

// step consumes one element at l.i. With emit=false it only advances — the mode
// a template expression is scanned in, because its text is already part of the
// enclosing literal, and the mode maskKotlin and stripKotlin scan a whole file
// in.
func (l *ktLexer) step(emit bool) error {
	c := l.src[l.i]
	switch {
	case isSpaceByte(c):
		ws := wsBlank
		nl := l.consumeSpace()
		if nl {
			ws = wsLineEnd
		}
		l.space(emit, nl, ws)
	case strings.HasPrefix(l.src[l.i:], "/*"):
		from := l.i
		nl, err := l.skipBlockComment()
		if err != nil {
			return err
		}
		l.comments = append(l.comments, span{from, l.i})
		l.space(emit, nl, wsNone)
	case strings.HasPrefix(l.src[l.i:], "//"):
		from := l.i
		l.skipLineComment()
		l.comments = append(l.comments, span{from, l.i})
		l.space(emit, false, wsNone)
	case c == '$' && l.dollarPrefixedString():
		return l.literal(emit, l.lexString)
	case c == '"':
		return l.literal(emit, l.lexString)
	case c == '\'':
		return l.literal(emit, l.lexChar)
	case c == '`':
		return l.literal(emit, l.lexBacktick)
	default:
		text := l.code()
		if emit {
			l.toks = append(l.toks, token{kind: tkCode, text: text, line: l.line})
		}
	}
	return nil
}

// code consumes one code rune, or with words a run of ASCII word characters.
func (l *ktLexer) code() string {
	from := l.i
	for l.words && l.i < len(l.src) && isWordByte(l.src[l.i]) {
		l.i++
	}
	if l.i > from {
		return l.src[from:l.i]
	}
	r, size := utf8.DecodeRuneInString(l.src[l.i:])
	l.i += size
	return string(r)
}

// literal runs a literal scanner and records its verbatim text as one token.
func (l *ktLexer) literal(emit bool, scan func() error) error {
	start, line := l.i, l.line
	if err := scan(); err != nil {
		return err
	}
	if emit {
		l.toks = append(l.toks, token{kind: tkLit, text: l.src[start:l.i], line: line})
	}
	return nil
}

// space records whitespace, merging with a preceding space token.
func (l *ktLexer) space(emit, nl bool, ws wsKind) {
	if !emit {
		return
	}
	if n := len(l.toks); n > 0 && l.toks[n-1].kind == tkSpace {
		l.toks[n-1].nl = l.toks[n-1].nl || nl
		l.toks[n-1].ws = max(l.toks[n-1].ws, ws)
		return
	}
	l.toks = append(l.toks, token{kind: tkSpace, line: l.line, nl: nl, ws: ws})
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\f' || c == '\r' || c == '\n' }

// lineEnd consumes one line end at l.i (LF, CRLF or a lone CR) and reports
// whether there was one.
func (l *ktLexer) lineEnd() bool {
	switch {
	case strings.HasPrefix(l.src[l.i:], "\r\n"):
		l.i += 2
	case l.src[l.i] == '\r' || l.src[l.i] == '\n':
		l.i++
	default:
		return false
	}
	l.line++
	return true
}

func (l *ktLexer) consumeSpace() bool {
	nl := false
	for l.i < len(l.src) && isSpaceByte(l.src[l.i]) {
		if l.lineEnd() {
			nl = true
			continue
		}
		l.i++
	}
	return nl
}

func (l *ktLexer) skipLineComment() {
	for l.i < len(l.src) && l.src[l.i] != '\n' && l.src[l.i] != '\r' {
		l.i++
	}
}

// skipBlockComment consumes a NESTED block comment (every /* opens, every */
// closes a level).
func (l *ktLexer) skipBlockComment() (bool, error) {
	startLine, depth, nl := l.line, 0, false
	for l.i < len(l.src) {
		switch {
		case strings.HasPrefix(l.src[l.i:], "/*"):
			depth++
			l.i += 2
		case strings.HasPrefix(l.src[l.i:], "*/"):
			depth--
			l.i += 2
			if depth == 0 {
				return nl, nil
			}
		case l.lineEnd():
			nl = true
		default:
			l.i++
		}
	}
	return false, fmt.Errorf("in Zeile %d: Block-Kommentar nicht geschlossen", startLine)
}

// dollarPrefixedString reports whether the `$` run at l.i directly precedes a
// `"` — then it is a string's dollar prefix (SPEC-EXTRACT-001), not code. A run
// that is code is remembered up to its end, so that it is read only once.
func (l *ktLexer) dollarPrefixedString() bool {
	if l.i < l.plainTo {
		return false
	}
	j := l.i
	for j < len(l.src) && l.src[j] == '$' {
		j++
	}
	if j < len(l.src) && l.src[j] == '"' {
		return true
	}
	l.plainTo = j
	return false
}

// lexString scans a (raw) string with optional dollar prefix of length n ≥ 1.
func (l *ktLexer) lexString() error {
	start, n := l.i, 0
	for l.src[l.i] == '$' {
		n++
		l.i++
	}
	if n == 0 {
		n = 1
	}
	startLine := l.line
	if strings.HasPrefix(l.src[l.i:], `"""`) {
		l.i += 3
		l.blank(start, l.i)
		return l.stringBody(n, true, startLine)
	}
	l.i++
	l.blank(start, l.i)
	return l.stringBody(n, false, startLine)
}

// stringBody scans up to the closing delimiter. A template starts only where a
// run of at least n unescaped `$` stands before `{`; the run is counted FORWARD
// while lexing, so an escaped `\$` is content and ends a run (SPEC-EXTRACT-001).
func (l *ktLexer) stringBody(n int, raw bool, startLine int) error {
	unclosed := fmt.Errorf("in Zeile %d: Zeichenkette nicht geschlossen", startLine)
	for l.i < len(l.src) {
		done, ok, err := l.stringStep(n, raw)
		switch {
		case err != nil:
			return err
		case !ok:
			return unclosed
		case done:
			return nil
		}
	}
	return unclosed
}

// stringStep consumes one element of a string body. done reports the closing
// delimiter; ok=false reports a line end or a trailing escape in a one-line
// string — the string is unclosed.
func (l *ktLexer) stringStep(n int, raw bool) (done, ok bool, err error) {
	c := l.src[l.i]
	switch {
	case c == '"' && raw:
		s := l.i
		done := l.rawClose()
		l.blank(s, l.i)
		return done, true, nil
	case c == '"':
		l.blank(l.i, l.i+1)
		l.i++
		return true, true, nil
	case c == '\\' && !raw:
		if l.i+1 >= len(l.src) || l.src[l.i+1] == '\n' || l.src[l.i+1] == '\r' {
			return false, false, nil
		}
		l.blank(l.i, l.i+2)
		l.i += 2
	case c == '$':
		return false, true, l.dollarRun(n)
	case l.lineEnd():
		return false, raw, nil
	default:
		l.blank(l.i, l.i+1)
		l.i++
	}
	return false, true, nil
}

// rawClose consumes the quote run at l.i. A run of at least three closes the raw
// string — surplus quotes before the last three belong to the content
// (SPEC-EXTRACT-001); a shorter run is content and the string goes on.
func (l *ktLexer) rawClose() bool {
	k := 0
	for l.i < len(l.src) && l.src[l.i] == '"' {
		k++
		l.i++
	}
	return k >= 3
}

// dollarRun consumes a run of `$`; if it is at least n long, a following name is
// a simple template and consumed whole, a following backtick identifier is one
// too, and a following `{` opens a template whose expression is scanned to its
// closing brace. The `$` themselves are string text and blanked in mask mode.
func (l *ktLexer) dollarRun(n int) error {
	start, run := l.i, 0
	for l.i < len(l.src) && l.src[l.i] == '$' {
		run++
		l.i++
	}
	l.blank(start, l.i)
	if run >= n && l.i < len(l.src) {
		if k := identLen(l.src[l.i:]); k > 0 {
			// a simple template $name: the name is code (ADR-0053 point 3); its
			// characters are never a delimiter, so consuming them here changes
			// nothing about where the string ends
			l.i += k
			return nil
		}
	}
	if run >= n && l.backtickName() {
		// $`name` is a template too: a `"` inside the backtick identifier does
		// not end the string (Review slice-210 F-2, SPEC-EXTRACT-001)
		return l.lexBacktick()
	}
	if run < n || l.i >= len(l.src) || l.src[l.i] != '{' {
		return nil
	}
	return l.templateExpr()
}

// backtickName reports whether a backtick identifier starts at l.i: at least one
// character and a closing backtick on the same line. Otherwise the backtick in a
// string is text, as in the Kotlin grammar.
func (l *ktLexer) backtickName() bool {
	if l.i >= len(l.src) || l.src[l.i] != '`' {
		return false
	}
	n := strings.IndexAny(l.src[l.i+1:], "`\r\n")
	return n > 0 && l.src[l.i+1+n] == '`'
}

// templateExpr scans a ${…} expression from its opening brace to the matching
// closing one; the expression may hold strings, comments and braces of its own.
func (l *ktLexer) templateExpr() error {
	startLine := l.line
	if l.depth == maxTemplateDepth {
		return fmt.Errorf("in Zeile %d: Vorlagen tiefer als %d Ebenen verschachtelt", startLine, maxTemplateDepth)
	}
	l.depth++
	defer func() { l.depth-- }()
	l.i++
	for depth := 1; ; {
		if l.i >= len(l.src) {
			return fmt.Errorf("in Zeile %d: Vorlage ${…} nicht geschlossen", startLine)
		}
		switch l.src[l.i] {
		case '{':
			depth++
			l.i++
		case '}':
			depth--
			l.i++
			if depth == 0 {
				return nil
			}
		default:
			if err := l.step(false); err != nil {
				return err
			}
		}
	}
}

// lexChar scans a char literal; a backslash escapes the next byte, so '{' and
// an escaped quote are literals, not code.
func (l *ktLexer) lexChar() error {
	start, startLine := l.i, l.line
	for l.i++; l.i < len(l.src); l.i++ {
		switch l.src[l.i] {
		case '\\':
			if l.i+1 >= len(l.src) || l.src[l.i+1] == '\n' || l.src[l.i+1] == '\r' {
				return fmt.Errorf("in Zeile %d: Zeichen-Literal nicht geschlossen", startLine)
			}
			l.i++
		case '\'':
			l.i++
			l.blank(start, l.i)
			return nil
		case '\n', '\r':
			return fmt.Errorf("in Zeile %d: Zeichen-Literal nicht geschlossen", startLine)
		}
	}
	return fmt.Errorf("in Zeile %d: Zeichen-Literal nicht geschlossen", startLine)
}

// lexBacktick scans a backtick identifier as one token.
func (l *ktLexer) lexBacktick() error {
	startLine := l.line
	for l.i++; l.i < len(l.src); l.i++ {
		switch l.src[l.i] {
		case '`':
			l.i++
			return nil
		case '\n', '\r':
			return fmt.Errorf("in Zeile %d: Backtick-Bezeichner nicht geschlossen", startLine)
		}
	}
	return fmt.Errorf("in Zeile %d: Backtick-Bezeichner nicht geschlossen", startLine)
}

// charClass is the whitespace-folding class of SPEC-EXTRACT-001 step 2: word
// characters and operator characters keep ONE space between two of their own
// class; everything else (brackets, `, ; .`, literals) drops it.
type charClass int

const (
	clsNone charClass = iota
	clsWord
	clsOp
)

func classOf(r rune) charClass {
	switch {
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
		return clsWord
	case strings.ContainsRune("()[]{},;.\"'`", r):
		return clsNone
	default:
		return clsOp
	}
}
