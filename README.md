# Gatelog

**A digital visitor management system.** Gatelog replaces paper visitor
logbooks at offices, estates, bank branches and similar premises. Reception
staff register visitors, check them in and out, and record visitors that hosts
are expecting. Managers see who is on site right now. Every action is
attributable to the person who performed it.

> **Status: design phase.** The design and decisions are written down; the Go
> implementation starts with slice G0. See [Roadmap](#roadmap).

## Who uses it

| Person | Role in Gatelog | Typical task |
|---|---|---|
| Receptionist / security guard | STAFF | Register a walk-in, check in an expected visitor, check visitors out |
| Site manager | MANAGER | Manage staff and hosts at their site, watch today's activity |
| Administrator | ADMIN | Create sites and managers, oversee all sites |
| Host (employee or department) | none, no login | Tell reception they are expecting a visitor |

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

## What the project demonstrates

Gatelog is a portfolio project, so it favours depth over breadth:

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
| G0 | Skeleton: config, database, migrations, health checks, error model, CI, test harness | next |
| G1 | Auth: login, refresh-token rotation, logout, `/me`, first-admin command, audit log | planned |
| G2 | Users, sites and hosts, with role and site scoping | planned |
| G3 | Visits: walk-in, expected visits, check-in, check-out, cancel, search | planned |
| G4 | Dashboard | planned |
| G5 | Deployment, demo data, OpenAPI document | planned |

Deliberately out of scope for the first version: zones, visitor types, CSV
export and reports, editing visitor profiles, self-service password reset
(see DEC-007).

## Documentation

| Document | Contents |
|---|---|
| [docs/DECISIONS.md](docs/DECISIONS.md) | Every significant decision, with context and consequences |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Target design: structure, request flow, data model, visit lifecycle |
| [AGENTS.md](AGENTS.md) | Working agreement for AI coding agents (and humans) |

## History

Gatelog was first built with Kotlin and Spring Boot. That version is preserved
at commit [`189307c`](https://github.com/devcavin/gatelog/tree/189307c2835e09bc4ef87531d1924821ed229cf2).
An audit of it ([`docs/PROJECT_STATUS.md` at that commit](https://github.com/devcavin/gatelog/blob/189307c2835e09bc4ef87531d1924821ed229cf2/docs/PROJECT_STATUS.md))
found bugs such as an overdue job that never ran, races that allowed duplicate
check-ins, and refresh tokens stored in plain text. The Go version is designed so that
those cannot recur; DECISIONS.md links each fix to the issue it addresses.

The web client lives in [devcavin/gatelog-client](https://github.com/devcavin/gatelog-client).
