# Water Treatment Company Website — Implementation Plan

## Problem Statement

Build a production-ready website for **Sinergi Air Mandiri**, a water treatment company in Jakarta. The client focuses on:

1. **Water Treatment** (pengolahan air bersih) — industrial, commercial, domestic
2. **Depot Air** (water refill stations) — retail water refill depot solutions
3. **Air Minum Dalam Kemasan (AMDK)** — packaged/bottled drinking water production

The project already has a basic hero section (plain HTML/CSS). We need to evolve this into a full Astro + Tailwind frontend with a Go backend providing a simple CMS, contact forms, WhatsApp integration, SEO optimization, and Docker-based deployment to a homelab behind Cloudflare.

## Current State

- `index.html` — Hero section with nav, CTA, trust bar (plain HTML)
- `style.css` — Custom CSS with responsive design, color palette defined
- No framework, no backend, no build tooling yet

---

## Phase 0: Competitor Research Findings

### Sites Analyzed

1. **proconwater.co.id** — Closest competitor (water treatment + wastewater)
2. **water.co.id (Watermart)** — Water product distributor, reseller of Pentair/Dupont/Toray
3. **lautanairindonesia.com (LAI)** — Large-scale water solution provider (subsidiary of Lautan Luas)
4. **environment-indonesia.com** — Environmental & energy consulting
5. **chandra-asri.com** — Petrochemical conglomerate (corporate reference)

### Common Menu Structure (Competitor Pattern)

| Page                      | proconwater                                   | water.co.id          | LAI            | environment-indonesia |
| ------------------------- | --------------------------------------------- | -------------------- | -------------- | --------------------- |
| Beranda/Home              | ✅                                            | ✅                   | ✅             | ✅                    |
| Tentang Kami/About        | ✅ (profil, visi/misi, struktur)              | ✅                   | ✅             | ✅                    |
| Produk & Layanan/Services | ✅ (WTP + WWTP packages)                      | ✅ (product catalog) | ✅ (solutions) | ✅ (services)         |
| Portfolio/Projects        | ✅ (with capacity specs)                      | —                    | ✅             | ✅                    |
| Klien/Clients             | ✅ (project list with location/year/capacity) | ✅ (brand logos)     | ✅             | —                     |
| Blog/Articles             | ✅                                            | ✅                   | ✅             | ✅                    |
| Kontak/Contact            | ✅                                            | ✅                   | ✅             | ✅                    |
| Questionnaire/Form        | ✅ (needs assessment form)                    | —                    | —              | —                     |

### Key Content Patterns from Competitors

- **Procon Water**: WTP packages (Demineralization, Ultrafiltration, Reverse Osmosis, Filtration), WWTP packages (MBBR, Electrocoagulation, AOPs), project list with location + year + capacity, partnership offers (IPAL for restaurants/hospitals/hotels)
- **Water.co.id**: Product-focused (authorized agent for brands), FAQ accordion, language switcher (ID/EN), HubSpot CMS
- **LAI**: Enterprise-grade, JSON-LD schema, Rank Math SEO, job openings page, multi-language (TranslatePress), coverage map
- **Environment Indonesia**: Training/events, consulting focus, Elementor-based

### Content Strategy for Sinergi Air Mandiri

#### Core Service Categories (3 Pillars)

1. **Water Treatment Plant (WTP)**
   - Sistem Filtrasi (Filtration)
   - Sistem Reverse Osmosis (RO)
   - Sistem Ultrafiltrasi (UF)
   - Sistem Demineralisasi
   - Water softening
2. **Depot Air Minum (Water Refill Depot)**

   - Depot setup & installation
   - RO systems for depots
   - UV sterilization
   - Quality monitoring equipment
   - Business consultation for depot owners
   - Compliance with BPOM/Dinkes regulations

3. **Air Minum Dalam Kemasan / AMDK (Packaged Drinking Water)**
   - AMDK production line installation
   - Bottling/packaging systems
   - Quality control & lab testing
   - BPOM/SNI certification support
   - Cup sealing, bottle filling, gallon washing machines

#### Recommended Site Pages

- **Beranda** (Home) — Hero, service pillars, trust stats, client logos, CTA
- **Tentang Kami** (About) — Profil, visi/misi, tim, sertifikasi, sejarah
- **Layanan** (Services) — 3 pillar overview → individual detail pages
  - `/layanan/water-treatment`
  - `/layanan/depot-air`
  - `/layanan/amdk`
- **Produk** (Products) — Equipment catalog (RO units, UV sterilizers, filters, bottling machines)
- **Proyek** (Projects) — Portfolio with specs (location, capacity, year, photos)
- **Klien** (Clients) — Logo wall + testimonials
- **Blog** — Articles on water quality, regulations, tips
- **FAQ** — Common questions about services, pricing, process
- **Kontak** (Contact) — Form, WhatsApp, Maps, questionnaire for needs assessment

#### Key Features (from competitor analysis)

- **Needs Assessment Questionnaire** (like Procon's "Questioner") — help clients describe their water needs
- **WhatsApp floating button** — instant contact
- **Project specs display** — capacity (M³/day), location, year, type
- **Partnership/AMDK package offers** — prominent CTAs for depot & AMDK entrepreneurs
- **Language switcher** (ID/EN) — for international reach
- **SEO structured data** — JSON-LD (LocalBusiness, Product, Service schemas)
- **Trust signals** — certifications, client count, years experience, BPOM/SNI badges

---

## Phase 1: Project Foundation & Tooling

### 1.1 — Initialize Git Repository

- `git init`, `.gitignore` (node_modules, dist, .env, Go binaries, Docker volumes)
- Initial commit with existing files

### 1.2 — Initialize Astro Project

- Create Astro project with Tailwind CSS integration
- Configure `astro.config.mjs` (site URL, integrations)
- Migrate CSS variables / color palette into `tailwind.config.mjs` (extend theme)
- Set up project structure:
  ```
  src/
    layouts/     — BaseLayout.astro (SEO meta, fonts, scripts)
    components/  — Reusable UI components
    pages/       — Route pages
    content/     — Markdown/MDX content (blog, projects)
    assets/      — Images, icons
  public/        — Static files (favicon, robots.txt, sitemap)
  ```

### 1.3 — Initialize Go Backend

- Create `backend/` directory with Go module (`go mod init`)
- Project structure:
  ```
  backend/
    cmd/server/main.go
    internal/
      handler/   — HTTP handlers (contact, CMS API)
      model/     — Data models
      store/     — SQLite storage layer
      middleware/ — CORS, auth, rate-limit
    migrations/  — SQL migrations
    go.sum / go.mod
  ```
- Choose SQLite for simplicity (single-file DB, no extra infra)

---

## Phase 2: Frontend — Astro Pages & Components

### 2.1 — Base Layout & Global Components

- `BaseLayout.astro` — HTML head (SEO meta, OG tags, JSON-LD, fonts), header, footer slots
- `Header.astro` — Sticky nav, mobile hamburger menu, language toggle (ID/EN), "Minta Penawaran" CTA
- `Footer.astro` — Company info, quick links, social media, WhatsApp floating button
- `WhatsAppButton.astro` — Fixed floating WhatsApp chat button (pre-filled message)

### 2.2 — Homepage (`/`)

Migrate & expand the existing hero section into full homepage:

- **Hero Section** — Full-screen with background video/image, headline, CTA (WhatsApp + quote form)
- **Trust Bar** — Scrolling client logos (keep existing animation)
- **3 Service Pillars** — Cards: Water Treatment, Depot Air, AMDK — each linking to detail page
- **Why Choose Us** — Stats/counters (years, projects, clients), BPOM/SNI badges
- **Featured Projects** — Image gallery with capacity specs (M³/day, location)
- **Testimonials** — Client quotes carousel
- **CTA Banner** — "Konsultasi Gratis" + "Mau Buka Depot Air?" targeting entrepreneurs
- **Blog Preview** — Latest 3 blog posts

### 2.3 — About Page (`/tentang-kami`)

- Company history, vision/mission (like Procon's format)
- Team/organizational structure
- Certifications, BPOM, SNI badges
- Company values

### 2.4 — Services Page (`/layanan`)

- 3 pillar overview with icons and descriptions
- Individual service detail pages:
  - `/layanan/water-treatment` — WTP systems (RO, UF, Filtration, Demin)
  - `/layanan/depot-air` — Depot setup, equipment, compliance support
  - `/layanan/amdk` — AMDK production lines, bottling, certification
- Process flow diagrams for each service

### 2.5 — Products Page (`/produk`)

- Equipment catalog grid (RO units, UV sterilizers, filters, bottling machines)
- Product detail pages with specs
- "Minta Penawaran" CTA per product

### 2.6 — Projects/Portfolio Page (`/proyek`)

- Filterable by type (WTP / Depot / AMDK)
- Project cards with: location, capacity, year, client type
- Individual project detail pages (`/proyek/[slug]`) with photos

### 2.7 — Clients Page (`/klien`)

- Logo wall of past/current clients
- Testimonial quotes
- Project count stats by sector

### 2.8 — Blog Page (`/blog`)

- Blog listing with pagination
- Individual blog posts (`/blog/[slug]`)
- Content collections (Astro Content Collections from Markdown/MDX)
- Categories, tags, reading time

### 2.9 — FAQ Page (`/faq`)

- Accordion-style Q&A (like water.co.id)
- Organized by service category

### 2.10 — Contact Page (`/kontak`)

- Contact form (name, email, phone, company, message, service interest dropdown)
- **Needs Assessment Questionnaire** (inspired by Procon's "Questioner")
- WhatsApp direct link with pre-filled message
- Google Maps embed (Jakarta office location)
- Office address, phone, email

---

## Phase 3: Go Backend — CMS & API

### 3.1 — Core Server Setup

- HTTP server with `net/http` or chi router
- CORS middleware (allow Astro frontend origin)
- Structured logging
- Graceful shutdown
- Health check endpoint (`/api/health`)

### 3.2 — SQLite Database & Migrations

- Tables: `pages`, `services`, `projects`, `blog_posts`, `contacts`, `settings`, `users`
- Migration runner (embed SQL files)
- Seed data for initial content

### 3.3 — Contact Form API

- `POST /api/contact` — Receive form submissions, validate, store in DB
- Email notification (optional SMTP or webhook)
- Rate limiting to prevent spam
- CSRF protection

### 3.4 — Simple CMS API (Admin)

- Auth: Simple JWT-based login (single admin user, configurable via env)
- CRUD endpoints:
  - `GET/POST/PUT/DELETE /api/admin/services`
  - `GET/POST/PUT/DELETE /api/admin/projects`
  - `GET/POST/PUT/DELETE /api/admin/blog`
  - `GET/PUT /api/admin/settings` (site title, contact info, social links)
- Image upload endpoint (`POST /api/admin/upload`) — store in `public/uploads/`

### 3.5 — Public Content API

- `GET /api/services` — List services
- `GET /api/projects` — List projects
- `GET /api/blog` — List blog posts (paginated)
- `GET /api/blog/:slug` — Single blog post

### 3.6 — Simple Admin Dashboard (Minimal UI)

- Basic HTML/CSS admin panel served by Go (or a small Astro sub-app)
- Pages: Login, Dashboard, Manage Services, Manage Projects, Manage Blog, Contact Submissions, Settings
- WYSIWYG editor for blog content (e.g., embed Quill or TinyMCE)

---

## Phase 4: Integration & Dynamic Content

### 4.1 — Connect Astro to Go API

- Fetch content from Go API at build time (SSG) for services, projects, blog
- Use Astro's `fetch()` in `.astro` pages
- Set up rebuild webhook: Go triggers Astro rebuild when content changes

### 4.2 — Contact Form Client-Side

- JavaScript form submission to Go API
- Client-side validation
- Success/error feedback UI
- WhatsApp fallback link

### 4.3 — Google Maps Integration

- Embed Google Maps iframe or use Leaflet (no API key needed)
- Pin office location in Jakarta

---

## Phase 5: SEO & Performance

### 5.1 — SEO Optimization

- Semantic HTML throughout
- Meta tags per page (title, description, OG, Twitter cards)
- JSON-LD structured data (LocalBusiness, Service, Article schemas)
- `robots.txt`, `sitemap.xml` (Astro sitemap integration)
- Indonesian language (`lang="id"`) with hreflang for EN variant
- Canonical URLs

### 5.2 — Performance Optimization

- Astro image optimization (`@astrojs/image` or `astro:assets`)
- Lazy loading images
- Font optimization (preload, font-display: swap)
- Minimal JavaScript (Astro islands architecture)
- CSS purging via Tailwind
- Lighthouse audit target: 90+ all categories

### 5.3 — Accessibility

- ARIA labels, alt text
- Keyboard navigation
- Color contrast compliance
- Skip-to-content link

---

## Phase 6: Security

### 6.1 — Backend Security

- Input validation & sanitization on all endpoints
- Rate limiting (per IP)
- Helmet-style HTTP headers (CSP, X-Frame-Options, etc.)
- HTTPS enforced (via Cloudflare)
- Admin auth with bcrypt password hashing + JWT
- SQL injection prevention (parameterized queries)

### 6.2 — Frontend Security

- No sensitive data in client bundle
- Form CSRF tokens
- Content Security Policy headers

---

## Phase 7: Docker & Deployment

### 7.1 — Dockerize

- `Dockerfile` for Go backend (multi-stage build, distroless/alpine final image)
- `Dockerfile` for Astro frontend (build stage → nginx/caddy to serve static)
- `docker-compose.yml` — orchestrate both services + volumes for SQLite DB & uploads

### 7.2 — Homelab Deployment

- Docker Compose production config
- Reverse proxy setup (Caddy or Traefik) with auto-TLS
- Cloudflare DNS configuration guide
- Cloudflare proxy/CDN setup
- Backup strategy for SQLite DB

### 7.3 — CI/CD (Optional)

- GitHub Actions: lint → test → build → deploy (SSH to homelab)
- Automated Docker image builds

---

## Phase 8: Content & Polish

### 8.1 — Sample Content

- Placeholder images (water treatment stock photos, or AI-generated)
- Sample services content (WTP, WWTP, RO, etc.)
- Sample blog posts (water quality tips, regulations)
- Sample project case studies

### 8.2 — Final QA

- Cross-browser testing (Chrome, Firefox, Safari, mobile)
- Responsive design verification (mobile, tablet, desktop)
- Form submission end-to-end test
- Lighthouse audit
- Security scan

---

## Dependency Graph

```
Phase 1 (Foundation)
  → Phase 2 (Frontend) + Phase 3 (Backend)  [parallel]
    → Phase 4 (Integration)
      → Phase 5 (SEO/Perf) + Phase 6 (Security)  [parallel]
        → Phase 7 (Docker/Deploy)
          → Phase 8 (Content/QA)
```

## Agent Assignment (per original plan)

| Agent            | Responsibility                                                        |
| ---------------- | --------------------------------------------------------------------- |
| **OPUS**         | Architecture decisions, plan reviews, complex problem solving         |
| **GEMINI**       | UI/UX design, HTML templates, visual components                       |
| **SONNET/CODEX** | Implementation, performance tuning, deployment, security, code review |
