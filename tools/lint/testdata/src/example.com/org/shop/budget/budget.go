package budget

import (
	"fmt"
	"net/url"
	"strings"
)

type Kind string

const Tool Kind = "tool"

type Shelf struct {
	Aisle string `json:"aisle"`
	Order int
}

func put(aisle string, order int) Shelf { return Shelf{aisle, order} }

func field(name string, err error) error { return fmt.Errorf("%s: %w", name, err) }

var columns = []string{"aisle", "order"} // want `"aisle" is an element` `"order" is an element`

func uses(s Shelf, q url.Values) (string, error) {
	put("tools", 1)           // want `"tools" is passed as aisle to put`
	_ = Shelf{Aisle: "tools"} // want `"tools" is set as Aisle`
	if s.Aisle == "toys" {    // want `"toys" is compared`
		return "none", nil // want `"none" is returned`
	}
	switch s.Aisle {
	case "garden": // want `"garden" is switched on`
	}
	lock := fmt.Sprintf("shelf:%d:move", s.Order) // want `"shelf:%d:move" builds a key`
	lock += "own:" + s.Aisle                      // want `"own:" is joined to other text`
	// Another package's text: a format, a parameter's name.
	fmt.Printf("moved shelf %d\n", s.Order)
	_ = fmt.Sprintf("shelf %d is moved", s.Order)
	q.Set("page", "2")
	_ = url.Values{"page": {"2"}}
	panic("no such shelf: " + strings.ToUpper(lock) + ", " + "0")
}
