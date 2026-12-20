package strfields

import "example.com/org/shop/kind"

type Proposal struct {
	Kind  string
	Typed kind.Kind
	Alias kind.Alias
	Note  string
}

type Request struct{ Method string }

// Aliased is a pointer to a Proposal under another name.
type Aliased = *Proposal

func uses(p Proposal, q *Proposal) {
	if p.Kind == "refund" { // want `Proposal.Kind compared to "refund"; give the field a declared type with constants`
	}
	if "credit" != q.Kind { // want `Proposal.Kind compared to "credit"; give the field a declared type with constants`
	}
	switch p.Kind {
	case "refund": // want `Proposal.Kind switched on "refund"; give the field a declared type with constants`
	case "":
	}
	if p.Typed == kind.Tool || p.Note == "" {
	}
	// A field of an alias of a declared type has a declared type.
	if p.Alias == kind.Tool {
	}
	// And a struct reached through an alias of itself is still named.
	var a Aliased = &p
	if a.Kind == "refund" { // want `Proposal.Kind compared to "refund"; give the field a declared type with constants`
	}
	local := p.Kind
	if local == "refund" {
	}
}
