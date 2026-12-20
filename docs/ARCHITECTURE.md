# Architecture

> **This is the target design.** Most of it is not built yet. Each section is
> marked *planned*, *in progress* or *implemented*, and is updated to describe
> what the code actually does as each slice lands. The reasons behind each
> choice are in [DECISIONS.md](DECISIONS.md); this file describes the shape of
> the system.

| Section | Built in | State |
|---|---|---|
| [System context](#1-system-context) | G0 | planned |
| [Code structure](#2-code-structure) | G0 onward | in progress |
| [Request flow](#3-request-flow) | G0, G1 | planned |
| [Authentication and access control](#4-authentication-and-access-control) | G1, G2 | planned |
| [Data model](#5-data-model) | G0–G3 | planned |
| [Visit lifecycle](#6-visit-lifecycle) | G3 | planned |
| [Time](#7-time) | G2, G3 | planned |
| [Accountability](#8-accountability) | G1–G3 | planned |
| [Errors and API conventions](#9-errors-and-api-conventions) | G0 | planned |
| [Observability](#10-observability) | G0 | planned |
| [Testing](#11-testing) | G0 onward | in progress (unit tests, CI) |
| [Deployment](#12-deployment) | G5 | in progress (CI) |

---

## 1. System context

```mermaid
flowchart LR
    staff["Reception / security staff<br/>(STAFF)"]
    manager["Site manager<br/>(MANAGER)"]
    admin["Administrator<br/>(ADMIN)"]
    host["Host<br/>(no login)"]

    client["Web client<br/>(React, separate repo)"]
    api["Gatelog API<br/>(Go, this repo)"]
    db[("PostgreSQL on Supabase<br/>schema: gatelog")]

    staff --> client
    manager --> client
    admin --> client
    host -. "phone / email / in person:<br/>'I'm expecting a visitor'" .-> staff
    client -- "JSON over HTTPS<br/>Bearer access token" --> api
    api -- "pgx, session pooler" --> db
```

- **One API process** serves everything. There is no message queue, cache or
  background job: overdue and no-show are computed when reading (DEC-009).
- **Hosts never use the system.** They tell reception about expected visitors,
  and staff record it.
- **One database** serves local development and production (DEC-002). Tests
  use throwaway containers instead.

## 2. Code structure

```
cmd/gatelog/            entry point: `serve`, `migrate`, `admin create`; wires dependencies
internal/
  config/               environment configuration (implemented)
  apperr/               expected, client-facing errors (kind, code, message)
  httpx/                JSON helpers, error→status mapping, middleware
  server/               route table and root handler
  db/                   connection pool, transactions, migrations (db/migrations/*.sql)
  dbtest/               throwaway Postgres for integration tests
  auth/                 login, tokens, refresh rotation, /me, authentication middleware
  audit/                writing audit events inside the caller's transaction
  users/                user management
  sites/                sites (and their default host)
  hosts/                hosts
  visitors/             visitor profiles (find-or-create by phone)
  visits/               visit lifecycle and search
  dashboard/            read-only summaries
```

**Inside a feature package**, code is split by responsibility, not into
separate packages:

| File | Responsibility |
|---|---|
| `handler.go` | HTTP only: decode and validate the request, call the service, encode the response. |
| `service.go` | Business rules, authorization checks, transactions, audit events. Knows nothing about HTTP. |
| `store.go` / sqlc output | SQL. No business rules. |

**Dependency rules**

- `cmd/gatelog` is the only place that constructs things. Everything is passed
  through constructors; there is no global state and no DI container (DEC-005).
- A feature package may call another feature's **service**, never its store.
  The caller declares the small interface it needs.
- `httpx`, `apperr`, `db` and `audit` are shared; they import no feature
  package.

## 3. Request flow

```mermaid
sequenceDiagram
    participant C as Client
    participant M as Middleware
    participant H as Handler
    participant S as Service
    participant D as Store (SQL)

    C->>M: HTTP request
    Note over M: RequestID → AccessLog → Recover → Authenticate
    M->>H: request + Principal in context
    H->>H: decode, validate (400 with field errors)
    H->>S: typed input + Principal
    S->>S: authorize (role, site scope)
    S->>D: queries inside one transaction
    S->>D: audit event, same transaction
    D-->>S: rows / constraint violation
    S-->>H: result or *apperr.Error
    H-->>C: JSON (errors mapped in one place)
```

- **Authenticate** reads the Bearer token. A missing, invalid or expired token
  is a 401 for protected routes. A valid token puts a `Principal` (user ID,
  role, site ID) into the request context.
- **Services own transactions.** A service opens one transaction per use case,
  so the change and its audit event commit or roll back together.
- **Constraint violations become domain errors.** The store translates
  unique-index violations (for example "already checked in") into
  `apperr.Conflict`, so races surface as 409, not 500.

## 4. Authentication and access control

**Tokens** (DEC-013)

| Token | Lifetime | Stored | Carries |
|---|---|---|---|
| Access (JWT, HS256) | 15 min | not stored | `sub` (user ID), `role`, `site_id`, `exp` |
| Refresh (random, 256-bit) | 7 days | SHA-256 hash only | — |

Every refresh replaces the refresh token with a new one in the same *family*.
Presenting an already-used refresh token means it was stolen or replayed: the
whole family is revoked and the user must log in again. Changing a password
revokes all of the user's families.

**Roles and scope**

| Role | Site | Can |
|---|---|---|
| ADMIN | none (all sites) | everything, including creating sites and managers |
| MANAGER | exactly one | manage staff and hosts at their site; everything STAFF can |
| STAFF | exactly one | register, check in, check out and search visits at their site |

**The scoping rule:** every query on site-owned data is filtered by the site
in the `Principal`. Only an ADMIN may name a site explicitly. A record that
exists at another site is reported as **404**, not 403, so its existence is not
revealed.

## 5. Data model

All tables live in the `gatelog` schema. Statuses, roles and kinds are `text`
with CHECK constraints (DEC-016). Every table has `created_at`; mutable tables
also have `updated_at`.

```mermaid
erDiagram
    sites ||--o{ users : "employs (not ADMIN)"
    sites ||--o{ hosts : has
    sites ||--o{ visitor_profiles : knows
    sites ||--o{ visits : records
    users ||--o{ refresh_tokens : holds
    hosts ||--o{ visits : receives
    visitor_profiles ||--o{ visits : makes
    users ||--o{ visits : "created / checked in / out / cancelled by"
    users ||--o{ audit_events : "acted (actor)"

    sites {
        uuid id PK
        text name
        text location
        text timezone "IANA, e.g. Africa/Nairobi"
        interval overdue_after "default 4 hours"
        bool is_active
    }
    users {
        uuid id PK
        uuid site_id FK "NULL only for ADMIN"
        text email "unique, case-insensitive"
        text full_name
        text password_hash "bcrypt"
        text role "ADMIN | MANAGER | STAFF"
        bool must_change_password
        bool is_active
    }
    refresh_tokens {
        uuid id PK
        uuid user_id FK
        uuid family_id
        bytea token_hash "SHA-256, unique"
        timestamptz expires_at
        timestamptz used_at
        timestamptz revoked_at
    }
    hosts {
        uuid id PK
        uuid site_id FK
        text kind "PERSON | DEPARTMENT"
        text name
        text unit "optional"
        text phone "optional"
        bool is_active
    }
    visitor_profiles {
        uuid id PK
        uuid site_id FK
        text full_name
        text phone "E.164, unique per site"
    }
    visits {
        uuid id PK
        uuid site_id FK
        uuid profile_id FK
        uuid host_id FK
        text status "EXPECTED | CHECKED_IN | CHECKED_OUT | CANCELLED"
        text purpose
        date expected_on "EXPECTED only"
        text request_note "optional"
        timestamptz check_in_at
        timestamptz check_out_at
        timestamptz cancelled_at
        uuid created_by FK
        uuid checked_in_by FK
        uuid checked_out_by FK
        uuid cancelled_by FK
    }
    audit_events {
        bigint id PK
        timestamptz occurred_at
        uuid actor_user_id "NULL for failed logins"
        uuid site_id
        text action
        text target_type
        uuid target_id
        jsonb detail
        text request_id
    }
```

**Integrity enforced by the database**, not only by code:

| Rule | Mechanism |
|---|---|
| Only ADMIN has no site | `CHECK ((role = 'ADMIN') = (site_id IS NULL))` |
| A visit's host and profile belong to the visit's site | composite foreign keys `(host_id, site_id)` → `hosts (id, site_id)`, same for profiles |
| Each status has exactly the columns it needs | one CHECK per status (see §6) |
| At most one active visit per visitor | partial unique index on `profile_id WHERE status = 'CHECKED_IN'` |
| At most one expected visit per visitor per day | partial unique index on `(profile_id, expected_on) WHERE status = 'EXPECTED'` |
| One profile per phone per site | unique `(site_id, phone)` |
| Audit events are append-only | trigger rejecting `UPDATE` and `DELETE` |

## 6. Visit lifecycle

```mermaid
stateDiagram-v2
    [*] --> EXPECTED: staff pre-register (host asked)
    [*] --> CHECKED_IN: walk-in
    EXPECTED --> CHECKED_IN: check in (on expected_on only)
    EXPECTED --> CANCELLED: cancel
    CHECKED_IN --> CHECKED_OUT: check out
    CHECKED_OUT --> [*]
    CANCELLED --> [*]
```

| Status | Must have | Must not have |
|---|---|---|
| EXPECTED | `expected_on` | `check_in_at`, `check_out_at`, `cancelled_at` |
| CHECKED_IN | `check_in_at`, `checked_in_by` | `check_out_at`, `cancelled_at` |
| CHECKED_OUT | `check_in_at`, `check_out_at ≥ check_in_at`, `checked_out_by` | `cancelled_at` |
| CANCELLED | `expected_on`, `cancelled_at`, `cancelled_by` | `check_in_at` |

**Derived states**, computed in queries and never stored:

```sql
-- overdue: checked in for longer than the site allows
v.status = 'CHECKED_IN' AND v.check_in_at < now() - s.overdue_after

-- no-show: the expected day has passed in the site's time zone
v.status = 'EXPECTED' AND v.expected_on < (now() AT TIME ZONE s.timezone)::date
```

Transitions are single conditional `UPDATE` statements
(`... WHERE id = $1 AND status = 'EXPECTED'`). If no row changes, the service
reports why (not found, wrong state), so two people pressing "check in" at the
same moment cannot both succeed.

## 7. Time

- All instants are `timestamptz`, set by the server (`now()`), never by the
  client.
- Calendar questions ("today", "expected on", dashboard counts) are answered in
  the **site's** time zone (DEC-010).
- The API returns instants in RFC 3339 UTC; clients convert for display.

## 8. Accountability

- Visits record who created them and who performed each transition (DEC-012).
- `audit_events` records security- and administration-relevant actions: login
  success and failure, logout, user created, updated, activated or
  deactivated, role or site changed, password changed.
- An audit event is written by the service **in the same transaction** as the
  change it describes, through the shared `audit` package.
- Visit transitions are not duplicated into `audit_events`; the actor columns
  on `visits` already record them.

## 9. Errors and API conventions

- JSON with `camelCase` fields. IDs are UUIDs.
- One error shape everywhere, including unknown routes and wrong methods:
  `{ "code", "message", "requestId", "fields"? }` (DEC-006).
- `401` = not authenticated or token expired; `403` = authenticated but not
  allowed; `404` also covers "exists at another site"; `409` = conflicts with
  current state (duplicates, races); `422` = breaks a business rule (invalid
  transition).
- Lists are paginated with `limit` and an opaque `cursor`.
- An OpenAPI document describes the API once endpoints exist.

## 10. Observability

- Structured logs with `log/slog`: JSON in deployments, text locally.
- Every request gets an `X-Request-ID`. It appears in the access log line, in
  error logs and in error responses, so a user's error report leads straight to
  the log line.
- `GET /livez`: the process is up (never checks dependencies).
  `GET /readyz`: the database answers.
- Logs never contain passwords, tokens, connection strings or full visitor
  records.

## 11. Testing

| Level | Tool | Runs against | Covers | State |
|---|---|---|---|---|
| Unit | `testing` | nothing external | validation, error mapping, middleware, pure rules | in use (configuration) |
| Integration | `testing` + testcontainers | throwaway PostgreSQL | migrations, constraints, stores, services | planned |
| HTTP | `httptest` + testcontainers | full handler stack on throwaway PostgreSQL | auth, scoping, status codes, JSON shapes | planned |

- CI runs `gofmt`, `go mod tidy -diff`, `go vet` and `go test -race` on every
  pull request and on every push to `main`. Integration tests join CI when
  they exist.
- Tests never connect to Supabase (DEC-002).
- Every database rule in §5 and §6 has a test that tries to break it.
- Concurrency rules (double check-in) have a test that runs the competing
  requests in parallel.

## 12. Deployment

```mermaid
flowchart LR
    pr["pull request / push to main"] --> ci["GitHub Actions:<br/>fmt, tidy, vet, tests"]
    ci --> image["Docker image → GHCR"]
    image --> render["Render web service<br/>health check: /readyz"]
    render --> supa[("Supabase PostgreSQL")]
    dev["developer"] -. "gatelog migrate<br/>(deliberate, manual)" .-> supa
```

- **Today:** the CI checks run on every pull request and every push to
  `main`. The image build and the Render deployment are planned for G5
  (DEC-017).

- Migrations are never run automatically, neither on startup nor in CI
  (DEC-002).
- The first admin is created with `gatelog admin create`; no account is
  seeded (DEC-013).
- Configuration comes only from environment variables; secrets never live in
  the repository.

## Open questions

These are not decided yet. Each becomes a DEC entry when it is.

- **Visitor data retention.** How long are visitor names and phone numbers
  kept, and is old data deleted or anonymised?
- **Login rate limiting.** In process (simple, one instance) or at the edge?
- **Multi-day access passes.** If one approval should cover several visits
  (a contractor for a week), an `invitations` table would sit above `visits`.
  