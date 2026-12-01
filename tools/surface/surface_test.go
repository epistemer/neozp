package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture builds a library module and an app that uses part of it.
func fixture(t *testing.T) Options {
	t.Helper()
	root := t.TempDir()
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	write(t, lib, "go.mod", "module fixture.test/lib\n\ngo 1.27\n")
	write(t, lib, "lib.go", `package lib

type Widget struct{}

func (Widget) Draw() {}
func (*Widget) Resize() {}
func (Widget) Hide() {}
func (Widget) hidden() {}

type Shape interface{ Area() float64 }

func New() Widget { return Widget{} }
func Unused() {}

const Version = "1"
var Default = 3
`)
	write(t, lib, "zz_gen.go", "package lib\n\nfunc Generated() {}\n")
	write(t, lib, "extra/extra.go", "package extra\n\nfunc A() {}\nfunc B() {}\nfunc C() {}\n")
	write(t, lib, "libtest/libtest.go", "package libtest\n\nfunc Helper() {}\n")
	write(t, lib, "internal/x/x.go", "package x\n\nfunc Hidden() {}\n")
	write(t, lib, "cmd/tool/main.go", "package main\n\nfunc main() {}\n")
	write(t, lib, "sub/go.mod", "module fixture.test/lib/sub\n\ngo 1.27\n")
	write(t, lib, "sub/sub.go", "package sub\n\nfunc S() {}\n")

	write(t, app, "go.mod", `module fixture.test/app

go 1.27

require fixture.test/lib v0.0.0

replace fixture.test/lib => ../lib
`)
	write(t, app, "main.go", `package main

import "fixture.test/lib"

func main() {
	w := lib.New()
	w.Draw()
	_ = lib.Version
}
`)
	write(t, app, "main_test.go", `package main

import (
	"testing"

	"fixture.test/lib"
)

func TestResize(t *testing.T) {
	w := lib.New()
	w.Resize()
	_ = lib.Default
}
`)
	return Options{AppDir: app, Prefix: "fixture.test/lib", Self: "fixture.test/app"}
}

func TestAnalyze(t *testing.T) {
	r, err := Analyze(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Use{
		"fixture.test/lib.Widget":        Unused, // never named: New's result is inferred
		"fixture.test/lib.Widget.Draw":   Code,
		"fixture.test/lib.Widget.Resize": TestsOnly,
		"fixture.test/lib.Widget.Hide":   Unused,
		"fixture.test/lib.Shape":         Unused,
		"fixture.test/lib.New":           Code,
		"fixture.test/lib.Unused":        Unused,
		"fixture.test/lib.Version":       Code,
		"fixture.test/lib.Default":       TestsOnly,
	}
	var root *Package
	paths := map[string]bool{}
	for _, p := range r.Packages {
		paths[p.Path] = true
		if p.Path == "fixture.test/lib" {
			root = p
		}
	}
	if root == nil {
		t.Fatalf("no root package in %v", paths)
	}
	for k, w := range want {
		if got, ok := root.Use[k]; !ok || got != w {
			t.Errorf("%s: got %v (listed %v), want %v", k, got, ok, w)
		}
	}
	for _, skipped := range []string{"fixture.test/lib.Generated", "fixture.test/lib.Widget.hidden"} {
		if _, ok := root.Use[skipped]; ok {
			t.Errorf("%s is counted", skipped)
		}
	}
	for _, p := range []string{"fixture.test/lib/libtest", "fixture.test/lib/internal/x", "fixture.test/lib/cmd/tool", "fixture.test/lib/sub"} {
		if paths[p] {
			t.Errorf("%s is measured", p)
		}
	}
	if !paths["fixture.test/lib/extra"] {
		t.Errorf("the unimported package extra is missing: %v", paths)
	}
}

func TestReport(t *testing.T) {
	r, err := Analyze(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	var a, b bytes.Buffer
	Write(&a, r, Options{}, "cmd")
	Write(&b, r, Options{}, "cmd")
	if a.String() != b.String() {
		t.Error("the report isn't deterministic")
	}
	s := a.String()
	for _, want := range []string{
		"| `fixture.test/lib` ", "package `extra`: not imported (3 exported)",
		"`lib.go`: Shape, Unused, Widget, Widget.Hide", "## How to rerun",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the report lacks %q:\n%s", want, s)
		}
	}
}

func TestCatalogue(t *testing.T) {
	o := fixture(t)
	o.Catalogues = []string{"fixture.test/lib/extra"}
	r, err := Analyze(o)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	Write(&b, r, o, "cmd")
	s := b.String()
	for _, want := range []string{"Catalogues, counted apart", "| `fixture.test/lib/extra` | 3 | 0 | 0 | 3 |"} {
		if !strings.Contains(s, want) {
			t.Errorf("the report lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "package `extra`: not imported") {
		t.Error("a catalogue is listed as wholly unused")
	}
}
