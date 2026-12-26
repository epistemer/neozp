// Package helpertest helps tests, by its name: its text is a test's.
package helpertest

const Aisle = "tools"

type Shelf struct{ Aisle, Name string }

var Shelves = []Shelf{{Aisle, "Hand tools"}, {"toys", "\u0418\u0433\u0440\u0443\u0448\u043a\u0438"}}
