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
| `mapkeys` | A literal key of a `map[string]T`, in a composite literal or an index | A declared constant, or a struct in place of the map |
| `strfields` | A literal compared to, or a case of a switch on, a plain-string field of a struct declared in the module (`in.Kind == "provider_refund"` where `Kind` is a `string`): an enumeration nobody declared yet, which `enumlit` cannot see | A declared type with constants for the field |
| `idparams` | A literal passed to a string parameter named `action`, `kind`, `purpose`, `scope`, `perm`, `permission`, `state`, `status`, `typ`, `mode`, `role`, `event`, `op` or `operation` of the app's own functions (`-idparams.names` changes the list) | A declared value, and a declared type for the parameter |

An enumeration is a defined string type with constants, in the checked
package or a package it imports from its own module (the first three path
elements, such as `github.com/acme/shop`). The empty string, generated
files and tests are never reported.

## Running it

```sh
go run github.com/epistemer/neozp/tools/lint/cmd/neozp-lint@latest -C . -baseline lint.baseline
```

- Without `-baseline`, every finding fails the run.
- With `-baseline`, the findings it lists pass; a new one fails, and so
  does a listed one that is gone, so the file only shrinks.
- `-write` rewrites the baseline from the current findings. Run it after
  removing findings, and review the diff like code; never add lines by hand.
- `-only enumlit,sqlwords` runs some of the checks. With `-baseline` it
  judges only those checks' lines; `-write` with `-only` is refused, since it
  would drop the others' lines.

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
