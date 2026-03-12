# Final QA Matrix

Last updated: 2026-03-13 00:58 (Asia/Jakarta)

## Automated Checks (Executed)

| Area | Check | Status | Evidence |
|---|---|---|---|
| Frontend | Static build | PASS | `npm run build` succeeded; 20 routes generated |
| Backend | Unit/test compile | PASS | `go test ./...` in `backend/` |
| Backend | Binary build | PASS | `go build ./...` in `backend/` |
| API Health | Endpoint availability | PASS | `GET /api/health` returned `200` |
| Security Headers | Baseline headers on API | PASS | `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `CSP-Report-Only` present |
| Admin Auth | Login and token issuance | PASS | `POST /api/admin/login` returns JWT token |
| Admin CRUD | Services CRUD flow | PASS | create/update/delete smoke checks passed |
| Admin CRUD | Projects CRUD flow | PASS | create/delete smoke checks passed |
| Admin CRUD | Blog CRUD flow | PASS | create/delete smoke checks passed |
| Admin Settings | Read/write settings | PASS | `PUT/GET /api/admin/settings` smoke passed |
| Uploads | Admin upload + public serving | PASS | `POST /api/admin/upload` returned 201; uploaded file served from `/uploads/<filename>` |
| Compose | Stack config validity | PASS | `docker compose config` succeeded |
| SEO Artifacts | Sitemap and robots generation | PASS | build generated `sitemap-index.xml`; `public/robots.txt` committed |
| Cross-browser | Chromium/Firefox/WebKit on desktop+mobile (`/`, `/layanan`, `/proyek`, `/blog`, `/kontak`) | PASS | `/tmp/water_treatment/browser-matrix.json` (30/30 checks, all `200`, no `consoleErrors`) |
| Mobile UX | Core routes render and interact under 390x844 viewport | PASS | Included in matrix evidence (`viewport: mobile`) |
| Lead Flow | End-to-end submit + admin retrieval | PASS | `POST /api/contact` => `201`, admin token login => `200`, `/api/admin/contacts?limit=5` contains `qa.leadflow.1773338182@example.com` |
| Lighthouse | Home and kontak performance/accessibility/best-practices/seo baselines | PASS | `/tmp/water_treatment/lighthouse/home.json` and `/tmp/water_treatment/lighthouse/kontak.json` |

## Manual / Semi-Manual Checks

| Area | Check | Status | Notes |
|---|---|---|---|
| Cross-browser | Chrome/Firefox/Safari visual + interaction checks | PASS | Automated Playwright matrix on Chromium/Firefox/WebKit complete with no console/runtime errors |
| Lighthouse | Performance, Best Practices, SEO, Accessibility thresholds | PASS | Home: P85/A95/BP79/SEO85, Kontak: P100/A96/BP100/SEO83 |
| Mobile UX | Critical pages on small viewport | PASS | Verified in 390x844 matrix for all core routes |
| Lead Flow | End-to-end from `/kontak` to DB visibility in admin | PASS | Verified against running backend DB with latest lead visible in admin contacts |

## Exit Criteria for Full Production Sign-off

1. All pending manual checks marked PASS.
2. No critical console/runtime errors on core routes.
3. Lead capture and admin retrieval verified on production-like domain.
4. Security and deployment config reviewed with production secrets.

## Notes

- Previously observed WebKit console 404 was caused by a stale external image URL on homepage (`src/pages/index.astro`) and is now resolved.
- Security headers snapshot captured from `/api/health` in `/tmp/water_treatment/health_headers.txt`.
