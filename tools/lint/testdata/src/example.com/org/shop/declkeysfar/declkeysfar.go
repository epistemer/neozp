package declkeysfar // want package:"1 keys"

// This package repeats keys of packages that it doesn't import: the test puts
// them in declkeys.Known, as neozp-lint does for a whole program.

import "github.com/epistemer/errors"

var ErrNear = errors.Key("errors.shop.near", "declared here")

// Action is what an operation is called, wherever a page is.
type Action string

// The page's permission has this text too, and is another thing: a value of
// another type, in a package that this one can't name.
const ActionDelete Action = "orders.delete"

const (
	ActionPack = Action("orders.pack")
	// A key that a package in reach declares can be used.
	ActionNear Action = "errors.shop.near" // want `"errors.shop.near" repeats the key declared by declkeysfar.ErrNear \(errors.Key\); use the declared value`
)

// A copy with no type of its own stands for nothing but the key.
const copied = "orders.delete" // want `"orders.delete" repeats the key declared by routes.PermOrdersDelete \(access.Permission\); use the declared value`

const typed string = "orders.delete" // want `"orders.delete" repeats the key`

// Neither does a variable: it can hold any other.
var action Action = "orders.delete" // want `"orders.delete" repeats the key`

func may(key string, a Action) bool {
	return key == "orders.delete" || // want `"orders.delete" repeats the key`
		a == "orders.pack" // want `"orders.pack" repeats the key`
}
