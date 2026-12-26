package strfields

import "example.com/org/shop/kind"

type Parcel struct {
	Kind  string
	Typed kind.Kind
	Alias kind.Alias
	Note  string
}

type Request struct{ Method string }

// Aliased is a pointer to a Parcel under another name.
type Aliased = *Parcel

func uses(p Parcel, q *Parcel) {
	if p.Kind == "gift" { // want `Parcel.Kind compared to "gift"; give the field a declared type with constants`
	}
	if "bulk" != q.Kind { // want `Parcel.Kind compared to "bulk"; give the field a declared type with constants`
	}
	switch p.Kind {
	case "gift": // want `Parcel.Kind switched on "gift"; give the field a declared type with constants`
	case "":
	}
	if p.Typed == kind.Tool || p.Note == "" {
	}
	// A field of an alias of a declared type has a declared type.
	if p.Alias == kind.Tool {
	}
	// And a struct reached through an alias of itself is still named.
	var a Aliased = &p
	if a.Kind == "gift" { // want `Parcel.Kind compared to "gift"; give the field a declared type with constants`
	}
	local := p.Kind
	if local == "gift" {
	}
}
