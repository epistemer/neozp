package enumlit

import "example.com/org/shop/kind"

// Color is a product's color.
type Color string

const (
	Red   Color = "red"
	Green Color = "green"
)

const named Color = "blue"

type Product struct {
	Kind  kind.Kind
	Label string
}

func uses(c Color, s string, k kind.Kind) {
	if c == "red" { // want `"red" used as Color; use its declared constant`
	}
	if s == "green" { // want `"green" compared as a plain string; enumlit.Green holds this value`
	}
	switch s {
	case "tool": // want `"tool" switched on as a plain string; kind.Tool holds this value`
	}
	_ = Product{Label: "toy"} // want `"toy" set as a field as a plain string; kind.Toy holds this value`
	_ = Product{Kind: kind.Tool, Label: "anything"}
	if s == "" || s == "purple" || c == "" {
	}
	_ = k == kind.Toy
	_ = Color(s) == Green
	_ = len("red")
	dir := "toy"       // want `"toy" assigned as a plain string; kind.Toy holds this value`
	dir = "green"      // want `"green" assigned as a plain string; enumlit.Green holds this value`
	var other = "tool" // want `"tool" assigned as a plain string; kind.Tool holds this value`
	_, _ = dir, other
	label := "anything"
	_ = label
}

func name() string {
	return "red" // want `"red" returned as a plain string; enumlit.Red holds this value`
}
