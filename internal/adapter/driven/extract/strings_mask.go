package extract

import (
	"fmt"
	"go/scanner"
	gotoken "go/token"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file masks strings for constructs entries with strings: ignore
// (AC-FA-RULE-011, ADR-0053): every string and character literal of a Kotlin or
// Go file is replaced byte for byte by spaces, delimiters included, line ends
// kept — so the line numbers of the hits stay. Kotlin template expressions and
// simple templates stay code. A file its lexer rejects, and every other
// language, is matched unmasked and its hits carry a form for the notice.

// The forms of a hit whose file was not masked (SPEC-EXTRACT-001, SPEC-CLI-001).
const (
	formStringsUnreadable = "Datei für Zeichenketten nicht lesbar"
	formStringsLanguage   = "Zeichenketten in %s nicht erkannt"
)

// constructHits reports every `constructs` match in the PREPARED source — the
// same comment-stripped text the imports and forbidden_constructs see, so a hit
// living only in a comment never fires (a declared divergence from a grep
// reference, AC-FA-RULE-011/ADR-0027) — or, for an entry with strings: ignore,
// in the source with its strings masked and then prepared the same way; the
// mask is built once per file, and only if an entry asks for it. It runs for
// EVERY scanned file, layer or not: the monopoly is a statement about the whole
// tree. Each hit carries the ENTRY INDEX (not the pattern text) so the rule
// engine decides the zone on the entry itself; entry-major iteration yields the
// (entry, line) order of SPEC-EXTRACT-001 without a sort.
func constructHits(prepared, raw, lang string, cs []core.Construct) []core.ConstructHit {
	if len(cs) == 0 {
		return nil
	}
	plain := strings.Split(prepared, "\n")
	var masked []string
	form, built := "", false
	var out []core.ConstructHit
	for e := range cs {
		lines, f := plain, ""
		if cs[e].IgnoreStrings {
			if !built {
				masked, form = maskedLines(lang, raw, plain)
				built = true
			}
			lines, f = masked, form
		}
		for i, ln := range lines {
			if text, ok := cs[e].Find(ln); ok {
				out = append(out, core.ConstructHit{Entry: e, Line: i + 1, Form: f, Text: text})
			}
		}
	}
	return out
}

// maskedLines returns the prepared lines of the masked source, or the plain
// lines and the form that says why the file could not be masked.
func maskedLines(lang, raw string, plain []string) ([]string, string) {
	var m string
	var ok bool
	switch lang {
	case "kotlin":
		m, ok = maskKotlin(raw)
	case "go":
		m, ok = maskGo(raw)
	default:
		return plain, fmt.Sprintf(formStringsLanguage, lang)
	}
	if !ok {
		return plain, formStringsUnreadable
	}
	return strings.Split(prepSource(lang, m), "\n"), ""
}

// maskKotlin runs the shapes lexer in mask mode (ADR-0053 point 3). A leading
// BOM is kept, so offsets and lines match the raw file; a lexer error is ok=false.
func maskKotlin(src string) (string, bool) {
	body := strings.TrimPrefix(src, "\uFEFF")
	l := &ktLexer{src: body, line: 1, mask: []byte(body)}
	if strings.HasPrefix(l.src, "#!") {
		l.skipLineComment()
	}
	for l.i < len(l.src) {
		if err := l.step(false); err != nil {
			return "", false
		}
	}
	return src[:len(src)-len(body)] + string(l.mask), true
}

// maskGo masks with the scanner of the standard library (ADR-0053 point 4). A
// raw string's end comes from the source: the scanner's literal drops carriage
// returns. Any scanner error is ok=false.
func maskGo(src string) (string, bool) {
	b := []byte(src)
	f := gotoken.NewFileSet().AddFile("", -1, len(b))
	bad := false
	var s scanner.Scanner
	s.Init(f, b, func(gotoken.Position, string) { bad = true }, 0)
	for {
		pos, tok, lit := s.Scan()
		if tok == gotoken.EOF {
			break
		}
		if tok != gotoken.STRING && tok != gotoken.CHAR {
			continue
		}
		off := f.Offset(pos)
		end := off + len(lit)
		if strings.HasPrefix(lit, "`") {
			k := strings.IndexByte(src[off+1:], '`')
			if k < 0 {
				return "", false
			}
			end = off + 1 + k + 1
		}
		blankBytes(b, off, end)
	}
	if bad {
		return "", false
	}
	return string(b), true
}

// blankBytes replaces b[from:to] by spaces, keeping line ends.
func blankBytes(b []byte, from, to int) {
	for i := from; i < to && i < len(b); i++ {
		if b[i] != '\n' && b[i] != '\r' {
			b[i] = ' '
		}
	}
}

// identLen returns the byte length of the Kotlin identifier at the start of s —
// a letter or _, then letters, digits and _ (Unicode, as Kotlin) — or 0.
func identLen(s string) int {
	n := 0
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		ok := r == '_' || unicode.IsLetter(r) || (n > 0 && unicode.IsDigit(r))
		if !ok {
			break
		}
		n += size
	}
	return n
}
