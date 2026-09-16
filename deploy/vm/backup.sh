#!/bin/bash
set -euo pipefail
cd /opt/ad-astra
umask 077
backup="backups/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir "$backup"
docker compose --env-file config/deployment.env --env-file images.env exec -T postgres pg_dumpall -U postgres < /dev/null | gzip > "$backup/databases.sql.gz"
test -s "$backup/databases.sql.gz"
tar -czf "$backup/config.tar.gz" secrets config compose.yml images.env
# Keep two weeks of local daily backups; offsite storage is configured separately.
find backups -mindepth 1 -maxdepth 1 -type d -mtime +14 -exec rm -r -- {} +
