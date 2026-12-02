package core

import (
	"errors"
	"testing"
)

// tfile is a scanned file of a target_by_file case; its layer is the one a
// source file would get (LayerOf), as the scan computes it.
type tfile struct {
	path  string
	decls []string
}

const kt = "src/main/kotlin/dev/example"

func tbfFiles(layers []Layer, fs []tfile) []FileImports {
	var out []FileImports
	for _, f := range fs {
		out = append(out, FileImports{Path: f.path, Layer: LayerOf(f.path, layers), Language: "kotlin", Declarations: f.decls})
	}
	return out
}

func tbfLayers(ls ...string) []Layer { // name, glob, name, glob, …
	var out []Layer
	for i := 0; i+1 < len(ls); i += 2 {
		out = append(out, Layer{Name: ls[i], Globs: []string{ls[i+1]}})
	}
	return out
}

// TestTargetByFile_Table — ADR-0054 example table, rows 1–19 (target layer of
// one import without and with the switch). A row marked same keeps the result
// without the switch; ambiguous is the existing fail-closed Exit 2.
func TestTargetByFile_Table(t *testing.T) {
	two := []string{"app/" + kt, "adapters/persistence/" + kt}
	cases := []struct {
		name      string
		layers    []Layer
		files     []tfile
		roots     []string
		sym       string
		off, on   string
		same      bool // with the switch: not decidable or no carrier — as without
		ambiguous bool // with the switch: Exit 2
	}{
		{"1 issue #24: ** in the middle", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**", "persistence", "adapters/persistence/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.Secret", "", "app-internal", false, false},
		{"2 a file in the enclosing layer", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/api/Public.kt", []string{"Public"}}}, two, "dev.example.app.api.Public", "app", "app", false, false},
		{"3a phantom, one root: prefix", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/api/Public.kt", []string{"Public"}}}, two[:1], "dev.example.app.api.Ghost", "app", "app", true, false},
		{"3b phantom, two roots: only the directory exists (tier 1), prefix", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/api/Public.kt", []string{"Public"}}}, two, "dev.example.app.api.Ghost", "app", "app", true, false},
		{"5 package import: only the directory", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.", "", "", true, false},
		{"6 module prefix: the file is in no layer", tbfLayers("core", "internal/core/**", "app", "app/**"),
			[]tfile{{"svc/internal/core/Order.kt", []string{"Order"}}}, []string{"svc", "app"}, "dev.example.internal.core.Order", "core", "", false, false},
		{"7 ** first as the only match", tbfLayers("internal-only", "**/internal/**", "app", "app/**"),
			[]tfile{{"x/y/internal/Secret.kt", []string{"Secret"}}}, []string{"x", "app"}, "dev.example.y.internal.Secret", "", "internal-only", false, false},
		{"8 ** first next to app/**: the longer literal head wins", tbfLayers("ain", "**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.Secret", "app", "app", false, false},
		{"9 a single * in the middle", tbfLayers("app-internal", "app/src/*/kotlin/dev/example/app/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.Secret", "", "app-internal", false, false},
		{"10 two **", tbfLayers("app-impl", "app/**/internal/**/impl/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/x/impl/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.x.impl.Secret", "", "app-impl", false, false},
		{"11 equal literal head, app declared first", tbfLayers("app", "app/**", "app-internal", "app/**/internal/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}}, two, "dev.example.app.internal.Secret", "", "app", false, false},
		{"13 declared in a file of another name", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Helpers.kt", []string{"secret"}}}, two, "dev.example.app.internal.secret", "", "app-internal", false, false},
		{"14 a same-named file that does not declare", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Foo.kt", []string{"Bar"}}}, two, "dev.example.app.internal.Foo", "", "app-internal", false, false},
		{"14b declaring file beats the same-named file (tier 3 before 2)", tbfLayers("app-other", "app/**/Other.kt", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/api/Foo.kt", []string{"Bar"}}, {"app/" + kt + "/app/api/Other.kt", []string{"Foo"}}}, two, "dev.example.app.api.Foo", "app", "app-other", false, false},
		{"5b package import next to a file named like the package", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}, {"app/" + kt + "/app/internal.kt", nil}}, two, "dev.example.app.internal.", "", "", true, false},
		{"15b Foo.kt and Foo.java in different layers, default is a layer", tbfLayers("app-java", "app/**/*.java", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/api/Foo.kt", nil}, {"app/" + kt + "/app/api/Foo.java", nil}}, two, "dev.example.app.api.Foo", "app", "app", true, false},
		{"15c one layer next to none (Foo.kt in a layer, Foo.java in none)", tbfLayers("app-kt", "app/**/*.kt"),
			[]tfile{{"app/" + kt + "/app/api/Foo.kt", nil}, {"app/" + kt + "/app/api/Foo.java", nil}}, two, "dev.example.app.api.Foo", "", "", true, false},
		{"15 Foo.kt and Foo.java in different layers", tbfLayers("app-java", "app/**/*.java", "app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Foo.kt", nil}, {"app/" + kt + "/app/internal/Foo.java", nil}}, two, "dev.example.app.internal.Foo", "", "", true, false},
		{"16 overload in two files of one layer", tbfLayers("app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Helpers.kt", []string{"secret"}}, {"app/" + kt + "/app/internal/Utils.kt", []string{"secret"}}}, two, "dev.example.app.internal.secret", "", "app-internal", false, false},
		{"17 overload in two files of different layers", tbfLayers("app-utils", "app/**/Utils.kt", "app-internal", "app/**/internal/**", "app", "app/**"),
			[]tfile{{"app/" + kt + "/app/internal/Helpers.kt", []string{"secret"}}, {"app/" + kt + "/app/internal/Utils.kt", []string{"secret"}}}, two, "dev.example.app.internal.secret", "", "", true, false},
		{"18 two roots, the same symbol in one layer", tbfLayers("app", "app/**"),
			[]tfile{{"app/common/" + kt + "/app/Clock.kt", []string{"Clock"}}, {"app/jvm/" + kt + "/app/Clock.kt", []string{"Clock"}}},
			[]string{"app/common/" + kt, "app/jvm/" + kt}, "dev.example.app.Clock", "app", "app", false, false},
		{"19 two roots, the same symbol in two layers", tbfLayers("ain", "jvm/**/internal/**", "com", "common/**", "jvm", "jvm/**"),
			[]tfile{{"common/" + kt + "/internal/Secret.kt", []string{"Secret"}}, {"jvm/" + kt + "/internal/Secret.kt", []string{"Secret"}}},
			[]string{"common/" + kt, "jvm/" + kt}, "dev.example.internal.Secret", "com", "", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := tbfFiles(c.layers, c.files)
			idx := newFileIndex(files)
			res := ResolutionConfig{Mode: "fixed-root", PackageBase: "dev.example", Roots: c.roots}
			got, _, err := targetLayer(c.sym, "adapters/persistence/Peek.kt", c.layers, res, idx)
			if err != nil || got != c.off {
				t.Fatalf("ohne Schalter: got %q err %v, want %q", got, err, c.off)
			}
			res.TargetByFile = true
			got, _, err = targetLayer(c.sym, "adapters/persistence/Peek.kt", c.layers, res, idx)
			var amb *AmbiguousResolution
			switch {
			case c.ambiguous:
				if !errors.As(err, &amb) {
					t.Fatalf("mit Schalter: Exit 2 erwartet, got %q err %v", got, err)
				}
			case err != nil:
				t.Fatalf("mit Schalter: unerwarteter Fehler %v", err)
			case c.same && got != c.off:
				t.Fatalf("mit Schalter: wie ohne (%q) erwartet, got %q", c.off, got)
			case !c.same && got != c.on:
				t.Fatalf("mit Schalter: got %q, want %q", got, c.on)
			}
		})
	}
}

// TestLayerOfTarget_FileEvidence — ADR-0054 point 4: a candidate a file carries
// outranks every literal prefix, so among candidates of one layer it is kept.
func TestLayerOfTarget_FileEvidence(t *testing.T) {
	layers := tbfLayers("app-internal", "app/**/internal/**", "app", "app/**")
	files := tbfFiles(layers, []tfile{{"app/" + kt + "/app/api/Public.kt", []string{"Public"}}})
	idx := newFileIndex(files)
	cand := "app/" + kt + "/app/api/Public"
	res := ResolutionConfig{Mode: "fixed-root", TargetByFile: true}
	byFile, nFile := layerOfTarget(cand, layers, res, idx)
	byPrefix, nPrefix := layerOfCand(cand, layers)
	if byFile != "app" || byPrefix != "app" || nFile <= nPrefix {
		t.Fatalf("Datei %q/%d muss vor Präfix %q/%d rangieren", byFile, nFile, byPrefix, nPrefix)
	}
	res.TargetByFile = false
	if l, n := layerOfTarget(cand, layers, res, idx); l != byPrefix || n != nPrefix {
		t.Fatalf("ohne Schalter: %q/%d, erwartet %q/%d", l, n, byPrefix, nPrefix)
	}
}

// TestTargetByFile_Candidate — ADR-0054 point 4: two candidates of one layer,
// both carried by a file: the earliest root's candidate is kept.
func TestTargetByFile_Candidate(t *testing.T) {
	layers := tbfLayers("app", "app/**")
	files := tbfFiles(layers, []tfile{{"app/common/" + kt + "/app/Clock.kt", []string{"Clock"}}, {"app/jvm/" + kt + "/app/Clock.kt", []string{"Clock"}}})
	res := ResolutionConfig{Mode: "fixed-root", PackageBase: "dev.example", TargetByFile: true, Roots: []string{"app/common/" + kt, "app/jvm/" + kt}}
	l, cand, err := targetLayer("dev.example.app.Clock", "x/Peek.kt", layers, res, newFileIndex(files))
	if err != nil || l != "app" || cand != "app/common/"+kt+"/app/Clock" {
		t.Fatalf("got %q %q %v, want app und die erste Wurzel", l, cand, err)
	}
}

// TestLayerResolutions_TargetByFile — ADR-0054 point 5: the resolution
// diagnostic reads the target layer through the same entry.
func TestLayerResolutions_TargetByFile(t *testing.T) {
	layers := tbfLayers("app-internal", "app/**/internal/**", "app", "app/**", "persistence", "adapters/persistence/**")
	files := tbfFiles(layers, []tfile{{"app/" + kt + "/app/internal/Secret.kt", []string{"Secret"}}, {"adapters/persistence/" + kt + "/persistence/Peek.kt", nil}})
	files[1].Language = "kotlin"
	files[1].Imports = []Import{{Symbol: "dev.example.app.internal.Secret", Line: 3}}
	res := ResolutionConfig{Mode: "fixed-root", PackageBase: "dev.example", Roots: []string{"app/" + kt, "adapters/persistence/" + kt}}
	count := func(on bool) int {
		res.TargetByFile = on
		m := Model{Layers: layers, Resolution: map[string]ResolutionConfig{"kotlin": res}}
		for _, r := range LayerResolutions(m, files) {
			if r.Layer == "persistence" {
				return r.Resolved
			}
		}
		return -1
	}
	if off, on := count(false), count(true); off != 0 || on != 1 {
		t.Fatalf("Resolved ohne %d (erwartet 0), mit %d (erwartet 1)", off, on)
	}
}
