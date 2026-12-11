# 0003: An audit trail written in the app's transaction

- **Status:** accepted by epistemer on 2026-12-11 with the defaults of Q1 and
  Q2: a new repository, [epistemer/audit](https://github.com/epistemer/audit),
  whose interface is locked as drafted.
- **Binds:** a new package (Q1), and every package that changes an app's
  records in the app's PostgreSQL transaction: the second approval
  ([#24](https://github.com/epistemer/neozp/issues/24)) and changes of power
  ([#30](https://github.com/epistemer/neozp/issues/30)) first.
- **Resolves:** [#25](https://github.com/epistemer/neozp/issues/25).

## Context

Most business apps must record who did what to which record, when and why,
with the values before and after. The line must commit with the change it
describes: a change that rolls back leaves no line, and one that commits
always has one. Nothing may change or remove a line once written.

Today only auth records events, through its `Recorder`, and those are auth's
own (sign-ins, sessions, devices). auth keeps its state in bbolt (D3), so its
events can't commit with an app's PostgreSQL data. An app's own changes, such
as a balance adjusted, a policy published or a record opened by staff, have
nowhere to go, and each app writes its own table.

jobs (D15) already sets the pattern for work in the app's transaction: the
caller passes its `pgx.Tx`, and the package ships its SQL as a constant for
the app's own migrations (D17).

## Decision

A package `audit`, PostgreSQL only, with no store of its own:

```go
package audit // import "github.com/epistemer/audit"

const Schema string // table audit_trail, two indexes, append-only triggers

type Actor struct{ Kind, ID string }   // "staff" and "42"; "system" and ""
type Subject struct{ Type, ID string } // "account" and "7"; "settings" and ""

type Record struct {
	Actor         Actor
	Action        string // "account.close"
	Subject       Subject
	Before, After map[string]string // the fields that changed, as text
	Reason        string
}

type Line struct {
	ID int64
	At time.Time
	Record
}

func New(opts ...Option) (*Trail, error)
func WithClock(now func() time.Time) Option
func WithPersonal(keyID string, key []byte, fields ...string) Option

func (t *Trail) Record(ctx context.Context, tx pgx.Tx, r Record) error
func (t *Trail) Hash(value string) (string, error)

type Querier interface { Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) }
type Page struct{ Before int64; Limit int }

func (t *Trail) BySubject(ctx context.Context, q Querier, s Subject, p Page) ([]Line, *Page, error)
func (t *Trail) ByActor(ctx context.Context, q Querier, a Actor, p Page) ([]Line, *Page, error)
```

1. **In the app's transaction.** `Record` takes a `pgx.Tx`, not a pool, so a
   line can't be written outside the transaction that makes the change.
2. **Append-only.** The package has no update or delete. `Schema`'s triggers
   refuse an update, a delete and a truncate with SQLSTATE `AU001`. They
   catch a mistake in the app's code; against the database's owner, the app
   also revokes `UPDATE`, `DELETE` and `TRUNCATE` on `audit_trail` from the
   role it connects as.
3. **Values as text.** `Before` and `After` are small maps of strings, so a
   decimal stays exact and no float reaches the trail. Either may be nil: a
   record created, a record removed, or an act that changes no field (staff
   opening a record).
4. **Ids as text.** An actor's and a subject's ids are strings, so an app
   with `bigint` ids and auth's string user ids share one trail.
5. **Personal data as a keyed hash.** The fields named in `WithPersonal` are
   stored as HMAC-SHA-256 under a key held outside the database (a cfgx
   `Secret`), prefixed with the key's id. Equal values hash alike, so `Hash`
   finds the lines that mention a value; once the key is destroyed, no hash
   can be tied to a value again, and the trail can outlive the data.
6. **Time.** A line takes the time its transaction started (`now()`), or the
   app's clock through `WithClock`.
7. **Reading.** By subject, for a record's history, and by actor, for a
   person's recent actions; newest first, in pages by id, through a pool or
   the transaction itself.

### The seam for other packages

A package that changes an app's records in the app's transaction doesn't
import `audit`. Like auth's and messages' `Recorder`, it declares a recorder
of its own, called with the same `pgx.Tx` and with an event in its own
terms:

```go
// in the second-approval package (#24)
type Recorder interface {
	Record(ctx context.Context, tx pgx.Tx, e Event) error // Proposed, Approved, Rejected, Withdrawn
}
```

The app's adapter turns the event into an `audit.Record` and writes it. An
error from the recorder fails the call, so the change rolls back with it.
For the actions such packages record, the naming is `<package>.<verb>`
(`approval.approve`, `access.grant`), and the subject is what the act was
about, so a record's history shows the approval beside the change it
carried out.

## Questions for epistemer

Both answered on 2026-12-11: epistemer took the defaults and created
epistemer/audit.

- **Q1. Where it lives.** Default: a new repository, `epistemer/audit`, the
  thirteenth package. It is small, has one job, and is useful to an app that
  uses no other neozp package. The other choice is a nested module of
  models, which owns migrations (D17) but is otherwise about sqlc's models.
- **Q2. The lock.** Default: the interface above, locked as drafted, and
  released as `v0.1.0`.

## Consequences

- An app copies `Schema` into a migration of its own and passes its `pgx.Tx`.
- The second approval (#24) and changes of power (#30) each declare a
  `Recorder` and take it as an option; their tests check that a failing
  recorder rolls the change back.
- auth's `Recorder` stays as it is: its events don't commit with the app's
  data, and an app that wants them in the trail writes them from its own
  recorder.
