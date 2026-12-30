# Gatelog

**Visitor management for front desks.** Gatelog replaces the paper visitor
register at offices, bank branches, estates and similar premises. Reception
staff register visitors, check them in and out, and record visitors that hosts
are expecting. Managers see who is on site right now. Every action is
attributable to the person who performed it.

> **Status: early development.** Slice G0 (project skeleton) is in progress.
> See [Roadmap](#roadmap).

## Who uses it

| Person | Role in Gatelog | Typical task |
|---|---|---|
| Receptionist / security guard | STAFF | Register a walk-in, check in an expected visitor, check visitors out |
| Site manager | MANAGER | Manage staff and hosts at their site, watch today's activity |
| Administrator | ADMIN | Create sites and managers, oversee all sites |
| Host (employee or department) | none in the first version | Tell reception they are expecting a visitor; a host login is planned for later |

## Core workflows

- **Walk-in.** Staff find or create the visitor by phone number, choose the
  host (a person such as "Jane Wanjiru" or a department such as "Customer
  Service") and check them in.
- **Expected visitor.** A host tells reception they are expecting someone on a
  given date. Staff record the visit in advance. When the visitor arrives,
  staff check them in with one action.
- **Check-out.** Staff check the visitor out; the visit is closed with the time
  and the staff member recorded.
- **Dashboard.** Who is on site now, who is overdue, who is expected today and
  who did not show up.

## What the project is designed to demonstrate

Gatelog is a portfolio project, so it favours depth over breadth. Each point
below is built by one of the slices in the [Roadmap](#roadmap):

- a **visit lifecycle** enforced by both code and database constraints, safe
  under concurrent requests;
- **role-based, site-scoped access control**, where data from other sites is
  invisible;
- **authentication done properly**: short-lived access tokens, rotating hashed
  refresh tokens with reuse detection;
- an **audit trail** written in the same transaction as the change it records;
- **derived state** (overdue, no-show) instead of background jobs;
- **integration tests against a real PostgreSQL**;
- every significant choice recorded with its reasoning in
  [docs/DECISIONS.md](docs/DECISIONS.md).

## Planned stack

| Concern | Choice |
|---|---|
| Language | Go, standard library first |
| HTTP | `net/http` with Go 1.22+ routing patterns |
| Database | PostgreSQL on Supabase, in its own `gatelog` schema |
| Data access | `pgx` v5 and `sqlc` (SQL first, no ORM) |
| Migrations | `goose`, SQL files embedded in the binary |
| Logging | `log/slog` |
| Tests | `testing` and `testcontainers-go` |
| Delivery | GitHub Actions → Docker image on GHCR → Render |

## Roadmap

| Slice | Scope | Status |
|---|---|---|
| Foundation | README, decisions, architecture, agent instructions | done |
| G0 | Skeleton: config, database, migrations, health checks, error model, CI, test harness | in progress (configuration, CI, entry point and liveness check done) |
| G1 | Auth: login, refresh-token rotation, logout, `/me`, first-admin command, audit log | planned |
| G2 | Users, sites and hosts, with role and site scoping | planned |
| G3 | Visits: walk-in, expected visits, check-in, check-out, cancel, search | planned |
| G4 | Dashboard | planned |
| G5 | Deployment, demo data, OpenAPI document | planned |

Deliberately out of scope for the first version: zones, visitor types, CSV
export and reports, editing visitor profiles, self-service password reset
(see DEC-007).

## Development

Requires Go (the version is set in `go.mod`) and `make`.

```bash
cp .env.sample .env   # once; then fill in the values (.env is never committed)
make run              # load .env and start gatelog
make check            # formatting, go.mod tidiness, vet and tests, as CI runs them
make test             # tests only
```

Configuration comes from environment variables; `.env.sample` lists every one
of them. `make run` starts the HTTP server (by default on `:8080`; try
`curl localhost:8080/health/live`) and runs until you stop it with Ctrl+C. CI runs
the same checks as `make check` on every pull request.

## Documentation

| Document | Contents |
|---|---|
| [docs/DECISIONS.md](docs/DECISIONS.md) | Every significant decision, with context and consequences |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Target design: structure, request flow, data model, visit lifecycle |
| [AGENTS.md](AGENTS.md) | Working agreement for AI coding agents (and humans) |

## Background

Gatelog started as a Kotlin and Spring Boot application. This version builds
the same product in Go, from a fresh design. The Spring Boot implementation
remains in the repository history under the tag
[`spring-final`](https://github.com/devcavin/gatelog/tree/spring-final).

The web client lives in [devcavin/gatelog-client](https://github.com/devcavin/gatelog-client).
