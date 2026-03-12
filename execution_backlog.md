# Execution Backlog — Sinergi Air Mandiri

Last updated: 2026-03-12
Source: `development_plan.md`

## 1) Baseline and Scope

- Current repo baseline: plain `index.html` hero + `style.css`, plus full plan in `development_plan.md`
- Target stack: Astro + Tailwind frontend, Go + SQLite backend, Docker deploy to homelab behind Cloudflare
- Core business pillars: Water Treatment, Depot Air, AMDK
- This backlog is dependency-aware and sprint-ready with acceptance criteria

## 2) Epic Roadmap (Dependency Order)

1. E1 Foundation
2. E2 Frontend Core (layout + pages)
3. E3 Backend Core (API + CMS)
4. E4 Integration (Astro <-> Go)
5. E5 SEO/Performance/Accessibility
6. E6 Security Hardening
7. E7 Docker + Deployment
8. E8 Content Fill + Final QA

Critical chain: `E1 -> E2.1 -> E2.2 -> E4.1 -> E7.2 -> E8.2`

## 3) Sprint Plan

## Sprint 0 — Project Setup (2-3 days)

### E1 Foundation

- B-001 Initialize git repository and add `.gitignore`
  - Depends on: none
  - Done when:
    - Repo initialized
    - `.gitignore` includes node_modules, dist, .env, Go binaries, Docker volumes, uploads temp
    - Initial commit created

- B-002 Initialize Astro project with Tailwind
  - Depends on: B-001
  - Done when:
    - `astro.config.mjs` configured with site URL placeholder
    - Tailwind integration working
    - `src/layouts`, `src/components`, `src/pages`, `src/content`, `src/assets`, `public` created

- B-003 Migrate existing visual tokens from CSS to Tailwind theme
  - Depends on: B-002
  - Done when:
    - Blue/green palette and typography tokens mapped in Tailwind config
    - Legacy hero colors match current look

- B-004 Initialize Go backend module and folder structure
  - Depends on: B-001
  - Done when:
    - `backend/go.mod` exists
    - `cmd/server`, `internal/{handler,model,store,middleware}`, `migrations` exist

- B-005 Bootstrap Go server + health check + graceful shutdown
  - Depends on: B-004
  - Done when:
    - Server runs locally
    - `GET /api/health` returns 200
    - Structured logs and clean shutdown implemented

## Sprint 1 — Frontend Skeleton + Homepage MVP (4-5 days)

### E2 Frontend Core

- B-006 Build `BaseLayout` with SEO/meta slots
  - Depends on: B-002
  - Done when:
    - Shared layout wraps all pages
    - Per-page title/description supported

- B-007 Build `Header` (sticky nav, mobile menu, ID/EN toggle placeholder, quote CTA)
  - Depends on: B-006
  - Done when:
    - Responsive header works at mobile/tablet/desktop
    - Language toggle present as UI placeholder

- B-008 Build `Footer` + floating WhatsApp button
  - Depends on: B-006
  - Done when:
    - Footer includes contact and quick links
    - WA button fixed and accessible on all pages

- B-009 Migrate current hero/trust bar from `index.html` + `style.css` into Astro components
  - Depends on: B-007, B-008, B-003
  - Done when:
    - Existing hero messaging preserved
    - Trust logo scroll works and remains responsive

- B-010 Extend homepage sections (3 pillars, trust stats, featured projects, testimonials, CTA banner, blog preview)
  - Depends on: B-009
  - Done when:
    - Homepage sections render with placeholder content
    - 3 service cards link to future service detail routes

## Sprint 2 — Core Pages + Contact UX (4-5 days)

- B-011 Build `/tentang-kami`
  - Depends on: B-006

- B-012 Build `/layanan` overview
  - Depends on: B-006

- B-013 Build service detail pages:
  - `/layanan/water-treatment`
  - `/layanan/depot-air`
  - `/layanan/amdk`
  - Depends on: B-012

- B-014 Build `/produk` and product card/detail structure
  - Depends on: B-006

- B-015 Build `/proyek` listing and `/proyek/[slug]` structure
  - Depends on: B-006

- B-016 Build `/klien`
  - Depends on: B-006

- B-017 Build `/blog` and `/blog/[slug]` using Astro content collections
  - Depends on: B-006

- B-018 Build `/faq` accordion page
  - Depends on: B-006

- B-019 Build `/kontak` page with form UX, questionnaire UI, Maps embed, WA fallback
  - Depends on: B-006

Done when for B-011..B-019:
- Routes compile and render
- Responsive behavior at 768px and 992px
- All CTAs wired to placeholder or target routes

## Sprint 3 — Backend Data Layer + Public APIs (4 days)

### E3 Backend Core

- B-020 Create SQLite migrations and seed data
  - Depends on: B-005
  - Tables: pages, services, projects, blog_posts, contacts, settings, users
  - Done when:
    - Migrations run from clean state
    - Seed script inserts starter content

- B-021 Public content APIs
  - Endpoints:
    - `GET /api/services`
    - `GET /api/projects`
    - `GET /api/blog`
    - `GET /api/blog/:slug`
  - Depends on: B-020
  - Done when:
    - JSON schema stable and documented
    - Pagination exists for blog list

- B-022 Contact submission API
  - Endpoint: `POST /api/contact`
  - Depends on: B-020
  - Done when:
    - Input validation active
    - Submissions stored in DB
    - Basic anti-spam/rate limit in place

## Sprint 4 — CMS Admin APIs + Minimal Admin UI (4-5 days)

- B-023 Admin auth (single admin via env, bcrypt, JWT)
  - Depends on: B-020

- B-024 Admin CRUD APIs (services, projects, blog, settings)
  - Depends on: B-023

- B-025 Image upload endpoint (`/api/admin/upload`) and static serving strategy
  - Depends on: B-023

- B-026 Minimal admin interface (login + CRUD pages + contact submissions)
  - Depends on: B-024, B-025

Done when for B-023..B-026:
- Unauthorized access is blocked
- CRUD paths tested manually end-to-end
- Uploaded assets persist correctly

## Sprint 5 — Frontend/Backend Integration (3-4 days)

### E4 Integration

- B-027 Wire Astro pages to public Go APIs
  - Depends on: B-021, B-011..B-019

- B-028 Wire contact form to `POST /api/contact` with error/success states
  - Depends on: B-022, B-019

- B-029 Add content rebuild strategy (manual hook or webhook stub)
  - Depends on: B-027

Done when:
- Frontend no longer relies on hardcoded placeholders for services/projects/blog lists
- Contact submissions verified in DB

## Sprint 6 — SEO + Performance + Accessibility (3-4 days)

### E5 SEO/Perf/A11y

- B-030 Add per-page metadata, OG tags, canonical URLs
  - Depends on: B-027

- B-031 Add JSON-LD schemas (LocalBusiness, Service, Article)
  - Depends on: B-030

- B-032 Generate sitemap and robots
  - Depends on: B-030

- B-033 Performance optimizations (images, lazy-load, font preload/swap, JS minimization)
  - Depends on: B-027

- B-034 Accessibility pass (aria labels, keyboard flow, contrast, skip link)
  - Depends on: B-027

Done when:
- Lighthouse target: >=90 for Performance/SEO/Best Practices/Accessibility on key pages

## Sprint 7 — Security Hardening (2-3 days)

### E6 Security

- B-035 Harden backend headers and input sanitization
  - Depends on: B-023, B-024, B-022

- B-036 Enforce parameterized SQL paths and auth checks across handlers
  - Depends on: B-024

- B-037 Finalize CSRF strategy for form/admin paths
  - Depends on: B-028, B-026

- B-038 Security review checklist and remediation
  - Depends on: B-035, B-036, B-037

## Sprint 8 — Docker + Homelab Deployment (3-4 days)

### E7 Deployment

- B-039 Create frontend Dockerfile (Astro build + static serving)
  - Depends on: B-027

- B-040 Create backend Dockerfile (multi-stage Go build)
  - Depends on: B-024

- B-041 Compose stack (`docker-compose.yml`) with persistent volumes for SQLite + uploads
  - Depends on: B-039, B-040

- B-042 Reverse proxy config (Caddy/Traefik) + Cloudflare DNS/proxy guide
  - Depends on: B-041

- B-043 Backup and restore script for SQLite/upload assets
  - Depends on: B-041

- B-044 Optional CI/CD (lint/test/build/deploy)
  - Depends on: B-041

## Sprint 9 — Content Completion + Final QA (3-4 days)

### E8 Finalization

- B-045 Populate production-grade content (services, projects, blog, FAQ, client proof)
  - Depends on: B-027, B-026

- B-046 Cross-browser and responsive QA
  - Depends on: B-045

- B-047 End-to-end lead capture QA (form + WA flows)
  - Depends on: B-046, B-028

- B-048 Launch readiness checklist and go-live signoff
  - Depends on: B-047, B-038, B-042

## 4) Priority Buckets

### P0 (Do First)
- B-001..B-010

### P1 (Core Delivery)
- B-011..B-029

### P2 (Quality + Hardening)
- B-030..B-038

### P3 (Release)
- B-039..B-048

## 5) Risks and Watchpoints

- Data model drift between frontend and Go API
  - Mitigation: lock response schemas before B-027
- Scope creep in CMS UI
  - Mitigation: keep admin minimal until after public site stabilization
- Deployment complexity in homelab + Cloudflare
  - Mitigation: local compose parity before remote deploy
- SEO delayed until too late
  - Mitigation: metadata hooks in layout early (B-006)

## 6) Definition of Done (Global)

Every backlog item is complete only if:
- Feature behavior implemented as specified
- Build passes
- Relevant tests pass (or test notes documented)
- No new lint/type errors
- Acceptance criteria checked

## 7) Immediate Next Execution Batch

Run these first, in order:

1. B-001 Initialize git + `.gitignore`
2. B-002 Astro + Tailwind scaffold
3. B-004 Go module scaffold
4. B-006 BaseLayout
5. B-007 Header
6. B-008 Footer + WA button
7. B-009 Hero migration from current HTML/CSS
8. B-005 Go health endpoint
