// Package ext is another module's.
package ext

type Entry struct {
	Name   string
	Values []any
	Extra  map[string]any
}

type Box[T any] struct{ Items []T }

func Render(data map[string]any) {}

type Attrs map[string]any
