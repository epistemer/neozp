Measured 2026-12-01 against Confab ([epistemer/example](https://github.com/epistemer/example)) at `bb9c7f9`, with the module versions its `go.mod` selects. Written by [`tools/surface`](../tools/surface), which answers the progress report of 2026-11-29 (§5.2): nothing measured how much of each package's exported surface Confab uses, so D2's v1 gate ("Confab uses the package's whole surface with no open bug or contradiction") couldn't be checked. This measures the first half. It judges nothing and changes no gate.

## What is counted

- **Denominator:** every exported package-level function, type, constant and variable, and every declared method of an exported (non-interface) type, in every package of each neozp module in Confab's build list. Not counted: internal packages, commands, examples, test data, generated `zz_*`/`*_templ.go` files of the libraries, struct fields, interface methods, and helper packages named `*test` that Confab doesn't import.
- **Used in code:** a name Confab's non-test code, generated files included, refers to. **Tests only:** referred to only from `_test.go` files, `e2e/` included.
- **Catalogues:** `ui/icons` has one function per Lucide icon (2,554 exported), so it is counted apart; 2,549 unused icons would otherwise read as 2,549 unused features.

## Limits

Unused is not untested, and used is not exercised.

- A method that only satisfies an interface (`Render`, `Error`, `ServeHTTP`) or that templ and builders call implicitly is not a reference, so a `…Spec` type or its `Render` can show as unused while the feature runs.
- A name used once counts the same as a name used in every handler.
- `htmz/embed` shows as not imported because ui's `theme` embeds and serves it; it is used through ui.
- `messages/webpush` is not in Confab's `go.mod` at all, so it doesn't appear below: push notifications (messages' Q7) are exercised by messages' own tests only.
- `genx` and `handlers/cmd` are tools Confab runs (`go tool`), not libraries it imports; only `genxtest` appears.

## Reading it

Coverage by module is in the summary. The groups below are what the tool's "Wholly unused" and per-package lists show, grouped as whole features, for whoever applies D2. The tool does not say which of them matter.

- **auth (56% in code).** Not used: SMS codes and recovery codes as methods (`MethodSMSCode`, `SMSCode`, `MethodRecoveryCode`, `RecoveryCode`), device management (`Auth.Devices`, `ForgetDevice`), `ResetFactors`, TOTP `Rekey`, refresh tokens (`Reissue`), `Revoke`/`RevokeUser` and `Require` on the request, `CheckPassword`, the options `WithClaims`, `WithClient`, `WithClock`, and the whole plug-in surface for new proof methods (`method.go`). `auth/access` leaves `Can`, `Members`, `Withdraw`, `RenameGroup`, `DeleteGroup` and `Stale` unused (Confab checks permissions through the guard).
- **cfgx (30%).** Most of the schema DSL's key kinds (ints, floats, URLs, locations, byte sizes, lists and maps, file and secret-file keys), the cross-key rules (`AllOrNone`, `ExactlyOne`, `Requires`, `RelevantIf`), formats other than the ones Confab's skeleton uses, `engine.Load` and its layers (the programmatic path), the admin `Writer`, the store's admin API (`Get`, `List`, `History`, `Reset`, `Update`), and the secret helpers.
- **errors (31%).** `Def`, `Def1`–`Def3` as values (Confab declares through `Key`/`Key1`/`Key2`), `Key3`, the kinds `Internal`, `RateLimited` and `Unavailable`, `KindOf`, `All`, `Unknown`, `Unwrap` and `AsType`.
- **handlers (45%).** `Mount`'s methods, the error vocabulary (`ErrBadParam`, `ErrNotFound`, `WriteJSON`, `WithMaxBody`, …), `Link`'s accessors, `Table.Link`/`Search`/`Routes`, `ParamBool`/`ParamUint`. `middleware`: `Recover` (default-on, never named), `Boosted`, `Flash.Messages`, the flash levels.
- **i18n (38%).** Locale management (`DeleteLocale`, `UpdateLocale`, `Match`, `ParseAcceptLanguage`), the cookie helpers, `Orphans` and `Prune`, dynamic keys, and the `Static*` constructors for non-strings.
- **messages (30%; 39% with tests).** The transports: `smtp` is imported for one name (9 of 10 unused) and `dir` is never imported (the schema and config choose them), `Messages.Each`, `Cancel`, `Compact`, the state and reason constants, and `Transport`/`Record`/`Envelope` as types.
- **models (62%).** The comparison operators `Gt`, `Ge`, `Lt`, `Le`, `ErrQuery`, `Labeler`, and the column kinds `UUID`, `Numeric` and `Infinite`.
- **ui (41%; 43% with tests).** Whole features unused: `ui/remote` (never imported), the kernel's providers, ids and slots (`ui`, 6 of 34 used), `components.Dialog`, `Menu`, `Pagination`, `EmptyState`, `RowForm`, `Toasts`, `elements.ImageOf`/`Zoom`, `layout.LocaleMenu`, `catalog.New` (the catalogue server; stories run only in tests), `tables.Column.Image`/`Zoom`/`Unpaged`/`Prefixed`, `theme`'s `Defaults` setters and handler.
- **Fully used:** `authschema`, `oidc`, `passkey`, `authguard`, `i18nschema`, `themeschema`, `forms/files` and `models/option` (each is two or three names).

D2's wording ("whole surface") and this measure differ: nothing here says what counts as "whole". These numbers are the input for deciding that, per package, and the unused groups above are the candidates for a Confab iteration or for a statement that a feature is out of D2's scope.

