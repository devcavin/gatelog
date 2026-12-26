# AGENTS.md

Instructions for AI coding agents (Claude Code, Codex, Copilot, Cursor and
others) working on Gatelog. Humans are welcome to read it too: it is the
project's working agreement.

This file is the single source of agent instructions. `CLAUDE.md` imports it;
tool-specific files must not repeat or contradict it.

## 1. The project at a glance

Gatelog is visitor management for front desks: it replaces the paper visitor
register at offices, bank branches, estates and similar premises. Staff
register visitors, check them in and out, record expected visitors on a host's
behalf, and every action is attributable to a person.

- **Stage:** early development, slice G0. Check the roadmap in `README.md`
  for the current slice.
- **Purpose:** a portfolio project that demonstrates engineering depth. Prefer
  doing a few things rigorously over adding features.
- **History:** the product was first built with Kotlin and Spring Boot,
  preserved at commit `189307c` (tag `spring-final`). This repository now
  holds the Go version.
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
one; the substance of an existing entry is never changed in place, though its
wording may be clarified.

## 3. How to work on a task

Follow these steps, in order, for every development task. Report each step in
your answer.

1. **Identify** the relevant files and modules, including existing code that
   already solves the same or a similar problem.
2. **Explain** your understanding of the existing implementation. Do not
   assume it is correct because it exists.
3. **Propose** the changes and their impact on the wider application. Prefer
   the smallest change that fully solves the problem.
4. **Highlight** dependencies, risks and possible regressions.
5. **Implement** following the existing conventions and the principles below.
6. **Verify**: run `gofmt`, `go vet` and the relevant tests, then read the
   actual diff and check that it contains only what was intended. If a check
   could not be run, say exactly which one and why.
7. **Summarize** the files changed, what changed and why, what was verified,
   and any risks or problems that remain.

Keep a working understanding of the whole project and consider how each change
fits it. Do not treat a task in isolation.

### Principles

- **Understand before changing.** Read the code you are about to change and
  the code that calls it.
- **Reuse before writing.** Search for an existing function or package that
  does the job, and extend it when that is simpler than writing a new one.
- **Keep it simple.** Choose the plainest solution that is correct. Do not add
  layers, patterns or abstractions that the current requirement does not need,
  including abstractions whose only purpose is to remove a little repetition.
- **Stay in scope.** Do not change unrelated code. If you notice a problem
  outside the task, report it instead of quietly fixing or ignoring it.
- **Be honest about verification.** Never report a test, build or check as
  passing unless it was actually run.

**You may do without asking:** read files, explore the repository, run
non-destructive commands, tests and builds, propose improvements, and make
small, scoped changes once the task is clear.

**Ask first before:** any operation on a real database, changing the
authentication or authorization model, removing functionality, adding a
dependency, adding a paid third-party service, touching deployment
infrastructure, or any irreversible data change.

## 4. Git and delivering changes

- **Every change reaches `main` through a pull request.** CI must pass before
  it is merged.
- **Do not commit or push unless asked.** Leave changes in the working tree
  for review. When asked to commit, make one commit per logical change.
- Branch names are `<type>/<short-description>`, using the commit types below:
  `feat/visit-check-in`, `fix/config-log-level`, `docs/revise-foundation`.
- Commit messages follow Conventional Commits, as the history does:
  `feat(visits): …`, `fix(auth): …`, `docs: …`, `chore: …`, `ci: …`,
  `test: …`. Explain *why* in the body.
- Never rewrite the history of `main`, and never discard uncommitted work.
  Amending or force-pushing (`--force-with-lease`) is acceptable only on your
  own branch before it is merged.
- Documentation changes go in the **same** pull request as the code they
  describe.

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
  delivered. CI enforces all three.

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
- History is never deleted: deactivate sites, users and hosts, and anonymise
  visitor profiles (DEC-021). Foreign keys use `ON DELETE RESTRICT`; only
  `refresh_tokens` cascades.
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
- Test coverage shows which lines ran, not whether they are correct. Assert
  on behaviour.

Commands:

```bash
gofmt -l .                        # must print nothing
go vet ./...
go test -race ./...               # unit tests; CI runs these on every pull request
go test -tags=integration ./...   # integration tests, once they exist (needs Docker)
```

## 9. Security and privacy

- Never commit secrets. `.env` files are ignored by git; only `.env.sample`,
  with placeholder values, is committed.
- Never log passwords, tokens, connection strings or whole visitor records.
- Passwords are hashed with bcrypt. Refresh tokens are stored only as hashes.
- Never trust permissions, roles or site IDs sent by the client; use the
  authenticated `Principal`.
- Collect only the visitor data the product needs (name, phone, purpose). Do
  not add sensitive data collection (ID numbers, photos, biometrics) without an
  explicit decision.

## 10. Keeping the project's memory

- When a slice or significant change is done, update the roadmap status in
  `README.md` and the relevant sections of `docs/ARCHITECTURE.md` (from
  *planned* to *in progress* or *implemented*).
- New significant choices get a DEC entry in `docs/DECISIONS.md`.
- Never document planned functionality as finished.
- End every significant session with: what was done, which files changed,
  which checks ran, and what remains.

## 11. Product judgement

Think about the people who use Gatelog: reception and security staff at a busy
desk, site managers, administrators, and visitors waiting to be let in.

- Do not invent requirements, and do not add features because other visitor
  systems have them. The first-version scope is in DEC-007.
- When a requirement is unclear, check the docs, prefer the simplest solution,
  state your assumptions, and ask when the answer would change the product.
  