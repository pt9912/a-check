package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/cli"
)

// TestGlobsBeyondASCII runs one tree per glob-taking block three times: with an
// ASCII directory name, with a glob that misses it, and with a name of two-,
// three- and four-byte characters. The glob has an effect (first and second
// report differ), and the effect does not depend on the name (AC-FA-CONF-001).
func TestGlobsBeyondASCII(t *testing.T) {
	const ascii, other, wide = "buero-xyz", "anders", "büro-日𝄞"
	const lang, core, tail = "go: [\"**/*.go\"]", "\"*/core/**\"", ""
	config := func(lang, core, tail string) string {
		return "version: 1\nlanguages:\n  " + lang + "\nlayers:\n  core: {globs: [" + core + "], role: domain}\n" +
			"  adapters: {globs: [\"adapters/**\"], role: adapter}\nedges:\n  - {from: adapters, to: core}\n" + tail
	}
	run := func(cfg, dir, glob string) string {
		root := writeRepo(t, map[string]string{
			".a-check.yml":                 strings.ReplaceAll(cfg, "NAME", glob),
			dir + "/core/x.go":             "package core\n\nimport _ \"fix/adapters/y\"\n",
			dir + "/core/build.gradle.kts": "dependencies { implementation(project(\":adapters\")) }\n",
			"adapters/y.go":                "package adapters\n",
			"adapters/build.gradle.kts":    "plugins { }\n",
		})
		var out, errb bytes.Buffer
		code := cli.Run([]string{"--today", "2026-12-31", root}, &out, &errb)
		return strings.Join([]string{string(rune('0' + code)), out.String(), errb.String()}, "\n")
	}
	for name, cfg := range map[string]string{
		"languages":        config("go: [\"NAME/**/*.go\"]", core, tail),
		"layers":           config(lang, "\"NAME/core/**\"", tail),
		"exclude":          config(lang, core, "exclude: [\"NAME/**\"]\n"),
		"composition_root": config(lang, core, "composition_root: [\"NAME/**\"]\n"),
		"exceptions": config(lang, core, "exceptions:\n  - {id: EX-1, rule: core-impurity, scope: \"NAME/**\", owner: o, "+
			"reason: r, approved_by: a, expires: 2027-01-31}\n"),
		"shapes": config(lang, core, "shapes:\n  - {files: [\"NAME/core/*.kts\"], dialect: kotlin, mode: allow-statements, "+
			"allow: [\"plugins { }\"]}\n"),
		"build_edges": config(lang, core, "build_edges:\n  dialect: gradle-kotlin\n  files: [\"NAME/**/build.gradle.kts\", "+
			"\"adapters/build.gradle.kts\"]\n"),
	} {
		t.Run(name, func(t *testing.T) {
			want := run(cfg, ascii, ascii)
			if missed := run(cfg, ascii, other); missed == want {
				t.Fatalf("der Glob wirkt in dieser Fixture nicht:\n%s", want)
			}
			if got := strings.ReplaceAll(run(cfg, wide, wide), wide, ascii); got != want {
				t.Errorf("mit %s:\n%s\nmit %s:\n%s", wide, got, ascii, want)
			}
			t.Log(want)
		})
	}
}
