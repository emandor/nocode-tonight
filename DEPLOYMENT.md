# Deployment Guide (Homelab + Cloudflare)

This guide covers a practical deployment path for Sinergi Air Mandiri using:

- Docker Compose stack (`frontend` + `backend`)
- A reverse proxy on your homelab host (Nginx or Caddy)
- Cloudflare DNS + proxy + TLS edge settings

## 1. Prerequisites

- Linux host with Docker Engine + Docker Compose
- Public domain managed in Cloudflare
- Router with port forwarding to homelab host:
  - TCP 80
  - TCP 443
- Compose file available at project root: `docker-compose.yml`

## 2. Build and Run Application Stack

From repository root:

```bash
docker compose up -d --build
```

Services and ports (local host):

- Frontend: `http://localhost:8081`
- Backend API: `http://localhost:8080`

Persistent data:

- Docker volume `backend_data` stores:
  - SQLite DB (`/app/data/sam.db`)
  - uploaded assets (`/app/data/uploads`)

## 3. Cloudflare DNS Setup

Create DNS records (example):

- `A` record: `@` -> `<YOUR_PUBLIC_IP>` (Proxied: ON)
- `A` record: `www` -> `<YOUR_PUBLIC_IP>` (Proxied: ON)

Optional API subdomain:

- `A` record: `api` -> `<YOUR_PUBLIC_IP>` (Proxied: ON)

## 4. Cloudflare TLS Settings

Cloudflare dashboard -> SSL/TLS:

- Encryption mode: **Full (strict)** (recommended)
- Always Use HTTPS: **ON**
- Automatic HTTPS Rewrites: **ON**

If your origin cert is self-managed, ensure reverse proxy serves valid certs.

## 5. Reverse Proxy Option A (Nginx)

Use Nginx as entrypoint (80/443), forwarding to containers.

Example upstream routing:

- `/` -> `http://127.0.0.1:8081`
- `/api/` -> `http://127.0.0.1:8080/api/`
- `/uploads/` -> `http://127.0.0.1:8080/uploads/`

Example server block snippet:

```nginx
server {
    listen 80;
    server_name sinergiairmandiri.co.id www.sinergiairmandiri.co.id;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name sinergiairmandiri.co.id www.sinergiairmandiri.co.id;

    ssl_certificate     /etc/letsencrypt/live/sinergiairmandiri.co.id/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/sinergiairmandiri.co.id/privkey.pem;

    location /api/ {
        proxy_pass http://127.0.0.1:8080/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /uploads/ {
        proxy_pass http://127.0.0.1:8080/uploads/;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://127.0.0.1:8081/;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 6. Reverse Proxy Option B (Caddy)

If using Caddy:

```caddy
sinergiairmandiri.co.id, www.sinergiairmandiri.co.id {
    encode zstd gzip

    handle_path /api/* {
        reverse_proxy 127.0.0.1:8080
    }

    handle_path /uploads/* {
        reverse_proxy 127.0.0.1:8080
    }

    handle {
        reverse_proxy 127.0.0.1:8081
    }
}
```

## 7. Backend Environment Hardening

Set these in `docker-compose.yml` before production:

- `BACKEND_JWT_SECRET`: strong random secret
- `BACKEND_ADMIN_PASSWORD`: strong password
- `BACKEND_ALLOWED_ORIGINS`: production frontend origin(s)

Recommended:

- keep `BACKEND_UPLOAD_MAX_BYTES` according to operational policy
- restrict host firewall to required ports only

## 8. Post-Deploy Validation

Run quick checks:

```bash
curl -i https://sinergiairmandiri.co.id
curl -i https://sinergiairmandiri.co.id/api/health
curl -i https://sinergiairmandiri.co.id/robots.txt
```

Expected:

- frontend responds 200
- `/api/health` responds 200
- `robots.txt` and sitemap available
- security headers present on API responses

## 9. Update / Rollback

Update:

```bash
docker compose pull
docker compose up -d --build
```

Rollback (image-tag strategy recommended):

- keep known-good image tags
- redeploy previous tags via compose and restart stack
