package strfields

import "example.com/org/shop/kind"

type Proposal struct {
	Kind  string
	Typed kind.Kind
	Note  string
}

type Request struct{ Method string }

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
	local := p.Kind
	if local == "refund" {
	}
}
