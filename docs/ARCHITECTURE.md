# Gatelog — Architecture

> **Purpose:** how Gatelog is technically built, as verified in the code.
> **Verified against:** `df57a02` on 2026-12-05. Known defects are referenced by ID from [PROJECT_STATUS.md](PROJECT_STATUS.md). Planned changes live in [ROADMAP.md](ROADMAP.md).
>
> Where this document describes *intended* rather than *existing* behaviour, it says so explicitly.

---

## 1. System overview

```
             ┌──────────────────────────────┐
             │  Frontend (NOT in this repo) │  React/TS/Vite prototype removed in fdec4f8.
             │  README demo: Vercel         │  Current location unknown (ROADMAP Q1)
             └──────────────┬───────────────┘
                            │ HTTPS, JSON, Authorization: Bearer <JWT>
┌───────────────────────────▼─────────────────────────────────────────────┐
│ Spring Boot 3.5 application (single deployable, layered monolith)       │
│                                                                         │
│  JwtAuthenticationFilter → Spring Security (stateless, @PreAuthorize)   │
│        │                                                                │
│  Controllers (thin) → Services (business rules + AuthorizationService)  │
│        │                     │                                          │
│  DTOs at the boundary   Spring Data JPA repositories / Specifications   │
│                              │                                          │
│  OverdueVisitJob (@Scheduled, currently NOT running, see B-1)           │
└──────────────────────────────┬──────────────────────────────────────────┘
                               │ JDBC (Hikari) · Flyway on startup
                    ┌──────────▼───────────┐
                    │ PostgreSQL           │  local: postgres:18-alpine (compose.yaml)
                    │                      │  prod: Supabase (per README; unverified)
                    └──────────────────────┘
```

---

## 2. Technology stack (actual versions)

Versions are taken from `build.gradle.kts`, the Gradle wrapper, and the resolved `runtimeClasspath`.

| Layer | Technology | Version |
|---|---|---|
| Language | Kotlin (JVM) | **2.3.0** (plugins `jvm`, `spring`, `jpa`) |
| JVM | Java toolchain / runtime image | **25** (`eclipse-temurin:25-jdk-alpine` build, `25-jre-alpine` runtime) |
| Build | Gradle wrapper | **9.7.0** |
| Framework | Spring Boot | **3.5.13** (dependency-management plugin 1.1.7) |
| | Spring Framework / Security / Data JPA | 6.2.17 / 6.5.9 / 3.5.10 |
| Web server | Embedded Tomcat | 10.1.53 |
| ORM | Hibernate ORM | 6.6.45.Final |
| Migrations | Flyway (+ `flyway-database-postgresql`) | 11.7.2 |
| Database driver | PostgreSQL JDBC | Boot-managed |
| Database (local) | PostgreSQL | **18** (`compose.yaml`) |
| JSON | Jackson + `jackson-module-kotlin` | 2.21.2 |
| JWT | jjwt (api / impl / jackson) | 0.12.6 |
| API docs | springdoc-openapi-starter-webmvc-ui | 2.8.13 |
| Validation | `spring-boot-starter-validation` (Jakarta Bean Validation) | Boot-managed |
| Ops | `spring-boot-starter-actuator` (only `health` exposed) | Boot-managed |
| Dev only | `spring-boot-devtools`, `spring-boot-docker-compose` | Boot-managed |
| Tests | `spring-boot-starter-test`, `spring-security-test`, `kotlin-test-junit5` | Boot-managed |

**Not used:** Testcontainers, Spring Modulith, MapStruct, Lombok, any message broker or cache, any external API client.

---

## 3. Repository structure

```
gatelog/
├── CLAUDE.md                     # AI/engineering guide (untracked at audit time)
├── README.md                     # partially outdated, see PROJECT_STATUS D-5
├── build.gradle.kts              # single-module Gradle build
├── settings.gradle.kts           # rootProject.name = "gatelog"
├── compose.yaml                  # local PostgreSQL 18
├── Dockerfile                    # multi-stage build → non-root JRE image
├── .github/workflows/
│   ├── ci.yaml                   # test → build & push GHCR image (main only)
│   └── render.yaml               # on CI success: tag v0.1.x + Render deploy hook
├── docs/
│   ├── PROJECT_STATUS.md · ROADMAP.md · ARCHITECTURE.md
│   ├── visit.md                  # VisitorProfile/Visit domain notes (accurate)
│   └── gatelog_erd.html          # Mermaid ERD (OUTDATED: bigint ids, host_id, no profiles)
├── postman/gatelog.postman_collection.json   # OUTDATED paths (/visitors)
└── src/
    ├── main/kotlin/io/github/devcavin/gatelog/
    │   ├── GatelogApplication.kt
    │   ├── auth/          # login/refresh/logout, JWT, AccessScope, AuthorizationService, RefreshToken
    │   ├── users/         # User, Role, UserController/Service/Repository, dto/
    │   ├── sites/         # Site CRUD, dto/
    │   ├── zones/         # Zone CRUD nested under sites, dto/
    │   ├── visitors/      # Visit, VisitorProfile, VisitStatus, VisitService, VisitSpecification,
    │   │                  # VisitResponseMapper, OverdueVisitJob, VisitorProfileService, dto/
    │   ├── dashboard/     # DashboardService + DTOs
    │   ├── reports/       # CSV export
    │   ├── common/
    │   │   ├── exception/ # DomainExceptions, ErrorResponse, GlobalExceptionHandler
    │   │   ├── persistence/BaseEntity.kt  # id-based equals/hashCode
    │   │   └── time/      # TimeConfig (Clock bean), TimeUtil
    │   └── config/SecurityConfig.kt       # filter chain, CORS, BCrypt
    ├── main/resources/
    │   ├── application.yaml
    │   ├── application-dev.yaml           # gitignored, developer-local
    │   └── db/migration/V1…V10__*.sql
    └── test/kotlin/…/
        ├── GatelogApplicationTests.kt     # @Disabled
        └── common/time/TimeUtilTest.kt    # 3 unit tests
```

**Package-by-feature.** The README's `domain/`, `web/` and `security/` layering is outdated. Since commit `31be878` ("reorganize project into a pragmatic modular monolith") the code has been organised **by feature package**. Each feature package holds its own entity, repository, service, controller and `dto/` subpackage. Cross-cutting code lives in `common/` and `config/`. New code should follow this convention.

---

## 4. Backend architecture

### 4.1 Layering inside each feature

| Layer | Responsibility | Example |
|---|---|---|
| Controller | HTTP mapping, `@Valid` DTOs, `@PreAuthorize` role gate, `@AuthenticationPrincipal User` | `visitors/VisitController.kt` |
| Service | Business rules, transactions (`@Transactional`), **scope checks via `AuthorizationService`** | `visitors/VisitService.kt` |
| Repository | Spring Data JPA interfaces, JPQL `@Query`, `JpaSpecificationExecutor` | `visitors/VisitRepository.kt` |
| Specification | Dynamic search predicates, including the scope predicate | `visitors/VisitSpecification.kt` |
| Mapper | Entity → response DTO. Extension functions `toResponse()`, or a component when it needs dependencies. | `visitors/VisitResponseMapper.kt` (uses `TimeUtil`) |
| DTO | `data class` requests (with Bean Validation) and responses | `*/dto/*.kt` |

**Conventions observed in the code:**

- Constructor injection only.
- Entities are plain `class`es (not data classes) extending `BaseEntity`, made open by `allOpen`.
- All associations are `LAZY`.
- `open-in-view: false`, so all entity-to-DTO mapping must happen inside service transactions.
- Read methods use `@Transactional(readOnly = true)`.
- Private `findX()` helpers centralise "load or 404". Authorization stays with the caller.

### 4.2 Request lifecycle

1. `JwtAuthenticationFilter` extracts the `Bearer` token and validates its signature and expiry. It then loads the `User` with role and site (`findByIdWithRoleAndSite`), and authenticates only if `isActive`. The authority is `ROLE_<role.name>`.
2. Spring Security applies the URL rules in `SecurityConfig`, then any method-level `@PreAuthorize`.
3. The controller receives the **JPA `User` entity** as principal. It is detached, because it was loaded outside any transaction.
4. The service calls `AuthorizationService` for scope decisions, executes the business rule, and maps to a DTO.
5. Exceptions become an `ErrorResponse` in `GlobalExceptionHandler`. Its catch-all currently also captures MVC client errors (B-2).

### 4.3 Business logic organisation

**Visit lifecycle** (`VisitService`, see also `docs/visit.md`):

```
register(siteId, zoneId, name, phone, visitorType, purpose)
  ├─ assertCovers(user, siteId)                  → 403 if outside scope
  ├─ site must exist, zone must belong to site   → 404
  ├─ find VisitorProfile by (site, phone), else create  (name only used on creation)
  ├─ reject if profile has a CHECKED_IN or OVERDUE visit → 409
  └─ insert Visit(status=CHECKED_IN, checkInTime=TimeUtil.timeNow(), createdBy=user)

checkOut(visitId)
  ├─ load + assertCanAccessVisit                 → 404 if other site (no existence leak)
  ├─ status must be CHECKED_IN or OVERDUE        → else 422
  └─ status=CHECKED_OUT, checkOutTime=timeNow()

OverdueVisitJob (fixedRate gatelog.scheduler.overdue-job-rate-ms, default 15 min)
  └─ bulk UPDATE CHECKED_IN → OVERDUE where checkInTime <= now - overdue-threshold-hours (default 2)
     (NOT RUNNING: scheduling is not enabled, B-1)
```

State machine:

```
            register                checkOut
   (none) ───────────► CHECKED_IN ───────────► CHECKED_OUT
                           │                        ▲
                           │ OverdueVisitJob        │ checkOut
                           ▼                        │
                        OVERDUE ────────────────────┘
```

**Derived flags:**

- `overnight` = not checked out **and** the check-in local date is before today (`TimeUtil.isOvernight`). It is computed at read time, never stored.
- Dashboard "today" boundaries come from `TimeUtil.startOfToday()` and `endOfToday()` in the configured zone.

**Time.** A single `java.time.Clock` bean (`TimeConfig`) built from `gatelog.timezone`. Services must use `TimeUtil.timeNow()` and never `OffsetDateTime.now()`. Known exceptions: `AuthenticationService` (token expiry), the `ErrorResponse.timestamp` default, and `ReportController.buildFilename`.

### 4.4 Error model

```json
{ "timestamp": "...", "status": 409, "error": "Conflict",
  "message": "Visitor already has an active visit with status CHECKED_IN",
  "path": "/api/visits", "fieldErrors": null }
```

| Exception | HTTP |
|---|---|
| `MethodArgumentNotValidException` | 400 (with `fieldErrors`) |
| `BadCredentialsException` (incl. `InvalidCredentialsException`, `InvalidRefreshTokenException`) | 400 *(should be 401, B-6)* |
| `AccessDeniedException` (Gatelog's own, `common.exception`) | 403 |
| `AuthorizationDeniedException` (`@PreAuthorize` failure) | 403 "Access denied" |
| `AccountDisabledException` | 403 |
| `ResourceNotFoundException` | 404 |
| `ConflictException` | 409 |
| `InvalidStateException` | 422 |
| anything else | 500 *(currently includes client errors, B-2)* |
| unauthenticated (no entry point configured) | 403, empty body *(B-6)* |

---

## 5. Database schema and entity relationships

Source of truth: `src/main/resources/db/migration/V1…V10`. Hibernate runs with `ddl-auto: validate`; it never generates schema.

```mermaid
erDiagram
    roles ||--o{ users : "role_id"
    sites ||--o{ users : "site_id"
    sites ||--o{ zones : "site_id"
    sites ||--o{ visitor_profiles : "site_id"
    sites ||--o{ visitors : "site_id"
    zones |o--o{ visitors : "zone_id (nullable)"
    users ||--o{ visitors : "created_by"
    users ||--o{ refresh_tokens : "user_id (ON DELETE CASCADE)"
    visit_statuses ||--o{ visitors : "visit_status_id"
    visitor_profiles ||--o{ visitors : "visitor_profile_id"

    roles { uuid id PK; varchar name UK }
    visit_statuses { uuid id PK; varchar name UK }
    sites { uuid id PK; varchar name; varchar location }
    zones { uuid id PK; varchar name; uuid site_id FK }
    users { uuid id PK; varchar name; varchar email UK; varchar password_hash; uuid role_id FK; uuid site_id FK; timestamptz created_at; boolean is_active }
    refresh_tokens { uuid id PK; varchar token UK; uuid user_id FK; timestamptz created_at; timestamptz expires_at }
    visitor_profiles { uuid id PK; varchar name; varchar phone_number; uuid site_id FK; timestamptz created_at; timestamptz updated_at }
    visitors { uuid id PK; uuid visitor_profile_id FK; uuid site_id FK; uuid zone_id FK; uuid created_by FK; uuid visit_status_id FK; varchar visitor_type; text purpose; timestamptz check_in_time; timestamptz check_out_time }
```

| Table | JPA entity | Notes |
|---|---|---|
| `roles` | `users/Role` | Seeded: `ADMIN` (renamed from `SUPER_ADMIN` in V10), `MANAGER`, `STAFF` |
| `visit_statuses` | `visitors/VisitStatus` | Seeded: `CHECKED_IN`, `CHECKED_OUT`, `OVERDUE` |
| `sites` | `sites/Site` | V7 seeds "Default Site" `794bdb3d-…` |
| `zones` | `zones/Zone` | `UNIQUE(site_id, name)` |
| `users` | `users/User` | Every user, ADMIN included, has a `site_id` (NOT NULL). V7 seeds an admin (S-1). Indexes on `role_id`, `site_id`. |
| `refresh_tokens` | `auth/RefreshToken` | Token stored in plaintext (S-3) |
| `visitor_profiles` | `visitors/VisitorProfile` | `UNIQUE(phone_number, site_id)`. Identity is **per site**. |
| `visitors` | `visitors/Visit` | **Each row is a visit.** The table name predates V8/V9 (D-6). `zone_id` is nullable in the DB but required by the API. Indexes on `site_id`, `visit_status_id`, `check_in_time`, `visitor_profile_id`. |

**Schema conventions:**

- UUID primary keys (`gen_random_uuid()` in the DB, `GenerationType.UUID` in JPA).
- Lookup tables instead of PostgreSQL enums.
- `TIMESTAMPTZ` everywhere.
- snake_case naming.

**Integrity is enforced by the application only for:**

- one active visit per profile (B-9);
- site `(name, location)` uniqueness;
- delete safety (B-3).

**Migration history highlights:**

- V8–V9 normalised visitor identity out of `visitors` into `visitor_profiles`. V9 is a defensive data migration that raises an exception if any visit remains unmapped.

---

## 6. Authentication and authorization architecture

### 6.1 Authentication

| Aspect | Implementation |
|---|---|
| Credentials | Email + password. `BCryptPasswordEncoder` (default strength). |
| Access token | JWT signed with an HMAC key derived from `JWT_SECRET` (jjwt picks the algorithm from key length; HS384 was observed with a 61-byte secret). Claims: `sub` = user UUID, `email`, `role`, `iat`, `exp`. Lifetime 15 min; currently not configurable (B-4). |
| Refresh token | Random UUID persisted in `refresh_tokens`. Expiry `JWT_REFRESH_TOKEN_EXPIRY_DAYS` (default 7). **Rotated on every refresh**: the old token is deleted and reuse is rejected. |
| Logout | Deletes the given refresh token. The access token remains valid until expiry. |
| Session | `STATELESS`. CSRF disabled (bearer tokens, no cookies). |
| Per-request user state | The filter reloads the user from the DB on every request, so deactivation and role changes apply immediately, at the cost of 1 query per request. |
| Unused | `UserDetailsServiceImpl`, the `AuthenticationManager` bean (login checks the password manually) (D-4). |

### 6.2 Authorization: two layers

**Layer 1: role gate** (`@PreAuthorize` on controllers). See §7 for the per-endpoint matrix. `VisitController` and `DashboardController` have **no** `@PreAuthorize`; any authenticated user passes, and scope is enforced in the service.

**Layer 2: scope** (`auth/AuthorizationService` + `auth/AccessScope`). This is the single source of truth for which data a user may touch.

| Role | Scope | Rules (from `AuthorizationService`) |
|---|---|---|
| `ADMIN` | `Global` | Unrestricted |
| `MANAGER` | `Site(user.site.id)` | Create, view, update and deactivate **STAFF at own site only**. Cannot assign a role other than STAFF. |
| `STAFF` | `Site(user.site.id)` | Cannot manage users |

Scope enforcement patterns:

- `assertCovers(user, siteId)`: 403 when the site is outside scope. Used for sites, zones, visit registration and profiles.
- `assertCanAccessVisit(user, visit)`: **404** when outside scope, so the existence of other sites' visits is not leaked.
- `VisitSpecification.search(scope, …)` and dashboard queries (`:siteId IS NULL OR v.site.id = :siteId`): row-level filtering for lists.

---

## 7. API organisation

Base path `/api`. JSON throughout, except the CSV export.

Paginated responses use Spring Data's DTO page format:
`{"content":[…],"page":{"size","number","totalElements","totalPages"}}`.
This comes from `@EnableSpringDataWebSupport(pageSerializationMode = VIA_DTO)`.

| Method | Path | Role gate | Scope / notes |
|---|---|---|---|
| POST | `/api/auth/login` | public | |
| POST | `/api/auth/refresh` | public | rotates the refresh token |
| POST | `/api/auth/logout` | public | 204 |
| POST | `/api/users/register` | ADMIN, MANAGER | manager: STAFF at own site only |
| GET | `/api/users` | ADMIN, MANAGER | manager sees STAFF at own site. Not paginated. |
| GET | `/api/users/{id}` | ADMIN, MANAGER | |
| PUT | `/api/users/{id}` | ADMIN, MANAGER | name, email, roleName (site not changeable) |
| PATCH | `/api/users/{id}/deactivate` | ADMIN, MANAGER | cannot deactivate self |
| PATCH | `/api/users/{id}/activate` | ADMIN | |
| PATCH | `/api/users/me/password` | any authenticated | |
| POST | `/api/sites` | ADMIN | |
| GET | `/api/sites` | ADMIN | not paginated |
| GET | `/api/sites/{id}` | ADMIN, MANAGER | `assertCovers` |
| PUT | `/api/sites/{id}` | ADMIN | |
| DELETE | `/api/sites/{id}` | ADMIN | hard delete; 500 if dependents exist (B-3) |
| POST | `/api/sites/{siteId}/zones` | ADMIN, MANAGER | `assertCovers` |
| GET | `/api/sites/{siteId}/zones` | all roles | `assertCovers`. Not paginated. |
| GET | `/api/sites/{siteId}/zones/{zoneId}` | all roles | `assertCovers` |
| PUT | `/api/sites/{siteId}/zones/{zoneId}` | ADMIN, MANAGER | `assertCovers` |
| DELETE | `/api/sites/{siteId}/zones/{zoneId}` | ADMIN, MANAGER | hard delete; 500 if referenced (B-3) |
| POST | `/api/visits` | any authenticated | register and check in. Body requires `siteId` and `zoneId`. |
| GET | `/api/visits` | any authenticated | filters: `name`, `phone` (substring), `visitorType`, `zoneId`, `status`, `from`, `to` (on `checkInTime`), plus `page`, `size`, `sort`. Default `size=20`, `sort=checkInTime` **ascending**. |
| GET | `/api/visits/{visitId}` | any authenticated | 404 outside scope |
| PATCH | `/api/visits/{visitId}/checkout` | any authenticated | 422 if already checked out |
| GET | `/api/visits/returning?phone=` | any authenticated | 200 with profile and last visit, or 204. Always uses the requester's own site (B-8). |
| GET | `/api/visitor-profiles/{profileId}` | all roles | `assertCovers`. Includes `visitCount`. |
| PUT | `/api/visitor-profiles/{profileId}` | ADMIN, MANAGER | name, phoneNumber |
| GET | `/api/dashboard` | any authenticated | summary counts plus four lists of up to 10 each |
| GET | `/api/reports/visitors/csv` | ADMIN, MANAGER | filters: `from`, `to`, `visitorType`, `status`, `zoneId` |
| GET | `/actuator/health` | public | |
| GET | `/v3/api-docs/**`, `/swagger-ui/**` | public | auto-generated, no metadata |

---

## 8. Frontend architecture

**No frontend exists in this repository** (see PROJECT_STATUS §6).

The intended stack per CLAUDE.md is React + TypeScript + Vite. The deleted prototype (`git show fdec4f8^:frontend/…`) used:

- React 19 and react-router-dom 7
- Tailwind CSS 4
- axios, with a central client in `src/api/client.ts`
- `AuthContext`, `ProtectedRoute` and `RoleRedirect`
- feature folders under `src/features/*`

It targeted the pre-refactor `/api/visitors` endpoints. Any revival must be re-aligned to §7. A frontend architecture section should be written here once ROADMAP Q1 is resolved.

---

## 9. External integrations

| Integration | Status |
|---|---|
| Supabase PostgreSQL | Production database according to README and CLAUDE.md. Accessed only via standard JDBC env vars. No Supabase SDK. Unverified. |
| Render | Compute. Triggered by the deploy-hook secret `RENDER_DEPLOY_HOOK` in `render.yaml`. Render's service configuration is not in the repo. |
| GitHub Container Registry | Image `ghcr.io/<owner>/gatelog:{short-sha,latest}`, pushed by `ci.yaml` |
| GitHub Releases | Auto pre-release tags `v0.1.N` (patch bump) in `render.yaml` |
| SMS, email, notifications | **None implemented** (ROADMAP M8) |

---

## 10. Environment configuration

`src/main/resources/application.yaml` is the only committed config file. A profile file `application-<profile>.yaml` may override it.

| Env var (as read by `application.yaml`) | Property | Required | Default | Notes |
|---|---|---|---|---|
| `SPRING_PROFILES_ACTIVE` | `spring.profiles.active` | no | **`dev`** | `dev` loads the gitignored `application-dev.yaml` (D-9) |
| `DB_URL` | `spring.datasource.url` | yes | none | |
| `DB_USERNAME` | `spring.datasource.username` | yes | none | |
| `DB_PASSWORD` | `spring.datasource.password` | yes | none | |
| `JWT_SECRET` | `gatelog.jwt.secret` | yes | none | ≥ 32 bytes for HMAC |
| `JWT_ACCESS_TOKEN_EXPRITY_MS` *(sic)* | `gatelog.jwt.access-token-expiry-ms` | no | 900000 | **Has no effect** (B-4) |
| `JWT_REFRESH_TOKEN_EXPIRY_DAYS` | `gatelog.jwt.refresh-token-expiry-days` | no | 7 | |
| `CORS_ALLOWED_ORIGINS` | `gatelog.cors.allowed-origins` | yes | none | **Single origin** string |
| `GATELOG_TIMEZONE` | `gatelog.timezone` | **yes** | none | IANA zone ID, for example `Africa/Nairobi`. Startup fails without it. |

Additional properties with no env-var placeholder (they can still be set through Spring relaxed binding, for example `GATELOG_SCHEDULER_OVERDUE_THRESHOLD_HOURS`):

- `gatelog.scheduler.overdue-threshold-hours` (default 2)
- `gatelog.scheduler.overdue-job-rate-ms` (default 900000)
- `server.port` (8080)

Other fixed settings:

- JPA: `ddl-auto: validate`, `open-in-view: false`, `jdbc.batch_size: 50`.
- Flyway: enabled, `classpath:db/migration`, `baseline-on-migrate: false`.

---

## 11. Docker and deployment architecture

**Local:**

- `compose.yaml` runs `postgres:18-alpine` on `:5432` (db `gatelog`, user `postgres`, password `secret`), with a named volume `gatelog`.
- `spring-boot-docker-compose` is on the `developmentOnly` classpath, so `./gradlew bootRun` may auto-manage this compose file. It is not included in the boot jar.

**Image (`Dockerfile`):**

1. **Build stage** (`eclipse-temurin:25-jdk-alpine`): copies the Gradle files, warms dependencies (failures ignored with `|| true`), copies `src`, then runs `bootJar -x test`.
2. **Runtime stage** (`eclipse-temurin:25-jre-alpine`): non-root `gatelog` user, `EXPOSE 8080`, `java -jar /app/app.jar`. No JVM flags, no `HEALTHCHECK`.

**Pipeline:**

```
PR → main ──► ci.yaml: test job (JDK 25, ./gradlew test, upload report)
push main ──► ci.yaml: test ─► build-image (buildx, GHA cache) ─► push ghcr.io/<owner>/gatelog:{sha,latest}
          └─► render.yaml (on CI success, main): compute next v0.1.N ─► GitHub pre-release ─► POST $RENDER_DEPLOY_HOOK
```

There is no post-deploy verification. Whether Render deploys the GHCR image or rebuilds from the `Dockerfile` is configured outside the repository and is unverified.

---

## 12. Testing architecture

**Current state:**

- JUnit 5 through `useJUnitPlatform()`, with `kotlin-test` assertions.
- `TimeUtilTest` is a plain unit test with a `Clock` that can be injected.
- `GatelogApplicationTests` uses `@SpringBootTest` but is `@Disabled`.
- There is no `src/test/resources`, so a Spring context test would currently fail for lack of required properties.
- No Testcontainers, MockMvc tests, repository tests, coverage or static analysis.

**Testability seams that already exist and should be used:**

- The `Clock` bean means time can be fixed in tests.
- `AuthorizationService` is pure logic and needs no Spring context.
- Services take a `User` principal directly, so they can be called in tests without HTTP.
- `spring-security-test` is already on the classpath.

The target test architecture is defined in ROADMAP M1.

---

## 13. Architectural decisions

### 13.1 Recorded decisions

Documented in the README and confirmed in the code.

| Decision | Rationale (as documented) | Status in code |
|---|---|---|
| Kotlin + Spring Boot layered monolith | Single developer; familiar; Spring Modulith is a possible later step | ✅ Monolith, organised **package-by-feature** since `31be878` |
| Lookup tables instead of PostgreSQL enums | Enum values cannot be removed without recreating the type | ✅ `roles`, `visit_statuses` |
| UUID primary keys | | ✅ |
| Cloud-hosted, no offline mode | Real-time availability, backups, searchability | ✅ No offline support |
| Flyway-owned schema, Hibernate `validate` | | ✅ |

### 13.2 Decisions inferred from the code

These are not documented elsewhere. Candidates for `docs/DECISIONS.md`.

| Decision | Where |
|---|---|
| Authorization = role gate (`@PreAuthorize`) + centralised scope service (`AccessScope`). Out-of-scope single-record reads return 404. | `auth/AuthorizationService.kt` |
| Visitor identity is **site-scoped** (`VisitorProfile` unique by site + phone). The same person at two sites has two profiles. | V8, `docs/visit.md` |
| A profile may have at most **one active visit** (CHECKED_IN or OVERDUE) at a time | `VisitService.register` |
| `overnight` is derived at read time. `OVERDUE` is a persisted status set by a background job. | `VisitResponseMapper`, `OverdueVisitJob` |
| A single configured time zone (`gatelog.timezone`) defines "today" for the whole deployment | `common/time` |
| Principal is the JPA `User` entity, reloaded per request, rather than a token-only principal. Trades 1 query per request for immediate revocation. | `JwtAuthenticationFilter` |
| Opaque, rotated refresh tokens persisted in the DB; short-lived stateless access tokens | `auth/` |
| `open-in-view` disabled; mapping inside service transactions | `application.yaml` |
| Every user, ADMIN included, belongs to a site | V3 `users.site_id NOT NULL` |
| The frontend is separated from this repository | commit `fdec4f8` |
