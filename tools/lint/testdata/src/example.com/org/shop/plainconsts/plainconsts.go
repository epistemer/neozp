package plainconsts

import (
	"fmt"
	"strings"
)

// The shape this check exists for: names for a shop's aisles, in constants
// that look declared, taken by fields and parameters that take any text.
const (
	AisleTools   = "tools"         // want `AisleTools \("tools"\) has no declared type`
	AisleToys    = "toys"          // want `AisleToys \("toys"\) has no declared type`
	AisleOnOrder = "made_to_order" // want `AisleOnOrder \("made_to_order"\) has no declared type`
)

type Aisle struct {
	Key   string
	Floor int
}

var Aisles = []Aisle{{AisleTools, 1}, {AisleToys, 2}}

type Shelf struct{ Aisle string }

func shelf(aisle string) Shelf { return Shelf{aisle} }

var Shelves = []Shelf{shelf(AisleTools), {Aisle: AisleToys}}

// A string in so many words is no better.
const Delivered string = "delivered" // want `Delivered \("delivered"\) has no declared type`

// State has a type: enumlit's business.
type State string

const Open State = "open"

const (
	mapKey   = "until"  // want `mapKey \("until"\) has no declared type`
	compared = "refund" // want `compared \("refund"\) has no declared type`
	returned = "busy"   // want `returned \("busy"\) has no declared type`
	assigned = "late"   // want `assigned \("late"\) has no declared type`
	// Codes are values too once they are switched on.
	codeSent = "1901" // want `codeSent \("1901"\) has no declared type`
)

// Pieces of text, and names another module's package asks for as strings.
const (
	prefix  = "own:"
	word    = "aisle"
	header  = "x-shop"
	query   = "select 1 from aisles"
	timeFmt = "2006-01-02"
	number  = 3
	empty   = ""
)

func uses(kind string) (string, map[string]string) {
	if kind == compared {
		return returned, map[string]string{mapKey: ""}
	}
	switch kind {
	case codeSent:
	}
	note := assigned
	if strings.HasPrefix(note, prefix) || strings.EqualFold(note, header) {
		note = word + query
	}
	return prefix + fmt.Sprint(timeFmt, number, empty), nil
}

func local() Shelf {
	const inside = "garden" // want `inside \("garden"\) has no declared type`
	return Shelf{Aisle: inside}
}
