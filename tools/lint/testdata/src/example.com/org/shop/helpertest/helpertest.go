// Package helpertest helps tests, by its name: its text is a test's.
package helpertest

const Aisle = "tools"

type Shelf struct{ Aisle, Name string }

var Shelves = []Shelf{{Aisle, "Hand tools"}, {"toys", "Игрушки"}}
