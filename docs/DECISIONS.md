# Decision log

Each entry records a decision, why it was made, and what follows from it.
Entries are short on purpose. When a decision changes, add a new entry that
supersedes the old one instead of rewriting history.

**Status:** *Accepted* means agreed. *Proposed* means a default that was
suggested and not objected to; it should be confirmed or changed.

References such as B-1 or S-3 point to the audit of the Spring version:
[`docs/PROJECT_STATUS.md` at commit `189307c`](https://github.com/devcavin/gatelog/blob/189307c2835e09bc4ef87531d1924821ed229cf2/docs/PROJECT_STATUS.md)
(2026-12-05). The link is pinned to that commit because the Spring code is no
longer on `main`.

| ID | Decision | Status |
|---|---|---|
| [DEC-001](#dec-001-rewrite-in-place-on-main) | Rewrite in place on main | Accepted |
| [DEC-002](#dec-002-one-supabase-database-own-schema-tests-never-touch-it) | One Supabase database, own schema, tests never touch it | Accepted |
| [DEC-003](#dec-003-connect-through-the-session-pooler-or-directly) | Connect through the session pooler or directly | Accepted |
| [DEC-004](#dec-004-goose-for-migrations) | goose for migrations | Accepted |
| [DEC-005](#dec-005-standard-library-first-package-by-feature-plain-wiring) | Standard library first, package by feature, plain wiring | Accepted |
| [DEC-006](#dec-006-one-error-model-one-error-shape) | One error model, one error shape | Accepted |
| [DEC-007](#dec-007-first-version-scope) | First-version scope | Accepted |
| [DEC-008](#dec-008-a-host-is-the-receiving-party-not-a-person) | A host is the receiving party, not a person | Accepted |
| [DEC-009](#dec-009-visit-lifecycle-and-derived-statuses) | Visit lifecycle and derived statuses | Accepted |
| [DEC-010](#dec-010-time-zone-and-overdue-threshold-per-site) | Time zone and overdue threshold per site | Accepted (4 h default proposed) |
| [DEC-011](#dec-011-deactivate-never-delete) | Deactivate, never delete | Accepted |
| [DEC-012](#dec-012-accountability-actor-columns-and-an-audit-log) | Accountability: actor columns and an audit log | Accepted |
| [DEC-013](#dec-013-authentication-and-roles) | Authentication and roles | Accepted |
| [DEC-014](#dec-014-visitor-identity-per-site-phone-in-international-format) | Visitor identity per site, phone in international format | Proposed |
| [DEC-015](#dec-015-who-manages-hosts) | Who manages hosts | Proposed |
| [DEC-016](#dec-016-status-and-role-values-as-text-with-check-constraints) | Status and role values as text with CHECK constraints | Accepted |
| [DEC-017](#dec-017-deployment-target) | Deployment target | Proposed |
| [DEC-018](#dec-018-the-api-is-free-to-improve-a-new-client-will-follow) | The API is free to improve; a new client will follow | Accepted |

---

## DEC-001: Rewrite in place on main

**Context.** The Go rewrite is a learning project, and the project should not
spread over more repositories. The Spring production database had already been
deleted, so nothing live depended on the Spring code on `main`.

**Decision.** The Go version is built directly on `main`. The Spring
implementation was removed in commit `3b9d9d9` and is preserved in history at
`189307c`. Tag that commit (`git tag spring-final 189307c`) so it stays easy
to find.

**Consequences.**
- There is no switch-over to plan: `main` is the Go version from now on.
- Gatelog has no running deployment until slice G5.
- `main` should always build and pass CI. Each slice can be developed on a
  short-lived branch and merged once its tests pass.
- Links to Spring code and its audit are pinned to `189307c`.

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
  (from G1 on). No ORM: every query is visible, so N+1 problems (D-2 in the
  Spring audit) cannot creep in through lazy loading.
- Logging: `log/slog`, JSON in deployments.
- Layout: package by feature (`internal/auth`, `internal/visits`, ...), like
  the Spring version. Shared HTTP plumbing lives in `internal/httpx`.
- Wiring: dependencies are passed through plain constructors from
  `cmd/gatelog`. No DI container, no interface for every service; interfaces
  are declared where they are consumed, and only when needed (for example
  `server.Pinger`).

## DEC-006: One error model, one error shape

**Context.** The Spring version returned 500 for many client errors (B-2),
400 for bad credentials and an empty 403 for missing tokens (B-6). The 403 also
broke the client's token refresh, which only reacts to 401.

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

**Context.** The Spring schema had no host. A host is not always a person: a
walk-in at a bank branch for account opening is received by "Customer
Service", not by an individual. Hosts also do not log in to Gatelog.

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

**Context.** In the Spring version, the scheduled job that marked visits
overdue never ran (B-1), and concurrent check-ins could create two active
visits for one visitor (B-9). Hosts also want to tell reception in advance
that a visitor is expected.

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

**Decision.** Sites, users and hosts have `is_active` and are deactivated
rather than deleted. Visits and audit events are never deleted.

**Consequences.** History always resolves to the right site, host or user.
Spring returned 500 when deleting a site that had data (B-3); that case no
longer exists.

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
  ID. `GET /me` returns the current user and site (fixes B-7).
- Refresh tokens last 7 days, are stored only as SHA-256 hashes (fixes S-3),
  and are replaced on every use. Reusing an old refresh token revokes the
  whole token family.
- Changing a password revokes the user's refresh tokens (fixes S-4).
- Login returns the same error for an unknown email, a wrong password and a
  disabled account (fixes S-2).
- The first admin is created with a `gatelog admin create` command. No
  migration seeds a default account (fixes S-1).

## DEC-014: Visitor identity per site, phone in international format

**Decision (proposed).** A visitor profile belongs to one site and is
identified by phone number within that site, as in the Spring version.
Phone numbers are stored in E.164 international format. Numbers entered
without a country code are read as Kenyan (+254), so `0712…` and
`+254712…` are the same visitor. If sites in other countries are added, the
default country becomes a site setting.

## DEC-015: Who manages hosts

**Decision (proposed).** `ADMIN` manages hosts at any site; `MANAGER` at
their own site. `STAFF` cannot create hosts and use the site's default
"General / Reception" host when the right host is not listed.

## DEC-016: Status and role values as text with CHECK constraints

**Context.** The Spring version used lookup tables for roles and visit
statuses, and compared them as string literals scattered through services
(D-3).

**Decision.** Store roles, host kinds and visit statuses as `text` with CHECK
constraints, and represent them in Go as typed constants. Unlike Postgres
enums, CHECK constraints can be changed inside a normal transactional
migration.

## DEC-017: Deployment target

**Decision (proposed).** Same pipeline shape as the Spring version: CI builds
a Docker image, pushes it to GHCR, and deploys to a new Render service, with
the Supabase database from DEC-002. Render's health check uses `/readyz`.

## DEC-018: The API is free to improve; a new client will follow

**Decision.** The Go API keeps the Spring API's general shape where it is
sound, but fixes awkward endpoints instead of copying them. The existing
client (`devcavin/gatelog-client`) can be used as a smoke test during
development. A new client with a fresh design will be written against the Go
API.
