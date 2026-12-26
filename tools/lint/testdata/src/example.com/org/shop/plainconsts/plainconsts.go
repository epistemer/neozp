package plainconsts

import (
	"crypto/tls"
	"database/sql"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"example.net/other/ext"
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

// A value in capitals is a value.
const (
	StatusActive = "ACTIVE"      // want `StatusActive \("ACTIVE"\) has no declared type`
	KindCard     = "CREDIT_CARD" // want `KindCard \("CREDIT_CARD"\) has no declared type`
	RoleBuyer    = "Buyer"       // want `RoleBuyer \("Buyer"\) has no declared type`
	EventMoved   = "ShelfMoved"  // want `EventMoved \("ShelfMoved"\) has no declared type`
	AcceptHeader = "Accept"
	ShelfHeader  = "X-Shelf" // not used here: others may pass it on as a header
)

type Order struct{ Status, Role string }

var First = Order{StatusActive, RoleBuyer}

const (
	encoding = "gzip"
	public   = "public"
	payload  = "ok"
	host     = "shop.example"
	method   = "POST"
	bytes    = "held" // want `bytes \("held"\) has no declared type`
	listed   = "shut" // want `listed \("shut"\) has no declared type`
	sought   = "open" // want `sought \("open"\) has no declared type`
	hushed   = "hush" // want `hushed \("hush"\) has no declared type`
	shelved  = "late" // want `shelved \("late"\) has no declared type`
	query1   = "count"
	inField  = "shut" // want `inField \("shut"\) has no declared type`
	inPlace  = "open" // want `inPlace \("open"\) has no declared type`
	inList   = "wide" // want `inList \("wide"\) has no declared type`
	argName  = "state"
	stored   = "moved" // want `stored \("moved"\) has no declared type`
)

var held []byte

func given(w io.Writer, req *http.Request, cfg *tls.Config, s *Shelf) {
	_ = http.Header{"Accept-Encoding": {encoding}}
	_ = http.FileServer(http.Dir(public))
	_, _ = w.Write([]byte(payload))
	cfg.ServerName = host
	req.Method = method
	held = []byte(bytes)
	_ = slices.Contains([]string{listed}, s.Aisle)
	_ = slices.Index([]string{}, sought)
	s.Aisle = stored
}

func open(enc *xml.Encoder, n *sql.Null[string], db *sql.DB) {
	_ = (*xml.Encoder).EncodeElement(enc, []string{hushed}, xml.StartElement{})
	n.V = shelved
	_ = sql.NamedArg{Name: argName, Value: inField}
	_ = sql.Null[string]{inPlace, true}
	_ = ext.Entry{Values: []any{inList}}
	_, _ = (*sql.DB).Exec(db, string(query1))
}
