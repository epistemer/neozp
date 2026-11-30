# neozp-wide decisions

Decisions that bind more than one package, newest first. Each says who
decided, when, and what it rests on. A package's own decisions stay in its
repository.

## 2026-11-30: answers to the progress report of 2026-11-29

Decided by epistemer, who took the recommendations given after the
[progress report](reports/2026-11-29-progress.md) (its §6) on every
item. The evidence was RFC 9110's definition of a safe method, RFC 8058,
magic-link vendors' reports of mail scanners, and RFC 9700.

### D10. What D9 forbids, and its one exception

D9 stands, read as HTTP defines a safe method (RFC 9110 §9.2.1): a GET
does nothing the visitor would be accountable for, so a robot fetching it
(a mail scanner, an unfurler, a prefetch) changes nothing anyone would
object to. Two consequences:

- **Not a change of state:** removing a one-shot cookie the server set for
  this very navigation, such as a flash (D9 H1). handlers' `Flash` stays as
  it is.
- **The one exception:** the callback of a redirect-based protocol, such
  as OpenID Connect, may finish on the GET what the protocol finishes there
  (proving the code, linking or creating the user, a second factor, the
  session). Every mainstream library does this, RFC 9700 asks only for
  PKCE, state or nonce and exact redirect matching, and the URL comes from
  the provider's redirect, never from a mail. The handler sets
  `Cache-Control: no-store` and `Referrer-Policy: no-referrer` first (D9
  A2, option b).

Everything else follows D9 strictly:

- **Links in mail (D9 A1).** A recovery or invitation link's GET renders a
  page with a POST form and writes nothing. `Follow` and `Accept` run only
  in the POST. Severity low: no account can be taken, but robots calling
  `Follow` already cost auth two review findings, and the audit trail
  recorded acceptances no person made. auth adds no read-only `Peek`.
- **Destructive actions on a link (D9 U1).** ui's `Resolve` panics when a
  `Danger` action, or a `Confirm` action that isn't a `Dialog`, is bound to
  a GET link.

### D11. No method override; non-POST actions need script (H6, F18)

handlers honours no `_method` (H6 dropped). ui's contract says a DELETE,
PATCH or PUT action needs script; tables still list, filter and page
without it. An app that wants an action to work without script declares
its route POST. This closes Confab's F18.

### D12. Smaller answers

- **R1.** D2's findings include the audits' findings, not only Confab's.
  D9 A1 counts against auth until it is fixed.
- **R2.** ui's script budget is 36 KiB gzipped (36,864 bytes), up from
  32 KiB. ui serves its assets gzipped, so the budget is what a client
  receives.
- **R3.** `handlers/middleware` takes request ids, access logs, security
  headers, compression, health checks and rate limiting into its backlog
  (D4). Migrations stay with the app, with golang-migrate as zp does.
  Per-user table state goes to ui's backlog until an app asks.
- **ui W19.** No chips with errors: a rejected table state's errors stay
  in the reopened filter dialog.
- **auth's `Message` gains `Label` and `Client`** (messages S3, F3),
  additive, in auth's next minor release.

## 2026-11-28: searching routes that have parameters (H5)

Decided by epistemer, after a review of zp's global search. The design is
[ADR 0002](adr/0002-route-search-parameters.md). epistemer locked handlers
A9 and ui A10 the same day with the defaults of P1–P11.

1. **`//h:search` stays opt-in.** Any GET page may be marked, with or
   without parameters. A route with parameters opens a form for them.
2. **A parameter names its source**, a suggestions route:
   `//h:param <name> from <key>`, which is zp's `p[id]:entity`. The
   route-level `//h:entity` is retired. An entity route is a searchable
   route whose single parameter has a source.
3. **The glue is a nested ui module,** `ui/palette`, which requires
   handlers. handlers owns a parameter's kind and source and builds a link
   from filled values. ui owns the palette and chooses each input's widget.

## 2026-11-28: htmx v2 forked as htmz

Decided by epistemer, answering the Decision item "fork htmx v2? (H6, U2)"
of 2026-11-24.

### D8. htmz, neozp's twelfth package

- **The fork.** htmx 2.0.11 is forked as
  [epistemer/htmz](https://github.com/epistemer/htmz). Claude owns it
  until `v1.0.0`, on the terms of the other packages (its
  docs/ownership.md).
- **Additive.** htmx 2's attributes, events and defaults keep their
  meaning. htmz adds config keys, attributes and events, and fixes bugs,
  so upstream 2.x releases still merge.
- **ui serves it.** ui's `theme` embeds a pinned htmz build and loads it
  before ui's script, with ui's htmx config. This closes Confab's F6
  (ui's U2).
- **ui assumes it.** With script on, ui's script may assume htmz is
  there. Pages without script work as before.
- **Not answered by the fork: H6 / F18.** A non-POST action with script
  off runs no htmz at all, so whether handlers honours `_method` stays
  handlers' own Decision item.

The first additions, and why ui needs each, are in htmz's
docs/interface.md (Z1) and ui's amendment A11.

### D9. A GET never changes state

Decided by epistemer on 2026-11-28, answering ui's A11 question W13:
"security first. GET must never alter any state, even if it's the user
locale". It binds every package. A route that sets a cookie, writes a
store, or signs someone in or out takes POST or another unsafe method,
however small the change. ui's locale menu is a POST form for this
reason.

## 2026-11-24: answers to the review of 2026-11-23

Decided by epistemer. The questions and their evidence are in
[the review](https://github.com/epistemer/example/blob/main/docs/neozp-review-2026-11-23.md)
(section 6.4). The answers that bind a single package are recorded on that
package's Decision item on the neozp project. The ones below bind several.

### D1. A home for seams (Q1)

This repository holds neozp-wide ADRs, decisions and the integration
roadmap. Confab ([epistemer/example](https://github.com/epistemer/example))
stays the example app and the cross-package check.

### D2. The v1 gate (Q2)

A package's `v1.0.0` waits until Confab uses its whole surface with no
open bug or contradiction finding against it. This is one rule for all eight
packages. It replaces the lines in errors', auth's and genx's roadmaps that
waited for zp to move, which the rule of 2026-11-16 had already overturned.
It also makes cfgx's and genx's "a real app" concrete. Tagging `v1.0.0`
stays epistemer's call.

### D3. Single process until v1 (Q3)

auth, i18n and cfgx's store keep their state in bbolt, so a neozp app is one
process until `v1.0.0`. The shared-store items in cfgx's and i18n's backlogs
stay parked.

### D4. handlers owns the request's lifecycle (Q4, Q6, H2)

A handlers subpackage, `handlers/middleware`, owns:

- panic recovery, used by default by generated `Register` and `Mount`;
- a flash: a level and an i18n key carried across a redirect, rendered in
  the reader's language;
- the redirect, htmx-aware redirect and error-page helpers;
- later, request ids and access logs.

ui only shows flashes as toasts, through an interface ui declares, so ui
keeps not depending on handlers. ui's `Reply` keeps its in-place updates
and hands its toast to the flash whenever it redirects.

This follows zp, whose admin handler and flash helpers are transport, not
presentation.

### D5. New packages: messages, then files, then jobs (Q5)

1. Message delivery comes first, because an app can't sign anyone in for
   real without it.
2. File storage comes second.
3. Jobs come third. Their brief waits until Confab has a real job.

Each brief starts from what Confab hand-wrote, with zp's code as
corroboration.

### D6. Permissions may be shared across routes packages (H3)

A route may name a permission that another routes package of the same app
declares. Declaring it twice stays an error. The admin and the API then
share one grant.

### D7. Enum values' English text is the value made readable (M5)

`in_review` becomes "In Review", as route keys are made readable. This
changes neozp's labels convention, under which an enum value's English
text was the value itself.

### Deferred

- ~~**Searching routes that have parameters** (H5).~~ Decided on
  2026-11-28, above.
- ~~Forking htmx v2~~ (H6, U2): decided on 2026-11-28, D8. H6 was
  dropped on 2026-11-30, D11.

## 2026-11-16: moving zp is out of scope

Decided by epistemer. Moving zp onto neozp is out of neozp's scope. No
package's roadmap plans, measures or waits for it, and no release
(`v1.0.0` included) is gated on it. zp's code is read only as a record of
what the framework must do.

## 2026-11-13: one generation pipeline

[neozp ADR 0001](https://github.com/epistemer/genx/blob/main/docs/adr/0001-generation-pipeline.md),
in genx: generators share metadata through domain files, which genx
orders. Code generators publish their labels as `labels/v1` data.
