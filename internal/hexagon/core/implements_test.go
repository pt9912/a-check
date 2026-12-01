package core

import (
	"reflect"
	"strings"
	"testing"
)

// implModel is the issue-#19 layering: domain, app, ports, persistence.
func implModel(entries ...ImplementsEntry) Model {
	return Model{
		Layers: []Layer{
			{Name: "domain", Role: "domain"}, {Name: "app", Role: "app"},
			{Name: "ports", Role: "port"}, {Name: "persistence", Role: "adapter"},
		},
		Implements:      entries,
		CompositionRoot: []string{"main/**"},
	}
}

func iface(path, layer, pkg, name string, enclosing ...string) FileImports {
	full := pkg + "." + name
	if len(enclosing) > 0 {
		full = enclosing[0] + "." + name
	}
	return FileImports{Path: path, Layer: layer, Scope: KotlinScope{Package: pkg},
		Types: []TypeDecl{{FullName: full, Display: name, Interface: true, Line: 1, Enclosing: enclosing}}}
}

func impl(path, layer string, sc KotlinScope, supers ...string) FileImports {
	return FileImports{Path: path, Layer: layer, Scope: sc,
		Types: []TypeDecl{{FullName: sc.Package + ".Impl", Display: "Impl", Line: 7, Supers: supers}}}
}

func appToAdapter() ImplementsEntry { return ImplementsEntry{IfaceLayer: "app", ImplLayer: "adapter"} }

func TestImplements_Issue19(t *testing.T) {
	m := implModel(appToAdapter())
	files := []FileImports{
		iface("app/Clock.kt", "app", "dev.app", "Clock"),
		impl("persistence/SystemClock.kt", "persistence",
			KotlinScope{Package: "dev.persistence", Explicit: map[string]string{"Clock": "dev.app.Clock"}}, "Clock"),
	}
	got, notes := ImplementsFindings(m, files)
	want := []Finding{{Path: "persistence/SystemClock.kt", Line: 7, Rule: "implements",
		Msg: "Impl implementiert dev.app.Clock aus app (persistence)"}}
	if !reflect.DeepEqual(got, want) || notes != nil {
		t.Fatalf("got %+v %+v\nwant %+v", got, notes, want)
	}
	if got, _ := ImplementsFindings(implModel(), files); got != nil {
		t.Fatalf("ohne Einträge nichts erwartet, got %+v", got)
	}
	// the port layer is allowed: no finding
	files[0].Layer = "ports"
	if got, _ := ImplementsFindings(m, files); got != nil {
		t.Fatalf("Port-Schnittstelle: nichts erwartet, got %+v", got)
	}
}

// TestImplements_Resolution — the stages of ADR-0050 point 5, each decisive.
func TestImplements_Resolution(t *testing.T) {
	m := implModel(appToAdapter())
	app := iface("app/Clock.kt", "app", "dev.app", "Clock")
	cases := []struct {
		name string
		sc   KotlinScope
		sup  string
		hit  bool
	}{
		{"import", KotlinScope{Package: "dev.p", Explicit: map[string]string{"Clock": "dev.app.Clock"}}, "Clock", true},
		{"alias", KotlinScope{Package: "dev.p", Explicit: map[string]string{"Uhr": "dev.app.Clock"}}, "Uhr", true},
		{"package", KotlinScope{Package: "dev.app"}, "Clock", true},
		{"star", KotlinScope{Package: "dev.p", Stars: []string{"dev.app"}}, "Clock", true},
		{"written out", KotlinScope{Package: "dev.p"}, "dev.app.Clock", true},
		{"import of a foreign type shadows a star (M-12)",
			KotlinScope{Package: "dev.p", Explicit: map[string]string{"Clock": "java.time.Clock"}, Stars: []string{"dev.app"}}, "Clock", false},
		{"import shadows the package", KotlinScope{Package: "dev.app", Explicit: map[string]string{"Clock": "java.time.Clock"}}, "Clock", false},
		{"foreign", KotlinScope{Package: "dev.p"}, "Exception", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, _ := ImplementsFindings(m, []FileImports{app, impl("persistence/I.kt", "persistence", c.sc, c.sup)})
			if (len(got) == 1) != c.hit {
				t.Fatalf("Befund %v erwartet, got %+v", c.hit, got)
			}
		})
	}
}

// TestImplements_Nested — an enclosing declaration resolves first, and the
// first segment of Outer.Inner resolves through an import (M-14).
func TestImplements_Nested(t *testing.T) {
	m := implModel(appToAdapter())
	inner := iface("app/Outer.kt", "app", "dev.app", "Inner", "dev.app.Outer")
	outer := FileImports{Path: "app/Outer.kt", Layer: "app", Types: []TypeDecl{{FullName: "dev.app.Outer", Display: "Outer"}}}
	viaImport := impl("persistence/A.kt", "persistence",
		KotlinScope{Package: "dev.p", Explicit: map[string]string{"Outer": "dev.app.Outer"}}, "Outer.Inner")
	if got, _ := ImplementsFindings(m, []FileImports{inner, outer, viaImport}); len(got) != 1 || !strings.Contains(got[0].Msg, "dev.app.Outer.Inner") {
		t.Fatalf("Outer.Inner über den Import erwartet, got %+v", got)
	}
	enclosed := FileImports{Path: "persistence/B.kt", Layer: "persistence", Scope: KotlinScope{Package: "dev.p"},
		Types: []TypeDecl{{FullName: "dev.p.Host.Impl", Display: "Impl", Line: 3, Supers: []string{"Inner"}, Enclosing: []string{"dev.p.Host"}}}}
	hostInner := iface("persistence/B.kt", "persistence", "dev.p", "Inner", "dev.p.Host")
	appTop := iface("app/Inner.kt", "app", "dev.p", "Inner")
	if got, _ := ImplementsFindings(m, []FileImports{enclosed, hostInner, appTop}); got != nil {
		t.Fatalf("umschließende Deklaration geht vor dem Paket: nichts erwartet, got %+v", got)
	}
}

// TestImplements_KindsRolesRootAmbiguity — a class is no interface; impl_layer
// as a role; composition_root exempt; a full name in two layers is a note.
func TestImplements_KindsRolesRootAmbiguity(t *testing.T) {
	m := implModel(appToAdapter())
	sc := KotlinScope{Package: "dev.p", Explicit: map[string]string{"Clock": "dev.app.Clock"}}
	class := FileImports{Path: "app/Clock.kt", Layer: "app", Types: []TypeDecl{{FullName: "dev.app.Clock", Display: "Clock"}}}
	if got, _ := ImplementsFindings(m, []FileImports{class, impl("persistence/I.kt", "persistence", sc, "Clock")}); got != nil {
		t.Fatalf("Klasse: nichts erwartet, got %+v", got)
	}
	app := iface("app/Clock.kt", "app", "dev.app", "Clock")
	if got, _ := ImplementsFindings(m, []FileImports{app, impl("main/W.kt", "persistence", sc, "Clock")}); got != nil {
		t.Fatalf("composition_root: nichts erwartet, got %+v", got)
	}
	byName := implModel(ImplementsEntry{IfaceLayer: "app", ImplLayer: "persistence"})
	if got, _ := ImplementsFindings(byName, []FileImports{app, impl("persistence/I.kt", "persistence", sc, "Clock")}); len(got) != 1 {
		t.Fatalf("Schichtname: ein Befund erwartet, got %+v", got)
	}
	twice := iface("domain/Clock.kt", "domain", "dev.app", "Clock")
	got, notes := ImplementsFindings(m, []FileImports{app, twice, impl("persistence/I.kt", "persistence", sc, "Clock")})
	want := []LimitNote{{Path: "persistence/I.kt", Line: 7, Form: "Schnittstelle mehrdeutig (dev.app.Clock)"}}
	if got != nil || !reflect.DeepEqual(notes, want) {
		t.Fatalf("mehrdeutig: kein Befund, eine Fundstelle erwartet, got %+v %+v", got, notes)
	}
}

func TestNewImplements(t *testing.T) {
	m := implModel()
	if err := NewImplements([]ImplementsEntry{appToAdapter(), {IfaceLayer: "ports", ImplLayer: "domain"}}, m); err != nil {
		t.Fatal(err)
	}
	if err := NewImplements([]ImplementsEntry{{IfaceLayer: "app", ImplLayer: "ui"}}, m); err == nil || !strings.Contains(err.Error(), `"ui"`) {
		t.Fatalf("unbekannter Wert: Fehler erwartet, got %v", err)
	}
}
