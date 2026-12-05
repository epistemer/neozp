Measured 2026-12-01 against Confab ([epistemer/example](https://github.com/epistemer/example)) first at `bb9c7f9`, again at `7d9b38d` after Confab's iteration 5 (see "After iteration 5"), and on 2026-12-05 after Confab adopted the releases of 2026-12-02 to 2026-12-05 (see "After adopting the releases"), each with the module versions its `go.mod` selects. Written by [`tools/surface`](../tools/surface), which answers the progress report of 2026-11-29 (§5.2): nothing measured how much of each package's exported surface Confab uses, so D2's v1 gate ("Confab uses the package's whole surface with no open bug or contradiction") couldn't be checked. This measures the first half. It judges nothing and changes no gate.

## What is counted

- **Denominator:** every exported package-level function, type, constant and variable, and every declared method of an exported (non-interface) type, in every package of each neozp module in Confab's build list. Not counted: internal packages, commands, examples, test data, generated `zz_*`/`*_templ.go` files of the libraries, struct fields, interface methods, and helper packages named `*test` that Confab doesn't import.
- **Used in code:** a name Confab's non-test code, generated files included, refers to. **Tests only:** referred to only from `_test.go` files, `e2e/` included.
- **Catalogues:** `ui/icons` has one function per Lucide icon (2,554 exported), so it is counted apart; 2,549 unused icons would otherwise read as 2,549 unused features.

## Limits

Unused is not untested, and used is not exercised.

- A method that only satisfies an interface (`Render`, `Error`, `ServeHTTP`) or that templ and builders call implicitly is not a reference, so a `…Spec` type or its `Render` can show as unused while the feature runs.
- A name used once counts the same as a name used in every handler.
- `htmz/embed` shows as not imported because ui's `theme` embeds and serves it; it is used through ui.
- `messages/webpush` entered Confab's `go.mod` in iteration 5 (it was absent at the first measure), so it appears below.
- `genx` and `handlers/cmd` are tools Confab runs (`go tool`), not libraries it imports; only `genxtest` appears.

## After iteration 5

The first measure found 41.4% of 1,400 exported identifiers used in code; after iteration 5 ([example#24](https://github.com/epistemer/example/pull/24), [#25](https://github.com/epistemer/example/pull/25)) it is 43.3% of 1,408. The change is small because most of what is unused is wide (cfgx's DSL, ui's components), and iteration 5 built only what a conference organiser would really use, not what would raise a number.

| Module | First | After |
|---|---:|---:|
| auth | 56.1% | 59.6% |
| cfgx | 30.1% | 34.5% |
| errors | 30.9% | 34.5% |
| handlers | 44.6% | 44.6% |
| i18n | 37.9% | 40.9% |
| messages | 29.6% | 31.5% |
| messages/messagesschema | 57.1% | 71.4% |
| messages/webpush | not imported | 25.0% |
| models | 62.5% | 65.6% |
| ui | 41.0% | 41.5% |

What iteration 5 now uses: auth's recovery codes at sign-in and device management (`Devices`, `ForgetDevice`); `ui/remote` for the speaker record type; messages' `smtp` transport (tested against a server on the loopback) and `webpush` (a fake push service that decrypts the payload); cfgx's URL and byte-size kinds and an `AllOrNone` rule; errors' `RateLimited` and `Unavailable` kinds in the API key guard; i18n's `Orphans` and `Prune`.

What Confab leaves unused on purpose, so a later reading of D2 can count it as not-a-gap or decide otherwise (reasons in Confab's `docs/findings.md`, F79 and "Left unused on purpose"): auth's SMS second factor, the other 2,549 `ui/icons`, cfgx's list, file and location keys, errors' `Def` values and `Internal` kind, i18n's `DeleteLocale`, and the kernel's providers that ui's own components use for it. handlers did not move: its unused names are the error vocabulary and `Table.Link`/`Search`, which Confab's routes reach through generated code.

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

## After adopting the releases (2026-12-05)

Confab ([example#28](https://github.com/epistemer/example/pull/28), [#29](https://github.com/epistemer/example/pull/29), [#30](https://github.com/epistemer/example/pull/30)) moved onto cfgx v0.5.0, i18n v0.5.0, genx v0.3.0, models v0.6.0, messages v0.5.0, auth v0.5.0 (with `apikey` v0.1.0), handlers v0.6.0 and ui v0.10.1, and deleted what they replace. The share used in code is 43.4% of 1,478 exported identifiers (43.3% of 1,408 before). The total hardly moves, as after iteration 5: the work was deleting hand-written code for released packages, which counts as use once and removes lines Confab owned.

What changed in the numbers: auth 59.6% to 62.6% (scoped permissions: `ScopedPermission`, `CanOn`, `WithOwner`; the passkey `Script`), the new `auth/apikey` at 40.0% (`Create`, `Verify`, `Revoke`, `List`, `Used`, `RevokeOwner`), `authguard` at 16.7% of 12 (its `WithAPIKeys` and `New`; the rest is tuning options such as `KeyLimit` and `KeyClient`), cfgx 34.5% to 35.3% (`KeyInfo.Format`), i18n 40.9% to 42.4% (`ErrUnknownLocale`), messages 31.5% (`WithSubject`, `Event.Subject`) and ui 41.5% to 41.7% (`Reply.Success`, `components.QR`, `remote.Label`, `Variant.Context`). genx's `after:` is manifest YAML, not an identifier, so it shows in no number.

What stays unused on purpose, in addition to the list above: `authguard`'s key-limit tuning (the defaults fit), `apikey`'s `RevokeOwned` and `CanOn` (nothing in Confab scopes a key to one thing), and `handlerstest`, which Confab's own route tests don't use (a follow-up the user set aside on 2026-12-05).
