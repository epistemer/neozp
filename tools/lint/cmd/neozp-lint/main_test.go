package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
)

const shop = `package shop

type State string

const Open State = "open"

func IsOpen(s string) bool { return s == "open" }
`

func module(t *testing.T) string {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/org/shop\n\ngo 1.27\n")
	write("shop.go", shop)
	return dir
}

func TestLintFindsAndBaselineAllows(t *testing.T) {
	dir := module(t)
	findings, err := Lint(dir, Analyzers, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].File != "shop.go" || findings[0].Line != 7 || findings[0].Check != "enumlit" {
		t.Fatalf("findings = %+v", findings)
	}
	base := filepath.Join(dir, "lint.baseline")
	if code, err := run(dir, base, true, "", []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("write: %d %v", code, err)
	}
	if code, err := run(dir, base, false, "", []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("with baseline: %d %v", code, err)
	}
	// A second copy of the finding is new.
	if err := os.WriteFile(filepath.Join(dir, "more.go"), []byte("package shop\n\nfunc IsOpenToo(s string) bool { return s == \"open\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := run(dir, base, false, "", []string{"./..."}); err != nil || code != 1 {
		t.Fatalf("new finding: %d %v", code, err)
	}
	// Fixing both leaves the baseline stale, which fails until it shrinks.
	os.Remove(filepath.Join(dir, "more.go"))
	if err := os.WriteFile(filepath.Join(dir, "shop.go"), []byte("package shop\n\ntype State string\n\nconst Open State = \"open\"\n\nfunc IsOpen(s State) bool { return s == Open }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := run(dir, base, false, "", []string{"./..."}); err != nil || code != 1 {
		t.Fatalf("stale baseline: %d %v", code, err)
	}
}

// A value declared in a package that another does not import still counts.
func TestValuesFromPackagesNotImported(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/org/shop\n\ngo 1.27\n")
	write("pay/pay.go", "package pay\n\ntype State string\n\nconst Sent State = \"sent\"\n")
	write("move/move.go", "package move\n\nfunc Side(mine bool) string {\n\tdir := \"received\"\n\tif mine {\n\t\tdir = \"sent\"\n\t}\n\treturn dir\n}\n")
	findings, err := Lint(dir, Analyzers, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].File != "move/move.go" || findings[0].Line != 6 || findings[0].Check != "enumlit" {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestCompareCounts(t *testing.T) {
	f := Finding{File: "a.go", Check: "mapkeys", Message: "m", Key: "m"}
	fresh, stale := Compare([]Finding{f, f}, map[string]int{f.key(): 1, "b.go\tx\ty": 2})
	if len(fresh) != 1 || len(stale) != 2 {
		t.Fatalf("fresh %v stale %v", fresh, stale)
	}
}

func TestOnlyUnknownCheck(t *testing.T) {
	if _, err := run(module(t), "", false, "nope", []string{"./..."}); err == nil {
		t.Fatal("want an error for an unknown check")
	}
	var _ []*analysis.Analyzer = Analyzers
}
