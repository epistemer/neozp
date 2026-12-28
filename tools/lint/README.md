# lint

Checks that a neozp app writes a declared value, not its text. Each one is
a [go/analysis](https://pkg.go.dev/golang.org/x/tools/go/analysis)
analyzer; `neozp-lint` runs them all over a module against a baseline, so
an app can switch them on today and remove its old findings over time.

| Check | Reports | Use instead |
| --- | --- | --- |
| `enumlit` | A literal of a declared string type outside a `const` declaration (`state == "actve"`); a plain-string literal equal to a declared value where it is compared, switched on, set as a struct field, assigned or returned (`s == "active"` where `Active` exists, `dir := "sent"` where `Sent` exists). `-enumlit.args` adds arguments. | The constant, and a declared type for the variable |
| `sqlwords` | A quoted word in SQL text equal to a declared value (`where state = 'active'`) | A query parameter holding the constant, or the database's enum type with models' generated Go type |
| `declkeys` | A literal equal to the key of an `errors.Key`, `i18n.Key`, `access.Permission`, audit, jobs or files declaration (`k == "errors.shop.gone"`) | The declared value: `errors.Is`, a map keyed by it |
| `mapkeys` | A literal key of a `map[string]T`, in a composite literal or an index | A struct in place of the map, or a key type with declared constants |
| `strfields` | A literal compared to, or a case of a switch on, a plain-string field of a struct declared in the module (`in.Kind == "gift_wrap"` where `Kind` is a `string`): an enumeration nobody declared yet, which `enumlit` cannot see | A declared type with constants for the field |
| `plainconsts` | A string constant with no declared type that stands for a value (`const AisleTools = "tools"`): it is set in a field, passed to the module's own functions, compared, switched on, returned or used as a key. It has a name, so it looks declared, and every place that takes it takes any text | A declared type for the constants, and for the field or parameter that takes them |
| `i18ntext` | Text people read, typed into the code: letters outside the Latin script anywhere, a text under a language code in a map (`Text{"en": "Tools"}`), words given to a string field or parameter named for such text (`reason`, `label`, `suggest`; `-i18ntext.names` changes the list), and words given to `i18n.Static` | `i18n.Key`, or `errors.Key` for a refusal |
| `idparams` | A literal passed to a string parameter named `action`, `kind`, `purpose`, `scope`, `perm`, `permission`, `state`, `status`, `typ`, `mode`, `role`, `event`, `op` or `operation` of the app's own functions (`-idparams.names` changes the list) | A declared value, and a declared type for the parameter |

One check is not about literals:

| Check | Reports | Use instead |
| --- | --- | --- |
| `faults` | An `if err != nil`, or an `err == nil`, after which nothing looks at what a call with a `context.Context` returned: the answer is a refusal that the module declares (`return ErrClosed`), the error's text alone, or nothing found. A call that takes a context, or a row's `Scan`, asks something that can fail by itself, so a database that is gone reads as "you may not", and what would have been tried again isn't | `errors.Is` for the refusal that is meant, and `return err` for the rest |

A call without a context isn't looked at. `strconv.Atoi` or a currency's
`Parse` refuses what the caller gave it, and answering that with a refusal is
right. Giving the error to any function counts as looking at it, a log line
included. So does answering with another error, or ending the program.

`budget` reports every literal the others don't account for and whose place
doesn't either: one the module passes to itself, sets in its own structs,
returns, compares or joins to other text. The checks above look for shapes
someone has seen before; `budget` is for the next one. Its lines in the
baseline are the literals a person has read and left, so each new one is read
too. A format, a log line, a query or a header's name, given to a package
outside the module, is not reported, also in a `[]string` or a `[]byte` that
package takes.

Some texts another package holds are still the module's own, and reported:

- set in a struct's field of type `any` or of a type parameter
  (`sql.NamedArg`, `sql.Null`);
- in a list or map given as `any`, or in a `[]any` or a `map[string]any`;
- assigned under a key of a map of `any`;
- given to a type parameter (`slices.Contains`);
- in a row given to `encoding/csv`: a file's columns are the app's to name.

A text given as `any` by itself, as to `fmt.Println`, is not, nor is one in a
literal of another package's map type, such as a log line's fields.

Where another check reports the same literal, `budget` doesn't: `neozp-lint`
leaves it out, with `-only budget` too. `go vet` runs each check by itself, so
there `budget` repeats what the others report.

A finding is fixed by a declaration with a type, not by giving the string a
name: that only moves it from one check to `plainconsts`.

An enumeration is a defined string type with constants, in the checked
package or a package it imports from its own module (the first three path
elements, such as `github.com/acme/shop`). The empty string, generated
files are never reported, and `_test.go` files only with `-tests`, which `go
vet` doesn't have. `plainconsts`, `i18ntext` and `budget` also
leave out packages that help tests, whose names end in "test". `i18ntext`
doesn't see text in a templ file, since templ's output is generated.

## Running it

```sh
go run github.com/epistemer/neozp/tools/lint/cmd/neozp-lint@latest -C . -baseline lint.baseline
```

- Without `-baseline`, every finding fails the run.
- With `-baseline`, the findings it lists pass; a new one fails, and so
  does a listed one that is gone, so the file only shrinks.
- `-write` rewrites the baseline from the current findings. Run it after
  removing findings, and review the diff like code; never add lines by hand.
- A pull request that takes a newer version of the checks adds its findings to
  the baseline once. Give each group of them an issue, or they stay.
- One baseline serves a build with a tag and one without
  (`GOFLAGS=-tags=demo`). The lines of a file that is there and that the build
  leaves out are neither used nor gone, and `-write` keeps them.
- `-only enumlit,sqlwords` runs some of the checks. With `-baseline` it
  judges only those checks' lines; `-write` with `-only` is refused, since it
  would drop the others' lines.

### Over the tests

```sh
neozp-lint -C . -tests -baseline lint-tests.baseline
```

A test that compares a state with `"settled"` goes on passing when the constant
gets another value, and one that looks for a page's words fails when somebody
words them better. With `-tests` the run reads `_test.go` files and nothing
else, so it takes a baseline of its own, by the checks where text in a test is
as wrong as in the code: `enumlit`, `sqlwords`, `declkeys`, `strfields` and
`idparams`. There `declkeys` also reports a literal that copies the whole text
of a declared key, if it has more than one word.

The other checks stay out. A test writes a request as a client writes it, or
it proves nothing about the request, and its names and reasons are what a
person would type.

A baseline line is the file, the check and the finding's key, separated by
tabs, then how many times that key appears in that file. It holds no line
numbers, so moving code does not change it. The key is the message without
the part that depends on other packages: `sqlwords`, `declkeys` and the
plain-string rule of `enumlit` name the packages that declare a value in
their message, and leave them out of the key, so a package that starts
declaring the same value elsewhere does not change every line.

`declkeys` sees the keys of every package in the run, not only the ones a
package imports, when run by `neozp-lint`; so do `enumlit`, `sqlwords` and
`strfields` for declared values, so `dir := "sent"` is reported when only a
package the file does not import declares `Sent`. Under `go vet` they see
imported packages only.

One such key is no repeat: a constant of a defined type
(`const ActionDelete Action = "orders.delete"`) whose text is also the key of
a value that only a package it doesn't import declares, as the permission of
the page that deletes an order. The constant is a declared value itself, of
another kind, and nothing goes wrong when one of the two is renamed. It is
still reported when the package declares the key or imports it, since it could
use the value then. So is any comparison, map key, argument or plain constant.
