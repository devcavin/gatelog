# Gatelog — Project Status

> **Purpose:** where Gatelog stands today, verified against the code.
> **Audit date:** 2026-12-05
> **Audited revision:** branch `tests/time-util` @ `df57a02` (same tree as `main` after PR #47 plus two README commits)
> **Latest release tag:** `v0.1.9` (pre-release, created automatically by `.github/workflows/render.yaml`)
>
> Companion documents: [ROADMAP.md](ROADMAP.md) (where we are going) · [ARCHITECTURE.md](ARCHITECTURE.md) (how it is built)

---

## 1. How this status was established

Every claim below is tagged with how it was verified:

| Tag | Meaning |
|---|---|
| **[RUN]** | Exercised at runtime during the audit: built jar started against a throwaway PostgreSQL 18 container, called over HTTP. |
| **[CODE]** | Verified by reading the source, but not executed. |
| **[UNVERIFIED]** | Plausible risk from reading the code. Needs a test to confirm. |

**What was run during the audit:**

1. `./gradlew test bootJar` passed. 3 tests passed and 1 was skipped (see §10).
2. The jar was started against an empty PostgreSQL 18 container. All 10 Flyway migrations applied, Hibernate `ddl-auto: validate` passed and `/actuator/health` returned `UP`.
3. A scripted smoke test covered about 40 HTTP calls: auth, user management, sites, zones, visits, the dashboard, the CSV export and error handling.
4. The container and the app were removed afterwards. No project file was modified.

The README was **not** treated as evidence. Where it disagrees with the code, the code wins (see §9, D-5).

---

## 2. Maturity and development stage

| Aspect | Assessment |
|---|---|
| Overall stage | **Backend MVP, pre-production.** The core visit lifecycle works end to end. Stabilisation, testing and hardening are still needed before real organisations rely on it. |
| Backend | Functional, layered Spring Boot monolith. About 60 Kotlin source files across 7 feature packages. |
| Frontend | **Not present in this repository.** A React prototype existed under `frontend/` and was deleted in commit `fdec4f8` (2026-08-22). See §6. |
| Database | Stable schema (Flyway V1–V10) that validates against the JPA entities. |
| Automated tests | **Effectively none.** Only 3 unit tests for `TimeUtil`. |
| CI/CD | Pipeline exists: test → GHCR image → GitHub release tag → Render deploy hook. The test stage provides almost no protection (see §10). |
| Production use | Unknown. A Render deployment is wired up. The README links to a Vercel frontend that is not in this repo. Neither was checked during the audit. |

In CLAUDE.md roadmap terms, the project is **in Phase 0 (stabilisation)**, with most of the Phase 1 backend surface already built.

---

## 3. Feature inventory

### 3.1 Verified implemented

| Feature | Evidence | Key files |
|---|---|---|
| Login with email + password, returning a JWT access token and a refresh token | [RUN] | `auth/AuthenticationService.kt` |
| Refresh-token rotation: the old token is deleted and reuse is rejected | [RUN] | `auth/AuthenticationService.kt` |
| Logout, which deletes the presented refresh token | [CODE] | `auth/AuthenticationController.kt` |
| Stateless JWT filter. It re-loads the user on every request, so deactivation and role changes apply immediately | [RUN] for deactivation at login, [CODE] for the filter | `auth/JwtAuthenticationFilter.kt` |
| Roles `ADMIN`, `MANAGER`, `STAFF` with a global or site access scope | [RUN] | `auth/AuthorizationService.kt`, `auth/AccessScope.kt` |
| User create, list, get, update, deactivate, activate, and change own password | [RUN] for create, list and password; [CODE] for the rest | `users/UserService.kt` |
| Manager limits: managers may only create Staff, and only at their own site | [RUN] | `auth/AuthorizationService.kt` |
| Site CRUD (ADMIN only; MANAGER may read their own site) | [RUN] for create; [CODE] for the rest | `sites/SiteService.kt` |
| Zone CRUD nested under a site, scoped to the site | [RUN] | `zones/ZoneService.kt` |
| Visit registration, which finds or creates a visitor profile by (site, phone) | [RUN] | `visitors/VisitService.kt` |
| Duplicate active visit blocked (409) when a `CHECKED_IN` or `OVERDUE` visit exists | [RUN] | `visitors/VisitService.kt` |
| Check-out. A second check-out returns 422, and re-registering after check-out works | [RUN] | `visitors/VisitService.kt` |
| Site isolation: another site's visit returns 404, and registering at another site returns 403 | [RUN] | `auth/AuthorizationService.kt` |
| Visit search: paginated, filterable and site-scoped | [RUN] | `visitors/VisitSpecification.kt` |
| Returning-visitor lookup by phone | [RUN] | `visitors/VisitService.kt` |
| Visitor profile get and update | [RUN] for the cross-site 403; [CODE] for the rest | `visitors/VisitorProfileService.kt` |
| Dashboard feed: counts plus active, overdue, overnight and recent lists | [RUN] | `dashboard/DashboardService.kt` |
| CSV export of visits (ADMIN and MANAGER) | [RUN] | `reports/ReportService.kt` |
| Centralised JSON error body (`ErrorResponse`) for domain exceptions | [RUN] | `common/exception/GlobalExceptionHandler.kt` |
| Server-controlled timestamps using a configurable time zone | [CODE] | `common/time/TimeUtil.kt`, `TimeConfig.kt` |
| OpenAPI JSON and Swagger UI | [RUN] | springdoc auto-configuration |
| Health endpoint | [RUN] | `application.yaml` (`management.*`) |
| Docker image (multi-stage, runs as non-root) | [CODE] | `Dockerfile` |

### 3.2 Partially implemented

| Feature | What works | What is missing or broken |
|---|---|---|
| **Overdue visit detection** | `OverdueVisitJob`, the `markOverdue` query, `OVERDUE` status handling in the dashboard and check-out | **The job never runs.** `@EnableScheduling` is missing, so no visit ever becomes `OVERDUE` (B-1). |
| **User management** | CRUD and role rules | No `/me` endpoint, no site reassignment, no password reset or admin-set password, and list endpoints are not paginated. |
| **Error handling** | Domain exceptions map to 403, 404, 409 and 422 | Framework and client errors return **500** (B-2, B-3). Bad credentials return 400 instead of 401, and unauthenticated requests get an empty 403 (B-6). |
| **Configuration** | Environment-variable driven | Access-token expiry cannot be configured (B-4). README variable names are wrong (B-5). |
| **Visitor identity and history** | Site-scoped profile, visit count, last visit | No endpoint to list or search profiles, and no visit history per profile (search by phone is a workaround). |
| **Reporting** | CSV export with filters | "Host" column is always empty. No row limit (S-9). No formula-injection protection (S-7). File-name date uses UTC (B-11). |
| **Logout and token invalidation** | Refresh token deleted | Access token stays valid until expiry. Tokens are not revoked on password change. Expired tokens are never purged (S-4). |
| **Concurrency safety** | Application-level duplicate checks | No database constraint. Concurrent requests can create two active visits, or return 500 (B-9). |
| **API documentation** | Auto-generated OpenAPI | Default title ("OpenAPI definition"), no bearer security scheme, no endpoint descriptions. |

### 3.3 Missing (not implemented anywhere in this repository)

- **Frontend application** (§6).
- **Visit host**, the employee being visited. It is in the CLAUDE.md vision and the CSV header but not in the schema. Note that `docs/gatelog_erd.html` shows a `host_id` column that does not exist.
- **Audit log** of who did what and when, beyond `visits.created_by`.
- **`GET /api/users/me`** or any other way for a user to fetch their own profile and site (B-7).
- Visitor profile listing and search, and per-visitor visit history endpoints.
- Password reset and forced first-login password change.
- PDF export, analytics and trend endpoints, scheduled reports.
- SMS/OTP, host notifications, zone routing (Phase 4 ideas).
- Rate limiting and lockout on login (S-5).
- Soft delete or archival for sites, zones and users.
- Observability beyond `/actuator/health`: metrics, structured logs, error monitoring.
- Database backup and restore procedures (none documented).

### 3.4 Unverified

- **Production deployment health.** The Render service, the Supabase database and the Vercel demo were not accessed.
- **Production database state.** Migration history, and whether the seeded admin account still has its default password.
- **Overnight flag correctness across time zones** (B-10).
- **N+1 query volume** (D-2). This was inferred from lazy associations; SQL was not traced.
- **Behaviour under `./gradlew bootRun`.** The audit ran the packaged jar. `bootRun` also includes `spring-boot-docker-compose` (see §11).

---

## 4. Known bugs and issues

IDs are stable and referenced from [ROADMAP.md](ROADMAP.md).

| ID | Severity | Issue | Evidence |
|---|---|---|---|
| **B-1** | **High** | **Overdue job never runs.** No `@EnableScheduling` anywhere in `src/main`. A visit backdated by 3 hours stayed `CHECKED_IN` through four 3-second job intervals. `OVERDUE` status, `overdueCount` and `overdueVisitors` are therefore always empty. | [RUN] `visitors/OverdueVisitJob.kt` |
| **B-2** | **High** | **Client errors return HTTP 500.** The catch-all `@ExceptionHandler(Exception::class)` swallows Spring MVC exceptions. Each of these returned 500: malformed JSON, a missing non-nullable field (such as `siteId`), an invalid UUID in the path, an unknown route, an invalid `sort` property, a wrong HTTP method, and a missing required query parameter. | [RUN] `common/exception/GlobalExceptionHandler.kt:67` |
| **B-3** | High | Deleting a site or zone that still has dependent rows returns **500**. Foreign-key violations (`DataIntegrityViolationException`) are not handled, and no domain rule prevents the delete. | [RUN] `sites/SiteService.kt:91`, `zones/ZoneService.kt:123` |
| **B-4** | Medium | **Access-token expiry cannot be configured.** `JwtProperties.accessTokenExpiryMS` does not bind to `gatelog.jwt.access-token-expiry-ms`. With it set to `60000`, issued tokens still lived 900 s. The env var placeholder is also misspelled: `JWT_ACCESS_TOKEN_EXPRITY_MS`. | [RUN] `auth/JwtProperties.kt:10`, `application.yaml` |
| **B-5** | Medium | README env var names do not match `application.yaml`. README `JWT_ACCESS_EXPIRY_MS` and `JWT_REFRESH_EXPIRY_DAYS` correspond to `JWT_ACCESS_TOKEN_EXPRITY_MS` and `JWT_REFRESH_TOKEN_EXPIRY_DAYS` in the yaml. **`GATELOG_TIMEZONE` is required, has no default, and is undocumented.** | [CODE] |
| **B-6** | Medium | Wrong credentials return **400** where **401** is expected (`InvalidCredentialsException` extends `BadCredentialsException`, which is mapped to 400). Unauthenticated requests get **403 with an empty body**, because no `AuthenticationEntryPoint` is configured. `UnauthorizedException` (meant for 401) has no subclasses. | [RUN] |
| **B-7** | **High (blocks frontend)** | **A STAFF user cannot discover their own site ID through the API**, yet `POST /api/visits` requires `siteId`. JWT claims are only `sub`, `email` and `role`. `GET /api/users*` and `GET /api/sites/{id}` both return 403 for STAFF, and there is no `/me` endpoint. | [RUN] |
| B-8 | Low | The returning-visitor lookup always uses the requester's home site, even for ADMIN (global scope). An admin cannot look up a returning visitor at another site. | [CODE] `visitors/VisitService.kt:176` |
| B-9 | Medium | Race conditions. The "one active visit per profile" rule and profile creation are both check-then-insert, with no database constraint or lock. Concurrent registrations can create two active visits, or hit `uq_visitor_profiles_phone_site` and return 500. | [CODE] / [UNVERIFIED] at runtime |
| B-10 | Low–Medium | `TimeUtil.isOvernight` compares `toLocalDate()` of two `OffsetDateTime`s that may carry different offsets: the database-read offset (JVM default) and the configured clock zone. If the JVM time zone differs from `GATELOG_TIMEZONE`, visits near midnight may be wrongly flagged. | [UNVERIFIED] `common/time/TimeUtil.kt:19` |
| B-11 | Low | The CSV file name uses UTC dates instead of the configured zone, and CSV timestamps omit the offset. | [CODE] `reports/ReportController.kt:53` |

---

## 5. Security observations

Sorted by priority. None of these were exploited against a real deployment.

| ID | Priority | Observation | Location |
|---|---|---|---|
| **S-1** | **High** | **Default admin seeded in every environment.** Migration V7 inserts `admin@gatelog.app` with a fixed bcrypt hash. Every deployment, production included, starts with a known account. It is unknown whether production has rotated this password. | `db/migration/V7__seed_super_admin.sql` |
| **S-2** | Medium | **Account status disclosed without a password.** Login checks `isActive` before the password, so a wrong password for a disabled account returns 403 "Account is disabled" instead of the generic invalid-credentials error. | [RUN] `auth/AuthenticationService.kt:27` |
| **S-3** | Medium | Refresh tokens are stored in plaintext (raw UUIDs). A database leak would yield valid tokens. | [RUN] `auth/AuthenticationService.kt:80` |
| S-4 | Medium | Tokens are not revoked when a password changes. Expired refresh tokens are never purged (`deleteAllExpired` is unused). Logout cannot invalidate access tokens; the 15-minute lifetime limits the exposure. | `users/UserService.kt:201`, `auth/RefreshTokenRepository.kt` |
| S-5 | Medium | No rate limiting or lockout on `/api/auth/login`. | `config/SecurityConfig.kt` |
| S-6 | Low | Swagger UI and `/v3/api-docs` are public in every profile. | `config/SecurityConfig.kt:38` |
| S-7 | Low | CSV formula injection is not mitigated. Visitor-controlled fields starting with `=`, `+`, `-` or `@` are written as-is. | `reports/ReportService.kt:105` |
| S-8 | Low | CORS sets `allowCredentials = true` although auth uses bearer headers, not cookies. Only a single origin is supported. | `config/SecurityConfig.kt:52` |
| S-9 | Low | The CSV export loads every matching visit into memory with no limit. | `reports/ReportService.kt:40` |
| S-10 | Low | `.gitignore` ignores `application-dev.yaml` but **not** `application-local.yaml`, the file the README tells developers to create. | `.gitignore` |

**Positive findings, all verified:**

- Passwords are hashed with BCrypt.
- `passwordHash` is never serialised.
- DTOs are used at every API boundary.
- Site scope is enforced in the service layer and returns 404 rather than 403 for other sites' visits, so record existence is not leaked.
- The JWT filter rejects deactivated users on every request.
- The Docker image runs as a non-root user.
- Only the `health` actuator endpoint is exposed.

---

## 6. Frontend implementation status

**Status: not present in this repository.**

| Fact | Evidence |
|---|---|
| A React 19 + TypeScript + Vite 8 + Tailwind 4 frontend existed under `frontend/`. | `git show fdec4f8^:frontend/package.json` |
| It was deleted in `fdec4f8` ("refactor: separate repositories and refactor visitor domain", 2026-08-22). | git history |
| It had a landing page, login, `AuthContext`, `ProtectedRoute`, role redirect, `AppShell`, dashboard, sites admin, and `NewVisitor` and `VisitorList` pages. | file list at `fdec4f8^` |
| It targeted the **old** `/api/visitors` endpoints, which are now `/api/visits`. It would need contract updates. | Postman collection and README |
| The remote branch `origin/client` (last commit `5fb0403`, 2026-08-13) still holds the older `backend/` + `frontend/` layout. | `git ls-tree origin/client` |
| The README links to `https://gatelogapp.vercel.app`. | not verified |

The commit message suggests the frontend moved to a **separate repository**. Its location and current state are an open question (see ROADMAP §7).

---

## 7. Backend implementation status

| Package | Status | Notes |
|---|---|---|
| `auth` | Working | Gaps: B-4, B-6, S-2 to S-5. Some dead code (D-4). |
| `users` | Working | No `/me` (B-7). Lists not paginated. |
| `sites` | Working | Delete returns 500 when dependents exist (B-3). |
| `zones` | Working | Same delete issue (B-3). |
| `visitors` (visits and profiles) | Working | Core domain is healthy. Problems: overdue job dead (B-1), race conditions (B-9), N+1 queries (D-2). |
| `dashboard` | Working | Overdue sections always empty until B-1 is fixed. |
| `reports` | Working | CSV only. Issues S-7, S-9, B-11. |
| `common` | Working | Exception handler needs completing (B-2). |
| `config` | Working | Only security and CORS. No OpenAPI customisation. |

---

## 8. Database implementation status

- **10 Flyway migrations**, V1 to V10. All applied cleanly to an empty PostgreSQL 18 database, and `ddl-auto: validate` passed. **[RUN]**
- Tables: `roles`, `visit_statuses`, `sites`, `zones`, `users`, `refresh_tokens`, `visitors` (holds **visits**), `visitor_profiles`. See ARCHITECTURE §5.
- Seed data: 3 roles (`SUPER_ADMIN` renamed to `ADMIN` in V10), 3 visit statuses, one "Default Site", and one admin user (S-1).
- V9 is a data migration that fails safely: it moves visitor identity into `visitor_profiles` and aborts if any row is left unmapped.
- **Missing constraints:**
  - no partial unique index enforcing one active visit per profile (B-9);
  - no uniqueness on `sites(name, location)` (enforced only in the application);
  - no `ON DELETE` behaviour on most foreign keys (B-3).
- Production migration state is unverified.

---

## 9. Technical debt

| ID | Debt | Impact |
|---|---|---|
| **D-1** | **Almost no automated tests.** 3 unit tests for `TimeUtil`. `GatelogApplicationTests` is `@Disabled`. No integration, security or repository tests. No Testcontainers, even though the README says CI uses it. | Every bug in §4 shipped unnoticed. The CI "test" gate is close to meaningless. |
| D-2 | N+1 queries. `VisitResponseMapper` touches up to 5 lazy associations per visit. It is used by search (20 rows per page), the dashboard (up to 40 rows) and the unbounded CSV export. | Latency grows with data volume. |
| D-3 | Role and status names are string literals scattered across services (`"ADMIN"`, `"CHECKED_IN"`, …). | Easy to break silently. V10's rename already required code changes. |
| D-4 | Dead code: `UserDetailsServiceImpl`, the `authenticationManager` bean, `UnauthorizedException`, `JwtTokenProvider.getEmailFromToken`/`getRoleFromToken`, and several unused repository methods (`deleteAllExpired`, `deleteAllByUserId`, `findAllByUserId`, `findAllBySiteIdAndIsActiveTrue`, `findByIdWithRole`, `findByEmail`). | Noise. Misleading for future contributors. |
| **D-5** | **Documentation drift.** See the list after this table. | New sessions and contributors get the wrong picture. |
| D-6 | Naming mismatch: the `visitors` table stores visits (entity `Visit`). | Confusing. A rename needs a careful migration. |
| D-7 | Collection endpoints for users, sites and zones are not paginated. | Not a problem at current scale; inconsistent API. |
| D-8 | `visitorType` and the `status` filter are free text, with no vocabulary or validation. | Inconsistent data and reporting. |
| D-9 | `spring.profiles.active` defaults to `dev`, so production must override it explicitly. | Misconfiguration risk. |
| D-10 | The overdue threshold is global (2 h), not per site. The job has no lock, so multiple instances would all run it. | Fine for one instance, which is the current deployment. |
| D-11 | Hard deletes for sites and zones. No archival. | Conflicts with auditability goals. |

**D-5 details: where the README and other docs differ from the code**

- The package structure shown (`domain/`, `web/`, `security/`) does not exist.
- Endpoint paths are wrong: `/api/visitors` should be `/api/visits`, and `POST /api/users` should be `POST /api/users/register`.
- The role is `SUPER_ADMIN` in the docs and `ADMIN` in the code.
- Versions: JDK 21 vs 25, Kotlin 2.2.1 vs 2.3.0, PostgreSQL 16 vs 18.
- The README says the `local` profile and `application-local.yaml`; the default profile is `dev`.
- The README says CI uses Testcontainers; it does not.
- `docs/gatelog_erd.html` shows bigint IDs, a non-existent `host_id`, and no `visitor_profiles`.
- The Postman collection uses the old `/visitors` paths.
- CLAUDE.md also says `SUPER_ADMIN`.

---

## 10. Testing and build status

| Item | Status |
|---|---|
| `./gradlew test` | **Passes.** 3 tests ran and passed (`TimeUtilTest`); 1 was skipped (`GatelogApplicationTests.contextLoads`, which is `@Disabled`). [RUN] |
| `./gradlew bootJar` | **Passes.** Produces `build/libs/gatelog-0.0.1-SNAPSHOT.jar` (about 70 MB). [RUN] |
| Application startup | **Passes** with all required env vars set, including `GATELOG_TIMEZONE`. [RUN] |
| Coverage | Not measured; no coverage tooling is configured. Effectively about 0 % of business logic. |
| Static analysis, linting | None configured (no ktlint or detekt). |
| CI (`.github/workflows/ci.yaml`) | Runs `./gradlew test` on PRs and pushes to `main`. On `main` it builds and pushes `ghcr.io/<owner>/gatelog:{sha,latest}`. |
| CD (`.github/workflows/render.yaml`) | After a successful CI run on `main`, it creates a `v0.1.x` pre-release tag and calls the Render deploy hook. How Render builds or pulls the image is not defined in the repo (unverified). |

---

## 11. Local development readiness

**Status: works, with undocumented steps.**

Verified working recipe (packaged jar):

```bash
docker compose up -d                       # postgres:18-alpine on :5432 (db gatelog / postgres / secret)
./gradlew bootJar
SPRING_PROFILES_ACTIVE=<any profile without a yaml file, or 'dev' with your own application-dev.yaml> \
DB_URL=jdbc:postgresql://localhost:5432/gatelog DB_USERNAME=postgres DB_PASSWORD=secret \
JWT_SECRET=<at least 32 random bytes> CORS_ALLOWED_ORIGINS=http://localhost:5173 \
GATELOG_TIMEZONE=Africa/Nairobi \
java -jar build/libs/gatelog-0.0.1-SNAPSHOT.jar
```

Gotchas:

- `GATELOG_TIMEZONE` is **required**. Startup fails without it, and the README does not mention it.
- The default profile is `dev`, which loads the gitignored `src/main/resources/application-dev.yaml` if it exists. That file may point at a remote database, so check before running.
- `./gradlew bootRun` includes `spring-boot-docker-compose` (`developmentOnly`). That can auto-start `compose.yaml` and override datasource settings. This behaviour was not exercised in the audit.
- The seeded admin's password is not documented anywhere. Developers must know it or insert their own user.
- JDK **25** is required (Gradle toolchain); the README says 21.

---

## 12. Outstanding technical challenges

1. **Building a test safety net** before more features land. Testcontainers-based integration tests need to cover auth, site isolation and the visit lifecycle (D-1).
2. **Correct concurrency semantics** for check-in. This needs a partial unique index plus graceful 409 handling (B-9).
3. **Frontend/backend contract.** Decide where the frontend lives, publish a stable OpenAPI contract, and close the API gaps it needs: `/me` and site discovery (B-7).
4. **Time-zone correctness** for "today", "overnight" and reports across server, database and site (B-10, B-11). Multi-site deployments in different zones are not modelled.
5. **Production safety:** default admin credentials (S-1), secrets and profile defaults (D-9), backups and observability. None of these are documented.
6. **Auditability:** the product promises accountability, but no audit trail exists beyond `created_by`.
