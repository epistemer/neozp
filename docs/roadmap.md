# Integration roadmap

The work that crosses packages. Each package's own work stays in its own
roadmap. Started 2026-11-24 from
[the review of 2026-11-23](https://github.com/epistemer/example/blob/main/docs/neozp-review-2026-11-23.md)
and [the decisions](decisions.md) that answered it.

## Rules

- **A finding is done when Confab deletes its workaround**, not when a
  package releases a fix.
- **Integration runs continuously.** Confab's CI builds against tagged
  releases and, nightly, against every package's `main`.
- **Amendments are batched**: one minor release per package for a round of
  findings, not a release per finding.

## I1: close Confab's first iteration

| ✓ | Item | Done when |
|---|---|---|
| ☑ | Fixes within each package's terms (review §4.5, and F4 as a doc fix plus a clearer `handlers gen` error) | released (2026-11-24) |
| ☑ | The amendments epistemer accepted on 2026-11-24 (the package Decision items on the neozp project) | released: handlers v0.4.0, ui v0.5.0, models v0.5.1, cfgx v0.3.1, i18n v0.4.0, errors v0.2.0 |
| ☑ | `handlers/middleware` (D4) | released in handlers v0.4.0 |
| ☑ | The v1 lines in errors', auth's and genx's roadmaps say D2 | merged in each repository (2026-11-24) |
| ☑ | Confab deletes its workarounds: `scripts/stub`, `internal/pg`, `flash.go`, `Recover`, the `postCode` recover, `dataLabel`, the double permission grants, `confab.css`'s F23 rule | [epistemer/example#2](https://github.com/epistemer/example/pull/2) (2026-11-25): 29 findings closed; F6, F13 and F18 deferred by epistemer; F33–F35 new |

## I2: Confab iteration 2, consolidation

| ✓ | Item | Done when |
|---|---|---|
| ☑ | Confab's CI: genx check, vet, handlers vet, tests against Postgres | [epistemer/example#8](https://github.com/epistemer/example/pull/8) (2026-11-29): green on tags (the versions in `go.mod`), on every push to `main` and every pull request, with tests against a PostgreSQL service; running its steps the first time found F44 (oapi-codegen's output went stale outside genx), closed in the same PR |
| ☑ | A nightly build of Confab against every package's `main` | [epistemer/example#8](https://github.com/epistemer/example/pull/8) (2026-11-29): green against every neozp module's default branch (`main`; `master` for htmz); a red night opens an issue labelled `nightly`, which triage records in Confab's `docs/findings.md` |
| ☑ | One end-to-end browser test: sign in, create and publish an event, review a talk | [epistemer/example#12](https://github.com/epistemer/example/pull/12) (2026-12-01): `e2e/` drives headless Chrome with chromedp against a throwaway database; `make e2e`, and a CI step (green on tags and on every main) |
| ☑ | A detail page with tabs and an embedded table (a speaker and their talks) | [example#12](https://github.com/epistemer/example/pull/12) (2026-12-01): findings recorded (F37 again; nothing new in ui's tabs or tables) |
| ☑ | ui catalogue stories for Confab's own components | [example#13](https://github.com/epistemer/example/pull/13) (2026-12-01): `catalogtest.Check` with `confab.css` in `make test`; F46 (a story renders in a bare context) |
| ☑ | The command palette with parameter forms ([ADR 0002](adr/0002-route-search-parameters.md)): handlers A9 and ui A10 locked and released (handlers v0.5.0, ui v0.6.0 and `palette/v0.6.0`, 2026-11-28), Confab's `/search` page deleted | [epistemer/example#3](https://github.com/epistemer/example/pull/3) (2026-11-28): F13 closed; F36 (`palette.Page` without the request, a Decision for epistemer) and F37 found |
| ☑ | Check that two commands of one app (`seed`, `serve`) can share the bbolt file | answered in [example#12](https://github.com/epistemer/example/pull/12) (2026-12-01): they can't (bbolt, cfgx §7.3); `seed` stops in a second with cfgx's "store is held by a running process"; F45 asks for wording that names the way out |
| ☑ | Confab deletes its vendored htmx and `htmx-config` meta once ui serves htmz (D8; ui v0.7.0) | [epistemer/example#4](https://github.com/epistemer/example/pull/4) (2026-11-29, on ui v0.8.0): F6 closed |

## I3: Confab iteration 3, people

A speaker portal where a second population of users signs in and edits only
its own talks (resource scope); staff invited into groups; recovery;
passkeys; OpenID Connect against a local provider; TOTP; step-up before a
dangerous action (`auth.Within`); auth's `Recorder` behind an activity page;
partner API keys.

Done when every auth flow runs in Confab, and resource scope and API keys
have a real app asking for them (auth's interface §9, handlers' backlog
item 3).

Progress (2026-12-01):

- **Part A done** ([example#14](https://github.com/epistemer/example/pull/14)):
  a second population (speakers) through one auth, a speaker portal
  (`/portal`, its own routes package) scoped to the speaker's own talks,
  staff and speaker invitations, and account recovery, each with a browser
  test; the mailed links' GETs write nothing and their POSTs do the work
  (D10). Findings F47–F51 in Confab's `docs/findings.md`: F47, auth has no
  permission on one resource, is a Decision on the board (the portal's scope
  is the app's check until then); F48 is a recipe in the handlers skill
  ([handlers#37](https://github.com/epistemer/handlers/pull/37)).
- **Part B done** ([example#15](https://github.com/epistemer/example/pull/15)):
  passkeys (Chrome's virtual authenticator), an authenticator app, a
  provider's identity (linked, signed in with, and refused for a stranger;
  against a local provider, `internal/devidp`), and a step-up before deleting
  an event, each with a browser test. Findings F52–F55 in Confab's
  `docs/findings.md`: F52 (a route can't ask for `auth.Within`) and F54 (the
  passkey browser glue and a QR code are the app's to write) are Decisions on
  the board; F53 (a boosted body submits a script-owned form twice) is a note
  in ui's skill; F50 is closed by design (`Send` only queues; a refused
  delivery shows in messages' state, which is part C's activity page).
- **Part C done** ([example#16](https://github.com/epistemer/example/pull/16)):
  an activity page fed by auth's `Recorder` and messages' `Recorder` (a ui
  table over a view; a delivery's state sits beside the sign-in that asked
  for it), partner API keys (created, shown once, listed, revoked; a key
  reaches only the permission routes it names and its owner still holds), and
  the remove-a-passkey and unlink-an-identity buttons in the browser. Findings
  F56–F58: F56 (auth has no API keys; Confab wrote 190 lines of its own) and
  F58 (messages' event doesn't say for whom) are Decisions on the board; F57
  is an observation; F53 was looked at again and isn't a ui bug.

**I3 is complete** (2026-12-01): every auth flow runs in Confab, each with a
browser test. What stays open is for epistemer, all Decisions on the board
with defaults: auth F47 (a permission on one resource) and F56 (API keys),
handlers F52 (a route that asks for a fresh proof), auth/passkey and ui F54
(the passkey glue, a QR code), messages F58, and F37 (`handlers gen` linking
a route in the edit that declares it), which recurred in every part.

## I4: Confab iteration 4, background work

A call for papers that closes at a date (a job), reminder emails from
templates (message delivery), and speaker photos on a second storage
backend (files).

Done when each runs on a neozp package, or that package's brief cites this
iteration's code as its need (D5).

**Progress (2026-12-01).** [example#17](https://github.com/epistemer/example/pull/17)
built all three by hand, as messages' outbox was, with findings F59–F65:

| ✓ | Item | Where |
|---|---|---|
| ☑ | A call for papers that closes at a date | a scheduler in Confab (`internal/confab/jobs.go`: `job` table, claim with a lease, backoff, sleeps until the next job) running `cfp.close` and a reminder three days before; unit tests, and a browser test. [jobs' brief](https://github.com/epistemer/jobs/blob/main/docs/brief.md) (M0.1, [jobs#1](https://github.com/epistemer/jobs/pull/1)) cites it as its need; its Q1–Q12 are a Decision on the board |
| ☑ | Reminder emails from templates | `messages.Declare` kinds with `NotBefore`/`NotAfter`/`Cancel`: a talk's reminder a week before its event, the closing notice by the job. Runs on messages, found F60 (`retry.max_age` counts before a first attempt) and F64 (`Send` has no "once"), both Decisions on the board |
| ☑ | Speaker photos on a second storage backend | a hand-written S3-compatible client behind `files.go` (photos in a bucket, slides on disk), tested against an independent fake server and in a browser. [files' brief](https://github.com/epistemer/files/blob/main/docs/brief.md) and its [note](https://github.com/epistemer/files/blob/main/docs/notes/0001-confab-s3-backend.md) cite it |
| ☐ | files and jobs exist as packages | not before epistemer answers the briefs' questions and the interfaces are locked (D5) |

I4 is done by its own rule (the briefs cite the code). Confab moves onto
jobs and files when they are released.

## D2's measure: how much of each package Confab uses

The progress report of 2026-11-29 (§5.2) found nothing measured how much of a
package's exported surface Confab uses, so D2's gate ("the whole surface")
couldn't be checked. [`tools/surface`](../tools/surface) now measures it:
every exported identifier of every neozp module in Confab's build list, and
whether Confab's code, only its tests, or nothing refers to it. The first
run (2026-12-01, Confab at its `go.mod` versions) found 41% of 1,400
identifiers used in code (44% with tests), `ui/icons` counted apart; the
latest (2026-12-05, after Confab adopted the releases of that week) is
[surface-coverage-2026-12-05.md](surface-coverage-2026-12-05.md): 43.4% of
1,478 in code, 45.9% with tests.
It measures and judges nothing; what "whole" means per package, and which
unused groups are in D2's scope, is epistemer's. Rerun it after each Confab
iteration.

## New packages (D5)

| Order | Package | Starts from | State |
|---|---|---|---|
| 1 | [messages](https://github.com/epistemer/messages) | Confab's outbox; auth's `Sender` | v0.1.0 released 2026-11-29 (root, webpush, messagesschema, authmessages): interface locked the same day, push in v0.1 (Q7); Confab delivers auth's messages through it ([example#5](https://github.com/epistemer/example/pull/5)); findings F38–F43; v0.2.0 the same day (amendment A4, [example#6](https://github.com/epistemer/example/pull/6)) closed F38–F41 and F43; v0.3.0 on 2026-11-30 (protobuf outbox records); F42 is a Decision on the board (how authmessages publishes its keys) |
| 2 | [files](https://github.com/epistemer/files) | Confab's `files.go`; ui's uploads, which store nothing | repository created (2026-11-24); M0.1, the brief (`docs/brief.md`, decisions D1–D17, open questions Q1–Q12 with defaults), merged 2026-12-01 ([files#1](https://github.com/epistemer/files/pull/1)); epistemer's answers are a Decision on the board |
| 3 | [jobs](https://github.com/epistemer/jobs) | I4's job; zp's scheduler as corroboration | repository created (2026-11-24) |
| 4 | [audit](https://github.com/epistemer/audit) | zaynpay's stand-in trail ([#25](https://github.com/epistemer/neozp/issues/25)); jobs' pattern of the app's `pgx.Tx` | repository created and interface locked as drafted on 2026-12-11 ([ADR 0003](adr/0003-audit-trail.md)); the package is [audit#1](https://github.com/epistemer/audit/pull/1); `v0.1.0` follows its merge |
| — | [htmz](https://github.com/epistemer/htmz) | htmx 2.0.11, forked (D8, 2026-11-28); ui's workarounds as its first additions | Z0–Z2 done: `embed/v0.1.0` released 2026-11-28; ui serves it from v0.7.0; next, upstream 2.x merges |

Each starts with a brief, then a locked interface, under the same terms as
the other packages.
