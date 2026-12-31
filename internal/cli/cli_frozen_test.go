package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// TestFrozenText_V0270 — ADR-0055, Fitness Function: without an id stdout and
// stderr equal the output of the PUBLISHED image v0.27.0, byte for byte. The
// tree hinweise triggers all seven notices, the tree regeln the other rules.
// The expected files come from that image, never from the code under test.
func TestFrozenText_V0270(t *testing.T) {
	read := func(p ...string) string {
		b, err := os.ReadFile(filepath.Join(append([]string{"testdata", "v0.27.0"}, p...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, name := range []string{"hinweise", "regeln"} {
		var out, errb bytes.Buffer
		code := cli.Run([]string{filepath.Join("testdata", "v0.27.0", name, "tree")}, &out, &errb)
		if want := read(name, "stdout.txt"); code != 1 || out.String() != want {
			t.Errorf("%s: exit %d, stdout\n%s\nwant\n%s", name, code, out.String(), want)
		}
		if want := read(name, "stderr.txt"); errb.String() != want {
			t.Errorf("%s: stderr\n%s\nwant\n%s", name, errb.String(), want)
		}
	}
	if n := strings.Count(read("hinweise", "stderr.txt"), "Hinweis: "); n != 8 { // the resolution notice has one line per layer, here two
		t.Errorf("sieben Hinweise in acht Zeilen erwartet, %d eingefroren", n)
	}
}
