# Audit of the open neozp board items, 2026-12-01

Why: the goal for the session of 2026-12-01 was to do everything that needs
no API decision. This is the last pass over every open board item (26 of
them), read against the owning package's `ownership.md` ("What comes back to
you") and its locked interface, and against [decisions](decisions.md) D1–D12.

Classes:

- **L**: the default changes a locked contract, an exported name or
  signature, a documented behaviour, a configuration key or a shipped i18n
  key. Epistemer's call; the item stays a Decision with its default.
- **1**: a bug (code deviates from documented behaviour).
- **2**: a doc, wording or bookkeeping fix.
- **3**: an additive internal change under the owner's terms.
- **4**: already decided by D1–D12 or an earlier answer.

Result: 16 L and 1 L with a no-op default (the 17 Ready Decisions), 1 class 2 (bookkeeping, done), 8
backlog items already triaged (A 40, B 25, C 0 in
[backlog-triage-2026-12-01.md](backlog-triage-2026-12-01.md)); no class 1, 3
or 4.

| Item | Class | Evidence |
|---|---|---|
| ui: F34, Reply's toast is always info | L | Adds `Reply.Success/Warning/Error` to ui's locked Reply API (ui ownership: exported names). |
| i18n: F35, `Locale` has no public error | L | interface.md §8 and api-review F-08 document `Locale` as `(Locale, bool)` and the variable as non-public (§8.5, I1); a public error or a new signature is new API. |
| models: skip the total | L | A field on `listing.Query` and a `-1` total change models' locked interface (A2/A3). |
| messages: F42, authmessages' keys as a labels file | L | The keys are "i18n keys of shipped templates" and exported names, which messages' ownership.md reserves; a new command is new API. |
| genx: producer after generators (F33 half 1) | L | interface §9 (Order): producers read no domain. A manifest key is an amendment. Half 2 is documented (§8) and is in the producer guide (genx#17). |
| files: Q1–Q13 | L | A brief's questions; API design by definition. |
| ui: F46, story context | L | Adds a field to `catalog.Variant` (ui's exported API). |
| auth: F47, permission on one resource | L | `access.New` and `Require` gain `CanOn` and an `Owner` hook; the contract says permissions are on kinds of things (§9). |
| handlers: F52, `//h:within` | L | New directive vocabulary (handlers' interface §3, ownership "directives"). |
| auth: F54, passkey script and QR | L | New public API in `auth/passkey` and ui; interface "Out of v0.3". |
| auth: F56, API keys | L | A new module; "Out of v0.3". |
| messages: F58, who a message was for | L | `WithSubject` is a Send option; the Event's address was left out on purpose (interface §6). |
| handlers: F37, link to a route being generated | L | A6 documents the refusal; changing it changes a locked behaviour. |
| jobs: Q1–Q14 | L | A brief's questions. |
| messages: F64, `Once` | L | A new Send option. |
| messages: F60, `retry.max_age` | L | Looked at hardest. ADR 0003 and the brief say the limits are "measured from max(Send, NotBefore)" and interface §6 gives `ReasonRetryLimit` for "max retry age was exhausted"; the default (count from the first attempt) changes that documented origin and the outbox's guarantees (ownership: reserved). A narrower fix, never failing an untried message and keeping the origin, is not documented either, so it is added to the item as an alternative, not done. |
| auth: should a StepUp flow need a session | L (no-op default) | The default is to keep today's behaviour, which section 7's contract tests rely on; nothing to implement either way. Taking the defaults closes it. |
| messages: F77, Web Push's keys are required by every command that uses the group | L | `messagesschema.WebPush()` marks the three VAPID keys `Required()` in a fragment messages pins (ownership: exported names and shipped keys are reserved). Tried app-side on 2026-12-01: a seed-only `Messages` group without `WebPush()` is refused by cfgx ("command Seed uses group `messages` … which isn't passed to dsl.App"), since one app has one key tree. Confab keeps its development key pair; the change is in messagesschema. |
| ui: F78, a remote source's label is one column | L | `remote.New(list, key, label)` is ui A11's signature (docs/w-interface.md); a label built from the row is a new function. |
| ui: backlog Decision | A 1, B 4, Done 1 | The default slot is new API; the rest wait for a second ui package or a measurement; the recovering wrapper was done in ui#70. |
| cfgx, i18n, genx, models, errors, auth, handlers: backlogs | A/B | Triaged line by line in [backlog-triage-2026-12-01.md](backlog-triage-2026-12-01.md): none is internal and ungated. |
| jobs: repository created, brief waits | 2 | The brief and its review are merged (jobs#1, #2) and its questions are their own item; the milestone item was set to Done and its body updated. |

Nothing was implemented in a package: every item in class L changes
something an ownership.md reserves, and the two the review looked at hardest
(F60, F42) do so on a reading of the documents, quoted above. A different
reading of F60 would make it a bug fix in messages; the one-line change is
named in the item so epistemer can say so.

**Addendum (2026-12-01, after Confab's iterations 3–5).** The items added since
(F77, F78) were put through the same test. Confab's findings F79 (SMS, left
unused on purpose) and F80 (a flash isn't shown to a page loaded by
`fetch(..., {redirect: 'manual'})`) are observations with no action, and F66–F76
are closed. F77 was also tried app-side (above) and cannot be done there.
Nothing else was implemented in a package.
