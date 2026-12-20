package declkeys // want package:"1 keys"

import "github.com/epistemer/errors"

var ErrGone = errors.Key("errors.store.gone", "the product is gone")

var codes = map[string]int{
	"errors.store.gone": 410, // want `"errors.store.gone" repeats the key declared by declkeys.ErrGone \(errors.Key\); use the declared value`
}

func is(key string) bool {
	return key == "errors.store.gone" // want `"errors.store.gone" repeats the key declared by declkeys.ErrGone \(errors.Key\); use the declared value`
}

func other(key string) bool { return key == "errors.store.other" }
