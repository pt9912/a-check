package core

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// This file holds the two coverage rules of AC-FA-RULE-016 (ADR-0052): with
// coverage: fail every file of the coverage diagnosis is a finding
// layer-unassigned; with strict: true in resolution.<lang> every roots entry
// without a scanned file of that language below it is a finding root-unmatched.

// CoverageFindings returns one finding layer-unassigned per file UncoveredFiles
// names — the same set as the coverage notice, which the CLI then leaves out
// (ADR-0052 point 1). Without coverage: fail it returns nothing.
func CoverageFindings(m Model, files []FileImports) []Finding {
	if !m.Coverage {
		return nil
	}
	var out []Finding
	for _, p := range UncoveredFiles(m, files) {
		out = append(out, Finding{Path: p, Line: 1, Rule: "layer-unassigned", Msg: "Datei liegt in keiner Schicht"})
	}
	return out
}

// RootFindings returns one finding root-unmatched per roots entry of a strict
// resolution under which no scanned file of that language lies, located at the
// entry's line in configPath (ADR-0052 point 2). The entry is compared cleaned
// like the resolution cleans its candidates (path.Clean), so ./a/ and a are the
// same root; the message names it as written. Byte-identical findings (one entry
// twice on one line) appear once.
func RootFindings(m Model, files []FileImports, configPath string) []Finding {
	var out []Finding
	for _, lang := range sortedResolutionLangs(m.Resolution) {
		rc := m.Resolution[lang]
		if !rc.Strict {
			continue
		}
		for i, raw := range rc.RootsRaw {
			if rootHasFile(raw, lang, files) {
				continue
			}
			out = append(out, Finding{Path: configPath, Line: rc.RootLines[i], Rule: "root-unmatched",
				Msg: fmt.Sprintf("resolution.%s: unter dem roots-Eintrag %s liegt keine gescannte Datei", lang, OneLine(raw))})
		}
	}
	out = dedupeFindings(out)
	sortFindings(out)
	return out
}

// rootHasFile reports whether a scanned file of lang lies under the cleaned
// root: its path equals the root or starts with root/; "." holds every file.
func rootHasFile(raw, lang string, files []FileImports) bool {
	root := path.Clean(raw)
	for _, f := range files {
		if f.Language != lang {
			continue
		}
		if root == "." || f.Path == root || strings.HasPrefix(f.Path, root+"/") {
			return true
		}
	}
	return false
}

func sortedResolutionLangs(res map[string]ResolutionConfig) []string {
	out := make([]string, 0, len(res))
	for k := range res {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
