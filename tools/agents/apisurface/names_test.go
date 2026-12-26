package main

import (
	"reflect"
	"testing"
)

func TestUnknown(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "shop.go", `package shop

type Order struct {
	ID    int
	notes string
	Base
}

type Base struct{ Created int }

type Store interface{ Get(id int) (Order, error) }

func (o *Order) Total() int { return 0 }
func (o Order) hidden()     {}

func New() *Order { return nil }

const Paid = "paid"

var ErrGone error
`)
	write(t, dir, "internal/x/x.go", "package shop\n\nfunc Secret() {}\n")
	write(t, dir, "pay/pay.go", "package pay\n\nfunc Charge() {}\n")
	api, err := Names(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := "Call `shop.New()`, `shop.Old()`, `shop.Paid`, `shop.ErrGone`, `shop.Secret`.\n" +
		"`Order.Total`, `Order.ID`, `Order.Base`, `Order.Created`, `Order.Notes`, `Order.Sum()`.\n" +
		"`Store.Get`, `Store.Put`, `pay.Charge`, `pay.Refund`, `other.Thing`, `Unknown.Type`.\n" +
		"Patterns: `shop.Err*`, `shop.Err<Name>`, path `x/shop.Gone`, `a.shop.Gone`, `shop.New2x`.\n" +
		"Ignored: `pay.Void`, `gen.Anything`.\n"
	got := Unknown(text, api, map[string]bool{"pay.Void": true, "gen.*": true})
	want := []string{"Order.Notes", "Order.Sum", "Store.Put", "pay.Refund", "shop.New2x", "shop.Old", "shop.Secret"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Unknown = %q, want %q", got, want)
	}
}
