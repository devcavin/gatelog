# Decision log

Each entry records a decision, why it was made, and what follows from it.
Entries are short on purpose.

When a decision changes, add a new entry that supersedes the old one; the
substance of an existing entry is not changed in place. Wording may be
clarified as long as the decision itself stays the same.

**Status:** *Accepted* means agreed. *Proposed* means a default that was
suggested and not objected to; it should be confirmed or changed.

| ID | Decision | Status |
|---|---|---|
| [DEC-001](#dec-001-rewrite-in-place-on-main) | Rewrite in place on main | Accepted |
| [DEC-002](#dec-002-one-supabase-database-own-schema-tests-never-touch-it) | One Supabase database, own schema, tests never touch it | Accepted |
| [DEC-003](#dec-003-connect-through-the-session-pooler-or-directly) | Connect through the session pooler or directly | Accepted |
| [DEC-004](#dec-004-goose-for-migrations) | goose for migrations | Accepted |
| [DEC-005](#dec-005-standard-library-first-package-by-feature-plain-wiring) | Standard library first, package by feature, plain wiring | Accepted |
| [DEC-006](#dec-006-one-error-model-one-error-shape) | One error model, one error shape | Accepted |
| [DEC-007](#dec-007-first-version-scope) | First-version scope | Accepted |
| [DEC-008](#dec-008-a-host-is-the-receiving-party-not-a-person) | A host is the receiving party, not a person | Accepted; superseded in part by DEC-020 |
| [DEC-009](#dec-009-visit-lifecycle-and-derived-statuses) | Visit lifecycle and derived statuses | Accepted; superseded in part by DEC-019 |
| [DEC-010](#dec-010-time-zone-and-overdue-threshold-per-site) | Time zone and overdue threshold per site | Accepted (4 h default proposed) |
| [DEC-011](#dec-011-deactivate-never-delete) | Deactivate, never delete | Accepted; extended by DEC-021 |
| [DEC-012](#dec-012-accountability-actor-columns-and-an-audit-log) | Accountability: actor columns and an audit log | Accepted |
| [DEC-013](#dec-013-authentication-and-roles) | Authentication and roles | Accepted |
| [DEC-014](#dec-014-visitor-identity-per-site-phone-in-international-format) | Visitor identity per site, phone in international format | Proposed |
| [DEC-015](#dec-015-who-manages-hosts) | Who manages hosts | Proposed |
| [DEC-016](#dec-016-status-and-role-values-as-text-with-check-constraints) | Status and role values as text with CHECK constraints | Accepted |
| [DEC-017](#dec-017-deployment-target) | Deployment target | Proposed |
| [DEC-018](#dec-018-the-api-is-free-to-improve-a-new-client-will-follow) | The API is free to improve; a new client will follow | Accepted |
| [DEC-019](#dec-019-visit-uniqueness-rules) | Visit uniqueness rules | Accepted |
| [DEC-020](#dec-020-hosts-may-log-in-later-and-may-cancel-their-own-expected-visits) | Hosts may log in later and may cancel their own expected visits | Accepted |
| [DEC-021](#dec-021-history-is-protected-by-the-database-visitor-data-is-anonymised) | History is protected by the database; visitor data is anonymised | Accepted |
| [DEC-022](#dec-022-list-endpoints-keyset-pagination-whitelisted-sorting-and-filters) | List endpoints: keyset pagination, whitelisted sorting and filters | Accepted |

---

## DEC-001: Rewrite in place on main

**Context.** Gatelog is being rebuilt in Go, and the project should stay in
one repository. The Spring production database had already been
deleted, so nothing live depended on the Spring code on `main`.

**Decision.** The Go version is built directly on `main`. The Spring
implementation was removed in commit `3b9d9d9` and is preserved in history at
`189307c`, tagged `spring-final`.

**Consequences.**
- There is no switch-over to plan: `main` is the Go version from now on.
- Gatelog has no running deployment until slice G5.
- `main` should always build and pass CI. Each slice can be developed on a
  short-lived branch and merged once its tests pass.

## DEC-002: One Supabase database, own schema, tests never touch it

**Context.** One Supabase database serves both local development and the
deployment, to keep them in sync. The Spring production database was deleted,
so there is no data to migrate.

**Decision.**
- All tables live in the Postgres schema `gatelog`, not `public`. Supabase
  exposes `public` through its REST Data API; `gatelog` is not exposed. It
  also keeps this app separate from anything else in the database.
- Automated tests never connect to Supabase. Integration tests start
  throwaway PostgreSQL containers with testcontainers.
- Migrations are applied only by the explicit `gatelog migrate` command,
  never on server startup.
- An applied migration is never edited. Changes go in a new migration.

**Consequences.** Running `migrate` locally changes production, so it must be
deliberate. Integration tests need Docker.

## DEC-003: Connect through the session pooler or directly

**Context.** Supabase offers a transaction pooler (port 6543), a session
pooler, and direct connections. The transaction pooler does not keep session
state between transactions, so it breaks pgx's prepared statements and
per-connection settings such as `search_path`.

**Decision.** The app and the migrate command connect through the session
pooler or the direct connection. Every connection sets
`search_path = gatelog`.

**Consequences.** Fine for a single app instance. If the app ever needs the
transaction pooler, add `default_query_exec_mode=simple_protocol` and
schema-qualify all queries.

## DEC-004: goose for migrations

**Context.** The Spring version used Flyway: one SQL file per change, each in
a transaction, with a history table.

**Decision.** Use `pressly/goose` v3 with SQL migrations embedded in the
binary. Its history table is `gatelog.goose_db_version`. The `gatelog` schema
itself is created (idempotently) by the migrate command just before goose
runs, because goose needs it for its history table. Migration files
schema-qualify every table name.

**Why not golang-migrate.** golang-migrate marks the database "dirty" when a
migration fails and needs a manual `force` to recover. goose runs each
migration in a transaction, so a failure rolls back cleanly. goose is also
closest to the Flyway workflow already familiar from the Spring version.

## DEC-005: Standard library first, package by feature, plain wiring

**Decision.**
- HTTP: `net/http` with Go 1.22+ method and path patterns. No web framework.
- Database: `pgx` v5. Queries will be generated with `sqlc` from plain SQL
  (from G1 on). No ORM: every query is visible, so N+1 query problems cannot
  creep in through lazy loading.
- Logging: `log/slog`, JSON in deployments.
- Layout: package by feature (`internal/auth`, `internal/visits`, ...). Shared
  HTTP plumbing lives in `internal/httpx`.
- Wiring: dependencies are passed through plain constructors from
  `cmd/gatelog`. No DI container, no interface for every service; interfaces
  are declared where they are consumed, and only when needed (for example
  `server.Pinger`).

## DEC-006: One error model, one error shape

**Context.** Clients need to tell failures apart reliably: their own mistakes
(4xx) from server faults (5xx), and an expired login (refresh the token and
retry) from a missing permission (show an error). That only works if every
error is mapped to a status in exactly one place and has the same shape.

**Decision.** Services return `*apperr.Error` values with a `Kind`, a stable
machine-readable `Code` and a safe `Message`. `httpx.StatusFor` is the only
place where kinds become status codes. Anything that is not an
`*apperr.Error` is logged in full and returned as a generic 500. Unknown
routes and wrong methods return the same JSON shape (404, 405 with `Allow`).
`401` always means "not authenticated or token expired"; `403` always means
"authenticated but not allowed".

## DEC-007: First-version scope

**Context.** This is a portfolio project. It should show engineering depth
(state, concurrency, access control, integrity, trade-offs) rather than
breadth of screens.

**In scope:** authentication with `/me`; users with three roles; sites; hosts;
the visit lifecycle including pre-registered (expected) visits; the dashboard;
the audit log.

**Cut:** zones (the department host covers "where is the visitor going",
DEC-008); visitor type (`purpose` covers it); editing visitor profiles;
CSV export and reports; the "overnight" flag; self-service password reset (an
admin sets a temporary password that must be changed at next login).

## DEC-008: A host is the receiving party, not a person

> Superseded in part by [DEC-020](#dec-020-hosts-may-log-in-later-and-may-cancel-their-own-expected-visits):
> hosts who are people will be able to log in.

**Context.** Every visitor comes to see someone or something, but a host is
not always a person: a walk-in at a bank branch for account opening is
received by "Customer Service", not by an individual. Hosts also do not log in
to Gatelog.

**Decision.** `hosts` belong to one site and have a `kind` of `PERSON` or
`DEPARTMENT`, a name, an optional unit (office, department, house number), an
optional phone, and `is_active`. Hosts are not users and have no login.
`visits.host_id` is required and must belong to the visit's site. Every new
site is created with a default "General / Reception" host in the same
transaction, so staff are never blocked when a visitor does not know whom they
are seeing.

**Consequences.** "Visits by destination" is a simple query. `kind` changes no
rules yet, but allows rules such as "only a person can expect visitors"
later without a migration.

## DEC-009: Visit lifecycle and derived statuses

> Superseded in part by [DEC-019](#dec-019-visit-uniqueness-rules): the rule of
> one expected visit per profile and date is replaced by three more precise
> rules.

**Context.** A background job that marks visits overdue is one more moving
part that can silently stop running and leave stale data behind. Two staff
members checking in the same visitor at the same moment must not create two
active visits. Hosts also want to tell reception in advance that a visitor is
expected.

**Decision.**

```
EXPECTED ──check in──► CHECKED_IN ──check out──► CHECKED_OUT
   │
   └──cancel──► CANCELLED
```

- Walk-ins are created directly as `CHECKED_IN`.
- A host tells reception (phone, email, in person); staff create an
  `EXPECTED` visit with the host, the visitor's details and `expected_on`
  (a date in the site's time zone), plus an optional free-text `request_note`.
- Checking in an expected visit sets `check_in_at` (server time) and
  `checked_in_by`. It is only allowed on `expected_on`; on another day staff
  reschedule it or register a walk-in.
- **Overdue** (checked in longer than the site's `overdue_after`) and
  **no-show** (expected date passed without check-in) are computed when
  reading. They are never stored, so there is no background job to fail.

**Enforced by the database:** CHECK constraints tie each status to the columns
it requires; a partial unique index allows at most one `CHECKED_IN` visit per
visitor profile; another allows at most one `EXPECTED` visit per profile and
date. A violation of either index becomes a 409, not a 500.

## DEC-010: Time zone and overdue threshold per site

**Decision.** `sites.timezone` (an IANA name such as `Africa/Nairobi`) is
required. "Today", expected dates and dashboard counts are evaluated in the
site's zone. All timestamps are stored as `timestamptz` and set by the server.
`sites.overdue_after` is configurable per site, defaulting to **4 hours**
(proposed default).

## DEC-011: Deactivate, never delete

> Extended by [DEC-021](#dec-021-history-is-protected-by-the-database-visitor-data-is-anonymised):
> visitor profiles are covered too, and the database enforces the rule.

**Decision.** Sites, users and hosts have `is_active` and are deactivated
rather than deleted. Visits and audit events are never deleted.

**Consequences.** History always resolves to the right site, host or user,
and there is no "delete a record that others still reference" case to
handle.

## DEC-012: Accountability: actor columns and an audit log

**Decision.**
- Visits record `created_by`, `checked_in_by`, `checked_out_by` and, for
  cancelled visits, `cancelled_by`. For a pre-registered visit, the person who
  took the request is often not the person at the gate.
- An append-only `audit_events` table records: login success and failure,
  logout, user created, updated, activated or deactivated, role or site
  changed, and password changed. Each row records the actor, the action, the
  target, the time and a small JSON detail field.
- Audit rows are written in the same transaction as the change they describe,
  so a change can never exist without its audit record.

## DEC-013: Authentication and roles

**Decision.**
- Roles: `ADMIN` (all sites), `MANAGER` and `STAFF` (one site each). A
  manager may only create staff at their own site. Records from another site
  return 404, so their existence is not revealed.
- Access tokens (JWT) last 15 minutes and carry the user's ID, role and site
  ID. `GET /me` returns the current user and site, so a client never has to
  guess which site its user works at.
- Refresh tokens last 7 days, are stored only as SHA-256 hashes, and are
  replaced on every use. Reusing an old refresh token revokes the whole token
  family. A leaked database therefore exposes no usable tokens.
- Changing a password revokes the user's refresh tokens.
- Login returns the same error for an unknown email, a wrong password and a
  disabled account, so it cannot be used to discover which accounts exist.
- The first admin is created with a `gatelog admin create` command. No
  migration seeds a default account, so no environment ever starts with a
  known password.

## DEC-014: Visitor identity per site, phone in international format

**Decision (proposed).** A visitor profile belongs to one site and is
identified by phone number within that site.
Phone numbers are stored in E.164 international format. Numbers entered
without a country code are read as Kenyan (+254), so `0712…` and
`+254712…` are the same visitor. If sites in other countries are added, the
default country becomes a site setting.

## DEC-015: Who manages hosts

**Decision (proposed).** `ADMIN` manages hosts at any site; `MANAGER` at
their own site. `STAFF` cannot create hosts and use the site's default
"General / Reception" host when the right host is not listed.

## DEC-016: Status and role values as text with CHECK constraints

**Context.** Roles, host kinds and visit statuses are small, fixed sets of
values. They could live in lookup tables, Postgres enums, or text columns with
CHECK constraints, and in Go they should not be repeated as string literals.

**Decision.** Store roles, host kinds and visit statuses as `text` with CHECK
constraints, and represent them in Go as typed constants. Unlike Postgres
enums, CHECK constraints can be changed inside a normal transactional
migration.

## DEC-017: Deployment target

**Decision (proposed).** CI builds a Docker image, pushes it to GHCR, and
deploys it to a Render service, with the Supabase database from DEC-002.
Render's health check uses `/readyz`.

## DEC-018: The API is free to improve; a new client will follow

**Decision.** The Go API keeps the previous API's general shape where it is
sound, and improves on it wherever a cleaner design is possible instead of
copying it. The existing client (`devcavin/gatelog-client`) can be used as a
smoke test during development. A new client with a fresh design will be
written against the Go API.

## DEC-019: Visit uniqueness rules

Supersedes the uniqueness rule in DEC-009.

**Context.** DEC-009 allowed at most one `EXPECTED` visit per visitor profile
and date. That blocks a legitimate case: a visitor expected by two different
hosts on the same day. Expected visits have a date but no time, so the rules
must still keep check-in unambiguous and catch accidental double bookings.

**Decision.** Three rules, for visitor profiles (which belong to one site):

- **R1, one active visit:** at most one `CHECKED_IN` visit per visitor
  profile. Enforced by a partial unique index on `profile_id` where the status
  is `CHECKED_IN` (unchanged from DEC-009).
- **R2, one pending visit per host and day:** at most one `EXPECTED` visit per
  visitor profile, host and `expected_on`. Enforced by a partial unique index
  on `(profile_id, host_id, expected_on)` where the status is `EXPECTED`.
- **R3, no same-day booking during a visit:** while a visitor is checked in,
  no new expected visit can be created for them for the same day. Expected
  visits for later days are allowed. A visitor who is already on site is sent
  to the next host instead of being booked again.

R3 compares two different rows, so it cannot be a unique index. The service
enforces it: creating an expected visit and checking in both lock the visitor
profile row (`SELECT … FOR UPDATE`) in their transaction, so the two can never
interleave for the same visitor.

Expected visits stay date-only. An expected time was considered and dropped,
because it would need rules for visitors who are late. A no-show remains an
`EXPECTED` visit whose `expected_on` has passed in the site's time zone,
computed when reading.

**Consequences.**
- The same host can expect the same visitor again on the same day once the
  first visit has left `EXPECTED` and the visitor has been checked out.
- Violations of R1 and R2 come from the database and become 409 responses; a
  violation of R3 is reported by the service, also as 409.

## DEC-020: Hosts may log in later and may cancel their own expected visits

Supersedes the "no login" part of DEC-008.

**Context.** Letting hosts register their own expected visitors is how
visitor management usually works, and it removes a step for reception. Building
it now would add a second authorization model before the core check-in flow
exists.

**Decision.**
- Hosts of kind `PERSON` will be able to log in, after the first version. The
  schema is prepared now: a `HOST` role, and a nullable, unique
  `hosts.user_id` that links a host to their login. Departments never log in.
- A host sees only visits where they are the host.
- A host may cancel their own visits while they are `EXPECTED`, never once a
  visit has started. A cancellation requires a reason and records
  `cancelled_by` and `cancelled_at`. Staff and managers see it.
- Whoever created an expected visit, reception still verifies the visitor at
  check-in.
- Expected visits are not cancelled automatically. No-show stays derived
  (DEC-009), so a cancellation always means that someone decided the visit
  will not happen.

**Consequences.** Until host logins exist, staff create and cancel expected
visits on a host's behalf, exactly as in DEC-009.

## DEC-021: History is protected by the database; visitor data is anonymised

Extends DEC-011.

**Context.** DEC-011 says history is deactivated, never deleted, but did not
cover visitor profiles, and nothing in the database enforced the rule. Visitor
profiles also hold personal data that may one day have to be erased.

**Decision.**
- Every foreign key that records history uses `ON DELETE RESTRICT`, written
  out explicitly, so deleting a referenced row fails instead of removing or
  orphaning history. The only exception is `refresh_tokens.user_id`, which uses
  `ON DELETE CASCADE`: tokens are session state, not history.
- Visitor profiles are never deleted. When a visitor's data must be erased,
  the profile is anonymised: personal fields are overwritten, the row and its
  visits stay, and the anonymisation is audited.
- `audit_events` has no foreign keys at all. Its actor may not exist (a failed
  login for an unknown email), its target can be a row in any table, and it
  must never block or be blocked by another change.

**Consequences.** Refresh tokens are the only rows that are ever deleted. How
long visitor data is kept before anonymisation is still an open question
(ARCHITECTURE.md).

## DEC-022: List endpoints: keyset pagination, whitelisted sorting and filters

**Context.** Visits are added all day, so a list paged with `OFFSET` shifts
while it is being read, and it gets slower the deeper it goes. Arbitrary sort
columns would each need an index and invite SQL injection when concatenated
into a query.

**Decision.** Every endpoint that returns a collection follows the same rules:

- `limit` defaults to 50; the maximum is 100, and a larger value is a 400.
- Pagination uses an opaque `cursor` taken from the previous response
  (keyset pagination). An invalid cursor, or one used with a different sort or
  filters, is a 400.
- `sort` accepts only the fields each endpoint lists (for visits: `checkInAt`
  by default, and `expectedOn`), ascending or descending. `id` is always the
  final tie-breaker, so the order is deterministic.
- Filters are a short, validated list per endpoint (for visits: `status`, a
  date range, `hostId`, `phone`).
- The site is never a client filter: it comes from the authenticated
  `Principal` (DEC-013).
- The response is `{ "items": [...], "nextCursor": "..." }`; `nextCursor` is
  absent on the last page. No total count is returned by default.

Single resources and dashboard summaries are not paginated.

**Consequences.** Each allowed sort is its own static `sqlc` query and has an
index behind it; optional filters are nullable query parameters. Jumping to
an arbitrary page number is not supported.
