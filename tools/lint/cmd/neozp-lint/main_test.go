package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/epistemer/neozp/tools/lint/budget"
	"github.com/epistemer/neozp/tools/lint/enumlit"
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
	findings, err := Lint(dir, Analyzers, false, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].File != "shop.go" || findings[0].Line != 7 || findings[0].Check != "enumlit" {
		t.Fatalf("findings = %+v", findings)
	}
	base := filepath.Join(dir, "lint.baseline")
	if code, err := run(dir, base, true, "", false, []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("write: %d %v", code, err)
	}
	if code, err := run(dir, base, false, "", false, []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("with baseline: %d %v", code, err)
	}
	// A second copy of the finding is new.
	if err := os.WriteFile(filepath.Join(dir, "more.go"), []byte("package shop\n\nfunc IsOpenToo(s string) bool { return s == \"open\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := run(dir, base, false, "", false, []string{"./..."}); err != nil || code != 1 {
		t.Fatalf("new finding: %d %v", code, err)
	}
	// Fixing both leaves the baseline stale, which fails until it shrinks.
	os.Remove(filepath.Join(dir, "more.go"))
	if err := os.WriteFile(filepath.Join(dir, "shop.go"), []byte("package shop\n\ntype State string\n\nconst Open State = \"open\"\n\nfunc IsOpen(s State) bool { return s == Open }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, err := run(dir, base, false, "", false, []string{"./..."}); err != nil || code != 1 {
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
	findings, err := Lint(dir, Analyzers, false, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	// "received" is declared nowhere, which only budget can say; "sent" is
	// enumlit's, and budget doesn't count it a second time.
	if len(findings) != 2 || findings[0].Line != 4 || findings[0].Check != "budget" ||
		findings[1].File != "move/move.go" || findings[1].Line != 6 || findings[1].Check != "enumlit" {
		t.Fatalf("findings = %+v", findings)
	}
}

// The shape that got past the checks once: names in constants with no type,
// and a label typed in once for each language. A key with a % in it, which a
// diagnostic's address can't hold as it is, must not stop the run.
func TestNamesThatLookDeclared(t *testing.T) {
	dir := module(t)
	if err := os.WriteFile(filepath.Join(dir, "shop.go"), []byte(`package shop

const (
	AisleTools = "tools"
	AisleToys  = "toys"
)

type Text map[string]string

type Aisle struct {
	Key  string
	Name Text
}

var Aisles = []Aisle{
	{AisleTools, Text{"ru": "\u0418\u043d\u0441\u0442\u0440\u0443\u043c\u0435\u043d\u0442\u044b", "en": "Tools"}},
	{AisleToys, Text{"ru": "\u0418\u0433\u0440\u0443\u0448\u043a\u0438", "en": "Toys"}},
}

func refuse(rule, why string) string { return rule + why }

var _ = refuse(AisleTools, "a shelf holds %d% of an aisle")
`), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := Lint(dir, Analyzers, false, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, f := range findings {
		got[f.Check]++
	}
	want := map[string]int{"plainconsts": 2, "i18ntext": 5, "mapkeys": 4}
	if !maps.Equal(got, want) {
		t.Fatalf("findings by check = %v, want %v: %+v", got, want, findings)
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
	if _, err := run(module(t), "", false, "nope", false, []string{"./..."}); err == nil {
		t.Fatal("want an error for an unknown check")
	}
	var _ []*analysis.Analyzer = Analyzers
}

// -only judges the baseline lines of the checks it ran, and -write with it
// would drop the others.
func TestOnlyWithBaseline(t *testing.T) {
	dir := module(t)
	base := filepath.Join(dir, "lint.baseline")
	if code, err := run(dir, base, true, "", false, []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("write: %d %v", code, err)
	}
	if code, err := run(dir, base, false, "sqlwords", false, []string{"./..."}); err != nil || code != 0 {
		t.Errorf("-only sqlwords with a baseline of enumlit lines: %d %v, want 0", code, err)
	}
	if code, err := run(dir, base, false, "enumlit", false, []string{"./..."}); err != nil || code != 0 {
		t.Errorf("-only enumlit: %d %v, want 0", code, err)
	}
	if _, err := run(dir, base, true, "enumlit", false, []string{"./..."}); err == nil {
		t.Error("-write with -only was allowed")
	}
}

func TestBaselineMustBeWellFormed(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"two fields":  "shop.go\t1\n",
		"duplicate":   "shop.go\tenumlit\t\"open\"\t1\nshop.go\tenumlit\t\"open\"\t1\n",
		"zero count":  "shop.go\tenumlit\t\"open\"\t0\n",
		"not a count": "shop.go\tenumlit\t\"open\"\tx\n",
	} {
		p := filepath.Join(dir, "b")
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readBaseline(p); err == nil {
			t.Errorf("%s: the baseline was accepted", name)
		}
	}
}

// A baseline line for one literal does not cover another written in its place.
func TestStrFieldsBaselineKeepsTheLiteral(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/org/shop\n\ngo 1.27\n")
	write("shop.go", "package shop\n\ntype P struct{ Kind string }\n\nfunc a(p P) bool { return p.Kind == \"refund\" }\n")
	base := filepath.Join(dir, "lint.baseline")
	if code, err := run(dir, base, true, "", false, []string{"./..."}); err != nil || code != 0 {
		t.Fatalf("write: %d %v", code, err)
	}
	write("shop.go", "package shop\n\ntype P struct{ Kind string }\n\nfunc a(p P) bool { return p.Kind == \"sale\" }\n")
	if code, err := run(dir, base, false, "", false, []string{"./..."}); err != nil || code != 1 {
		t.Errorf("another literal under the old line: %d %v, want 1", code, err)
	}
}

// Asked for alone, budget still leaves out what the other checks report, also
// where one of them reports the whole text and budget a piece of it.
func TestOnlyBudgetLeavesOutWhatOthersReport(t *testing.T) {
	dir := module(t)
	if err := os.WriteFile(filepath.Join(dir, "shop.go"), []byte(`package shop

type State string

const Open State = "open"

type Aisle struct{ Suggest, Key string }

func IsOpen(s string) bool { return s == "open" }

var _ = Aisle{Suggest: "Hand " + "tools"}
var _ = Aisle{Suggest: ("Toys and games"), Key: "toys"}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		only []*analysis.Analyzer
		want map[string]int
	}{
		{Analyzers, map[string]int{"enumlit": 1, "i18ntext": 2, "budget": 1}},
		{[]*analysis.Analyzer{budget.Analyzer}, map[string]int{"budget": 1}},
		{[]*analysis.Analyzer{budget.Analyzer, enumlit.Analyzer}, map[string]int{"budget": 1, "enumlit": 1}},
	} {
		findings, err := Lint(dir, c.only, false, []string{"./..."})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]int{}
		for _, f := range findings {
			got[f.Check]++
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("findings by check = %v, want %v: %+v", got, c.want, findings)
		}
	}
}

// With -tests the tests are read, those inside a package and those outside it,
// and the code isn't. A test's request stays as a client writes it, and so do
// the words that a person types.
func TestOfTests(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const key = "github.com/epistemer/errors"
	write("errors/go.mod", "module "+key+"\n\ngo 1.27\n")
	write("errors/errors.go", "package errors\n\ntype K struct{ Text string }\n\nfunc Key(key, text string) K { return K{text} }\n")
	write("go.mod", "module example.com/org/shop\n\ngo 1.27\n\nrequire "+key+" v0.0.0\n\nreplace "+key+" => ./errors\n")
	write("shop.go", shop)
	write("till/till.go", "package till\n\nimport \""+key+"\"\n\nvar (\n\tErrShut = errors.Key(\"errors.till.shut\", \"the till is shut\")\n\tErrFull = errors.Key(\"errors.till.full\", \"Full\")\n\tErrFor = errors.Key(\"errors.till.for\", \"%s: %s\")\n)\n\nvar was = \"the till is shut\"\n")
	write("in_test.go", `package shop

var state, page = "", "the till is shut"

var open = state == "open"

var request = map[string]any{"state": "open", "reason": "Too late"}

func sell(reason string) string { return reason }

var _ = sell("Full") + sell("%s: %s") + sell("the till is shut today")
`)
	write("out_test.go", `package shop_test

import "example.com/org/shop"

var state shop.State = "open"
`)
	findings, err := Lint(dir, ofTests, true, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range findings {
		got = append(got, fmt.Sprintf("%s:%d %s %s", f.File, f.Line, f.Check, f.Key))
	}
	if want := []string{
		`in_test.go:3 declkeys "the till is shut" copies a declared text`,
		`in_test.go:5 enumlit "open" compared as a plain string`,
		`out_test.go:5 enumlit "open" used as example.com/org/shop.State; use its declared constant`,
	}; !slices.Equal(got, want) {
		t.Errorf("findings in the tests:\n%s", strings.Join(got, "\n"))
	}
	if findings, err = Lint(dir, ofTests, false, []string{"./..."}); err != nil || len(findings) != 1 || findings[0].File != "shop.go" {
		t.Errorf("findings in the code after that: %+v %v", findings, err)
	}
	if _, err := run(dir, "", false, "budget", true, []string{"./..."}); err == nil {
		t.Error("budget read the tests")
	}
}

// One baseline serves a build with a tag and one without: each leaves the lines
// of the files that it doesn't have.
func TestFilesThatTheBuildLeavesOut(t *testing.T) {
	dir := module(t)
	demo := filepath.Join(dir, "demo.go")
	if err := os.WriteFile(demo, []byte("//go:build demo\n\npackage shop\n\nfunc demoOpen(s string) bool { return s == \"open\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "lint.baseline")
	lint := func(flags string, write bool) int {
		t.Helper()
		t.Setenv("GOFLAGS", flags)
		code, err := run(dir, base, write, "", false, []string{"./..."})
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	lines := func() int {
		all, err := readBaseline(base)
		if err != nil {
			t.Fatal(err)
		}
		return len(all)
	}
	lint("-tags=demo", true)
	if n := lines(); n != 2 {
		t.Fatalf("%d lines with the demo, want 2", n)
	}
	if code := lint("", false); code != 0 {
		t.Error("the build without the demo doesn't pass")
	}
	if lint("", true); lines() != 2 {
		t.Errorf("written without the demo, %d lines are left, want 2", lines())
	}
	if err := os.Remove(demo); err != nil {
		t.Fatal(err)
	}
	if code := lint("", false); code != 1 {
		t.Error("the lines of a file that is gone pass")
	}
	if lint("", true); lines() != 1 {
		t.Errorf("written once the file is gone, %d lines are left, want 1", lines())
	}
}
