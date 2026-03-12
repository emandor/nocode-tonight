# Runbook: Backup & Restore (SQLite + Uploads)

This runbook covers backup and restore for the compose volume `backend_data`, which contains:

- `/app/data/sam.db` (SQLite)
- `/app/data/uploads/*` (uploaded assets)

## 1. Scope

Applies to deployment using `docker-compose.yml` in this repository.

## 2. Backup Strategy

Recommended frequencies:

- Daily incremental backup of `/app/data/uploads`
- Daily full snapshot of `sam.db`
- Weekly full archive of whole `/app/data`

Store backups outside the homelab host (NAS/object storage/offsite).

## 3. Manual Backup (Volume Archive)

From repository root:

```bash
mkdir -p backups
TS=$(date +%Y%m%d-%H%M%S)
docker run --rm \
  -v water_treaatment_backend_data:/data \
  -v "$PWD/backups":/backup \
  alpine:3.20 \
  sh -c "tar czf /backup/backend-data-$TS.tar.gz -C /data ."
```

Result:

- `backups/backend-data-<timestamp>.tar.gz`

## 4. Manual SQLite-Only Backup

If backend container is running and you only need DB snapshot:

```bash
mkdir -p backups
TS=$(date +%Y%m%d-%H%M%S)
docker compose exec -T backend sh -c 'cat /app/data/sam.db' > "backups/sam-$TS.db"
```

## 5. Restore Procedure (Full Volume)

### 5.1 Stop stack

```bash
docker compose down
```

### 5.2 Restore archive into volume

```bash
BACKUP_FILE=backups/backend-data-YYYYMMDD-HHMMSS.tar.gz

docker run --rm \
  -v water_treaatment_backend_data:/data \
  -v "$PWD":/work \
  alpine:3.20 \
  sh -c "rm -rf /data/* && tar xzf /work/$BACKUP_FILE -C /data"
```

### 5.3 Start stack

```bash
docker compose up -d
```

### 5.4 Validation

```bash
curl -i http://localhost:8080/api/health
curl -i http://localhost:8081
```

Check manually:

- admin login works
- contacts and content records still present
- uploaded assets accessible via `/uploads/<filename>`

## 6. Restore Procedure (SQLite-Only)

If only DB needs recovery:

```bash
DB_FILE=backups/sam-YYYYMMDD-HHMMSS.db

docker compose down
docker run --rm \
  -v water_treaatment_backend_data:/data \
  -v "$PWD":/work \
  alpine:3.20 \
  sh -c "cp /work/$DB_FILE /data/sam.db"
docker compose up -d
```

## 7. Integrity Checks

After restore, run:

```bash
docker compose exec -T backend sh -c 'ls -lah /app/data && ls -lah /app/data/uploads'
```

Optionally verify SQLite integrity:

```bash
docker compose exec -T backend sh -c 'apk add --no-cache sqlite >/dev/null 2>&1 || true; sqlite3 /app/data/sam.db "PRAGMA integrity_check;"'
```

Expected output: `ok`

## 8. Operational Notes

- Keep at least 7 daily backups and 4 weekly backups.
- Encrypt backup archives at rest if stored in third-party/object storage.
- Test restore process at least once per month on a staging host.
