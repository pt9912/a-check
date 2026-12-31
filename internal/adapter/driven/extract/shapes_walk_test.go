package extract

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

func TestDirCanHoldMatch(t *testing.T) { // AC-FA-RULE-012, AC-FA-EXTRACT-002: das Prädikat der files-Suche; dass globFiles es anwendet, prüft tools/image-test.sh (7)
	for _, c := range []struct {
		dir, glob string
		want      bool
	}{
		{".", "m.kts", true},
		{"cache", "m.kts", false},
		{"m.kts", "m.kts", false}, // das letzte Segment nennt eine Datei
		{"cache", "m*.kts", false},
		{"cache", "*/m.kts", true},
		{"cache/zu", "*/m.kts", false},
		{"app", "app/m.kts", true},
		{"app/sub", "app/m.kts", false},
		{"ap", "a?/x/m.kts", true},
		{"app", "a?/x/m.kts", false},
		{"ap/x", "a?/x/m.kts", true},
		{"ap/y", "a?/x/m.kts", false},
		{"cache/zu", "**/m.kts", true},
		{"app/a/b", "app/**", true},
		{"app/a/b", "app/**/m.kts", true},
		{"web/a", "app/**/m.kts", false},
		{"xa/b/c", "x**/m.kts", true}, // ** mitten im Segment überspannt Verzeichnisse
		{"a/xb/c", "*/x**.kts", true},
		{"cache", "x**/m.kts", false}, // der Text vor ** muss passen
		{"a/yb/c", "*/x**.kts", false},
		{"cache", "c?c**/m.kts", true},
		{"cache", "***", true},
		{"a\nb", "**/*/m.kts", true}, // Zeilenumbruch im Namen: * trifft ihn, ** nicht
		{"a\nb", "a**/m.kts", true},
	} {
		if got := dirCanHoldMatch(c.dir, c.glob); got != c.want {
			t.Errorf("dirCanHoldMatch(%q, %q) = %v, want %v", c.dir, c.glob, got, c.want)
		}
	}
}

// Vergleichsmaßstab ist der volle Durchlauf: jede reguläre Datei außerhalb von
// .git gegen den Glob. Die Suche mit Beschneidung liefert dieselben Dateien.
func TestGlobFilesEqualsFullWalk(t *testing.T) { // AC-QA-02: kein Treffer geht still verloren
	root := t.TempDir()
	names := []string{"a", "ab", "a\nb"}
	dirs := []string{"."}
	for _, a := range names {
		dirs = append(dirs, a)
		for _, b := range names {
			dirs = append(dirs, a+"/"+b, a+"/"+b+"/a")
		}
	}
	dirs = append(dirs, ".git", "a/.git")
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"m.kts", "am.kts", "x"} {
			if err := os.WriteFile(filepath.Join(root, d, f), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	var all []string
	if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if err == nil && !d.IsDir() && !strings.Contains("/"+rel, "/.git/") {
			all = append(all, rel)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	segs := []string{"a", "ab", "a?", "?", "*", "a*", "**", "a**", "**b", "a**b", "a***", "m.kts", "*.kts", "***"}
	globs := slices.Clone(segs)
	for level, from := 0, segs; level < 2; level++ {
		var next []string
		for _, g := range from {
			for _, s := range segs {
				next = append(next, g+"/"+s)
			}
		}
		globs, from = append(globs, next...), next
	}
	hits := 0
	for _, g := range globs {
		var want []string
		for _, rel := range all {
			if core.MatchGlobs(rel, []string{g}) {
				want = append(want, rel)
			}
		}
		got, err := globFiles(root, g)
		if err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("Glob %q: Suche %v, voller Durchlauf %v", g, got, want)
		}
		hits += len(want)
	}
	if hits < 1000 {
		t.Fatalf("nur %d Treffer im Vergleich — der Baum prüft zu wenig", hits)
	}
}
