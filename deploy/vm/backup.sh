#!/bin/bash
set -euo pipefail
cd /opt/ad-astra
umask 077

mkdir -p backups
exec 9> backups/.backup.lock
flock -w 300 9

backup=$(mktemp -d "backups/$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
backup_complete=0
cleanup() {
  if [[ "$backup_complete" -eq 0 && -n "${backup:-}" && -d "$backup" ]]; then
    rm -rf -- "$backup"
  fi
}
trap cleanup EXIT

docker compose --env-file config/deployment.env --env-file images.env exec -T postgres pg_dumpall -U postgres < /dev/null | gzip > "$backup/databases.sql.gz"
gzip -t "$backup/databases.sql.gz"
if [[ "$(gzip -dc "$backup/databases.sql.gz" | wc -c)" -le 0 ]]; then
  echo "backup failed: uncompressed database dump is empty" >&2
  exit 1
fi
tar -czf "$backup/config.tar.gz" secrets config compose.yml images.env
backup_complete=1

# Keep up to two weeks of local backups, capped at 30 newest snapshots while
# always retaining at least the 3 most recent backups even if older.
# Offsite storage is configured separately.
min_backups=3
max_backups=30
max_age_days=14
index=0
while IFS= read -r dir; do
  [[ -z "$dir" ]] && continue
  if (( index >= min_backups )); then
    if (( index >= max_backups )) || [[ -n "$(find "$dir" -maxdepth 0 -mtime "+$max_age_days")" ]]; then
      rm -rf -- "$dir"
    fi
  fi
  index=$((index + 1))
done < <(find backups -mindepth 1 -maxdepth 1 -type d | LC_ALL=C sort -r)
