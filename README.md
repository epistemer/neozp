# neozp

The home of decisions that span more than one neozp package. neozp is a Go
framework built as thirteen separate libraries (files, jobs and audit are
not yet released):

| Package | What it does |
|---|---|
| [cfgx](https://github.com/epistemer/cfgx) | schema-first configuration for cobra apps |
| [i18n](https://github.com/epistemer/i18n) | translations, which double as white-labelling |
| [genx](https://github.com/epistemer/genx) | the code generation driver |
| [models](https://github.com/epistemer/models) | labels, enums, listings and column sets over sqlc's models |
| [errors](https://github.com/epistemer/errors) | errors with a message for logs and one for people |
| [auth](https://github.com/epistemer/auth) | sign-in flows, sessions, devices, passkeys, OpenID Connect, permissions |
| [handlers](https://github.com/epistemer/handlers) | routes from comment directives and OpenAPI, with labels and permissions |
| [ui](https://github.com/epistemer/ui) | forms, tables, actions and components for Go and templ |
| [messages](https://github.com/epistemer/messages) | email, SMS and Web Push through a bbolt outbox, in the reader's locale |
| [files](https://github.com/epistemer/files) | file storage (a stub; its brief is next, D5) |
| [jobs](https://github.com/epistemer/jobs) | background jobs (a stub; its brief waits for Confab's first job) |
| [audit](https://github.com/epistemer/audit) | an append-only audit trail written in the app's PostgreSQL transaction (ADR 0003) |
| [htmz](https://github.com/epistemer/htmz) | an additive fork of htmx 2, which ui serves (D8) |

Each package keeps its own design, interface and roadmap in its repository.
This repository holds only what belongs to none of them alone:

- [docs/decisions.md](docs/decisions.md): neozp-wide decisions, dated.
- [docs/roadmap.md](docs/roadmap.md): the integration roadmap, the work
  that crosses packages.
- [docs/adr/](docs/adr/): neozp-wide ADRs.
- [tools/surface](tools/surface): measures how much of each package's exported
  surface Confab uses (D2); the latest run is
  [docs/surface-coverage-2026-12-05.md](docs/surface-coverage-2026-12-05.md).
- [tools/lint](tools/lint): checks for neozp apps, which report a string
  written where a declared value exists, and a fault answered as a refusal,
  and the `neozp-lint` command that runs them in CI against a baseline.
- [docs/audits/](docs/audits/) and [docs/reports/](docs/reports/): audits
  and progress reports across the packages.

The framework is checked by an app built on the released packages,
[Confab](https://github.com/epistemer/example). Its
[findings](https://github.com/epistemer/example/blob/main/docs/findings.md)
are the evidence most decisions here rest on, and its
[review of 2026-11-23](https://github.com/epistemer/example/blob/main/docs/neozp-review-2026-11-23.md)
is the starting point of this repository.

Progress across sessions is tracked on the
[neozp project](https://github.com/users/epistemer/projects/3).
