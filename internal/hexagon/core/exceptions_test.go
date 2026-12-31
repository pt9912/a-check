package core_test

import (
	"os"
	"strings"
	"testing"
)

// TestCoreReadsNoClock — ADR-0056 point 3: the reference day arrives as a value.
func TestCoreReadsNoClock(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		b, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "\"time\"\n") {
			t.Errorf("%s importiert time", f.Name())
		}
	}
}
