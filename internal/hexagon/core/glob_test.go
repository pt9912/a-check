package core

import "testing"

func TestGlobCharacters(t *testing.T) { // AC-FA-CONF-001: ein wörtliches Zeichen trifft dasselbe Zeichen, auch außerhalb von ASCII
	for _, c := range []struct {
		glob, path string
		want       bool
	}{
		{"für/**", "für/a/a.go", true},
		{"für/**", "fur/a/a.go", false},
		{"für/**", "f\u00c3\u00bcr/a.go", false}, // die beiden Bytes von ü als eigene Zeichen
		{"a/日本.go", "a/日本.go", true},
		{"a/𝄞/*.go", "a/𝄞/x.go", true},
		{"ü*/x", "übung/x", true},
		{"*ü/x", "menü/x", true},
		{"ü?/x", "üß/x", true},
		{"ü?/x", "ü/x", false},
		{"**ü", "a/ü", true},
		{"ü/*", "ü/a/b", false}, // * und ? überspannen kein /, ** schon
		{"ü?b", "ü/b", false},
		{"ü/**", "ü/a/b", true},
		{"ü/**/b", "ü/b", true},
		{"ü/**", "ü/a\nb", false}, // ** trifft keinen Zeilenumbruch, * schon
		{"ü/*", "ü/a\nb", true},
		{"ü", "u\u0308", false}, // keine Unicode-Normalisierung
		{"a.b+ü", "a.b+ü", true},
		{"a.b+ü", "axb+ü", false},
		{"a\xffb", "a\xffb", true}, // ungültiges UTF-8 übersetzt ohne Absturz
		{"a\xffb", "ab", false},
	} {
		if got := MatchGlobs(c.path, []string{c.glob}); got != c.want {
			t.Errorf("MatchGlobs(%q, %q) = %v, want %v", c.path, c.glob, got, c.want)
		}
	}
}
