package kind

// Kind is a kind of product.
type Kind string

const (
	Tool  Kind = "tool"
	Toy   Kind = "toy"
	Other Kind = ""
)

// Mode is a lock clause.
type Mode string

const Share Mode = " for share"
