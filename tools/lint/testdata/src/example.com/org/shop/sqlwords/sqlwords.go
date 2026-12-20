package sqlwords

import "example.com/org/shop/kind"

type Color string

const Red Color = "red"

var _ = kind.Tool

func queries() []string {
	return []string{
		"select id from products where color = 'red'", // want `SQL text repeats 'red', which sqlwords.Red holds; pass the constant as a parameter`
		" and kind in ('toy', 'tool')",                // want `SQL text repeats 'toy', which kind.Toy holds` `SQL text repeats 'tool', which kind.Tool holds`
		"it's a 'red' herring",
		"select id from products where color = $1",
		"update products set note = 'purple'",
	}
}
