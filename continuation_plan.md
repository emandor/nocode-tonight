# Continuation Plan — Sinergi Air Mandiri

Last updated: 2026-03-12  
Inputs: `development_plan.md`, `execution_backlog.md`, current implementation audit

**Pulse**: 🟢 Active  
**Current Owner**: engineering-agent  
**Last Sync**: 2026-03-13 00:59 (Asia/Jakarta)

## 1) Purpose

This document tracks remaining execution from current implementation state to planned architecture scope.  
Use this as the primary live tracker for sequencing, ownership, and verification.

## 2) Status Legend

- `[x]` Done
- `[~]` In Progress
- `[ ]` Not Started
- `[!]` Blocked

## 3) Current Implementation Snapshot

### Frontend (Astro)

- `[x]` Core pages implemented: home, about, services list/detail, projects list, blog list/detail view, contact, admin contacts.
- `[x]` Dynamic frontend fetch paths implemented for: contact submit, admin contacts, services, projects, blog list/detail.
- `[x]` Planned pages available: `/produk`, `/klien`, `/faq`.
- `[x]` Clean detail route files present: `/proyek/[slug]`, `/blog/[slug]`.
- `[x]` Blog pagination route structure implemented (`/blog/page/[n]`).

### Backend (Go + SQLite)

- `[x]` Public APIs: `/api/health`, `/api/contact`, `/api/services`, `/api/projects`, `/api/blog`, `/api/blog/{slug}`.
- `[x]` Admin auth baseline: `/api/admin/login` (bcrypt + JWT) and JWT-protected `/api/admin/contacts`.
- `[x]` Seeded content support for services/projects/blog in SQLite store.
- `[x]` Migration runner (migrations table + ordered SQL execution) implemented.
- `[x]` JWT+bcrypt admin auth implemented.
- `[x]` Admin CRUD for services/projects/blog/settings implemented.
- `[x]` Upload endpoint implemented.

### Cross-Cutting

- `[x]` SEO advanced completeness delivered (hreflang + metadata breadth checks).
- `[x]` Security headers completeness delivered (CSP/frame/nosniff/referrer baseline).
- `[x]` Deployment artifacts available (Dockerfiles/compose/proxy guide/backup runbook).

## 4) Priority Horizons (Architecture-Driven)

### 4.1 Gap Evidence Snapshot

- Planned pages from plan are implemented:
  - `/produk`, `/klien`, `/faq`
- Detail route files are present:
  - `src/pages/proyek/[slug].astro`
  - `src/pages/blog/[slug].astro`
- Deployment assets are present:
  - frontend/backend Dockerfiles and `docker-compose.yml`
- SEO artifacts are present:
  - `public/robots.txt`
  - sitemap integration in `astro.config.mjs`
- Admin/CMS layers are present:
  - Admin CRUD endpoints for services/projects/blog/settings

Use this evidence snapshot when updating status to avoid drift from actual codebase state.

## Now (Ship Blockers)

### Workstream A — Data Lifecycle Safety

- `[x]` **CP-001** Add migration runner and schema version table.
  - Depends on: none
  - Files likely: `backend/cmd/server/main.go`, `backend/internal/store/*` (or new `backend/internal/migrate/*`), `backend/migrations/*.sql`
  - Acceptance:
    - App runs migrations exactly once per version.
    - Fresh DB and existing DB paths both work.
    - Startup fails fast on broken migration.

- `[x]` **CP-002** Refactor startup to rely on migration runner for schema evolution (avoid hidden drift).
  - Depends on: CP-001
  - Acceptance:
    - No schema regressions in smoke tests.
    - Existing seeded content still available.

### Workstream B — Admin Security Boundary

- `[x]` **CP-003** Implement minimal admin auth: bcrypt password verification + JWT session issuance.
  - Depends on: CP-001
  - Files likely: new auth handlers/middleware + `backend/internal/model` + `backend/internal/store`
  - Acceptance:
    - Login endpoint issues valid token/session.
    - Protected admin endpoints reject unauthorized access.

- `[x]` **CP-004** Introduce CSRF strategy aligned to token storage model and tighten CORS to explicit origins.
  - Depends on: CP-003
  - Files likely: `backend/internal/middleware/cors.go`, auth middleware, admin handlers
  - Acceptance:
    - CSRF protection enforced where required.
    - CORS no longer wildcard in production config path.

### Workstream C — Route Completeness & Content IA

- `[x]` **CP-005** Add Astro route files for content detail pages.
  - Depends on: none
  - Files likely: `src/pages/proyek/[slug].astro`, `src/pages/blog/[slug].astro`
  - Acceptance:
    - Detail pages accessible by clean path URLs.
    - 404 behavior exists for unknown slugs.

- `[x]` **CP-006** Add blog pagination route model.
  - Depends on: CP-005
  - Files likely: `src/pages/blog/page/[n].astro` or equivalent
  - Acceptance:
    - Stable page URLs and prev/next navigation.
    - Canonical tags prepared per paginated route.

### Workstream D — Baseline SEO & Security Headers

- `[x]` **CP-007** Implement `robots.txt` and sitemap generation.
  - Depends on: CP-005, CP-006
  - Files likely: `public/robots.txt`, `astro.config.mjs`, package deps/scripts
  - Acceptance:
    - Sitemap includes current public pages.
    - Robots policy explicit.

- `[x]` **CP-008** Add canonical metadata + initial JSON-LD scaffolding in base layout/page templates.
  - Depends on: CP-005
  - Files likely: `src/layouts/BaseLayout.astro`, detail/list pages
  - Acceptance:
    - Canonical present on key pages.
    - JSON-LD valid for LocalBusiness + Article/Service where applicable.

- `[x]` **CP-009** Add security header middleware baseline (CSP report-only start, frame policy, nosniff, referrer policy).
  - Depends on: CP-004
  - Files likely: new `backend/internal/middleware/security_headers.go`, server wiring
  - Acceptance:
    - Headers visible on all API responses.
    - No breakage in frontend integration.

## Next (Delivery Velocity)

- `[x]` **CP-010** Admin CRUD APIs for services/projects/blog/settings.
- `[x]` **CP-011** Minimal admin UI to manage services/projects/blog/settings.
- `[x]` **CP-012** Upload endpoint with allowlist, size limits, and deterministic storage paths.
- `[x]` **CP-013** Add missing planned pages (`/produk`, `/klien`, `/faq`) with dynamic or seed-backed content.
- `[x]` **CP-014** Extend SEO: structured data breadth, hreflang, metadata consistency checks.

## Later (Release Hardening)

- `[x]` **CP-015** Dockerfiles (frontend/backend) + compose + persistent volumes.
- `[x]` **CP-016** Homelab reverse proxy + Cloudflare deployment guide.
- `[x]` **CP-017** Backup/restore runbook for SQLite + uploads.
- `[x]` **CP-018** Optional CI pipeline (lint/test/build/deploy).
- `[x]` **CP-019** Final QA matrix (cross-browser, Lighthouse target, security scan, E2E lead capture).

## 5) Sequencing and Dependencies

Critical chain:

`CP-001 -> CP-003 -> CP-004 -> CP-009`  
`CP-005 -> CP-006 -> CP-007/CP-008`  
`CP-001 -> CP-010 -> CP-011/CP-012`  
`CP-015 -> CP-016 -> CP-017`

## 6) Verification Gates (Per Merge Batch)

Run all relevant checks before marking tasks complete:

- Frontend: `npm run build`
- Backend: `go test ./... && go build ./...`
- API smoke:
  - `GET /api/health`
  - `POST /api/contact`
  - `GET /api/services`
  - `GET /api/projects`
  - `GET /api/blog`
  - `GET /api/blog/{slug}`
  - Admin endpoints applicable to current batch

Task completion rule:

- Keep task unchecked until code + verification + acceptance criteria are all satisfied.

## 7) Daily Progress Log Template

Use this append-only format for updates:

```md
### YYYY-MM-DD
- Focus:
- Completed:
- Verification:
- Blockers:
- Next:
```

## 7.1 Where I Left Off (Session Handoff)

- Current focus: Release hardening closed; plan synchronized with implementation state
- State: CP-001 through CP-019 completed and verified
- Latest evidence files:
  - `QA_MATRIX.md`
  - `/tmp/water_treatment/browser-matrix.json`
  - `/tmp/water_treatment/lighthouse/home.json`
  - `/tmp/water_treatment/lighthouse/kontak.json`
  - `/tmp/water_treatment/health_headers.txt`

## 8) Immediate Execution Queue

Start with this exact order:

1. No remaining unchecked CP items; use this file for release regression tracking on next change batch.

## 9) Implementation Notes from Research

### 9.1 Admin Auth Baseline (Go net/http)

- Prefer **stateful admin sessions** with **HttpOnly + Secure cookies**.
- Use `bcrypt` for password hashing (`golang.org/x/crypto/bcrypt`).
- If cookie-based auth is used, CSRF is required for state-changing admin routes.
- Recommended CSRF baseline for modern Go: cross-origin request protection middleware based on Fetch Metadata (plus explicit admin origin policy).
- Keep admin error responses generic (avoid user enumeration details).

### 9.2 Security Defaults to Apply During CP-003/CP-004/CP-009

- Enforce strict server timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`).
- Keep SQL fully parameterized (already baseline in current store paths).
- Tighten CORS from `*` to explicit allowed origins via env config.
- Start CSP in report-only mode, then enforce after validating frontend behavior.

### 9.3 Doc Tracking Convention (Repository Alignment)

- Keep metadata at top: `Last updated: YYYY-MM-DD` and source references.
- Use dependency-aware task format with clear acceptance criteria.
- Update this file as the single source of execution truth for remaining phases.

### 9.4 Migration Runner Baseline (SQLite + Go)

- Recommended pragmatic choice: embed SQL migrations in the backend binary and execute on startup before serving traffic.
- Keep migration files sequential (`0001_*.sql`, `0002_*.sql`, ...).
- Apply SQLite production pragmas at connection init:
  - `PRAGMA journal_mode = WAL;`
  - `PRAGMA busy_timeout = 5000;`
  - `PRAGMA foreign_keys = ON;`
- Fail fast if migration execution fails; do not start HTTP server in partial schema state.

## 10) Mapping to Existing Backlog IDs

- CP-001/CP-002 align with backlog direction of `B-020` (migrations + seed) but add stricter migration-runner implementation detail.
- CP-003/CP-004 align with `B-023`, `B-035`, `B-037`.
- CP-005/CP-006 align with `B-015`, `B-017`, and integration items `B-027`.
- CP-007/CP-008 align with `B-030`, `B-031`, `B-032`.
- CP-009 aligns with `B-035` and `B-038`.
