# AGENTS.md

Instructions for AI coding agents (Claude Code, Codex, Copilot, Cursor and
others) working on Gatelog. Humans are welcome to read it too: it is the
project's working agreement.

This file is the single source of agent instructions. `CLAUDE.md` imports it;
tool-specific files must not repeat or contradict it.

## 1. The project at a glance

Gatelog is a digital visitor management system: it replaces paper visitor
logbooks at offices, estates, bank branches and similar premises. Staff
register visitors, check them in and out, record expected visitors on a host's
behalf, and every action is attributable to a person.

- **Stage:** design phase. The foundation docs exist; Go code starts with slice
  G0. Check the roadmap in `README.md` for the current slice.
- **Purpose:** a portfolio project that demonstrates engineering depth. Prefer
  doing a few things rigorously over adding features.
- **History:** this is a Go rewrite. The earlier Kotlin/Spring Boot version is
  preserved at commit `189307c`; its audit explains many decisions here.
- **Client:** a separate React repository (`devcavin/gatelog-client`). A new
  client will be written against this API.

## 2. Read before working

| Document | Holds | Authority |
|---|---|---|
| `docs/DECISIONS.md` | what was decided and why | highest: do not contradict it |
| `docs/ARCHITECTURE.md` | how the system is shaped | follow it; update it when code changes it |
| `README.md` | what Gatelog is, roadmap and status | keep the status current |

If a task conflicts with a decision, stop and say so. Do not silently work
around it. A changed decision gets a **new** DEC entry that supersedes the old
one; existing entries are not rewritten.

## 3. How to work on a task

Follow these steps, in order, for every development task. Report each step in
your answer.

1. **Identify** the relevant files and modules.
2. **Explain** your understanding of the existing implementation.
3. **Propose** the changes and their impact on the wider application.
4. **Highlight** dependencies, risks and possible regressions.
5. **Implement** following the existing conventions.
6. **Test**: run the relevant tests, or say exactly which could not be run and
   why. Never report a test as passing that you did not run.
7. **Summarize** the files changed, what changed and why.

Keep a working understanding of the whole project and consider how each change
fits it. Do not treat a task in isolation.

**You may do without asking:** read files, explore the repository, run
non-destructive commands, tests and builds, propose improvements, and make
small, scoped changes once the task is clear.

**Ask first before:** any operation on a real database, changing the
authentication or authorization model, removing functionality, adding a
dependency, adding a paid third-party service, touching deployment
infrastructure, or any irreversible data change.

## 4. Git and delivering changes

- **Never commit or push.** Deliver changes as a patch for review
  (`git format-patch`, one commit per logical change). The maintainer reviews,
  applies and commits.
- Commit messages follow Conventional Commits, as the history does:
  `feat(visits): …`, `fix(auth): …`, `docs: …`, `chore: …`, `test: …`.
  Explain *why* in the body.
- Never rewrite history, force-push or discard uncommitted work.
- Documentation changes go in the **same** commit as the code they describe.

## 5. Architecture rules

The details are in `docs/ARCHITECTURE.md`. The rules agents most often break:

- **Package by feature** (`internal/visits`, `internal/auth`, …). Inside a
  feature: handler (HTTP only) → service (rules, authorization, transactions,
  audit) → store (SQL only).
- **Wire with constructors** in `cmd/gatelog`. No global state, no DI
  container, no `init()` side effects.
- **Interfaces belong to the consumer** and stay small. Do not create an
  interface for every struct.
- **Site scoping is mandatory.** Every query on site-owned data filters by the
  site in the request's `Principal`. A record at another site is a 404.
- **Services own transactions.** A state change and its audit event commit in
  the same transaction.
- **Derived states stay derived.** Overdue and no-show are computed in
  queries. Do not add a status for them or a background job to set them.

## 6. Go conventions

- Go standard library first: `net/http` routing, `log/slog`, `testing`. Add a
  dependency only with a reason, and ask first.
- `context.Context` is the first parameter of anything that does I/O.
- Errors:
  - return expected failures as `*apperr.Error` with a stable `code`;
  - wrap other errors with context: `fmt.Errorf("load visit %s: %w", id, err)`;
  - never `panic` for control flow; never ignore an error silently;
  - only `httpx` turns errors into HTTP responses.
- Validate input at the handler; enforce invariants in the service **and** the
  database.
- Name things after the domain: visit, host, visitor profile, site. Not
  "entity", "manager", "helper", "util".
- Code must pass `gofmt`, `go vet` and `go mod tidy -diff` before it is
  delivered.

## 7. Database and migrations

- All tables live in the `gatelog` schema. Migration files schema-qualify every
  table name.
- Migrations are goose SQL files in `internal/db/migrations`, numbered
  sequentially. **Never edit a migration once it has been applied**; add a new
  one.
- Prefer database constraints for invariants: CHECK, unique and partial unique
  indexes, composite foreign keys. Code checks give good error messages; the
  database guarantees correctness under concurrency.
- Translate constraint violations into `apperr` errors (usually 409), never
  let them surface as 500.
- Statuses, roles and kinds are `text` + CHECK in SQL and typed constants in
  Go.
- **Never run migrations, writes or destructive commands against the Supabase
  database.** Local development and production share it (DEC-002). Only the
  maintainer runs `gatelog migrate` there.

## 8. Testing

- Unit tests use only the standard library and need nothing external.
- Integration tests are behind the `integration` build tag and run against
  throwaway PostgreSQL containers (testcontainers). **They never connect to
  Supabase.**
- Every database rule gets a test that tries to break it. Concurrency rules get
  a test with competing requests.
- Prefer table-driven tests. Test behaviour through public APIs, not private
  helpers.
- Use obviously fake data in tests and fixtures (`Test Visitor`,
  `+254700000000`), never real people.

Commands (available from slice G0):

```bash
go test ./...                     # unit tests
go test -tags=integration ./...   # + integration tests (needs Docker)
go vet ./... && gofmt -l .
```

## 9. Security and privacy

- Never commit secrets or `.env` files. Configuration comes from environment
  variables; examples use placeholders.
- Never log passwords, tokens, connection strings or whole visitor records.
- Passwords are hashed with bcrypt. Refresh tokens are stored only as hashes.
- Never trust permissions, roles or site IDs sent by the client; use the
  authenticated `Principal`.
- Collect only the visitor data the product needs (name, phone, purpose). Do
  not add sensitive data collection (ID numbers, photos, biometrics) without an
  explicit decision.

## 10. Keeping the project's memory

- When a slice or significant change is done, update the roadmap status in
  `README.md` and the relevant sections of `docs/ARCHITECTURE.md` (change
  *planned* to *implemented*).
- New significant choices get a DEC entry in `docs/DECISIONS.md`.
- Never document planned functionality as finished.
- End every significant session with: what was done, which files changed,
  which tests ran, and what remains.

## 11. Product judgement

Think about the people who use Gatelog: reception and security staff at a busy
desk, site managers, administrators, and visitors waiting to be let in.

- Do not invent requirements, and do not add features because other visitor
  systems have them. The first-version scope is in DEC-007.
- When a requirement is unclear, check the docs, prefer the simplest solution,
  state your assumptions, and ask when the answer would change the product.
