# Gatelog — Roadmap

> **Purpose:** where Gatelog is going, as small and verifiable increments.
> **Baseline:** [PROJECT_STATUS.md](PROJECT_STATUS.md) audit of 2026-12-05 (`df57a02`). Issue IDs (B-, S-, D-) refer to that document.
> **Product direction:** CLAUDE.md §9 (Phases 0–5).
>
> **Rule:** a milestone is complete only when its acceptance criteria are met **and verified by automated tests or recorded manual verification**. Tick boxes only after verification, never on intent.

---

## 1. Guiding principles

1. **Stabilise before extending.** The backend surface is ahead of its safety net. Tests and correctness come first.
2. **Small increments.** Each milestone should fit in a few focused PRs and leave `main` deployable.
3. **Backend contract before screens.** No frontend work depends on endpoints that do not exist yet.
4. **Security is not deferred to the end.** Items that are cheap now and expensive later (S-1, S-2, S-3) are scheduled early.
5. **New schema changes go in new migrations.** Never edit V1–V10.

---

## 2. Milestone map and dependencies

```
M0 Documentation baseline ✅
        │
        ▼
M1 Test foundation ──────────────┐  (prerequisite for everything below)
        │                        │
        ▼                        ▼
M2 Correctness fixes      M3 Security hardening
        │                        │
        └──────────┬─────────────┘
                   ▼
M4 Core visitor management completion (Phase 1)
                   │
        ┌──────────┴─────────────┐
        ▼                        ▼
M5 Frontend (Phase 2)     M6 Admin, audit & reporting (Phase 3)
   (needs Q1 answered)           │
        └──────────┬─────────────┘
                   ▼
M7 Production readiness (Phase 5). Some items run in parallel from M3 on.
                   │
                   ▼
M8 Integrations & automation (Phase 4). Gated by product, cost and privacy decisions.
```

Phase 4 (integrations) is deliberately placed **after** production readiness. CLAUDE.md requires cost, privacy and reliability assessment before external integrations, and a stable, observable core comes first.

---

## 3. Completed work (verified in the 2026-12-05 audit)

The following exists and was verified at runtime or in code (see PROJECT_STATUS §3.1):

- [x] PostgreSQL schema with Flyway V1–V10, UUID primary keys and lookup tables
- [x] Visitor identity normalised into site-scoped `visitor_profiles` (V8–V9)
- [x] JWT login, refresh-token rotation, logout (refresh token only)
- [x] Roles `ADMIN`, `MANAGER`, `STAFF` with centralised `AuthorizationService` and `AccessScope`
- [x] User management: create, list, get, update, activate, deactivate, change password
- [x] Site and zone CRUD with site scoping
- [x] Visit registration with returning-visitor profile reuse and duplicate-active-visit protection
- [x] Visit check-out with state validation
- [x] Paginated, filterable, site-scoped visit search
- [x] Dashboard feed endpoint
- [x] CSV export
- [x] Dockerfile, CI (test → GHCR), CD (tag → Render deploy hook)
- [x] `TimeUtil` unit tests
- [x] **M0:** `docs/PROJECT_STATUS.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`

---

## 4. Milestones

### M0 — Documentation baseline ✅

- [x] Audit the repository and record the verified state
- [x] Create PROJECT_STATUS, ROADMAP and ARCHITECTURE
- [ ] Decide whether to add `docs/DECISIONS.md` (ADR log). Recommended once M1 starts making decisions.

---

### M1 — Test foundation ⭐ *recommended next milestone*

**Goal:** make the CI test gate meaningful, and lock in today's verified behaviour before changing anything.

**Prerequisites:** none.
**Unblocks:** every later milestone.

| # | Task | Notes |
|---|---|---|
| 1.1 | Add Testcontainers (PostgreSQL) to test dependencies, plus a shared integration-test base class | Use the same Postgres major version as `compose.yaml`. CI runners on `ubuntu-latest` support Docker. |
| 1.2 | Add a minimal `src/test/resources` config providing the required properties (`JWT_SECRET`, `GATELOG_TIMEZONE`, CORS, etc.) | Without these the context cannot start. |
| 1.3 | Re-enable or replace `GatelogApplicationTests.contextLoads` | Proves that migrations apply and the schema validates on every CI run. |
| 1.4 | Integration tests for auth | login OK, wrong password, disabled user, refresh rotation, refresh reuse rejected, logout |
| 1.5 | Integration tests for authorization and site isolation | Manager creates staff only at their own site; staff cannot reach `/users`; cross-site visit gives 404; cross-site registration gives 403; cross-site profile gives 403 |
| 1.6 | Integration tests for the visit lifecycle | register → duplicate 409 → checkout → second checkout 422 → re-register |
| 1.7 | Service-level unit tests for `AuthorizationService` | Pure logic, fast |
| 1.8 | Write tests for known bugs first, marked as expected-failing or `@Disabled("B-x")`, to be enabled by M2 | Keeps bug fixes test-driven |

**Acceptance criteria**

- `./gradlew test` starts a real PostgreSQL container and the Spring context in CI.
- Every scenario from the audit smoke test (PROJECT_STATUS §1) has an automated equivalent.
- CI fails if any migration fails or the schema does not validate.
- No production code changes beyond what is strictly needed to make code testable.

---

### M2 — Correctness fixes

**Goal:** fix the verified bugs that make the API behave wrongly.

**Prerequisites:** M1, so every fix lands with a test.

| # | Task | Fixes |
|---|---|---|
| 2.1 | Enable scheduling (for example `@EnableScheduling` on a config class) and add an integration test showing that a visit older than the threshold becomes `OVERDUE` | B-1 |
| 2.2 | Complete `GlobalExceptionHandler`. Map `HttpMessageNotReadableException`, `MethodArgumentTypeMismatchException`, `MissingServletRequestParameterException`, `HttpRequestMethodNotSupportedException`, `NoResourceFoundException` and `PropertyReferenceException` to 4xx `ErrorResponse`s. Keep the catch-all for true 500s. | B-2 |
| 2.3 | Site and zone deletion: define the business rule (block with 409 when dependents exist, or archive) and implement it. Map residual integrity violations to 409. | B-3 (product input: Q4) |
| 2.4 | Return 401 for bad credentials and invalid refresh tokens, and add a JSON `AuthenticationEntryPoint` that returns 401 for unauthenticated requests | B-6 |
| 2.5 | Fix `JwtProperties` binding (rename the property to `accessTokenExpiryMs`) and the `EXPRITY` placeholder typo. Align env var names with the README, or the README with the yaml. | B-4, B-5 |
| 2.6 | Document `GATELOG_TIMEZONE` and decide on a safe default | B-5 |
| 2.7 | Normalise time-zone handling: convert `OffsetDateTime`s to the clock zone before comparing dates; use the configured zone for CSV file names and timestamps | B-10, B-11 |
| 2.8 | Returning-visitor lookup for ADMIN: accept an optional `siteId` for global scope | B-8 |

**Acceptance criteria**

- No client-caused request returns 500 (asserted by tests for each case in B-2).
- An overdue visit becomes `OVERDUE` within one job interval (test).
- `JWT_*` and `GATELOG_TIMEZONE` env vars demonstrably take effect (test).
- README environment variable table matches `application.yaml` exactly.

---

### M3 — Security hardening (backend)

**Goal:** close the security gaps that are cheap to fix now.

**Prerequisites:** M1. This can run in parallel with M2.

| # | Task | Fixes |
|---|---|---|
| 3.1 | Default admin strategy, for example: keep the seed but require a password change on first login; or bootstrap the admin from env vars at startup; or remove it from production via a profile-aware mechanism. **Requires a decision (Q2). Never edit V7.** | S-1 |
| 3.2 | Check the password before the account-active flag at login, and return a uniform error | S-2 |
| 3.3 | Store refresh tokens hashed (SHA-256), with a new migration. Existing tokens are invalidated, which forces a re-login. | S-3 |
| 3.4 | Revoke all of a user's refresh tokens on password change and deactivation. Add a scheduled purge of expired tokens. | S-4 |
| 3.5 | Login rate limiting or temporary lockout (in-memory is acceptable for a single instance) | S-5 |
| 3.6 | Partial unique index: one active (`CHECKED_IN`/`OVERDUE`) visit per profile. Handle unique-violation races as 409. | B-9 |
| 3.7 | Add `application-local.yaml` to `.gitignore`. Review CORS `allowCredentials`. | S-10, S-8 |
| 3.8 | Decide Swagger exposure per profile | S-6 |

**Acceptance criteria**

- Security tests cover each item.
- A fresh production-like deployment has no usable default credentials (by whichever approach Q2 chooses).
- Concurrent duplicate registrations produce exactly one active visit (concurrency test).

---

### M4 — Core visitor management completion (CLAUDE.md Phase 1)

**Goal:** a complete, consistent backend contract that a frontend can be built on.

**Prerequisites:** M2, plus M3 items 3.2–3.6.

| # | Task | Notes |
|---|---|---|
| 4.1 | `GET /api/users/me`, returning the current user with role, site ID and site name | Unblocks the frontend (B-7) |
| 4.2 | Let site-scoped users omit `siteId` on `POST /api/visits` (default to their own site) | Simplifies the reception workflow |
| 4.3 | Visitor profile search and list (paginated, site-scoped) and `GET /api/visitor-profiles/{id}/visits` | Visit history (CLAUDE.md "Visit history", "Returning visitor recognition") |
| 4.4 | Fix N+1 in visit responses (fetch joins or entity graphs for search, dashboard and CSV) | D-2 |
| 4.5 | Paginate the user, site and zone list endpoints | D-7 |
| 4.6 | Controlled vocabulary for `visitorType`, and validation of the `status` filter | D-8 (product input: Q5) |
| 4.7 | Visit **host** (the person being visited): schema, API, CSV column | Product input: Q3 |
| 4.8 | Replace role and status string literals with constants or enums mapped to lookup names | D-3 |
| 4.9 | Remove dead code | D-4 |
| 4.10 | OpenAPI polish: title, version, bearer security scheme, tags | Needed for frontend contract |
| 4.11 | Update the README, `docs/gatelog_erd.html` and the Postman collection to the real API | D-5 |

**Acceptance criteria**

- Every reception workflow (register, check-in, active list, checkout, history, returning visitor) can be done through documented endpoints by STAFF, without knowing internal IDs in advance.
- Integration tests cover each new endpoint, including site isolation.
- The OpenAPI document is the single source of truth for the frontend.

---

### M5 — Frontend application (CLAUDE.md Phase 2)

**Goal:** a polished, responsive React + TypeScript + Vite client against the real API.

**Prerequisites:** decision Q1 (where the frontend lives), and M4 items 4.1, 4.2 and 4.10.

| Increment | Scope |
|---|---|
| 5a | Project setup or recovery: reuse the deleted prototype (`fdec4f8^:frontend/`) or start clean. Typed API client generated from OpenAPI, or hand-written but centralised. Token handling and refresh. |
| 5b | Auth screens, app shell, protected routes, role-aware navigation |
| 5c | **Reception workflow:** register visit (with returning-visitor lookup), active visitors, checkout |
| 5d | Visit history, search, visit and visitor details |
| 5e | Dashboard |
| 5f | Admin screens: users, sites, zones |

**Acceptance criteria (per increment)**

- Loading, empty, error and success states are handled.
- Forms are accessible and validated.
- Works on desktop, tablet and mobile.
- Component and flow tests exist for critical paths.
- No invented endpoints or fields.
- No security decisions are made only in the client.

---

### M6 — Administration, audit and reporting (CLAUDE.md Phase 3)

**Prerequisites:** M4.

| # | Task |
|---|---|
| 6.1 | **Audit log**: who did what and when, for user, site, zone and visit mutations. New table, written in the service layer, read by ADMIN and MANAGER (scoped). |
| 6.2 | Site and zone lifecycle: archive instead of hard delete (D-11) |
| 6.3 | CSV hardening: formula-injection escaping (S-7), row limits or streaming (S-9), host column |
| 6.4 | Analytics endpoints: visits per day, per zone, per visitor type, average duration |
| 6.5 | PDF export (choose a library after assessing size and licence) |
| 6.6 | Admin user operations: reassign site, admin-set password or password reset |

**Acceptance criteria:** each report respects access scope (tests). Audit entries are immutable through the API.

---

### M7 — Production readiness (CLAUDE.md Phase 5)

**Prerequisites:** M2 and M3. Many items can start earlier in parallel.

| # | Task |
|---|---|
| 7.1 | Production configuration review: explicit `SPRING_PROFILES_ACTIVE` (D-9), secrets inventory, Render and Supabase settings documented |
| 7.2 | Database backup and restore procedure, verified by an actual restore |
| 7.3 | Structured logging. Error monitoring (provider TBD; cost assessment required). Metrics endpoint decision. |
| 7.4 | Post-deploy smoke test in `render.yaml` (health check and login) |
| 7.5 | Dependency vulnerability scanning in CI |
| 7.6 | Static analysis (ktlint or detekt) and a coverage report in CI |
| 7.7 | Performance check of search, dashboard and CSV on realistic data volumes |
| 7.8 | Scheduler safety if scaling beyond one instance (ShedLock or similar) (D-10) |
| 7.9 | Operational runbook and data-retention policy for visitor PII |

**Acceptance criteria:** a documented, rehearsed deploy, rollback and restore; alerts on errors; no high or critical CVEs in dependencies.

---

### M8 — Intelligence and automation (CLAUDE.md Phase 4)

**Gated:** each item needs an explicit product decision plus cost, privacy and reliability assessment. Paid services require approval.

- SMS OTP verification (Africa's Talking or Twilio)
- Host notifications (depends on 4.7, the visit host)
- Zone routing
- Scheduled report delivery
- Enhanced analytics

---

## 5. Production readiness checkpoints

| Checkpoint | Required milestones | Meaning |
|---|---|---|
| **Internal demo** | M1, M2 | Correct API behaviour, CI meaningful |
| **Pilot (single friendly site)** | + M3, M4, M5a–5c, M7.1–7.2 | Reception staff can run daily operations safely, data is backed up |
| **General availability** | + M5 complete, M6.1–6.3, M7 complete | Auditable, observable, documented |

---

## 6. Outstanding tasks — quick index

| Area | IDs |
|---|---|
| Bugs | B-1 … B-11 → M2, M3.6, M4.1 |
| Security | S-1 … S-10 → M3, M6.3 |
| Debt | D-1 → M1 · D-2, D-3, D-4, D-5, D-7, D-8 → M4 · D-9, D-10 → M7 · D-11 → M6 · D-6 → not scheduled (rename is risky; revisit later) |

---

## 7. Open product and technical questions

| ID | Question | Blocks |
|---|---|---|
| Q1 | Where does the frontend live now: a separate repo, the Vercel deployment, or reintroduced under `frontend/` here? Is it current? | M5 |
| Q2 | Preferred default-admin strategy for production (see 3.1)? Has the production admin password been rotated? | M3.1 |
| Q3 | Is a visit **host** in scope? Is it a Gatelog user, or free text? | M4.7, M8 |
| Q4 | Should deleting a site or zone with history be blocked, or archive it? | M2.3, M6.2 |
| Q5 | Fixed list of visitor types, or configurable per site? | M4.6 |
| Q6 | Role name: keep `ADMIN` (code and DB since V10), or restore `SUPER_ADMIN` as CLAUDE.md describes? Recommend updating CLAUDE.md to `ADMIN`. | Docs consistency |
| Q7 | Will sites span multiple time zones? If so, the time zone must move from global config to the site. | M2.7 |
| Q8 | What overdue threshold is right, and should it be per site? | M2.1 |
