package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// edgesOf runs the gradle-kotlin reader on one source and renders each result as
// "line:project:P", "line:coord:G:A" or "line:note:form".
func edgesOf(t *testing.T, src string, ignore ...string) []string {
	t.Helper()
	edges, notes, err := gradleKotlinEdges(src, ignore)
	if err != nil {
		t.Fatalf("gradleKotlinEdges: %v", err)
	}
	var out []string
	for _, e := range edges {
		if e.Project != "" {
			out = append(out, itoa(e.Line)+":project:"+e.Project)
		} else {
			out = append(out, itoa(e.Line)+":coord:"+e.Coordinate)
		}
	}
	for _, n := range notes {
		out = append(out, itoa(n.Line)+":note:"+n.Form)
	}
	return out
}

func itoa(i int) string { return fmt.Sprintf("%02d", i) }

// TestGradleKotlin_Forms — every recognized form of SPEC-EXTRACT-001 (Build-Kanten
// step 3) yields its edge, with the line of the statement (AC-FA-EXTRACT-002).
func TestGradleKotlin_Forms(t *testing.T) {
	src := `plugins { kotlin("jvm") }
dependencies {
    implementation(project(":adapters:persistence"))
    api(project(path = ":a:b"))
    testImplementation(testFixtures(project(":c")))
    implementation(platform(project(":bom")))
    implementation(enforcedPlatform(project(":bom2")))
    runtimeOnly(project(":d", "conf"))
    runtimeOnly(project(path = ":e", configuration = "conf"))
    implementation("org.postgresql:postgresql:42.7.4")
    implementation("g:a")
    implementation("g:b:${rootProject.properties["v"]}")
    implementation(group = "g", name = "named", version = libs.versions.x.get())
    testImplementation(kotlin("test"))
    testImplementation(kotlin("reflect", "2.1.0"))
    implementation(project(":x")) { exclude(group = "y") }
}
`
	got := edgesOf(t, src)
	want := []string{
		"03:project::adapters:persistence", "04:project::a:b", "05:project::c", "06:project::bom",
		"07:project::bom2", "08:project::d", "09:project::e", "10:coord:org.postgresql:postgresql",
		"11:coord:g:a", "12:coord:g:b", "13:coord:g:named", "14:coord:org.jetbrains.kotlin:kotlin-test",
		"15:coord:org.jetbrains.kotlin:kotlin-reflect", "16:project::x",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Formen:\n got  %v\n want %v", got, want)
	}
}

// TestGradleKotlin_Notes — the note forms and their precedence (step 5): catalog,
// accessor, template, other; project() is a self-reference and silent.
func TestGradleKotlin_Notes(t *testing.T) {
	src := `dependencies {
    implementation(libs.postgresql)
    implementation(platform(libs.bom))
    implementation(projects.adapters.persistence)
    implementation(project(":$name"))
    implementation(project("$root:x"))
    implementation("$group:artifact:1")
    implementation(files("lib/a.jar"))
    constraints { api(project(":z")) }
    if (x) { implementation(project(":y")) }
    implementation(project())
    implementation(project("relative"))
    "implementation"(project(":q"))
    implementation($$"g:a:1")
}
`
	got := edgesOf(t, src)
	want := []string{
		"02:note:" + core.BuildFormCatalog, "03:note:" + core.BuildFormCatalog, "04:note:" + core.BuildFormAccessor,
		"05:note:" + core.BuildFormTemplate, "06:note:" + core.BuildFormTemplate, "07:note:" + core.BuildFormTemplate,
		"08:note:" + core.BuildFormOther, "09:note:" + core.BuildFormOther, "10:note:" + core.BuildFormOther,
		"12:note:" + core.BuildFormOther, "13:note:" + core.BuildFormOther, "14:note:" + core.BuildFormOther,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Fundstellen:\n got  %v\n want %v", got, want)
	}
}

// TestGradleKotlin_Blocks — dependencies at any depth (KMP, receiver form),
// nothing from buildscript/subprojects/allprojects, nothing from comments or
// strings, a nested dependencies block read once as its own block.
func TestGradleKotlin_Blocks(t *testing.T) {
	src := `buildscript { dependencies { classpath("g:plugin:1") } }
subprojects { dependencies { implementation(project(":sub")) } }
allprojects { dependencies { implementation(project(":all")) } }
kotlin {
    sourceSets {
        commonMain.dependencies {
            implementation(project(":kmp"))
        }
        jvmMain { dependencies { implementation(project(":jvm")) } }
    }
}
// implementation(project(":kommentar"))
/* dependencies { implementation(project(":block")) } */
val s = "dependencies { implementation(project(\":text\")) }"
dependencies {
    dependencies { implementation(project(":inner")) }
}
`
	got := edgesOf(t, src)
	want := []string{"07:project::kmp", "09:project::jvm", "16:project::inner"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Blöcke:\n got  %v\n want %v", got, want)
	}
}

// TestGradleKotlin_IgnoreConfigurations — an ignored configuration drops the
// statement with its note; the others stay.
func TestGradleKotlin_IgnoreConfigurations(t *testing.T) {
	src := `dependencies {
    kover(project(":a"))
    kover(libs.x)
    implementation(project(":b"))
}
`
	got := edgesOf(t, src, "kover")
	if want := []string{"04:project::b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ignore_configurations: got %v, want %v", got, want)
	}
	if got := edgesOf(t, src); len(got) != 3 {
		t.Fatalf("ohne ignore_configurations: 3 Einträge erwartet, got %v", got)
	}
	if got := edgesOf(t, src, "k*"); !reflect.DeepEqual(got, []string{"04:project::b"}) {
		t.Fatalf("Platzhalter: got %v", got)
	}
}

// TestGradleKotlin_SourceSets — in Kotlin-Multiplatform the effective
// configuration carries the source set (ADR-0047): `commonTest.dependencies`,
// `jvmTest { dependencies }` in sourceSets and `val x by getting` all prefix it,
// so `*Test*` drops the test edges and keeps the main ones.
func TestGradleKotlin_SourceSets(t *testing.T) {
	src := `kotlin {
    sourceSets {
        commonMain.dependencies { implementation(project(":main")) }
        commonTest.dependencies { implementation(project(":fake")) }
        jvmTest { dependencies { implementation(project(":jvmfake")) } }
        val iosTest by getting { dependencies { implementation(project(":iosfake")) } }
        jvmMain { dependencies { implementation(project(":jvm")) } }
    }
}
dependencies { testImplementation(project(":plain")) }
project.dependencies { implementation(project(":outside")) }
`
	if got, want := edgesOf(t, src, "*Test*", "test*"), []string{"03:project::main", "07:project::jvm", "11:project::outside"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Quellsätze: got %v, want %v", got, want)
	}
	if got := edgesOf(t, src, "commonTestImplementation"); len(got) != 6 {
		t.Fatalf("exakter Name: 6 Kanten erwartet (nur commonTest fällt weg), got %v", got)
	}
	if got := edgesOf(t, src, "implementation"); len(got) != 6 || got[5] != "10:project::plain" {
		t.Fatalf("`implementation` trifft keine Quellsatz-Konfiguration, wohl aber project.dependencies außerhalb sourceSets — got %v", got)
	}
}

// TestGradleKotlin_Unsplittable — a build file the kotlin dialect cannot split
// is an error, never a silently empty edge list.
func TestGradleKotlin_Unsplittable(t *testing.T) {
	for _, src := range []string{"dependencies {\n implementation(project(\":a\"))\n", "val x = \"offen\ndependencies {}"} {
		if _, _, err := gradleKotlinEdges(src, nil); err == nil {
			t.Fatalf("Fehler erwartet für %q", src)
		}
	}
}

// TestBuildEdges_Files — the adapter entry: excluded files are skipped but stay
// in the module set; a glob without a file and an unsplittable file are errors;
// without the block nothing is read.
func TestBuildEdges_Files(t *testing.T) {
	root := t.TempDir()
	write := func(rel, s string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("domain/build.gradle.kts", "dependencies { implementation(project(\":test:it\")) }\n")
	write("test/it/build.gradle.kts", "dependencies { implementation(project(\":domain\")) }\n")
	a := newAdapter()
	m := core.Model{Exclude: []string{"test/**"}}
	if scan, err := a.BuildEdges(root, m); err != nil || len(scan.Files) != 0 {
		t.Fatalf("ohne Block: nichts erwartet, got %+v, %v", scan, err)
	}
	be, err := core.NewBuildEdges("gradle-kotlin", []string{"**/build.gradle.kts"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.BuildEdges = be
	scan, err := a.BuildEdges(root, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Files) != 1 || scan.Files[0].Path != "domain/build.gradle.kts" {
		t.Fatalf("nur die nicht ausgenommene Datei wird gelesen: %+v", scan.Files)
	}
	if want := []string{"domain", "test/it"}; !reflect.DeepEqual(scan.Modules, want) {
		t.Fatalf("Modul-Menge vor exclude: got %v, want %v", scan.Modules, want)
	}
	m.BuildEdges.Files = []string{"nirgends/**/build.gradle.kts"}
	if _, err := a.BuildEdges(root, m); err == nil || !strings.Contains(err.Error(), "trifft keine Datei") {
		t.Fatalf("Glob ohne Treffer: Fehler erwartet, got %v", err)
	}
	write("broken/build.gradle.kts", "dependencies {\n")
	m.BuildEdges.Files = []string{"broken/build.gradle.kts"}
	if _, err := a.BuildEdges(root, m); err == nil || !strings.Contains(err.Error(), "lässt sich nicht zerlegen") {
		t.Fatalf("nicht zerlegbar: Fehler erwartet, got %v", err)
	}
}
