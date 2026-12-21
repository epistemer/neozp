package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, rel, src string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func surface(t *testing.T, dir string) string {
	t.Helper()
	got, err := Surface(dir)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(got, "\n")
}

func TestSurface(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "shop.go", `package shop

// Order is an order.
type Order struct {
	ID    int // the id
	notes string
}

// Store keeps orders.
type Store interface {
	// Get finds one.
	Get(id int) Order
}

func (o *Order) Total() int { return 0 }
func (o *Order) tax() int   { return 0 }
func New() *Order          { return nil }
func helper()              {}

type Kind int

const (
	KindA Kind = iota
	KindB
	kindHidden
)

const Max = 3

var Default = New()
`)
	write(t, dir, "shop_linux.go", "//go:build linux\n\npackage shop\n\nfunc OnLinux() {}\n")
	write(t, dir, "gen.go", "//go:build ignore\n\npackage shop\n\nfunc Generator() {}\n")
	write(t, dir, "real.go", "//go:build !ignore\n\npackage shop\n\nfunc NotIgnored() {}\n")
	write(t, dir, "mixed.go", "//go:build linux && !cgo\n\npackage shop\n\nfunc Mixed() {}\n")
	write(t, dir, "gen2.go", "//go:build ignore && linux\n\npackage shop\n\nfunc Generator2() {}\n")
	write(t, dir, "shop_windows.go", "package shop\n\nfunc OnWindows() {}\n")
	write(t, dir, "nested.go", "package shop\n\ntype Outer struct {\n\tIn struct {\n\t\tA    int\n\t\thide int\n\t}\n}\n")
	write(t, dir, "internal/x/x.go", "package x\n\nfunc Hidden() {}\n")
	write(t, dir, "shop_test.go", "package shop\n\nfunc TestOnly() {}\n")
	write(t, dir, "cmd/tool/main.go", "package main\n\nfunc Exported() {}\n")
	want := strings.Join([]string{
		". package shop [!ignore]: func NotIgnored()",
		". package shop [linux && !cgo]: func Mixed()",
		". package shop [linux]: func OnLinux()",
		". package shop [windows]: func OnWindows()",
		". package shop: const KindA Kind = iota (line 0 of its block)",
		". package shop: const KindB Kind = iota (line 1 of its block)",
		". package shop: const Max = 3",
		". package shop: func (*Order) Total() int",
		". package shop: func New() *Order",
		". package shop: type Kind int",
		". package shop: type Order struct { ID int }",
		". package shop: type Outer struct { In struct { A int } }",
		". package shop: type Store interface { Get(id int) Order }",
		". package shop: var Default = New()",
	}, "\n")
	if got := surface(t, dir); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Comments and receiver names are not API; a renamed package is.
func TestSurfaceIgnoresCommentsAndReceiverNames(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write(t, a, "x.go", "package x\n\ntype T struct{}\n\n// Do does.\nfunc (t T) Do() {}\n")
	write(t, b, "x.go", "package x\n\ntype T struct{}\n\n// Do does it.\nfunc (recv T) Do() {}\n")
	if surface(t, a) != surface(t, b) {
		t.Errorf("comments or receiver names changed the surface:\n%s\n%s", surface(t, a), surface(t, b))
	}
	write(t, b, "x.go", "package y\n\ntype T struct{}\n\nfunc (recv T) Do() {}\n")
	if surface(t, a) == surface(t, b) {
		t.Error("a renamed package didn't change the surface")
	}
}

// Reordering plain constants is not an API change; reordering iota ones is.
func TestSurfaceConstBlocks(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write(t, a, "x.go", "package x\n\nconst (\n\tA = 1\n\tB = 2\n)\n")
	write(t, b, "x.go", "package x\n\nconst (\n\tB = 2\n\tA = 1\n)\n")
	if surface(t, a) != surface(t, b) {
		t.Errorf("reordering plain constants changed the surface:\n%s\n%s", surface(t, a), surface(t, b))
	}
	write(t, a, "x.go", "package x\n\nconst (\n\tA = iota\n\tB\n)\n")
	write(t, b, "x.go", "package x\n\nconst (\n\tB = iota\n\tA\n)\n")
	if surface(t, a) == surface(t, b) {
		t.Error("reordering iota constants didn't change the surface")
	}
}
