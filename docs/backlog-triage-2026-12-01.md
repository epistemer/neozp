# Per-package backlogs, triaged (2026-12-01)

Every entry of each package's backlog, read from its roadmap and interface on
`origin/main` on 2026-12-01, and sorted by what it takes to do it:

- **A** needs an API, interface or amendment: epistemer's call (ownership.md,
  "API design stays mine"; most roadmaps say "each needs an amendment first").
- **B** is gated on something that hasn't happened: an app asking, a second
  user, a measurement, or another package.
- **C** is internal and ungated: no exported name, locked contract text or
  documented output changes (wording, tests, docs, an internal refactor).
- **Done** is already delivered; the roadmap line is stale.

**Result: 0 entries are C.** Every item that isn't done either changes
something an interface document locks, or waits for a reason the roadmap
names. The only ungated work is bookkeeping: roadmap lines that still list
something as open, fixed in the PRs named under "What changed".

| Class | Count |
|---|---:|
| A | 40 |
| B | 25 |
| C | 0 |
| Done (stale line) | 5 |

## cfgx (docs/roadmap.md "After v0.1.0")

| # | Entry | Class | Evidence |
|---|---|---|---|
| 1 | Reloadable keys | A | "The DSL won't offer `.Reloadable()` until this ships": a new DSL method and generated API |
| 2 | A shared store for replicas | A | "behind `internal/storage`", but interface §7.3 documents per-instance settings, and the schema would name the backend |
| 3 | Lists of objects | A | "generated read-only item types": new generated API |
| 4 | Config overlays (repeated `--config`) | A | a flag's meaning and the layering order (interface §4) change |
| 5 | TOML | A | a file format in the documented list |
| 6 | Grouped `--help` | A | the help layout is quoted in interface (defaults, hidden keys, `--help[=true]`); regrouping changes documented output across the three OS goldens |
| 7 | Vet analyzer for `Secret.Reveal()` into logging | A | a new tool or exported analyzer package; reports only, but nothing documents it yet |
| 8 | YAML anchors, aliases, merge keys | A | "v0.1.0 rejects them with a clear error (ADR 0005)": the refusal is documented |
| 9 | `cfgx init` with genx | B | "waits for neozp to settle what a new app needs; genx's own `genx init` may cover it instead" |
| P1 | Offline `config history \| set \| reset` | A | parking lot: "each needs an amendment" |
| P2 | Remote sources (Vault, etcd) | A | parking lot |
| P3 | An admin UI from `cfgx.lock.json` | A | parking lot |

## i18n (docs/roadmap.md "Later")

| Entry | Class | Evidence |
|---|---|---|
| "Needs review" for stale translations | A | "Open: whether every source change should trigger a review": a design question, and a new state in the record |
| Plural forms | A | a plural key kind; "zp has no counted text yet" |
| Locale-aware numbers and dates | A | "the locale record would also hold its numbering system and date patterns" |
| Translation files in the repository | A | committed files applied at startup: new inputs and a rule for which value wins |
| Import and export | A | formats and an import rule |
| Errors | Done | "Done in v0.4.0 (interface §8.5, amendment I1)" |
| Language matching | A | v1 matching is documented ("exactly, then base language"); a matcher changes it |
| Named placeholders | A | `{amount}` syntax and a save check |
| Fewer read transactions | B | "Worth it only if lookups ever show up in a profile" (1.3 µs measured); and ADR 0001's rule is a direct read per lookup |
| More than one app instance | B | "if the framework ever runs replicas"; D2 says an app is one process until v1 |

## genx (docs/roadmap.md "After v0.1.0")

| # | Entry | Class | Evidence |
|---|---|---|---|
| 1 | models on sqlc | Done | "done. models v0.1.0 (2026-11-14)" |
| 2 | Producer descriptions shipped by modules | A | the manifest format is frozen (interface §3) |
| 3 | A kit for writing producers in Go | B | "extracted when the second Go producer needs them" |
| 4 | `meta` for labels | B | "with the routes generator"; no second user yet |
| 5 | `genx init` | A | a new command |
| 6 | `genx explain <file>` | A | a new command |
| 7 | More shared domains | B | "each when it has two producers or two consumers" |
| 8 | Parallel steps, skipping unchanged steps | B | "only if M9.2's timings ask for it" |
| 9 | `genx run <producer>` and a producer whose input may not type-check yet | A | a command and a manifest key; F33 half 1 is a Ready Decision on the board |
| P1 | Watch mode | A | parking lot |
| P2 | Formatting for output that isn't Go | A | parking lot |
| P3 | Editor schemas for the manifest | B | parking lot; needs the format to settle |

## models (docs/roadmap.md "After v0.3.0")

| Entry | Class | Evidence |
|---|---|---|
| Parameters mirroring sqlc's `rename` and `initialisms` | A | new genx parameters (interface §9, amendment A4's mechanism) |
| More than one request (several databases) | B | D8: no app has two databases |
| Schemas other than the default one | B | D8: no app asks |

## errors (docs/interface.md §8 "Out of v1")

| Entry | Class | Evidence |
|---|---|---|
| Field paths on errors | A | the interface keeps "one error per field" |
| Stack traces | A | new data on the error type |
| An HTTP writer in the package | A | "Apps own their response bodies; §6.3 shows one" |
| Codes of composed inner errors in an API body | A | the body "carries the outer code only" |
| A different text for `Unknown` inside a slot | A | slot rendering is documented |
| More than one message in a slot | A | "an error argument shows `Public`'s" |
| Plural forms and locale-aware numbers in arguments | B | "on i18n's roadmap"; waits for i18n |
| A vet check for `Def1`–`Def3` returned without arguments | A | new tool surface; §8 lists it as out of v1 |

## auth (docs/roadmap.md "After v0.3.0": "as apps ask for it"; interface §9 "Out of v0.1")

| Entry | Class | Evidence |
|---|---|---|
| SAML | B | "not planned" |
| OIDC: logout channels, refresh tokens, provider APIs, `amr`, dynamic registration, linking by email | B | out of A25; no app asks (Confab's provider test didn't) |
| Passkeys: attestation, AAGUID names, signal API, related origins, conditional creation, extensions, passkey-only accounts, no-UV keys | B | out of A21; Confab's browser test needed none |
| Resource-scoped permissions | A | Confab's speaker portal now asks: Decision F47 (Ready) |
| API keys for machine clients | A | Confab wrote its own: Decision F56 (Ready) |
| A breach-corpus lookup | B | no app asks |
| Drawing QR codes | A | Confab's TOTP enrolment hit it: Decision F54 (Ready) |
| Delivering messages | Done | messages v0.1.0 and `authmessages` |
| Handlers, pages and a router integration | Done | handlers' `authguard`; ui's pages |
| Signing in by emailed link alone | B | no app asks; D10 sets how links must behave |
| Moving another system's users over | B | no app asks |

## handlers (docs/roadmap.md "After v0.1.0")

| # | Entry | Class | Evidence |
|---|---|---|---|
| 1 | Breadcrumbs from a `parent` directive | A | a new `//h:` directive |
| 2 | Nav and menu metadata | A | new directives |
| 3 | API keys, once auth covers them | B | waits for auth F56 |
| 4 | A client SDK pipeline from the one spec | B | no app has asked; a generator surface |
| 5 | A gopls proxy as the plugin's language server | B | "if Claude Code keeps giving an extension to one server (ADR 0004)" |
| 6 | `routes/v1` and `permissions/v1` genx domains | B | "when a second package uses them" |
| 7 | A golangci-lint plugin over the rule engine | A | a new exported surface; the rules are locked in the interface |
| 8 | middleware: request ids, access logs, security headers, compression, health checks, rate limiting | A | exported `middleware` API (D4); D12 R3 put them in the backlog and "Confab hasn't asked" |

## ui (docs/roadmap.md "Backlog")

| Entry | Class | Evidence |
|---|---|---|
| A default slot for loose content | A | "Gate: epistemer decides it is wanted"; "an exception to K5" |
| Attribute merging, `Merge(attrs...)` | B | "Gate: two ui packages need it" (`elements.Merge` exists meanwhile) |
| Condition operators gt, lt, gte, lte | B | "when a real form needs one" |
| A time zone for Date and Time | B | "when neozp carries one per request" |
| Per-user table state | B | "Gate: an app asks (neozp D12, R3)" |
| A recovering wrapper in handlers | Done | handlers v0.4.0 (`middleware.Recover`, on by default in `Register` and `Mount`) |

## What changed

- ui's roadmap still listed the recovering wrapper as open: marked done in ui (PR "roadmap: the recovering wrapper is done").
- The board's per-package backlog items carry this classification.
- Everything A is on the board as the package's backlog Decision or waits for
  a finding to ask for it; nothing here was decided on epistemer's behalf.
