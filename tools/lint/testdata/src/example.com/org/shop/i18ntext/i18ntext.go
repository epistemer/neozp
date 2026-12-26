package i18ntext

import (
	"fmt"

	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
)

// Text is a text in each language, by its code.
type Text map[string]string

type Aisle struct {
	Key  string
	Name Text
	// Suggest is shown beside the aisle.
	Suggest string
}

// The shape this check exists for: names people read, typed into the code
// once for each language.
var Aisles = []Aisle{
	{"tools", Text{"ru": "\u0418\u043d\u0441\u0442\u0440\u0443\u043c\u0435\u043d\u0442\u044b", "en": "Tools"}, "Hand tools"}, // want `"\p{Cyrillic}+" is written per language` `"Tools" is written per language` `"Hand tools" is given as Suggest`
	{Key: "toys", Name: Text{"en": "toys"}, Suggest: "Toys and games"},                                                       // want `"toys" is written per language` `"Toys and games" is given as Suggest`
	{Key: "garden", Suggest: "none"},
}

// Declared text is what the check asks for.
var (
	L10nTools = i18n.Key("aisle.tools", "Hand tools")
	ErrGone   = errors.Key("errors.shop.gone", "the shelf is gone")
	russian   = i18n.Locale{Code: "ru", NativeName: "\u0420\u0443\u0441\u0441\u043a\u0438\u0439"}
	locales   = []*i18n.Locale{{Code: "ru", NativeName: "\u0420\u0443\u0441\u0441\u043a\u0438\u0439"}}
)

const reached = "the shelf is already full"

func refuse(rule, why string) error { return fmt.Errorf("%s: %s", rule, why) }

func close(id int, reason string) {}

type row struct{ DisplayName, FileName, Note string }

func uses(id int) *i18n.K {
	_ = refuse("shelf", "a shelf holds one aisle") // want `"a shelf holds one aisle" is given as why`
	close(id, reached)                             // want `"the shelf is already full" is given as reason`
	close(id, fmt.Sprintf("moved from %d", id))    // want `"moved from %d" is given as reason`
	close(id, "expired")
	r := row{DisplayName: "Aisle", FileName: "aisle.csv"} // want `"Aisle" is given as DisplayName`
	r.Note = "Ask the staff"                              // want `"Ask the staff" is given as Note`
	welcome := "\u0414\u043e\u0431\u0440\u043e"           // want `"\p{Cyrillic}+" is written in one language`
	fmt.Println("no translation needed in a log", r, welcome)
	_ = map[string]string{"to": "Cairo", "id": "Seven"}
	return i18n.Static("Not built yet") // want `"Not built yet" is shown untranslated`
}

func (r row) String() string { return fmt.Sprintf("row of %s", r.Note) }

func labels(id int) []string {
	label := fmt.Sprintf("shelf #%d", id)                  // want `"shelf #%d" builds text`
	out := append([]string{}, fmt.Sprintf("Aisle %d", id)) // want `"Aisle %d" builds text`
	out = append(out, fmt.Sprintf("a.shelf = $%d and b.state in ('open', $%d)", id, id))
	out = append(out, fmt.Sprintf("it costs $%d to send", id)) // want `"it costs \$%d to send" builds text`
	fmt.Println(fmt.Sprintf("shelf %d is moved", id))
	if id < 0 {
		panic(fmt.Sprintf("no shelf %d", id))
	}
	return append(out, label, fmt.Sprintf("%s (%d)", label, id), fmt.Sprintf("shelf:%d", id))
}

type page struct{ HTMLTitle, UIHint, URL string }

type refuser func(reason string) error

func tag(string) {}

func shapes(r refuser) {
	_ = []*Aisle{{Suggest: "Power tools"}}                      // want `"Power tools" is given as Suggest`
	_ = page{HTMLTitle: "Welcome back", UIHint: "Pick a shelf"} // want `"Welcome back" is given as HTMLTitle` `"Pick a shelf" is given as UIHint`
	_ = page{URL: "Not text"}
	_ = r("The shelf is gone") // want `"The shelf is gone" is given as reason`
	tag("Alpha")
	// Three letters that begin like a language's code are not one.
	_ = map[string]string{"env": "prod", "url": "https://shop.example"}
	_ = map[string]string{"ar_EG": "one", "en-GB": "two"} // want `"one" is written per language` `"two" is written per language`
	// One text is one finding, however it is put together.
	_ = i18n.Static("\u0414\u043e\u0431\u0440\u043e " + "\u043f\u043e\u0436\u0430\u043b\u043e\u0432\u0430\u0442\u044c") // want `"\p{Cyrillic}+ \p{Cyrillic}+" is shown untranslated`
	together := ("\u0414\u043e\u0431\u0440\u043e " + "\u043f\u043e\u0436\u0430\u043b\u043e\u0432\u0430\u0442\u044c")    // want `"\p{Cyrillic}+ \p{Cyrillic}+" is written in one language`
	_ = Aisle{Name: Text{"en": ("Tools")}, Suggest: together}                                                           // want `"Tools" is written per language`
}
