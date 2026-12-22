package budget

import (
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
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
	_ = url.Values{"sort": {"asc"}}
	panic("no such shelf: " + strings.ToUpper(lock) + ", " + "0")
}

// Another module's type or function asks for the []string, the []byte or the
// field the text stands in.
func given(w io.Writer, req *http.Request) {
	_ = http.Header{"Accept": {"application/json"}}
	_ = http.Header(map[string][]string{"Accept": {"application/json"}})
	_ = &tls.Config{NextProtos: []string{"h2"}}
	_ = strings.NewReplacer([]string{"aisle", "shelf"}...)
	_ = strings.Join([]string{"hand tools", "toys and games"}, ", ")
	_, _ = w.Write([]byte("ok"))
	req.Method = "POST"
	req.Header["Accept"] = []string{"text/html"}
	http.DefaultClient.Transport.(*http.Transport).TLSClientConfig.ServerName = "shop.example"
}

type buffer struct{ held []byte }

func (b *buffer) put(p []byte) { b.held = p }

type Method func(s Shelf, aisle, notes string)

func (s Shelf) Put(aisle, notes string) {}

// The module's own, whoever the call around it belongs to.
func own(w io.Writer, b *buffer, s Shelf) {
	_ = strings.Join([]string{"aisle:", s.Aisle}, "")                  // want `"aisle:" builds a key`
	_ = json.NewEncoder(w).Encode(map[string]string{"state": "moved"}) // want `"state" is an element` `"moved" is an element`
	_ = slices.Contains([]string{"open", "shut"}, s.Aisle)             // want `"open" is an element` `"shut" is an element`
	_ = slices.Contains(columns, "floor")                              // want `"floor" is passed to Contains`
	_ = csv.NewWriter(w).Write([]string{"shelf"})                      // want `"shelf" is an element`
	b.put([]byte("ok"))                                                // want `"ok" is converted`
	s.Aisle = "tools"                                                  // want `"tools" is assigned`
	Shelf.Put(s, "tools", "x")                                         // want `"tools" is passed as aisle to Put` `"x" is passed as notes to Put`
	_ = []*Shelf{{Aisle: "toys"}}                                      // want `"toys" is set as Aisle`
}
