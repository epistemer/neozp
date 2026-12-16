package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSurface(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, src string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("shop.go", `package shop

// Order is an order.
type Order struct {
	ID    int // the id
	notes string
}

func (o *Order) Total() int { return 0 }
func (o *Order) tax() int   { return 0 }
func New() *Order          { return nil }
func helper()              {}

const Max = 3
var Default = New()
`)
	write("internal/x/x.go", "package x\n\nfunc Hidden() {}\n")
	write("shop_test.go", "package shop\n\nfunc TestOnly() {}\n")
	write("cmd/tool/main.go", "package main\n\nfunc Exported() {}\n")
	got, err := Surface(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		".: const Max = 3",
		".: func (o *Order) Total() int",
		".: func New() *Order",
		".: type Order struct { ID int }",
		".: var Default",
	}
	if strings.Join(got, "\n") != strings.ReplaceAll(strings.Join(want, "\n"), ".: ", ".: ") {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
}
