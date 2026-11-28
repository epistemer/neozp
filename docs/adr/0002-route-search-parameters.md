# 0002: Searching routes that have parameters

- **Status:** accepted in principle by epistemer on 2026-11-28 (answers 1–3).
  The names in "Questions for the lock" wait for the lock of handlers A9 and
  ui A10.
- **Binds:** handlers, ui.
- **Resolves:** decision H5 (deferred on 2026-11-24), Confab's finding F13.

## Context

zp's global search reached three kinds of routes:

- **Searchable** routes (`//h:search`), matched by label and opened on a
  click. Only routes without parameters worked, because a hit carried only a
  path.
- **Views** (`//h:view`, the `/` prefix). Picking one put it in a chip, and
  Enter opened it with the typed text as its search.
- **Entities** (`//h:entity <search route>`, the `@` prefix). Picking one put
  its search route in a chip. Typing searched that route, and its handler
  turned the chosen id into a URL. zp also had a per-parameter
  `p[id]:entity`.

neozp kept the three flags. It also has these pieces:

- `Table.Search` returns `Hit{Route, Text}`, filtered by the guard.
- `handlers.Param` is `{Name, Rest, Label}`. Parsing lives only in generated
  register code.
- ui has a remote select (`Field.Remote`, `<ui-combobox>`,
  `components.Suggestions`) and no palette.

ui and handlers don't import each other. ui takes handlers' `Link` through
`interface{ URL() string }`.

epistemer's idea is that every GET route can be found by search. A
parameterised route opens a form for its parameters, and each input suits
its parameter's type.

## Decision

### Answers (epistemer, 2026-11-28)

1. **`//h:search` stays opt-in.** Any GET page may be marked, with or without
   parameters. No opt-out directive is added.
2. **A parameter names its source:** `//h:param <name> from <key>`, where the
   key is a suggestions route. This is zp's `p[id]:entity`. The route-level
   `//h:entity` is retired.
3. **The glue is a nested ui module,** `github.com/epistemer/ui/palette`,
   which requires handlers. ui's root and handlers stay unaware of each other,
   and the dependency points from the UI to handlers (the rule of
   2026-11-16).

### The split

The input kinds do depend on parameter types, but the types are handlers'
facts: its type pass already resolves each one to `parse` in `routes/v1`. ui
chooses only the widget.

For the parameters that matter most, the type says little:

- `ids.EventID` is an `int64`, but nobody picks an event by typing its
  number.
- `ids.Locale` and enums are text types.

A good input comes from the parameter's source, which is also a handlers
fact.

| Concern | Owner |
|---|---|
| Which routes are searchable, views or entity routes; filtering by the guard | handlers (exists) |
| A parameter's kind (`KindString`, `KindBool`, `KindInt` and `KindUint` with bits, `KindText`; `Rest`) and its source | handlers: `Param.Kind`, `Param.Bits`, `Param.From`, and `Param.Canon` for text types (A9) |
| Filled string values to a `Link`, parsed as the binder parses them, or `ErrBadParam` | handlers: `Table.Link`, generic but for text types, which it reads through the generated `Param.Canon` (A9). Only generated code can call a text type's `UnmarshalText` |
| A hit's link for a route without parameters | handlers: `Hit.Link` (A9) |
| The palette element: modes, chip, keyboard, results, opening the form | ui root, `ui/components` (A10) |
| Kind to widget, the form dialog, and the search, form and go steps | `ui/palette` (A10), as methods that the app's own routes call, so that auth, recovery and labels stay in handlers' table |

### Flows

- **A route without parameters** navigates to `Hit.Link`.
- **An entity route** is derived, not declared: a searchable route that
  isn't a view and whose single parameter has a `from`. The palette runs it inline, as zp did: a
  chip, then the source's suggestions, then go.
  - The URL is built from the chosen route and the chosen value, so two
    routes that share a source each reach their own page.
  - In `@` mode only entity routes are listed. In the default mode they are
    listed with the rest.
- **Any other route with parameters** opens a dialog with the form:
  - String and Text kinds get a text input (Text checked by its `Canon`).
  - Bool gets a checkbox, which isn't required.
  - Int up to 32 bits and Uint under 32 bits get a number input, limited
    by bits.
  - Larger integers get a numeric text input with a parse rule at their
    bits.
  - A parameter with a source gets a remote select instead (a text input
    for a record's name), and keeps its kind's check on the chosen value.
  - Submitting it goes through `Table.Link`. A bad value gets 422 and the
    form again. A good one redirects with handlers/middleware's `Redirect`.
- **A view** keeps zp's chip: Enter opens it with ui tables' `q`. **A view
  with parameters** (Confab's `translations/{locale}`) opens the form, with
  an optional, empty `q` field.
- Before a form is shown and before any redirect, the target must be a
  searchable GET page that the guard admits; otherwise it is not found.

## Questions for the lock (defaults in bold)

| # | Question | Default | Where |
|---|---|---|---|
| P1 | Kind names | **`handlers.ParamKind`: `KindString, KindBool, KindInt, KindUint, KindText`; `Rest` stays a bool** | handlers A9 |
| P2 | A link from values | **`(*Table).Link(key string, v url.Values) (Link, error)`; `ErrNotFound` for an unknown key, `ErrBadParam` with the parameter's label** | handlers A9 |
| P3 | Dependent sources (a talk filtered by its event), and sources in another package | **Not this round: a source has no parameters and is in the same package, and `gen` says so** | handlers A9 |
| P4 | Integers beyond a 32-bit `int` | **A numeric text field with a parse rule at their bits; `Table.Link` stays the check** | ui A10 |
| P5 | The labeler a remote select needs (`listing.Labeler`) | **One per source key, given to `palette.New` (`palette.Labels(key, l)`); without one, the raw value shows** | ui A10 |
| P6 | Prefixes and shortcut | **`/` views, `@` entities, `/` to focus** | ui A10 |
| P7 | A view with parameters | **Its form gets an optional, empty `q` field** | ui A10 |
| P8 | The palette's endpoints | **Three app routes calling `palette.Search`, `Form` and `Go`, not a mounted mux** | ui A10 |
| P9 | Query parameters | **Out of scope: handlers declares only path parameters (its §16)** | handlers A9 |
| P10 | Module name | **`github.com/epistemer/ui/palette`, tagged `palette/vX.Y.Z` with ui's versions** | ui A10 |
| P11 | Entity routes and `//h:search` | **An entity route must be marked like any other** | handlers A9 |

## Consequences

- handlers A9 is a breaking change in v0.x:
  - `//h:entity` becomes a diagnostic that names the replacement;
  - `Route.Entity` goes;
  - `routes/v1` stays v1, because a parameter's `from` is additive and the
    schema doesn't close `additionalProperties`.
- ui gains a nested module, the first ui module that requires handlers.
  ui's root keeps not importing handlers.
- In Confab:
  - the hand-written `/search` page goes;
  - `translations/{locale}` gains a locales source and events gain an events
    source;
  - `speakers.search` gets a user;
  - its three `//h:entity` lines go;
  - F13 closes when the workaround is gone.
- The order of work: the drafts (handlers A9, ui A10), a pre-lock review, the
  lock, handlers v0.5.0, then ui v0.6.0 with `palette/v0.6.0`, then Confab.
- The drafts are [epistemer/handlers#29](https://github.com/epistemer/handlers/pull/29)
  and [epistemer/ui#56](https://github.com/epistemer/ui/pull/56), reviewed
  together by Gemini 4 Hydrogen (High), and their fixes by Gemini 4 Argon
  (Medium), on 2026-11-28 (handlers review 0009, ui review 0027).
