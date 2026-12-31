package core

import (
	"sort"
	"strconv"
	"strings"
)

// edgeSite is the first occurrence of an observed layer edge, by (path, line).
type edgeSite struct {
	path string
	line int
}

func (a edgeSite) before(b edgeSite) bool {
	if a.path != b.path {
		return a.path < b.path
	}
	return a.line < b.line
}

// CycleFindings is the rule cycle (AC-FA-RULE-013, ADR-0048): with cycles: fail,
// one finding per strongly connected group of at least two layers in the graph
// of OBSERVED edges — every import and build edge of a file outside
// composition_root whose source and target layers are set and different,
// allowed or not. It runs after the other rules and reads the same targets
// (importTarget); the sources get the file index of the multi-root resolution,
// the build files arrive pre-resolved.
func CycleFindings(m Model, sources, builds []FileImports) []Finding {
	if !m.Cycles {
		return nil
	}
	sites := map[[2]string]edgeSite{}
	collectEdges(m, sources, newFileIndex(sources), sites)
	collectEdges(m, builds, newFileIndex(nil), sites)
	adj := map[string][]string{}
	for e := range sites {
		adj[e[0]] = append(adj[e[0]], e[1])
	}
	var fs []Finding
	for _, c := range canonicalCycles(adj) {
		fs = append(fs, cycleFinding(c, sites))
	}
	return fs
}

// collectEdges adds the observed edges of files to sites, keeping the smallest
// (path, line) per edge. An ambiguous resolution was already exit 2 in Evaluate;
// here such an import simply contributes no edge.
func collectEdges(m Model, files []FileImports, idx fileIndex, sites map[[2]string]edgeSite) {
	for _, f := range files {
		if f.Layer == "" || matchesAny(f.Path, m.CompositionRoot) {
			continue
		}
		for _, imp := range f.Imports {
			tl, _, err := importTarget(m, f, imp, idx)
			if err != nil || tl == "" || tl == f.Layer {
				continue
			}
			k := [2]string{f.Layer, tl}
			site := edgeSite{path: f.Path, line: imp.Line}
			if old, ok := sites[k]; !ok || site.before(old) {
				sites[k] = site
			}
		}
	}
}

// cycleFinding renders one group: located at the first edge of its cycle,
// naming every edge with its site and, for a larger group, all its layers.
func cycleFinding(c Cycle, sites map[[2]string]edgeSite) Finding {
	path := append(append([]string{}, c.Path...), c.Path[0])
	parts := make([]string, 0, len(c.Path))
	for i := 0; i+1 < len(path); i++ {
		s := sites[[2]string{path[i], path[i+1]}]
		parts = append(parts, path[i]+" -> "+path[i+1]+": "+s.path+":"+strconv.Itoa(s.line))
	}
	msg := "Zyklus " + strings.Join(path, " -> ") + " (" + strings.Join(parts, "; ") + ")"
	if len(c.Group) > len(c.Path) {
		msg += "; Gruppe: " + strings.Join(c.Group, ", ")
	}
	first := sites[[2]string{path[0], path[1]}]
	return Finding{Path: first.path, Line: first.line, Rule: "cycle", Msg: msg, Source: path[0], Target: path[1]}
}

// Cycle is one strongly connected group of at least two layers: Group holds its
// layers sorted by name, Path the canonical cycle through it — starting at the
// smallest layer, a shortest way back, without repeating the start.
type Cycle struct {
	Group []string
	Path  []string
}

// EdgeCycles returns the cycles the CONFIGURED edges (edges and allow) form, for
// the --print-graph notice (SPEC-CLI-002); same canonical form as the rule.
func EdgeCycles(m Model) []Cycle {
	adj := map[string][]string{}
	for _, e := range append(append([]Edge{}, m.Edges...), m.Allow...) {
		if e.From != e.To {
			adj[e.From] = append(adj[e.From], e.To)
		}
	}
	return canonicalCycles(adj)
}

// canonicalCycles returns one Cycle per strongly connected component with at
// least two nodes, ordered by the component's smallest node (SPEC-DET-001).
func canonicalCycles(adj map[string][]string) []Cycle {
	nodes := map[string]bool{}
	for from, tos := range adj {
		nodes[from] = true
		for _, to := range tos {
			nodes[to] = true
		}
		sort.Strings(tos)
	}
	names := make([]string, 0, len(nodes))
	for n := range nodes {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []Cycle
	for _, comp := range components(names, adj) {
		if len(comp) < 2 {
			continue
		}
		out = append(out, Cycle{Group: comp, Path: shortestCycle(comp, adj)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Group[0] < out[j].Group[0] })
	return out
}

// components is Tarjan's algorithm over the sorted nodes; each component comes
// back sorted by name.
func components(names []string, adj map[string][]string) [][]string {
	t := tarjan{adj: adj, index: map[string]int{}, low: map[string]int{}, on: map[string]bool{}}
	for _, n := range names {
		if _, seen := t.index[n]; !seen {
			t.visit(n)
		}
	}
	return t.comps
}

type tarjan struct {
	adj   map[string][]string
	index map[string]int
	low   map[string]int
	on    map[string]bool
	stack []string
	next  int
	comps [][]string
}

func (t *tarjan) visit(v string) {
	t.index[v], t.low[v] = t.next, t.next
	t.next++
	t.stack = append(t.stack, v)
	t.on[v] = true
	for _, w := range t.adj[v] {
		if _, seen := t.index[w]; !seen {
			t.visit(w)
			t.low[v] = min(t.low[v], t.low[w])
		} else if t.on[w] {
			t.low[v] = min(t.low[v], t.index[w])
		}
	}
	if t.low[v] != t.index[v] {
		return
	}
	var comp []string
	for {
		w := t.stack[len(t.stack)-1]
		t.stack = t.stack[:len(t.stack)-1]
		t.on[w] = false
		comp = append(comp, w)
		if w == v {
			break
		}
	}
	sort.Strings(comp)
	t.comps = append(t.comps, comp)
}

// shortestCycle is a breadth-first search from the smallest node of comp back to
// itself, inside comp, successors in name order — the first way found wins.
func shortestCycle(comp []string, adj map[string][]string) []string {
	in := map[string]bool{}
	for _, n := range comp {
		in[n] = true
	}
	start := comp[0]
	prev := map[string]string{}
	queue := []string{start}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range adj[v] {
			if !in[w] {
				continue
			}
			if w == start {
				return walkBack(v, start, prev)
			}
			if _, seen := prev[w]; !seen {
				prev[w] = v
				queue = append(queue, w)
			}
		}
	}
	return comp // unreachable for a strongly connected component
}

// walkBack rebuilds the path start → … → last from the predecessor map.
func walkBack(last, start string, prev map[string]string) []string {
	path := []string{last}
	for v := last; v != start; {
		v = prev[v]
		path = append(path, v)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
