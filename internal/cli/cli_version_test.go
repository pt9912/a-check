package cli_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// AC-FA-CLI-004 Happy: genau eine Zeile "a-check <wert>" auf stdout, stderr leer,
// Exit 0, zwei Laeufe gleich. Welchen Wert der Bau einsetzt, prueft der
// Image-Test, nicht dieser Test.
func TestVersionAusgabe(t *testing.T) {
	var first string
	for i, args := range [][]string{{"--version"}, {"--version"}, {"--version", "--version"}} {
		var out, errb bytes.Buffer
		if code := cli.Run(args, &out, &errb); code != 0 {
			t.Fatalf("%v: exit %d, want 0", args, code)
		}
		if !regexp.MustCompile(`\Aa-check [^\s]+\n\z`).MatchString(out.String()) {
			t.Errorf("%v: stdout %q, want genau eine Zeile \"a-check <version>\"", args, out.String())
		}
		if errb.Len() != 0 {
			t.Errorf("%v: stderr nicht leer: %q", args, errb.String())
		}
		if i == 0 {
			first = out.String()
		} else if out.String() != first {
			t.Errorf("%v: %q weicht vom ersten Lauf %q ab", args, out.String(), first)
		}
	}
}

// AC-FA-CLI-004 Boundary: Ausgabe und Exit-Code sind mit einer ungueltigen
// .a-check.yml im Arbeitsverzeichnis dieselben. Die Scan-Wurzel /src liegt
// ausserhalb dieses Tests; sie prueft der Image-Test (1c).
func TestVersionLiestKeineKonfiguration(t *testing.T) {
	var want, wantErr bytes.Buffer
	cli.Run([]string{"--version"}, &want, &wantErr)
	t.Chdir(writeRepo(t, map[string]string{".a-check.yml": "kein: schema\n"}))
	var out, errb bytes.Buffer
	if code := cli.Run([]string{"--version"}, &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("exit %d, stderr %q; want 0 und leer", code, errb.String())
	}
	if out.String() != want.String() {
		t.Errorf("stdout %q, want %q", out.String(), want.String())
	}
}

// AC-FA-CLI-004 Negative: --version steht allein. Jeder aufgefuehrte Aufruf endet
// mit Exit 2, leerem stdout und der genannten Meldung; das gilt auch fuer einen
// Schalter nach dem Positionsargument.
func TestVersionStehtAllein(t *testing.T) {
	const allein = "--version steht allein"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--version", "--print-config"}, allein},
		{[]string{"--version", "--print-mk"}, allein},
		{[]string{"--print-mk", "--version"}, allein},
		{[]string{"--version", "--print-graph"}, allein},
		{[]string{"--version", "/src"}, allein},
		{[]string{"--version", "/src", "--help"}, allein},
		{[]string{"/src", "--version"}, allein},
		{[]string{"/src", "-version"}, allein},
		{[]string{"--print-graph", "/src", "--version"}, allein},
		{[]string{"--version", "--bogus"}, "Benutzerhandbuch"},
	} {
		var out, errb bytes.Buffer
		if code := cli.Run(tc.args, &out, &errb); code != 2 {
			t.Errorf("%v: exit %d, want 2", tc.args, code)
		}
		if out.Len() != 0 {
			t.Errorf("%v: stdout nicht leer: %q", tc.args, out.String())
		}
		if !strings.Contains(errb.String(), tc.want) {
			t.Errorf("%v: stderr ohne %q: %q", tc.args, tc.want, errb.String())
		}
	}
}

// SPEC-CLI-001: --help geht vor --version, in beiden Reihenfolgen.
func TestVersionHilfeGehtVor(t *testing.T) {
	for _, args := range [][]string{{"--version", "--help"}, {"--help", "--version"}} {
		var out, errb bytes.Buffer
		if code := cli.Run(args, &out, &errb); code != 0 {
			t.Errorf("%v: exit %d, want 0", args, code)
		}
		if out.Len() != 0 || !strings.Contains(errb.String(), "Aufruf:") {
			t.Errorf("%v: want nur die Usage auf stderr; stdout %q, stderr %q", args, out.String(), errb.String())
		}
	}
}
