# neozp-wide decisions

Decisions that bind more than one package, newest first. Each says who
decided, when, and what it rests on. A package's own decisions stay in its
repository.

## 2026-12-20: one guard per kind of caller

### D20. People and programs come in through different guards

Decided by epistemer on 2026-12-20, asked by the first real app, zaynpay.
Of the three options put to him (one guard per kind of caller; one guard
that admits both and keeps them apart inside; keep the shared guard as it
was), he picked the first: "I agree with option 1". zaynpay's rewrite had
put device agents' and partners' API keys through the dashboard's guard and
its staff groups, which epistemer never chose. zp, the payments app it
rewrites, never did either: it keeps its API and its admin in separate
packages with separate sign-ins.

- **One guard admits one kind of caller.** People who sign in come in
  through `handlers/authguard`, which admits sessions only. Programs that
  call with an API key come in through `handlers/keyguard`, which admits
  keys only: it checks the key's scopes, then asks the app's own
  `keyguard.Permissions` store whether the key's owner may use the route's
  permission. What that store reads is the app's choice. zaynpay's reads a
  device's or a partner's own record and never staff groups; that is
  zaynpay's rule, not keyguard's.
- **The spec decides, at build time.** In an OpenAPI document, an HTTP
  `bearer` scheme means people (sessions), and an `apiKey` scheme in a
  header means programs (keys). `handlers openapi` refuses any other
  scheme, including an API key in a cookie, and refuses a document that
  lists both kinds, in one operation or across operations. The `Mount` it
  generates takes only the matching kind of guard (`handlers.SessionGuard`
  or `handlers.KeyGuard`), so mounting such a document behind the wrong
  guard doesn't compile.
- **What the build doesn't check.** HTML route packages, which are only
  ever people's, take the plain `handlers.Guard`; routes wired by hand
  rather than generated get no such check either. There, each guard's
  `Prepare` refuses at start-up what it can't admit (`keyguard` refuses
  session routes, pages and fresh-proof windows).
- Built as handlers A18 (epistemer/handlers#50), released with v0.9.0 and
  `keyguard/v0.1.0`. Breaking: `authguard` loses A13's key half to
  `keyguard`, `handlers openapi` refuses mixed documents and writes a
  `callers` field into the routes file, and the generated `Mount` takes a
  `SessionGuard` or `KeyGuard` in place of `handlers.Guard`.

## 2026-12-11: the first real app's picks

Decided by epistemer on 2026-12-11, taking Claude's pick on each of eight
questions that a payments app built on neozp raised. Each package's
maintainer builds its part; none of these is built yet.

### D18. Locks and additions the first real app needs

- **jobs.** `interface.md` is locked as drafted, with §11's eight points as
  Claude decided them. Work that runs in the app's Postgres transaction is
  what the app needs, so D15's pgx-first engine stands.
- **files.** `interface.md` is locked once it covers private files: an
  address that is unguessable and expires, access decided per role by the
  app, and a record of each staff opening. Today `Serve` checks no one and
  signed downloads are only reserved. The amendment comes first, then the
  lock.
- **models A7 (D17).** Locked, with one change: a seed may be a Go step
  that calls the app's own functions, not only SQL, so seed data passes
  the app's rules. models still imports none of auth, access or messages.
- **auth.** Five additive amendments, each taking its default:
  a one-time confirmation bound to a purpose (a StepUp with a purpose
  string, spent once); a PIN, with passkeys for biometrics; a cap on a
  user's devices, with `Flow` saying whether the device is new;
  `SignOutRefresh`; and proving an address that has no user behind it.
- **ui A15.** `forms.TimeIn` is locked as drafted
  ([ui#73](https://github.com/epistemer/ui/pull/73)).

### D19. Who decides API, and what D2 keeps

- **Additive API is the package's call.** A package's maintainer may
  decide an additive change (a new function, option or field; nothing
  existing changes meaning) and record it as an amendment that epistemer
  can overturn. Breaking changes and interface locks stay epistemer's.
  Each package's CLAUDE.md changes to say so.
- **D2 becomes "used or cut".** Before `v1.0.0`, surface that no app uses
  is cut, rather than an app growing to use it. The rest of D2 stands.

## 2026-12-11: migrations and seeds belong to models

### D17. models runs migrations and seeds (supersedes D12 R3's migrations)

Decided by epistemer on 2026-12-11, when asked whether migrations and seeds
belong to models:

- models owns the migration runner and a test kit, in a nested module,
  `github.com/epistemer/models/migrate`. golang-migrate stays the engine,
  and the files stay the app's, in golang-migrate's format. The same
  directory is sqlc's schema.
- models also runs seeds: SQL data an environment adds once, each recorded
  by name. Seeding auth, access or messages stays the app's, since models
  imports none of them.

The design is models' [ADR 0009](https://github.com/epistemer/models/blob/main/docs/adr/0009-migrations-and-seeds.md).
Its API is models' amendment A7, locked by epistemer the same day with the
defaults of M1–M8 and released as models v0.7.0 and `migrate/v0.7.0`. What
this changes for other packages: Confab's `db/schema.sql` becomes a
migrations directory, and its `migrate` and the SQL part of its `seed` use
the runner. handlers' backlog no longer carries migrations.

## 2026-12-02: answers to the 19 Ready Decisions

Decided by epistemer, going through the board's Ready Decisions one by one
(defaults first). Each is an API design decision; each package's owner builds
it as an amendment in that package's next minor release, batched per package.

### D13. Taken as the default

- **ui F34.** `Reply` keeps `Toast` (info) and gains `Success`, `Warning` and
  `Error`, each passing its level to the flash across a redirect and its tone
  to the in-place toast. Additive.
- **i18n F35.** `ErrUnknownLocale` becomes a public error (the v0.4.0
  interface, its own key, mapped to 404). `Locale` keeps `(Locale, bool)`.
- **models, skip the total.** `listing.Query.NoTotal` (zero value keeps
  today's behaviour); `List<Type>` then returns total -1; `ui/remote` sets it.
- **ui F46.** `catalog.Variant` gets an optional `Context` func, so an app
  provides its translator, locale and gate; the catalogue shows a variant in
  each locale.
- **messages F58.** A send option `WithSubject(id)`, an opaque tag stored in
  the record and copied to the `Event`; authmessages sets it to the user id.
- **auth F47.** Permissions may be scoped per resource: `ac.CanOn(p,
  Resource{Kind, ID})`, with an app-supplied `Owner` func given to
  `access.New`. auth stores no ownership. Additive.
- **auth F54.** `auth/passkey` embeds the browser script with a documented
  data-attribute contract; ui ships `components.QR` for an otpauth URI.
- **auth F56.** A nested module `auth/apikey` (bbolt, protobuf records:
  Create, Verify, Revoke, List); authguard admits a key by an option;
  authtest fakes it.
- **auth, StepUp with no session.** Kept as is: a `StepUp` flow's `Prove` and
  `Challenge` still take no session (`Enroll` flows require it, A30).
- **handlers F52.** A directive `//h:within <duration>`: the route table
  carries it, vet checks it, authguard turns it into `auth.Within` and
  reports a stale proof; the error page redirects `ErrStale` to the step-up.
- **handlers F37.** `gen` treats an undefined name in the package it is about
  to write as "not yet", generates, then fails if the package still doesn't
  type-check. This changes A6's documented refusal.
- **genx F33.** A manifest key on a producer, `after: [<package>:<generator>]`;
  `genx check` runs it the same way. An amendment.
- **messages F77.** The Web Push subgroup doesn't mark its keys required;
  `webpush.New` refuses a missing key, so a deployment that sends push fails
  when it starts.
- **ui F78.** `remote.Label(func(R) string)` so an app can show "Name <email>".
- **files, Q1-Q13.** Every default of the brief (revised 2026-12-01) is
  taken. files drafts `docs/interface.md` for epistemer's lock.

### D14. Taken with a change

- **messages F42.** Wait for genx to support module-shipped producers; no
  authmessages labels command or `Keys()` for now.
- **messages F64.** Leave to jobs: no `messages.Once` option. jobs' idempotency
  key and the app's own dedupe cover it.
- **messages F60.** The age limit applies only once `Attempts > 0`, counted
  from the first attempt; `NotAfter` stays the deadline for a message useless
  late. epistemer wants the message loop and jobs designed together: see D15.

### D15. jobs is the engine, and its Q1-Q14 answered

epistemer wanted jobs designed as soon as possible and discussed what async
behaviour jobs owns against each package's own loop, because other packages
must not become descendants of jobs. Decided on 2026-12-02:

- **jobs is the engine.** messages' ordinary mail runs as jobs
  (`messages.deliver`, payload the message id; the content stays in messages'
  own bbolt; a reconcile job heals a crash between the two stores). messages
  depends on jobs (its own amendment, v0.5, after jobs v0.1.0). Secret kinds
  never touch disk, so they stay in messages' memory loop and are not jobs.
  jobs imports no neozp package, and no other package imports it; auth, cfgx
  and i18n expose plain methods the app registers as tasks.
- **`pgx` first** (Q1), because the tasks of one run share one Postgres
  transaction that also carries the run's outcome: the run's database effects
  and its outcome commit or roll back together, and a run that lost its lease
  commits nothing. Q6's "no transaction" is reversed. bbolt follows in v0.2.
  The core `Store` stays database-agnostic; the transaction reaches a task
  through its context, by an accessor the store's package provides.
- **A job's run is made of tasks**, plain Go funcs registered by name, run in
  order; the first error fails the run.
- **`Every`'s timing is a per-schedule option** (`Anchored`, `AfterStart`,
  `AfterFinish`) with an app-level default `jobs.schedule.every`, whose own
  default is `Anchored` (first + k·d) (Q3).
- **The other answers:** at-least-once with an idempotency key (Q2); no cron in
  v0.1 (Q4); payload 4 KiB (Q5); an own optional Timeout with a runner-renewed
  lease (Q7); the app owns "the call for papers is closed" in Postgres (Q8);
  labels as data (Q9); reconcile by `Every` plus a documented pattern (Q10);
  the key `<name>/<key>/<run id>` (Q11); an explicit `Run(ctx)` (Q12); refuse a
  `Schedule` of a running job (Q13); finished jobs (done, failed, cancelled,
  expired) kept 30 days, `List` pages (Q14).
- **Next:** the interface is [drafted](https://github.com/epistemer/jobs/blob/main/docs/interface.md)
  for epistemer's lock (board: "jobs: lock interface.md").

### D16. From epistemer's hand test of Confab (2026-12-05)

epistemer tried Confab and reported a staff invitation whose token was always
invalid, every non-root group called "Reviewers", and a wish for settings on one
page per config group. The Confab fork found that the invitation flow works and
the token came from the raw dev mail file. Three decisions followed:

- **F81, messages' `dir` transport** also writes a decoded `<id>.txt` beside
  each Email's `<id>.eml` (a short header, then the text exactly as sent), so a
  person can copy a mailed link: in the `.eml` a link is quoted-printable
  (`?token=3D...`, soft line breaks). Additive, dev transport only; messages
  amendment A7, v0.5.0.
- **F82, Confab gets a groups page** (list, create, rename, grant permissions,
  each behind step-up). App code only.
- **F83, cfgx gets a key format hint** in the DSL (for example `datetime`, `url`,
  `secret`) that generated settings and the settings page can read, so apps stop
  naming keys in code. Additive; the settings pages (one per top-level group
  with a mutable key, built 2026-12-05) are the first reader.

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
  (D4). ~~Migrations stay with the app, with golang-migrate as zp does.~~
  Superseded on 2026-12-11 by D17: models runs them.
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
