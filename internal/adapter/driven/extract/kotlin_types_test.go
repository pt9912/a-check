package extract

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// declView is the part of a TypeDecl a table row states.
type declView struct {
	Display, Full string
	Iface         bool
	Supers        []string
	Enclosing     []string
}

func typesOf(t *testing.T, src string) ([]declView, core.KotlinScope) {
	t.Helper()
	toks, err := lexKotlin(src)
	if err != nil {
		t.Fatal(err)
	}
	items := ktItems(toks)
	ds, sc := kotlinTypes(items, kotlinDirectives(items))
	var out []declView
	for _, d := range ds {
		out = append(out, declView{d.Display, d.FullName, d.Interface, d.Supers, d.Enclosing})
	}
	return out, sc
}

// TestKotlinTypes_Table — every form of ADR-0050 point 4 and the edge cases of
// the slice-236 reviews (input → declarations). The grammar contract as test.
func TestKotlinTypes_Table(t *testing.T) {
	const pkg = "package p\n\n"
	cls := func(name string, supers ...string) declView {
		return declView{Display: name, Full: "p." + name, Supers: supers}
	}
	cases := []struct {
		name string
		src  string
		want []declView
	}{
		{"issue #19", "class SystemClock : Clock", []declView{cls("SystemClock", "Clock")}},
		{"head with annotation, constructor, by, type arguments, where",
			"class A<T> @Inject constructor(c: C) : Base(c), Clock by d,\n    UseCase<Command, Port> where T : Any {\n}",
			[]declView{cls("A", "Base", "Clock", "UseCase")}},
		{"ktlint break after the colon (H-7)", "class X(\n    val a: Int,\n) :\n    Base(a), Port {\n}",
			[]declView{cls("X", "Base", "Port")}},
		{"comparison in constructor arguments (H-6)", "class A : Base(a > b), Clock {\n}", []declView{cls("A", "Base", "Clock")}},
		{"comma in constructor arguments", "class A : Base(x, y), Clock", []declView{cls("A", "Base", "Clock")}},
		{"less-than in constructor arguments", "class A : Base(a < b), Clock", []declView{cls("A", "Base", "Clock")}},
		{"nested type arguments", "class A : Base<Map<String, List<Int>>>, Clock", []declView{cls("A", "Base", "Clock")}},
		{"function type in a type argument", "class A : Handler<(A) -> B>, Clock", []declView{cls("A", "Handler", "Clock")}},
		{"arrow, then a comma in the type arguments", "class A : Handler<(A) -> B, C>, Clock", []declView{cls("A", "Handler", "Clock")}},
		{"projections", "class A : Comparable<in T>, Foo<*>, Bar<T?>", []declView{cls("A", "Comparable", "Foo", "Bar")}},
		{"function type entry, no body, next declaration (L-21)", "abstract class F : (Int) -> Unit\nclass G : Clock",
			[]declView{cls("F"), cls("G", "Clock")}},
		{"object without body, next declaration", "data object X : Y\nclass Z", []declView{cls("X", "Y"), cls("Z")}},
		{"enum", "enum class E : I { A, B }", []declView{cls("E", "I")}},
		{"fun interface", "fun interface Clock { fun now(): Long }", []declView{{Display: "Clock", Full: "p.Clock", Iface: true}}},
		{"sealed interface", "sealed interface S", []declView{{Display: "S", Full: "p.S", Iface: true}}},
		{"nested declarations", "class Outer {\n    interface Inner\n    class Impl : Inner\n}", []declView{
			cls("Outer"),
			{Display: "Inner", Full: "p.Outer.Inner", Iface: true, Enclosing: []string{"p.Outer"}},
			{Display: "Impl", Full: "p.Outer.Impl", Supers: []string{"Inner"}, Enclosing: []string{"p.Outer"}},
		}},
		{"companion", "class A {\n    companion object : Factory<A> {\n        interface X\n    }\n}", []declView{
			cls("A"),
			{Display: "Companion", Full: "p.A.Companion", Supers: []string{"Factory"}, Enclosing: []string{"p.A"}},
			{Display: "X", Full: "p.A.Companion.X", Iface: true, Enclosing: []string{"p.A.Companion", "p.A"}},
		}},
		{"anonymous object", "val o = object : Clock {\n}", []declView{{Display: "object", Supers: []string{"Clock"}}}},
		{"X::class is no declaration (L-1)", "val k = Foo::class\nclass Bar", []declView{cls("Bar")}},
		{"comment and string", "// class Fake : Clock\nval s = \"class Fake : Clock\"", nil},
		{"annotation in an entry", "class A : @Suppress(\"x\") Clock", []declView{cls("A", "Clock")}},
		{"qualified annotation in the head", "class A @a.b.Inject constructor() : Clock", []declView{cls("A", "Clock")}},
		{"Allman body after the list", "class A : B\n{\n    interface C\n}", []declView{
			cls("A", "B"), {Display: "C", Full: "p.A.C", Iface: true, Enclosing: []string{"p.A"}}}},
		{"body after where (L-20)", "class A<T> : B where T : Any {\n    interface I\n}", []declView{
			cls("A", "B"), {Display: "I", Full: "p.A.I", Iface: true, Enclosing: []string{"p.A"}}}},
		{"annotation with use-site target", "class A @param:Named(\"x\") constructor() : Clock", []declView{cls("A", "Clock")}},
		{"body after where without a list (L-1)", "class A<T> where T : Any {\n    interface I\n}", []declView{
			cls("A"), {Display: "I", Full: "p.A.I", Iface: true, Enclosing: []string{"p.A"}}}},
		{"where on its own line after the list (N-2)", "class A<T> : B\n    where T : Any {\n    interface I\n}", []declView{
			cls("A", "B"), {Display: "I", Full: "p.A.I", Iface: true, Enclosing: []string{"p.A"}}}},
		{"where without body, then a function body", "class A<T> where T : Any\nfun f() {\n    class L\n}", []declView{
			cls("A"), cls("L")}},
		{"Allman body after where (L-1)", "class A<T> : B where T : Any\n{\n    interface I\n}", []declView{
			cls("A", "B"), {Display: "I", Full: "p.A.I", Iface: true, Enclosing: []string{"p.A"}}}},
		{"expect and actual", "expect interface Clock\nactual class SystemClock : Clock", []declView{
			{Display: "Clock", Full: "p.Clock", Iface: true}, cls("SystemClock", "Clock")}},
		{"semicolon ends the list", "class A : Q; typealias R = Map<K, V>", []declView{cls("A", "Q")}},
		{"unbalanced closing bracket ends the list", "val o = foo(object : Clock)(x, Other)\nclass B", []declView{
			{Display: "object", Supers: []string{"Clock"}}, cls("B")}},
		{"qualified supertype", "class A : dev.example.app.Clock", []declView{cls("A", "dev.example.app.Clock")}},
		{"backticks in a qualified supertype (issue #32)", "class A : d.`port`.Clock", []declView{cls("A", "d.port.Clock")}},
		{"backticks around the first segment", "class A : `d`.port.Clock, B", []declView{cls("A", "d.port.Clock", "B")}},
		{"backticks around a declaration", "class `A` : B {\n    interface `My Port`\n}", []declView{
			cls("A", "B"), {Display: "My Port", Full: "p.A.My Port", Iface: true, Enclosing: []string{"p.A"}}}},
		{"object in backticks", "object `O` : B", []declView{cls("O", "B")}},
		{"keywords in backticks are names", "class `where` : `where`, B, `class`", []declView{cls("where", "where", "B", "class")}},
		{"modifier in backticks is no head", "class A `private` : B", []declView{cls("A")}},
		{"companion in backticks is no companion", "val x = `companion` object : B {\n}", []declView{{Display: "object", Supers: []string{"B"}}}},
		{"where in backticks does not end the list", "class A : B by x `where` y, C", []declView{cls("A", "B", "C")}},
		{"where in backticks opens no clause", "class A\n`where` T {\n    interface I\n}", []declView{
			cls("A"), {Display: "I", Full: "p.I", Iface: true}}},
		{"class in backticks declares nothing", "val x = a `class` B", nil},
		{"annotation in backticks", "class A @`x`.`Inject` constructor() : B", []declView{cls("A", "B")}},
		{"annotation target with backticks", "class A @param:`Named` constructor() : B", []declView{cls("A", "B")}},
		{"leading comma on the next line", "class A :\n    B\n    , C {\n}", []declView{cls("A", "B", "C")}},
		{"trailing comma", "class A :\n    B,\n    C,\n{\n}", []declView{cls("A", "B", "C")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, _ := typesOf(t, pkg+c.src+"\n")
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}

// TestKotlinTypes_Scope — package, explicit imports by local name (alias),
// star imports; a call import( ) is no import.
func TestKotlinTypes_Scope(t *testing.T) {
	src := "package dev.example.persistence\n\nimport dev.example.app.Clock\nimport java.time.Clock as JClock\nimport dev.example.domain.*\nimport dev.`example`.`port`.*\n\nfun f() = import(x)\n"
	_, sc := typesOf(t, src)
	want := core.KotlinScope{Package: "dev.example.persistence",
		Explicit: map[string]string{"Clock": "dev.example.app.Clock", "JClock": "java.time.Clock"},
		Stars:    []string{"dev.example.domain", "dev.example.port"}}
	if !reflect.DeepEqual(sc, want) {
		t.Fatalf("got %+v\nwant %+v", sc, want)
	}
}

// TestReadKotlinText_Switches — each reader runs only with its switch; an
// unreadable file is one note either way.
func TestReadKotlinText_Switches(t *testing.T) {
	src := "package p\nclass A : B\nval x = p.q.R()\n"
	if got := readKotlinText(src, core.Model{QualifiedNames: true}); got.types != nil {
		t.Fatalf("ohne implements keine Typen, got %+v", got.types)
	}
	got := readKotlinText(src, core.Model{Implements: []core.ImplementsEntry{{IfaceLayer: "a", ImplLayer: "b"}}})
	if got.names != nil || len(got.types) != 1 {
		t.Fatalf("nur Typen erwartet, got %+v", got)
	}
	bad := readKotlinText("val s = \"open\n", core.Model{Implements: []core.ImplementsEntry{{IfaceLayer: "a", ImplLayer: "b"}}})
	if len(bad.notes) != 1 || !strings.Contains(bad.notes[0].Form, "nicht lesbar") {
		t.Fatalf("eine Fundstelle erwartet, got %+v", bad.notes)
	}
}
