# neozp surface coverage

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

## Summary

| Module | Packages | Exported | Used in code | Used only in tests | Unused | In code | Code or tests |
|---|---:|---:|---:|---:|---:|---:|---:|
| `github.com/epistemer/auth` v0.5.0 | 2 | 179 | 112 | 3 | 64 | 62.6% | 64.2% |
| `github.com/epistemer/auth/apikey` v0.1.0 | 2 | 25 | 10 | 1 | 14 | 40.0% | 44.0% |
| `github.com/epistemer/auth/authschema` v0.3.0 | 1 | 3 | 3 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/auth/oidc` v0.3.0 | 1 | 3 | 3 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/auth/passkey` v0.4.0 | 1 | 5 | 5 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/cfgx` v0.5.0 | 4 | 235 | 83 | 3 | 149 | 35.3% | 36.6% |
| `github.com/epistemer/errors` v0.2.0 | 1 | 55 | 16 | 0 | 39 | 29.1% | 29.1% |
| `github.com/epistemer/genx` v0.3.0 | 1 | 4 | 0 | 1 | 3 | 0.0% | 25.0% |
| `github.com/epistemer/handlers` v0.6.0 | 3 | 93 | 41 | 2 | 50 | 44.1% | 46.2% |
| `github.com/epistemer/handlers/authguard` v0.6.0 | 1 | 12 | 2 | 0 | 10 | 16.7% | 16.7% |
| `github.com/epistemer/handlers/openapi` v0.6.0 | 1 | 6 | 4 | 0 | 2 | 66.7% | 66.7% |
| `github.com/epistemer/htmz/embed` v0.1.0 | 1 | 4 | 0 | 0 | 4 | 0.0% | 0.0% |
| `github.com/epistemer/i18n` v0.5.0 | 2 | 66 | 28 | 3 | 35 | 42.4% | 47.0% |
| `github.com/epistemer/i18n/i18nschema` v0.1.0 | 1 | 1 | 1 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/messages` v0.5.0 | 5 | 111 | 35 | 10 | 66 | 31.5% | 40.5% |
| `github.com/epistemer/messages/authmessages` v0.2.0 | 1 | 7 | 6 | 0 | 1 | 85.7% | 85.7% |
| `github.com/epistemer/messages/messagesschema` v0.3.0 | 1 | 7 | 5 | 0 | 2 | 71.4% | 71.4% |
| `github.com/epistemer/messages/webpush` v0.2.0 | 1 | 8 | 2 | 0 | 6 | 25.0% | 25.0% |
| `github.com/epistemer/models` v0.6.0 | 3 | 32 | 21 | 0 | 11 | 65.6% | 65.6% |
| `github.com/epistemer/ui` v0.10.1 | 16 | 611 | 255 | 13 | 343 | 41.7% | 43.9% |
| `github.com/epistemer/ui/palette` v0.10.1 | 1 | 10 | 9 | 0 | 1 | 90.0% | 90.0% |
| `github.com/epistemer/ui/theme/themeschema` v0.2.0 | 1 | 1 | 1 | 0 | 0 | 100.0% | 100.0% |
| **all** | 51 | 1478 | 642 | 36 | 800 | 43.4% | 45.9% |

Catalogues, counted apart (a data set, not an API):

| Package | Exported | In code | Tests only | Unused |
|---|---:|---:|---:|---:|
| `github.com/epistemer/ui/icons` | 2554 | 5 | 0 | 2549 |

"In code" is the share of exported identifiers the app's non-test code refers to; "Code or tests" adds those only its `_test.go` files refer to.

## Packages

| Package | Imported by the app | Exported | In code | Tests only | Unused | In code | Code or tests |
|---|:-:|---:|---:|---:|---:|---:|---:|
| `github.com/epistemer/auth` | yes | 147 | 86 | 2 | 59 | 58.5% | 59.9% |
| `github.com/epistemer/auth/access` | yes | 32 | 26 | 1 | 5 | 81.2% | 84.4% |
| `github.com/epistemer/auth/apikey` | yes | 21 | 10 | 0 | 11 | 47.6% | 47.6% |
| `github.com/epistemer/auth/apikey/apikeytest` | yes | 4 | 0 | 1 | 3 | 0.0% | 25.0% |
| `github.com/epistemer/auth/authschema` | yes | 3 | 3 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/auth/oidc` | yes | 3 | 3 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/auth/passkey` | yes | 5 | 5 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/cfgx` | yes | 24 | 8 | 2 | 14 | 33.3% | 41.7% |
| `github.com/epistemer/cfgx/dsl` | yes | 96 | 23 | 0 | 73 | 24.0% | 24.0% |
| `github.com/epistemer/cfgx/engine` | yes | 99 | 44 | 0 | 55 | 44.4% | 44.4% |
| `github.com/epistemer/cfgx/store` | yes | 16 | 8 | 1 | 7 | 50.0% | 56.2% |
| `github.com/epistemer/errors` | yes | 55 | 16 | 0 | 39 | 29.1% | 29.1% |
| `github.com/epistemer/genx/genxtest` | yes | 4 | 0 | 1 | 3 | 0.0% | 25.0% |
| `github.com/epistemer/handlers` | yes | 67 | 31 | 0 | 36 | 46.3% | 46.3% |
| `github.com/epistemer/handlers/authguard` | yes | 12 | 2 | 0 | 10 | 16.7% | 16.7% |
| `github.com/epistemer/handlers/handlerstest` | yes | 8 | 0 | 2 | 6 | 0.0% | 25.0% |
| `github.com/epistemer/handlers/middleware` | yes | 18 | 10 | 0 | 8 | 55.6% | 55.6% |
| `github.com/epistemer/handlers/openapi` | yes | 6 | 4 | 0 | 2 | 66.7% | 66.7% |
| `github.com/epistemer/htmz/embed` | no | 4 | 0 | 0 | 4 | 0.0% | 0.0% |
| `github.com/epistemer/i18n` | yes | 64 | 28 | 1 | 35 | 43.8% | 45.3% |
| `github.com/epistemer/i18n/i18nschema` | yes | 1 | 1 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/i18n/i18ntest` | yes | 2 | 0 | 2 | 0 | 0.0% | 100.0% |
| `github.com/epistemer/messages` | yes | 82 | 32 | 1 | 49 | 39.0% | 40.2% |
| `github.com/epistemer/messages/authmessages` | yes | 7 | 6 | 0 | 1 | 85.7% | 85.7% |
| `github.com/epistemer/messages/dir` | no | 6 | 0 | 0 | 6 | 0.0% | 0.0% |
| `github.com/epistemer/messages/messagesschema` | yes | 7 | 5 | 0 | 2 | 71.4% | 71.4% |
| `github.com/epistemer/messages/messagestest` | yes | 11 | 0 | 9 | 2 | 0.0% | 81.8% |
| `github.com/epistemer/messages/smtp` | yes | 10 | 1 | 0 | 9 | 10.0% | 10.0% |
| `github.com/epistemer/messages/webpush` | yes | 8 | 2 | 0 | 6 | 25.0% | 25.0% |
| `github.com/epistemer/messages/wire` | yes | 2 | 2 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/models/column` | yes | 15 | 11 | 0 | 4 | 73.3% | 73.3% |
| `github.com/epistemer/models/listing` | yes | 15 | 8 | 0 | 7 | 53.3% | 53.3% |
| `github.com/epistemer/models/option` | yes | 2 | 2 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/ui` | yes | 34 | 6 | 2 | 26 | 17.6% | 23.5% |
| `github.com/epistemer/ui/actions` | yes | 22 | 12 | 1 | 9 | 54.5% | 59.1% |
| `github.com/epistemer/ui/catalog` | yes | 9 | 2 | 0 | 7 | 22.2% | 22.2% |
| `github.com/epistemer/ui/catalog/catalogtest` | yes | 5 | 0 | 3 | 2 | 0.0% | 60.0% |
| `github.com/epistemer/ui/components` | yes | 120 | 36 | 0 | 84 | 30.0% | 30.0% |
| `github.com/epistemer/ui/elements` | yes | 87 | 35 | 0 | 52 | 40.2% | 40.2% |
| `github.com/epistemer/ui/forms` | yes | 132 | 64 | 0 | 68 | 48.5% | 48.5% |
| `github.com/epistemer/ui/forms/files` | yes | 2 | 2 | 0 | 0 | 100.0% | 100.0% |
| `github.com/epistemer/ui/forms/formstest` | yes | 3 | 0 | 3 | 0 | 0.0% | 100.0% |
| `github.com/epistemer/ui/forms/rule` | yes | 54 | 27 | 0 | 27 | 50.0% | 50.0% |
| `github.com/epistemer/ui/icons` | yes | 2554 | 5 | 0 | 2549 | 0.2% | 0.2% |
| `github.com/epistemer/ui/inputs` | yes | 6 | 3 | 0 | 3 | 50.0% | 50.0% |
| `github.com/epistemer/ui/layout` | yes | 50 | 27 | 0 | 23 | 54.0% | 54.0% |
| `github.com/epistemer/ui/palette` | yes | 10 | 9 | 0 | 1 | 90.0% | 90.0% |
| `github.com/epistemer/ui/remote` | yes | 9 | 5 | 0 | 4 | 55.6% | 55.6% |
| `github.com/epistemer/ui/tables` | yes | 54 | 29 | 0 | 25 | 53.7% | 53.7% |
| `github.com/epistemer/ui/tables/tablestest` | yes | 4 | 0 | 4 | 0 | 0.0% | 100.0% |
| `github.com/epistemer/ui/theme` | yes | 20 | 7 | 0 | 13 | 35.0% | 35.0% |
| `github.com/epistemer/ui/theme/themeschema` | yes | 1 | 1 | 0 | 0 | 100.0% | 100.0% |

## Wholly unused

Mechanical, not a judgement: packages the app never imports, and files in which every exported identifier is unused (three or more of them). Each is a candidate for "a whole feature" in D2's sense.

### github.com/epistemer/auth v0.5.0

- `method.go` in `(root)`: 7 exported, none used

### github.com/epistemer/cfgx v0.5.0

- `dsl/complete.go` in `dsl`: 4 exported, none used
- `dsl/list.go` in `dsl`: 10 exported, none used
- `dsl/naming.go` in `dsl`: 4 exported, none used
- `engine/admin.go` in `engine`: 5 exported, none used
- `engine/load.go` in `engine`: 16 exported, none used

### github.com/epistemer/htmz/embed v0.1.0

- package `(root)`: not imported (4 exported)

### github.com/epistemer/messages v0.5.0

- `outbox.go` in `(root)`: 3 exported, none used
- package `dir`: not imported (6 exported)

### github.com/epistemer/ui v0.10.1

- `id.go` in `(root)`: 6 exported, none used
- `components/dialog.go` in `components`: 8 exported, none used
- `components/menu.go` in `components`: 16 exported, none used
- `components/more.go` in `components`: 13 exported, none used
- `components/pagination.go` in `components`: 5 exported, none used
- `elements/zoom.go` in `elements`: 5 exported, none used
- `forms/errors.go` in `forms`: 10 exported, none used
- `forms/source.go` in `forms`: 3 exported, none used
- `forms/rule/errors.go` in `forms/rule`: 22 exported, none used
- `layout/locale.go` in `layout`: 3 exported, none used

## Unused, by package

Grouped by file; a method is listed as `Type.Method`. Packages the app doesn't import are summarised above, not listed.

### `github.com/epistemer/auth` (59 of 147 unused)

- `auth.go`: ChannelSMS, Claimer, Client, Directory, MessageKind, MsgFactorAdded, MsgFactorRemoved, MsgInvitation, MsgNewDevice, MsgPasswordChanged, MsgRecoveryCode, MsgRecoveryLink, Option, WithClaims, WithClient, WithClientAddr, WithClock
- `codes.go`: Challenge
- `enroll.go`: Auth.ResetFactors
- `errors.go`: ErrBadCode, ErrBadCredentials, ErrCannotVerify, ErrNotVerified, ErrPasswordCommon, ErrPasswordPersonal, ErrPasswordRequired, ErrPasswordSimple, ErrPasswordTooLong, ErrPasswordTooShort, ErrUserDisabled
- `flow.go`: Carrier, Device, MethodSMSCode, Proof, PurposeAccept, PurposeRecover, Remember, SMSCode, StartOption
- `link.go`: Auth.Link
- `method.go`: AddressOnly, Credential, Identity, Method, MethodInput, MethodResult, Refuse
- `passwords.go`: Auth.CheckPassword
- `refresh.go`: Auth.Reissue
- `request.go`: Level, Verified, Auth.Require, Auth.Revoke, Auth.RevokeUser, Level.Check
- `session.go`: Factor, Result, SessionID
- `totp.go`: Auth.Rekey

### `github.com/epistemer/auth/access` (5 of 32 unused)

- `access/access.go`: Option, Owner, Access.Can, Access.Leave, Access.Stale

### `github.com/epistemer/auth/apikey` (11 of 21 unused)

- `apikey.go`: ErrInvalid, ErrName, ErrScope, Option, WithClock, Key.Allows, Key.Can, Key.CanOn, Store.List, Store.RevokeOwned, Store.Used

### `github.com/epistemer/auth/apikey/apikeytest` (3 of 4 unused)

- `apikeytest/apikeytest.go`: Clock, Clock.Advance, Clock.Now

### `github.com/epistemer/cfgx` (14 of 24 unused)

- `errors.go`: Problem, Errors.Error
- `options.go`: Reason, WithFile
- `secret.go`: NewSecret, Secret.Bytes, Secret.Equal, Secret.Format, Secret.GoString, Secret.LogValue, Secret.MarshalJSON, Secret.MarshalText, Secret.MarshalYAML, Secret.String

### `github.com/epistemer/cfgx/dsl` (73 of 96 unused)

- `dsl/check.go`: StringKey.Len, StringKey.Pattern
- `dsl/complete.go`: CompleteFunc, Completion, Dirs, Files
- `dsl/dsl.go`: AppDef, AtMostOne, BoolKey, ByteSizeKey, CommandDef, DurationKey, ExactlyOne, Export, File, FileKey, Float, FloatKey, Format, GroupDef, Int64, Int64Key, IntKey, JSON, KeyDef, Location, LocationKey, Member, PathKey, RelevantIf, Requires, RuleDef, SecretFile, SecretFileKey, SecretKey, StringKey, Tag, TagDef, URLKey, Uint, UintKey, Usable, YAML, AppDef.EnvPrefix, AppDef.Formats, AppDef.Initialisms, CommandDef.Args, GroupDef.Computed, GroupDef.FlagPrefix, GroupDef.Tags
- `dsl/enum.go`: EnumKey, EnumKey.Example
- `dsl/list.go`: Durations, DurationsKey, Ints, IntsKey, StringMap, StringMapKey, Strings, StringsKey, StringMapKey.Default, StringMapKey.Example
- `dsl/naming.go`: FromEnv, FromFile, FromFlag, Source
- `dsl/text.go`: FormatDate, FormatDateTime, TextFormat, TextKey, TextKey.Default, TextKey.Example, TextKey.Format

### `github.com/epistemer/cfgx/engine` (55 of 99 unused)

- `engine/admin.go`: Writer.AdminKeys, Writer.AdminSettings, Writer.Backend, Writer.History, Writer.WriteText
- `engine/check.go`: Length, Match
- `engine/command.go`: Build
- `engine/complete.go`: Completion
- `engine/engine.go`: Alias, AtMostOne, BindFlags, ExactlyOne, Requires, RuleKind, Snapshot.Store
- `engine/format.go`: FormatDurations, FormatFloat, FormatInt64, FormatInts, FormatLocation, FormatStringMap, FormatStrings, FormatURL, FormatUint
- `engine/list.go`: ParseDurations, ParseInts, ParseStringMap, SplitCSV
- `engine/load.go`: Layer, LayerDefault, LayerEnv, LayerFile, LayerFlag, LayerStore, Load, NoStore, Options, Origin, Result, StoreMode, StoreReadOnly, StoreReadWrite, Warning, Origin.String
- `engine/parse.go`: ParseBytes, ParseFloat, ParseInt64, ParseLocation, ParseUint
- `engine/show.go`: ShowBytes, ShowDurations, ShowLocation
- `engine/write.go`: Edits.SetText, Writer.Snapshot

### `github.com/epistemer/cfgx/store` (7 of 16 unused)

- `store/admin.go`: FormatDate, Record, Store.Bucket, Store.Get, Store.History, Store.Keys, Store.Reset

### `github.com/epistemer/errors` (39 of 55 unused)

- `declare.go`: Def, Def1, Def2, Def3, Key3, Def.Error, Def.K, Def.Kind, Def.T, Def1.Error, Def1.K, Def1.Kind, Def1.T, Def1.Wrap, Def2.Error, Def2.K, Def2.Kind, Def2.T, Def2.Wrap, Def3.Error, Def3.K, Def3.Kind, Def3.T, Def3.With, Def3.Wrap
- `kind.go`: Internal, Kind, Option, RateLimited, Unauthenticated, Unavailable, Kind.Status, Kind.String
- `show.go`: All, KindOf, Unknown
- `std.go`: AsType, ErrUnsupported, Unwrap

### `github.com/epistemer/genx/genxtest` (3 of 4 unused)

- `genxtest/genxtest.go`: Input, Render, RenderParams

### `github.com/epistemer/handlers` (36 of 67 unused)

- `errors.go`: ErrBadParam, ErrInvalidField, ErrInvalidRequest, ErrNotFound, ErrPanic, ErrorWriter, Panic, WithMaxBody, WriteJSON, WriteText, Panic.Error
- `link.go`: Link.Method, Link.Route, Link.String, Link.With
- `mount.go`: Mount, ParamBool, ParamUint, Mount.HandleHTTP, Mount.Writer
- `route.go`: Auth, From, KindBool, KindUint, ParamKind, Surface, WithRoute, Auth.String, ParamKind.String, Surface.String
- `table.go`: Hit, Query, Table.ByKey, Table.Link, Table.Routes, Table.Search

### `github.com/epistemer/handlers/authguard` (10 of 12 unused)

- `apikeys.go`: ErrBothCredentials, ErrKeyUnavailable, ErrNeedsPerson, ErrTooManyKeys, KeyClient, KeyClock, KeyLimit, KeyOption
- `authguard.go`: KeyFrom, Option

### `github.com/epistemer/handlers/handlerstest` (6 of 8 unused)

- `handlerstest/handlerstest.go`: ErrForbidden, ErrNoSession, ErrStale, Guard.Admit, Guard.Check, Guard.Prepare

### `github.com/epistemer/handlers/middleware` (8 of 18 unused)

- `middleware/flash.go`: FlashName, LevelError, LevelInfo, LevelWarning, Flash.Messages
- `middleware/middleware.go`: Boosted, ErrNotLocal, Recover

### `github.com/epistemer/handlers/openapi` (2 of 6 unused)

- `openapi.go`: Router.HandleFunc, Router.ServeHTTP

### `github.com/epistemer/i18n` (35 of 64 unused)

- `errors.go`: ErrFormat, ErrInvalidCode, ErrSourceLocale, ErrUnknownKey
- `http.go`: IgnoreAcceptLanguage, MiddlewareOption, Translator.ClearCookie, Translator.Cookie
- `key.go`: Dynamic, DynamicWrap
- `locales.go`: Translator.DeleteLocale, Translator.Match, Translator.ParseAcceptLanguage, Translator.UpdateLocale
- `resolve.go`: FromContext, T
- `ter.go`: Ker, NoneString, StaticBool, StaticFloat64, StaticInt, StaticInt32, StaticInt64, StaticOptional, StaticOptionalFloat64, StaticOptionalInt, StaticOptionalInt32, StaticOptionalInt64, StaticStringer, Tfunc, Tfunc.T
- `translator.go`: Option, WithBucket, WithCookie, Translator.Source

### `github.com/epistemer/messages` (49 of 82 unused)

- `loop.go`: ReasonCorrupt, ReasonPermanent, ReasonRetryLimit, RecorderFunc, RecorderFunc.Record
- `messages.go`: Cancelled, Channel, EmailTransportSMTP, Envelope, ErrAlreadyRunning, ErrChannelNotAllowed, ErrControlChar, ErrDuplicateKind, ErrInvalidAddress, ErrInvalidSubject, ErrInvalidWindow, ErrMissingDeadline, ErrNoTransport, ErrRender, ErrTooLarge, Expired, Failed, IsPermanent, IsUndeliverable, Kind, Lost, MaxSubject, Permanent, Queued, Record, RendererFunc, RetryAfter, RetryDelay, SMS, Sender, Sent, State, Transport, TransportFunc, Undeliverable, Kind.Key, RendererFunc.Render, TransportFunc.Deliver
- `outbox.go`: Messages.Cancel, Messages.Compact, Messages.Record
- `send.go`: WithBucket, Messages.Each, Messages.Send

### `github.com/epistemer/messages/authmessages` (1 of 7 unused)

- `authmessages.go`: ErrMissingLinkBuilder

### `github.com/epistemer/messages/messagesschema` (2 of 7 unused)

- `schema.go`: Dir, Group

### `github.com/epistemer/messages/messagestest` (2 of 11 unused)

- `messagestest/messagestest.go`: Outbox.Deliver, Outbox.Fail

### `github.com/epistemer/messages/smtp` (9 of 10 unused)

- `smtp/smtp.go`: Config, New, Option, TLSImplicit, TLSNone, TLSStartTLS, Transport, WithTLSConfig, Transport.Deliver

### `github.com/epistemer/messages/webpush` (6 of 8 unused)

- `webpush.go`: Option, Subscription, SubscriptionKeys, Transport, WithHTTPClient, Transport.Deliver

### `github.com/epistemer/models/column` (4 of 15 unused)

- `column/column.go`: Infinite, Numeric, UUID, Kind.String

### `github.com/epistemer/models/listing` (7 of 15 unused)

- `listing/listing.go`: ErrQuery, Ge, Gt, Le, Lt, Op, Query.ListingQuery

### `github.com/epistemer/ui` (26 of 34 unused)

- `id.go`: ID, NewID, Scope, ID.Get, ID.Key, ID.Part
- `idsource.go`: IDSource
- `provider.go`: Provider, Provider.Provide
- `slot.go`: ErrFilledTwice, ErrInBlock, ErrNoComponent, ErrNotDeclared, ErrStrayContent, NewSlot, NewSlotOf, Slot, SlotOf, SlotRef, Slotted, Slot.Filled, Slot.Place, SlotOf.Filled, SlotOf.Place, SlotOf.Render, SlotOf.Value

### `github.com/epistemer/ui/actions` (9 of 22 unused)

- `actions/actions.go`: Action, Allowed, Bound, Kind, Navigate, Open, Request, Action.Attrs, Item.Is

### `github.com/epistemer/ui/catalog` (7 of 9 unused)

- `catalog/catalog.go`: Catalog, LocaleCode, New, Catalog.ServeHTTP, Catalog.Stories, Variant.Rendered, Variant.Shown

### `github.com/epistemer/ui/catalog/catalogtest` (2 of 5 unused)

- `catalog/catalogtest/catalogtest.go`: External, Option

### `github.com/epistemer/ui/components` (84 of 120 unused)

- `components/actions.go`: ActionButtons, ActionButtonsSpec, ActionMenu, ActionMenuSpec, ActionButtonsSpec.Attrs, ActionButtonsSpec.Render, ActionMenuSpec.Attrs, ActionMenuSpec.ID, ActionMenuSpec.LabelledBy, ActionMenuSpec.Render
- `components/confirm.go`: ConfirmDialog
- `components/detail.go`: DetailListSpec, DetailRowSpec, DetailListSpec.Attrs, DetailRowSpec.Attrs
- `components/dialog.go`: Dialog, DialogActions, DialogBody, DialogClose, DialogSpec, DialogTrigger, DialogSpec.Attrs, DialogSpec.Render
- `components/flash.go`: Flasher
- `components/menu.go`: Menu, MenuItem, MenuItemSpec, MenuItems, MenuSpec, MenuTrigger, MenuItemSpec.Attrs, MenuItemSpec.Danger, MenuItemSpec.Disabled, MenuItemSpec.Href, MenuItemSpec.Render, MenuItemSpec.Submit, MenuItemSpec.Unavailable, MenuSpec.Attrs, MenuSpec.ID, MenuSpec.Render
- `components/more.go`: EmptyState, EmptyStateSpec, Next, Page, RowForm, RowFormSpec, EmptyStateSpec.Action, EmptyStateSpec.Attrs, EmptyStateSpec.Hint, EmptyStateSpec.Icon, EmptyStateSpec.Render, RowFormSpec.Buttons, RowFormSpec.Render
- `components/pagination.go`: Pagination, PaginationSpec, PaginationSpec.Attrs, PaginationSpec.Form, PaginationSpec.Render
- `components/palette.go`: Palette, PaletteChip, PaletteItem, PaletteItems, PaletteLinks, PaletteSpec, PaletteSpec.Attrs
- `components/qr.go`: ErrQRTooLong, QRSpec, QRSpec.Attrs
- `components/reply.go`: ErrNotLocal, ReplySpec, ReplySpec.Error, ReplySpec.Warning
- `components/suggestions.go`: SuggestionLimit, SuggestionPage
- `components/table.go`: TableView.Attrs
- `components/tabs.go`: TabSpec, TabsSpec, TabSpec.Attrs, TabSpec.Disabled, TabsSpec.Attrs
- `components/toast.go`: ToastSpec, Toasts, ToastSpec.Attrs, ToastSpec.Render

### `github.com/epistemer/ui/elements` (52 of 87 unused)

- `elements/button.go`: ButtonSpec, ButtonSpec.Busy, ButtonSpec.Disabled, ButtonSpec.Label, ButtonSpec.Unavailable
- `elements/merge.go`: Merge
- `elements/message.go`: AlertSpec, BadgeSpec, CardFooter, CardSpec, AlertSpec.Attrs, AlertSpec.Title, BadgeSpec.Attrs, CardSpec.Attrs, CardSpec.Href
- `elements/small.go`: Avatar, AvatarSpec, HeadingSpec, Separator, Spinner, SpinnerSpec, Tooltip, TooltipSpec, TooltipTrigger, VerticalSeparator, AvatarSpec.Attrs, AvatarSpec.Decorative, AvatarSpec.Render, AvatarSpec.Size, AvatarSpec.Src, HeadingSpec.Attrs, HeadingSpec.Size, SpinnerSpec.Attrs, SpinnerSpec.Label, SpinnerSpec.Render, SpinnerSpec.Size, TooltipSpec.Attrs, TooltipSpec.Render
- `elements/types.go`: Large, Medium, Size, Solid, Variant
- `elements/values.go`: Bool, Empty, Enum, Image
- `elements/zoom.go`: ID, ImageOf, ImageSpec, ImageSpec.Render, ImageSpec.Zoom

### `github.com/epistemer/ui/forms` (68 of 132 unused)

- `forms/cond.go`: Cond, Cond.MarshalJSON
- `forms/constructors.go`: EnumValue
- `forms/control.go`: Choice, Control, Control.Active, Control.Attrs, Control.Bounds, Control.Children, Control.Help, Control.Kind, Control.Label, Control.Lost, Control.Options, Control.Path, Control.Placeholder, Control.Remote, Control.Required, Control.Stored, Control.Template, Control.Text, Control.TwoState, Control.When, Field.Control, List.Control
- `forms/errors.go`: ErrInvalid, ErrMaxItems, ErrMinItems, ErrNotAnOption, ErrRequired, ErrSame, ErrUnreadable, FieldError, FieldError.Error, FieldError.Unwrap
- `forms/field.go`: Field.Err, Field.Get, Field.SameAs
- `forms/form.go`: Form.Bind, Form.Errors, Form.Valid, Form.Validate
- `forms/generic.go`: Float, Integer
- `forms/kind.go`: Kind, KindCheckbox, KindDate, KindDateTime, KindFile, KindFiles, KindGroup, KindList, KindMultiSelect, KindNumber, KindRemote, KindSelect, KindText, KindToggle, KindUpload, KindUploads, Kind.String
- `forms/list.go`: DefaultMaxItems, IndexPlaceholder, List.Err, List.When
- `forms/source.go`: FromRequest, FromValues, Source

### `github.com/epistemer/ui/forms/rule` (27 of 54 unused)

- `forms/rule/errors.go`: ErrBetween, ErrContentType, ErrCountryCode, ErrCurrencyCode, ErrEmail, ErrMatches, ErrMax, ErrMaxFiles, ErrMaxItems, ErrMaxLen, ErrMaxSize, ErrMin, ErrMinFiles, ErrMinItems, ErrMinLen, ErrMinSize, ErrNotAfter, ErrNotBefore, ErrOneOf, ErrPhone, ErrPostCode, ErrURL
- `forms/rule/file.go`: MinFiles
- `forms/rule/rule.go`: New, Rule, Rule.Attrs
- `forms/rule/strings.go`: HasPostCode

### `github.com/epistemer/ui/inputs` (3 of 6 unused)

- `inputs/field.go`: FieldSpec, FieldSpec.Attrs, FieldSpec.Previews

### `github.com/epistemer/ui/layout` (23 of 50 unused)

- `layout/app.go`: AppLocale, AppSpec, NavItemSpec, NavSectionSpec, AppSpec.Attrs, NavItemSpec.Attrs, NavSectionSpec.Attrs, NavSectionSpec.Collapsible
- `layout/auth.go`: AuthFooter, AuthLocale, AuthSpec, AuthSpec.Attrs
- `layout/document.go`: ColorScheme, DarkScheme, DocumentSpec, LightScheme, SystemScheme, DocumentSpec.Attrs
- `layout/locale.go`: LocaleMenu, LocaleMenuSpec, LocaleMenuSpec.Render
- `layout/page.go`: PageHeaderSpec, PageHeaderSpec.Attrs

### `github.com/epistemer/ui/palette` (1 of 10 unused)

- `palette.go`: Option

### `github.com/epistemer/ui/remote` (4 of 9 unused)

- `remote/remote.go`: ErrScope, Source.LabelOf, Source.Scope, Source.Sort

### `github.com/epistemer/ui/tables` (25 of 54 unused)

- `tables/state.go`: State, State.Errors
- `tables/tables.go`: Column, Dir, ErrRange, Column.Image, Column.Zoom, Table.Prefixed, Table.SelectionName, Table.Unpaged
- `tables/view.go`: Cell, Chip, Empty, Head, NoMatch, NoRows, NotEmpty, PageLink, Pager, PastEnd, Row, Search, SizeLink, View, Table.Row

### `github.com/epistemer/ui/theme` (13 of 20 unused)

- `theme/checks.go`: ErrColor, ErrFont, ErrRadius
- `theme/handler.go`: Theme.ServeHTTP
- `theme/runtime.go`: Defaults, Defaults.ThemeBrandColor, Defaults.ThemeDangerColor, Defaults.ThemeFontMono, Defaults.ThemeFontSans, Defaults.ThemeInfoColor, Defaults.ThemeRadius, Defaults.ThemeSuccessColor, Defaults.ThemeWarningColor

## How to rerun

The checkout needs its modules downloaded (`go mod download`); the run takes about half a minute.

```bash
cd tools/surface && go run . -app <Confab checkout> -intro ../../docs/surface-coverage-intro.md -out ../../docs/surface-coverage-2026-12-01.md
```
